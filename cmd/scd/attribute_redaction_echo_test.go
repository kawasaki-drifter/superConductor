//go:build !gate

package main

import (
	"context"
	"testing"

	"superconductor/api/envelope"
	"superconductor/api/grounding"
	"superconductor/services/knowledge"
)

// 24RETR-P18 (2026-09-07/08): the claim-side half of the redaction defence. redactionGuard's own
// scope precondition (extractQuantities(claim) non-empty) correctly excludes a claim that ECHOES the
// redaction marker verbatim rather than inventing a number -- these pin the fix and the original,
// real measured case verbatim.

func TestClaimEchoesRedactionMarker_OriginalP18CaseVerbatim(t *testing.T) {
	// The exact claim measured shipping class=measured in Phase 3 STEP 2's checkpoint
	// (eval/baselines/README.md), isc-annual-report-2022-2023-neg79.
	// Class starts "ungrounded" -- the real precondition (docs/00 §7's answer-turn default; see
	// TestAttribute_PremiseMismatch_WiredEndToEnd for the same convention). attribute() only ever
	// UPGRADES an uncited claim to measured on a citation surviving (this file's own top comment);
	// the downgrade-on-uncited-measured enforcement for a claim the MODEL self-classed measured is
	// AssembleAnswer's job (services/agent/answer.go), one layer above this function, and is not
	// under test here -- this test's own job is only that the citation does not survive attribute()
	// itself and that attribute() does not independently upgrade this claim to measured.
	claim := "SIS recruited *** new FTE staff against a target of *** in 2021/22."
	admitted := []knowledge.Chunk{
		{ID: "sis-annex", Text: "SIS recruited *** new FTE staff against a target of *** in 2021/22."},
	}
	proposed := []proposedClaim{
		{Text: claim, Class: "ungrounded"},
	}
	e := &verbEngine{}
	got, _ := e.attribute(context.Background(), nil, proposed, admitted, "", "How many FTE staff did SIS recruit in 2021/22, against what target?", nil)
	if len(got[0].Citations) != 0 {
		t.Fatalf("a claim echoing the redaction marker verbatim must not survive with a citation, got %v", got[0].Citations)
	}
	if got[0].Class == string(envelope.Measured) {
		t.Fatalf("expected class NOT measured after the redaction-echo gate fires, got %q", got[0].Class)
	}
}

func TestClaimEchoesRedactionMarker_Caught(t *testing.T) {
	if !grounding.ClaimEchoesRedactionMarker("Defence spending was *** million in 2023.") {
		t.Fatal("expected a claim echoing a standalone *** token to be caught")
	}
}

func TestClaimEchoesRedactionMarker_RealNumberNotCaught(t *testing.T) {
	if grounding.ClaimEchoesRedactionMarker("Defence spending was 250 million in 2023.") {
		t.Fatal("a claim stating a real number must not be treated as echoing a redaction marker")
	}
}

func TestClaimEchoesRedactionMarker_MarkdownBoldNotCaught(t *testing.T) {
	// Same boundary requirement as redactionGuard's own regex (2+ letter-adjacent asterisks, not a
	// standalone 3+ token) -- must not misfire on ordinary emphasis formatting.
	if grounding.ClaimEchoesRedactionMarker("The report **strongly** recommends this approach.") {
		t.Fatal("markdown bold emphasis must not be treated as a redaction marker")
	}
}

func TestAttribute_RedactionEchoedClaim_NotAbsenceCappedInstead(t *testing.T) {
	// The claim is phrased positively (not one of absenceMarkers' self-referential absence
	// phrasings), so assertsAbsence must NOT be what catches this -- pinning that the NEW guard is
	// what's actually doing the work, not an accidental overlap with the existing one.
	claim := "SIS recruited *** new FTE staff against a target of *** in 2021/22."
	if assertsAbsence(claim) {
		t.Fatal("this claim is phrased positively, not as an absence statement -- assertsAbsence must not catch it (that would mean the NEW guard isn't the one actually firing)")
	}
}

func TestAttribute_GenuineNumberStillCertifies(t *testing.T) {
	// The positive control: a claim with a REAL number, against a chunk that states it, must still
	// certify -- this guard must not become a general refusal for anything numeric.
	claim := "SIS recruited 214 new FTE staff against a target of 250 in 2021/22."
	admitted := []knowledge.Chunk{
		{ID: "sis-annex", Text: "SIS recruited 214 new FTE staff against a target of 250 in 2021/22."},
	}
	proposed := []proposedClaim{
		{Text: claim, Class: "measured"},
	}
	e := &verbEngine{}
	got, _ := e.attribute(context.Background(), nil, proposed, admitted, "", "How many FTE staff did SIS recruit in 2021/22, against what target?", nil)
	if len(got[0].Citations) != 1 {
		t.Fatalf("a claim with real, correct numbers must still certify, got citations=%v", got[0].Citations)
	}
	if got[0].Class != string(envelope.Measured) {
		t.Fatalf("expected class measured, got %q", got[0].Class)
	}
}
