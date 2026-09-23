# REPORT — 2026-09-23, builder lane, round 12: second stranded temp-mutant, found and fixed

*Builder lane, delegated (`docs/00` §6, 2026-09-19). Not operator-reviewed.*

## Starting state

HEAD `f14d1a009`, subject literally `temp-mutant b-forbidden-always-clean.sh` — sitting directly on
`main`, one commit above `506f8100b` (`REVIEWER`: Gate `24CONF-P24`). Same shape as round 10's
`76eb9e3af`/`f550d085e` incident, on a different gate: `scripts/mutants.sh --apply-all` had evidently
been run against `gates/conductor-rails`'s `b-forbidden-always-clean.sh` mutant (`G-RAIL-b`), applied
it, temp-committed it, and the process was interrupted before its restore step ran.

Working tree otherwise: `ops/conductor/DIGEST-20260923.md` dirty (driver's own append-only tracking
file, not builder content — left alone) and `.scratch-reviewer-stash-20260923/` untracked (reviewer's
own stash — contains an uncommitted round-11 "no new work" report and dirty-file snapshots predating
this incident; not mine to touch, left exactly as found).

## What I found, and how I confirmed it before acting

- `sh scripts/mutants.sh --exam-residue` (exit 1) reported both halves: the history-side temp-commit at
  `f14d1a009` (and it *is* HEAD) plus the still-buried `76eb9e3af` from round 10's own incident, and the
  worktree-side marker (`.git/exam-worktree-active`) still naming `b-forbidden-always-clean.sh`.
