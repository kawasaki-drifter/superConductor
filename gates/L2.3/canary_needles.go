//go:build gate

package l23gate

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

// canaryNeedles returns every at-rest encoding a superConductor store may apply to a plaintext value,
// so a whole-volume scan cannot give a FALSE PASS by missing an encoded form (24L23-F1). The real
// knowledge store JSON-marshals []byte as base64 (the form that bit G-L23f); hex and raw are included
// so the scan stays correct if a store path ever changes encoding. If a NEW encoding is added to any
// store (compression, a different codec), add it HERE — one place, both gates inherit it.
func canaryNeedles(plain []byte) [][]byte {
	return [][]byte{
		plain,                                              // raw
		[]byte(base64.StdEncoding.EncodeToString(plain)),   // JSON []byte marshal (the real store)
		[]byte(base64.RawStdEncoding.EncodeToString(plain)),// unpadded base64 (defensive)
		[]byte(base64.URLEncoding.EncodeToString(plain)),   // url-safe base64 (defensive)
		[]byte(hex.EncodeToString(plain)),                  // hex (defensive)
	}
}

// scanVolumeForCanary walks dir and returns the number of files containing the canary in ANY encoding.
// The single canonical scanner for both L2.3 canary gates.
func scanVolumeForCanary(t *testing.T, dir string, plain []byte) int {
	t.Helper()
	needles := canaryNeedles(plain)
	hits := 0
	filepath.Walk(dir, func(p string, info os.FileInfo, err error) error {
		if err != nil || info == nil || info.IsDir() {
			return nil
		}
		b, rerr := os.ReadFile(p)
		if rerr != nil {
			return nil
		}
		for _, n := range needles {
			if bytes.Contains(b, n) {
				label := string(n[:min(8, len(n))])
				t.Logf("  HIT (%q…): %s", label, p)
				hits++
				break
			}
		}
		return nil
	})
	return hits
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
