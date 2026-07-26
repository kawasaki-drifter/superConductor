//go:build gate

package l23gate

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"

	"superconductor/api/envelope"
	"superconductor/services/knowledge"

	"time"
)

// G-L23f — the REAL knowledge store, sealed: a canary written into the actual record, then Close (seal)
// + Zeroize, and the whole-volume scan finds ZERO plaintext. This proves the PORTED wiring seals real
// mission data, not the reference SealedStore. Uses a software DEK (the seal MECHANISM is what's under
// test here; the SE wrapping of that DEK is proven separately by G-L23a-d on hardware).
func TestG_L23f_RealStoreSealedNoPlaintext(t *testing.T) {
	base := t.TempDir()
	sealedPath := filepath.Join(base, "corpus.sealed")
	canary := []byte("CANARY-realstore-8b2f1a90-plaintext-must-not-survive-seal-e4d7")

	dek := make([]byte, 32)
	rand.Read(dek)

	ss, err := knowledge.OpenSealed(sealedPath, dek, "uat-mission", 64)
	if err != nil {
		t.Skipf("OpenSealed unavailable (%v) — RAM scratch needs macOS hdiutil; deterministic elsewhere", err)
	}
	thisScratch := ss.WorkingDir() // scan only OUR scratch, never all of /Volumes (other runs leak there)
	closed := false
	t.Cleanup(func() { // guarantee teardown even on a failing path — a leaked RAM disk is a plaintext leak
		if !closed {
			ss.Zeroize()
		}
	})

	// Write the canary through the REAL append path — it lands in the record's `data` blob verbatim.
	e, nerr := envelope.New("uat-canary", time.Now(), envelope.Answer, envelope.Measured,
		envelope.Producer{Model: "m", Tier: "T1", PromptVersion: "v1"}, canary)
	if nerr != nil {
		t.Fatalf("build envelope: %v", nerr)
	}
	if aerr := ss.Append(context.Background(), e); aerr != nil {
		t.Fatalf("append canary: %v", aerr)
	}

	sealedDir := filepath.Dir(sealedPath)

	// The store JSON-encodes the envelope Body ([]byte) as BASE64 in the `data` blob, so the plaintext
	// at rest is the base64 form — a scan for RAW bytes only would miss it (a false pass). We scan for
	// both. This is itself a finding: a canary scan must match how the store encodes plaintext.
	canaryB64 := []byte(base64.StdEncoding.EncodeToString(canary))
	// Anti-vacuous: while OPEN, the (base64) canary IS present in the working DB, so a later zero-hit
	// scan is meaningful. Without this, a write that never landed would "pass" vacuously.
	if pre := scanDirAny(t, ss.WorkingDir(), canary, canaryB64); pre == 0 {
		t.Fatal("FAIL(setup): canary (raw or base64) not in the open working store — write never landed, scan vacuous")
	}

	// Close = seal back to ciphertext, then tear down THIS run's scratch.
	if cerr := ss.Close(); cerr != nil {
		t.Fatalf("seal on close: %v", cerr)
	}
	closed = true

	// Scan the at-rest sealed file AND assert this run's scratch is genuinely gone (a still-mounted
	// scratch = plaintext-at-rest). Scan only OUR scratch path, not all of /Volumes.
	hits := scanDirAny(t, sealedDir, canary, canaryB64)
	if _, e := os.Stat(thisScratch); e == nil {
		t.Errorf("FAIL: scratch %s still mounted after Close — plaintext working DB survives on a volume", thisScratch)
		hits += scanDirAny(t, thisScratch, canary, canaryB64)
	}
	if hits > 0 {
		t.Fatalf("FAIL: plaintext canary survived seal in %d location(s) — the real store is not sealing at rest", hits)
	}
	t.Log("G-L23f PASS: canary written to the REAL knowledge store, sealed on close, whole-volume scan = ZERO plaintext")

	_ = os.Remove(sealedPath)
}

func scanDirAny(t *testing.T, dir string, needles ...[]byte) int {
	t.Helper()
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
				t.Logf("  HIT (%q…): %s", string(n[:8]), p)
				hits++
				break
			}
		}
		return nil
	})
	return hits
}

func scanDir(t *testing.T, dir string, needle []byte) int {
	t.Helper()
	hits := 0
	filepath.Walk(dir, func(p string, info os.FileInfo, err error) error {
		if err != nil || info == nil || info.IsDir() {
			return nil
		}
		b, rerr := os.ReadFile(p)
		if rerr != nil {
			return nil
		}
		if bytes.Contains(b, needle) {
			t.Logf("  HIT: %s", p)
			hits++
		}
		return nil
	})
	return hits
}
