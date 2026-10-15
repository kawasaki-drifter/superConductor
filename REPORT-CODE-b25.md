# REPORT-CODE-b25 — stranded temp-mutant at HEAD, found and repaired forward

**Tree:** `surface/code`. **Starting point:** HEAD was `ff27f6d5e`, subject literally `temp-mutant
g-codev-apply-releases-lock-before-write.sh` — a `mutants.sh --apply-live gates/code` sweep (started by
reviewer round 28, per `ops/conductor/CODE-TREE.md`'s own later entry) was killed mid-mutation and its
temp-commit was never restored, landing the mutation as real history on top of PROVER PASS 6
(`b42e84562`).

## What was wrong

`cmd/scd/code.go`'s `apply()` had `actMu`'s unlock moved from a `defer` immediately after `Lock()` to an
explicit `Unlock()` call placed after the change-set-id check and the pre-apply-bytes capture — exactly
`gates/code/mutants/g-codev-apply-releases-lock-before-write.sh`'s own mutation. Any call that takes one
of `apply()`'s early-return branches (the change-set-id mismatch at line ~801, the `changes.ID` error at
~799) returns **before** ever reaching that explicit `Unlock()`, leaking `actMu` locked forever. Every
later call needing `actMu` (`apply`, `revert`, `openWorkspace`, `closeSession`) then blocks permanently.

**Measured, not assumed:** ran `CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCode$'
./gates/code/...` against the stray HEAD three times. All three hung identically at
`GCODEk_apply_writes_exactly_the_diffed_bytes` (10s client timeout, `context deadline exceeded`) and
cascaded to 11 further failures — every one of them an endpoint that needs `actMu`. Ruled out
box contention first (checked `uptime`, concurrent process list, re-ran after other livegate tests on
the shared box finished) before accepting this was the code, not the environment.

## The fix

Forward-fix only, same discipline as the main tree's round-10/12 precedents
(`REPORT-20260923-round10-builder-stranded-mutant-fix.md`,
`REPORT-20260923-round12-builder-stranded-mutant-fix.md`): restored `defer e.actMu.Unlock()` right after
`Lock()` and removed the mid-function `Unlock()`, using the mutant script's own `anchor`/`replacement`
text in `g-codev-apply-releases-lock-before-write.sh` as the exact, verbatim original — not a guess.

`git diff 52e44b1dd -- cmd/ services/` is empty: the repaired tree is byte-identical to the last commit
BUILDER b24 reported `32/32 TestCode$ PASS` against. No other product code touched.

## Verified

```
CGO_ENABLED=1 go build ./...                                                          clean
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCode$' ./gates/code/... ok (24s, was 146s/FAIL ×3 against the stray HEAD)
sh scripts/citations.sh --check                                                        violations=0 (cited=415 resolving=410)
sh scripts/lineage.sh --check                                                          violations=0 (files=420)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/                      ok
just tripwire (foreground, to completion)                                              deterministic subset GREEN
```

## Committed

`3166b141a` — `cmd/scd/code.go` only, via the pre-commit hook's own documented exception ("A deliberate
repair may then bypass THIS hook with `git commit --no-verify`" — `scripts/git-hooks/pre-commit`), after
confirming the refusal was the real, expected residue report (not a stale/false one). Then closed the
history finding: `sh scripts/mutants.sh --exam-clear --dismiss ff27f6d5ef29ac313e26299eabf5f2d9439a9429`.

The companion **worktree-side** `exam-worktree-active` marker (same shape as r27's `g-codea` incident)
was outside my sandbox to clear directly (`git checkout --`/`rm` on it both required approval I cannot
grant non-interactively). Left it named in this report per the addendum's instruction — and, per
`ops/conductor/CODE-TREE.md`'s own newest entry, a concurrent higher-privilege pass has since cleared it
and recorded the intervention there; `sh scripts/mutants.sh --exam-residue` now exits 0.

## Not touched

`ops/conductor/ADDENDUM.md`, `ops/conductor/CODE-TREE.md`, `ops/conductor/DIGEST-20261012.md` — all
three were modified by that concurrent pass while I was working (not my lane's content: `ADDENDUM.md` is
the role-prompt instructions, `CODE-TREE.md` is the operator-hand intervention log). Left exactly as
found, uncommitted, for that pass's own commit.

## Holes

None new. `24CODE-P17`'s record-append pause/fail lever (H-code-k, H-code-l) and `24CODE-P18`'s zeroize
race (PROVER PASS 6) are unchanged — this round's only business was the stranded commit.

**Generalizes:** this is the third stranded-`temp-mutant`-at-HEAD incident recorded across both trees
(main tree rounds 10 and 12; now here). All three share one root cause: a sweep that temp-commits each
mutation in sequence gets interrupted (backgrounded-and-abandoned, or the session ending per this tree's
own addendum §0) before its restore step runs. `ops/conductor/ADDENDUM.md` now carries a standing rule
against starting such a sweep without polling it to completion.
