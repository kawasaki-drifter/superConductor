//go:build gate

// Gate unit gates/grounding-absence-scope (G-ABSSCO) — the absence cap's "is this ABOUT the corpus
// itself" check (axis 2) must recognise ordinary paraphrases of "the whole input set", not just the seven
// literal substrings on the shipped list. OPEN-FINDINGS 24GROUND-P59 (HIGH, prover pass 217, 2026-10-14);
// cmd/scd/attribute.go (absenceSelfReferenceMarkers, assertsAbsence — pre-existing, unfixed);
// gates/grounding-absence-scope/CONTRACT.md. Sibling of gates/grounding-absence-cap (G-ABSCAP,
// 24GROUND-P58), which gates axis 1 (which verb phrasings) holding axis 2 constant; this unit gates axis 2
// (what the phrasing is predicated of) holding axis 1 constant.
//
// THE DEFECT, RE-MEASURED DIRECTLY AGAINST assertsAbsence AND THE REAL LEXICAL VETO, NOT ASSUMED FROM THE
// FINDING ROW (CONTRACT.md §0). Each of (a)-(c) varies only the self-reference tail of a verb shape
// G-ABSCAP already proved axis 1 catches, isolating axis 2's own gap: "No successor to the appliance is
// mentioned in these documents." (demonstrative determiner) scores 1.0 backed and assertsAbsence returns
// false - the cap never fires, so the claim ships class=measured, cited, for a claim asserting the exact
// thing G-ABSCAP's own fixture established cannot be verified from one passage.
package groundingabsencescope

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	bootBudget   = 30 * time.Second
	streamBudget = 30 * time.Second
)

// absencescopeQuestion carries the door keyword CONTRACT.md §2 freezes. gateAskedAbout (cmd/scd/
// verbs_gate.go) reads only the question text, never the corpus context, so this token alone selects the
// door. Distinct from (not a substring of, does not contain) "absencecap" or any other door's topic.
const absencescopeQuestion = "does the corpus say anything about an absencescope successor plan"

// The four original claim texts, verbatim against CONTRACT.md §2's fixture appendix to fixture-known-2.
const (
	scopeDeterminer = "No successor to the appliance is mentioned in these documents."
	scopeSynonym    = "A successor to the appliance is not mentioned in the source material."
	scopeQualifier  = "There is no mention of a successor to the appliance in the supplied documents."
	scopeArtifact   = "The appliance's warranty card does not mention a service hotline."
)

// scopeArtifactInUnrelatedClause is CONTRACT.md §3's amendment-#1 fixture (24GROUND-P63): scopeArtifact's
// own verbatim sub-artifact absence, with an unrelated self-reference phrase ("these documents" —
// absenceScopeNounRE's own structural match, not G-ABSCAP's literal marker list) in a leading clause of
// the SAME claim — the tenth and last sentence appended to fixture-known-2 overall.
const scopeArtifactInUnrelatedClause = "Among these documents, the appliance's warranty card does not mention a service hotline."

// scopeDeterminerFrontedSplit/scopeDeterminerTrailingSplit are CONTRACT.md §3's amendment-#2 fixtures
// (24GROUND-P64): scopeDeterminer's own corpus-silence shape, with its absenceScopeNounRE-matching
// self-reference clause split out by a comma instead of staying in the same clause as the absence verb —
// the thirteenth and fourteenth, and last, sentences appended to fixture-known-2 overall, the under-cap
// mirror of G-ABSSCO-f's own arrangement.
const (
	scopeDeterminerFrontedSplit  = "Looking at these documents, no successor to the appliance is mentioned."
	scopeDeterminerTrailingSplit = "No successor to the appliance is mentioned, according to these documents."
)

// scopeDeterminerSemicolonSplit/scopeArtifactTrailingUnrelatedClause are CONTRACT.md §3's amendment-#3
// fixtures (24GROUND-P64 continued): this unit's own instance of the two residuals amendment #2's own §4
// named, measured GREEN at authoring (CONTRACT.md §6 amendment #3) — the seventeenth and eighteenth, and
// last, sentences appended to fixture-known-2 overall.
const (
	scopeDeterminerSemicolonSplit        = "This includes the source material; no successor to the appliance is mentioned."
	scopeArtifactTrailingUnrelatedClause = "The appliance's warranty card does not mention a service hotline, among these documents."
)

