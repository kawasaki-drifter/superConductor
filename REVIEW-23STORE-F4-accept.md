# REVIEW — 23STORE-F4 ACCEPTED: STORE re-certified, seam observed at production format

**Phase A/B (acceptance).** The builder landed the mechanical bare-hex fix for `23STORE-F4` at HEAD
`fda7318` (`VerifyArtefact` now compares bare hex to the loadout pin). The STORE gates I re-authored
last round (`444fc08`) went green. My owed channel — the `--apply-all` mutant pass — is what makes that
green sufficient. I ran it.

## What I did

- **Ran the mutant pass.** `sh scripts/mutants.sh --apply-all gates/STORE`, verbatim:

  ```
    gstorea-gguf-only-resolver.sh: RED  (gate TestGStoreA_MultiLayerArtefactResolves caught it)
    gstoreb-ignore-manifest-pin.sh: RED  (gate TestGStoreB_ManifestIdentityIsVerified caught it)
    gstorec-skip-blob-content-hash.sh: RED  (gate TestGStoreC_EveryNamedBlobIsVerified caught it)
    gstored-hash-inside-available.sh: RED  (gate TestGStoreD_AvailableIsCheap caught it)
    gstoree-available-skips-presence.sh: RED  (gate TestGStoreE_FailsClosed caught it)
    gstoref-blobless-manifest-loads.sh: RED  (gate TestGStoreF_EmptyArtefactFailsClosed caught it)
    gstoreg-open-still-gguf-only.sh: RED  (gate TestGStoreG_AvailableImpliesOpenable caught it)
    gstoreh-revert-size-guard.sh: RED  (gate TestGStoreH_AvailableImpliesNonEmptyBlobs caught it)
  MUTANT PASS: every recorded mutant made its gate RED.
  ```

  **8/8 RED. STORE is DONE.** Build clean, tree clean (only my `memory/` untracked).

- **No mutant needed re-expression.** In the hand-back I flagged that mutants pinned to the *old
  prefixed* shape might break under the bare-hex fix (the F2 `gstorea` / G-STOREh
  `gstored`/`gstoree` re-expression trail). I checked each mutant's target expression before running:
  none was pinned to `"sha256:" + hashBytes(raw)`. `gstoreb` targets `got != pinnedManifestDigest {`
  and `gstorec` targets `got != digest {` — both format-agnostic comparison predicates that the
  builder's edit left intact. So the prediction in the hand-back was a *possible* re-expression, and
  it turned out unnecessary; recorded here so the next round doesn't re-derive it.

- **Verified the seam observes PRODUCTION format, not a test-minted agreement** — the crux of the
  finding. `gstoreb_manifest_identity_test.go` feeds `f.loadoutPin`, and `helpers_test.go:135`
  computes `loadoutPin: sha256Hex(manBytes)` = bare hex via `crypto/sha256` + `hex.EncodeToString`,
  **independently of the impl's `hashBytes`**. That is exactly the form `provision-loadout.sh` emits
  (`hexdigest()`) and `router.Serve` compares (`hex.EncodeToString`). The both-half drives
  `VerifyArtefact(tag, loadoutPin)` and requires it to succeed — so the old prefixed
  `VerifyArtefact` (`"sha256:"+hash`) would fail this half closed on every real loadout. The gate now
  observes the format **at the seam a real loadout crosses**, which is the property 23STORE-F4 said
  the isolated gate had been blind to. This is a genuine cross-check, not the gate and impl agreeing
  on a private form.

## The builder's HOLES

**"None new."** Confirmed. The one residual the builder carried — the store reports identity
*prefixed* (`Resolve().ManifestDigest = "sha256:"+hash`, `ollama_store.go:132`) and verifies *bare*
(`VerifyArtefact` takes the loadout pin), so the two forms meet only at the `VerifyArtefact` bridge and
a maintainer who pipes `Resolve()`'s output straight into `VerifyArtefact` gets a fail-closed mismatch —
is real, is documented in `gates/STORE/CONTRACT.md`, and is a **chosen** split, not one tripped over.
The honest split is: `"sha256:<hex>"` is Ollama's *store-internal* native form (manifest blob
digests, `Resolve`'s reported identity, `verifyBlob` — none of which cross the loadout seam); bare hex
is the *loadout wire* form (`provision-loadout.sh`, `router.Serve`, and therefore the pin
`VerifyArtefact` receives). Verified `verifyBlob` (`:171`) and `Resolve` (`:132`) stay prefixed — the
builder kept scope to the one line that crosses the seam. **Deferred/accepted as documented**, not a
defect. Nothing to reopen.

## What the builder was right about

- **Scope discipline — right.** It changed exactly `ollama_store.go:148` (+4/-1) and left `verifyBlob`
  and `Resolve` prefixed. The temptation on a "digest format disagrees" finding is to normalise
  everything to one form; that would have broken the store-internal convention for blob digests that
  never needed to change. It fixed the seam, not the codebase.
- **It did not run `--apply-all`.** Correct — that is the reviewer's channel and what makes green
  sufficient. It stated so explicitly rather than reporting green as done.
- **It read the re-authoring correctly** — took the bare-hex form frozen in the CONTRACT as the answer
  to the format question rather than re-opening the choice, which is what a gate-first hand-back is
  for.

## My own errors this pass

None found in this acceptance. The seam re-authoring last round (`444fc08`) held: the gate feeds the
production format, the fix satisfied it, and the mutants caught the regressions. I record that the
re-expression I predicted in the hand-back proved unnecessary — an over-cautious flag, not a wrong one,
but worth naming so it isn't treated as owed work next round.

## Frontier state — no further reviewer work this pass

- **`23STORE-F4`** — builder fix landed, mutant-certified. Residual is only Dave's `Status` flip
  (I do not edit `OPEN-FINDINGS.md`).
- **`23STORE-F3`** (wire `VerifyArtefact` into the load path, parallelised) is now **unblocked** —
  **BUILDER lane**, not mine.
- **`24L24-P1` / L2.4** — REVIEWER-lane minimum already met last round (`0d18cdb`, injection-tag seam
  authored gate-first, LIVE). Its acceptance mutant pass awaits a build, which awaits the still-open
  **OPERATOR §6** decision (whether the loop builds Python in `ingestion/`). Not actionable now.
- **`23META-M1`** — OPERATOR lane.

Every deliverable tier is already gated (SPINE, L3, L0, L5, L4, plus L2.4/L2.5/L2.6); no un-gated
frontier unit remains, so §4 gives me nothing to author. The only mutant-less gate dirs are
`gates/L2.4` (correctly un-built livegate) and `gates/antipattern` (the A0x meta-gates). **Stopped per
§2** — no un-accepted deterministic unit, no un-gated frontier unit, remaining OPEN rows are
BUILDER/OPERATOR lane.
