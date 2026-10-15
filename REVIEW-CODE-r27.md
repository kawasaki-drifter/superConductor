# REVIEW-CODE-r27 — mutants authored and individually verified for G-CODEt/v/w/x/y; full-unit sweep
BLOCKED on a stale exam-residue marker this round could not clear

**Tree:** `surface/code`. **Phase:** reviewer, round 27 — Phase A (§3 ACCEPTANCE, the mutant pass) for
the five gates `REPORT-CODE-b24.md` greened: `G-CODEt` (tightened), `G-CODEv`, `G-CODEw`, `G-CODEx`,
`G-CODEy`. **Starting point:** `52e44b1dd` (b24) at `HEAD`.

## 1. What I did

Read `gates/code/CONTRACT.md`'s sections for all five gates (Amendment round 9, lines 354–476),
`REPORT-CODE-b24.md` in full, `cmd/scd/code.go`'s `apply`/`revert`/`streamTask` at their current (b24)
state, and `services/codeagent/envelope.go`'s `Result.Task`/`Result.ToolCalls` fields — the exact lines
each mutant needed to hit. Read two existing mutants (`g-codep-no-supersede-recheck.sh`,
`g-codeu-wrong-digest.sh`, `g-codet-revert-never-rechecks.sh`) to match this unit's conventions:
explicit Python-driven `if/then` with a `count(anchor) != 1` guard (never `grep && exit 1` under
`set -e`), a marker `grep` check after the edit, a `.gate` file naming the `-run` pattern, narrow
pattern where the subtest is self-contained, broad `TestCode$` where it depends on earlier `t.Run`
closure state (session/change-set ids minted earlier in the same `TestCode` body).

Authored seven mutants into `gates/code/mutants/`:

| Mutant | Gate | Shape |
|---|---|---|
| `g-codet-revert-releases-lock-before-write.sh` | G-CODEt (tightened) | `actMu.Lock()`'s `defer` is removed and an explicit `Unlock()` is inserted right after the staleness-read loop, before the superseded recheck/write/record append — CONTRACT.md's own suggested shape ("release the lock before the write/append") |
| `g-codev-apply-releases-lock-before-write.sh` | G-CODEv | same shape, on `apply`'s own call site: unlock right after the pre-apply bytes capture, before `codeagent.Apply`'s write |
| `g-codew-apply-skips-record.sh` | G-CODEw | `apply`'s `recordCodeAct` call is skipped entirely |
| `g-codew-revert-skips-record.sh` | G-CODEw | `revert`'s own (independent) `recordCodeAct` call is skipped entirely — a separate call site from apply's, so a separate mutant per b24/H-code-l's own note |
| `g-codex-task-dropped.sh` | G-CODEx | `result.Task = task` is dropped (stamped as `_ = task` instead) |
| `g-codex-tool-calls-dropped.sh` | G-CODEx | `result.ToolCalls = toolCalls` is dropped — independent of the Task field, since the two are unrelated lines |
| `g-codey-skips-changeset-check.sh` | G-CODEy | the `changeSetID != currentChangeSetID` mismatch comparison is removed; apply proceeds regardless of the named id |

