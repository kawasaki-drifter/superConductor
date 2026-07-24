//go:build gate

// G-STOREj — the pin/identity TYPE distinction (23STORE-F5). VerifyArtefact takes a LoadoutPin (the
// operator's bare-hex attestation — what provision-loadout.sh emits and router.Serve compares) and
// Resolve returns an Artefact whose ManifestDigest is the "sha256:"+hex identity the store COMPUTES
// from the manifest bytes. Under 23STORE-F5 these are DISTINCT named types, so the natural mis-wire
//
//	store.VerifyArtefact(tag, store.Resolve(tag).ManifestDigest)
//
// — 23STORE-F4/F5, which fails closed on every real loadout because a prefixed identity is fed where a
// bare-hex attestation is wanted — becomes a COMPILE ERROR the compiler refuses, not a runtime bug a
// gate must catch. That conversion of a whole class of bug into a compile error is the operator's F5
// decision (OPEN-FINDINGS 23STORE-F5): "make the mismatch impossible to write."
//
// This gate observes the EFFECT — the real compiler's real verdict. There is no proxy for "the
// compiler refuses X" other than running the compiler and reading its answer; a regex over the type
// declarations would be exactly the source-text proxy docs/03 §4 forbids. It builds two witness
// packages that differ ONLY in the argument handed to VerifyArtefact:
//
//	witness/correct  — a genuine LoadoutPin           → MUST build (anti-vacuous half).
//	witness/miswire  — Resolve(tag).ManifestDigest    → MUST NOT build, and the failure MUST name
//	                                                     BOTH types.
//
// Both halves are what make it non-vacuous. "correct builds" rules out a witness dir where nothing
// compiles (a guard that rejected everything). "miswire fails, naming both types" rules out an
// incidental failure (a missing import or a typo would fail too, but would not name ManifestDigest and
// LoadoutPin). The witnesses are `//go:build storewitness`, so no normal build compiles them; only this
// gate, passing `-tags storewitness` explicitly, does.
package storegate

import (
	"os/exec"
	"strings"
	"testing"
)

// buildWitness typechecks one witness package by invoking the real toolchain. The witnesses are
// libraries (package witness), so `go build` compiles and writes nothing — success/failure is purely
// the typecheck verdict, with no `-o` and no main-package link step to muddy it. The test's working
// directory is the gate package's own dir (gates/STORE), so the "./witness/..." paths resolve there
// and the module root is found by walking up.
func buildWitness(t *testing.T, pkg string) (built bool, output string) {
	t.Helper()
	cmd := exec.Command("go", "build", "-tags", "storewitness", pkg)
	out, err := cmd.CombinedOutput()
	return err == nil, string(out)
}

func TestGStoreJ_PinIdentityTypesDistinct(t *testing.T) {
	// ANTI-VACUOUS HALF: the correct wiring — a LoadoutPin into VerifyArtefact — compiles. If this
	// failed (LoadoutPin missing, or VerifyArtefact not taking it), the negative half below would be
	// vacuous: a witness dir where NOTHING builds trivially satisfies "miswire must not build."
	if built, out := buildWitness(t, "./witness/correct"); !built {
		t.Fatalf("G-STOREj: the CORRECT wiring (LoadoutPin -> VerifyArtefact) failed to build — the "+
			"typed surface is wrong or inference.LoadoutPin is missing. Without this the mis-wire half "+
			"is vacuous. Compiler output:\n%s", out)
	}

	// EFFECT (the F5 assurance): the natural mis-wire — Resolve(tag).ManifestDigest into VerifyArtefact
	// — MUST NOT compile. At HEAD^ (both types were `string`) it did; distinct named types make it a
	// compile error, converting a fail-closed-on-every-loadout runtime bug into a compiler refusal.
	built, out := buildWitness(t, "./witness/miswire")
	if built {
		t.Fatal("G-STOREj: the 23STORE-F5 mis-wire VerifyArtefact(tag, Resolve(tag).ManifestDigest) " +
			"COMPILED — ManifestDigest and LoadoutPin are not distinct types, so the compiler no longer " +
			"refuses feeding a computed identity where a loadout attestation is wanted (23STORE-F4/F5, a " +
			"fail-closed-on-every-real-loadout bug the type distinction is meant to make unwritable).")
	}
	// Non-vacuity of the negative half: the failure must be the pin/identity type mismatch specifically,
	// not an incidental build error. The Go compiler's assignability error names both offending types.
	if !strings.Contains(out, "ManifestDigest") || !strings.Contains(out, "LoadoutPin") {
		t.Fatalf("G-STOREj: the mis-wire failed to build, but NOT with the pin/identity type mismatch — "+
			"the compiler complaint must name both ManifestDigest and LoadoutPin, else this half passed on "+
			"an incidental failure (missing import, typo) and observes nothing. Compiler output:\n%s", out)
	}
}
