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

// deviceOf reports which FILESYSTEM the entry is on, and whether that could be established.
//
// It is obligation 10 (gates/zeroize-staging/CONTRACT.md §10) and it reads the SAME *syscall.Stat_t the
// link count comes from, which is why the fifth axis needed no new platform split: st_dev sits beside
// st_nlink and always has. st.Dev is int32 on darwin and uint64 on linux, hence the conversion; the caller
// only ever compares two of them for equality.
//
// The ok result carries the same weight it does above: "these bytes are on the root's filesystem" and "I
// do not know which filesystem these bytes are on" are different answers, and only the first one licenses
// a destruction.
func deviceOf(fi os.FileInfo) (uint64, bool) {
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok || st == nil {
		return 0, false
	}
	return uint64(st.Dev), true //nolint:unconvert,gosec // Dev is int32 on darwin and uint64 on linux
}

// allocatedBytes reports what the artefact actually OCCUPIES, as opposed to what it claims. The gap
// between the two is 24STAGE-P5: a file truncated out to 1<<52 that occupies one block is a regular file
// with mission plaintext in it, one name, and an apparent size no destruction can process.
//
// st_blocks is in 512-byte units on both darwin and linux by definition (not st_blksize units), and it is
// the only portable way to see through a sparse extent.
func allocatedBytes(fi os.FileInfo) (int64, bool) {
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok || st == nil {
		return 0, false
	}
	return int64(st.Blocks) * 512, true
}

// availableBytes reports how much room the volume holding path has left for an unprivileged writer
// (f_bavail, not f_bfree — the reserve is not the destruction's to spend).
//
// Statfs and not a size the caller supplies: the question "can this overwrite be carried out" is a
// question about the VOLUME, and the artefact is on whichever one it is on. That is also why it takes a
// path rather than an *os.File — the entry may be one this function must NOT open.
func availableBytes(path string) (int64, bool) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return 0, false
	}
	return int64(st.Bavail) * int64(st.Bsize), true //nolint:gosec,unconvert // Bsize is uint32 on darwin, int64 on linux
}
