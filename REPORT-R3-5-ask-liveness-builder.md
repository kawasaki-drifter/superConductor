# REPORT — `R3-5` part (a), `gates/ask-liveness` (`G-LIVE-a`)

## What I built

`REVIEW-r277` gated `R3-5` part (a): the SSE wire went silent for the whole drafting stage (37–97s
measured on the real appliance), with nothing to show the appliance was still working. `CONTRACT.md` §1
named the property (a `liveness` event, empty payload, at most a 5-second gap) and §2 named one owed
fixture behaviour, without prescribing a mechanism for either.

**`cmd/scd/verbs.go`:**

- `withLiveness[T any](sw *sseWriter, work func() (T, error)) (T, error)` — runs `work` on its own
  goroutine, ticking every 3s (comfortable margin under the 5s bound; `⌈11/5⌉−1=2` events are required
  over the fixture's 11s delay, 3s ticks give 3) and emitting `sw.event("liveness", struct{}{})`
  (marshals to the required `{}`) until `work` returns. No ctx-based early exit in the helper itself —
  `work` is expected to honor ctx on its own (both the real agent loop and the gate fixture's scripted
  delay do), so a cancelled request's `work()` returns promptly and the next `select` sees it.
- `draftResult` — packs `draftOrRefuseEmptyDraft`'s two return values (`claims`, `refused`) into one
  value so the single-return-type `withLiveness` can wrap it without a second generic parameter.
- Wired at the SHARED layer: both `streamAnswer`'s and `streamReport`'s
  `draftOrRefuseEmptyDraft(func() (...) {...})` call are now wrapped in `withLiveness`, not duplicated
  per verb — CONTRACT.md §0 names this as the right layer, and H-LIVE-1 warns explicitly against a
  report-only regression if built the other way.

**`cmd/scd/verbs_gate.go`:**

- `scriptedModel.Turn`'s discarded `context.Context` param is now named and used. When
  `gateAskedAbout(msgs, "glacial")`, it sleeps 11s via `select` on `time.After`/`ctx.Done()` (honoring
  cancellation, returning `ctx.Err()` early if cancelled) before falling through to build the SAME
  unconditional claim set every other question gets — "glacial" changes WHEN the claim arrives, never
  WHAT is claimed, per CONTRACT §2's own wording. Checked at authoring time: no other
  `gateAskedAbout`/`gateThreadAskedAbout` call in the file uses "glacial".

## Gates' state

```
go test -tags gate -run TestGLIVEa -v ./gates/ask-liveness/
--- PASS: TestGLIVEa_LivenessDuringDraftingStage (17.40s)
PASS
```

(Same clone-boots-HEAD shape `gates/worthalook-resolve` and `gates/library-scoped-reads` already taught:
the first run against the uncommitted tree failed — correctly, since the fix didn't exist on HEAD yet —
committing first and re-running is what turned it green.)

**Build + integrity:**

```
CGO_ENABLED=1 go build ./...                                        # clean
CGO_ENABLED=1 go build -tags gate ./...                              # clean
CGO_ENABLED=1 go vet ./...                                            # clean
sh scripts/citations.sh --check                                     # violations=0 (cited=434)
sh scripts/lineage.sh --check                                        # violations=0 (files=423)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   # ok
```

## A pre-existing failure I investigated and ruled out

A broader regression sweep (`gates/worthalook-resolve`, `gates/verbs-substance`, `gates/L3.7`,
`gates/record-wiring`) turned up `gates/verbs-substance`'s `G-VSUB-a` FAILing. I did not assume it was
mine and did not assume it was unrelated — I traced it: `servedOnly` (`cmd/scd/verbs.go`, B7,
2026-09-10) filters the wire's `Claims[]` to `class=="measured"` only, by design, well before this
session. `G-VSUB-a` still asserts the served array contains an `ungrounded` claim, which `servedOnly`
now always strips. Confirmed this has nothing to do with `withLiveness` or the "glacial" fixture
(`gates/verbs-substance`'s question, "gate substance probe", never matches `gateAskedAbout(msgs,
"glacial")`, and neither change touches claim classing or `servedOnly`). Then confirmed it is already
filed: `OPEN-FINDINGS.md` `24CONF-P40` (HIGH, conformance auditor, 2026-10-13) already names `G-VSUB-a`
as the fourth arm of this exact `servedOnly`/B7 collision (alongside `G-PRJ-w`/`G-PRJ-a`/`G-FRC-w`),
already bound to `D-30`'s routing. Left untouched — `gates/` is reviewer-owned and this row is already
OPEN, reviewer lane.

## HOLES

All already named in `CONTRACT.md` §4 — re-stating, not closing:

1. **H-LIVE-1 — `/v1/report` inherits the identical shape.** Mitigated by construction here (the shared
   `withLiveness` wrapper covers both `streamAnswer` and `streamReport`), but not self-certified — the
   reviewer's mutant pass names a report-only-strip mutant that must stay GREEN (§5 "report-only").
2. **H-LIVE-2 — `24PERF-P1`'s attribution-stage latency is untouched.** `withLiveness` only wraps the
   drafting call; the attribution stage (`e.attribute`) is not wrapped, matching the CONTRACT's own
   scope.
3. **H-LIVE-3 — client rendering of the `liveness` event is not gated.** SwiftUI, LIVE obligation,
   unchanged by this round.

## Mutant pass owed, not written

Per `CONTRACT.md` §5: `drop-the-ticker`, `single-shot-heartbeat`, `leak-a-field`, and the `report-only`
cross-check are reviewer-lane work at acceptance. Nothing here is self-certified.

## Nothing in CONTRACT disputed

§0–§3 matched the finding cleanly; no mechanism was prescribed and `withLiveness` plus the scripted
delay are the only pieces the gate's own observable wire behaviour required.
