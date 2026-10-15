//go:build gate

// Gates G-L36-e1 / G-L36-e5 — E1: "no artifact is written without a completed hold AND an S.4
// authorisation bound to that envelope id." E5: "SE-backed signature, new domain `export` (S.4 pattern)…
// any byte change fails verification." (docs/design/L2.7-L3.6-classification-export.md;
// gates/L3.6/CONTRACT.md §2/§4.)
//
// Modelled directly on gates/operator/g_operator_test.go's G-OP-a/b/c (the same confirm-boundary
// composition, S.4, for a THIRD domain-separated gate, CONTRACT.md §1). It observes the EFFECT — did
// render/record actually run? — never a proxy for "Verify was called" (docs/04 #14,#2): an unauthorised
// Export must leave render AND record unrun (CONTRACT.md §2 "Shell"), not merely return an error while a
// side effect already fired.
//
// Imports `superconductor/services/export`, which does not exist yet — RED by non-compilation, the
// correct starting state (gates/README.md).
package l36

import (
	"crypto/ed25519"
	"crypto/sha256"
	"testing"

	"superconductor/api/envelope"
	"superconductor/core/auth"
	"superconductor/services/classification"
	"superconductor/services/export"
)

func TestG36E1_ExportRunsOnValidHeldConfirmBoundToEnvelope(t *testing.T) {
	pub, priv := l36Keypair(t)
	env := l36Envelope(t, "env-e1-a", l36MixedClaims())
	dest, err := export.NewLocalDestination(t.TempDir())
	if err != nil {
		t.Fatalf("setup: %v", err)
	}

	var renderCalls, recordCalls int
	sidecar := []byte("sidecar-fixture")
	render := func(e envelope.Envelope, banner classification.Mark) (export.Artifact, error) {
		renderCalls++
		return export.Artifact{PDF: []byte("pdf-fixture"), Sidecar: sidecar, SidecarHash: sha256.Sum256(sidecar)}, nil
	}
	record := func(operatorID, envelopeID string, pdfHash, sidecarHash [32]byte, d export.Destination) error {
		recordCalls++
		return nil
	}
	s := export.NewShell(pub, render, record)

	grant, sig := l36GrantSig(priv, auth.Export, []byte(env.ID))
	confirm := export.Confirm{Held: true, Grant: grant, Sig: sig}

	if _, err := s.Export(env, classification.Mark("SECRET"), dest, confirm); err != nil {
		t.Fatalf("G-L36-e1 FAILED: a held, validly-signed, envelope-bound Export grant was refused: %v", err)
	}
	if renderCalls != 1 {
		t.Fatalf("G-L36-e1 FAILED: render ran %d times on an authorised Export, want exactly 1.", renderCalls)
	}
	if recordCalls != 1 {
		t.Fatalf("G-L36-e1 FAILED: record ran %d times on an authorised Export, want exactly 1.", recordCalls)
	}
}

func TestG36E1_ExportRefusesWithoutHoldOrGrant(t *testing.T) {
	pub, priv := l36Keypair(t)
	env := l36Envelope(t, "env-e1-b", l36MixedClaims())
	dest, err := export.NewLocalDestination(t.TempDir())
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	grant, sig := l36GrantSig(priv, auth.Export, []byte(env.ID))

	cases := []struct {
		name    string
		confirm export.Confirm
	}{
		{"valid grant but NOT held", export.Confirm{Held: false, Grant: grant, Sig: sig}},
		{"held but no signature", export.Confirm{Held: true, Grant: grant, Sig: nil}},
		{"held but garbage signature", export.Confirm{Held: true, Grant: grant, Sig: make([]byte, ed25519.SignatureSize)}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var renderCalls, recordCalls int
			render := func(e envelope.Envelope, banner classification.Mark) (export.Artifact, error) {
				renderCalls++
				return export.Artifact{}, nil
			}
			record := func(operatorID, envelopeID string, pdfHash, sidecarHash [32]byte, d export.Destination) error {
				recordCalls++
				return nil
			}
			s := export.NewShell(pub, render, record)
			if _, err := s.Export(env, classification.Mark("SECRET"), dest, c.confirm); err == nil {
				t.Fatalf("G-L36-e1 FAILED: Export succeeded with %s — the confirm boundary did not refuse it.", c.name)
			}
			if renderCalls != 0 {
				t.Fatalf("G-L36-e1 FAILED: render RAN under %s — an unauthorised export produced an artifact (docs/04 #14).", c.name)
			}
			if recordCalls != 0 {
				t.Fatalf("G-L36-e1 FAILED: record RAN under %s — an unauthorised export left a record entry.", c.name)
			}
		})
	}
}

