# gates/corpus-chunk-parity — CONTRACT

**The property, one sentence:** *the writer and the reader must build the SAME structure, measured by
running both, not by trusting a comment that says they do* — `ingestion/corpus.py` (provisioning-time
Python) and `services/knowledge/store.go` (the serving Go store) each declare `corpus_parent`,
`corpus_chunk` and `corpus_chunk_source` independently, in two different languages, and nothing before
this unit ever ran both and compared what they actually built.

Authored this round (2026-10-15), **gate-first**, against `OPEN-FINDINGS` `24CORPUS-P1` (MED,
**REVIEWER lane**) — the systemic gap named in 2026-08 ("the two `CREATE TABLE corpus_chunk`
declarations... NOTHING ENFORCES THIS") — and the live instance `24EXP-P1` (HIGH) measured against it
2026-10-12: `ingestion/corpus.py`'s `_CORPUS_SCHEMA` was never updated when L2.7 added a `classification`
column to `store.go`'s DDL, so every document the real Python writer ingests carries the literal
silent absence `docs/00` forbids (not `Unmarked`, not refused — the column is not there to query).
`G-CCP-a` is RED and that is correct; `G-CCP-b`/`-c` are GREEN and that is also correct (see §2). Nothing
here restates `docs/`; it references it.

---

## §1 The defect, and why it is a unit of its own

Both source files carry a comment asserting the two schemas must not drift:

- `ingestion/corpus.py:19-20`: *"The corpus schema, verbatim from services/knowledge/store.go:110-119.
  The serving store's migrate() will re-run this with IF NOT EXISTS and find nothing to do — the two
  must agree exactly or the gate reds."*
- `services/knowledge/store.go` (corpus_chunk_source's own comment): *"The serving store's migrate()
  re-runs this with IF NOT EXISTS and finds nothing to do — the two schemas must agree exactly."*

**"Or the gate reds" named a gate that did not exist.** `gates/corpus-schema` and `gates/corpus-index`
guard a DIFFERENT threat (an attacker rewriting `sqlite_schema` post-hoc, 24SPILL-P30/P31) and observe
the FTS5 virtual-table declaration specifically (`corpusIndexDDL`, single-sourced into both call sites
already). Neither observes whether the TWO WRITERS' OWN declarations of the three plain tables agree
with each other — `24CORPUS-P1` named this gap as systemic in 2026-08; `24EXP-P1` measured its first
live instance 2026-10-12 (full detail: `AUDIT-FINDINGS-2026-10-12-EXP-L2.7.md`), discovered from the
`surface/export` tree working on L2.7's classification banner, which depends on every document actually
carrying the column it just found missing. `CREATE TABLE IF NOT EXISTS` is permanent: no later Go-side
migration ever adds a missing column to a store this writer created, so the gap is not transient — it
is every document ingested by the real pipeline, forever, until the two declarations are brought back
into agreement and stay there.

**`corpus_embedding` is excluded on purpose, not by oversight.** `ingestion/corpus.py` creates it;
`services/knowledge/store.go` never declares it — `dense.go`'s own comment: *"corpus_embedding is
Ingestion-owned... an absent dense arm, not a failed one."* The asymmetry is the design (L2.5's vector
index is unbuilt, so the Go side invents no shape for it), so `corpus_embedding` is not a SHARED
declaration and is not this gate's subject. Comparing it would either force a false parity requirement
onto a table that is deliberately one-sided, or require this CONTRACT to special-case it — simpler to
scope the property to the three tables both sides actually declare.

---

## §2 What this gate observes — and why both halves are needed

**Never a source-text diff.** A byte-compare of `_CORPUS_SCHEMA`'s Python string against `store.go`'s
embedded DDL would be a proxy: cosmetic whitespace/comment differences would false-positive, and (more
to the point) it proves the two STRINGS match, not that the two STRUCTURES they build match — the exact
distinction `docs/06` §0 polices. This gate runs the REAL `ingestion.corpus.write()` (python3, the
production writer, invoked exactly as `24EXP-P1`'s own prover probe did) against a throwaway file and
reads its `PRAGMA table_info` back through python's own `sqlite3` module; separately it opens a REAL
fresh `knowledge.Store` (`knowledge.Open`, the production `migrate()`) and reads the identical pragma
through a second connection on the same `"sqlite"` driver the store itself registers. Comparing the two
EFFECTS catches a divergence that looks identical in a side-by-side diff of the two literals (a macro
expansion, a stray backtick, a copy that silently dropped a line) exactly as readily as it catches the
measured defect, and would not false-positive on a cosmetic difference that still produces the same
structure.

### Gate G-CCP-a — `corpus_chunk`'s own declaration agrees between writer and reader

For each column PRAGMA reports (name, type, NOT NULL, default, primary-key position), in declaration
order, the Python writer's `corpus_chunk` and the Go store's `corpus_chunk` must be identical. **RED at
HEAD by construction**: the Python side has 12 columns ending at `ingest_time`; the Go side has 13,
carrying `classification TEXT NOT NULL DEFAULT ''` (L2.7) that the Python side never gained.

### Gates G-CCP-b / G-CCP-c — anti-vacuous controls (`docs/03` §4: both halves, always)

The identical comparison, run against `corpus_parent` (G-CCP-b) and `corpus_chunk_source` (G-CCP-c) —
tables measured, this round, to NOT diverge. **Both PASS at HEAD.** This is what makes G-CCP-a's failure
mean *"`corpus_chunk` specifically drifted,"* not *"the comparison mechanism always reds, or always
passes, regardless of what it is pointed at."* A reject-only gate that fails on everything (a broken
PRAGMA call, a driver name typo, a `t.TempDir()` collision) would be indistinguishable from a real
defect without these; they are the floor every other gate in this repo observing an EFFECT is required
to carry (`docs/03` §4).

---

## What a defect here would look like that this gate CANNOT see — stated plainly

**This gate proves column-level SCHEMA parity. It does not prove DATA parity** — that the Python writer
actually populates every column the Go store can read (a column could match in declaration and still
never be written to, e.g. a future column added to both schemas identically but wired into only one
side's `write()`/`INSERT` statement). That is a different property (closer to `24EXP-P1`'s own full
scope, which is about end-to-end classification wiring, not just the column's existence) and is not
gated here. Nor does this gate observe type COERCION semantics (SQLite is dynamically typed per-cell;
two columns declared `TEXT` can still hold different runtime types) — out of scope for the same reason
`gates/corpus-schema` does not re-derive `gates/corpus-index`'s custody property: one unit, one defect
class.

---

## Mutants — authored at acceptance (2026-10-15), 3/3 RED

The builder added `classification` to `ingestion/corpus.py`'s `_CORPUS_SCHEMA` (`4bf9b2db2`), turning
`G-CCP-a` green. Against that fix:

- **`g-ccp-a-revert-classification-column.sh`** — deletes the added column back out, reproducing
  `24EXP-P1`'s own measured defect verbatim. Reds `GCCPa_corpus_chunk_parity`.
- **`g-ccp-b-diverge-corpus-parent.sh`** / **`g-ccp-c-diverge-corpus-chunk-source.sh`** — NOT the
  harness-breaking candidates this section originally proposed (comparing the wrong table, dropping the
  length check). A REAL, independent divergence in each control table — the same class of drift
  `24CORPUS-P1` named as systemic, applied to the table G-CCP-a never looks at — is the stronger mutant:
  it is a bug a person could actually ship (`docs/03`'s own test for a mutant), and it still proves what
  a harness-breaking mutant would ("G-CCP-b/-c can fail; they are not vacuously always-green"), without
  needing a separate harness-sabotage mutant on top. Reds `GCCPb_corpus_parent_control` /
  `GCCPc_corpus_chunk_source_control` respectively.

```
$ sh scripts/mutants.sh --apply-all gates/corpus-chunk-parity
mutant applied: ingestion/corpus.py's corpus_chunk reverted to 12 columns, classification dropped
  g-ccp-a-revert-classification-column.sh: RED  (gate TestCorpusChunkParity/GCCPa_corpus_chunk_parity caught it, -tags 'gate'; GREEN before the mutation)
mutant applied: ingestion/corpus.py's corpus_parent.loc_start diverges from store.go's (TEXT vs INTEGER)
  g-ccp-b-diverge-corpus-parent.sh: RED  (gate TestCorpusChunkParity/GCCPb_corpus_parent_control caught it, -tags 'gate'; GREEN before the mutation)
mutant applied: ingestion/corpus.py's corpus_chunk_source.seq diverges from store.go's (TEXT vs INTEGER)
  g-ccp-c-diverge-corpus-chunk-source.sh: RED  (gate TestCorpusChunkParity/GCCPc_corpus_chunk_source_control caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

## Holes (recorded)

- **Only three tables are compared.** `corpus_embedding`'s deliberate asymmetry is argued in §1; if a
  FOURTH shared table is ever added to both schemas, this gate will not notice it exists until added to
  `sharedTables` by hand. No mechanism here discovers "every table both files declare" automatically —
  doing so would mean parsing `_CORPUS_SCHEMA` or `sqlite_master` for table NAMES first, which is a
  different (and larger) property than the one `24CORPUS-P1` named.
- **The INSERT statement, not just the CREATE TABLE, is a second place drift can hide** (see "What this
  gate cannot see" above) — recorded, not gated, pending a finding that actually reaches it.
- **`24CORPUS-P1`'s own OPEN-FINDINGS row is minimal** (two file paths, no narrative) — this CONTRACT and
  `24EXP-P1`'s own evidence (`AUDIT-FINDINGS-2026-10-12-EXP-L2.7.md`) are the fuller record; nothing here
  amends either finding's row, which stays the operator's/adjudicator's to close.

## Change log

*Created 2026-10-15 for `OPEN-FINDINGS` `24CORPUS-P1`/`24EXP-P1`. An empty table is the honest state.*

| Date | Change | Reason |
|---|---|---|
| 2026-10-15 | Unit authored: `G-CCP-a` (RED), `G-CCP-b`/`-c` (GREEN, controls). | Initial authoring, gate-first, against `24CORPUS-P1`/`24EXP-P1`. |
| 2026-10-15 | ACCEPTED: builder greened `G-CCP-a` (`4bf9b2db2`); 3/3 mutants authored and RED (`--apply-all`). | Mutant pass. Deviated from this file's own proposed G-CCP-b/-c mutants (harness-breaking) in favour of real-divergence mutants — recorded reason in the section above. |
