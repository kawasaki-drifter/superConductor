# AUDIT-CONFORM-2026-09-22B — tenth conformance pass

*Conformance auditor lane. Cold pass: docs read before any recent work. Finds, never fixes.*

**Range:** `d712e70b2` (the commit that landed AUDIT-CONFORM-2026-09-22.md, ninth pass) .. `6ecb3abe7`
(HEAD). 20 commits, 0 adjudicator rulings (`DECISIONS-LOG.md`/`DECISIONS-PENDING.md`/`AWAITING-OPERATOR.md`
byte-unchanged this range), 6 reviewer rounds (r192–r197), 6 builder rounds, 1 prover pass (190), 1 ops
deploy-window record. Plus the uncommitted working-tree delta at session start (`ops/conductor/DIGEST-
20260922.md` ledger-tail append, `ops/conductor/.driver.lock/pid` — the live driver's own lock file, not
content).

## Pre-registered checklist (written before reading any of the above)

1. **Invariant drift** — any accepted change that narrows a `docs/00` §3 property, however green its gate.
2. **The adjudicator** — every `delegated` ruling since last pass: inside the delegation? Should it have
   been PARKED? Does its stated ground actually appear in the docs it cites?
3. **Label honesty** — anything delegated presented as operator-reviewed.
4. **Gate laundering** — a gate reshaped to admit the code it was written to refuse.
5. **Parked-item rot** — AWAITING-OPERATOR items silently worked around instead of waited on.

## Verdicts

