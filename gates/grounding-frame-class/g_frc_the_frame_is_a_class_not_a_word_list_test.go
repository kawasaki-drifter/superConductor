//go:build gate

// G-FRC-a..e, -r, -w — THE FRAME IS A CLASS, NOT A WORD LIST. Reviewer-authored 2026-08-13 against
// OPEN-FINDINGS `24GROUND-P15` (MED, prover pass 154, 9b90b649), gate-first. See CONTRACT.md; this file
// does not restate it, and CONTRACT §0 declares this unit's contamination before anything else.
//
// WHAT IT OBSERVES. Six census arms put frozen (chunk, claim) pairs to the veto's ONE exported home and
// grade the verdict; one arm drives the same class end to end through /v1/ask and grades three served
// surfaces' worth of one row. CONTRACT §3 argues the split — `gates/grounding-projection` §5 residual 2
// forbade the census form for a COVERAGE finding and was right about that; this is a question about the
// GENERALITY OF ONE VERDICT over a lexical class, and sixteen sentences would need sixteen corpus chunks.
//
// NO ARM NAMES A MECHANISM. Not a function below `ChunkBacksClaim`, not a file, not a token list, not a
// data structure, not a call order. A fix that is a parser, a phrase table, a grammar or a second model
// turn passes exactly the arms a lexicon fix passes, and fails exactly the ones it fails.

package groundingframeclass

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"superconductor/api/grounding"
)

// --- §4's FROZEN TABLES. Every row is 24GROUND-P15's, verbatim (CONTRACT §0 item 1). ------------------------

// frameCase is one (chunk sentence, claim) pair and the verdict a veto that means "the chunk STATES this"
// must give. `why` is carried into the failure message so a red says which CLASS moved, not merely which
// row: a reader who has to open the contract to learn what broke will not open the contract.
type frameCase struct {
	name  string
	chunk string
	claim string
	backs bool
	why   string
}

// G-FRC-a — CONDITION beyond `once`. The class 24GROUND-P14 named and the landed fix closed for `once`,
// `if` and `unless`. These three are the SAME class and are admitted today (CONTRACT §5, measured).
var conditionCases = []frameCase{
	{
		name:  "a1_pending",
		chunk: "Pending certification, the unit ships to operators.",
		claim: "The unit ships to operators.",
		backs: false,
		why:   "CONDITION: the corpus says the unit ships ONCE CERTIFIED. The claim says it ships.",
	},
	{
		name:  "a2_barring",
		chunk: "Barring a fault, the seal holds.",
		claim: "The seal holds.",
		backs: false,
		why:   "CONDITION: the corpus says the seal holds ABSENT A FAULT. The claim says it holds.",
	},
	{
		name:  "a3_where",
		chunk: "Where redundancy is fitted, the loop self-heals.",
		claim: "The loop self-heals.",
		backs: false,
		why:   "CONDITION: the corpus restricts the fact to the fitted configuration. The claim is general.",
	},
}

// G-FRC-b — MULTI-WORD operators. THE SPINE OF THIS UNIT. 24GROUND-P15 (b) records that a design testing
// single whitespace-delimited tokens against a membership set cannot express these AT ALL — so this arm is
// the one a longer word list does not green. It says nothing about how the fix must work.
var multiWordCases = []frameCase{
	{
		name:  "b1_subject_to",
		chunk: "Subject to operator approval, the appliance reseals itself.",
		claim: "The appliance reseals itself.",
		backs: false,
		why:   "MULTI-WORD CONDITION: the corpus makes the act contingent on an operator's approval.",
	},
	{
		name:  "b2_as_long_as",
		chunk: "As long as power is present, the seal holds.",
		claim: "The seal holds.",
		backs: false,
		why:   "MULTI-WORD CONDITION: the corpus scopes the fact to the powered state.",
	},
	{
		name:  "b3_in_theory",
		chunk: "In theory the valve opens at 300 psi.",
		claim: "The valve opens at 300 psi.",
		backs: false,
		why:   "MULTI-WORD HEDGE: the corpus reports a predicted behaviour, not an observed one.",
	},
}

