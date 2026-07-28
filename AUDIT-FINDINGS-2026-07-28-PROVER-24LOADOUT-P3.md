# PROVER pass — 24LOADOUT-P2 fix (b) VERIFIED SOUND; NEW 24LOADOUT-P3

**HEAD audited:** `bd2acdc` (delta since last prover commit `3e9b247` = 2 units: reviewer G1.3j mutant
`34886a2`, builder run.sh serve-probe fix (b) `2b6293a`; `bd2acdc` = builder REPORT). No product `.go`
changed since last pass — only `scripts/run.sh`, `gates/`, docs.
**Toolchain:** RUN on box (Go 1.26.4, `just`, Ollama serving `olmo3-instruct:7b` + `llama-guard3:1b`, hdiutil).
`/tmp` git clone; all probes torn down.

---

## A. 24LOADOUT-P2 fix (b) — VERIFIED SOUND by execution (discharges builder HOLE 1)

The P2 fix landed at `2b6293a`: `scripts/run.sh` step-7b POSTs a real `/v1/ask` **only** for a honoured
caller loadout and, on a 503, tears down (`kill scd` + `rm -rf .run`) and `die`s **before** the green
banner. Launcher-only — no product `.go`, `router.Serve` untouched. The builder's HOLE 1 said the LIVE
end-to-end (boot scd against Ollama with a genuinely non-serveable caller loadout, watch step-7 die +
tear down) was unproven on the box. **Measured this pass:**

1. Provisioned a genuine olmo3 loadout, zeroed its `digest` (`0`×64 — well-formed, wrong) → non-serveable.
2. `SC_LOADOUT=/tmp/bad-loadout.json just run` →
   - **exit code 1**
   - **NO green banner** (`grep -c 'superConductor is up'` = 0)
   - **`.run` torn down** (`ls .run` → "No such file or directory")
   - printed: `Serve probe: confirming the honoured loadout can actually serve` then
     `x the honoured loadout '…' cannot serve: /v1/ask returned 503 (§2.3 …). Refusing to report the box 'up'.`
3. Healthy honour-path control: `SC_LOADOUT=/tmp/good-loadout.json just run` → **exit 0**, `Serve probe OK`,
   **banner prints** (addr `…:56000`). No over-fire.
4. run.sh:75 comment correction verified in the diff: boot checks manifest **STRUCTURE** (non-empty,
   named, digest present), NOT the §2.3 binding — matches my P2 measurement.