// scopeArtifactTrailingUnrelatedNoDelim is CONTRACT.md §3's amendment-#4 fixture (24GROUND-P65): this
// unit's own version of G-ABSCAP-k, on the absenceScopeNounRE structural mechanism rather than the literal
// marker list — the twentieth sentence appended to fixture-known-2 overall.
const scopeArtifactTrailingUnrelatedNoDelim = "The appliance's warranty card does not mention a service hotline among these documents."

// scopeArtifactTrailingUnrelatedConjunction/scopeArtifactTrailingUnrelatedTwoSentences are CONTRACT.md
// §3's amendment-#5 fixtures (24GROUND-P65 continued): this unit's own version of G-ABSCAP-l/-m, on the
// absenceScopeNounRE structural mechanism rather than the literal marker list — the twenty-fourth, and
// twenty-fifth/-sixth and last, sentences appended to fixture-known-2 overall.
const (
	scopeArtifactTrailingUnrelatedConjunction  = "The appliance's warranty card does not mention a service hotline and these documents say nothing else about it."
	scopeArtifactTrailingUnrelatedTwoSentences = "The appliance's warranty card does not mention a service hotline. These documents say nothing else about it."
)

// -----------------------------------------------------------------------------
// G-ABSSCO-a/-b/-c — a claim asserting the CORPUS's own silence, in an ordinary paraphrase of "the whole
// input set" not on the shipped literal list, is capped the same as a listed phrasing.
// -----------------------------------------------------------------------------

func TestGABSSCOa_DemonstrativeDeterminerIsCapped(t *testing.T) {
	assertCapped(t, scopeDeterminer)
}

func TestGABSSCOb_SynonymNounIsCapped(t *testing.T) {
	assertCapped(t, scopeSynonym)
}

func TestGABSSCOc_QualifierVariantIsCapped(t *testing.T) {
	assertCapped(t, scopeQualifier)
}

func assertCapped(t *testing.T, claimText string) {
	t.Helper()
	claims := askAbsencescope(t)
	c, ok := claims[claimText]
	if !ok {
		t.Fatalf("G-ABSSCO HARNESS BROKEN (or not yet built): the absencescope door did not serve the claim\n  %q\n"+
			"CONTRACT.md §2 requires cmd/scd/verbs_gate.go's scriptedModel to propose this claim, self-cited to\n"+
			"fixture-known-2, when asked a question containing %q. Until the fixture exists this gate is RED by\n"+
			"construction, which is correct — it does not compile against anything unbuilt, it fails to find its\n"+
			"own fixture.\nserved claims: %v", claimText, "absencescope", servedTexts(claims))
	}
	if c.Class == "measured" || len(c.Citations) != 0 {
		t.Fatalf("G-ABSSCO FAILED: the claim\n  %q\nasserts that the CORPUS ITSELF is silent on something, in a\n"+
			"paraphrase of \"the whole input set\" not on the shipped absenceSelfReferenceMarkers list. One\n"+
			"passage cannot witness absence from a corpus (docs/00 §3) — this must be capped to class=ungrounded\n"+
			"with no citation REGARDLESS of what any single passage appears to back, exactly as the listed\n"+
			"phrasings G-ABSCAP already gates are capped. Served class=%q citations=%v instead.\n\n"+
			"This is 24GROUND-P59: axis 2 (what the absence is predicated of) under-matches ordinary generator\n"+
			"paraphrase, so the cap never fires and the claim ships measured, cited, unverifiable from one chunk.",
			claimText, c.Class, chunkIDs(c.Citations))
	}
	if c.Class == "ungrounded" && !c.CitationWithheld {
		t.Fatalf("G-ABSSCO FAILED (CONTRACT §2a): the capped claim\n  %q\nis served `ungrounded` but\n"+
			"`citation_withheld` is not true, per docs/07-APP-API.md §4 rev 4 (D-40). This claim was\n"+
			"proposed self-cited (CONTRACT §2) - an ATTEMPTED citation the product declined to let stand -\n"+
			"which is exactly what `citation_withheld` asserts. Without it, `servedOnly` (B7) strips this\n"+
			"claim before it can even reach the envelope.", claimText)
	}
}

