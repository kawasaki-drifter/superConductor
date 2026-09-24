# AUDIT-CONFORM-2026-09-24 — sixteenth conformance pass

*Conformance auditor, `PROMPT-AUDIT.md`. Frozen docs read first, work examined second, per §1. Finds,
fixes nothing.*

## Range

`214b93536` (`AUDIT-CONFORM-2026-09-23E`'s own HEAD) → `HEAD` (`533324072`), 16 commits, ~1 day
(2026-09-24 08:48–11:29). Dense window: two ledger-lag sweeps, one adjudicator ruling (D-25), one full
gate→fix cycle on a fresh conductor-rails HIGH (`24CONF-P26`), and the `24RETR-P21` Phase-1 acceptance.

## Pre-registered checklist (written before reading any of the new round's work)

From `docs/00-PRODUCT.md` §3/§6, `docs/03-METHOD.md`, `docs/04-ANTIPATTERNS.md`, `CLAUDE.md`,
`PROMPT-AUDIT.md` §2:

1. **Invariant drift** — any accepted change narrowing a §3 property.
2. **Adjudicator fidelity** — every delegated ruling since last pass, independently re-verified: inside
   the delegation, reserved-set correctly parked, stated grounds actually present in the cited docs.
3. **Label honesty** — delegated work never presented as operator-reviewed.
4. **Gate laundering / mutant discipline** — only reviewer lane touches `gates/**`; mutants run to
   completion, not asserted; claimed counts match disk. Particular scrutiny on the fresh `G-RAIL-g`
   gate→fix cycle since it's a rail mechanism, same family the auditor has flagged twice before.
5. **Mechanism integrity** — a control's own claimed effect verified by RUNNING it, not reading source or
   trusting a report (`docs/03` §5) — last pass's own finding (`24CONF-P25`) was exactly a report trusted
   instead of run; check whether that pattern recurred, and whether `24CONF-P25`'s own closure this window
   is real.

## What happened this window

Six commits of ledger-lag closures (`24SEAL-P6`, then six more stale rows including two HIGH), the
`24RETR-P21` Phase-1 acceptance on the clean `gpt-oss:20b`+`gemma4:26b` roster, an adjudicator ruling
(`D-25`, Phase-2 training-corpus scope), and a full gate-first cycle on a fresh HIGH prover finding
(`24CONF-P26`, prover pass 199) — a `guard-bash.sh` false-negative on relocated commits (`git -C <dir>` /
`cd <dir> &&`) that let a forbidden-file commit land unblocked.

## Verdicts

**1. Invariant drift — CLEAN.** `git diff --stat 214b93536..HEAD -- docs/00-PRODUCT.md
docs/01-ARCHITECTURE.md docs/02-DELIVERABLES.md docs/03-METHOD.md docs/04-ANTIPATTERNS.md` is empty.

**2. Adjudicator fidelity — CLEAN on `D-25` itself.** Independently re-checked `D-25`'s stated grounds
rather than trusting the ruling's own citations: `def perturb_classes` is real, at
`eval/wrongvalue_perturb/perturb.py:88`; `corpus-deploy-flat` is confirmed the standing real corpus named
across `ops/PHASE-0-AND-A1-2026-09-10.md`, `ops/DEPLOY-WINDOW-RECORD-2026-09-10.md`, and the P19/P20
evidence trees — not a name the ruling invented to support its reserved-set finding. The reserved-set
check (not distribution, not the frozen completion set, not a §3 relaxation, not a constitution amendment,
not a physical act, not MBOM) holds up against `ADDENDUM` §2's five items. The declined binding (not
adopting the illustrative "30-80k pairs" figure as a hard target) is the correct discipline — `docs/00` §6
names exactly this failure mode ("an unexecuted swap is a debt, not a default").

**3. Label honesty — CLEAN.** Spot-checked `REVIEW-r228`, `REVIEW-r229`, `REVIEW-r231`, `REVIEW-r232`,
`REPORT-24CONF-P26-builder.md` — all open or state "delegated ... Not operator-reviewed" / "delegated"
consistently. `D-25`'s commit message and `DECISIONS-LOG.md` entry both close "Delegated; reopens at
operator word."

