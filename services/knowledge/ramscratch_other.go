//go:build !darwin

package knowledge

import (
	"fmt"
	"os"
	"strings"
)

// newRAMScratch uses Linux tmpfs (/dev/shm) for the RAM-backed working DB. The appliance is
// macOS (hdiutil path); this keeps the fail-closed default meaningful on Linux CI.
func newRAMScratch(missionID string, _ int) (dir string, cleanup func(), err error) {
	base := "/dev/shm"
	if _, serr := os.Stat(base); serr != nil {
		return "", nil, fmt.Errorf("no RAM-backed scratch available (%s missing): %w", base, serr)
	}
	dir, err = os.MkdirTemp(base, "sc-"+missionID+"-")
	if err != nil {
		return "", nil, err
	}
	return dir, func() { _ = os.RemoveAll(dir) }, nil
}

func scratchIsRAMBacked(dir string) bool { return strings.HasPrefix(dir, "/dev/shm/") }
