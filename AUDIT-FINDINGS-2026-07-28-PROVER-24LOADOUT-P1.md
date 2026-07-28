# PROVER finding — 24LOADOUT-P1 (out-of-loop, RUN by execution)

**Pass HEAD:** `f86de7b` · **Toolchain:** Go 1.26.4 + just 1.55.1 + Ollama UP (olmo3-instruct:7b,
llama-guard3:1b resident) + hdiutil, macOS M5 — verdicts **RUN** in a `/tmp` git clone; live tree
touched only by this file + the OPEN-FINDINGS / AUDIT-LOG rows. Probes torn down (probe ollama tag
removed, temp loadouts/binaries deleted).

**Delta since last AUDIT-LOG sha (`087bd23`, PROVER pass 22):** zero product `*.go`; the only change is
the 24MUT-P2 remediation (worthalook prose `.md` → runnable `.sh` mutants + `*.sh`-keyed coverage).
That unit re-verified SOUND by execution (`--apply-all gates/worthalook` RED 2/2:
`wal-accepts-post.sh`→TestGWALd, `wal-nil-not-empty.sh`→TestGWALb; `just mutants` exit 0). No §1
green-lie there. This finding comes from the **§3 tripwire sweep**, not from a newly-accepted unit.

---

## The finding: run.sh discards the caller's `SC_LOADOUT`, decoupling the LIVE tier-launder tripwire (G13e/G13f/G13b) from the product it verifies

**Severity: MED** · **Lane: REVIEWER** · **Class: dead observer on a §3 tripwire** (product currently
sound; the observer that would catch a future regression is disconnected).

### Where
- `scripts/run.sh:96-102` — step 3 unconditionally re-provisions its **own** loadout:
  `loadout="${root}/.run/loadout.json"; bash scripts/provision-loadout.sh "${model}" ...` where
  `model="olmo3-instruct:7b"` (run.sh:31).
- `scripts/run.sh:118` — launches scd with `SC_LOADOUT="${loadout}"` (its self-provisioned path),
  **overriding** any `SC_LOADOUT` the caller exported.
- `gates/L1.3/helpers_test.go:46-50` — `bootRealStack` boots via `exec.Command("just", "run")` with
  `cmd.Env = append(os.Environ(), "SC_LOADOUT="+loadout, "SC_LIVE=1")`, and documents the contract it
  depends on: *"BUILDER DEPENDENCY … `just run` must accept the loadout path via SC_LOADOUT."*
  run.sh does not honor that contract.

### The property claimed
The §3 tripwire **"provenance never launders / the tier is bound to the weights, not the name — a
hash-verified loadout, fail-closed on mismatch"** (`docs/00` §3) has a LIVE executable observer:
`gates/L1.3/TestG13e_MlxLabelledSwapStillRefused` (+ its both-half `TestG13f`, + the gguf-label
`G1.3b`). `bootRealStack` delivers a **swap loadout** — attests olmo3's genuine manifest digest, but
points the tag at other weights — and asserts a **503 §2.3 refusal-to-serve** with the mismatch
signature. The `just tripwire` target prints this gate under *"unreachable-per-round (LIVE)"* with the
on-box command `go test -tags 'gate livegate' -run TestG13e ./gates/L1.3/` as the standing way to
re-prove the tripwire on the box.

### The effect measured (RUN, not argued)
1. **G13e via its own gate → FAILS wrong-reason.** `go test -tags 'gate livegate' -run TestG13e
   ./gates/L1.3/` → `FAIL … expected HTTP 503 …, got 200: … class:"ungrounded" … producer.model:
   "olmo3-instruct:7b" T1`. The served model is olmo3 — **not** the swapped probe tag — i.e. the box
   never saw the gate's loadout.