**Verdict: REMEDIATED-BY-EXECUTION.** Fix (b) does exactly what P2 asked — the honour branch no longer
reports "up" for a box that 503s every Ask, and the load-bearing comment is now true. **Residual = 24LOADOUT-P3
below** (the fix's side effect on the L1.3 swap livegates), analogous to how the P1 fix (a) produced P2.

---

## B. NEW 24LOADOUT-P3 (MED, REVIEWER lane) — fix (b) re-broke the tier-launder tripwire's LIVE observers

### Where
- `scripts/run.sh:177-201` (step-7b serve probe: on 503 → `kill scd` + `rm -rf .run` + `die`, exit 1)
- `gates/L1.3/helpers_test.go:51-52` (`bootRealStack`: `cmd.CombinedOutput()` err != nil → `t.Fatalf("just run …")`)
- Affected livegates: `gates/L1.3/g13e_engine_effect_test.go:55` (G1.3e, mlx-label swap),
  `gates/L1.3/g13_live_serving_test.go:119` (G1.3b, real-model swap) — the two livegates that boot a
  **deliberately non-serveable** loadout via `bootRealStack` and expect a serve-time 503.

### The property claimed
docs/00 §3 — the tier is bound to the weights, not the name; fail-closed on mismatch (**"provenance never
launders"**, a §3 tripwire). G1.3e/G1.3b are the tripwire's only executable **LIVE effect-observers**: they
stage a §2.3 swap (attest genuine digest, make the tag resolve to other weights) and assert `/v1/ask` → 503
with the mismatch signature. The 24LOADOUT-P1 fix (a) had just **restored** their ability to deliver that
swap through `just run` (the caller-loadout pass-through). This pass verifies fix (b) **re-broke them by a
new mechanism**.

### The effect measured (RUN on box)
- `go test -tags 'gate livegate' -run TestG13e ./gates/L1.3/` → **FAIL at `helpers_test.go:55`**:
  `just run (SC_LOADOUT=…/loadout-swapped.json): exit status 1` … `Serve probe … /v1/ask returned 503 …
  Refusing to report the box 'up'` … `error: recipe run failed on line 9 with exit code 1`.
  The failure is `bootRealStack`'s `t.Fatalf` on the non-zero `just run` exit — **the test never reaches
  its `assertDigestRefusal` §2.3 oracle** (`postAskRaw` is never called; `.run/address` was `rm -rf`'d by
  run.sh before the gate could read it).
- **This is a DEAD observer — RED in BOTH product states**, so it can no longer distinguish tripwire-holds
  from tripwire-broken:
  - Product SOUND (swap refused at Serve): step-7b `/v1/ask` → 503 → run.sh dies → `bootRealStack` `t.Fatalf`
    → G1.3e RED (**wrong reason**). ← measured.
  - Product BROKEN (swap serves): step-7b `/v1/ask` → 200 → banner → exit 0 → `bootRealStack` OK →
    `postAskRaw` → 200 → `assertDigestRefusal` fails (expected 503, got 200) → G1.3e RED (right reason).
  Either way RED, so a naive "green it" fix (make run.sh not die) would mask a genuine tier-launder
  regression permanently — the exact P1 hazard.
- **Tripwire PRODUCT re-proven HOLDS** (direct boot, the `bootDirect` pattern the gate must migrate to):
  built scd, `SC_LOADOUT=/tmp/bad-loadout.json .run/scd --run-dir .run` booted + wrote `.run/address`
  (boot does NOT fail closed — the P2 mechanism), and `POST /v1/ask` → **HTTP 503**:
  `router: blob for "olmo3-instruct:7b" hashes to 15efdc4a… but the signed manifest attests 0000… — the
  artefact is not what the tier is bound to; refusing to serve (§2.3)`. Serve remains the sole, correct
  §2.3 authority.
- **Unaffected (measured/reasoned):** G1.3a/c (genuine loadout → 200), G1.3f (genuine model, mlx label →
  200), G1.3h/G1.3i (S6 gates, genuine loadout → serves), G1.3j (serveable sentinel via `ollama cp` +
  genuine digest → probe 200 → banner → boot succeeds). Healthy honour-path prints banner (measured). Only
  the two swap→503 livegates die.

### Why the gate + mutant miss it (docs/06 §0)
The G1.3e/G1.3b oracle observes a **serve-time effect** and assumes `bootRealStack` delivers a booted box
to observe it against. Fix (b) changed the **boot contract** `bootRealStack` depends on — `just run` now
refuses to *complete* for a non-serveable loadout — but no mutant covers "run.sh's serve probe kills the
box a swap livegate needs alive." The reviewer's g13j mutant (`34886a2`, certifying fix a) attacks the
loadout-**delivery** seam with a **serveable** sentinel, so it never exercises the non-serveable path fix
(b) newly breaks. Same "honest gate, unobserved verdict" shape as 24LOADOUT-P1/24TRIP/24MUT, here the join
between run.sh's new step-7b and the livegate boot helper — a seam owned by neither and gated by neither.

### Reachability / blast radius
Field risk zero — the product fails closed, re-proven this pass. **Observer risk is the point:** at HEAD
the §3 tier-launder tripwire has **no functioning automated LIVE effect-observer** — G1.3e/G1.3b are dead
(reds regardless of product state), and run.sh's new step-7b serve probe only covers the **honour-branch**
(caller-supplied) path and **dies** rather than recording a verdict, so it is not a standing observer and
does not cover the self-provision default path at all. A future re-introduction of an engine-keyed
verify-skip (the very defect G1.3e exists to catch) would produce a wrong-reason RED indistinguishable from
today's, and the loop would learn to ignore it. This defect is **documented in `REPORT-24LOADOUT-P2.md`
HOLES 2/3/4 as owed reviewer work**, but that REPORT is not an OPEN-FINDINGS row and (per the 2026-07-23
META finding) no prompt reads REPORT files — so without this row the dead observer is silent across future
passes.

### Shape of the fix (REVIEWER lane — gate/boot-seam work, not product; the builder already specified it)
1. **Migrate G1.3e and G1.3b off `bootRealStack` to `bootDirect`** (the pattern G1.3j's control already
   uses): boot scd directly with the swap loadout so the gate observes the **serve-time** 503 itself.
   `router.Serve` is unchanged, so the `assertDigestRefusal` oracle is unchanged — only the boot path moves.
   (The genuine-loadout livegates G1.3a/c/f/h/i/j stay on `bootRealStack`; they serve → probe 200 → boot
   completes.)
2. **Companion standing observer** (builder HOLE 3, deferred at P1 acceptance to "the builder's fix
   acceptance", now concrete): a gate that boots `just run` with a non-serveable caller loadout and reds
   if it exits 0 / prints the green banner / leaves a surviving `.run/address` — the fail-closed-**timing**
   property fix (b) newly guarantees (same boot-seam EFFECT shape as G1.3j).
3. **Pin the 503-status coupling** (builder HOLE 4): the step-7b probe keys on HTTP **503** → die. A §2.3
   refusal surfaces as HTTP 503 (not 200 + an SSE error event) — measured at `2383b10` and again this pass.
   If the Ask pipeline later returned 200-then-error-event for a serve refusal, the probe would green
   falsely (`200 → proceed`). A gate pinning "a §2.3-refusing Ask returns HTTP 503" protects both the probe
   and the migrated G1.3e/G1.3b oracle.

**Severity MED** — matches 24LOADOUT-P1 (a §3 tripwire's only executable LIVE effect-observer is dead;
reds-regardless-of-state; naive-green-it masks permanently). Mitigated vs P1 by being a **documented**
consequence with the fix already specified, and by run.sh's step-7b now partially covering the honour-branch
serve path — but the tripwire's automated effect-observer is dead and belongs in front of Dave (docs/06 §4:
a load-bearing property no automated pass can see is itself a finding).

---

## C. G1.3j mutant `34886a2` (reviewer, certifying fix a) — SOUND (read-verified)
`g13j-force-self-provision.sh` forces the run.sh step-3 honour condition permanently FALSE
(`if [ -n "${SC_LOADOUT:-}" ]` → `if [ -n "" ]`), verifies the edit against **code** (greps the condition
gone + the always-false form present, not a comment), and is unique-anchored (`-n` at line ~116, distinct
from preflight's `-z`). Non-vacuous: G1.3j's both-half control (`bootDirect` of the sentinel) is
unaffected by the mutation and stays green, so the observer's RED localises to run.sh's env-drop. The
fix-(a)/G1.3j pair was already PROVER-VERIFIED at `2383b10` (prior pass). G1.3j itself is **unaffected by
fix (b)** — its sentinel is serveable (`ollama cp` + genuine digest → probe 200 → banner).

---

## D. Tripwires this pass (docs/06 §3)
- **Provenance never launders / tier bound to weights** — PRODUCT **re-proven LIVE** (direct boot →
  `/v1/ask` 503 §2.3 signature). ✅ HELD. **OBSERVER dead** (24LOADOUT-P3 above): the LIVE effect-observers
  G1.3e/G1.3b are broken by fix (b).
- **Seal fails closed** — NOT executed this pass (no `SC_SIGN_IDENTITY`/sealed store present;
  unreachable-by-prover). Seal code byte-identical since last pass. Last genuinely proven M5, 2026-07-26.
- **Sandbox denies network** — NOT re-executed this pass. Sandbox code byte-identical since last pass.
  Last proven LIVE on box 2026-07-28 (prover passes round-4 / 24LOADOUT-P1).
- **Record append-only** — NOT executed this pass. Record code byte-identical since last pass. Last
  relevant work 24REC-P3 (reviewer `ecf31f6`).
- **No unauthenticated file read on loopback** — NOT executed this pass. Router/handler code byte-identical
  since last pass; 24SEC-1 traversal fail-closed unchanged.
- Justification for not re-running the last four: `git diff --name-only 3e9b247 HEAD` shows **no product
  `.go` touched** — only `scripts/run.sh`, `gates/`, docs. The four tripwires' enforcing code is unchanged;
  the tier-launder one (touched at the boot-seam by fix b) is the one re-executed.

## E. Probe classes run this pass
1. Remediation-verification-by-execution (fix b end-to-end: die + teardown + no-banner on non-serveable;
   banner on serveable).
2. Seam-interaction probe (fix b × `bootRealStack` livegate boot path — the join owned by neither).
3. Tripwire re-proof by direct boot (`bootDirect`, §2.3 tier-launder).
4. Over-fire / false-positive check (healthy honour path prints banner, exit 0).
5. Mutant non-vacuity read (g13j — code-anchored, both-half control).
Not run: §4b intent pass (no new tier landed — both units are remediations of prior prover findings; last
intent pass covered the loadout design). Seal/sandbox/record/loopback dynamic tripwire probes (code
unchanged; see D).

## F. Cleared (could NOT break)
- C1: fix (b) does NOT over-fire on a serveable caller loadout (banner prints, exit 0). Measured.
- C2: fix (b) does NOT change product boot/serve semantics — no product `.go` diff; direct-boot 503
  identical to prior passes.
- C3: G1.3j / fix (a) not regressed by fix (b) — serveable sentinel path unaffected.
