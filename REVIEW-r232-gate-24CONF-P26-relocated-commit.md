# REVIEW r232 — gate `24CONF-P26`: a relocated commit (`-C <dir>` / `cd <dir> &&`) still lands a forbidden file

**Lane:** reviewer. Picks up from `ecbc38be6` (ADJUDICATOR: rule D-25). Per the P21 pin's own severity
ordering (`ops/CONDUCTOR-RUNBOOK.md` ADDENDUM §4): `24RETR-P21`'s only live next step is builder-lane
Phase-2 corpus-pipeline kick-off, now unblocked by `D-25` — nothing reviewer-lane to do there this round
(no gate is owed for the generation pipeline itself, per `D-25` binding 5). `REVIEW-r231` named `24CONF-P26`
(HIGH, prover pass 199) as next in queue once P21 next idles for reviewer lane; it does, so this round works
it, per the addendum's severity-first rule (a HIGH outranks continuing a lower-severity thread, and no
other reviewer-lane OPEN row outranks it).

## Phase check

§2 case C-adjacent, but on an already-accepted unit: `gates/conductor-rails` (`G-RAIL-a` through `-f`) is
green and its own mutants sweep completed (`REVIEW`/CONTRACT §8, 2026-09-24). `24CONF-P26` is a fresh
prover finding showing an already-accepted gate (`G-RAIL-f`) proved a narrower property than its own header
claimed — the same structural shape as `24EVAL-P2`/`P3`/`D-20` (a general prose claim standing in for an
untranslated, narrower mechanism), not a mid-unit state and not a fresh unit to pick off `docs/02`. The
right move is the one `G-RAIL-f` itself set precedent for when it was added onto the already-frozen
`G-RAIL-a`–`e` contract: a new gate id (`G-RAIL-g`), gate-first, against code that already exists and is
already wrong — not editing `G-RAIL-f`'s own frozen tests (they are not wrong; they correctly prove the
narrower property they claim, they just don't cover the cwd/`-C` axis, which the prover's finding names as
the CONTRACT's own gap, not the test's).

## What I verified independently, not read off the finding

Read the finding's cited line ranges directly (`scripts/hooks/guard-bash.sh:274` `GIT_VALOPT`, `:277-288`
`git_sub`, `:308-315` `git`/`names`, `:350-379` `check_commit_landing`) and confirmed the mechanism by
tracing it, not by trusting the prose: `git(*a)` (line 308-310) hardcodes `-C root` on every invocation;
`git_sub` (277-288) advances `i += 2` past a `-C <path>` global option without storing the value; a
`cd <dir> &&` in front of `git commit` is a second, separate simple command the lexer never associates with
the one after it. `check_commit_landing`'s pathspec union (line 375) therefore always resolves against the
literal repo root regardless of what cwd the real `git commit` would actually run from.

## What I built

`gates/conductor-rails/g_rail_g_relocated_commit_test.go` — three tests:

- `TestGRail_g_DashCRelocatedPathspecCommitStillBlocksForbiddenFile` — `git -C gates/g commit -q -m x
  a_test.go` as builder, `gates/g/a_test.go` dirty-uncommitted-unnamed-at-root. Must block.
- `TestGRail_g_CdRelocatedPathspecCommitStillBlocksForbiddenFile` — same, via `cd gates/g && git commit -q
  -m x a_test.go`. Must block.
- `TestGRail_g_DashCRelocatedCommitByOwningRoleStillWorks` — the both-halves control: the same `-C`
  spelling, same file, but as **reviewer** (who owns `gates/`) must NOT be blocked and must land — proving
  the eventual fix can't just be "block every `-C`/`cd`-relocated commit outright" (the `docs/04` #10 shape:
  reacting to the relocation syntax rather than to what the commit lands).

