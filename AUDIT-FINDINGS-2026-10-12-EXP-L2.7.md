# AUDIT-FINDINGS-2026-10-12-EXP-L2.7 — prover pass, `surface/export` tree

*First prover pass on this tree (no prior `EXP` row in `AUDIT-LOG.md`). Scope per the tree addendum:
L2.7 / L3.6 only. L2.7 (`services/classification`) is the only ACCEPTED unit at HEAD (`2de7f7087`);
L3.6 (`services/export`) is an uncommitted builder round, not yet accepted, so it is read for context
only — no finding is filed against it this pass.*

## Finding `24EXP-P1` — real ingestion never writes a classification, so L2.7's own invariant
("`""` is never a valid Mark... in storage") is broken on the only path that writes `corpus_chunk` today

**Where.** `ingestion/corpus.py`'s `_CORPUS_SCHEMA` (lines ~24-42) — the Python writer's own
`CREATE TABLE IF NOT EXISTS corpus_chunk` — was not updated to add the `classification` column that
`services/knowledge/store.go`'s matching DDL gained in `b0e20df20`. Both declarations are documented,
in both files, as needing to stay in sync: `corpus.py`'s own module docstring says "It replicates the
corpus schema the serving store reads BYTE-FOR-BYTE so the Go store's `migrate()` (`CREATE ... IF NOT
EXISTS`) is a no-op over it"; `services/knowledge/corpus_schema.go:97` and `ingestion/corpus.py:53`
both cite `24CORPUS-P1` by name as "exactly this trap." `24CORPUS-P1` is itself a pre-existing OPEN
finding in the main tree's ledger stating, verbatim, "**NOTHING ENFORCES THIS**... no gate compares
[the two declarations]."

**The property claimed.** `gates/L2.7/CONTRACT.md` §0: "every document entering the sealed store
carries a classification... fail-closed if neither exists." `classification.go`'s own doc comment on
`Mark`: `"" is never a valid Mark on the wire or in storage`. `G-L27-c1-wire`'s header: "`/v1/library`
has the field for every document; none empty."

**The effect measured.** Ran the REAL writer, not a stand-in: called `ingestion.corpus.write()`
directly (the same function `ingest_dir`/`main` call) with one minimal `ChunkRow`, producing a
`store.db` exactly as real ingestion would.

```
$ python3 -c "... ingestion.corpus.write('/tmp/prover_l27_store.db', [row], []) ..."
wrote store.db via the REAL ingestion/corpus.py writer

$ python3 -c "... PRAGMA table_info(corpus_chunk) ..."
columns: ['id', 'doc_id', 'text', 'retrieval_text', 'provenance', 'injection_tag', 'loc_start',
          'loc_end', 'loc_page', 'parent_id', 'ingest_id', 'ingest_time']
