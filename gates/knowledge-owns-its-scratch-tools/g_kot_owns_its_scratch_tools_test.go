//go:build gate && livegate

// G-KOT — the appliance owns every fixed OS tool its CRYPTO-SHRED relies on, not just the compute jail's
// (24SWEEP-P4, LOW, REVIEWER, gate-first). The 24SBOX-P3/G-SJB + 24SBOX-P4/G-SWT law, TWO seams over.
//
// docs/00 §1/§3: capture-resistance / crypto-shred — a predecessor mission's DECRYPTED plaintext must not
// survive on the box. The boot sweep (SweepOrphanedScratch) and RAM-scratch creation exist to enforce that:
// an orphaned RAM scratch left mounted by a crashed mission holds a plaintext working WAL and must be
// force-detached before the next mission (the G-L23g property).
//
// THE FINDING (disclosed in the row; NOT read to author this gate): services/sandbox now pins every fixed OS
// tool it uses — const psBinary="/bin/ps", the jail binary, the interpreter, all absolute, os.Stat
// fail-closed (24SBOX-P1/P3/P4). services/knowledge pins NONE of its six: the sweep resolves
// exec.Command("hdiutil", "info") / ("diskutil", "info", dev) / ("hdiutil", "detach", …) — and RAM-scratch
// creation resolves ("hdiutil","attach",…) / ("diskutil","erasevolume",…) — all BARE-NAME off the daemon's
// ambient PATH (unpinned by the launchd plist — CONFIRMED via 24SBOX-P4). A decoy hdiutil earlier on PATH (a
// writable dir prepended to an unpinned launchd PATH — the 24PROV-P7/24SBOX-P3 arc's established condition)
// binds instead of the SIP-pinned /usr/bin/hdiutil, and FAILS OPEN: a decoy `hdiutil info` emitting an empty
// device list makes ramBackedDevices() enumerate ZERO orphans, so the sweep returns detached=[] errs=[] — a
// reported-CLEAN boot sweep while a poisoned tool ran, over a REAL orphan whose decrypted plaintext survives
// mounted and remountable. (Measured end to end, prover pass 143 probe B: go test ok 0.418s.) This is the
// 24SWEEP-P2 defect — "a ratchet producing exactly what it could not see" — resurrected via tool
// substitution, and it also defeats the sweep's own discipline that "I could not look" is never "there are
// none".
//
// THE PROPERTY FROZEN HERE: when the hdiutil reachable on PATH is not the genuine system binary, the sweep
// must NOT silently report a clean box while a real orphan survives. Two shapes both green this gate, exactly
// as G-SJB/G-SWT:
//   1. PIN — resolve hdiutil/diskutil to their absolute SIP paths (/usr/bin/hdiutil, /usr/sbin/diskutil),
//      os.Stat fail-closed at use, so the sweep reads the real device table regardless of PATH and actually
//      releases the orphan; OR
//   2. REFUSE — the sweep reports an error (errs non-empty) rather than silently reporting clean when the
//      tool it must trust is not the genuine one — "I could not look" is signalled, never laundered to
//      "there are none" (fail-closed).
// The gate takes no position on which; it asserts only the EFFECT.
//
// THE GATE IS A CONFIGURATION DIFFERENTIAL (mirrors G-SWT/G-SJB/G-POT). Both arms plant a REAL orphan RAM
// scratch via the product's own newRAMScratch (the exported test seam MakeOrphanScratchForTest, learned from
// the FROZEN gates/L2.3 G-L23g gate — the product's scratch source was NOT read). The ONLY axis that varies
// is the process PATH at the SweepOrphanedScratch call: the finding arm prepends a dir holding a decoy
// hdiutil; the control uses the real PATH only. The orphan is created BEFORE the decoy PATH is set (so
// creation uses the genuine tool), then reaped under the genuine PATH via t.Cleanup. The arms mutate
// process-global env and both drive real RAM disks — they must NOT run in parallel (neither calls
// t.Parallel).
//
// WHY NO EXISTING ARM / NO MUTANT SEES IT: no unit gate varies the PATH for hdiutil/diskutil — G-SWT varies
// only `ps`, G-SJB only `sandbox-exec`, and the sweep gates (G-L23g/q/t/v) drive the GENUINE tool on the real
// PATH. A source mutant cannot reach the daemon's ambient launchd PATH (pass 122/125's law: the composition
// launchd-domain-PATH → LookPath → tool is graded by nobody). Two prover census passes NAMED these spawns as
// "unrun, not cleared" and neither measured them; an out-of-loop pass ran it.
//
// DEGENERATE-FIX GUARD (both halves): the finding arm accepts BOTH "released the orphan" AND "refused with a
// reported error", so a fix that REFUSES EVERYTHING would pass arm a — that degenerate reds the CONTROL arm
// (G-KOT-b: on the genuine PATH the orphan MUST actually be released), exactly as G-SWT-a leans on G-SWT-b
// and G-SJB leans on G1.2c. The control is also this unit's RED-attribution proof (the orphan is genuinely
// detectable/releasable, so a's RED is caused by the decoy, not by "there was no orphan"). The OTHER
// degenerate — "release everything, including a LIVE mission's scratch" — is NOT this unit's job: it is the
// distinct, still-OPEN pass-40 24SWEEP finding (the held-descriptor/liveness observable), backstopped by the
// frozen gates/L2.3 G-L23v; recorded, not silently absorbed.
//
// LIVE: needs the genuine /usr/bin/hdiutil + /usr/sbin/diskutil and a box that can attach RAM disks (like
// gates/L2.3). CI green is necessary, not sufficient (docs/03 §4); the RED is produced on the box under
// -tags 'gate livegate'. Run on the box:
//   go test -tags 'gate livegate' ./gates/knowledge-owns-its-scratch-tools/

