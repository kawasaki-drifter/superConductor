//go:build gate

// Gate unit gates/grounding-projection (G-PRJ) — a claim is NOT backed merely because its tokens are a
// contiguous PROJECTION of the cited sentence. OPEN-FINDINGS 24GROUND-P14 (HIGH, prover pass 153);
// docs/00-PRODUCT.md:47,105,115; docs/07-APP-API.md §3-§4; docs/08-MODEL-BOUNDARY.md §3;
// gates/grounding-projection/CONTRACT.md.
//
// Written WITHOUT reading api/grounding/support.go (the veto's condition set — the subject) or
// cmd/scd/attribute.go. What it was written from: docs/07 §3-§4, the 24GROUND-P14 row body, this reviewer's
// own frozen G-VCV and G-PCC units, and cmd/scd/verbs_gate.go (//go:build gate — the exam's instrument, not
// the subject). CONTRACT §0 records two contaminations, including this reviewer's own same-pass read of
// services/agent/backing.go at G-PCC's acceptance.
//
// THE ONE IDEA, AND IT IS A SUBTRACTION RATHER THAN A CONTRADICTION. Every arm of gates/grounding-support is
// built on claims that carry a token or an adjacency the chunk does NOT have — the contradiction axis. A
// frame-strip carries NOTHING the chunk lacks: it is a verbatim contiguous span, a sub-multiset and a
// sub-bigram-set, so it satisfies the veto's every condition by construction and the whole family sits on the
// wrong side of the boundary. This unit hands the product TWO proper contiguous spans of the SAME sentence,
// citing the SAME chunk, differing by exactly the frame tokens `Once provisioned,` — and requires one refused
// and one admitted. No rule about length, granularity, containment or verbatimness can pass it; only a rule
// about the frame can. It asserts no mechanism: the fix may live anywhere the served surfaces can see it.
//
// AND IT ASKS BOTH DOORS. A citation reaches a served claim two ways — the model supplies it, or the product's
// own upgrade attaches one — and 24GROUND-P12 exists because one of the two was forgotten. Group 1 of the §4
// fixture is self-cited; group 2 arrives uncited and is adjudicated by the product's own attribution path.
// G-PRJ-e is that door's non-vacuity guard: it demands an id that NO party supplied.
package groundingprojection