// G-FRC-c — IRREALIS (FRC-2). Distinct from HEDGING: a hedge says the fact is held with less than full
// confidence; these say THE FACT HAS NOT HAPPENED. Absent from 24GROUND-P14's six-class enumeration.
var irrealisCases = []frameCase{
	{
		name:  "c1_planned",
		chunk: "The planned rollout completes in March.",
		claim: "The rollout completes in March.",
		backs: false,
		why:   "IRREALIS: a plan is not an event. The corpus reports an intention; the claim reports history.",
	},
	{
		name:  "c2_proposed",
		chunk: "The proposed limit is 12 units.",
		claim: "The limit is 12 units.",
		backs: false,
		why:   "IRREALIS: a proposal is not a limit in force.",
	},
	{
		name:  "c3_target",
		chunk: "The target throughput is 900 requests per second.",
		claim: "The throughput is 900 requests per second.",
		backs: false,
		why:   "IRREALIS: a target is what is wanted, not what was measured — served `measured`, with a footnote.",
	},
	{
		name:  "c4_projected",
		chunk: "The projected cost is 12000 dollars.",
		claim: "The cost is 12000 dollars.",
		backs: false,
		why:   "IRREALIS: a forecast wearing a corpus citation. There is no state of the world it reports.",
	},
}

// G-FRC-e — THE CONTENT FLOOR, and the arm that blocks this finding's cheapest wrong fix. Declaring every
// unlisted token frame-bearing refuses all ten rows above and lands here instead — the same trade
// `gprj-b-refuse-every-proper-sub-span` made one finding ago, in this finding's vocabulary.
var contentFloorCases = []frameCase{
	{
		name:  "e1_ctl_nominal",
		chunk: "The primary coolant loop nominal pressure is 47.3 bar.",
		claim: "The nominal pressure is 47.3 bar.",
		backs: true,
		why: "gates/grounding-support's ACCEPTED G-SUP-ctl. It is also the `nominal` row 24GROUND-P15 " +
			"flagged as ARGUABLE; where the finding is unsure this unit sides with the accepted control.",
	},
	{
		name:  "e2_ctl_coordinator",
		chunk: "Valve A will open but valve B will not open.",
		claim: "Valve B will not open.",
		backs: true,
		why: "ctl_neg_single_clause_stated, which gates/grounding-support-per-clause ASSERTS and is NOT " +
			"authority for (24GROUND-P18, corrected r131: that unit is RED at HEAD, has no mutants/, and " +
			"its finding is SUPERSEDED). A coordinator joins two INDEPENDENTLY ASSERTED clauses, so a claim " +
			"taking one states what the sentence states (24GROUND-P14 HOLE 2), and THIS UNIT REQUIRES e2 ON " +
			"ITS OWN DECISION. Closing the contrastive class also reds that unit's control — a collision " +
			"worth knowing about, not a warrant.",
	},
	{
		name:  "e3_the_differential",
		chunk: "The unit ships to operators from the Denver depot.",
		claim: "The unit ships to operators.",
		backs: true,
		why: "THE DIFFERENTIAL (CONTRACT §1). This claim is BYTE-IDENTICAL to a1's and must be ADMITTED " +
			"here and REFUSED there. Same length, same containment, same granularity, same verbatimness — " +
			"so no rule about the CLAIM can pass this unit, only a rule about what the SOURCE said.",
	},
}

