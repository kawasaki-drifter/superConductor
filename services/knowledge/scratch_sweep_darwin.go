//go:build darwin

package knowledge

import (
	"bufio"
	"fmt"
	"os/exec"
	"strings"
)

// THE ORPHAN SWEEP, and it is the third attempt at one sentence: "release every RAM scratch a crashed
// predecessor left behind" (docs/00 invariant — ONE workspace, one key, one zeroize, so any mission scratch
// that exists at startup CANNOT belong to a live mission).
//
// Two findings, measured on this box by two prover passes, and CONTRACT.md's change log is explicit that
// fixing one is not fixing the other:
//
//	24SWEEP-P1 (pass 36) — THE VERB. `diskutil unmount force` under a comment claiming it "detaches the
//	underlying RAM disk image too". It does not. The sweep reported detached=[/Volumes/sc-pv36probe-aa11]
//	errs=[], the mount point was gone, and the device was still attached, still HFS+, and an UNPRIVILEGED
//	`diskutil mount` brought the prior mission's decrypted plaintext straight back.
//
//	24SWEEP-P2 (pass 38) — THE ENUMERATION, and it is the worse of the two. The sweep globbed
//	`/Volumes/sc-*`: MOUNT POINTS. An orphan that is attached but NOT MOUNTED was invisible to it on that
//	boot and on every future one — and the sweep's own release verb is precisely what MANUFACTURES that
//	state, so the old sweep was a ratchet producing exactly what it could not see. Measured in the wild
//	across three passes: 345 -> 363 -> 372 attached ram:// devices, none mounted, therefore none reachable
//	by any future sweep; /dev/disk381 sampled = sc-p38-0f0b5a91, a mission scratch from a daemon killed
//	four minutes earlier, remounted UNPRIVILEGED, mission canary recovered verbatim by `strings` — and an
//	scd that booted in between had run the sweep over it.
//
// SO THE ENUMERATION IS AT THE DEVICE LAYER, WHICH IS THE LAYER THE RELEASE VERB ACTS ON. That is the whole
// shape of the fix and it is why swapping the verb alone would have closed nothing: a destruction must be
// enumerated over the same objects it destroys, or the set it finds is not the set it is responsible for.
// (The same sentence as 24STAGE-P1 and 24STAGE-P3 one subsystem over: a destruction is gated on the things
// it finds and never on whether finding them is the whole extension.)
//
// AND IT IS BOUNDED, which is the other direction and it has now been measured twice in one round. The
// cheapest way to release every orphan is to detach every ram:// image on the box; that reads as thorough
// and is a destruction with no upper bound — an operator's own RAM disk, whatever is on it, gone at every
// boot of an appliance they installed to protect ONE mission. docs/00 §1 makes this box something an
// operator installs to protect a mission; it does not make the box the product's. So a device is released
// only when it is BOTH RAM-backed AND carries a mission-scratch volume name, and a device whose ownership
// cannot be established is LEFT ALONE and reported.

// scratchVolumePrefix is the mission-scratch volume-name prefix newRAMScratch mints ("sc-" + missionID +
// "-" + 4 random bytes). It is the ownership test, and its weakness is recorded rather than hidden: an
// operator can create a volume with this name by hand, and nothing on a mission scratch is cryptographically
// ours. See H-p3-3 in REPORT-24STAGE-P3-24SWEEP-P2-builder.md.
const scratchVolumePrefix = "sc-"

// ramImage is one RAM-backed disk image attached to this box.
type ramImage struct {
	// dev is the WHOLE-DISK device node, which is what `hdiutil detach` acts on.
	dev string
	// mountPoint is where the image is mounted, or "" when it is attached but NOT mounted — which is
	// 24SWEEP-P2's entire finding: the class the old /Volumes glob could not see.
	mountPoint string
}

// ramBackedDevices lists every RAM-backed disk image attached to this box, from `hdiutil info`.
//
// `ram://` is the discriminator and it is load-bearing in the too-strong direction: `diskutil info` reports
// `Virtual: Yes` for every disk image including a mounted DMG, so filtering on "virtual" would put an
// operator's disk image named sc-something inside the blast radius. Only images whose backing store is
// literally ram:// are mission scratches.
//
// It parses TEXT rather than -plist because the Go standard library has no plist decoder and this package
// will not take a dependency to read one field. The format is stable and narrow: blocks separated by a
// `====` rule, one `image-path` line per block, and TAB-separated device entries
// (`/dev/disk4s3\tApple_HFSX\t/Volumes/Google Chrome`; an unmounted whole disk is `/dev/disk10\t\t`).
func ramBackedDevices() ([]ramImage, error) {
	out, err := exec.Command("hdiutil", "info").CombinedOutput() // #nosec G204 -- fixed verb, no arguments
	if err != nil {
		// "I could not look" is never "there are none" — the same rule the staging shred applies to a
		// directory it cannot read. A sweep that silently reports zero orphans because the tool failed is
		// how 375 devices accumulated behind a proxy that always answered.
		return nil, fmt.Errorf("hdiutil info: cannot enumerate attached disk images, so no orphan can be "+
			"ruled out: %w: %s", err, strings.TrimSpace(string(out)))
	}

	var images []ramImage
	isRAM := false
	var cur *ramImage
	sc := bufio.NewScanner(strings.NewReader(string(out)))
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		line := sc.Text()
		switch {
		case strings.HasPrefix(line, "===="):
			if cur != nil {
				images = append(images, *cur)
			}
			isRAM, cur = false, nil
		case strings.HasPrefix(strings.TrimSpace(line), "image-path"):
			// `image-path      : ram://131072`
			if _, v, ok := strings.Cut(line, ":"); ok {
				isRAM = strings.HasPrefix(strings.TrimSpace(v), "ram://")
			}
		case isRAM && strings.HasPrefix(line, "/dev/"):
			fields := strings.Split(line, "\t")
			dev := strings.TrimSpace(fields[0])
			mp := ""
			if len(fields) >= 3 {
				mp = strings.TrimSpace(strings.Join(fields[2:], "\t"))
			}
			if cur == nil {
				// The FIRST /dev entry in a block is the whole disk, which is what detach acts on.
				cur = &ramImage{dev: dev, mountPoint: mp}
			} else if cur.mountPoint == "" {
				// A later partition entry may carry the mount point the whole-disk line does not.
				cur.mountPoint = mp
			}
		}
	}
	if cur != nil {
		images = append(images, *cur)
	}
	if serr := sc.Err(); serr != nil {
		return images, fmt.Errorf("hdiutil info: reading the image list failed part-way, so the orphan set "+
			"may be incomplete: %w", serr)
	}
	return images, nil
}

