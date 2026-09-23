# AUDIT-CONFORM-2026-09-23E — fifteenth conformance pass

*Conformance auditor, `PROMPT-AUDIT.md`. Frozen docs read first, work examined second, per §1. Finds,
fixes nothing.*

## Range

`e2a94e6e8` (`AUDIT-CONFORM-2026-09-23D`'s own HEAD) → `HEAD` (`ac30497fc`), 10 commits. Small window —
about one day, dominated by two live rail incidents (below) rather than new deliverable work.

## Pre-registered checklist (written before reading any of the new round's work)

From `docs/00-PRODUCT.md` §3/§6, `docs/03-METHOD.md`, `docs/04-ANTIPATTERNS.md`, `CLAUDE.md`,
`PROMPT-AUDIT.md` §2:

1. **Invariant drift** — any accepted change narrowing a §3 property.
2. **Adjudicator fidelity** — every delegated ruling since last pass, independently re-verified, inside
   the delegation, correctly routing reserved-set items.
3. **Label honesty** — delegated work never presented as operator-reviewed.
4. **Gate laundering / mutant discipline** — only the reviewer lane touches `gates/**`; mutants run to
   completion, not asserted; claimed counts match disk.
5. **Mechanism integrity** — a control's own claimed effect verified by RUNNING it, not by reading source
   or trusting a report (`docs/03` §5: "verify the artefact, never the name that points at it," extended
   here to the pipeline's own safety mechanisms, not just product code).

## What happened this window

Almost the whole range is two back-to-back **stranded temp-mutant incidents** on `gates/conductor-rails`,
both forward-fixed same-session, both fully disclosed:

- `76eb9e3af` (temp-mutant, `e-override-leaks-into-spawn.sh`) — an interrupted `mutants.sh --apply-all`
  left `conduct.sh` missing its `unset CONDUCTOR_OVERRIDE` line, live on `main`. Fixed at `f550d085e`,
  written up in `REPORT-20260923-round10-builder-stranded-mutant-fix.md` (`3928af120`).
- `f14d1a009` (temp-mutant, `b-forbidden-always-clean.sh`) — the same tool, same target unit, a second
  mutant (`G-RAIL-b`) stranded the same way: `guard-bash.sh`'s `forbidden()` unconditionally returned
  `[]`, blinding both halves of the Bash-write rail. Fixed at `e22ff9830`, written up in
  `REPORT-20260923-round12-builder-stranded-mutant-fix.md` (`ac30497fc`).
- Between them, `506f8100b` (reviewer lane) gated and fixed a real pathspec bug in `guard-bash.sh`
  (`24CONF-P24`, filed by prover pass 198), and `9d5b06ab9`/`5a88f3fce` closed out `24RETR-P24`
  (`gates/wrongvalue-perturb`, `G-WVP-f`).

Both stranded-mutant reports are well-executed as forward-fixes: RED confirmed against the real gate
before touching anything, minimal targeted diff, no history rewrite, honest "why this generalizes"
sections. That is not where this pass's finding is.

## Verdicts

**1. Invariant drift — CLEAN.** `git diff --stat e2a94e6e8..HEAD -- docs/00-PRODUCT.md
docs/01-ARCHITECTURE.md docs/02-DELIVERABLES.md docs/03-METHOD.md docs/04-ANTIPATTERNS.md` is empty. No
commit in range touches a constitution doc.

**2. Adjudicator fidelity — CLEAN.** Independently re-read `D-20` through `D-24` in
`ops/conductor/DECISIONS-LOG.md` (all landed before this window opened except confirmation reads). Each
stays inside the delegation and correctly parks what it cannot rule: `D-22` splits into a rule-now half
(widen `perturb()`, ordinary reviewer work) and a park-to-operator half (`HOLE-1` sandbox access, same
shape as `D-7`); `D-24` independently reproduces the `git reset` permission-layer wall a fourth time before
parking it, and correctly declines to rule the `.claude/settings.json` allow-list widening ("the harness's
consent model, not a docs/ authorization I can issue by ruling" — re-derived, not cited by name alone);
`D-21` rejects deriving role from Agent-tool `subagent_type` outright, for the right reason (a
caller-supplied label is not a verified identity). No drift found.

**3. Label honesty — CLEAN.** Spot-checked `3928af120`, `ac30497fc` (both open "*Builder lane, delegated
… Not operator-reviewed*"), `9d5b06ab9` ("REVIEWER r226: accept … delegated" shape consistent with prior
rounds). No delegated work presented as operator-reviewed this window.

**4. Gate laundering / mutant discipline — CLEAN.** Only reviewer-lane commits touch `gates/**` this range
(`506f8100b`, `9d5b06ab9`, `5a88f3fce`) — confirmed no builder/prover commit does. Claimed mutant counts
match disk: `gates/wrongvalue-perturb/mutants/*.sh` = 6, matching the change log's "all 6 mutants"; `go
test -run TestG` count in `gates/conductor-rails/*.go` = 17, matching "17/17" claims. `506f8100b` combines
authoring a new gate (`G-RAIL-f`) with a same-commit fix to `guard-bash.sh` itself — worth naming since it
looks like the builder-shapes-its-own-gate antipattern (`docs/03` §1) at a glance, but `gates/conductor-
rails/CONTRACT.md`'s own header states this whole unit is reviewer-owned end-to-end (it exams the rail
mechanism itself, not a builder deliverable), and the commit message records RED-before-fix / GREEN-after
verified against the real pre-fix hook — the discipline that matters, present. The unit's own acceptance
mutant (`f-pathspec-widened-to-whole-tree`) is committed as a script but explicitly **not yet run** ("owed
next round") — `24CONF-P24`'s `OPEN-FINDINGS` row correctly still reads `OPEN`, not prematurely closed.

**5. Mechanism integrity — FINDING (`24CONF-P25`, filed below).** Both stranded-mutant reports
(`3928af120`, `ac30497fc`) independently concluded the leftover `.git/exam-worktree-active` marker "blocks
nothing today," on the strength of a `grep -rn "exam-worktree-active" scripts/hooks/ justfile` returning
nothing. **I ran the actual mechanism instead of grepping for its name, and it is live, right now, in this
repository:** `sh scripts/mutants.sh --exam-residue` exits 1, falsely claiming a mutation is still active
in `guard-bash.sh` (it is not — `forbidden()` at `scripts/hooks/guard-bash.sh:318-322` is the fixed
version, and `TestGRail_b_BashWritesNeverReachAZone`/`...AfterCdNeverReachAZone` both pass); `sh
scripts/git-hooks/pre-commit` (the same check the real commit path runs) exits 1 and prints **"COMMIT
REFUSED"** over that false claim. This is `24EXAM-P8` (filed 2026-08-14, still OPEN) recurring for a third
time and reproduced live rather than in a fixture — full detail below.

## Finding — routed to `OPEN-FINDINGS.md`

| ID | Sev | Unit | Finding | Status |
|---|---|---|---|---|
| `24CONF-P25` | MED (a fail-closed control, so no product-invariant breach — but it is, right now, refusing every ordinary commit in this repository over a false claim, which is exactly the availability cost `24EXAM-P8` priced at filing and the cost has now landed twice more) | `scripts/mutants.sh:255-266` (`exam_residue_scan`'s worktree half) × `scripts/git-hooks/pre-commit:44` × `.git/exam-worktree-active` (currently present, contents `b-forbidden-always-clean.sh`) × `REPORT-20260923-round10-builder-stranded-mutant-fix.md` × `REPORT-20260923-round12-builder-stranded-mutant-fix.md` | **`24EXAM-P8`'s already-filed false-positive latch (2026-08-14: "the live/stale discriminator is 'is the tree dirty at all', not 'is my mutation still there'") is live in the real repository right now, and the two builder-lane reports that hit its exact predicted shape this window both concluded it was inert without running the mechanism that would have disproved that.** MEASURED, this pass, at HEAD (`ac30497fc`): `git status --short` shows only ` M ops/conductor/DIGEST-20260923.md` (the driver's own routine tracking file) and an untracked reviewer-stash directory — no dirty file anywhere near `guard-bash.sh`. `grep -n "def forbidden" -A5 scripts/hooks/guard-bash.sh` confirms the fixed body (checks `paths`, does not short-circuit). `go test -tags gate -run 'TestGRail_b_BashWritesNeverReachAZone\|TestGRail_b_BashWritesAfterCdNeverReachAZone' ./gates/conductor-rails/...` → `ok`. By every actual measure the rail is fixed and green. Yet `sh scripts/mutants.sh --exam-residue` exits 1 and prints: *"EXAM RESIDUE (WORKING TREE): an interrupted exam left a mutation UNCOMMITTED in the working tree. mutant: b-forbidden-always-clean.sh … a G0.5-class gate is RED against it"* — a specific, false, unverified claim (no gate is RED). Root cause, read from source and matching `24EXAM-P8`'s own diagnosis verbatim: `exam_residue_scan` (`scripts/mutants.sh:255-264`) treats the worktree marker as live **whenever `git status --porcelain --untracked-files=no` is non-empty at all**, not whenever the specific file(s) the marker names are still mutated — so an unrelated dirty file (here, the driver's own digest) keeps a stale marker "live" indefinitely. **This is not a diagnostic curiosity; it currently blocks the pipeline's normal commit path.** `sh scripts/git-hooks/pre-commit` — the literal hook every honest `git commit` in this repo runs — was executed directly this pass (no commit attempted) and returned exit 1, **"COMMIT REFUSED — an interrupted exam's residue is in this repository,"** over the same false claim; the only stated escape is `git commit --no-verify`, the exact bypass `24EXAM-P8`'s own filing named as "the failure the fix's own header says it exists to prevent." Under the live build-autonomy delegation (`docs/00` §6), every future reviewer/builder/prover/adjudicator/auditor session's next ordinary commit is refused by this until either the tracked tree happens to pass through fully-clean at a scan (which auto-clears the marker, per `mutants.sh:261-263`) or someone reaches for `--no-verify` — normalizing exactly the bypass the control exists to make rare. **The process gap, distinct from `24EXAM-P8` itself:** both `3928af120` and `ac30497fc` independently verified this was "wired into nothing" by grepping `scripts/hooks/` and `justfile` for the literal marker-file string — a search structurally blind to the real call path (`pre-commit` → `mutants.sh --exam-residue` → the marker check, three hops, no literal string in common) — and neither cross-checked `OPEN-FINDINGS.md`, where `24EXAM-P8` has described this exact mechanism, including its exact false-positive shape and its exact `--no-verify` failure mode, since 2026-08-14. `docs/03` §5's own rule — "verify the artefact, never the name that points at it" — was written for product code; this pass's measurement shows it binds just as hard to the pipeline's own safety mechanisms, which is `docs/04`'s "the reviewer's mechanism is not exempt" wearing a builder-lane coat. Not laundering: both reports disclosed the marker's existence plainly and did not hide or route around it — the defect is an unverified empirical claim ("blocks nothing today"), not a concealment. | OPEN — filed by the fifteenth conformance pass, RUN not READ (`scripts/mutants.sh --exam-residue` and `scripts/git-hooks/pre-commit` both executed directly this pass, not inferred from the two builder reports' grep). Routes to the reviewer lane: the immediate action is running `sh scripts/mutants.sh --apply-all` on any unit to completion (measured by `24EXAM-P8` to clear the latch) or committing through a moment where the tracked tree is fully clean, either of which is ordinary reviewer-lane housekeeping, not a fix to `24EXAM-P8` itself. `24EXAM-P8`'s own fix shape (record which paths the marker names, so live-vs-stale is a question about those paths and not "is anything anywhere dirty") remains the durable fix and is unchanged by this filing — this row exists because the predicted failure landed live a third time and the disclosure describing it as inert was itself unverified, not because the underlying mechanism needs re-diagnosing. |

## Standing checks, independently re-run at HEAD (not taken from any report)

```
CGO_ENABLED=1 go build ./...                                       -> clean
sh scripts/citations.sh --check                                    -> violations=0 (cited=380 resolving=375)
sh scripts/lineage.sh --check                                      -> violations=0 (files=392)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/  -> ok
```

## Not filed as findings, named for the record

- `.scratch-reviewer-stash-20260923/` (untracked, contains an unlanded round-11 "no new work" report and
  two dirty-file snapshots) — ordinary in-progress housekeeping, disclosed in `ac30497fc`'s own report to
  the next reviewer-lane context. Not a ledger-drift or laundering shape; left alone.
- `24CONF-P24`'s `OPEN-FINDINGS` row still reads `OPEN` — checked against the family this audit has caught
  five times before (`24CONF-P12/13/15/16/18/20`, stale-closed-but-marked-open or vice versa) and found
  **not** an instance: the acceptance mutant is committed but not yet run, so `OPEN` is the accurate state
  per `docs/03` §4's own definition of done (mutant pass must have run). No action needed.

## Next

One finding this pass, `24CONF-P25`, MED, routed to the reviewer lane. Everything else checked — invariant
drift, adjudicator fidelity, label honesty, gate laundering — is clean this window.
