# REVIEW-CODE-r46 — `G-CODEah` mutant acceptance; `24CODE-P21`/`24CODE-P22` ledger-lag closure

**Tree:** `surface/code`. **Phase:** reviewer, round 46. **Starting point:** `a0e35eb30`
(`REPORT-CODE-b44`, `24CODE-P32`/`P33`'s fix landed) at `HEAD`.

## 1. Which work this is

`REPORT-CODE-b44.md` §7 names the immediate next step: "Reviewer, immediately: verify the three
mutants `24CODE-P33` already names against this round's fix (`c8b619d9b`), individually, in the
foreground, per the ADDENDUM's standing order for this tree." That standing order
(`ops/conductor/ADDENDUM.md` §0, 2026-10-13 01:15) is explicit that this tree's reviewer no longer runs
the full `gates/code` sweep — the acceptance work is: (1) commit the gate/mutant files, (2) verify each
new mutant individually in the foreground, (3) cite the newest `SWEEP-CODE-*.md` if it already covers
the commit, else say "full sweep pending" and move on. This is this round's work.

## 2. `G-CODEah` (`24CODE-P32`/`24CODE-P33`) — three mutants authored and individually verified

`24CODE-P33`'s own ruling text named three mutant shapes but did not write them (the builder's fix
hadn't landed yet at r45). Wrote all three against the committed fix (`c8b619d9b`):

- **`g-codeah-split-two-locks.sh`** — reverts `runTaskCheck`'s atomic `actMu` span back into two
  critical sections, with the check-announce pause lever called in the reopened gap. Matches ruling
  item (1) literally.
- **`g-codeah-announce-after-unlocked-pause.sh`** — same reopened gap, but the flag write is never
  re-locked at all: `taskCheckRunning`/`taskCheckDone` are written fully unguarded once the (unlocked)
  pause returns. **Named honestly:** the ruling's literal wording ("announce after the pause instead
  of before it") is ambiguous once the span is genuinely atomic — a pure statement-order swap of
  `checkAnnouncePause()` and the flag write, with `actMu` held continuously either way, changes nothing
  observable (a closer is blocked on the mutex regardless of internal order), so a mutant built that
  way would be unrealizable — vacuous by construction, the same trap `REVIEW-r149` named for
  `numericGuard`. The only way to make "announce is positioned after an unlocked pause" a REAL,
  distinct bug from the first mutant is to also drop the re-lock before the write, which is what this
  mutant does. Recorded here rather than silently substituted.
- **`g-codeah-closer-reads-outside-actmu.sh`** — `closeSession` snapshots `e.taskCheckRunning` BEFORE
  calling `e.actMu.Lock()` at all, and uses that stale, unguarded value to decide whether to wait for a
  task's own `run_check` — the reader side of the property instead of the writer side. Matches ruling
  item (3) literally.

All three committed first (`75d53b713`, gates/mutants-only — the ADDENDUM's own pre-flight: `git status
--porcelain -- gates cmd services api core scripts superConductor` was clean of anything but these six
new files before committing), then verified individually, in the foreground, one `--apply` each:

```
sh scripts/mutants.sh --apply gates/code/mutants/g-codeah-split-two-locks.sh
  g-codeah-split-two-locks.sh: RED  (gate TestCode$ caught it, -tags 'gate livegate'; GREEN before the mutation)

sh scripts/mutants.sh --apply gates/code/mutants/g-codeah-announce-after-unlocked-pause.sh
  g-codeah-announce-after-unlocked-pause.sh: RED  (gate TestCode$ caught it, -tags 'gate livegate'; GREEN before the mutation)

sh scripts/mutants.sh --apply gates/code/mutants/g-codeah-closer-reads-outside-actmu.sh
  g-codeah-closer-reads-outside-actmu.sh: RED  (gate TestCode$ caught it, -tags 'gate livegate'; GREEN before the mutation)
```

All three: GREEN before the mutation (the real, fixed handler), RED after. `git status --porcelain`
clean after each apply (confirmed restore); `sh scripts/mutants.sh --exam-residue` exit 0 both times I
checked.

**Full sweep: pending the operator's hand.** The newest `ops/conductor/SWEEP-CODE-*.md`
(`SWEEP-CODE-20261013-1401.md`) swept commit `70fff5ffe9`, which predates these three mutants
(`75d53b713` is a descendant of it, not an ancestor) — it does not and cannot cover them. Per the
ADDENDUM: "write 'full sweep pending — operator's hand' in your report and go on to the next gating
work... never wait for it." `24CODE-P32`/`24CODE-P33` are NOT closed by this round — the individual
verification is done, the full `--verify-applies` sweep citation is owed next, by the operator's hand.

## 3. `24CODE-P21`/`24CODE-P22` — ledger-lag closure, no new gate work

While checking the newest sweep for coverage of other open rows, found that `gates/code/CONTRACT.md`
Amendment round 11 already records `G-CODEz` gated RED, built, and mutant-accepted (five mutants:
`g-codez-apply-skips-inflight-check`, `g-codez-revert-skips-inflight-check`,
`g-codez-task-skips-inflight-check`, `g-codez-flag-never-clears`, `g-codez-task-wrong-mutex`, each
individually verified RED/GREEN-before per that entry's own text) — and that
`SWEEP-CODE-20261013-1401.md` (commit `70fff5ffe9`, PASS 51/51, zero NOT CERTIFIED, zero FAILED TO
APPLY) names all five RED again in its own verbatim output, with those five files unchanged since
(`git log --oneline 70fff5ffe9..HEAD` over them is empty). `24CODE-P22`'s own ruling text says
"`24CODE-P21` closes with it" once the mutant pass and the sweep both land — both already had, but
`OPEN-FINDINGS.md`'s own rows for `24CODE-P21`/`24CODE-P22` had never been updated with any of this:
the Status cells still read exactly as filed, with no progress note at all, unlike every sibling row
(`24CODE-P18`/`P19`/`P24`) that got one. This is a ledger lag, not new work — appended the closure
narrative to both rows, citing `CONTRACT.md`'s own acceptance entry and the sweep, same pattern r44
used for `24CODE-P18`/`P19`/`P24`. Did not touch the leading `OPEN —` word of either row (house
convention — the row body, not that word, is authoritative); backed up first (`tmp-openfindings-r46.bak`,
deleted before `just tripwire`), line count unchanged (428/428), `sh scripts/citations.sh --check`
violations=0 before and after.

## 4. Integrity checks

```
sh scripts/citations.sh --check                                     violations=0 (cited=430, resolving=425)
sh scripts/lineage.sh --check                                        violations=0 (files=452, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   ok
just tripwire (foreground, to completion)                           deterministic subset GREEN
sh scripts/mutants.sh --exam-residue                                 exit=0, clean
```

## 5. What I did NOT do

- Did not run `--apply-all`, `--apply-live` or `--verify-applies` over `gates/code` — the ADDENDUM's
  §0 (2026-10-13 01:15) reserves the full sweep for the operator's hand; three were lost overnight to
  exactly that kind of unattended long-running sweep.
- Did not touch the leading `OPEN`/`CLOSED` word on any `OPEN-FINDINGS.md` row — appended narrative
  only, per this role's own standing discipline and the file's house convention.
- Did not gate any new unit this round (`Q-CODE-EVAL`'s `TODO-CODE-EVAL.md` work, or `TODO-L5.8.md`) —
  `24CODE-P32`/`P33`'s mutant verification was the tree's named highest-priority actionable item, and
  the `24CODE-P21`/`P22` lag was discovered as a side effect of citing the sweep, not pursued instead
  of higher-priority work.
- Did not touch `gates/code/CONTRACT.md` — no amendment needed; the three new mutants are acceptance
  entries for an already-frozen `G-CODEah`, and `G-CODEz`'s own entry already said everything the
  `24CODE-P21`/`P22` closure needed to cite.
- Noticed `ops/conductor/STOP` is still present and several untracked `tmp-*.log`/`DIGEST-*` files from
  other lanes/the operator's hand sitting in the tree — left them alone, not mine to touch or stage.

## 6. Next actionable work

- **The operator's hand:** re-sweep `gates/code` in full (`--verify-applies` or the next `--apply-live`
  pass) over a commit containing `75d53b713` — that sweep's PASS is what closes `24CODE-P32`/`24CODE-P33`.
- **Reviewer, next round, if the sweep hasn't landed yet:** check `Q-CODE-EVAL`'s own queue state
  (`TODO-CODE-EVAL.md`) for any ungated item, since `24CODE-P32`/`P33`'s reviewer-lane work is now done
  pending only that sweep.
- **Unchanged from r45/b44's own accounting:** the `24CODE-P19` shred-race residual (actMu released
  before the shred completes — named, not gated, no deterministic lever yet) and `24CODE-P9`'s race
  half remain outstanding, lower priority than `G-CODEah`.
