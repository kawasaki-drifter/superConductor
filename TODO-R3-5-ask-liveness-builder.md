# TODO — `R3-5` part (a), builder (`gates/ask-liveness`, `G-LIVE-a`)

## PHASE 1 — gap analysis

`G-LIVE-a` (REVIEW-r277) is RED, INCONCLUSIVE at authoring for the honest double reason CONTRACT.md §2
names: neither the scripted-fixture delay nor any liveness mechanism exists yet. Two owed pieces:

1. **Fixture delay (CONTRACT §2):** `scriptedModel.Turn` (`cmd/scd/verbs_gate.go`, `-tags gate` only)
   must sleep 11s, honoring `ctx` cancellation, when `gateAskedAbout(msgs, "glacial")` — before returning
   its normal unconditional claim set. Does not touch any other gate's question space (checked: no other
   `gateAskedAbout`/`gateThreadAskedAbout` call uses "glacial").
2. **Real liveness mechanism (CONTRACT §1/§3):** while the drafting call (`(*verbEngine).run`, wrapped by
   `draftOrRefuseEmptyDraft`) is in flight, emit a content-free `event: liveness\ndata: {}\n\n` on the SSE
   stream often enough that no gap between consecutive events exceeds 5s. No shape/interval/mechanism is
   prescribed (CONTRACT §1) — my call.

**Design (not prescribed, mine to choose):** a generic `withLiveness[T any](sw *sseWriter, work func()
(T, error)) (T, error)` run at the SHARED layer both `streamAnswer` and `streamReport` call through
(CONTRACT §0: "a mechanism built at the right layer... would cover both"; H-LIVE-1 explicitly warns
against a report-only regression if duplicated per-verb). Runs `work` in a goroutine, ticks every 3s
(comfortably under the 5s bound, and `ceil(11/5)-1=2` events are required — 3s ticks yield 3 over an 11s
delay, margin against scheduling jitter) emitting `sw.event("liveness", struct{}{})` (marshals to the
required `{}`) until `work` completes. No ctx-based early-exit needed in the helper itself: the
underlying model call already must honor ctx (CONTRACT §2's own wording), so a cancelled request's
`work()` returns promptly on its own.

**Where to wrap:** around the `draftOrRefuseEmptyDraft(func() (...) { return e.run(...) })` closure's
OUTER call in both `streamAnswer` and `streamReport` — wrapping `e.run` alone would reset the heartbeat
mid-retry in a way that's harder to reason about than wrapping the whole bounded-retry attempt once; CONTRACT
doesn't care either way since it only measures the single, non-retried fixture question.

## PHASE 2 — build

1. `cmd/scd/verbs_gate.go`: name the discarded ctx param in `scriptedModel.Turn`, add the "glacial" sleep
   branch right after the `composeReply` early return (compose calls never carry "glacial" by construction)
   and before the claim set is built.
2. `cmd/scd/verbs.go`: add `withLiveness[T any]` near `sseWriter`. Wrap `streamAnswer`'s and
   `streamReport`'s `draftOrRefuseEmptyDraft(...)` call with it.
3. Run `G-LIVE-a` — expect precondition to pass (gap >= 8s) and the property to hold (>=2 liveness
   events, every gap <= 5s, every liveness payload `{}`).

## STATUS

- `CGO_ENABLED=1 go build ./...` and `-tags gate` — both clean.
- `sh scripts/citations.sh --check` — violations=0.
- `sh scripts/lineage.sh --check` — violations=0.
- `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` — ok.
- `go test -tags gate -run TestGLIVEa -v ./gates/ask-liveness/` — GREEN after committing (`f36a4f745`):
  `TestGLIVEa_LivenessDuringDraftingStage` PASS (17.40s). Unit done; mutant pass (CONTRACT.md §5) is
  reviewer-lane.
- Regression sweep: `gates/worthalook-resolve`, `gates/L3.7`, `gates/record-wiring` all green.
  `gates/verbs-substance`'s `G-VSUB-a` fails, but investigated and confirmed PRE-EXISTING and already
  filed (`OPEN-FINDINGS.md` `24CONF-P40`, filed by the conformance auditor 2026-10-13, before this
  session touched anything) — `servedOnly` (B7, 2026-09-10) strips non-`measured` claims from the wire's
  `Claims[]` array by design, and `G-VSUB-a` still asserts the array must contain an `ungrounded` entry.
  Confirmed unrelated to this unit: `withLiveness`/the "glacial" fixture touch neither `servedOnly` nor
  claim classing, and the question used ("gate substance probe") never matches `gateAskedAbout(msgs,
  "glacial")`. Not fixed here — `gates/` is reviewer-owned and `24CONF-P40` already routes it.

## HOLES

None new beyond CONTRACT §4's own named H-LIVE-1/2/3 (report-path regression risk — mitigated by building
at the shared layer, but still named as the mutant pass's own check, not something I certify myself;
24PERF-P1's attribution stage; client rendering).
