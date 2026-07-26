//go:build darwin

package knowledge

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// SweepOrphanedScratch force-detaches every RAM-backed working-DB volume left over from a prior mission
// (docs/00 invariant: ONE workspace, one key, one zeroize — so any /Volumes/sc-* that exists at startup
// CANNOT belong to a live mission; it is an orphan from a crashed/killed/power-cut predecessor whose
// plaintext working WAL would otherwise sit mounted until reboot — finding 24L23-F2).
//
// Called before provisioning a new mission (and safe to call anytime — it never touches a live mission's
// scratch, because a live mission's process holds it and there is only ever one). Returns the volumes it
// detached, for logging/audit. Best-effort per volume: a stuck detach is logged via the returned error
// list, not fatal — the next mission still provisions onto a fresh volume.
func SweepOrphanedScratch() (detached []string, errs []error) {
	matches, _ := filepath.Glob("/Volumes/sc-*")
	for _, vol := range matches {
		fi, err := os.Stat(vol)
		if err != nil || !fi.IsDir() {
			continue
		}
		// force-unmount the volume (detaches the underlying RAM disk image too).
		if out, uerr := exec.Command("diskutil", "unmount", "force", vol).CombinedOutput(); uerr != nil { // #nosec G204 -- fixed verb + our own sc-* path
			errs = append(errs, &sweepError{vol: vol, msg: strings.TrimSpace(string(out)), err: uerr})
			continue
		}
		detached = append(detached, vol)
	}
	return detached, errs
}

type sweepError struct {
	vol string
	msg string
	err error
}

func (e *sweepError) Error() string { return "sweep " + e.vol + ": " + e.msg + ": " + e.err.Error() }
