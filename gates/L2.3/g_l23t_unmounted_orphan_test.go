//go:build gate

// G-L23t — THE SWEEP FINDS AN ORPHAN THAT IS ATTACHED AND UNMOUNTED. Reviewer-authored 2026-07-29 against
// OPEN-FINDINGS `24SWEEP-P2` (HIGH, prover pass 38), BEFORE any fix exists. See CONTRACT.md change log.
//
// G-L23q, one file over, gates the RELEASE VERB: `diskutil unmount force` frees the mount point and
// leaves the device attached. Its own failure text prescribes the remedy in one line. **A builder who
// swaps the verb passes G-L23q and changes nothing about this gate's subject**, and that is why this one
// exists — the reviewer's gate told the builder the answer and then only checked that half.
//
// THE FINDING: `SweepOrphanedScratch` enumerates `filepath.Glob("/Volumes/sc-*")` — MOUNT POINTS. An
// orphan that is attached but NOT mounted is invisible to it on this boot and every future one. And the
// sweep's own current verb is what MANUFACTURES that state, so today's sweep is a ratchet that produces
// exactly what it cannot see.
//
// MEASURED with the product's own SweepOrphanedScratch (prover pass 38): real RAM scratch + canary → the
// product's release verb → mount point gone, `device /dev/disk382 still attached: true` →
// `SweepOrphanedScratch() -> detached=[…other…] errs=[]`, **`did the sweep see our orphan? false`** →
// unprivileged `diskutil mount` → **`canary readable after the product's sweep: true`**. In the wild,
// re-measured across three passes: **345 → 363 → 372** attached `ram://` devices, none mounted, therefore
// none reachable by any future sweep; `/dev/disk381` sampled = `sc-p38-0f0b5a91`, a mission scratch from a
// daemon killed four minutes earlier, remounted UNPRIVILEGED, mission canary recovered verbatim by
// `strings` — and an `scd` that booted in between had run the sweep over it.
//
// WHY G-L23q CANNOT SEE IT: its fixture builds a MOUNTED orphan, so the enumeration is never under test —
// the gate starts one step after the step that fails. Not a branch taken badly; AN INPUT CLASS NEVER
// CONSTRUCTED. That is the same shape as 24STAGE-P1 and 24STAGE-P3, three findings running: a destruction
// is gated on the things it finds, and never on whether finding them is the whole extension.
package l23gate

import (
	"crypto/rand"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"superconductor/services/knowledge"
)

const l23tCanary = "L23T-CANARY-an-unmounted-orphan-is-still-the-mission-9c31"

// canaryRecoverableFrom remounts a device UNPRIVILEGED and reports whether the mission's bytes come back.
// This is the gate's real oracle — "is it attached" is the mechanism, "can the plaintext be read off it"
// is what the operator is exposed to, and the whole 24SWEEP family exists because a cheaper proxy was
// believed three times over.
func canaryRecoverableFrom(t *testing.T, devNode, relPath string) string {
	t.Helper()
	remount := filepath.Join(os.TempDir(), "l23t-remount")
	_ = os.MkdirAll(remount, 0o755)
	defer func() {
		_ = exec.Command("diskutil", "unmount", "force", remount).Run()
		_ = os.RemoveAll(remount)
	}()

	out, mErr := exec.Command("diskutil", "mount", "-mountPoint", remount, devNode).CombinedOutput()
	if mErr != nil {
		return "remount refused: " + strings.TrimSpace(string(out))
	}
	b, rErr := os.ReadFile(filepath.Join(remount, relPath))
	if rErr == nil && strings.Contains(string(b), l23tCanary) {
		return "YES — the canary came back verbatim off the remounted device, without privilege"
	}
	return "device remounted; canary not found at the same relative path"
}

