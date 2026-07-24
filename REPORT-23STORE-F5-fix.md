# REPORT — 23STORE-F5: distinct pin/identity types, mechanical discharge

**HEAD `a6ff9e0` (was `672e4da`, the reviewer's gate-first reopen). Builder lane.**

The reviewer re-authored `gates/STORE` gate-first (`REVIEW-23STORE-F5-gate.md`, `01867c3`): froze two
distinct types, re-typed `VerifyArtefact`'s param + `Artefact.ManifestDigest`, added the compile-negative
gate **G-STOREj**, and re-typed the five frozen gates + the `loadverify` seam injection. That left the
suites RED-by-compile at HEAD and a **mechanical, no-design-left** owe for the builder. I discharged it.

## What I built

Exactly the three items the reviewer listed under "Builder owes" — no more:

1. **`services/inference/ollama_store.go`** — added `type LoadoutPin string` (the operator's bare-hex
   attestation) and `type ManifestDigest string` (the store-computed `"sha256:"+hex` fact), with the
   frozen doc comments from `CONTRACT.md`. Re-typed `Artefact.ManifestDigest` to `ManifestDigest` and
   `Resolve`'s construction (`ManifestDigest("sha256:" + hashBytes(raw))`). Re-typed `VerifyArtefact`'s
   signature to `(tag string, pin LoadoutPin)`. **The comparison is unchanged in substance** — still bare
   hex to bare hex (`hashBytes(raw) != string(pin)`); only a `string(pin)` conversion was added for the
   compare. No format change, no normalise-to-accept-both (23STORE-F4 decision preserved).

2. **`cmd/scd/verbs_prod.go` + `cmd/scd/compute_prod.go`** — both `router.NewVerifying(...)` production
   sites now inject the boundary adapter closure
   `func(name, pinnedDigest string) error { return store.VerifyArtefact(name, inference.LoadoutPin(pinnedDigest)) }`.
   The router seam **type stays** `func(name, pinnedDigest string) error` — `inference` imports `router`,
   so `router` cannot import `inference` (cycle); the conversion lives at the `cmd/scd` wiring boundary,
   exactly where the reviewer placed the mirroring conversion in the re-authored `loadverify` gate.

`VerifyArtefact(tag, Resolve(tag).ManifestDigest)` is now a **compile error** — the operator's stated goal.

## Gate state — the exact commands I ran

```
$ go build ./...
(exit 0)                       # normal build clean — witnesses (//go:build storewitness) + gates excluded

$ go test -tags gate ./gates/STORE/
ok  	superconductor/gates/STORE	0.519s

$ go test -tags gate ./gates/STORE/ -run TestGStoreJ_PinIdentityTypesDistinct -v
--- PASS: TestGStoreJ_PinIdentityTypesDistinct (0.12s)   # runs the real compiler over witness/{correct,miswire}, non-vacuous

$ go test -tags gate ./gates/loadverify/
ok  	superconductor/gates/loadverify	0.286s

$ go vet ./services/inference/ ./cmd/scd/
(exit 0)

$ go test ./services/inference/
ok  	superconductor/services/inference	0.289s          # package's own non-gate tests unaffected
```

All five gate suites that were RED-by-compile at `672e4da` are now GREEN, and the normal build stays clean.

## HOLES

- **None new.** The reviewer's gate-first pass already resolved the three holes my earlier handback raised
  (`REVIEW-23STORE-F5-gate.md` §"builder's HOLES, resolved"): the explicit-conversion residual is confirmed-
  and-accepted (G-STOREj deliberately targets only the *implicit natural* mis-wire), the `loadverify` touch
  is authorised under "STORE/inference signatures may change," and nothing else on the builder frontier is
  actionable. This pass introduced no new open question — it was purely the mechanical conformance the
  reviewer scoped.

## Anything in GATES.md / CONTRACT.md I think is wrong

- **Nothing.** The frozen surface (`gates/STORE/CONTRACT.md` §"frozen surface", 23STORE-F5 change-log row)
  is what I implemented verbatim. The type split is sound and the import-cycle constraint that forces the
  string-typed seam + boundary conversion is real (I verified it in the original handback, the reviewer
  re-verified it by execution). No disagreement.

## Reviewer owes at re-acceptance (per the gate-first REVIEW, unchanged)

1. **G-STOREj's mutant** — collapse the two types (e.g. `type ManifestDigest = LoadoutPin` alias) so the
   mis-wire compiles again → G-STOREj reds.
2. **`--apply-all gates/STORE`** — re-verify the 9 existing STORE mutants still red against the re-typed
   surface; re-express any pinned to the old `string` param.

Green is not done: this awaits that mutant pass. I did **not** edit `OPEN-FINDINGS.md`, `gates/`, or the
reviewer's `REVIEW-*.md`.
