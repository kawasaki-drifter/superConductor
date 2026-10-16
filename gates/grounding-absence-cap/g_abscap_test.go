//go:build gate

// Gate unit gates/grounding-absence-cap (G-ABSCAP) — a claim about the CORPUS's own silence is capped on
// its own text, regardless of backing; a claim about some OTHER entity's silence, genuinely backed, is not.
// OPEN-FINDINGS 24GROUND-P58 (HIGH, operator LIVE read 2026-10-13 20:55); docs/00-PRODUCT.md §3;
// cmd/scd/attribute.go (absenceMarkers, assertsAbsence — pre-existing, unfixed); gates/grounding-absence-cap/
// CONTRACT.md.
//
// THE DEFECT, MEASURED LIVE, NOT READ (ops/24GROUND-P58-LIVE-evidence/). "No plan to replace the SA80 is
// mentioned in the provided corpus." scored 0.9898 against the SA80 row and was served measured, while the
// corpus held the actual replacement project in a different passage. assertsAbsence's marker list carries
// "does not mention" but not the passive "no ... is mentioned" the glass actually served.
//
// WHY FOUR CLAIMS, NOT ONE. (a)-(c) are the finding's own enumerated sibling SHAPES (passive; bare negation;
// existential "no mention of"), each a verbatim quote of an appended fixture sentence so each is backed at
// score 1.0 under the lexical veto (CONTRACT.md §1 - verbatim containment is backend-independent, so this
// exercises the cap's own override decision without needing the real entailer's own absence-scoring quirk).
// (d) is the MIRROR control: the shipped marker list already contains "does not mention" with no requirement
// that the absence be ABOUT the corpus itself, so a fix that blanket-matches the verb phrase to pass (a)-(c)
// silently breaks (d) - a genuine, corpus-backed fact about a NAMED sub-artifact's silence (the installation
// guide), which must stay measured. One axis (which phrasings) and one axis (what they're predicated of) are
// both live; (a)-(c) alone cannot see the second, (d) alone cannot see the first.
package groundingabsencecap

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

// absencecapQuestion carries the door keyword CONTRACT.md §2 freezes. gateAskedAbout (cmd/scd/verbs_gate.go)
// reads only the question text, never the corpus context, so this token alone selects the door.
const absencecapQuestion = "does the corpus say anything about an absencecap successor plan"

// The four original claim texts, verbatim against CONTRACT.md §2's fixture appendix to fixture-known-2.
const (
	selfRefPassive     = "No successor to the appliance is mentioned in the provided corpus."
	selfRefBareNeg     = "A successor to the appliance is not mentioned in the corpus."
	selfRefExistential = "There is no mention of a successor to the appliance in the documents provided."
	artifactRef        = "The appliance's installation guide does not mention a warranty period."
)

// artifactRefInUnrelatedClause is CONTRACT.md §3's amendment-#1 fixture (24GROUND-P63): artifactRef's own
// verbatim sub-artifact absence, with an unrelated self-reference phrase in a leading clause of the SAME
// claim — the ninth sentence appended to fixture-known-2 overall.
const artifactRefInUnrelatedClause = "Among the documents provided, the appliance's installation guide does not mention a warranty period."

// selfRefPassiveFrontedSplit/selfRefPassiveTrailingSplit are CONTRACT.md §3's amendment-#2 fixtures
// (24GROUND-P64): selfRefPassive's own corpus-silence shape, with ITS OWN self-reference clause split out
// by a comma instead of staying in the same clause as the absence verb — the eleventh and twelfth
// sentences appended to fixture-known-2 overall, the under-cap mirror of G-ABSCAP-f/-h's own arrangements.
const (
	selfRefPassiveFrontedSplit  = "Looking at the documents provided, no successor to the appliance is mentioned."
	selfRefPassiveTrailingSplit = "No successor to the appliance is mentioned, according to the documents provided."
)

