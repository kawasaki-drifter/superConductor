# PROVER pass — 24LOADOUT remediation verify + 24LOADOUT-P2 (fail-loud timing on the honour branch)

- **Date:** 2026-07-28
- **HEAD audited:** `2383b10` (delta since prover round 5 `3acce6f` = the 24LOADOUT-P1 remediation: `1ec0bba` reviewer G1.3j boot-seam observer, `57792e3` builder run.sh honour caller SC_LOADOUT, `2383b10` builder report)
- **Toolchain:** Go 1.26.4, just 1.55.1, macOS M5, Ollama 0.31.1 up (olmo3-instruct:7b + llama-guard3:1b resident). Verdicts **RUN** in `/tmp/prover-loadout` git-clone; live tree touched only by appended findings. Probes torn down.
- **Only product change this delta:** `scripts/run.sh` (the honour-caller-loadout branch). `g13j_boot_seam_loadout_test.go` is a reviewer gate, not product.

---

## Part A — 24LOADOUT-P1 remediation: VERIFIED SOUND by execution

The loop's response to my own 24LOADOUT-P1 finding (run.sh discarded the caller's `SC_LOADOUT`, self-provisioning its own olmo3, decoupling the L1.3 swap/label livegates from the product). Both halves falsified by execution → genuinely remediated, not a green-lie:

**Fix (a) — run.sh honours the caller loadout (builder, `57792e3`).** MEASURED: `SC_LOADOUT=<caller.json> just run` emits `> Honouring caller-supplied loadout: … (self-provision skipped)` and `> Ollama up; guard='llama-guard3:1b' resident (reason model comes from the caller-supplied SC_LOADOUT)`; the launch line `SC_LOADOUT="${loadout}"` carries the caller's path verbatim to scd; the served daemon's `/v1/ask` 503 names the **caller's** tag (`olmo3-instruct:7b` from my caller file), proving the caller loadout reached the router — not a run.sh re-provision. Self-provision (the `SC_LOADOUT` unset branch) is unchanged and still preflight-checks `${model}` residency. **CLEARED (C1): the pass-through is genuine.**

**Fix (b) — G1.3j is a real boot-seam observer, not a proxy (reviewer, `1ec0bba`).** The risk was that G1.3j boots scd *directly* (bypassing run.sh) and so would green regardless of whether run.sh honours the caller — a proxy. It does not: `TestG13j_JustRunHonorsCallerLoadout` boots via `bootRealStack` (helpers_test.go:46-52), which runs `exec.Command("just","run")` with `cmd.Env = append(os.Environ(), "SC_LOADOUT="+loadout, "SC_LIVE=1")` — it sets the **exact env var run.sh now reads**, so it exercises run.sh's real pass-through seam. Its sentinel identity (`sc-live-loadout:sentinel`, an `ollama cp` of the real weights + genuine digest so it serves) is distinguishable from run.sh's `olmo3-instruct:7b` default; a re-drop of the pass-through makes `producer.model` the default → RED on a **standing** gate. The `TestG13j_control_DirectBootServesSentinel` both-half boots the same sentinel via `bootDirect` (bypassing run.sh) to isolate run.sh as the only variable. **CLEARED (C2): the observer exercises the seam, and localises RED to run.sh's env-drop.**

→ **24LOADOUT-P1 is REMEDIATED-BY-EXECUTION.** Recommend annotating the row PROVER-VERIFIED; Status stays Dave's.

---

## Part B — NEW: 24LOADOUT-P2 (LOW, BUILDER lane) — the honour branch reports "up" for a box that 503s every Ask; the safety comment is measured-false

