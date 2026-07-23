# TODO-STORE — artefact resolver: manifest + every blob it names

Gate: `gates/STORE` (frozen, reviewer-authored, RED-by-non-compile). Contract: `gates/STORE/CONTRACT.md`.
Finding: OPEN-FINDINGS 23STORE-F1 (HIGH). Decision: docs/01 §2.3 [DECISION 2026-07-23].

## The gap (measured)
`OllamaStore.resolveModelBlob` matches a SINGLE `image.model` layer (GGUF). MLX/NVFP4 shards weights across
many `image.tensor` layers → `Available()==false` → router silently never selects MLX (the 0.30 default
Apple-Silicon engine). §2.3 generalises: the artefact is the MANIFEST + every blob it names; GGUF is the
degenerate one-layer case. ONE verification path, no branch on engine/format.

## Frozen surface to expose (CONTRACT §"The frozen surface")
- [x] `Artefact{ManifestDigest string, Blobs []BlobRef}`
- [x] `BlobRef{Digest string}` (may carry more; Digest is the read field)
- [x] `Resolve(tag) (Artefact, error)` — CHEAP: parse manifest, record named blobs, hash MANIFEST bytes only. Fail closed on absent/unparseable manifest.
- [x] `VerifyArtefact(tag, pinnedManifestDigest) error` — nil iff (1) manifest file bytes hash to the pin AND (2) every named blob present AND hashes to its stated digest. One path. Else fail closed.
- [x] `Available(tag) bool` — SEMANTICS CHANGE: true iff manifest parses AND every named blob present on disk. Presence/parse only, NEVER a content hash. No `image.model` requirement.

## Blob set = config blob + every layers[] entry (CONTRACT §2.3 quote). Format-agnostic.

## Plan (round 1 — accepted 6/6)
1. [x] `Artefact`/`BlobRef` types; `loadManifest`; `Resolve`/`VerifyArtefact`/`verifyBlob`; new `Available`.
2. [x] Round 1 LEFT `Open`/`resolveModelBlob` UNCHANGED — **THAT was the F2 defect** (below).

## REOPENED — 23STORE-F1 ADDENDUM F2 (G-STOREg, RED at HEAD ad4c16b)
The Available/Open SPLIT-BRAIN: `Available` generalised to manifest+every-blob, but `Open` still resolved
the single `image.model` layer via `resolveModelBlob`. MLX reads `Available==true` while `Open` hard-fails
"lists no image.model layer" → router selects an unservable artefact. G-STOREa..f never call `Open`.

### Composition decision (CONTRACT §"Composition with L1.1" defensible reading + finding step 2 "pin the manifest digest")
`Open` returns the **manifest FILE bytes** — the artefact identity, a Merkle root over every blob digest —
via the SAME `loadManifest` (ONE resolver, no image.model/mediaType branch). Frozen `Router.Serve`
UNTOUCHED: still hashes `open()`'s single stream vs `Entry.Digest`; that stream is now the manifest, so
`Entry.Digest` becomes the **manifest digest** (re-pinned in provisioning). Anti-swap holds (`ollama cp`
rewrites the manifest → different bytes/digest → refuse), CHEAP (KB not 21 GB — closes §2.3 [MEASURED] for
Serve), format-agnostic (GGUF & MLX one path). Whatever is Available is Openable.

### Plan (round 2 — DONE)
1. [x] `Open` → manifest bytes via `loadManifest` (`io.NopCloser(bytes.NewReader(raw))`); add `bytes` import.
2. [x] **Retire** `resolveModelBlob` + `modelMediaType` (finding: "do not leave two resolvers").
3. [x] Re-pin: `scripts/provision-loadout.sh` emits sha256 of the manifest FILE bytes (bare hex);
   `loadout.go` `Digest` doc → manifest digest. Keeps LIVE Serve coherent.
4. [x] Update builder tests (`ollama_store_test.go`) to the new composition.
5. [x] `go test -tags gate -run 'TestGStore[A-G]' ./gates/STORE/` GREEN (A-F frozen still green); inference GREEN; build clean.
6. [ ] COMMIT (round-1 memory: a reviewer pass reverted my dirty tree once — commit at green). Then REPORT + hand back for reviewer G-STOREg mutant (`gstoreg-open-still-gguf-only`, 7/7 RED).

## HOLES
- **Load-time `VerifyArtefact` still has no production caller** — the "Serve/load calls VerifyArtefact" half.
  The loadout now carries the manifest digest, so the provider load path COULD call
  `VerifyArtefact(tag, manifestDigest)` to Merkle-check every blob (the anti-CORRUPTION half Serve's cheap
  manifest-hash does NOT cover). Distinct integration, not compelled by G-STOREg; routed back.
- **Frozen L1.3 gate prose now stale**: `gates/L1.3/g13_live_serving_test.go` preflight text says the pin
  "is the model-layer blob's sha256" — now the manifest digest. Gate LOGIC still passes under manifest-digest
  pinning (boot/serve/swap-refuse all hold, verified by reasoning not live), but the FROZEN operator
  instruction contradicts the new pin. Can't edit a frozen gate — reviewer owes a prose update (docs/06 §3).
- MEASURED question for **VerifyArtefact** (load-time): hashing ~21 GB NVFP4 per load vs §1 budget. Small
  fixtures = correctness only. Deferred (CONTRACT §"Left to the builder's measurement").
