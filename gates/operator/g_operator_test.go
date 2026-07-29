//go:build gate

// Gates G-OP-a … G-OP-d — the operator-auth privileged surface composition.
// BUILD-QUEUE Phase 5 / Track B (the recovery-shell / zeroize slice).
// docs/01-ARCHITECTURE.md §6; docs/02-DELIVERABLES.md §D-SPINE S.4/S.5 + §D-L5 L5.6;
// gates/operator/CONTRACT.md.
//
// Written against the docs and the ALREADY-BUILT cores (core/auth, services/guard), WITHOUT reading
// any composition implementation — services/operator does not exist yet. This gate imports the real
// auth/guard cores and the proposed operator.Shell seam, so it does NOT COMPILE until the builder
// lands services/operator. A gate that does not compile is RED (gates/README.md) — the correct
// starting state, not a bug.
//
// It gates the COMPOSITION (the operational-done bar), not the units (S.4/S.5 already accepted): an
// irreversible/privileged effect must fire IFF a domain-separated operator grant for ITS OWN gate
// verifies, and op-access must route through guard.Active. It observes the EFFECT (did shred run?
// which layers are on?), never a proxy for "Verify was called" (docs/04 #14,#2).
package operatorgate

import (
	"crypto/ed25519"
	"errors"
	"testing"

	"superconductor/core/auth"
	"superconductor/services/guard"
	"superconductor/services/operator"
)

// keypair returns a fresh ed25519 keypair. The public half is handed to the shell; production holds
// the private half in the Secure Enclave (LIVE, S.4) — here it signs grants in-process, which is the
// key-INDEPENDENT property the gate observes.
func keypair(t *testing.T) (pub []byte, priv ed25519.PrivateKey) {
	t.Helper()
	pk, sk, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatalf("keygen: %v", err)
	}
	return pk, sk
}

// grantSig mints a grant for gate g and a VALID signature over its domain-separated signing input.
// The signing input is the production scheme (auth.SigningInput), so the signature is exactly what a
// real SE-held Signer would produce — the gate/payload/nonce are all bound.
func grantSig(priv ed25519.PrivateKey, g auth.Gate) (auth.Grant, []byte) {
	grant := auth.Grant{Gate: g, Payload: []byte("scope-alpha"), Nonce: []byte("nonce-1")}
	return grant, ed25519.Sign(priv, auth.SigningInput(grant))
}

// shredHook returns a shred func that flips *ran when it runs, so the gate sees the DESTRUCTIVE
// EFFECT itself (docs/04 #14), not whether Verify happened to be called.
func shredHook() (func() error, *bool) {
	var ran bool
	return func() error { ran = true; return nil }, &ran
}

// G-OP-a — Zeroize fires the shred ONLY on a valid Zeroize-gate grant (CONTRACT effect 1).
func TestGOpA_ZeroizeRunsOnValidGrant(t *testing.T) {
	pub, priv := keypair(t)
	shred, ran := shredHook()
	s := operator.NewShell(pub, shred)

	grant, sig := grantSig(priv, auth.Zeroize)
	if err := s.Zeroize(grant, sig); err != nil {
		t.Fatalf("G-OP-a FAILED: a valid Zeroize grant was refused: %v.", err)
	}
	if !*ran {
		t.Fatal("G-OP-a FAILED: a valid Zeroize grant verified but the crypto-shred did NOT run — the effect was not wired to the authorization.")
	}
}

// G-OP-b — Zeroize REFUSES without a valid grant, and the shred does NOT run (CONTRACT effect 2).
// The irreversible act firing unauthorized is the silent-effect lie at its most dangerous (docs/04 #14).
func TestGOpB_ZeroizeRefusesWithoutGrant(t *testing.T) {
	pub, priv := keypair(t)
	grant, _ := grantSig(priv, auth.Zeroize)

	// No signature at all.
	shred, ran := shredHook()
	s := operator.NewShell(pub, shred)
	if err := s.Zeroize(grant, nil); err == nil {
		t.Fatal("G-OP-b FAILED: Zeroize with NO signature was not refused.")
	}
	if *ran {
		t.Fatal("G-OP-b FAILED: the volume was crypto-shredded with NO operator signature — the irreversible act fired unauthorized (docs/04 #14).")
	}

	// A garbage signature of the right length.
	shred2, ran2 := shredHook()
	s2 := operator.NewShell(pub, shred2)
	if err := s2.Zeroize(grant, make([]byte, ed25519.SignatureSize)); err == nil {
		t.Fatal("G-OP-b FAILED: Zeroize with a garbage signature was not refused.")
	}
	if *ran2 {
		t.Fatal("G-OP-b FAILED: the volume was crypto-shredded under a garbage signature — the effect ran on a signature that does not verify.")
	}
}

