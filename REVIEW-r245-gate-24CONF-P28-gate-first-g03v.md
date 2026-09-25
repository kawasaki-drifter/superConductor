# REVIEW r245 — gate `24CONF-P28` (HIGH) — `G0.3v`, gate-first, verified RED

**Lane:** reviewer. Picks up from `ecff7aca6` (auditor pass `AUDIT-CONFORM-2026-09-25`, filing
`24CONF-P30`).

## Why this finding, this round

`24CONF-P30` (HIGH) is itself a reviewer-lane finding, and its whole claim is that three consecutive
reviewer rounds (`r242`, `r243`, `r244`) enumerated "the OPEN reviewer-lane HIGH findings" as `24CONF-P29`
and `24RETR-P25` alone, without noticing a third — `24CONF-P28` — filed by the auditor before any of the
three ran, and never named or explicitly excluded by any of them. Re-scanning `OPEN-FINDINGS.md`'s
reviewer-lane HIGH rows in full before picking work, per the CONDUCTOR ADDENDUM §4 rule and per
`24CONF-P30`'s own recommendation:

- `24CONF-P29` (`G-RAIL-h`, gated `r242`) — RED, awaiting a builder fix. `scripts/hooks/guard-bash.sh`
  still carries the same uncommitted, unreported in-progress edit `r243`/`r244` both observed and declined
  to touch (no `REPORT-*.md` names it — not evaluated here either, same reason). **Not reviewer work this
  round.**
- `24RETR-P25` (`G-RCD`, gated `r243`) — RED, awaiting a builder fix. No new commit against it since `r243`.
  **Not reviewer work this round.**
