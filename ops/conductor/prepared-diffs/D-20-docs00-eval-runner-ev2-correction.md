# Prepared: `docs/00-PRODUCT.md` §6, 2026-09-23 row — correct the EV2 overclaim named by D-20

`docs/00-PRODUCT.md` is mechanically denied to every conductor role (`docs/00` §6 / ADDENDUM §2) — this
stages the diff for the operator to apply; it does not touch the live file. Grounds: `ops/conductor/
DECISIONS-LOG.md` D-20 (ruled 2026-09-23), adopting option 3 of the reviewer's `24EVAL-P2` filing
(`AUDIT-FINDINGS-2026-09-23-24EVAL-P2.md`, prover pass 194). Measured live: `gates/eval-runner`'s EV2
checks only byte-identity between the working tree and `git show HEAD:<input_set>` — it has no notion of
committer identity or elapsed time, and its own accepted positive control
(`TestGEV2_CommittedIdenticalRunsControl`) builds, commits, and grades an input set inside one Go test
function with no session boundary. "Mechanically impossible" is false as implemented; the true, narrower
property is "requires a prior, separately-observable commit."

## Diff

In the 2026-09-23 row (currently the last row of the §6 change-log table), replace:

> ...grades only COMMITTED test sets (making the 24CONF-P21 self-verification breach mechanically
> impossible, not merely forbidden), runs only resident lineage-clean models...

with:

> ...grades only COMMITTED test sets — the working tree must byte-match `git show HEAD:<input_set>`, so a
> context cannot grade an input set it just wrote or edited without an intervening commit, a separate,
> `git log`-observable act (this bars the *uncommitted* single-pass shape `24CONF-P21` found; it does NOT
> by itself prove the committer and the grading actor/session are different — see the 2026-09-23 D-20
> correction row below) — runs only resident lineage-clean models...

Then append a new row immediately after it (same table, same column structure):

```
| 2026-09-23 | **EV2 OVERCLAIM CORRECTED (D-20, `24EVAL-P2`, prover pass 194).** The row above, as
originally written, claimed EV2 makes the `24CONF-P21` self-verification breach "mechanically impossible."
Measured false: EV2 proves the input set is committed at HEAD, not that it was committed by an actor or
session distinct from the one now grading it — the accepted positive control commits and grades in one
uninterrupted test function, and every commit in this repo today carries the same git identity, so a
naive committer-identity check would currently reject nothing. The row above is amended in place (this
row records why, per the change-log's own discipline of not silently rewriting a dated ruling). The
narrower, true property — "grading requires a prior, separately-observable commit; it does not verify
actor/session independence" — is what `gates/eval-runner/CONTRACT.md` §3 and `docs/design/eval-runner.md`
now state, landed by the reviewer lane under D-20. A bounded mechanical improvement (a minimum commit-age
gap predicate) is a live, separately-tracked reviewer/builder item; it would raise the bar past
one-atomic-pass but would still not restore "mechanically impossible" (a session can wait out any fixed
threshold), so that language is retired here, not deferred. Adjudicator-decided (`delegated`, D-20,
2026-09-23, ADDENDUM §2 delegation). | A frozen IMMUTABLE doc stating a measured-false mechanical
guarantee is a worse defect than a CONTRACT prose overclaim, because every fresh conductor context reads
`docs/00` as ground truth — the 2026-09-19 full-lineage row already names this exact failure mode ("a
ruling made in session is a DEBT until it lands in a frozen doc"; here the frozen doc itself carried the
debt). Correcting in place plus a dated explanatory row preserves the change-log's audit trail without
leaving the false claim live for a full builder cycle waiting on the mechanical fix. |
```

## Applied by

Operator applies this diff to the live `docs/00-PRODUCT.md` (mechanically denied to every conductor role).
The reviewer-lane half of D-20 (CONTRACT.md §3, `docs/design/eval-runner.md`) is NOT gated on this landing
— reviewer may and should correct those directly now; this prepared-diff only carries the constitution-doc
half.