// TestG36E5_CrossGateGrantRefused — a grant validly signed for Zeroize or OpAccess must NOT authorise
// Export: export is its OWN domain (E5, S.4's rule), reusing core/auth's existing cross-gate separation
// at THIS composition (gates/operator's G-OP-c, for the third gate).
func TestG36E5_CrossGateGrantRefused(t *testing.T) {
	pub, priv := l36Keypair(t)
	env := l36Envelope(t, "env-e5-a", l36MixedClaims())
	dest, err := export.NewLocalDestination(t.TempDir())
	if err != nil {
		t.Fatalf("setup: %v", err)
	}

	for _, wrongGate := range []auth.Gate{auth.Zeroize, auth.OpAccess} {
		t.Run(string(wrongGate), func(t *testing.T) {
			grant, sig := l36GrantSig(priv, wrongGate, []byte(env.ID))
			// Sanity: the signature really does verify for ITS OWN gate, so the refusal below is the
			// composition rejecting a WRONG-GATE grant, not a bad signature.
			if err := auth.Verify(pub, grant, sig); err != nil {
				t.Fatalf("G-L36-e5 PRECONDITION broken: the %s grant/sig should verify for its own gate: %v", wrongGate, err)
			}
			var renderCalls int
			render := func(e envelope.Envelope, banner classification.Mark) (export.Artifact, error) {
				renderCalls++
				return export.Artifact{}, nil
			}
			record := func(operatorID, envelopeID string, pdfHash, sidecarHash [32]byte, d export.Destination) error {
				return nil
			}
			s := export.NewShell(pub, render, record)
			confirm := export.Confirm{Held: true, Grant: grant, Sig: sig}
			if _, err := s.Export(env, classification.Mark("SECRET"), dest, confirm); err == nil {
				t.Fatalf("G-L36-e5 FAILED: a %s-gate grant authorised EXPORT — cross-gate replay (S.4's v1 defect, one domain over).", wrongGate)
			}
			if renderCalls != 0 {
				t.Fatalf("G-L36-e5 FAILED: render ran under a %s-gate grant presented to Export.", wrongGate)
			}
		})
	}
}

// TestG36E1_GrantBoundToADifferentEnvelopeRefused — CONTRACT.md §2: "Grant.Payload == []byte(e.ID) (E1,
// bound to THIS envelope)". A validly-signed Export grant for envelope A must not authorise exporting
// envelope B — otherwise one confirmed export "spends" its signature across every report in the store.
func TestG36E1_GrantBoundToADifferentEnvelopeRefused(t *testing.T) {
	pub, priv := l36Keypair(t)
	envA := l36Envelope(t, "env-e1-A", l36MixedClaims())
	envB := l36Envelope(t, "env-e1-B", l36MixedClaims())
	dest, err := export.NewLocalDestination(t.TempDir())
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	grantForA, sigForA := l36GrantSig(priv, auth.Export, []byte(envA.ID))

	var renderCalls int
	render := func(e envelope.Envelope, banner classification.Mark) (export.Artifact, error) {
		renderCalls++
		return export.Artifact{}, nil
	}
	record := func(operatorID, envelopeID string, pdfHash, sidecarHash [32]byte, d export.Destination) error {
		return nil
	}
	s := export.NewShell(pub, render, record)
	confirm := export.Confirm{Held: true, Grant: grantForA, Sig: sigForA}

	if _, err := s.Export(envB, classification.Mark("SECRET"), dest, confirm); err == nil {
		t.Fatal("G-L36-e1 FAILED: a grant bound to envelope A authorised exporting envelope B.")
	}
	if renderCalls != 0 {
		t.Fatal("G-L36-e1 FAILED: render ran while exporting envelope B under a grant bound to envelope A.")
	}

	// Sanity: the SAME grant, presented against the envelope it is actually bound to, must succeed —
	// proves the refusal above is the envelope-binding check, not a broken fixture.
	if _, err := s.Export(envA, classification.Mark("SECRET"), dest, confirm); err != nil {
		t.Fatalf("G-L36-e1 PRECONDITION broken: the grant bound to envelope A was refused for envelope A itself: %v", err)
	}
}
