# REVIEW — `gates/perf-entail-sharing` ACCEPTANCE (`24PERF-P1`, one joint)

## Phase

Builder greened `gates/perf-entail-sharing` (`51e3244de` build, `3e5a8ca3d` report) with
`gates/perf-entail-sharing/mutants/` empty — phase A, the mutant pass.

## What I did

Wrote three mutants into `gates/perf-entail-sharing/mutants/`, one per frozen assertion
(`CONTRACT.md`'s `G-PERF-instrumented`/`G-PERF-share`/`G-PERF-verdict`), each against the running
`TestGPERFShare` (`.gate` = `TestGPERFShare` in all three — one test carries all three assertions, per
CONTRACT):

- **`g-perf-instrumented-drop-hit-log`** — drops the one `log.Printf` on `backs()`'s memo-HIT branch
  (`services/agent/backing.go:203`), leaving the return value and every other branch untouched. A real
  shape: a developer adding the hit short-circuit and forgetting the trace line on it, the exact "or
  that never logs" case `G-PERF-instrumented`'s own CONTRACT text names.
- **`g-perf-share-disable-seeding`** — turns `splitInputs`'s one write into `b.memo` (backing.go:174)
  into a no-op, so stage 1's verdicts are computed but never reach stage 2's memo — reintroducing the
  exact unconditional-re-dispatch defect `24PERF-P1` exists to close, by one line.
- **`g-perf-verdict-corrupt-cached-verdict`** — hard-codes `AttributionVerdict.Backed` to `false`
  (`cmd/scd/attribute.go:691`) regardless of score, keeping the sharing mechanism itself fully intact
  (memo still seeded, `backs()` still hits it, `cache_hit=true` still logged) but corrupting the shared
  VALUE — exactly the "satisfies G-PERF-share by changing WHAT gets decided" shape `G-PERF-verdict`'s
  own CONTRACT text warns against. The fixture's one genuinely-backed citation (`fixture-known-1`,
  score 1.0000) gets wrongly vetoed, and the served shape changes (0 measured / 3 ungrounded instead of
  1/2) — caught before the log is even read, by the test's own ordering.

First attempt at `g-perf-instrumented-drop-hit-log` used a `\Q...\E`-wrapped multi-line `perl -0pi`
substitution that silently matched zero times (no error, no change) — my own error, caught by the
apply-all run itself ("the mutation did not apply"), not assumed fixed. Rewrote as a line-deletion
`perl -ne` filter; re-ran clean.

```
$ sh scripts/mutants.sh --apply-all gates/perf-entail-sharing
mutant applied: backs()'s memo-hit branch no longer logs backing-verdict-trace
  g-perf-instrumented-drop-hit-log.sh: RED  (gate TestGPERFShare caught it, -tags 'gate'; GREEN before the mutation)
mutant applied: splitInputs no longer seeds backing.memo from stage 1's AttributionVerdicts
  g-perf-share-disable-seeding.sh: RED  (gate TestGPERFShare caught it, -tags 'gate'; GREEN before the mutation)
mutant applied: every stage-1 AttributionVerdict now reports Backed=false regardless of score
  g-perf-verdict-corrupt-cached-verdict.sh: RED  (gate TestGPERFShare caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

3/3 RED, each GREEN before its own mutation (the baseline check). `git status --short` clean
before and after (working-tree-damage check passed implicitly — the runner itself would have reported
exit 4 otherwise).

## Builder's HOLES — each resolved or deferred, with reason

From `REPORT-24PERF-P1-builder.md`:

- **Composed-sentence veto's own sharing not wired/measured** — DEFERRED, correctly. Unreachable under
  `-tags gate` without a scripted composer (confirmed: `composeBody` returns before
  `composedSentenceVerified` runs in this harness). The builder's "likely already covered, because it
  shares the same `backing` struct instance" reasoning is sound by construction but NOT what this unit
  measures or claims to. `24PERF-P1`'s `OPEN-FINDINGS.md` row correctly stays OPEN past this
  acceptance — not reworded, not narrowed by me.
- **`/v1/report`'s `AssembleReport` call site has the identical gap, not fixed here** — DEFERRED,
  correctly: a separate `AssembleAnswer`-style call with its own fresh `backing`, out of this
  CONTRACT's one named joint. A sibling unit if pursued; not invented in this acceptance.
- **The challenger-mode second `scoreCandidates` call (behind an unset-by-default env var) doesn't
  feed the shared cache** — DEFERRED. Zero reach in any real deployment today; CONTRACT does not ask
  for it. Correct to leave alone.
- **Premise windowing / specialist batching out of scope** — confirmed out of scope by CONTRACT.md's
  own "why this is the right unit" section; not this unit's job.

## What the builder was right about

The CONTRACT's own suggested mechanism ("stage 1 returning its scores for the assembler to pre-seed
`backing.memo` with before `keptCitations` runs") was buildable exactly as written, with no correction
needed — the builder said so plainly rather than silently diverging, and reading
`ChunkBacksClaimWithFallbackDocScopedReason` directly confirmed the invariant the CONTRACT cited
(`ChunkBacksClaim(t,c) == ChunkEntailmentScore(t,c) >= Threshold`) actually holds in the code, not just
in the doc comment. The builder's own sibling-fixture regression sweep (re-running
`gates/worthalook-resolve`, `gates/grounding-veto-coverage`, `gates/L3.8` against this diff) correctly
identified both failures it surfaced as pre-existing and already-filed (`D-37`/`D-40`'s own known-RED
`G-VCV-w`; `24GROUND-P47`'s `X10d`/`X10i`) rather than either silently absorbing them or wrongly
treating them as this unit's problem — I independently re-ran both and confirm neither failure's cause
touches this diff's files.

## My own errors, named

The first mutant script's `perl -0pi -e 's/\Q...\E\n\E/\n/'` substitution was wrong — it never matched
and never errored, which `--apply-all` caught cleanly ("the mutation did not apply") rather than me
catching it by inspection. Recorded rather than silently re-run until it happened to work.

## Commands run

```
sh scripts/mutants.sh --apply-all gates/perf-entail-sharing      # 3/3 RED (shown above)
sh scripts/citations.sh --check                                  # violations=0
sh scripts/lineage.sh --check                                     # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/  # ok
git status --short                                                # clean except pre-existing,
                                                                    # not-mine ops/conductor/DIGEST-
                                                                    # 20261013.md and AUDIT-CONFORM-
                                                                    # 2026-10-14.md (auditor lane,
                                                                    # untouched by this review)
```

## Next

`gates/perf-entail-sharing` DONE (24PERF-P1's attribution↔citation-veto joint closed; the
`OPEN-FINDINGS.md` row itself stays OPEN — Dave's row, not mine to re-word — per the builder's own
correctly-recorded Holes above). `gates/ingest-nested-corpus` (`24INGEST-P7`, gated r297) is already
RED and builder-actionable — the builder stays fed without any further gate from me this round.