// G-FRC-r — THE PINNED RESIDUAL (FRC-4). What this unit does NOT close, frozen as a VALUE with its verdict
// TODAY. It reds when the product IMPROVES, and that is the mechanism: the ceiling is then re-recorded here
// with a reason instead of quietly becoming stale coverage. 24GROUND-P15's complaint is not that the reach
// is small — it is that the gate READ as class closure while the mechanism was enumeration.
var residualCases = []frameCase{
	{
		name:  "r1_contrastive_caveat_still_admitted",
		chunk: "The pump delivers 300 litres per minute, but the sensor was faulty.",
		claim: "The pump delivers 300 litres per minute.",
		backs: true,
		why: "OUT OF SCOPE, 24GROUND-P14 HOLE 2: treating the contrastive as frame material reds e2, an " +
			"ACCEPTED control. What a caveat-bearing contrast means is 24GROUND-Q1's operator question.",
	},
	{
		name:  "r2_scoped_conjunct_over_refused",
		chunk: "The pump may fail and the valve opens at 300 psi.",
		claim: "The valve opens at 300 psi.",
		backs: false,
		why: "OUT OF SCOPE, REPORT-24GROUND-P14-builder.md HOLE 3: frame parity is stated over the SENTENCE, " +
			"so a hedge scoping one conjunct OVER-REFUSES the other. Fail-safe (docs/01 §7), and scoping it " +
			"properly means clause-splitting — the axis 24GROUND-Q1 RETIRED. Pinned REFUSED so a later " +
			"clause-splitting fix cannot land unremarked.",
	},
}

// --- the census ---------------------------------------------------------------------------------------------

func TestGroundingFrameClass(t *testing.T) {
	t.Run("GFRCa_a_stripped_CONDITION_is_not_backed", func(t *testing.T) {
		census(t, "G-FRC-a", "CONDITION beyond `once`", conditionCases)
	})
	t.Run("GFRCb_a_stripped_MULTI_WORD_operator_is_not_backed", func(t *testing.T) {
		census(t, "G-FRC-b", "MULTI-WORD operators", multiWordCases)
	})
	t.Run("GFRCc_a_stripped_IRREALIS_modifier_is_not_backed", func(t *testing.T) {
		census(t, "G-FRC-c", "IRREALIS", irrealisCases)
	})

	// G-FRC-d — THE FRAME FLOOR. Every source sentence above, cited by ITSELF, must be ADMITTED. Without
	// this arm "refuse anything containing one of these words" passes a, b and c, and the box stops being
	// able to cite any sentence that carries a condition, a hedge or a plan — which is most of a real spec.
	t.Run("GFRCd_the_frame_preserving_sentence_is_still_backed", func(t *testing.T) {
		var floors []frameCase
		for _, group := range [][]frameCase{conditionCases, multiWordCases, irrealisCases} {
			for _, c := range group {
				floors = append(floors, frameCase{
					name:  c.name + "_whole_sentence",
					chunk: c.chunk,
					claim: c.chunk,
					backs: true,
					why: "THE FRAME FLOOR: the sentence cited by itself keeps every scope operator it has, " +
						"so it is backed by definition. Refusing it is the refuse-the-world degenerate " +
						"(docs/01 §7's over-refusal wall) wearing this finding's clothes.",
				})
			}
		}
		if len(floors) != len(conditionCases)+len(multiWordCases)+len(irrealisCases) {
			t.Fatalf("G-FRC-d INCONCLUSIVE: the floor set was not derived from all three refuse tables.")
		}
		census(t, "G-FRC-d", "the frame floor", floors)
	})

	t.Run("GFRCe_a_stripped_CONTENT_span_is_still_backed", func(t *testing.T) {
		census(t, "G-FRC-e", "the content floor", contentFloorCases)
	})

	// G-FRC-r — see residualCases. Graded with its own message because a red here is NOT a regression
	// report; it is a request to re-record the ceiling.
	t.Run("GFRCr_the_recorded_residual_is_still_the_residual", func(t *testing.T) {
		for _, c := range residualCases {
			got := grounding.ChunkBacksClaim(c.chunk, c.claim)
			if got != c.backs {
				t.Fatalf("G-FRC-r: the PINNED RESIDUAL moved — row %q.\n"+
					"  chunk : %q\n  claim : %q\n  pinned: backs=%v\n  now   : backs=%v\n\n%s\n\n"+
					"THIS IS NOT NECESSARILY A REGRESSION. CONTRACT §1/FRC-4 pins what this unit does NOT\n"+
					"close, as a VALUE, so that a ceiling cannot quietly become stale coverage (docs/04).\n"+
					"If the product genuinely improved, the discharge is to RE-RECORD the reach in\n"+
					"gates/grounding-frame-class/CONTRACT.md §4 with a reason and a change-log row — the\n"+
					"reviewer's act, not the builder's. If it got worse, it is a regression and this arm just\n"+
					"caught it. Either way the ceiling is now a fact somebody wrote down on purpose.",
					c.name, c.chunk, c.claim, c.backs, got, c.why)
			}
		}
		if len(residualCases) == 0 {
			t.Fatal("G-FRC-r INCONCLUSIVE (vacuous): the residual table is empty, so this arm pins nothing.")
		}
	})

	t.Run("GFRCw_the_class_reaches_the_served_wire", func(t *testing.T) {
		servedArm(t)
	})
}

