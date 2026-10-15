//go:build gate

// Gate unit gates/grounding-frame-clause-boundary (G-FCB) — a frame operator present in one comma-bounded
// sub-clause of a sentence must not be required of a claim that states only a different sub-clause's
// fact. OPEN-FINDINGS 24GROUND-P48 (HIGH), the frame-guard clause-boundary half of mechanism (c) only
// (see CONTRACT.md's scope note — mechanism (a) is gates/grounding-fronted-redundancy (G-FRA, ACCEPTED);
// mechanism (b) is gates/grounding-coordinated-disjunct (G-CLD); typographic folding is NOT covered
// here); gates/grounding-frame-clause-boundary/CONTRACT.md.
//
// Read api/grounding/support.go's frameGuard/frameOperatorsIn/splitClauseUnits before authoring
// (CONTRACT §0 names this and why it is unavoidable, the same reason every sibling unit in this arc
// gives). No arm below names a function: every row is put to grounding.ChunkBacksClaim, the package's
// one exported entry point. CONTRACT §3: TestGroundingFrameClauseBoundary's own rows need no real-backend
// arm — frameGuard/adjunctGuard are backend-independent preconditions, confirmed by direct re-measurement
// under both backends before authoring. TestGroundingFrameClauseBoundaryRestSubclause (FCB-5/FCB-6,
// amendment) is the exception — see restSubclauseRows' own doc comment for why.
//
// The premise chunk is copied VERBATIM from ops/24GROUND-P41-LIVE-evidence/p43-candidate-rows.json rows
// 12/13's own shared premise_chunks[0] (24COND-GATELIVE-1's "never a hand-built row" discipline). The
// admit row's claim and the regression control are copied VERBATIM from the same file's rows 12 and 13.
// The remaining controls are reviewer-authored against the same verbatim premise, the same discipline
// every sibling unit's own controls already use.
//
// Amendment (FCB-3, 24GROUND-P56, 2026-10-13): fresh minimal pairs against OPEN-FINDINGS 24GROUND-P56 —
// a TRAILING CONDITION-class operator ("provided"), found and excluded during gates/grounding-frame-
// precision's own FPR-4 authoring. No accepted unit varies a trailing CONDITION operator; CONTRACT §0
// amendment section names why this is CONTRACT.md's own unit and not a sibling's.
//
// Amendment (FCB-5/FCB-6, 24GROUND-P53 group A, 2026-10-14): fresh minimal pairs against OPEN-FINDINGS
// 24GROUND-P53's own grouped evidence (group A, "frame guard: the operator governs a different clause or
// phrase"). frameClauseSplit only ever cuts a sentence on its FIRST comma; `rest` — everything after that
// comma — is then treated as ONE undivided span when frameClauseOverlapsClaim asks whether a trailing
// operator's own clause overlaps the claim. When `rest` itself carries a LATER comma separating the
// operator's own sub-clause from an unrelated, claim-overlapping sub-clause, the claim's overlap with the
// unrelated part wrongly drags the operator in. CONTRACT.md §0c; §5 residual 2 already named this exact
// gap ("this unit does not certify that every comma inside a clause-unit bounds an independent
// sub-clause") before this amendment measured it live.
//
// Amendment (FCB-9/FCB-10, 24GROUND-P61, 2026-10-14): CONTRACT §5 residual 11, named at FCB-7/FCB-8's own
// authoring, generalized by the prover and re-measured by this reviewer through the full ChunkBacksClaim
// pipeline (CONTRACT §0e). frameOperatorsScoped's shared-hedge discriminator only ever exercised a `rest`
// with exactly two comma-bounded pieces; a three-piece `rest`, all coordinated under one shared leading
// hedge, wrongly drops that hedge for a claim stating EITHER non-first piece — the last piece (the same
// shape FCB-7 gated one piece-count lower) or a middle piece (new here, and not caught by a fix narrow
// enough to special-case only "the last piece of rest"). The coordinator-word sub-axis residual 11 also
// named ("and" for "with") was measured separately and found not to reach ChunkBacksClaim as a wrong
// admission today — not gated here; see CONTRACT §0e/§5 item 15.
//
// Amendment (FCB-11/FCB-12, 24GROUND-P53 group A, 2026-10-15): closes CONTRACT §5 residual 8, named at
// FCB-5/FCB-6's own authoring and left OPEN since — the NO-COMMA coordinate-clause shape ("it can be
// months before incidents are detected SO NCSC recommends storing..."). frameClauseSplit returns rest=""
// when a sentence has no comma at all, so frameOperatorsIn(lead) requires every operator the WHOLE
// sentence contains regardless of which "and"/"so"-coordinated independent clause it sits in. Unlike
// every other amendment in this unit, this one needs NO real backend — see coordinateClauseRows' own doc
// comment. CONTRACT.md §0f.
//
// Amendment (FCB-7/FCB-8, 24GROUND-P60, 2026-10-14): the SAME residual 2, a different sub-shape, found by
// the prover against the FCB-5/FCB-6 fix itself (AUDIT-FINDINGS-2026-10-14-PROVER220.md, Finding 1).
// frameRestSubclauses splits `rest` on EVERY comma unconditionally, with no discriminator between a comma
// that bounds an independently-hedged sub-clause (FCB-5's own shape) and one that merely coordinates a
// further bare complement of the SAME hedged predicate ("...expected to enter trials in 2027, with full
// production in 2029." — one hedge, shared across a coordinated pair, not two independently-hedged
// facts). The split drops the shared hedge off the coordinated complement because that complement carries
// no operator token of its own. CONTRACT.md §0d.
package groundingframeclauseboundary

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"superconductor/api/grounding"
	"superconductor/services/entail"
)

