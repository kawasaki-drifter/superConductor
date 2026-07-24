# REVIEW — 23STORE-F3 gated gate-first: §2.3 step (2) reachability, now that H1 is decided

**Phase:** §4 GATE (the revived oracle). The state moved since `REVIEW-23STORE-F3-handback.md` (`83cb53d`):
two operator commits landed — `986c378` (docs/01 §2.3 **(H1)** decided the two-tier verification) and
`326f344` (ledger reconciled; 23STORE-F3 restated under H1; F5 added). That last review declined H2's oracle
"blocked on the operator's H1 decision" and recorded the revival condition verbatim: *"H2 revives when H1 is
decided, and the shape of the oracle follows the posture the operator picks."* **H1 is decided.** So this is
not invented work (§2-D) — it is the explicitly-recorded revived reviewer work. HEAD `326f344`.

## What I did

- **New unit `gates/loadverify/`** — isolated dir, not a `gates/STORE` reopen, so the frozen-green STORE
  package is untouched (verified below). Gate-first, authored against `docs/01` §2.3 (H1) with **no product
  code**.
  - `CONTRACT.md` — freezes the **non-negotiables** (effect: in-place blob corruption ⇒ load path refuses,
    genuine ⇒ serves; reachability: step (2) exposed at an importable chokepoint a gate drives as the consumer
    does; two-tier per H1: step (2) once per `(tag,manifest-digest)`, not folded into the per-request path) and
    a **builder-revisable default signature** `router.NewVerifying(m, available, open, verify)`, with explicit
    latitude to counter-propose via `REPORT ## HOLES` (the established re-point pattern).
  - `glv_loadpath_test.go` — **G-LVa** (load path serves genuine, and a fresh router refuses an
    in-place-corrupted blob; GGUF + MLX), **G-LVb** (step-1-alone `router.New` is blind to the same
    corruption — the anti-vacuous half that makes G-LVa's refusal attributable to step (2), and guards the
    operator's per-request-cost rejection).

- **`--apply-all` result:** none yet — this is a §4 authoring pass, so the mutant pass is **owed at
  acceptance**, not now (`docs/03` §3 runs it against the built impl). What I verified mechanically:

```
go test -tags gate ./gates/loadverify/     → FAIL [build failed]: undefined: router.NewVerifying   (RED, right reason)
go test -tags gate -count=1 ./gates/STORE/ → ok   0.389s                                            (frozen gates untouched)
go build ./...                             → clean, exit 0                                          (no product code)
```

**RED at HEAD for the right reason:** the default seam `router.NewVerifying` does not exist, so the gate does
not compile — the gate-precedes-code state (`docs/03` §4: "signature drift means the gate does not compile, and
that is red"). It goes green when the builder wires the two-tier verify; it stays red — or reds under the owed
mutant — if step (2) is served-past.

## Why this is authorable now, when it was not last pass

The last review gave three reasons to decline H2's oracle. The operator's H1 decision dissolves all three; I
reproduced each by execution, not by trusting the ledger:

1. **"Contradicts the frozen STORE contract / reworks L1.1."** `docs/01` §2.3 **(H1)** (`986c378`) *authorises*
   the two-tier load-path verification. That is exactly the operator resolution the STORE contract was holding
   for (*"builder/operator decision, not one this gate makes"*). The authorisation arrived; the reopen is now
   licensed and recorded (`gates/loadverify/CONTRACT.md` change log; `docs/06` §3).
2. **"Forecloses the open operator decision (H1's three postures)."** H1 is decided — one posture (manifest per
   request; blob content once per `(tag,manifest-digest)`, cached, `superd`-restart re-verify). No foreclosure
   remains; the gate observes that one posture's effect.
3. **"LIVE-only, no deterministic seam, because *where* was undecided."** The *where/when* is now fixed, so the
   deterministic seam is unblocked. I confirmed the deterministic harness is real: `gates/STORE/helpers_test.go`
   already plants an on-disk store with a `corruptBlob` helper, `services/inference/ollama_store_test.go`
   already drives `router.New(loadout, store.Available, store.Open)` + `Serve` over a fixture, and
   `NewOllamaStore` is exported. The genuine **cost** (~14 s once per process) stays LIVE and is **explicitly
   not gated** (CONTRACT "NOT gated here") — no LIVE-only gate whose report is its only evidence (`docs/03` §3).

## The reachability point I had to establish first (and it changed the gate's shape)

The finding's core is that `VerifyArtefact` is **built but unwired** — `gates/STORE` G-STOREc already certifies
its *correctness* in isolation, so a gate over the method's logic would repeat the exact blind spot the finding
names (the [[store-reopened-f2-open-reachability]] lesson: gate the seam the consumer uses, not the isolated
method). By execution I established the composition today lives in `cmd/scd/bind()` — **`package main`,
unreachable from any `gates/` test** — and `computeEngine` holds `provider`+`rtr` but **never the store**, so
step (2) has no home in the per-request path at all. Hence a frozen non-negotiable: step (2) must be exposed at
an **importable** chokepoint. The only one every consumer traverses is `router.Serve`, which is why the default
seam lives there and the property then holds for `ask`/`compute`/`report` by construction, not per-verb.

## The builder was RIGHT (last round) — honoured

The F3 handback (`REPORT-23STORE-F3-handback.md`) was correct that "wire `VerifyArtefact` into the load path"
presupposed a load/hot-swap event `scd` does not expose, and that writing ungated plumbing to `bind()` would
be a ~20 GB-per-request hot path. That diagnosis is what forced the operator's re-derivation into a
process-lifetime cache with **no residency event** — buildable precisely because the builder refused the
unbuildable prescription. My CONTRACT carries that lesson forward explicitly: the exact signature is a default,
not sacred; if `NewVerifying` is unnatural the builder says so and the gate re-points. What may not move is the
effect and reachability.

## The builder's HOLES (from the F3 handback) — resolved

- **H1 (missing load event) → RESOLVED by the operator**, not by me: `docs/01` §2.3 (H1) chose the
  process-lifetime cache over a residency hook. My gate observes that posture.
- **H2 (asks the reviewer for an oracle) → AUTHORED here.** This is the deferred H2, revived on H1.
- **H3 (the measurement is LIVE) → confirmed, and deliberately left LIVE.** The cost/caching perf is not gated
  deterministically; it revives on hardware. The deterministic gates carry only the correctness (fail-closed on
  first-use corruption), which needs no real weights.

## My own errors / self-check

- **The over-reach risk is real and I sat with it.** Authoring a product-shape default (`router.NewVerifying`)
  is the reviewer's documented failure mode (§0). Mitigations: I froze the *effect + reachability* (not the
  signature) as non-negotiable, marked the signature builder-revisable with an explicit re-point path, and
  isolated the gate so a wrong guess reds only `loadverify`, never the frozen STORE gates. If the builder's
  trace shows a better importable seam, re-pointing is one recorded change-log row — the same path STORE took
  six times.
- **Anti-vacuous discipline applied:** G-LVa's genuine-serve half kills a refuse-everything verifier; G-LVb
  kills the "step-1 silently grew teeth / folded blob-hash per request" mutation. Both halves, per §4.
- **23STORE-F5 watched:** the CONTRACT forbids passing `Resolve().ManifestDigest` (`"sha256:"+hex`) into the
  bare-hex `verify` seam; the gate feeds `Entry.Digest` (loadout pin, bare hex).

## Frontier state

- `23STORE-F3` — **now gated gate-first** (`gates/loadverify`, RED at HEAD). BUILDER lane: build the two-tier
  wiring (conform to the seam or counter-propose), resolve F5 while wiring, return for the mutant pass.
- `24L24-P1` / L2.4 — BUILDER lane, operator §6 decided YES-scoped (`326f344`); deterministic text-only
  ingestion path is now the builder's to build. Not reviewer work.
- `23STORE-F5`, `23META-M1` — BUILDER / OPERATOR lane respectively.

**Reviewer work done this pass; the owed mutant is at F3 acceptance. Stopped per §5.**