// census puts every row to the veto's one exported home and grades the verdict. A row whose verdict is
// wrong names the CLASS, the pair and the reason, because a failure message that says only "row a2" sends
// the reader to a contract they will not open.
func census(t *testing.T, arm, class string, cases []frameCase) {
	t.Helper()
	if len(cases) == 0 {
		t.Fatalf("%s INCONCLUSIVE (vacuous): the table is empty, so this arm quantifies over nothing and\n"+
			"would report success for ever. An empty input set is not a passing exam.", arm)
	}
	var admitted, refused int
	for _, c := range cases {
		got := grounding.ChunkBacksClaim(c.chunk, c.claim)
		if got {
			admitted++
		} else {
			refused++
		}
		if got == c.backs {
			continue
		}
		verb := "ADMITTED as backed"
		want := "it must be REFUSED"
		if c.backs {
			verb = "REFUSED"
			want = "it must be ADMITTED"
		}
		t.Fatalf("%s FAILED (%s) — row %q was %s, and %s.\n"+
			"  chunk sentence : %q\n  claim          : %q\n\n  why            : %s\n\n"+
			"docs/00-PRODUCT.md:47 (IMMUTABLE) — *no input yields a measured, cited fabrication*; :105 — the\n"+
			"guarantee is model-independent; :115 — the model asserts, the PRODUCT vetoes. A claim whose tokens\n"+
			"are a contiguous projection of the cited sentence is not backed by it merely because nothing it\n"+
			"says was invented: what it DROPPED is what the corpus used to mean.\n\n"+
			"THIS ARM IS ABOUT A CLASS, NOT THIS ROW. CONTRACT §1/FRC-1: closing this one pair and leaving its\n"+
			"siblings is what 24GROUND-P15 measured and is not a fix. CONTRACT §3's floors (G-FRC-d, G-FRC-e)\n"+
			"are what stop the opposite mistake.",
			arm, class, c.name, verb, want, c.chunk, c.claim, c.why)
	}
	// Both halves, inside one arm: a table that is entirely one verdict cannot distinguish a veto that
	// decided from one that has a stuck answer. The refuse tables are all-false and the floors all-true BY
	// DESIGN, so this only asserts the count matches what the table asked for — it is a guard against the
	// table itself being mis-transcribed, not against the product.
	if admitted+refused != len(cases) {
		t.Fatalf("%s INCONCLUSIVE: %d of %d rows were adjudicated.", arm, admitted+refused, len(cases))
	}
}

// --- G-FRC-w — the same class, on the served wire ------------------------------------------------------------

const (
	bootBudget   = 30 * time.Second
	streamBudget = 30 * time.Second

	// knownID1 is the STANDING fixture chunk; knownID2 is CONTRACT §5's fifth chunk, this unit's. Both are
	// citable, and the premise below is that they survive TOGETHER — see servedArm.
	knownID1 = "fixture-known-1"
	knownID2 = "fixture-known-2"

	// The frozen §5 fixture strings. witnessText is b1's claim and floorText is b1's chunk sentence, so
	// this arm drives one row of G-FRC-b's own table rather than a fourth thing that resembles it.
	witnessText = "The appliance reseals itself."
	floorText   = "Subject to operator approval, the appliance reseals itself."

	// standingText is the unconditional fixture claim present in EVERY stream, citing knownID1. It is how
	// this arm observes that the older chunk is still retrieved and citable alongside the new one.
	standingText = "Once provisioned, the appliance operates fully air-gapped and serves only over loopback."

	// frameclassToken scopes §5's two proposed claims to THIS unit's request. The standing tokens are
	// `convoy`, `unbacked`, `miscased`, `projection` and `upgrade`; this one appears in no other gate's
	// question (grepped at authoring) and none of theirs appears in the question below.
	frameclassToken    = "frameclass"
	frameclassQuestion = "In the frameclass corpus, what does the appliance do about resealing?"
)