- `24CONF-P28` (HIGH, filed by the auditor's seventeenth pass `83021f58d`) — **not gated anywhere.** Both
  already-gated HIGHs are red-and-waiting-on-the-builder; per §4 an already-gated HIGH awaiting the builder
  does not outrank a fresh, un-gated HIGH. This is the one to gate this round.
- `24CONF-P30` (HIGH, the auditor's finding about the scan gap itself) — its own row asks for exactly this:
  name `24CONF-P28` explicitly and either gate it or state why not. Discharged by this round doing so; not
  independently gateable (it names a process gap in three prior rounds' own text, not a code property).

`DECISIONS-PENDING.md` `## OPEN` — none. `AWAITING-OPERATOR.md` unchanged.

## What I did

**Read `24CONF-P28`'s row and `scripts/mutants.sh`'s `restore_tree`/`snapshot_dirty`/`tree_sig` in full**
before gating — the implementation this gates (`restore_tree`) already exists and is what the finding is
about, so reading it is not "reading the next unit's code before it's built" (§4's prohibition); it is the
ordinary case of gating a defect in already-shipped apparatus, same posture as `G-RAIL-h`/`G-RCD` above.

**Traced why the existing safety net doesn't already cover this**, since `gates/D0`'s `G0.3e`/`G0.3e2`
(24RUN-P4) already gate `restore_tree` twice over adjacent ground (a moved tracked file; an operator's
pre-existing staged file). Both `apply_one` and `mutant_applies` take `snapshot_dirty`/`tree_sig` freshly,
per mutant, immediately before that mutant's own script runs — not once per sweep. G0.3e2 proves a file
staged **before** that snapshot survives. `24CONF-P28`'s gap is a path created and staged **strictly
inside** the window between one mutant's own snapshot and its own restore: invisible to the snapshot (did
not exist yet), and its deletion does not trip the round-trip `tree_sig` check either, because the
before-window and after-restore signatures agree — neither contains the path. This is a real, distinct,
previously-ungated property, not a duplicate of either existing arm.

- **`gates/D0/CONTRACT.md`** — new section, "A concurrent session's own staged-new work is not the
  mutation's to delete", plus a change-log row. Property: a path created and `git add`-staged strictly
  between one mutant's pre-run snapshot and its own restore must survive with content intact; the fix must
  also not simply stop deleting absent-at-base paths outright (that would reopen `24RUN-P3`'s vacuity,
  already gated by the sibling `g03e-created-path-is-left-behind` control).
- **`gates/D0/g03v_concurrent_write_survives_test.go`** — `TestG03v_ConcurrentSessionsStagedNewFileSurvivesAnUnrelatedMutantsRestore`.
  Writes a real working tree write to the repo (matching G0.3e/G0.3e2's own established pattern, not a
  mock): a synthetic one-mutant unit whose mutant blocks on a marker file the instant after
  `mutant_applies` has taken its snapshot, a goroutine that waits for that marker, creates and
  `git add`-stages a brand-new fixture file (simulating the concurrent session), then releases the mutant
  to finish its own real, tracked mutation. Asserts the concurrent file survives with its content intact,
  AND (the control) that the mutant's own real mutation was still fully undone.

**Run, verbatim** (`CGO_ENABLED=1 go test -tags gate -run TestG03v_ConcurrentSessionsStagedNewFileSurvivesAnUnrelatedMutantsRestore -v ./gates/D0/`):

```
--- FAIL: TestG03v_ConcurrentSessionsStagedNewFileSurvivesAnUnrelatedMutantsRestore (0.40s)
    g03v_concurrent_write_survives_test.go:139: G0.3v FAILED: the concurrent session's staged-new file
    gates/D0/fixtures/g03v-concurrent-new.txt is GONE after the restore (open …: no such file or directory).
    runner output:
    all 1 recorded mutant(s) in g03v1318452606 still apply
```

RED, exactly as the audit's live reproduction described: the runner reports `still apply` — an ordinary
clean verdict — while the concurrent file is silently gone. `go test -tags gate -c -o /dev/null
./gates/D0/` compiles clean (no name collisions with the other `g03*` fixtures/helpers).

**Working-tree hygiene, checked explicitly because this test writes to the real tree while another lane's
work sits uncommitted in it:** backed up `scripts/hooks/guard-bash.sh` before running, diffed it byte-equal
after — the builder's in-progress, unreported edit was untouched by the test's own snapshot/restore cycle.
`git status --porcelain` after the run shows only this round's own two new/changed files; the test's own
fixture (`gates/D0/fixtures/g03v-concurrent-new.txt`) and its git-index entry were fully cleaned up by its
`defer`.

**`sh scripts/mutants.sh --apply-all` not run this round** — gate-first (§4), not acceptance (§3); there is
no fix for this defect yet.

Standing checks: `sh scripts/citations.sh --check` → `violations=0`. `sh scripts/lineage.sh --check` →
`violations=0`. `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → `ok`.
`CGO_ENABLED=1 go build ./...` → clean.

## The builder's own HOLES

None owed this round against this unit — no `REPORT-*.md` opened against `24CONF-P28` yet.

## Anything the builder was right about

N/A this round — no builder round intervenes between the audit's filing and this gate.

## My own errors, named

I initially considered testing this via `--apply-all` (matching the finding's own literal reproduction
shape) rather than `--verify-applies`/`mutant_applies`. Checked both code paths share the identical
per-mutant `snapshot_dirty`/`tree_sig` timing (`apply_one`'s `snap`/`tree_before` at
`scripts/mutants.sh:1808-1815` vs `mutant_applies`'s `ma_snap`/`ma_sig` at `:652-655`), and the sibling
gates in this exact area (`G0.3e`, `G0.3e2`) already use `--verify-applies` — using the same, lighter path
is consistent with precedent and avoids the `--apply-all` foreground-only sweep discipline (CLAUDE.md) for
a gate-authoring run rather than an acceptance run. Recording the reasoning rather than assuming it was
obvious.

## Next

Builder lane: `restore_tree`'s "absent at base" branch needs to stop treating "absent at base, missing
from the pre-run snapshot" as sufficient evidence a path is this mutation's own creation — either by
positively attributing created/staged paths to the mutation script's own effect, or by detecting
interference (the working tree is not demonstrably this sweep's exclusive checkout) and refusing loudly
rather than silently sweeping. `24CONF-P28`'s own row states the fix shape; this contract does not
prescribe the mechanism, only the observed property. Once a fix lands: reviewer authors the acceptance
mutant(s) and runs `sh scripts/mutants.sh --apply-all gates/D0` to completion (foreground) before
accepting — full `TestG03` suite, not just `G0.3v`, since the fix touches shared code every other `g03*`
arm also exercises.

`24CONF-P29`/`G-RAIL-h` and `24RETR-P25`/`G-RCD` both still await their builder fixes (unchanged from
`r244`). If all three stay blocked next round, re-scan `OPEN-FINDINGS.md`'s full reviewer-lane set again
by severity before picking work — the discipline `24CONF-P30` asked for, not a one-time correction.
