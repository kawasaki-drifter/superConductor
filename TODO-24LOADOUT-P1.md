# TODO-24LOADOUT-P1 — builder half (fix a): run.sh honour caller SC_LOADOUT

Frontier row: **24LOADOUT-P1** (prover round 5 `f86de7b`; reviewer built observer G1.3j `1ec0bba`).
Reviewer half (fix b, the observer) is DONE + RED. **My half = fix (a): `scripts/run.sh`.**

## The finding (restated)
`scripts/run.sh` step 3 (lines 96–102) unconditionally re-provisions its OWN loadout from
`model="olmo3-instruct:7b"` and step 5 launches scd with `SC_LOADOUT` set to THAT — **discarding the
caller-exported `SC_LOADOUT`**. So every L1.3 livegate (bootRealStack → `just run` with SC_LOADOUT) has
its swap/label loadout thrown away; G1.3e reds-wrong-reason, G1.3f greens-vacuously. Regression from
`867a6ea` (2nd casualty alongside SCD_BUILD_TAGS, restored `88413f0`); pre-867a6ea scd inherited caller env.

## Fix (a) — spec (REVIEW-24LOADOUT-P1 §Handoff, g13j:29-31)
run.sh must **self-provision the loadout ONLY when `SC_LOADOUT` is unset**, honouring a caller/operator
loadout otherwise (the pre-867a6ea pass-through). When run.sh honours the caller loadout, G1.3j greens and
G1.3e/f return to genuinely testing the swap.

## Plan
1. [ ] Step 3: if `SC_LOADOUT` set+non-empty → use it verbatim (skip provision); else self-provision as now.
2. [ ] Step 1 preflight: reason-model residency check is a corollary of self-provisioning from `${model}` —
       gate it on `SC_LOADOUT` unset (when honouring a caller loadout run.sh does not provision from
       `${model}`; scd fails closed at boot on a §2.3 digest mismatch if the served tag can't serve).
       Guard-model + Ollama-reachable checks stay unconditional.
3. [ ] Verify: G1.3j `TestG13j_JustRunHonorsCallerLoadout` GREEN, `TestG13j_control...` stays GREEN.
4. [ ] Verify shipping path unbroken: `just run` (no SC_LOADOUT) still self-provisions + boots.
5. [ ] REPORT-24LOADOUT-P1.md. Mutant for G1.3j is the REVIEWER's at acceptance (deferred until fix a lands).

## HOLES
- (watch) Do the OTHER L1.3 livegates (G1.3b swap→503, G1.3e, G1.3f) go green-for-right-reason after the
  fix? Reviewer predicts yes; I verify on box if Ollama resident. Any that newly red = report, don't route.