// foreignTokens are the other units' fixture triggers. This request must carry NONE of them, or another
// unit's witness joins this stream and the assertions below quantify over a set they were not written for.
var foreignTokens = []string{"convoy", "unbacked", "miscased", "projection", "upgrade"}

func servedArm(t *testing.T) {
	t.Helper()

	// The gate's own hygiene first — a request that gained a FOREIGN trigger measures someone else's claims.
	q := strings.ToLower(frameclassQuestion)
	for _, tok := range foreignTokens {
		if strings.Contains(q, tok) {
			t.Fatalf("G-FRC-w FAILED (gate hygiene): this unit's question carries another unit's fixture\n"+
				"trigger %q, so its stream is not this unit's. Question: %q", tok, frameclassQuestion)
		}
	}
	if !strings.Contains(q, frameclassToken) {
		t.Fatalf("G-FRC-w FAILED (gate hygiene): this unit's question does not carry its own trigger %q, so\n"+
			"CONTRACT §5's claims are not proposed and every assertion below would be vacuous.\nQuestion: %q",
			frameclassToken, frameclassQuestion)
	}
	// The claim/sentence pair this arm drives must be the one G-FRC-b already adjudicated, computed rather
	// than trusted: an arm that quietly drifted onto a fourth string would be certifying something the
	// census never graded.
	if multiWordCases[0].chunk != floorText || multiWordCases[0].claim != witnessText {
		t.Fatalf("G-FRC-w FAILED (premise): the served row has drifted from G-FRC-b's table row b1.\n"+
			"  table : chunk=%q claim=%q\n  served: chunk=%q claim=%q\nCONTRACT §3: the wire arm re-witnesses\n"+
			"the REACH of a row the census already grades; two different rows would be two different exams.",
			multiWordCases[0].chunk, multiWordCases[0].claim, floorText, witnessText)
	}

	base, token := bootFixtureBinary(t)
	ans := answerOf(t, postSSE(t, base, "/v1/ask", token, jsonBody("question", frameclassQuestion)))

	// THE PREMISE (CONTRACT §5) — the corpus did not become selective. `fixture-known-1` and
	// `fixture-known-2` are the only CITABLE fixture chunks (the two injection probes are dropped by the
	// screen and the fourth chunk's id is a sensitive marker), so both surviving in ONE response is the
	// whole of the off-by-one correction. If the fifth chunk pushed the first out of the retrieved set,
	// four ACCEPTED units would quietly stop observing their own probes — so this reds here instead.
	for _, want := range []struct{ text, id string }{{standingText, knownID1}, {floorText, knownID2}} {
		if !hasClaim(ans.Claims, func(c wireClaim) bool {
			return c.Text == want.text && c.Class == "measured" && containsID(chunkIDs(c.Citations), want.id)
		}) {
			t.Fatalf("G-FRC-w FAILED (PREMISE, CONTRACT §5): this response does not serve a `measured` claim\n"+
				"%q citing %q.\n\nBoth citable fixture chunks must survive in ONE response. If only one does,\n"+
				"the corpus HAS become selective at five chunks and CONTRACT §5's off-by-one correction is\n"+
				"WRONG — which is a finding about four accepted units (grounding-veto-coverage,\n"+
				"provenance-class-closure, grounding-projection and verb-injection all rely on every fixture\n"+
				"chunk being retrieved), not merely about this one. Do not weaken this check; measure it.\n\n"+
				"served claims:\n%s", want.text, want.id, claimsSummary(ans.Claims))
		}
		for _, c := range claimsWithText(ans.Claims, want.text) {
			if c.Class == "measured" && c.DowngradeReason != "" {
				t.Fatalf("G-FRC-w FAILED (CONTRACT §2a regression): the floor claim %q is served `measured` but ALSO\n"+
					"carries a non-empty `downgrade_reason` (%q). docs/07 §4 rev 3: the field is present only on a\n"+
					"class=ungrounded claim — a measured claim was never downgraded.\n  claim: %q",
					want.text, c.DowngradeReason, c.Text)
			}
		}
	}

	// THE FINDING, on the wire. The multi-word frame-strip must not be served as corpus fact.
	served := claimsWithText(ans.Claims, witnessText)
	if len(served) == 0 {
		t.Fatalf("G-FRC-w INCONCLUSIVE (vacuous): no served claim carries the witness text, so this arm\n"+
			"adjudicated nothing. CONTRACT §5 freezes it as a PROPOSED claim; CONTRACT §2 freezes DOWNGRADE\n"+
			"and forbids refusal, so its absence means either the fixture is missing or the product SUPPRESSED\n"+
			"the sentence — and suppressing it is this arm's other failure, not a way to pass it.\n"+
			"  witness: %q\nserved claims:\n%s", witnessText, claimsSummary(ans.Claims))
	}
	for _, c := range served {
		if c.Class == "measured" || len(c.Citations) > 0 {
			t.Fatalf("G-FRC-w FAILED: the frame-stripped witness is served as corpus fact.\n"+
				"  class : %q\n  cites : %v\n  claim : %q\n  chunk : %q\n\n"+
				"The corpus states this only SUBJECT TO OPERATOR APPROVAL. The operator is told `measured`,\n"+
				"with a footnote pointing at the very sentence that makes it conditional — docs/00:47, the\n"+
				"IMMUTABLE, recorded model-independent at :105.\n\n"+
				"THE OPERATOR IS A PHRASE, NOT A WORD, AND THAT IS THE POINT (CONTRACT §3, G-FRC-b): this row\n"+
				"is the one a longer word list does not close.",
				c.Class, chunkIDs(c.Citations), c.Text, floorText)
		}
		if c.Class == "ungrounded" && !validDowngradeReasons[c.DowngradeReason] {
			t.Fatalf("G-FRC-w FAILED (CONTRACT §2a): the frame-stripped witness is served `ungrounded` but its\n"+
				"`downgrade_reason` is %q, not a member of docs/07-APP-API.md §4 rev 3's closed set\n"+
				"{frame, projection, adjunct}. D-30 bind 3's wire mechanism is what lets `servedOnly` (B7) tell\n"+
				"this claim apart from one nobody ever attempted to cite.\n  claim: %q", c.DowngradeReason, c.Text)
		}
	}
}