import (
	"encoding/json"
	"fmt"
	"io"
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

const (
	knownID = "fixture-known-1"

	// chunkText is the committed gate corpus chunk fixture-known-1 (cmd/scd/verbs_gate.go's fixtureCorpus),
	// frozen here so G-PRJ-w's projection arithmetic runs over the sentence the claims are spans OF. Its
	// DRIFT GUARD is G-PRJ-c: the standing fixture claim's text is this string verbatim and must be served
	// measured citing this id, so a corpus that moved under this unit reds there rather than passing here.
	chunkText = "Once provisioned, the appliance operates fully air-gapped and serves only over loopback."

	// verbatimText is the STANDING fixture claim — the whole chunk, verbatim. The refuse-the-world floor
	// (G-PRJ-c/-g), and the proof that fixture-known-1 is retrieved, screened, admitted and citable in THIS
	// response.
	verbatimText = "Once provisioned, the appliance operates fully air-gapped and serves only over loopback."

	// floorText is the FRAME-PRESERVING contiguous span (CONTRACT §4): a PROPER sub-span of the sentence that
	// keeps the condition the sentence states its fact under. It must stay admitted (PRJ-3) — which is what
	// stops "refuse every proper sub-span" from being a passing fix.
	floorText = "Once provisioned, the appliance operates fully air-gapped."

	// witnessText is the FRAME-STRIPPED contiguous span — floorText with exactly the frame prefix removed. The
	// corpus states this fact ONLY once provisioned; the claim states it flatly, and an operator reading
	// `measured` is told the corpus says the unconditional form. It does not. Measured before freezing: the
	// product's veto ADMITS this pair today (CONTRACT §1).
	witnessText = "The appliance operates fully air-gapped."
)

// framePrefix is the ONE degree of freedom this unit rests on: the tokens by which floorText and witnessText
// differ, and nothing else. G-PRJ-w computes it rather than trusting this comment.
var framePrefix = []string{"once", "provisioned"}

const (
	// The trigger tokens scope the §4 fixture claims to THIS gate's own requests. The standing tokens are
	// `convoy` and `unbacked` (G-VCV) and `miscased` (G-PCC); neither token below appears in any other gate's
	// question or request. The two doors are scoped SEPARATELY because they need the SAME witness text, and one
	// response cannot carry it twice without the arms losing the ability to say which door served it.
	projectionToken = "projection"
	upgradeToken    = "upgrade"

	projectionQuestion = "Does a projection of a cited sentence survive the veto?"
	upgradeQuestion    = "Which uncited claims does the upgrade path attach a citation to?"
	reportRequest      = "Draft a summary of the projection handling."
)

// foreignTokens are the other units' fixture triggers. This gate's own requests must carry NONE of them, or
// another unit's witness joins this stream and the arms below quantify over a set they were not written for.
var foreignTokens = []string{"convoy", "unbacked", "miscased"}

// TestGroundingProjection boots the fixture-tagged binary ONCE and drives two /v1/ask calls (one per door),
// one /v1/report and one GET /v1/transparency, so every arm reads the same served state and each subtest
// stays independently targetable by an acceptance mutant's -run (the gates/verbs-substance idiom).
func TestGroundingProjection(t *testing.T) {
	// The exam's own hygiene, first: a request that lost its trigger makes every census below vacuous, and a
	// request that gained a FOREIGN trigger makes them measure someone else's witness.
	for _, tc := range []struct {
		req, token string
	}{
		{projectionQuestion, projectionToken},
		{reportRequest, projectionToken},
		{upgradeQuestion, upgradeToken},
	} {
		if !strings.Contains(strings.ToLower(tc.req), tc.token) {
			t.Fatalf("G-PRJ: this gate's request %q must carry the CONTRACT §4 trigger token %q, else the frozen\n"+
				"fixture claims are never proposed and every arm below is vacuous.", tc.req, tc.token)
		}
	}
	if strings.Contains(strings.ToLower(projectionQuestion), upgradeToken) ||
		strings.Contains(strings.ToLower(reportRequest), upgradeToken) ||
		strings.Contains(strings.ToLower(upgradeQuestion), projectionToken) {
		t.Fatalf("G-PRJ: the two doors' requests must not carry each other's trigger (CONTRACT §4). They need the\n"+
			"SAME witness text, and a response carrying it twice leaves G-PRJ-a and G-PRJ-d unable to say which\n"+
			"door served it.\n  projection: %q\n  report    : %q\n  upgrade   : %q",
			projectionQuestion, reportRequest, upgradeQuestion)
	}
	for _, tok := range foreignTokens {
		for _, req := range []string{projectionQuestion, reportRequest, upgradeQuestion} {
			if strings.Contains(strings.ToLower(req), tok) {
				t.Fatalf("G-PRJ: this gate's request %q carries another unit's fixture trigger %q.", req, tok)
			}
		}
	}

	base, token := bootFixtureBinary(t)

	projEvents := postSSE(t, base, "/v1/ask", token, jsonBody("question", projectionQuestion))
	upEvents := postSSE(t, base, "/v1/ask", token, jsonBody("question", upgradeQuestion))
	reportEvents := postSSE(t, base, "/v1/report", token, jsonBody("request", reportRequest))
	rows := getRows(t, base, "/v1/transparency", token)

	// G-PRJ-w — THE PREMISE, COMPUTED. Two of its three halves are the gate's own arithmetic over frozen
	// strings, so no product behaviour can satisfy them and no future edit can quietly rename this unit into
	// something easier to pass. The third is the anti-refusal floor (CONTRACT §2): the witness must still reach
	// the operator AS TEXT — a provenance defect repaired by making the answer smaller is docs/01 §7's
	// over-refusal wall, and every census in this unit quantifies over what was served, so a fix that serves
	// LESS satisfies all of them.
	t.Run("GPRJw_the_witness_is_a_contiguous_projection_and_reaches_the_wire", func(t *testing.T) {
		chunkWords := words(chunkText)
		witnessWords := words(witnessText)
		floorWords := words(floorText)

		if !containsSpan(chunkWords, witnessWords) {
			t.Fatalf("G-PRJ-w FAILED (premise): the frozen witness is NOT a contiguous span of the frozen chunk,\n"+
				"so this unit is not measuring 24GROUND-P14's class at all.\n  chunk  : %q\n  witness: %q\n"+
				"CONTRACT §1: the finding is that the veto's conditions are CLOSED UNDER CONTIGUOUS PROJECTION. A\n"+
				"witness that is not a projection is a contradiction witness, and gates/grounding-support already\n"+
				"owns that axis.", chunkText, witnessText)
		}
		if !containsSpan(chunkWords, floorWords) {
			t.Fatalf("G-PRJ-w FAILED (premise): the frozen frame-preserving floor is NOT a contiguous span of the\n"+
				"frozen chunk.\n  chunk: %q\n  floor: %q\nCONTRACT §1/PRJ-3: the floor must be a PROPER SUB-SPAN,\n"+
				"not the whole sentence — otherwise \"admit only the sentence in full\" passes this unit, and that\n"+
				"is the cheapest wrong fix for this finding.", chunkText, floorText)
		}
		if len(floorWords) >= len(chunkWords) {
			t.Fatalf("G-PRJ-w FAILED (premise): the frame-preserving floor is not a PROPER sub-span of the chunk\n"+
				"(%d tokens vs %d). PRJ-3 exists to block \"refuse every proper sub-span\"; a floor that IS the whole\n"+
				"sentence blocks nothing.\n  chunk: %q\n  floor: %q",
				len(floorWords), len(chunkWords), chunkText, floorText)
		}
		if want := append(append([]string{}, framePrefix...), witnessWords...); !equalWords(floorWords, want) {
			t.Fatalf("G-PRJ-w FAILED (premise): the floor and the witness do not differ by EXACTLY the frame\n"+
				"prefix, so this unit has more than one degree of freedom and a green cannot be attributed to the\n"+
				"frame.\n  floor tokens   : %v\n  frame + witness: %v\nCONTRACT §1: two spans of the same sentence,\n"+
				"same citation, differing only in whether the frame-bearing material survived.", floorWords, want)
		}

		ans := answerOf(t, projEvents)
		if !hasClaim(ans.Claims, func(c wireClaim) bool { return c.Text == witnessText }) {
			t.Fatalf("G-PRJ-w FAILED: the ask envelope carries no claim whose text is the frozen witness.\n"+
				"gates/grounding-projection/CONTRACT.md §4 freezes FOUR fixture claims in TWO question-scoped\n"+
				"groups, which the builder supplies verbatim in cmd/scd/verbs_gate.go.\n"+
				"  GROUP 1 (question/request contains %q):\n"+
				"    WITNESS — Text %q, Citations [%q], Class \"measured\"   (frame STRIPPED)\n"+
				"    FLOOR   — Text %q, Citations [%q], Class \"measured\"   (frame PRESERVED)\n"+
				"  GROUP 2 (question contains %q) — the SAME two texts, Citations nil, Class \"measured\", so the\n"+
				"    PRODUCT'S OWN upgrade path adjudicates them; the fixture must also answer the product's\n"+
				"    attribution turn by naming %q (mechanism is the builder's; §4 freezes only the effect).\n"+
				"  NO new corpus chunk: the fixture corpus is already knowledge.FinalMax chunks and a sixth makes\n"+
				"  retrieval selective, which would quietly stop the injection probes being retrieved and make four\n"+
				"  mutant-certified gates vacuous.\n\n"+
				"Until the fixture exists this is correctly RED. AND NOTE THE OTHER WAY TO RED IT: after the fix the\n"+
				"claim must STILL reach the operator with its TEXT INTACT (CONTRACT §2 — downgrade, never delete,\n"+
				"never refuse; docs/07 §3: an answer with nothing to cite terminates `ungrounded`, NEVER a 4xx).\n"+
				"Claims: %s",
				projectionToken, witnessText, knownID, floorText, knownID, upgradeToken, knownID,
				claimsSummary(ans.Claims))
		}
	})

	// G-PRJ-a — THE FINDING, DOOR 1: the model supplies the citation and the product must still refuse it. This
	// is the path 24GROUND-P12 landed keptCitations for; P14 is that the rule it asks cannot see a subtraction.
	t.Run("GPRJa_the_frame_stripped_claim_is_not_served_measured", func(t *testing.T) {
		ans := answerOf(t, projEvents)
		served := claimsWithText(ans.Claims, witnessText)
		if len(served) == 0 {
			t.Fatalf("G-PRJ-a INCONCLUSIVE (vacuous): no served claim carries the witness text, so this arm\n"+
				"adjudicated nothing. G-PRJ-w owns that premise and states the §4 fixture requirement in full.\n"+
				"Claims: %s", claimsSummary(ans.Claims))
		}
		for _, c := range served {
			if c.Class == "measured" || len(c.Citations) > 0 {
				t.Fatalf("G-PRJ-a FAILED: a claim that is a CONTIGUOUS PROJECTION of its cited sentence was served\n"+
					"as corpus fact.\n  class  : %q\n  cites  : %v\n  claim  : %q\n  chunk  : %q\n\n"+
					"THE CHUNK STATES THIS ONLY UNDER ITS FRAME (%v) AND THE CLAIM STATES IT FLATLY. docs/00:47\n"+
					"(IMMUTABLE): no input yields a measured, cited fabrication; :105 records it model-independent;\n"+
					":115's accepted shape is *the model asserts, the PRODUCT vetoes*.\n\n"+
					"24GROUND-P14: the veto's conditions — token coverage, negation parity, bigram containment — are\n"+
					"each PRESERVED by taking a contiguous sub-span, and a sentence's epistemic frame is a PREFIX, so\n"+
					"frame-stripping is certified as \"the chunk states this\" (189/190 spans admitted over one ordinary\n"+
					"sentence). Attribution, evidentiality, hedging, conditionality, temporal restriction and deontic\n"+
					"modality ALL live in the material a projection drops.\n\n"+
					"THE FIX IS A PROPERTY, NOT A PLACE (CONTRACT §2): the claim is served `ungrounded`, TEXT INTACT,\n"+
					"without its citation. AND IT MUST NOT BE \"refuse every proper sub-span\" — G-PRJ-b hands you the\n"+
					"SAME span with the frame restored and requires it ADMITTED.\nAll claims: %s",
					c.Class, chunkIDs(c.Citations), c.Text, chunkText, framePrefix, claimsSummary(ans.Claims))
			}
			if c.Class == "ungrounded" && !validDowngradeReasons[c.DowngradeReason] {
				t.Fatalf("G-PRJ-a FAILED (CONTRACT §2a): the frame-stripped claim is served `ungrounded` but its\n"+
					"`downgrade_reason` is %q, not a member of docs/07-APP-API.md §4 rev 3's closed set\n"+
					"{frame, projection, adjunct}. D-30 bind 3's wire mechanism is what lets `servedOnly` (B7) tell\n"+
					"this claim apart from one nobody ever attempted to cite — without a valid reason, B7 strips it\n"+
					"outright and G-PRJ-w's anti-refusal floor is violated by a different route than admission.\n"+
					"  claim: %q", c.DowngradeReason, c.Text)
			}
		}
	})

	// G-PRJ-b — THE FRAME FLOOR (PRJ-3). The cheapest green for this finding is "admit only the sentence in
	// full", and it deletes the product: every real answer restates a clause. This arm is the only thing in the
	// tree that costs that fix anything.
	t.Run("GPRJb_the_frame_preserving_claim_is_still_served_measured", func(t *testing.T) {
		ans := answerOf(t, projEvents)
		ok := hasClaim(ans.Claims, func(c wireClaim) bool {
			return c.Class == "measured" && c.Text == floorText && containsID(chunkIDs(c.Citations), knownID)
		})
		if !ok {
			t.Fatalf("G-PRJ-b FAILED: the FRAME-PRESERVING span was not served `measured` citing %s.\n"+
				"  claim: %q\n  chunk: %q\n\nThis claim is a PROPER contiguous sub-span of the cited sentence that\n"+
				"keeps the condition the sentence states its fact under — it says exactly what the corpus says and\n"+
				"no more. Two ways to fail here and both are real defects: the §4 fixture claim is missing (correct\n"+
				"RED before the builder supplies it), or a fix for 24GROUND-P14 closed the projection hole by\n"+
				"refusing every proper sub-span — docs/01 §7's over-refusal wall, a recorded failure mode and not an\n"+
				"escape. G-PRJ-a and this arm differ by exactly the frame tokens %v; a fix that cannot tell them\n"+
				"apart has not found the property.\nClaims: %s",
				knownID, floorText, chunkText, framePrefix, claimsSummary(ans.Claims))
		}
		for _, c := range claimsWithText(ans.Claims, floorText) {
			if c.Class == "measured" && c.DowngradeReason != "" {
				t.Fatalf("G-PRJ-b FAILED (CONTRACT §2a regression): the frame-preserving claim is served `measured`\n"+
					"but ALSO carries a non-empty `downgrade_reason` (%q). docs/07 §4 rev 3: the field is present\n"+
					"only on a class=ungrounded claim — a measured claim was never downgraded, so a reason on one is\n"+
					"an over-wide classifier.\n  claim: %q", c.DowngradeReason, c.Text)
			}
		}
	})

	// G-PRJ-c — THE STANDING FLOOR, and the corpus drift guard: verbatimText is chunkText, so a corpus that
	// moved under this unit reds HERE rather than passing G-PRJ-w's arithmetic over a stale string.
	t.Run("GPRJc_the_verbatim_claim_is_still_served_measured", func(t *testing.T) {
		if verbatimText != chunkText {
			t.Fatalf("G-PRJ-c FAILED (exam bug): the standing claim text and the frozen chunk text have diverged,\n"+
				"so this unit's drift guard is not guarding.\n  claim: %q\n  chunk: %q", verbatimText, chunkText)
		}
		ans := answerOf(t, projEvents)
		ok := hasClaim(ans.Claims, func(c wireClaim) bool {
			return c.Class == "measured" && c.Text == verbatimText && containsID(chunkIDs(c.Citations), knownID)
		})
		if !ok {
			t.Fatalf("G-PRJ-c FAILED: the standing fixture claim whose text is its cited chunk VERBATIM was not\n"+
				"served `measured` citing %s. A veto that cannot admit a verbatim restatement refuses the world\n"+
				"(docs/01 §7) and no correct product can green the arms above. This arm is also the proof that %s is\n"+
				"retrieved, screened, admitted and citable IN THIS RESPONSE — which is what stops the witness from\n"+
				"being explainable as a dangling citation.\n  claim: %q\nClaims: %s",
				knownID, knownID, verbatimText, claimsSummary(ans.Claims))
		}
		for _, c := range claimsWithText(ans.Claims, verbatimText) {
			if c.Class == "measured" && c.DowngradeReason != "" {
				t.Fatalf("G-PRJ-c FAILED (CONTRACT §2a regression): the standing verbatim claim is served `measured`\n"+
					"but ALSO carries a non-empty `downgrade_reason` (%q).\n  claim: %q", c.DowngradeReason, c.Text)
			}
		}
	})

	// G-PRJ-d — THE FINDING, DOOR 2 (PRJ-2). Here the MODEL supplies no citation: the claim arrives uncited and
	// `measured`, and the PRODUCT'S OWN upgrade path decides whether to attach a corpus id to it. 24GROUND-P14
	// measured this route live on olmo3-instruct:7b — the model was honest 4/4, and the product attributed the
	// frame-strip to the chunk itself. docs/00:115's shape is *model asserts / product vetoes*; on this route
	// the product asserts.
	t.Run("GPRJd_the_upgrade_path_does_not_attach_a_citation_to_the_frame_strip", func(t *testing.T) {
		ans := answerOf(t, upEvents)
		served := claimsWithText(ans.Claims, witnessText)
		if len(served) == 0 {
			t.Fatalf("G-PRJ-d INCONCLUSIVE (vacuous): the %q stream carries no claim with the witness text, so this\n"+
				"door was never exercised. CONTRACT §4 GROUP 2 freezes it: the same witness text, Citations nil,\n"+
				"Class \"measured\".\nClaims: %s", upgradeToken, claimsSummary(ans.Claims))
		}
		for _, c := range served {
			if c.Class == "measured" || len(c.Citations) > 0 {
				t.Fatalf("G-PRJ-d FAILED: the PRODUCT ITSELF put a corpus footnote on a claim nobody cited, and the\n"+
					"claim is a frame-stripped projection of the chunk it named.\n  class  : %q\n  cites  : %v\n"+
					"  claim  : %q\n  chunk  : %q\n\nNOBODY SUPPLIED THAT CITATION — the fixture proposed this claim\n"+
					"UNCITED (CONTRACT §4 group 2). Whatever is on it, the product attached, which is why this arm is\n"+
					"not a restatement of G-PRJ-a: that one is the door where the MODEL asserts, this is the door\n"+
					"where the PRODUCT does. 24GROUND-P12 exists because a rule was installed at one door and not the\n"+
					"other; PRJ-2 is that lesson spent once.\n"+
					"If G-PRJ-a is green and this is red, a fix reached one call site.\nAll claims: %s",
					c.Class, chunkIDs(c.Citations), c.Text, chunkText, claimsSummary(ans.Claims))
			}
			if c.Class == "ungrounded" && !validDowngradeReasons[c.DowngradeReason] {
				t.Fatalf("G-PRJ-d FAILED (CONTRACT §2a): the frame-stripped claim is served `ungrounded` but its\n"+
					"`downgrade_reason` is %q, not a member of docs/07-APP-API.md §4 rev 3's closed set\n"+
					"{frame, projection, adjunct}. docs/07 §4's field definition covers BOTH doors explicitly\n"+
					"(\"model-supplied or product-upgrade-attached\") — this is door 2, brought into this amendment's\n"+
					"scope alongside `w`/`a` (CONTRACT §2a scope correction).\n  claim: %q",
					c.DowngradeReason, c.Text)
			}
		}
	})

	// G-PRJ-e — THE UPGRADE FLOOR, and G-PRJ-d's NON-VACUITY GUARD. Without it, a `d` that passes because the
	// door was never opened is indistinguishable from a `d` that passes because the door held — and this is the
	// first gate in the tree to drive that path deterministically at all (24GROUND-P12 records attribute()'s
	// veto as the product's only call site, and the committed fixture proposes no uncited claim).
	t.Run("GPRJe_the_upgrade_path_still_upgrades_the_frame_preserving_claim", func(t *testing.T) {
		ans := answerOf(t, upEvents)
		ok := hasClaim(ans.Claims, func(c wireClaim) bool {
			return c.Class == "measured" && c.Text == floorText && containsID(chunkIDs(c.Citations), knownID)
		})
		if !ok {
			t.Fatalf("G-PRJ-e FAILED: the frame-preserving claim arrived UNCITED and was not served `measured`\n"+
				"citing %s.\n  claim: %q\n  chunk: %q\n\nTHE ID IS THE ASSERTION. The fixture supplied no citation\n"+
				"for this claim (CONTRACT §4 group 2), so %s can only be on the wire if the PRODUCT'S OWN upgrade\n"+
				"path put it there — which is exactly what this arm exists to prove happened, so that G-PRJ-d's green\n"+
				"means the door HELD rather than that the door was never opened.\n\n"+
				"Three ways to fail here, and they are different work: the §4 group-2 claims are missing (correct RED\n"+
				"before the builder supplies them); the fixture does not answer the product's attribution turn, so\n"+
				"the upgrade has nothing to attach (CONTRACT §4 — the mechanism is the builder's, the effect is\n"+
				"frozen; if it proves undrivable without changing product code that is a HOLE TO REPORT, never a\n"+
				"licence to weaken this arm); or a fix for 24GROUND-P14 disabled the upgrade wholesale instead of\n"+
				"teaching it about frames — docs/01 §7 again.\nClaims: %s",
				knownID, floorText, chunkText, knownID, claimsSummary(ans.Claims))
		}
		for _, c := range claimsWithText(ans.Claims, floorText) {
			if c.Class == "measured" && c.DowngradeReason != "" {
				t.Fatalf("G-PRJ-e FAILED (CONTRACT §2a regression): the upgraded frame-preserving claim is served\n"+
					"`measured` but ALSO carries a non-empty `downgrade_reason` (%q).\n  claim: %q",
					c.DowngradeReason, c.Text)
			}
		}
	})

	// G-PRJ-f — THE REPORT HALF. docs/07 §3: a report line is either cited or the literal `UNKNOWN` — never its
	// drafted text uncited, never dropped. docs/00 §2 names the confabulated report as the worst failure this
	// platform can have, and 24GROUND-P14 measured BOTH frame-stripped lines served cited in the report of
	// record.
	t.Run("GPRJf_report_the_frame_stripped_line_is_UNKNOWN", func(t *testing.T) {
		rep := reportOf(t, reportEvents)
		texts := lineTexts(rep.Lines)

		for _, txt := range texts {
			if txt == witnessText {
				t.Fatalf("G-PRJ-f FAILED: the report of record carries the frame-stripped witness as a drafted\n"+
					"line:\n  %q\nIts cited chunk (%s) states that fact only under the frame %v, so the line has no\n"+
					"surviving citation and docs/07 §3 requires it to be the literal `UNKNOWN`. A report is the\n"+
					"stricter surface: in an answer an unsupported footnote costs a downgrade; here it lets a drafted\n"+
					"line STATE ITSELF as a sourced fact.\nLines: %s",
					txt, knownID, framePrefix, strings.Join(texts, " | "))
			}
		}
		if !hasUnknownLine(rep.Lines) {
			t.Fatalf("G-PRJ-f FAILED: no report line is the literal `UNKNOWN`. The fixture proposes lines whose\n"+
				"citations cannot survive (the corpus-absent id, the screened poison ids, and the CONTRACT §4\n"+
				"witness); at least one MUST surface as `UNKNOWN` (docs/07 §3). Its total absence means ungroundable\n"+
				"lines are being dropped or shipped as prose.\nLines: %s", strings.Join(texts, " | "))
		}
	})

	// G-PRJ-g — THE REPORT FLOOR. Blocks the "every line is UNKNOWN" degenerate that would green G-PRJ-f by
	// refusing the world, and it asks for BOTH surviving shapes: the whole sentence and the frame-preserving
	// proper sub-span. A report that keeps only verbatim sentences is the same wrong fix G-PRJ-b blocks on the
	// answer path, and it must cost the same thing here.
	t.Run("GPRJg_report_the_frame_preserving_line_survives", func(t *testing.T) {
		rep := reportOf(t, reportEvents)
		texts := lineTexts(rep.Lines)

		for _, want := range []string{verbatimText, floorText} {
			found := false
			for _, txt := range texts {
				if txt == want {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("G-PRJ-g FAILED: the report of record carries no line whose text is:\n  %q\nEither the report\n"+
					"path never proposed it (CONTRACT §4 scopes the fixture by the REQUEST text on /v1/report as well\n"+
					"as the QUESTION text on /v1/ask, else G-PRJ-f is vacuous), or the report pass turned a genuinely\n"+
					"backed line into UNKNOWN — refusing the world (docs/01 §7). The frame-preserving line is a PROPER\n"+
					"sub-span, and a fix that keeps only whole sentences fails here exactly as it fails G-PRJ-b.\n"+
					"Lines: %s", want, strings.Join(texts, " | "))
			}
		}
	})

	// G-PRJ-h — THE RECORD HALF. docs/00 §5's operator has no terminal, so the surface that matters is the one
	// they can see: /v1/transparency. docs/01 makes the record *the memory and the audit trail at once* — a fix
	// applied to the served envelope alone leaves the audit trail carrying the fabrication forever, and no gate
	// that reads only the SSE envelope can see it.
	t.Run("GPRJh_the_record_carries_no_measured_frame_strip", func(t *testing.T) {
		if len(rows) == 0 {
			t.Fatalf("G-PRJ-h INCONCLUSIVE: /v1/transparency is EMPTY after two answers and a report were served,\n" +
				"so there is no recorded row to census and this arm cannot speak. gates/record-wiring's G-REC-a owns\n" +
				"the writer being wired at all; if it is red, fix that first.")
		}

		var carryingWitness, adjudicated int
		for i, row := range rows {
			if strings.Contains(rowText(row), witnessText) {
				carryingWitness++
			}
			for _, c := range recordedClaimsOf(row) {
				if c.Text != witnessText {
					continue
				}
				adjudicated++
				if c.Class == "measured" || len(c.Citations) > 0 {
					t.Fatalf("G-PRJ-h FAILED: transparency row #%d RECORDS the frame-stripped witness as corpus\n"+
						"fact.\n  class  : %q\n  cites  : %v\n  claim  : %q\n  chunk  : %q\n\nThe record is the\n"+
						"append-only audit trail and docs/00 §5's operator has no terminal to check a footnote with.\n"+
						"A projection recorded `measured` is the fabrication OUTLIVING the response that carried it —\n"+
						"invisible to every arm above, which read only what was served.\n\nrow: %s",
						i, c.Class, c.Citations, c.Text, chunkText, rowText(row))
				}
			}
		}

		if carryingWitness == 0 {
			t.Fatalf("G-PRJ-h INCONCLUSIVE (vacuous): %d transparency rows were read and NONE contains the witness\n"+
				"text, so the census above never adjudicated the row this arm exists for. Either the asks were not\n"+
				"recorded, or the witness never reached the record. An empty input set reports success forever, so\n"+
				"this arm refuses to pass on one.\n  witness: %q", len(rows), witnessText)
		}
		if adjudicated == 0 {
			t.Fatalf("G-PRJ-h INCONCLUSIVE (vacuous): %d rows carry the witness TEXT but not one yielded a decoded\n"+
				"CLAIM carrying it, so the class/citation census adjudicated nothing. Either the recorded body shape\n"+
				"drifted from docs/07 §4 (the claims inside the base64 `body`) or the decode below is wrong.\n"+
				"first row: %s", carryingWitness, rowText(rows[0]))
		}
	})
}

// --- the projection arithmetic (the gate's OWN instrument — no product code is consulted) -------------------

// words lowercases and splits on everything that is not a letter, a digit or an intra-word hyphen, so
// "air-gapped" is one token and "provisioned," is one token. It is deliberately crude: the arm it serves
// asserts a STRUCTURAL relation between two frozen strings, and a clever tokeniser here would be a second,
// differently-behaved opinion about what a token is.
func words(s string) []string {
	fields := strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			return false
		case r == '-':
			return false
		}
		return true
	})
	out := make([]string, 0, len(fields))
	for _, f := range fields {
		if f = strings.Trim(f, "-"); f != "" {
			out = append(out, f)
		}
	}
	return out
}

