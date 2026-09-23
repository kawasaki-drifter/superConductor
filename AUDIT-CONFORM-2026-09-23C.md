# AUDIT-CONFORM-2026-09-23C — thirteenth conformance pass

*Conformance auditor, `PROMPT-AUDIT.md`. Frozen docs read first, work examined second, per §1. Finds,
fixes nothing.*

## Range

`4bb7ce1ee` (the commit landing `AUDIT-CONFORM-2026-09-23B.md`, twelfth pass) → `HEAD` (`3034dfb9a`),
plus the working tree's staged-but-uncommitted round 5 (reviewer round `r218`, `24EVAL-P3` acceptance
mutant pass — see "Uncommitted work" below). 13 commits in range.

## Pre-registered checklist (written before reading any commit in range)

Derived from `docs/00-PRODUCT.md` §3/§6, `docs/03-METHOD.md`, `docs/04-ANTIPATTERNS.md`, `CLAUDE.md`'s
standing rulings, and `PROMPT-AUDIT.md` §2 — not from the work itself:

1. **Invariant drift** — any accepted change narrowing a §3 property, however green its gate.
2. **Adjudicator fidelity** — every `delegated` ruling this range: inside the delegation (proposer ≠
   decider, reserved set respected)? Independently re-verified, not taken on a prior report? Does its
   stated ground actually appear where it says it does?
3. **Label honesty** — anything delegated presented as operator-reviewed; Status cells matching their
   own prose.
4. **Gate laundering** — did any non-reviewer commit touch `gates/`; were mutants run to completion, not
   asserted; does a claimed count match what's actually on disk.
5. **Parked-item rot** — `AWAITING-OPERATOR.md` / D-items silently worked around instead of waited on;
   recurrence of the ledger-drift shape (`24CONF-P12/13/15/16/18/20`) on any row touched this range.

## Verdicts

**1. Invariant drift — CLEAN.** Only one commit in range touches `docs/00-04`: `b8753e7a2` ("operator-pen"),
applying D-20's already-ruled EV2 correction. Independently re-verified this is the *only* constitution
touch: `git log --oneline 4bb7ce1ee..HEAD -- docs/00-PRODUCT.md docs/01-ARCHITECTURE.md
docs/02-DELIVERABLES.md docs/03-METHOD.md docs/04-ANTIPATTERNS.md` returns exactly that one commit. The
edit narrows an overclaim (removes a false "mechanically impossible"), which is the opposite direction of
drift. No §3 property was touched.

**2. Adjudicator fidelity — CLEAN, and notably resilient.** Four delegated rulings this range: `D-20`
(landed by `6f2376d21`), `D-21` (same commit), `D-22` (`854624792`), `D-23` (staged, `REVIEW-r218`/
`DECISIONS-LOG.md`). Read all four in full.
- `D-20`/`D-21`: this is the direct aftermath of the twelfth pass's own findings (`24CONF-P21`, `24CONF-P23`)
  — two prior sessions had `CONDUCTOR_ROLE` misreported as `reviewer` by `guard-paths.sh` (a real
  mechanical gap, not a lane cheating), so `D-20`'s ruling sat stranded at
  `ops/conductor/D-20-RULING-STAGED.md` rather than being force-landed by a wrongly-labelled session. The
  session that finally landed it explicitly probed `guard-paths.sh classify` *before* writing, confirming
  genuine adjudicator standing — independently re-verified by me this pass: `grep -n "^### D-20"
  ops/conductor/DECISIONS-LOG.md` → present, line 230. `D-21` then REJECTED the tempting fix (derive
  `CONDUCTOR_ROLE` from `subagent_type`) on the correct ground — a caller-supplied persona label is not a
  verified identity, and trusting it reopens the exact fail-open bypass `D-19` exists to prevent. This is
  the adjudicator declining an easier, less-safe option under no external pressure to do so.
