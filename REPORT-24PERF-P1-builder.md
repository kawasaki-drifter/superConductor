# REPORT — `24PERF-P1` / `gates/perf-entail-sharing` (builder)

## What I built

`gates/perf-entail-sharing`'s CONTRACT (authored r296, `b600446b9`) names one joint of `24PERF-P1`:
`cmd/scd/attribute.go`'s stage-1 argmax scoring and `services/agent/backing.go`'s stage-2 citation veto
independently ask the entailment backend the identical `(premise, claim)` question for a claim's
surviving citation. The mechanism was left to the builder (CONTRACT.md's own Holes section).

- **`services/agent/backing.go`**: added `ClaimHash` (the frozen `sha256(claim)[:8]` fingerprint,
  single-sourced so the two trace lines can never drift apart on what "the same claim" hashes to — the
  same two-independent-readers failure shape `backs()`'s own doc comment already names at the 207/350
  stage-1/stage-2 disagreement one level up). Added `AttributionVerdict`/`AttributionVerdicts`, a new
  optional `assembleInput` carrying every stage-1 verdict for an ask. `splitInputs` now seeds
  `backing.memo` from them, keyed on premise TEXT exactly as `backs()` itself keys its memo, BEFORE
  `backs()` is ever called — fail-closed (a verdict for a chunk the ask's `Backing` doesn't carry seeds
  nothing). `backs()` gained the required unconditional `backing-verdict-trace chunk=%s claim_hash=%s
  cache_hit=%v` line on every return path.
- **`cmd/scd/attribute.go`**: `scoreCandidates` now also returns one `agent.AttributionVerdict` per
  scored candidate. `Backed = score >= grounding.CalibratedThreshold` — exactly the invariant
  `api/grounding/support.go` already documents and relies on (`ChunkBacksClaim(t,c) ==
  ChunkEntailmentScore(t,c) >= Threshold`), so this is a reuse of a score already paid for, not a new or
  looser check, and it cannot disagree with what `backs()` would have computed fresh for the same
  `(primary, fallback, docID, claim)` inputs. Added `claim_hash=%s` to both branches of the existing
  `attribution-candidate-trace` line (CONTRACT's "required instrumentation" §1). `attributeByArgmax` and
  `attribute()` thread the verdicts up to the caller.
- **`cmd/scd/verbs.go`**: `/v1/ask`'s call site threads `attributionVerdicts` into `agent.AssembleAnswer`
  as an extra option. `/v1/report`'s `AssembleReport` call site discards the second return value
  explicitly, with a comment — that sibling joint is a separate, ungated defect per CONTRACT.md's own
  Holes, not fixed here.

## Gates' state

```
CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestGPERFShare ./gates/perf-entail-sharing/...
--- PASS: TestGPERFShare (2.44s)
PASS
```

All three assertions (`G-PERF-instrumented`, `G-PERF-share`, `G-PERF-verdict`) pass in one test. No
mutants exist yet — the reviewer writes those at acceptance, per this role's standing rule.

## Commands run

```
CGO_ENABLED=1 go build ./...                                                          # clean
CGO_ENABLED=1 go vet -tags gate ./...                                                 # clean
CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestGPERFShare ./gates/perf-entail-sharing/...  # PASS
CGO_ENABLED=1 go test ./cmd/scd/... ./services/agent/... \
    -skip TestDrive_Compute_TheGeneratedCodeNoLongerLandsInTMPDIR                     # ok
sh scripts/citations.sh --check                                                       # violations=0
sh scripts/lineage.sh --check                                                         # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/                     # ok
gofmt -l services/agent/backing.go cmd/scd/attribute.go cmd/scd/verbs.go \
    cmd/scd/attribute_test.go cmd/scd/attribute_absence_test.go \
    cmd/scd/attribute_redaction_echo_test.go cmd/scd/attribution_tier_trace_test.go    # clean
```

Also ran the sibling-fixture regression sweep (same fixture corpus other accepted gates use), since
CONTRACT.md claims "zero risk to any other accepted gate's own assumptions about that fixture":

```
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/perf-entail-sharing/... ./gates/worthalook-resolve/... \
    ./gates/grounding-veto-coverage/... ./gates/L3.8/...
ok   gates/perf-entail-sharing
ok   gates/worthalook-resolve
FAIL gates/grounding-veto-coverage   (G-VCV-w)
FAIL gates/L3.8                      (X10d, X10i)
```

Both failures are **pre-existing, already-filed, operator-adjudicated** and unrelated to this change —
confirmed by reading, not assumed:

- `G-VCV-w` is `D-37`/`D-40`'s own known-RED state (`ops/conductor/DECISIONS-LOG.md`): "`G-VCV-w` ... stays
  honestly RED until [the reframe] lands — not re-scoped, not silently marked blocked." `D-40`'s reframe is
  staged but not yet applied by the operator.
- `gates/L3.8` X10d/X10i are `24GROUND-P47` (`OPEN-FINDINGS.md`), filed 2026-10-12, bisected by the
  operator's own session hand to commit `5a80379bd` (the `24GROUND-P41` hoist) — "Neither r258 ... nor
  r260 ... re-ran `gates/L3.8`; the commit-time tripwire's deterministic subset does not include it." My
  diff touches neither `verbs_gate.go` (the fixture claim source) nor any guard in `api/grounding`, and I
  did not touch `cmd/scd/compose.go`.

No change needed on my part for either; both are already the reviewer's/operator's queue items.

`TestDrive_Compute_TheGeneratedCodeNoLongerLandsInTMPDIR` failed once on an unrelated run and passed
clean on re-run — this is the already-filed `24TEST-P1` (LOW, shared `$TMPDIR` pollution from another
process on the box), confirmed by `git diff --stat` touching nothing near `compute.go`/`sandbox`.

## HOLES

- **The composed-sentence veto's own sharing (`services/agent/compose.go`'s `composedSentenceVerified`)
  is NOT wired to this mechanism** — CONTRACT.md's own Hole, confirmed unreachable under `-tags gate`
  with no scripted composer. `composedSentenceVerified` already receives the SAME `backing` struct
  `keptCitations` used within one `AssembleAnswer` call, so it inherits the seeded memo automatically
  whenever it does run — reasoned from the shared struct, not independently measured (CONTRACT.md's own
  "likely, not measured").
- **`/v1/report`'s `AssembleReport` call site has the identical stage-1/stage-2 gap and is explicitly NOT
  fixed here** — `e.attribute`'s second return value is discarded there on purpose. A sibling unit, if
  pursued.
- **The second `scoreCandidates` call inside `attributeByArgmax`** (the tier2 fire-rate/flip diffing over
  EXCLUDED candidates, behind `SC_ATTRIBUTION_SECTION_SCOPE_CHALLENGER`, unset in every real deployment)
  does not feed its own verdicts into the shared cache. Those candidates ARE genuinely scored (paid for
  already) but the result is discarded exactly as before this unit — could be wired for marginally more
  cache hits when that challenger is active; left alone since it is an unmeasured, zero-reach-today path
  and CONTRACT.md does not ask for it.
- Premise windowing, specialist-side batching, and the composed-sentence veto's own measurement remain
  explicitly out of scope (CONTRACT.md) — `24PERF-P1`'s `OPEN-FINDINGS.md` row stays OPEN after this
  unit's eventual acceptance.

## On CONTRACT.md / GATES.md

Nothing I believe is wrong. The CONTRACT's own invariant citation (`ChunkBacksClaim(t,c) ==
ChunkEntailmentScore(t,c) >= Threshold`, `api/grounding/support.go`) was load-bearing for the mechanism I
chose and held up under direct reading of `ChunkBacksClaimWithFallbackDocScopedReason` — it literally
calls the same score function and thresholds it the same way stage 1 does, so the design the Holes
section invited ("stage 1 returning its scores for the assembler to pre-seed `backing.memo` with before
`keptCitations` runs") was buildable exactly as suggested with no correction needed.

## Next

Gate green; the mutant pass is the reviewer's. `gates/ingest-nested-corpus` (`24INGEST-P7`, gated r297)
is the other builder-actionable RED unit this round, and per `ops/conductor/ADDENDUM.md`'s pinned order
`24PERF-P1` came first — stopping here per this role's own discipline (one unit, then report and stop).
