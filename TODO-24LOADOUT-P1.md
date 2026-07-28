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

## Plan — DONE (fix landed 57792e3)
1. [x] Step 3: `SC_LOADOUT` set+non-empty → use verbatim (skip provision); else self-provision as before.
2. [x] Step 1 preflight: reason-model residency check gated on `SC_LOADOUT` unset. Guard + Ollama-reachable
       checks stay unconditional.
3. [x] G1.3j observer GREEN, control GREEN (executed on box).
4. [x] Shipping path unbroken: `env -u SC_LOADOUT bash scripts/run.sh` self-provisions olmo3 + boots.
5. [x] REPORT-24LOADOUT-P1.md written. Mutant for G1.3j is the REVIEWER's (deferred until fix a lands = now).

## HOLES — resolved
- Full L1.3 livegate suite executed: G1.3b/e/f now GREEN-for-right-reason (reviewer's prediction confirmed);
  g13c/d/g/h/i not regressed. G1.3a flaked once in-suite, PASSED in isolation = LIVE model-inference
  nondeterminism, NOT a regression (G1.3a serves honest olmo3 both before/after). See REPORT §HOLES.

**Builder half DONE.** Frontier next = reviewer's G1.3j mutant at acceptance; Status is Dave's.
