# `gates/STORE` — the artefact resolver: manifest + every blob it names

*Reviewer-authored, frozen BEFORE the extension exists, so no gate learned its shape. `docs/01-ARCHITECTURE.md`
§2.3 owns the concept — read the **[DECISION 2026-07-23]** block there first; this owns the signatures. The
unit is `services/inference`'s Ollama artefact resolver (`OllamaStore`), which supplies L1.1's injected
`open`/`available` seams with real bytes. This gate is `//go:build gate` and **deterministic**: it builds an
Ollama-layout store on disk (GGUF and MLX/NVFP4 alike) and needs no real Ollama and no real weights.*

---

## Why this unit is reopened

`OPEN-FINDINGS.md` **23STORE-F1** (HIGH), measured on the live store: `OllamaStore.resolveModelBlob` matched a
**single** `application/vnd.ollama.image.model` layer — the GGUF layout. An MLX/NVFP4 artefact has **no such
layer**; its weights shard across hundreds of `application/vnd.ollama.image.tensor` layers. So every MLX
artefact resolved to `Available()==false` and the router **silently never selected it** — and since Ollama
0.30 (13 May 2026) MLX is the **default** Apple-Silicon engine, a GGUF-only resolver pinned the box to the
llama.cpp path and quietly negated `docs/01` §1's *"LLM on the GPU / MLX."*

`docs/01` §2.3's decision generalises the artefact: **it is the manifest, and every blob it names.** The
loadout pins the **manifest's own digest** — a Merkle root over the layer-digest list. GGUF is the degenerate
**one-layer** instance of the same rule, so there is **one verification path with no branch on engine or
format**. That is what keeps `gates/L1.3` G1.3e's engine-label invariance true *by construction*.

## The frozen surface — `services/inference`

The builder **extends** `OllamaStore` to return a blob **set** plus manifest identity, and adds a load-time
verifier. The reviewer owns these signatures; the builder conforms. Internal helpers (`resolveModelBlob`,
`parseTag`, `manifestPath`) are the builder's to reshape — only the surface below is frozen.

```go
package inference

// LoadoutPin (23STORE-F5) is the operator's ATTESTATION of an artefact's identity: the bare
// lowercase-hex sha256 of the manifest file, exactly as scripts/provision-loadout.sh emits
// (hexdigest()) and router.Serve compares (Entry.Digest). It is the ONLY thing VerifyArtefact
// checks the on-disk artefact against.
type LoadoutPin string

// ManifestDigest (23STORE-F5) is the identity Resolve COMPUTES from the on-disk manifest bytes:
// "sha256:"+hex, Ollama's native prefixed form — a resolved FACT, not an attestation. It is a
// DISTINCT type from LoadoutPin: the two are byte-different formats (prefixed vs bare) produced
// by different parties (the store vs the operator), so passing a ManifestDigest where a LoadoutPin
// is wanted — VerifyArtefact(tag, Resolve(tag).ManifestDigest) — is 23STORE-F4/F5 and, with these
// types, a COMPILE ERROR (G-STOREj) rather than a fail-closed-on-everything runtime bug.
type ManifestDigest string

// Artefact — the resolved identity of a model in the Ollama store. docs/01 §2.3 (DECISION
// 2026-07-23): the artefact is the MANIFEST and every blob it names.
type Artefact struct {
	// ManifestDigest is "sha256:<hex>" of the manifest FILE's raw bytes — the Merkle root the
	// loadout pins. (Ollama stores the manifest as a file under
	// <models>/manifests/<registry>/<namespace>/<name>/<tag>; its digest is the sha256 of those
	// bytes.)
	ManifestDigest ManifestDigest
	// Blobs is the COMPLETE set of content-addressed blobs the manifest references — its config
	// blob and EVERY entry of its `layers` array. Format-agnostic: a single image.model layer
	// (GGUF) yields one weights blob; hundreds of image.tensor layers (MLX/NVFP4) yield hundreds.
	// The set is just longer; nothing branches on which mediaType "counts".
	Blobs []BlobRef
}

// BlobRef names one content-addressed blob. Digest is the frozen field the gate reads; the
// builder may carry more (path, mediaType, size).
type BlobRef struct {
	Digest string // "sha256:<hex>" the manifest states for this blob
}

// Resolve returns the artefact identity for a tag. CHEAP: it parses the manifest and records
// the blobs it names; it does NOT hash blob contents (see Available). Fails closed if the
// manifest is absent or unparseable.
func (s *OllamaStore) Resolve(tag string) (Artefact, error)

// VerifyArtefact is the LOAD-TIME act (docs/01 §2.3 — "verification is a load-time act, never
// an availability act"). It returns nil iff BOTH hold, and an error (fail closed) otherwise:
//   (1) the manifest FILE's bytes hash to pinnedManifestDigest, AND
//   (2) every blob the manifest names is present AND hashes to the digest the manifest states.
// ONE path. GGUF's single model layer is the degenerate case of "every named blob"; there is no
// branch on engine or format that decides WHETHER, or which blobs, to verify.
//
// 23STORE-F5: the pin argument is a LoadoutPin (was `pinnedManifestDigest string`) — the operator's
// bare-hex attestation. This does not change the FORMAT decision below (still bare hex, still
// never normalise); it makes the natural mis-wire uncompilable. Resolve(tag).ManifestDigest is a
// ManifestDigest, not a LoadoutPin, so `VerifyArtefact(tag, Resolve(tag).ManifestDigest)` no longer
// compiles.
func (s *OllamaStore) VerifyArtefact(tag string, pin LoadoutPin) error
```

