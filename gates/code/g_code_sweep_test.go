//go:build gate

// G-CODEr — THE BOOT SWEEP REACHES AN ORPHANED CODE MIRROR (24CODE-P3 item 3, C2). Reviewer-authored
// against OPEN-FINDINGS 24CODE-P3, BEFORE any fix exists. CONTRACT.md's own C2 text promises "swept at
// boot, swept by zeroize alongside the compute plaintext root" — `gates/L3.9/CONTRACT.md`'s `§Holes`
// item 2 names `gates/code` as the unit that carries the boot-sweep/zeroize REACH obligation, since
// `services/codeagent` alone has no run-dir to sweep and no main() to wire it from.
//
// This gate needs no HTTP route and no sealed mission: a code session's mirror lives at a FIXED,
// predictable path — codeRootName ("code") under the run dir, `os.MkdirTemp`'s own "mirror-*" prefix
// (cmd/scd/code.go, codeRoot/openWorkspace) — so an orphaned mirror (what a SIGKILLed scd leaves: no
// closeSession ever ran, so Mirror.Close never emptied it) is planted directly on disk, exactly standing
// in for a crashed predecessor. The boot sweep for the COMPUTE root runs unconditionally, before any
// mission is provisioned (cmd/scd/main.go, right after the run dir's MkdirAll) — so this gate boots a
// COLD scd (no -mission-key-file) and needs no hdiutil/RAM scratch, unlike G-CODEs below.
package code

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

const sweepCanary = "G-CODEr-ORPHANED-MIRROR-CANARY"

// sweepRepoRoot is codeRepoRoot's own copy of g_code_test.go's repoRoot: that file is
// `//go:build gate && livegate`, excluded when this file's `gate`-only tag is built alone, so this file
// cannot reference its symbol. Named distinctly to avoid a duplicate-declaration collision on a build
// that includes both (`gate livegate`).
func sweepRepoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("G-CODEr: could not find repo root (no go.mod above the test dir).")
		}
		dir = parent
	}
}

// buildPlainSCD builds the real, unmodified scd binary (no build tags — the production binary, the one
// that actually ships) into dir/scd.
func buildPlainSCD(t *testing.T, dir string) string {
	t.Helper()
	root := sweepRepoRoot(t)
	bin := filepath.Join(dir, "scd")
	build := exec.Command("go", "build", "-o", bin, "./cmd/scd")
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("G-CODEr: build scd: %v\n%s", err, out)
	}
	return bin
}

// bootCold boots bin against runDir with no mission key (the honest cold state — no sealing attempted,
// so no hdiutil/RAM scratch dependency), waits until it is up or has exited, stops it, and returns
// whether it came up.
func bootCold(t *testing.T, bin, runDir string) (up bool) {
	t.Helper()
	cmd := exec.Command(bin, "--run-dir", runDir)
	logf, _ := os.Create(filepath.Join(filepath.Dir(runDir), "scd.log"))
	cmd.Stdout, cmd.Stderr = logf, logf
	if err := cmd.Start(); err != nil {
		t.Fatalf("G-CODEr: start scd: %v", err)
	}
	exited := make(chan struct{})
	go func() { _, _ = cmd.Process.Wait(); close(exited) }()

	deadline := time.After(20 * time.Second)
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

	_ = cmd.Process.Signal(syscall.SIGTERM)
	select {
	case <-exited:
	case <-time.After(5 * time.Second):
		_ = cmd.Process.Kill()
		<-exited
	}
	return up
}

func TestGCoder_BootSweepReachesAnOrphanedMirror(t *testing.T) {
	bin := buildPlainSCD(t, t.TempDir())

	t.Run("an_orphaned_mirror_is_gone_after_a_fresh_boot", func(t *testing.T) {
		dir := t.TempDir()
		runDir := filepath.Join(dir, "run")
		if err := os.MkdirAll(runDir, 0o755); err != nil {
			t.Fatal(err)
		}
		// Exactly what a SIGKILLed scd leaves: openWorkspace's os.MkdirTemp(codeRoot(), "mirror-") never
		// got to its matching closeSession/Mirror.Close, so the directory and its content are still there.
		codeRootDir := filepath.Join(runDir, "code")
		if err := os.MkdirAll(codeRootDir, 0o755); err != nil {
			t.Fatal(err)
		}
		mirrorDir, err := os.MkdirTemp(codeRootDir, "mirror-")
		if err != nil {
			t.Fatalf("G-CODEr: planting the orphaned mirror: %v", err)
		}
		canaryPath := filepath.Join(mirrorDir, "stale_edit.py")
		if err := os.WriteFile(canaryPath, []byte(sweepCanary), 0o644); err != nil {
			t.Fatal(err)
		}

		up := bootCold(t, bin, runDir)

		if b, rerr := os.ReadFile(canaryPath); rerr == nil && strings.Contains(string(b), sweepCanary) {
			t.Fatalf("G-CODEr FAILED (24CODE-P3 item 3): a fresh scd booted against the SAME run dir "+
				"(came up: %v) and a PRIOR session's orphaned mirror at %s is STILL READABLE. main()'s boot "+
				"sweep names knowledge.StagingHalf and knowledge.ComputeHalf but nothing calls "+
				"cryptoshred.Shred (or anything else) over codeRoot() — the mirror root is never named, so "+
				"a crashed session's model-generated edits survive every subsequent boot indefinitely, the "+
				"identical shape CENSUS-TRACKB-SEAL-S1 closed for the compute root.", up, canaryPath)
		}
		t.Logf("G-CODEr: orphaned mirror canary gone after boot (daemon came up: %v)", up)
	})

	// CONTROL — a boot with NO orphaned mirror present must not refuse to boot or error visibly just
	// because codeRoot() is empty or absent. A sweep that panics or log.Fatalf's on an absent/empty
	// root is not an acceptable fix for the row above.
	t.Run("a_boot_with_no_orphaned_mirror_is_unaffected", func(t *testing.T) {
		dir := t.TempDir()
		runDir := filepath.Join(dir, "run")
		if err := os.MkdirAll(runDir, 0o755); err != nil {
			t.Fatal(err)
		}
		if !bootCold(t, bin, runDir) {
			b, _ := os.ReadFile(filepath.Join(dir, "scd.log"))
			t.Fatalf("G-CODEr FAILED: a boot with no orphaned code mirror at all did not come up.\n%s", b)
		}
	})
}
