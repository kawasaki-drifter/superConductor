//go:build gate

// A03-LEDGER — THE PERMANENTLY-RED LEDGER IS MADE TO CARRY A SIGNAL.
//
// Authored r60 (2026-08-03) for `OPEN-FINDINGS` `24SPILL-P21` (MED, REVIEWER lane), second remedy:
//
//	⭐ A PERMANENTLY-RED LEDGER CANNOT CARRY A SIGNAL.
//
// WHAT THIS COSTS WHEN IT IS MISSING, MEASURED. `24SPILL-P21` applied a real product mutation that COMPILES
// — `cmd/scd/compute.go`'s `sandbox.WithWorkBase(e.runner, runRoot)` reduced to `runner := e.runner` — and
// swept the whole exam serially: **65 packages, 64 `ok`**, `gates/rest-plaintext ok`, `gates/compute ok`,
// `gates/zeroize-plaintext ok`. It restores TWO closed findings at once (`CENSUS-TRACKB-SEAL-S1 §4` and
// `24SPILL-P18`): the generated code lands in the PROCESS TEMP DIR, on the durable volume, outside every
// destroyer's reach, and is unlinked rather than overwritten. **The only detector in the entire tree that
// moved was `TestA03_NoTestOnlyExports`, from 14 entries to 15** — because `WithWorkBase` lost its one
// production caller — and A03 is **COMMITTED RED BY DESIGN**. Its verdict cannot change. Its only signal was
// the length of a list inside a failure body, which a human would have had to count.
//
// SO THIS GATE ASSERTS THE LEDGER'S MEMBERSHIP, NOT ITS EMPTINESS. It is GREEN when the standing set is
// exactly the frozen set below, and RED — naming the entries and the DIRECTION — when it moves. A03's own
// red is untouched and must stay red: it is the governance-precedes-consumer ledger (`24HOME-P1`), its
// predicate is *at least one production caller*, and greening it is not the goal and never was.
//
// ⚠️ BOTH DIRECTIONS RED, AND DELIBERATELY. An ADDED entry is a new zero-caller export — the regression this
// exists to surface. A REMOVED entry is good news (something got wired or deleted) and it STILL reds,
// because a governance ledger that shrinks silently is the same defect facing the other way: the frozen list
// is only evidence while updating it is a deliberate act with a recorded reason.
//
// ONE LIST, NOT TWO. The census is `a03DeadSet`, extracted verbatim out of `TestA03_NoTestOnlyExports` and
// shared. Two lists that can drift is `24TRIP-P6`'s defect, which this project has already paid for once.
//
// KEYED WITHOUT POSITIONS. `<pkg dir>/<Name>`, never `file:line` — a line number moves on every unrelated
// edit, and a gate that reds on an unrelated edit is a gate that gets weakened.

package antipattern

import (
	"sort"
	"strings"
	"testing"
)

