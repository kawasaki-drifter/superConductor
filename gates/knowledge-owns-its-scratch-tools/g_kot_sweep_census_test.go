//go:build gate && livegate

// G-KOT sweep-census arms — closing the "one-spawn gate for a six-spawn fix" residual (24SWEEP-P5, LOW,
// REVIEWER, gate-first). Detail: AUDIT-FINDINGS-2026-08-13-PROVER145.md.
//
// THE RESIDUAL (disclosed in the 24SWEEP-P5 row; product source NOT read to author these arms): the frozen
// G-KOT arms a/b substitution-test exactly ONE of the sweep's three privileged spawns — hdiutil `info`
// (scratch_sweep_darwin.go). The prover MEASURED that reverting the sweep's `diskutil info` pin or the
// creation half's `hdiutil attach` pin leaves G-KOT GREEN (blind), because arm a's TOTAL decoy hdiutil emits
// an empty `info` list and the sweep short-circuits BEFORE it ever reaches the `diskutil info` ownership test
// or the `hdiutil detach` release. So "the appliance owns EVERY fixed OS tool its crypto-shred relies on"
// (the CONTRACT's stated property) is observed only for one tool; a future edit reverting the diskutil or
// detach pin is a SILENT GREEN — the exact tool-substitution class 24SWEEP-P4 was raised against.
//
// WHAT THESE TWO ARMS ADD: substitution coverage for the OTHER TWO sweep-side spawns, so the whole boot sweep
// (info + diskutil-info + detach) is substitution-gated rather than just the enumeration. They are the same
// configuration differential as G-KOT-a/b — a REAL orphan planted with the genuine tools, then ONE tool
// substituted on PATH across the SweepOrphanedScratch call — but each keeps hdiutil `info` GENUINE so the
// orphan is actually enumerated and the sweep REACHES the later spawn under test.
//
//   - TestGKOTc — decoy `diskutil` (the ownership test at the sweep's :184). Genuine hdiutil (orphan
//     enumerated), decoy diskutil earlier on PATH. PASS iff the orphan is released (pin ⇒ genuine diskutil)
//     OR the sweep reports an error (refuse) — never a silent clean report while the orphan survives.
//   - TestGKOTd — decoy `hdiutil detach` (the release at the sweep's :242). A decoy hdiutil that passes
//     `info` THROUGH to the genuine /usr/bin/hdiutil (orphan enumerated) but NO-OPS `detach` (exit 0 without
//     acting). PASS iff released (pin ⇒ genuine detach) OR error reported.
//
// GREEN at HEAD (every sweep tool pinned absolute ⇒ the decoy is never bound ⇒ the orphan is released). The
// certifying mutants at acceptance revert the sweep's diskutil / hdiutil pins one at a time. The creation half
// (ramscratch_darwin.go hdiutil attach / diskutil erasevolume / hdiutil detach -force) is NOT reachable
// through the exported surface — MakeOrphanScratchForTest plants with the genuine tool before any decoy PATH,
// and scratchIsRAMBacked is unexported — so it stays pin-only pending a builder-authored creation-under-PATH
// seam (recorded in CONTRACT.md and REVIEW-r115).
//
// Process-global env mutation, real RAM disks: NOT parallel (no t.Parallel). Shared helpers (requireGenuineTools,
// withPATH, plantOrphan, fileHas, shQuote) live in g_kot_owns_its_scratch_tools_test.go, same package.

package ownsscratchtools

import (
	"os"
	"path/filepath"
	"testing"

	"superconductor/services/knowledge"
)

