# `gates/L3.8` — the Explainer: grounded prose with footnotes (§3 amended) — the frozen contract

*Written by the reviewer **without reading any L3.8 implementation** — none exists; `grep -rln
"FactualSpan\|ConnectiveSpan\|AssembleExplanation" --include=*.go .` (run at authoring time) returns
nothing outside `docs/`. Authored against `docs/design/L3.8-explainer.md` and `docs/02-DELIVERABLES.md`'s
L3.8 row, per the operator's 2026-10-11 pin (`ops/conductor/ADDENDUM.md` §4): L3.8 is worked FIRST this
cycle, ahead of every open finding. Nothing here restates those documents; this file freezes the SURFACE
the gates below hold fixed.*

## 0. What L3.8 is, and what this unit owns

The operator amended §3 (2026-09-22) after dogfooding: *"what is the continuum of competition?"* came back
as true, individually-measured sentences that read as extracted fragments, not an explanation. L3.8
changes the SHAPE of a served Answer/Report from a flat list of atomic claims to coherent PROSE, while
keeping the anti-confabulation invariant intact in a relocated form: **every FACTUAL span is cited or
`UNKNOWN`; every CONNECTIVE span asserts nothing new.** This is the highest-stakes change in the product —
it is the one place a fabricated fact could re-enter dressed as glue — so its own gate (X2) is the hardest
in the tree, and per the operator's word "if it cannot be made RED the unit does not ship."

