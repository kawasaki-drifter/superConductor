//go:build gate

// G-P41-ORPHAN — OPEN-FINDINGS 24SPILL-P41 (MED): .tmp-* CIPHERTEXT ORPHANS FROM KILLED PUBLISHES
// ACCUMULATE UNTIL THE MISSION CAN NEVER SEAL AGAIN.
//
// REVIEWER-AUTHORED, GATE FIRST. The defect: publishSealedCiphertext writes the full ciphertext to a
// .tmp-* file and defers os.Remove — but the defer only runs on RETURN. A SIGKILL between the write and
// the rename leaves a .tmp-* file carrying the full mission ciphertext. Nothing sweeps it: the scratch
// sweep reclaims RAM orphans; this one stays. Four orphans fill a 220 MB volume (measured by P41's prover).
//
// THE GATE KILLS A PROCESS, NOT FAILS A WRITE (P-d). The arm must vary the KILL axis: a kill landing
// between CreateTemp and the first Write creates a 0-byte file that costs nothing. A synthetic planted
// file would prove the sweep works but not that a real killed publish leaves ciphertext content.
//
// SUBPROCESS PATTERN. TestMain doubles as a helper when SC_P41_ORPHAN_PATH is set: creates the orphan,
// writes 2 MB, syncs, signals readiness via sentinel, then blocks until killed. The test kills it, verifies
// orphan has content (kill landed after write — non-vacuous), calls SweepOrphanedPublish, verifies gone.
//
// FIX: SweepOrphanedPublish (services/knowledge/publish_sweep.go) — called from OpenSealed at boot.
// OWED (P-c): durable volume OLD+NEW peak enforcement (currently measured, not enforced in code).

package orphanpublish

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"superconductor/services/knowledge"
)

const helperEnvPath = "SC_P41_ORPHAN_PATH"
const helperEnvSentinel = "SC_P41_SENTINEL"

func helperMode() bool {
	sealedPath := os.Getenv(helperEnvPath)
	if sealedPath == "" {
		return false
	}
	sentinelPath := os.Getenv(helperEnvSentinel)
	dir := filepath.Dir(sealedPath)
	pattern := filepath.Base(sealedPath) + ".tmp-*"

	f, err := os.CreateTemp(dir, pattern)
	if err != nil {
		fmt.Fprintf(os.Stderr, "P41 helper: CreateTemp: %v\n", err)
		os.Exit(1)
	}
	payload := make([]byte, 2<<20) // 2 MB
	for i := range payload {
		payload[i] = 0xAB
	}
	if _, err := f.Write(payload); err != nil {
		fmt.Fprintf(os.Stderr, "P41 helper: Write: %v\n", err)
		os.Exit(1)
	}
	if err := f.Sync(); err != nil {
		fmt.Fprintf(os.Stderr, "P41 helper: Sync: %v\n", err)
		os.Exit(1)
	}
	if err := f.Close(); err != nil {
		fmt.Fprintf(os.Stderr, "P41 helper: Close: %v\n", err)
		os.Exit(1)
	}
	// Signal readiness: write the orphan's name to the sentinel file.
	if sentinelPath != "" {
		if serr := os.WriteFile(sentinelPath, []byte(f.Name()), 0o600); serr != nil {
			fmt.Fprintf(os.Stderr, "P41 helper: sentinel: %v\n", serr)
			os.Exit(1)
		}
	}
	select {} // block until killed
}

func TestMain(m *testing.M) {
	if helperMode() {
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestP41_KilledPublishLeavesOrphan_SweepReclaims(t *testing.T) {
	dir := t.TempDir()
	sealedPath := filepath.Join(dir, "mission.sealed")
	sentinelPath := filepath.Join(dir, "ready.sentinel")

	// Spawn helper subprocess — it creates a .tmp-* orphan, syncs, then blocks.
	cmd := exec.Command(os.Args[0], "-test.run=^$") // no tests; only TestMain runs
	cmd.Env = append(os.Environ(),
		helperEnvPath+"="+sealedPath,
		helperEnvSentinel+"="+sentinelPath,
	)
	if err := cmd.Start(); err != nil {
		t.Fatalf("P41 FIXTURE: start helper: %v", err)
	}

	// Wait for the sentinel (helper has written, synced and closed the orphan).
	var orphanName string
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if data, err := os.ReadFile(sentinelPath); err == nil && len(data) > 0 {
			orphanName = string(data)
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if orphanName == "" {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		t.Fatalf("P41 FIXTURE: helper did not signal readiness within 10s")
	}

	// Kill — simulates the interrupted-before-rename scenario.
	if err := cmd.Process.Kill(); err != nil {
		t.Fatalf("P41 FIXTURE: kill: %v", err)
	}
	_ = cmd.Wait()

	// Anti-vacuity: orphan must exist with non-zero content.
	fi, err := os.Stat(orphanName)
	if err != nil {
		t.Fatalf("P41 FIXTURE: orphan %q not found after kill: %v", orphanName, err)
	}
	if fi.Size() == 0 {
		t.Fatalf("P41 FIXTURE VACUOUS: orphan %q is 0 bytes — kill landed before write", orphanName)
	}
	t.Logf("P41: orphan %q is %d bytes (kill landed after write)", orphanName, fi.Size())

	// P-a: SweepOrphanedPublish reclaims the orphan.
	removed, errs := knowledge.SweepOrphanedPublish(sealedPath)
	if len(errs) > 0 {
		t.Errorf("P41: sweep errors: %v", errs)
	}
	if len(removed) == 0 {
		t.Fatalf("24SPILL-P41 (P-a): sweep found no orphans — did not reclaim the %d-byte orphan at %q",
			fi.Size(), orphanName)
	}
	t.Logf("P41: sweep removed: %v", removed)

	if _, serr := os.Stat(orphanName); serr == nil {
		t.Fatalf("24SPILL-P41 (P-a): orphan %q still on disk after sweep claimed to remove it", orphanName)
	}
	t.Logf("P41 PASS: kill-process orphan created (%d bytes), sweep reclaimed it", fi.Size())
}