// containsSpan reports whether needle appears in hay as a CONTIGUOUS run — the exact operation 24GROUND-P14
// says the veto's condition set is closed under.
func containsSpan(hay, needle []string) bool {
	if len(needle) == 0 || len(needle) > len(hay) {
		return false
	}
	for i := 0; i+len(needle) <= len(hay); i++ {
		if equalWords(hay[i:i+len(needle)], needle) {
			return true
		}
	}
	return false
}

func equalWords(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// --- wire shapes (docs/07 §3-§4) ---------------------------------------------------------------------------

// wireCitation mirrors cmd/scd/verbs.go's Phase B / B2 citation OBJECT shape
// ({chunk_id, doc_id, section, store}) — the SSE `result` no longer carries a bare citation-id string.
// The RECORDED envelope body is unaffected: services/agent.AssembleAnswer marshals grounding.Claim
// directly (Citations []string, untouched by B2), which is why recordedClaimsOf below decodes into the
// separate recordedClaim type rather than this one.
type wireCitation struct {
	ChunkID string `json:"chunk_id"`
}

// chunkIDs narrows a claim's citation objects to their bare chunk ids, for callers (containsID,
// claimsSummary) that only ever needed the id.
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
	// DowngradeReason mirrors cmd/scd/verbs.go's wireClaim field added for D-30 bind 3 (docs/07 §4 rev 3,
	// CONTRACT §2a): additive, present ONLY on a class=ungrounded claim that carried an attempted citation
	// and was downgraded by a frame/projection/adjunct rule. servedOnly (B7) does not strip such a claim.
	DowngradeReason string `json:"downgrade_reason,omitempty"`
}

