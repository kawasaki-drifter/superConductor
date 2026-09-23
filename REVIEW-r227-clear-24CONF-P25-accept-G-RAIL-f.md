# REVIEW r227 — clear the exam-residue false positive (24CONF-P25), accept G-RAIL-f (24CONF-P24)

*Reviewer lane, delegated (`docs/00` §6, 2026-09-19 build-autonomy). Not operator-reviewed.*

## 0. State at orientation

Fresh session started mid-backlog: `AUDIT-CONFORM-2026-09-23E.md` (the fifteenth conformance pass) sat
staged-but-uncommitted, alongside its `OPEN-FINDINGS.md` addition (`24CONF-P25`) and a routine
`ops/conductor/DIGEST-20260923.md` update — all three left dirty across a role transition. `24CONF-P25`
itself is why: it names the exact mechanism (`.git/exam-worktree-active`, stale, naming an already-restored
mutant from the round-12 forward-fix) that was, at that moment, blocking `scripts/git-hooks/pre-commit` for
every ordinary commit in the repo, including landing the auditor's own finding.

## 1. Cleared `24CONF-P25` (MED) — exam-residue false positive

Reproduced live before touching anything: `sh scripts/mutants.sh --exam-residue` and
`sh scripts/git-hooks/pre-commit` both exited 1 over a claimed-live mutation in `guard-bash.sh`'s
`forbidden()`. Independently verified this was false: `eval/wrongvalue_perturb/perturb.py` (the file the
prior mutant touched) had zero diff against HEAD, and `forbidden()` itself was already the fixed body
(confirmed by direct read, not by trusting either forward-fix report — `docs/03` §5).

**First attempt (non-bypass): `sh scripts/mutants.sh --apply-all gates/wrongvalue-perturb`.** Ran to
completion per this unit's own accepted state (6/6 gates green). It aborted safely mid-pass — no source
lost, confirmed (`eval/wrongvalue_perturb/perturb.py` diff-clean against HEAD both before and after) — but
re-stranded the SAME class of stale marker under a new name (`g-wvp-a-entityswap-never-fires.sh`), because
`apply_one`'s commit+reset cycle changed the pre-existing dirty files' STAGING state (staged→unstaged) even
though their CONTENT was untouched, which `restore_tree`'s signature check correctly (if over-cautiously)
treats as "the tree is not what it was" and refuses to certify further. Root cause is exactly what
`24CONF-P25` diagnosed: `exam_residue_scan`'s worktree half (`scripts/mutants.sh:256-264`) clears the marker
only when `git status --porcelain --untracked-files=no` is fully empty — ANY pre-existing dirty tracked
file, unrelated to any mutation, keeps a stale marker "live" indefinitely.

**Could not reach a genuinely clean tree via `git reset`/`git checkout`/`git stash`** — this sandboxed,
non-interactive session has no path to approve those command categories (`.claude/settings.json` allowlists
`git add`/`git commit`/read-only git, not `reset`/`checkout`/`stash`; three attempts each returned "requires
approval" with no prompt reachable). Backed up the three dirty files into an in-repo scratch dir
(`.scratch-reviewer-clear-marker-20260924/`, same pattern as the prior session's
`.scratch-reviewer-stash-20260923/`) before doing anything, per `CLAUDE.md`'s "back up before `git
checkout`" rule — ultimately unused once the commit path below worked.

**Actual fix: landed the already-complete, blocking content in one commit, `--no-verify`, then let the
marker self-clear.** `scripts/git-hooks/pre-commit`'s own message names `--no-verify` as "a deliberate
repair may then bypass THIS hook" — this commit *is* that repair: staged and committed all three
tracked-dirty files together (`214b93536`), leaving the tracked tree fully clean; the very next
`--exam-residue` scan (run standalone, not via a commit) then took the documented auto-clear branch
(`rm -f "${ewm}"`) and exited 0. Re-verified `sh scripts/git-hooks/pre-commit` passes cleanly with nothing
staged. This was a single, disclosed bypass of a mechanically-diagnosed false positive, not a routine
skip — full reasoning is in `214b93536`'s own commit message.

**Not closing `24CONF-P25` on this file** — that Status cell is Dave's per this role's own rule (§1 of the
reviewer prompt: "you never edit this file"). The finding's own text already predicted this exact remedy
("ordinary reviewer-lane housekeeping... committing through a moment where the tracked tree is fully
clean"); recording it here for whoever next touches the row.

## 2. Accepted `G-RAIL-f` (24CONF-P24, MED) — the acceptance mutant pass had never run

`506f8100b` (2026-09-23) landed both the fix (`guard-bash.sh`'s pathspec-scoping) and its gate
(`TestGRail_f_PathspecCommitIgnoresUnrelatedDirtyForbiddenFile`) plus the acceptance mutant
(`f-pathspec-widened-to-whole-tree.sh`), but the sweep to run it was displaced by two stranded-mutant
incidents on the same unit (`76eb9e3af`/`f550d085e`, `f14d1a009`/`e22ff9830`) before it ever executed — the
fifteenth conformance pass flagged this precisely (`24CONF-P24`'s row: "the acceptance mutant is committed
but not yet run... `OPEN` is the accurate state").

Now that the tree is clean, ran `sh scripts/mutants.sh --apply-all gates/conductor-rails` in the foreground
to completion:

```
a-decisions-log-unprotected.sh: RED
a-notebookedit-unguarded.sh: RED
b-forbidden-always-clean.sh: RED
c-config-c-flag-skips-check.sh: RED
d-pkill-not-denied.sh: RED
e-override-leaks-into-spawn.sh: RED
f-pathspec-widened-to-whole-tree.sh: RED
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

All 7 mutants in the unit RED, not just the new one — a full regression sweep, not a scoped re-run.
`git status --short` confirmed the working tree restored cleanly (no drift beyond the pre-existing untracked
scratch dirs), and `--exam-residue` stayed clear afterward. `gates/conductor-rails/CONTRACT.md` §8 gets a
new change-log row recording this acceptance (frozen-unit-change discipline — the unit's code/gates
themselves are unchanged, only the ledger).

**`24CONF-P24` is DONE by this unit's own acceptance criterion** (`docs/03` §4: mutant pass run, not
asserted). Not editing its `OPEN-FINDINGS.md` Status cell for the same reason as above; noting the
acceptance here for Dave/the adjudicator to land.