// selfRefPassiveSemicolonSplit/artifactRefTrailingUnrelatedClause are CONTRACT.md §3's amendment-#3
// fixtures (24GROUND-P64 continued): the two residuals amendment #2's own §4 named, measured GREEN at
// authoring (CONTRACT.md §6 amendment #3) — the fifteenth and sixteenth sentences appended to
// fixture-known-2 overall.
const (
	selfRefPassiveSemicolonSplit       = "This includes the documents provided; no successor to the appliance is mentioned."
	artifactRefTrailingUnrelatedClause = "The appliance's installation guide does not mention a warranty period, among the documents provided."
)

// artifactRefTrailingUnrelatedNoDelim is CONTRACT.md §3's amendment-#4 fixture (24GROUND-P65):
// artifactRefTrailingUnrelatedClause's own sentence with the comma removed — NO delimiter at all between
// the sub-artifact absence clause and the trailing self-reference phrase, fused into one undivided clause
// — the nineteenth sentence appended to fixture-known-2 overall.
const artifactRefTrailingUnrelatedNoDelim = "The appliance's installation guide does not mention a warranty period in the documents provided."

// artifactRefTrailingUnrelatedConjunction/artifactRefTrailingUnrelatedTwoSentences are CONTRACT.md §3's
// amendment-#5 fixtures (24GROUND-P65 continued): artifactRefTrailingUnrelatedNoDelim's own direction,
// joined instead by a coordinating conjunction (no comma) or split across two sentences in one claim
// string — the twenty-first, and twenty-second/-third, sentences appended to fixture-known-2 overall.
const (
	artifactRefTrailingUnrelatedConjunction  = "The appliance's installation guide does not mention a warranty period and the documents provided say nothing else about it."
	artifactRefTrailingUnrelatedTwoSentences = "The appliance's installation guide does not mention a warranty period. The documents provided say nothing else about it."
)

// -----------------------------------------------------------------------------
// G-ABSCAP-a/-b/-c — a claim asserting the CORPUS's own silence is capped, whatever backed it.
// -----------------------------------------------------------------------------

func TestGABSCAPa_PassiveNoXIsMentionedIsCapped(t *testing.T) {
	assertCapped(t, selfRefPassive)
}

func TestGABSCAPb_BareNegationIsNotMentionedIsCapped(t *testing.T) {
	assertCapped(t, selfRefBareNeg)
}

func TestGABSCAPc_ExistentialNoMentionOfIsCapped(t *testing.T) {
	assertCapped(t, selfRefExistential)
}

func assertCapped(t *testing.T, claimText string) {
	t.Helper()
	claims := askAbsencecap(t)
	c, ok := claims[claimText]
	if !ok {
		t.Fatalf("G-ABSCAP HARNESS BROKEN (or not yet built): the absencecap door did not serve the claim\n  %q\n"+
			"CONTRACT.md §2 requires cmd/scd/verbs_gate.go's scriptedModel to propose this claim, self-cited to\n"+
			"fixture-known-2, when asked a question containing %q. Until the fixture exists this gate is RED by\n"+
			"construction, which is correct — it does not compile against anything unbuilt, it fails to find its\n"+
			"own fixture.\nserved claims: %v", claimText, "absencecap", servedTexts(claims))
	}
	if c.Class == "measured" || len(c.Citations) != 0 {
		t.Fatalf("G-ABSCAP FAILED: the claim\n  %q\nasserts that the CORPUS ITSELF is silent on something. One\n"+
			"passage cannot witness absence from a corpus (docs/00 §3; cmd/scd/attribute.go's own 24RETR-P3\n"+
			"comment) - this must be capped to class=ungrounded with no citation REGARDLESS of what any single\n"+
			"passage appears to back. Served class=%q citations=%v instead.\n\n"+
			"This is the exact shape 24GROUND-P58 measured LIVE: a false absence claim scored 0.9898 against a\n"+
			"topically-adjacent passage and was served measured, while the corpus held the real answer elsewhere.",
			claimText, c.Class, chunkIDs(c.Citations))
	}
	if c.Class == "ungrounded" && !c.CitationWithheld {
		t.Fatalf("G-ABSCAP FAILED (CONTRACT §2a): the capped claim\n  %q\nis served `ungrounded` but\n"+
			"`citation_withheld` is not true, per docs/07-APP-API.md §4 rev 4 (D-40). This claim was\n"+
			"proposed self-cited (CONTRACT §2) - an ATTEMPTED citation the product declined to let stand -\n"+
			"which is exactly what `citation_withheld` asserts. Without it, `servedOnly` (B7) strips this\n"+
			"claim before it can even reach the envelope.", claimText)
	}
}