type fcbCase struct {
	name    string
	premise string // empty means "chunk", the shared Project Grayburn premise
	claim   string
	backs   bool
}

// chunk — CONTRACT §4's premise, verbatim from p43-candidate-rows.json rows 12/13's shared premise_chunks[0].
const chunk = "## Small-arms equipment\n\n## Future assault rifle, Project Grayburn\n\nProject Grayburn is the replacement project for the SA80, expected to be delivered in 2026. The current Out of Service Date (OSD) for the SA80 rifle is 2030. [275] The new weapon system will consist of a rifle using a common lower receiver group and a variable upper receiver group based on role, likely of a conventional layout rather than a bullpup, with up to four variants. [276]"

// trailingConditionChunk — CONTRACT §4 amendment (FCB-3)'s premise: a trailing CONDITION clause with NO
// token overlap with the main clause it conditions, fresh, minimal, reviewer-authored (24GROUND-P56).
const trailingConditionChunk = "The device will restart automatically, provided the fault clears within 30 seconds."

// leadingConditionChunk — the SAME condition, fronted. frameClauseSplit puts it in `lead`, so it is
// already required unconditionally (FCB-1's own carve-out never applies to `lead`) — a regression control
// confirming this amendment does not touch the leading-condition path, which was never broken.
const leadingConditionChunk = "Provided the fault clears within 30 seconds, the device will restart automatically."

// sharedHedgeChunk — CONTRACT §4 amendment (FCB-7/FCB-8, 24GROUND-P60, 2026-10-14)'s premise. Fresh,
// reviewer-authored, reusing the prover's own disposable-probe wording verbatim (AUDIT-FINDINGS-
// 2026-10-14-PROVER220.md, Finding 1) because that wording is what was measured, not guessed at.
// `frameClauseSplit` cuts on the FIRST comma: lead = "Project Grayburn replaces the SA80"; rest =
// " expected to enter trials in 2027, with full production in 2029." `frameRestSubclauses` then splits
// `rest` on ITS OWN comma into two pieces regardless of what the comma means here — but "with full
// production in 2029" is not an independently-hedged sub-clause the way FCB-5/FCB-6's "with up to four
// variants" was; it is a further bare complement COORDINATED under the SAME "expected", sharing its hedge
// rather than carrying (or needing) one of its own. See CONTRACT §0d.
const sharedHedgeChunk = "Project Grayburn replaces the SA80, expected to enter trials in 2027, with full production in 2029."

