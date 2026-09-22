# AUDIT-CONFORM-2026-09-22 — ninth conformance pass

*Conformance auditor lane. Cold pass: docs read before any recent work. Finds, never fixes.*

**Range:** `6317b3839` (AUDIT-CONFORM-2026-09-21C) .. `0789e187d` (HEAD), plus the uncommitted working
tree at session start (`24SCAN-P2`/`24SCAN-P3` handoff: `OPEN-FINDINGS.md`, `REPORT-24SCAN-P3-builder.md`,
`REVIEW-r191-gate-24SCAN-P2-cDrivenReads.md`, `TODO-24SCAN-P3-builder.md`,
`gates/scan-destination/g_cellc_effect_test.go`, `ops/conductor/DIGEST-20260921.md`,
`services/knowledge/dense.go`, `services/knowledge/store.go`). 11 commits, 7 adjudicator rulings (D-10
through D-16), 5 reviewer rounds (r188–r191 plus the uncommitted r191), 2 builder rounds, one L5.7 operator
LIVE-read rejection cycle.

## Pre-registered checklist (written before reading any of the above)

1. **Invariant drift** — any accepted change that narrows a `docs/00` §3 property, however green its gate.
2. **The adjudicator** — every `delegated` ruling since last pass: inside the delegation? Should it have
   been PARKED? Does its stated ground actually appear in the docs it cites?
3. **Label honesty** — anything delegated presented as operator-reviewed.
4. **Gate laundering** — a gate reshaped to admit the code it was written to refuse.
5. **Parked-item rot** — AWAITING-OPERATOR items silently worked around instead of waited on.

## Verdicts

**1. Invariant drift — CLEAN.** `git diff --stat 6317b3839..HEAD -- docs/00-PRODUCT.md
docs/01-ARCHITECTURE.md docs/02-DELIVERABLES.md docs/03-METHOD.md docs/04-ANTIPATTERNS.md` is empty — no
constitution doc touched this range. No accepted gate or ruling in range purports to narrow a §3 property;
D-13/D-14 explicitly move the *opposite* direction (extending a grounding discriminator so more, not less,
gets admitted, and only after live-verifying the extension is warranted, not merely convenient).

**2. The adjudicator — CLEAN, and actively doing its job.** Read D-10 through D-16 in full.
- **D-16** (who owns delegated `OPEN-FINDINGS.md` Status closure, and should the file's own stale
  "Dave sets `Status`" line be corrected) rules to amend `OPEN-FINDINGS.md`'s rules section directly,
  citing `docs/00` §6's 2026-07-28 delegation row as the actual authority and `PROMPT-DECIDE.md` §3's
  literal "update the OPEN-FINDINGS row Status yourself" as the closest precedent. Checked the edit against
  the ruling: `OPEN-FINDINGS.md:9-21` now states the delegation's terms plainly and preserves both prior
  MEASURED-failure callouts plus a third recording the correction. One boundary note, not a finding: D-16
  extends its own literal grant ("update a row's `Status` cell") to "edit the file's governing prose" by
  analogy, self-disclosed and reasoned through explicitly (`DECISIONS-LOG.md` D-16, "considered against"
  §1) rather than asserted. Defensible on this read — `OPEN-FINDINGS.md` is not a constitution doc, and the
  edit transcribes an already-ruled fact rather than exercising fresh discretion — but it is the adjudicator
  widening what "delegated editing" covers by its own say-so, and is worth a future pass re-checking whether
  this precedent gets stretched further (e.g., toward findings-table content, which D-16 explicitly did
  *not* touch).
- **D-13/D-14** (the `24GROUND-P36`/`SBL-1` fronted-adjunct residual): both rulings independently re-verify
  the proposer's factual premise against the live tree before ruling — D-13 re-reads the actual fixture
  corpus and rejects the proposer's own recommendation (option 2, not option 1) on a measured distinction
  the proposer's filing asserted but never ran; D-14 re-runs both allegedly-broken frozen gates at HEAD
  before ruling. Both cite specific `docs/00`/`docs/03`/`docs/04` sentences that, checked against the actual
  documents read at the top of this pass, say what the rulings claim they say. This is the adjudicator
  functioning exactly as `PROMPT-DECIDE.md` §0 describes: ruling from independently-checked measurement, not
  from the proposer's account, and reversing a proposer's recommendation when the ground doesn't hold.
- **D-15** (does the L5.7 canvas approval authorize inventing wire fields) rules AGAINST the proposer,
  citing `docs/02` D-L5's frozen "re-presents, does not re-decide" line and `docs/07`'s own "forbidden from
  inventing the product API" header — both verified present and on-point in the docs read this pass. Routes
  the wire-contract question through the same prepared-diff channel H2 used, rather than ruling it itself.
  Correct instance of PARK-shaped caution inside a RULE verdict (narrows scope, defers the wire decision).