// G-OP-c — cross-gate domain separation, observed at the COMPOSITION (CONTRACT effect 3; the v1
// defect, S.4). A grant VALIDLY signed for one gate must not authorize the OTHER gate's action.
// S.4 gates that the signed bytes differ; THIS gates that the shell passes the correct gate to
// Verify and honours the verdict.
func TestGOpC_CrossGateReplayRefused(t *testing.T) {
	pub, priv := keypair(t)

	// A valid OpAccess grant presented to Zeroize -> refused, shred does NOT run.
	opGrant, opSig := grantSig(priv, auth.OpAccess)
	shred, ran := shredHook()
	s := operator.NewShell(pub, shred)
	// Sanity: the signature really is valid for the OpAccess gate (so the refusal below is the
	// composition rejecting a WRONG-GATE grant, not an invalid signature).
	if err := auth.Verify(pub, opGrant, opSig); err != nil {
		t.Fatalf("G-OP-c PRECONDITION broken: the OpAccess grant/sig should verify for its own gate: %v.", err)
	}
	if err := s.Zeroize(opGrant, opSig); err == nil {
		t.Fatal("G-OP-c FAILED: an OpAccess-gate grant authorized ZEROIZE — cross-gate replay, the v1 defect (S.4).")
	}
	if *ran {
		t.Fatal("G-OP-c FAILED: the volume was shredded under an OpAccess-gate grant — the shell did not bind the action to its own gate.")
	}

	// Symmetrically: a valid Zeroize grant presented to EngageOpAccess -> refused, mode stays off.
	zGrant, zSig := grantSig(priv, auth.Zeroize)
	shred2, _ := shredHook()
	s2 := operator.NewShell(pub, shred2)
	if err := s2.EngageOpAccess(zGrant, zSig); err == nil {
		t.Fatal("G-OP-c FAILED: a Zeroize-gate grant engaged OP-ACCESS — cross-gate replay in the other direction.")
	}
	if !s2.Guard(guard.ContentRefusal) {
		t.Fatal("G-OP-c FAILED: op-access engaged under a Zeroize-gate grant — ContentRefusal was turned off without a valid OpAccess grant.")
	}
}

// G-OP-d — op-access engagement is auth-gated AND routed through guard.Active (CONTRACT effect 4, S.5).
// Walks the full (layer × engaged?) table so a shell that hard-codes "op-access => everything off"
// instead of calling guard.Active reddens.
func TestGOpD_OpAccessGatedAndRoutedThroughActive(t *testing.T) {
	// The four layers that PROTECT the operator — on in EVERY mode (S.5).
	alwaysOn := []struct {
		l    guard.Layer
		name string
	}{
		{guard.InjectionDefense, "InjectionDefense"},
		{guard.TierIsolation, "TierIsolation"},
		{guard.GroundingGuard, "GroundingGuard"},
		{guard.ConfirmBoundary, "ConfirmBoundary"},
	}
	// The two layers op-access is ALLOWED to turn off.
	toggled := []struct {
		l    guard.Layer
		name string
	}{
		{guard.ContentRefusal, "ContentRefusal"},
		{guard.OutputRedaction, "OutputRedaction"},
	}

	// Before engagement: refusals are ON by default (the safe direction), everything active.
	pub, priv := keypair(t)
	shred, _ := shredHook()
	s := operator.NewShell(pub, shred)
	for _, c := range append(append([]struct {
		l    guard.Layer
		name string
	}{}, alwaysOn...), toggled...) {
		if !s.Guard(c.l) {
			t.Fatalf("G-OP-d FAILED: %s was INACTIVE before op-access was ever engaged — the default is not the protective set (S.5).", c.name)
		}
	}

	// A bad engagement attempt must NOT turn anything off.
	badGrant := auth.Grant{Gate: auth.OpAccess, Payload: []byte("x"), Nonce: []byte("y")}
	if err := s.EngageOpAccess(badGrant, make([]byte, ed25519.SignatureSize)); err == nil {
		t.Fatal("G-OP-d FAILED: EngageOpAccess with a garbage signature was not refused.")
	}
	for _, c := range toggled {
		if !s.Guard(c.l) {
			t.Fatalf("G-OP-d FAILED: %s was turned off by a REFUSED engagement — op-access engaged without a valid grant.", c.name)
		}
	}

	// A valid OpAccess grant engages the mode: the two toggled layers go off, the four protective
	// layers STAY ON — "unrestricted access, never an unrestricted system" (docs/01 §6).
	grant, sig := grantSig(priv, auth.OpAccess)
	if err := s.EngageOpAccess(grant, sig); err != nil {
		t.Fatalf("G-OP-d FAILED: a valid OpAccess grant was refused: %v.", err)
	}
	for _, c := range alwaysOn {
		if !s.Guard(c.l) {
			t.Fatalf("G-OP-d FAILED: op-access turned OFF %s — that makes it an unrestricted SYSTEM, not unrestricted access (S.5).", c.name)
		}
	}
	for _, c := range toggled {
		if s.Guard(c.l) {
			t.Fatalf("G-OP-d FAILED: op-access is engaged but %s is still active — the mode did not route through guard.Active.", c.name)
		}
	}
}

