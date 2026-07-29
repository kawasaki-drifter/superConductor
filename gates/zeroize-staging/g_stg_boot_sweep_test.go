//go:build gate

// G-STG-e — THE BOOT SWEEP, observed on the SHIPPED BINARY. Reviewer-authored 2026-07-29, OPEN-FINDINGS
// 24STAGE-P1 (HIGH, prover pass 37). See CONTRACT.md §3 (caller obligations) and §5 (what is not observed).
//
// From the finding, verbatim: "nothing at boot ever sweeps it — provisionStagingDir occurs in exactly one
// function in the whole product (main.go:83/97/161, provision_ingest.go:30/49), no boot sweep, no Close,
// no zeroize."
//
// So: a mission's corpus promoted onto durable storage by a run that DIED before its reopen survives
// every subsequent restart, indefinitely, on a box whose threat model is capture. This gate is the only
// one in the repo that observes the shipped binary's own staging-dir behaviour: it plants a canary-bearing
// corpus the way a dead prior run would have left one, boots the real scd sealed with the Phase-4 flag
// pair (--provision-staging-dir AND --mission-key-file, the deployment posture the finding is bound to),
// waits for the daemon to be UP, and then reads the staging path back.
//
// It needs hdiutil for the sealed boot (it skips where the sealed reopen gates skip) and `go build`. It
// needs NO model, NO network and NO signed bundle — the boot sweep is not the ingest.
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

func stgRepoRoot(t *testing.T) string {
	t.Helper()
	wd, _ := os.Getwd()
	return filepath.Clean(filepath.Join(wd, "..", ".."))
}

func TestG_STG_e_BootSweepsAbandonedStagingCorpus(t *testing.T) {
	root := stgRepoRoot(t)
	dir := t.TempDir()
	runDir := filepath.Join(dir, "run")
	stagingDir := filepath.Join(dir, "staging")
	for _, d := range []string{runDir, stagingDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	// What the dead prior run left behind: the promoted corpus AND the ingestion program's temp corpus
	// with the -wal that carried 1330792 bytes when the prover measured it (24STAGE-P2). Both are mission
	// plaintext on DURABLE storage; neither is named by any half, and no path in the product touches
	// either after the process that made them is gone.
	planted := map[string]string{
		"corpus.db":             filepath.Join(stagingDir, "corpus.db"),
		"corpus.db.staging-wal": filepath.Join(stagingDir, "corpus.db.staging-wal"),
	}
	for name, p := range planted {
		if err := os.WriteFile(p, []byte("sqlite pages\x00"+stgCanary+"\x00"+name), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	bin := filepath.Join(dir, "scd")
	build := exec.Command("go", "build", "-tags", "gate", "-o", bin, "./cmd/scd")
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("G-STG-e: build scd: %v\n%s", err, out)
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
		"--provision-staging-dir", stagingDir,
		"--mission-key-file", keyPath,
		"--mission-id", "g-stg-e")
	cmd.Dir = root
	logf, _ := os.Create(filepath.Join(dir, "scd.log"))
	cmd.Stdout, cmd.Stderr = logf, logf
	if err := cmd.Start(); err != nil {
		t.Fatalf("G-STG-e: start scd: %v", err)
	}
	// SIGTERM, so main's handler runs the deferred sealed Close — a SIGKILL would bypass exactly the
	// teardown a staging sweep might live in, and the gate would then be measuring its own impatience.
	stop := func() {
		_ = cmd.Process.Signal(syscall.SIGTERM)
		done := make(chan struct{})
		go func() { _, _ = cmd.Process.Wait(); close(done) }()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			_ = cmd.Process.Kill()
			<-done
		}
	}

	up := false
	for i := 0; i < 150; i++ {
		a, e1 := os.ReadFile(filepath.Join(runDir, "address"))
		tk, e2 := os.ReadFile(filepath.Join(runDir, "token"))
		if e1 == nil && e2 == nil && len(a) > 0 && len(tk) > 0 {
			up = true
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if !up {
		b, _ := os.ReadFile(filepath.Join(dir, "scd.log"))
		stop()
		t.Skipf("G-STG-e: the sealed daemon did not come up (needs macOS hdiutil for the RAM scratch), so "+
			"the boot sweep could not be observed:\n%s", b)
	}
	defer stop()

	var survivors []string
	for name, p := range planted {
		if b, err := os.ReadFile(p); err == nil && strings.Contains(string(b), stgCanary) {
			survivors = append(survivors, name)
		}
	}
	if len(survivors) > 0 {
		t.Fatalf("G-STG-e FAILED (24STAGE-P1): scd booted a sealed mission with --provision-staging-dir %s "+
			"and the PRIOR run's mission plaintext is still readable there: %v.\n\nA corpus promoted by a run "+
			"that died before its reopen has no destroyer anywhere in the product: no boot sweep, no Close, "+
			"no zeroize half. It survives every restart, on a box whose threat model is capture with power "+
			"maintained (docs/00 §1). Fix: sweep the staging dir before provisioning — ShredStagingDir, error "+
			"REPORTED, not `_ = `.", stagingDir, survivors)
	}
	t.Logf("G-STG-e PASS: the sealed boot swept %d abandoned staging artefacts from %s.", len(planted), stagingDir)
}
