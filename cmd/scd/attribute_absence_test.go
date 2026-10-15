//go:build !gate

package main

import (
	"context"
	"testing"

	"superconductor/services/knowledge"
)

// 24RETR-P17 (2026-09-07): "does not give"/"did not give" were missing from absenceMarkers, so a true
// absence claim phrased that way (rather than "does not specify"/"does not provide", both already
// covered) fell through the absence cap uncapped and shipped class=measured -- a real gap the
// decomposition phase's own prompt-phrasing tendency exposed.
//
// SUPERSEDED IN PART BY 24GROUND-P58 (G-ABSCAP, gates/grounding-absence-cap/CONTRACT.md). CONTRACT.md
// §0 names P17's own fix (match the verb phrase alone) as ITSELF an over-cap risk: a claim about a named
// sub-artifact's silence (not the corpus/context/documents themselves), genuinely backed verbatim, was
// being wrongly capped. assertsAbsence now requires BOTH an absence-phrasing verb AND a self-reference to
// the corpus/context/documents themselves (absenceSelfReferenceMarkers) -- see attribute.go's doc
// comments. The two tests below that used bare "The strategy"/"The report"/"The document" as the
// claim's subject (no self-reference to the corpus/context/documents) now correctly return false: per
// CONTRACT.md §0's own example, "a report" is the textbook OTHER-NAMED-ENTITY case G-ABSCAP-d exists to
// protect, not a corpus self-reference. This is a KNOWN, NAMED behaviour change, not a silent
// regression -- recorded in TODO-24GROUND-P58-builder.md ## HOLES and ops/conductor/DECISIONS-PENDING.md:
// whether 24RETR-P17's own LIVE shape (a bare-named-document absence claim under the REAL NLI entailer,
// which CAN score a topically-adjacent-but-silent passage as backing an absence claim the lexical veto
// never would -- CONTRACT.md §1/§5) can still reproduce is unmeasured and is the SAME livegate gap
// CONTRACT.md §5 names as owed and unauthored.

func TestAssertsAbsence_DoesNotGive_SelfReferential_Caught(t *testing.T) {
	claim := "The corpus does not give a size for the UK's nuclear warhead stockpile."
	if !assertsAbsence(claim) {
		t.Fatal("a self-referential claim asserting the corpus does not GIVE a fact must be capped -- 24RETR-P17's verb, 24GROUND-P58's self-reference axis")
	}
}

func TestAssertsAbsence_DidNotGive_SelfReferential_Caught(t *testing.T) {
	claim := "The documents provided did not give a figure for the programme's total cost."
	if !assertsAbsence(claim) {
		t.Fatal("a self-referential claim asserting the documents provided did not GIVE a fact must be capped -- 24RETR-P17's verb, 24GROUND-P58's self-reference axis")
	}
}

// The two verbs already covered before 24GROUND-P58, re-pinned on self-referential subjects so a future
// edit to absenceMarkers cannot silently regress the PHRASING axis.
func TestAssertsAbsence_AlreadyCoveredVerbsStillCaught_SelfReferential(t *testing.T) {
	for _, claim := range []string{
		"The corpus does not specify a size for the UK's nuclear warhead stockpile.",
		"The documents provided does not provide a size for the UK's nuclear warhead stockpile.",
	} {
		if !assertsAbsence(claim) {
			t.Errorf("expected assertsAbsence(%q) = true (already-covered verb, self-referential, must not regress)", claim)
		}
	}
}

// 24GROUND-P58's own property, NOT 24RETR-P17's: the SAME verbs, on a NAMED OTHER ARTIFACT rather than
// the corpus/context/documents themselves, must NOT be capped -- CONTRACT.md §0's own named over-cap
// risk, realised exactly if this regresses. Mirrors gates/grounding-absence-cap's G-ABSCAP-d.
func TestAssertsAbsence_NamedArtifactNotSelfReferential_NotCaught(t *testing.T) {
	for _, claim := range []string{
		"The strategy does not specify a size for the UK's nuclear warhead stockpile.",
		"The report does not provide a size for the UK's nuclear warhead stockpile.",
		"The document did not give a figure for the programme's total cost.",
	} {
		if assertsAbsence(claim) {
			t.Errorf("expected assertsAbsence(%q) = false (named sub-artifact, not the corpus/context/documents "+
				"themselves -- CONTRACT.md §0's over-cap risk)", claim)
		}
	}
}

// A claim that does NOT assert absence -- the same words, present as ordinary content rather than as
// a self-referential claim about the source's own silence -- must not be capped. Guards against a
// verb addition sliding toward a general negation detector, which absenceMarkers' own doc comment
// explicitly forbids.
func TestAssertsAbsence_GiveInOrdinaryContent_NotCaught(t *testing.T) {
	claim := "The strategy gives a size of 260 warheads for the UK's stockpile."
	if assertsAbsence(claim) {
		t.Fatal("a claim that GIVES a fact (no negation) must not be treated as an absence claim")
	}
}