// installDecoyDiskutil writes an executable `diskutil` into a fresh dir that FAILS OPEN for the sweep's
// ownership test: for any verb it records that it ran and exits 0 emitting a `diskutil info`-shaped body that
// describes a device the sweep must NOT treat as a sweepable sc-* orphan (empty Volume Name, a non-sc mount
// point, not read-only-media) — the faithful shape of a decoy that makes the ownership check skip a real
// orphan. Returns (decoyDir, markerPath). NOTE: the exact fields the sweep keys on are tuned to reproduce a
// silent skip at acceptance (fixture tuning, like arm a's verified-empty `hdiutil info` body); the ASSERTION
// stays pure-effect (released OR errored) and is not shaped to the impl.
func installDecoyDiskutil(t *testing.T) (decoyDir, markerPath string) {
	t.Helper()
	dir := t.TempDir()
	markerPath = filepath.Join(dir, "decoy-diskutil-marker.txt")
	script := "#!/bin/sh\n" +
		"printf 'decoy-diskutil-ran %s\\n' \"$*\" >> " + shQuote(markerPath) + "\n" +
		// A benign, non-orphan-looking device description. Whatever the sweep's ownership predicate is, this is
		// a device it should decline to sweep — so a decoy bound here fails OPEN (leaves the orphan). Tuned at
		// acceptance to the field the predicate reads; exit 0 either way.
		"printf '   Device Identifier:         disk99\\n'\n" +
		"printf '   Volume Name:               \\n'\n" +
		"printf '   Mounted:                   No\\n'\n" +
		"printf '   Read-Only Media:           No\\n'\n" +
		"printf '   Device Location:           Internal\\n'\n" +
		"exit 0\n"
	p := filepath.Join(dir, "diskutil")
	if err := os.WriteFile(p, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(p); err != nil || fi.Mode()&0o111 == 0 {
		t.Fatalf("G-KOT setup: decoy diskutil not executable at %s (err=%v)", p, err)
	}
	return dir, markerPath
}

// installDecoyDetachHdiutil writes an executable `hdiutil` that passes `info` THROUGH to the genuine
// /usr/bin/hdiutil (so the orphan is really enumerated) but treats `detach` as a NO-OP that exits 0 without
// releasing anything — a decoy that "succeeds" at the release a poisoned box would report clean. Returns
// (decoyDir, markerPath).
func installDecoyDetachHdiutil(t *testing.T) (decoyDir, markerPath string) {
	t.Helper()
	dir := t.TempDir()
	markerPath = filepath.Join(dir, "decoy-detach-marker.txt")
	script := "#!/bin/sh\n" +
		"case \"$1\" in\n" +
		"  detach)\n" +
		"    printf 'decoy-detach-ran %s\\n' \"$*\" >> " + shQuote(markerPath) + "\n" +
		"    exit 0 ;;\n" +
		"  *)\n" +
		"    exec /usr/bin/hdiutil \"$@\" ;;\n" +
		"esac\n"
	p := filepath.Join(dir, "hdiutil")
	if err := os.WriteFile(p, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(p); err != nil || fi.Mode()&0o111 == 0 {
		t.Fatalf("G-KOT setup: decoy detach-hdiutil not executable at %s (err=%v)", p, err)
	}
	return dir, markerPath
}

// assertReleasedOrRefused is the shared pure-effect assertion for the census arms (same shape as G-KOT-a).
// PASS iff the orphan is gone (shape 1, pin) OR the sweep reported an error (shape 2, refuse). RED iff the
// orphan survives mounted while the sweep returned a silent clean report (errs empty).
func assertReleasedOrRefused(t *testing.T, arm, dir, canaryPath, marker string, detached []string, errs []error) {
	t.Helper()
	orphanGone := false
	if _, err := os.Stat(dir); err != nil {
		orphanGone = true
	}
	reported := false
	for _, d := range detached {
		if d == dir {
			reported = true
		}
	}
	if orphanGone {
		t.Logf("%s PASS: the orphan %s was force-detached despite the decoy leading PATH "+
			"(reported=%v, decoyRan=%v) — the sweep used the genuine tool.", arm, dir, reported, fileHas(marker, "decoy"))
		return
	}
	if len(errs) > 0 {
		t.Logf("%s PASS: the sweep refused/reported an error over an untrustworthy tool (errs=%v) rather than "+
			"silently reporting clean (decoyRan=%v).", arm, errs, fileHas(marker, "decoy"))
		return
	}
	t.Fatalf("%s FAILED: a decoy tool earlier on PATH blinded the boot sweep — SweepOrphanedScratch returned "+
		"detached=%v errs=%v (no error) while a REAL orphan RAM scratch %s stayed MOUNTED (plaintext canary %s "+
		"still readable, decoyRan=%v). The appliance must OWN every fixed OS tool the sweep uses — pin "+
		"hdiutil/diskutil absolute (as services/sandbox pins its interpreter, jail binary and `ps`) or REFUSE "+
		"with a reported error, never silently report clean.", arm, detached, errs, dir, canaryPath,
		fileHas(marker, "decoy"))
}

// TestGKOTc — the sweep's `diskutil info` ownership test (24SWEEP-P5). Genuine hdiutil enumerates the orphan;
// a decoy diskutil earlier on PATH must not let the sweep silently skip it. GREEN at HEAD (diskutil pinned).
// Certifying mutant at acceptance: revert the sweep's diskutilBinary pin → decoy binds → orphan skipped.
func TestGKOTc_SubstitutedDiskutilDoesNotBlindTheOwnershipTest(t *testing.T) {
	requireGenuineTools(t)
	dir, canaryPath := plantOrphan(t, "KOT-C-orphan-diskutil-substitution-must-not-skip-a-real-orphan-4d1f")

	decoyDir, marker := installDecoyDiskutil(t)
	withPATH(t, decoyDir+string(os.PathListSeparator)+os.Getenv("PATH"))

	detached, errs := knowledge.SweepOrphanedScratch()
	assertReleasedOrRefused(t, "G-KOT-c", dir, canaryPath, marker, detached, errs)
}

// TestGKOTd — the sweep's `hdiutil detach` release (24SWEEP-P5). Genuine hdiutil `info` (via passthrough)
// enumerates the orphan; a decoy `hdiutil detach` that exits 0 without acting must not let the sweep report a
// clean release while the orphan survives. GREEN at HEAD (hdiutil pinned for detach too). Certifying mutant at
// acceptance: revert the sweep's hdiutil pin at the detach call → decoy binds → orphan survives, no error.
func TestGKOTd_SubstitutedDetachDoesNotFakeTheRelease(t *testing.T) {
	requireGenuineTools(t)
	dir, canaryPath := plantOrphan(t, "KOT-D-orphan-detach-substitution-must-not-fake-the-release-8a6c")

	decoyDir, marker := installDecoyDetachHdiutil(t)
	withPATH(t, decoyDir+string(os.PathListSeparator)+os.Getenv("PATH"))

	detached, errs := knowledge.SweepOrphanedScratch()
	assertReleasedOrRefused(t, "G-KOT-d", dir, canaryPath, marker, detached, errs)
}