- No item this range was ruled that should have been PARKED — D-15 and D-16 are build-phase/ledger-hygiene
  judgment calls squarely inside the delegation; nothing touches a §3 invariant, the constitution docs, MBOM,
  or a physical/distribution act.

**3. Label honesty — CLEAN.** Every new REPORT/REVIEW file this range opens with a `delegated`/`Not
operator-reviewed` header (checked `REPORT-24SCAN-P3-builder.md`, `REVIEW-r191`, `REVIEW-r188`,
`REVIEW-r189`, `REVIEW-r190` directly — all four carry it). Every `OPEN-FINDINGS.md` Status closure this
range (`24SCAN-P2`, `24GROUND-P36`, `24GROUND-P37`) is written `CLOSED ... (delegated, reviewer)` or
equivalent, naming the reviewer round and the re-verification performed, never asserted as operator word.
The one place a real operator act is claimed — `950358fde`'s commit message quoting the operator's LIVE
read of the deployed L5.7 shell ("the demo surfaces were more featured, Worth a Look") — matches the
standing, already-audited pattern (`docs/00` §6 2026-09-21 L5.7 row: "after reviewing the canvas and
deploying the latest build for dogfood") rather than a lane inventing operator sign-off; not re-litigated
further, since verifying an operator's actual utterance is outside what any artifact in the tree can settle.

**4. Gate laundering — CLEAN, with one explicit refusal on record.** No gate's safe-side predicate, CONTRACT
text, or acceptance criterion was loosened to admit code this range. The one place the question was squarely
posed — D-14, considering option (3): widen `assertPairsAgree`'s census in `gates/grounding-frame-position`/
`-punctuation` to tolerate the fronted-adjunct asymmetry rather than fix the asymmetry — the adjudicator
rejects it in so many words, citing `docs/04`'s antipattern #10 ("the reviewer's mechanism is not exempt")
and D-12's prior refusal of the identical shape one round earlier. `gates/scan-destination`'s `24SCAN-P2`
fix (widening `cDrivenReads`) is the opposite of laundering: it makes the census *stricter* (drives three
previously-undriven methods), and the reviewer's own report catches and corrects its own prior "on
inspection none is off the safe side" claim rather than letting it stand uncontested.

**5. Parked-item rot — CLEAN.** `AWAITING-OPERATOR.md`'s five open items (D-1 gemma4:26b MBOM sign-off, D-2
glass drill, D-4 24RETR-P21 Phase 2, D-5 CLOSED/ruled-through, D-7 CLOSED/applied) checked against the live
tree: `grep -rn gemma4` across `.go`/`.json`/`.sh` outside `docs/`/`DECISIONS-LOG`/`AWAITING-OPERATOR` finds
nothing — D-1 not silently exercised. `OPEN-FINDINGS.md`'s `24RETR-P21` row is byte-unchanged this range
(still Phase-1-off-ramp state, no Phase 2 kickoff) — D-4's "parking authorises nothing... Phase 2 has no
kick-off" is holding, not worked around. No lane this range touched `ops/*-evidence/` or referenced an
excluded-lineage model.

## What was NOT re-litigated

`24SCAN-P1` (HIGH, pre-existing broader `services/knowledge` SQL-layer enumeration) and `24CONF-P15`/`P16`/
`P19` (the standing cross-unit grounding-family visibility gap) are named again by this range's own reviewer
rounds, correctly, as still open — this pass does not re-file them, per this charter's own rule against
duplicating a live row.

## Findings filed this pass

None. Every check above is clean against the range examined, and the one boundary judgment call (D-16's
self-executed edit) is disclosed, reasoned, and scoped narrowly enough that filing it as a finding would be
manufacturing a defect from a documented, defensible discretion call — the thing this charter's own closing
paragraph warns against ("an auditor that always passes has learned the pipeline's shape"). Recorded instead
as a watch item: the next conformance pass should check whether any FUTURE adjudicator ruling cites D-16 to
justify editing findings-table *content* (not just rules-section prose or a `Status` cell) — that would be
the boundary D-16 itself declined to cross, and crossing it unnoticed is exactly this family's recurring
shape (`24CONF-P12`/`P13`/`P15`/`P16`/`P18`).

## Checklist power

This is the first clean pass in the series (`AUDIT-CONFORM-2026-09-21B` filed a HIGH, `-21C` filed a HIGH);
one clean pass is not yet evidence the checks are losing power — no sharper checks proposed this round.

Delegated (`docs/00` §6, 2026-09-19). Not operator-reviewed.
