//go:build darwin

package knowledge

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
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
	sectors := sizeMB * 1024 * 1024 / 512
	out, err := exec.Command("hdiutil", "attach", "-nomount", fmt.Sprintf("ram://%d", sectors)).Output() // #nosec G204 -- fixed args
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
	if o, ferr := exec.Command("diskutil", "erasevolume", "HFS+", vol, node).CombinedOutput(); ferr != nil { // #nosec G204
		_ = exec.Command("hdiutil", "detach", "-force", node).Run() // #nosec G204
		return "", nil, fmt.Errorf("format ram disk: %w: %s", ferr, o)
	}
	dir = filepath.Join("/Volumes", vol)
	cleanup = func() error {
		out, derr := exec.Command("hdiutil", "detach", "-force", node).CombinedOutput() // #nosec G204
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
