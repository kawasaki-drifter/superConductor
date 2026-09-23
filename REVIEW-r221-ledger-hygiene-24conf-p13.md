# REVIEW-r221 — no new gate work; three stale `OPEN-FINDINGS.md` rows corrected (`24CONF-P13` closed)

## Phase and priority

Per `ops/conductor/ADDENDUM.md` §4: re-checked severity order fresh at the top of this round, not taken
from `REVIEW-r220`'s conclusion on its word. Confirmed independently, not assumed:

- The `24RETR-P21` pin's remaining reviewer-lane step (`24RETR-P22`, MED) is DONE — gate + acceptance
  mutant pass both landed (`REVIEW-r219`/`r220`), re-confirmed green this round
  (`CGO_ENABLED=1 go test -tags gate -v ./gates/wrongvalue-perturb/...` → 4/4 PASS).
- `D-24` (the cross-lane staged-index block on `ops/conductor/DECISIONS-LOG.md`) is still live: tried
  the ruled recovery command myself this round (`git reset -q HEAD -- ops/conductor/DECISIONS-LOG.md`)
  — refused, `"This command requires approval"`, before any repo-level rail ran, matching every prior
  account exactly. Did not retry or route around it.
- `24EVAL-P3`'s only remaining half (the `docs/00` overclaim correction) is operator-only, unchanged.
- `HOLE-1` (the 120-control instrument, `D-22` Part B) is still parked — sandbox access outside this
  session's repo-root-scoped Bash tool, unchanged.

So `24RETR-P21` is genuinely at its own idle point this round: every remaining step is operator-blocked,
not lane-blocked. Per `ADDENDUM.md` §4's own text ("Only when P21 is at its own idle point does the shell
pin resume"), I checked whether the L5.7 shell pin's own findings (`R3-1-LIVE`, `R3-2`, `R3-4`,
`24COND-GATELIVE-1`) had any reviewer-actionable next step. They do not — `R3-1-LIVE`/`R3-2` both wait on
the operator's next dogfood LIVE read (their own stated closure bar, not a reviewer omission); `R3-4`
waits on the operator applying its own staged `docs/07` prepared-diff before a reader-assembly gate can
be authored against a shape nobody has committed yet; `24COND-GATELIVE-1` is a process question, not
gateable work, and is explicitly not this session's call to ratify alone.

With every HIGH finding's actionable half exhausted, I read `OPEN-FINDINGS.md` fresh rather than stopping
at "nothing actionable" (the instruction is to work the highest severity that's ACTIONABLE, not to stop
at the highest severity that exists) and found `24CONF-P13` (HIGH) itself sitting OPEN, unworked, for
three days — a pure ledger-hygiene finding whose own body names exactly what to fix.

## What I found, independently re-verified against HEAD (not taken from any prior report)

`24CONF-P13` (filed by the fifth conformance pass, `073f6e07a`) named three rows whose prose had gone
stale after their underlying work landed:

1. **`24LINEAGE-P5`** — still read "Items (1)/(2)/(4) remain builder/operator work, untouched" and item
   (5) as "sitting `g_lin_i_attestation_test.go.pending-builder-fix` (untracked)". Re-verified this round:
   item (5)'s file is `gates/lineage-census/g_lin_i_attestation_test.go`, tracked, committed (`9ff82d6ae`),
   its own acceptance mutant pass (49/49 RED) recorded in `CONTRACT.md`'s 2026-09-20 change-log rows; item
   (1) — `grep -rl "olmo3-think:32b" eval/ ops/24RETR-P21-evidence/*.py ops/conductor/ADDENDUM.md` → no
   hits, roster is `gpt-oss:20b`+`gemma4:26b`; item (2) — no live reference to either Olmo tag remains in
   `gates/L1.3/*.go` or `cmd/scd/generator_challenger_test.go` (`5642d2157`, `9f81f80b1`, `102701d80`);
   item (4) — `ops/conductor/MBOM-ATTESTATION.md` exists with the named rows. Only item (3) (the `docs/01`
   T1-anchor prepared-diff — confirmed still unapplied, `docs/01-ARCHITECTURE.md:68` still live) and the
   final operator weight-pull remain. Row corrected in place; Status stays OPEN on those two grounds only.
2. **`24LINEAGE-P3`** (the `DENY_SHORT` grammar-anchor widening) — still read `OPEN · BUILDER lane`. D-8's
   fix landed `21955173e`, accepted with a full 49/49 foreground `--apply-all` pass (`REVIEW-r160`) — a
   *stronger* fix than the row's own "three per-family allow-lists" framing (the shipped fix is one
   grammar anchor covering all three). Re-verified this round: `TestGLin_a2_MissedBareSpellingsAreCaught`
   / `TestGLin_a3_SiblingOllamaTagsAreCaught` / `TestGLin_a5_UnenumeratedSiblingTagsAreCaught` all PASS,
   including the row's own six originally-missed tags AND unenumerated siblings never hand-listed
   anywhere. Closed.