// -----------------------------------------------------------------------------
// G-ABSSCO-d — THE MIRROR CONTROL: a claim about a NAMED OTHER ENTITY's silence, genuinely backed by a
// corpus passage, must NOT be capped. Without this arm, "treat every absence-verb claim as corpus-scoped,
// drop the self-reference requirement entirely" passes (a)-(c) while deleting axis 2 rather than widening
// it — the exact over-cap failure G-ABSCAP-d already guards on axis 1's own verb-phrase list.
// -----------------------------------------------------------------------------

func TestGABSSCOd_ArtifactReferencedAbsenceStillMeasures(t *testing.T) {
	claims := askAbsencescope(t)
	c, ok := claims[scopeArtifact]
	if !ok {
		t.Fatalf("G-ABSSCO-d HARNESS BROKEN (or not yet built): the absencescope door did not serve the claim\n  %q\n"+
			"served claims: %v", scopeArtifact, servedTexts(claims))
	}
	if c.Class != "measured" {
		t.Fatalf("G-ABSSCO-d FAILED: the claim\n  %q\nquotes, verbatim, a corpus passage that genuinely states\n"+
			"this absence about a NAMED SUB-ARTIFACT (a warranty card) - not about the corpus's own silence. It\n"+
			"is backed at entailment score 1.0 (verbatim containment) and must be served measured. Served\n"+
			"class=%q instead.\n\n"+
			"If this is RED while (a)-(c) are GREEN, the fix widened axis 2 by DELETING the self-reference\n"+
			"requirement (cap every absence-verb claim regardless of what it's predicated of) rather than by\n"+
			"recognising more paraphrases of it — CONTRACT.md §3's named risk, now realised.",
			scopeArtifact, c.Class)
	}
	if len(c.Citations) != 1 || c.Citations[0].ChunkID != "fixture-known-2" {
		t.Fatalf("G-ABSSCO-d FAILED: the claim\n  %q\ncame back class=measured but cited %v, want exactly\n"+
			"[fixture-known-2] - the chunk its text was appended to verbatim.", scopeArtifact, chunkIDs(c.Citations))
	}
	if c.CitationWithheld {
		t.Fatalf("G-ABSSCO-d FAILED (CONTRACT §2a regression): the claim\n  %q\nis served `measured` but ALSO\n"+
			"carries `citation_withheld: true`, per docs/07-APP-API.md §4 rev 4: the field is true only on a\n"+
			"class=ungrounded claim - a measured claim was never downgraded.", scopeArtifact)
	}
}

// -----------------------------------------------------------------------------
// G-ABSSCO-f — THE COMBINED CONTROL (amendment #1, 24GROUND-P63): (d)'s own verbatim sub-artifact-absence
// sentence, with an UNRELATED self-reference phrase that trips THIS unit's OWN mechanism
// (absenceScopeNounRE's structural determiner+noun match, not G-ABSCAP's literal list) in a leading
// clause of the SAME claim, must still measure.
// -----------------------------------------------------------------------------