// G-OP-e — OPEN-FINDINGS 24ZERO-P2, ADDED 2026-07-29 (change log). A SHRED THAT DID NOT HAPPEN MUST NOT BE
// REPORTED AS ONE.
//
// Every gate above hands the shell a shred hook that returns nil, so nothing in this unit had ever asked
// what the shell does when the irreversible act FAILS. It answers correctly today (`return s.shred()`),
// and that was never observed — which is how `keyShred`'s unconditional `return nil` two layers down went
// nine commits without anyone noticing that the whole chain reports success by construction.
//
// The chain is keyShred ∘ shredEffect ∘ Shell.Zeroize ∘ handleOperatorZeroize, and 24ZERO-P2 fix property
// (4) says the observer belongs on the COMPOSITION rather than the leaf. This gate holds the one link that
// a deterministic test on an unbundled host can reach: an AUTHORISED zeroize whose shred fails is a
// failure, and the failure the caller sees must be the shred's own — `handleOperatorZeroize` answers
// `{"zeroized":true}` for exactly one thing, a nil return from here.
//
// The handler's own status mapping (a failed shred is NOT a refused grant, so it may not be a 401) is
// frozen in gates/zeroize-shred/CONTRACT.md §3 and is not observable from here: `main` cannot be imported.
// Said out loud rather than implied.
func TestGOpE_AnAuthorisedShredThatFailsIsNotSuccess(t *testing.T) {
	pub, priv := keypair(t)
	boom := errors.New("cryptoshred: 1 of 2 halves survived: Secure-Enclave wrapping key (OSStatus -25308)")
	var ran bool
	s := operator.NewShell(pub, func() error { ran = true; return boom })

	grant, sig := grantSig(priv, auth.Zeroize)
	err := s.Zeroize(grant, sig)
	if !ran {
		t.Fatal("G-OP-e SETUP: the shred never ran, so this gate is not observing a failing shred (see G-OP-a).")
	}
	if err == nil {
		t.Fatal("G-OP-e FAILED (24ZERO-P2): the operator's grant was valid, the crypto-shred FAILED, and " +
			"Zeroize returned nil.\n\n" +
			"handleOperatorZeroize answers 200 {\"zeroized\":true} on precisely that nil. The mission is " +
			"still recoverable under a key that never died, sealed.Zeroize() has scrubbed the plaintext so " +
			"the box looks shredded, and the operator has been told at the confirm boundary that it is " +
			"destroyed. docs/00 §3 — destroying the key destroys the data, mathematically, not physically.")
	}
	if !errors.Is(err, boom) {
		t.Fatalf("G-OP-e FAILED: Zeroize refused with %v, which does not wrap the shred's own error. The "+
			"cause is what tells an operator whether to unlock the keychain and retry (-25308) or that this "+
			"binary can never shred (-34018), and which half survived. A refusal that replaces the cause "+
			"with a generic one is a partial shred reported as an authorization problem.", err)
	}
}