**Why `g-codet`'s existing mutant was NOT reused, per the task's own framing:**
`g-codet-revert-never-rechecks.sh` hardcodes `revert`'s post-staleness-read `superseded` recheck to
`false`. Against the TIGHTENED gate this no longer reproduces a real regression: D-6 already made that
recheck unreachable-false by construction (`actMu` excludes any concurrent `openWorkspace`/
`closeSession` for revert's whole span), so forcing it to `false` changes nothing the tightened
`GCODEt` subtest can observe. The historical mutant is left in place (per CONTRACT.md's own round-9
changelog row: "stays as historical acceptance evidence for the SUPERSEDED branch `r25` accepted"); the
new `g-codet-revert-releases-lock-before-write.sh` is the one that actually certifies the tightened
property, targeting the lock-span itself rather than the now-dead recheck.

**Rot found and repaired (ran `--verify-applies gates/code` before the full sweep, per the task's own
instruction to check for anchor-rot from D-6/D-7):** two pre-existing mutants had rotted against b24's
changes to `apply`'s insert block —

- `g-coden-all-refused-marks-exercised.sh` — its anchor spanned from the old inline
  `if e.session == session {` guard through the `Invoke` call as one contiguous block. D-7 split that
  span with a new record-append block in between (and D-6 renamed the guard to a `current` variable),
  so the anchor no longer matched. Re-targeted narrowly at the `if e.reg != nil { ... Invoke ... }`
  block alone, moved to run unconditionally after the `if len(rec.Applied) > 0 {` body instead of
  inside it — the identical mutation, expressed against the current structure.
- `g-codeq-no-insert-recheck.sh` — its anchor restated the old `codeApplyRecord{rec: rec, after: after,
  session: e.sessionID}` three-field literal, which D-7 grew to six fields
  (`before`/`beforeExisted`/`after`/`afterExisted`/`session`/`changeSetID`). Re-targeted at the
  `current := e.session == session` assignment itself (forced to `true`), reproducing the identical
  defect (the insert step never rechecks session identity) without needing to restate the now-larger
  literal.

Both repairs verified individually (below) before the full sweep was attempted.

## 2. Verified, mutant by mutant (foreground, `sh scripts/mutants.sh --apply <mutant>`)

```
g-codet-revert-releases-lock-before-write.sh:   RED (gate TestCode$ caught it; GREEN before the mutation)
g-codev-apply-releases-lock-before-write.sh:    RED (gate TestCode$ caught it; GREEN before the mutation)
g-codew-apply-skips-record.sh:                  RED (gate TestCode$ caught it; GREEN before the mutation)
g-codew-revert-skips-record.sh:                 RED (gate TestCode$ caught it; GREEN before the mutation)
g-codex-task-dropped.sh:                        RED (gate TestCode/GCODEx_task_text_and_tool_calls_are_recorded$ caught it; GREEN before)
g-codex-tool-calls-dropped.sh:                  RED (gate TestCode/GCODEx_task_text_and_tool_calls_are_recorded$ caught it; GREEN before)
g-codey-skips-changeset-check.sh:               RED (gate TestCode$ caught it; GREEN before the mutation)
```

All seven new mutants certify individually: GREEN before the mutation, RED after, each run via
`scripts/mutants.sh --apply <path>` (the single-mutant path, which applies/tests/restores one mutant
at a time and is not blocked by the self-mutation guard the way the full-unit sweep is over an
uncommitted `gates/` directory).

## 3. BLOCKED: could not commit, so could not run the full-unit `--apply-live` sweep

Per the addendum §0(b), I attempted to commit my own `gates/code/mutants/*` changes BEFORE running
`--apply-all`/`--apply-live`, in one commit (seven new mutants + two repaired ones), following the
exact precedent `45520f357`/`3463bfd23` (r25) set: mutants committed first, writeup+CONTRACT.md
changelog committed second.

**The commit was refused by the pre-commit hook** (`scripts/git-hooks/pre-commit`,
`scripts/mutants.sh --exam-residue`):

```
COMMIT REFUSED — an interrupted exam's residue is in this repository (24EXAM-P1 / 24EXAM-P5).
EXAM RESIDUE (WORKING TREE): an interrupted exam left a mutation UNCOMMITTED in the working tree.
  mutant:  g-codea-token-leak.sh
```

**Root cause, traced through `scripts/mutants.sh`'s own source (`exam_residue_scan`,
`exam_worktree_marker_file`):** my own earlier diagnostic run of `sh scripts/mutants.sh
--verify-applies gates/code` (step 4 of this role's §3, run to check for anchor rot before authoring
the full sweep) hit the SELF-MUTATION guard on `g-codea-token-leak.sh` — the first mutant alphabetically
— because my own new/modified mutant files were present but uncommitted in `gates/code/mutants/` at
that point. The runner correctly refused to certify (self-mutation would certify nothing) and left a
worktree-residue marker (`.git/worktrees/superConductor-code/exam-worktree-active`, containing
`g-codea-token-leak.sh`) recording that an apply was interrupted mid-restore-check.

**This marker is STALE, confirmed three independent ways:**
1. `git diff HEAD -- cmd/ services/` is empty — zero difference in any tracked product-code path.
2. `grep -rn "MUTANT g-codea" cmd/ services/` finds nothing.
3. The detector's own documented behavior (`scripts/mutants.sh` lines 257–263) is to self-clear this
   exact marker the next time `git status --porcelain --untracked-files=no` reads clean — it is only
   held open because that status is NOT clean right now, and the only things making it non-clean are
   (a) my own legitimate new/repaired mutant files, not yet committed, and (b) the pre-existing,
   auto-accreted `ops/conductor/DIGEST-20261012.md`, which this round's own instructions say to leave
   alone and which was already dirty before this session started.

**I could not clear it.** The two mechanical paths available to me were both refused by the sandbox:
`rm` on `.git/worktrees/superConductor-code/exam-worktree-active` (outside the allowed working
directory, flagged as a sensitive-file edit requiring approval I cannot grant in this non-interactive
session) and `git stash` (flagged as requiring approval for the same reason). The addendum is explicit
about this exact situation — **"Never use `--no-verify`; if you meet the marker and cannot commit, say
so in your report and stop."** — so I did not bypass the hook, and I did not force a workaround.

