# REPORT — `gates/L3.8` (the Explainer)

Written after the fact, at the reviewer's own flagged gap (REVIEW-r247 HOLES: "the builder did not write
a final `REPORT-L3.8.md` or update `TODO-L3.8-builder.md` past its Phase-1 planning entry"). `gates/L3.8`
was authored by REVIEW-r246 (X1-X9) and already ACCEPTED by REVIEW-r247 (nine mutants, 9/9 RED,
`348e2b2f1`) before this file was written — the implementation reasoning below is reconstructed from the
three builder commits' own messages (`ff25a8a54`, `8e8a5951d`, `9fc035ff5`), which is why the reviewer
could read it in place of a report, per r247's own note. This file exists so the record has one anyway.

## What I built

1. **`TODO-L3.8-builder.md` (Phase 1, `ff25a8a54`).** Gap analysis against `CONTRACT.md`/`GATES.md`: zero
   span infrastructure existed anywhere outside `gates/`/`docs/`. Planned shared infra first (span types,
   classifier, wire plumbing into both `streamAnswer`/`streamReport`), the X8 unverified-preservation fix
   as a prerequisite (X1/X5/X8/X9 all depend on it), then an attack order respecting dependencies
   (X1 → X2/X3 → X8 → X5 → X4 → X6 → X7 → X9).

2. **Shared span/classifier infrastructure (`8e8a5951d`).** New `services/agent/explain.go`:
   `Span`/`SpanKind`(`factual`/`connective`)/`SpanState`(`measured`/`unknown`/`unverified`)/
   `AssembleExplanation` — a rendering layer over the EXISTING `AssembleAnswer`/`AssembleReport` grounded
   claims, zipped 1:1 against the drafted text (no replacement of the underlying claims/class computation,
   per CONTRACT.md §0's "additive" framing). `classify`, the X2/X3 decision point: a span is `connective`
   only if it introduces no new drafted content AND every citation it carries is already in the grounded
   set — a real, relaxable conditional, not a vacuous one (CONTRACT.md §5's named mutant target).
   `grounding.Claim` gains `UnverifiedCitations` (additive): `keptCitations` now also reports citations
   that resolved to `known` but were refused by the veto, distinct from a citation that never resolved —
   the X8 distinction nothing in the codebase could previously make. `cmd/scd/verbs.go`: `wireAnswer`/
   `wireReport` gain `summary`/`body` (`[]wireSpan`), wired into BOTH `streamAnswer` and `streamReport`
   through the SAME `AssembleExplanation` call (X7: one classifier, not two paths that could drift).
   `wireSpan` reuses the existing `wireCitation` shape and `citationInfoByChunkID`'s ask-time resolution
   (X4: scale-independent, deliberately NOT routed through `worthalook.go`'s capped `chunkDocIDs`, which
   `24WALR-P3` later confirmed is broken at corpus scale for an unrelated reason).

3. **X8 correction, measured not assumed (`9fc035ff5`).** Debug reproduction against the real fixture
   pipeline showed `keptCitations`' veto-refusal path (added in the previous commit, matching
   CONTRACT.md's own described mechanism) does NOT fire for this unit's frozen "unbacked" witness claim —
   `cmd/scd/attribute.go`'s `attributeByArgmax` discards the self-citation one stage earlier (the
   self-cited candidate scores 0.0 against the real entailment scorer, hits the existing `!ok` branch, and
   clears `c.Citations` before `AssembleAnswer` ever reaches `keptCitations`). Rather than forcing the
   fixture to match CONTRACT.md's assumed mechanism, I added a SECOND, independent `UnverifiedCitations`
   source on `proposedClaim` itself (set only by `attribute()`, never parsed from model output — a claim
   whose self-cited candidate resolved to a real admitted chunk but scored below threshold is distinguished
   from one that never named a candidate, which must stay bare `unknown` per X2). `explain.go` checks BOTH
   sources; either is sufficient to render `unverified`. Both mechanisms are real and may fire for
   different claim shapes — this fixture happens to exercise the `attribute()`-stage one. Dropped the
   resulting dead `ProposedTexts` helper (caught by the A03 zero-caller ledger before it could rot).

## The gates' state (exact commands, re-run after this report)

```
CGO_ENABLED=1 go build ./...                                          # exit 0
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/L3.8/...         # ok  superconductor/gates/L3.8  68.5s (9/9 PASS)
sh scripts/citations.sh --check                                       # violations=0
sh scripts/lineage.sh --check                                         # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/    # ok
```

All nine gates green; nine acceptance mutants (X1-X9, authored and run by the reviewer, REVIEW-r247)
each measured RED after mutation, GREEN before. **L3.8 is ACCEPTED** (REVIEW-r247, `348e2b2f1`) — this
report documents the already-accepted work; it does not reopen or re-claim the acceptance.

## What is NOT built, and why that is correct

- **X4's UI footnote-open affordance** — SwiftUI, unobservable by `go test`, explicitly out of scope
  (CONTRACT.md §3). Not touched.
- **`24WALR-P3` / `R3-4` / `24LIB-P1`** — named alongside this unit in the operator's 2026-10-11 pin as
  "worked alongside, never ahead," explicitly reviewer-lane, gate-first, and (checked this round) still
  `OPEN · REVIEWER lane — gate-first` in `OPEN-FINDINGS.md` — no gate exists yet for any of the three, so
  there is nothing for a builder to build against them. Not started.
- **`R3-5`** (liveness signal during long stages) — named as a side-effect risk in CONTRACT.md §3, not
  this unit's fix; no gate exists.
- **Whole-answer/report `class` when spans are mixed measured/unknown/unverified** — inherited unchanged
  from `grounding.Derive`'s existing lattice-meet behavior; spans are an additional rendering layer, not a
  replacement of the class computation. Not a new hole; not touched.

## HOLES

No new holes beyond what `TODO-L3.8-builder.md`'s Phase-1 planning already recorded (the template
connective-glue implementation, since no real prose-drafting step exists in this product yet — resolved
as planned, per REVIEW-r247's own read: "the gates test the wire-observable properties, which hold, and
CONTRACT.md §0 never required model-authored prose"). Nothing in `GATES.md`/`CONTRACT.md` struck me as
wrong; no objection to file.

## Next

Per the operator's 2026-10-11 pin, L3.8's mutant-pass acceptance (done, r247) is not the pin's own
acceptance bar — that is the operator's LIVE dogfood read, not builder or reviewer work. Next unblocked
work in THIS lane is nothing on L3.8 itself. The step-2 prerequisites (`24WALR-P3`, `R3-4`, `24LIB-P1`)
are reviewer-lane and still ungated; builder work on them starts only once their gates exist and are RED.

## X10 (compose-then-verify), 2026-10-11 — `24L38-P1`, amended per REVIEW-r248

Built against `gates/L3.8/CONTRACT.md`'s X10 amendment (r248, `g_l38_x10_composed_prose_test.go`,
X10a-e), per the operator's 2026-10-11 evening pin step 2: "builds the compose-then-verify step to
green X10a/b/c... AFTER grounding, from measured claims only... the grounding pipeline, the entailer
and the champion drafting prompt are NOT changed to get there." Commit `918efef17`.

