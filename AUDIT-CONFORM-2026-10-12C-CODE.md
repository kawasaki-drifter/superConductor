# AUDIT-CONFORM-2026-10-12C-CODE — third conformance pass on `surface/code`

**Tree:** `surface/code`. **Role:** auditor (conformance). **Range audited:** `046bb4c98..5a3de14e1`
(HEAD), 41 commits — everything landed since `AUDIT-CONFORM-2026-10-12B-CODE.md`'s own filing commit,
including: the rest of `24CODE-P3` items (4) and (5) (`G-CODEm`/`G-CODEn`/`G-CODEo`), the `24CODE-P7`
and `24CODE-P9` prover/operator cycle, `H-code-f`'s discharge and `24CODE-P4`/`24CODE-P11`'s closure
(`G-CODEp`), the `24CODE-P12` session-identity race found by PROVER PASS 4 and closed (`G-CODEq`), and
the Code surface's SwiftUI (S1–S8, `TODO-L5.8.md` fully ticked, `xcodebuild` Release confirmed).

## Method note

Read, in order, before opening any `REVIEW-CODE-*.md`/`REPORT-CODE-*.md` from this range:
`docs/00-PRODUCT.md` §§2–6, `docs/03-METHOD.md`, `docs/04-ANTIPATTERNS.md`, `CLAUDE.md`'s standing
rulings, the conductor ADDENDUM (as appended to this prompt), and `docs/design/L3.9-L5.8-code-surface.md`
(re-read in full). The five checks below were written down from those documents, and from the two prior
audits' own method, before reading this round's `REVIEW`/`REPORT` prose for content.

## Pre-registered checklist

1. **Separation of powers** (`docs/03` §2) — no BUILDER commit touches `gates/`.
2. **Mutant rule / definition of done** (`docs/03` §3–4) — every gate accepted this round
   (`G-CODEm`, `G-CODEn`, `G-CODEo`, `G-CODEp`, `G-CODEq`) carries an independently-reproduced red
   mutant; the SwiftUI "fully built" claim is checked against the spec's own acceptance bar (the
   operator's LIVE read) so "built" is not quietly promoted to "accepted."
3. **C9 — recorded before served** (spec C9) — for `/v1/code/apply` and `/v1/code/revert`
   specifically, carried forward from the second audit's own open item: still honestly named, or
   quietly laundered this round.
4. **Decision-protocol discipline** (ADDENDUM §1–2) — were this audit's own prior findings
   (`24CODE-P7`, `24CODE-P8`) properly routed/ruled; are the `OPERATOR HAND` rulings on `24CODE-P10`/
   `24CODE-P11` genuine operator acts, not a lane self-ruling a fork it should have parked.
