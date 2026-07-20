# REVIEW-L2.6-accept — the mutant pass

*Phase A (ACCEPTANCE). `gates/L2.6` was frozen and green; `gates/L2.6/mutants/` was empty. This is the
mechanical pass that makes L2.6-det **done**. The implementation was read only now — the gates were already
frozen, so they could not learn its shape.*

## What I did

Wrote four mutants into `gates/L2.6/mutants/`, one per gate, each a real shippable defect reproducing a
docs/04 antipattern (not theatre — every one is "a bug someone could ship"):

| mutant | mutation (against CODE, not comment) | docs/04 shape | gate that must go RED |
|---|---|---|---|
| `g26a-boundary-off-by-one` | `charge > ceiling` → `charge >= ceiling` | off-by-one; a loadout at exactly the ceiling is wrongly refused | `TestG26a_RefusesAboveCeilingPassesWithin` |
| `g26b-max-not-sum` | `charge += e.ResidentBytes` → running max | #6 refuse-not-discover: many-under-one aggregate overflow admitted; CONTRACT "budget is the SUM, not the max" | `TestG26b_ChargeIsTheSumNotTheMax` |
| `g26c-charge-on-demand` | delete `if !e.Resident { continue }` | "sum everything": on-demand reasoning/specialist charged against the always-resident ceiling | `TestG26c_OnDemandModelsNotCharged` |
| `g26d-zero-footprint-charged-as-zero` | `e.ResidentBytes <= 0` → `< 0` | #1/#11 accretion hole: an unattested resident model slips through, charged as zero | `TestG26d_ResidentEntryMustAttestFootprint` |

**The `--apply-all` result, verbatim:**

```
  g26a-boundary-off-by-one.sh: RED  (gate TestG26a_RefusesAboveCeilingPassesWithin caught it)
  g26b-max-not-sum.sh: RED  (gate TestG26b_ChargeIsTheSumNotTheMax caught it)
  g26c-charge-on-demand.sh: RED  (gate TestG26c_OnDemandModelsNotCharged caught it)
  g26d-zero-footprint-charged-as-zero.sh: RED  (gate TestG26d_ResidentEntryMustAttestFootprint caught it)
MUTANT PASS: every recorded mutant made its gate RED.
```

`--verify-coverage gates/L2.6` → all four gates have a recorded mutant. Source restored clean after the run
(`git diff services/router/router.go` empty). `gates/L2.6` and `gates/L1.1` both still green post-restore
(L1.1 confirms L2.6's two new zero-valued `Entry` fields did not disturb L1.1's keyed-literal constructions —
the additive claim in CONTRACT holds).

**Non-redundancy (partial, reported honestly).** Each mutant makes *its* gate red; the protocol requires no
more. Observed cross-bites, because the four gates share one summation spine:

- **g26a is unique to G26a** — only G26a asserts the exact-boundary (equal-fits) case; g26b/c/d have no
  charge-==-ceiling manifest, so the `>=` flip is invisible to them. This proves G26a's strict boundary is
  load-bearing and not covered by the other three.
- **g26d is unique to G26d** — only G26d exercises a zero-footprint *resident* entry; the `< 0` narrowing is
  invisible elsewhere. This proves the footprint-attestation rule is a distinct property, not a corollary of
  the sum.
