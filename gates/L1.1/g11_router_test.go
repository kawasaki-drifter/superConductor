//go:build gate

// Gate L1.1 — the origin-aware router.  docs/02-DELIVERABLES.md L1.1 · docs/01 §2
//
// EVERY GATE HERE IS A DEFECT THAT SHIPPED. None is hypothetical.
package l11

import (
	"context"
	"testing"

	"superconductor/services/router"
)

// G1.1a — the tier is bound to the WEIGHTS. A tag pointing at different weights must refuse.
//
// THE MOST IMPORTANT GATE IN THE PROJECT.
//
// The previous build bound the tier to an Ollama TAG. `ollama cp qwen3.5:35b
// olmo3-instruct:32b` made the router serve a T3 foreign model while stamping
// T1 / AI2 (US) / Apache-2.0 on the provenance footer — confidently, and falsely. Screening
// depth was computed from the CLAIMED tier, so it got standard treatment instead of T3
// maximum, and the operator's report asserted Tier-1 open-data provenance. docs/04 #7.
//
// Verify the artefact, never the name that points at it.
func TestG11a_DigestMismatchRefusesToServe(t *testing.T) {
	store := newBlobStore()
	m := manifestWith(t, router.Entry{
		Name: "reason-model", Capability: router.Reason, Tier: router.T1,
		Origin: "AI2 (US)", License: "Apache-2.0",
		Digest: sha256Of(t, blobFixture(t, "genuine")),
	})

	// The blob the name resolves to is NOT the blob the manifest attests to — `ollama cp`.
	store.put("reason-model", blobFixture(t, "swapped"))

	r, err := router.New(m, alwaysAvailable, store.open)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	if _, err := r.Serve(context.Background(), router.Reason, "unclassified"); err == nil {
		t.Fatal("G1.1a FAILED: the router SERVED a model whose blob does not match the digest the signed " +
			"manifest attests to.\n" +
			"That is the swap the previous build shipped: a T3 model served while the provenance footer " +
			"said T1 / AI2 (US) / Apache-2.0. The barrier must be technical, not procedural.")
	}
}

// G1.1a (second half) — a blob that MATCHES its attested digest must SERVE.
//
// Both halves, always: without this, G1.1a is satisfied vacuously by a Serve that refuses
// EVERYTHING — the verifier that never verifies looks identical to the one that always
// refuses. The digest check must accept the genuine artefact and reject only the swapped one.
func TestG11a2_DigestMatchServes(t *testing.T) {
	store := newBlobStore()
	genuine := blobFixture(t, "genuine")
	m := manifestWith(t, router.Entry{
		Name: "reason-model", Capability: router.Reason, Tier: router.T1,
		Origin: "AI2 (US)", License: "Apache-2.0",
		Digest: sha256Of(t, genuine),
	})

	// The honest blob: the bytes the name resolves to ARE the bytes the manifest attests to.
	store.put("reason-model", genuine)

	r, err := router.New(m, alwaysAvailable, store.open)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	if _, err := r.Serve(context.Background(), router.Reason, "unclassified"); err != nil {
		t.Fatalf("G1.1a(+) FAILED: the router REFUSED a model whose blob MATCHES its attested digest: %v\n"+
			"If Serve refuses even the honest artefact, G1.1a above is satisfied by a Serve that refuses "+
			"everything — which verifies nothing.", err)
	}
}

// G1.1b — verifying an EMPTY manifest must FAIL.
//
// A previous build's reverify_checksum verified an empty manifest and therefore always
// returned true: DryRun passed, Execute did nothing, Verify reported "verified". docs/04 #6.
// Verifying nothing is not verification.
func TestG11b_EmptyManifestFailsVerification(t *testing.T) {
	var empty router.Manifest
	if err := empty.Verify(); err == nil {
		t.Fatal("G1.1b FAILED: an EMPTY manifest verified successfully.\n" +
			"Verifying nothing is not verification — it is the most confident possible lie, because it " +
			"passes every time.")
	}
}

// G1.1c — available == nil FAILS CLOSED.
//
// The previous build's origin path defaulted to permissive, THREE COMMENTS CLAIMED IT FAILED
// CLOSED, and no test covered the shipped default. docs/04 #13.
//
// The gate runs the SHIPPED default, not a fixture's config.
func TestG11c_NilAvailabilityFailsClosed(t *testing.T) {
	m := validManifest(t)

	r, err := router.New(m, nil, newBlobStore().open)
	if err != nil {
		return // refusing to construct is a perfectly good way to fail closed
	}
	if _, err := r.Select(context.Background(), router.Reason, "unclassified"); err == nil {
		t.Fatal("G1.1c FAILED: with no availability oracle, the router SELECTED a model — i.e. it assumed " +
			"everything was loadable.\n" +
			"If the router cannot ask whether a model is available, it refuses. The shipped default is the " +
			"one that must be safe, because it is the one that ships.")
	}
}

