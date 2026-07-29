//go:build !unix

package knowledge

import "os"

// hardLinkCount cannot be answered on this platform, and it says so rather than guessing 1.
//
// The consequence is stated rather than discovered: ShredStagingDir refuses every regular file here, so it
// can never return nil, so a zeroize can never complete. That is obligation 5 applied honestly — a bound the
// destruction cannot establish is not a bound — and it costs nothing today, because this platform cannot
// provision a mission either (newRAMScratch needs /dev/shm, ramscratch_other.go). It is recorded as H-p4-1 in
// TODO-24STAGE-P4-24SWEEP-P3-builder.md, because "the appliance can never finish a zeroize" is precisely the
// shape CONTRACT.md §7's anti-vacuity control exists to forbid, and a platform bound belongs in the contract
// rather than in this file's silence.
func hardLinkCount(os.FileInfo) (uint64, bool) { return 0, false }