**Frozen seam-format decision (23STORE-F4, 2026-07-24).** `VerifyArtefact`'s `pin` argument (typed `LoadoutPin`
since 23STORE-F5) is the **loadout pin** as `scripts/provision-loadout.sh` actually emits it — **bare
lowercase hex** (`hashlib.sha256(manifest).hexdigest()`),
the identical form `router.Serve` compares against `Entry.Digest` (`hex.EncodeToString`, `router.go:278`).
Provisioning and the router already agree on bare hex; `VerifyArtefact` is the one path that must join them.
So `VerifyArtefact` compares **bare hex to bare hex** — it does **not** prepend `"sha256:"` to its computed
digest and it does **not** normalise/accept-both (that would be the format-agreement dodge, not a decision).
The store's *internal* identity strings (`Artefact.ManifestDigest`, `BlobRef.Digest`) stay in Ollama's native
`"sha256:<hex>"` form — that convention never crosses the loadout seam, so the two coexist honestly. The gates
reflect exactly this split: `pin` (prefixed) is read only by G-STOREa against `Resolve().ManifestDigest`;
**every gate that drives `VerifyArtefact` feeds the bare-hex `loadoutPin`.**

`Available(tag) bool` keeps its signature but its **semantics change** and are frozen here: it returns `true`
iff the manifest parses **and every blob it names is present on disk** — **presence and parse only, never a
content hash.** It therefore no longer requires an `image.model` layer (that requirement was 23STORE-F1) and
it stays cheap enough for the per-routing-decision call it is (`docs/01` §2.3 implementation constraint).

## The gates (all `//go:build gate`, deterministic on-disk fixtures)

| Gate | Observes the EFFECT | Kills the defect |
|---|---|---|
| **G-STOREa** | An MLX manifest (0 `image.model`, K `image.tensor` layers, all blobs present) is `Available`, and `Resolve` returns a blob **set** naming every one of the K layers. Both-half: a genuine GGUF (1 model layer) is `Available` and resolves its one layer. | The measured 23STORE-F1 bug: a resolver that matches only `image.model` ⇒ MLX `Available==false` / `Resolve` misses the K shards. |
| **G-STOREb** | The genuine artefact verifies under its true pinned manifest digest; the **wrong** pinned digest **fails closed**. | A verifier that ignores the pinned manifest digest (accepts any manifest) — the "verify the name, not the artefact" regression `docs/01` §2.3 exists to stop, at the manifest level. |
| **G-STOREc** | Corrupt **one** blob's bytes (any layer — a *middle* tensor shard for MLX, the model blob for GGUF) while leaving the manifest untouched ⇒ `VerifyArtefact` **fails**. Genuine ⇒ nil. Both GGUF and MLX. | Manifest-only verification (manifest digest unchanged ⇒ passes) and any format branch that verifies only the model layer / skips the tensor shards. This is the Merkle **completeness** — every named blob is in the check, one path. |
| **G-STOREd** | A **present-but-corrupt** blob keeps `Available==true` **while** `VerifyArtefact` fails. | A resolver that folds a content hash into `Available` — putting a full-artefact hash on every routing decision (`docs/01` §2.3 forbids it). Availability sees presence; verification sees content. |
| **G-STOREe** | A manifest naming an **absent** blob, and an **unparseable/empty** manifest, both yield `Available==false` **and** `VerifyArtefact != nil` (fail closed). | `docs/04` #6 reproduced at the artefact layer: "verifying an empty/partial artefact returns true." A missing shard must not read as available or verified. |

