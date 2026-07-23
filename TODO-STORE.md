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

## Plan
1. [x] Add `Artefact`/`BlobRef` types + `crypto/sha256`,`encoding/hex` imports.
2. [x] `loadManifest(tag) (raw []byte, blobs []BlobRef, err error)` — read+parse, collect config(if digest!="")+layers.
3. [x] `Resolve`, `VerifyArtefact`, `verifyBlob`, shared `blobPath`.
4. [x] Rewrite `Available` to new presence-of-every-blob semantics.
5. [x] Keep `Open`/`resolveModelBlob` UNCHANGED — router's single-model-layer GGUF seam (L1.1 composition hole, routed back).
6. [x] Fix my non-gate test `TestOllamaStore_ResolvesModelLayerBlob`: write the `params` blob so strict Available is satisfied.
7. [ ] `go test -tags gate ./gates/STORE/` GREEN; `go test ./services/inference/` GREEN; `go build ./...`.

## HOLES
- Composition with L1.1 (`Router.Serve` hashes the single stream `open()` returns against `Entry.Digest`) —
  a builder/operator decision, NOT resolved here (CONTRACT §"Composition with L1.1"). Router single-blob path
  stays the GGUF degenerate case; MLX load-time verification would call `VerifyArtefact`. Left unbuilt/ungated.
- MEASURED question (CONTRACT §"Left to the builder's measurement"): hashing ~21GB NVFP4 per swap vs §1 budget.
  Gate uses small fixtures = correctness only, no perf bound. Not pre-decided; deferred.
