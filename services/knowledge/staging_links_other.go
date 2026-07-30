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

// deviceOf cannot be answered here either, and the consequence is the same one, stated rather than
// discovered: an entry whose filesystem cannot be established is refused (obligation 10), which on this
// platform is every entry. See hardLinkCount — this platform cannot provision a mission at all.
func deviceOf(os.FileInfo) (uint64, bool) { return 0, false }

// allocatedBytes and availableBytes answer "can this overwrite be carried out on this volume" (obligation
// 8). Unanswerable here, and shredFile's own reading of that is to PROCEED with a bounded overwrite rather
// than to refuse: the working set is bounded by the buffer whatever the answer, and declining to destroy
// plaintext because a statfs could not be made is the wrong direction for this function. The staging
// traversal takes the other answer, and on this platform it has already refused the entry.
func allocatedBytes(os.FileInfo) (int64, bool) { return 0, false }

func availableBytes(string) (int64, bool) { return 0, false }