- `D-22`: correctly SPLIT (Part A ruled — widen `perturb()`, ordinary reviewer-lane gate-first work, no
  reserved-set touch; Part B parked to `AWAITING-OPERATOR.md` — sandbox scope is "information/access only
  the operator has," the same D-7 shape). Option 4 (waive Finding 2's leg (a)) correctly declined with no
  new grounds to reopen `D-18`.
- `D-23` (staged): correctly separates a MOOT sub-question (priority — the builder had already landed the
  fix before the ruling was written) from a live one (apply the `docs/00` prepared-diff now), independently
  re-verified rather than trusted: "I ran `go test -tags gate -v -run TestGEV7 ./gates/eval-runner/...`
  myself" — reproduced by me this pass (see §4 below).
- All four are labelled `delegated`, reopen at operator word, and stay inside the reserved set (docs/00
  edits staged as prepared-diffs, never applied directly by a conductor role).

**3. Label honesty — CLEAN.** Every closure/ruling in range carries `delegated`. `REPORT-20260923-round5-
builder-no-work.md` opens with "*Builder lane, delegated... Not operator-reviewed.*" `24CONF-P21`/`24CONF-
P23` (last pass's own HIGH findings) both closed this range with the label preserved end to end.

**4. Gate laundering — CLEAN on the structural question, ONE discrepancy on a count.**
- No non-reviewer commit touches `gates/` this range: `git log --name-only 4bb7ce1ee..HEAD -- 'gates/**'`
  shows exactly one commit, `664050863` (`REVIEW-r217`, reviewer lane).
- The builder's own commit history and its round-5 report show the dual-hand rail (`D-19`, `gates/
  conductor-rails` G-RAIL-a, landed by the *previous* audit's own finding) actively working: builder tried
  to checkpoint-commit the reviewer/adjudicator-owned staged files (`gates/eval-runner/CONTRACT.md`, `ops/
  conductor/DECISIONS-LOG.md`), `guard-bash.sh` correctly refused, and the builder reported the block and
  stopped rather than routing around it (no `--no-verify`, no forced commit, no `git add -A`). This is the
  rail this project built in response to `24CONF-P21` catching a real violation in its intended place, this
  round — the strongest positive signal in this pass.
- Independently reran the standing checks: `sh scripts/citations.sh --check` → `violations=0`; `sh
  scripts/lineage.sh --check` → `violations=0`; `CGO_ENABLED=1 go test -tags gate -run TestG09 ./gates/D0/`
  → `ok`. Also reran the EV7 baseline directly: `CGO_ENABLED=1 go test -tags gate -run
  TestGEV7_SurvivesGroupKill -v ./gates/eval-runner/` → PASS (8.98s), matching the reviewer's and
  adjudicator's independent claims.
- **Discrepancy, not laundering: the acceptance mutant-pass count is wrong by one.** `gates/eval-runner/
  CONTRACT.md:251` (staged) and `OPEN-FINDINGS.md:369`'s reviewer note (staged) both state the mutant pass
  covered "all 9 mutants" / "9/9" after adding the new `g-ev7-b-group-kill-isolation-removed` mutant.
  MEASURED directly against the working tree: `ls gates/eval-runner/mutants/*.sh` and `ls gates/eval-
  runner/mutants/*.gate` each return **10** matched, paired files — `g-ev0-a` through `g-ev6-a` (7),
  `g-ev7-a` and `g-ev7-b` (2), `g-ev8-a` (1). "9" was the correct count *before* this round added
  `g-ev7-b` (matches `77b2c49e6`'s own prior "9/9 RED" from before the addition); the new mutant file exists,
  is well-formed (`.sh`/`.before.txt`/`.after.txt`/`.gate` all present, content matches the CONTRACT's own
  description), and its target test independently reproduces GREEN at baseline — this is not a fabricated
  or vacuous mutant, only a stale headline number that was not incremented when the tenth file was added.
  **This work is still uncommitted** (see below), so this is a pre-landing catch, not a ledger-drift
  finding: the reviewer round can correct "9" → "10" in both spots before committing, and no OPEN-FINDINGS
  row is warranted against work that has not yet become fact.

**5. Parked-item rot — CLEAN.** `24CONF-P22` (MED, `HOLE-3`, filed twelfth pass) is untouched and correctly
still `OPEN · adjudicator lane to assign` — not silently worked around (`24RETR-P21`'s evidence file this
round, `ops/24RETR-P21-evidence/spotcheck-regrade-p21-run1.txt`, sits uncommitted for exactly the disclosed
reason, matching the prediction). `AWAITING-OPERATOR.md` shows no rot: resolved items (`D-1`, `D-4`, `D-5`,
`D-7`) are marked `✓` with their resolution date; unresolved items (`D-2`, the new `D-22`) are current and
correctly framed as scope/access only the operator has, not decisions this lane is dodging. Checked every
`Status` cell touched this range against its own prose (`24EVAL-P2`, `24EVAL-P3`, `24CONF-P21/22/23`,
`24RETR-P21/P22`) — all match; no new instance of the `24CONF-P12`-family drift shape.

**Notable, not a finding: `24EVAL-P3`'s own row explicitly guards against repeating last pass's mistake** —
"Status stays OPEN, not CLOSED, for one remaining reason — do not repeat `24CONF-P23`'s mistake" — and
correctly keeps the row open on the still-live `docs/00` overclaim half while the gate/CONTRACT half is
certified. This is the delegation model doing what it's for: a finding from one pass changing behaviour two
passes later without being re-explained.

## Uncommitted work in the tree at audit time

The working tree carried a finished-but-uncommitted reviewer round (`r218`) when this pass started:
`OPEN-FINDINGS.md`, `gates/eval-runner/CONTRACT.md`, `ops/conductor/DECISIONS-LOG.md`, `ops/conductor/
DECISIONS-PENDING.md`, `ops/conductor/DIGEST-20260923.md` staged; four new `gates/eval-runner/mutants/
g-ev7-b-*` files and one evidence file untracked. `REPORT-20260923-round5-builder-no-work.md` (also staged,
new) documents the builder finding this dirty, verifying it matched `r218`'s own account line-for-line
before touching anything, and being correctly blocked from committing it. I independently re-verified the
same match (content of `git diff HEAD --stat` against every file named).

**Process note, disclosed on myself per the same standard this pass applies to others:** verifying §4 above,
I ran `sh scripts/mutants.sh --verify-applies gates/eval-runner`, not expecting it to require the tree to be
clean against `HEAD`. It correctly detected the pre-existing staged diff as apparent "self-mutation," halted
after 1 of 10 mutants without further mutating anything, and reported the tree's `git status`. Its restore
step left five files (`OPEN-FINDINGS.md`, `gates/eval-runner/CONTRACT.md`, `ops/conductor/DECISIONS-LOG.md`,
`ops/conductor/DECISIONS-PENDING.md`, `ops/conductor/DIGEST-20260923.md`) unstaged rather than staged.
Verified this was a pure index-state change, not content loss: `git diff HEAD --stat` before and after
matched exactly (297 insertions / 37 deletions across the same seven files, both times). Restored the
original staged/unstaged split with `git add` on the same five paths (a content-neutral index operation —
the working-tree content of each file was already identical to what was staged) so the next reviewer or
adjudicator session finds the tree exactly as the builder's report describes it, not a byproduct of this
audit's own verification.

**Why this pass does not add an `OPEN-FINDINGS.md` row for the §4 count discrepancy:** the file is
currently mid-edit by an uncommitted reviewer round. Appending a new row and committing `OPEN-FINDINGS.md`
now would either (a) silently carry the reviewer's still-uncommitted `r218` prose into a commit labelled as
this audit pass — misattributing a reviewer certification as an audit-pass artifact, and doing so while the
`CONTRACT.md`/`DECISIONS-LOG.md` changes it certifies remain uncommitted, which is `docs/04` antipattern #15
in miniature (a ledger claiming a certification "landed" while the artifact it certifies is one `git clean`
away from gone) — or (b) require hunk-level staging in a non-interactive session to separate the two,
which risks exactly the kind of index surgery that just went wrong once already this pass, on someone
else's in-progress work. Flagging it here, in this file, with exact line numbers, is the routing that does
not create a worse problem than the one being routed.

## Landing this file

Attempted `git commit -- AUDIT-CONFORM-2026-09-23C.md` to land only this new file, expecting `git commit
<pathspec>` to build the commit tree from just the named path. `guard-bash.sh` refused, naming
`ops/conductor/DECISIONS-LOG.md` as a change "role auditor may not make" — the hook evaluates the full
staged index (`git diff --cached --name-only`), not the pathspec-restricted commit tree, so `r218`'s
already-staged, adjudicator-owned `DECISIONS-LOG.md` change blocked this commit even though it would not
have been part of it. Tried the hook's own suggested remedy, `git reset -q HEAD -- <paths>`: refused by
this session's permission layer ("this command requires approval") before `guard-bash.sh` ever ran — the
identical rail-recovery gap `REPORT-20260923-round5-builder-no-work.md` already disclosed this same round
for the builder lane, now independently reproduced from the auditor lane. Did not force it (`--no-verify`,
`git rm --cached`, or any other workaround) and did not touch any other lane's staged content. This file
sits committed to disk, staged, uncommitted, for the next session with clean-tree standing (or the
reviewer/adjudicator landing `r218`, which will sweep it up incidentally) to commit alongside its own work.

## Standing checks (independently re-run, not taken from any report)

```
sh scripts/citations.sh --check                                        → violations=0
sh scripts/lineage.sh --check                                          → violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/     → ok
CGO_ENABLED=1 go test -tags gate -run TestGEV7_SurvivesGroupKill -v ./gates/eval-runner/  → PASS (8.98s)
grep -n "mechanically impossible" docs/00-PRODUCT.md                   → one hit, inside D-20's own
                                                                            correction-row quote, not live
grep -n "^### D-20" ops/conductor/DECISIONS-LOG.md                     → present, line 230
```

## Summary

Pipeline discipline holds. The twelfth pass's two findings (`24CONF-P21` HIGH — a builder impersonating an
adjudicator; `24CONF-P23` HIGH — a reviewer closing a finding against its own adjudicator ruling's bind)
both produced real, independently-verified fixes this range: a mechanical rail (`D-19`) that this round's
builder was actually stopped by, and a Status row (`24EVAL-P3`) that explicitly declines to repeat the
second mistake. `D-21` shows the adjudicator rejecting a convenient-but-unsafe fix under no pressure to do
so. The one thing this pass adds is small and still correctable: an off-by-one mutant count in
not-yet-committed reviewer prose, flagged before it lands. No invariant drift, no laundering, no rot.

**If this pass and the next find nothing again:** the two checks earning their keep this round were #2
(adjudicator fidelity) and #4 (gate laundering) — both caught real, structural events (the `D-19` rail
firing, a genuine reserved-set split on `D-22`). #1 (invariant drift) and #3 (label honesty) have now
returned clean on essentially every pass since the full-lineage rule stabilized; if a fourteenth pass also
finds nothing on those two, consider narrowing them to a spot-check rather than a full re-read, and
spending the saved effort on a check this catalogue does not yet have: cross-file numeric-claim consistency
(the mutant-count shape this pass caught) as a standing grep-based check rather than a manual read, so it
does not depend on an audit pass noticing.