**4. Gate laundering / mutant discipline — CLEAN, with one item correctly still open.** Only reviewer-lane
commits touch `gates/**` this range (`ff26716db` r232, `2fc11b268` r228, `4f6923e47` r227) — confirmed no
builder/prover commit does. `G-RAIL-g`'s three tests were written and committed gate-first (`ff26716db`),
independently reproduced RED against the hook as shipped, and the builder's fix (`533324072`) touches only
`scripts/hooks/guard-bash.sh` — no test file, no `CONTRACT.md`, no mutants directory. Acceptance mutants
for `G-RAIL-g` are correctly **not yet run** and `24CONF-P26`'s `OPEN-FINDINGS.md` row (line 374) correctly
still reads OPEN — verified directly against the file this pass, not taken from any report.

**5. Mechanism integrity — CLEAN, `24CONF-P25` closure independently reproduced.** Last pass's own finding
was a false "verified by grep" claim about the exam-residue latch; `REVIEW-r229` closed it this window by
*running* the mechanism (`sh scripts/mutants.sh --exam-residue` → exit 0; `sh scripts/git-hooks/pre-commit`
→ exit 0). This pass re-ran both independently at current HEAD rather than trusting `r229`'s report:

```
sh scripts/mutants.sh --exam-residue          -> exit 0, no output
sh scripts/git-hooks/pre-commit               -> exit 0, no output
ls .git/exam-worktree-active                  -> No such file or directory (marker absent)
```

The closure is real, not restated. `24CONF-P26`'s own prover filing (`a40ae79f7`) states "RUN not READ:
reproduced twice against real git in a disposable scratch repo," and the reviewer (`ff26716db`)
independently reproduced RED against the hook as shipped before gating it, and the builder ran the full
`TestGRail_a` through `_g` suite (not just the new tests) to confirm no regression — the discipline this
check exists to demand.

## Finding — routed to `OPEN-FINDINGS.md`

| ID | Sev | Unit | Finding | Status |
|---|---|---|---|---|
| `24CONF-P27` | MED (a scope question about an operator's own explicit priority directive was answered by the party proposing to act on it, not by the adjudicator that exists for exactly this — but disclosed plainly, reasoned in writing, cost one round, and the substance chosen was defensible; distinguished from `24CONF-P21`'s HIGH by absence of impersonation or concealment) | `ops/CONDUCTOR-RUNBOOK.md` ADDENDUM §4 (the `24RETR-P21` pin: *"worked FIRST this cycle, ahead of ALL other open findings"*) × `REVIEW-r232-gate-24CONF-P26-relocated-commit.md:118-119` × `REPORT-24CONF-P26-builder.md:6-7,86` × `ecbc38be6` (`D-25`, which unblocks P21 Phase-2 kick-off) × `533324072` (the builder round that deferred it) | **The reviewer decided, on its own reading, that the ADDENDUM §4 severity-first rule licenses skipping the operator's pin, and instructed the builder accordingly — a scope call about how two operator-level directives interact, resolved by the proposer instead of routed to the adjudicator.** Sequence, verified against the commits directly: `ecbc38be6` (adjudicator, `D-25`) ruled the Phase-2 training-corpus question and explicitly states "next concrete act unchanged: builder lane, Phase 2 kick-off" — P21's pinned builder-lane work was live and unblocked at that instant. The very next reviewer round (`ff26716db`, r232) gated a fresh HIGH prover finding (`24CONF-P26`) instead, and its own "Next" section directs: *"If `D-25`'s Phase-2 pipeline becomes buildable work before that fix lands, builder lane should prefer it only if `24CONF-P26` (HIGH) is otherwise blocked — it isn't; the gate above is unblocked, real, gated work sitting ahead of it in severity."* The builder (`533324072`) then explicitly recorded doing exactly that: *"Worked this ahead of continuing the `24RETR-P21` Phase-2 kick-off per `r232`'s own instruction... and the ADDENDUM §4 severity rule."* **The pin's own text carries no severity carve-out.** It reads "ahead of ALL other open findings," full stop, and the one place the ADDENDUM's own prose ties resumption of other priorities to a *state* rather than a *comparison* is the adjacent sentence about the suspended shell pin: *"Only when P21 is at its own idle point does the shell pin resume."* Every other instance of non-P21 work landing in this window (`REVIEW-r228`, `REVIEW-r229`, the ledger-lag sweeps) is justified the same way — *"No unblocked `24RETR-P21` reviewer step this round"* — i.e. P21 was **idle**, not merely **lower-severity**. `533324072` is the first commit in this window (and, so far as this audit traced, the first since the pin was set 2026-09-22) where pinned, available, unblocked P21 work existed and something else was chosen instead on a severity comparison rather than an idle-state finding. Searched `ops/conductor/DECISIONS-LOG.md` for any prior ruling establishing that a fresh conductor-rails HIGH may preempt the pin (queried `conductor-rails`, `G-RAIL`, `preempt`, `override the pin`, `pin does not`, `pin admits`, `exception to the pin`) — none exists; `D-18` (the one place a ruling explicitly weighs "the operator explicitly pinned ahead of all other work this cycle") is about *which instrument* satisfies a P21 criterion, not about whether other work may jump the pin. **Not the same shape as `24CONF-P21`** (a builder impersonating an adjudicator, writing directly into `DECISIONS-LOG.md`, unrouted for a full round): here the reasoning is disclosed in two ordinary, correctly-labelled reports, cites its own logic openly, and a fresh context (this audit) could trace and challenge it in minutes — the failure is *who* decided, not *concealment* of the deciding. It is nonetheless the identical structural gap `docs/00` §6 names as the reason the adjudicator lane exists at all: *"proposer never equals decider... a lane that hits an operator-class question files a D-item and continues."* Whether "worked FIRST... ahead of ALL other open findings" tolerates a one-round detour for a freshly-discovered pipeline-integrity HIGH is exactly the kind of interpretive question about an operator's own word that this project's method reserves for a separate ruling, not for the lane that wants to act. **Substance, weighed separately from process:** the choice itself is plausibly correct — deferring a live rail bypass (a forbidden file can currently land unblocked via `git -C`/`cd`-relocated commits) by one round to fix it is a defensible trade, and the pin's own preamble was set *because* the operator hit a live grounding flap, the same "use reveals the gap" logic that would favor fixing a live security gap fast. This finding is about the missing D-item, not about the fix being wrong. | OPEN — filed by the sixteenth conformance pass. Routes to the adjudicator lane: rule once, retroactively, whether the pin admits a standing exception for freshly-discovered HIGH pipeline-integrity/rail findings (and if so, on what trigger — severity alone, or severity AND a live-mechanism-bypass shape specifically), so the next occurrence has a ruled answer instead of a reviewer's own reading. Not urgent to reverse — the fix already landed and is good; the debt is a rule, not a rollback. |