// deviceVolumeName reports a device's volume name WITHOUT mounting it, which is what makes the ownership
// test above possible at all for the attached-but-unmounted class.
//
// MEASURED: `diskutil info /dev/disk10` on an UNMOUNTED HFS+ RAM disk returns
// `Volume Name: sc-uat-mission-f187d5ac` in ~0.086s. Plain `diskutil list` is one call for the whole box
// and would be cheaper, but it TRUNCATES the name to `sc-uat-mission-f187...` — enough for the prefix test
// and useless for telling an operator which volume was released, so it is not used.
func deviceVolumeName(dev string) (string, error) {
	out, err := exec.Command("diskutil", "info", dev).CombinedOutput() // #nosec G204 -- a device node parsed from hdiutil's own output
	if err != nil {
		return "", fmt.Errorf("diskutil info %s: %w: %s", dev, err, strings.TrimSpace(string(out)))
	}
	sc := bufio.NewScanner(strings.NewReader(string(out)))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if rest, ok := strings.CutPrefix(line, "Volume Name:"); ok {
			return strings.TrimSpace(rest), nil
		}
	}
	return "", fmt.Errorf("diskutil info %s reported no Volume Name, so this device cannot be identified as "+
		"a mission scratch and will NOT be touched", dev)
}

// SweepOrphanedScratch releases every RAM-backed mission scratch left over from a crashed, killed or
// power-cut predecessor, whether or not it is still mounted, and returns what it released.
//
// Called before provisioning a new mission (sealed_open.go), and safe to call any time: it runs BEFORE this
// process attaches its own scratch, and docs/00's one-workspace invariant means anything it finds belongs
// to a predecessor.
//
// Per-device best-effort by design: a stuck detach is REPORTED and does not stop the sweep reaching the
// devices behind it — the same rule cryptoshred applies to the halves and ShredStagingDir to the artefacts.
// An orphan that cannot be released is not a reason to leave the one beside it recoverable.
func SweepOrphanedScratch() (detached []string, errs []error) {
	images, err := ramBackedDevices()
	if err != nil {
		errs = append(errs, err)
		// Fall through: a partial list is still worth sweeping, and images is empty when there is none.
	}

	for _, img := range images {
		name, nerr := deviceVolumeName(img.dev)
		if nerr != nil {
			// Ownership could not be established, so the device is LEFT ALONE. This is the G-L23u
			// direction: being wrong here detaches something that is not ours, and the operator has no
			// way to get it back.
			errs = append(errs, fmt.Errorf("orphan sweep: %s is a RAM-backed image whose volume name could "+
				"not be read, so it was left attached (it may or may not be a mission scratch): %w", img.dev, nerr))
			continue
		}
		if !strings.HasPrefix(name, scratchVolumePrefix) {
			continue // not a mission scratch. Not ours, not touched.
		}

		// `hdiutil detach -force`, NOT `diskutil unmount force` (24SWEEP-P1): the mount point is not the
		// thing that holds the bytes. -force unmounts a mounted volume on the way, so one verb serves both
		// the mounted and the unmounted class — which is the point of enumerating the device layer.
		if out, derr := exec.Command("hdiutil", "detach", "-force", img.dev).CombinedOutput(); derr != nil { // #nosec G204 -- device node from hdiutil's own output
			errs = append(errs, &sweepError{vol: released(img, name), msg: strings.TrimSpace(string(out)), err: derr})
			continue
		}
		detached = append(detached, released(img, name))
	}
	return detached, errs
}

// released names a device the operator can act on. A teardown the operator cannot see is not one they can
// rely on (24SWEEP-P1 fix property 3).
//
// The MOUNT POINT when there is one, because that is the name an operator (and every gate written before
// the device layer was in scope) already knows the volume by; otherwise the device node and the full volume
// name, because an attached-but-unmounted orphan has no path and "detached something" is not a report.
func released(img ramImage, volName string) string {
	if img.mountPoint != "" {
		return img.mountPoint
	}
	return img.dev + " (" + volName + ")"
}

type sweepError struct {
	vol string
	msg string
	err error
}

func (e *sweepError) Error() string { return "sweep " + e.vol + ": " + e.msg + ": " + e.err.Error() }
