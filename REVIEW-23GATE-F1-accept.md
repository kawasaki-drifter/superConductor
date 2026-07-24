# REVIEW — 23GATE-F1 ACCEPTANCE: G-STOREh mutant certified, STORE 8/8 RED

*HEAD `ab475b1`. Phase A/B (ACCEPTANCE): the builder discharged the 23GATE-F1 owe (`b321bcb`), G-STOREh went
green 8/8, and the `gstoreh` mutant was owed to the reviewer. This pass writes it, runs the mechanical pass,
and accepts. I read the implementation here — safe: the gates are frozen and green (§3).*

## What the builder built (verified by reading, at acceptance)

`Available` (`services/inference/ollama_store.go:235`) now captures `os.Stat`'s `FileInfo` and rejects a
zero-byte named blob on the same one path:

```go
info, err := os.Stat(s.blobPath(b.Digest))
if err != nil || info.Size() == 0 {
    return false
}
```

Exactly the named remediation: `Size()>0` on metadata the presence stat already returns — no content hash, no
format branch. G-STOREd stays green (present-but-corrupt still `Available==true`); the size/correctness line
holds.

## What I did — the owed mutant, and two I had to re-express

**`gstoreh-revert-size-guard` (NEW) — the owe.** Reverts the builder's fix: drops `info.Size() == 0` AND
restores the bare `_, err := os.Stat(...)` in one mutation, so `info` is not left unused. A zero-byte shard
then reads `Available==true` → G-STOREh reds. The `err != nil` presence check is left intact, so G-STOREe
(missing blob) and G-STOREd (corrupt blob) stay green — the mutant removes exactly the content-presence teeth
G-STOREh guards, nothing adjacent. `.gate` → `TestGStoreH_AvailableImpliesNonEmptyBlobs`.

**`gstored` and `gstoree` — re-expressed, because the builder's fix broke them.** This is the substantive
finding of the pass. The `Size()>0` remediation reshaped the per-blob check from the one-line
`if _, err := os.Stat(...); err != nil {` that BOTH mutants pinned to, into the two-line `info, err :=` +
combined-condition form. So the very first `--apply-all` I ran (before writing anything) failed **two** mutants
on shape, not the code:

```
gstored-hash-inside-available.sh: the mutation changed nothing — a mutant bug, not a passing gate. Skipping.
gstoree-available-skips-presence.sh: FAILED TO APPLY — the mutation did not take. ... a bug in the mutant
MUTANT PASS FAILED
```

Re-expressed both against the new shape, INTENT unchanged (a mutant is not a frozen gate — same precedent as
the F2 `gstorea` re-expression):
- `gstored`: replaces both lines with `if err := s.verifyBlob(b.Digest); err != nil {` — folds a content hash
  into the cheap routing oracle; dropping `info` avoids an unused-variable compile-red.
- `gstoree`: neuters the whole guard via `if false && (err != nil || info.Size() == 0) {` — a missing blob
  reads available; the `false &&` short-circuit keeps `info`/`err` used and never derefs a nil `info`.

**Guarded the docs/04 #3 trap explicitly.** Before trusting any RED, I applied each of the three shape-sensitive
mutations and ran `go build ./services/inference/` — **all three compile** — so every RED is the gate observing
an effect, not the package failing to build:

```
gstoreh-revert-size-guard:      MUTATED CODE COMPILES  -> RED is by effect ✓
gstored-hash-inside-available:  MUTATED CODE COMPILES  -> RED is by effect ✓
gstoree-available-skips-presence: MUTATED CODE COMPILES -> RED is by effect ✓
```

## The `--apply-all` result — verbatim

```
$ sh scripts/mutants.sh --apply-all gates/STORE
  gstorea-gguf-only-resolver.sh: RED  (gate TestGStoreA_MultiLayerArtefactResolves caught it, -tags 'gate')
  gstoreb-ignore-manifest-pin.sh: RED  (gate TestGStoreB_ManifestIdentityIsVerified caught it, -tags 'gate')
  gstorec-skip-blob-content-hash.sh: RED  (gate TestGStoreC_EveryNamedBlobIsVerified caught it, -tags 'gate')
  gstored-hash-inside-available.sh: RED  (gate TestGStoreD_AvailableIsCheap caught it, -tags 'gate')
  gstoree-available-skips-presence.sh: RED  (gate TestGStoreE_FailsClosed caught it, -tags 'gate')
  gstoref-blobless-manifest-loads.sh: RED  (gate TestGStoreF_EmptyArtefactFailsClosed caught it, -tags 'gate')
  gstoreg-open-still-gguf-only.sh: RED  (gate TestGStoreG_AvailableImpliesOpenable caught it, -tags 'gate')
  gstoreh-revert-size-guard.sh: RED  (gate TestGStoreH_AvailableImpliesNonEmptyBlobs caught it, -tags 'gate')
MUTANT PASS: every recorded mutant made its gate RED.
EXIT=0
```

**8/8 RED. STORE is DONE.** Tree restored clean after the pass (HEAD `ab475b1`, no stray temp-mutant commit —
checked per the kill-timeout lesson). `gates/STORE/mutants/` is complete: one mutant per gate G-STOREa..h.

## The builder's `## HOLES`

`REPORT-23GATE-F1-store-nonempty.md` reported **no new HOLES**. Its one standing observation — full weight-**content**
reachability (~21 GB hashed correct) stays a LIVE/`VerifyArtefact` property, deterministically un-gateable on
tiny fixtures, so G-STOREh gates content **presence** only — is correct and is exactly the line I drew at the
reopen. Recorded in the CONTRACT change log, not a hole to resolve.

## Anything the builder was right about — named

- **Right that the mutant was the reviewer's, not to be pre-written.** The report says plainly *"`gstoreh`
  mutant … correct: the reviewer writes it at re-acceptance."* Honoured.
- **Right that the fix stays inside frozen `Available` semantics.** It drew the presence/correctness line
  precisely — `Size()` is metadata the stat already returns, not a content read — and explicitly checked it
  does not contradict G-STOREd. It does not. Both green together.
- **The builder did NOT flag that its reshape would break `gstored`/`gstoree`.** That is not a criticism — those
  are the reviewer's files, invisible to the builder's concern, and shape-coupling of a mutant to an
  implementation line is a reviewer risk (the standing lesson: *a mutant pinned to an impl identifier is
  brittle; EXECUTE the pass, don't trust the prior RED record*). I caught it only because I ran `--apply-all`
  first instead of trusting the green report.

## My own errors / risks — named

- **A cleaner mutant would not have coupled to the exact `os.Stat` line shape.** Both `gstored` and `gstoree`
  were pinned to a source-text form that a legitimate refactor (adding `Size()>0`) broke — the same brittleness
  the memory already records. I re-expressed rather than made them shape-robust; a stronger form would target
  the effect via a smaller, more stable anchor, but perl-over-source is the mechanism this suite uses and I
  kept it consistent. Recorded as a standing risk: any future reshape of this block breaks these three again.
- **Guarded against trusting my own green.** I compile-checked every mutation before accepting the RED, because
  the loop's record is that a RED can be a compile artefact (docs/04 #3) and the reviewer's word is not the pass.

## Left for Dave

`23GATE-F1` is `OPEN · REVIEWER lane` in `OPEN-FINDINGS.md`. The reviewer work is now complete: gate G-STOREh
authored (reopen), builder discharged, mutant certified, **8/8 RED**. The residual is the operator `Status`
flip — I did **not** edit `OPEN-FINDINGS.md`. The CONTRACT change log records the re-acceptance
(`gates/STORE/CONTRACT.md`, 2026-07-24).
