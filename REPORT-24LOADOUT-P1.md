# REPORT-24LOADOUT-P1 — builder half (fix a): run.sh honours the caller's SC_LOADOUT

*Builder pass. HEAD after fix `57792e3` (from `1ec0bba`). Executed on box: Ollama up, olmo3-instruct:7b +
llama-guard3:1b + nomic-embed-text resident, Go 1.26.4.*

## The task

Fix (a) of 24LOADOUT-P1, handed off by REVIEW-24LOADOUT-P1 (§Handoff) and named as the BUILDER DEPENDENCY in
`gates/L1.3/g13j_boot_seam_loadout_test.go:29-31`: **`scripts/run.sh` must self-provision the loadout ONLY
when `SC_LOADOUT` is unset**, honouring a caller/operator-supplied loadout otherwise (the pre-`867a6ea`
pass-through). The reviewer's half (fix b) — the standing observer G1.3j — was already built and RED; my fix
is the code that drives it GREEN.

## What I built

`scripts/run.sh` only — one product/boot-script change, no `*.go`, no gate file touched.

1. **Step 3 (loadout).** Was: unconditionally provision `${root}/.run/loadout.json` from `model=
   "olmo3-instruct:7b"` and (step 5) launch scd with `SC_LOADOUT` set to THAT — discarding any caller
   `SC_LOADOUT`. Now: if `SC_LOADOUT` is set and non-empty, `loadout="${SC_LOADOUT}"` (validated `-s`,
   self-provision skipped); else self-provision exactly as before. Step 5's launch line already reads
   `SC_LOADOUT="${loadout}"`, so the caller's path now flows through verbatim.
2. **Step 1 (preflight).** The reason-model residency check (`ollama ls | grep olmo3-instruct:7b`) is a
   corollary of self-provisioning *from* `${model}`. When a caller loadout is supplied, run.sh no longer
   provisions from `${model}`, so I gated that one check on `SC_LOADOUT` unset — otherwise run.sh would
   wrongly block a legitimate operator loadout that attests other weights. scd still fails **closed** at boot
   on a §2.3 digest mismatch if the served tag can't serve, so the safety is not lost, only moved to where the
   served tag is actually known. The Ollama-reachable and guard-model checks stay **unconditional**.

The shipping default (`just run`, no `SC_LOADOUT`) is byte-for-byte unchanged in behaviour: it self-provisions
olmo3 and boots.

## Gates' state

`gates/L1.3` livegate suite, `go test -tags 'gate livegate' -count=1 -p 1 -timeout 900s ./gates/L1.3/`:

| gate | before fix (finding/prover) | after fix (measured) |
|---|---|---|
| **G1.3j observer** `TestG13j_JustRunHonorsCallerLoadout` | RED (right reason: served default, not sentinel) | **PASS** |
| **G1.3j control** `TestG13j_control_DirectBootServesSentinel` | GREEN | **PASS** |
| G1.3b swap→503 | (served default olmo3, not the swap) | **PASS** |
| G1.3e mlx-labelled swap→503 | RED-for-wrong-reason (200 not 503) | **PASS** |
| G1.3f mlx-labelled genuine serves | GREEN-vacuously | **PASS** |
| G1.3c/d/g/h/i | GREEN | **PASS** (not regressed) |
| G1.3a live grounded answer | GREEN | **FLAKY** — see HOLES |

The reviewer's prediction is confirmed by execution: "when run.sh honours the caller loadout, G1.3j greens
**and G1.3e/f return to genuinely testing the swap**." They do — G1.3e now reds only on a real §2.3 mismatch,
G1.3f now serves its own mlx-labelled loadout rather than the default.

## Exact commands run

