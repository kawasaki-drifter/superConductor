# REPORT — 23GATE-F1: `Available` rejects a zero-byte named blob

*Builder pass. HEAD `b321bcb` (was `a105e0d`). Discharges the builder-owe recorded in
`REVIEW-23GATE-F1-store-nonempty.md` and `gates/STORE/CONTRACT.md` change log (2026-07-24 reopen).*

## The owe, and what I built

The reviewer reopened STORE with **G-STOREh** (`gates/STORE/gstoreh_blob_nonempty_test.go`), RED at HEAD:
`Available` returned `true` over a manifest naming a **present-but-zero-byte** blob — its bare `os.Stat`
sees the directory entry, not content, so the routing oracle advertised for serving an artefact whose
weights are empty (`docs/04` #6, one level below G-STOREf's blobless-manifest guard). The failure surfaced
only later, fail-closed, at `VerifyArtefact`/load time.

The named remediation was exact: *refine `Available`'s per-blob presence check to reject a zero-byte named
blob — an `os.Stat` `Size()>0` guard on the same one path; do not hash contents, do not branch on format.*

I did precisely that — one method, `Available` in `services/inference/ollama_store.go`:

```go
for _, b := range blobs {
    info, err := os.Stat(s.blobPath(b.Digest))
    if err != nil || info.Size() == 0 {
        return false
    }
}
```

The `os.Stat` was already there for presence; I captured its `FileInfo` and added `|| info.Size() == 0`.
No new syscall, no read of blob bytes, no branch on engine/mediaType — the single `loadManifest` +
per-blob path is unchanged in shape. Updated the doc comment to state the non-empty rule and why it stays
inside the frozen presence-and-parse semantics.

**Stayed inside the frozen boundary.** "Non-empty" is `os.Stat`'s `Size()` — metadata the presence stat
already returns — not a content hash. Content **mismatch** (right size, wrong bytes) remains
`VerifyArtefact`'s load-time Merkle job, and **G-STOREd** deliberately keeps `Available==true` over a
present-but-corrupt blob. My change does not contradict G-STOREd: it draws the line at content **presence**
(size), not content **correctness** (hash). Both gates stay green together.

## Gate state — commands I ran

```
$ go build ./...                                         # clean
$ go vet ./services/inference/                           # clean
$ go test -count=1 ./services/inference/                 # ok
$ go test -tags gate -count=1 -v -run 'TestGStore' ./gates/STORE/
--- PASS: TestGStoreA_MultiLayerArtefactResolves
--- PASS: TestGStoreB_ManifestIdentityIsVerified
--- PASS: TestGStoreC_EveryNamedBlobIsVerified
--- PASS: TestGStoreD_AvailableIsCheap          # present-but-corrupt still Available — boundary held
--- PASS: TestGStoreE_FailsClosed
--- PASS: TestGStoreF_EmptyArtefactFailsClosed
--- PASS: TestGStoreG_AvailableImpliesOpenable
--- PASS: TestGStoreH_AvailableImpliesNonEmptyBlobs   # was RED at a105e0d, now GREEN
PASS
```

G-STOREh's own anti-vacuous precondition (the genuine all-blobs-non-empty artefact IS `Available`) passes,
so the green is not a reject-everything vacuity. The gate reds without my guard (reviewer measured that at
HEAD `84f0d1a`, which is the code my one-line change modifies) and greens with it — the guard is what does
the work.

## Not done — handed back

Per §3, I cannot declare done. `gates/STORE/mutants/` has no `gstoreh` mutant — correct: the reviewer writes
it at re-acceptance (neuter the `Size()>0` guard so a zero-byte blob reads `Available` again → G-STOREh
reds), runs `--apply-all gates/STORE`, and accepts at 8/8 RED. The owe is discharged; the mutant pass is
the reviewer's.

## HOLES

None new. The change was fully specified by the reopen row and stayed inside frozen semantics. One standing
observation the reviewer already recorded (not a hole to resolve): full weight-**content** reachability
(~21 GB hashed correct) stays a LIVE/`VerifyArtefact` property, deterministically un-gateable on tiny
fixtures — G-STOREh gates content **presence** only, which is the honest deterministic line.

## Anything in GATES.md / CONTRACT.md I think is wrong

Nothing. The G-STOREh gate and the CONTRACT change-log entry are precise and the remediation was
unambiguous. The re-characterization of G-STOREg as a manifest-path/no-format-branch regression guard
(rather than a weight-reachability gate) is honest — after F2 both `Open` and `Available` hinge on
`loadManifest`, so the `Available ⇒ Open` implication genuinely is near-tautological, and the content-presence
teeth belong in G-STOREh where the reviewer put them.