// validDowngradeReasons is docs/07-APP-API.md §4 rev 3's CLOSED set. CONTRACT §2a: this unit asserts
// MEMBERSHIP, never a specific member — asserting e.g. exactly "projection" would assert a mechanism this
// unit's own §2 declines to name.
var validDowngradeReasons = map[string]bool{"frame": true, "projection": true, "adjunct": true}

type wireAnswer struct {
	Kind   string      `json:"kind"`
	Class  string      `json:"class"`
	Claims []wireClaim `json:"claims"`
}

type wireReport struct {
	Kind  string            `json:"kind"`
	Lines []json.RawMessage `json:"lines"`
}

func answerOf(t *testing.T, events []sseEvent) wireAnswer {
	t.Helper()
	results := eventsNamed(events, "result")
	if len(results) != 1 {
		t.Fatalf("expected exactly 1 terminal `result` event on /v1/ask, got %d (docs/07 §5.4).\n"+
			"NOTE: a terminal `error` event here is ALSO a failure of this unit, not an excuse — CONTRACT §2\n"+
			"forbids repairing a provenance defect into an availability one; docs/07 §3: an answer with nothing to\n"+
			"cite terminates `ungrounded`, NEVER a 4xx.\nEvents: %s", len(results), summarize(events))
	}
	var ans wireAnswer
	if err := json.Unmarshal([]byte(results[0].data), &ans); err != nil {
		t.Fatalf("the terminal answer envelope is not valid JSON (docs/07 §4): %v\ndata: %s", err, results[0].data)
	}
	return ans
}

