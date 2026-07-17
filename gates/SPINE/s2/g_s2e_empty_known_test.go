//go:build gate

// Gate SPINE S.2 (addendum) — an EMPTY known-set is not a wildcard.
//
// Added at ACCEPTANCE, not at gate-authoring time. The original S.2 gate set (g_s2_grounding_test.go)
// asserts per-claim, dangling, the ungrounded other-half, and vacuity — but every one of its cases
// uses either a NON-EMPTY known-set (G-S2a/b/d) or an UNCITED claim (G-S2c). CONTRACT §S.2's
// Forbidden list names "treating an empty `known` as everything valid", and NO gate exercised it: a
// mutant that waves every citation through when `known` is empty would have stayed green across all
// four. That is a reviewer gap in the exam, recorded in REVIEW-SPINE-accept-s2s3.md, and this gate
// closes it. It observes the EFFECT (a violation on a citation into an empty world), not a proxy.
package s2

import (
	"testing"

	"superconductor/api/envelope"
	"superconductor/api/grounding"
)

// G-S2e — a citation resolved against an EMPTY known-set dangles.
//
// An empty known-set means "nothing is known", so every citation into it points at nothing. The
// dangerous, plausible bug this forbids: a validator that special-cases the empty set to "avoid
// false positives" and thereby waves through every footnote exactly when the caller forgot to
// populate the known-set — the moment grounding is needed most.
func TestGS2e_EmptyKnownSetIsNotAWildcard(t *testing.T) {
	claims := []grounding.Claim{
		{Text: "cites into an empty world", Citations: []string{"doc-1"}, Class: envelope.Measured},
	}
	if v := grounding.Validate(claims, known()); !hasViolationAt(v, 0) {
		t.Fatalf("G-S2e FAILED: a citation was accepted against an EMPTY known-set. Got: %+v\n"+
			"An empty known-set is 'nothing is known', so every citation dangles. Treating empty as "+
			"'everything valid' is the forbidden vacuity (CONTRACT §S.2) — it launders every footnote "+
			"through whenever the caller forgets to populate the known-set.", v)
	}
}
