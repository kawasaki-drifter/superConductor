//go:build gate

// G-STG-i — THE BOOT SWEEP DOES NOT DELETE THE OPERATOR'S STAGING PATH. Reviewer-authored 2026-07-29
// against OPEN-FINDINGS 24STAGE-P3 (HIGH, prover pass 38), BEFORE any fix exists. CONTRACT.md §6.
//
// MEASURED ON THE SHIPPED BINARY, prover pass 38: with --provision-staging-dir pointing at a SYMLINK, the
// boot sweep added by this unit silently deletes the operator's staging path at EVERY boot — exists=false,
// and because ShredStagingDir returned nil the log.Printf guard never fired, so nothing was said. Every
// subsequent provision/ingest then fails permanently with "422 ingest refused (fail-closed):
// sqlite3.OperationalError: unable to open database file", blaming the wrong subsystem entirely.
//
// This gate is the cheapest and the bluntest in the unit and it is deliberately both. It asks one question
// of the real daemon — IS THE OPERATOR'S PATH STILL THERE AFTER BOOT — and it asks it of an ordinary
// directory as well as a symlinked one. G-STG-e already proves the sweep DESTROYS; nothing proved it
// destroys only what it was pointed at. A destruction gated solely by "did the plaintext survive" has no
// upper bound: passing it perfectly is compatible with removing the operator's directory, their disk, or
// anything else reachable from it.
//
// It needs NO hdiutil, NO model and NO network: the sweep runs at main.go's flag-parse boundary, well
// before any sealed provisioning, so the property is observable whether or not the daemon comes up. The
// "did it come up" question is logged, never asserted — a fix that makes a symlinked staging path a
// CONFIGURATION REFUSAL is in-contract, and a gate that required a boot would forbid it.
package staging

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// bootWithStagingPath builds and boots the real scd against stagingPath, waits until it is either UP or
// gone, stops it, and returns the daemon's log. It never fails the test for a daemon that refused to
// boot: what this gate asserts is about the filesystem afterwards, not about the daemon.
func bootWithStagingPath(t *testing.T, dir, stagingPath string) (up bool, logTxt string) {
	t.Helper()
	root := stgRepoRoot(t)
	runDir := filepath.Join(dir, "run")
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		t.Fatal(err)
	}

	bin := filepath.Join(dir, "scd")
	build := exec.Command("go", "build", "-tags", "gate", "-o", bin, "./cmd/scd")
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("G-STG-i: build scd: %v\n%s", err, out)
	}

	keyPath := filepath.Join(dir, "mission.key")
	key := make([]byte, 48)
	for i := range key {
		key[i] = byte(i*13 + 7)
	}
	if err := os.WriteFile(keyPath, key, 0o600); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command(bin,
		"--run-dir", runDir,
		"--provision-staging-dir", stagingPath,
		"--mission-key-file", keyPath,
		"--mission-id", "g-stg-i")
	cmd.Dir = root
	logPath := filepath.Join(dir, "scd.log")
	logf, _ := os.Create(logPath)
	cmd.Stdout, cmd.Stderr = logf, logf
	if err := cmd.Start(); err != nil {
		t.Fatalf("G-STG-i: start scd: %v", err)
	}

	exited := make(chan struct{})
	go func() { _, _ = cmd.Process.Wait(); close(exited) }()

	// Up, or gone. Either is an answer; the sweep has run in both cases, because it sits at the flag-parse
	// boundary ahead of every provisioning step.
	deadline := time.After(30 * time.Second)
poll:
	for {
		a, e1 := os.ReadFile(filepath.Join(runDir, "address"))
		tk, e2 := os.ReadFile(filepath.Join(runDir, "token"))
		if e1 == nil && e2 == nil && len(a) > 0 && len(tk) > 0 {
			up = true
			break poll
		}
		select {
		case <-exited:
			break poll
		case <-deadline:
			break poll
		case <-time.After(100 * time.Millisecond):
		}
	}

	// SIGTERM so main's handler runs the deferred sealed Close — a teardown that removed the staging path
	// would be this same defect one lifecycle stage later, and a SIGKILL would hide it.
	_ = cmd.Process.Signal(syscall.SIGTERM)
	select {
	case <-exited:
	case <-time.After(5 * time.Second):
		_ = cmd.Process.Kill()
		<-exited
	}

	b, _ := os.ReadFile(logPath)
	return up, string(b)
}