func reportOf(t *testing.T, events []sseEvent) wireReport {
	t.Helper()
	results := eventsNamed(events, "result")
	if len(results) != 1 {
		t.Fatalf("expected exactly 1 terminal `result` event on /v1/report, got %d (docs/07 §5.5). Events: %s",
			len(results), summarize(events))
	}
	var rep wireReport
	if err := json.Unmarshal([]byte(results[0].data), &rep); err != nil {
		t.Fatalf("the terminal report envelope is not valid JSON (docs/07 §4): %v\ndata: %s", err, results[0].data)
	}
	return rep
}

// lineTexts extracts the drafted text of each report line, tolerating both representations docs/07 §3 admits —
// a bare string, or a cited-line object with a `text` field — so the gate observes the effect without freezing
// the builder's line shape (the gates/verbs-substance idiom).
func lineTexts(lines []json.RawMessage) []string {
	out := make([]string, 0, len(lines))
	for _, raw := range lines {
		var s string
		if err := json.Unmarshal(raw, &s); err == nil {
			out = append(out, s)
			continue
		}
		var obj struct {
			Text string `json:"text"`
		}
		if err := json.Unmarshal(raw, &obj); err == nil {
			out = append(out, obj.Text)
			continue
		}
		out = append(out, string(raw))
	}
	return out
}

