# REPORT — 23STORE-F3: §2.3 step (2) wired into the load path (`gates/loadverify` GREEN)

**Unit:** `gates/loadverify` (23STORE-F3, BUILDER lane). **HEAD at build:** `1ebf46d` →
this build's commits below. The reviewer authored the gate gate-first (`REVIEW-23STORE-F3-gate.md`);
I built the two-tier wiring to the frozen EFFECT + REACHABILITY, conforming to the default seam.

## What I built

1. **`router.NewVerifying` + §2.3 step (2) in `Serve`** — `services/router/router.go`.
   - `Router` gained a `verify func(name, pinnedDigest string) error` seam and a `(name,digest)`-keyed
     result cache (`verified map[string]error`, `mu sync.Mutex`).
   - `NewVerifying` = `New` + a non-nil `verify` seam. **Nil `verify` fails closed** (refuses to
     construct) — the mirror of `New`'s nil-`open` rule: a router asked for the step-(2) tier that
     can't perform it is a hole, not a verified path. `New` is unchanged (leaves `verify` nil →
     step-1-only), so `router.New` still serves the pre-F3 way — which is exactly what G-LVb pins.
   - `Serve`: after the step-(1) manifest-identity hash passes and before returning `Session`, if
     `verify != nil` it runs `verifyOnce(e.Name, e.Digest)` and **refuses on any non-nil result**.
   - `verifyOnce` runs step (2) **at most once per `(name, pinnedDigest)`** for the Router's lifetime
     and caches the result (pass or fail) under the mutex. A **fresh Router** starts empty and
     re-verifies — which is how a `superd` restart (fresh process) re-checks the artefact (H1).
   - Feeds `Entry.Digest` (bare-hex loadout pin) to `verify` — **not** `Resolve().ManifestDigest`
     (`"sha256:"+hex`). 23STORE-F5 trap avoided; `VerifyArtefact` already compares bare-hex to bare-hex.