5. **Ledger honesty** (`OPEN-FINDINGS.md`'s own preamble) — the exact recursive shape this role
   has now named twice (`24CODE-P2`, `24CODE-P6`): does every row whose own ask was fulfilled get
   told back onto itself, or does a third instance exist uncaught by the loop itself.

## Verdicts

### 1. Separation of powers — HOLDS

`git show --name-only` across all 13 BUILDER commits in range (`5a3de14e1, b398d25d6, bc2660119,
ffbe7bfa1, f9176828b, 6b933e483, 7d9ad848a, d8f29df50, 39806089a, 0f565c2fb, bb196b044, 113f73cad,
c124b2c05`): none touches any path under `gates/`. `f9176828b` (the `24CODE-P11` fixture pause lever)
touches only `cmd/scd/code_gate.go` — a `//go:build gate` test-fixture file that lives OUTSIDE `gates/`
by the tree's own established convention (`compute_gate.go`'s sibling, named in the file's own header),
absent from the LIVE build, never a path `gates/` actually governs. `gates/` is touched only by
REVIEWER commits (`c52403376, 110e0dc25, ecab86797, d6e491205, 2c96daf60, 1d7851242, deb568a4c,
88529ef91, 62e3b4db9, d89c1b896, 09962e7e5, dadf9a7ae, 57e07ae9d, 2aaa5e867, d7b728ec2, 234c4b062,
ac141e958, f43d05220, 55923c5f9, 058e5242c, bc5b5d78e`) and the two PROVER-PASS filing commits, neither
of which creates or edits a gate file. No violation found.

### 2. Mutant rule / definition of done — HOLDS for all five new gates

Independently re-run, not taken on report text:

```
CGO_ENABLED=1 go build ./...                                           clean
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L3.9/...             ok
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 ./gates/code/... -run 'TestCode$' -v
   28/28 subtests PASS, including GCODEm (x3), GCODEn (x3), GCODEo, GCODEp (x4), GCODEq
sh scripts/citations.sh --check                                        violations=0 (cited=409 resolving=404)
sh scripts/lineage.sh --check                                          violations=0 (files=420, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/      ok
```

`REVIEW-CODE-r17.md`/`r18.md` (`G-CODEm`/`G-CODEo`), `r16.md` (`G-CODEn`), `r18.md`/`r19.md` (`G-CODEp`),
and `r20.md`/`r21.md` (`G-CODEq`) each show the full reviewer-method sequence read directly from the
documents: gate authored and verified RED against the real, unfixed handler first, builder greens it,
then a reviewer-authored mutant pass with the full-unit sweep re-run for rot. `r21` is the clearest
instance of the discipline generalizing correctly: committing `G-CODEq`'s own mutant rotted two
*unrelated* `G-CODEn` mutants (anchor text moved under the same fix), and the round caught this from
the runner's own `FAILED TO APPLY` signal and repaired both before claiming acceptance — `docs/04` §3's
"#10, again" lesson and this role's own second-pass note about `r8`'s rot-catch, now a third instance,
each time caught by the round itself rather than left for an audit to find.

**The SwiftUI claim is correctly scoped, not laundered.** `TODO-L5.8.md`'s checklist and
`REPORT-CODE-b19.md`'s "no new work" writeup both say "fully built" / "fully ticked," never "accepted."
Both name, explicitly, that acceptance is a different and later event: `TODO-L5.8.md:17-19` — "the
reviewer still owns the wire half of L5.8 … and still authors it after `24CODE-P3` items (1) to (5) are
accepted; L5.8 is not DONE before that exam and the operator's LIVE read" — matching the spec's own
"Acceptance" section verbatim. `REPORT-CODE-b14.md`'s HOLES section names, unprompted, four unclosed
gaps in what was built (target-size/contrast unmeasured, `session` field unused by the client,
no diff-row-to-file-pane link, `target` never sent) rather than rounding the checklist up to silence.
`xcodebuild -project superConductor.xcodeproj -scheme superConductor -configuration Release
-derivedDataPath "$PWD/build/dd"` is the one checklist line that could not be verified from report
text alone this pass (a 10+ minute build this audit did not re-run, matching the ADDENDUM's own "never
in a sweep" spirit for an expensive LIVE-shaped act with no new code since `0f565c2fb`); accepted as
reported, flagged here rather than silently assumed.

### 3. C9 — recorded before served, for apply/revert — STILL NAMED AS UNMET, NOT LAUNDERED

Read `cmd/scd/code.go:275-277` directly, unchanged this round: *"Recorded before it answers is
`H-code-g`… this does not yet append to the record."* `gates/code/CONTRACT.md`'s `H-code-g` entry is
unchanged in this range (confirmed: `git log 046bb4c98..HEAD -- gates/code/CONTRACT.md` touches the
file repeatedly for `G-CODEm`/`G-CODEo`/`G-CODEp`/`G-CODEq` rows, never for `H-code-g`'s own text), and
`OPEN-FINDINGS.md`'s `24CODE-P3` row still lists item 1's "recorded BEFORE answered (C9)" among what
the row considers satisfied for the five now-mounted routes generally — correctly, since C9 for
`task`/`file`/`workspace` is accepted and only the apply/revert residual (`H-code-g`) remains carried.
**Verdict: unchanged from the second audit's own finding, honestly carried, not touched this round.**
This is the correct application of `docs/03` §5 ("deferrals name their revival condition") holding
stably across a third pass, not merely once.

### 4. Decision-protocol discipline — HOLDS; this audit's own prior findings were properly closed

`24CODE-P7` (the un-routed `24CODE-P4` closure fork) is **CLOSED** by the operator's own hand
(`c335c6db8`, `24CODE-P11`'s filing): *"the fork is ruled in `24CODE-P11`: `24CODE-P4` stays OPEN until
`H-code-f` is discharged by a gate... No `DECISIONS-PENDING.md` entry is needed for a fork that has
been ruled."* This is a legitimate operator act — ruling a fork directly is always open to the operator
(the reserved set and the decision-protocol constrain what a LANE may rule on its own, not what the
operator's own hand may do) — and the ruling is reopenable, correctly labelled. `24CODE-P8` (the
reserved-instructions-file commit-attribution gap) remains correctly **OPEN**: no commit in this range
touches `ops/conductor/ADDENDUM.md` or `CODE-TREE.md` at all, so there is nothing new to report and
nothing stale about leaving it as filed — a process question about the permission system, not something
this tree's ordinary build work could discharge. The two `OPERATOR HAND` commits this round
(`af1d59e0a` filing `24CODE-P10`, `c335c6db8` filing `24CODE-P11`) are each corroborated as genuine
human intervention by the project's own established "operator's session hand" terminology
(`CLAUDE.md`, `ops/conductor/CODE-TREE.md`, `AWAITING-OPERATOR.md`'s `D-C1`–`D-C4` rulings all use the
identical phrase for the same actor) — not a lane self-labelling. No new reserved-set item was filed or
ruled this round: `git log 046bb4c98..HEAD -- ops/conductor/AWAITING-OPERATOR.md
ops/conductor/DECISIONS-PENDING.md ops/conductor/DECISIONS-LOG.md` returns nothing, and `D-C1` (Granite
4.2 30B, parked NOT-admitted before this range began) is untouched — no commit pulls, references, or
works around it.

### 5. Ledger honesty — BREAKS A THIRD TIME: `24CODE-P10`'s own row was never told its ask was done

`24CODE-P10` (`OPEN-FINDINGS.md:405`, filed `af1d59e0a`) asked for exactly two things, with an explicit
"standing order": *"reviewer gates RED, builder builds, mutant pass."* Both happened, in full, inside
this audited range:

- `REVIEW-CODE-r17.md` (`62e3b4db9`) authored `G-CODEm`/`G-CODEo` RED against the real, unfixed handler.
- `REPORT-CODE-b16.md` (`d8f29df50`, `7d9ad848a`) built the fix green.
- `REVIEW-CODE-r18.md` (`88529ef91`) ran the acceptance mutant pass — four mutants, all RED, 17/17
  full-unit sweep clean — and states in its own text: *"`G-CODEm` and `G-CODEo` are DONE."*
- `gates/code/CONTRACT.md`'s own Change-log (lines 376–377) records, twice, in its own words:
  *"Discharged `H-code-j`."*
- `TODO-L3.9.md:1-4` (the builder's own memory file, written the round immediately after) opens by
  naming this explicitly: *"`REVIEW-CODE-r18.md` accepted `G-CODEm`/`G-CODEo`'s mutant pass (round 16's
  work, discharging `H-code-j`)."*

Independently re-run above (§2): `GCODEm_workspace_refuses_the_model_store_root`,
`_refuses_the_app_root`, `_accepts_a_fresh_directory`, and `GCODEo_task_result_carries_the_open_session_id`
all PASS against the current handler — the acceptance is real, not merely claimed.

**None of this ever reached `OPEN-FINDINGS.md:405`.** `git log 046bb4c98..HEAD -- OPEN-FINDINGS.md`
lists nine commits touching the file in this range; neither `62e3b4db9` nor `88529ef91` — the two
commits that did the actual gating and accepting — is among them. The row today reads exactly as filed:
*"OPEN — reviewer lane first (the gates), then builder. Not from an audit pass; reopenable or
re-gradable at the operator's word."* This is the identical shape named by `24CODE-P2` (first audit) and
`24CODE-P6` (second audit) — an artifact's own closure condition was met and nothing told the artifact —
now a **third** occurrence, and this time inside the very reviewer rounds (`r17`, `r18`) whose own prose
shows they knew the discharge had happened. Contrast with the same range's `24CODE-P4`/`24CODE-P11`
(`2dd0b3cc4`, commit message itself says "close 24CODE-P4/24CODE-P11") and `24CODE-P12`
(`ecab86797`, "close 24CODE-P12") — both closed in the SAME commit as their acceptance, specifically
because the commit message and the review document treated "accept the mutant pass" and "close the
ledger row" as one act. `r17`/`r18`'s commit messages ("gate 24CODE-P10 (G-CODEm, G-CODEo)," "accept
G-CODEm/G-CODEo mutant pass") never mention `24CODE-P10`'s own `Status` cell at all — the gap is a
missing habit at the point of commit, not a reasoning error; nothing in either review document is
wrong, and nothing was hidden.

This recurrence is itself informative for this role's own "two consecutive clean passes" question
(§3 of this role's charter): the ledger-honesty check is **not** losing power — it has found a real,
previously-uncaught gap in all three passes run so far on this tree. What is losing power is the
project's own informal remedy ("be more careful to close the row") — the same `docs/03` §1 diagnosis
("`be more careful` is not a fix. The fix is structural.") applied one level up, to the ledger itself
rather than to code. Recommending a structural check (a D-item, not an edit made here): a commit whose
message or review document contains "discharge(d)"/"accept(ed)… mutant pass" naming an `H-code-*` or
`24CODE-P*` id, with no hunk touching that id's own line in `OPEN-FINDINGS.md`, is exactly the
mechanical shape `docs/04`'s own antipattern table catches for code (#10's gate-measures-a-proxy family)
applied to the ledger: a check that greps commit messages for a named finding id against the diff's own
touched lines would have caught `r18` the moment it ran, the same way `G-L39-C6f`'s CI-time mutant check
catches a code regression. Not built here — auditor charter is find, never fix.

## Findings filed

- **`24CODE-P13`** (MED, ledger hygiene, third occurrence of the `24CODE-P2`/`24CODE-P6` shape) —
  `24CODE-P10`'s own `Status` cell was never closed even though both halves of its own standing order
  ("reviewer gates RED, builder builds, mutant pass") completed in full within this audited range,
  `H-code-j` was discharged, and the builder's own next-round memory file (`TODO-L3.9.md`) independently
  confirms the discharge in its opening line. Graded MED, matching `24CODE-P2`'s own grade for the
  identical first-order shape (a completed HIGH-graded row left reading OPEN), not `24CODE-P6`'s LOW
  (which was the one-level-up recursive case). Appended below, `Status: OPEN` — not closed by this pass
  (auditor charter: find, never fix, never close its own finding — the reviewer lane holds
  `24CODE-P10`'s own status cell, exactly as `24CODE-P2`/`24CODE-P6` were each left for the next lane).

## What a clean pass says, named plainly

No invariant drift, no gate laundering, and no mislabeled `delegated` act were found across 41 commits
and five newly-accepted gates (`G-CODEm`, `G-CODEn`, `G-CODEo`, `G-CODEp`, `G-CODEq`), each independently
re-verified green with its mutant pass re-confirmed from report text and, where practical, re-run
directly. Separation of powers holds exactly, including for a test-fixture file (`code_gate.go`) that
could plausibly be mistaken for gate territory and is not. The SwiftUI build is honestly described as
built-not-accepted, with its own holes named rather than rounded up. `C9` for apply/revert remains
correctly named as an open gap for a second consecutive audited range, not laundered into looking
finished. The decision-protocol gap this role named last pass (`24CODE-P7`) was properly ruled by the
operator's own hand rather than left to rot, and the mechanism gap (`24CODE-P8`) is correctly still
open with nothing new to say about it. The one defect this pass found is not in the product: it is the
ledger's own bookkeeping, for the third straight pass, now graded enough times that the fix belongs at
the process level (a mechanical commit-message check), not in another round of "watch for it."