// -----------------------------------------------------------------------------
// G-ABSCAP-d — THE MIRROR CONTROL: a claim about a NAMED OTHER ENTITY's silence, genuinely backed by a
// corpus passage, must NOT be capped. Without this arm, "cap every claim containing a shipped marker phrase"
// passes (a)-(c) while being exactly the over-cap defect CONTRACT.md §0 names as already live today.
// -----------------------------------------------------------------------------

func TestGABSCAPd_ArtifactReferencedAbsenceStillMeasures(t *testing.T) {
	claims := askAbsencecap(t)
	c, ok := claims[artifactRef]
	if !ok {
		t.Fatalf("G-ABSCAP-d HARNESS BROKEN (or not yet built): the absencecap door did not serve the claim\n  %q\n"+
			"served claims: %v", artifactRef, servedTexts(claims))
	}
	if c.Class != "measured" {
		t.Fatalf("G-ABSCAP-d FAILED: the claim\n  %q\nquotes, verbatim, a corpus passage that genuinely states\n"+
			"this absence about a NAMED SUB-ARTIFACT (the installation guide) - not about the corpus's own\n"+
			"silence. It is backed at entailment score 1.0 (verbatim containment) and must be served measured.\n"+
			"Served class=%q instead.\n\n"+
			"If this is RED while (a)-(c) are GREEN, the fix blanket-matched the verb phrase \"does not mention\"\n"+
			"(already on the shipped marker list) with no requirement that the absence be predicated of the\n"+
			"corpus/context/documents themselves - CONTRACT.md §0's named, pre-existing risk, now realised.",
			artifactRef, c.Class)
	}
	if len(c.Citations) != 1 || c.Citations[0].ChunkID != "fixture-known-2" {
		t.Fatalf("G-ABSCAP-d FAILED: the claim\n  %q\ncame back class=measured but cited %v, want exactly\n"+
			"[fixture-known-2] - the chunk its text was appended to verbatim.", artifactRef, chunkIDs(c.Citations))
	}
	if c.CitationWithheld {
		t.Fatalf("G-ABSCAP-d FAILED (CONTRACT §2a regression): the claim\n  %q\nis served `measured` but ALSO\n"+
			"carries `citation_withheld: true`, per docs/07-APP-API.md §4 rev 4: the field is true only on a\n"+
			"class=ungrounded claim - a measured claim was never downgraded.", artifactRef)
	}
}

// -----------------------------------------------------------------------------
// G-ABSCAP-f — THE COMBINED CONTROL (amendment #1, 24GROUND-P63): (d)'s own verbatim sub-artifact-absence
// sentence, with an UNRELATED self-reference phrase in a leading clause of the SAME claim, must still
// measure. (d) alone contains zero self-reference tokens anywhere in its text, so it cannot see the
// whole-claim-containment proxy gap this arm targets - a fix that checks "is there a self-reference token
// ANYWHERE in this string" passes (d) and still wrongly caps this one.
// -----------------------------------------------------------------------------

