# Phase B — B6 SHIPS: the progress lane (server side)

Per `ops/CAMPAIGN-2026-09-10.md` B6 (and the operator feature ruling amendment in
`ops/DEPLOY-WINDOW-RECORD-2026-09-10.md`): "a progress lane on the wire: admitted chunks streamed as
citation-shaped objects + text, stage events, per-claim adjudication status/scores, guard verdicts.
Provenance and adjudication only — draft tokens, think text, and refused-claim text stay off the wire."

## What shipped

`cmd/scd/verbs.go`, both `streamAnswer` and `streamReport`, share one implementation
(`emitProgressLane`) so the two verbs cannot drift on what either exclusion means:

- **`stage` events** — `{"stage":"retrieved"|"drafted"|"attributed"}`. Carry no claim/corpus content at
  all, so they emit progressively, at their natural point in the pipeline (before the screen gate) —
  unlike the events below, which wait behind it.
- **`source` events** — one per POST-ATTRIBUTION admitted chunk (the `wireCitation` shape from B2, plus
  the chunk's own `text`): only chunks that actually back at least one of the FINAL, post-grounding claims
  — computed from `ans.Claims`'/`rep.Lines`' own citation sets, not the wider `admitted` (screened-and-
  retrieved) set the funnel produced. A chunk the model never ended up citing is not "consulted" in the
  operator-facing sense; it is funnel noise the answer discarded on its own.
- **`adjudication` events** — one per claim/line: `class` and `citations` always; `text` **only** when
  `class != ungrounded`. This is B1's anti-laundering rule restated at claim granularity: a refused
  claim's drafted words (attacker-shaped text included — pinned in the test below) never cross this
  channel either, matching B6's own EXCLUDED list verbatim. On the report verb this also covers an
  UNKNOWN line automatically — AssembleReport's Class for an ungroundable line is the same `ungrounded`
  the answer path uses, so no report-specific casing was needed.
- **`guard` event** — the content guard's verdict on the SERVED (non-blocked) path: `screening` depth,
  `flagged` (`len(Categories) > 0`), `categories`. The existing `screened` event already covers the block
  case; this is what an operator sees when the answer passed, including a flagged-but-not-blocked pass.

**Ordering, unchanged from B1/B3's stated invariant**: `assemble -> screen -> RECORD -> progress lane ->
terminal result`. The source/adjudication/guard events are emitted AFTER the same screen+record gate
`result` already waits behind — a blocked answer still emits `screened` and **nothing else**, verified
below (not just asserted).

## Confirmed GREEN

New pinned test, same fixture composition as B1/B3: `cmd/scd/wire_v2_b6_progress_lane_test.go`,
`TestWireV2_B6_ProgressLane`, three properties against scriptedModel's unconditional 4-claim proposal:

1. Exactly one `source` event (`fixture-known-1`, the only chunk any claim actually cites) — the
   corpus-absent id and the two guard-screened injection chunks (never admitted to the known-set at all)
   do not appear.
2. 4 `adjudication` events; exactly 1 carries `Text` (the grounded claim); the 3 ungrounded ones —
   including the two attacker-shaped claims — carry `class`/`citations` only, never their text.
3. Exactly one `guard` event.

```
CGO_ENABLED=1 go build ./...                                                                # clean
CGO_ENABLED=1 go test -tags gate -count=1 -run TestWireV2_B6_ProgressLane -v ./cmd/scd/     # PASS, all 3 properties
CGO_ENABLED=1 go test -tags gate -count=1 -run TestWireV2_VerifiedClaimsOnly_TokenEventDeleted ./cmd/scd/  # still PASS
CGO_ENABLED=1 go test -tags gate -count=1 -run TestWireV2_B3_PartialityDeclaration ./cmd/scd/              # still PASS
sh scripts/citations.sh --check                                                             # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/                          # ok
CGO_ENABLED=1 go test -tags gate -count=1 -run "TestGGOWireA|B|C|D|E|F|H|I" -v ./gates/guard-output/...
    all 8 PASS — including the four BLOCK/leak cases (B, F, H) and the served-safe cases (A, C, D, E),
    confirming the progress lane adds nothing to the blocked path and nothing unscreened to the served one
xcodebuild -project superConductor.xcodeproj -scheme superConductor -configuration Release
    ** BUILD SUCCEEDED ** (Go-only change; Swift untouched this step, verified it still links)
```

Spot-checked the already-tracked gate tranche (`guard-output`, `verbs-substance`, `compute`) post-change:
identical failures to the B1/B2/B3 baseline (the two known B1 REDs plus the pre-existing, unrelated
`GVSUBb_grounded_survives` flake), nothing new from B6's additive event types.

## App side — deliberately not done here

B6's own directive line names the app-side half: "UI renders progress (sources consulted) distinct from
answer (claims asserted); rifle question is the drill check." Not built in this pass — this is genuine new
SwiftUI surface (consuming `stage`/`source`/`adjudication`/`guard` events live, rendering a
sources-consulted panel distinct from the claims list), not a decode-struct correctness fix the way B2/B3's
minimal Swift changes were. Per the directive's own standing allowance ("a mid-flight checkpoint to split
the app-side rendering into its own session is legitimate if stated"), this is that checkpoint, stated
explicitly: the wire is ready (all four event types, pinned and green); the rendering is not.

## Next

B4 — wire version bump + contract doc, answer-neutrality assertion, honest latency numbers. This is the
consolidating step for the whole wire-v2 pass (B1/B2/B3-partial/B6), not a fifth independent shape change.