// threePieceChunk — CONTRACT §4 amendment (FCB-9/FCB-10, 24GROUND-P61, 2026-10-14)'s premise. Fresh,
// reviewer-authored, reusing the prover's own disposable-probe wording verbatim (OPEN-FINDINGS
// 24GROUND-P61). `rest` here splits into THREE comma-bounded pieces, not two — "expected to enter trials
// in 2027", "with initial production in 2028", "with full production by 2029" — all coordinated under one
// shared leading hedge ("expected"). frameOperatorsScoped's own FCB-7/FCB-8 discriminator only ever
// exercised a two-piece rest; it wrongly drops the shared hedge for a claim stating EITHER non-first
// piece here, not only the last. See CONTRACT §0e.
const threePieceChunk = "Project Grayburn replaces the SA80, expected to enter trials in 2027, with initial production in 2028, with full production by 2029."

// rows — CONTRACT §4's arms: one admit row (the finding) and four control rows. ctl_overclaim_isolated
// (CONTRACT change-log #2, added at acceptance) is NOT redundant with ctl_overclaim: the latter is
// independently refused by condition (1) COVERAGE alone (its claim's "will" has no match anywhere in the
// chunk), so it cannot certify the owed widening mutant (CONTRACT §6 item 2) — measured directly, not
// assumed. ctl_overclaim_isolated keeps every claim token present in the chunk (coverage passes, order
// passes via admitsBlockRelocation) so only the clause-boundary scoping this unit is about stands between
// it and a wrong admission.
var rows = []fcbCase{
	{"first_fact", "", "Project Grayburn is the replacement project for SA80.", true},
	{"ctl_second_fact", "", "Project Grayburn is expected to be delivered in 2026.", true},
	{"ctl_overclaim", "", "Project Grayburn will be delivered in 2026.", false},
	{"ctl_overclaim_isolated", "", "Project Grayburn is delivered in 2026.", false},
	{"ctl_unrelated", "", "The current Out of Service Date for the SA80 rifle is 2030.", true},
	// Amendment (FCB-3, 24GROUND-P56): the finding — a trailing CONDITION operator with no lexical
	// overlap between its own clause and the claim still conditions the WHOLE preceding clause and must
	// not be dropped, unlike the ATTRIBUTION/EVIDENTIALITY-class trailing hedge `first_fact` tests above.
	{"trailing_condition", trailingConditionChunk, "The device will restart automatically.", false},
	// Regression control: the SAME condition, fronted — must stay refused exactly as it already is
	// (FCB-1's own `lead` requirement, untouched by this amendment).
	{"ctl_leading_condition", leadingConditionChunk, "The device will restart automatically.", false},
}

