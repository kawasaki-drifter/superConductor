//go:build gate

// G-L23q / G-L23r / G-L23s — A SCRATCH TEARDOWN IS COMPLETE ONLY WHEN THE DEVICE IS RELEASED.
// Reviewer-authored 2026-07-29 to close OPEN-FINDINGS `24SWEEP-P1` (HIGH, prover pass 36). Reopens
// gates/L2.3 — see the CONTRACT change log for the recorded reason.
//
// THE FINDING, measured by the prover on real hardware: `SweepOrphanedScratch` runs
// `diskutil unmount force` under a comment claiming it *"detaches the underlying RAM disk image too"*.
// It does not. The sweep returned `detached=[/Volumes/sc-pv36probe-aa11] errs=[]`, the mount point was
// gone — and the device was still attached, still HFS+, and an UNPRIVILEGED `diskutil mount` brought the
// prior mission's decrypted plaintext straight back. The operator then fires zeroize, gets
// `200 {"zeroized":true}`, and the box still holds the mission.
//
// WHY EVERY EXISTING OBSERVER MISSED IT — this is the whole lesson and it is not about one wrong verb:
// `os.Stat(/Volumes/…)` was the "gone" oracle in THREE places at once — G-L23g's assertion, the product's
// `SealedStore.ShredHalf().Gone`, and the fixture's own cleanup net — and `diskutil unmount` satisfies all
// three while doing half the job. One proxy, three observers, no mutant between them (`docs/06` §0). So
// these gates observe the DEVICE, which is the thing that actually holds the bytes.
//
// ALREADY IN THE WILD when the finding was filed: 345 unmounted-but-attached `ram://` images, ~34 GB
// nominal, including G-L23g's own canary written 2026-07-26 and still readable three days later.
//
// HONEST BOUND, carried from the finding: RAM disks do not survive a power cycle. The window is
// crash-or-teardown → capture with power maintained, which is the field posture the RAM scratch was
// chosen for in the first place (`docs/00` §1: *"it can be captured; that is a design input"*).
//
// These gates are `gate`, not `livegate`: they need hdiutil (so they skip where G-L23g skips) but no
// model, no network and no signed bundle.
package l23gate

import (
	"bufio"
	"crypto/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"superconductor/services/knowledge"
)

// deviceNodeFor resolves a mounted volume to its whole-disk device node. Returns "" when the mount
// point does not resolve — a gate that cannot name the device says so rather than passing.
func deviceNodeFor(t *testing.T, mountPoint string) string {
	t.Helper()
	out, err := exec.Command("diskutil", "info", mountPoint).CombinedOutput()
	if err != nil {
		t.Logf("deviceNodeFor(%s): diskutil info failed: %v\n%s", mountPoint, err, out)
		return ""
	}
	sc := bufio.NewScanner(strings.NewReader(string(out)))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, "Device Node:") {
			return strings.TrimSpace(strings.TrimPrefix(line, "Device Node:"))
		}
	}
	return ""
}

// deviceAttached reports whether the device node is still in the attached-image set. This is the
// observation the whole finding turns on: `os.Stat` on the mount point answers a DIFFERENT question, and
// `diskutil unmount` makes the two disagree. Matched on the FIRST FIELD exactly, so /dev/disk37 cannot
// be mistaken for /dev/disk372.
func deviceAttached(t *testing.T, devNode string) bool {
	t.Helper()
	out, err := exec.Command("hdiutil", "info").CombinedOutput()
	if err != nil {
		t.Fatalf("hdiutil info failed (%v) — this gate cannot observe the device and must not pass:\n%s", err, out)
	}
	sc := bufio.NewScanner(strings.NewReader(string(out)))
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) > 0 && fields[0] == devNode {
			return true
		}
	}
	return false
}

// ramImageCount is the census `24SWEEP-P1` fix property (4) is about: how many RAM-backed disk images
// this box is holding. 345 of them was the state when the finding was filed.
func ramImageCount(t *testing.T) int {
	t.Helper()
	out, err := exec.Command("hdiutil", "info").CombinedOutput()
	if err != nil {
		t.Fatalf("hdiutil info failed: %v\n%s", err, out)
	}
	return strings.Count(string(out), "ram://")
}

// forceDetach is THIS GATE's own net, and it deliberately does not ask whether the mount point exists
// first. The fixture's net fires only `if os.Stat(dir) != nil`, i.e. it is skipped exactly when the
// sweep "succeeded" — which is how 239 of the leaked devices were created by G-L23g itself.
func forceDetach(devNode string) {
	if devNode == "" {
		return
	}
	_ = exec.Command("hdiutil", "detach", "-force", devNode).Run()
}