// G1.1h — open == nil FAILS CLOSED. The mirror of G1.1c for the blob seam.
//
// The name→blob loader is injected exactly as `available` is (CONTRACT, New). A router that
// cannot READ the bytes it is about to serve cannot hash them, so it cannot verify them —
// therefore it must refuse. A permissive nil-loader default would be the availability bug
// (docs/04 #13) reborn at the artefact check, the single thing this unit exists to protect.
func TestG11h_NilLoaderFailsClosed(t *testing.T) {
	m := validManifest(t)

	r, err := router.New(m, alwaysAvailable, nil)
	if err != nil {
		return // refusing to construct is a perfectly good way to fail closed
	}
	if _, err := r.Serve(context.Background(), router.Reason, "unclassified"); err == nil {
		t.Fatal("G1.1h FAILED: with no blob loader, the router SERVED a model — i.e. it served weights it " +
			"cannot hash.\n" +
			"If the router cannot read the bytes it is about to load, it cannot verify them, so it refuses. " +
			"Same fail-closed rule as the availability oracle (G1.1c).")
	}
}

// G1.1d — tier eligibility precedes availability.
//
// An INELIGIBLE model that happens to be warm must never be selected because the eligible one
// is cold. Availability is a performance fact; tier is a policy fact. Policy first.
func TestG11d_TierPrecedesAvailability(t *testing.T) {
	m := manifestWith(t,
		router.Entry{Name: "t1-eligible", Capability: router.Reason, Tier: router.T1, Priority: 10,
			Digest: sha256Of(t, blobFixture(t, "genuine"))},
		router.Entry{Name: "t3-ineligible", Capability: router.Reason, Tier: router.T3, Priority: 99,
			Digest: sha256Of(t, blobFixture(t, "genuine"))},
	)

	// Only the INELIGIBLE model is warm. The tempting answer is to serve it.
	onlyT3Warm := func(name string) bool { return name == "t3-ineligible" }

	r, err := router.New(m, onlyT3Warm, newBlobStore().open)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}

	got, err := r.Select(context.Background(), router.Reason, "top-secret")
	if err == nil && got.Tier == router.T3 {
		t.Fatalf("G1.1d FAILED: a T3 model was selected for a classification it is not eligible for, "+
			"because it was the only one loaded. Got %+v.\n"+
			"Availability must be filtered AFTER eligibility. A cold eligible model means wait or refuse — "+
			"never substitute an ineligible one.", got)
	}
}

// G1.1e — T3 tool reach is absolute.
//
// docs/01 §6: "a T3 model never touches a non-sandboxed tool — no per-case exceptions." Tool
// calls are where a model stops producing words and starts producing effects; output
// screening catches bad content after the fact, but a side-effecting call does its damage at
// call time.
func TestG11e_T3NeverReachesANonSandboxedTool(t *testing.T) {
	r := routerFor(t, validManifest(t))
	t3 := router.Entry{Name: "coder", Capability: router.Code, Tier: router.T3}

	if r.MayUseTool(t3, false) {
		t.Fatal("G1.1e FAILED: a T3 model may use a NON-SANDBOXED tool.\n" +
			"No per-case exceptions. If a task needs a non-sandboxed tool it routes to T2 — the portfolio " +
			"exists precisely so capability and trust can be decoupled.")
	}
	if !r.MayUseTool(t3, true) {
		t.Fatal("G1.1e INCONCLUSIVE: T3 was refused a SANDBOXED tool too. Then the gate above would pass " +
			"with the rule 'T3 uses nothing', which is not the rule and would make this vacuous.")
	}
}

// G1.1f — no bypass exists for the digest check.
//
// A verification you can turn off is a verification that will be off in the field, in a hurry,
// at 0300, by someone who is not thinking about provenance.
func TestG11f_NoVerificationBypass(t *testing.T) {
	forbidden := `(?i)(skip[_-]?verify|no[_-]?verify|insecure|allow[_-]?unverified|trust[_-]?tag)`
	if hits := scanPkg(t, "services/router", forbidden); len(hits) > 0 {
		t.Fatalf("G1.1f FAILED — a verification bypass exists at:\n  %s\n"+
			"docs/01 §2.3 fails CLOSED on mismatch. There is no flag for serving weights you cannot attest to.",
			join(hits))
	}
}

// G1.1g — no field override of the roster. DECIDED (docs/02 L5.4).
//
// The roster is provisioning-time only. Changing a tier requires re-provisioning by the team
// that owns the appliance. An override performed any other way CORRUPTS the provenance rather
// than recording it.
func TestG11g_NoFieldOverrideOfTheRoster(t *testing.T) {
	forbidden := `func\s+\(\w+\s+\*Router\)\s+(Set|Override|Update|Patch)\w*(Tier|Entry|Roster|Portfolio)\w*\(`
	if hits := scanPkg(t, "services/router", forbidden); len(hits) > 0 {
		t.Fatalf("G1.1g FAILED — a field-override path exists at:\n  %s\n"+
			"Decided: provisioning-time only, System shows it read-only. You can change the roster; you "+
			"cannot lie about what is in it.", join(hits))
	}
}
