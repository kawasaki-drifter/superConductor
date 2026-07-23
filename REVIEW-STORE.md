# REVIEW-STORE — gate the artefact resolver (OPEN-FINDINGS 23STORE-F1)

**Phase C (gate the next unit).** Acting on the single `OPEN` row in `OPEN-FINDINGS.md`: **23STORE-F1**
(HIGH), whose decision (`docs/01` §2.3, DECISION 2026-07-23) explicitly tasks the reviewer: *"Reviewer authors
the gate against that wording; builder extends the resolver to return a blob set plus manifest identity."* This
is the reviewer's half. The builder builds next; acceptance (the mutant pass) follows.

## What I did

Authored a new, frozen gate unit **`gates/STORE`** for `services/inference`'s Ollama artefact resolver:

- **`gates/STORE/CONTRACT.md`** — froze the surface the builder must expose: `Artefact{ManifestDigest,
  Blobs []BlobRef{Digest}}`, `(*OllamaStore).Resolve(tag) (Artefact, error)`,
  `(*OllamaStore).VerifyArtefact(tag, pinnedManifestDigest) error`, and the changed (frozen) semantics of the
  existing `Available(tag) bool` (presence/parse of **every named blob**, no `image.model` requirement, **no
  content hash**). Signatures owned by the reviewer so the gate cannot learn the extension's shape.
- **Five effect gates** (`//go:build gate`, deterministic — they build a real on-disk Ollama-layout store,
  GGUF **and** MLX/NVFP4, and need no Ollama and no real weights):

  | Gate | EFFECT it observes |
  |---|---|
  | G-STOREa | MLX manifest (0 `image.model`, 5 `image.tensor` shards) is `Available` and `Resolve` returns a blob **set** naming every shard + the manifest identity. **The measured 23STORE-F1 bug.** Both-half: genuine GGUF resolves its one layer. |
  | G-STOREb | Genuine artefact verifies under its true pinned manifest digest; a **wrong** pin **fails closed** (GGUF + MLX). |
  | G-STOREc | Corrupt one blob (a **middle** MLX tensor shard; the GGUF model blob) with the manifest untouched ⇒ `VerifyArtefact` fails. Merkle **completeness** — every named blob is checked, one path, no format branch skips the shards. |
  | G-STOREd | A present-but-**corrupt** blob keeps `Available==true` while `VerifyArtefact` fails — `Available` is presence/parse only, never a content hash (§2.3 implementation constraint). |
  | G-STOREe | A **missing** named shard and an **unparseable** manifest both ⇒ `Available==false` **and** `VerifyArtefact != nil`. `docs/04` #6 at the artefact layer. |

### The `--apply-all` result

**Not applicable yet — this is pre-registration, not acceptance.** There is no implementation to mutate, so no
mutants exist (per `docs/03` §3 / §4, the reviewer writes mutants *at acceptance, against the now-existing
implementation*). What I verified instead, mechanically:

```
$ go vet -tags gate ./gates/STORE/
vet: gates/STORE/gstorea_multilayer_test.go:16:30: undefined: inference.Artefact
$ go vet -tags gate ./gates/...      # filtered for non-STORE breakage
(clean — only gates/STORE fails, by non-compile on the not-yet-built symbols)
```

The gate is **RED by non-compile** — it references `inference.Artefact` / `Resolve` / `VerifyArtefact`, which
do not exist yet. Per the contract discipline (as with L1.1 and gates/compute), *"they will not compile until
the builder builds — that is correct."* The existing-surface calls (`NewOllamaStore`, `Available`) type-check;
only the four new symbols are undefined, so when the builder adds exactly them the gate compiles and the
assertions become the red driver. `just test` (tag-less) is unaffected: `gates/STORE` is build-excluded there,
identical to the already-present gate-only dirs.

## The builder's HOLES — resolved / deferred

The newest builder word is `REPORT-frontier-dry-post-21F1.md` (frontier dry; no STORE unit was in flight). The
relevant prior builder output is the **L1.3 audit handback**: the L1.3 CONTRACT change log (last row) and
`REPORT-frontier-dry-post-l13-audit.md` both flagged this exact gap —

> *"`inference.OllamaStore.resolveModelBlob` … hardcode the gguf `application/vnd.ollama.image.model`
> mediaType; an nvfp4 model … resolves to no blob → `Available==false` … The mlx SERVING path does not exist
> yet … the claim is aspirational until the store resolves an mlx weights layer."*

**Resolved by this gate.** The gap that the builder correctly declined to fake is now a frozen, effect-observing
gate with the operator's §2.3 decision behind it. The builder builds against `gates/STORE/CONTRACT.md`; the mlx
resolution is no longer "aspirational" but gated.

## What the builder was right about

**The builder was right to keep this ungated and route it back rather than green it.** Twice — in the L1.3
audit handback and the post-audit frontier-dry report — the builder identified the GGUF-only resolver as a real
gap, refused to invent an MLX serving path to make a claim true, and logged it as a hole for the operator/
reviewer instead of a cheapest-green fix. That is exactly the discipline the loop depends on: the finding then
surfaced as an audit (23STORE-F1), the operator decided §2.3, and only now — with the decision recorded — does
the gate get authored. The builder's restraint is why there was a clean decision to gate against.

## My own errors, named

- **`hasDigest` type mismatch (caught before commit).** I first wrote the helper over
  `[]struct{ Digest string }`, which cannot unify with the real `inference.BlobRef` slice — it would have
  forced the gate to fabricate an anonymous-struct copy or failed to compile for the *wrong* reason (my bug,
  not the missing symbol). Fixed it to take `[]string` and project `Artefact.Blobs` → digests inside the gate,
  so the only compile failure is the honest "resolver not built yet." A gate that reds for a reviewer typo
  instead of the real cause is the false-red twin of the false-green this regime exists to prevent.

## Not touched

- **`OPEN-FINDINGS.md` Status** — left `OPEN`. Dave owns Status; the reviewer acts on `OPEN`, it does not
  clear it. The row clears when the builder builds and I accept via the mutant pass.
- **`services/inference` implementation** — not read (only exported signatures + the `modelMediaType` const),
  not written. The GGUF-only body is precisely the shape the gate must not learn.
- **`gates/L1.1`** — not reopened. The composition of `VerifyArtefact` with L1.1's single-blob `Router.Serve`
  is a recorded **hole** in `gates/STORE/CONTRACT.md` ("Composition with L1.1"), routed to the builder with
  the most-defensible reading stated — not resolved by me, and not by reworking a frozen unit.

## Handoff

Builder: extend `OllamaStore` per `gates/STORE/CONTRACT.md` (blob-set + manifest identity `Resolve`; load-time
`VerifyArtefact`; `Available` = presence/parse of every named blob). Then reviewer returns for acceptance:
write `gates/STORE/mutants/gstore{a..e}-*.{sh,gate}` against the built resolver and run
`sh scripts/mutants.sh --apply-all gates/STORE`. Measurement owed there (not pre-decided): whether hashing the
~21 GB NVFP4 artefact per swap fits the §1 budget — if not, that reopens §2.3 *with the measurement*.