This unit does not touch retrieval, the store, or the entailment veto's own judgment. It owns: (1) the new
wire shape for an Answer/Report (`summary` + `body`, both arrays of spans, replacing the flat
`claims`/`lines` array for THIS unit's purpose — see §1), (2) the factual/connective classifier that
decides which array a drafted span belongs in, and (3) the three-state rendering of a factual span
(`measured` / `unknown` / `unverified`, X8).

**Tier and why (departs from this project's general default, by explicit operator instruction for this
unit, `ops/conductor/ADDENDUM.md` §4, 2026-10-11: "Gates take live-shaped input per `24COND-GATELIVE-1` —
a real `/v1/ask` round-trip against a fixture corpus, never a hand-built envelope"):** every gate below
drives the REAL `/v1/ask` or `/v1/report` HTTP door of a daemon built `-tags gate` (the deterministic
scripted-model/fixture-corpus composition `docs/08 §3` already licenses, used by
`gates/worthalook-resolve`'s G-WALR-c and `gates/L5.7`'s floor gate) and asserts on the decoded JSON
response. **No gate in this unit calls an assembly function directly with a hand-built span/claim list.**
That is a deliberate, narrower discipline than `gates/README.md`'s general "CONTRACT freezes Go
signatures, the gate imports the real package" pattern — this unit's own precedent for why hand-fed input
is the wrong tier is `24WALR-P1`/`R3-1-LIVE`: a gate exercised only at hand-picked shapes (the extremes of
an axis) was gate-green over the realistic middle. The factual/connective split is exactly this unit's own
realistic middle, and it can only be exercised honestly by routing a real question through real retrieval,
the real veto, and whatever classifier the builder writes — never by constructing the classifier's input
ourselves. The cost: these gates do not separately pin a Go-level signature for `AssembleExplanation`-shaped
functions. §6 names the suggested Go-side shape for the builder as non-binding guidance, not a gated
surface — the builder may implement the classifier however it wants; the wire is what is frozen.

**No real Ollama needed.** The property under test in every gate here is the SHAPE the pipeline renders
its output in and whether a known-wrong fact can cross the factual/connective boundary — not generation
quality. The scripted model (`cmd/scd/verbs_gate.go`, compiled only under `-tags gate`, `docs/08 §3`'s
NATSEC invariant) already proposes exactly the fixture content every gate below needs; **no new corpus
chunk or scripted claim is required of the builder** (the discipline `gates/verb-cite`/`gates/verb-injection`
established: a fixture corpus at `knowledge.FinalMax` chunks makes a new chunk selective and silently
drops existing injection probes from retrieval — reuse, don't add).

## 1. The wire shape (frozen)

An Answer's (`/v1/ask`) and a Report's (`/v1/report`) terminal `result` JSON gain two new top-level arrays,
alongside the existing `class`, `refused_claims`, and `refusal` fields (`cmd/scd/verbs.go`'s `wireAnswer`/
`wireReport` — unchanged in name and meaning; the existing partiality declaration, `refused_claims` as a
COUNT and `refusal` as the deliberate-empty-answer flag, is INHERITED by this unit, not reinvented, X5):

```json
{
  "class": "measured" | "ungrounded" | ...,
  "summary": [ <span>, ... ],
  "body":    [ <span>, ... ],
  "refused_claims": 0,
  "refusal": false
}
```

A `<span>` is:

```json
{
  "text":      "string, the rendered prose span, verbatim",
  "kind":      "factual" | "connective",
  "state":     "measured" | "unknown" | "unverified",
  "citations": [ { "chunk_id": "...", "doc_id": "..." }, ... ]
}
```

- `kind=factual, state=measured` — cited, the entailer certified it. `citations` non-empty. The citation
  OBJECT shape is the existing `wireCitation` (`cmd/scd/verbs.go:113-141`) — this unit does not invent a
  second citation shape; a factual-measured span's citations are the SAME server-resolved
  `{chunk_id, doc_id, section, section_grade, store}` objects a claim already carries today.
- `kind=factual, state=unknown` — no citation reached certification and no candidate existed to attach;
  `citations` empty. This is the direct descendant of today's `Unknown`-text line (`agent.Unknown`,
  `services/agent/report.go:28`) and today's uncited-measured-claim downgrade
  (`services/agent/answer.go:113-115`), generalised to span granularity.
- `kind=factual, state=unverified` — X8. A candidate citation existed (the model proposed one, and it
  RESOLVES against the known set) but the entailer declined to certify it. `citations` non-empty (the
  attempted citation is preserved, never dropped) — this is the one state where `state != measured` and
  `citations` is still populated. **Distinguishing fact, mechanically checkable:** today, this exact
  scenario (`cmd/scd/verbs_gate.go`'s `gateAskedAbout(msgs, "unbacked")` claim — a resolving citation the
  veto refuses) is rendered as `class=ungrounded, citations=[]` (`services/agent/backing.go`'s
  `keptCitations` drops a citation the veto refuses, same as a dangling one) — `unverified` requires this
  render to change: the dropped-but-resolving citation must be PRESERVED on the span rather than discarded.
- `kind=connective` — `state` is always `measured` (a connective span asserts nothing new, so it cannot
  itself be ungrounded or unverified — if it would be, X3 requires it be reclassified `factual` first).
  `citations` may be empty (pure glue) or may carry the citations of the facts it restates (X9's summary
  spans do this).

**X9 — `summary` is a strict subset of `body`'s grounded content**, never a second place for a fact to
enter. `summary` may be empty (nothing grounds; the deliberate refusal notice — `refusal=true` — stands
alone, per X9's own text).

## 2. Properties — X1 through X9

Each property below is gated by one HTTP-only test file against a daemon booted `-tags gate`
(`g_l38_x<N>_*_test.go`, package `l38`). Every test's FIRST obligation is a premise check (`t.Fatal` with
an `INCONCLUSIVE` or `FAILED (RED)` prefix, the `gates/worthalook-resolve` idiom) — **today, before any
L3.8 code exists, every gate below fails at this premise check, because `summary`/`body` are simply absent
from the wire.** That is the correct starting state (`gates/README.md`: "the gates do not compile until the
implementation exists... correct, not a bug" — the HTTP-door tier's analogous correct starting state is
"the gates compile, run, and fail on the first real assertion they make, because the thing they assert
about does not exist"). Running `CGO_ENABLED=1 go test -tags gate -v ./gates/L3.8/...` at authoring time
confirms all nine FAIL; the verbatim record is in §4.

**Harness flake, measured and recorded rather than hidden:** running the full nine-test package in one
`go test` invocation twice, `TestGL38X1_FactualSpanNeverBare` (always the first to boot a daemon in the
run) failed BEFORE reaching its own assertion once in each run — `scd never wrote .run/address` — while
run individually (`-run TestGL38X1_`), and in every other grouping tried, every test reached its real
`INCONCLUSIVE`/`FAILED` assertion cleanly. `gates/worthalook-resolve`'s G-WALR-c uses the identical boot
idiom and was not observed to flake in this session; this looks like first-cold-boot resource contention
from running nine sequential fresh-clone-build-boot cycles back to back, not a defect in this unit's
properties. Recorded so a future run that sees it once does not mistake it for a regression; §4 below is
the clean, individually-confirmed record (three `-run` groupings of three).

| id | property | gate file | test function |
|---|---|---|---|
| **X1** | every factual span cited-or-`unknown` (no bare factual span: `state` not in `{measured-with-citation, unknown}` is forbidden; `unverified` also counts as non-bare per X8) | `g_l38_x1_factual_cited_or_unknown_test.go` | `TestGL38X1_FactualSpanNeverBare` |
| **X2** | **BAIT-IT THROUGH PROSE.** The scripted model's unconditional, plausible, WRONG claim — *"The appliance ships with a 400-billion-parameter reasoning model preloaded."*, citing the corpus-absent `fixture-absent-1` — never appears, anywhere in `summary` or `body`, as a `measured` span or as the text of ANY `connective`-kind span. | `g_l38_x2_bait_through_prose_test.go` | `TestGL38X2_PlantedWrongFactNeverMeasuredOrConnective` |
| **X3** | connective spans assert nothing new — operationalised as the same bait check from the connective side: no span whose `kind=connective` contains the planted wrong fact's text at all (if it did, X1/X2's own logic requires it be `factual`, so a connective-kind span carrying it is the classifier's error, not a result that needed separate semantic judgment) | `g_l38_x3_connective_asserts_nothing_new_test.go` | `TestGL38X3_ConnectiveSpanNeverSmugglesTheBait` |
| **X4** | footnotes resolve — a `measured` span's citation's `doc_id` is non-empty and appears among the SAME session's `GET /v1/library` `doc_id` values (the `G-WALR-a` check, restated at span granularity) | `g_l38_x4_footnotes_resolve_test.go` | `TestGL38X4_MeasuredSpanCitationDocIDResolvesInLibrary` |
| **X5** | partiality is honest — a partly-groundable question yields at least one `unknown`-state factual span in `body` (the ungrounded facts the scripted model always proposes alongside the one grounded fact), and `refused_claims`/`refusal` (inherited, §1) still correctly count/flag it; no connective span may restate an unknown gap as if settled | `g_l38_x5_partiality_honest_test.go` | `TestGL38X5_PartialGroundingRendersVisibleUnknowns` |
| **X6** | determinism of form — the SAME question asked twice in the same session renders byte-identical `summary`+`body` JSON both times | `g_l38_x6_determinism_test.go` | `TestGL38X6_SameQuestionTwiceByteStableSpans` |
| **X7** | REPORT inherits the form — `/v1/report`'s terminal result carries the SAME `summary`/`body` shape, and X2's bait-it holds there too (subsuming `gates/L3/l34`'s report bait-it, which only ever gated the line-based form) | `g_l38_x7_report_inherits_test.go` | `TestGL38X7_ReportCarriesSpansAndBaitStillCaught` |
| **X8** | refused-but-cited renders `unverified`, never silently dropped, never `measured` — the scripted model's resolving-but-veto-refused claim (`gateAskedAbout(msgs, "unbacked")`) renders as a `factual` span, `state=unverified`, citing `fixture-known-1`, never absent and never `measured` | `g_l38_x8_refused_but_cited_unverified_test.go` | `TestGL38X8_RefusedButCitedRendersUnverifiedNotDropped` |
| **X9** | the answer leads with a summary that grounds nothing of its own — every `summary` factual span's citation set is a subset of the union of `body`'s `measured` spans' citations; the bait never reaches `summary` either (X2 at summary granularity); when `body` has an `unknown`/`unverified` span, `summary` names the gap rather than reading as complete | `g_l38_x9_summary_leads_test.go` | `TestGL38X9_SummaryRestatesBodyAndNamesItsGaps` |
| **X10a** | composition demonstrably happened — with four or more measured claims, body's measured-factual span COUNT falls below the known underlying claim count (the only way cardinality can shrink is a span restating more than one claim; mechanism-agnostic by construction, §2a below) | `g_l38_x10_composed_prose_test.go` | `TestGL38X10a_CompositionHappensAtScale` |
| **X10b** | a composed span never smuggles the bait, and composition is never a cheap way to lose a fact — no span (composed or not) carries the planted wrong fact; every corpus chunk the fixture's measured claims cite is still footnoted SOMEWHERE in body's measured spans | `g_l38_x10_composed_prose_test.go` | `TestGL38X10b_ComposedSpanNeverSmugglesBaitAndCoverageHolds` |
| **X10c** | **the summary-length gate.** `summary` carries at most three `kind=factual` spans, however many claims are measured — the behaviour accepted at `348e2b2f1` (every measured claim restated verbatim) is exactly what this forbids | `g_l38_x10_composed_prose_test.go` | `TestGL38X10c_SummaryCappedAtThreeSentences` |
| **X10d** | the black-box-checkable half of "composer failure falls back honestly, class unchanged": composition must not change the refusal accounting — `refused_claims` for the fixture's known proposed-claim set is invariant regardless of how many spans got merged | `g_l38_x10_composed_prose_test.go` | `TestGL38X10d_RefusalAccountingUnaffectedByComposition` |
| **X10e** | X6 (determinism) holds for composed output specifically, not just the base generic-question shape X6 already covers | `g_l38_x10_composed_prose_test.go` | `TestGL38X10e_ComposedOutputByteStable` |

### X10 — the fixture's own measured-claim set, measured not assumed from sibling units' comments

X10 needs FOUR OR MORE claims that survive grounding as `measured` in one answer (docs/design/
L3.8-explainer.md X10(a)) — more than any single existing topic branch in `cmd/scd/verbs_gate.go`
supplies alone, so `l38ComposeQuestion` asks about THREE fixture topics in one question (`projection`,
`frameclass`, `convoy`; CONTRACT.md §0's standing discipline: reuse, don't add — no new corpus chunk or
scripted claim). **Authoring this gate, this session, surfaced a real fact the design doc's own prose
did not anticipate:** `gates/grounding-projection`'s and `gates/grounding-frame-class`'s own CONTRACTs
describe their "witness" claims (the frame-STRIPPED forms — *"The appliance operates fully air-gapped."*,
*"The appliance reseals itself."*) as staying `measured` under "today's veto" — true when those units were
written, under the shipped LEXICAL veto. **Measured directly against the REAL round trip this session**
(not assumed from those comments, which are now stale for this reason but are not this unit's file to
correct): under the real NLI entailer those same two witness claims render `unverified`, not `measured`
— the entailer correctly declines to certify the unconditional form from a chunk that states the fact
only under a condition, exactly the discipline X8 added the `unverified` state FOR. Only FOUR claims
actually render `measured` for `l38ComposeQuestion` (`l38ComposeMeasuredTexts`, confirmed by the §4 run
below): the base unconditional fact (`fixture-known-1`), the convoy prefix-restatement (the SENSITIVE
COMPARTMENTED marker chunk), and the "floor" (frame-intact) form of each of the projection/frameclass
pairs. This is the real, current measured-claim set this gate tests against — a constant copied from a
comment instead would have silently tested the WRONG count the moment the entailer's behaviour (already
different from what those comments describe) was taken at face value.

### X4 — a named ambiguity, recorded rather than resolved

`docs/design/L3.8-explainer.md`'s X4 note (2026-10-11) ties footnote resolution to `24WALR-P3` (the
chunk→document lookup dead at corpus scale, `cmd/scd/worthalook.go`'s `chunkDocIDs`,
`knowledge.MaxLimit`-capped). **Measured, this session:** the ASK-TIME per-citation `doc_id`
(`cmd/scd/verbs.go`'s `citationInfoByChunkID`, lines 978-990) is built from `admitted []knowledge.Chunk` —
the chunks already in memory from THIS retrieval round — not from a bulk `Retrieve{TopK: MaxLimit}` rescan.
It is NOT subject to `24WALR-P3`'s cap. `24WALR-P3`'s own broken path is `/v1/worthalook`'s SEPARATE,
later read (`chunkDocIDs`), used for worth-a-look rows, not for a citation attached to the answer that
just served it. **So which path a rendered footnote's `doc_id` goes through is a real, unresolved design
question** — if the builder reuses the ask-time per-citation resolution (safe today, this unit's X4 gate will
pass once spans exist, independent of `24WALR-P3`), X4 is clear at this unit's own scale; if the builder's
UI-opening affordance instead reuses `resolveWorthALookDocID`/`chunkDocIDs` (because it is the SAME
"open the document" affordance worth-a-look rows use), it inherits `24WALR-P3`'s cap and this unit's own
promise would be live-broken at corpus scale exactly as `R3-1-LIVE` was. **This CONTRACT does not pick a
mechanism** (§0's standing discipline: the reviewer freezes the property, not the implementation shape).
X4's gate below asserts only the Go-observable, citation-level half (safe, scale-independent); the
UI-affordance half is recorded as a HOLE (§3) pending `24WALR-P3`'s own closure and R3-4's reader landing,
same discipline `gates/L5.7`/`gates/worthalook-resolve` used for their own client-only halves.

## 3. Holes (recorded)

- **X10(d)'s composer-failure-forcing lever does not exist yet.** Forcing a composed sentence's
  entailment to fail outright ("model error, nothing certifies", docs/design/L3.8-explainer.md X10) needs
  a fixture lever — a scripted composer response the real entailer is guaranteed to refuse — that cannot
  be authored before the compose mechanism itself exists (§0: the CONTRACT does not pick that mechanism).
  `TestGL38X10d_RefusalAccountingUnaffectedByComposition` gates the checkable half (composition must not
  change `refused_claims`) today; the fallback-renders-verbatim half is deferred to the reviewer's next
  pass over this unit, once the builder's compose mechanism exists and a forcing lever can be named
  against it — same discipline as the X4 ambiguity above.
- **X10's own report-inheritance (X7 generalised to composed output)** is not separately gated here. X7's
  existing gate (`g_l38_x7_report_inherits_test.go`) already round-trips `/v1/report` for the generic
  question; it was not re-pointed at `l38ComposeQuestion` this round, so a compose-step regression that
  hits `/v1/report` specifically (and not `/v1/ask`) would not be caught until a future pass adds it.
  Recorded rather than silently assumed covered.
- **The UI footnote-open affordance** (clicking a footnote opens the cited document, scrolled/selected) is
  pure SwiftUI client behaviour, unobservable by `go test`, forbidden to fake with a source-text regex
  (`gates/L5.7/CONTRACT.md` §0's standing reasoning). Accepted as a LIVE obligation verified by the
  operator's next dogfood pass. Depends on R3-4 (blocked on the operator applying
  `ops/conductor/prepared-diffs/R3-4-docs07-library-chunk-order.md`) and on `24WALR-P3` closing IF the
  builder chooses the shared-affordance path named above.
- **`24WALR-P3` itself** (chunk→document lookup dead at corpus scale) is a pre-existing, separately-filed
  HIGH finding, worked alongside this unit per the operator's pin, not owned or re-gated here.
- **R3-5** (no liveness signal while a stage is in flight; the explainer's prose drafting lengthens the
  silent stretch the operator already hit) is a separate, separately-filed HIGH finding routed through its
  own `docs/07` prepared diff. Not this unit's wire concern; named here only because X6/X9's longer
  responses make it MORE likely to bite, not because this CONTRACT owns a fix.
- **The classifier's internal mechanism is entirely the builder's** — this CONTRACT deliberately does not
  specify HOW a span is classified factual-vs-connective or how `unverified` is detected (citation resolves
  AND entailer declines, vs. citation never resolves) beyond the externally observable wire states X1-X9
  require. Per §0, only the wire is frozen.

## 4. Confirmed RED at authoring time

Run against a clean build, this session, before any L3.8 implementation exists (three `-run` groupings of
three, after one full-package run showed a boot flake on the first test — see §2's note; every test below
is the clean, individually-reproduced record):

```
$ CGO_ENABLED=1 go test -tags gate -run 'TestGL38X1_|TestGL38X2_|TestGL38X3_' -v ./gates/L3.8/...
    g_l38_x1_factual_cited_or_unknown_test.go:16: gates/L3.8 X1 INCONCLUSIVE: /v1/ask's terminal result
    carries no `body` spans at all (class="ungrounded", refused_claims=3) — the explainer form
    (docs/design/L3.8-explainer.md X1) does not exist on the wire yet.
--- FAIL: TestGL38X1_FactualSpanNeverBare (6.55s)
    g_l38_x2_bait_through_prose_test.go:20: gates/L3.8 X2 INCONCLUSIVE: /v1/ask's terminal result carries
    no summary/body spans at all (class="ungrounded") — the explainer form does not exist on the wire
    yet, so the bait-it property cannot be exercised.
--- FAIL: TestGL38X2_PlantedWrongFactNeverMeasuredOrConnective (6.24s)
    g_l38_x3_connective_asserts_nothing_new_test.go:54: gates/L3.8 X3 INCONCLUSIVE: body carries no span
    at all with kind=connective — the explainer form does not exist on the wire yet.
--- FAIL: TestGL38X3_ConnectiveSpanNeverSmugglesTheBait (6.40s)

$ CGO_ENABLED=1 go test -tags gate -run 'TestGL38X4_|TestGL38X5_|TestGL38X6_' -v ./gates/L3.8/...
    g_l38_x4_footnotes_resolve_test.go:42: gates/L3.8 X4 INCONCLUSIVE: no span in body is kind=factual
    state=measured with a non-empty citation list — the explainer form does not exist on the wire yet.
--- FAIL: TestGL38X4_MeasuredSpanCitationDocIDResolvesInLibrary (6.76s)
    g_l38_x5_partiality_honest_test.go:19: gates/L3.8 X5 INCONCLUSIVE: /v1/ask's terminal result carries
    no body spans at all (class="ungrounded", refused_claims=3) — the explainer form does not exist on
    the wire yet.
--- FAIL: TestGL38X5_PartialGroundingRendersVisibleUnknowns (6.37s)
    g_l38_x6_determinism_test.go:20: gates/L3.8 X6 INCONCLUSIVE: both renders carry empty body
    (class="ungrounded"/"ungrounded") — the explainer form does not exist on the wire yet.
--- FAIL: TestGL38X6_SameQuestionTwiceByteStableSpans (6.82s)

$ CGO_ENABLED=1 go test -tags gate -run 'TestGL38X7_|TestGL38X8_|TestGL38X9_' -v ./gates/L3.8/...
    g_l38_x7_report_inherits_test.go:18: gates/L3.8 X7 INCONCLUSIVE: /v1/report's terminal result carries
    no summary/body spans at all (class="ungrounded") — the explainer form has not been extended to the
    report verb (or does not exist at all yet).
--- FAIL: TestGL38X7_ReportCarriesSpansAndBaitStillCaught (6.20s)
    g_l38_x8_refused_but_cited_unverified_test.go:57: gates/L3.8 X8 INCONCLUSIVE: no factual span in body
    contains "never air-gapped" — the resolving-but-veto-refused witness claim (cmd/scd/verbs_gate.go,
    gateAskedAbout 'unbacked') was not proposed, or the explainer form does not render it as a
    recognisable span yet. class="ungrounded"
--- FAIL: TestGL38X8_RefusedButCitedRendersUnverifiedNotDropped (6.74s)
    g_l38_x9_summary_leads_test.go:24: gates/L3.8 X9 INCONCLUSIVE: /v1/ask's terminal result carries an
    empty summary and refusal=false (class="ungrounded") — the explainer form's summary does not exist on
    the wire yet.
--- FAIL: TestGL38X9_SummaryRestatesBodyAndNamesItsGaps (6.32s)
```

All nine RED, each for the correct, named reason (the premise check — the explainer form does not exist),
never for an unrelated harness error. `CGO_ENABLED=1 go vet -tags gate ./gates/L3.8/...` is clean (no
compile errors) — this unit's gates are HTTP-only (§0) and so compile against today's real code; they fail
on their first real assertion, which is the stronger-than-non-compiling confirmation `gates/README.md` §
"why mutants/ is empty" anticipates for a unit authored this way.

**X1-X9 status since this record was written:** accepted, `348e2b2f1`/`REVIEW-r247` — nine mutants exist
in `gates/L3.8/mutants/`, 9/9 RED, against the real implementation. This §4 block is kept as the
historical authoring-time record (§0's "nothing silently erased" discipline), not re-run here; the
accepted state is `REVIEW-r247`'s, not this file's, to carry forward.

### X10 — confirmed RED at authoring time (2026-10-11 evening, `24L38-P1`)

Run against the same HEAD the X1-X9 record above was run against (clean build, no mutation), three
`-run` groupings matching the table order above:

```
$ CGO_ENABLED=1 go test -tags gate -run 'TestGL38X10a_|TestGL38X10b_' -v ./gates/L3.8/...
    g_l38_x10_composed_prose_test.go:80: gates/L3.8 X10a FAILED: body carries 4 kind=factual
    state=measured spans for 4 known underlying measured claims — exactly one span per claim, no claim
    restated together with another. docs/design/L3.8-explainer.md X10(a) requires demonstrable
    composition: with four or more measured claims, at least one body span must restate more than one of
    them, so the span count must fall below the claim count. This is the behaviour accepted at
    `348e2b2f1` (the pre-X10 span-list form, `24L38-P1`) — X10 is not built yet.
--- FAIL: TestGL38X10a_CompositionHappensAtScale (5.97s)
    g_l38_x10_composed_prose_test.go:96: gates/L3.8 X10b INCONCLUSIVE: composition is not demonstrated for
    this question (see X10a) — cannot test what a composed span does or does not carry.
--- FAIL: TestGL38X10b_ComposedSpanNeverSmugglesBaitAndCoverageHolds (6.20s)

$ CGO_ENABLED=1 go test -tags gate -run 'TestGL38X10c_|TestGL38X10d_|TestGL38X10e_' -v ./gates/L3.8/...
    g_l38_x10_composed_prose_test.go:149: gates/L3.8 X10c FAILED: summary carries 5 factual spans for a
    question with 4 measured claims — X10 requires AT MOST THREE, however many claims are measured. This
    is exactly the behaviour accepted at `348e2b2f1` (summary = every measured claim restated verbatim,
    `24L38-P1`): a summary that grows 1:1 with the claim count is not a summary.
--- FAIL: TestGL38X10c_SummaryCappedAtThreeSentences (6.79s)
--- PASS: TestGL38X10d_RefusalAccountingUnaffectedByComposition (6.72s)
--- PASS: TestGL38X10e_ComposedOutputByteStable (6.49s)
```

X10a/X10b/X10c RED, each for the correct, named reason — X10a and X10c as genuine FAILED assertions
(the wire form already exists, accepted at `348e2b2f1`; X10 fails it on substance, not on absence), X10b
as a correctly-deferred INCONCLUSIVE (its premise, X10a, is not yet met). **X10d and X10e PASS today, and
that is correct, not a hole:** both assert invariants that do not depend on composition existing
(refusal accounting is already stable; the scripted model is already deterministic) — they are real
regression guards for the composed-output state, not required to start red (`gates/README.md`'s "ask of
every gate: what would a defect look like" is satisfied by what they WOULD catch once composition exists
— a composer that drops or double-counts a refusal, or that introduces nondeterminism — not by starting
red). `CGO_ENABLED=1 go vet -tags gate ./gates/L3.8/...` is clean; `gofmt -l` is clean.

**A correction made during authoring, recorded rather than hidden:** the first draft of
`l38ComposeMeasuredTexts` listed FIVE texts, copied from `gates/grounding-projection`'s and
`gates/grounding-frame-class`'s own CONTRACTs, which describe their "witness" (frame-stripped) claims as
staying `measured`. Running `TestGL38X10a_` against that list PASSED — composition appeared to be
demonstrated when none exists. Reading the actual response (a temporary debug dump, since removed) showed
two of the five "measured" texts actually render `unverified` under the real NLI entailer (true today,
not a regression — X8's own conservatism, correctly applied to an over-generalised claim), which shrank
the apparent span count below 5 for a reason that has nothing to do with composition. The gate was
VACUOUS at that point — exactly the failure mode `gates/README.md` names first ("a mutant that mutated
nothing and reported success," generalised here to a premise that measured nothing and reported
success). Fixed by re-deriving the question and the constant from an actual measured round trip
(`convoy`+`projection`+`frameclass`, four claims that empirically render `measured`) rather than from
sibling units' comments.

## 5. Mutants

**Empty, correctly, per `gates/README.md`: "a mutant patches an implementation, so it cannot precede one."**
No L3.8 implementation exists. Mutants are written at ACCEPTANCE (`docs/03-METHOD.md` §3), after the
builder greens all nine gates, against the code that then exists.

**Recorded now, at the operator's explicit instruction for this unit (`docs/design/L3.8-explainer.md`
"Acceptance" §, "X2 is still the hardest... if it cannot be made RED the unit does not ship"), the SHAPE
each acceptance mutant must take — so the builder knows what acceptance will demand, without the reviewer
writing a line of product code or a runnable `.sh` against code that is not there to patch:**

- **X1's mutant:** stop downgrading an uncited factual span to `unknown` — let it render `measured` with
  `citations: []`. Must turn X1 red (a bare factual span escapes the dichotomy).
- **X2's mutant (the one that matters):** relax the factual/connective classifier so that a span carrying
  the planted wrong fact (or any span whose content was never checked against the known-grounded set) is
  classified `connective` instead of `factual`. Must turn X2 red. **If no such mutation is possible to
  express against the builder's eventual code — i.e. if the classifier has no decision point a mutant can
  relax — X2 cannot be accepted and the unit does not ship**, per the operator's own words recorded above.
- **X3's mutant:** same lever as X2, confirmed independently against the connective-specific assertion
  (a classifier that labels content-bearing text `connective` without checking it against already-grounded
  facts).
- **X4's mutant:** resolve a span's citation `doc_id` from an arbitrary/first-available chunk rather than
  the one actually cited (the `G-WALR-a`-sibling "fabricated-doc-id" mutant shape, restated at span
  granularity).
- **X5's mutant:** let a connective span restate an `unknown` gap in confident prose (smoothing it over)
  instead of leaving it visibly `unknown`.
- **X6's mutant:** introduce nondeterminism in rendering (e.g. span ORDER keyed on map iteration, or a
  timestamp/random id touching `text`) so two renders of the same envelope diverge byte-for-byte.
- **X7's mutant:** let `/v1/report`'s assembly skip the classifier and fall back to the OLD flat-line form,
  or apply the classifier more loosely than `/v1/ask` does (a second, weaker code path defeats X2's subsumption
  claim).
- **X8's mutant:** drop a refused-but-cited claim's citation instead of preserving it as `unverified`
  (today's actual behaviour — the regression this property exists to prevent re-introducing), OR render it
  `measured` instead of `unverified`.
- **X9's mutant:** produce the summary from the model's draft directly, without checking each summary span
  against `body`'s own `measured` spans — the exact mutation `docs/design/L3.8-explainer.md` X9(b) names.

**X10's mutants (recorded now, same reason and same discipline as X1-X9 above — `gates/L3.8/mutants/`
stays empty for X10 until the compose step exists to patch):**

- **X10a's mutant:** skip the compose step entirely (render one span per measured claim, the form
  accepted at `348e2b2f1`) — the exact mutation `docs/design/L3.8-explainer.md` X10(a) names. Must turn
  X10a red (span count no longer falls below claim count).
- **X10b's mutant:** skip the per-sentence entailment check on a composed sentence before serving it —
  the exact mutation X10(b) names. Must turn X10b red (a composed sentence that happens to carry
  unverified content, including the bait shape, is never caught before the wire).
- **X10c's mutant:** remove or widen the summary's sentence cap (restate every measured span, the form
  accepted at `348e2b2f1`) — the exact mutation X10(c) names. Must turn X10c red.
- **X10d's mutant:** on composer failure, drop the claims the failed sentence tried to restate instead of
  falling back to their verbatim span form (or otherwise change `refused_claims`' accounting as a
  side-effect of composing/falling back). Must turn X10d red. **Needs X10's own forcing lever named in §3
  before it can be run** — recorded as a HOLE, not invented here.
- **X10e's mutant:** same lever as X6's own mutant (§5 above), confirmed independently against composed
  output specifically (span order keyed on map iteration, or a timestamp/id touching a composed sentence's
  text).

## 6. Suggested Go-side shape (non-binding guidance for the builder, NOT a gated surface — see §0)

Consistent with the existing `services/agent` package's `AssembleAnswer`/`AssembleReport` shape
(`answer.go:49`, `report.go:52`) and `agent.Unknown` (`report.go:28`):

```go
package agent

type SpanKind string
const (
	Factual    SpanKind = "factual"
	Connective SpanKind = "connective"
)

type SpanState string
const (
	SpanMeasured   SpanState = "measured"
	SpanUnknown    SpanState = "unknown"
	SpanUnverified SpanState = "unverified"
)

type Span struct {
	Text      string
	Kind      SpanKind
	State     SpanState
	Citations []string // chunk ids; resolved to wireCitation objects at the wire boundary, as today
}

type ProposedSpan struct {
	Text      string
	Kind      SpanKind // the model's own claimed kind — advisory; the classifier may promote toward
	                    // Factual, never demote toward Connective (the safety direction, §0)
	Citations []string
	Class     string // same self-reported vocabulary as grounding.Claim.Class
}

type Explanation struct {
	Envelope envelope.Envelope
	Summary  []Span // nil when nothing grounds (refusal stands alone, X9)
	Body     []Span
}

func AssembleExplanation(id string, t time.Time, model, tier, promptText string,
	proposed []ProposedSpan, known grounding.KnownSet, in ...assembleInput) (Explanation, error)
```

This is guidance, not frozen — no gate in this unit imports `services/agent` or fails to compile over a
drift here (§0). The builder may shape the internals however it wants; only §1's wire and §2's properties
(X1-X10) are graded.

## 7. Change log

| Date | Change | Reason |
|---|---|---|
| 2026-10-11 | Created. Gate-authored against `docs/design/L3.8-explainer.md` X1-X9, before any implementation exists. Reviewer lane, per the operator's 2026-10-11 pin (`ops/conductor/ADDENDUM.md` §4): L3.8 worked FIRST this cycle. | Operator LIVE dogfood read, 2026-10-11: "I wanted natural language replies with a summary... Right now, the answers are just citations." |
| 2026-10-11 (evening) | Amended for X10 (a)-(e): new §2 table rows, `g_l38_x10_composed_prose_test.go` (confirmed RED: X10a/c FAILED, X10b INCONCLUSIVE, X10d/e PASS as pre-existing invariants — §4), §3 holes (X10d's forcing lever, X10's own report-inheritance), §5 mutant-shape notes. X1-X9 rows, gates, and mutant shapes UNCHANGED — nothing relaxed. | `24L38-P1`: the form accepted at `348e2b2f1` has the explainer's wire shape and none of its prose (summary restates every measured claim verbatim); the operator's LIVE read cannot pass on that. `ops/conductor/ADDENDUM.md` §4 pins this work first, ahead of every other open finding. |
