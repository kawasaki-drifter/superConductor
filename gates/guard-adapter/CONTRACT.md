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
boundary is the fix. When the builder makes this unit's tests compile and green, re-evaluate whether it
belongs back in `gates/guard-output` (same package, one CONTRACT) — that is an acceptance-time decision
to record, not one to make now while the split is what keeps tripwire honest.

**Gates:** `g_guard_adapter_test.go` — `TestGGOAdapterA_GraniteVerdictIsAClosedTokenPair`,
`TestGGOAdapterC_UnregisteredTagFailsClosedNotSilently`. Both RED at authoring by non-compilation
(`guard.NewForModel` does not exist). Not in `just tripwire`'s named subset (nothing unbuilt can be — a
tripwire line requires a runnable mutant, `G0.8`); added to `just gates`'/`just mutants`' tree-wide sweep
by directory presence alone, same as every other unit.

**Mutants:** none yet — owed at acceptance, once the builder's `guard.NewForModel` exists and these gates
are green (`docs/03` §3).

## Change log
*Created 2026-10-13. Reopen only with a reason recorded here (docs/06 §3).*

| Date | Change | Reason |
|---|---|---|
| 2026-10-13 | Unit created: `G-GO-adapter-a` + `G-GO-adapter-c`, RED at authoring. | `OPEN-FINDINGS` `24GUARD-P2`. Split from `gates/guard-output` into its own package to avoid taking three already-pinned `just tripwire` tests down with a gate-first file that cannot compile yet (measured: the pre-commit hook refused the commit with exactly those three tests reported FAILED). |