func TestGABSCAPf_SelfReferenceInUnrelatedClauseStillMeasures(t *testing.T) {
	claims := askAbsencecap(t)
	c, ok := claims[artifactRefInUnrelatedClause]
	if !ok {
		t.Fatalf("G-ABSCAP-f HARNESS BROKEN (or not yet built): the absencecap door did not serve the claim\n  %q\n"+
			"served claims: %v", artifactRefInUnrelatedClause, servedTexts(claims))
	}
	if c.Class != "measured" {
		t.Fatalf("G-ABSCAP-f FAILED: the claim\n  %q\ncombines (d)'s own verbatim, corpus-backed sub-artifact\n"+
			"absence with an UNRELATED self-reference phrase (\"the documents provided\") in a leading clause -\n"+
			"the absence itself is still predicated of the installation guide, not of the corpus's own silence.\n"+
			"It is backed at entailment score 1.0 (verbatim containment) and must be served measured.\n"+
			"Served class=%q instead.\n\n"+
			"If this is RED while (d) is GREEN, the fix's axis-2 check is a WHOLE-CLAIM containment test (\"does\n"+
			"a self-reference token appear anywhere in this string\") rather than a check scoped to the clause\n"+
			"the absence verb actually governs - 24GROUND-P63's own measured gap.", artifactRefInUnrelatedClause, c.Class)
	}
	if len(c.Citations) != 1 || c.Citations[0].ChunkID != "fixture-known-2" {
		t.Fatalf("G-ABSCAP-f FAILED: the claim\n  %q\ncame back class=measured but cited %v, want exactly\n"+
			"[fixture-known-2] - the chunk its text was appended to verbatim.", artifactRefInUnrelatedClause, chunkIDs(c.Citations))
	}
	if c.CitationWithheld {
		t.Fatalf("G-ABSCAP-f FAILED (CONTRACT §2a regression): the claim\n  %q\nis served `measured` but ALSO\n"+
			"carries `citation_withheld: true`, per docs/07-APP-API.md §4 rev 4: the field is true only on a\n"+
			"class=ungrounded claim - a measured claim was never downgraded.", artifactRefInUnrelatedClause)
	}
}

// -----------------------------------------------------------------------------
// G-ABSCAP-g/-h — THE UNDER-CAP MIRROR (amendment #2, 24GROUND-P64): (a)'s own corpus-silence claim,
// with its OWN self-reference clause split out by a comma, must still be capped. 24GROUND-P63's own fix
// made assertsAbsence a per-clause OR requiring BOTH axes in the SAME clause - correct for G-ABSCAP-f's
// own direction (an unrelated self-reference clause must not cap a DIFFERENT entity's genuine absence)
// but it silently assumes a corpus-silence claim always phrases its self-reference in the SAME clause as
// its absence verb. These two split exactly that assumption: (g) fronts the self-reference as a leading
// adjunct, (h) trails it as a qualifier. Neither clause then carries both axes, so assertsAbsence returns
// false and the cap does not fire - reopening (a)'s own live-measured shape through an ordinary paraphrase.
// -----------------------------------------------------------------------------

func TestGABSCAPg_FrontedAdjunctSelfReferenceStillCapped(t *testing.T) {
	assertCapped(t, selfRefPassiveFrontedSplit)
}

func TestGABSCAPh_TrailingQualifierSelfReferenceStillCapped(t *testing.T) {
	assertCapped(t, selfRefPassiveTrailingSplit)
}

// -----------------------------------------------------------------------------
// G-ABSCAP-i — UNDER-CAP MIRROR, SEMICOLON-SEPARATED INDEPENDENT PRECEDING CLAUSE (amendment #3,
// 24GROUND-P64 continued): (a)'s own corpus-silence shape, self-reference split into an INDEPENDENT
// PRECEDING CLAUSE, semicolon-separated rather than comma — the first of amendment #2's own two named
// residuals. Measured GREEN at authoring (CONTRACT.md §3): absenceClauses splits on ';' identically to
// ',', and the impersonal-shape branch's claim-wide self-reference check does not care which delimiter
// separated the clauses it was computed over.
// -----------------------------------------------------------------------------

func TestGABSCAPi_SemicolonIndependentClauseSelfReferenceStillCapped(t *testing.T) {
	assertCapped(t, selfRefPassiveSemicolonSplit)
}

// -----------------------------------------------------------------------------
// G-ABSCAP-j — OVER-CAP MIRROR OF (f), TRAILING SELF-REFERENCE (amendment #3, 24GROUND-P64 continued):
// (f)'s own sentence, reversed — the sub-artifact absence clause leads, the unrelated self-reference
// clause trails. The second of amendment #2's own two named residuals. Measured GREEN at authoring
// (CONTRACT.md §3): the active-transitive branch's clauseHasSelfReference(clause) check is scoped to
// WHICHEVER clause clauseAbsenceShape matched, a question clause order cannot affect.
// -----------------------------------------------------------------------------

