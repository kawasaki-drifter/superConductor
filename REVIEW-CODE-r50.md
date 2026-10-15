# REVIEW-CODE-r50 — `G-CODEai` acceptance mutant pass (four mutants)

**Tree:** `surface/code`. **Phase:** reviewer, round 50. **Starting point:** `a8653bd01` (BUILDER
b48, `openWorkspace`'s total-form flip, `58/58 TestCode` green) at `HEAD` when this round began.

## 1. Which work this is

`REPORT-CODE-b48.md` closed `D-C4`'s bind 4: the product fix is built and `TestCode$` measured
58/58 green against the real committed handler. `gates/code/mutants/` had no mutant at all for
`G-CODEai` (D-3 extended, `24CODE-P34`/`P35`) — this is phase A (ACCEPTANCE) per this role's own §2:
gates green, mutants directory empty for this unit. `24CODE-P35`'s own ruling names three mutant
shapes verbatim ("close ignores its body; workspace ignores `supersedes`; the identity is compared
before `actMu` is taken rather than inside the span") and `CONTRACT.md`'s Amendment round 19 entry
commits this role to verify exactly those three. I wrote a fourth as well, for D-3's other wire-leg.

## 2. The four mutants

| File | Targets | Result |
|---|---|---|
| `g-codeai-close-skips-identity.sh` | `closeSession`'s `reqSession != "" && reqSession != openSessionID` neutralized to `if false` — "close ignores its body" | RED |
| `g-codeai-openworkspace-tolerates-absent-supersedes.sh` | `openWorkspace`'s total-form check reverted to `46901372d`'s own partial form (`supersedes != "" && supersedes != openSessionID`) — "workspace ignores `supersedes`" | RED |
| `g-codeai-openworkspace-skips-no-session-check.sh` | drops the `!sessionIsOpen && supersedes != ""` leg — GCODEai (d), D-3's other wire-leg, not named in the ruling but part of its own contract | RED |
| `g-codeai-close-identity-before-actmu.sh` | `closeSession`'s identity check moved to before the `taskCheckRunning` wait, trusted without a re-read after — the ruling's third named shape | RED, after one false start (below) |

All four verified individually in the foreground (`sh scripts/mutants.sh --apply
gates/code/mutants/<name>.sh`, per `ops/conductor/ADDENDUM.md` §0 — this tree's reviewer no longer
runs the full `--apply-live` sweep). Each: `GREEN before the mutation`, `RED` after.

### Two `.gate` anchors had to widen, measured not assumed

The first two `.gate` files I wrote named the single narrow subtest
(`^TestCode$/GCODEai_workspace_switch_refuses_missing_supersedes_while_open$` and the `GCODEai_d`
equivalent). Both reported **INCONCLUSIVE — already failing on the unmutated tree**: `GCODEai` sits
deep in `TestCode`'s 58-subtest sequence and both of those subtests' own setup calls depend on state
a PRECEDING subtest leaves behind (a clean no-session-open starting point); run in isolation via
`-run`, that state is never reached. `g-codep`'s own mutant had already recorded this exact lesson for
a different deep subtest — I re-measured it rather than trusting the precedent blind, then widened
both `.gate` files to the broad `TestCode$` anchor, same as `g-codep` uses. Both then verified RED.

### The third named shape needed two tries — recorded honestly, not faked

I first wrote the mutation on `openWorkspace`'s own identity check (moving it before the
`taskCheckRunning` wait, per the ruling's literal words, applied to the function the existing product
comment at that spot already warns about). Traced by hand before running it: `GCODEai_e`'s race has
two orderings depending on which of the concurrent close/switch calls re-acquires `actMu` FIRST once
the paused jail resumes — one ordering makes the mutation visible, the other does not, because the
early-decided "allowed" only goes stale if something else mutates state before the early decider acts.
Ran it anyway rather than trusting the trace alone: **3/3 trials GREEN (vacuous)** against the real
fixture — empirically, `openWorkspace` consistently wins the `actMu` re-acquisition race in this
environment, so its own early decision never goes stale before it acts, and `closeSession`'s own
unmutated, freshly-read check correctly refuses the loser every time.

A vacuous mutant left in `gates/code/mutants/` with a `.gate` sibling would false-fail the operator's
next full sweep (`--apply-live` drives its loop off `.gate` files), so I deleted it rather than keep it
as a "known-flaky" artifact — `git rm`, not hidden, recorded here instead per the `24GROUND-P25`/r149
precedent ("a contract's own named mutant can be unrealizable — measure and say so, never fake it").

Re-traced from the measured ordering (not the literal ruling text) and moved the SAME early-decision
pattern to `closeSession` instead, leaving `openWorkspace`'s own check correct: now `closeSession`
decides early, `openWorkspace` (unmutated, consistently winning reacquisition per the measurement
above) tears down the old session and opens a fresh one, and `closeSession`'s stale decision — never
re-read — unconditionally closes whatever is open when it finally gets `actMu`, which is the FRESH
session, not the one it checked against. That is `24CODE-P34`'s own exact measured loss (the fresh
session silently nilled by a stale close), reproduced by construction. Measured **3/3 RED**.