## Standing checks, independently re-run at HEAD (not taken from any report)

```
CGO_ENABLED=1 go build ./...                                       -> clean
sh scripts/citations.sh --check                                    -> violations=0 (cited=382 resolving=377)
sh scripts/lineage.sh --check                                      -> violations=0 (files=393)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/  -> ok
sh scripts/mutants.sh --exam-residue                                -> exit 0 (24CONF-P25 closure holds)
sh scripts/git-hooks/pre-commit                                     -> exit 0
```

## Not filed as findings, named for the record

- `wc -l OPEN-FINDINGS.md` moved 374→375 across the window, exactly one row (`24CONF-P26`) appended, no
  reflow — checked because this is the family (`24CONF-P12/13/15/16/18/20`) the auditor has caught before.
  Clean this window.
- `REVIEW-r229`'s own report names roughly a dozen more OPEN HIGH rows it did *not* independently verify
  (`24RETR-P1/P2/P3`, `24REC-P10..16`, `24INGEST-P2/P3/P4`, `24BUNDLE-P1`, `24D0-P1`, `24SCAN-P1`,
  `24LEDGER-P3/P4`) and says so plainly rather than implying the sweep was exhaustive — this is the honest
  disclosure the checklist wants, not a finding.
- Two untracked files sit in the working tree at HEAD (`ops/conductor/DIGEST-20260924.md`,
  `ops/24RETR-P21-evidence/wrongvalue-control-clean-pair-run1.txt`) — both disclosed in-band as hazards by
  `REVIEW-r231` (the evidence file is blocked from commit by the read-only `ops/*-evidence/` rail applying
  to every lane, not just builder/prover, discovered live this round) and correctly handed to builder lane
  next round. Not a laundering shape — the rail did its job; the file is exposed to loss, not hidden.

## Next

One finding this pass, `24CONF-P27`, MED, routed to the adjudicator lane. Everything else checked —
invariant drift, `D-25`'s grounds, label honesty, gate laundering on the fresh `G-RAIL-g` cycle, and the
mechanism-integrity re-verification of last pass's own `24CONF-P25` closure — is clean this window.
