# TODO — 23STORE-F3: wire §2.3 step (2) (blob-content verify) into the load path

**Status: BUILDING.** The prior handback (below the line) is RESOLVED. Operator commit `986c378`
(docs/01 §2.3 H1 — two-tier: manifest per request, blobs once per process) and reviewer commit
`1ebf46d` (`gates/loadverify` authored, gate-first) dissolved all three handback holes:

- **H1 (load event)** → RESOLVED by operator: no residency/hot-swap event needed. Step (2) runs
  once per `(name, manifest-digest)` on first `Serve` within a process, cached for the process
  lifetime; a `superd` restart is a fresh process → fresh Router → re-verify. No `/api/ps` polling.
- **H2 (no oracle)** → AUTHORED: `gates/loadverify` (G-LVa serve-genuine + refuse-corrupted,
  G-LVb step-1-alone-is-blind). Importable seam `router.NewVerifying` the gate drives as the consumer.
- **H3 (LIVE measurement)** → confirmed LIVE, deliberately NOT gated (CONTRACT "NOT gated here").

## The frozen surface (gates/loadverify/CONTRACT.md)

- **EFFECT**: load path refuses (fail closed) a tag whose named blob was corrupted in place
  (manifest untouched → step 1 still passes), serves the genuine artefact. Refusal attributable to
  step (2), never step (1).
- **REACHABILITY**: step (2) reached through an importable, gate-drivable seam — not only `package main`.
- **TWO-TIER**: step (1) stays the per-request `Serve` manifest hash; step (2) runs once per
  `(tag, manifest-digest)`, cached process-lifetime; NOT folded into per-request path.
- Default seam (builder-revisable): `router.NewVerifying(m, available, open, verify)`; `verify` is
  `func(name, pinnedDigest string) error` — production injects `(*inference.OllamaStore).VerifyArtefact`.
- **23STORE-F5 watch**: feed `Entry.Digest` (bare hex loadout pin), NOT `Resolve().ManifestDigest`
  (`"sha256:"+hex`).

## Plan (prioritised)

1. **[build] `router.NewVerifying` + step (2) in `Serve`** — `services/router/router.go`.
   - Add `verify func(name, pinnedDigest string) error` + a `(name,digest)`-keyed result cache
     (mutex-guarded) to `Router`.
   - `NewVerifying` = `New` + non-nil `verify` seam (nil verify ⇒ refuse, fail closed, mirror of
     nil-open). `New` leaves `verify` nil → step-1-only, so G-LVb (`router.New`) is unchanged.
   - `Serve`: after the step-(1) manifest-identity hash passes and before returning `Session`, if
     `verify != nil` run it once per `(name, e.Digest)` (cache pass AND fail), refuse on non-nil.
   - Gate: `go test -tags gate -count=1 ./gates/loadverify/` GREEN; `./gates/STORE/` still GREEN.
2. **[build] wire production** — `cmd/scd/verbs_prod.go:54`, `cmd/scd/compute_prod.go:50`:
   `router.New(manifest, store.Available, store.Open)` → `router.NewVerifying(..., store.VerifyArtefact)`.
   `store` is already in scope at both sites. This is the actual F3 fix — a production caller of
   `VerifyArtefact`, discharging the built-but-unwired gap (docs/04 #12). Gate builds `//go:build gate`
   compile out these files; verify with `go build ./...`.
3. **[verify]** `go build ./...` clean; full gate compile sweep; STORE mutant untouched.

## HOLES (running — fill for REPORT)

- Cache-failure policy: I cache the verify RESULT (pass or fail) per `(name,digest)`. A blob corrupted
  then repaired within one process keeps refusing until restart. Matches "once per (tag,manifest-digest),
  re-verified on superd restart" and the accepted residual (first-use detection). Recorded, not gated.
- verifyOnce holds one Router mutex across the `verify` call, so a long (~9 s) step-(2) hash of model A
  serializes a concurrent `Serve` of model B on the same Router. Load-time, rare; simplest correct
  "runs once". If the reviewer wants per-key concurrency (singleflight), that's a re-point — flag it.

---

## (Superseded) prior handback — kept for the audit trail

**Status: HANDED BACK (not clean builder execution).** Engaged by execution — traced the whole
load path — and the wiring presupposed a load/hot-swap event the architecture did not expose. The
operator's H1 decision (process-lifetime cache, no residency event) removed that presupposition.
See `REPORT-23STORE-F3-handback.md` and `REVIEW-23STORE-F3-gate.md`.
