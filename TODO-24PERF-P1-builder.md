# TODO — `24PERF-P1` / `gates/perf-entail-sharing` (builder)

Gate authored r296 (`b600446b9`), RED by observation: `G-PERF-instrumented`, `G-PERF-share`,
`G-PERF-verdict`. Mechanism is explicitly left to the builder (CONTRACT.md's own Holes section).

## Done

- [x] `services/agent/backing.go`: added `ClaimHash` (single-sourced sha256[:8] fingerprint, shared
      by both trace lines so they can never drift apart), `AttributionVerdict`/`AttributionVerdicts`
      (new optional `assembleInput`), wired `splitInputs` to seed `backing.memo` from them BEFORE
      `backs()` is ever called (keyed on premise TEXT, matching `backs()`'s own memo key exactly —
      fail-closed when the chunk id isn't in the supplied `Backing`). Added the unconditional
      `backing-verdict-trace chunk=%s claim_hash=%s cache_hit=%v` line to every return path of `backs()`.
- [x] `cmd/scd/attribute.go`: `scoreCandidates` now also returns one `agent.AttributionVerdict` per
      scored candidate (`Backed = score >= grounding.CalibratedThreshold` — the exact invariant
      `api/grounding/support.go` already documents, `ChunkBacksClaim(t,c) == ChunkEntailmentScore(t,c)
      >= Threshold`, so this costs no extra entailer call and cannot disagree with what `backs()` would
      have computed fresh). Added `claim_hash=%s` to both branches of the existing
      `attribution-candidate-trace` line (CONTRACT's "required instrumentation" §1; not itself asserted
      by the gate test, but written because CONTRACT.md calls it out explicitly as part of the fix).
      `attributeByArgmax`/`attribute()` thread the verdicts up; the second, fire-rate-only
      `scoreCandidates` call (tier2 excluded-candidate diffing) does NOT feed verdicts forward — kept
      that path untouched to limit surface area, since it's instrumentation-only and off by default.
- [x] `cmd/scd/verbs.go`: `/v1/ask`'s `streamAnswer`-equivalent call site now threads
      `attributionVerdicts` into `agent.AssembleAnswer` as an extra option. `/v1/report`'s call site
      (`AssembleReport`, a separate, un-gated sibling defect per CONTRACT's own Holes) discards the
      second return value explicitly, with a comment naming why.
- [x] Updated the builder's own pre-existing tests (`attribute_test.go`,
      `attribute_absence_test.go`, `attribute_redaction_echo_test.go`,
      `attribution_tier_trace_test.go`) for the new return arity — these don't count as gates, just
      kept compiling/green.

## Verified green

```
CGO_ENABLED=1 go build ./...                                                    # clean
CGO_ENABLED=1 go vet -tags gate ./...                                           # clean
CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestGPERFShare ./gates/perf-entail-sharing/...   # PASS
CGO_ENABLED=1 go test ./cmd/scd/... ./services/agent/... -skip TestDrive_Compute_TheGeneratedCodeNoLongerLandsInTMPDIR  # ok
sh scripts/citations.sh --check                                                 # violations=0
sh scripts/lineage.sh --check                                                   # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/              # ok
gofmt -l <every file touched>                                                  # clean
```

`TestDrive_Compute_TheGeneratedCodeNoLongerLandsInTMPDIR` (cmd/scd, unrelated) failed once on a dirty
run — this is the ALREADY-FILED `24TEST-P1` (LOW, shared-`$TMPDIR` pollution from another process on
the box), not caused by this work; untouched files (compute.go/sandbox) confirm it. Re-run clean.

## HOLES (for the reviewer)

- The composed-sentence veto's own sharing (`services/agent/compose.go`) is NOT wired to this
  mechanism — CONTRACT.md's own Hole, confirmed unreachable under `-tags gate` with no scripted
  composer. `composedSentenceVerified` already shares the SAME `backing` struct `keptCitations` uses
  within one `AssembleAnswer` call, so it inherits the seeded memo automatically whenever it does run —
  this was not independently measured, only reasoned from the shared struct, same honesty CONTRACT.md
  already flags.
- `/v1/report`'s `AssembleReport` call site has the identical stage-1/stage-2 gap and is explicitly
  NOT fixed here (CONTRACT.md's own Holes, and r296's "sibling unit" framing) — `e.attribute`'s second
  return value is discarded there on purpose, not by oversight.
- The second `scoreCandidates` call inside `attributeByArgmax` (tier2 fire-rate/flip diffing,
  `SC_ATTRIBUTION_SECTION_SCOPE_CHALLENGER`-gated, off in every real deployment) does not feed its own
  verdicts into the shared cache — those candidates are genuinely scored (paid for) but the result is
  discarded exactly as it was before this unit. Could be wired too for marginally more cache hits when
  that challenger is active; left alone since it's an unmeasured, zero-reach-today path and not
  something CONTRACT.md asks for.
- Premise windowing, specialist-side batching, and the composed-sentence veto's own measurement are
  explicitly NOT this unit (CONTRACT.md) — `24PERF-P1`'s `OPEN-FINDINGS.md` row stays OPEN.

## Next

Gate green, mutant pass is the reviewer's. Also builder-actionable and still open: `gates/ingest-nested-corpus`
(`24INGEST-P7`, gated r297) — per `ops/conductor/ADDENDUM.md`'s pinned order this one (`24PERF-P1`) came
first, so taking it next.
