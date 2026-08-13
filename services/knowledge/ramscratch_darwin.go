//go:build darwin

package knowledge

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// newRAMScratch creates a RAM-BACKED (tmpfs-equivalent) volume via hdiutil for the mission's
// decrypted working DB. This is a SECURITY control, not a convenience: a field device is exactly
// the thing whose power is yanked / battery pulled / seized mid-op, which denies the clean
// shutdown that the shred relies on. A RAM-backed working DB is cleared by PHYSICS on power loss,
// so a seized powered-off device retains no plaintext on durable storage; the shred becomes the
// clean-shutdown backstop, not the primary control. No sudo required.
//
// cleanup DETACHES the volume and RETURNS ITS ERROR (OPEN-FINDINGS 24ZERO-P3, fix property 3). It used to
// be `_ = hdiutil detach -force`, a failure that reached the floor — but once the working plaintext is a
// half of the crypto-shred, "the volume is still mounted" IS "the plaintext is still there", and it is the
// state the project already sweeps for elsewhere ("a persistently-stuck orphan", SweepOrphanedScratch).
func newRAMScratch(missionID string, sizeMB int) (dir string, cleanup func() error, err error) {
	// The crypto-shred creation tools are PINNED absolute, same as the boot sweep's (24SWEEP-P4). A decoy
	// hdiutil/diskutil off the daemon's ambient PATH could land the mission's decrypted working DB on
	// non-RAM storage (defeating the power-loss-clears-it control) or over un-erased contents; fail CLOSED if
	// the genuine SIP-pinned tools are absent. See hdiutilBinary in scratch_sweep_darwin.go for the argument.
	for _, bin := range []string{hdiutilBinary, diskutilBinary} {
		if _, serr := os.Stat(bin); serr != nil {
			return "", nil, fmt.Errorf("ram scratch: %s not found — cannot create the RAM-backed working "+
				"volume with the genuine tool, refusing (fail-closed): %w", bin, serr)
		}
	}
	sectors := sizeMB * 1024 * 1024 / 512
	out, err := exec.Command(hdiutilBinary, "attach", "-nomount", fmt.Sprintf("ram://%d", sectors)).Output() // #nosec G204 -- pinned absolute (hdiutilBinary), fixed args
	if err != nil {
		return "", nil, fmt.Errorf("hdiutil attach ram disk: %w", err)
	}
	dev := strings.Fields(string(out))
	if len(dev) == 0 {
		return "", nil, fmt.Errorf("hdiutil returned no device")
	}
	node := dev[0]
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	vol := "sc-" + missionID + "-" + hex.EncodeToString(b)
	if o, ferr := exec.Command(diskutilBinary, "erasevolume", "HFS+", vol, node).CombinedOutput(); ferr != nil { // #nosec G204 -- pinned absolute (diskutilBinary)
		_ = exec.Command(hdiutilBinary, "detach", "-force", node).Run() // #nosec G204 -- pinned absolute (hdiutilBinary)
		return "", nil, fmt.Errorf("format ram disk: %w: %s", ferr, o)
	}
	dir = filepath.Join("/Volumes", vol)
	cleanup = func() error {
		out, derr := exec.Command(hdiutilBinary, "detach", "-force", node).CombinedOutput() // #nosec G204 -- pinned absolute (hdiutilBinary)
		if derr != nil {
			return fmt.Errorf("hdiutil detach -force %s: %w: %s", node, derr, strings.TrimSpace(string(out)))
		}
		return nil
	}
	return dir, cleanup, nil
}

// scratchIsRAMBacked reports whether the resolved scratch dir is on a RAM-backed volume (a
// /Volumes/sc-* hdiutil mount). Used to log + assert the security property.
func scratchIsRAMBacked(dir string) bool {
	return strings.HasPrefix(dir, "/Volumes/sc-")
}