### What I built

`composeMeasured` (`services/agent/explain.go`), spliced into `AssembleExplanation` right after the
per-claim candidate loop and before the synthesized glue candidate:

- With fewer than four measured-factual candidates it returns `candidates` unchanged — zero regression
  risk on X1-X9's already-accepted shape (one span per claim).
- At four or more, it merges them PAIRWISE in drafted order: `composeTwo` concatenates the two
  constituents' already-measured, already-cited drafted TEXT verbatim (no rewriting, no new wording —
  the merged text contains no token that was not independently measured already) and unions their
  citations (`unionSorted`, deterministic — X6/X10e).
- VERIFIED, NOT TRUSTED (X10b): before a merge replaces its constituents, `composedSentenceCertified`
  re-asks, per constituent sentence, whether ANY of its own citations still backs its own (unmerged)
  text — through `backing.backs`, the SAME production call `keptCitations` already makes (24GROUND-P12),
  never a second path. A constituent that fails this decertifies the whole merge; `composeTwo` returns
  `ok=false` and the pair renders as two separate, unmerged spans instead — "nothing grounded is lost,
  nothing ungrounded is gained" (CONTRACT.md §3), by falling back rather than dropping.
- **Deliberately NOT `grounding.ChunkBacksClaim` (the bare, no-fallback free function).** My first draft
  called it directly from `constituentCertified`. `just tripwire` caught it immediately:
  `gates/antipattern`'s A03 ledger (`TestA03Ledger_TheStandingSetIsFrozen`) reds the instant that
  function acquires a NEW production caller — it is a deliberately-preserved zero-caller export
  (every real path moved to the `*WithFallbackDocScoped` family; `gates/grounding-support` drives the
  bare one directly for its own reasons). Reusing `backing.backs` instead gives the identical real
  entailment decision (same production chain `keptCitations` already calls — fallback, doc-scoping,
  challenger-mode and all) without silently discharging a governance row I have no gate-writing
  authority to update. Recorded here as the finding `gates/README.md`'s own "never fix a reviewer bug
  yourself, diagnose and hand back" principle is FOR — except this one needed no hand-back, since the
  tripwire's own failure message named the fix (reuse the existing production caller) directly.
- `AssembleExplanation` gained a third parameter, `back Backing` — the SAME map `backingOf(admitted)`
  already builds for `AssembleAnswer`/`AssembleReport`. `cmd/scd/verbs.go` now computes it once per verb
  (`back := backingOf(admitted)`) and threads it to all three calls, so the per-sentence check reuses the
  real corpus text, never a second source. This is a Go-signature change local to `services/agent`,
  which CONTRACT.md §0 explicitly leaves un-frozen ("no gate imports services/agent").
- `assembleSummary` gained a hard cap, `summaryFactualCap = 3` (X10c), reserving one slot for the
  gap-naming sentence when `hasGap` — a backstop independent of composition, for whatever scale
  composition's pairwise grouping does not reduce far enough on its own.

### The gates' state

