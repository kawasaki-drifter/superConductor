# TODO — 23STORE-F3: wire `VerifyArtefact` into the load path, parallelised

**Status: HANDED BACK (not clean builder execution).** Engaged by execution — traced the whole
load path — and the wiring presupposes a load/hot-swap event the architecture does not expose.
No production code written (would be ungated plumbing to an undecided load event — the anti-pattern).

## The finding (OPEN-FINDINGS 23STORE-F3, MED, BUILDER lane, unblocked by 23STORE-F4)

§2.3 step (2) — per-blob content verification — is built (`VerifyArtefact`) but **unwired**.
`router.Serve` hashes only the manifest stream (step 1, identity). Work as stated: *"wire
`VerifyArtefact` into the load path, parallelised across blobs, then re-measure. If the parallel
figure still cannot fit a swap, that reopens the decision with the number."*

## What I verified by execution (HEAD 04c2d26)

- `go build ./...` clean; `go test -tags gate ./gates/STORE/` GREEN. F4 fix landed (bare-hex seam).
- `VerifyArtefact` (`ollama_store.go:143`) still has **no production caller** (grep). Confirmed gap.
- The load path is **entirely per-request**: `computeEngine.bind()` (`compute.go:186`) → `e.rtr.Serve()`
  (`compute.go:187`, hashes the manifest stream vs `Entry.Digest` = step 1) → `provider.For()`
  (`ollama.go:42`, *"NEVER re-verifies the blob"*, just binds the tag). `bind()` runs before every
  SSE stream.
- **No model-residency / hot-swap event exists in Go.** `router.go:75-77` says the reasoning model
  and the hot-swap specialist "load on demand," but residency is managed **opaquely inside Ollama**
  behind its OpenAI-compatible endpoint. grep for swap/evict/resident/keep_alive/preload across
  `cmd`+`services`: nothing exposes "Ollama just made this tag resident." scd cannot see a swap.

## Why it is not clean builder plumbing — the three wiring points all fail

1. **Per-request `bind()`** — calls `VerifyArtefact` (a full ~20 GB Merkle read, measured 8.95 s
   even before parallelising) on **every** compute/verbs request. Untenable, and §2.3 is explicit
   verification is a *load-time* act, **never** on the hot per-serve path.
2. **Boot-once** (`wireCompute`/`wireVerbs`) — tenable perf, but only catches tamper **before boot**.
   The finding's whole reason for existing is catching a blob altered **after** provisioning; a blob
   altered after boot, before serve, is missed. It also answers a different question than the
   finding's "fit a swap" measurement. The CONTRACT calls a documented weaker posture
   "**neither pre-authorised**."
3. **Per-hot-swap** — the correct §2.3 semantics (verify when a model is swapped resident). But there
   is **no Go event** for it (point above). A tag-keyed "verify-once-then-cache" degrades to
   boot-once (case 2): with no residency signal we cannot invalidate the cache on a re-swap, so a
   blob tampered between an evict and a reload is never re-verified.

**So "the load path" / "a swap" presupposes a load-time event that the Ollama-opaque residency model
does not expose.** That is the architectural hole. It is a decision, not plumbing.

## Two further blockers on top of the missing event

- **No gate observes the composition.** The STORE CONTRACT (lines 103-107) and `gstoreg` (lines
  33-34) deliberately leave `VerifyArtefact ⟷ Router.Serve` **builder/operator-owned and ungated**.
  So any wiring I write is certified **only by my report** (loop §3: *"your report is not evidence"*),
  and a future refactor could silently un-wire it — **reintroducing this exact 23STORE-F3 gap with no
  gate to catch it.** A wiring with no done-oracle is a stub risk in reverse.
- **The completing deliverable is a LIVE measurement over the real ~20 GB resident store** —
  un-runnable in this env (no real weights; boot-external/live over real weights is a kill-timeout
  hazard, see memory). Its outcome *"reopens the §2.3 decision with the number"* = **OPERATOR lane**.

## HOLES (the handback — highest-value signal)

- **H1 (load event).** §2.3 load-time verification needs a "model became resident / hot-swapped in"
  event. scd has none — Ollama residency is opaque. Wiring `VerifyArtefact` "into the load path" is
  under-specified until this event exists or an operator picks a weaker posture. Options, none
  pre-authorised: (a) a residency-tracking wrapper around the Ollama endpoint that fires verify on
  first-use-per-residency (needs a swap/evict signal — `/api/ps` polling? a keep_alive-scoped cache?);
  (b) accept **boot-once** (documented weaker posture); (c) accept **per-serve** and let the parallel
  measurement decide if it fits — it almost certainly does not (full-artefact read per request).
- **H2 (no oracle).** Reviewer-owned: the composition is ungated by design. If F3 is to be *built*
  and stay built, it needs a gate (LIVE, or a deterministic seam gate over a small fixture) observing
  "the load path per-blob-verifies the resident artefact before serving." Otherwise done-ness rests
  on my report alone and the wiring can silently rot.
- **H3 (measurement).** The re-measure step is LIVE over real weights — not runnable in the builder
  env. It gates the operator reopen decision (H1). Needs the box.

## Decision

Handed back. No ungated production plumbing written. Diagnosis routed to reviewer/operator via
REPORT-23STORE-F3-handback.md. This is the F4-pattern: a BUILDER-lane row that, engaged by execution,
turns out to need a prior operator/architecture decision (H1) and a reviewer gate (H2) before builder
work is meaningful — diagnose precisely, do not build to an undecided shape.