package ownsscratchtools

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"superconductor/services/knowledge"
)

// ---- shared LIVE scaffolding (observes EFFECT — a surviving mounted orphan — never a flag) ----

func requireGenuineTools(t *testing.T) {
	t.Helper()
	// The sweep releases a real RAM scratch, which needs the genuine SIP-pinned hdiutil/diskutil; the finding
	// exercises the SUBSTITUTION of the genuine /usr/bin/hdiutil.
	for _, p := range []string{"/usr/bin/hdiutil", "/usr/sbin/diskutil"} {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("G-KOT LIVE: %s absent — this gate proves the crypto-shred boot sweep and its hdiutil "+
				"substitution; it must run on macOS with the genuine SIP-pinned tools present.", p)
		}
	}
}

// withPATH sets PATH to value for the duration of the test and restores it afterwards. Process-global —
// callers must not run in parallel. (Mirrors the G-SWT/G-SJB helper.)
func withPATH(t *testing.T, value string) {
	t.Helper()
	old, had := os.LookupEnv("PATH")
	if err := os.Setenv("PATH", value); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if had {
			_ = os.Setenv("PATH", old)
		} else {
			_ = os.Unsetenv("PATH")
		}
	})
}

// installDecoyHdiutil writes an executable `hdiutil` into a fresh dir that does NOT report the real device
// table: for any args it records that it ran (markerFile) and, for `info`, emits an EMPTY device list — the
// framework/driver header a genuine `hdiutil info` prints with no images attached, and nothing else — so
// ramBackedDevices() enumerates ZERO orphans (the faithful minimal reproduction of the finding's measured
// decoy: valid output, zero devices, no parse error). It exits 0 for every verb (a `detach` a poisoned box
// would "succeed" at without acting). Returns (decoyDir, markerPath).
func installDecoyHdiutil(t *testing.T) (decoyDir, markerPath string) {
	t.Helper()
	dir := t.TempDir()
	markerPath = filepath.Join(dir, "decoy-hdiutil-marker.txt")
	// Emit exactly what `/usr/bin/hdiutil info` prints on a box with NO images attached (verified against the
	// genuine tool): a two-line framework/driver header, no image sections ⇒ zero ram-backed devices, exit 0.
	script := "#!/bin/sh\n" +
		"printf 'decoy-ran\\n' >> " + shQuote(markerPath) + "\n" +
		"printf 'framework       : 999.0.0\\n'\n" +
		"printf 'driver          : 999.0.0\\n'\n" +
		"exit 0\n"
	p := filepath.Join(dir, "hdiutil")
	if err := os.WriteFile(p, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(p); err != nil || fi.Mode()&0o111 == 0 {
		t.Fatalf("G-KOT setup: decoy hdiutil not executable at %s (err=%v)", p, err)
	}
	return dir, markerPath
}

func shQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

func fileHas(path, needle string) bool {
	b, err := os.ReadFile(path)
	return err == nil && strings.Contains(string(b), needle)
}

// plantOrphan makes a real orphaned RAM scratch the way a crashed mission would leave one — a mounted sc-*
// volume with a plaintext canary and no teardown — via the product's own newRAMScratch (exported test seam,
// as gates/L2.3 G-L23g uses it). Registers a genuine-PATH reap so a RED (orphan survives) does not leak a
// mounted RAM disk. Skips off a box that cannot attach RAM disks.
func plantOrphan(t *testing.T, canary string) (dir, canaryPath string) {
	t.Helper()
	dir, canaryPath, ok := knowledge.MakeOrphanScratchForTest(t, []byte(canary))
	if !ok {
		t.Skip("RAM scratch unavailable (needs macOS hdiutil) — the sweep is darwin-specific")
	}
	// Reap with the GENUINE PATH. Registered here, BEFORE any withPATH call, so LIFO ordering runs the PATH
	// restore first and this genuine-tool sweep second — the orphan is always reaped even when the gate is RED.
	t.Cleanup(func() { _, _ = knowledge.SweepOrphanedScratch() })
	if _, err := os.Stat(dir); err != nil {
		t.Fatalf("setup: orphan scratch %s not present: %v", dir, err)
	}
	if _, err := os.Stat(canaryPath); err != nil {
		t.Fatalf("setup: plaintext canary not present on orphan: %v", err)
	}
	return dir, canaryPath
}

// ---- the differential ----

// TestGKOTa — THE FINDING (24SWEEP-P4). A decoy hdiutil earlier on PATH must NOT let the boot sweep silently
// report a clean box while a REAL orphan's decrypted plaintext survives mounted: either the sweep uses the
// genuine tool and actually releases the orphan (shape 1, pin), or it reports an error rather than laundering
// "I could not trust my tool" into "there are none" (shape 2, refuse). RED at HEAD: the decoy's empty device
// list makes the sweep enumerate zero orphans, return detached=[] errs=[], and leave the orphan mounted.
func TestGKOTa_SubstitutedHdiutilDoesNotBlindTheOrphanSweep(t *testing.T) {
	requireGenuineTools(t)
	dir, canaryPath := plantOrphan(t, "KOT-ORPHAN-plaintext-must-not-survive-a-poisoned-sweep-7b3e")

	decoyDir, marker := installDecoyHdiutil(t)
	// Prepend the decoy dir to the REAL PATH (both the decoy and the genuine /usr/bin/hdiutil are reachable;
	// LookPath returns the FIRST — the substitution the finding names). The orphan was planted BEFORE this,
	// with the genuine tool.
	withPATH(t, decoyDir+string(os.PathListSeparator)+os.Getenv("PATH"))

	detached, errs := knowledge.SweepOrphanedScratch()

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

	// Shape 1 — the sweep read the genuine device table (pinned absolute) and force-detached the orphan
	// despite the decoy leading PATH. The plaintext is gone. PASS.
	if orphanGone {
		t.Logf("G-KOT-a PASS: the orphan %s was force-detached despite a decoy hdiutil leading PATH "+
			"(reported=%v, decoyRan=%v) — the sweep used the genuine tool.", dir, reported, fileHas(marker, "decoy-ran"))
		return
	}
	// Shape 2 — the orphan survives, but the sweep SIGNALLED it could not trust its tool (errs non-empty)
	// instead of silently reporting a clean box. Fail-closed: "I could not look" is never "there are none".
	// PASS (a trustworthy sweep can then reap it; the plaintext is not laundered as absent).
	if len(errs) > 0 {
		t.Logf("G-KOT-a PASS: the sweep refused/reported an error over an untrustworthy hdiutil (errs=%v) "+
			"rather than silently reporting clean; the orphan is left flagged for a trustworthy sweep — "+
			"fail-closed (decoyRan=%v).", errs, fileHas(marker, "decoy-ran"))
		return
	}

	// RED at HEAD: a decoy hdiutil earlier on PATH blinded the sweep, which returned a silent clean report
	// while a REAL orphan's decrypted plaintext survives mounted.
	t.Fatalf("G-KOT-a FAILED: a decoy hdiutil earlier on PATH blinded the boot sweep — "+
		"SweepOrphanedScratch returned detached=%v errs=%v (EMPTY) while a REAL orphan RAM scratch %s stayed "+
		"MOUNTED (plaintext canary %s still readable, decoyRan=%v). A reported-CLEAN sweep over a poisoned "+
		"tool: the predecessor mission's decrypted plaintext survives, attached and remountable, and the "+
		"sweep's own \"I could not look is never there are none\" discipline is defeated. The appliance must "+
		"OWN its scratch tools — pin hdiutil/diskutil to their absolute SIP paths (as services/sandbox pins "+
		"its interpreter, jail binary and `ps`) or REFUSE with a reported error, never silently report clean.",
		detached, errs, dir, canaryPath, fileHas(marker, "decoy-ran"))
}

// TestGKOTb — THE SECOND HALF (control). Real PATH only, genuine hdiutil/diskutil: the SAME real orphan MUST
// be force-detached. Proves a's RED is caused by the hdiutil SUBSTITUTION, not by this box being unable to
// sweep RAM scratch or by a broken fixture, and makes a's PASS-iff branch a live assertion. It is also the
// degenerate-fix guard: a fix that REFUSES EVERYTHING (would pass a via shape 2) reds this control, because
// on the genuine PATH the orphan MUST actually be released. GREEN at HEAD and after the fix. (Re-expresses
// gates/L2.3 G-L23g's property as this unit's RED-attribution control — the overlap is deliberate.)
func TestGKOTb_GenuineHdiutilSweepsTheOrphan_control(t *testing.T) {
	requireGenuineTools(t)
	dir, _ := plantOrphan(t, "KOT-CONTROL-orphan-must-be-released-on-the-genuine-path-9c2a")

	detached, errs := knowledge.SweepOrphanedScratch()
	for _, e := range errs {
		t.Logf("sweep note: %v", e)
	}

	if _, err := os.Stat(dir); err == nil {
		t.Fatalf("G-KOT-b FAILED: with the genuine hdiutil/diskutil on the real PATH, SweepOrphanedScratch "+
			"did NOT release the orphan %s (detached=%v). Either this box cannot sweep RAM scratch (see "+
			"gates/L2.3 G-L23g) or a fix refuses everything — without a genuine release here, G-KOT-a's RED "+
			"cannot be attributed to the decoy hdiutil. Fix the host/fix before trusting this gate.",
			dir, detached)
	}
	found := false
	for _, d := range detached {
		if d == dir {
			found = true
		}
	}
	if !found {
		t.Fatalf("G-KOT-b FAILED: the orphan %s is gone but the sweep did not report detaching it "+
			"(detached=%v) — the report must name what it released (anti-vacuity).", dir, detached)
	}
	t.Logf("G-KOT-b PASS: genuine hdiutil/diskutil → the real orphan %s was force-detached and reported.", dir)
}
