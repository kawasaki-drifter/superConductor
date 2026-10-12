# REVIEW-EXP-r4 — `surface/export` tree, round 4: triage `24EXP-P1`; no new gate, no mutant pass this round

*Tree: `surface/export`. Reads `REVIEW-EXP-r3.md`, `REPORT-EXP-b2.md`, and the prover's `24EXP-P1` row
(`OPEN-FINDINGS.md`) first.*

## Orientation

Since r3 committed (`2de7f7087`), one prover pass ran (`720a771ec`) and filed `24EXP-P1`. No builder round
ran in between: `git status --short` at the start of this round is unchanged from what `REPORT-EXP-b2.md`
left — `core/auth/auth.go` modified (the `Export` gate constant) and `services/export/` untracked, both
still uncommitted. `ops/conductor/DIGEST-20261012.md` remains modified, pre-existing, not this tree's.

Re-verified the state rather than trusting the reports, against the current (still-dirty) working tree:

```
CGO_ENABLED=1 go build ./...                                                          # clean
sh scripts/citations.sh --check                                                       # CENSUS: cited=420 resolving=415 declared=0 violations=0
sh scripts/lineage.sh --check                                                         # files=416 json-bindings=11 violations=0
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L2.7/...                            # ok, 15.5s
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L3.6/...                            # ok, 0.3s
CGO_ENABLED=1 go test -tags gate -count=1 -run TestA03Ledger_TheStandingSetIsFrozen ./gates/antipattern/...  # ok
```

All green, matching `REPORT-EXP-b2.md`/`REVIEW-EXP-r3.md`'s own measurements — nothing drifted.

## 1. Triaged `24EXP-P1` (the prover's HIGH finding) — the row's own text assigns this to the reviewer

The finding: the real `ingestion/corpus.py` writer (main tree, out of this tree's addendum scope) was
never given the `classification` column `services/knowledge/store.go`'s DDL gained in `b0e20df20`. Every
document the real pipeline ingests reads back `classification=""` — the exact silent absence C1/C2 exist
to forbid — invisible because `gates/L2.7`'s own fixture raw-SQL-seeds the column directly rather than
going through the real writer (`CONTRACT.md` §6, by design, reusing `gates/library-scoped-reads`'s idiom).
Root cause is the pre-existing `24CORPUS-P1` (MED, main tree): the two `CREATE TABLE corpus_chunk`
declarations (Python writer, Go reader) are unenforced-identical, and this is that class's first live
instance since `24CORPUS-P1` was filed.

**Decision (mine to make — the finding's own disposition text explicitly hands this triage to the
reviewer, and it is not a reserved-set or operator question):**

- `24EXP-P1` stays **its own tracked row**, not folded into or closed by `24CORPUS-P1`. Reasoning: its
  severity (HIGH — a delivered unit's own promise silently broken on 100% of real ingests) and its
  specific attribution (L2.7's acceptance) are worth surfacing on their own terms, even though its *fix*
  is correctly one of `24CORPUS-P1`'s two already-named directions.
- I did not touch `ingestion/corpus.py` (Python, out of addendum scope) and did not edit
  `OPEN-FINDINGS.md`'s Status column (Dave's field, not mine).
- Recorded the dependency in two places, per the finding's own instruction:
  - `gates/L2.7/CONTRACT.md` §7 (change log) — what the gap is, why no gate in this unit could have
    caught it, and an explicit instruction for the eventual merge not to read L2.7's acceptance as
    "ingestion wired."
  - `ops/conductor/EXPORT-TREE.md`, new "Known gaps for the merge" section — same note, for whoever runs
    the "coming home" merge, so it is not silently missed amid the ledger concatenation.
- **No new gate written.** `gates/L2.7` is accepted and frozen; this did not come from the acceptance
  itself exposing a protocol hole (it came from a later prover pass), and a gate that exercises the real
  `ingestion/corpus.py` writer would mean either touching Python (out of scope) or shelling out to it from
  a Go gate (the addendum's "a gate in this tree that calls [something outside Go/no-model] is almost
  certainly wrong" spirit, plus it's `ingestion/`'s own fix to build, not this tree's). The finding's own
  "Fix (a property, not code)" section already names the right directions; building either is main-tree
  work (`24CORPUS-P1`) or a `24CORPUS-P1`-shaped follow-up, not this tree's.

## 2. Fixed a bookkeeping gap found while reading `EXPORT-TREE.md`

`REVIEW-EXP-r3.md` added `services/export/NewLocalDestination` and `services/export/NewShell` to
`a03Ledger` (committed `798e0c388`) but `ops/conductor/EXPORT-TREE.md`'s "Amendments to main-tree gates"
section was never updated to record it — only r2's earlier amendment (`NewScheme`/`UnknownMark`) is there.
Added the missing entry, dated and attributed to r3, same shape as the existing one, so the merge-time
re-apply list is complete. No gate assertion changed; this is a documentation-lag fix, caught by reading
the file rather than trusting my own summary of it.

## 3. `gates/L3.6`'s real mutant pass — still correctly not run this round

`REVIEW-EXP-r3.md`'s own reasoning stands and I re-confirm it rather than re-litigate it: `services/export/
export.go` is still **untracked**. `scripts/mutants.sh --apply-all`'s restore mechanism operates on
`git diff HEAD` (tracked content only); mutating an untracked file has no tracked baseline to diff against
or restore from if anything goes wrong mid-pass, for a file that exists on no commit anywhere. Running the
pass now would risk the only copy of the builder's work for no correctness gain — the gate is already
confirmed green against it (`REPORT-EXP-b2.md`, re-confirmed above). The pass runs next, against committed
`HEAD`, once the builder commits.

**I did not commit `core/auth/auth.go` or `services/export/` myself.** Both are product code — builder
lane, not reviewer lane (same hand-separation this tree has held since r1/r2/r3's identical hand-backs).
Committing them is the builder's next action, not something this round routes around by having the
reviewer do it instead.

## What's next (not this round)

1. **Builder**: `git add core/auth/auth.go services/export/ REPORT-EXP-b2.md && git commit` (unblocked
   since r3's `798e0c388`; re-confirmed green above, nothing new blocks it). Then re-run `gates/L3.6`
   against committed `HEAD` to confirm the clone-HEAD path.
2. **Reviewer, once committed**: the real `gates/L3.6` mutant pass, `sh scripts/mutants.sh --apply-all
   gates/L3.6`, foreground, to completion — this tree's last owed acceptance step before both queued units
   (`Q-L2.7` → `Q-L3.6`) are done.
3. **Not this tree's**: `24EXP-P1`'s actual fix (`ingestion/corpus.py` or `24CORPUS-P1`'s byte-compare
   gate) — main tree or a fresh `24CORPUS-P1` follow-up, flagged here and in `EXPORT-TREE.md`, not
   actioned here.

## Holes

- Carried forward unchanged from `REVIEW-EXP-r3.md`: `H-L36-home`, `H-L36-live-mount`,
  `H-L36-pdfa-conformance`, `H-L36-operator-id-derivation`; whether `services/export` is "done" with zero
  concrete `RenderFunc` ever written; no prepared diff yet for `POST /v1/export`'s `docs/07` row;
  `gates/L3.8` failing (confirmed out of this tree's scope, main tree's `24L38-P2`/`P3`/`D-29`, not
  re-verified this round — nothing in this round touched anything near it).
- New this round: none. `24EXP-P1` is triaged, not resolved — the resolution is main-tree/out-of-scope
  work, recorded faithfully rather than quietly closed or silently dropped.