// a03Ledger is the standing set of exported symbols with no production caller, FROZEN at r60
// (2026-08-03, HEAD `7a75cae6`) and measured, not asserted: `go test -tags gate -run
// TestA03_NoTestOnlyExports ./gates/antipattern/` printed exactly these 14.
//
// Each entry is a live governance question, not an accepted state. They are not annotated here on purpose —
// the argument for each belongs in the row or the review that put it there, and a rationale column in a
// frozen list is a place for a stale justification to hide (`the reason present is not the reason true`,
// pass 73).
//
// DISCHARGED 2026-08-22: "services/entail/Activate" acquired its production caller and is REMOVED from the
// ledger, returning it to the 14 frozen at r60. The consumer the ADDED note named as NOT YET LANDED — the
// Phase-4 provisioning step that calls `Activate` in production — is now `cmd/scd/main.go`'s activation
// block (immediately after `s.wireVerbs()`), gated on `SC_ENTAIL_BIN` and falling back to the lexical veto
// when the artifacts are absent. Measured, not assumed: this gate itself reds on the removal, which is what
// this discharge records.
//
// DISCHARGED 2026-10-12 (reviewer, surface/code tree, REVIEW-CODE-r4): "services/agent/NewTool" acquired
// its first production caller and is REMOVED. `services/codeagent.RegisterTools` (`cmd/scd/code.go`'s
// uncommitted-at-time-of-discharge `REPORT-CODE-b2.md` round) calls it once per registered tool
// (`list`/`read`/`search`/`edit`/`run_check`) to build the closed set C4 requires — `NewTool`'s own
// doc comment named `cmd/scd`'s CODE verb as its missing consumer since before this tree existed, and
// this is that consumer landing. Measured (`TestA03Ledger_TheStandingSetIsFrozen` itself reds on the
// removal before this row is deleted), not assumed.
var a03Ledger = []string{
	// ADDED 2026-08-25, reviewer, with reason — the deliberate act this frozen list requires.
	//
	// `ChunkBacksClaim` lost its last production caller to the no-truncated-premise invariant. Every
	// production entailment now goes through the wrapper that (a) prefers a chunk's PARENT span as the
	// premise and (b) REFUSES a premise the tokenizer would truncate, falling back to child-only rather
	// than reasoning over text the model half-read. Unifying those call shapes was the point: a second
	// bare caller is a second place the invariant can be forgotten.
	//
	// It stays EXPORTED because `gates/grounding-support` drives it directly — G-SUP's seven
	// contradiction arms test the veto itself, not the wrapper around it, and a gate that could only
	// reach the veto through production plumbing would be testing two things and blaming one.
	//
	// So this is a genuine zero-production-caller export, which is what this ledger is FOR. It is not a
	// regression to fix; removing the row would mean the veto had grown a second call path.
	"api/grounding/ChunkBacksClaim",
	"api/grounding/CanCiteAs",
	"api/grounding/Validate",
	"api/prompts/Names",
	// DISCHARGED 2026-10-12 (reviewer, surface/code tree, REVIEW-CODE-r12): "services/guard/Unspotlight"
	// acquired its first production caller and is REMOVED. `cmd/scd/code.go`'s `readMirrorFile`
	// (`REPORT-CODE-b10.md`'s round, staged-not-committed — `GET /v1/code/file`'s mirror-side read) calls
	// it to recover the real bytes a confine()'d `read` tool invocation returns under spotlight framing,
	// the exact use this row's own 2026-08-25 note anticipated ("general-added... not specific to this
	// tree"). Measured: this gate itself reds on the removal, which is what this discharge records.
	"services/knowledge/MakeOrphanScratchForTest",
	"services/plugin/Load",
	"services/plugin/NewManifest",
	"services/seal/NewSEKey",
	"services/seal/NewSealedStore",
	"services/seal/NewSoftwareKey",
	"services/seal/PersistentKeyFromEphemeralForTest",
	"services/seal/SealDEK",
	"services/seal/UnsealDEK",

	// ADDED 2026-09-13, builder investigation per operator DIRECTIVE (24TRIP-P27 per-symbol
	// disposition), PREPARED NOT APPLIED -- this whole file is a proposed diff living in
	// ops/P27-DISPOSITIONS-2026-09-13.md, not yet landed. Reasons below are per-symbol, not a single
	// blanket note, per this ledger's own governance-precedes-consumer convention (`24HOME-P1`: a
	// recorded governance decision, not bookkeeping).
	//
	// RerankAndTrim: DELIBERATE, OPERATOR-DOCUMENTED RETIREMENT, not a regression. Confirmed by
	// reading cmd/scd/verbs_prod.go:284's own comment: "the interim cross-encoder reranker is
	// RETIRED FROM THE FUNNEL (26AUG-RET, Dave's DIRECTIVE 2026-08-31 step 3), pending a fine-tuned
	// replacement -- not deleted: services/rerank, cmd/scd-rerank and the loadout's rerank pins all
	// stay wired and provisioned". The function itself (services/knowledge/rerank.go:42) still calls
	// its own RerankAndTrimTraced internally and stays correct; it simply has no PRODUCTION caller
	// while the funnel bypasses it, exactly the shape this ledger exists to hold.
	"services/knowledge/RerankAndTrim",

	// ChunkMentionsAllEntities: SUPERSEDED BY ITS OWN WIDENING. api/grounding/support.go's own doc
	// comment: "ChunkOrDocumentMentionsAllEntities is ChunkMentionsAllEntities widened with a second
	// evidence scope" -- the narrower function was kept exported after its replacement shipped and
	// every real caller moved to the wider one. No gates/ caller either (checked: `grep -rl
	// ChunkMentionsAllEntities gates/` is empty), so this is not the entityGuard-mirror-of-
	// ChunkBacksClaim shape -- a genuine zero-caller export, narrowly superseded, not gate-driven.
	"api/grounding/ChunkMentionsAllEntities",

	// ExtractEntityWords: BUILT AHEAD OF A CONSUMER THAT TOOK A DIFFERENT FINAL SHAPE. Its own doc
	// comment names its intended caller explicitly: "a caller that DOES have the question
	// (cmd/scd/attribute.go, the ONE place in the pipeline that receives it) needs this exposed to
	// extract the question's own named entities". That caller shipped using the narrower
	// ExtractQuestionEntityWords instead (and, since 2026-09-11, A2's ExtractQuestionEntitiesFromCorpus)
	// -- the intended consumer materialized, just not as a caller of THIS function. This ledger's own
	// governance-precedes-consumer convention (`24HOME-P1`)'s "landed ahead of its consumer" shape,
	// except the consumer landed and chose differently.
	"api/grounding/ExtractEntityWords",

	// QuestionRelevanceScoreTruncated: PHASE 2B INSTRUMENTATION, PARKED WITH ITS OWN FEATURE.
	// QuestionRelevanceScore (its non-truncation-tracking sibling) is "Phase 2b's own component"
	// (24RETR-P4) targeting premise-mismatch detection -- a feature gated behind
	// SC_ATTRIBUTION_SECTION_SCOPE_CHALLENGER and unset in every real deployment per
	// eval/baselines/README.md's own Phase 2b sections. The truncation-safe wrapper was built
	// alongside the untruncated version (the SAME pattern ChunkEntailmentScoreTruncated has for the
	// chunk-backing path, which DOES have a production caller via ChunkEntailmentScoreWithFallback)
	// but Phase 2b's own production wiring never reached the truncation-retry stage.
	"api/grounding/QuestionRelevanceScoreTruncated",

	// WholeChunkBacksClaim: THE SAME SHAPE THIS LEDGER'S OWN ChunkBacksClaim ROW ALREADY RECORDS, ONE
	// LEVEL OVER. ChunkBacksClaim (bare, no fallback) lost its production caller when every real path
	// moved to ChunkBacksClaimWithFallback, and stayed exported because gates/grounding-support
	// drives it directly. WholeChunkBacksClaim is the "whole chunk" (challenger-mode) sibling of that
	// SAME bare-vs-WithFallback split -- WholeChunkBacksClaimWithFallback IS called (function-value
	// assignment, services/agent/backing.go, see the census-fix diff) -- but UNLIKE ChunkBacksClaim,
	// no gates/ file calls WholeChunkBacksClaim directly (checked: empty grep), so it does not have
	// that rescue. A genuine zero-caller export, dead by the same mechanism as an already-accepted row.
	"api/grounding/WholeChunkBacksClaim",

	// ADDED 2026-09-19, reviewer (delegated, arc 1 — greening the tripwire; REVIEW-r152), with
	// reason. MECHANISM, found not assumed: `24RETR-P19` (`56efcee6f`, doc-identity scoping) and
	// `24RETR-P20` (`ed6b469ea`, `zero_reason`) moved the two production call sites —
	// services/agent/backing.go:159-161 and cmd/scd/attribute.go:376-378, both function-value
	// assignments — from the plain `...WithFallback` wrappers to their `...DocScoped` /
	// `...DocScopedReason` twins. The plain wrappers therefore have no production caller; they are
	// exercised only by package tests (api/grounding/{zero_reason,entity}_test.go,
	// services/agent/backing_test.go, cmd/scd/attribute_test.go). No gates/ file drives any of them
	// (checked: the only gates/ hits are this file and antipattern_test.go). This is the shape the
	// `ChunkMentionsAllEntities` and `WholeChunkBacksClaim` rows above already record — superseded by
	// their own widening — so it is recorded the same way, NOT reclassified. DELETION IS THE OTHER
	// HONEST DISPOSITION and stays open to the builder lane: each deletion discharges its row (this
	// file then reds REMOVED, "probably good news", and the row goes).
	//
	// ChunkBacksClaimWithFallback: superseded by ...DocScoped at services/agent/backing.go:159.
	"api/grounding/ChunkBacksClaimWithFallback",
	// WholeChunkBacksClaimWithFallback: superseded by ...DocScoped at services/agent/backing.go:161.
	// NB the WholeChunkBacksClaim row above says this symbol "IS called (function-value assignment,
	// services/agent/backing.go)" — TRUE WHEN WRITTEN, FALSE SINCE `56efcee6f`; that sentence is
	// history, not a live claim.
	"api/grounding/WholeChunkBacksClaimWithFallback",
	// ChunkEntailmentScoreWithFallback: superseded by ...DocScopedReason at cmd/scd/attribute.go:376.
	// Its own doc comment ("mirrors ChunkBacksClaimWithFallback exactly") and the stale mention at
	// cmd/scd/attribute.go:326 still name it as the scorer; that comment is the builder's to correct.
	"api/grounding/ChunkEntailmentScoreWithFallback",
	// ChunkEntailmentScoreWithFallbackDocScoped: the INTERMEDIATE twin. `24RETR-P20` added the
	// `...Reason` variant (which also returns why a score is zero) and moved the caller to it, leaving
	// this no-reason form with no caller. Same disposition as its siblings.
	"api/grounding/ChunkEntailmentScoreWithFallbackDocScoped",
	// WholeChunkEntailmentScoreWithFallback / ...DocScoped: the whole-chunk (challenger-mode) mirrors
	// of the two above, superseded at cmd/scd/attribute.go:378 by ...DocScopedReason.
	"api/grounding/WholeChunkEntailmentScoreWithFallback",
	"api/grounding/WholeChunkEntailmentScoreWithFallbackDocScoped",

	// PremisesCertified: LANDED AHEAD OF ITS CONSUMER, ON PURPOSE, AND SAYS SO. api/grounding/
	// inference.go's own header: "NOT WIRED INTO ANY SERVING PATH — no caller in cmd/scd, no wire
	// shape, no pipeline stage. D1 itself (the inference-authoring step) is unbuilt; this is the
	// mechanical half of its acceptance boundary, built first". Landed by `0c1f2217f` (D4
	// instrument, 2026-09-17; design in ops/PHASE-D-ONE-PAGERS-2026-09-17.md). It is a
	// `24HOME-P1` "ahead of its consumer" export, which this ledger's own governance-precedes-consumer
	// convention permits only as a recorded governance decision — this row is that record. It
	// DISCHARGES when D1 gives it a production
	// caller (the eval twin at eval/inference.go:35 is not one: eval/ is outside the census).
	"api/grounding/PremisesCertified",

	// ADDED 2026-10-11, reviewer (surface/code tree, REVIEW-CODE-r2), with reason. The same
	// LANDED-AHEAD-OF-ITS-CONSUMER shape as the PremisesCertified row above, and says so the same way:
	// `gates/L3.9/CONTRACT.md` §Holes names "C2's boot-sweep and zeroize reach" and C1/C7's wiring as
	// `cmd/scd` wiring obligations that land in a LATER round ("the wire round", per
	// `docs/design/L3.9-L5.8-code-surface.md`'s own unit order — this tree's queue is Q-L3.9 ->
	// Q-L5.8 -> Q-CODE-EVAL, and the wire-up is inside Q-L5.8, not this round). This was the
	// JAIL HALF of `services/codeagent` (C1/C2/C7), built and gated green against
	// `gates/L3.9/CONTRACT.md` this round; nothing in `cmd/scd` called into the package yet because
	// that caller was the wiring round's job, not the workspace/mirror/jail package's own.
	//
	// DISCHARGED 2026-10-12 (reviewer, surface/code tree, REVIEW-CODE-r4): `NewWorkspace`, `NewMirror`,
	// `DigestTree`, and `RunCheck` all acquired real production callers in `cmd/scd/code.go` and
	// `services/codeagent/session.go` (`REPORT-CODE-b2.md`'s round — the Q-L5.8 wiring this note
	// predicted) and are REMOVED. `NewCheckRunner` has not: `RunCheck`'s `runner sandbox.Runner`
	// parameter is supplied by `RegisterTools`'s own caller, and `cmd/scd/code_prod.go` /
	// `code_gate.go` both build it by calling `sandbox.NewRunner()` directly (the frozen L1.2
	// constructor) — `codeagent.NewCheckRunner()` itself is never called anywhere. It STAYS, below,
	// on its own.
	"services/codeagent/NewCheckRunner",

	// ADDED 2026-10-12, reviewer (surface/code tree, REVIEW-CODE-r4), with reason — a DIFFERENT shape
	// from the five rows just above. Those five lack a production caller because the WIRING round
	// (`cmd/scd`, Q-L5.8) hasn't landed yet and will eventually call them. `Apply` and `Revert` are not
	// waiting on a later wiring round to acquire a caller — `gates/L3.9/CONTRACT.md` §C6's own Forbidden
	// clause (and `TestGL39C6e_NoToolReachesApply`, green) requires that NO `ToolHandler` built by
	// `RegisterTools` ever calls either one, directly or through any tool-reachable path: "apply has no
	// tool, by construction." `gates/code/CONTRACT.md`'s own H-code-c names the matching deferral on the
	// `cmd/scd` side — `/v1/code/apply`'s handler, the one production call site either function could
	// ever get, is explicitly a LATER round's work, not reachable from this round's one `/v1/code/task`
	// call. So this is the `24HOME-P1` landed-ahead-of-its-consumer shape, same as the row above, but the
	// absence of a caller here is a STRUCTURAL property the CONTRACT requires, not a scheduling gap — it
	// discharges only when `/v1/code/apply`'s handler is wired, per H-code-c, same as the row above.
	// Surfaced by `REPORT-CODE-b2.md` (builder, this tree): these two were the only symbols among its
	// round's work without an honest production caller wired this round (the other four — `RegisterTools`,
	// `NewCheckSummary`, `NewEnvelope`, `NewSessions` — all got real callers in `cmd/scd/code.go` the same
	// round). Already exercised directly by `gates/L3.9`'s own C6 gates (deterministic), which is how C6
	// measured green before this row was recorded — the shape this ledger's own convention (`24HOME-P1`)
	// permits only as a recorded governance decision, which this is.
	// DISCHARGED 2026-10-12 (reviewer, surface/code tree, REVIEW-CODE-r12): "services/codeagent/Apply"
	// and "services/codeagent/Revert" acquired their first production callers and are REMOVED. This is
	// exactly the discharge this row's own text predicted: `cmd/scd/code.go`'s `apply()`/`revert()`
	// handlers for `POST /v1/code/apply` / `POST /v1/code/revert` (`REPORT-CODE-b10.md`'s round, staged
	// at the time of this discharge, per H-code-c) call them directly, for the first time. Measured:
	// this gate itself reds on the removal, which is what this discharge records.
	// ADDED 2026-10-12, reviewer (surface/export tree, REVIEW-EXP-r2), with reason — the deliberate act
	// this frozen list requires. This row is `services/classification`, built this tree's round 1
	// (`REVIEW-EXP-r1.md`) against `gates/L2.7/CONTRACT.md` §2's frozen signatures, and reported by the
	// builder (`REPORT-EXP-b1.md`) as a hand-back exactly because landing it would have moved this
	// ledger without a recorded reason. Verified independently, not taken on the builder's word: `grep -rn
	// 'NewScheme' --include='*.go' .` outside `_test.go` finds only the symbol's own definition — no
	// production caller anywhere — and the only callers at all are the `gates/L2.7` test files themselves
	// (`g27c1_resolve_nonempty_test.go`, `g27c3_derivation_test.go`, `g27c4_closedvocab_test.go`).
	//
	// NewScheme: BUILT AHEAD OF ITS PROVISIONING CONSUMER, ON PURPOSE, AND SAYS SO.
	// `gates/L2.7/CONTRACT.md` §1/§3 explicitly flags the bridge from a real document's machine-readable
	// mark and a provisioning manifest into a configured `Scheme` as UNSPECIFIED and the builder's to
	// design (`H-L27-home`) — deciding that bridge unilaterally, just to give this constructor a caller
	// this round, would be the builder inventing an architecture question the CONTRACT deliberately
	// deferred, which is the worse failure. Same `24HOME-P1` shape as the `PremisesCertified` row above,
	// one unit over. Discharges when the ingestion/provisioning bridge lands and calls it.
	"services/classification/NewScheme",
	// DISCHARGED 2026-10-12 (reviewer, surface/export tree, REVIEW-EXP-r6): "services/classification/
	// UnknownMark" is REMOVED from this ledger. It acquired its named-in-advance production caller —
	// `services/export/render.go`'s `buildSidecar`, written by the builder this tree's round 4
	// (`REPORT-EXP-b4.md`) as part of the concrete `RenderFunc` the L3.6 contract owed. Measured, not
	// taken on the builder's word: `grep -rn 'classification\.UnknownMark' --include='*.go' .` outside
	// `_test.go` finds exactly one call site, `services/export/render.go:87`. This is the exact discharge
	// the row's own comment predicted when it was added at r2 ("Discharges when `services/export`'s real
	// renderer... lands and calls it in production") — not a new governance decision, the ledger's own
	// design closing the question it opened. `render.go` is not yet committed (REPORT-EXP-b4.md §3: its
	// commit was mechanically blocked by THIS test, which this edit now clears) — the census here reads
	// the actual working tree, same as `walkGo`/`a03DeadSet` always have, not `git log`.
	// ADDED r3 (`surface/export` tree), reviewer, with reason — same shape as the row immediately above,
	// one unit later.
	//
	// NewLocalDestination and NewShell: BUILT AHEAD OF THE WIRE THAT CALLS THEM, ON PURPOSE, AND SAYS SO.
	// `gates/L3.6/CONTRACT.md` §3 and `ops/conductor/ADDENDUM.md` §0 both name `POST /v1/export`'s wiring
	// as a PREPARED-DIFF item explicitly reserved out of this round — "not this contract's to restate,"
	// "the loop does not edit `docs/07`." Giving `services/export` a production caller this round would
	// mean the builder inventing the route's own request/response wire shape unilaterally, which neither
	// `gates/L3.6` nor the addendum asked for — the CONTRACT only freezes what `Shell.Export` does once
	// constructed and handed a `Destination`, not who constructs one. Verified independently, not taken
	// on the builder's word (`REPORT-EXP-b2.md`): `grep -rn
	// 'export\.NewLocalDestination\|export\.NewShell' --include='*.go' .` outside `_test.go` and
	// `gates/` finds only each symbol's own definition in `services/export/export.go` — no production
	// caller anywhere. Both are driven directly by `gates/L3.6`'s own E1/E2/E5/E7 tests
	// (`g36e1e5_confirm_test.go`, `g36e2_destination_test.go`, `g36e7_record_test.go`), same class as the
	// `ChunkBacksClaim` row at the top of this list. Discharges when the `POST /v1/export` prepared diff
	// is applied and a verb handler calls them.
	"services/export/NewLocalDestination",
	"services/export/NewShell",

	// ADDED 2026-10-12, reviewer (surface/export tree, REVIEW-EXP-r6), with reason — the deliberate act
	// this frozen list requires. Both rows landed together, this tree's round 4 (`REPORT-EXP-b4.md`):
	// the concrete, in-bundle `RenderFunc` `gates/L3.6/CONTRACT.md` §7/§8 already predicted as "the
	// builder's next step". Measured, not taken on the builder's word: `grep -rn
	// 'export\.NewDefaultRenderFunc\|superconductor\.ExportFontTTF' --include='*.go' .` outside
	// `_test.go` finds only each symbol's own definition (`services/export/render.go:344`,
	// `embedded_fonts.go:23`) — no production caller anywhere. Same shape as the `NewLocalDestination`/
	// `NewShell` rows immediately above: `POST /v1/export`'s wiring (the only place that would construct
	// a `Shell` with a real `render` func, and so the only place that would need the font bytes to build
	// one) is the addendum's own PREPARED-DIFF item, explicitly reserved out of this tree's build loop.
	// Both are driven directly by `gates/L3.6`'s own E3/E4/E6/E9 tests
	// (`g36e3469_renderfunc_contract_test.go`'s `TestG36E3E4E6E9_RealRendererSatisfiesTheContract`, this
	// same round), same class as the `ChunkBacksClaim` row at the top of this list. NewDefaultRenderFunc
	// discharges when the prepared diff lands and a verb handler constructs a `Shell` with it;
	// ExportFontTTF discharges the same moment (its only intended caller is that same construction site).
	"services/export/NewDefaultRenderFunc",
	"./ExportFontTTF",
}

