# REVIEW-STORE (acceptance) — the mutant pass on `gates/STORE`, + one gate added

Phase **A (acceptance)**: `gates/STORE` green (5/5), `mutants/` empty, builder returned at
`REPORT-STORE.md`. HEAD `c074634`. The gates were frozen and green, so reading
`services/inference/ollama_store.go` at this point cannot shape them — that is the whole point of
reading the implementation only now.

## What I did

Wrote five mutants into `gates/STORE/mutants/`, each a real, shippable defect that deletes exactly
what its gate guards (not something adjacent):

| Mutant | Defect reproduced | `.gate` |
|---|---|---|
| `gstorea-gguf-only-resolver` | **23STORE-F1 put back:** `loadManifest`'s layer loop regains a `mediaType != modelMediaType { continue }` filter ⇒ an MLX artefact resolves a set missing every tensor shard. | `TestGStoreA_MultiLayerArtefactResolves` |
| `gstoreb-ignore-manifest-pin` | `VerifyArtefact`'s manifest-digest check neutered (`false && …`) ⇒ any manifest whose blobs are intact verifies regardless of the pinned identity. | `TestGStoreB_ManifestIdentityIsVerified` |
| `gstorec-skip-blob-content-hash` | `verifyBlob`'s content comparison neutered ⇒ a tampered (present) blob verifies while the manifest digest still matches (docs/04 #7 at the blob layer; Merkle completeness defeated). | `TestGStoreC_EveryNamedBlobIsVerified` |
| `gstored-hash-inside-available` | `Available`'s cheap `os.Stat` presence check replaced with the full `verifyBlob` content hash ⇒ a full-artefact hash on every routing decision (the §2.3-forbidden trap). | `TestGStoreD_AvailableIsCheap` |
| `gstoree-available-skips-presence` | `Available`'s presence check neutered ⇒ a manifest naming an **absent** shard reads as loadable (docs/04 #6, partial artefact). | `TestGStoreE_FailsClosed` |

**The pass, verbatim (`sh scripts/mutants.sh --apply-all gates/STORE`):**

```
  gstorea-gguf-only-resolver.sh: RED  (gate TestGStoreA_MultiLayerArtefactResolves caught it, -tags 'gate')
  gstoreb-ignore-manifest-pin.sh: RED  (gate TestGStoreB_ManifestIdentityIsVerified caught it, -tags 'gate')
  gstorec-skip-blob-content-hash.sh: RED  (gate TestGStoreC_EveryNamedBlobIsVerified caught it, -tags 'gate')
  gstored-hash-inside-available.sh: RED  (gate TestGStoreD_AvailableIsCheap caught it, -tags 'gate')
  gstoree-available-skips-presence.sh: RED  (gate TestGStoreE_FailsClosed caught it, -tags 'gate')
MUTANT PASS: every recorded mutant made its gate RED.
```

Tree restored clean afterwards (`git status --porcelain services/inference/ollama_store.go` → empty);
`gates/STORE` back to green; **A03 unchanged = 12** (`Resolve`/`VerifyArtefact` are methods,
`Artefact`/`BlobRef` are types — invisible to A03's package-func scan, the known method blind spot; the
new surface is exercised only by the `//go:build gate` gate until L1.1 wires a production caller).

**G-STOREa..e are certified.** But the unit is **NOT done** — see the added gate.

## One gate added at acceptance — G-STOREf (docs/03-METHOD §4)

§4 permits adding a gate at acceptance only when acceptance itself exposes a hole in the protocol/
contract. It did. The builder's third HOLE (below) pointed at it; I **observed the effect** rather than
reason about it — a throwaway probe on the frozen resolver:

```
Resolve err=<nil>  ManifestDigest=sha256:bafeb…  #blobs=0
Available(ghost:latest) = true
VerifyArtefact(empty, its-own-pin) = <nil>
```

A valid-JSON manifest that names **zero blobs** (`{"schemaVersion":2}`) reads as **available and
verified**. That is **docs/04 #6 verbatim** — "verifying an empty/partial artefact returns true" — a
weightless model reading as loadable, and it is reachable without trusting provisioning: a partial
manifest write (interrupted provisioning) or `json.Unmarshal`'s silent zero-value over a schema drift
both yield a zero-blob parse with **no error**. `Available` has no loadout pin, so this always bites.