// G-L23t — AN ATTACHED, UNMOUNTED ORPHAN IS FOUND AND RELEASED (24SWEEP-P2).
func TestG_L23t_SweepFindsAnUnmountedOrphan(t *testing.T) {
	dir, canaryPath, ok := knowledge.MakeOrphanScratchForTest(t, []byte(l23tCanary))
	if !ok {
		t.Skip("RAM scratch unavailable (needs macOS hdiutil) — the sweep is darwin-specific")
	}
	relPath := filepath.Base(canaryPath)

	devNode := deviceNodeFor(t, dir)
	if devNode == "" {
		t.Fatalf("G-L23t SETUP: could not resolve the device node for %s — the gate's subject is the DEVICE "+
			"and without its name a pass would mean nothing.", dir)
	}
	// UNCONDITIONAL, and registered before the state below is manufactured. The fixture's own net fires
	// only `if os.Stat(dir) == nil` — i.e. it is skipped in exactly the state this gate creates, which is
	// how 239 of the leaked devices were made by G-L23g.
	t.Cleanup(func() { forceDetach(devNode) })

	// MANUFACTURE THE STATE THE PRODUCT ITSELF PRODUCES. This is the fixture and it is the whole point:
	// `diskutil unmount force` is the sweep's own release verb (scratch_sweep_darwin.go:29) and it is also
	// what a `diskutil unmount` by an operator, or a mission that lost its mount without losing its
	// device, leaves behind. The gate does not invent an exotic state; it replays the one the product
	// manufactures every time it "succeeds".
	if out, uerr := exec.Command("diskutil", "unmount", "force", dir).CombinedOutput(); uerr != nil {
		t.Skipf("G-L23t SETUP: could not unmount the fixture volume (%v): %s — this host cannot express "+
			"the attached-but-unmounted state. The property is real.", uerr, strings.TrimSpace(string(out)))
	}
	if _, err := os.Stat(dir); err == nil {
		t.Fatalf("G-L23t SETUP: %s is still mounted after `diskutil unmount force` — the fixture did not "+
			"build the thing under test.", dir)
	}
	if !deviceAttached(t, devNode) {
		t.Skipf("G-L23t SETUP: %s detached along with its mount point on this host, so the "+
			"attached-but-unmounted class does not exist here and there is nothing for the sweep to miss. "+
			"NOT a pass — the prover measured this state on this box; if it stops reproducing, that is a "+
			"finding of its own and not a fix.", devNode)
	}
	t.Logf("G-L23t fixture: %s is unmounted and %s is STILL ATTACHED — the state the product's own sweep "+
		"manufactures. Recoverability before the sweep: %s", dir, devNode, canaryRecoverableFrom(t, devNode, relPath))

	// ---- the sweep runs, exactly as sealed_open.go runs it at every boot ------------------------------
	detached, errs := knowledge.SweepOrphanedScratch()
	for _, e := range errs {
		t.Logf("sweep note: %v", e)
	}

	if deviceAttached(t, devNode) {
		t.Fatalf("G-L23t FAILED (24SWEEP-P2): the orphan device %s is STILL ATTACHED after "+
			"SweepOrphanedScratch (detached=%v, errs=%v), carrying a prior mission's decrypted working "+
			"store. Unprivileged recovery: %s.\n\n"+
			"The sweep enumerates `filepath.Glob(\"/Volumes/sc-*\")` — MOUNT POINTS — so an attached but "+
			"unmounted device is invisible to it on this boot and on every future one. Its own release "+
			"verb is what produces that state, which makes the sweep a ratchet that manufactures precisely "+
			"what it cannot see: 345 -> 363 -> 372 attached ram:// devices measured on this box across "+
			"three prover passes, NONE mounted, therefore none reachable by any future sweep.\n\n"+
			"THE ENUMERATION MUST BE OVER THE SAME OBJECT THE RELEASE VERB ACTS ON — RAM-backed DEVICES "+
			"discovered from the device layer, not /Volumes. Swapping `diskutil unmount force` for "+
			"`hdiutil detach -force` passes G-L23q and does not change one thing this gate observes.",
			devNode, detached, errs, canaryRecoverableFrom(t, devNode, relPath))
	}

	// A release the operator cannot see is not one they can rely on — 24SWEEP-P1 fix property 3, and
	// 24SWEEP-P2's companion clause about sealed_open.go:193-199 dropping the sweep's error list entirely.
	// t.Errorf, not Fatalf: the device IS released by the time we are here, which is the property that
	// matters most; being silent about it is a second, lesser defect and both should be reported in one run.
	// AMENDED at acceptance, 2026-07-29 (gate changed with a recorded reason, docs/03 §4). This was
	// `strings.Contains(d, devNode)`, and the BUILDER found it: /dev/disk38 is a substring of /dev/disk385,
	// so the check could report a device NAMED because a different one was. This file's own deviceAttached
	// helper matches on the first field exactly and says why in a comment — "so /dev/disk37 cannot be
	// mistaken for /dev/disk372" — and then the assertion three functions down did not. It can only produce
	// a false PASS of a soft t.Errorf, which is why it is minor and not why it is acceptable.
	//
	// The VOLUME NAME stays a Contains: `sc-orphan-fixture-3e2ead2e` is a full unique name, not a prefix of
	// another device's, and the sweep wraps it in "<dev> (<name>)" so an equality test would never match.
	named := false
	for _, d := range detached {
		if d == dir || strings.Contains(d, filepath.Base(dir)) {
			named = true
			continue
		}
		if f := strings.Fields(d); len(f) > 0 && f[0] == devNode {
			named = true
		}
	}
	if !named {
		t.Errorf("G-L23t: the orphan was released but the sweep named neither %s nor %s in detached=%v. A "+
			"sweep that cannot say WHAT it released cannot report a stuck one either — and its only caller "+
			"(sealed_open.go:193-199) already discards the error list with a comment saying a logger will "+
			"be wired here. Nothing wires it.", dir, devNode, detached)
	}
	t.Logf("G-L23t PASS: the sweep found and released an ATTACHED, UNMOUNTED orphan (%s / %s).", dir, devNode)
}