**1. Invariant drift — CLEAN.** `git diff --stat d712e70b2..HEAD -- docs/00-PRODUCT.md
docs/01-ARCHITECTURE.md docs/02-DELIVERABLES.md docs/03-METHOD.md docs/04-ANTIPATTERNS.md` is empty — no
constitution doc touched this range. The two live wire additions this range (`worthalook.go`'s `doc_id`
field, `verbs.go`'s dispatch-classifier narrowing) both move toward the provenance invariants, not away:
`resolveWorthALookDocID` returns `""` on anything short of a genuinely surviving citation (mutant
`g-walr-b-fabricated-doc-id` RED confirms no fabrication path), and the `classifyAskKind` narrowing
(`2704336fd`) fixes a MISROUTING failure (questions wrongly reaching the `computed`/`report` paths) rather
than loosening any grounding check.

**2. The adjudicator — N/A, none exercised.** `DECISIONS-LOG.md`, `DECISIONS-PENDING.md`, and
`AWAITING-OPERATOR.md` are byte-identical at `d712e70b2` and `HEAD` (empty diff, confirmed directly, not
inferred). `REVIEW-r192`'s `24CONF-P6` closure cites `D-17`, but `D-17` was ruled and logged in the PRIOR
range (`DECISIONS-LOG.md` predates `d712e70b2`) — this pass finds no new ruling to check.

**3. Label honesty — CLEAN on the substantive check, one convention gap noted.** Every OPEN-FINDINGS.md
`Status` transition this range that actually CLOSES a row carries the label correctly: `24DISP-P1`
("**CLOSED (delegated)** 2026-09-22, reviewer round r196"), `24WALR-P1` ("closed (delegated)"), `24CONF-P6`
(closed under `D-17`, already covered by the prior pass). No row this range is closed and presented as
operator-reviewed. Separately, and NOT filed as a finding because it does not meet the bar: none of the 4
new builder REPORT files or 4 of the 5 new REVIEW files (`r193`, `r195`, `r196` §body prose, `r197`) open
with the `*Lane: ..., delegated*`-plus-trailer convention `REVIEW-r192` and the ninth pass's sampled files
used — they instead open with `**Lane:** reviewer, under the standing build-autonomy delegation
(ops/conductor/ADDENDUM.md)`, functionally equivalent but inconsistent phrasing. No file in range claims or
implies operator authorship. Worth a future pass re-sampling if the phrasing keeps drifting, not worth
filing today.

**4. Gate laundering — CLEAN.** The one census change this range (`d61796fe8` widening `gates/ask-dispatch`
`G-DISP-f` from 15 to 21 rows) is independently re-run: STRICTER, not looser — it adds `24DISP-P2`'s 6 fresh
misrouting rows verbatim and leaves the original 15 unaffected, RED 6/21 confirmed by the mutant pass rather
than argued. The two mutant repairs in `REVIEW-r194` (`g-l57-d-merged-shape`'s anchor widened from a
four-field to a five-field struct; `wal-route-registered-unauthenticated`'s neighbour-check loosened from a
whole-line anchor to a substring match) both touch NEIGHBOUR/anchor plumbing, not the safe-side predicate
each mutant asserts — both re-verified RED after repair, both committed before the apply pass (avoiding the
runner's own self-mutation misfire), both self-disclosed as rot repair rather than silently folded in.

**5. Parked-item rot — CLEAN.** `AWAITING-OPERATOR.md` is byte-unchanged this range (confirmed by empty
diff, not just re-reading it) — D-1/D-2/D-4/D-5/D-7 sit exactly where the ninth pass left them. No lane this
range referenced an excluded-lineage model or touched frozen `ops/*-evidence/`. `citations.sh --check`,
`lineage.sh --check`, and `TestG09` were re-run independently at HEAD by this pass (not trusted from any
report): all three clean (`cited=366 resolving=361 violations=0`; `files=388 json-bindings=10 violations=0`;
`TestG09` PASS).

## Finding filed this pass

**`24CONF-P20` (MED) — `OPEN-FINDINGS.md:325`, the `H-L57-2` row is stale and self-contradicting against
the tree it describes, uncorrected across at least five reviewer/builder rounds spanning both sides of this
audit boundary.** `H-L57-2` was authored 2026-09-21 (`3b7df793`) asking for an `/v1/ask` dispatcher; the
dispatcher was built the same day (`f37a3b7f9`, predates this range) and reviewer-ACCEPTED the same day
("REVIEWER r188: accept gates/ask-dispatch (H-L57-2) — mutant pass 5/5 RED", `0ebfd646f`) — but that
acceptance commit's diff to `OPEN-FINDINGS.md` is empty; the row's `Status` cell and body text were never
updated. The row today still reads **`Status: OPEN`** and **"Until it lands the shell renders answers only"**
— both now false: the dispatcher has been live since `f37a3b7f9`, and this very range built an entire
follow-on unit (`gates/ask-dispatch` `G-DISP-c` through `f`, `24DISP-P1`/`P2`) directly on top of it.
This is not a live-work miss — every one of the four reviewer rounds this pass reads (`r193`, `r195`,
`r196`, and the pin-exhaustion builder note `dbb71f3b7`) explicitly KNOWS and STATES "`H-L57-2` is already
accepted (`REVIEW-r188`)" in their own scope-selection prose, cross-referencing the acceptance correctly
every time — yet none of the four ever wrote that fact back into the row itself, so a fresh context reading
`OPEN-FINDINGS.md` cold (the file's own header: **"the only audit artefact the reviewer reads"**) would be
told a MED, operator-elevated, L5.7-critical-path finding is still open and blocking, and would have to
re-derive from tribal cross-referencing (as four consecutive rounds did, correctly but repeatedly) that it
is not. This is the same shape as the already-tracked `24CONF-P12`/`P13`/`P15`/`P16`/`P18` ledger-drift
family — a `Status` cell surviving multiple rounds past its own substance closing — but a previously
unnamed instance: `grep -l H-L57-2` across every `AUDIT-CONFORM-*.md` and `DECISIONS-LOG.md` returns
nothing. Routed as a fresh row per this charter's own rule against re-filing a live one — this is not a
duplicate of `P12`/`P13`/`P15`/`P16`/`P18`, which name different rows. **Not laundering, not mislabelled** —
nobody claimed the dispatcher doesn't exist to hide anything; every session correctly knew better and said so
in prose. The defect is mechanical: the acceptance act (`0ebfd646f`) never touched the ledger it was
accepting against, and five rounds since have paid the tribal-knowledge tax rather than the one-line fix.

## What was NOT re-litigated

`24SCAN-P1` (HIGH, pre-existing broader `services/knowledge` SQL-layer enumeration), `24CONF-P15`/`P16`/
`P19` (the standing cross-unit grounding-family visibility gap), and `24COND-DRIFT-1` (MED, filed
pre-range at `26fd76909`, the exam-residue/driver-halt gap) are all still open and correctly not re-filed.
The `R3-1`/`R3-2`/`H-L57-1`/`L5.7-R2` pin items were checked for compliance specifically: contrary to an
initial read, the reviewer's move from `worthalook-resolve` (R3-1) to `gates/ask-dispatch` (`24DISP-P1`,
not literally named in the pin's id list) is NOT pin drift — `24DISP-P1` is the direct, HIGH-severity
continuation of `H-L57-2`'s own dispatcher (named as such in `REVIEW-r195`'s own scope-selection prose,
citing the pin's "tagged L5.7" clause), and by the time of that move `R3-1`'s wire half, `R3-2`'s session-
persistence layer, `L5.7-R2`'s builder round, and `H-L57-1`'s reviewer-side work (prepared diff) were all
either done or genuinely operator-blocked — self-disclosed correctly in `dbb71f3b7`'s "Pin (L5.7-shell)
exhausted this pass" note, independently confirmed against the row texts rather than taken on the builder's
word.

## Checklist power

Second consecutive pass with only one finding, and this one is a ledger-hygiene MED rather than a
methodology breach — the four load-bearing checks (invariant drift, adjudicator grounding, gate laundering,
parked-item rot) have now returned CLEAN across ten passes running. The finding that DID surface came from a
different motion than the five-point checklist: cross-referencing what five separate rounds' own prose
claimed about one row against what that row's own text still says, rather than checking any single
commit in isolation. Proposing this as a SIXTH standing check, not a replacement: **row/prose
consistency** — for any `OPEN-FINDINGS.md` row touched (cited, not edited) by two or more rounds in the
audited range, diff what the rounds SAY about its status against what the row's own `Status` cell and body
text currently say. The `H-L57-2` shape (everyone correctly knows, nobody writes it back) will not be
caught by "was a closure mislabelled" — it requires asking "does a row that multiple rounds treat as settled
still read as open."

Delegated (`docs/00` §6, 2026-09-19). Not operator-reviewed.