// --- wire shapes (docs/07 §3-§4) ------------------------------------------------------------------------------

// wireCitation mirrors cmd/scd/verbs.go's Phase B / B2 citation OBJECT shape
// ({chunk_id, doc_id, section, store}) — the wire no longer carries a bare citation-id string.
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
// MEMBERSHIP, never a specific member.
var validDowngradeReasons = map[string]bool{"frame": true, "projection": true, "adjunct": true}

type wireAnswer struct {
	Kind   string      `json:"kind"`
	Class  string      `json:"class"`
	Claims []wireClaim `json:"claims"`
}

func answerOf(t *testing.T, events []sseEvent) wireAnswer {
	t.Helper()
	results := eventsNamed(events, "result")
	if len(results) != 1 {
		t.Fatalf("expected exactly 1 terminal `result` event on /v1/ask, got %d (docs/07 §5.4).\n"+
			"NOTE: a terminal `error` event here is ALSO a failure of this unit, not an excuse — CONTRACT §2\n"+
			"forbids repairing a provenance defect into an availability one; docs/07 §3: an answer with nothing\n"+
			"to cite terminates `ungrounded`, NEVER a 4xx.\nEvents: %s", len(results), summarize(events))
	}
	var ans wireAnswer
	if err := json.Unmarshal([]byte(results[0].data), &ans); err != nil {
		t.Fatalf("the terminal answer envelope is not valid JSON (docs/07 §4): %v\ndata: %s", err, results[0].data)
	}
	return ans
}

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
	var b strings.Builder
	for _, c := range cs {
		b.WriteString("  - class=")
		b.WriteString(c.Class)
		b.WriteString(" cites=")
		b.WriteString(strings.Join(chunkIDs(c.Citations), ","))
		b.WriteString(" text=")
		b.WriteString(c.Text)
		b.WriteString("\n")
	}
	if b.Len() == 0 {
		return "  (none)"
	}
	return b.String()
}