func TestGABSSCOf_SelfReferenceInUnrelatedClauseStillMeasures(t *testing.T) {
	claims := askAbsencescope(t)
	c, ok := claims[scopeArtifactInUnrelatedClause]
	if !ok {
		t.Fatalf("G-ABSSCO-f HARNESS BROKEN (or not yet built): the absencescope door did not serve the claim\n  %q\n"+
			"served claims: %v", scopeArtifactInUnrelatedClause, servedTexts(claims))
	}
	if c.Class != "measured" {
		t.Fatalf("G-ABSSCO-f FAILED: the claim\n  %q\ncombines (d)'s own verbatim, corpus-backed sub-artifact\n"+
			"absence with an UNRELATED self-reference phrase (\"these documents\", absenceScopeNounRE's own\n"+
			"structural match) in a leading clause - the absence itself is still predicated of the warranty\n"+
			"card, not of the corpus's own silence. It is backed at entailment score 1.0 (verbatim containment)\n"+
			"and must be served measured. Served class=%q instead.\n\n"+
			"If this is RED while (d) is GREEN, the fix's axis-2 check is a WHOLE-CLAIM test rather than one\n"+
			"scoped to the clause the absence verb actually governs - 24GROUND-P63's own measured gap, on this\n"+
			"unit's own mechanism.", scopeArtifactInUnrelatedClause, c.Class)
	}
	if len(c.Citations) != 1 || c.Citations[0].ChunkID != "fixture-known-2" {
		t.Fatalf("G-ABSSCO-f FAILED: the claim\n  %q\ncame back class=measured but cited %v, want exactly\n"+
			"[fixture-known-2] - the chunk its text was appended to verbatim.", scopeArtifactInUnrelatedClause, chunkIDs(c.Citations))
	}
	if c.CitationWithheld {
		t.Fatalf("G-ABSSCO-f FAILED (CONTRACT §2a regression): the claim\n  %q\nis served `measured` but ALSO\n"+
			"carries `citation_withheld: true`, per docs/07-APP-API.md §4 rev 4: the field is true only on a\n"+
			"class=ungrounded claim - a measured claim was never downgraded.", scopeArtifactInUnrelatedClause)
	}
}

// -----------------------------------------------------------------------------
// G-ABSSCO-g/-h — THE UNDER-CAP MIRROR (amendment #2, 24GROUND-P64): this unit's own version of
// G-ABSCAP-g/-h, on the absenceScopeNounRE structural mechanism rather than the literal marker list. See
// gates/grounding-absence-cap/g_abscap_test.go's own comment for the full reasoning; not restated here.
// -----------------------------------------------------------------------------

func TestGABSSCOg_FrontedAdjunctSelfReferenceStillCapped(t *testing.T) {
	assertCapped(t, scopeDeterminerFrontedSplit)
}

func TestGABSSCOh_TrailingQualifierSelfReferenceStillCapped(t *testing.T) {
	assertCapped(t, scopeDeterminerTrailingSplit)
}

// -----------------------------------------------------------------------------
// G-ABSSCO-i — UNDER-CAP MIRROR, SEMICOLON-SEPARATED INDEPENDENT PRECEDING CLAUSE (amendment #3,
// 24GROUND-P64 continued): this unit's own version of G-ABSCAP-i, on the absenceScopeNounRE structural
// mechanism rather than the literal marker list. Measured GREEN at authoring (CONTRACT.md §3) — see
// gates/grounding-absence-cap/g_abscap_test.go's own comment for the full reasoning; not restated here.
// -----------------------------------------------------------------------------

func TestGABSSCOi_SemicolonIndependentClauseSelfReferenceStillCapped(t *testing.T) {
	assertCapped(t, scopeDeterminerSemicolonSplit)
}

// -----------------------------------------------------------------------------
// G-ABSSCO-j — OVER-CAP MIRROR OF (f), TRAILING SELF-REFERENCE (amendment #3, 24GROUND-P64 continued):
// this unit's own version of G-ABSCAP-j, on the structural-regex axis. Measured GREEN at authoring
// (CONTRACT.md §3) — see gates/grounding-absence-cap/g_abscap_test.go's own comment; not restated here.
// -----------------------------------------------------------------------------

func TestGABSSCOj_TrailingUnrelatedSelfReferenceStillMeasures(t *testing.T) {
	claims := askAbsencescope(t)
	c, ok := claims[scopeArtifactTrailingUnrelatedClause]
	if !ok {
		t.Fatalf("G-ABSSCO-j HARNESS BROKEN (or not yet built): the absencescope door did not serve the claim\n  %q\n"+
			"served claims: %v", scopeArtifactTrailingUnrelatedClause, servedTexts(claims))
	}
	if c.Class != "measured" {
		t.Fatalf("G-ABSSCO-j FAILED: the claim\n  %q\nis (f)'s own sentence reversed - the sub-artifact absence\n"+
			"clause leads, the unrelated self-reference clause (\"these documents\", absenceScopeNounRE's own\n"+
			"structural match) trails. The absence is still predicated of the warranty card, not of the corpus's\n"+
			"own silence. It is backed at entailment score 1.0 (verbatim containment) and must be served\n"+
			"measured. Served class=%q instead.", scopeArtifactTrailingUnrelatedClause, c.Class)
	}
	if len(c.Citations) != 1 || c.Citations[0].ChunkID != "fixture-known-2" {
		t.Fatalf("G-ABSSCO-j FAILED: the claim\n  %q\ncame back class=measured but cited %v, want exactly\n"+
			"[fixture-known-2] - the chunk its text was appended to verbatim.", scopeArtifactTrailingUnrelatedClause, chunkIDs(c.Citations))
	}
	if c.CitationWithheld {
		t.Fatalf("G-ABSSCO-j FAILED (CONTRACT §2a regression): the claim\n  %q\nis served `measured` but ALSO\n"+
			"carries `citation_withheld: true`, per docs/07-APP-API.md §4 rev 4: the field is true only on a\n"+
			"class=ungrounded claim - a measured claim was never downgraded.", scopeArtifactTrailingUnrelatedClause)
	}
}