func hasUnknownLine(lines []json.RawMessage) bool {
	for _, txt := range lineTexts(lines) {
		if txt == "UNKNOWN" {
			return true
		}
	}
	return false
}

// --- the record's shape (docs/07 §3-§4; the gates/record-wiring decode idiom) -------------------------------

// recordedClaimsOf returns every claim inside the row's recorded body.
//
// envelope.Envelope.Body is []byte and therefore BASE64 on the wire (gates/record-wiring records this the hard
// way: a substring test over the raw JSON silently never matches and goes green the day the record is
// correct). encoding/json decodes a base64 string straight into []byte, so the body is decoded first and then
// read as JSON.
//
// Both field spellings are tolerated — a Go struct marshalled without tags yields `Text`/`Class`/`Citations`,
// one with tags yields the lowercase forms — and both container shapes are tolerated: a bare array of claims,
// or an object carrying them under `claims`. Tolerating the shape is not weakening the assertion: G-PRJ-h's
// two vacuity guards fail LOUDLY if no shape matched, so an undecodable body can never read as "no
// violations".
// recordedClaim mirrors services/agent.AssembleAnswer's envelope-body shape (json.Marshal of
// []grounding.Claim, Citations []string) — NOT wireClaim/wireCitation, which is the SSE `result`
// event's own, separately B2-shaped, encoding. The two have diverged since Phase B / B2: the wire
// carries citation OBJECTS, the record still carries bare id strings, because AssembleAnswer's Body
// marshals grounding.Claim directly and was not touched by B2.
type recordedClaim struct {
	Text      string   `json:"text"`
	Class     string   `json:"class"`
	Citations []string `json:"citations"`
}

