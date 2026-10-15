//go:build !gate

package main

import (
	"bytes"
	"log"
	"strings"
	"testing"

	"superconductor/services/knowledge"
)

// 24RETR-P4 "attribute the improvement" DIRECTIVE (2026-09-08), STEP 1: fire-rate + flip
// instrumentation for TIER 2 (section-scope). Score-neutral by construction — every test here also
// asserts attributeByArgmax's own RETURNED decision, not just the diagnostic log line, to pin that
// this instrumentation changes nothing about what gets certified.

func captureLog(t *testing.T, fn func()) string {
	t.Helper()
	var buf bytes.Buffer
	orig := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(orig)
	fn()
	return buf.String()
}

func TestAttributionTierTrace_Tier2NotFired_NoMarkerInQuestion(t *testing.T) {
	admitted := []knowledge.Chunk{
		{ID: "a", Text: "The unit had 12 vehicles.", RetrievalText: "## Force Structure\nThe unit had 12 vehicles."},
	}
	logged := captureLog(t, func() {
		id, _, ok, _, _ := attributeByArgmax(admitted, "The unit had 12 vehicles.", "How many vehicles did the unit have?", "")
		if !ok || id != "a" {
			t.Fatalf("expected a clean certify, got id=%q ok=%v", id, ok)
		}
	})
	if !strings.Contains(logged, "tier2_fired=false") {
		t.Fatalf("expected tier2_fired=false when the question names no structural marker, got: %s", logged)
	}
	if !strings.Contains(logged, "changed=false") {
		t.Fatalf("expected changed=false, got: %s", logged)
	}
}

func TestAttributionTierTrace_Tier2NotFired_MarkerButNoCandidateMatches(t *testing.T) {
	// The question names a marker, but neither candidate's heading matches it -- sectionScopeFilter's
	// own fall-back-to-full-set behaviour means tier2 does not narrow anything.
	admitted := []knowledge.Chunk{
		{ID: "a", Text: "The unit had 12 vehicles.", RetrievalText: "## Scale\nThe unit had 12 vehicles."},
	}
	t.Setenv("SC_ATTRIBUTION_SECTION_SCOPE_CHALLENGER", "1")
	logged := captureLog(t, func() {
		id, _, ok, _, _ := attributeByArgmax(admitted, "The unit had 12 vehicles.", "According to the introduction, how many vehicles did the unit have?", "")
		if !ok || id != "a" {
			t.Fatalf("expected a clean certify (tier2 falls back to the full set), got id=%q ok=%v", id, ok)
		}
	})
	if !strings.Contains(logged, "tier2_fired=false") {
		t.Fatalf("expected tier2_fired=false when no candidate matches the named marker, got: %s", logged)
	}
}

func TestAttributionTierTrace_Tier2FiredButDidNotChangeTheWinner(t *testing.T) {
	// Two candidates; only one matches the question's own marker; that ONE candidate is ALSO the
	// stronger entailment match -- tier2 narrows the pool (fires), but the winner is the same either
	// way, so changed=false.
	admitted := []knowledge.Chunk{
		{ID: "intro", Text: "The unit had 12 vehicles.", RetrievalText: "## Introduction\nThe unit had 12 vehicles."},
		// A2 fix (2026-09-11): TIER 1's content-fallback now requires SOME lexical relation to the
		// question when extraction finds no entity (constraint b — silent fail-open is abolished), so
		// this fixture must share a content token ("vehicles"/"unit") with the question to survive
		// TIER 1 and reach TIER 2 at all — the test's own point (tier2 narrows on the MARKER, not on
		// content relatedness) still holds: "Annex" still fails to match "introduction".
		{ID: "annex", Text: "Some additional vehicles were later added to the unit.", RetrievalText: "## Annex\nSome additional vehicles were later added to the unit."},
	}
	t.Setenv("SC_ATTRIBUTION_SECTION_SCOPE_CHALLENGER", "1")
	logged := captureLog(t, func() {
		id, _, ok, _, _ := attributeByArgmax(admitted, "The unit had 12 vehicles.", "According to the introduction, how many vehicles did the unit have?", "")
		if !ok || id != "intro" {
			t.Fatalf("expected the introduction chunk to win, got id=%q ok=%v", id, ok)
		}
	})
	if !strings.Contains(logged, "tier2_fired=true") {
		t.Fatalf("expected tier2_fired=true, got: %s", logged)
	}
	if !strings.Contains(logged, "changed=false") {
		t.Fatalf("expected changed=false (same winner either way), got: %s", logged)
	}
	if !strings.Contains(logged, "tiered_best=intro") || !strings.Contains(logged, "untiered_best=intro") {
		t.Fatalf("expected both tiered_best and untiered_best to name \"intro\", got: %s", logged)
	}
}

