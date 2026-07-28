# PROVER — 24LOADOUT-P3 remediation VERIFIED SOUND by execution

- **Date:** 2026-07-28
- **HEAD audited:** `e344b5d` (delta since last prover row `bd2acdc` = 3 commits: `f01c50a` reviewer gate migration + G1.3k, `c950bad` reviewer REVIEW doc, `e344b5d` builder REPORT-COMPLETION update)
- **Toolchain:** Go 1.26.4, `just` 1.55.1, Ollama UP (olmo3-instruct:7b, llama-guard3:1b, nomic-embed-text resident), macOS M5. **Verdicts RUN** in `/tmp/prover-loadout-p3` (a `git clone` of the live repo, so `mutants.sh` temp-commit/restore works); probes torn down (probe ollama tags removed, clone deleted). Live tree carries only this file + the AUDIT-LOG row + the OPEN-FINDINGS 24LOADOUT-P3 PROVER-VERIFIED annotation.

## What was verified

The delta since `bd2acdc` touches **no product `*.go`** (`git diff --stat bd2acdc..HEAD -- 'services/**/*.go' 'cmd/**/*.go' 'internal/**/*.go'` → empty). It is a **gate-only** remediation of my own 24LOADOUT-P3 finding — exactly the shape the finding asked for. The P3 row named three fix properties (REVIEWER lane). All three are discharged and **verified by execution**.

### Fix (1) — migrate G1.3e + G1.3b off `bootRealStack` → `bootDirect`

`gates/L1.3/g13e_engine_effect_test.go:59` and `gates/L1.3/g13_live_serving_test.go:123` now call `bootDirect(t, root, swap)` (builds `./cmd/scd`, launches it directly with `SC_LOADOUT` in env, waits for `.run/address`) instead of `bootRealStack` (which shells `just run`). `router.Serve` is unchanged, so each gate's `assertDigestRefusal` §2.3 oracle is unchanged — only the boot path moved. The CONTRACT change log records it.

- **Clean product (RUN):** `SC_LIVE=1 go test -tags 'gate livegate' -run 'TestG13e_MlxLabelledSwapStillRefused|TestG13b_SwapOnRealModelRefused|TestG13k_NonServeableLoadoutFailsClosed|TestG13k_control_ServeableLoadoutReportsUp' ./gates/L1.3/` → **`ok … 13.336s`** (4/4 GREEN). Under `bootDirect` the swap boots, 503s at Serve, and the gate **reaches its oracle** — where before (`bootRealStack`) it died at the non-zero `just run` (fix-b step-7b kill+rm+die) before ever calling `postAskRaw`. The dead observer is alive.
- **Tier-launder mutant (RUN):** `SC_LIVE=1 ./scripts/mutants.sh --apply gates/L1.3/mutants/g13e-engine-keys-verify.sh` → **`RED (gate TestG13e_MlxLabelledSwapStillRefused caught it, -tags 'gate livegate')`**, tree restored clean. So the migrated observer GREENs on sound product and REDs when tier-launder is re-introduced — a genuine live effect-observer, not the P3 dead one (which was RED in both states).
- **G1.3b:** GREEN clean under `bootDirect` (reaches + passes its §2.3 oracle in the 4-gate run above). It shares the identical `assertDigestRefusal` oracle with G1.3e (whose teeth I executed RED); the migration is boot-path-only, so G1.3b's revival is established by the same executed proof. No dedicated G1.3b mutant exists — noted, not a gap (the oracle is the shared, mutant-certified one).

### Fix (2) — companion standing observer G1.3k (run.sh serve-probe fails closed)

