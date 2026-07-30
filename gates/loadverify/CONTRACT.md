# `gates/loadverify` — §2.3 step (2) is REACHED from the load path, and fails closed

*Reviewer-authored, frozen BEFORE the wiring exists (`docs/03-METHOD` §4), so no gate learned its shape.
`docs/01-ARCHITECTURE.md` §2.3 — the **[DECISION 2026-07-23 (H1)]** two-tier block — owns the concept; read it
first. This owns the composition **seam and its effect**. `//go:build gate`, **deterministic**: it plants an
Ollama-layout store on disk and drives the real router, with no Ollama and no real weights.*

---

## Why this unit exists

`OPEN-FINDINGS.md` **23STORE-F3** (MED, BUILDER lane) and `gates/STORE/CONTRACT.md`'s recorded hole
*"Composition with L1.1 — routed back, NOT resolved here."* `docs/01` §2.3 requires **two** things at load:
**(1)** the manifest hashes to the pinned digest, and **(2)** every blob the manifest names is present **and
hashes to the digest the manifest states**. Only (1) ships: `router.Serve` hashes the manifest stream
(`services/router/router.go`, tag→manifest binding). Step (2) — `OllamaStore.VerifyArtefact`
(`services/inference/ollama_store.go:143`, the manifest→blobs Merkle check) — is **correct but has no
production caller** (grep-confirmed across the F1..F4 rounds). A blob **altered in place** (manifest untouched)
is therefore served: the router trusts the name, not the artefact — the exact failure §2.3 exists to reject,
one level below the `ollama cp` swap step-1 already catches.

`gates/STORE` G-STOREc already certifies `VerifyArtefact`'s **correctness** in isolation (corrupt a blob → it
returns an error). What no gate observes is **reachability**: that the production load path *calls* it. That is
the whole of F3 — a built-but-unwired verifier — and `gates/STORE` deliberately did not gate it, because the
composition was a *"builder/operator decision, not one this gate makes."*

**Why now, and not at 23STORE-F3's earlier handbacks.** The builder handed F3 back (`REPORT-23STORE-F3-handback.md`):
"wire `VerifyArtefact` into the load path" presupposed a load / hot-swap event `scd` does not expose (`bind()`
→ `Serve()` → `For()` are per-request; Ollama residency is opaque). **That was correct.** The reviewer then
declined to author this oracle (`REVIEW-23STORE-F3-handback.md`) for three reasons, all of which the operator's
subsequent decision dissolves:

1. *It would contradict the frozen STORE contract / rework L1.1* → `docs/01` §2.3 **(H1)** (`986c378`)
   **authorises** the two-tier load-path verification, which is the recorded-hole's resolution the STORE
   contract was waiting for.