**Both halves, always.** G-STOREa/b/c/d each assert the genuine artefact *does* resolve/verify, so a resolver
that returns false-for-everything or refuses-everything cannot pass vacuously.

## Composition with L1.1 — a recorded hole, routed back, NOT resolved here

L1.1's frozen `Router.Serve` hashes the **single** stream `open(name)` returns against `Entry.Digest`. That is
the **degenerate GGUF shape**: it assumes one weights blob. Under §2.3-generalised, the pinned digest is the
**manifest** digest and the artefact is a blob **set**, so a single-stream hash cannot express the general
(MLX) case. **How the store's `VerifyArtefact` composes with `Router.Serve` is a builder/operator decision, not
one this gate makes** — the defensible reading is that the loadout's pinned digest becomes the manifest digest,
`Serve`/load calls `VerifyArtefact` (the Merkle check), and the router's single-blob path remains the GGUF
degenerate case. **This gate does not reopen or rework L1.1**; it gates only the `services/inference` effect,
which §2.3 fixes unambiguously regardless of how L1.1 consumes it. See `REVIEW-STORE.md`.

## Left to the builder's measurement — NOT pre-decided

`docs/01` §2.3: full verification hashes the whole artefact (~21 GB for the NVFP4 coder) on each swap. Whether
that fits the §1 hot-swap budget is a **[MEASURED]** question. This gate deliberately uses **small** fixtures
so it asserts *correctness of the verification*, never a performance bound. If hashing the real artefact breaks
the budget, that **reopens** the §2.3 decision *with the measurement* (provisioning-time verify + load-time
manifest check, or a documented weaker posture — **neither pre-authorised**); it does not license a quieter
gate. Nothing here forecloses that.

## Forbidden

- **No branch on engine or mediaType that decides WHETHER to verify, or WHICH blobs count.** One path.
- **No content hash inside `Available`.** Presence and parse only.
- **No `VerifyArtefact` that checks the manifest digest but not every named blob** (or vice-versa). Both, or
  fail closed.

## Change log

*Created 2026-07-23. `docs/06-AUDIT.md` §3 makes this table the only legitimate path to reopening a frozen
gate. An empty table is the honest state.*