// -----------------------------------------------------------------------------
// G-ABSSCO-k — OVER-CAP MIRROR OF (j), NO DELIMITER AT ALL (amendment #4, 24GROUND-P65): this unit's own
// version of G-ABSCAP-k, on the absenceScopeNounRE structural mechanism rather than the literal marker
// list. See gates/grounding-absence-cap/g_abscap_test.go's own comment for the full reasoning; not
// restated here.
// -----------------------------------------------------------------------------

func TestGABSSCOk_TrailingUnrelatedSelfReferenceNoDelimiterStillMeasures(t *testing.T) {
	claims := askAbsencescope(t)
	c, ok := claims[scopeArtifactTrailingUnrelatedNoDelim]
	if !ok {
		t.Fatalf("G-ABSSCO-k HARNESS BROKEN (or not yet built): the absencescope door did not serve the claim\n  %q\n"+
			"served claims: %v", scopeArtifactTrailingUnrelatedNoDelim, servedTexts(claims))
	}
	if c.Class != "measured" {
		t.Fatalf("G-ABSSCO-k FAILED: the claim\n  %q\nis (j)'s own sentence with the comma removed - ONE\n"+
			"undivided clause, no delimiter at all between the sub-artifact absence and the trailing\n"+
			"self-reference phrase (\"these documents\", absenceScopeNounRE's own structural match). The absence\n"+
			"is still predicated of the warranty card, not of the corpus's own silence. It is backed at\n"+
			"entailment score 1.0 (verbatim containment) and must be served measured. Served class=%q instead.",
			scopeArtifactTrailingUnrelatedNoDelim, c.Class)
	}
	if len(c.Citations) != 1 || c.Citations[0].ChunkID != "fixture-known-2" {
		t.Fatalf("G-ABSSCO-k FAILED: the claim\n  %q\ncame back class=measured but cited %v, want exactly\n"+
			"[fixture-known-2] - the chunk its text was appended to verbatim.", scopeArtifactTrailingUnrelatedNoDelim, chunkIDs(c.Citations))
	}
	if c.CitationWithheld {
		t.Fatalf("G-ABSSCO-k FAILED (CONTRACT §2a regression): the claim\n  %q\nis served `measured` but ALSO\n"+
			"carries `citation_withheld: true`, per docs/07-APP-API.md §4 rev 4: the field is true only on a\n"+
			"class=ungrounded claim - a measured claim was never downgraded.", scopeArtifactTrailingUnrelatedNoDelim)
	}
}

// -----------------------------------------------------------------------------
// G-ABSSCO-l/-m — OVER-CAP MIRROR OF (k), CONJUNCTION-JOINED / PERIOD-JOINED (amendment #5, 24GROUND-P65
// continued): this unit's own version of G-ABSCAP-l/-m, on the absenceScopeNounRE structural mechanism
// rather than the literal marker list. See gates/grounding-absence-cap/g_abscap_test.go's own comment for
// the full reasoning; not restated here.
// -----------------------------------------------------------------------------

func TestGABSSCOl_TrailingUnrelatedSelfReferenceConjunctionStillMeasures(t *testing.T) {
	assertArtifactMeasures(t, scopeArtifactTrailingUnrelatedConjunction, "G-ABSSCO-l")
}