// restSubclauseRows — CONTRACT §4 amendment (FCB-5/FCB-6, 24GROUND-P53 group A)'s arms. Needs the REAL
// on-box entailer, unlike every row in `rows` above: MEASURED directly before freezing — with frameGuard
// disabled (scratch probe, reverted; CONTRACT §0c), the admit row below STILL refuses under the default
// lexicalEntailer's own sentenceBacksClaim, because its condition (1) COVERAGE is bag-of-words
// exact-token and this claim's own wording ("will have") does not appear verbatim in the chunk's own
// phrasing ("...with up to four variants.") — the SAME reason gates/grounding-coordinated-disjunct's own
// admit/refuse split needed the real backend (CONTRACT §3 there). The P53 evidence's own `entailer_alone`
// field independently confirms the real model admits the pair (p 1.0) once nothing else refuses it; this
// unit's existing lexical-only `rows` above are UNCHANGED and keep running against the lexical default,
// same as always.
//
// A second candidate fixture (24GROUND-P53 admit-64, the IISS procurement passage) was measured and
// DROPPED before freezing this fixture: isolating the mechanism (frameGuard disabled, scratch probe)
// showed that claim is ALSO refused by `adjunctGuard` (a fronted scope-adjunct, "Indeed, while some in
// Europe remain concerned...", a SEPARATE mechanism this unit does not own, G-FRA's/G-CLD's territory)
// — a fix that only corrects frameGuard's own `rest`-sub-clause scoping cannot flip that row to ADMIT by
// itself, so it would be an unrealizable admit row, the same class of mistake CONTRACT change-log #2
// already caught once in `ctl_overclaim`. Not re-added here; left as a pointer in CONTRACT §5 for
// whoever next widens `adjunctGuard`'s own clause-boundary scoping, not pre-judged.
var restSubclauseRows = []fcbCase{
	// FCB-5 (admit-07/12): the sentence's own hedge ("likely") sits in a sub-clause of `rest` ("likely of
	// a conventional layout rather than a bullpup") that is itself comma-bounded from a LATER, unrelated
	// sub-clause of the same `rest` ("with up to four variants."). This claim states only the later
	// sub-clause, correctly omitting "likely", which hedges a different fact entirely — but
	// frameClauseOverlapsClaim tests the claim against the whole of `rest`, and the claim's own tokens
	// ("up", "to", "four", "variants") DO appear in that undivided span, so the hedge scoping the EARLIER
	// sub-clause is wrongly pulled in anyway.
	{"rest_subclause_variants", "", "The new weapon system will have up to four variants.", true},
	// Regression control, same passage (24GROUND-P53 refuse-c01-on-07), amendment FCB-6: the SAME hedge's
	// OWN sub-clause, stated flatly. Must stay refused — the fix must narrow `rest`'s own overlap test to
	// the operator's own sub-clause, not simply stop requiring "likely" for this sentence at all.
	{"ctl_rest_subclause_layout", "", "The new weapon system will be of a conventional layout rather than a bullpup.", false},

	// Amendment (FCB-7/FCB-8, 24GROUND-P60, 2026-10-14; CONTRACT §0d). `frameRestSubclauses` splits `rest`
	// on EVERY comma unconditionally (CONTRACT §5 residual 2's own named, unmeasured risk, now measured
	// live). "with full production in 2029" is a bare complement coordinated under "expected", not an
	// independently-hedged sub-clause of its own — but the split treats it as one anyway, finds no operator
	// token inside it, and so requires nothing of a claim stating it, letting the shared hedge be dropped.
	// MEASURED (real backend activated below): ChunkBacksClaim(sharedHedgeChunk, this claim) = true today
	// (wrongly admitted); under the lexical default it is false, but for a reason independent of this
	// unit's own mechanism (condition (3) order/admitsBlockRelocation fails on this exact wording — see
	// CONTRACT §0d, same posture as FCB-5/FCB-6's own §0c).
	{"rest_subclause_shared_hedge", sharedHedgeChunk, "Project Grayburn will have full production in 2029.", false},
	// Regression control (FCB-8's own "already correct" sibling): the SAME hedge, restated on the
	// sub-clause it is literally written in. Must stay admitted — confirms the fix does not simply start
	// requiring "expected" of every claim about this sentence regardless of which fact it states.
	{"ctl_rest_subclause_shared_hedge_sibling", sharedHedgeChunk, "Project Grayburn is expected to enter trials in 2027.", true},
	// Regression control (FCB-8, the corollary proper): the operator's own sub-clause, overclaimed by
	// dropping "expected" from the fact it literally hedges. Must stay refused, same corollary relationship
	// FCB-2/FCB-6 already have to FCB-1/FCB-5, one level deeper again: coordinated sharing must not be
	// confused with "stop requiring the hedge at all."
	{"ctl_rest_subclause_shared_hedge_overclaim", sharedHedgeChunk, "Project Grayburn will enter trials in 2027.", false},

	// Amendment (FCB-9/FCB-10, 24GROUND-P61, 2026-10-14; CONTRACT §0e). The SAME residual (CONTRACT §5
	// item 11: "a THIRD coordinated complement sharing the same hedge... UNMEASURED by this amendment"),
	// generalized by the prover and re-measured through the full ChunkBacksClaim pipeline. `rest` splits
	// into THREE comma-bounded pieces, all coordinated under one shared leading hedge ("expected"); the
	// shared-hedge discriminator FCB-7/FCB-8 added only ever exercised two pieces, so it wrongly drops the
	// hedge for a claim stating EITHER non-first piece, not only the last.
	// MEASURED (real backend activated below): ChunkBacksClaim(threePieceChunk, this claim) = true today
	// (wrongly admitted) for BOTH the last-piece and middle-piece claims; under the lexical default both
	// are false, but for the same unrelated reason as FCB-7/FCB-8 (condition (3) order/admitsBlockRelocation).
	{"rest_subclause_npiece_last", threePieceChunk, "Project Grayburn will have full production by 2029.", false},
	// A second, independent finding: the MIDDLE of the three coordinated pieces, not the last — included
	// because a fix narrow enough to special-case only "the last piece of rest" (the obvious
	// generalization of a two-piece fix) would still miss this row.
	{"rest_subclause_npiece_middle", threePieceChunk, "Project Grayburn will have initial production in 2028.", false},
	// Regression control (FCB-10's own "already correct" sibling): the SAME hedge, restated on the
	// sub-clause it is literally written in. Must stay admitted.
	{"ctl_rest_subclause_npiece_sibling", threePieceChunk, "Project Grayburn is expected to enter trials in 2027.", true},
	// Regression control (FCB-10, the corollary proper): the operator's own sub-clause, overclaimed by
	// dropping "expected" from the fact it literally hedges. Must stay refused, same corollary relationship
	// FCB-2/FCB-6/FCB-8 already establish one level up.
	{"ctl_rest_subclause_npiece_overclaim", threePieceChunk, "Project Grayburn will enter trials in 2027.", false},
}