- **g26b also trips G26a** and **g26c also trips G26d** — expected. a/b both assert "refuse when
  charge > ceiling" over different manifests, and c/d both turn on the `Resident` flag's semantics
  (c gates the *charge*, d gates the *footprint rule's scope*). The shared spine is real; the two unique
  mutants above are what establish that no gate is redundant with the others.

## The builder's HOLES — each resolved or deferred

1. **A03 cannot see `CheckResidentBudget` because it is a METHOD — my own prediction was wrong. RESOLVED,
   and the builder was right.** `REVIEW-L2.6.md` predicted `CheckResidentBudget` would join A03's dead-export
   ledger "exactly as `FuseRRF`/`Trim` did at L2.5." That is false, and the builder caught it. I verified
   against code, not report: `gates/antipattern/antipattern_test.go:99` records a symbol only when
   `fn.Recv == nil`, so every method is skipped; A03's ledger stayed at 25 and contains neither
   `CheckResidentBudget` nor `Manifest.Verify`. **The reviewer's prediction is retracted.** This is a real
   blind spot in A03 — the "wire it or delete it" ledger structurally exempts an entire shape (exported
   methods with no production caller) — but per §6 I did **not** touch A03: it is under `gates/`, it was the
   reviewer's own instrument, and fixing it here would be exactly the disease this protocol exists to prevent.
   Diagnosed and handed back. If method-shaped dead governance is meant to be tracked, A03's `fn.Recv == nil`
   must admit exported methods keyed by receiver type + method name; if methods are deliberately out of scope,
   that decision should be recorded so L2.6's dead governance symbol does not hide. The builder's `## HOLES`
   representation of `CheckResidentBudget` as "no caller until the assembler consumes it" is the honest state,
   not a defect. **This is the seventh-plus time the builder has been right about a reviewer artefact; the
   channel is honoured.**

2. **`docs/05 §2` names no `loadout`/`governor` package. DEFERRED (docs hole, unchanged).** The budget lives
   on `Manifest` in `package router` — the most defensible reading, where the signed loadout already sits
   (`router.go:75`). Same class as the L0.2/L0.4/L0.5 home holes. Recorded in `CONTRACT.md` Holes at gating;
   the build did not change it. `docs/05 §2` should name the home or confirm it.

3. **`>` vs `>=` boundary is the reviewer's reading, not docs-frozen. DEFERRED (reviewer-owned reading).**
   `docs/01 §1` freezes "overflow"/"exceeds," not whether a set *equal to* the ceiling fits. Frozen here as
   equal-fits (strict `>`), and `g26a` pins exactly that. If Dave intends equal-to-ceiling to refuse,
   `docs/01 §1` should say so and G26a's boundary flips — the gate is the place that change would surface.

4. **The disk governor (LIVE half of L2.6) remains deferred. DEFERRED as designed, with a named revival
   condition.** It needs real disk pressure on a real volume (`docs/03 §4` `//go:build livegate`) and the
   blob-provisioning path (pull/stage of model weights) that does not exist yet. Revival condition is in
   `CONTRACT.md` "The LIVE half." Freezing it now would mean inventing the pull/stage surface — the forbidden
   invention. L2.6-det advances the critical path halfway; the LIVE half is owed, not lost. It is also the
   `DiskGovernor` named in docs/04 #11, so its future LIVE gate must observe *enforcement* (a real pull
   refused under real pressure), not the symbol's existence.

5. **No caller ⇒ no field-real exercise. DEFERRED, not fixable now.** The gates prove the arithmetic on a
   hand-fed `Manifest`; only the provisioning path will prove the *real* loadout's resident footprints are the
   ones charged. Freezing the assembler surface now is the forbidden invention. This is the same
   governance-precedes-consumer posture as the 25-symbol A03 ledger.

## Anything the builder was right about

- **The A03 method blind spot (HOLE 1) — the builder corrected the reviewer, verified against code, and
  refused to fix the reviewer's instrument itself.** Textbook §6. Named plainly above.
- **The additive-`Entry` reasoning held** — L1.1 stayed green, exactly as the build predicted.
- **The builder's own bite table** (drop `charge > ceiling` ⇒ G26a/b/c fail) matched what I found
  independently: enforcement mutations cross a↔b, which is why g26a/g26d are the two that carry the
  non-redundancy argument.

## My own errors, named

- **The `REVIEW-L2.6.md` A03-ledger prediction was wrong** — I asserted `CheckResidentBudget` would join the
  dead-export ledger like `FuseRRF`/`Trim`, forgetting A03 skips methods (`fn.Recv == nil`). The builder
  caught it. Retracted here. The record is worth more than the dignity.

## Verdict

**L2.6-det (the loadout resident-set memory budget) is DONE** — four gates, four recorded mutants, every one
mechanically proven RED under `--apply-all`. Green was necessary; the mutant pass is what makes it sufficient.
The disk-governor LIVE half remains deferred with its revival condition. Frontier is **not** dry: the next
docs-frozen gateable unit follows the `docs/02` order (SPINE done; L3/L0/L5/L4 largely gated — see the
existing REVIEW-*-accept ledger; remaining un-gated work is LIVE-blocked or docs-hole-blocked, per the
frontier reports).

## Change log

| Date | Change | Reason |
|---|---|---|
| 2026-07-20 | Acceptance: 4 mutants written for gates/L2.6, `--apply-all` GREEN (all RED). Builder's A03-method-blindspot HOLE resolved as a confirmed reviewer error; reviewer's L2.6 A03 prediction retracted. | Make L2.6-det done via the mechanical mutant pass (docs/03 §3). |