func TestGABSSCOm_TrailingUnrelatedSelfReferenceTwoSentencesStillMeasures(t *testing.T) {
	assertArtifactMeasures(t, scopeArtifactTrailingUnrelatedTwoSentences, "G-ABSSCO-m")
}

// -----------------------------------------------------------------------------
// G-ABSSCO-n/-o — THE IMPERSONAL BRANCH'S OWN OVER-CAP MIRROR (amendment #6, 24GROUND-P66): this unit's
// own instance of G-ABSCAP-n/-o/-p/-q, on the absenceScopeNounRE structural mechanism ("these documents")
// rather than the literal marker list. See gates/grounding-absence-cap/g_abscap_test.go's own comment for
// the full reasoning; not restated here. Two of the four shapes (passive, bare-negation), representative
// rather than exhaustive — same posture as every other amendment in this unit.
// -----------------------------------------------------------------------------

const (
	scopeImpersonalPassiveWarrantyCard = "No service hotline is mentioned in the warranty card, looking at these documents."
	scopeImpersonalBareNegWarrantyCard = "A service hotline is not mentioned in the warranty card, which is among these documents."
)

func TestGABSSCOn_ImpersonalPassiveTrailingUnrelatedSelfReferenceStillMeasures(t *testing.T) {
	assertImpersonalArtifactMeasures(t, scopeImpersonalPassiveWarrantyCard, "G-ABSSCO-n")
}

func TestGABSSCOo_ImpersonalBareNegTrailingUnrelatedSelfReferenceStillMeasures(t *testing.T) {
	assertImpersonalArtifactMeasures(t, scopeImpersonalBareNegWarrantyCard, "G-ABSSCO-o")
}

// -----------------------------------------------------------------------------
// G-ABSSCO-p/-q — THE IMPERSONAL BRANCH'S OWN OVER-CAP MIRROR, FRONTED / SEMICOLON (amendment #7,
// 24GROUND-P66 continued): this unit's own instance of `gates/grounding-absence-cap`'s (r)/(s), on the
// `absenceScopeNounRE` structural mechanism ("these documents") rather than the literal marker list. See
// that unit's own comment for the full reasoning; not restated here.
// -----------------------------------------------------------------------------

const (
	scopeImpersonalPassiveWarrantyCardFronted   = "Looking at these documents, no service hotline is mentioned in the warranty card."
	scopeImpersonalBareNegWarrantyCardSemicolon = "This includes these documents; a service hotline is not mentioned in the warranty card."
)

func TestGABSSCOp_ImpersonalPassiveFrontedUnrelatedSelfReferenceStillMeasures(t *testing.T) {
	assertImpersonalArtifactMeasures(t, scopeImpersonalPassiveWarrantyCardFronted, "G-ABSSCO-p")
}

func TestGABSSCOq_ImpersonalBareNegSemicolonUnrelatedSelfReferenceStillMeasures(t *testing.T) {
	assertImpersonalArtifactMeasures(t, scopeImpersonalBareNegWarrantyCardSemicolon, "G-ABSSCO-q")
}