// 24GROUND-P58's three new phrasing shapes (CONTRACT.md §3, G-ABSCAP-a/-b/-c), on self-referential
// subjects — the PHRASING axis alone, independent of the wire-serving question TODO-24GROUND-P58-
// builder.md's ## HOLES records.
func TestAssertsAbsence_NewPhrasingShapes_SelfReferential_Caught(t *testing.T) {
	for _, claim := range []string{
		"No successor to the appliance is mentioned in the provided corpus.",             // passive
		"A successor to the appliance is not mentioned in the corpus.",                   // bare negation
		"There is no mention of a successor to the appliance in the documents provided.", // existential
	} {
		if !assertsAbsence(claim) {
			t.Errorf("expected assertsAbsence(%q) = true (24GROUND-P58 phrasing shape, self-referential)", claim)
		}
	}
}

// The exact G-ABSCAP-d fixture sentence: a genuinely-backed absence about a NAMED SUB-ARTIFACT, not the
// corpus/context/documents themselves. Must not be capped.
func TestAssertsAbsence_InstallationGuideArtifact_NotCaught(t *testing.T) {
	claim := "The appliance's installation guide does not mention a warranty period."
	if assertsAbsence(claim) {
		t.Fatal("expected assertsAbsence = false (named sub-artifact, CONTRACT.md §0's own over-cap risk, G-ABSCAP-d)")
	}
}

// 24GROUND-P59 (G-ABSSCO, gates/grounding-absence-scope/CONTRACT.md §3): axis 2's own under-matching,
// held constant on axis 1 (the same verb shapes G-ABSCAP already proved). Each paraphrase names the whole
// scope a different way than absenceSelfReferenceMarkers' literal list: a demonstrative determiner on an
// already-partly-recognised noun, a wholly different noun for the same referent, and a different
// qualifier on an already-partly-recognised noun.
func TestAssertsAbsence_ScopeNounParaphrases_SelfReferential_Caught(t *testing.T) {
	for _, claim := range []string{
		"No successor to the appliance is mentioned in these documents.",                 // demonstrative determiner
		"A successor to the appliance is not mentioned in the source material.",          // synonym noun
		"There is no mention of a successor to the appliance in the supplied documents.", // qualifier variant
	} {
		if !assertsAbsence(claim) {
			t.Errorf("expected assertsAbsence(%q) = true (24GROUND-P59 scope-noun paraphrase, self-referential)", claim)
		}
	}
}

// The exact G-ABSSCO-d fixture sentence: a genuinely-backed absence about a NAMED SUB-ARTIFACT, not the
// corpus/context/documents themselves. Must not be capped — the mirror control that catches a fix which
// widens axis 2 by deleting the self-reference requirement rather than recognising more paraphrases of it.
func TestAssertsAbsence_WarrantyCardArtifact_NotCaught(t *testing.T) {
	claim := "The appliance's warranty card does not mention a service hotline."
	if assertsAbsence(claim) {
		t.Fatal("expected assertsAbsence = false (named sub-artifact, CONTRACT.md §3's own over-cap risk, G-ABSSCO-d)")
	}
}

// 24GROUND-P59's own named over-cap risk, re-pinned directly: a bare SINGULAR count noun ("the document"/
// "the report"/"the strategy") must stay uncapped even though absenceScopeNounRE's alternation includes
// "documents" — plural only, on purpose (attribute.go's own doc comment on absenceScopeNounRE). A regex
// that matched singular "document" too would regress TestAssertsAbsence_NamedArtifactNotSelfReferential_NotCaught
// above by a different mechanism than the one that test already guards.
func TestAssertsAbsence_SingularDocumentStillNotScopeNoun(t *testing.T) {
	claim := "The document does not mention a warranty period."
	if assertsAbsence(claim) {
		t.Fatal("expected assertsAbsence = false (bare singular \"document\" names ONE artifact, not the whole scope — absenceScopeNounRE requires the plural)")
	}
}

// TestAttribute_AbsenceCap_FiresInternally proves assertsAbsence's EFFECT inside (*verbEngine).attribute
// itself — the citation is cleared, which is this function's own, sole responsibility for this cap (the
// downgrade-on-uncited-measured enforcement that turns an empty citation set into class=ungrounded is
// AssembleAnswer's job, services/agent/answer.go, one layer up — same division of labour
// TestClaimEchoesRedactionMarker_OriginalP18CaseVerbatim's own comment names, not under test here).
// Independent of whether the claim then SURVIVES to the wire (servedOnly, cmd/scd/verbs.go, strips it
// today; see this file's own HOLES and ops/conductor/DECISIONS-PENDING.md for why that part is not this
// function's call to make). The claim is verbatim-backed (score 1.0 under the lexical veto, same
// construction as gates/grounding-absence-cap's own fixture) so `ok` from attributeByArgmax is true and
// the absence-cap branch, not the "!ok" branch, is the one under test.
func TestAttribute_AbsenceCap_FiresInternally(t *testing.T) {
	claim := "No successor to the appliance is mentioned in the provided corpus."
	admitted := []knowledge.Chunk{
		{ID: "fixture-known-2", Text: "Subject to operator approval, the appliance reseals itself. " + claim},
	}
	proposed := []proposedClaim{{Text: claim, Citations: []string{"fixture-known-2"}, Class: "measured"}}
	e := &verbEngine{}
	got, _ := e.attribute(context.Background(), nil, proposed, admitted, "", "does the corpus say anything about a successor plan", nil)
	if len(got[0].Citations) != 0 {
		t.Fatalf("expected the absence cap to clear the citation, got %v", got[0].Citations)
	}
}
