# REVIEW-EXP-r1 — `surface/export` tree, round 1: `gates/L2.7` gated (C1–C5), `gates/L3.6` CONTRACT frozen

*Tree: `surface/export`, branch point `088bd2bcd`. No prior `REVIEW-EXP-*.md` exists —
`ops/conductor/ADDENDUM.md` §0: "this tree is at its beginning." This round starts `gates/L2.7` from the
spec, CONTRACT-first, per that section's own instruction.*

## What this round did

**`gates/L2.7` (classification at ingest) — CONTRACT + C1–C5, gate-first, no implementation read.**

- `gates/L2.7/CONTRACT.md` — proposes the home `services/classification` (flagged `H-L27-home`, same class
  as `gates/operator`'s `H-op-home`) and freezes `Mark`, `Scheme`, `NewScheme`, `Valid`, `Resolve`, `Max`,
  `UnknownMark`, `ErrOutOfScheme`, `ErrNoMark`. `Resolve` is the single ingest-time decision covering
  C1/C2/C4 in one branch table (documented explicitly so the "machine mark wins, never falls through to an
  operator mark behind an invalid one" case — the sharpest C4 case — isn't lost in prose). `Max`/`UnknownMark`
  are C3's derivation, frozen now because `gates/L3.6`'s `E4` needs them this same round.
- Five gate files, all correctly RED by non-compilation right now (`services/classification` does not
  exist — verified: `go vet -tags gate ./gates/L2.7/...` fails with exactly that import error, nothing
  else):
  - `g27c1_resolve_nonempty_test.go` — C1, every branch of `Resolve`, asserts no `("", nil)`.
  - `g27c2_failclosed_test.go` — C2, no-mark-at-all refuses with `ErrNoMark`, not a silent default.
  - `g27c3_derivation_test.go` — C3, `Max` order-independence + monotonicity, `UnknownMark` identity,
    `Max` refuses invalid/empty input. **This is the property `docs/02` itself names** ("mutant swap
    max→min RED") — recorded as the owed mutant in CONTRACT.md §5, not run (no code exists to patch yet).
  - `g27c4_closedvocab_test.go` — C4, out-of-scheme refusal on both the machine-mark and operator-mark
    paths, plus the machine-mark-wins-or-refuses case, plus `NewScheme` degenerate-vocabulary refusal.
  - `g27c1c5_wire_test.go` — C1's wire half + **C5** (read-only, no mutating path) over a real booted
    `-tags gate` daemon, seeded by raw SQL into `corpus_chunk` (`D-28`'s idiom, mirroring
    `gates/library-scoped-reads`/`gates/L3.8` exactly, including a `classification` column this harness's
    own `CREATE TABLE` declares — the shipped schema does not have it yet, so this file is RED by assertion
    failure rather than by non-compilation, exactly as `gates/library-scoped-reads` was before its reads
    existed). Exercises the bare route, `?doc_id=`, and `?view=documents`; C5 drives POST/PUT/PATCH/DELETE
    against `/v1/library?doc_id=` and three plausible re-mark paths, asserting none mutates and none
    succeeds.
- Checked, not assumed: `gates/corpus-address`, `-inventory`, `-live`'s `honestColumns` constants name
  explicit `INSERT` column lists — a new `classification` column with `DEFAULT ''` does not break them
  (an `INSERT` naming fewer columns than a table has is unaffected by an additional defaulted one). **No
  amendment to those three accepted main-tree gates is needed for this reason**, so none was made. If the
  builder's eventual migration shapes the column differently (no default, a different name), that
  determination is the builder's report to surface and the reviewer's next round to re-check — not assumed
  clear a second time without looking.

**`gates/L3.6` (export) — CONTRACT only, signatures frozen, no executable gates yet.** Per this tree's
"KEEP THE BUILDER FED" rule (`ADDENDUM.md` §4): once `L2.7` was gated to full depth, this round moved on to
freezing `L3.6`'s shape rather than stopping, but did NOT fake a full gate pass to look more complete —
`gates/L3.6/CONTRACT.md` §7 says plainly that no `g36*_test.go` exists yet and that authoring them is next
round's opening task. Frozen: `Destination`/`NewLocalDestination` (E2), `Confirm`/`Shell`/`Export` (E1,
reusing `services/operator.Shell`'s gate-match-AND-verify composition for a third domain), `Artifact`/
`RenderFunc` (E3, E4, E9), `RecordFunc` (E7), plus the one shared-file addition this unit needs
(`core/auth.Gate` gains `Export`). Three owed mutants recorded in §5 for the same reason `L2.7`'s C3 mutant
was recorded now rather than left to acceptance: they're visible from the signatures alone and an
un-recorded "obviously needed" mutant is exactly the kind that gets silently dropped between rounds.

## Verification run this round

```
go vet -tags gate ./gates/L2.7/...            # fails: services/classification not in std — correct RED
CGO_ENABLED=1 go build ./...                  # clean
sh scripts/citations.sh --check               # CENSUS: cited=420 resolving=415 declared=0 violations=0
sh scripts/lineage.sh --check                 # files=414 json-bindings=11 violations=0
go test -tags gate -count=1 -run TestG09 ./gates/D0/   # ok
```

**`just tripwire`: FAILED, and the failure is pre-existing and outside this tree's lane — recorded, not
fixed.** `seal-persistent-custody-decision` (`gates/L2.3` `TestG_L23j_SECustodyNeverSilentlyDowngrades`,
an accepted **main-tree L2.3/seal** gate, nothing to do with classification or export) failed its own
control arm: `/Volumes/sc-default-1d7c43a8` is mounted and in use by another live process, so the test's
own fresh mission could not read free space on its working volume and refused to open
(`"the free space on the mission's working volume could not be read... was NOT read"`) — the product's own
documented fail-closed behavior (`docs/00`: "ONE workspace"), tripped by the shared machine this addendum
itself names (`ADDENDUM.md` §0: "All three share one git object store, one machine..."). Reproduced on a
direct re-run of just that test, same `/Volumes/sc-default-*` contention. **Not caused by this round's
changes** — nothing here touches `services/seal`, `hdiutil`, or any mounted-scratch path, and `hdiutil` is
denied to this tree's permissions regardless (`ADDENDUM.md` §3), so even inspecting the stuck mount is not
this session's to do. The actual commit-blocking hook
(`scripts/git-hooks/pre-commit`, read directly) checks exam residue only, not `just tripwire` — this is not
a false "it's fine, ignore it": it is reported here, by name, with the exact line, per this role's own rule
against silent passes, and left for whichever tree/role owns `gates/L2.3` next to see it standing.

## Holes

- **`H-L27-home`** (`gates/L2.7/CONTRACT.md` §1) — `services/classification`'s home/shape is the
  reviewer's proposal; the five effects (C1–C5) are not.
- **`H-L36-home`, `H-L36-live-mount`, `H-L36-pdfa-conformance`** (`gates/L3.6/CONTRACT.md` §6) — recorded,
  not resolved; none block the builder from starting `L2.7`.
- **Bridging a real document's machine-readable mark and a provisioning manifest into
  `classification.Scheme.Resolve`'s two string arguments is explicitly NOT specified** (`CONTRACT.md` §3) —
  Python `ingestion/` vs. a Go-side provisioning step is the builder's call to make and report; this
  contract only freezes what `Resolve` does once handed the two values.

## What's next (not this round)

1. Builder: `services/classification` to green against `gates/L2.7`'s five files, then the wire/schema
   half (`corpus_chunk.classification`, `libraryRow`/`libraryDocRow` fields).
2. Reviewer, after L2.7 greens: the mutant pass (`sh scripts/mutants.sh --apply-all gates/L2.7`, foreground,
   to completion) — the three recorded mutants (§5) plus any the acceptance reading surfaces.
3. Reviewer, next round regardless of (1)/(2): author `gates/L3.6`'s executable E1–E9 gates against the
   signatures frozen this round.
