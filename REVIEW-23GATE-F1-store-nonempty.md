# REVIEW — 23GATE-F1 (REVIEWER lane): the seam gate got its teeth back

*HEAD `84f0d1a`. `OPEN-FINDINGS.md` row `23GATE-F1` — `OPEN · REVIEWER lane`. Engaged as reviewer work, by
execution, not declined. I do not edit `OPEN-FINDINGS.md`; Dave sets `Status`.*

## The finding

`23GATE-F1` (LOW): after the F2 rewire, `Open` returns the **manifest** bytes and `Available` parses the same
manifest, so both hinge on `loadManifest`. G-STOREg's `Available ⇒ Open` implication is therefore
**near-tautological** — it no longer observes the *weight reachability* it was written for, and **no
deterministic gate observes weight-content reachability.** The row offers two paths: **re-point the seam at a
property that still bites** (its example: *every named blob present **and non-empty**, which `Available`'s bare
`os.Stat` does not establish*), **or record** that G-STOREg is now a manifest-path regression guard.

## What I did — give it teeth (the operator-curated primary option)

I took the "re-point" path rather than documenting the blind spot: the ethos here is to gate the effect a
defect would violate, and the finding names a concrete, cheap, deterministic one.

**Confirmed the gap by execution first (not by reading).** A throwaway probe (written under `-tags gate`, run,
deleted) truncated one present tensor shard to zero bytes in place and called the production `Available`:

```
shard[2] on-disk size after truncate: 0 bytes
Available(qwen3-coder-nvfp4:32b) with a zero-byte named blob = true
GAP CONFIRMED: Available==true over an empty weights blob — bare os.Stat sees the directory entry, not content
```

So the routing oracle advertises for serving an artefact whose weights are empty; the failure surfaces only
later, fail-closed, at `VerifyArtefact`/load time. This is `docs/04` #6 (an empty/partial artefact reads as
loadable) **one level below** the blobless-manifest guard G-STOREf already installed: the manifest names ≥1
blob and the blob file exists — but holds nothing.

**Added deterministic gate `gates/STORE/gstoreh_blob_nonempty_test.go` (G-STOREh):** `Available ⇒ every named
blob present AND non-empty`. Format-agnostic — it zeroes an MLX tensor shard and a GGUF model blob and asserts
BOTH read `Available==false`, over the one `loadManifest` path with no branch on which mediaType "counts."
Both-half / anti-vacuous: it first asserts the genuine artefact (all blobs non-empty) IS `Available`, so a
`Size()>0` check that rejected everything cannot pass it vacuously. Added the `zeroBlob` fixture helper
alongside `corruptBlob`/`removeBlob` in `helpers_test.go`.

**Stayed inside the frozen `Available` semantics.** The CONTRACT freezes `Available` as *presence and parse
only, never a content hash*. "Non-empty" is `os.Stat`'s `Size()` — file metadata the presence stat already
returns — not a read or hash of the blob's bytes. Content **mismatch** (right size, wrong bytes) stays
`VerifyArtefact`'s load-time Merkle job — and G-STOREd deliberately asserts `Available` stays `true` over a
present-but-corrupt blob, so G-STOREh must NOT contradict it. It does not: G-STOREh draws the line at content
**presence** (size), the cheap half `os.Stat` can honestly establish; G-STOREd owns content **correctness**.
The two are complementary, not in tension.

**Re-characterized G-STOREg honestly — did NOT weaken it.** G-STOREg keeps its code and stays green; it still
bites the re-add-a-format-branch-to-`Open` regression its `gstoreg-open-still-gguf-only` mutant certifies. The
CONTRACT change log now records what it actually is — a manifest-path / no-format-branch regression guard — and
that G-STOREh carries the content-presence teeth. Never weaken a gate to resolve a finding; add a truer one.

### The `--apply-all` result — deferred, and why

This is a **reopen**, not an acceptance. Per the established pattern (G-STOREf, G-STOREg): the reviewer adds a
gate that reds at HEAD, records the builder-owes, and writes the mutant only at **re-acceptance** after the
builder fixes. So there is no mutant pass to run yet — G-STOREh has no mutant and reds at HEAD by design. What
I ran instead, the reopen evidence:

```
$ go test -tags gate -count=1 -run 'TestGStore' ./gates/STORE/
--- PASS: TestGStoreA_MultiLayerArtefactResolves
--- PASS: TestGStoreB_ManifestIdentityIsVerified
--- PASS: TestGStoreC_EveryNamedBlobIsVerified
--- PASS: TestGStoreD_AvailableIsCheap
--- PASS: TestGStoreE_FailsClosed
--- PASS: TestGStoreF_EmptyArtefactFailsClosed
--- PASS: TestGStoreG_AvailableImpliesOpenable
--- FAIL: TestGStoreH_AvailableImpliesNonEmptyBlobs
    gstoreh_blob_nonempty_test.go:57: Available(qwen3-coder-nvfp4:32b)==true over a present-but-ZERO-BYTE
      tensor shard (...) — the router advertises an artefact whose weights are empty ...
```

The frozen G-STOREa..g stay green (G-STOREh deletes nothing adjacent); G-STOREh reds at HEAD on the empty-shard
effect, after passing its anti-vacuous precondition. That is the correct reopen state.

## Builder owes (recorded in `gates/STORE/CONTRACT.md` change log)

Refine `Available`'s per-blob presence check to reject a **zero-byte** named blob — an `os.Stat` `Size()>0`
guard on the same one `loadManifest`+per-blob path. **Do not** hash contents (that stays `VerifyArtefact`), and
**do not** branch on engine/format. Then return for step 3: I write the owed `gstoreh` mutant (neuter the
`Size()>0` guard so a zero-byte blob reads `Available` again → G-STOREh reds), run `--apply-all gates/STORE`,
and accept at 8/8 RED.

## Builder's `## HOLES`

None outstanding to resolve — this is a reviewer-lane finding, not a builder report. The newest REPORT
(`75dd91b`, frontier-DRY) carried no open HOLES.

## Anything I was right/wrong about — named

- **Right to confirm by execution before gating.** The tautology and the zero-byte gap were both plausible from
  reading `Available`/`Open`, but the loop's record is that reading lies; the probe made the gap a measured
  fact (`Available==true` over 0 bytes) before I committed a gate to it.
- **A trap I avoided:** it is tempting to make G-STOREh assert a *content* property (hash), which would be
  stronger — but that would put a full-artefact hash on every routing decision, exactly what §2.3 and G-STOREd
  forbid, and would duplicate `VerifyArtefact`. Content presence (size) is the honest deterministic line; I held
  it there.
- **Scope honesty:** 23GATE-F1 is LOW. A zero-byte blob at a content-addressed path is unusual (Ollama's atomic
  rename), and `VerifyArtefact` catches it fail-closed at load; the defect is a wasted routing selection, not a
  served-wrong-artefact hole. I gated it anyway because it is cheaply and deterministically observable and the
  operator-curated row named the exact property — but the CONTRACT records that full weight-**content**
  reachability (21 GB hashed correct) remains a LIVE-only property, not a deterministic-gate one.

## Left for Dave

`23GATE-F1` `Status` is his to flip once the builder discharges the owe and I certify the mutant. I did not edit
`OPEN-FINDINGS.md`.
