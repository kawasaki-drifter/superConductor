# REVIEW-STORE (final) — the G-STOREf mutant, and the unit is DONE

Phase **A (acceptance)**, continued. Round 2: the builder resolved the blobless-manifest hole I raised
at `REVIEW-STORE-accept.md` by adding one `len(blobs)==0` fail-closed guard in the shared `loadManifest`
(`232f992`, HEAD `b087741`), which made **G-STOREf** green. G-STOREf's own mutant was the only thing
still owed. This closes it.

## What I did

Now — and only now, gates frozen and green — I read `services/inference/ollama_store.go:103–123`. The
guard sits in `loadManifest`, the single read path behind `Available` / `VerifyArtefact` / `Resolve`,
exactly as the builder reported. Wrote the missing mutant:

| Mutant | Defect reproduced | `.gate` |
|---|---|---|
| `gstoref-blobless-manifest-loads` | **docs/04 #6 put back:** `loadManifest`'s zero-blob fail-closed (`if len(blobs) == 0 {`) neutered to `if false && …` ⇒ a valid-JSON manifest naming no config and no layers (`{"schemaVersion":2}`) falls through to `return raw, blobs, nil` with an empty set, so `Available==true` and `VerifyArtefact==nil` against its own pin — the vacuous-truth hole verbatim. | `TestGStoreF_EmptyArtefactFailsClosed` |

The mutation deletes **exactly what G-STOREf guards and nothing adjacent**: it touches only the `≥1 blob`
rule, not the missing-shard presence check (G-STOREe) nor the manifest-parse fail-closed. It is the exact
pre-fix state — a real, shippable regression (drop the guard someone added). Format-agnostic: no
mediaType/which-layer branch, so it cannot be mistaken for reintroducing 23STORE-F1.

**The pass, verbatim (`sh scripts/mutants.sh --apply-all gates/STORE`):**

```
  gstorea-gguf-only-resolver.sh: RED  (gate TestGStoreA_MultiLayerArtefactResolves caught it, -tags 'gate')
  gstoreb-ignore-manifest-pin.sh: RED  (gate TestGStoreB_ManifestIdentityIsVerified caught it, -tags 'gate')
  gstorec-skip-blob-content-hash.sh: RED  (gate TestGStoreC_EveryNamedBlobIsVerified caught it, -tags 'gate')
  gstored-hash-inside-available.sh: RED  (gate TestGStoreD_AvailableIsCheap caught it, -tags 'gate')
  gstoree-available-skips-presence.sh: RED  (gate TestGStoreE_FailsClosed caught it, -tags 'gate')
  gstoref-blobless-manifest-loads.sh: RED  (gate TestGStoreF_EmptyArtefactFailsClosed caught it, -tags 'gate')
MUTANT PASS: every recorded mutant made its gate RED.
```

Tree restored clean afterwards (`git status --porcelain services/inference/` → empty; the `len(blobs) == 0`
guard is back at line 119); `gates/STORE` green (6/6); **A03 unchanged = 12** (grounding.Validate,
provenance.CanCiteAs, prompts.Names, slots.NewSlotManager, registry.NewTool, salience.Rank,
guard.Screen/Spotlight/Unspotlight, operator.NewShell, plugin.Load/NewManifest — STORE's new
methods/types are invisible to A03's package-func scan, still no production caller: honest absence).

## The builder's round-2 `## HOLES` — each resolved or deferred

1. **(a) L1.1 composition** — `Resolve`/`VerifyArtefact` still have no production caller; wiring the
   manifest-digest pin into `router.Serve`'s single-stream hash path is the builder/operator decision the
   CONTRACT §"Composition with L1.1" routes back. Correctly not reworked. **Deferred — LIVE/L1.1 lane, not
   this unit's work.** (b) **MEASURED ~21 GB-per-swap hash budget** — deferred with its recorded revival
   condition (a measurement that breaks the §1 hot-swap budget reopens §2.3 *with the number*, it does not
   license a quieter resolver). No measurement is mine to make. Both unchanged from round 1, both correctly
   held.
2. **"No new hole."** Confirmed. The fix is one guard in one shared path; it does not touch
   `Open`/`resolveModelBlob`. I verified the guard is the sole change behind all three fail-closed effects
   by reading the call graph, not by trusting the report.

## What the builder was right about

- **The single-guard, single-path fix.** One `len(blobs)==0` in `loadManifest`, no format branch — exactly
  the shape that keeps the one-path invariant `gates/L1.3` G1.3e depends on true by construction. The
  builder resisted the tempting `mediaType`/"which layer is the weights" check that would have reopened
  23STORE-F1. Right, and load-bearing.
- **A03 stays 12, not up** — predicted precisely (method/type blind spot); verified.
- **The blobless hole was mine to frame, not the builder's to fix.** Round 1 it flagged the vacuous-truth
  hole and did **not** ship a cheapest-green `len>0` guard against a frozen semantic (`docs/03-METHOD §6`).
  That restraint is the only reason G-STOREf exists as a gate rather than as a silent docs/04 #6 gap.
  Honoured — this whole two-round close descends from that one correct refusal.

## My own errors / notes

- The vacuous-truth blind spot in the CONTRACT wording I authored was **mine** (recorded at
  `REVIEW-STORE-accept.md`); G-STOREf and its now-certified mutant are the correction, end to end.
- No error in this mutant: it bit its gate first try, tree restored clean, no adjacent-target drift. I did
  not edit the frozen G-STOREf gate — only added the owed mutant (`docs/03-METHOD §3`).

## Status

- **gates/STORE: DONE.** G-STOREa..f all mutant-certified RED (6/6), `mutants/` complete.
- `OPEN-FINDINGS.md` **23STORE-F1** remains **OPEN** — I do not set Status; Dave does. The resolver now
  resolves MLX correctly and fails closed on the empty artefact; the residual is the L1.1 composition seam
  (wire the manifest-digest pin into `router.Serve`), a LIVE/L1.1 lane.
- **Next unit (docs/02, in order): SPINE (S.1–S.6).** That is the next §4 gate-authoring lane whenever the
  frontier is not otherwise occupied.