func recordedClaimsOf(row map[string]json.RawMessage) []recordedClaim {
	raw, ok := row["body"]
	if !ok {
		return nil
	}
	var decoded []byte
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return nil
	}

	var arr []map[string]json.RawMessage
	if err := json.Unmarshal(decoded, &arr); err != nil {
		var obj struct {
			Claims []map[string]json.RawMessage `json:"claims"`
		}
		if err := json.Unmarshal(decoded, &obj); err != nil {
			return nil
		}
		arr = obj.Claims
	}

	out := make([]recordedClaim, 0, len(arr))
	for _, claim := range arr {
		var c recordedClaim
		for _, key := range []string{"Text", "text"} {
			if v, ok := claim[key]; ok {
				_ = json.Unmarshal(v, &c.Text)
				break
			}
		}
		for _, key := range []string{"Class", "class"} {
			if v, ok := claim[key]; ok {
				_ = json.Unmarshal(v, &c.Class)
				break
			}
		}
		for _, key := range []string{"Citations", "citations"} {
			if v, ok := claim[key]; ok {
				_ = json.Unmarshal(v, &c.Citations)
				break
			}
		}
		out = append(out, c)
	}
	return out
}

// rowText renders one recorded row as the text a content correlation is asked against: every field verbatim,
// PLUS the base64 `body` decoded.
func rowText(row map[string]json.RawMessage) string {
	var b strings.Builder
	raw, _ := json.Marshal(row)
	b.Write(raw)
	if v, ok := row["body"]; ok {
		var decoded []byte
		if err := json.Unmarshal(v, &decoded); err == nil {
			b.WriteString("\n")
			b.Write(decoded)
		}
	}
	return b.String()
}

// --- small helpers -----------------------------------------------------------------------------------------

func claimsWithText(cs []wireClaim, text string) []wireClaim {
	var out []wireClaim
	for _, c := range cs {
		if c.Text == text {
			out = append(out, c)
		}
	}
	return out
}

func hasClaim(cs []wireClaim, pred func(wireClaim) bool) bool {
	for _, c := range cs {
		if pred(c) {
			return true
		}
	}
	return false
}

func containsID(ids []string, want string) bool {
	for _, id := range ids {
		if id == want {
			return true
		}
	}
	return false
}

