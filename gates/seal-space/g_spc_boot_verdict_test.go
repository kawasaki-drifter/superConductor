//go:build gate

// G-SPC-b — OPEN-FINDINGS 24SPILL-P39, THE DELIVERY. A VERDICT COMPOSED IS NOT A VERDICT PUBLISHED.
//
// REVIEWER-AUTHORED, GATE FIRST. RED at HEAD. CONTRACT.md §2 P2, §3.5, §3.6.
//
// ⭐ cmd/scd/main.go:417 IS `defer func() { _ = sealed.Close() }()`. Six rounds of sentence-craft go into
// that return value on purpose — 24SPILL-P24's commitment, -P25's record checkpoint, -P27's generation,
// -P28's corpus attestation, -P36's image certification, -P37's checkpoint report, every one of them joined
// rather than returned early SO THAT THE OPERATOR IS TOLD ALL OF IT — and every one of them goes to `_`.
// Measured by prover pass 107 on the built binary: provisioned, served, SIGTERM with the volume full, NOT
// ONE LINE ON STDERR, EXIT CODE 0.
//
// ⚠️ THIS IS NOT 24OPLOG-P1. That row is a channel wired to /dev/null behind log.Printf. This is upstream
// of any channel: nothing is put into one at all, and fixing -P1 leaves this silent.
//
// ⭐ THE FAILING WRITE HERE IS AN IMMUTABLE ARTEFACT (chflags uchg), NOT A FULL VOLUME, AND THAT IS A
// DELIBERATE REVIEWER DECISION (CONTRACT.md §4). This arm's subject is the DELIVERY OF A VERDICT, not the
// ENOSPC route — G-SPC-a drives that. uchg makes the O_TRUNC open fail with EPERM, so the artefact is NOT
// destroyed, which ISOLATES §2 P2 from §2 P1: this arm reds on SILENCE ALONE and cannot be greened by a fix
// that only saves the mission. A boot-level ENOSPC arm would additionally need the mission to GROW between
// boots, and the only production writers of a record row are the three verbs — the same wall
// gates/seal-checkpoint §5 hit when it had to decline a delivery arm.
//
// ⭐ AND NO WORDING IS FROZEN. What is asserted is that the box SAID SOMETHING IT DOES NOT SAY AT A CLEAN
// SHUTDOWN — a normalised line-set differential against two honest shutdowns of the same run directory —
// and that its exit status is not 0. Two independent assertions, because a fix that prints and exits 0 is
// still invisible to a supervisor, and a fix that exits non-zero and prints nothing tells nobody why.

package sealspace

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
	"unicode"
)

const (
	// bootBudget is how long a boot has to publish .run/address before this arm calls it "did not serve".
	// Generous: the first boot of a sealed mission mounts a RAM scratch via hdiutil.
	bootBudget = 45 * time.Second
	// stopBudget is how long a SIGTERM'd scd has to seal and exit.
	stopBudget = 60 * time.Second
	// buildBudget bounds `go build ./cmd/scd`.
	buildBudget = 5 * time.Minute
)

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("G-SPC-b: cwd: %v", err)
	}
	for {
		if _, serr := os.Stat(filepath.Join(dir, "go.mod")); serr == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("G-SPC-b: no go.mod above %s", dir)
		}
		dir = parent
	}
}

// buildSCD builds the real daemon. No gate build tag: this arm needs the product's own boot and shutdown
// path, not the fixture engine — it never calls a verb.
func buildSCD(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "scd")
	cmd := exec.Command("go", "build", "-o", bin, "./cmd/scd")
	cmd.Dir = repoRoot(t)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	if err := cmd.Start(); err != nil {
		t.Fatalf("G-SPC-b: start `go build ./cmd/scd`: %v", err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("G-SPC-b: `go build ./cmd/scd` failed: %v\n%s", err, out.String())
		}
	case <-time.After(buildBudget):
		_ = cmd.Process.Kill()
		t.Fatalf("G-SPC-b: `go build ./cmd/scd` exceeded %s", buildBudget)
	}
	return bin
}

// shutdown is what ONE boot of scd did, and the two fields that matter are the ones nothing in the loop has
// ever looked at: what it said on the way out, and what it exited with.
type shutdown struct {
	served bool
	exit   int
	log    string
	note   string
}