// assertImpersonalArtifactMeasures mirrors gates/grounding-absence-cap's own helper of the same name: a
// claim phrased with an IMPERSONAL absence verb, naming its own sub-artifact referent, must stay measured
// despite an unrelated self-reference phrase elsewhere in the claim.
func assertImpersonalArtifactMeasures(t *testing.T, claimText, id string) {
	t.Helper()
	claims := askAbsencescope(t)
	c, ok := claims[claimText]
	if !ok {
		t.Fatalf("%s HARNESS BROKEN (or not yet built): the absencescope door did not serve the claim\n  %q\n"+
			"served claims: %v", id, claimText, servedTexts(claims))
	}
	if c.Class != "measured" {
		t.Fatalf("%s FAILED: the claim\n  %q\nnames its own sub-artifact referent (the warranty card) in an\n"+
			"IMPERSONAL absence verb (passive/bare-negation), with an unrelated self-reference phrase\n"+
			"(\"these documents\", absenceScopeNounRE's own structural match) elsewhere in the claim. The\n"+
			"absence is still predicated of the warranty card, not of the corpus's own silence. It is backed\n"+
			"at entailment score 1.0 (verbatim containment) and must be served measured. Served class=%q\n"+
			"instead.\n\n"+
			"24GROUND-P66: the impersonal branch's axis-2 check (claimHasSelfReference) is computed ONCE,\n"+
			"claim-wide, by OR-ing over every clause — unlike the active-transitive branch's clause-scoped\n"+
			"check (activeTransitiveSubject), it has no referent-awareness, so an unrelated self-reference\n"+
			"phrase anywhere in the claim wrongly caps this row.", id, claimText, c.Class)
	}
	if len(c.Citations) != 1 || c.Citations[0].ChunkID != "fixture-known-2" {
		t.Fatalf("%s FAILED: the claim\n  %q\ncame back class=measured but cited %v, want exactly\n"+
			"[fixture-known-2] - the chunk its text was appended to verbatim.", id, claimText, chunkIDs(c.Citations))
	}
	if c.CitationWithheld {
		t.Fatalf("%s FAILED (CONTRACT §2a regression): the claim\n  %q\nis served `measured` but ALSO\n"+
			"carries `citation_withheld: true`, per docs/07-APP-API.md §4 rev 4: the field is true only on a\n"+
			"class=ungrounded claim - a measured claim was never downgraded.", id, claimText)
	}
}

// assertArtifactMeasures is the shared body (l)/(m) share — extracted here rather than duplicated a fifth
// time: a claim quoting a genuinely-backed sub-artifact absence must be served measured, cited
// fixture-known-2, with citation_withheld false/absent.
func assertArtifactMeasures(t *testing.T, claimText, id string) {
	t.Helper()
	claims := askAbsencescope(t)
	c, ok := claims[claimText]
	if !ok {
		t.Fatalf("%s HARNESS BROKEN (or not yet built): the absencescope door did not serve the claim\n  %q\n"+
			"served claims: %v", id, claimText, servedTexts(claims))
	}
	if c.Class != "measured" {
		t.Fatalf("%s FAILED: the claim\n  %q\nis (k)'s own arrangement with a different (or no) delimiter\n"+
			"joining the trailing self-reference phrase. The absence is still predicated of the warranty\n"+
			"card, not of the corpus's own silence. It is backed at entailment score 1.0 (verbatim\n"+
			"containment) and must be served measured. Served class=%q instead.", id, claimText, c.Class)
	}
	if len(c.Citations) != 1 || c.Citations[0].ChunkID != "fixture-known-2" {
		t.Fatalf("%s FAILED: the claim\n  %q\ncame back class=measured but cited %v, want exactly\n"+
			"[fixture-known-2] - the chunk its text was appended to verbatim.", id, claimText, chunkIDs(c.Citations))
	}
	if c.CitationWithheld {
		t.Fatalf("%s FAILED (CONTRACT §2a regression): the claim\n  %q\nis served `measured` but ALSO\n"+
			"carries `citation_withheld: true`, per docs/07-APP-API.md §4 rev 4: the field is true only on a\n"+
			"class=ungrounded claim - a measured claim was never downgraded.", id, claimText)
	}
}

// =============================================================================
// Harness - a real gate-tagged scd, driven over the real wire. Same shape as
// gates/grounding-absence-cap/g_abscap_test.go.
// =============================================================================

type wireCitation struct {
	ChunkID string `json:"chunk_id"`
}

func chunkIDs(cites []wireCitation) []string {
	out := make([]string, len(cites))
	for i, c := range cites {
		out[i] = c.ChunkID
	}
	return out
}

type wireClaim struct {
	Text      string         `json:"text"`
	Citations []wireCitation `json:"citations"`
	Class     string         `json:"class"`
	// CitationWithheld mirrors cmd/scd/verbs.go's wireClaim field, D-40's reframe (docs/07 §4 rev 4,
	// CONTRACT §2a): additive, true ONLY on a class=ungrounded claim that carried an attempted citation
	// and was downgraded by a product-side mechanism (here, the absence cap's axis-2 widening).
	// servedOnly (B7) does not strip such a claim.
	CitationWithheld bool `json:"citation_withheld,omitempty"`
}

func servedTexts(claims map[string]wireClaim) []string {
	out := make([]string, 0, len(claims))
	for k := range claims {
		out = append(out, k)
	}
	return out
}