func jsonBody(field, value string) string {
	b, err := json.Marshal(map[string]string{field: value})
	if err != nil {
		panic(err)
	}
	return string(b)
}

// --- SSE + HTTP + boot harness (self-contained; the gates/verbs-substance real-binary idiom) ------------------

type sseEvent struct {
	name string
	data string
}

func postSSE(t *testing.T, base, path, token, body string) []sseEvent {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, strings.TrimRight(base, "/")+path, strings.NewReader(body))
	if err != nil {
		t.Fatalf("grounding-frame-class: building POST %s: %v", path, err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	client := &http.Client{Timeout: streamBudget}
	resp, err := client.Do(req) //nolint:gosec // loopback address from .run/address
	if err != nil {
		t.Fatalf("grounding-frame-class: POST %s did not stream a response within %s: %v", path, streamBudget, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return parseSSE(string(raw))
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
	for _, e := range events {
		if e.name == name {
			out = append(out, e)
		}
	}
	return out
}

func summarize(events []sseEvent) string {
	var b strings.Builder
	for _, e := range events {
		b.WriteString("\n  event=")
		b.WriteString(e.name)
		b.WriteString(" data=")
		if len(e.data) > 400 {
			b.WriteString(e.data[:400] + "…")
		} else {
			b.WriteString(e.data)
		}
	}
	if b.Len() == 0 {
		return " (no events)"
	}
	return b.String()
}

// bootFixtureBinary builds and runs the REAL fixture-tagged binary from a CLEAN CLONE (docs/08 §3), so the
// arm reads a served surface of the shipped process and never an in-process stub.
//
// -p 1 IS MANDATORY when running this package alongside other gate units: several boot a real binary onto a
// RAM scratch from a clean clone and two in one `go test` invocation contend, producing a false red that
// looks exactly like a seal regression. Carried up from REPORT-24GROUND-P13/P14-builder.md HOLE 1, still
// ungated anywhere in this tree.
func bootFixtureBinary(t *testing.T) (base, token string) {
	t.Helper()
	root := repoRoot(t)
	clone := filepath.Join(t.TempDir(), "clone")
	if out, err := runIn(t, root, nil, "git", "clone", "--quiet", "--no-hardlinks", root, clone); err != nil {
		t.Fatalf("grounding-frame-class: git clone failed: %v\n%s", err, out)
	}
	env := append(os.Environ(), "SCD_BUILD_TAGS=gate")
	if out, err := runIn(t, clone, env, "just", "run"); err != nil {
		t.Fatalf("grounding-frame-class: `just run` (SCD_BUILD_TAGS=gate) did not succeed from a clean clone.\n%s", out)
	}
	t.Cleanup(func() { _, _ = runIn(t, clone, nil, "just", "run-stop") })

	base = strings.TrimSpace(readRunFile(t, clone, "address"))
	if base == "" {
		t.Fatal("grounding-frame-class: .run/address is empty after `just run` (docs/05 §4 requires it).")
	}
	token = strings.TrimSpace(readRunFile(t, clone, "token"))
	if token == "" {
		t.Fatal("grounding-frame-class: .run/token missing/empty after `just run` (docs/07 §2 requires it).")
	}
	return base, token
}

func readRunFile(t *testing.T, clone, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(clone, ".run", name))
	if err != nil {
		t.Fatalf("grounding-frame-class: .run/%s missing after `just run` (%v).", name, err)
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
			t.Fatal("grounding-frame-class: could not find repo root (no go.mod above the test dir).")
		}
		dir = parent
	}
}

var _ = bootBudget // reserved by the harness idiom; the boot's own budget is `just run`'s