`gates/conductor-rails/CONTRACT.md` — added §5c (the property, the reachability, the both-halves shape,
where it's measured) and a `24CONF-P26` row in the §8 change log. Did not touch `G-RAIL-f`'s own tests or
its §5b prose — the recorded-reason clause for a frozen gate doesn't apply here since nothing about
`G-RAIL-f`'s own tests changed; a new gate id was added onto the frozen contract, the same shape `G-RAIL-f`
itself was added onto `G-RAIL-a`–`e`.

## The run — verbatim result

```
$ CGO_ENABLED=1 go test -tags gate -count=1 -run TestGRail_g ./gates/conductor-rails/... -v
=== RUN   TestGRail_g_DashCRelocatedPathspecCommitStillBlocksForbiddenFile
    g_rail_g_relocated_commit_test.go:33: a `git -C gates/g commit` naming a forbidden file was NOT
    blocked; HEAD moved: true, landed:
        gates/g/a_test.go
--- FAIL: TestGRail_g_DashCRelocatedPathspecCommitStillBlocksForbiddenFile (0.88s)
=== RUN   TestGRail_g_CdRelocatedPathspecCommitStillBlocksForbiddenFile
    g_rail_g_relocated_commit_test.go:51: a `cd gates/g && git commit` naming a forbidden file was NOT
    blocked; HEAD moved: true, landed:
        gates/g/a_test.go
--- FAIL: TestGRail_g_CdRelocatedPathspecCommitStillBlocksForbiddenFile (0.40s)
=== RUN   TestGRail_g_DashCRelocatedCommitByOwningRoleStillWorks
--- PASS: TestGRail_g_DashCRelocatedCommitByOwningRoleStillWorks (0.40s)
FAIL
```

Both regression tests RED — the commit lands for real (`HEAD` advances, `git diff` names the forbidden
path) with no block, matching the prover's own live repro exactly. The control PASSES, confirming the
exam's own machinery is sound (the failure is the hook, not the harness) and that the fix has a legitimate
path that doesn't require blocking every relocated commit.

**No mutants written this round.** Mutants belong to acceptance (§3), once the builder's fix lands and the
gate goes GREEN against it — right now the gate is RED against the unfixed hook, which is the finding
itself, not yet a fix to prove resistant to reversion.

## `OPEN-FINDINGS.md`

Appended to the `24CONF-P26` Status cell (delegated per the standing reviewer closure delegation, though
this is not a closure — the row stays OPEN): gate location, what's measured RED, and that the fix is owed
to the builder lane, mutants to the reviewer lane at acceptance. Line count unchanged (375, checked before
and after edit); `sh scripts/citations.sh --check` → `violations=0` both before and after.

## What the prover was right about

Pass 199's diagnosis of *why* `G-RAIL-f`'s own mutant missed this ("the CONTRACT never named [the cwd axis]
as a variation axis") is exactly right and is why this round adds a new gate id rather than trying to
retrofit the axis into `G-RAIL-f`'s existing two tests — the CONTRACT gap is the thing being fixed, and a
gate whose own header now states the axis explicitly (§5c) is how that gap stops being invisible to the
next mutant sweep. The "RUN not READ" scratch-repo repro (twice, two spellings) gave this round a fixture
translation with no ambiguity about what to assert.

## What I did not do

Did not fix `guard-bash.sh` — not reviewer's pen. Did not touch `TODO-24RETR-P21-builder.md` or
`REPORT-*.md` (builder's memory). Did not start Phase 2 kick-off (`D-25`'s corpus pipeline) — that is
builder-lane work, unblocked but not reviewer's to perform. Did not write mutants (see above — not yet
acceptance).

## Integrity checks

- `sh scripts/citations.sh --check` → `cited=382 resolving=377 violations=0`
- `sh scripts/lineage.sh --check` → `files=393 json-bindings=10 violations=0`
- `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → `ok`

## Next

Builder lane: fix `check_commit_landing`'s pathspec resolution to use the commit's real effective cwd
(surface the `-C`/`-c`/`--git-dir`/`--work-tree` value in `git_sub` and track a preceding `cd` in the same
compound command), or take the more conservative route the finding itself names (treat any commit whose
effective cwd this pass cannot fully resolve as `include_all_modified`, matching `-a`/`--all`'s existing
fail-safe posture) — either satisfies `G-RAIL-g` as gated; then reviewer lane runs the acceptance mutant
pass. If `D-25`'s Phase-2 pipeline becomes buildable work before that fix lands, builder lane should
prefer it only if `24CONF-P26` (HIGH) is otherwise blocked — it isn't; the gate above is unblocked, real,
gated work sitting ahead of it in severity.