// G-L23q — THE SWEEP RELEASES THE DEVICE, not just the mount point.
//
// Property: after `SweepOrphanedScratch` reports a volume detached, that volume's device is no longer
// attached, and the plaintext canary on it is not recoverable by remounting the device. G-L23g asserts
// only `os.Stat(dir) != nil`, which `diskutil unmount` satisfies — this gate asserts the other half of
// the same sentence.
func TestG_L23q_SweepReleasesTheDevice(t *testing.T) {
	dir, canaryPath, ok := knowledge.MakeOrphanScratchForTest(t, []byte("L23Q-CANARY-device-must-be-released-4d7e"))
	if !ok {
		t.Skip("RAM scratch unavailable (needs macOS hdiutil) — the sweep is darwin-specific")
	}

	devNode := deviceNodeFor(t, dir)
	if devNode == "" {
		t.Fatalf("G-L23q SETUP: could not resolve the device node for %s. The gate's whole subject is the "+
			"DEVICE; without its name there is nothing to observe and a pass would be meaningless.", dir)
	}
	t.Cleanup(func() { forceDetach(devNode) })

	if _, err := os.Stat(canaryPath); err != nil {
		t.Fatalf("G-L23q SETUP: canary not present on the orphan: %v", err)
	}
	if !deviceAttached(t, devNode) {
		t.Fatalf("G-L23q SETUP: %s is not in the attached set before the sweep — the fixture did not build "+
			"the thing under test.", devNode)
	}

	detached, errs := knowledge.SweepOrphanedScratch()
	for _, e := range errs {
		t.Logf("sweep note: %v", e)
	}

	reported := false
	for _, d := range detached {
		if d == dir {
			reported = true
		}
	}

	// THE PROPERTY. Note the ordering of the two clauses: the sweep REPORTING the volume detached while
	// the device is still attached is strictly worse than not reporting it, because the report is what
	// `docs/00` §3's "one zeroize renders the whole workspace unrecoverable" is spent on.
	if deviceAttached(t, devNode) {
		recovered := "not attempted"
		remount := filepath.Join(os.TempDir(), "l23q-remount")
		_ = os.MkdirAll(remount, 0o755)
		if out, mErr := exec.Command("diskutil", "mount", "-mountPoint", remount, devNode).CombinedOutput(); mErr == nil {
			if b, rErr := os.ReadFile(filepath.Join(remount, filepath.Base(canaryPath))); rErr == nil &&
				strings.Contains(string(b), "L23Q-CANARY-device-must-be-released-4d7e") {
				recovered = "YES — the canary came back verbatim off the remounted device"
			} else {
				recovered = "device remounted; canary file not found at the same relative path"
			}
			_ = exec.Command("diskutil", "unmount", "force", remount).Run()
		} else {
			recovered = "remount refused: " + strings.TrimSpace(string(out))
		}
		_ = os.RemoveAll(remount)

		t.Fatalf("G-L23q FAILED (24SWEEP-P1): the sweep reported detached=%v (ours reported: %v, errs=%v) and "+
			"the mount point %s is gone — but %s is STILL ATTACHED, still carrying the mission's decrypted "+
			"plaintext. Unprivileged recovery: %s.\n\n"+
			"`diskutil unmount force` releases the MOUNT POINT; `hdiutil detach -force` releases the DEVICE. "+
			"The whole chain reads the same proxy — this gate's predecessor G-L23g, the product's "+
			"SealedStore.ShredHalf().Gone, and the fixture's own cleanup net all ask os.Stat on /Volumes/… — "+
			"so a crashed mission's plaintext survives the sweep, survives the next mission's zeroize, and "+
			"the operator is told {\"zeroized\":true} over a box that still holds it.",
			detached, reported, errs, dir, devNode, recovered)
	}

	if !reported {
		t.Errorf("G-L23q: the device was released but the sweep did not name %s in detached=%v — a teardown "+
			"the operator cannot see is not a teardown they can rely on (24SWEEP-P1 fix property 3).", dir, detached)
	}
	t.Logf("G-L23q PASS: sweep released %s (device %s no longer attached); plaintext unrecoverable by remount.", dir, devNode)
}