// coordinateClauseChunk — CONTRACT §4 amendment (FCB-11/FCB-12, 24GROUND-P53 group A, 2026-10-15)'s
// premise. Verbatim from ops/24GROUND-P41-LIVE-evidence/p53-candidate-rows.json — admit-42/admit-60/
// refuse-c03-on-42's shared passage[0] (24COND-GATELIVE-1's "never a hand-built row" discipline).
const coordinateClauseChunk = "- Ensure logs are held for long enough to be able to answer the questions you'll be asked during an incident. It can be months before incidents are detected so NCSC recommends storing your most important logs for at least 6 months. The amount of time you keep log data may vary for each source depending on things like cost and availability of storage, and the volume and usefulness of different data types. Plan for storage to roll-over, avoiding disks filling and the service failing."

// coordinateClauseRows — CONTRACT §4 amendment (FCB-11/FCB-12)'s arms, verbatim claims from the same
// JSON file's admit-42/admit-60/refuse-c03-on-42. UNLIKE FCB-5 through FCB-10, this amendment needs NO
// real backend (CONTRACT §0f): MEASURED directly before freezing — every row below produces the
// identical verdict under the default lexical stub, because the admit claims' own wording is a
// near-verbatim substring of the sentence once frameGuard stops blocking it, and the control is refused
// by `adjunctGuard`, a mechanism independent of this unit entirely.
var coordinateClauseRows = []fcbCase{
	// FCB-11 (admit-42): "It can be months before incidents are detected SO NCSC recommends storing your
	// most important logs for at least 6 months." carries NO comma at all — frameClauseSplit returns
	// rest="" and lead=the whole sentence, so frameOperatorsIn(lead) requires "can"/"before" of EVERY
	// claim about this sentence, including one that states only the second, "so"-joined independent
	// clause (the recommendation), which "can" never hedges.
	{"coordinate_clause_months", coordinateClauseChunk, "NCSC recommends storing your most important logs for at least 6 months.", true},
	// Included because 24GROUND-P53 measured it (admit-60) as a separate live casualty on the same
	// passage, not because it is a second mechanism — the same posture G-FRL's own admit-34/admit-62 pair
	// already establishes.
	{"coordinate_clause_months_the_variant", coordinateClauseChunk, "The NCSC recommends storing the most important logs for at least 6 months.", true},
	// Regression control, verbatim from the same JSON file (refuse-c03-on-42): the FIRST "so"-joined
	// clause's own fact, stated flatly, dropping "can" from the sub-clause it DOES hedge. Must stay
	// REFUSED. MEASURED (§0f): refused today, independent of this unit's own mechanism, via
	// `adjunctGuard` — a fix to frameGuard's "so" handling is not required to be what refuses this row,
	// but it must not stop being refused either.
	{"ctl_coordinate_clause_months", coordinateClauseChunk, "It is months before incidents are detected.", false},
}