`gates/L1.3/g13k_serve_probe_failclosed_test.go` (livegate). `TestG13k_NonServeableLoadoutFailsClosed` boots `just run` RAW (via `runJustRun`, which does **not** `t.Fatalf` on a non-zero exit — the non-zero exit is this gate's PASS) with a non-serveable swap and reds if the launcher reports up (exit 0 / `superConductor is up` banner / surviving `.run/address`). `TestG13k_control_ServeableLoadoutReportsUp` boots a genuine loadout and asserts it DOES report up.

- **Mutant (RUN):** `SC_LIVE=1 ./scripts/mutants.sh --apply gates/L1.3/mutants/g13k-drop-serve-probe.sh` → **`RED (gate TestG13k_NonServeableLoadoutFailsClosed caught it)`**, tree restored clean.
- **Effect-RED, not proxy-RED (RUN):** I applied the mutant by hand (it defangs step-7b's 503 kill+rm+die → benign `say`) and ran the main observer `-v`. It reds with the **exact 24LOADOUT-P2 lie**, quoting the product's own output:
  ```
  g13k_serve_probe_failclosed_test.go:95: G1.3k FAILED (24LOADOUT-P2/P3): `just run` EXITED 0
    for a non-serveable caller loadout — the box 503s every /v1/ask …
    Output:
    + superConductor is up.
  ```
  The captured `+ superConductor is up.` banner over a 503-box is the precise defect the finding described — this is an EFFECT-RED reproducing the shippable lie, the strongest non-vacuity signal.
- **PASS localization (reasoned from the mutant):** the mutant RED (defang step-7b → banner appears) proves the swap box **boots fine and reaches step-7b** — so G1.3k's clean PASS localizes to step-7b catching the 503, not to scd failing at boot. The control (serveable → reports up) closes the other side: the two together bracket step-7b's correct behavior (remove it → main reds; make it always-die → control reds).

### Fix (3) — pin the 503-coupling as an EFFECT (builder HOLE 4), no source-text regex

`run.sh:194-204` step-7b: `case "${ask_code}" in 200) proceed ;; 503) kill+rm+die ;; *) say-note-and-proceed ;; esac`. I probed the `*)` fallthrough (any non-200/non-503 → proceeds to banner) as a candidate unobserved fail-open. **It is not a hole:** G1.3k's main observer drives the *real product* swap, not a fixed status code. Today's §2.3 refusal coupling is **measured HTTP 503** (the clean G1.3k GREEN, and the mutant's captured product output, both confirm the real swap → 503 → step-7b path). If a future product change made a §2.3 refusal surface as a non-503 code (500, or 200-then-SSE-error), step-7b's `200`/`*)` branch would proceed to the banner and G1.3k's main observer would **red** (real swap → exit 0 + banner). So the reviewer's decision to observe "a §2.3-refusing Ask returns 503" as an effect (rather than a `docs/04`-antipattern regex over run.sh source) covers the `*)` fallthrough by construction. **CLEARED (C5).**

## Residual from the P3 row — resolved, not a gap

The P3 row noted step-7b "has no coverage of the self-provision default path." That path (SC_LOADOUT unset) provisions from a checked-resident model with a freshly-computed digest → Serve always matches → it **structurally cannot reach the non-serveable state** (as 24LOADOUT-P2 itself established), and step-7b's serve probe is honour-branch-only (skipped on self-provision). Nothing to observe there; not a gap. Reasoned-cleared (C-selfprov).

## Verdict

**24LOADOUT-P3 REMEDIATED-BY-EXECUTION → VERIFIED SOUND.** All three fix properties discharged. The §3 tier-launder tripwire, which the P3 finding showed had NO functioning automated LIVE effect-observer (G1.3e/G1.3b dead), now has: G1.3e + G1.3b live (bootDirect, teeth via g13e mutant), G1.3k standing witness for run.sh's fail-closed step-7b (teeth via g13k mutant, effect-RED reproducing the P2 banner-lie), and G1.3j (from P1) for loadout delivery. Product HOLDS. No green-lie. **No new OPEN finding this pass.**

## §3 tripwires

- **PROVENANCE-NEVER-LAUNDERS / TIER-BOUND-TO-WEIGHTS:** RE-PROVEN LIVE by execution — G1.3e clean-GREEN + mutant-RED, G1.3b clean-GREEN (direct-boot swap → 503 §2.3 refusal at Serve). Its LIVE effect-observers are **revived** (the whole point of P3). GREEN.
- **RECORD APPEND-ONLY:** GREEN by execution (`just tripwire` deterministic subset — g22a/g22g/g-l22h).
- **NO-UNAUTH-READ (loopback traversal):** GREEN by execution (gstorei, deterministic subset).
- **NO-FAKE-CONTROLS (A01/A02/A04/A05):** GREEN by execution (deterministic subset).
- **SEAL-FAILS-CLOSED:** unreachable-by-prover (no `SC_SIGN_IDENTITY`); seal src byte-identical since `191377d`, last SE-proven M5 2026-07-26 (not stale).
- **SANDBOX-DENIES-NETWORK:** not re-executed this pass (focus was the P3 gate seam); L1.2 product byte-identical since `bd2acdc`, last LIVE-proven pass 14 (`0b31ce6`) / re-proven LIVE at prover round-5 `f86de7b`. Carried.

## §4b intent

Not a full intent pass (gate-only remediation of my own P1→P2→P3 finding chain, not a tier landing). Quick self-check: the migration is intent-**convergent** — it restores functioning LIVE observers for `docs/00` §3 ("the tier is bound to the weights, not the name; fail-closed on mismatch") and adds a launcher fail-closed witness (`docs/04` timestamp-lie). No capability accreted; no drift candidate. Re-read the P3 finding from OPEN-FINDINGS.md; my compressed understanding matched the file — no prover self-drift.

## Probe classes run this pass

observer-revival-by-execution (migrated gate clean-GREEN + tier-launder-mutant-RED), mutant-integrity (structural + effect-RED reproducing the exact P2 banner-lie), seam probe (run.sh step-7b ↔ livegate boot helper — the join P3 named), fallthrough/boundary probe (`*)` non-503 case reachability vs G1.3k's real-product coverage), non-vacuity localization (control + mutant bracketing step-7b), tripwire re-exec (tier-launder LIVE, deterministic subset), §4b self-drift.

## Cleared

- **C1** — G1.3e migrated observer revived: GREEN clean, RED under `g13e-engine-keys-verify` (live, not the P3 dead-both-states).
- **C2** — G1.3k witness has teeth: `g13k-drop-serve-probe` reds the main observer with the exact P2 lie (`+ superConductor is up.` over a 503-box, exit 0).
- **C3** — G1.3k control non-vacuous; mutant proves the swap box boots so the main observer's PASS localizes to step-7b, not boot-failure.
- **C4** — G1.3b revived (GREEN clean under bootDirect reaches its oracle; shares the mutant-certified §2.3 oracle with G1.3e; boot-path-only migration).
- **C5** — step-7b `*)` non-503 fallthrough is NOT an unobserved fail-open: G1.3k drives the real product, today's coupling is measured-503, any drift reds the main observer.
- **C-selfprov** — self-provision default path structurally cannot reach the non-serveable state; not a coverage gap.
- **C6** — no product `*.go` changed since `bd2acdc`; seal/sandbox/record/loopback byte-identical.