The hole is in **this CONTRACT's own wording**, which I authored: *"`Available` is true iff the manifest
parses AND every blob it names is present"* is vacuously satisfied by an empty blob set. None of
G-STOREa..e see it — they all use non-empty fixtures and only assert the *genuine* artefact resolves.

`gates/STORE/gstoref_empty_artefact_test.go` gates the effect: a zero-blob manifest ⇒ `Available==false`
**and** `VerifyArtefact != nil` (pinned to its own digest, isolating the vacuous-verify from the pin
check), with a both-half assertion that a genuine one-blob GGUF stays available and verifies. It is
**format-agnostic on purpose** — it asks only that a loadable artefact name **≥1 blob**, never *which*
layer is the weights; asking that would reintroduce the mediaType branch 23STORE-F1 exists to kill and
break the one-path invariant `gates/L1.3` G1.3e depends on. Confirmed **RED against the frozen resolver**
(A..E still green). Recorded in `gates/STORE/CONTRACT.md` change log.

Builder owes: fail-closed-on-zero-blobs in `Available` and `VerifyArtefact` (a `len(blobs)==0` guard is
the natural shape, but the implementation is the builder's). Then I write G-STOREf's mutant and the unit
is done.

## The builder's `## HOLES` — each resolved or deferred

1. **Composition with L1.1 — routed back, not resolved.** Correct, and correctly *not* reworked. The
   CONTRACT (§"Composition with L1.1") explicitly routes how `VerifyArtefact` composes with
   `Router.Serve` back to a builder/operator decision; this gate fixes only the `services/inference`
   effect. `Resolve`/`VerifyArtefact` having no production caller yet is honest absence, and is why A03
   stays 12. **Deferred — a LIVE/L1.1-composition lane, not this unit's work.** No action.
2. **MEASURED question (~21 GB hash per swap) — deferred, not pre-decided.** Correct. The CONTRACT
   deliberately uses small fixtures (correctness, no perf bound); if real-artefact hashing breaks the §1
   hot-swap budget it **reopens** §2.3 *with the measurement*, it does not license a quieter resolver. No
   measurement is mine to make here. **Deferred with the recorded revival condition.** No action.
3. **`Available` vacuously true over a blobless manifest — ACTIONED.** This is the one I turned into
   G-STOREf above. The builder was right to flag it and right **not** to fix it unilaterally against a
   frozen semantic (`docs/03-METHOD §6`: the builder never edits `gates/`, and a cheapest-green `len>0`
   guard would have foreclosed the reviewer's framing). Routing it to the reviewer was exactly correct.

## What the builder was right about

- **The composition seam and the MEASURED budget** — both correctly identified and correctly routed back
  rather than pre-decided or faked. No MLX serving path was invented; no measurement was fabricated.
- **The blobless-manifest hole** — flagged precisely, with the right restraint (not fixed unilaterally).
  That channel is load-bearing: it is the only reason G-STOREf exists rather than shipping as a silent
  docs/04 #6 gap. Honoured.
- **A03 stays 12, not up** — the builder predicted the method/type blind spot exactly; verified.
- **The one-path framing is implementable with no engine/format branch** — confirmed by reading
  `VerifyArtefact`/`loadManifest`: GGUF's single model layer is genuinely the degenerate case of the same
  loop, no branch decides *whether* or *which* blobs to verify.

## My own errors / notes

- **The CONTRACT wording I authored had the vacuous-truth blind spot** (Available "true iff … every blob
  present" reads as true over zero blobs). The builder caught it; I own it. G-STOREf and the change-log
  entry are the correction. This is the recurring reviewer failure mode — a check whose literal reading
  cannot see the empty case — caught only because the builder flagged it and I *ran a probe* instead of
  trusting the wording.
- No error in the five mutants: all five bit their gate first-try, tree restored clean, no adjacent-target
  drift.

## Status

- **G-STOREa..e: DONE** (mutant-certified RED, 5/5).
- **G-STOREf: RED, handed to the builder.** The unit is not done until the resolver fails closed on a
  zero-blob artefact and G-STOREf's mutant is written at its acceptance.
- `OPEN-FINDINGS.md` **23STORE-F1** remains **OPEN** (I do not set Status — Dave does); the resolver now
  resolves MLX correctly, but the L1.1 composition residual and now the empty-artefact fix are outstanding.
