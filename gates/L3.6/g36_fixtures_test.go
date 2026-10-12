//go:build gate

// Shared fixtures for gates/L3.6 (E1–E9). Kept in one file, same reasoning gates/operator's
// g_operator_test.go gives for its own keypair()/grantSig() helpers: one copy, not one per gate file.
//
// Imports `superconductor/services/export`, which does not exist yet — RED by non-compilation, the
// correct starting state (gates/README.md).
package l36

import (
	"crypto/ed25519"
	"encoding/json"
	"testing"
	"time"

	"superconductor/api/envelope"
	"superconductor/api/grounding"
	"superconductor/core/auth"
	"superconductor/services/classification"
)

// l36Keypair returns a fresh ed25519 keypair. The public half is handed to export.NewShell; production
// holds the private half in the Secure Enclave (LIVE, S.4 pattern, H-L36-home carve-out CONTRACT.md §3) —
// here it signs grants in-process, which is the key-INDEPENDENT property this gate observes.
func l36Keypair(t *testing.T) (pub []byte, priv ed25519.PrivateKey) {
	t.Helper()
	pk, sk, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatalf("keygen: %v", err)
	}
	return pk, sk
}

// l36GrantSig mints a grant for gate g, bound to payload, and a VALID signature over its domain-separated
// signing input — exactly what a real SE-held Signer would produce.
func l36GrantSig(priv ed25519.PrivateKey, g auth.Gate, payload []byte) (auth.Grant, []byte) {
	grant := auth.Grant{Gate: g, Payload: payload, Nonce: []byte("nonce-1")}
	return grant, ed25519.Sign(priv, auth.SigningInput(grant))
}

// l36Scheme is a small, realistic facility scheme for fixtures — ascending by sensitivity, as
// gates/L2.7/CONTRACT.md §2 freezes.
func l36Scheme(t *testing.T) classification.Scheme {
	t.Helper()
	s, err := classification.NewScheme([]classification.Mark{"OFFICIAL", "SECRET", "TOP SECRET"})
	if err != nil {
		t.Fatalf("l36Scheme: %v", err)
	}
	return s
}

// l36Envelope builds a real Kind=Report envelope whose Body is json.Marshal(claims) — the exact shape
// services/agent.AssembleReport produces (report.go: "Body carries the emitted lines as the report's real
// content"), not a hand-built stand-in. id defaults to a fixed, non-empty value when empty.
func l36Envelope(t *testing.T, id string, claims []grounding.Claim) envelope.Envelope {
	t.Helper()
	if id == "" {
		id = "env-fixture-1"
	}
	body, err := json.Marshal(claims)
	if err != nil {
		t.Fatalf("l36Envelope: marshal claims: %v", err)
	}
	classes := make([]envelope.Class, len(claims))
	for i, c := range claims {
		classes[i] = c.Class
	}
	env, err := envelope.New(id, time.Now(), envelope.Report, grounding.Derive(classes...),
		envelope.Producer{Model: "fixture-model", Tier: "fixture-tier", PromptVersion: "v0"}, body)
	if err != nil {
		t.Fatalf("l36Envelope: %v", err)
	}
	return env
}

// l36MixedClaims is one of each shape RenderFunc must be faithful to: a cited MEASURED line, a
// text-intact UNGROUNDED line (ANSWER-style downgrade, citation present but not surviving), and a literal
// UNKNOWN line (REPORT-style, no citation at all) — the exact three states docs/design names for E3.
func l36MixedClaims() []grounding.Claim {
	return []grounding.Claim{
		{Text: "The pump is rated at 220 LPM.", Citations: []string{"chunk-secret-1"}, Class: envelope.Measured},
		{Text: "This is likely a seasonal pattern.", Citations: nil, Class: envelope.Ungrounded},
		{Text: "UNKNOWN", Citations: nil, Class: envelope.Ungrounded},
	}
}