2. **Production wiring** — `cmd/scd/verbs_prod.go:54`, `cmd/scd/compute_prod.go:50`.
   - `router.New(manifest, store.Available, store.Open)` →
     `router.NewVerifying(manifest, store.Available, store.Open, store.VerifyArtefact)`.
   - `store` was already in scope at both sites. **This is the actual F3 fix**: `VerifyArtefact` now
     has two real production callers (docs/04 #12 — discharged by a production caller, not a test), so
     a blob altered in place with the manifest untouched is refused at load, not served on its name.
   - Both files are `//go:build !gate`, compiled OUT of the gate build (the NATSEC invariant, docs/08 §3).

## The gates' state

- `gates/loadverify` — **GREEN** (G-LVa gguf+mlx: serves genuine, fresh router refuses in-place
  corruption; G-LVb: `router.New` step-1-only serves the same corrupted blob).
- `gates/STORE` — **GREEN, untouched** (the frozen unit is not reopened; `NewVerifying` is additive).
- `gates/antipattern` A03 — **RED at its expected 12** (the committed governance ledger,
  [[a03-red-is-expected-ledger]]). `NewVerifying` is **not** on it (discharged by the two production
  callers); `VerifyArtefact` is a method (A03's method blind spot, [[a03-method-blindspot]]). My change
  did not add or remove a ledger row.

## Exact commands I ran

```
go test -tags gate -count=1 ./gates/loadverify/          → ok        (G-LVa, G-LVb GREEN)
go test -tags gate -count=1 ./gates/STORE/               → ok        (frozen, untouched)
go build ./...                                           → clean
go vet ./...                                             → clean
go build -tags gate ./gates/...                          → all gate packages compile
go test -tags gate -count=1 ./gates/antipattern/         → A03 RED at its 12 (expected ledger)

# Proved the gate BITES before trusting green (my discipline rule):
#   temporarily guarded the step-(2) call with `if false && r.verify != nil` →
go test -tags gate -count=1 ./gates/loadverify/          → FAIL: G-LVa gguf+mlx SERVED the
#   corrupted blob ("§2.3 step (2) … is unwired"). Reverted; green restored.
```

## Commits this build

- `TODO: 23STORE-F3 build phase …` — plan, handback holes marked resolved.
- `BUILD: 23STORE-F3 — router.NewVerifying wires §2.3 step (2) into Serve …` — the seam.
- `BUILD: 23STORE-F3 — wire NewVerifying into production load path …` — the two prod callers.

## HOLES — the highest-value signal

- **H1 — cache-failure policy is mine, not the contract's.** `verifyOnce` caches the verify RESULT
  (pass **and** fail) per `(name, digest)`. Consequence: a blob corrupted then repaired **within one
  process** keeps refusing until a `superd` restart. I judged this the right reading of "once per
  `(tag, manifest-digest)`, re-verified on `superd` restart" + the accepted residual (the decision
  delivers **first-use** corruption detection, not continuous anti-tamper). The alternative — cache
  only success, re-run step (2) on each request until it passes — puts the ~9 s hash back on the hot
  path for a corrupt artefact, which H1 rejected. If the reviewer wants failures to NOT cache, that's
  a one-line change (`if err == nil { r.verified[key] = nil }`), but I believe caching both is correct.
  Neither gate observes this (G-LVa serves once), so it is recorded, not gated.

- **H2 — `verifyOnce` serialises verification on one Router mutex.** The lock is held across the
  `verify` call, so a cold ~9 s step-(2) hash of model A blocks a concurrent `Serve` of a *different*
  model B on the same Router until A finishes. This is load-time and rare (once per model per process),
  and it is the simplest construction that guarantees "runs once" under a race. If the reviewer wants
  per-`(name,digest)` concurrency (a singleflight so B doesn't wait on A), that's a seam re-point —
  I flag it rather than pre-build the complexity. The frozen EFFECT/REACHABILITY/two-tier hold either way.

- **H3 — the seam matched; no re-point needed.** The default `NewVerifying(m, available, open, verify)`
  was natural: `verify` is `store.VerifyArtefact` as a method value with an exactly-matching signature,
  and `Serve` is the one importable chokepoint every verb traverses. I did **not** exercise the CONTRACT's
  counter-propose latitude — the shape fit. So `ask`/`compute`/`report` get step (2) by construction
  (they all go through `Serve`), not per-verb.

- **H4 — the LIVE cost/caching property is still owed on hardware.** That step (2) runs in tolerable
  time on the real ~21 GB NVFP4 coder and runs once (not per request) is `[MEASURED]`/LIVE, deliberately
  not gated here (CONTRACT "NOT gated here"). The deterministic gates carry only the fail-closed
  correctness. This revives on the box; it is not a builder deliverable in this env.

## Anything in GATES.md / CONTRACT.md I think is wrong

Nothing. The CONTRACT's reachability analysis (composition lived in `package main`/`bind()`,
unreachable from gates; `computeEngine` never held the store) was exactly right, and the importable-seam
requirement it froze is what made this buildable. The default signature was buildable as-is. The
23STORE-F5 warning was accurate and load-bearing — I fed `Entry.Digest` (bare hex), not
`Resolve().ManifestDigest`.

## For the reviewer's mutant pass (owed at acceptance)

The obvious mutant the CONTRACT names: **neuter the wired `verify` call** (e.g. drop the `Serve`
step-(2) block, or make `NewVerifying` ignore `verify`) → G-LVa reds by effect (the in-place-corrupted
blob serves again). I confirmed this exact red by hand (commands above). A second worth writing:
**make `verifyOnce` cache before running** (`r.verified[key] = nil; return r.verify(...)` with the
store never consulted) would be caught only if a mutant corrupts *between* two Serves on one Router —
not currently gated (see H1); the deterministic gate uses a fresh Router per corruption, so it would
survive. Flagging in case the reviewer wants a same-Router-recheck gate; I did not author one because
the accepted residual says post-first-use tamper is explicitly not required.

Stopped per §7. The reviewer's mutant pass is what makes this green sufficient.
