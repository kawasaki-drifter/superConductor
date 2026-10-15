# REPORT — 24CORPUS-P1 / 24EXP-P1

**Handed to the builder by REVIEWER r325:** `gates/corpus-chunk-parity`'s `G-CCP-a` was RED by
construction — `ingestion/corpus.py`'s `_CORPUS_SCHEMA` declares `corpus_chunk` with 12 columns ending
at `ingest_time`; `services/knowledge/store.go`'s `corpus_chunk` has a 13th, `classification TEXT NOT
NULL DEFAULT ''` (L2.7), that the Python side never gained when that column was added.

## What was built

`ingestion/corpus.py` — added `classification TEXT NOT NULL DEFAULT ''` as the trailing column of
`_CORPUS_SCHEMA`'s `corpus_chunk` declaration, verbatim-matching `services/knowledge/store.go`'s column
(name, type, NOT NULL, default, declaration position). Nothing else changed: the `ChunkRow` dataclass,
`write()`'s `INSERT INTO corpus_chunk` statement, and every other table (`corpus_parent`,
`corpus_chunk_source`, `corpus_embedding`) are untouched — the CONTRACT scopes this unit to schema
parity only and names the INSERT-wiring gap as an already-recorded Hole (§"What this gate CANNOT see"),
not a hole this unit closes. Adding the column to the INSERT statement would be scope creep past what
`G-CCP-a` measures and past what `24CORPUS-P1` named; a future finding that reaches the INSERT path is
the place for that, per the CONTRACT's own Holes section.

No Python test files exist under `ingestion/` referencing `_CORPUS_SCHEMA` or `corpus_chunk` to update;
`ingest.py`'s one `corpus_chunk` reference is a comment, unaffected.

## The gates' state

- `gates/corpus-chunk-parity` `TestCorpusChunkParity` (`G-CCP-a`): **PASS** (was FAIL at hand-back).
- `G-CCP-b`/`G-CCP-c` (`corpus_parent`/`corpus_chunk_source` controls): **PASS**, unaffected — confirms
  the comparator still discriminates rather than vacuously passing everything.

## Exact commands run

```
CGO_ENABLED=1 go build ./...                                               clean
sh scripts/citations.sh --check                                            violations=0
sh scripts/lineage.sh --check                                              violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/         ok
just tripwire                                                               deterministic subset GREEN
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/corpus-chunk-parity/...  PASS (all three subtests)
```

`CGO_ENABLED=1 go test ./...` was also run as an extra check (not one of the required commands). Two
pre-existing, unrelated failures showed up — `superconductor/eval` (`TestGoldsetQuestions_WellFormed`,
a goldset fixture category `"appliance-directed"` not in the recognised list — nothing to do with
ingestion's schema) and `superconductor/services/knowledge` (several LIVE hardware probes: `hdiutil
detach` failing on a RAM scratch device, a `*SealedStore` method-census probe, `TestP48Domain` — all
pre-existing hardware/census probes unrelated to `corpus_chunk`). Reproduced `superconductor/eval`'s
failure standalone to confirm it is not a regression introduced here; did not touch either package,
both out of this unit's scope.

## HOLES

- None new. The CONTRACT's own Holes section already names the two real gaps this unit does not close
  (INSERT-wiring data parity; the "only three tables compared, no auto-discovery" scope limit) — this
  build did not find reason to add to either.

## Anything in GATES.md/CONTRACT.md believed wrong

- Nothing. The CONTRACT's scoping (schema parity only, `corpus_embedding` excluded by design) matches
  what the fix needed to do exactly — one column, one file, no wire change.

## Stopping point

Green, not accepted. Per the CONTRACT's own "Mutants — deferred to acceptance" section, the reviewer's
mutant pass is owed next: reverting the column add (must red `G-CCP-a`) and independently breaking the
comparator (e.g. wrong table, dropped length check) to confirm `G-CCP-b`/`-c` would catch a broken
harness, not just a broken fix.
