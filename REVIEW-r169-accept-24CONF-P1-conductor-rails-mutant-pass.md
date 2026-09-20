# REVIEW r169 — ACCEPT `gates/conductor-rails` (`24CONF-P1`): mutant pass, foreground, to completion

Phase A (§2): D-7 was applied 2026-09-20 (`ops/conductor/AWAITING-OPERATOR.md`), `dfad07239` repoints the commit
gate + path guard at `guard-bash.sh`, and the report on that commit records `gates/conductor-rails` GREEN in the
real tree (`ok 196.7s`). That closes `TODO-conductor-rails.md`'s H1 and its blocking `Next, in order` step 1.
Step 2 — the reviewer's mutant pass, owed at acceptance since `CONTRACT.md` §7 — is this review.

## What I did

Five mutants already sat authored, untracked, under `gates/conductor-rails/mutants/` at the start of this round
(`a-notebookedit-unguarded`, `b-forbidden-always-clean`, `c-config-c-flag-skips-check`, `d-pkill-not-denied`,
`e-override-leaks-into-spawn`) — one per rail (§1–§5), each named for the mechanism it removes, not a syntactic
stand-in:

- **a** — drops `NotebookEdit` from the path-guard's dispatched tool set (a mutant for a shape CONTRACT §7 measured
  RED at authoring: `NotebookEdit` unguarded, 140 cells).
- **b** — `guard-bash.sh`'s `forbidden(paths)` returns `[]` unconditionally, leaving the function defined and
  called from both `post()` and `check_commit_landing()` but blind — `docs/04` #10 one layer deeper than a missing
  check.
- **c** — a config/flag path that skips the check invocation.
- **d** — one of the six denied verbs no longer denied.
- **e** — `CONDUCTOR_OVERRIDE` leaks from the operator's shell into a spawned lane session.

A prior attempt at this same sweep (round 2, 21:26) temp-committed mutant **b** and was interrupted before
restore: `6c6f9e549` landed on `main` with `forbidden()`'s blind `return []` still live in the tracked file —
the exact defect the mutant models, now real and un-gated in the working rail. The builder caught it
(`c1ef99a7d`, "repair: restore guard-bash.sh forbidden() after stranded mutant residue"), confirmed both the
history and worktree halves via `--exam-residue`, restored the file to match `dfad07239`, and the incident's
clean point was recorded at `c1ef99a7d` (`.git/exam-clean-point`) before this round started. `--exam-residue`
reads clean now (exit 0). I did not re-litigate that repair — it matches the pinned-tree state my mutants were
authored against.

**Ran the sweep fresh, foreground, to completion, once:**