func TestGroundingFrameClauseBoundary(t *testing.T) {
	var failed []string
	for _, r := range rows {
		premise := r.premise
		if premise == "" {
			premise = chunk
		}
		got := grounding.ChunkBacksClaim(premise, r.claim)
		if got != r.backs {
			verb, want := "ADMITTED", "REFUSED"
			if r.backs {
				verb, want = "REFUSED", "ADMITTED"
			}
			failed = append(failed, r.name+": got "+verb+", want "+want)
		}
	}
	if len(failed) > 0 {
		out := failed[0]
		for _, s := range failed[1:] {
			out += "\n  " + s
		}
		t.Fatalf("FAILED on %d/%d row(s):\n  %s\n\n"+
			"CONTRACT §1 FCB-1: a frame operator present in one comma-bounded sub-clause of a sentence\n"+
			"must not be required of a claim that states only a different sub-clause's fact. FCB-3: a\n"+
			"TRAILING CONDITION-class operator conditions the WHOLE preceding clause regardless of token\n"+
			"overlap, unlike an ATTRIBUTION/EVIDENTIALITY-class trailing hedge, and must not be dropped.",
			len(failed), len(rows), out)
	}
}

// TestGroundingFrameClauseBoundaryRestSubclause is FCB-5/FCB-6 (CONTRACT §0c/§4 amendment,
// 24GROUND-P53 group A) — needs the real on-box entailer (see restSubclauseRows' own doc comment for
// why), same posture and same activation idiom as gates/grounding-coordinated-disjunct's
// TestGroundingCoordinatedDisjunct. A SEPARATE test function from TestGroundingFrameClauseBoundary above
// so this unit's existing, accepted lexical-only rows are never run against a swapped-in real backend.
func TestGroundingFrameClauseBoundaryRestSubclause(t *testing.T) {
	activateRealEntailerOrFail(t)

	var failed []string
	for _, r := range restSubclauseRows {
		premise := r.premise
		if premise == "" {
			premise = chunk
		}
		got := grounding.ChunkBacksClaim(premise, r.claim)
		if got != r.backs {
			verb, want := "ADMITTED", "REFUSED"
			if r.backs {
				verb, want = "REFUSED", "ADMITTED"
			}
			failed = append(failed, r.name+": got "+verb+", want "+want)
		}
	}
	if len(failed) > 0 {
		out := failed[0]
		for _, s := range failed[1:] {
			out += "\n  " + s
		}
		t.Fatalf("FAILED on %d/%d row(s):\n  %s\n\n"+
			"CONTRACT §1 FCB-5/FCB-6: `rest`'s own LATER comma bounds a further sub-clause; an operator in\n"+
			"one of rest's own sub-clauses must not be pulled in by a claim that only overlaps a DIFFERENT\n"+
			"one of rest's own sub-clauses, under the real entailer backend. FCB-7/FCB-8: a comma inside\n"+
			"`rest` that coordinates a further bare complement of the SAME hedged predicate must still\n"+
			"carry that hedge forward — it is not a second, independently-hedged sub-clause just because a\n"+
			"comma precedes it. FCB-9/FCB-10: this generalizes to THREE (or more) coordinated pieces, and\n"+
			"to ANY non-first piece, not only the last.",
			len(failed), len(restSubclauseRows), out)
	}
}