2. **run.sh proven to discard `SC_LOADOUT`.** Exported `SC_LOADOUT=/tmp/lo-swap.json` (ollama_tag=
   `sc-live-reason:probe-mlx`), ran `just run`. Result: `.run/loadout.json` contained
   `"ollama_tag":"olmo3-instruct:7b"` (run.sh's OWN honest re-provision, **not** the swap), and
   `POST /v1/ask` → **HTTP 200**. The caller's loadout was thrown away.
3. **The PRODUCT is sound — this is not a laundering defect.** Booting scd **directly** with the swap
   loadout (bypassing run.sh): `SC_LOADOUT=/tmp/lo-swap.json ./scd …` → `POST /v1/ask` → **HTTP 503**:
   > `router: blob for "sc-live-reason:probe-mlx" hashes to 494147e0…b3b but the signed manifest
   > attests 15efdc4a…8fe — the artefact is not what the tier is bound to; refusing to serve (§2.3)`
   That is exactly the oracle G13e asserts. Manifest shas confirmed by hand: olmo3 manifest =
   `15efdc4a…` (= the pinned digest, genuine); after `ollama cp llama-guard3:1b probe-mlx` the tag's
   manifest = `494147e0…` ≠ pinned → mismatch → refusal. The digest binding fires in the shipping
   binary.
4. **G13f (the genuine-serves both-half) → GREEN vacuously.** `TestG13f` boots run.sh's own honest
   olmo3 loadout (not the gate's mlx-labelled genuine loadout) → 200 → passes without testing its
   input. So the observer **pair** is fully decoupled: G13e reds-for-the-wrong-reason, G13f
   greens-without-testing. Neither delivers its loadout to the box.

### Why the gate and its mutant both missed it (the structural reason, docs/06 §0)
- **It is a boot-seam regression, and no mutant covers the seam.** G13e's certified mutant
  (`g13e-engine-keys-verify`) attacks **product** code (the router's verify path) and is certified
  RED via `--apply-live`. Nothing gates run.sh's obligation to *honor a caller-supplied loadout*. The
  seam between the gate's boot request and the product is owned by neither's mutant — the prover's
  richest ground.
- **It is a LIVE gate the loop never runs.** `just tripwire` lists G13e as *unreachable-per-round* and
  does **not** execute it; `just mutants` only verifies coverage (a `.sh` exists), never boots. So the
  only role that ever ran G13e is the **prover** — and prior provers (passes 7/8/11/12, dated
  2026-07-25) ran it when run.sh still honored `SC_LOADOUT` and correctly reported it GREEN.
- **Confirmed regression, same rewrite as an already-fixed one.** At pass-12 sha `589a8e7` run.sh was
  a 1369-byte script that simply `nohup .run/scd …` and **inherited** the caller's env (SC_LOADOUT
  passed straight through — that is why G13e was genuinely GREEN then). `867a6ea` (2026-07-27) rewrote
  run.sh "from scratch (believing it empty)", **added** self-provisioning, and dropped the
  pass-through. That same rewrite also dropped `SCD_BUILD_TAGS` threading — which *was* caught and
  restored at `88413f0`. The `SC_LOADOUT` casualty of the identical rewrite was **never restored**.
  Evidence the 867a6ea blast radius was under-audited: two silent observer breaks, one fixed, one not.

### Reachability / blast radius
- **Field risk today: LOW.** The shipping binary fails closed on a weights swap (503, proven). No live
  provenance-laundering hole.
- **Observer risk: the concern.** One of the five §3 tripwires (`docs/00` §3 "tier bound to weights")
  has no working executable observer on the served boot path. If a later change reintroduced the exact
  defect G13e exists to catch (engine-keyed verify-skip, "the MLX runtime already verified it"), G13e
  would still boot run.sh's honest olmo3 loadout and give **no signal** — it reds on 200-vs-503 for a
  boot-seam reason regardless of product state, and a naive "fix" that made it green by matching
  honest-serve would mask the regression permanently. This is precisely the *silent regression of a
  load-bearing property* §3 exists to prevent.
- **Operator-facing confusion:** an operator following the documented tripwire procedure
  (`go test -tags 'gate livegate' -run TestG13e …`) now gets a RED that *looks like* a product
  failure but is a boot-seam artifact — eroding trust in the tripwire itself.
- **Scope:** concretely measured on the swap-based L1.3 livegates (G13e/G13f; the gguf-label G1.3b
  variant shares the mechanism). Other livegates pass their config via `SC_GATE_*` env vars, which
  run.sh does **not** override (it only pins `SC_LOADOUT`/`SC_OLLAMA_ENDPOINT`/`SC_GUARD_MODEL`), so
  they are unaffected. `TestG13`/`G13h`/`G13i` boot via the same seam but need only the *default*
  olmo3 loadout run.sh happens to provision, so they still function — fragile (relying on run.sh's
  default matching their expectation), not broken. Worth the reviewer confirming they don't silently
  need a non-default loadout.

### The shape of the fix (a property for the reviewer to gate — NOT code, NOT shaped to this probe)
- **run.sh must honor a caller/operator-supplied loadout instead of unconditionally self-provisioning**
  — the pre-867a6ea pass-through behavior: only self-provision when no loadout was supplied
  (`SC_LOADOUT` unset). This restores G13e/G13f/G13b's ability to deliver their swap.
- **Add an observer that reds if `just run` ignores a caller-supplied loadout.** A gate that boots the
  served stack with a sentinel loadout (a tag/digest distinguishable from run.sh's default) and asserts
  the served producer/refusal reflects **that** loadout, not a re-provisioned one — so a future rewrite
  that re-drops the pass-through reds a per-round observer, not only a LIVE one the loop never runs.
  This is the same shape as the `SCD_BUILD_TAGS` restoration the loop already accepts (88413f0); the
  companion casualty deserves the companion guard.

---

## Tripwires — re-proven this pass by execution
- **No unauthenticated file read** (STORE/gstorei): deterministic subset GREEN (`just tripwire`).
- **Record append-only** (surface g22a + EFFECT g22g + DDL-tamper g-l22h): GREEN; record-survives-reopen
  unsealed (G-REOPEN-g) GREEN; **sealed reopen G-REOPEN-e observed GREEN this round** (box has hdiutil).
- **Provenance never launders** — computed-only (g12g) GREEN; **sandbox-denies-network (G12a) RE-PROVEN
  GREEN on box by LIVE execution** (`-tags 'gate livegate'`, real Seatbelt); **tier-bound-to-weights
  (G13e): product PROVEN fail-closed by direct boot (503, §2.3 signature) BUT its LIVE gate observer is
  DEAD via run.sh — this finding.**
- **Injection-tagged at ingest** (g24i), **worthalook pull-only/empty-not-null** (GWALb/d),
  **antipattern live set** (A01/A02/A04/A05): GREEN.
- **Seal fails closed** (L2.3 tampered/absent store refuses): unreachable-by-prover this pass (needs
  codesign identity; `SC_SIGN_IDENTITY` unset). Deterministic seal canaries (G-L23e zeroize / G-L23g
  orphan-scratch) GREEN. Last genuinely proven on M5 2026-07-26 — not stale (2 days).

## §4b self-check
Re-read `docs/00` from the file. Compressed working intent matches the frozen doc (append-only record
sealed under the one SE-DEK per §3; injection defence scoped to external data not the operator query
per the 2026-07-27 change log; provenance classes never launder). **No prover self-drift.** No new
OPERATOR intent question this pass; this finding is a gateable defect (REVIEWER lane), not a drift
question — run.sh either honors the documented seam or it does not.

## Probe classes run this pass
Seam probe (gate↔product boot seam: does `just run` deliver the gate's loadout?); regression archaeology
(git-bisect of run.sh + helpers_test.go across 867a6ea); direct-vs-wrapped differential (scd booted
directly vs via `just run` with the same swap loadout); tripwire execution sweep (deterministic subset +
LIVE G12a/G13e/G13f on box); mutant re-certification (worthalook 2/2 RED); §4b self-drift check.

## Cleared this pass (could NOT break)
- **The product digest binding.** The swap is refused with the precise §2.3 mismatch signature when the
  loadout actually reaches scd (503, MEASURED). Tier-bound-to-weights holds in the shipping binary.
- **The 24MUT-P2 remediation.** worthalook mutants RED 2/2, coverage keys on `*.sh`, `just mutants`
  exit 0 — no vacuity, teeth confirmed by execution.
- **Non-swap livegates via the same seam.** G13/G13h/G13i function because run.sh's default olmo3
  loadout happens to be what they need (fragile, not broken — noted for reviewer).