has classification: False
```

Then opened that exact file with the real Go `Store.Open` (disposable white-box probe,
`services/knowledge/prover_l27_probe_test.go`, deleted after; `git status --short` clean before/after)
and walked the real read paths `/v1/library` itself calls:

```
classCol (did Open detect a classification column on this real-ingestion file?) = false
doc_id=doc-1 chunks=1 classification=""
chunk id=chunk-1 classification="" (len=0)
```

`CREATE TABLE IF NOT EXISTS` is permanent: because `corpus.py` creates the table first and it already
has every column `corpus.py` names, `migrate()`'s matching Go statement is a no-op forever on that
file — there is no migration path that later adds the column to a store ingested this way. Every
document ingested by the actual pipeline, starting now, carries `classification=""` on the wire,
indistinguishable from (and in fact identical to) the pre-L2.7 shape — not `Unmarked`, not a refused
ingest, not any `Scheme` member. `docs/02` L2.7's "fail-closed if neither exists" does not fire at all;
nothing in the real pipeline ever calls `Resolve`.

**Why the gate and its mutants both missed it.** `G-L27-c1-wire`/`G-L27-c5-mutate`'s harness
(`gates/L2.7/g27c1c5_wire_test.go`) seeds `corpus_chunk` with its OWN `CREATE TABLE` statement, which
already names `classification TEXT NOT NULL DEFAULT ''` and populates it with real marks via raw SQL
(`l27SeedRows`) — explicitly, by the CONTRACT's own design (`gates/library-scoped-reads`'s seeding
idiom, reused "because standing the daemon up twice... would cost without buying independence"). That
is the correct choice for proving C1/C3/C4/C5 as pure-function and read-path properties, but it never
exercises the ONE write path that matters in production: nothing in this unit's gates calls
`ingestion/corpus.py`'s real writer. `docs/06-AUDIT.md` §0's shape exactly: the gate observes a proxy
(a hand-seeded fixture that already has the column and the value) for the effect (`docs/02`'s "every
document entering the sealed store carries a classification"). The CONTRACT itself anticipated and
explicitly disclaimed the connection (§1: "Wiring it to a real document's real machine-readable mark...
is the builder's job and is NOT specified here"; §3: "`ingestion/` is Python and out of scope for a Go
gate") — correctly scoping WHO owns the wiring, but the wiring was never done by anyone, in either
tree, and nothing currently measures that it's missing. `24CORPUS-P1` already named this exact
failure class as systemic and unenforced; this is that class's first live instance since it was filed.

**Reachability / blast radius.** 100% of documents ingested through the shipped pipeline from this
commit forward, with no error, no warning, and no gate catching it — `just tripwire`'s deterministic
subset does not run `gates/L2.7` against a real-ingestion-produced store either (checked: the gate's
own harness is self-contained and never invokes `ingestion/corpus.py`). L3.6 (export) consumes this
same classification for its banner (`CONTRACT.md` §0: "L2.7 makes... L3.6's `E4` possible"); an export
banner computed from an all-`""` corpus either reports an empty/degenerate classification on every
export or (if `classification.Max` is ever handed `""` and errors, since `""` is not `Valid`) breaks
export outright — neither was reachable from inside `gates/L2.7`'s own scope to confirm this pass, and
is flagged rather than assumed. This is a live product-invariant gap (docs/02 L2.7's whole point —
sealed documents carry a mark — does not hold for a single real document today), not a hypothetical
one feature away.

**Not this tree's to fix.** `ingestion/corpus.py` is explicitly out of scope for this tree's Go-only
gates (addendum §0: "a gate in this tree that calls Ollama, the entailer or the reranker is almost
certainly wrong" — and more directly, CONTRACT.md §3's own scoping). Recorded here because the gap is
inside what L2.7 claims to deliver, discovered by execution against the unit this tree DID accept.

**Shape of the fix (a property, not code).** Either (a) `ingestion/corpus.py` gains the
`classification` column in its own `_CORPUS_SCHEMA` AND a call that derives a `Mark` via
`classification.Resolve` equivalent logic (Python has no access to the Go package, so this is a
parallel implementation, not a shared one — itself worth flagging as a second instance of exactly what
`24CORPUS-P1`'s "hold the canonical DDL/logic in ONE place" direction was trying to avoid) and refuses
to write a chunk fail-closed per C2 when no mark is derivable; or (b) `24CORPUS-P1`'s own fix direction
("add a gate that compares the two `CREATE TABLE` strings byte-for-byte and fails on divergence") is
built FIRST, so this class of drift is caught mechanically the next time either schema changes, and
L2.7's own acceptance is amended to require a gate that round-trips a REAL `ingestion/corpus.py`-written
store through the real HTTP door (the same `24COND-GATELIVE-1` discipline `gates/L2.7/CONTRACT.md`
already invokes for its own wire test, just pointed at the real writer instead of a raw-SQL fixture).
Whichever is chosen, "L2.7 is done" should not be read as true until at least one gate exercises the
production writer, not only a fixture that pre-supplies the column.

## Cleared this pass

- **C1/C2/C3/C4 as pure functions** (`services/classification/classification.go`) — read against
  `CONTRACT.md` §2's branch table line by line; `Resolve`, `Max`, `Valid`, `NewScheme` match the frozen
  signatures exactly, including the documented edge cases (out-of-scheme machine mark never falls
  through to operator mark; `Max`'s own named mutant class — swap max→min — is the one thing this pass
  did NOT re-derive, since the reviewer's own mutant (`g-l27-c3-max-to-min`, `CONTRACT.md` §5) already
  covers it and re-running an identical probe buys nothing).
- **The conditional-column read path** (`classCol` detection, `services/knowledge/store.go`'s
  `classificationColumnPresent`) is itself correct and honest for what it does: it never defaults an
  absent column to `Unmarked` (confirmed in the same probe run above — `classification=""`, not
  `"UNMARKED"` — which is the right failure mode given the gap this finding describes; defaulting to
  `Unmarked` would have been the worse, silently-wrong alternative the package's own doc comments warn
  against).
- **C5 (no mutation path)** — confirmed by reading, not independently re-probed: `cmd/scd/main.go`'s
  wiring is read-only (`libraryRow`/`libraryDocRow` gain a field; no handler writes `classification`),
  and the builder's own report records `grep`-confirmed zero production callers of any mutating path.
  Consistent with `G-L27-c5-mutate`'s own gated assertion.

## Tripwires (§3)

Out of this tree's reach by the addendum's own scoping (seal/sandbox/provenance/record-append-only/
loopback-auth are main-tree product invariants; L2.7/L3.6 touch none of them — confirmed by this pass's
own reading of the diff, which stays inside `services/classification`, `services/knowledge`,
`cmd/scd/main.go`'s library handlers, and `core/auth.Gate`). Ran the two commit-time integrity checks
this tree's `CLAUDE.md` names regardless:

```
sh scripts/citations.sh --check   # CENSUS: cited=420 resolving=415 declared=0 violations=0
sh scripts/lineage.sh --check     # files=416 json-bindings=11 violations=0
```

Both clean. No full `just tripwire` run this pass (out of tree scope per addendum; the uncommitted
`services/export`/`core/auth.go` state is the builder's own in-progress round, not something this pass
should disturb by forcing a tripwire run that the addendum's own hook already gates at commit time).

## Probe classes run this pass

1. **Execute the real writer, not the fixture** — the one class that found the finding above:
   called `ingestion/corpus.py`'s production `write()` directly and inspected the resulting schema and
   the Go store's read of it, rather than trusting the gate's self-seeded fixture.
2. **Re-derive the pure-function contract by hand** — read `classification.go` against
   `CONTRACT.md` §2's branch table for a silent divergence; none found.
3. **Trace the wire-through diff for a read/write seam** — `git show b0e20df20` read in full against
   the CONTRACT's own "what this unit does NOT own" (§3) to find exactly where responsibility was
   handed off and whether anything caught the handoff being incomplete; this is what surfaced
   `24CORPUS-P1`'s connection.

Not run this pass: a LIVE replay through the real daemon's HTTP door for L2.7 specifically (the probe
went through the Go store API directly, which is the same code `/v1/library`'s handlers call — judged
sufficient given `24EXP-P1`'s mechanism is entirely inside `Store.Open`/`classCol`, upstream of HTTP
serialization, and the existing gate `G-L27-c1-wire` already proves the HTTP layer forwards whatever the
store returns faithfully). If a future pass wants the full HTTP round-trip against a real-ingestion
store, that is cheap to add and would strengthen, not change, this finding.
