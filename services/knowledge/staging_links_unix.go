//go:build unix

package knowledge

import (
	"os"
	"syscall"
)

// hardLinkCount reports how many NAMES the entry's bytes have, and whether that could be established at all.
//
// It exists because os.FileInfo has no portable link count and staging_shred.go carries no build tag
// (gates/zeroize-staging/CONTRACT.md §7: "the gate observes the effect and says nothing about the
// mechanism"). st.Nlink is uint16 on darwin and uint64 on linux, hence the conversion rather than a bare
// return: this file compiles for both, and the caller only ever compares against 1.
//
// The ok result is not decoration. A count that could not be read is the difference between "these bytes
// have one name" and "I do not know how many names these bytes have", and obligation 5 turns on that
// distinction: "I could not establish it" is never "it is gone".
func hardLinkCount(fi os.FileInfo) (uint64, bool) {
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok || st == nil {
		return 0, false
	}
	return uint64(st.Nlink), true
}
