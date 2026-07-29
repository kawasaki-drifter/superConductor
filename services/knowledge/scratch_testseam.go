package knowledge

import (
	"os"
	"path/filepath"
	"testing"
)

// MakeOrphanScratchForTest creates a REAL RAM scratch and writes `canary` into it, then DISCARDS the
// cleanup func — simulating a mission that crashed before its clean Close/Zeroize could tear the scratch
// down. It is the fixture for G-L23g (24L23-F2). Returns the scratch dir, the canary file path, and ok
// (false when RAM scratch is unavailable, e.g. non-macOS without /dev/shm). Test-only.
func MakeOrphanScratchForTest(t *testing.T, canary []byte) (dir, canaryPath string, ok bool) {
	t.Helper()
	d, cleanup, err := newRAMScratch("orphan-fixture", 32)
	if err != nil {
		return "", "", false
	}
	// Deliberately DO NOT defer cleanup — that is the crash we are simulating. But register a t.Cleanup
	// as a safety net so a FAILING sweep can't leak the fixture out of the test run.
	t.Cleanup(func() {
		if _, statErr := os.Stat(d); statErr == nil {
			if cerr := cleanup(); cerr != nil {
				// A leaked RAM scratch is a plaintext leak that outlives the run, so the safety net says
				// so rather than dropping it (the detach's error is a value now — 24ZERO-P3).
				t.Errorf("orphan-scratch fixture %s could not be torn down: %v", d, cerr)
			}
		}
	})
	cp := filepath.Join(d, "work.db-wal")
	if werr := os.WriteFile(cp, canary, 0o600); werr != nil {
		if cerr := cleanup(); cerr != nil {
			t.Errorf("orphan-scratch fixture %s could not be torn down after a failed write: %v", d, cerr)
		}
		return "", "", false
	}
	return d, cp, true
}