// G-L23u — THE SWEEP DOES NOT DETACH A RAM DEVICE THAT IS NOT THE PRODUCT'S.
//
// The anti-vacuity control for G-L23t, and it is not a formality: the cheapest way to pass G-L23t is to
// detach EVERY ram:// image on the box. That reads as thorough and is a destruction with no upper bound —
// an operator's own RAM disk, whatever is on it, gone at every boot of an appliance they installed to
// protect one mission. It is 24STAGE-P3's second effect in a different subsystem, and this project has
// now measured the too-strong direction twice in one pass.
//
// The distinction is available WITHOUT a mount: `diskutil info <dev>` reports the Volume Name of an
// unmounted HFS+ device, so "is this one of ours" is answerable at the device layer — which is the same
// layer 24SWEEP-P2 requires the enumeration to move to.
func TestG_L23u_SweepLeavesAForeignRAMDeviceAlone(t *testing.T) {
	if _, err := exec.LookPath("hdiutil"); err != nil {
		t.Skip("hdiutil unavailable — darwin-specific")
	}

	out, err := exec.Command("hdiutil", "attach", "-nomount", "ram://16384").Output() // 8 MB
	if err != nil {
		t.Skipf("G-L23u: could not attach a RAM device to stand in for the operator's own (%v)", err)
	}
	fields := strings.Fields(string(out))
	if len(fields) == 0 {
		t.Skip("G-L23u: hdiutil returned no device node")
	}
	node := fields[0]
	// UNCONDITIONAL — this gate must not become another entry in the census it exists to protect.
	t.Cleanup(func() { forceDetach(node) })

	b := make([]byte, 4)
	_, _ = rand.Read(b)
	// Deliberately NOT an `sc-` name: this device is nothing to do with a mission.
	volName := "opr-l23u-" + hex.EncodeToString(b)
	if o, ferr := exec.Command("diskutil", "erasevolume", "HFS+", volName, node).CombinedOutput(); ferr != nil {
		t.Skipf("G-L23u: could not format the stand-in RAM device (%v): %s", ferr, strings.TrimSpace(string(o)))
	}
	mountPoint := filepath.Join("/Volumes", volName)
	if _, serr := os.Stat(mountPoint); serr != nil {
		t.Skipf("G-L23u: the stand-in device did not mount at %s (%v)", mountPoint, serr)
	}
	if !deviceAttached(t, node) {
		t.Fatalf("G-L23u SETUP: %s is not in the attached set — the fixture is not the thing under test.", node)
	}

	detached, _ := knowledge.SweepOrphanedScratch()

	if !deviceAttached(t, node) {
		t.Fatalf("G-L23u FAILED: SweepOrphanedScratch detached %s (%s) — a RAM device that is NOT a mission "+
			"scratch and carries no `sc-` volume name (detached=%v).\n\nAn orphan sweep whose enumeration "+
			"is 'every ram:// image on the box' passes G-L23t by destroying things it was never given. "+
			"docs/00 §1 makes this box something an operator installs to protect ONE mission; it does not "+
			"make the box the product's. The device layer reports a Volume Name for an unmounted HFS+ "+
			"device, so ownership is answerable without widening the blast radius.", node, volName, detached)
	}
	if _, serr := os.Stat(mountPoint); serr != nil {
		t.Errorf("G-L23u FAILED: the sweep unmounted the foreign volume %s (%v) — it did not detach the "+
			"device, but it still reached a volume that is not a mission scratch.", mountPoint, serr)
	}
	t.Logf("G-L23u PASS: the sweep left the foreign RAM device %s (%s) attached and mounted.", node, volName)
}