2. *It would foreclose an open operator decision (H1's three postures)* → **H1 is decided.** There is one
   posture: manifest per request (shipped), blob content **once per `(tag, manifest-digest)`, cached for the
   process lifetime, re-verified on `superd` restart.** No foreclosure remains.
3. *It is LIVE-only, because the deterministic seam would have to assert WHERE verification is wired — which
   was undecided* → the *where/when* is now decided, so the deterministic seam is unblocked. The genuine
   **cost** (~14 s serial across the set, once per process) stays LIVE and is **not** gated here (see below).

The last review recorded the revival condition verbatim: *"H2 revives when H1 is decided, and the shape of the
oracle follows the posture the operator picks."* It has fired. This is that oracle.

## The load-bearing constraint — reachability forces an importable seam

The composition today lives in `cmd/scd/bind()` — **`package main`, unreachable from any `gates/` test**.
`computeEngine` holds `provider` + `rtr` and **never the store**, so `VerifyArtefact` has no home in the
current per-request path at all. A capability wired only in `package main` cannot reach a gate-backed DONE
(`docs/README`: `gates/` owns done; a capability may not exist as a name). **Therefore the two-tier verify
MUST be exposed at an importable chokepoint a gate can drive as the consumer does.** The only importable caller
every consumer (`ask`, `compute`, `report`) already traverses is `router.Serve`. That is where §2.3 step (1)
already lives; step (2) belongs beside it, so the property holds for **all** consumers by construction rather
than per-verb wiring.

## The frozen surface — `services/router`

**Non-negotiable (the reviewer owns these; a build that violates them is not F3):**

- **EFFECT.** The load path, driven over a fixture store, **refuses to serve** (fail closed) a tag whose named
  blob was **corrupted in place** — the manifest file untouched, so step (1) still passes — and **serves** the
  genuine artefact. Refusal is attributable to step (2), never step (1).
- **REACHABILITY.** Step (2) is reached through an **importable, gate-drivable** seam — not solely `package
  main`. A gate constructs the consumer's real chokepoint and observes the refusal, exactly as a request would.
- **TWO-TIER, per H1.** Step (1) (manifest identity) stays the per-request `router.Serve` hash. Step (2) (blob
  content) runs **once per `(tag, manifest-digest)`**, cached for the process lifetime. A `superd` restart
  (fresh process) re-verifies. **Step (2) is NOT folded into the per-request path** — the operator rejected a
  per-request blob hash (~9 s/request) on the merits.

**Default signature (builder-revisable — see latitude below):**

```go
package router

// NewVerifying is New plus the §2.3 step (2) tier (docs/01 §2.3 H1). `verify` is the blob-content
// Merkle check — production injects (*inference.OllamaStore).VerifyArtefact, whose signature
// (tag, pinnedManifestDigest string) error is exactly this seam. Serve runs `verify(e.Name, e.Digest)`
// AFTER its existing manifest-identity hash and BEFORE returning a Session, caching the result per
// (name, digest) for the process lifetime so the ~9 s/artefact hash runs once, not per request. A
// non-nil verify result ⇒ REFUSE (fail closed). A fresh Router (fresh process) re-verifies.
func NewVerifying(m Manifest, available func(name string) bool, open func(name string) (io.ReadCloser, error),
	verify func(name, pinnedDigest string) error) (*Router, error)
```

**Builder latitude — explicit.** The three **non-negotiables** above are frozen; the **exact signature** is a
default, not sacred. F3's wiring point was genuinely builder-owned, and the builder's last handback was right
that a prescribed shape can be unbuildable. If `NewVerifying` is unnatural — fold `verify` into `New`, hang it
on the `Router`, or expose an importable `bind`-level composer instead — **say so in `REPORT ## HOLES`** and
the gate re-points to your seam with a recorded reason (`docs/03` §6; `gates/STORE` re-pointed six times this
way). What may **not** move is the effect and the reachability: F3 is not done until a gate drives the real
consumer chokepoint and sees the in-place-corruption refusal.

`store.VerifyArtefact`'s bare-hex seam-format decision (23STORE-F4) is frozen and unchanged: the gate feeds the
**loadout pin** (bare hex) as `Entry.Digest`, the form `router.Serve` and `provision-loadout.sh` already share.
**Watch 23STORE-F5** — `Resolve().ManifestDigest` is `"sha256:"+hex`; do not pass it into the `verify` seam.

## The gates (all `//go:build gate`, deterministic on-disk fixtures)

| Gate | Observes the EFFECT | Kills the defect |
|---|---|---|
| **G-LVa** | The load path (`router.NewVerifying` + real `store`) **serves** the genuine artefact, and — over a **fresh** Router (fresh-process cache) — **fails closed** when one named blob is corrupted in place with the manifest untouched. Both GGUF and MLX layouts. | 23STORE-F3 verbatim: `VerifyArtefact` unwired, so a name-not-artefact corruption is served. Step (1) passes over the identical manifest, so the refusal proves step (2) fired. The genuine-serve half kills a `verify` seam that refuses everything. |
| **G-LVb** | Step (1) **alone** (frozen 3-arg `router.New`, no `verify` seam) **serves** the same in-place-corrupted blob. | Makes G-LVa's refusal non-vacuous: step (1) provably does not catch this, so G-LVa's catch is step (2)'s work. Also guards the operator's cost decision — a build that folds a blob hash into the per-request `router.New` path reds this, surfacing the ~9 s/request posture H1 rejected. |

**Both halves, always.** G-LVa asserts the genuine artefact serves; G-LVb asserts step-1-only is blind to the
corruption. A verifier that refuses everything fails G-LVa's serve half; a step-1 that silently grew teeth
fails G-LVb.

## NOT gated here — recorded, not dropped

- **The accepted residual.** A blob corrupted **after** first-use — once step (2)'s pass is cached for the
  process — is not detected (`docs/01` §2.3 H1: presupposes filesystem write access that defeats the `scd`
  binary anyway; the value delivered is **corruption** detection at first use, not a continuous anti-tamper).
  G-LVa corrupts **before** first use precisely because that is the detectable case the decision delivers.
  Asserting the residual as a *requirement* would red a builder who made it stronger — so it is not gated.
- **The cost / caching perf (LIVE).** That step (2) runs in tolerable time on the real ~21 GB NVFP4 coder and
  runs **once**, not per request, is a `[MEASURED]`/LIVE property needing the box and real weights —
  un-runnable here, kill-timeout hazard. It is **not** authored as a gate whose report would be its only
  evidence (`docs/03` §3, §6). It revives on hardware; the deterministic gates above carry the **correctness**
  (fail-closed on first-use corruption), which is the load-bearing security property.

## AMENDMENT 2026-07-30 — the EXTENT of the lock (`24COST-P7`, HIGH, prover pass 47)

Read `OPEN-FINDINGS.md` **`24COST-P7`**. This unit froze *"once per `(tag, manifest-digest)`, cached for the
process lifetime"* and the builder implemented it with one mutex held across the whole check
(`services/router/router.go:232-241` — `r.mu.Lock()`, `defer r.mu.Unlock()`, `r.verify(...)` inside). `r.mu`
is the Router's **only** mutex. **So a verify that does not return wedges verification for EVERY tag, for the
process lifetime.**

**MEASURED** by the prover: a real `router.NewVerifying`, two independent entries, the healthy one carrying a
**2-second `context.WithTimeout`** — **`healthy, unrelated tag: DID NOT RETURN within 10s`.** A caller's
deadline cannot rescue it, because `sync.Mutex.Lock` is not context-aware.

**The obligation this unit already had is the one that produced it.** *"Once per `(tag, manifest-digest)`"* is
a statement about how often the hash runs; it is not, and was never, a statement that one artefact's hash is a
global barrier. The two are separable — serialise per KEY, or hold the lock across the cache and not across
the store — and nothing in this contract asked for the second. **The gap was in the contract, not only in the
build**, and that is why the obligation is being stated rather than the code being blamed.

### FROZEN — the additional obligations

**LV-3 — A VERIFY THAT HAS NOT RETURNED DOES NOT BLOCK AN UNRELATED TAG.** With step (2) in flight and not
returning for one entry, a request for a different entry whose artefact is intact is **SERVED**. *"Served or
refused, never blocked" admits a refusal only when something is wrong with the artefact being asked for; a
build that refuses everything while any verify is in flight has converted a wedge into an outage with better
logging.* A wedge is not a fail-closed (`docs/00` §3): it produces no error, no exit code and no log line, and
under launchd `KeepAlive` no crash and no restart.

**LV-4 — AND ONCE-NESS SURVIVES CONCURRENCY.** Concurrent FIRST requests for the same cold
`(tag, manifest-digest)` run step (2) **exactly once**. *This is H1's cost decision — the operator rejected a
per-request blob hash on the merits — under the one condition the existing gates never put it in. It is
frozen here because it is what LV-3 may not be paid for with: deleting `r.mu` satisfies LV-3, runs the ~9 s
hash N times on every cold burst, and leaves `r.verified` taking concurrent map writes, which is a Go
`fatal error` that no `recover` catches and no restart diagnoses.*

### What these gates observe

| Gate | Observes the EFFECT | Kills the defect |
|---|---|---|
| **G-LVc** | With one tag's verify in flight and not returning, a request for a different capability's tag **returns AND is served**, inside a bound the gate carries itself. | `24COST-P7` property (2) verbatim: `verifyOnce` holds the Router's only mutex across `r.verify`. The *served* half kills a build that refuses everything while a verify is in flight. |
| **G-LVd** | 8 concurrent first requests for the same cold `(tag, manifest-digest)` run the verify seam **exactly once**, and all return. **GREEN at HEAD.** | The cheap fix for G-LVc — delete the mutex. Also the concurrent-map-write `fatal error` that comes with it. |

**THE STUCK VERIFY IS INJECTED, NOT PLANTED AS A FIFO, AND THAT IS THE CONSTRUCTION.** The row records the
asymmetry — *"fixing (1) alone leaves (2) untestable, because (1) is the only known way to reach the unbounded
call"* — and an injected seam is what removes it: `G-LVc` built on a FIFO blob would go green the moment
`G-BR-h` was fixed, with the lock exactly as wide as it is now. The verifier is a seam by this package's own
design (*"filesystem-free by construction… both injected"*), and *"a verify that has not returned"* is the
whole precondition. `verifyBlob` is one way to get there; a stalled mount is another.

### NOT observed here — recorded

- **The store-side half of `24COST-P7`** — property (1), the streaming read's missing entry-type decision — is
  `gates/bounded-read` §5 (`BR-7`, `G-BR-h`/`G-BR-i`). Two properties, two units, because they fail
  independently and a fix for either leaves the other exactly as it was.
- **Cancellation.** `Serve`'s `ctx` is currently unused and LV-3 does not require it to be honoured — it
  requires the call not to be blocked by an unrelated artefact. A Router that returns a deadline error would
  satisfy LV-3's *"returns"* half and fail its *"served"* half, which is correct: the artefact asked for is
  intact.

## Forbidden

- **No step (2) folded into the per-request path.** Once per `(tag, manifest-digest)`, cached; not per Serve.
- **No global barrier standing in for per-artefact once-ness**, and **no once-ness dropped to remove one**
  (LV-3 × LV-4). The two are separable; a fix that trades one for the other has not been made.
- **No `verify` seam that normalises digest formats to accept both** (the 23STORE-F4 dodge) or that verifies
  the manifest only (that is step 1, already shipped — step 2 is every named blob's content).
- **No gate over the accepted residual**, and **no LIVE-only gate** standing in for the deterministic effect.

## Change log

*Created 2026-07-24. `docs/06-AUDIT.md` §3 makes this table the only legitimate path to reopening a frozen
gate. An empty table is the honest state.*

| Date | Change | Reason |
|---|---|---|
| 2026-07-24 | **Unit created; gates G-LVa, G-LVb authored, RED at HEAD (`326f344`).** | `OPEN-FINDINGS.md` **23STORE-F3** restated under `docs/01` §2.3 **(H1)** (`986c378`): the operator decided the two-tier posture, dissolving the three reasons `REVIEW-23STORE-F3-handback.md` gave for declining this oracle and firing its recorded revival condition. The composition `gates/STORE` routed out as builder/operator-owned is now operator-decided; this gate is its resolution. RED reason: the seam `router.NewVerifying` (default) does not exist, so the package does not compile — the gate-precedes-code state (`docs/03` §4). Builder builds the two-tier wiring (conforming to the seam or counter-proposing one) and returns for the mutant pass; reviewer then writes the owed mutant (neuter the wired `verify` call → an in-place-corrupted blob serves again → G-LVa reds by effect). |
| 2026-07-30 | **AT ACCEPTANCE. `G-LVc` and `G-LVd` mutant-certified RED, unit 5/5, and the two halves are MEASURED separately perturbable** — `g-lvc-the-lock-spans-the-verify` reds `G-LVc` with `G-LVd` GREEN, `g-lvd-the-cache-is-filled-after-the-verify` reds `G-LVd` with `G-LVc` GREEN, both re-run under `-race`. Builder hole **`H-r14-1`** recorded as a DEFERRED residual with the reason: a second caller for the SAME wedged key still waits, and that is the once-ness rather than a defect. | The asymmetry is the whole reason LV-3 and LV-4 are two obligations and not one, and it is now measured rather than argued: **each mutant reds exactly its own half.** `g-lvd`'s mutation is deliberately the *well-behaved* wrong fix — a textbook check-then-fill cache, no data race, every request correct, only the ONCE lost — because deleting `r.mu` would red `G-LVd` via a Go `fatal error`, and a gate that reds on a crash has not observed anything. `H-r14-1` is DEFERRED and not discharged: honouring a caller's deadline would convert a WAIT into a REFUSAL for an artefact that may be perfectly good, which is the *"outage with better logging"* LV-3's own anti-vacuity half forbids, and it is only half a fix anyway (the first caller is inside `r.verify` and no ctx reaches it). BR-8 is the obligation any deadline would live under. |
| 2026-07-30 | **Amendment: the EXTENT of the lock. LV-3 and LV-4 frozen; `G-LVc` authored and measured RED at HEAD `f98ebede` (`DID NOT RETURN within 8s`, with a 2 s caller deadline on the call); `G-LVd` authored and GREEN at HEAD.** `G-LVa`/`G-LVb` re-measured green in the same run. | `OPEN-FINDINGS.md` **`24COST-P7`** (HIGH), prover pass 47, property (2). This unit froze *once per (tag, manifest-digest)* and never said with what EXTENT, so the build serialised every artefact behind one mutex and one unreadable blob wedges the whole appliance — with no error, no exit code and no restart. **The gap was in this contract, not only in the build.** `G-LVd` is authored GREEN on purpose: it is the half that forbids paying for `G-LVc` by deleting the lock, which would return the operator to the per-request-hash posture H1 rejected on the merits and add a concurrent-map-write `fatal error` on the way. |
| 2026-07-24 | **Seam INJECTION re-authored (not the seam type) for 23STORE-F5. RED-by-compile at HEAD (`01867c3`).** | `OPEN-FINDINGS.md` **23STORE-F5** re-types `store.VerifyArtefact`'s second parameter to `inference.LoadoutPin` (frozen in `gates/STORE/CONTRACT.md` this pass). The gate injected the method value directly (`router.NewVerifying(..., store.VerifyArtefact)`), so the re-typing makes `store.VerifyArtefact` no longer assignable to the seam `verify func(name, pinnedDigest string) error` → compile break. **The seam TYPE is unchanged** — `inference` imports `router`, so `router` cannot import `inference` (cycle) and the seam stays `string`-typed; the `LoadoutPin` conversion is a *boundary* concern. Both `NewVerifying` sites now inject the production-shaped wrapper `func(name, pinnedDigest string) error { return store.VerifyArtefact(name, inference.LoadoutPin(pinnedDigest)) }` — exactly the adapter the builder will place at the `cmd/scd` wiring boundary. This is the loadverify touch the builder's `REPORT-23STORE-F5.md` HOLE asked be recorded in the right change log. INTENT unchanged; G-LVa/G-LVb observe the same effect. Verified RED at HEAD (*"undefined: inference.LoadoutPin"*), GREEN once the builder adds the type. `REVIEW-23STORE-F5-gate.md`. |