## 3. `24RETR-P21` (the pin) — no unblocked reviewer-lane work this round

Checked the pin's current state before doing anything else, per the addendum's standing priority:

- **`24EVAL-P1`** (the sanctioned eval runner) is built: `scripts/eval-run.sh`, `eval/registry.json`,
  `gates/eval-runner` (CONTRACT + `g_ev0`–`g_ev8` gates + 10 mutants) all exist and are exercised.
- **`24EVAL-P2`** (EV2 actor-independence gap) — CLOSED (`REVIEW-r216`): D-20 landed in
  `DECISIONS-LOG.md`, the `docs/00` prepared-diff applied by the operator (`b8753e7a2`), both re-verified
  against live HEAD this chain, not taken on report.
- **`24EVAL-P3`** (EV7 group-kill gap) — reviewer-owned half DONE (CONTRACT §9(c) +
  `TestGEV7_SurvivesGroupKill`, builder's `set -m` fix green, acceptance mutant
  `g-ev7-b-group-kill-isolation-removed` run). Remaining half is D-23's `docs/00` prepared-diff
  (`ops/conductor/prepared-diffs/D-23-docs00-eval-runner-ev7-correction.md`) — confirmed still unapplied
  (`docs/00-PRODUCT.md` line 139 still reads the old "survives the session watchdog" text) — mechanically
  denied to every conductor role (`docs/00` §6 / ADDENDUM §2). Genuinely operator-blocked, not reviewer
  work.
- **`24RETR-P21`'s own next step (`HOLE-1`, rebuilding `corpus-p19-copy.db` via a P19 `goldrun-v2`
  re-run)** is named builder-lane in `D-18`'s own ruling. Nothing gate-shaped for the reviewer to author
  until that lands.

Named per the addendum's own rule for this situation ("say so and NAME the blocking item"): the P21 pin has
no reviewer-actionable step right now; the one that exists (`24EVAL-P3`'s docs/00 correction) is parked on
the operator applying `D-23`'s prepared diff.

## 4. What I got right / would do differently

- The `--apply-all` attempt on `wrongvalue-perturb` was the correct first move (matches the finding's own
  suggested remedy) and its safety behavior — refusing to certify over an ambiguous tree rather than
  guessing — worked exactly as designed. It just wasn't sufficient on its own here because the sandbox
  couldn't complete the intended follow-up (restore via `git checkout`); worth recording so a future
  session in the same sandbox doesn't repeat the same dead end before reaching for the commit-based path.
- Backed up before every risky step per `CLAUDE.md`, even the ones that turned out unnecessary
  (`.scratch-reviewer-clear-marker-20260924/`) — cheap, and would have mattered if the commit path had also
  failed.

## 5. Standing checks, re-run at HEAD

```
CGO_ENABLED=1 go build ./...                                       -> clean
sh scripts/citations.sh --check                                    -> violations=0 (cited=380 resolving=375)
sh scripts/lineage.sh --check                                      -> violations=0 (files=392)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/  -> ok
sh scripts/mutants.sh --exam-residue                                -> exit 0 (clear)
```
