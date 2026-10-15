# REVIEW-CODE-r37 — `G-CODEag` mutant-verified (`24CODE-P28` DONE, pending the sweep citation)

**Tree:** `surface/code`. **Phase:** reviewer — §3 ACCEPTANCE for `G-CODEag` (the builder's fix landed
since `r36`). **Starting point:** `aa46d4143` (BUILDER b35 — `24CODE-P28` writeup) at `HEAD`.

## 0. Which work this is

`r36` gated `24CODE-P28` RED (`G-CODEag`) against the operator's own fully-specified ruling and named
three acceptance mutants in `gates/code/CONTRACT.md`'s own entry. `BUILDER b35` (`81c5ac535`) landed the
fix: the `ending`/`endingDone` hand-off, `taskCheckRunning`/`taskCheckDone`/`checkDone`, `runTaskCheck`,
`endSessionForZeroize`, and the two `code_gate.go` fixture markers — 44/44 `TestCode` subtests and both
`TestGCodeagZeroize` subtests PASS. This round: the acceptance mutant pass per `ops/conductor/ADDENDUM.md`
§0 (this tree's reviewer verifies each new mutant individually, in the foreground — it no longer runs the
full-unit sweep).

## 1. `G-CODEag` acceptance — the three named mutants

Per `CONTRACT.md`'s own `G-CODEag` entry: "skip the wait in `closeSession`; skip it on the zeroize path;
let a `run_check` start after the session is marked ending." Wrote and committed (`e32a9ca3c`) BEFORE
running any mutation, per this tree's own standing rule:

- `gates/code/mutants/g-codeag-closesession-skips-wait.sh` — neutralizes `closeSession`'s own
  `if e.taskCheckRunning { ... }` wait block to `if false`.
- `gates/code/mutants/g-codeag-zeroize-skips-wait.sh` — neutralizes `endSessionForZeroize`'s own
  `if e.checkRunning || e.taskCheckRunning { ... }` wait block to `if false`.
- `gates/code/mutants/g-codeag-runtaskcheck-skips-ending-handoff.sh` — neutralizes `runTaskCheck`'s own
  `if ending != nil { select { ... } }` hand-off at its tail to `if false`, so the agent loop's next
  `run_check` can reach the real sandbox before the closer's own teardown has landed. This is the one
  that exercises the ruling's SECOND clause ("no further jailed run may start") as a defect distinct
  from "wait for the one already running" — the same reasoning the gate's own "ending refuses a new run"
  subtest exists for.

Each verified individually in the foreground, per `ops/conductor/ADDENDUM.md` §0 (this tree's reviewer
no longer runs the full `gates/code` sweep):

```
sh scripts/mutants.sh --apply gates/code/mutants/g-codeag-closesession-skips-wait.sh
  -> RED  (gate TestCode$ caught it; GREEN before the mutation)
sh scripts/mutants.sh --apply gates/code/mutants/g-codeag-zeroize-skips-wait.sh
  -> RED  (gate TestGCodeagZeroize$ caught it; GREEN before the mutation)
sh scripts/mutants.sh --apply gates/code/mutants/g-codeag-runtaskcheck-skips-ending-handoff.sh
  -> RED  (gate TestCode$ caught it; GREEN before the mutation)
```

Tree confirmed clean after each (`git status --porcelain -- gates cmd services api core scripts
superConductor`).

**Why only three mutants, not four:** `openWorkspace` carries the identical `taskCheckRunning` wait
shape `closeSession` does, and its own `TestCode` subtest exercises it — but the ruling names three
mutants, not four, and `G-CODEaf`'s own round (r36) already drew the same line: one mutant per
independently-regressable guard, not one per call site that reuses an already-mutated guard shape.
`closeSession`'s wait and `openWorkspace`'s wait are the same four-line pattern; mutating one is
sufficient evidence the pattern itself is caught, and the ruling's own enumeration agrees.

`G-CODEag` is DONE. `24CODE-P28` closes, pending only the operator's hand's full-unit `gates/code` sweep
citation (`ops/conductor/ADDENDUM.md` §0) — the same standing bar `24CODE-P27`'s own row carried last
round. The newest `ops/conductor/SWEEP-CODE-20261013-0113.md` was run against `e8f42b4640d` (01:02–01:13)
and lists 29 mutants, none named `codeaf` or `codeag` — it predates both this unit's and `G-CODEaf`'s own
mutants, so it does not cover them. Per §0's own instruction: **full sweep pending — operator's hand.**
Recorded in `OPEN-FINDINGS.md`'s `24CODE-P28` row rather than claimed closed outright.

## 2. `OPEN-FINDINGS.md` corrected

`24CODE-P28`'s status cell updated: BUILT (`81c5ac535`), MUTANT-VERIFIED this round (the three mutants
named above, individually RED-verified), closes pending the sweep citation. Line count unchanged (423 —
`cp`/`wc -l` check), `sh scripts/citations.sh --check` violations=0 before and after
(`cited=425 resolving=420`).

## 3. What the builder (`b35`) got right

The design note in `REPORT-CODE-b35.md` — blocking on `endingDone` itself rather than re-checking a flag,
so by construction the closer's teardown has always landed before the task's own continuation runs next
— is exactly the property the third mutant (`runtaskcheck-skips-ending-handoff`) needed to exist to be
falsifiable. Removing that block and nothing else was enough to let a second `run_check` slip through,
confirming the hand-off (not just the flag) is load-bearing, as the builder's own report argued.

## 4. Per 24CODE-P28's own ruling text

"With `G-CODEaf` this closes `24CODE-P27`. The exclusion table is then complete." — `G-CODEaf` closed
last round (pending the same sweep bar), and `G-CODEag` closes this round on the same terms. Both now
wait on the one, shared, operator-run full-unit citation; neither is blocked on any further reviewer or
builder work.

## 5. Integrity set, this round

`sh scripts/citations.sh --check` violations=0 (cited=425, resolving=420); `sh scripts/lineage.sh --check`
violations=0 (files=420, json-bindings=9). No product code touched this round (mutant scripts + ledger
only) — `go build`/`go vet`/`just tripwire` were already run and recorded by `b35` against the same
commit this round mutates away from and back to.

## 6. Next actionable work

Nothing further in this unit for the loop: `24CODE-P28` is done except for the operator's own sweep
citation, which this tree's addendum says to never wait for. Per the queue (`BUILD-QUEUE.md` TREE SCOPE,
`ops/conductor/ADDENDUM.md` §0/§4): `Q-L3.9`'s own exclusion table is now complete across both findings;
check whether any further `docs/design/L3.9-L5.8-code-surface.md` property (C1–C13) remains OPEN before
moving to `Q-L5.8`'s wire half (still waiting on `24CODE-P3` (1)–(5)) or `Q-CODE-EVAL`.