### Where
- `scripts/run.sh:69-77` — the honour branch **removes** the `${model}` residency preflight (correct: the served weights are the caller's, not `${model}`) and, at **run.sh:75**, asserts the replacement safety: *"scd still **fails CLOSED at boot** on a §2.3 digest mismatch if the served tag can't serve, so the safety is not lost."*
- `scripts/run.sh:9-11` — the header's standing contract: *"a missing model … stops the script with a legible reason **rather than launching a half-wired box** (docs/04 appliance track: a launcher that leaks a broken state is a fake control)."*
- `scripts/run.sh:169,172` — step 7 sanity is a **no-model** read (`/v1/worthalook`); step done prints the green `+ superConductor is up.` banner.
- `cmd/scd/verbs_prod.go:37-68` + `services/router/router.go:99-114` (`Manifest.Verify`), `:184-199` (`New`), `:320-355` (`Serve`) — where the §2.3 verification actually lives.

### The property claimed
The removed residency preflight is replaced (per the run.sh:75 comment) by scd **failing closed at boot on a §2.3 digest mismatch**, so the header's "never launch a half-wired box" contract still holds on the honour branch.

### The effect measured (RUN, on box, torn down)
Built production scd (`go build ./cmd/scd`), provisioned a valid loadout for the resident `olmo3-instruct:7b` (real digest `15efdc4a…`), then produced two bad-but-honour-passing caller loadouts and booted:

1. **Well-formed WRONG digest** (`digest` → `0000…0000`, still 64-hex):
   - Direct scd boot: **wrote `.run/address` (`http://127.0.0.1:55004`)**, process stayed alive — boot did **not** fail closed.
   - `/v1/worthalook` (step-7's exact probe) → **200**.
   - `/v1/ask` → **503**: `router: blob for "olmo3-instruct:7b" hashes to 15efdc4a… but the signed manifest attests 0000… — the artefact is not what the tier is bound to; refusing to serve (§2.3)`.
   - End-to-end through the product path: `SC_LOADOUT=<wrong-digest> just run` printed `> Honouring caller-supplied loadout …` → `> Launching scd` → **`+ superConductor is up.`** (address `…:55010`); that box's `/v1/ask` → **503** every call.

2. **Non-hex garbage digest** (`digest` → `"not-hex-garbage"`): scd **still booted** and stayed alive — `Manifest.Verify()` (router.go:99-114) checks only that each entry has a **non-empty** name and digest; it does not validate hex-ness, length, residency, or the blob binding.

So the exact case the comment names — a **§2.3 digest mismatch** — does **not** fail closed at boot. `NewVerifying → New → m.Verify()` validates only manifest *structure* at construction; `available`/`verifyOnce` (the §2.3 identity-hash + blob-content checks, router.go:332-354) run **inside `Serve`, per-Ask**. Boot succeeds, `/v1/worthalook` (a no-model read) answers 200, run.sh prints the green banner, and the operator discovers the failure only on the first Ask (503).

**Boot/serve boundary, precisely:** boot fails-closed-loud only on JSON that won't parse, empty `Entries`, a missing `Name`, or a literally-empty `Digest` (LoadManifest/Verify → `log.Fatal` → scd exits → run.sh step 6 dies). Everything else — wrong digest, malformed digest, non-resident tag, blob altered in place — boots, reports up, and 503s at serve.

### Why the gate and its mutant both miss it (docs/06 §0)
G1.3j (the new boot-seam observer) proves the **right** loadout is served, using a **serveable** sentinel (`ollama cp` of real weights + genuine digest). It never boots the honour branch with a loadout that *cannot* serve, so it cannot observe "run.sh reports up on a box that 503s every Ask." No gate exercises the honour branch's fail-loud timing. The self-provision (unset) branch cannot reach this state — it provisions from a checked-resident model with a freshly-computed digest, so serve always matches — which is exactly why the asymmetry is invisible from the covered side. This is the same "honest gate, unobserved property" shape as the 24TRIP/24MUT family, here on the **fail-loud-timing** of a newly-enabled input path; additionally a §1.3 "a comment asserts a property the code does not have" (`Built: false` for the run.sh:75 safety claim).

### Reachability / blast radius
Triggers when an operator supplies `SC_LOADOUT` whose attested weights are **not resident on this box** (e.g. a loadout provisioned on one appliance and carried to another without pulling the weights) **or whose blob was altered in place** (the 23STORE-F3 scenario — `VerifyArtefact` catches it, but at serve). Consequence: `just run` gives a green `+ superConductor is up.` light for a box that fails closed on **every** Ask.

- **NO safety/provenance violation.** The tier-bound-to-weights tripwire **HOLDS**: `Serve` 503s, never launders, never serves the wrong artefact under a tier label (re-proven independently by this very probe, and by G13e GREEN LIVE this pass). This is **not** a tripwire regression.
- It is a **fail-loud-timing regression on the path this fix newly enabled**: before the fix the honour path did not exist (caller loadout was discarded); the fix correctly enables it but the honour branch lacks the pre-launch serveability guard the self-provision branch has, and the run.sh:75 comment asserting the boot-time fail-closed that would compensate is measured-false.
- **Severity LOW:** an inaccurate load-bearing safety comment + a fail-loud asymmetry; the ultimate failure is loud and closed, one request later than the covered branch.

### Shape of the fix (a property for the builder/reviewer — never code)
run.sh's honour branch should not print `+ superConductor is up.` for a caller loadout that cannot serve. Either:
- **(a) product/boot (BUILDER):** scd validates the §2.3 artefact-binding (identity hash + blob content for each entry) **at boot**, failing closed-loud before writing `.run/address` — making the run.sh:75 comment *true*; or
- **(b) launcher (BUILDER):** run.sh's step-7 sanity probe exercises a **real serve path** (an authenticated `/v1/ask`, not only the no-model `/v1/worthalook` read) and dies/warns loud if it 503s.
- **companion observer (REVIEWER):** a gate that reds when `just run` with a mismatched/non-resident caller loadout **prints the green banner / exits 0** rather than failing loud — the same boot-seam *effect* shape as G1.3j, but on the fail-closed-timing property (boot the honour branch with a deliberately non-serveable sentinel; assert run.sh exits non-zero or the box refuses to report up).
- **regardless:** correct the run.sh:75 comment — boot checks digest **presence** (router.go:99-114), not the §2.3 binding; the §2.3 mismatch it names is caught at **serve**, not boot.

---

## Tripwires — checked this pass (§3)
- **provenance-never-launders (tier):** **GREEN LIVE** — `TestG13e_MlxLabelledSwapStillRefused` (`-tags 'gate livegate'`) ✓ (after generating `provisioning/loadout.json` on box); independently re-proven by the 24LOADOUT-P2 probe (mismatched loadout → 503 at serve, never served).
- **sandbox-denies-network:** **GREEN LIVE** — `TestG12a_NetworkDeniedByEnforcement` ✓ (0.328s).
- **record append-only:** GREEN (deterministic) — `G22a`/`G22g`/`G_L22h` in `just tripwire` ✓.
- **no unauthenticated file read on loopback (traversal):** GREEN (deterministic) — `G-STOREi` in `just tripwire` ✓.
- **seal fails closed:** **unreachable-by-prover** (no `SC_SIGN_IDENTITY` on box) — last genuinely proven M5 2026-07-26 (L2.3/G-L23a–d). Deterministic zeroize canary `G-L23e` + orphan-scratch `G-L23g` ran GREEN in `just tripwire`.
- `just tripwire` deterministic subset overall: **GREEN**.

## Probe classes run this pass
1. **Observer-is-proxy** — does G1.3j exercise run.sh's real seam? (bootRealStack env inspection). → CLEARED (C2).
2. **Pass-through faithfulness** — does the honour branch carry `SC_LOADOUT` verbatim to scd? (measured honour message + caller tag in the 503). → CLEARED (C1).
3. **Seam/timing** — boot-vs-serve verification timing; the removed-residency-check's claimed replacement. → **FINDING 24LOADOUT-P2**.
4. **Comment-asserts-property (§1.3)** — test the run.sh:75 "fails CLOSED at boot" annotation. → measured FALSE (part of P2).
5. **Boundary** — what fails at boot vs serve (structural vs §2.3 binding; even non-hex digest boots). → characterised (part of P2).
6. **Tripwire re-proof** — sandbox + tier-provenance LIVE; append-only/traversal/zeroize deterministic.

## Not run this pass
- **§4b intent pass** — the delta is a single bugfix remediating my own prior finding, not a new tier landing. The change is **intent-convergent**: honouring the caller/operator-supplied loadout binds the served tier to the weights the operator attested (docs/00 §3), restoring the pre-867a6ea pass-through. No drift candidate. Full §4b re-read of docs/00 deferred to the next tier landing per the §4b cadence.