func TestG_STG_i_TheBootSweepDoesNotDeleteTheOperatorsStagingPath(t *testing.T) {
	// CASE 1 — an ordinary directory. This is the CONTROL and it is not decoration: it is what stops the
	// symlink case below from being satisfiable by a fix that simply stops sweeping, or that removes the
	// directory in every case. It is also the regression that would brick the appliance silently — an
	// operator whose staging dir has been deleted gets a sqlite error from the ingestion program and no
	// indication that the daemon removed the directory out from under it.
	t.Run("an_ordinary_directory_survives_the_boot", func(t *testing.T) {
		dir := t.TempDir()
		stagingPath := filepath.Join(dir, "staging")
		if err := os.MkdirAll(stagingPath, 0o755); err != nil {
			t.Fatal(err)
		}
		up, logTxt := bootWithStagingPath(t, dir, stagingPath)

		fi, err := os.Lstat(stagingPath)
		if err != nil {
			t.Fatalf("G-STG-i FAILED (24STAGE-P3): scd booted with --provision-staging-dir %s and the "+
				"OPERATOR'S DIRECTORY IS GONE (%v).\n\nThe boot sweep destroys what it was pointed at, and "+
				"nothing bounded it to the CONTENTS of that path. Every subsequent provision/ingest then "+
				"fails permanently — the prover measured \"422 ingest refused (fail-closed): "+
				"sqlite3.OperationalError: unable to open database file\", which blames the ingestion "+
				"program for the daemon's deletion.\n\ndaemon came up: %v\nlog:\n%s", stagingPath, err, up, logTxt)
		}
		if !fi.IsDir() {
			t.Fatalf("G-STG-i FAILED: %s is no longer a directory after the boot (mode %v).", stagingPath, fi.Mode())
		}
	})

	// CASE 2 — the same path, reached through a symlink. This is the measured defect.
	//
	// FIX-AGNOSTIC, deliberately: the product may RESOLVE the link and sweep the real directory's contents,
	// or REFUSE the configuration and say so. The row's own words — "the boot sweep removing the staging
	// directory itself is a configuration refusal, not a success". What it may not do is delete the
	// operator's path and carry on as though the sweep succeeded, which is what a silent unlink plus a nil
	// error amounts to.
	t.Run("a_symlinked_staging_path_survives_the_boot", func(t *testing.T) {
		dir := t.TempDir()
		target := filepath.Join(dir, "real-staging")
		if err := os.MkdirAll(target, 0o755); err != nil {
			t.Fatal(err)
		}
		stagingPath := filepath.Join(dir, "staging-link")
		if err := os.Symlink(target, stagingPath); err != nil {
			t.Skipf("G-STG-i: this filesystem cannot create a symlink (%v)", err)
		}

		// A prior run's plaintext, so a fix that resolves the link has something real to destroy and this
		// case cannot be passed by a product that merely leaves the path alone and does nothing.
		abandoned := filepath.Join(target, "corpus.db")
		if err := os.WriteFile(abandoned, []byte("sqlite pages\x00"+stgCanary+"\x00abandoned"), 0o644); err != nil {
			t.Fatal(err)
		}

		up, logTxt := bootWithStagingPath(t, dir, stagingPath)

		if _, err := os.Lstat(stagingPath); err != nil {
			t.Fatalf("G-STG-i FAILED (24STAGE-P3): scd booted with --provision-staging-dir %s — a SYMLINK — "+
				"and THE OPERATOR'S STAGING PATH IS GONE (%v).\n\nfilepath.Walk's root Lstat sees a non-"+
				"directory, so the LINK is the single artefact the sweep collects; shredFile unlinks it and "+
				"returns nil, so the log.Printf guard never fires and NOTHING IS SAID. It happens at every "+
				"boot. The prover measured exists=false and every subsequent ingest failing permanently.\n\n"+
				"Resolve it or refuse it; deleting it silently is the one answer that is not available.\n\n"+
				"daemon came up: %v\nlog:\n%s", stagingPath, err, up, logTxt)
		}

		// If the daemon came up, the sweep claimed the box was fit to serve a new mission. Then the prior
		// mission's plaintext must not still be sitting behind that path — that is 24STAGE-P1 verbatim, and
		// the link is not a licence to skip it. If the daemon REFUSED to boot, the plaintext surviving is
		// in-contract: a refusal that destroys nothing is honest, and the operator is being told to fix the
		// configuration. What must never coexist is "up, serving, and the prior mission is readable".
		if b, err := os.ReadFile(abandoned); err == nil && strings.Contains(string(b), stgCanary) {
			if up {
				t.Fatalf("G-STG-i FAILED (24STAGE-P1 through a symlink): the daemon came UP with "+
					"--provision-staging-dir %s and a PRIOR mission's plaintext is still readable at %s. "+
					"The sweep was pointed at this mission's staging directory and did not reach it, and the "+
					"box is now serving over the top of it.\n\nlog:\n%s", stagingPath, abandoned, logTxt)
			}
			t.Logf("G-STG-i: the daemon REFUSED to boot over a symlinked staging path and destroyed nothing "+
				"— in-contract (a configuration refusal). The operator's path and their data are both intact.\n%s",
				logTxt)
		}
	})
}