func TestAttributionTierTrace_Tier2FiredAndChangedTheWinner(t *testing.T) {
	// The lexical stub's own Entails is binary (sentenceBacksClaim, 1.0 or 0.0 -- see
	// api/grounding/support.go's lexicalEntailer), so "changed" here means: the in-scope candidate
	// does NOT lexically back the claim at all, while the tier2-EXCLUDED candidate does. This is
	// exactly the shape measured live for sdr-3 (TASKS.md's own Phase 3 STEP 2 section): tier2
	// correctly narrows to the named section, and the claim is refused rather than wrongly certified
	// against a wrong-section chunk that happens to state it verbatim.
	admitted := []knowledge.Chunk{
		{ID: "intro", Text: "The unit's officers received specialised training this year.", RetrievalText: "## Introduction\nThe unit's officers received specialised training this year."},
		{ID: "annex", Text: "The unit had 12 vehicles.", RetrievalText: "## Annex\nThe unit had 12 vehicles."},
	}
	t.Setenv("SC_ATTRIBUTION_SECTION_SCOPE_CHALLENGER", "1")
	logged := captureLog(t, func() {
		id, _, ok, _, _ := attributeByArgmax(admitted, "The unit had 12 vehicles.", "According to the introduction, how many vehicles did the unit have?", "")
		if ok || id != "" {
			t.Fatalf("expected a refusal (tier2 correctly narrows to the non-entailing intro chunk), got id=%q ok=%v", id, ok)
		}
	})
	if !strings.Contains(logged, "tier2_fired=true") {
		t.Fatalf("expected tier2_fired=true, got: %s", logged)
	}
	if !strings.Contains(logged, "tiered_best=\"\"") && !strings.Contains(logged, "tiered_best= ") {
		t.Fatalf("expected an empty tiered_best (the in-scope candidate does not entail), got: %s", logged)
	}
	if !strings.Contains(logged, "untiered_best=annex") {
		t.Fatalf("expected untiered_best=annex (the wrong-section candidate tier2 excluded, which DOES lexically entail), got: %s", logged)
	}
	if !strings.Contains(logged, "changed=true") {
		t.Fatalf("expected changed=true, got: %s", logged)
	}
}

func TestAttributionTierTrace_Tier2Disabled_NeverFires(t *testing.T) {
	// SC_ATTRIBUTION_SECTION_SCOPE_CHALLENGER unset -- the shipped-off state -- must never fire tier2,
	// even when the question names a marker and candidates would otherwise discriminate.
	admitted := []knowledge.Chunk{
		{ID: "intro", Text: "The unit had roughly a dozen vehicles.", RetrievalText: "## Introduction\nThe unit had roughly a dozen vehicles."},
		{ID: "annex", Text: "The unit had 12 vehicles.", RetrievalText: "## Annex\nThe unit had 12 vehicles."},
	}
	logged := captureLog(t, func() {
		attributeByArgmax(admitted, "The unit had 12 vehicles.", "According to the introduction, how many vehicles did the unit have?", "")
	})
	if !strings.Contains(logged, "tier2_fired=false") {
		t.Fatalf("expected tier2_fired=false when the challenger env var is unset, got: %s", logged)
	}
}
