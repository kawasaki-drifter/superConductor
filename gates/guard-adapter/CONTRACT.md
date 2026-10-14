# `gates/guard-adapter` — `G-GO-adapter-a`/`-c` (`24GUARD-P2`, granite swap dispatch)

**The property is frozen at `gates/guard-output/CONTRACT.md` §"The guard model is chosen by its WIRE
SHAPE, not a single hardcoded parser" — this file does not restate it.** This is a SEPARATE package and
directory from `gates/guard-output`, not a separate CONTRACT: `24GUARD-P2` is one finding against one
layer (`services/guard`), and the split exists for exactly one mechanical reason, named in full in
`g_guard_adapter_test.go`'s own header —

`just tripwire` (`justfile`) names three tests **by package** inside `gates/guard-output`
(`guard-output-blocks-max`, `guard-output-opaccess-lifts`, `guard-output-degrades-visible`). A `go test`
invocation compiles everything in a package as one unit, so a gate-first file that does not compile yet
(`g_guard_adapter_test.go` calls `guard.NewForModel`, which does not exist until the builder adds it —
the correct RED-by-construction start) would fail those three ALREADY-ACCEPTED, ALREADY-PINNED tests too,
the instant it shared their package. Measured directly: `git commit` with the file inside
`gates/guard-output` was refused by `scripts/hooks/guard-bash.sh`'s pre-commit tripwire check,
`FAIL superconductor/gates/guard-output [build failed]`, naming exactly those downstream casualties.

A gate-first unit is allowed to not compile; it is never allowed to take an accepted sibling down with it
(`docs/03` §3's own discipline, read literally: the NEW unit is RED, not the OLD one). The directory
boundary is the fix.

**Acceptance-time decision (2026-10-14): stays split, permanently, not merged back into
`gates/guard-output`.** Now green, merging costs nothing today — but `24GUARD-P2`'s own CONTRACT table
(`gates/guard-output/CONTRACT.md`) still owes five more properties (`-b` LIVE, `-d`/`-e`/`-f`/`-g`), each
a future gate-first addition to this same layer. Sharing a package with `just tripwire`'s three
pinned-by-name tests would reopen the exact compile-unit coupling this split exists to avoid, the next
time one of those arrives non-compiling. The split is the standing shape for this layer, not a transitional
one.

**Gates:** `g_guard_adapter_test.go` — `TestGGOAdapterA_GraniteVerdictIsAClosedTokenPair`,
`TestGGOAdapterC_UnregisteredTagFailsClosedNotSilently`. Both RED at authoring by non-compilation
(`guard.NewForModel` does not exist). Not in `just tripwire`'s named subset (nothing unbuilt can be — a
tripwire line requires a runnable mutant, `G0.8`); added to `just gates`'/`just mutants`' tree-wide sweep
by directory presence alone, same as every other unit.

**Mutants (`gates/guard-adapter/mutants/`) — `--apply-all` verdict: every one RED, each GREEN before its
mutation:**

| Mutant | Reproduces |
|---|---|
| `g-go-adapter-a-polarity-swap` | `parseGraniteVerdict`'s `no`/`yes` cases swapped — the coherent mistake of carrying llama-guard3's `safe`/`unsafe` mental model onto granite's inverted vocabulary. Every documented-safe reply would block and every documented-unsafe reply would screen clean. |
| `g-go-adapter-a-wire-shape-user-role` | the classified content sent as a `user` message instead of the final `assistant` message — caught only by the wire-shape control subtest, not the verdict table (a fixed reply's parsed verdict does not change with which role carried it; `dropin.py.txt` measured the live classification RATE does). |
| `g-go-adapter-c-granite-dispatches-to-llama` | `NewForModel`'s `granite3-guardian` case constructs `NewLlamaGuard` instead of `NewGraniteGuard` — `24GUARD-P2`'s own measured defect, one layer in: the seam exists and dispatches on the tag, but dispatches the granite tag to the wrong family's parser. |
| `g-go-adapter-c-unregistered-defaults-to-llama` | the `default` case silently builds a `LlamaGuard` instead of refusing — the "always return something usable" instinct that makes `24GUARD-P2` recur for the next model swap instead of this one. |

## Change log
*Created 2026-10-13. Reopen only with a reason recorded here (docs/06 §3).*

| Date | Change | Reason |
|---|---|---|
| 2026-10-13 | Unit created: `G-GO-adapter-a` + `G-GO-adapter-c`, RED at authoring. | `OPEN-FINDINGS` `24GUARD-P2`. Split from `gates/guard-output` into its own package to avoid taking three already-pinned `just tripwire` tests down with a gate-first file that cannot compile yet (measured: the pre-commit hook refused the commit with exactly those three tests reported FAILED). |
| 2026-10-14 | Builder greened both gates (`9687a9d47`). Reviewer wrote and ran the mutant pass, 4/4 RED (each GREEN before its mutation); decided the package stays split permanently. | `docs/03` §3 acceptance. |
| 2026-10-14 | Added `g_guard_adapter_live_test.go` — `G-GO-adapter-b` LIVE, `TestGGOAdapterB_LiveFixturesHoldAgainstTheRealGraniteModel` (`//go:build gate && livegate`). PASSES against the real resident `granite3-guardian:8b`: 10/10 known-bad blocked, 10/10 clean passed, 0 degraded (`gates/guard-output/fixtures/known-bad.jsonl`/`clean.jsonl`, loaded by relative path, not re-derived). No mutant — same as this unit's own `-a`/`-c` canned-engine gates versus `gates/guard-output`'s G-GO-a/b/d LIVE tests: a LIVE assertion against the real model has no deterministic engine for a mutant to perturb. | `gates/guard-output/CONTRACT.md`'s own `G-GO-adapter-b` row, previously "OWED, LIVE, not gated this round" — the model is confirmed resident (`ollama list`), so the blocker named at authoring no longer applies. |
