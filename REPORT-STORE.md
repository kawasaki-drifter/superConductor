# REPORT-STORE — artefact resolver extended (manifest + every blob it names)

Builder pass on `gates/STORE` (reviewer-authored, frozen, RED-by-non-compile). Acting on the handoff in
`REVIEW-STORE.md`: extend `OllamaStore` per `gates/STORE/CONTRACT.md`. OPEN-FINDINGS **23STORE-F1** (HIGH),
decision `docs/01` §2.3 [DECISION 2026-07-23].

## What I built

`services/inference/ollama_store.go` — extended `OllamaStore` to the frozen surface, **one verification path,
no branch on engine or mediaType**:

- **`Artefact{ManifestDigest string, Blobs []BlobRef}`** and **`BlobRef{Digest string}`** — the resolved
  identity: the manifest file's own digest plus the complete content-addressed blob set.
- **`loadManifest(tag)`** (new internal helper) — reads the manifest file's raw bytes and collects **every**
  blob it names: the config blob (when it has a digest) then **every** `layers[]` entry, in manifest order.
  Format-agnostic — nothing decides which mediaType "counts". This is where 23STORE-F1 dies: an MLX manifest
  (0 `image.model`, K `image.tensor`) yields K+1 blobs, not zero.
- **`Resolve(tag) (Artefact, error)`** — CHEAP: parses via `loadManifest`, hashes the **manifest bytes only**
  for `ManifestDigest`, records the blob set. Does not hash blob contents. Fails closed on absent/unparseable
  manifest.
- **`VerifyArtefact(tag, pinnedManifestDigest) error`** — the LOAD-TIME act. Returns nil iff (1) the manifest
  file's bytes hash to the pin **and** (2) **every** named blob is present and hashes to its stated digest.
  Both, or fail closed. GGUF's single model layer is the degenerate case of the same loop — no format branch.
- **`Available(tag) bool`** — SEMANTICS CHANGED (frozen in CONTRACT): true iff the manifest parses **and every
  named blob is present on disk**. Presence/parse only — **never** a content hash (that would put a full
  artefact hash on every routing decision). No longer requires an `image.model` layer — that requirement *was*
  23STORE-F1.

**Left UNCHANGED:** `Open`/`resolveModelBlob` — the router's single-model-layer seam (`router.Serve` hashes
one stream against `Entry.Digest`). That is the GGUF degenerate case and the L1.1 composition hole (below); I
did not rework a frozen unit, and did not fake an MLX serving path.

## Gates' state

`gates/STORE` — **GREEN, 5/5**:

```
$ go build ./...                              # clean
$ go test -tags gate ./gates/STORE/           # ok   superconductor/gates/STORE  0.381s
$ go test ./services/inference/               # ok   (non-gate; my tests)
$ go test ./...                               # all ok / no-test-files; nothing regressed
$ go vet -tags gate ./gates/L1.3/             # clean (L1.3 also imports inference — unaffected)
$ go vet -tags livegate ./gates/L1.3/         # clean
$ go test -tags gate ./gates/antipattern/ -run A03 -count=1   # A03 RED=12, UNCHANGED
```

**A03 stays 12** (not up): `Resolve`/`VerifyArtefact` are methods and `Artefact`/`BlobRef` are types — both
invisible to A03's package-level-func scan (the known method blind-spot). So the new surface does **not** join
the dead-export ledger; it is exercised only by the deterministic `//go:build gate` gate until L1.1 composition
wires a production caller.

**I cannot declare this done.** Owed next (reviewer): write `gates/STORE/mutants/gstore{a..e}-*.{sh,gate}`
against this resolver and run `sh scripts/mutants.sh --apply-all gates/STORE`.

## My non-gate test change (mine, does not count)

`ollama_store_test.go` `writeModel` now also writes the `params` layer's blob (`sha256-deadbeef`). Under the
old `Available` (resolve-model-layer + stat) a phantom params blob was fine; under the frozen new semantics
(**every** named blob present) an absent params blob correctly flips `Available` to false, so the fixture had
to name only present blobs. Its bytes need not hash to the stated digest — `Available` is presence/parse only.
`TestOllamaStore_FailsClosedOnMissing` still passes: its params-only manifest names an absent `sha256-x` blob
→ `Available==false`, as intended.

## HOLES

- **Composition with L1.1 — routed back, NOT resolved here.** `router.Serve` hashes the single stream
  `open(name)` returns against `Entry.Digest` — the degenerate GGUF shape (one weights blob). Under
  §2.3-generalised the pinned digest is the **manifest** digest and the artefact is a blob **set**, so a
  single-stream hash cannot express the MLX case. Wiring `VerifyArtefact` into the load/serve path (loadout pin
  becomes the manifest digest; the router's single-blob path stays the GGUF degenerate case) is a
  builder/operator decision the reviewer explicitly routed back (`CONTRACT.md` §"Composition with L1.1"). I did
  **not** reopen or rework L1.1, and did not wire it — so `Resolve`/`VerifyArtefact` have no production caller
  yet. That is honest absence, not a stub.
- **MEASURED question, deferred (not pre-decided).** `docs/01` §2.3: full verification hashes the whole
  artefact (~21 GB NVFP4) on each swap. Whether that fits the §1 hot-swap budget is a `[MEASURED]` question the
  gate deliberately does not answer (small fixtures = correctness only, no perf bound). If real-artefact hashing
  breaks the budget, that **reopens** §2.3 *with the measurement* — it does not license a quieter resolver. Not
  addressed here; no measurement performed.
- **`Available` over a parseable-but-blobless manifest** (e.g. `{}` or empty `layers`, no config) returns true
  vacuously — the loop over zero named blobs is trivially satisfied. I kept the CONTRACT's literal definition
  ("the manifest parses and every blob it names is present") rather than inventing a `len(blobs)>0` guard. No
  gate exercises this, and provisioning never writes such a manifest; flagging in case the reviewer wants it
  tightened. **Not** a fix I made unilaterally to a frozen semantic.

## Anything in GATES.md / CONTRACT.md I think is wrong

Nothing. The contract's one-path framing (GGUF as the degenerate one-layer case) is exactly implementable with
no engine/format branch, and the `Available`-vs-`VerifyArtefact` split (presence/parse vs content hash) is
clean. The composition hole is correctly identified and correctly routed back rather than pre-decided.
