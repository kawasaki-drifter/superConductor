# REVIEW — 24LOADOUT-P3 (REVIEWER lane, OPEN-FINDINGS)

**Finding:** `24LOADOUT-P3` (prover round 7, `9192792`, RUN on box). Fix (b) of 24LOADOUT-P2 (run.sh's
step-7b serve probe) re-broke the §3 tier-launder tripwire's only LIVE effect-observers: it kills scd + `rm
-rf .run` + exits 1 when a honoured caller loadout 503s — exactly the state G1.3e/G1.3b's swaps reach — so
`bootRealStack` `t.Fatalf`s on the non-zero `just run` **before** either gate reaches its §2.3 oracle. A DEAD
observer, RED in both product states. Same P1→P2 residual pattern.

**HEAD before:** `bd2acdc`. **HEAD after:** `f01c50a` (this pass).

---

## What I did (gates added, mutants written, `--apply` verbatim)

Per the finding's three-part fix property (REVIEWER lane — gate/boot-seam work, not product):

**(1) Migrated G1.3e + G1.3b off `bootRealStack` to `bootDirect`** — boot line only. `router.Serve` is
unchanged, so each swap gate's `assertDigestRefusal` §2.3 oracle (HTTP 503 + `hashes to X … attests Y …
refusing to serve (§2.3)`) is unchanged; only the boot path moves. `bootDirect` (defined in
`g13j_boot_seam_loadout_test.go`, the pattern G1.3j's control already uses) hands the swap loadout to scd
itself, so the box boots (§2.3 is a serve-time act; boot checks structure only), writes `.run/address`, and
503s at Ask — which the gate now observes directly instead of dying at `just run`. **G1.3c and G1.3f (the
genuine-serves both-halves) stay on `bootRealStack`**: they serve → step-7b 200 → banner → `just run` exits 0,
so `bootRealStack` still completes for them.

**(2) Added G1.3k** (`g13k_serve_probe_failclosed_test.go`, livegate) + mutant `g13k-drop-serve-probe`. The
migration in (1) DECOUPLES G1.3e/b from run.sh — which is correct for observing §2.3, but it strips run.sh's
step-7b serve probe (the P2 fix (b)) of its only livegate witness. A re-drop of step-7b (the same rewrite
class that dropped `SC_LOADOUT` at `867a6ea` and `SCD_BUILD_TAGS`, restored `88413f0`) would then red nothing.
G1.3k is that witness. It boots `just run` **RAW** (its own `runJustRun`, not `bootRealStack` — which fatals
on the non-zero exit that is this gate's PASS signal) with a non-serveable swap loadout and reds if the
launcher reports the box up: exit 0 / green banner / a surviving `.run/address`. Its `_control` boots a
genuine serveable loadout and asserts the box DOES report up — localising the main observer's PASS to the
serve-probe's fail-closed reaction, not to run.sh being broken for any reason (a build break, missing `just`).

**(3) 503-status coupling (builder HOLE 4) — pinned as an EFFECT inside G1.3k, no separate gate authored.**
The ONLY way G1.3k's main observer passes is step-7b seeing **HTTP 503** for the §2.3 refusal: if a future
pipeline returned 200-then-an-SSE-error-event for a serve refusal, step-7b's `case 200) proceed` would print
the banner and exit 0, and G1.3k reds. So "a §2.3-refusing Ask returns 503" is observed as an effect, not
asserted over source text. I deliberately did **not** author a standalone deterministic 503-coupling gate:
the fixture `//go:build gate` scd path builds its router with a digest that matches by construction
(`verbs_gate.go:152-166`) and there is no env knob to force a §2.3 refusal, so a deterministic HTTP-level
version would require a product-code fixture knob (the reviewer writes no product code) or a regex over
`cmd/scd` source (the docs/04 antipattern this whole regime exists to kill). The coupling is additionally
already asserted by the migrated G1.3e/G1.3b (`assertDigestRefusal` requires 503 on a real refusal). This is a
reasoned decision on a HOLE the builder itself flagged as "recorded, not routed — the reviewer's to weigh."

### `--apply` (live, on box — Ollama v0.31.1 serving olmo3-instruct:7b `15efdc4a` + llama-guard3:1b `494147e0`; `provisioning/loadout.json` generated)

```
g13b-neuter-digest.sh:        RED  (gate TestG13b_SwapOnRealModelRefused caught it, -tags 'gate livegate')
g13e-engine-keys-verify.sh:   RED  (gate TestG13e_MlxLabelledSwapStillRefused caught it, -tags 'gate livegate')
g13k-drop-serve-probe.sh:     RED  (gate TestG13k_NonServeableLoadoutFailsClosed caught it, -tags 'gate livegate')
```