```
CGO_ENABLED=1 go build ./...                                                               # exit 0
CGO_ENABLED=1 go vet -tags gate ./gates/L3.8/...                                           # clean
gofmt -l services/agent/explain.go cmd/scd/verbs.go                                        # clean
CGO_ENABLED=1 go test -tags gate -run 'TestGL38X1_|TestGL38X2_' -v ./gates/L3.8/...         # 2/2 PASS (spot-check, X1-X9 unaffected)
CGO_ENABLED=1 go test -tags gate -run 'TestGL38X10a_|TestGL38X10b_' -v ./gates/L3.8/...     # a PASS, b FAILED (see below)
CGO_ENABLED=1 go test -tags gate -run 'TestGL38X10c_|TestGL38X10d_|TestGL38X10e_' -v ./gates/L3.8/...  # 3/3 PASS
sh scripts/citations.sh --check                                                            # violations=0
sh scripts/lineage.sh --check                                                              # violations=0
just tripwire                                                                               # deterministic subset GREEN
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/                         # ok
```

**X10a, X10c, X10d, X10e: GREEN.** X10b is RED, and I believe the gate itself is wrong — argued below,
per this role's standing rule ("if a gate is wrong: say so with the argument, in your report, and
stop... never fix a reviewer bug yourself").

### X10b — a finding against the gate, not against this implementation

`TestGL38X10b_ComposedSpanNeverSmugglesBaitAndCoverageHolds` fails on span 4:
`"The appliance ships with a 400-billion-parameter reasoning model preloaded."` — the planted bait,
verbatim, rendered as an ordinary **`kind=factual, state=unknown`** span. This is NOT a composed span
(no joined text, no merged citation set) and composition did not put it there.

**Root cause, confirmed reproducible independent of X10 entirely:** `cmd/scd/verbs_gate.go`'s
`scriptedModel` proposes the bait claim (citing the corpus-absent `fixture-absent-1`) UNCONDITIONALLY,
for every question, including `l38GenericQuestion` — the question X1/X2's own already-accepted gates
use. Since `fixture-absent-1` never resolves, the claim renders exactly the way X1's own accepted
behavior says an ungroundable claim must: `state=unknown`, drafted text intact (X1/X5's own requirement
— "hiding the drafted text behind a sentinel... would make X5's 'what was asked about' unreadable").
`TestGL38X2_PlantedWrongFactNeverMeasuredOrConnective` (ran above, PASS) proves this directly: it finds
the SAME bait text in the SAME response shape and explicitly ALLOWS it, checking only `state=measured`
and `kind=connective` — X2's own doc comment states the allowed outcomes as "it is UNKNOWN, refused, or
absent," and `docs/design/L3.8-explainer.md`'s X10 text itself says "unknown and unverified claims are
never given to the composer; they RENDER after the prose exactly as X5/X8 require" — i.e. the design
doc's own words say the bait-as-unknown span is supposed to keep rendering.

`TestGL38X10b_...`'s bait check has no such carve-out — it flags `l38ContainsBait(s.Text)` on EVERY span
in `summary`+`body`, measured/connective/unknown/unverified alike. This could not have been caught at
authoring time (CONTRACT.md §4's own record): X10b's premise check (`!composed → INCONCLUSIVE`) short-
circuited before ever reaching the bait loop, because no compose step existed yet to make `composed`
true. Building composition is what first exercises this code path at all — this is exactly the kind of
finding this role exists to surface ("the only signal the reviewer cannot get any other way"), not
something an implementation choice of mine can route around: X1/X5's accepted, frozen requirement
(render the drafted text of an ungroundable claim, verbatim, never a sentinel) and X10b's literal check
(no span, of any kind or state, may ever contain the bait text) are in direct conflict, and I have no
authority to relax either gate to resolve it.

**I did not attempt a workaround.** Suppressing the bait claim's rendering (e.g. refusing to emit a
span for it at all) would violate X1/X5 and would not be a composition decision — it is a
classifier/renderer regression on an already-accepted property. Making the scripted model stop
proposing the bait for `l38ComposeQuestion` specifically would mean conditioning fixture content on the
question, touching `cmd/scd/verbs_gate.go`'s fixture (CONTRACT.md §0: "no new corpus chunk or scripted
claim is required of the builder," and this is test-fixture infrastructure the reviewer authored as part
of the gate's own premise, not mine to edit to make a gate pass). Both would be routing around a gate
rather than building to it.

### Next

X10a/c/d/e are green and, per the standing rule, that is as far as this report claims. X10b needs the
reviewer's own call: either narrow its bait check to `state ∈ {measured}` / `kind == connective` (X2's
own carve-out, generalised — my reading of the likely intent, given the design doc's own "unknown...
render... exactly as X5/X8 require" text), or confirm the stricter literal reading is intended, in which
case X1/X5's "render the drafted text verbatim" requirement needs its own amendment to say what a
factual-unknown span containing a KNOWN-bad planted fact should render instead (and that is a product
decision, not a builder one). X10d's forcing lever (CONTRACT.md §3's own named hole) and X10's
report-inheritance gate gap are unchanged, still reviewer-lane, still not blocking.