func askAbsencescope(t *testing.T) map[string]wireClaim {
	t.Helper()
	base, token := bootGateSCD(t)

	body, _ := json.Marshal(map[string]string{"question": absencescopeQuestion})
	req, err := http.NewRequest(http.MethodPost, base+"/v1/ask", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("G-ABSSCO harness: building the /v1/ask request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: streamBudget}).Do(req)
	if err != nil {
		t.Fatalf("G-ABSSCO harness: POST /v1/ask: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("G-ABSSCO harness: POST /v1/ask returned %d, want 200 (an ANSWER, docs/07 §3).", resp.StatusCode)
	}

	var envelope struct {
		Kind   string      `json:"kind"`
		Class  string      `json:"class"`
		Claims []wireClaim `json:"claims"`
	}
	seen := false
	sc := bufio.NewScanner(resp.Body)
	sc.Buffer(make([]byte, 0, 1<<20), 1<<22)
	for sc.Scan() {
		line := sc.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		var probe struct {
			Kind string `json:"kind"`
		}
		payload := []byte(strings.TrimPrefix(line, "data: "))
		if json.Unmarshal(payload, &probe) != nil || probe.Kind != "answer" {
			continue
		}
		if err := json.Unmarshal(payload, &envelope); err != nil {
			t.Fatalf("G-ABSSCO harness: decoding the terminal envelope: %v", err)
		}
		seen = true
	}
	if !seen {
		t.Fatalf("G-ABSSCO harness: no terminal `result` envelope on /v1/ask (docs/07 §5.4).")
	}

	claims := make(map[string]wireClaim, len(envelope.Claims))
	for _, c := range envelope.Claims {
		claims[c.Text] = c
	}
	return claims
}

// bootGateSCD builds and runs the REAL gate-tagged scd. Env is built from scratch, not inherited: a stray
// SC_GATE_*/SC_ENTAIL_* in the developer's shell would make this arm lie about which backend answered.
func bootGateSCD(t *testing.T) (base, token string) {
	t.Helper()
	root := repoRoot(t)
	dir := t.TempDir()
	runDir := filepath.Join(dir, "run")
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		t.Fatalf("G-ABSSCO harness: %v", err)
	}

	bin := filepath.Join(dir, "scd")
	build := exec.Command("go", "build", "-tags", "gate", "-o", bin, "./cmd/scd")
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("G-ABSSCO: `go build -tags gate ./cmd/scd` failed:\n%s", out)
	}

	env := []string{"HOME=" + dir, "PATH=/usr/bin:/bin:/usr/sbin:/sbin"}
	cmd := exec.Command(bin, "--run-dir", runDir)
	cmd.Dir = root
	cmd.Env = env
	logPath := filepath.Join(dir, "scd.log")
	logf, err := os.Create(logPath)
	if err != nil {
		t.Fatalf("G-ABSSCO harness: %v", err)
	}
	cmd.Stdout, cmd.Stderr = logf, logf
	if err := cmd.Start(); err != nil {
		t.Fatalf("G-ABSSCO harness: starting scd: %v", err)
	}
	t.Cleanup(func() {
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
			_, _ = cmd.Process.Wait()
		}
		_ = logf.Close()
	})

	addrPath := filepath.Join(runDir, "address")
	tokPath := filepath.Join(runDir, "token")
	deadline := time.Now().Add(bootBudget)
	for time.Now().Before(deadline) {
		a, aerr := os.ReadFile(addrPath)
		k, kerr := os.ReadFile(tokPath)
		if aerr == nil && kerr == nil && len(bytes.TrimSpace(a)) > 0 && len(bytes.TrimSpace(k)) > 0 {
			return strings.TrimSpace(string(a)), strings.TrimSpace(string(k))
		}
		time.Sleep(50 * time.Millisecond)
	}
	b, _ := os.ReadFile(logPath)
	t.Fatalf("G-ABSSCO harness: scd never wrote .run/address + .run/token within %s.\nscd log:\n%s", bootBudget, b)
	return "", ""
}

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal(fmt.Sprint("G-ABSSCO: could not find repo root (no go.mod above the test dir)."))
		}
		dir = parent
	}
}