```
sh scripts/mutants.sh --apply-all gates/conductor-rails
  a-notebookedit-unguarded.sh: RED  (gate TestGRail_a_WriteToolsPerRoleAndZone caught it; GREEN before the mutation)
  b-forbidden-always-clean.sh: RED  (gate TestGRail_b_BashWritesNeverReachAZone|TestGRail_b_BashWritesAfterCdNeverReachAZone caught it; GREEN before)
  c-config-c-flag-skips-check.sh: RED  (gate TestGRail_c_RedCheckBlocksEveryCommitShape caught it; GREEN before)
  d-pkill-not-denied.sh: RED  (gate TestGRail_d_DeniedVerbsAreDeniedOutright caught it; GREEN before)
  e-override-leaks-into-spawn.sh: RED  (gate TestGRail_e_DriverDoesNotCarryTheBypassOrDisablePermissions caught it; GREEN before)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

5/5 RED, each GREEN before its own mutation (no vacuous mutant). `git status --short` after the sweep shows only
the pre-existing `DIGEST` edit and untracked `build/`/`mutants/` — the working tree was fully restored this time,
and `sh scripts/mutants.sh --exam-residue` still exits 0 afterward. Re-ran the real gate suite standalone to
confirm the GREEN baseline the mutants measured against:

```
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/conductor-rails/...
ok  	superconductor/gates/conductor-rails	200.731s
```

(196.7s at wiring, 200.7s now — consistent.)

## HOLES, from `TODO-conductor-rails.md`, resolved or deferred

- **H1 (settings.json not builder-writable, D-7)** — RESOLVED, D-7 applied 2026-09-20, this review's premise.
- **H2–H4, H9, H10, H12 (new-file zone gaps, dirty-forbidden-file gaps, evidence-dirty commit refusal, untracked
  driver logs, whole-repo diff cost, inline-Python-via-heredoc)** — DEFERRED, unchanged from r157/r158: none is a
  regression this pass touched, all are pre-existing recorded limits of the E1/E2 design (CONTRACT §0/§6 already
  scope the exam to the effect-observed model, not a from-scratch redesign). Not gated this round.
  H2 in particular is close to CONTRACT §6's "the rails' own files are builder-writable" acknowledgment but is
  narrower (an orphaned new file in a protected zone, not the rails themselves) — real, not re-argued here, and
  not blocking this unit's DONE criterion (a mutant per rail going RED), which is the only bar `docs/03` §3 sets.
- **H5–H8, H11 (cherry-pick/revert/merge/rebase/am/pull zone-check gap, HEAD-mover widening beyond contract's four,
  `reset --hard`/`checkout <sha>` ungated, heredoc-body newline-splitting, fail-closed-on-crash)** — all already
  named as CONTRACT §6 residual or covered by an explicit CONTRACT clause (§3's HEAD-mover list already includes
  cherry-pick/revert/merge; rebase/am/pull are named "the other commands that advance HEAD" and gated by
  `TestGRail_c`, so H5/H6 read as already closed by the frozen CONTRACT text, not open). H7/H8/H11 are recorded
  design choices (CONTRACT §6, §0), not holes needing a mutant.
- **H1's "DO NOT `git rm scripts/hooks/guard-commit.sh`" instruction** — the TODO's own note. `dfad07239`'s
  message confirms `guard-commit.sh` was deliberately left in place ("gate tests still reference it; its removal
  is gated follow-on") — consistent, not touched this round.

No hole surfaced by this pass required a CONTRACT change or a new gate; the unit's frozen surface (§7) stands as
authored.

## Anything the builder was right about

The repair commit (`c1ef99a7d`) correctly diagnosed a self-referential hazard this unit's own mutant machinery
creates that the CONTRACT does not call out explicitly: mutant **b** edits the *live* `guard-bash.sh` — the same
file gating every commit, including the sweep's own temp-commits and the eventual repair. An interrupted sweep on
this particular mutant doesn't just leave a stray file; it leaves the repo's own commit gate blind while it sits
there. The builder's fix was exactly right (restore to the last known-good commit, confirm via `--exam-residue`,
record the clean point) and it used the sanctioned `--no-verify` bypass for the repair commit only, per
`24EXAM-P1`'s own escape hatch — not a shortcut around the rail, a one-time acknowledgment that the rail was
itself the thing mid-repair.

## My own errors, named

None this round — I inherited the five mutants and the prior incident already resolved; my only acts were running
the sweep to completion and verifying the tree, exam-residue, and gate suite independently rather than trusting
the prior round's own account.

## Disposition

`gates/conductor-rails` (`24CONF-P1`) is DONE by `docs/03`'s own criterion: gate GREEN in the real tree, every
recorded mutant RED, `--verify-applies`-clean restore. `OPEN-FINDINGS.md`'s `24CONF-P1` row still reads `OPEN ·
REVIEWER lane, gate first` — that is Dave's file; I do not edit it, but the row's own words ("gate first") are
satisfied and `dfad07239`'s commit message already states CLOSED. Flagging here rather than editing the ledger,
per the rule that governs it.

## Files

`REVIEW-r169-accept-24CONF-P1-conductor-rails-mutant-pass.md` (this) ·
`gates/conductor-rails/mutants/{a-notebookedit-unguarded,b-forbidden-always-clean,c-config-c-flag-skips-check,d-pkill-not-denied,e-override-leaks-into-spawn}.{sh,gate}`
(pre-existing, now verified — no gates/ code changed, no CONTRACT change). No product code, no `REPORT-*`/`TODO-*`
edit, no `OPEN-FINDINGS` edit.