```
# fix verified in isolation:
go test -tags 'gate livegate' -run 'TestG13j_control_DirectBootServesSentinel' -count=1 ./gates/L1.3/   # PASS 6.38s
go test -tags 'gate livegate' -run 'TestG13j_JustRunHonorsCallerLoadout'       -count=1 ./gates/L1.3/   # PASS 6.05s

# shipping path (no SC_LOADOUT) still self-provisions + boots:
env -u SC_LOADOUT bash scripts/run.sh    # "> Provisioning loadout from 'olmo3-instruct:7b'" ... "+ superConductor is up." ; .run/address written

# full L1.3 livegate suite:
go test -tags 'gate livegate' -count=1 -p 1 -timeout 900s ./gates/L1.3/    # all PASS except G1.3a (flaked, then PASS in isolation)
go test -tags 'gate livegate' -run 'TestG13a_LiveAskReturnsGroundedAnswer' -count=1 ./gates/L1.3/   # PASS 8.67s

bash -n scripts/run.sh                    # syntax OK
go vet -tags 'gate livegate' ./gates/L1.3/    # clean
```

Cleanup: `just run-stop` between runs; no `.run/` and no stray probe tags left (`sc-live-loadout:sentinel`
torn down by the gate's own cleanup). Tree clean apart from pre-existing untracked files (two
`drive-unmanned-*.log`, one untracked `memory/24rec-p3-*.md` — none mine, not committed).

## HOLES

- **G1.3a is a LIVE model-inference flake, not a regression.** In the full-suite run G1.3a failed once
  (real-model grounding returned a class outside `measured|inferred` for "What is the nominal pressure of the
  primary coolant loop?"); re-run in isolation it PASSED (8.67s). My fix cannot be the cause: G1.3a hands in
  the honest olmo3 loadout, and run.sh served olmo3 **both** before (self-provisioned) and after (honoured
  caller loadout) — identical served weights, identical genuine digest. Only the swap/label gates (G1.3b/e/f)
  exercise a *different* served identity through my change, and all three pass. G1.3a's nondeterminism is the
  real-model grounding classifier, an inherent LIVE-lane property (docs/00 §UAT edge, REPORT-COMPLETION
  seal/live caveats) — it is not something fix (a) can or should stabilise. Recorded, not routed.
- **No preflight parse of the caller loadout's served tag.** When `SC_LOADOUT` is honoured, run.sh does not
  itself check the loadout's reason tag is resident (it would have to parse the JSON). I judged this the honest
  boundary: scd fails closed at boot on a §2.3 digest/serve mismatch, which is the one place the served tag is
  authoritatively known, and is exactly the fail-closed the L1.3 swap gates assert. Adding a JSON-parsing
  preflight to a bash boot script would duplicate scd's §2.3 check in a weaker place. Parked as an
  observation, not a defect.

## For the reviewer

- **Fix (a) is landed and drives G1.3j GREEN; the mutant is yours.** Per REVIEW-24LOADOUT-P1 §"My own errors
  / limits" the G1.3j acceptance mutant (re-drop the `SC_LOADOUT` pass-through in run.sh → G1.3j reds, control
  stays green) was deferred until this code existed. It exists now (`scripts/run.sh` step 3 + the step-1
  preflight gate). A faithful mutant reverts the step-3 `if [ -n "${SC_LOADOUT:-}" ]` branch back to the
  unconditional self-provision — that alone should red G1.3j and G1.3e while leaving the control green.
- **Residual hole is still open and is yours, not mine.** The reviewer noted G1.3j is a livegate the per-round
  `just tripwire` skips (no box-free per-round observer of the boot-seam effect). My fix does not change that;
  it is a genuine reachability limit of the seam (run.sh needs live Ollama + a real provision before the
  launch line), recorded in REVIEW-24LOADOUT-P1.
- Nothing in `GATES.md`/`CONTRACT.md` looks wrong to me; I implemented to the handoff spec verbatim and it
  reproduced GREEN on the first run.

## Not done by me (by design)

I cannot declare this unit done: done = gate green **+** a recorded RED mutant **+** `/v1/status` exercised
**+** the reviewer's mutant pass. G1.3j is green and its dependency is satisfied, but the mutant is the
reviewer's to author at acceptance. `Status` remains Dave's.
