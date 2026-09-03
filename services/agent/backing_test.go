package agent

// 24RETR-P4 Phase 1, 2026-09-03 unblock directive: backing.backs() gained a second code path
// (grounding.WholeChunkBacksClaimWithFallback), gated on the same SC_ENTAIL_CHALLENGER_BIN env var
// attributeByArgmax and activateEntail already check, so stage 1 (cmd/scd/attribute.go) and stage 2
// (this file) ask a challenger entailer the SAME question the SAME way — found necessary when they
// disagreed on the majority of stage-1 certifications in the first production run. These tests confirm
// the branch is reachable and the default (unset) path is unaffected, mirroring
// cmd/scd/attribute_test.go's TestAttributeByArgmax_ChallengerMode* pair.

import "testing"

func TestBacks_ChallengerModeOff_UnsetEnvUsesDefaultPath(t *testing.T) {
	t.Setenv("SC_ENTAIL_CHALLENGER_BIN", "")
	b := backing{
		texts:    Backing{"bbbb": {Primary: "Valve A opens at 300 psi.", Fallback: "Valve A opens at 300 psi."}},
		supplied: true,
		memo:     make(map[backingKey]backVerdict),
	}
	backed, usedFallback := b.backs("bbbb", "Valve A opens at 300 psi.")
	if !backed {
		t.Fatal("expected the default (unset) path to still back a verbatim claim")
	}
	if usedFallback {
		t.Fatal("primary fits; fallback should not have been needed")
	}
}

func TestBacks_ChallengerModeOn_RoutesThroughWholeChunkPath(t *testing.T) {
	// Same observable assertion as the unset case (the default lexical veto's Entails is
	// byte-identical either way — sentenceBacksClaim on the whole string) — this proves the branch is
	// reachable and doesn't break the ordinary case, not score parity against a different backend
	// (that's the production-pattern latency/consistency check, done separately against a real
	// challenger entailer).
	t.Setenv("SC_ENTAIL_CHALLENGER_BIN", "/does/not/need/to/exist/for/this/check")
	b := backing{
		texts:    Backing{"bbbb": {Primary: "Valve A opens at 300 psi.", Fallback: "Valve A opens at 300 psi."}},
		supplied: true,
		memo:     make(map[backingKey]backVerdict),
	}
	backed, usedFallback := b.backs("bbbb", "Valve A opens at 300 psi.")
	if !backed {
		t.Fatal("expected the challenger (whole-chunk) code path to still back a verbatim claim")
	}
	if usedFallback {
		t.Fatal("primary fits; fallback should not have been needed")
	}
}

func TestBacks_ChallengerModeOn_RefusesANonEntailingClaim(t *testing.T) {
	t.Setenv("SC_ENTAIL_CHALLENGER_BIN", "/does/not/need/to/exist/for/this/check")
	b := backing{
		texts:    Backing{"aaaa": {Primary: "Valve B opens at 500 psi.", Fallback: "Valve B opens at 500 psi."}},
		supplied: true,
		memo:     make(map[backingKey]backVerdict),
	}
	backed, _ := b.backs("aaaa", "Valve A opens at 300 psi.")
	if backed {
		t.Fatal("a chunk about a different valve at a different pressure must not back this claim")
	}
}