func TestA03Ledger_TheStandingSetIsFrozen(t *testing.T) {
	want := make(map[string]bool, len(a03Ledger))
	for _, k := range a03Ledger {
		want[k] = true
	}
	got := a03DeadSet(t)

	var added, removed []string
	for k, pos := range got {
		if !want[k] {
			added = append(added, k+"   ("+pos+")")
		}
	}
	for k := range want {
		if _, ok := got[k]; !ok {
			removed = append(removed, k)
		}
	}
	sort.Strings(added)
	sort.Strings(removed)

	if len(added) > 0 {
		t.Errorf("A03-LEDGER FAILED — %d exported symbol(s) LOST OR NEVER HAD A PRODUCTION CALLER since this "+
			"ledger was frozen:\n\n  ADDED\n    %s\n\n"+
			"The ledger went from %d to %d.\n\n"+
			"AN ADDITION HERE IS USUALLY NOT A NEW STUB — IT IS AN EXISTING SYMBOL WHOSE CALLER WAS REMOVED.\n"+
			"That is `24SPILL-P21`'s measured shape: a one-line change in `cmd/scd` that COMPILES, leaves 64 of\n"+
			"65 exam packages `ok`, restores two closed HIGH findings, and whose ONLY trace anywhere is this\n"+
			"list getting one entry longer. Before deciding this is bookkeeping, find what stopped calling it.\n\n"+
			"If the addition is intended (a symbol landed ahead of its consumer, which this ledger's own\n"+
			"governance-precedes-consumer convention, `24HOME-P1`, permits only as a recorded governance\n"+
			"decision), add it to `a03Ledger` in this file WITH the reason in the\n"+
			"REVIEW that does it. Do not edit this list to make a sweep quiet.",
			len(added), strings.Join(added, "\n    "), len(want), len(got))
	}
	if len(removed) > 0 {
		t.Errorf("A03-LEDGER FAILED — %d entry/entries are NO LONGER in the standing set:\n\n  REMOVED\n    %s\n\n"+
			"The ledger went from %d to %d.\n\n"+
			"THIS IS PROBABLY GOOD NEWS and it still reds. Something acquired a production caller or was\n"+
			"deleted — a discharge, which is what this ledger exists to be worked down toward. Update\n"+
			"`a03Ledger` in this file and say in the REVIEW which row it discharged.\n\n"+
			"It reds because a governance ledger that shrinks SILENTLY is the same defect as one that grows\n"+
			"silently: the frozen list is only evidence while changing it is a deliberate act. A mass removal\n"+
			"is also what a BROKEN CENSUS looks like — if every entry vanished at once, suspect `a03DeadSet`\n"+
			"and `walkGo` before believing the tree got wired.",
			len(removed), strings.Join(removed, "\n    "), len(want), len(got))
	}

	if len(added) == 0 && len(removed) == 0 {
		t.Logf("A03-LEDGER: the standing zero-production-caller set is unchanged at %d entries. A03 itself is "+
			"still RED, by design — this gate reports the ledger's MOVEMENT, which A03's own verdict cannot.",
			len(got))
	}
}