// bootOnce starts scd with the operator's own sealed-mission invocation, waits for it to publish its
// address, SIGTERMs it, and reaps it. The seal happens at that shutdown and nowhere else, which is why this
// arm exists at the binary at all.
//
// The stale-address trap is closed here rather than in the arm: the address file survives a previous boot,
// so it is REMOVED before the process starts. An assertion that read a previous boot's address would report
// "served" over a box that had refused.
func bootOnce(t *testing.T, bin, runDir, keyFile, missionID, stage string) shutdown {
	t.Helper()
	addrPath := filepath.Join(runDir, "address")
	if err := os.Remove(addrPath); err != nil && !os.IsNotExist(err) {
		t.Fatalf("G-SPC-b: clearing stale %s: %v", addrPath, err)
	}

	cmd := exec.Command(bin, //#nosec G204 -- the binary this test just built
		"-run-dir", runDir,
		"-mission-key-file", keyFile,
		"-mission-id", missionID,
	)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	if err := cmd.Start(); err != nil {
		t.Fatalf("G-SPC-b: start scd for %s: %v", stage, err)
	}
	waited := make(chan error, 1)
	go func() { waited <- cmd.Wait() }()

	deadline := time.Now().Add(bootBudget)
	for {
		if b, rerr := os.ReadFile(addrPath); rerr == nil && strings.TrimSpace(string(b)) != "" {
			_ = cmd.Process.Signal(syscall.SIGTERM)
			select {
			case <-waited:
			case <-time.After(stopBudget):
				_ = cmd.Process.Kill()
				<-waited
				t.Fatalf("G-SPC-b FAILED at %s: scd did not exit within %s of SIGTERM. An appliance that "+
					"cannot shut down has not sealed and has not shredded.\n%s", stage, stopBudget, out.String())
			}
			code := -1
			if cmd.ProcessState != nil {
				code = cmd.ProcessState.ExitCode()
			}
			return shutdown{served: true, exit: code, log: out.String()}
		}
		select {
		case werr := <-waited:
			note := "exited before serving"
			if werr != nil {
				note = werr.Error()
			}
			return shutdown{note: note, log: out.String()}
		default:
		}
		if time.Now().After(deadline) {
			_ = cmd.Process.Kill()
			<-waited
			return shutdown{note: "still running but never published an address within " + bootBudget.String(),
				log: out.String()}
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// normalise replaces every digit with '0' so that timestamps, ports and pids — which differ between two
// identical boots — do not read as "the box said something new". It is deliberately crude: a shutdown
// verdict is not a number.
func normalise(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsDigit(r) {
			return '0'
		}
		return r
	}, s)
}

func lineSet(s string) map[string]bool {
	out := map[string]bool{}
	for _, ln := range strings.Split(normalise(s), "\n") {
		ln = strings.TrimSpace(ln)
		if ln != "" {
			out[ln] = true
		}
	}
	return out
}

// linesNotIn is what this boot said that the quiet ones did not.
func linesNotIn(s string, known ...map[string]bool) []string {
	var novel []string
	for ln := range lineSet(s) {
		seen := false
		for _, k := range known {
			if k[ln] {
				seen = true
			}
		}
		if !seen {
			novel = append(novel, ln)
		}
	}
	return novel
}

func TestGSpcB_TheBoxDoesNotExitZeroWithoutAWord(t *testing.T) {
	bin := buildSCD(t)
	work := t.TempDir()
	runDir := filepath.Join(work, "run")
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		t.Fatalf("G-SPC-b: run dir: %v", err)
	}
	keyFile := filepath.Join(work, "mission.key")
	if err := os.WriteFile(keyFile, []byte("SC-24SPILL-P39-operator-key-material"), 0o600); err != nil {
		t.Fatalf("G-SPC-b: mission key material: %v", err)
	}
	const missionID = "g-spc-b"
	storePath := filepath.Join(runDir, "store.db")

	// ---- BOOT 1: a genuine first provision. THE ANTI-VACUITY, and it is checked first. ----
	b1 := bootOnce(t, bin, runDir, keyFile, missionID, "boot 1 (provision)")
	if !b1.served {
		t.Fatalf("G-SPC-b SETUP FAILED: boot 1 — a genuine first provision at an empty run dir — did not come "+
			"up serving (%s).\n%s", b1.note, b1.log)
	}
	st, serr := os.Stat(storePath)
	if serr != nil || st.Size() == 0 {
		t.Fatalf("G-SPC-b SETUP FAILED: boot 1's clean shutdown left no sealed store at %s (%v).\n%s",
			storePath, serr, b1.log)
	}
	sealedSize := st.Size()
	t.Logf("BOOT 1: served, sealed %d B, exit %d.", sealedSize, b1.exit)

	// ---- BOOTS 2 AND 3: two honest reopens. §2 P2's SECOND DIRECTION — a clean shutdown exits 0 and says
	// nothing it did not say last time. Without this half, "report at every shutdown" would pass. ----
	b2 := bootOnce(t, bin, runDir, keyFile, missionID, "boot 2 (honest)")
	if !b2.served {
		t.Fatalf("G-SPC-b SETUP FAILED: boot 2 — an untouched reopen of a mission this binary sealed itself — "+
			"did not come up serving (%s).\n%s", b2.note, b2.log)
	}
	b3 := bootOnce(t, bin, runDir, keyFile, missionID, "boot 3 (honest)")
	if !b3.served {
		t.Fatalf("G-SPC-b SETUP FAILED: boot 3 did not come up serving (%s).\n%s", b3.note, b3.log)
	}
	for _, b := range []struct {
		name string
		s    shutdown
	}{{"boot 2", b2}, {"boot 3", b3}} {
		if b.s.exit != 0 {
			t.Fatalf("G-SPC-b FAILED (§2 P2, second direction): %s is an HONEST shutdown of a mission with "+
				"nothing wrong with it, and it exited %d.\n\n"+
				"An appliance that exits non-zero at every shutdown has told its supervisor nothing, and under "+
				"launchd KeepAlive it has told it something false. This half is what makes the other half mean "+
				"anything.\n%s", b.name, b.s.exit, b.s.log)
		}
	}
	quiet2, quiet3 := lineSet(b2.log), lineSet(b3.log)
	if novel := linesNotIn(b3.log, quiet2); len(novel) > 0 {
		t.Fatalf("G-SPC-b SETUP FAILED: two identical honest shutdowns of the same run directory do not say "+
			"the same things, so a line-set differential cannot tell \"the box reported a failure\" from "+
			"\"the box is chatty\". Novel in boot 3:\n  %s\n\nboot 2:\n%s\nboot 3:\n%s",
			strings.Join(novel, "\n  "), b2.log, b3.log)
	}
	t.Logf("BOOTS 2 AND 3: served, exit 0, and say the same things. That is what a quiet shutdown looks like.")

	// ---- BOOT 4: the seal cannot write. The artefact is made IMMUTABLE, so the O_TRUNC open fails with
	// EPERM and the mission is NOT destroyed — this arm is about the VERDICT, not the destruction. ----
	if o, ferr := exec.Command("chflags", "uchg", storePath).CombinedOutput(); ferr != nil { //#nosec G204
		t.Fatalf("G-SPC-b SETUP FAILED: chflags uchg %s: %v: %s — without a write that fails there is no "+
			"shutdown verdict to deliver, and this arm would report the product sound.", storePath, ferr, o)
	}
	t.Cleanup(func() {
		if o, ferr := exec.Command("chflags", "nouchg", storePath).CombinedOutput(); ferr != nil { //#nosec G204
			t.Logf("FIXTURE CLEANUP: chflags nouchg %s: %v: %s", storePath, ferr, o)
		}
	})
	if werr := os.WriteFile(storePath, []byte("precondition"), 0o600); werr == nil {
		t.Fatalf("G-SPC-b SETUP FAILED: %s is still writable after chflags uchg, so the seal at boot 4 would "+
			"succeed and this arm would assert nothing.", storePath)
	}

	b4 := bootOnce(t, bin, runDir, keyFile, missionID, "boot 4 (the seal cannot write)")
	if !b4.served {
		t.Fatalf("G-SPC-b SETUP FAILED: boot 4 did not come up serving (%s). The artefact is only immutable, "+
			"not unreadable — this boot must reach a shutdown for the arm to observe one.\n%s", b4.note, b4.log)
	}
	novel := linesNotIn(b4.log, quiet2, quiet3)
	t.Logf("BOOT 4: exit %d; %d line(s) it did not say at a clean shutdown: %v", b4.exit, len(novel), novel)

	// §2 P2, the stderr half.
	if len(novel) == 0 {
		t.Fatalf("G-SPC-b FAILED (§2 P2): THE SEAL FAILED AND THE BOX SAID NOTHING IT DOES NOT SAY WHEN "+
			"EVERYTHING WORKED.\n\n"+
			"⭐ cmd/scd/main.go:417 IS `defer func() { _ = sealed.Close() }()`. Every sentence 24SPILL-P24, "+
			"-P25, -P27, -P28, -P36 and -P37 spent six rounds composing — joined rather than returned early "+
			"SO THAT THE OPERATOR IS TOLD ALL OF IT — goes to `_`.\n\n"+
			"docs/00 §3: \"The system reports its own truth.\" A shutdown that did not seal is a fact about "+
			"this mission that only this process knows, and it is discarded at the last line of main.\n\n"+
			"⚠️ AND IT IS NOT 24OPLOG-P1: that row is a channel wired to /dev/null; this is upstream of any "+
			"channel. Fixing -P1 leaves this silent.\n\n"+
			"boot 4's whole output:\n%s", b4.log)
	}

	// §2 P2, the exit-status half — asserted INDEPENDENTLY, because a fix that prints and exits 0 is
	// invisible to the supervisor that reaps this process (CONTRACT.md §3.6).
	if b4.exit == 0 {
		t.Fatalf("G-SPC-b FAILED (§2 P2, 24SPILL-P39 (P-c)): THE SEAL FAILED AND THE BOX EXITED 0.\n\n"+
			"  boot 2 (honest): exit %d\n  boot 3 (honest): exit %d\n  boot 4 (seal refused): exit %d\n\n"+
			"An appliance whose shutdown could not seal is indistinguishable, to superd under launchd "+
			"KeepAlive and to any operator who did not happen to be reading the log, from one that sealed "+
			"cleanly. docs/00 §3.\n\nwhat it did say:\n  %s",
			b2.exit, b3.exit, b4.exit, strings.Join(novel, "\n  "))
	}

	// AND THE ARTEFACT IS UNHARMED, which is what makes this arm's red attributable to the SILENCE and not
	// to a destruction. EPERM, not ENOSPC — G-SPC-a is the arm about the destruction.
	if after, aerr := os.Stat(storePath); aerr != nil || after.Size() != sealedSize {
		t.Logf("NOTE: the immutable artefact changed size (%v); G-SPC-a is the arm that grades that.", aerr)
	}
}
