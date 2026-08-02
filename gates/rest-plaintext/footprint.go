//go:build gate

// The marker, its encodings, and the footprint sweep. Shared by both arms — the deterministic one and the
// livegate — because a sweep that means two different things in two arms is two sweeps (CONTRACT §4).

package restplaintext

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// missionMarker is OPORD-shaped and high-entropy: shaped like the thing, so a reader of a failure sees
// immediately what class of byte escaped; high-entropy so a hit is never a coincidence.
const missionMarker = "OPORD-CLEARWATER-38SMB4471-a7f31c9e04b28d65-MISSION-PLAINTEXT-MUST-NOT-SURVIVE"

// markerNeedles returns every at-rest encoding the product may apply to a value, so the sweep cannot give a
// FALSE PASS by missing an encoded form (24L23-F1). The knowledge store JSON-marshals []byte as base64 —
// the form that bit G-L23f — so base64 is not defensive here, it is the live one.
func markerNeedles() [][]byte {
	p := []byte(missionMarker)
	return [][]byte{
		p,
		[]byte(base64.StdEncoding.EncodeToString(p)),
		[]byte(base64.RawStdEncoding.EncodeToString(p)),
		[]byte(base64.URLEncoding.EncodeToString(p)),
		[]byte(hex.EncodeToString(p)),
	}
}

// sweepFootprint walks every root in full and returns the paths of files containing the marker in ANY
// encoding. It returns the PATHS rather than a count because a failure whose message cannot say WHERE is a
// failure an operator cannot act on — and because the path is what tells a reader which writer is new.
//
// Unreadable entries are skipped rather than failed on: a directory the test process cannot read is not
// evidence of cleanliness, but it is also not this sweep's finding to make, and a sweep that dies on the
// first EACCES stops sweeping the roots after it.
func sweepFootprint(t *testing.T, roots ...string) []string {
	t.Helper()
	needles := markerNeedles()
	var hits []string
	for _, root := range roots {
		if root == "" {
			continue
		}
		_ = filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
			if err != nil || info == nil || info.IsDir() || !info.Mode().IsRegular() {
				return nil
			}
			b, rerr := os.ReadFile(p) // #nosec G304 -- sweeping a caller-named tree IS this function's purpose
			if rerr != nil {
				return nil
			}
			for _, n := range needles {
				if bytes.Contains(b, n) {
					hits = append(hits, p)
					return nil
				}
			}
			return nil
		})
	}
	return hits
}

// describeHits renders the sweep's finding for a failure message: which files, and how big, so the reader
// can tell a 40-byte log line from a whole promoted corpus.
func describeHits(hits []string) string {
	var b strings.Builder
	for _, h := range hits {
		size := int64(-1)
		if fi, err := os.Stat(h); err == nil {
			size = fi.Size()
		}
		b.WriteString("\n    ")
		b.WriteString(h)
		if size >= 0 {
			b.WriteString(" (")
			b.WriteString(itoa(size))
			b.WriteString(" B)")
		}
	}
	return b.String()
}

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	var d [24]byte
	i := len(d)
	for n > 0 {
		i--
		d[i] = byte('0' + n%10)
		n /= 10
	}
	return string(d[i:])
}

// repoRoot is this unit's path to the tree, used by the source census and the live arm's build step.
func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("rest-plaintext: cannot resolve the working directory: %v", err)
	}
	return filepath.Clean(filepath.Join(wd, "..", ".."))
}
