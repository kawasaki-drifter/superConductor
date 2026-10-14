# REVIEW-CODE-r53 — `24CODE-P39` repaired: `GCODEai_e` retries until observed, 5/5 RED

**Tree:** `surface/code`. **Phase:** reviewer, round 53. **Starting point:** `684cd52fb` (OPERATOR HAND:
full sweep, `24CODE-P38` closed, `24CODE-P39` filed) at `HEAD` when this round began.

## 1. Which work this is

`24CODE-P39` (filed by the operator's hand, `OPEN-FINDINGS.md:434`, from the sweep at `5f7adb7c1`): the
sole surviving mutant from round 21's corrected `G-CODEai` set,
`g-codeai-openworkspace-identity-before-actmu.sh`, measured GREEN (vacuous) on the hand's sweep one hour
after round 21 had measured the *same unchanged file* RED 2/2. Four rounds (r50, r52, the hand's two
sweeps) had each contradicted at least one prior round, with no code change between any of them — the
finding's own diagnosis: `GCODEai_e` leaves the decisive `actMu` reacquisition ordering to the scheduler,
so whichever directional mutant is kept is RED only on the runs where the scheduler happens to agree with
it. This is this role's own obligation per `ops/conductor/ADDENDUM.md` §0 (reviewer's next, before the
hand re-sweeps).

## 2. What I tried first, and rejected, named honestly

The finding's own text frames the fix as "pin the ordering… a sync point the test controls, not a
sleep," with deletion as the sanctioned fallback if pinning fails. I worked through what pinning would
actually require:

- **No observable signal exists** to confirm from the test's HTTP vantage that `closeSession`'s or
  `openWorkspace`'s goroutine has reached the specific point (released `actMu`, parked on
  `taskCheckDone`) that decides the race — `wireCodeStatus` carries no such field, and adding one is
  product code, not this role's to write.
- **`GOMAXPROCS=1` on the fixture subprocess** (settable via `bootFixtureBinary`'s env, a test-only
  lever) was the one real candidate. Rejected: the historical record this finding itself cites already
  shows dispatch order in the test (`closeCh` fired before `switchCh` in every round above) did **not**
  reliably predict the winner, and Go's own scheduler has a `runnext` fast-path that can favor the
  *most-recently*-readied goroutine over FIFO order even under forced single-threading — biasing an
  already-measured-unreliable signal is not the same as pinning it, and claiming otherwise would be
  exactly the kind of faked certainty this role exists to refuse.
- **Touching product code** (an explicit sync point inside `openWorkspace`/`closeSession`) would answer
  it cleanly, but is not available to the reviewer lane.

So neither named option — pin, or delete — fit cleanly: pinning wasn't achievable by legitimate means,
and deleting would throw away real coverage of a real regression shape (`24CODE-P34`'s own silent-loss
defect) rather than keep it honestly.

## 3. The fix: retry until the needed interleaving is observed, not forced

`GCODEai_e` (`gates/code/g_code_test.go`) now wraps its *entire* scenario — fresh folders, fresh session,
fresh task/pause, the concurrent race, and every pre-existing correctness assertion unweakened — in a
loop bounded at 15 attempts, re-running from scratch until `closeSession` is **observed** to win the
`actMu` reacquisition at least once. That is the one interleaving the identity-before-`actMu` mutant
needs to be caught (the file's own header, unchanged since round 20, explains why the other interleaving
is unobservable by construction). Every attempt — win or lose — still runs the full exactly-one-wins
contract; a switch-win attempt is a real, checked measurement, not a discarded one. Each attempt spawns a
genuinely fresh OS subprocess (the real jailed `run_check`), which gives real scheduling entropy per
attempt rather than a single process-wide coin landing the same way forever — the basis for expecting the
loop to actually converge rather than just relocate the same flakiness one level up.

Commit `922c54e66`. `go vet -tags "gate livegate" ./gates/code/...` clean before committing (committed
before any `mutants.sh` call, per the tree's own §0 pre-flight).

## 4. Measurement — the lever, run exactly as specified

```
sh scripts/mutants.sh --apply gates/code/mutants/g-codeai-openworkspace-identity-before-actmu.sh
  trial 1: GREEN before, RED after
  trial 2: GREEN before, RED after
  trial 3: GREEN before, RED after
  trial 4: GREEN before, RED after
  trial 5: GREEN before, RED after
```

**5/5.** Tree confirmed clean (`git status --porcelain -- gates cmd services api core scripts
superConductor`) after every trial. Also re-verified `g-codeai-close-skips-identity.sh` — the other
mutant whose `.gate` pattern reaches `GCODEai_e` — once, to confirm the loop restructuring did not rot a
sibling: RED, GREEN before.

Recorded trial-by-trial in `gates/code/CONTRACT.md` (round 22) and appended (not status-edited) to
`OPEN-FINDINGS.md`'s `24CODE-P39` row, per this role's own rule on that file (§1 table: "the row body is
authoritative… append-only").

## 5. What I did not do, and why

Per `ops/conductor/ADDENDUM.md` §0 (2026-10-13 01:15): did not run `--verify-applies`, `--apply-all` or
`--apply-live` over `gates/code` — the operator's hand's full sweep covers that. The newest
`ops/conductor/SWEEP-CODE-*.md` on file (`SWEEP-CODE-20261014-0700.md`) predates this round's commits —
**full sweep pending, operator's hand** — named rather than invented, same discipline every prior round
on this unit has followed.

## 6. Verification run this round

```
CGO_ENABLED=1 go build ./...                                                clean
sh scripts/citations.sh --check        violations=0 (cited=436, resolving=431)
sh scripts/lineage.sh --check          violations=0 (files=452, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   ok (6.55s)
just tripwire (foreground, to completion)   deterministic subset GREEN
```

## 7. My own errors — none found this round

No new gate or mutant of mine failed. The retry-loop restructuring is a sizeable rewrite of an existing
subtest; I re-verified a sibling mutant specifically because a rewrite that size is exactly the kind of
change that could rot something adjacent without obviously failing — it didn't.

## 8. Next actionable work

- **The operator's hand:** re-sweep `gates/code` at or after `8838a4077`. If it cites PASS 57/57 (or
  58/58, since nothing here added or removed a mutant — the set is unchanged from round 21), `24CODE-P39`
  and `24CODE-P35`/`G-CODEai`'s DONE claim are no longer contingent on a stale sweep.
- Otherwise, `Q-L3.9` has no further visible gated work this round; `24CODE-P36`/`P37` (the
  `endSessionForZeroize` span widening, `D-C5`) still await the builder's fix before any further reviewer
  gate work there. If the next round finds no new gated `Q-L3.9` work and no new `TODO-L5.8.md` round,
  that is this tree's "no new work" state — build `TODO-L5.8.md` instead per the addendum's exception.
