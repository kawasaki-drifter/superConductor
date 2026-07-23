# REVIEW — STORE F2 acceptance: the Available⇒Open reachability seam, mutant-certified

**Phase: ACCEPTANCE (§3) + a broken-mutant fix (§2 B).** HEAD at start `0bae46a`. The builder wired `Open`
through the shared `loadManifest` (F2, `2cd0817`), G-STOREg went green, and `gates/STORE/mutants/` had no
mutant for it. I owed the G-STOREg mutant. Running the pass also surfaced a mutant the F2 rewire had broken.

## What I did

**1. Fixed the broken `gstorea` mutant (Phase B).** `--apply-all gates/STORE` failed on the FIRST mutant:

```
gstorea: expected 2 mediaType filters after mutation, found 1 — mutation did not apply
  gstorea-gguf-only-resolver.sh: FAILED TO APPLY — the mutation did not take.
```

The F2 rewire legitimately **retired `resolveModelBlob`/`modelMediaType`**. The frozen `gstorea` mutant
referenced the `modelMediaType` constant and its self-check expected TWO filter sites (one in
`resolveModelBlob`). With both retired, the mutation neither applied nor would have compiled. I re-expressed
it against the literal `"application/vnd.ollama.image.model"` mediaType string. **Intent unchanged** —
reintroduce the single-model-layer filter in the shared `loadManifest` layers loop, the exact 23STORE-F1
HIGH defect (an MLX artefact resolves to a set missing every tensor shard). Not a weakening: same measured
defect, spelled against the source the F2 change left in place. Recorded in `gates/STORE/CONTRACT.md`.

**2. Wrote the owed G-STOREg mutant (Phase A).** `gstoreg-open-still-gguf-only.sh` re-inserts into `Open`
the "must have an `image.model` layer" guard, so an MLX manifest (no `image.model` layer) fails `Open` while
`Available` — untouched — still reports true: the F2 Available/Open **split-brain, verbatim**. A realistic
ship-able regression (someone "restoring" the old weights-layer requirement to `Open`). It is **surgical by
design** — an INSERTION before `Open`'s existing `return io.NopCloser(bytes.NewReader(raw))`, not a body
rewrite — so `bytes`/`io` stay used and the mutant reds because **G-STOREg observes the effect (MLX `Open`
fails)**, not because the package fails to compile (docs/04 #3: a compile-red mutant proves nothing about the
gate). Confirmed it deletes exactly what G-STOREg guards and nothing adjacent: G-STOREa..f stayed GREEN under
it; only `TestGStoreG_AvailableImpliesOpenable` red.

**3. Corrected stale prose in the frozen `gates/L1.3` gate (builder HOLE 2).** `preflight`'s missing-loadout
message still described the loadout pin as "the REAL weights blob … it finds the model-layer blob for the tag
and records its sha256." The §2.3 DECISION moved the pin to the MANIFEST FILE digest and the builder re-pinned
`provision-loadout.sh` accordingly — so an operator following this frozen instruction verbatim would generate a
model-blob-digest loadout and Serve would refuse the genuine model. Prose-only correction (no assertion
touched; `go vet -tags 'gate livegate'` clean). Recorded in `gates/L1.3/CONTRACT.md` per docs/06 §3.

## The `--apply-all` result — verbatim

```
  gstorea-gguf-only-resolver.sh: RED  (gate TestGStoreA_MultiLayerArtefactResolves caught it, -tags 'gate')
  gstoreb-ignore-manifest-pin.sh: RED  (gate TestGStoreB_ManifestIdentityIsVerified caught it, -tags 'gate')
  gstorec-skip-blob-content-hash.sh: RED  (gate TestGStoreC_EveryNamedBlobIsVerified caught it, -tags 'gate')
  gstored-hash-inside-available.sh: RED  (gate TestGStoreD_AvailableIsCheap caught it, -tags 'gate')
  gstoree-available-skips-presence.sh: RED  (gate TestGStoreE_FailsClosed caught it, -tags 'gate')
  gstoref-blobless-manifest-loads.sh: RED  (gate TestGStoreF_EmptyArtefactFailsClosed caught it, -tags 'gate')
  gstoreg-open-still-gguf-only.sh: RED  (gate TestGStoreG_AvailableImpliesOpenable caught it, -tags 'gate')
MUTANT PASS: every recorded mutant made its gate RED.
```

**7/7 RED.** `go build ./...` clean. Full gate suite (`-tags gate -p 1 -count=1 ./gates/...`) only **A03 RED
= 12**, the intended governance ledger, **unchanged** (F2 added no exported symbol and retired only unexported
ones). **`gates/STORE` is DONE.**

## The builder's HOLES

1. **`VerifyArtefact` still has no production caller (load-time Merkle pass).** DEFERRED, correct. G-STOREg
   observes only `Open` reachability, not corruption-at-load; wiring `VerifyArtefact(tag, manifestDigest)` into
   the provider load path is a distinct integration the reachability gate does not compel. Note the A03 ledger
   does **not** flag this: `VerifyArtefact` is a METHOD, and A03 scans only package-level funcs (`fn.Recv==nil`)
   — the known method blind spot. So the hole is real and A03-invisible; it will not surface as an A03 RED when
   wired. Left builder-owned, not gated now — the anti-corruption seam is a separate unit.

2. **Frozen L1.3 preflight prose stale.** RESOLVED — I made the prose-only correction (item 3 above). The
   builder correctly did NOT edit a frozen gate himself and flagged it instead. Right call, honoured.

3. **`[MEASURED]` for `VerifyArtefact` (whole-artefact hash on each load vs the §1 hot-swap budget).** DEFERRED,
   correct — the gate's small fixtures assert correctness, never a perf bound, and nothing pre-decides it.

## What the builder was right about

- **The single manifest-identity path was the right composition.** He chose the manifest-bytes stream (the
  cheap, §2.3-aligned "pin the manifest digest" reading) and G-STOREg — by design — did not dictate it.
  GGUF and MLX now flow through one rule, GGUF the degenerate case. Sound, and anti-swap-preserving.
- **Retiring `resolveModelBlob`/`modelMediaType` rather than leaving two resolvers** was the finding's step 2
  verbatim. It is also what broke my `gstorea` mutant — the right outcome exposing a stale exam artefact, not
  a defect. Flagging HOLE 2 instead of editing a frozen gate was exactly the discipline.
- **`-count=1` is load-bearing** (his note): a boot/file-driven gate is invisible to `go test`'s cache. Real.

## My own errors, named

- **The `gstorea` mutant was mine and the F2 rewire broke it** — it hard-coded a retired identifier and a
  two-site count that only held against the pre-F2 source. A mutant pinned to an implementation detail
  (`modelMediaType`, "appears twice") rather than to the *defect it reproduces* is brittle by construction;
  re-expressing it against the mediaType string it actually reintroduces is the more durable form. Caught only
  because I executed the pass rather than trusting the prior "6/6 RED" record.

## Next

Frontier check deferred to the builder's next pass. STORE is the last OPEN row I can act on; 23STORE-F1 F2's
step (3) (re-measure) is now discharged mechanically. Remaining OPEN-FINDINGS rows are operator/LIVE-lane
(23META-M1 operator residual). No unbuilt gated deterministic unit is mine to pre-register here.
