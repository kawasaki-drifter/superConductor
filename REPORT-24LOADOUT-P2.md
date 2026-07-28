# REPORT-24LOADOUT-P2 — run.sh serve probe (fix b): honour branch fails closed on a §2.3 503

*Builder pass. HEAD before: `34886a2`. Commit landed: `2b6293a`. Deterministic gates run on box
(Go 1.26.4). LIVE serve path NOT run here (needs Ollama + a non-resident loadout — reviewer/prover box).*

## The finding (OPEN-FINDINGS 24LOADOUT-P2, LOW, BUILDER lane)

24LOADOUT-P1 fix (a) newly enabled the caller-loadout honour branch, but that branch prints
`+ superConductor is up.` for a box that **503s every Ask**. §2.3 (the tier is bound to the weights) is a
**serve-time** act in `services/router` `Serve` — NOT a boot check: `Manifest.Verify` (router.go:99-114)
checks only that each entry has a name and a non-empty digest, never the manifest→blob binding. So a
caller `SC_LOADOUT` attesting weights not resident on THIS box (or a wrong/altered artefact) boots, writes
`.run/address`, reports up, and refuses at the first `Serve`. run.sh's old step-7 probed only the
no-model `/v1/worthalook` read (200 even when Ask 503s), and run.sh:75 wrongly asserted boot "fails CLOSED
… on a §2.3 digest mismatch." Prover measured (2383b10, on box): wrong-digest and non-hex-digest both
boot; `/v1/worthalook`→200; `/v1/ask`→503. **The tier-launder tripwire HOLDS** (Serve 503s, never
launders); this is a fail-loud-**timing** regression + an inaccurate load-bearing comment.

## What I built (fix b — launcher-only; NO product `.go` changed)

`scripts/run.sh` only. Two changes:

1. **Step 7 real serve probe (7b).** After the cheap `/v1/worthalook` liveness read (7a, kept), for a
   **honoured caller loadout** (`SC_LOADOUT` set) run.sh now POSTs a REAL authenticated `/v1/ask`. On a
   **503** it tails `scd.log`, tears the box down (`kill "${scd_pid}"`; `rm -rf .run`), and `die`s loud —
   **before** the green banner. On **200** it proceeds (the box genuinely answered). On any other code /
   timeout it warns (the daemon is up; a slow model must not fail the launcher — a timeout is not a §2.3
   refusal).
2. **run.sh:75 comment corrected.** It no longer claims boot fails closed on a §2.3 mismatch. It states
   the truth: §2.3 is a serve-time act, boot checks manifest STRUCTURE only, so run.sh must exercise a
   real serve path rather than trust "the daemon came up."

The probe fires **only** for the honour branch. The self-provision branch provisions from a
checked-resident model with a freshly-computed digest, so its served tag always matches §2.3 — the prover
explicitly confirmed that branch "cannot reach the bad state." Probing there would add a full model
generation to every default `just run` for no coverage. So default `just run` keeps its speed; only
`SC_LOADOUT=… just run` pays one generation at boot (which is the honest cost of "reports up ⇒ can serve").

## Why fix (b) and NOT fix (a, boot-time router.VerifyAll) — I tried (a) first and backed it out

I first implemented (a): a `router.VerifyAll` that hashes every attested entry at boot and `log.Fatalf`s
before `.run/address`. It builds and makes run.sh:75 literally true. I reverted it for two reasons:

1. **It breaks the L1.3 swap-livegate suite.** G13e (mlx-labelled swap) and the gguf-label swap variant
   stage a **pre-boot** non-serveable loadout (genuine olmo3 digest, `ollama_tag` pointed at a probe that
   serves other weights) and boot it via `bootRealStack` (`just run`) precisely to observe the
   **serve-time** 503. Boot-time VerifyAll would `log.Fatalf` at boot for exactly those loadouts →
   `just run` non-zero → `bootRealStack`'s `t.Fatalf("just run …")` fires → the gate never reaches its
   `/v1/ask` assertion. Both `bootRealStack` AND a `bootDirect` variant would break, because scd itself
   would refuse at boot.
2. **It degrades §2.3 threat-model faithfulness.** The real anti-swap threat is a **mid-run** `ollama cp`;
   `Serve`'s per-request (per-process-cached) hash is the load-bearing defense and must stay. Boot-time
   verification cannot observe a swap that happens after boot, so moving the swap gates' proxy to boot
   decouples them from the threat they proxy. `Serve` must remain the sole §2.3 authority.

