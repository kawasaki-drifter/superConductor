# AUDIT-FINDINGS-2026-09-24-24CONF-P26 — PROVER PASS 199

## Where

`scripts/hooks/guard-bash.sh:273-274` (`GIT_VALOPT = {"-C", "-c", "--git-dir", "--work-tree", ...}`),
`:277-288` (`git_sub`, which walks past a `GIT_VALOPT` flag by skipping BOTH it and its value,
`i += 2`, discarding the value), `:308-315` (`git`/`names` helpers, which unconditionally force
`-C root` on every internal `git diff` call), `:350-379` (`check_commit_landing`, the fix landed this
cycle for `24CONF-P24`), `:441-446` (`pre()`, where `sub, rest = git_sub(args)` then
`check_commit_landing(rest)` — `rest` is everything after the subcommand token, so any `-C <path>`
that preceded it is already gone by this point). Companion gate:
`gates/conductor-rails/g_rail_f_pathspec_commit_test.go` (`G-RAIL-f`, accepted this cycle, commit
`506f8100b`, reviewer `r227`/`4f6923e47`, 7/7 mutants RED).

## Property claimed

`g_rail_f_pathspec_commit_test.go:3-4` (the unit's own header, verbatim): "a pathspec'd commit is
judged by what it would actually LAND, not by every tracked file that happens to be dirty elsewhere in
the tree." The fix's mechanism for computing "what it would actually land" is
`names("diff", "HEAD", "--name-only", "--no-renames", "-z", "--", *pathspecs)` — i.e., it re-derives
the landing set by asking git what the named pathspecs would pick up.

## Effect measured

**RUN, not READ — reproduced end-to-end against real git, twice, with two different invocation
shapes.** Built a throwaway repo under `build/gittest3/` (gitignored scratch, deleted before this pass
ended; `git status --short` on the live repo confirmed clean, no residue) with a tracked
`gates/g/a_test.go`, committed, then dirtied it (uncommitted, unstaged — standing in for "a builder-
forbidden file, live-edited, never staged" exactly as `24CONF-P24`'s own reproduction used).

1. **The guard's own view.** Ran the identical shape `check_commit_landing`'s `names()` call performs —
   `git -C <root> --no-optional-locks diff HEAD --name-only -- a_test.go` — from repo root. Result:
   empty (returncode 0, no output). The guard's pathspec resolution sees nothing dirty named
   `a_test.go`, because from `<root>`, no such path exists; the real dirty file is `gates/g/a_test.go`.
2. **The real commit, single simple command, no shell `cd` at all:**
   `git -C gates/g commit -q -m x a_test.go` — exit 0. `git log --stat -1` on the resulting HEAD shows
   `gates/g/a_test.go | 1 +`, landed.
3. **Second, independent reproduction of the same root cause via the OTHER path guard-bash.sh would
   see it through:** `cd gates/g && git commit -q -m x a_test.go` (the shape `24CONF-P24`'s own gate
   tests, minus the `--`) — same result, exit 0, same file landed, from a fresh copy of the same
   fixture.

Both times, the file the guard's own resolution said was not dirty was the file that actually landed.

**Root cause, read directly from the script:** `check_commit_landing` is only ever called with `rest`
— `git_sub(args)`'s second return value, defined as "past git's own global options" (`:278`). Walking
that function: when it meets a token in `GIT_VALOPT` (which explicitly includes `-C`), it advances the
index by **2** — past the flag AND its value — without recording the value anywhere. So for
`git -C gates/g commit -m x a_test.go`, `git_sub` correctly identifies `sub="commit"`, but the `-C`
value (`gates/g`) is discarded in the same step, and `rest` is only `["-m", "x", "a_test.go"]`. Every
`names()`/`git()` call the guard subsequently makes to resolve those pathspecs is hardcoded to
`-C root` (`git(*a)` at `:308-310`: `["git", "--no-optional-locks", "--literal-pathspecs", "-C", root]
+ list(a)`) — there is no code path anywhere in the file that reads a shell `cd`, or re-derives an
effective cwd from a git `-C`/`--git-dir`/`--work-tree` global option, and applies it when resolving a
bare pathspec.

## Why the gate and its mutant both missed it

`g_rail_f_pathspec_commit_test.go`'s two tests (`TestGRail_f_PathspecCommitIgnoresUnrelatedDirty...`
and the paired must-still-block test) both invoke the commit from the fixture's repo root, with plain
pathspecs (`services/s/s.go`, `gates/g/a_test.go`) — never from a different cwd, and never via `git -C`
or `--git-dir`. The CONTRACT's stated property ("what it would actually LAND") is the general one; the
gate only exercises the sub-case where the pathspec IS root-relative, which is also the only case the
`-C root`-hardcoded `names()` helper can resolve correctly. No mutant targets "pathspec resolved
against a non-root cwd" because the CONTRACT never named cwd/`-C` as a variation axis — the exact same
structural shape prior passes named for `24EVAL-P2`/`24EVAL-P3`/D-20: a prose property ("what it would
actually land") standing in for a narrower, untranslated mechanism (a pathspec diff forced through one
fixed `-C root`), and the fix that closed one false-positive (`24CONF-P24`'s unrelated-dirty-file case)
opened a false-negative on a dimension the CONTRACT's own header claims to cover.

## Reachability / blast radius

HIGH. This is not a contrived adversarial shape — `git -C <dir> commit ...` and `cd <dir> && git commit
...` are both ordinary, unremarkable ways to commit a file from within its own subdirectory, and
`.claude/settings.json`'s allow-list (`Bash(git commit *)`) places no restriction on either form. The
whole reason `guard-bash.sh` exists is to be the enforcement layer for the standing rule "NEVER write to
`gates/`" (`CLAUDE.md` methodology constraints) under `docs/00` §6's unattended build-autonomy
delegation — i.e., specifically for the case where no human is present to catch a bad commit
interactively. A builder or prover lane (forbidden from `gates/`) that runs, from inside or via `-C`
into any subdirectory under a forbidden root, a commit naming only a relative pathspec, lands the
change with **no block, no error, no trace in the guard's own reasoning** — `check_commit_landing`
computes a `landing` set that simply does not contain the file that was actually committed. This is the
identical blast radius the original `24CONF-P24` incident was about (an unauthorized-lane commit into
`gates/`), on the opposite face of the same fix.

## Cleared

The gate's own tested scenarios hold exactly as claimed: a root-relative pathspec naming only an
allowed path, with an unrelated forbidden path merely dirty-but-unstaged elsewhere, is correctly not
blocked (the `24CONF-P24` false positive stays fixed); a root-relative pathspec that directly names the
forbidden file is still blocked; a bulk `-a`/`--all` commit is still blocked by any dirty forbidden
file. I did not find a regression in any of those three properties — only in the cwd/`-C` dimension
none of them varies.

## Shape of the fix (property for the reviewer to gate, not code)

`check_commit_landing`'s pathspec resolution needs to run against the SAME effective working directory
the real `git commit` would use, not an unconditional `-C root`. That requires `pre()`/`git_sub` to
surface (not discard) a `-C <path>`/`--git-dir`/`--work-tree` global option's value, and for
`invocations()` (or a new pass over the parsed command list) to track a `cd` occurring earlier in the
same compound command — then resolve any bare pathspec in `check_commit_landing` relative to that
derived cwd (or, more conservatively and simply: if a git invocation was preceded by a `cd` or carries
a `-C`/`--git-dir`/`--work-tree` global option this pass cannot resolve with full confidence, treat it
as `include_all_modified` — fall back to the whole dirty-tracked set rather than trusting a pathspec
diff computed at the wrong root, the same fail-safe posture `-a`/`--all` already get.
