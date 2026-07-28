# REPORT — A04 fake-control regression cleared; builder frontier DRY

**HEAD at start:** `a5f9893` (Q1/L0.5 slot-swap ACCEPTED, 6/6 mutants RED, Q1 converged).
**HEAD after:** `a324a30`.
**Pass type:** frontier-DRY re-verify post-Q1-acceptance → surfaced and cleared one hard stop.

## What I found and fixed

Frontier-DRY execution (the stop-checks: scoped gate sweep, tripwire, A03 count, clean tree) surfaced a
**red gate that had been hiding**: `gates/antipattern` `TestA04_NoFakeControls` was RED on
`scripts/run.sh:71` — `resident="$(ollama ls 2>/dev/null || true)"` contains `|| true`, which the standing
discipline (`docs/03`, PROMPT-BUILD §6: *"No fake controls, no `|| true`"*) bans outright.

**Why it was invisible.** The `antipattern` PACKAGE is permanently RED from the A03
governance-precedes-consumer ledger (dead-wired seals/plugin/Unspotlight seams, RED by design). A04/A05 run
in the same package, so A04's failure was masked behind the expected A03 red — nobody runs the whole
`antipattern` gate and expects green. The DRY invariant is explicit: *"only A03 RED."* A04 red violated it.

**Confirmed a regression, not an accepted state.** `REVIEW-frontier-dry-executed.md` recorded **A04 PASS**.
The `|| true` was introduced by `867a6ea` (run.sh one-command launch) and has been quietly red since.

**The fix is a byte-identical no-op behaviourally.** `run.sh` runs `set -uo pipefail` — **no `set -e`**. An
assignment never aborts on the RHS command's exit status without `set -e`, so the `|| true` did nothing: on
an `ollama ls` failure `resident` is empty either way, and the following `grep -q "^${model}" || die` fires
with a legible reason. Removed ` || true`; the real control is untouched, fail-closed-loud preserved.

## Commands run (verbatim intent)

```
go test -tags gate -count=1 ./gates/superd-deploy/        # Q1 (newest) → ok  5.6s
just tripwire                                             # deterministic subset GREEN
go test -tags gate -count=1 -run 'TestA04|TestA05' ./gates/antipattern/   # after fix → ok
# teeth: reintroduce `|| true` → TestA04 FAIL; restore → TestA04 ok   (gate bites)
grep -rn '|| true|| exit 0' scripts/ justfile .pre-commit-config.yaml   # NONE
git status --short                                        # clean (only the untracked drive log)
```

## Gate state

- `gates/superd-deploy` (Q1): 5/5 GREEN, 6/6 mutants RED — DONE/converged (unchanged this pass).
- `gates/antipattern`: **A04 PASS, A05 PASS** (restored); **A03 RED = the intended ledger** (SlotManager
  discharged by Q1; residual seams are seal/plugin/Unspotlight — each a named governance-precedes-consumer
  row or a blocked OPEN finding).
- Tripwire deterministic subset: GREEN. LIVE tripwires (op-access engage/cross-gate) remain box-only per 24TRIP-P1.

## Frontier status: DRY for the builder

The two remaining QUEUED/frontier items are **reviewer-first**, no builder lane:

- **Q2** (online store/loadout reopen) — has **no `gates/` directory yet**; gate-first work the reviewer
  authors before I can build to it. Not started (correct: no gated unit).
- **24REDACT-P2** (content-block token-leak via provisional `token` SSE pre-stream) — `OPEN · REVIEWER lane`.

Every other OPEN finding is BLOCKED or non-builder lane: 24WIRE-P1 (BUILDER+OPERATOR, *deliberately not landed
overnight* — boot/provision-path seal surgery), 24OPACC-P1 (reviewer-gated substance + toggle), 24PLUG-P1
(no domain pack exists), 24REDACT-P1 (docs decision — now ratified d29016b but Status is Dave's), 24DONE-P1
(OPERATOR-lane completion report). NOT-QUEUED units (L2.5, L5, asr, OCR/Whisper, L4) are operator-deferred.

## HOLES (highest-value signal — reviewer)

1. **A04/A05 are structurally invisible.** Because the `antipattern` package is permanently RED from the A03
   ledger, a `|| true` / `|| exit 0` regression (A04) or a Python-zoning violation (A05) reds only *inside*
   an already-red package and goes unnoticed — this one sat red across multiple DRY/prover passes. The
   `just tripwire` subset runs A04/A05 via no isolated `-run` subtest. **Suggested (reviewer's call, not my
   gate to edit):** add `TestA04`/`TestA05` as isolated `-run` entries to the tripwire standing subset, so a
   fake-control or Python-in-core regression reds a GREEN-expecting target instead of hiding behind A03.
2. No product-code behaviour changed; `run.sh` is a LIVE dev-launch script (needs Ollama + M5 box), so I did
   not execute it end-to-end. The change is a static-scan fix with no `set -e` interaction — reasoned above,
   not run. If a hardware-day pass runs `run.sh`, confirm the preflight `die` on a missing model still fires
   (it must — the control was never the `|| true`).

## Nothing else built

This pass touched only `scripts/run.sh` (one token removed), `TODO-A04-runsh.md`, and this report. No gate,
no other product code. The reviewer's mutant pass is what makes green sufficient — but A04 already carries a
recorded teeth-check (reds on `|| true`, greens without), verified this pass.
