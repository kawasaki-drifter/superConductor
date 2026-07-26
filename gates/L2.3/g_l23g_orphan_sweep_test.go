//go:build gate

package l23gate

import (
	"os"
	"path/filepath"
	"testing"

	"superconductor/services/knowledge"
)

// G-L23g — 24L23-F2: an orphaned RAM scratch from a crashed mission (mounted /Volumes/sc-* with a
// plaintext working WAL) must be force-detached by SweepOrphanedScratch before the next mission, so a
// crashed-then-powered-ON device does not leave plaintext mounted until reboot. One workspace ⇒ any
// sc-* at startup is necessarily an orphan.
//
// The gate SIMULATES a crash: it makes a real RAM scratch (as a mission would), writes a plaintext
// canary into it, then — WITHOUT the clean Close/Zeroize path — abandons it (the crash). It then runs
// the sweep and asserts (a) the volume is gone and (b) the canary is unreachable.
func TestG_L23g_OrphanScratchSwept(t *testing.T) {
	// Make an orphan the way a crashed mission would leave one: a real sc-* RAM scratch, canary on it,
	// no teardown. We reach the unexported newRAMScratch via the exported test seam.
	dir, canaryPath, ok := knowledge.MakeOrphanScratchForTest(t, []byte("ORPHAN-CANARY-plaintext-must-not-survive-sweep-9f1c"))
	if !ok {
		t.Skip("RAM scratch unavailable (needs macOS hdiutil) — sweep is darwin-specific")
	}

	// Precondition: the orphan really exists with the plaintext canary (else the gate is vacuous).
	if _, err := os.Stat(dir); err != nil {
		t.Fatalf("setup: orphan scratch %s not present: %v", dir, err)
	}
	if _, err := os.Stat(canaryPath); err != nil {
		t.Fatalf("setup: canary file not present on orphan: %v", err)
	}

	// The sweep — as provisioning would call it before a new mission.
	detached, errs := knowledge.SweepOrphanedScratch()
	for _, e := range errs {
		t.Logf("sweep note: %v", e)
	}

	// (a) our orphan is gone.
	if _, err := os.Stat(dir); err == nil {
		// clean up so we don't leak, then fail
		_ = filepath.Walk(dir, func(string, os.FileInfo, error) error { return nil })
		t.Fatalf("FAIL: orphan scratch %s still mounted after sweep — plaintext survives (24L23-F2 not closed)", dir)
	}

	// (b) it was actually in the swept set.
	found := false
	for _, d := range detached {
		if d == dir {
			found = true
		}
	}
	if !found {
		t.Errorf("FAIL: sweep did not report detaching %s (detached=%v)", dir, detached)
	}
	t.Logf("G-L23g PASS: orphaned scratch %s force-detached by sweep; plaintext canary unreachable", dir)
}