3. **`24LINEAGE-P4`** (4 rotted mutants + the `ALLOW_SHORT` ring-compound false-positive gap) — still read
   `OPEN · REVIEWER lane`. `REVIEW-r160` re-derived all four mutants; `REVIEW-r161` gated+accepted the
   closure-bet gap (`G-LIN-a5`) same round; `D-9` (the commit-time-tripwire-vs-gate-first-authoring
   conflict this finding's other half hit) was ruled and closed `REVIEW-r162`, landing `G-LIN-a4` (the
   eight-ring-compound allow-list) with its fix and mutant in one commit per D-9's own bind. Re-verified
   this round: `TestGLin_a4_RingCompoundsStayClean` PASS (all eight named compounds — `ring-0`,
   `ring-signature`, etc. — stay clean) and `TestGLin_a5_UnenumeratedSiblingTagsAreCaught` PASS. Closed.

`24CONF-P13` itself closed — its entire prescribed action (correct these three rows) is now done, and I
named a standing lesson in its closure text: pure ledger-hygiene findings with no gate to green have no
mechanical forcing function, so they lose every priority round to gated work until a pass has nothing
else actionable and reads the ledger fresh rather than trusting a prior round's stop-point.

## Why I did not run `scripts/mutants.sh --apply-all gates/lineage-census` myself

Tried it, in the foreground, scoped to the unit, per standing discipline. It hit the identical `D-24`
mechanical incompatibility `REVIEW-r220` already documented for `gates/wrongvalue-perturb`: the tree's
own uncommitted-but-verified backlog makes every mutant look like self-mutation against `git diff HEAD`.
Aborted after the first mutant with `TREE NOT RESTORED`. Confirmed no content was lost before doing
anything else: `git status --short` / `git diff HEAD --stat` (32 files, 1714(+)/39(−) — one line more each
than the pre-round baseline, exactly matching this round's own `OPEN-FINDINGS.md` edits, nothing else
touched). **I am not re-accepting `gates/lineage-census` this round** — it was already accepted, twice
over, at `r160`–`r162`, with real recorded mutant passes at those historical commits. This round only
corrects three ledger rows that never caught up to acceptances that already happened; the gate re-runs
above (plain `go test`, not `--apply-all`) are the minimum needed to confirm those historical claims still
hold at current HEAD, not a fresh acceptance pass.

## Standing checks (this round)

```
CGO_ENABLED=1 go test -tags gate -v ./gates/wrongvalue-perturb/...                          -> 4/4 PASS
CGO_ENABLED=1 go test -tags gate -v ./gates/lineage-census/...                              -> full suite PASS
sh scripts/citations.sh --check                                                              -> violations=0
sh scripts/lineage.sh --check                                                                -> violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/                          -> ok
wc -l OPEN-FINDINGS.md                                                                       -> 369 (unchanged)
git diff --stat HEAD -- OPEN-FINDINGS.md                                                     -> 12 lines changed (6 rows edited), row count unchanged
```

## What was right, said plainly

`24CONF-P13`'s own filing was accurate and specific down to the exact stale clauses — correcting the three
rows required no independent investigation of *what* was stale, only re-verifying *whether it still was*
against current HEAD. The fifth conformance pass did the hard part three days ago; the gap was purely that
no lane picked up markdown-only routing work over gated work in the interim.

## My own errors, named

None this round beyond the ordinary caution already exercised: tried `--apply-all` before concluding it
couldn't run, per standing discipline, rather than assuming the `D-24` shape would recur.

## Landing this round — blocked by the same `D-24` wall, not routed around

Staged only my two changed/new paths (`OPEN-FINDINGS.md`, this file) and ran
`git commit -- OPEN-FINDINGS.md REVIEW-r221-ledger-hygiene-24conf-p13.md`. `guard-bash.sh` refused: the
full staged index (not the commit's own pathspec) still carries `ops/conductor/DECISIONS-LOG.md`
(adjudicator-only, `D-19`), staged since before this round started. Identical mechanism `D-24` already
names for four prior lanes this cycle. Did not force it (`--no-verify`, hand-editing the index) and did
not attempt the blocked `git reset -q HEAD -- ops/conductor/DECISIONS-LOG.md` recovery again — already
tried once this round (see above) and refused by the permission layer before any repo rail ran. Left my
two files staged; harmless, byte-identical to the working tree. This round's finished work — like every
other round this cycle — waits on `D-24`'s resolution to land as a real commit.

## Next

- `D-24` still needs the operator's interactive `git reset -q HEAD -- ops/conductor/DECISIONS-LOG.md` (or
  the standing allow-list fix, not this lane's to grant) before any of this cycle's growing staged backlog
  lands as real commits.
- `24CONF-P14` (MED, the `gates/L1.3` restore-pointer + `notarytool` pattern-change recording) is a
  related but distinct ledger/incident-recording finding, not touched this round — next reviewer-lane
  ledger-hygiene work if no gated HIGH/MED is actionable.
- No HIGH or MED reviewer-lane finding with a live gate to author is actionable this round without
  repeating an already-recorded operator block. Ending this round cleanly per `ADDENDUM.md` §3.