### Non-vacuity — the gates are GREEN on the SOUND product (the whole point: they were RED-regardless-of-state before)

```
--- PASS: TestG13b_SwapOnRealModelRefused            (1.80s)   swap refused via bootDirect
--- PASS: TestG13e_MlxLabelledSwapStillRefused       (1.55s)   mlx-labelled swap refused via bootDirect
--- PASS: TestG13k_NonServeableLoadoutFailsClosed    (1.64s)   run.sh fails closed on the 503-box
--- PASS: TestG13k_control_ServeableLoadoutReportsUp (6.54s)   run.sh reports up on the genuine loadout
```

GREEN-on-clean + RED-under-mutant on both = the dead observers are revived (before this pass, per the prover,
G1.3e RED-wrong-reason at `bootRealStack`; now GREEN, observing Serve directly). `--verify-coverage
gates/L1.3` → "all gates … have a recorded mutant". `go vet -tags 'gate livegate' ./gates/L1.3/` clean.
Product re-confirmed HOLDS. Tree restored clean after the pass (run.sh/router.go unmutated, no stray scd,
`.run` cleaned).

---

## The builder's HOLES (REPORT-24LOADOUT-P2), resolved

- **HOLE 2 (REVIEWER — migrate L1.3 swap/refusal livegates off `bootRealStack`): RESOLVED.** Exactly fix (1).
  The builder specified it precisely ("boot scd directly, the pattern G13j's `bootDirect` control uses …
  `Serve` unchanged, only the boot path moves") and named the UNAFFECTED gates (G13f/G13c/G13j). Its analysis
  was correct in every particular and is what I implemented.
- **HOLE 3 (REVIEWER companion gate): RESOLVED** by G1.3k. The builder gave the exact observable ("`just run`
  exits non-zero, prints no green banner, tears down `.run`") and the shape ("same boot-seam EFFECT shape as
  G1.3j, on the fail-closed-timing property"). G1.3k is that gate.
- **HOLE 4 (503-status coupling): RESOLVED as an effect** inside G1.3k (see (3) above), rather than as a
  separate gate. The builder flagged it as "recorded, not routed — the reviewer's to weigh"; weighed and
  folded into G1.3k, with the reason a standalone deterministic version is not authored recorded above and in
  CONTRACT.md.
- **HOLE 1 (LIVE end-to-end of fix b): already discharged** by the prover at `bd2acdc` (not my lane).
- **HOLE 5 (boot-time fail-closed / option a rejected): not in scope** — an operator-level product change,
  correctly deferred by the builder; no gate authored for a road not taken.
- **HOLE 6 (honour-branch `just run` runs one generation): confirmed, benign.** G1.3k's control took 6.54s
  (a real olmo3 generation via step-7b) — the honest cost the builder named; the default self-provision path
  is unaffected.

## What the builder was right about

The builder's REPORT-24LOADOUT-P2 HOLES 2/3/4 were a complete, correct specification of this exact reviewer
work — down to which gates migrate, which stay, the `bootDirect` pattern, the three fail-closed signals, and
the 503-coupling risk. It also correctly rejected option (a) (boot-time fail-closed) with an argument (`Serve`
as the sole §2.3 authority is the faithful design; a boot-verify cannot proxy a mid-run swap). This pass is
essentially the builder's plan, executed and certified. That hand-back channel is load-bearing and was
honoured.

## My own errors, named

- **G1.3k compile error on first write:** `t.Fatalf("… %q banner …", out)` — a `%q` verb with no matching
  arg (I meant to quote `bannerUp`). Caught by `go vet -tags 'gate livegate'` before commit, fixed by passing
  `bannerUp`. A signature/format slip, caught by the compile gate exactly as the protocol intends.

## Scope / notes

- This finding is **REVIEWER lane, `OPEN` status = Dave's.** I did the work (frozen-gate migration + new gate
  + mutant, all certified live) and recorded it here and in `gates/L1.3/CONTRACT.md`; I did not touch
  `OPEN-FINDINGS.md` (Dave sets `Status`). Product was and remains SOUND — this was an OBSERVER repair, the
  §3 tier-launder tripwire's LIVE effect-observers made alive again and a standing witness added for the run.sh
  serve probe the migration decoupled them from.
- `provisioning/loadout.json` is gitignored (operator/provisioning data, outside `gates/`); generating it to
  run the live pass wrote nothing to the protected tree.