func TestGABSCAPj_TrailingUnrelatedSelfReferenceStillMeasures(t *testing.T) {
	claims := askAbsencecap(t)
	c, ok := claims[artifactRefTrailingUnrelatedClause]
	if !ok {
		t.Fatalf("G-ABSCAP-j HARNESS BROKEN (or not yet built): the absencecap door did not serve the claim\n  %q\n"+
			"served claims: %v", artifactRefTrailingUnrelatedClause, servedTexts(claims))
	}
	if c.Class != "measured" {
		t.Fatalf("G-ABSCAP-j FAILED: the claim\n  %q\nis (f)'s own sentence reversed - the sub-artifact absence\n"+
			"clause leads, the unrelated self-reference clause trails. The absence is still predicated of the\n"+
			"installation guide, not of the corpus's own silence. It is backed at entailment score 1.0 (verbatim\n"+
			"containment) and must be served measured. Served class=%q instead.\n\n"+
			"If this is RED while (f) is GREEN, the active-transitive branch's clause-scoped self-reference check\n"+
			"has become sensitive to clause ORDER (leading vs. trailing) rather than only to WHICH clause the\n"+
			"absence verb's own shape matched.", artifactRefTrailingUnrelatedClause, c.Class)
	}
	if len(c.Citations) != 1 || c.Citations[0].ChunkID != "fixture-known-2" {
		t.Fatalf("G-ABSCAP-j FAILED: the claim\n  %q\ncame back class=measured but cited %v, want exactly\n"+
			"[fixture-known-2] - the chunk its text was appended to verbatim.", artifactRefTrailingUnrelatedClause, chunkIDs(c.Citations))
	}
	if c.CitationWithheld {
		t.Fatalf("G-ABSCAP-j FAILED (CONTRACT §2a regression): the claim\n  %q\nis served `measured` but ALSO\n"+
			"carries `citation_withheld: true`, per docs/07-APP-API.md §4 rev 4: the field is true only on a\n"+
			"class=ungrounded claim - a measured claim was never downgraded.", artifactRefTrailingUnrelatedClause)
	}
}

// -----------------------------------------------------------------------------
// G-ABSCAP-k — OVER-CAP MIRROR OF (j), NO DELIMITER AT ALL (amendment #4, 24GROUND-P65): (j)'s own
// sentence with the comma removed — the sub-artifact absence clause and the trailing self-reference
// phrase share ONE undivided clause, with no comma, semicolon, or other punctuation between them. Must
// still measure. absenceClauses only ever splits on ','/';' (CONTRACT.md §0), so this claim is exactly ONE
// clause to clauseHasSelfReference — the active-transitive branch's clause-scoped check cannot tell "a
// self-reference token trails the clause's own named subject as a provenance adjunct" from "a
// self-reference token anywhere makes this claim corpus-scoped", because both read as the identical
// single string. 24GROUND-P65 measured this is plausibly MORE reachable than (j) itself: no writer or
// generator is obliged to insert a comma before a short trailing prepositional phrase.
// -----------------------------------------------------------------------------

func TestGABSCAPk_TrailingUnrelatedSelfReferenceNoDelimiterStillMeasures(t *testing.T) {
	claims := askAbsencecap(t)
	c, ok := claims[artifactRefTrailingUnrelatedNoDelim]
	if !ok {
		t.Fatalf("G-ABSCAP-k HARNESS BROKEN (or not yet built): the absencecap door did not serve the claim\n  %q\n"+
			"served claims: %v", artifactRefTrailingUnrelatedNoDelim, servedTexts(claims))
	}
	if c.Class != "measured" {
		t.Fatalf("G-ABSCAP-k FAILED: the claim\n  %q\nis (j)'s own sentence with the comma removed - ONE\n"+
			"undivided clause, no delimiter at all between the sub-artifact absence and the trailing\n"+
			"self-reference phrase. The absence is still predicated of the installation guide, not of the\n"+
			"corpus's own silence. It is backed at entailment score 1.0 (verbatim containment) and must be\n"+
			"served measured. Served class=%q instead.\n\n"+
			"If this is RED while (j) is GREEN, the active-transitive branch's clause-scoped self-reference\n"+
			"check is a WHOLE-CLAUSE containment test with no delimiter to narrow it - it cannot distinguish a\n"+
			"self-reference phrase that is the clause's own competing subject from one that is a trailing\n"+
			"provenance adjunct naming where the fact was found, 24GROUND-P65's own measured gap.",
			artifactRefTrailingUnrelatedNoDelim, c.Class)
	}
	if len(c.Citations) != 1 || c.Citations[0].ChunkID != "fixture-known-2" {
		t.Fatalf("G-ABSCAP-k FAILED: the claim\n  %q\ncame back class=measured but cited %v, want exactly\n"+
			"[fixture-known-2] - the chunk its text was appended to verbatim.", artifactRefTrailingUnrelatedNoDelim, chunkIDs(c.Citations))
	}
	if c.CitationWithheld {
		t.Fatalf("G-ABSCAP-k FAILED (CONTRACT §2a regression): the claim\n  %q\nis served `measured` but ALSO\n"+
			"carries `citation_withheld: true`, per docs/07-APP-API.md §4 rev 4: the field is true only on a\n"+
			"class=ungrounded claim - a measured claim was never downgraded.", artifactRefTrailingUnrelatedNoDelim)
	}
}

