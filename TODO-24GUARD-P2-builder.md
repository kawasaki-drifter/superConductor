# TODO — `24GUARD-P2` (f)/(g) (`gates/guard-adapter` G-GO-pin-f/g) — builder

Gated r308 (`4e22e8308`), RED by construction (`verbs_prod.go` never consults the loadout to choose
`s.guardModel`, so a loadout-named guard entry and the actually-resident tag can drift apart).

## Done

**`cmd/scd/verbs_prod.go`'s `wireVerbs`** — when `SC_GUARD_MODEL` is unset (the realistic zero-config
case), search `manifest.Entries` (post generator-challenger apply, the same `manifest` variable every
other capability in this function already reads) for a `Capability == router.Guard` entry and use its
`.Name` (the loadout's own `ollama_tag`) as the resident `guardModel`, instead of unconditionally falling
to the hardcoded `"llama-guard3:1b"` default. No loadout guard entry → unchanged fallback to the hardcoded
default (G-GO-pin-g's already-correct cold state). `SC_GUARD_MODEL`, when set, still overrides everything
— unchanged precedence.

This makes `cmd/scd/inventory.go`'s existing generic loop (unchanged, `da9895e7e`) the SAME mechanism that
already pins every other capability: once `s.guardModel` equals the loadout's own tag, that tag lands in
`listed[]` from the generic loop's own pass, so the guard-specific fallback block (`!listed[s.guardModel]`)
never fires a second, unpinned row for it.

## Gate state

```
CGO_ENABLED=1 go test -tags gate -v ./gates/guard-adapter/
--- PASS: TestGGOPinF_LoadoutGuardEntryIsServedPinnedAtInventory
--- PASS: TestGGOPinG_NoGuardEntryIsServedPlainlyNotPinned
--- PASS: TestGGOAdapterA_GraniteVerdictIsAClosedTokenPair (9/9 subtests)
--- PASS: TestGGOAdapterC_UnregisteredTagFailsClosedNotSilently (3/3 subtests)
PASS
```

Sibling regression: `gates/roster`, `gates/posture`, `gates/guard-output`, `gates/L1.3` — all green, no
regressions (all exercise `wireVerbs()`'s production composition this change touches).

`CGO_ENABLED=1 go build ./...` clean. `sh scripts/citations.sh --check` / `sh scripts/lineage.sh --check`:
violations=0. `TestG09`: pass.

## No mutants yet

No `gates/guard-adapter/mutants/` entries for `G-GO-pin-f`/`G-GO-pin-g` — reviewer writes mutants at
acceptance.

## HOLES

- **(e) categories** — left exactly as `OPEN-FINDINGS.md`/CONTRACT name it: an open design disjunction,
  not gated, not touched here.
- **`SC_GUARD_MODEL` vs. loadout precedence is this builder's own implementation choice**, per CONTRACT's
  own text ("whether `SC_GUARD_MODEL` becomes an override of a loadout-provided default, or the loadout
  becomes the only source and `SC_GUARD_MODEL` is retired... a builder implementation choice"). Chosen:
  `SC_GUARD_MODEL` set → always wins (unchanged behavior, back-compat with any existing deployment that
  sets it); unset → loadout's guard entry, if any, else the hardcoded default. Named for the reviewer's
  own mutant-pass judgment, not pre-decided as the only valid reading.
