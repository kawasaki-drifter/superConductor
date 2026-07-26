//go:build darwin && cgo

package l23gate

import (
	"bytes"
	"superconductor/services/seal"
	"crypto/rand"
	"errors"
	"testing"
)

// G-L23a — docs/02 L2.3 REFUSE gate: a software P-256 key with the right shape must be REFUSED as the
// wrapping key. v1 accepted one and logged "Secure Enclave (non-extractable wrapping key)" over it.
func TestG_L23a_SoftwareKeyRefused(t *testing.T) {
	sw, err := seal.NewSoftwareKey()
	if err != nil {
		t.Fatalf("setup: software key: %v", err)
	}
	defer sw.Release()
	dek := make([]byte, 32)
	rand.Read(dek)
	_, err = seal.SealDEK(sw, dek)
	if !errors.Is(err, seal.ErrNotSEResident) {
		t.Fatalf("FAIL: software wrapping key was NOT refused (v1 defect) — got err=%v", err)
	}
	t.Log("G-L23a PASS: software P-256 wrapping key REFUSED (not SE-resident)")
}

// G-L23b — docs/00 §3 seal round-trip on real SE: a DEK sealed under the SE key unseals to the same
// bytes, and the wrapping key is genuinely SE-resident (proves the seal is real, not a software impostor).
func TestG_L23b_SESealRoundTrip(t *testing.T) {
	se, err := seal.NewSEKey()
	if err != nil {
		t.Skipf("SE unavailable (%v) — run signed with an Apple Development identity on Apple Silicon", err)
	}
	defer se.Release()
	dek := make([]byte, 32)
	rand.Read(dek)
	sealed, err := seal.SealDEK(se, dek)
	if err != nil {
		t.Fatalf("FAIL: sealing under a real SE key errored: %v", err)
	}
	if bytes.Equal(sealed, dek) {
		t.Fatal("FAIL: sealed blob equals plaintext DEK — not encrypted")
	}
	out, err := seal.UnsealDEK(se, sealed)
	if err != nil {
		t.Fatalf("FAIL: unseal of a genuine blob failed: %v", err)
	}
	if !bytes.Equal(out, dek) {
		t.Fatal("FAIL: unsealed DEK != original")
	}
	t.Log("G-L23b PASS: DEK sealed under SE key + unsealed round-trip; wrapping key SE-resident")
}

// G-L23c — docs/00 §3 FAIL-CLOSED: a tampered sealed blob must REFUSE to unseal, never degrade to open.
func TestG_L23c_TamperFailsClosed(t *testing.T) {
	se, err := seal.NewSEKey()
	if err != nil {
		t.Skipf("SE unavailable (%v)", err)
	}
	defer se.Release()
	dek := make([]byte, 32)
	rand.Read(dek)
	sealed, err := seal.SealDEK(se, dek)
	if err != nil {
		t.Fatalf("setup seal: %v", err)
	}
	// Flip a byte in the middle of the sealed blob.
	tampered := append([]byte(nil), sealed...)
	tampered[len(tampered)/2] ^= 0xFF
	_, err = seal.UnsealDEK(se, tampered)
	if !errors.Is(err, seal.ErrUnsealTamper) {
		t.Fatalf("FAIL: tampered blob did NOT fail closed — got err=%v (a store that unseals tampered data is broken)", err)
	}
	t.Log("G-L23c PASS: tampered sealed blob REFUSED (fail closed, no degrade-to-open)")
}

// G-L23d — docs/00 §3 CRYPTO-SHRED: after the SE key is gone, a blob sealed under it can never unseal.
// (Ephemeral proxy for zeroize: destroying the key destroys access to the data, mathematically.)
func TestG_L23d_CryptoShred(t *testing.T) {
	se, err := seal.NewSEKey()
	if err != nil {
		t.Skipf("SE unavailable (%v)", err)
	}
	dek := make([]byte, 32)
	rand.Read(dek)
	sealed, err := seal.SealDEK(se, dek)
	if err != nil {
		t.Fatalf("setup seal: %v", err)
	}
	// Crypto-shred: release the only handle to the SE key. A DIFFERENT SE key cannot unseal it.
	se.Release()
	other, err := seal.NewSEKey()
	if err != nil {
		t.Skipf("SE unavailable for shred check (%v)", err)
	}
	defer other.Release()
	_, err = seal.UnsealDEK(other, sealed)
	if err == nil {
		t.Fatal("FAIL: a blob sealed under the destroyed key unsealed under a DIFFERENT key — crypto-shred broken")
	}
	t.Log("G-L23d PASS: blob sealed under a destroyed SE key cannot be unsealed by another key (crypto-shred)")
}