| Date | Change | Reason |
|---|---|---|
| 2026-07-23 | **Unit created; gates G-STOREa..e authored, RED (unbuilt).** | `OPEN-FINDINGS.md` **23STORE-F1** + `docs/01` §2.3 DECISION 2026-07-23. Reviewer authors the gate against the wording; the builder extends `OllamaStore` (blob set + manifest identity + `VerifyArtefact`) and returns for the mutant pass. |
| 2026-07-23 | **G-STOREf added at acceptance (RED against the frozen resolver).** | The mutant pass certified G-STOREa..e (5/5 RED), but acceptance exposed a hole in this CONTRACT's own wording: *"`Available` is true iff the manifest parses AND every blob it names is present"* is **vacuously true when the manifest names no blobs.** Observed on the built resolver (`REVIEW-STORE-accept.md`): a valid-JSON manifest with no config digest and no layers (`{"schemaVersion":2}`) → `Available==true` and `VerifyArtefact==nil` against its own pin — **docs/04 #6 verbatim** (an empty/partial artefact reads as loadable+verified), reachable via a partial manifest write or `json.Unmarshal`'s silent zero-value over a schema drift. The builder flagged this in `REPORT-STORE.md ## HOLES` and correctly did **not** fix it unilaterally against a frozen semantic. G-STOREf gates the **format-agnostic** rule (a loadable artefact names ≥1 blob) — it does *not* ask which layer is the weights, preserving the one-path/no-branch invariant. Builder owes: fail-closed-on-zero-blobs in `Available` and `VerifyArtefact`; reviewer then writes G-STOREf's mutant. |
| 2026-07-23 | **G-STOREf resolved; mutant certified RED; unit DONE.** | Builder added one `len(blobs)==0` fail-closed guard in the shared `loadManifest` (`232f992`) so `Available`/`VerifyArtefact`/`Resolve` all fail closed on a blobless manifest — one path, no format branch. Reviewer wrote the owed mutant (`gstoref-blobless-manifest-loads`: neuters the guard to `if false && …`, blobless manifest loads again). `--apply-all gates/STORE` → **6/6 RED**, tree restored clean, gates green, A03=12. `gates/STORE/mutants/` complete. `REVIEW-STORE-final.md`. |
| 2026-07-23 | **Unit REOPENED. G-STOREg added, RED at HEAD (`ad4c16b`).** | `OPEN-FINDINGS.md` **23STORE-F1 ADDENDUM F2** (audit `ad4c16b`), re-measured after round 5: **only the permissive half of the §2.3 generalisation shipped.** `Available()` was widened to manifest+every-blob, but `Open()` — the seam L1.1's `Router.Serve` pulls bytes from — **still resolves the single `image.model` layer** via `resolveModelBlob`. So `qwen3-coder-nvfp4:32b` reports `Available==true` while `Open()` hard-fails *"lists no image.model layer"*: **the router selects an artefact it cannot serve.** The DONE verdict (`--apply-all` 6/6 RED) certified the new **functions** (`Resolve`/`VerifyArtefact`/`Available`), **not the reachability of the serving path** — G-STOREa..f never call `Open()`. **Legitimate gate addition at acceptance:** the audit exposed a hole in this CONTRACT's own coverage (a certified-DONE unit with a measured serve-time split-brain). G-STOREg gates the **reachability seam** — `Available(tag) ⇒ Open(tag)` returns a usable, non-empty reader — over the MLX case (bug) and the GGUF degenerate case (both-half, green today). It observes the EFFECT and does **not** pre-decide how the builder composes the multi-blob artefact into a served stream (that composition, `VerifyArtefact` ⟷ `Router.Serve`, stays builder/operator-owned per the L1.1 hole above). Verified RED at HEAD: *"Available==true but Open failed: lists no image.model layer."* Builder owes step (2): wire `Open`/`Serve` to the multi-blob artefact, pin the manifest digest, **retire** `resolveModelBlob`/`modelMediaType` (do not leave two resolvers); reviewer then writes the owed G-STOREg mutant at re-acceptance (step 3). `REVIEW-STORE-F2-reachability.md`. |
| 2026-07-23 | **G-STOREg RESOLVED; mutant certified RED; unit DONE. `gstorea` mutant re-expressed (not weakened).** | Builder wired `Open` through the shared `loadManifest` to return the manifest-identity bytes (`2cd0817`) and retired `resolveModelBlob`/`modelMediaType` — one path, GGUF the degenerate case. G-STOREg green at HEAD; frozen G-STOREa..f green. Reviewer wrote the owed mutant `gstoreg-open-still-gguf-only` (surgically re-inserts the "must have an `image.model` layer" guard into `Open`, so an MLX manifest fails `Open` while `Available` — untouched — still reports true: the F2 split-brain, verbatim; keeps `bytes`/`io` live so it reds by EFFECT not compile). **`--apply-all gates/STORE` → 7/7 RED.** Separately, the F2 rewire retired the `modelMediaType` identifier that the frozen `gstorea` mutant referenced (it expected TWO filter sites, one in `resolveModelBlob`), so that mutant no longer applied — re-expressed against the literal `image.model` mediaType string with its INTENT unchanged (reintroduce the single-model-layer filter in the shared load path). A mutant is not a frozen gate, but the re-expression is recorded here for the trail. Downstream: the frozen `gates/L1.3` preflight prose (builder HOLE 2) was corrected — see that unit's change log. `REVIEW-STORE-F2-accept.md`. |
| 2026-07-24 | **Unit REOPENED. G-STOREh added, RED at HEAD (`84f0d1a`). G-STOREg re-characterized (honestly, not weakened).** | `OPEN-FINDINGS.md` **23GATE-F1** (LOW, REVIEWER lane): after the F2 rewire, `Open` returns the **manifest** bytes and `Available` parses the same manifest, so both hinge on `loadManifest` and **G-STOREg's `Available ⇒ Open` implication went near-tautological** — it no longer observes the *weight reachability* it was written for. G-STOREg is **not** weakened or removed (it still bites the re-add-a-format-branch-to-`Open` regression its mutant certifies); it is **honestly re-characterized here as a manifest-path / no-format-branch regression guard**, not a weight-reachability gate. The finding's *"present **and non-empty**"* property — the one `Available`'s bare `os.Stat` cannot see — is now carried by new deterministic gate **G-STOREh** (`Available ⇒ every named blob present AND non-empty`). Confirmed by execution at HEAD (throwaway probe, then the gate): a manifest naming a present-but-**zero-byte** tensor shard reads `Available==true` — the routing oracle advertises for serving an artefact whose weights are empty; the failure surfaces only later at `VerifyArtefact`/load time. This is `docs/04` #6 (an empty/partial artefact reads as loadable) **one level below** the blobless-manifest guard G-STOREf installed: the manifest names ≥1 blob and the blob file exists, but holds nothing. **Legitimate gate addition at acceptance:** the finding exposed a hole in this CONTRACT's own coverage (no deterministic gate observes blob-content presence). G-STOREh stays **within the frozen `Available` semantics — presence and parse only, never a content hash**: "non-empty" is `os.Stat`'s `Size()`, file metadata the presence stat already returns, not a read or hash of blob bytes. Content *mismatch* (right size, wrong bytes) remains `VerifyArtefact`'s load-time Merkle job (G-STOREd fixes the present-but-corrupt case at `Available==true`); G-STOREh draws the line at content **presence**, the cheap half `os.Stat` can honestly establish — one path, GGUF-model-blob and MLX-tensor-shard alike, no branch on which mediaType "counts." Verified: `go test -tags gate` → G-STOREa..g green, **G-STOREh RED** (*"Available==true over a present-but-ZERO-BYTE tensor shard"*). **Builder owes:** refine `Available`'s per-blob presence check to reject a zero-byte named blob (an `os.Stat` `Size()>0` guard on the same one path — do **not** hash contents, do **not** branch on format); reviewer then writes the owed `gstoreh` mutant (neuter the `Size()>0` guard so a zero-byte blob reads available again) at re-acceptance. Full weight-**content** verification (21 GB hashed correct) is `VerifyArtefact`/LIVE and stays deterministically un-gateable on tiny fixtures — recorded, not silently dropped. `REVIEW-23GATE-F1-store-nonempty.md`. |
| 2026-07-24 | **G-STOREh RESOLVED; mutant certified RED; unit DONE. Two shape-broken mutants (`gstored`, `gstoree`) re-expressed (not weakened).** | Builder discharged the owe (`b321bcb`): `Available` captures `os.Stat`'s `FileInfo` and rejects a zero-byte named blob via `\|\| info.Size() == 0` on the same one `loadManifest`+per-blob path — no hash, no format branch, `Available` semantics (presence+parse) preserved; G-STOREd still green (present-but-corrupt stays `Available==true`). Reviewer wrote the owed mutant `gstoreh-revert-size-guard` (reverts the `Size()>0` addition — drops `info.Size() == 0` and restores the bare `_, err :=` stat in one mutation, so `info` is not left unused: it reds by EFFECT — a zero-byte shard reads `Available` — not by compile, docs/04 #3). **Separately, the builder's fix reshaped the per-blob check from the one-line `if _, err := os.Stat(...); err != nil {` into the two-line `info, err :=` + combined-condition form, which broke two frozen-gate mutants pinned to the old shape:** `gstored-hash-inside-available` (*"the mutation changed nothing"*) and `gstoree-available-skips-presence` (*"mutation did not apply"*). Both were re-expressed against the new shape with INTENT unchanged — `gstored` folds `verifyBlob` into `Available` (replacing both lines, dropping `info` so no compile-red); `gstoree` neuters the whole guard via `false && (err != nil \|\| info.Size() == 0)` (short-circuit keeps `info`/`err` used and never derefs a nil `info` on a missing blob). A mutant is not a frozen gate; the re-expression is recorded here for the trail (same pattern as the F2 `gstorea` re-expression above). All three mutations verified to COMPILE before running, so every RED is by effect. **`--apply-all gates/STORE` → 8/8 RED**, tree restored clean (HEAD `ab475b1`, no stray temp-mutant commit), gates green. `gates/STORE/mutants/` complete. Residual for Dave: flip `23GATE-F1` `Status` in `OPEN-FINDINGS.md` (operator lane). `REVIEW-23GATE-F1-accept.md`. |
| 2026-07-24 | **Unit REOPENED. No gate added; G-STOREb/c/d/e/f RE-POINTED from a test-minted prefixed pin to the loadout's real (bare-hex) format. RED at HEAD (`997ecfc`).** | `OPEN-FINDINGS.md` **23STORE-F4** (HIGH, labelled BUILDER but blocked on reviewer gate re-authoring — the builder handed it back with a precise diagnosis in `REPORT-L2.4-blocked-on-operator.md`, and was RIGHT). **The defect was the reviewer's:** `VerifyArtefact` compares `"sha256:" + hashBytes(raw)` (prefixed) while `provision-loadout.sh` (the *one* producer, its own comment) emits **bare hex** (`hexdigest()`) and `router.Serve` compares **bare hex** — so `VerifyArtefact` fails closed on every real loadout the instant `23STORE-F3` wires it. It went undetected because **these gates minted their own prefixed pin** (`helpers_test.go` `pin: "sha256:"+…`) and fed it to `VerifyArtefact`, so gate and impl agreed and both diverged from production — the textbook "unit gated in isolation, gate constructs its own inputs" shape the finding names. **No new gate; the frozen gates were wrong and are corrected with this recorded reason (`docs/03` §6):** the fixture now carries `loadoutPin` (bare hex, exactly `provision-loadout.sh`'s output) alongside `pin` (kept prefixed, read only by G-STOREa against `Resolve().ManifestDigest`), and G-STOREb/c/d/e/f drive `VerifyArtefact` with `loadoutPin` — observing the format **at the seam**, not a test-minted value. Frozen seam-format decision recorded above. Verified RED at HEAD by execution (`go test -tags gate ./gates/STORE`): G-STOREb/c/f fail on their genuine-verify halves with *"manifest identity … is sha256:5f93… , loadout pinned 5f93… — not the pinned artefact"* — two identical hex strings reported unequal, the finding's exact symptom; G-STOREa/d/e/g/h stay green. **Builder owes:** in `VerifyArtefact` compare `hashBytes(raw)` (bare) to `pinnedManifestDigest` — drop the `"sha256:" +` prefix — and improve the diagnostic (printing `sha256:abc…` beside `abc…` as "not the pinned artefact" is the confusing fail-closed message the finding also flags). Do **not** normalise-to-accept-both (a dodge). This unblocks `23STORE-F3` (wire `VerifyArtefact` into the load path). Reviewer re-verifies the mutant pass at re-acceptance — the impl-pinned mutants (`gstoreb-ignore-manifest-pin` et al.) must still red against the fixed, bare-hex `VerifyArtefact`; any pinned to the old prefixed shape get re-expressed then. `REVIEW-23STORE-F4-seam-format.md`. |
| 2026-07-24 | **Unit REOPENED gate-first (23STORE-F5). Two new types frozen (`LoadoutPin`, `ManifestDigest`); `VerifyArtefact`'s param re-typed and `Artefact.ManifestDigest` re-typed; new gate G-STOREj (compile-negative) added; five frozen gates + the `loadverify` seam re-typed. RED-by-compile at HEAD (`01867c3`).** | `OPEN-FINDINGS.md` **23STORE-F5** (LOW, labelled BUILDER but blocked on reviewer gate-first re-authoring — the builder engaged by execution, produced the full call-graph + blast-radius diagnosis in `REPORT-23STORE-F5.md`, and handed it back; the **F4 shape**, and — as with F4 — RIGHT). Operator (OPEN-FINDINGS 23STORE-F5) decided: make the mismatch **impossible to write** — distinct types for a loadout pin vs a resolved identity so the compiler refuses `VerifyArtefact(tag, Resolve(tag).ManifestDigest)`; **contract reopen authorised** (STORE/inference signatures may change); *"Reviewer authors the gate against the new types."* **Why builder-blocked:** re-typing `VerifyArtefact`'s public param and `Artefact.ManifestDigest` breaks EVERY green STORE gate + the `loadverify` injection at compile, and the certifying artefact is a *compile-negative* gate (asserting a compilation FAILS) — both are `gates/` edits the builder is forbidden to make. **Decisive constraint (builder-supplied, verified by execution):** `inference` imports `router`, so `router` cannot import `inference` (cycle) — the seam **stays** `func(name, pinnedDigest string) error`; the `LoadoutPin` type lives in `inference` and the conversion happens at the wiring boundary (`cmd/scd`, and the re-authored `loadverify` gate). **What I authored (gate-first, code NOT written):** (1) froze `type LoadoutPin string` / `type ManifestDigest string`, `Artefact.ManifestDigest ManifestDigest`, `VerifyArtefact(tag string, pin LoadoutPin)` above; (2) **G-STOREj** — builds two `//go:build storewitness` witness packages (`witness/correct`, `witness/miswire`) differing ONLY in the argument to `VerifyArtefact` and runs the real compiler: the correct wiring (a `LoadoutPin`) MUST build (anti-vacuous half), the mis-wire (`Resolve().ManifestDigest`) MUST NOT, and the failure MUST name **both** types (so an incidental build error cannot pass). This observes the EFFECT — the compiler's real verdict — the only non-proxy way to gate "the compiler refuses X"; a regex over the type decls would be the source-text proxy `docs/03` §4 forbids. Mechanism pre-validated on a scratch module (correct→exit 0; miswire→exit 1 naming `inf.ManifestDigest`/`inf.LoadoutPin`); untagged `./...` skips the witnesses. (3) **re-typed five frozen gates** — `helpers_test.go` fixture fields (`pin`→`ManifestDigest`, `loadoutPin`→`LoadoutPin`, +`inference` import), and the three ad-hoc local pins (`gstoreb` `wrong`, `gstoref` `emptyPin`, `gstorei` `evilPin`) wrapped in `inference.LoadoutPin(...)`. INTENT unchanged — pure type conversions the signature change forces, mirroring production's boundary conversion (same pattern as the F4 re-pointing, one level up, recorded reason per `docs/03` §6). (4) **re-authored the `loadverify` seam** — both `router.NewVerifying(..., store.VerifyArtefact)` sites now inject `func(name, pinnedDigest string) error { return store.VerifyArtefact(name, inference.LoadoutPin(pinnedDigest)) }`, the boundary wrapper (loadverify CONTRACT change log also updated). **Verified RED at HEAD** by execution: `go test -tags gate ./gates/STORE/` and `./gates/loadverify/` both fail to compile — *"undefined: inference.LoadoutPin / inference.ManifestDigest"* — the gate-first state; `go build ./...` stays clean (witnesses + gates excluded). **Builder owes (mechanical):** add the two types in `inference`, re-type `Artefact.ManifestDigest` + `VerifyArtefact`'s param, rewire the two `cmd/scd` production sites with the `inference.LoadoutPin(pin)` adapter; then STORE + loadverify GREEN and STORE `--apply-all` still RED. **Reviewer owes at re-acceptance:** G-STOREj's mutant (collapse the two types — e.g. `type ManifestDigest = LoadoutPin` alias — so the mis-wire compiles → RED), and re-verify the 9 existing STORE mutants still red against the re-typed surface (any pinned to the old `string` param get re-expressed then). **Residual (recorded, not chased):** `inference.LoadoutPin(x)` is an explicit conversion Go always permits, so a deliberate `VerifyArtefact(tag, inference.LoadoutPin(Resolve(tag).ManifestDigest))` still compiles and still fails closed at runtime — G-STOREj targets the *implicit natural* mis-wire (the operator's stated goal), and the explicit-conversion footgun is the strictly-smaller deliberate-act boundary, not eliminable without collapsing the two concepts. `REVIEW-23STORE-F5-gate.md`. |
| 2026-07-24 | **Unit REOPENED. G-STOREi added; mutant certified RED; unit DONE. `--apply-all gates/STORE` → 9/9 RED.** | `OPEN-FINDINGS.md` **24SEC-1** (MED, split-lane: builder fixed the code at `1d491f6`, reviewer owed the gate — operator flipped the lane to REVIEWER at `11b63a4`). The tag→manifest-path derivation had **no traversal defence**: `parseTag` split a tag with no `..` rejection and `filepath.Join` cleaned the traversal *after* the segments resolved, so `manifestPath("../../../../etc/hosts")` escaped the store root — arbitrary-file-read on the loopback API, with a `#nosec G304` that asserted "safe" when the property was merely "unreached." No STORE gate observed this. **Legitimate gate addition (audit-directed, gate-first against the finding + pre-fix state, NOT the fix):** G-STOREi (`TestGStoreI_TraversalTagFailsClosed`) plants a genuine, fully resolvable artefact **outside** the store root (manifest a sibling of the store, blobs under the store's own blobs dir so a resolver that reads the escaped manifest also finds the blobs and reports it available/verifiable) and asserts a `../../EVIL` tag **fails closed across every public method** — `Available`/`Open`/`Resolve`/`VerifyArtefact`, all of which reach the filesystem through the single `loadManifest`→`manifestPath` choke point. Both-half: a legitimate in-root tag still resolves, so a guard that refused *everything* cannot pass vacuously. **Anti-shaping proof is mechanical, not by reading the fix:** the gate is **RED at the parent `ff0ba27`** (verified by swapping in that commit's `ollama_store.go` — *"Available(\"../../EVIL\")==true — a traversal tag escaped the store root"*) and **GREEN at HEAD `1d491f6`** — a gate that fails the pre-fix code cannot have been shaped to accept it. Mutant `gstorei-revert-traversal-guard` reverts **both** defence-in-depth guards (`validateTag` call + post-`Join` containment check), restoring the pre-fix primitive; it reds by EFFECT (the escape reproduces), not by compile (signature unchanged, `validateTag` still defined so only its call site is removed, `strings`/`os`/`fmt` still used elsewhere — docs/04 #3). **Honest ceiling:** the two guards are defence-in-depth, so removing only ONE leaves the escape refused by the other — by design; no single-guard mutant reds the effect-level gate, so the certifying mutant reverts both (reproduces the finding). Tree restored clean, no stray temp-mutant commit. `REVIEW-24SEC-1.md`. |
| 2026-07-24 | **AUTHORISED (operator): reopen for `23STORE-F3` verify-wiring.** F5's distinct types have landed, so this is now standalone: wire the two-tier verification (`docs/01` §2.3 H1) — manifest binding is already continuous in `router.Serve`; add **blob-content verification once per `(tag, manifest-digest)`, cached for the process lifetime, re-verified on `superd` restart**, parallelised across blobs (~14 s serial across the provisioned set, measured). `VerifyArtefact` now takes a `LoadoutPin`, so the boundary conversion is the `cmd/scd`/`loadverify` adapter F5 established. | Operator authorised the contract reopen 2026-07-24. Reviewer owes the gate-first driver: a tampered blob (present, non-empty, wrong content) must make the load path fail closed on first use of that `(tag,digest)` — RED at HEAD (nothing verifies blob content today), a driver not a regression guard. Watch the `23STORE-F5` explicit-conversion footgun when wiring. |
