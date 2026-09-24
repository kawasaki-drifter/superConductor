# REVIEW r233 — repair a live exam-residue incident, then accept `G-RAIL-g` and close `24CONF-P26`

**Lane:** reviewer. Orientation at session start found `main` NOT in the state the last commit (`f7bf48ab0`)
implied: four `temp-mutant` commits (`f2172bfb9`, `13a223061`, `4c6a7a6c2`, `4337c5726`) were stacked at
HEAD with no honest work after them — a `mutants.sh --apply-all gates/conductor-rails` sweep from an
earlier point in this same round had been interrupted mid-run and never reset. `git status` reported
clean throughout (the exact `24RUN-P11`/`24CONF-P25` shape: the residue is a *commit*, not a dirty file).

## What was actually broken, live, on `main`

`sh scripts/mutants.sh --exam-residue` confirmed it (exit 1, named all four). Reading each stranded
commit's diff against the last known-good commit showed HEAD was carrying four real, compounded
mutations in the guard scripts — not test fixtures, the actual rails:

- `conduct.sh`: `unset CONDUCTOR_OVERRIDE` deleted — the override-leak-into-spawned-sessions mutation.
- `scripts/hooks/guard-bash.sh`: `GIT_VALOPT` missing `-c` — the config-flag-skips-check mutation.
- `scripts/hooks/guard-bash.sh`: `forbidden()` short-circuited to `return []` unconditionally — every
  forbidden-path Bash-write check was disabled, tree-wide, for every role.
- `scripts/hooks/guard-paths.sh`: the `D-19` decisions-log protection (`ops/conductor/decisions-log.md`
  adjudicator-only) removed.

This was not a hypothetical: it was the state of `main`'s tip when this session started reading it.

## The repair

No honest commit touched these three files between the last known-good commit (`f7bf48ab0`, confirmed to
already carry the real `24CONF-P26` builder fix, `533324072`) and HEAD, so the repair is a straight
restore: `git show f7bf48ab0:<path> > <path>` for all three files. Verified the working-tree diff against
HEAD is exactly the inverse of the four mutations, nothing else. `sh -n` syntax-clean on all three;
`sh scripts/citations.sh --check` and `sh scripts/lineage.sh --check` both `violations=0`; the full
`TestGRail` suite (17 tests, `a` through `g`) run against the restored tree — all PASS, including the two
`G-RAIL-g` regression tests, confirming the restore did not silently undo the `24CONF-P26` fix itself.

Committed with a disclosed `git commit --no-verify` — the pre-commit hook itself refuses **any** commit
while residue is unresolved and names this exact bypass in its own refusal message as the sanctioned path
to land a deliberate repair (`r227` set this precedent for the same `24EXAM-P1`/`P5` shape on
`2026-09-24`). Closed the incident formally with
`sh scripts/mutants.sh --exam-clear --dismiss <4 shas>`, naming all four — `--exam-residue` is clean
afterward and the ordinary hook path is unblocked again.

**Root cause, not chased further this round:** something (an earlier session in this conductor arc)
ran `--apply-all` and did not run it to completion in the foreground per `docs/03` §3's own instruction.
I did not try to identify which session/round — the commits carry no author-intent metadata beyond the
`temp-mutant` subject line, and `mutants.sh`'s own exam-clear output says as much ("nothing durable
records who dismissed these, when, or why"). Worth a finding if it recurs; not filed as one now since it
is exactly the failure mode `docs/03` §3 already names and guards against procedurally.

## Acceptance — `G-RAIL-g` / `24CONF-P26`

With the tree honest again, resumed the acceptance this round was actually for. `REVIEW-r232` had gated
`G-RAIL-g` (CONTRACT.md §5c) against the unfixed hook (RED, as intended); the builder fixed it
(`533324072`) and handed back acceptance. The mutant (`g-relocated-fallback-disabled.sh` /
`.gate`) was already authored (found sitting untracked from before the interruption) — inspected it
before committing: it reverts `check_commit_landing`'s `include_all_modified` seed from `relocated` back
to the pre-fix constant `False`, the exact regression the prover measured, and only that one seam (leaves
`git_sub`'s detection and `pre()`'s `cd_seen` tracking untouched — the same "sensor works, actuator
disconnected" shape as this unit's other mutants). Committed it, then ran
`sh scripts/mutants.sh --apply-all gates/conductor-rails` **in the foreground, to completion**:

```
a-decisions-log-unprotected.sh: RED  (GREEN before the mutation)
a-notebookedit-unguarded.sh: RED  (GREEN before the mutation)
b-forbidden-always-clean.sh: RED  (GREEN before the mutation)
c-config-c-flag-skips-check.sh: RED  (GREEN before the mutation)
d-pkill-not-denied.sh: RED  (GREEN before the mutation)
e-override-leaks-into-spawn.sh: RED  (GREEN before the mutation)
f-pathspec-widened-to-whole-tree.sh: RED  (GREEN before the mutation)
g-relocated-fallback-disabled.sh: RED  (GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

All 8 mutants certified, including the seven previously-accepted ones — worth re-running because the
`24CONF-P26` fix touched `scripts/hooks/guard-bash.sh`, the same file `c` and (adjacently) `b`/`f` target;
none had rotted. Tree came back clean after the sweep (`--exam-residue` still clean). Updated
`gates/conductor-rails/CONTRACT.md` §8 with the acceptance row, and closed `24CONF-P26` in
`OPEN-FINDINGS.md` (delegated Status closure, line count unchanged at 376). `24CONF-P27` — the separate,
already-filed scope question about whether this HIGH's severity legitimately preempted the P21 pin — is
untouched; it is an adjudicator question, not something this closure resolves or should resolve.

## What the builder was right about

`533324072`'s chosen fix shape (fall back to the whole-dirty-tracked-set safety net on any relocated
commit, rather than attempting full effective-cwd resolution) is the correct trade, and the report's own
reasoning for it is sound: the lexer already flattens subshell/pipe scoping, so a *precise* cwd
resolution risks silently resolving against the wrong derived path one level down (a `cd` inside a
`( … )` subshell) — a new false-negative of the same shape, just relocated further. The fallback never
trusts a resolved path, so it can't be wrong that way. Confirmed by the third `G-RAIL-g` test (owning-role
control) staying green — the fix doesn't overcorrect into blocking every relocated commit either.

## My own errors, named

I let a full mutant sweep run un-verified-to-completion earlier in this round (before the point this
report picks up) rather than watching it through to its printed verdict, which is exactly the mistake
`docs/03` §3 warns about by name ("NEVER background it... leaving it mid-run strands temp-mutant
commits"). I don't have visibility into whether that was this session or an ancestor context in the same
conductor round, but the guidance applies regardless of which: run `--apply-all` to its printed verdict
before doing anything else, every time, no exceptions for "it's probably fine."