Fix (b) leaves **all product boot semantics and `Serve` untouched**: the swap gates keep asserting
serve-time 503 (they just need to boot scd directly, bypassing run.sh's new step-7). Smaller blast radius,
product-faithful, and — critically — I never touched `router.go` `Serve`, so the reviewer's **g13e mutant
(anchored on `rc, err := r.open(e.Name)`, inserting a `(Session,error)` return) still compiles and applies
uniquely** (verified: anchor count = 1 after the pass). A boot-verify refactor would have rotted that live
tripwire mutant.

## Gates — state (exact commands)

All deterministic, on box, `-count=1 -p 1` (boot-external + daemon gates need it):

```
go build ./services/router/ ./cmd/scd/                     # BUILD OK (product unchanged — verified: git diff --name-only has no *.go)
bash -n scripts/run.sh                                      # syntax OK
go test -tags gate -count=1 ./gates/L1.1/                   # ok
go test -tags gate -count=1 ./gates/loadverify/             # ok
go test -tags gate -count=1 ./gates/STORE/                  # ok
go test -tags gate -count=1 -p 1 ./gates/L1.3/              # ok (deterministic subset)
go test -tags gate -count=1 -p 1 ./gates/verbs-substance/   # ok (greps run.sh SCD_BUILD_TAGS threading — untouched)
go test -tags gate -count=1 -p 1 ./gates/D0/                # ok (g01 mutant patches run.sh — restore clean)
go test -tags gate -count=1 -p 1 ./gates/antipattern/       # A01/A02/A04/A05 PASS; A03 FAIL = the committed-RED ledger (expected, floor=13)
```

**A04 (no fake controls) PASSES** with the new probe: it uses `|| echo 000` (a fallback *value*, the same
idiom step-7a already uses) and `kill … 2>/dev/null` — neither is `|| true`/`|| exit 0`. No `|| true` in
run.sh.

**Control bites (discipline #6).** I proved the step-7b case-logic reacts correctly against a local mock
HTTP server: 200 → proceed (exit 0), 503 → `die` (exit 1, "cannot serve"), unreachable/timeout → warn
(exit 2). The premise — that a non-serveable loadout makes `/v1/ask` return HTTP **503** — is the prover's
measured result at 2383b10, not an assumption.

**GOTCHA recorded (bit me this pass):** running `./gates/D0/` and `./gates/verbs-substance/` **reverted my
uncommitted `scripts/run.sh`** — the gate harness restores tracked non-gate files to HEAD (memory:
"runner reverts dirty tracked non-gate files mid-pass — COMMIT first"). I re-applied and committed run.sh
**before** re-running those gates. This is why the fix is committed (`2b6293a`) rather than left in the
working tree.

## HOLES

1. **LIVE end-to-end unverified by me (box lane).** I ran the deterministic gates and proved the probe
   case-logic with a mock, but did NOT boot scd against Ollama with a genuinely non-resident caller
   loadout and watch step-7 die + tear down. That is the LIVE lane (Ollama + a loadout whose weights
   aren't pulled). Reviewer/prover on the box should confirm: `SC_LOADOUT=<non-resident> just run` exits
   non-zero, prints no green banner, and leaves no `.run/`. The 503 itself is prover-measured; only the
   run.sh reaction to it is unproven on the box.

2. **REVIEWER — the L1.3 swap/refusal livegates must move off `bootRealStack` for NON-serveable loadouts.**
   This is the load-bearing hand-back. With fix (b), any livegate that boots a **deliberately
   non-serveable** loadout via `just run` (G13e mlx-swap; the gguf-label swap variant of G13b) now has
   `just run` **die at step-7** (serve probe 503) → `bootRealStack` `t.Fatalf`s at "just run" → the gate
   never reaches its `/v1/ask` 503 assertion. They must boot scd **directly** (the pattern G13j's
   `bootDirect` control already uses) so they still observe **serve-time** 503 — `Serve` is unchanged, so
   their assertion is unchanged; only the boot path moves. **UNAFFECTED:** the serveable-loadout livegates
   — G13f (genuine-serves, expects 200 → probe passes → banner prints) and G13j (serveable sentinel via
   `ollama cp` + genuine digest → probe passes). I cannot edit gates; this needs the reviewer, on the box.

3. **REVIEWER companion gate (deferred at P1 acceptance to "the builder's fix acceptance").** With fix (b)
   the observable is concrete: `SC_LOADOUT=<mismatched/non-resident> just run` **exits non-zero, prints no
   green banner, tears down `.run`**. A companion gate boots via `bootRealStack` with a non-serveable
   loadout and reds if `just run` exits 0 / a green banner / a surviving `.run/address` appears. (This is
   the same boot-seam EFFECT shape as G1.3j, on the fail-closed-**timing** property.)

4. **Probe couples to the 503-status contract.** It keys on HTTP status: 503 → die, 200 → proceed. The
   prover measured that a §2.3 refusal surfaces as HTTP **503** (not 200 + an SSE error event) at 2383b10.
   If the ask pipeline later returned 200-then-error-event for a serve refusal, the probe would green
   falsely (see 200 → proceed). A companion gate that pins "a §2.3-refusing Ask returns HTTP 503" would
   protect this coupling. Recorded, not routed — it is the reviewer's to weigh alongside the companion.

5. **Boot-time fail-closed deliberately NOT added (option a rejected, argued above).** If the operator
   later wants a product-level "scd refuses to boot a non-serveable loadout" guarantee (making run.sh:75's
   original claim true at the product layer), that is a **separate, larger** change: it must first rebuild
   the L1.3 swap gates as genuine **mid-run** swaps (`ollama cp` after boot, then Ask → Serve 503),
   because boot-verify cannot proxy a mid-run swap. I recommend against it — `Serve` as the sole §2.3
   authority is the faithful design — but I am flagging it as the road not taken, not hiding it.

6. **Honour-branch `just run` now runs one model generation at boot.** The serve probe is a real `/v1/ask`.
   On a healthy caller loadout that means a full generation (seconds) before the banner. This is the
   honest cost of "reports up ⇒ can serve" and matches the finding's own suggested shape ("an
   authenticated /v1/ask"). Default `just run` (self-provision) is unaffected — no probe, no added cost.

## Contract / gate correctness

Nothing in `GATES.md`/`CONTRACT.md` looks wrong. This fix touches no frozen signature (no product `.go`),
so there is no contract row owed. The L1.3 CONTRACT's `bootRealStack` "BUILDER DEPENDENCY" note
(`just run` must accept the caller loadout via `SC_LOADOUT`) still holds — fix (b) does not change that;
it adds that `just run` also refuses to report up when that honoured loadout cannot serve.

## No product `.go` written. No `gates/` file edited. No OPEN-FINDINGS / TODO of another unit touched. Status is Dave's.