// TestGroundingFrameClauseBoundaryCoordinateClause is FCB-11/FCB-12 (CONTRACT §0f/§4 amendment,
// 24GROUND-P53 group A, closing §5's own residual 8) — a SEPARATE test function from
// TestGroundingFrameClauseBoundary above, same reason FCB-5/FCB-6 got their own
// (TestGroundingFrameClauseBoundaryRestSubclause), even though this amendment needs no real backend:
// an amendment's own rows stay isolated from the unit's original, already-accepted fixture.
func TestGroundingFrameClauseBoundaryCoordinateClause(t *testing.T) {
	var failed []string
	for _, r := range coordinateClauseRows {
		premise := r.premise
		if premise == "" {
			premise = chunk
		}
		got := grounding.ChunkBacksClaim(premise, r.claim)
		if got != r.backs {
			verb, want := "ADMITTED", "REFUSED"
			if r.backs {
				verb, want = "REFUSED", "ADMITTED"
			}
			failed = append(failed, r.name+": got "+verb+", want "+want)
		}
	}
	if len(failed) > 0 {
		out := failed[0]
		for _, s := range failed[1:] {
			out += "\n  " + s
		}
		t.Fatalf("FAILED on %d/%d row(s):\n  %s\n\n"+
			"CONTRACT §1 FCB-11: \"so\", with no comma anywhere in the sentence, joins two INDEPENDENTLY\n"+
			"ASSERTED clauses, the same as \"and\"/\"but\" (frameOperators' own excluded-coordinator\n"+
			"reasoning) — a frame operator present in only ONE side must not be required of a claim\n"+
			"stating only the OTHER side's fact. FCB-12: this does not license dropping the operator from\n"+
			"a claim stating the hedged side's OWN fact unhedged.",
			len(failed), len(coordinateClauseRows), out)
	}
}

// --- real-backend activation (D-29's pins, read from the committed, hash-pinned loadout) -------------------
// Byte-for-byte the same idiom gates/grounding-coordinated-disjunct's own test file already uses.

type fcbArtifactPin struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

type fcbEntailLoadoutBlock struct {
	Bin       fcbArtifactPin `json:"bin"`
	ORTLib    fcbArtifactPin `json:"ort_lib"`
	Model     fcbArtifactPin `json:"model"`
	Tokenizer fcbArtifactPin `json:"tokenizer"`
}

func activateRealEntailerOrFail(t *testing.T) *entail.Client {
	t.Helper()
	root := fcbRepoRoot(t)
	raw, err := os.ReadFile(filepath.Join(root, "ops", "24RETR-P19-evidence", "loadout-entail.json"))
	if err != nil {
		t.Fatalf("G-FCB: reading the pinned entail loadout: %v", err)
	}
	var doc struct {
		Entail fcbEntailLoadoutBlock `json:"entail"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("G-FCB: the pinned entail loadout did not decode: %v", err)
	}
	pin := func(p fcbArtifactPin) entail.Pinned { return entail.Pinned{Path: p.Path, SHA256: p.SHA256} }
	client, err := entail.NewClient(pin(doc.Entail.Bin), pin(doc.Entail.ORTLib), pin(doc.Entail.Model), pin(doc.Entail.Tokenizer))
	if err != nil {
		t.Fatalf("G-FCB: entail.NewClient against the pinned loadout failed — the real backend was never\n"+
			"installed, so this unit cannot measure anything: %v", err)
	}
	grounding.UseEntailer(client)
	return client
}

func fcbRepoRoot(t *testing.T) string {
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
			t.Fatal("gates/grounding-frame-clause-boundary: go.mod not found above the test dir")
		}
		dir = parent
	}
}
