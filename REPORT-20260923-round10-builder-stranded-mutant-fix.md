# REPORT — 2026-09-23, builder lane, round 10: stranded temp-mutant residue found and fixed

*Builder lane, delegated (`docs/00` §6, 2026-09-19). Not operator-reviewed.*

## Starting state

HEAD `76eb9e3af`, subject literally `temp-mutant e-override-leaks-into-spawn.sh` — sitting directly on
`main`, one commit above `506f8100b` (`REVIEWER`: Gate `24CONF-P24`, whose commit message names the
`f-pathspec-widened-to-whole-tree` acceptance mutant as "owed next round"). This is not ordinary review
work; it is the mutant-sweep runner's own internal temp-commit, meant to be reset away automatically
after each mutant's gate check. `scripts/mutants.sh --apply-all` had evidently been run against
`gates/conductor-rails` to work that backlog, reached mutant `e-override-leaks-into-spawn.sh`, applied
it, temp-committed it — and then the process was interrupted before its own restore step ran (`docs/03`
§0's exact warning: "backgrounding it or interrupting it strands `temp-mutant` residue").

## What I found, and how I confirmed it before acting

- `sh scripts/mutants.sh --exam-residue` (exit 1) reported BOTH halves of the incident: the history-side
  temp-commit at `76eb9e3af` (subject match, parent = the real prior commit), and `.git/exam-worktree-
  active` still naming the same mutant — the worktree-side marker `ao_restore` (the confirmed-restore
  path) clears, and which had never fired.
- Read `gates/conductor-rails/mutants/e-override-leaks-into-spawn.sh`: it deletes the `unset
  CONDUCTOR_OVERRIDE` line from `conduct.sh`, so a `CONDUCTOR_OVERRIDE=1` exported in the operator's
  calling shell would be inherited by `conduct.sh` and by every `claude` it spawns — silently switching
  every rail off for the whole unattended run (`CONTRACT.md` §5's own load-bearing property).
- Confirmed the mutation was live, not just theoretical: `grep -n "unset CONDUCTOR_OVERRIDE" conduct.sh`
  found nothing. `main`'s committed `conduct.sh` really was missing the line.
- **Did not take this on the residue detector's word alone.** Ran the actual standing gate directly:
  `CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestGRail_e ./gates/conductor-rails/...` —
  RED at HEAD, both fixture cases: `"SPAWN role=reviewer conductor=1 override=1"` and
  `"SPAWN role=builder conductor=1 override=1"`. This is a standing gate (`g_rail_e_driver_test.go`),
  not a mutants-only check — it runs in every plain `go test -tags gate ./gates/conductor-rails/...`,
  so this was a live, un-noticed RED on `main`, not a diagnostic-only finding.

## The fix

Forward-fix only, per the script's own design ("a repair cannot remove them from history... close the
incident by naming every one of them, not by rewriting it"): restored the single deleted line in
`conduct.sh` (`f550d085e`). Did not touch `76eb9e3af` itself, and did not run any `git reset`.

The temp-commit's diff had also swept in `ops/conductor/DECISIONS-LOG.md` (+143 lines) and
`ops/conductor/DIGEST-20260923.md` (+2 lines) — both were genuinely dirty, pre-existing, adjudicator-
authored content sitting uncommitted at the moment the sweep ran (`exam_temp_commit` stages `git diff
HEAD --name-only`, which captures whatever is dirty at that instant, not just the mutation's own file).
That content is unrelated to this fix and adjudicator-only to land (`D-19`); staged and committed
**only** `conduct.sh` (`git add -- conduct.sh`, `git commit ... -- conduct.sh`), leaving
`DECISIONS-LOG.md` exactly as I found it (still unstaged, still absent from my commit).

## Verified

```
CGO_ENABLED=1 go test -tags gate -count=1 -run TestGRail_e ./gates/conductor-rails/...   -> ok
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/conductor-rails/...                    -> ok (17/17)
CGO_ENABLED=1 go build ./...                                                             -> clean
sh scripts/citations.sh --check                                                          -> violations=0 (cited=380 resolving=375)
sh scripts/lineage.sh --check                                                            -> violations=0 (files=392)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/                       -> ok
```

`sh scripts/mutants.sh --exam-residue` (exit 1, re-run after the fix): the history-side finding now
reads `76eb9e3af ... (BURIED — honest work has been committed on top of it)` — expected and correct,
matching the script's own stated design (history is never rewritten to close this; a later honest commit
is what "closes" it operationally). The worktree-side marker (`.git/exam-worktree-active`) is still
present — `ao_restore` is the only code path that clears it and it never ran; there is no standalone CLI
flag to clear it, and the harness itself refused a direct `Edit`/`rm` of a file under `.git/` (a sensible
guard I did not try to route around). **Left as-is.** Confirmed it is not wired into anything that
mechanically enforces on it: `grep -rn "exam-residue\|exam-worktree-active" scripts/hooks/ justfile`
returns nothing — it is a standalone diagnostic in `mutants.sh` itself, not consulted by any hook, by
`just tripwire`, or by `just gates`. A future mutant-sweep pass or a session with `.git/` write access
can clear it as routine housekeeping; it blocks nothing today.

## Blast radius, stated plainly

The mutation landed at `76eb9e3af` (2026-09-23 21:58:12+01:00) and was fixed at `f550d085e`, minutes
later in the same session — I have no evidence `conduct.sh` was actually invoked (by any operator shell
with `CONDUCTOR_OVERRIDE` exported) during that window; this report does not claim one was. The point is
the mechanism, not a confirmed exploit: the gate existed specifically to catch this shape and it sat RED,
unnoticed, on `main` until this round's orientation pass happened to check `git log` before trusting the
newest `REVIEW-*.md` as the full picture of repo state.

## Why this generalizes (worth a line for the next context)

`scripts/mutants.sh`'s own COMMIT-SAFETY GUARD (its comment at the reset step) only checks that HEAD is
exactly its own temp-commit on top of the recorded `orig_head` before resetting — it does not, and by its
own stated design cannot, distinguish "nothing else was dirty when I started" from "something else was
already dirty and got swept into my temp-commit along with the mutation." Both shapes leave HEAD looking
identical to the guard. That is orthogonal to why THIS run got interrupted (unknown — not diagnosed, not
diagnosable from the tree alone) — but it is why the recovery genuinely needed inspecting the diff by
hand rather than trusting the marker name alone.

## Files touched

`conduct.sh` (the fix, `f550d085e`), this report. No `gates/`, no `ops/conductor/` write, no touch of
`DECISIONS-LOG.md` or the frozen evidence file.

## Next

- `TODO-24RETR-P21-builder.md`'s own queue is unchanged by this round — this was an out-of-band fix to a
  rail regression discovered during orientation, not P21-pin work. Re-confirmed before starting: `D-22`
  Part B (`HOLE-1` sandbox exception) and `D-24` (the interactive `git reset` for `DECISIONS-LOG.md`) are
  both still parked to the operator, unchanged this round.
- The worktree-side `.git/exam-worktree-active` marker is stale but inert (see above) — routine
  housekeeping for whichever session next has cause to run the mutant sweep or `.git/`-level cleanup, not
  a blocker for anyone.
- Whoever next runs `sh scripts/mutants.sh --apply-all gates/conductor-rails` to pick the `f-pathspec-
  widened-to-whole-tree` acceptance mutant back up (still owed per `506f8100b`'s own commit message)
  should run it to completion, foreground, per `docs/03` §0 — this round is exactly the failure mode that
  rule exists to prevent.
