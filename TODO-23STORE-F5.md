# TODO — 23STORE-F5: distinct pin/identity types

**Status: HANDED BACK (blocked on reviewer gate-first re-authoring).** See `REPORT-23STORE-F5.md`.

F5 (OPEN·BUILDER, bundled with F3; F3 wiring already accepted at `gates/loadverify` `3ee4aca`) asks for
distinct types so `VerifyArtefact(tag, Resolve(tag).ManifestDigest)` won't compile. Engaged by execution;
the fix is a **public signature change** to the frozen `gates/STORE` surface that breaks every green STORE
gate (gstorea..i, helpers_test.go) + the `gates/loadverify` seam injection at compile. The certifying
artefact is a **compile-negative gate** the operator assigned to the reviewer ("Reviewer authors the gate
against the new types"). This is the `23STORE-F4` shape → hand back with diagnosis + proposed design.

## Key facts (measured this pass, HEAD cffaca8)

- `Resolve().ManifestDigest = "sha256:"+hashBytes(raw)` (prefixed, ollama_store.go:135);
  `VerifyArtefact` compares bare hex (`:154`). Both `string` → mis-wire uncatchable at compile.
- **`inference` imports `router` (ollama.go)** → `router` CANNOT import `inference` (cycle). So the seam
  `verify func(name, pinnedDigest string) error` MUST stay string; `LoadoutPin` conversion goes at the
  `cmd/scd` boundary (imports both), where `Entry.Digest` is genuinely a loadout pin.
- No F5 gate-first row in `gates/STORE/CONTRACT.md` yet (last = G-STOREi/24SEC-1).

## Proposed design (in REPORT for the reviewer to freeze)

- `type LoadoutPin string` (bare hex, attestation) / `type ManifestDigest string` (prefixed, computed).
- `Artefact.ManifestDigest ManifestDigest`; `VerifyArtefact(tag string, pin LoadoutPin) error`.
- Keep formats distinct (frozen F4: no normalise). Keep router seam string; wrap at cmd/scd + loadverify gate.

## Builder owes (once reviewer re-authors gate-first)

1. Add 2 types; re-type `Artefact.ManifestDigest` + `VerifyArtefact` param.
2. Rewire `cmd/scd/verbs_prod.go:58` + `compute_prod.go:53` with `inference.LoadoutPin(pin)` adapter.
3. `go build ./...` clean; STORE + loadverify gates GREEN; STORE `--apply-all` still RED.

Did NOT edit any `*.go`, `gates/`, or `OPEN-FINDINGS.md`.
