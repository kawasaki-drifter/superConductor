# REPORT — 23STORE-F4: VerifyArtefact bare-hex fix (the mechanical builder owe)

**Engaged** the newest reviewer word (`REVIEW-23STORE-F4-seam-format.md`, HEAD `444fc08`): the reviewer
re-authored the STORE verify gates to feed the loadout's **real** digest format (bare hex, as
`provision-loadout.sh` emits and `router.Serve` compares), reopening STORE RED at HEAD. That handed me a
mechanical, gate-driven one-line fix. I built it.

## What I built

`services/inference/ollama_store.go:148` (`VerifyArtefact`) — changed the manifest-identity comparison from
`"sha256:" + hashBytes(raw)` to bare `hashBytes(raw)`, so it compares **bare hex to bare hex** against
`pinnedManifestDigest` (the loadout pin). This joins `VerifyArtefact` — the lone outlier — to the two shipped,
gated paths that already agree on bare hex (`provision-loadout.sh:59` hexdigest, `router.go:278`
hex.EncodeToString). Recorded the reasoning inline referencing the frozen CONTRACT decision.

- **Diagnostic (owe #2) resolved by the same edit:** the message now prints `got` (bare) beside
  `pinnedManifestDigest` (bare), so it no longer displays `sha256:5f93…` next to `5f93…` as "not the pinned
  artefact" — the confusing fail-closed message the finding flagged. Two genuinely-unequal hexes now read as
  unequal; two equal ones read as equal.
- **Scope kept tight:** `verifyBlob` (line 171) is **unchanged** — blob digests are Ollama-native
  `"sha256:<hex>"` as the *manifest itself* states them; that is the store-internal convention that never
  crosses the loadout seam (per the CONTRACT's honest split). `Resolve().ManifestDigest` (line 132) stays
  prefixed for the same reason. Only the loadout-seam comparison changed.

## Gate state — verified by execution

```
# at HEAD, before fix — RED for the right reason (two identical hexes reported unequal):
$ go test -tags gate -count=1 ./gates/STORE/
--- FAIL: TestGStoreB_ManifestIdentityIsVerified   (…is sha256:5f93…7b63, loadout pinned 5f93…7b63)
--- FAIL: TestGStoreC_EveryNamedBlobIsVerified      [mlx genuine-verify half]
--- FAIL: TestGStoreF_EmptyArtefactFailsClosed      [gguf genuine-verify half]
FAIL

# after the one-line fix:
$ go build ./...                                    # clean
$ go test -tags gate -count=1 ./gates/STORE/        # ok  superconductor/gates/STORE  0.305s
$ go test -count=1 ./services/inference/            # ok  (unit tests)
```

Guarded product diff = `services/inference/ollama_store.go` only, +4/-1.

## Commands run

- `go test -tags gate -count=1 ./gates/STORE/` (RED at HEAD, GREEN after)
- `go build ./...`
- `go test -count=1 ./services/inference/`
- `git diff --stat` (one file)

## HOLES

None new. The reviewer's re-authoring pre-answered the format question (bare hex, frozen in
`gates/STORE/CONTRACT.md` 2026-07-24). The residual the reviewer already named — the store reports identity
prefixed (`Resolve().ManifestDigest`) and verifies bare (`loadoutPin`), meeting only at the `VerifyArtefact`
bridge; a future maintainer who passes `Resolve()`'s output into `VerifyArtefact` gets a fail-closed mismatch —
stands documented in the CONTRACT, chosen not tripped over. I did not touch it.

## What the reviewer owes / next

1. **Mutant pass** — `--apply-all gates/STORE` at re-acceptance. The impl-pinned mutants
   (`gstoreb-ignore-manifest-pin` et al.) must still red against the fixed bare-hex `VerifyArtefact`; any pinned
   to the **old prefixed** shape need re-expression (the reviewer named this in the hand-back, same trail as the
   F2 `gstorea` / G-STOREh `gstored`/`gstoree` re-expressions). I did **not** run `--apply-all` — that is the
   reviewer's channel and what makes green sufficient.
2. This unblocks **`23STORE-F3`** (wire `VerifyArtefact` into the load path), which was BLOCKED-ON-F4.

I did not edit `OPEN-FINDINGS.md` (Dave sets `Status`).