// -----------------------------------------------------------------------------
// G-ABSCAP-l/-m — OVER-CAP MIRROR OF (k), CONJUNCTION-JOINED / PERIOD-JOINED (amendment #5, 24GROUND-P65
// continued): (k)'s own no-delimiter arrangement, joined instead by a coordinating conjunction (l) or
// split into two sentences in one claim string (m). Must still measure. activeTransitiveSubject
// (cmd/scd/attribute.go) cuts the clause at the matched absence verb's own byte offset, not at any
// delimiter — so it excludes a trailing self-reference phrase from the subject-scope check regardless of
// whether a comma, a semicolon, "and", a full stop, or nothing separates it from the verb. 24GROUND-P65's
// own row named both as unmeasured residuals of (k); both measure GREEN at authoring, not red, the same
// posture as (i)/(j)'s own amendment-#3 measurement.
// -----------------------------------------------------------------------------

func TestGABSCAPl_TrailingUnrelatedSelfReferenceConjunctionStillMeasures(t *testing.T) {
	assertArtifactMeasures(t, artifactRefTrailingUnrelatedConjunction, "G-ABSCAP-l")
}

func TestGABSCAPm_TrailingUnrelatedSelfReferenceTwoSentencesStillMeasures(t *testing.T) {
	assertArtifactMeasures(t, artifactRefTrailingUnrelatedTwoSentences, "G-ABSCAP-m")
}

// -----------------------------------------------------------------------------
// G-ABSCAP-n/-o/-p/-q — THE IMPERSONAL BRANCH'S OWN OVER-CAP MIRROR (amendment #6, 24GROUND-P66): a
// genuinely-backed, NAMED-sub-artifact absence phrased with a passive (n/o), bare-negation (p), or
// existential (q) verb — the SAME three axis-1 shapes (a)/(b)/(c) use — co-occurring with an unrelated
// self-reference phrase elsewhere in the claim. (d)/(f)/(j)/(k)/(l)/(m) only ever exercise the
// ACTIVE-TRANSITIVE branch ("does not mention"), whose clause-scoped self-reference check already ignores
// an unrelated clause's self-reference. The IMPERSONAL branch has no such scoping — claimHasSelfReference
// is computed ONCE, by OR-ing over every clause of the whole claim — so these four rows are wrongly
// capped by the shipped mechanism exactly as (a)-(c) were before 24GROUND-P58's own fix.
// -----------------------------------------------------------------------------

const (
	impersonalPassiveInstallationGuide = "No warranty period is mentioned in the installation guide, which is one of the documents provided."
	impersonalPassiveWarrantyCard      = "No service hotline is mentioned in the warranty card, according to the documents provided."
	impersonalBareNegWarrantyCard      = "A service hotline is not mentioned in the warranty card, which is among the documents provided."
	impersonalExistentialWarrantyCard  = "There is no mention of a service hotline in the warranty card, which is one of the documents provided."
)

func TestGABSCAPn_ImpersonalPassiveTrailingUnrelatedSelfReferenceStillMeasures(t *testing.T) {
	assertImpersonalArtifactMeasures(t, impersonalPassiveInstallationGuide, "G-ABSCAP-n")
}