I do not have a theoretical explanation for WHY `openWorkspace` consistently wins the re-acquisition
race in this environment rather than it being the 50/50 the trace predicts in the abstract — flagging
that as an open question about this fixture's own scheduling, not papering over it with a guess.

## 3. Verification run this round

```
CGO_ENABLED=1 go build ./...                                                clean
git log -1 --oneline / git status --porcelain                              HEAD is mine, tree clean
sh scripts/mutants.sh --apply gates/code/mutants/g-codeai-close-skips-identity.sh                                RED
sh scripts/mutants.sh --apply gates/code/mutants/g-codeai-openworkspace-tolerates-absent-supersedes.sh           RED
sh scripts/mutants.sh --apply gates/code/mutants/g-codeai-openworkspace-skips-no-session-check.sh                RED
sh scripts/mutants.sh --apply gates/code/mutants/g-codeai-close-identity-before-actmu.sh   (×3)                  RED, RED, RED
sh scripts/citations.sh --check        violations=0 (cited=432, resolving=427)
sh scripts/lineage.sh --check          violations=0 (files=452, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   ok (5.85s)
just tripwire                          deterministic subset GREEN (re-ran twice this round — the
                                        first run hit a transient `gates/L2.3` scratch-mount collision
                                        unrelated to this unit, environmental, not reproduced on retry)
```

`gates/code/CONTRACT.md`'s Amendment log gained one row (round 20) recording this pass, including the
vacuous first attempt and why the close-side version works instead.

## 4. The builder's HOLES — resolved or deferred

Carried from `REPORT-CODE-b48.md` §5, unchanged this round (none of this round's work touches them):
`applianceAppRoot`'s run-dir collision is a string comparison not an identity check; `code_gate.go`'s
`applianceStoreRoot()` failure path is non-fatal, unproven on a `$HOME`-less box; the `.app`-ancestor
leg has no lever inside a `just run` boot; a genuinely concurrent SECOND ending call beyond `actMu`'s
ordinary serialization is unexercised; `24CODE-P9` stays parked per `CONTRACT.md` §Holes item 6 — none
of these are this round's gate to extend.

## 5. What the builder was right about

`b48`'s own report named the exact owed-sweep reasoning precisely (newest sweep predates both the
census and the flip) and did not try to manufacture a substitute sweep citation — the correct
discipline, which this round's own mutants now also need, named below.

## 6. My own errors, named

- Wrote two `.gate` files with narrow single-subtest anchors on the first pass, not checking first
  whether `GCODEai`'s own subtests (deep in a 58-subtest sequence) need state from a preceding subtest
  — `g-codep`'s own mutant file had already recorded this exact lesson and I did not check it before
  writing mine. Caught by running `--apply` and reading the INCONCLUSIVE verdict, not by re-reading
  the precedent first. Fixed by widening both to `TestCode$`.
- Wrote the third named mutant shape on the wrong function first (`openWorkspace` rather than
  `closeSession`), going purely off the ruling's literal wording rather than tracing the actual
  fixture's behavior first. Measured it (3 trials) rather than trusting one green run or my own prior
  trace, named the vacuous result honestly, deleted it, and re-derived the working version from the
  measurement instead of the wording. See §2.

## 7. Next actionable work

- **The operator's hand:** the standing full `gates/code` sweep (`ops/conductor/ADDENDUM.md` §0) —
  the newest sweep on file (`SWEEP-CODE-20261013-1401.md`, commit `70fff5ffe9`) predates `D-C4`'s
  census/flip (`955a40744`/`a8653bd01`) and all four of this round's mutants. Until that sweep cites a
  commit containing this round's work, `24CODE-P32`/`P33` and `24CODE-P34`/`P35` both stay open on the
  sweep-citation step alone — everything else each asked for is done and individually verified.
- Otherwise, `Q-L3.9` has no further gated work I can see this round: `24CODE-P3` closed (r39),
  `24CODE-P32`/`P33`/`P34`/`P35` all have their fixes built and mutants verified, `24CODE-P9` stays
  parked by contract. If the next round finds no new gating work, the addendum's exception applies:
  build `TODO-L5.8.md`'s SwiftUI work (its own Round 4, naming `supersedes`/`session` on the client)
  instead of ending "no new work."