// G-L23r — THE MISSION'S OWN TEARDOWN RELEASES THE DEVICE, and `ShredHalf().Gone` will not call a mission
// gone while its device is attached.
//
// This is the SECOND of the finding's three sites. The contract's word for this half of `Gone` was "the
// mission's scratch volume is no longer mounted" — amended 2026-07-29, because "not mounted" is exactly
// the state in which the plaintext is fully recoverable.
func TestG_L23r_ZeroizeReleasesTheDevice(t *testing.T) {
	base := t.TempDir()
	dek := make([]byte, 32)
	if _, err := rand.Read(dek); err != nil {
		t.Fatal(err)
	}
	ss, err := knowledge.OpenSealed(filepath.Join(base, "corpus.sealed"), dek, "g-l23r-probe", 64)
	if err != nil {
		t.Skipf("OpenSealed unavailable (%v) — the RAM scratch needs macOS hdiutil", err)
	}

	scratch := ss.WorkingDir()
	devNode := deviceNodeFor(t, scratch)
	if devNode == "" {
		t.Fatalf("G-L23r SETUP: could not resolve the device node for the mission scratch %s", scratch)
	}
	t.Cleanup(func() { forceDetach(devNode) })

	if !deviceAttached(t, devNode) {
		t.Fatalf("G-L23r SETUP: %s is not attached for an OPEN mission — the fixture is not the thing under test", devNode)
	}

	if zerr := ss.Zeroize(); zerr != nil {
		t.Fatalf("G-L23r FAILED (anti-vacuity): Zeroize could not destroy a healthy mission: %v. A teardown "+
			"that always fails would satisfy every device assertion below by never getting there.", zerr)
	}

	gone, gerr := ss.ShredHalf().Gone()
	stillAttached := deviceAttached(t, devNode)

	if stillAttached {
		t.Errorf("G-L23r FAILED (24SWEEP-P1): after Zeroize the mission scratch %s is unmounted but %s is "+
			"STILL ATTACHED — the decrypted working store is on that device and an unprivileged "+
			"`diskutil mount` brings it back. This is the crypto-shred's third half reporting a destruction "+
			"of something that is still there.", scratch, devNode)
	}
	if stillAttached && gone && gerr == nil {
		t.Errorf("G-L23r FAILED (24SWEEP-P1, the observation half): ShredHalf().Gone returned (true, nil) "+
			"with %s still attached. `Gone` is the INDEPENDENT observation the confirm boundary is entitled "+
			"to believe (gates/zeroize-plaintext/CONTRACT.md §3), and it is reading os.Stat on a mount point "+
			"— the one proxy this finding proves does not answer the question. It must observe the DEVICE.",
			devNode)
	}
	if !stillAttached && (!gone || gerr != nil) {
		t.Errorf("G-L23r FAILED (both-half): the device WAS released and ShredHalf().Gone still reports "+
			"(gone=%v, err=%v). An observation that can never say yes makes a zeroize impossible to "+
			"complete, which is the worse version of this finding rather than a cautious one.", gone, gerr)
	}
	if !t.Failed() {
		t.Logf("G-L23r PASS: Zeroize released %s (device %s); ShredHalf().Gone agrees.", scratch, devNode)
	}
}

// G-L23s — THE CENSUS. `24SWEEP-P1` fix property (4): `ram://` devices attributable to the product are
// zero after a clean teardown.
//
// This is the gate that would have caught 345 leaked devices, and it is deliberately the crudest one
// here: a whole-box count either side of one complete open-and-destroy cycle. Every other gate in this
// file names a device and follows it; this one asks the question no per-device gate can — "did the box
// end up holding more than it started with", which is what an operator's disk actually experiences.
//
// The count is a DELTA on this process's own cycle, so the 345 already in the wild neither fail it nor
// hide a new leak behind them.
func TestG_L23s_CleanCycleLeaksNoDevices(t *testing.T) {
	if _, err := exec.LookPath("hdiutil"); err != nil {
		t.Skip("hdiutil unavailable — the census is darwin-specific")
	}
	before := ramImageCount(t)

	base := t.TempDir()
	dek := make([]byte, 32)
	if _, err := rand.Read(dek); err != nil {
		t.Fatal(err)
	}
	ss, err := knowledge.OpenSealed(filepath.Join(base, "corpus.sealed"), dek, "g-l23s-probe", 64)
	if err != nil {
		t.Skipf("OpenSealed unavailable (%v)", err)
	}
	devNode := deviceNodeFor(t, ss.WorkingDir())
	t.Cleanup(func() { forceDetach(devNode) })

	during := ramImageCount(t)
	if during <= before {
		t.Fatalf("G-L23s SETUP: the RAM image count did not rise for an open mission (%d -> %d) — the census "+
			"cannot see the thing it is counting, so its zero-delta below would be vacuous.", before, during)
	}

	if zerr := ss.Zeroize(); zerr != nil {
		t.Fatalf("G-L23s FAILED (anti-vacuity): Zeroize refused on a healthy mission: %v", zerr)
	}

	after := ramImageCount(t)
	if after != before {
		t.Fatalf("G-L23s FAILED (24SWEEP-P1 fix property 4): one clean open-and-zeroize cycle left the box "+
			"holding %d RAM images, up from %d (peak %d). Each leaked image carries a mission's decrypted "+
			"working store and is remountable without privilege. This is unbounded accumulation on every "+
			"restart — 345 images, ~34 GB nominal, were already on the box when this finding was filed, "+
			"including a canary written three days earlier and still readable.", after, before, during)
	}
	t.Logf("G-L23s PASS: open-and-zeroize cycle is device-neutral (%d -> %d -> %d).", before, during, after)
}
