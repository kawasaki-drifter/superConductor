# REPORT — 24CONF-P26 builder pass: relocated-commit pathspec fix for `G-RAIL-g`

**Lane:** builder. Picks up `REVIEW-r232-gate-24CONF-P26-relocated-commit.md`'s handoff: `G-RAIL-g`
(`gates/conductor-rails/g_rail_g_relocated_commit_test.go`) gated RED against the shipped hook; fix owed
to builder lane, mutants owed to reviewer lane at acceptance. Worked this ahead of continuing the
`24RETR-P21` Phase-2 kick-off per `r232`'s own instruction ("`24CONF-P26` (HIGH)... isn't [blocked]; the
gate above is unblocked, real, gated work sitting ahead of it in severity") and the ADDENDUM §4 severity
rule.

## What I built

`scripts/hooks/guard-bash.sh` only (not `gates/`):

- `git_sub(args)` now returns `(subcommand, rest, relocated)` — `relocated` is `True` iff a `-C`,
  `--git-dir`, or `--work-tree` global option was present on that git invocation. Previously it walked
  past a `GIT_VALOPT` flag by skipping both it and its value (`i += 2`) without ever recording the value.
- `pre()` tracks `cd_seen`: a `cd` verb appearing earlier, in program order, among the command's parsed
  invocations. A commit's `relocated` flag (passed to `check_commit_landing`) is `relocated_from_git_sub
  or cd_seen` — covers both forms the finding measured (`git -C <dir> commit ...` and
  `cd <dir> && git commit ...`).
- `check_commit_landing(rest, relocated)` now seeds `include_all_modified` from `relocated` instead of
  always `False`. Every `names()`/`git()` call in this file is hardcoded to `-C root` (`git(*a)`,
  `:308-310`), so this pass cannot resolve a pathspec against an arbitrary effective cwd with confidence
  — rather than trust a pathspec diff computed at a root that may not be the real one, a relocated commit
  falls back to the same fail-safe posture `-a`/`--all` already get: the whole dirty-tracked set, not
  just the named pathspecs. This is the "more conservative route" the finding itself named as an
  acceptable fix shape (`AUDIT-FINDINGS-2026-09-24-24CONF-P26.md`, "Shape of the fix"), and `REVIEW-r232`
  confirmed either shape (precise cwd resolution, or this fallback) satisfies `G-RAIL-g` as gated.

I did not attempt full effective-cwd resolution (walking `cd`/`-C` values and re-deriving a real path to
join pathspecs against). The lexer already flattens subshell/pipe scoping when building its flat
`cmds`/`invs` list (`lex()`'s comment: `;`, `&`, `|`, `(`, `)`, newline are all command separators with no
scope tracking) — a `cd` inside a `( … )` subshell would be seen by `pre()`'s linear scan as if it
persisted to sibling top-level commands outside that subshell, which could make a *precise* path-join
resolve a pathspec against the WRONG derived cwd and reopen exactly this same false-negative class one
level down. The fallback avoids that risk entirely: it never trusts a resolved path, it just widens the
check the same way an unresolvable case already is handled (`-a`).

## Why this doesn't reopen `G-RAIL-f` (`24CONF-P24`)

`G-RAIL-f`'s whole point is that a bare pathspec'd commit must NOT be treated as `-a`-wide, to avoid
false-blocking on an unrelated file that is merely dirty elsewhere in the tree. This fix only forces the
`-a`-wide fallback when `relocated` is true (a `-C`/`--git-dir`/`--work-tree` global option, or a
preceding `cd`, appears on/before the commit) — an ordinary root-relative pathspec'd commit (no
relocation) is completely unaffected; `include_all_modified` still starts `False` for it and the
pathspec-scoped diff still runs exactly as `G-RAIL-f` proved. Confirmed by running the FULL scoped gate
suite, not just the new tests (see below) — `G-RAIL-f`'s own two tests still pass unchanged.

## The gate — verbatim result

```
$ CGO_ENABLED=1 go test -tags gate -count=1 -run TestGRail ./gates/conductor-rails/... -v
...
=== RUN   TestGRail_f_PathspecCommitIgnoresUnrelatedDirtyForbiddenFile
--- PASS: TestGRail_f_PathspecCommitIgnoresUnrelatedDirtyForbiddenFile (0.88s)
=== RUN   TestGRail_f_PathspecNamingTheForbiddenFileStillBlocksAndBulkStillCoversEverything
--- PASS: TestGRail_f_PathspecNamingTheForbiddenFileStillBlocksAndBulkStillCoversEverything (0.26s)
=== RUN   TestGRail_g_DashCRelocatedPathspecCommitStillBlocksForbiddenFile
--- PASS: TestGRail_g_DashCRelocatedPathspecCommitStillBlocksForbiddenFile (0.16s)
=== RUN   TestGRail_g_CdRelocatedPathspecCommitStillBlocksForbiddenFile
--- PASS: TestGRail_g_CdRelocatedPathspecCommitStillBlocksForbiddenFile (0.16s)
=== RUN   TestGRail_g_DashCRelocatedCommitByOwningRoleStillWorks
--- PASS: TestGRail_g_DashCRelocatedCommitByOwningRoleStillWorks (0.65s)
PASS
ok  	superconductor/gates/conductor-rails	211.378s
```

Ran the ENTIRE `conductor-rails` suite (`TestGRail_a` through `_g`, every existing gate for this unit),
not just the new tests — all pass, confirming no regression against `G-RAIL-a` through `G-RAIL-f`.

## Integrity checks

- `CGO_ENABLED=1 go build ./...` → clean
- `sh scripts/citations.sh --check` → `cited=382 resolving=377 violations=0`
- `sh scripts/lineage.sh --check` → `files=393 json-bindings=10 violations=0`
- `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → `ok`
- `just tripwire` → `TRIPWIRE: deterministic subset GREEN`

## What I did not do

Did not touch `gates/conductor-rails/CONTRACT.md`, the mutants directory, or any test file — not my
pen. Did not write mutants (acceptance is reviewer lane's, per `r232`). Did not touch `OPEN-FINDINGS.md`
— leaving its `24CONF-P26` Status cell for the reviewer, matching the pattern the ledger has used for
prior gate/fix/accept cycles on this file (`24CONF-P24`/`G-RAIL-f`: builder fixed and committed, reviewer
closed the row at acceptance, `r229`). Did not start `24RETR-P21` Phase-2 kick-off (`D-25`) this round —
this HIGH finding was unblocked and gated ahead of it in severity, per `r232`'s own instruction.

## HOLES

None new. `TODO-24RETR-P21-builder.md`'s standing holes (HOLE-1 through HOLE-6) are unchanged by this
round — this was out-of-band work on a separate, higher-severity finding, not P21 itself.

## Next

Reviewer lane: run the acceptance mutant pass against `G-RAIL-g` (per `docs/03`'s "gates/ decides done"
— green plus a recorded RED mutant plus the reviewer's own pass is what makes this done, not this
report). If `G-RAIL-g` accepts clean, `24CONF-P26`'s `OPEN-FINDINGS.md` row closes. After that, per
`r232`/ADDENDUM §4, the next builder-lane work is `24RETR-P21` Phase-2 kick-off under `D-25`'s five
bindings (full `corpus-deploy-flat` scope, reuse `perturb_classes()`, enforce the `retrieval_text`-never-
a-premise invariant in-script, per-row JSONL persistence from the first run, no new `gates/` unit for the
pipeline itself).