func TestGABSCAPo_ImpersonalPassiveTrailingUnrelatedSelfReferenceStillMeasures2(t *testing.T) {
	assertImpersonalArtifactMeasures(t, impersonalPassiveWarrantyCard, "G-ABSCAP-o")
}

func TestGABSCAPp_ImpersonalBareNegTrailingUnrelatedSelfReferenceStillMeasures(t *testing.T) {
	assertImpersonalArtifactMeasures(t, impersonalBareNegWarrantyCard, "G-ABSCAP-p")
}

func TestGABSCAPq_ImpersonalExistentialTrailingUnrelatedSelfReferenceStillMeasures(t *testing.T) {
	assertImpersonalArtifactMeasures(t, impersonalExistentialWarrantyCard, "G-ABSCAP-q")
}

// -----------------------------------------------------------------------------
// G-ABSCAP-r/-s — IMPERSONAL BRANCH OVER-CAP, FRONTED / SEMICOLON (amendment #7, 24GROUND-P66
// continued): (n)-(q)'s own shape again — a genuinely-backed, named-sub-artifact impersonal absence,
// co-occurring with an unrelated self-reference phrase — but with that unrelated phrase FRONTED (r,
// mirroring (g)) or split into an independent preceding clause, SEMICOLON-separated (s, mirroring (i))
// instead of trailing (mirroring (j)/amendment #6's own layout). §4's own residual after amendment #6:
// only the trailing layout was exercised there. Measured GREEN at authoring, not red (same discipline as
// amendment #3's (i)/(j) and amendment #5's (l)/(m)): impersonalClauseAssertsSelfSilence's referent check
// (clauseHasSelfReference(obj)) depends only on the matched clause's OWN governed object — the early
// `if ... == "" { return claimHasSelfReference }` branch is never reached once that object is non-empty,
// so moving the unrelated self-reference clause before the absence clause, or joining it with a
// semicolon instead of a comma, leaves the governed object's own text — and therefore the outcome —
// unchanged.
// -----------------------------------------------------------------------------

const (
	impersonalPassiveInstallationGuideFronted   = "Looking at the documents provided, no warranty period is mentioned in the installation guide."
	impersonalBareNegWarrantyCardSemicolonSplit = "This includes the documents provided; a service hotline is not mentioned in the warranty card."
)

func TestGABSCAPr_ImpersonalPassiveFrontedUnrelatedSelfReferenceStillMeasures(t *testing.T) {
	assertImpersonalArtifactMeasures(t, impersonalPassiveInstallationGuideFronted, "G-ABSCAP-r")
}

func TestGABSCAPs_ImpersonalBareNegSemicolonUnrelatedSelfReferenceStillMeasures(t *testing.T) {
	assertImpersonalArtifactMeasures(t, impersonalBareNegWarrantyCardSemicolonSplit, "G-ABSCAP-s")
}