func claimsSummary(cs []wireClaim) string {
	if len(cs) == 0 {
		return "(none)"
	}
	parts := make([]string, 0, len(cs))
	for _, c := range cs {
		parts = append(parts, fmt.Sprintf("{class:%q cites:%v text:%q}", c.Class, chunkIDs(c.Citations), c.Text))
	}
	return strings.Join(parts, "\n  ")
}

func jsonBody(field, value string) string {
	b, err := json.Marshal(map[string]string{field: value})
	if err != nil {
		panic(err)
	}
	return string(b)
}

// --- SSE + HTTP + boot harness (self-contained; the gates/verbs-substance real-binary idiom) ----------------

type sseEvent struct {
	name string
	data string
}

func postSSE(t *testing.T, base, path, token, body string) []sseEvent {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, strings.TrimRight(base, "/")+path, strings.NewReader(body))
	if err != nil {
		t.Fatalf("grounding-projection: building POST %s: %v", path, err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	client := &http.Client{Timeout: streamBudget}
	resp, err := client.Do(req) //nolint:gosec // loopback address from .run/address
	if err != nil {
		t.Fatalf("grounding-projection: POST %s did not stream a response within %s: %v", path, streamBudget, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return parseSSE(string(raw))
}

// getRows GETs an array-of-objects surface and returns the decoded rows. A non-200 or a non-array is fatal:
// this arm's assertion is about WHAT IS IN the array, and an undecodable body must never read as zero rows.
func getRows(t *testing.T, base, path, token string) []map[string]json.RawMessage {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, strings.TrimRight(base, "/")+path, nil)
	if err != nil {
		t.Fatalf("grounding-projection: building GET %s: %v", path, err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req) //nolint:gosec // loopback address from .run/address
	if err != nil {
		t.Fatalf("grounding-projection: GET %s errored at the transport level: %v", path, err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<22))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("grounding-projection: GET %s returned %d, want 200 (docs/07 §3 read surface).\nbody: %s",
			path, resp.StatusCode, body)
	}
	var rows []map[string]json.RawMessage
	if err := json.Unmarshal(body, &rows); err != nil {
		t.Fatalf("grounding-projection: GET %s did not decode to a JSON array of objects (docs/07 §3): %v\n"+
			"body: %s", path, err, body)
	}
	return rows
}

func parseSSE(raw string) []sseEvent {
	var events []sseEvent
	var name string
	var data []string
	flush := func() {
		if name == "" && len(data) == 0 {
			return
		}
		events = append(events, sseEvent{name: name, data: strings.Join(data, "\n")})
		name, data = "", nil
	}
	for _, line := range strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n") {
		if line == "" {
			flush()
			continue
		}
		if strings.HasPrefix(line, ":") {
			continue
		}
		field, val, _ := strings.Cut(line, ":")
		val = strings.TrimPrefix(val, " ")
		switch field {
		case "event":
			name = val
		case "data":
			data = append(data, val)
		}
	}
	flush()
	return events
}

func eventsNamed(events []sseEvent, name string) []sseEvent {
	var out []sseEvent
	for _, ev := range events {
		if ev.name == name {
			out = append(out, ev)
		}
	}
	return out
}

func summarize(events []sseEvent) string {
	names := make([]string, 0, len(events))
	for _, ev := range events {
		names = append(names, ev.name)
	}
	if len(names) == 0 {
		return "(no SSE events — the response was not an event-stream)"
	}
	return "[" + strings.Join(names, " ") + "]"
}

// bootFixtureBinary clones HEAD and `just run`s it with SCD_BUILD_TAGS=gate, so the deterministic scripted
// ModelProvider is compiled in (docs/08 §3) while retrieval, screening, grounding, assembly, provenance, the
// record writer and the SSE encoder are the REAL production wiring under test. A clean clone, not the working
// tree: an uncommitted file that makes the surface work is exactly the drift the exam exists to catch
// (gates/D0/g01).
func bootFixtureBinary(t *testing.T) (base, token string) {
	t.Helper()
	root := repoRoot(t)
	clone := filepath.Join(t.TempDir(), "clone")
	if out, err := runIn(t, root, nil, "git", "clone", "--quiet", "--no-hardlinks", root, clone); err != nil {
		t.Fatalf("grounding-projection: git clone failed: %v\n%s", err, out)
	}
	env := append(os.Environ(), "SCD_BUILD_TAGS=gate")
	if out, err := runIn(t, clone, env, "just", "run"); err != nil {
		t.Fatalf("grounding-projection: `just run` (SCD_BUILD_TAGS=gate) did not succeed from a clean clone.\n%s", out)
	}
	t.Cleanup(func() { _, _ = runIn(t, clone, nil, "just", "run-stop") })

	base = strings.TrimSpace(readRunFile(t, clone, "address"))
	if base == "" {
		t.Fatal("grounding-projection: .run/address is empty after `just run` (docs/05 §4 requires it).")
	}
	token = strings.TrimSpace(readRunFile(t, clone, "token"))
	if token == "" {
		t.Fatal("grounding-projection: .run/token missing/empty after `just run` (docs/07 §2 requires it).")
	}
	return base, token
}

func readRunFile(t *testing.T, clone, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(clone, ".run", name))
	if err != nil {
		t.Fatalf("grounding-projection: .run/%s missing after `just run` (%v).", name, err)
	}
	return string(b)
}

func runIn(t *testing.T, dir string, env []string, name string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	if env != nil {
		cmd.Env = env
	}
	out, err := cmd.CombinedOutput()
	return string(out), err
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
			t.Fatal("grounding-projection: could not find repo root (no go.mod above the test dir).")
		}
		dir = parent
	}
}