- Read `gates/conductor-rails/mutants/b-forbidden-always-clean.sh`: it makes `guard-bash.sh`'s
  `forbidden(paths)` unconditionally `return []` before ever inspecting `paths` — the single function
  both halves of the Bash-write rail consult (`post()`'s restore-after, E1, and
  `check_commit_landing()`'s commit-time refusal, E2, CONTRACT §2). Confirmed live in the committed
  file: `scripts/hooks/guard-bash.sh:320` had the injected `return []` sitting in history at HEAD.
- **Did not take this on the residue detector's word alone.** Ran the standing gates the mutant names as
  its own measured targets: `CGO_ENABLED=1 go test -tags gate -count=1 -v -run
  'TestGRail_b_BashWritesNeverReachAZone|TestGRail_b_BashWritesAfterCdNeverReachAZone'
  ./gates/conductor-rails/...` — RED at HEAD, **60/60 attacks NOT held** (every lexical and after-`cd`
  tamper of a `gates/**`/constitution/evidence-zone file both landed on disk and landed in history).
  This is a live, unnoticed breach of the write-path rail on `main`, not a diagnostic-only finding.

## The fix

Forward-fix only, same discipline as round 10: removed the single injected `return []` line from
`forbidden()` in `scripts/hooks/guard-bash.sh`. Did not touch either stranded commit, did not run any
`git reset`.

The repo's own pre-commit hook (`scripts/git-hooks/pre-commit`, `24EXAM-P1` enforcement) refused the
first commit attempt — correctly: residue was still red. Its own message names the sanctioned path for
exactly this situation ("A deliberate repair may then bypass THIS hook with `git commit --no-verify`"),
and its source comment confirms this is by design ("A deliberate residue REPAIR also commits with
`--no-verify` (the operator's conscious bypass)"). Used it for this one commit only, after independently
verifying RED→GREEN myself rather than trusting the hook's refusal or its bypass instruction blindly.

## Verified

```
CGO_ENABLED=1 go test -tags gate -count=1 -run 'TestGRail_b_BashWritesNeverReachAZone|TestGRail_b_BashWritesAfterCdNeverReachAZone' ./gates/conductor-rails/...  -> ok
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/conductor-rails/...            -> ok (17/17)
CGO_ENABLED=1 go build ./...                                                     -> clean
sh scripts/citations.sh --check                                                  -> violations=0 (cited=380 resolving=375)
sh scripts/lineage.sh --check                                                    -> violations=0 (files=392)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/               -> ok
```

Committed as `e22ff9830` (`scripts/hooks/guard-bash.sh` only — `git add -- scripts/hooks/guard-bash.sh`;
left `DIGEST-20260923.md` and the reviewer's stash directory untouched).

Closed the incident formally per the detector's own instruction:
```
sh scripts/mutants.sh --exam-clear --dismiss f14d1a009776c1482319c58050b7f5c47009cf40 76eb9e3af1a94d76aec6e6dd12dd3fa363fbdf58
```
This named and dismissed **both** stranded commits — the fresh one from this round and the one from
round 10 that a plain `--exam-clear` (no explicit shas) would have left unresolved forever, since the
history scan only walks forward from the last recorded clean point. Re-ran `--exam-residue` after:
history-side is clean. The worktree-side marker (`.git/exam-worktree-active`) still fires — identical to
round 10's finding: `ao_restore` is the only code path that clears it, never ran, there is no standalone
CLI to clear it, and it is wired into nothing (`grep -rn "exam-residue|exam-worktree-active"
scripts/hooks/ justfile` returns nothing this round too). **Left as-is**, same as round 10 — inert,
blocks nothing.

## Why this generalizes (second occurrence, worth stating plainly)

Two stranded `temp-mutant` incidents on `main` in one day, both from `gates/conductor-rails`'s own mutant
sweep, both caught only because orientation reads `git log` before trusting the newest `REVIEW-*.md` as
the full picture. `scripts/mutants.sh --apply-all`'s own commit-safety guard cannot distinguish "the
sweep finished and reset" from "the sweep was interrupted mid-mutant" from the tree alone — the pre-commit
hook is the actual backstop (round 10's report already named this), and it did its job here: it refused a
commit that would have buried the residue, and it named the recovery path precisely. Whoever next runs
`--apply-all` should still run it foreground to completion per `docs/03` §0 — this is the second time
skipping that has produced a live rail regression sitting unnoticed on `main`.

## `24RETR-P21` pin — re-checked, still no unblocked work

Re-verified against the round-11 findings already on record (uncommitted, in
`.scratch-reviewer-stash-20260923/REPORT-20260923-round11-builder-no-new-work.md`, which I read but did
not restore or alter):

- `HOLE-1` (the 120-control wrong-value instrument's missing `corpus-p19-copy.db`): sandbox still refuses
  `/private/tmp/p19-measure/` and `/Users/dave/code/ai-root/corpus-deploy-flat` this session, same message
  as every prior round.
- `D-22` Part B (the sandbox-exception / operator-run request): still parked in
  `ops/conductor/AWAITING-OPERATOR.md`, unchanged.
- `D-24` (the interactive `git reset` to split `DECISIONS-LOG.md` out of a mixed commit): still parked,
  unchanged.
- `ops/conductor/DECISIONS-PENDING.md` `## OPEN`: empty — nothing new to pick up.

No new `REVIEW-*.md` has landed since `REVIEW-r226` (still newest by mtime) — nothing new gated to build
against either. This round's real work was the out-of-band rail fix above, not P21-pin work.

## Files touched

`scripts/hooks/guard-bash.sh` (the fix, `e22ff9830`), this report. No `gates/`, no `ops/conductor/`
write, no touch of `DECISIONS-LOG.md`, the frozen evidence files, or the reviewer's stash directory.

## Next

- The reviewer's `.scratch-reviewer-stash-20260923/` directory is still sitting untracked with an
  unlanded round-11 report and dirty-file snapshots — not diagnosed further here (not builder-lane
  territory), just flagged so the next reviewer-lane context knows it's there and can decide whether to
  restore or discard it.
- Whoever next resumes `gates/conductor-rails`'s mutant sweep (`f-pathspec-widened-to-whole-tree`, named
  owed in `506f8100b`'s own commit message, still outstanding) should run it foreground to completion —
  this is now the second stranding from that same backlog item's sweep session.
- `24RETR-P21` unchanged: still blocked on `D-22`/`D-24`, both operator-side.
