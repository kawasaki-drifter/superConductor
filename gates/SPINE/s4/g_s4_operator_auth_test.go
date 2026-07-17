//go:build gate

// Gate SPINE S.4 — operator auth: domain separation & payload binding.
// docs/02-DELIVERABLES.md §D-SPINE S.4.
//
// Written before the implementation, against ../CONTRACT.md, without reading any code.
//
// LOGIC-ONLY, and declared so at design time (docs/02 §0, docs/03 §4). The Secure-Enclave
// identity binding is LIVE and NOT gated here — the SE API surface is unspecified in docs/. What
// is gated is the property INDEPENDENT of where the key lives: the bytes that get signed are
// domain-separated per gate and bound to the exact payload, so a zeroize authorisation is useless
// for op-access. That is the v1 defect verbatim: one scheme shared across two gates, and only
// separate maps prevented cross-gate replay. This observes the SIGNED BYTES, which needs no key.
package s4

import (
	"bytes"
	"testing"

	"superconductor/core/auth"
)

// G-S4a — DOMAIN SEPARATION. The same payload and nonce under two different gates must produce
// DIFFERENT signing inputs, so a signature captured for one gate cannot authorise the other.
func TestGS4a_GatesAreDomainSeparated(t *testing.T) {
	payload := []byte("mission-alpha")
	nonce := []byte("nonce-123")

	z := auth.SigningInput(auth.Grant{Gate: auth.Zeroize, Payload: payload, Nonce: nonce})
	o := auth.SigningInput(auth.Grant{Gate: auth.OpAccess, Payload: payload, Nonce: nonce})

	if bytes.Equal(z, o) {
		t.Fatal("G-S4a FAILED: zeroize and op-access produced the SAME signing input for identical payload " +
			"and nonce.\nThen a signature authorising one authorises the other — the exact v1 cross-gate " +
			"replay, where one scheme was shared across two gates. Each gate is its own domain.")
	}
}

// G-S4b — PAYLOAD BINDING. The signature is bound to WHAT was authorised, not a bare nonce.
// Two different payloads under the same gate and nonce must differ.
func TestGS4b_BoundToPayloadNotBareNonce(t *testing.T) {
	nonce := []byte("nonce-123")
	a := auth.SigningInput(auth.Grant{Gate: auth.Zeroize, Payload: []byte("wipe:store"), Nonce: nonce})
	b := auth.SigningInput(auth.Grant{Gate: auth.Zeroize, Payload: []byte("wipe:everything"), Nonce: nonce})

	if bytes.Equal(a, b) {
		t.Fatal("G-S4b FAILED: two different payloads produced the same signing input. The signature is bound " +
			"to a bare nonce, not to what was authorised — so an operator who approved wiping one scope has, " +
			"by replay, approved wiping another. Bind the signature to the payload.")
	}
}

// G-S4c — NONCE BINDING (freshness). A different nonce must change the signing input, or a single
// approval is replayable forever.
func TestGS4c_BoundToNonce(t *testing.T) {
	payload := []byte("mission-alpha")
	a := auth.SigningInput(auth.Grant{Gate: auth.OpAccess, Payload: payload, Nonce: []byte("n1")})
	b := auth.SigningInput(auth.Grant{Gate: auth.OpAccess, Payload: payload, Nonce: []byte("n2")})
	if bytes.Equal(a, b) {
		t.Fatal("G-S4c FAILED: two different nonces produced the same signing input. Without nonce binding a " +
			"single authorisation is replayable indefinitely.")
	}
}

// G-S4d — UNAMBIGUOUS ENCODING. Field boundaries cannot be re-split.
//
// A naive gate|payload|nonce concatenation collides: gate="a",payload="bc" and
// gate="ab",payload="c" hash identically, so an attacker who controls one field can forge
// another. The encoding must be length-delimited. This is a real, classic signing-scheme bug.
func TestGS4d_EncodingIsUnambiguous(t *testing.T) {
	// Same nonce; the gate/payload split differs but naive concatenation would be identical.
	a := auth.SigningInput(auth.Grant{Gate: auth.Gate("a"), Payload: []byte("bc"), Nonce: []byte("n")})
	b := auth.SigningInput(auth.Grant{Gate: auth.Gate("ab"), Payload: []byte("c"), Nonce: []byte("n")})
	if bytes.Equal(a, b) {
		t.Fatal("G-S4d FAILED: ('a','bc') and ('ab','c') produced the same signing input. The encoding is a " +
			"raw concatenation and its field boundaries can be re-split — an attacker who controls one field " +
			"forges another. Length-delimit every field.")
	}
}