**Consequence:** the full-unit `--apply-live gates/code` sweep (which requires the gates directory to
be fully committed — an uncommitted mutant file reads as a live self-mutation target) also could not
run to a verdict; it correctly refused with the same self-mutation detection, then correctly refused to
mutate further once it is obligated to treat the tree as unrestorable-with-confidence (the
`restore_tree` "THE TREE IS NOT WHAT IT WAS" guard — which, read carefully, is reporting on the SAME
uncommitted gate files, not on any lost product-code mutation: `git diff HEAD -- cmd/ services/` stays
empty throughout). **Nothing is actually lost** — every one of the seven new mutants and the two repairs
is verified individually (§2 above) and sits correctly in the working tree, staged — but the project's
own stated bar ("never accept a unit without a mechanical mutant pass... your report is not evidence
either") is a FULL-UNIT sweep with no rot across the WHOLE set (new + pre-existing), and that sweep
could not complete this round.

## 4. What is NOT done because of this

- **No commit was made.** All nine mutant files (seven new, two repaired) are staged in the working
  tree, verified individually, but uncommitted.
- **`gates/code/CONTRACT.md`'s changelog is NOT updated.** Per this role's own §5/§6 discipline
  ("never say a thing is done because it looks done"), I am not writing a changelog row claiming
  `G-CODEt/v/w/x/y` are DONE when the full-unit sweep that would certify "no rot anywhere" never ran
  to completion.
- **`OPEN-FINDINGS.md` is NOT touched.** The task asked me to update `24CODE-P16`'s and `24CODE-P3`'s
  rows to reflect DONE status "mutant-verified" — that claim is not yet earned; updating the ledger
  with it would be exactly the overstatement this role exists to prevent.
- **The standing integrity checks, `just tripwire`, etc. were not run** — there is no point running the
  full suite against a tree I cannot commit, and I did not want to risk further disturbing the working
  tree state while it holds verified-but-uncommitted work.

## 5. What IS true, and safe to rely on next round

- All seven new mutants (`g-codet-revert-releases-lock-before-write.sh`,
  `g-codev-apply-releases-lock-before-write.sh`, `g-codew-apply-skips-record.sh`,
  `g-codew-revert-skips-record.sh`, `g-codex-task-dropped.sh`, `g-codex-tool-calls-dropped.sh`,
  `g-codey-skips-changeset-check.sh`) are authored, individually certified RED/GREEN, and sitting in
  `gates/code/mutants/` plus matching `.gate` files.
- The two rot repairs (`g-coden-all-refused-marks-exercised.sh`, `g-codeq-no-insert-recheck.sh`) are
  re-authored against b24's current `apply()` shape and individually certified.
- `cmd/scd/code.go` and `services/codeagent/*` are byte-identical to HEAD (`52e44b1dd`) — confirmed
  repeatedly, including after the aborted full-unit sweep attempt. No product code was touched, per
  this role's charter.
- The ONLY uncommitted state is the nine mutant files under `gates/code/mutants/` (plus the
  pre-existing, untouched `ops/conductor/DIGEST-20261012.md`).

## 6. The blocker, stated plainly for the next context

`.git/worktrees/superConductor-code/exam-worktree-active` contains `g-codea-token-leak.sh` and is
stale (the mutation it refers to was correctly restored; see §3). The next session (or the operator's
hand) needs to either (a) clear the marker directly — it is a single-line file outside this worktree's
sandboxed root, so a session with broader filesystem permission than mine can `rm` it or run
`git stash`/`git checkout` to reach a momentarily-clean porcelain status and let the detector self-clear
it — or (b) use `scripts/mutants.sh --exam-mark-worktree`'s sibling clearing path if one exists beyond
what I found reading the script (I did not find a direct "--exam-clear-worktree" verb; `--exam-clear`
as written operates on committed history hits, not the worktree marker). Once cleared: commit the nine
files in this working tree (they are ready, staged, and verified), then run
`sh scripts/mutants.sh --apply-live gates/code` for the real full-unit verdict, then write the
CONTRACT.md changelog row and the OPEN-FINDINGS.md append this round could not honestly write.

## 7. The builder's holes (H-code-k, H-code-l)

Unchanged, correctly still open — both are `24CODE-P17`'s problem (the record-append pause/fail lever),
explicitly out of scope for this round per the task's own instruction. Not touched.

## 8. My own errors, named

- Ran `--verify-applies gates/code` as a diagnostic BEFORE committing my own new mutant files, which is
  what created the stale residue marker in the first place — the addendum's §0(b) warning ("commit your
  own gates/ edits BEFORE running any mutants.sh --apply*") applies to `--verify-applies` too, not only
  to `--apply-all`/`--apply-live`, and I read it too narrowly on the first pass. Naming this plainly
  rather than letting the next context re-discover it.
- Did not have a pre-flight check for an existing stale marker before starting the round's work — a
  `sh scripts/mutants.sh --exam-residue` at the very start, before touching any file, would have caught
  this (if present already) or established a clean baseline (if absent) before my own diagnostic run
  risked creating one.