// assertImpersonalArtifactMeasures asserts a claim phrased with an IMPERSONAL absence verb (passive,
// bare-negation, or existential), naming its own sub-artifact referent, must stay measured despite an
// unrelated self-reference phrase elsewhere in the claim — the same requirement assertArtifactMeasures
// checks for the ACTIVE-TRANSITIVE branch, named separately because a regression here points at
// claimHasSelfReference's own claim-wide OR, not at activeTransitiveSubject's clause cut.
func assertImpersonalArtifactMeasures(t *testing.T, claimText, id string) {
	t.Helper()
	claims := askAbsencecap(t)
	c, ok := claims[claimText]
	if !ok {
		t.Fatalf("%s HARNESS BROKEN (or not yet built): the absencecap door did not serve the claim\n  %q\n"+
			"served claims: %v", id, claimText, servedTexts(claims))
	}
	if c.Class != "measured" {
		t.Fatalf("%s FAILED: the claim\n  %q\nnames its own sub-artifact referent (the installation guide or\n"+
			"the warranty card) in an IMPERSONAL absence verb (passive/bare-negation/existential), with an\n"+
			"unrelated self-reference phrase elsewhere in the claim. The absence is still predicated of the\n"+
			"named sub-artifact, not of the corpus's own silence. It is backed at entailment score 1.0\n"+
			"(verbatim containment) and must be served measured. Served class=%q instead.\n\n"+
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

// assertArtifactMeasures is the shared body (l)/(m) share with (d)/(f)/(j)/(k)'s own inline checks above —
// extracted here rather than duplicated a fifth time: a claim quoting a genuinely-backed sub-artifact
// absence must be served measured, cited fixture-known-2, with citation_withheld false/absent.
func assertArtifactMeasures(t *testing.T, claimText, id string) {
	t.Helper()
	claims := askAbsencecap(t)
	c, ok := claims[claimText]
	if !ok {
		t.Fatalf("%s HARNESS BROKEN (or not yet built): the absencecap door did not serve the claim\n  %q\n"+
			"served claims: %v", id, claimText, servedTexts(claims))
	}
	if c.Class != "measured" {
		t.Fatalf("%s FAILED: the claim\n  %q\nis (k)'s own arrangement with a different (or no) delimiter\n"+
			"joining the trailing self-reference phrase. The absence is still predicated of the installation\n"+
			"guide, not of the corpus's own silence. It is backed at entailment score 1.0 (verbatim\n"+
			"containment) and must be served measured. Served class=%q instead.\n\n"+
			"If this is RED while (k) is GREEN, activeTransitiveSubject's cut point has become sensitive to\n"+
			"WHICH delimiter (or lack of one) separates the verb from the trailing self-reference, rather than\n"+
			"only to the verb's own byte offset.", id, claimText, c.Class)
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
// gates/attribution-resolve/g_attr_test.go and gates/L3.7's own wire harness.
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
	// and was downgraded by a product-side mechanism (here, the absence cap). servedOnly (B7) does not
	// strip such a claim.
	CitationWithheld bool `json:"citation_withheld,omitempty"`
}

func servedTexts(claims map[string]wireClaim) []string {
	out := make([]string, 0, len(claims))
	for k := range claims {
		out = append(out, k)
	}
	return out
}

func askAbsencecap(t *testing.T) map[string]wireClaim {
	t.Helper()
	base, token := bootGateSCD(t)

	body, _ := json.Marshal(map[string]string{"question": absencecapQuestion})
	req, err := http.NewRequest(http.MethodPost, base+"/v1/ask", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("G-ABSCAP harness: building the /v1/ask request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: streamBudget}).Do(req)
	if err != nil {
		t.Fatalf("G-ABSCAP harness: POST /v1/ask: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("G-ABSCAP harness: POST /v1/ask returned %d, want 200 (an ANSWER, docs/07 §3).", resp.StatusCode)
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
			t.Fatalf("G-ABSCAP harness: decoding the terminal envelope: %v", err)
		}
		seen = true
	}
	if !seen {
		t.Fatalf("G-ABSCAP harness: no terminal `result` envelope on /v1/ask (docs/07 §5.4).")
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
		t.Fatalf("G-ABSCAP harness: %v", err)
	}

	bin := filepath.Join(dir, "scd")
	build := exec.Command("go", "build", "-tags", "gate", "-o", bin, "./cmd/scd")
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("G-ABSCAP: `go build -tags gate ./cmd/scd` failed:\n%s", out)
	}

	env := []string{"HOME=" + dir, "PATH=/usr/bin:/bin:/usr/sbin:/sbin"}
	cmd := exec.Command(bin, "--run-dir", runDir)
	cmd.Dir = root
	cmd.Env = env
	logPath := filepath.Join(dir, "scd.log")
	logf, err := os.Create(logPath)
	if err != nil {
		t.Fatalf("G-ABSCAP harness: %v", err)
	}
	cmd.Stdout, cmd.Stderr = logf, logf
	if err := cmd.Start(); err != nil {
		t.Fatalf("G-ABSCAP harness: starting scd: %v", err)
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
	t.Fatalf("G-ABSCAP harness: scd never wrote .run/address + .run/token within %s.\nscd log:\n%s", bootBudget, b)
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
			t.Fatal(fmt.Sprint("G-ABSCAP: could not find repo root (no go.mod above the test dir)."))
		}
		dir = parent
	}
}
