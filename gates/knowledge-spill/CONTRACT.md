# `gates/knowledge-spill` — AN ERROR IS A VALUE THAT COMES TO REST ON DURABLE STORAGE: the frozen contract

*Written by the reviewer against `OPEN-FINDINGS.md` `24SPILL-P4` (LOW on reach, `24SPILL-P1`'s HIGH value
and HIGH channel; prover pass 81; **OPEN · BUILDER — gate first: REVIEWER**) and
`REPORT-24SPILL-P1-P3-builder.md` `H-b50-7`. The finding's own text is the specification; nothing here
restates `docs/`.*

---

## 0. THE DISCIPLINE BREACH, DECLARED FIRST

`services/knowledge` exists and is long since built, so this gate was authored **after** the code — the
disease `docs/03` §4 exists to prevent. It is authored anyway because the row is live and routes the gate to
the reviewer explicitly.

**The mitigation, so it can be checked rather than trusted:** this gate **names nothing in the
implementation**. It does not name the table whose absence triggers the leak, it does not name the failing
function, it does not name an error string, and it does not assert that any particular error exists. It
enumerates the storage objects **the product itself created**, removes each in turn, asks the product the
same ordinary question, and reads what came back. A gate that named `corpus_chunk_source` would be a
restatement of today's schema and would go green the day the schema moved — which is the specific way an
after-the-code gate fails. `REVIEW-r48-*.md` records this as the reviewer's own breach.

## 1. The property, in the finding's own words

> **THE CLASS b50 CLOSED AT TWO CALL SITES HAS A THIRD MEMBER, AND THE SWEEP COULD NOT SEE IT BECAUSE IT IS
> NOT A FORMAT ARGUMENT — IT IS AN ERROR STRING.** […] **FIX SHAPE (a property, not code): the perimeter is
> a property of the VALUE, not of the CALL SITE, so it must be enforced where the value is born — *no error
> returned by the corpus read path embeds a chunk id, document id or provenance string*.**

| | |
|---|---|
| **`G-KSP-a`** | **No error returned by the corpus read path embeds a chunk id, document id or provenance string.** |

**One clause, one gate.** The row states one property and there is no second, independently-failing half to
split out.

## 2. Why the property is asserted HERE and not one more time at the channel

`gates/operator-log` `G-OPLOG-c` already asserts the effect — a mission identity in a product-written file
outside the seal — and it is the right shape for what it owns. It cannot own this:

- **It drives ONE route** (`/v1/provision/ingest`). This is the **ask** path.
- **`gates/known-set` cannot reach the emitter** for `H-ks-5`'s recorded reason: an unexported method of
  `package main`.
- **All three of `gates/operator-log`'s accepted mutants perturb DELIVERY; this is PAYLOAD.**

So the gate goes where the value is **born**, which is also where the fix has to go. That is `H-b50-7`'s *"at
their source types"*, one package earlier than b50 placed it.

## 3. The frozen surface

The gate imports `superconductor/services/knowledge` and uses only this. A signature drift means the gate
does not compile, and a gate that does not compile is red.

```go
func Open(path string) (*Store, error)
func (s *Store) Retrieve(ctx context.Context, q RetrieveQuery) ([]Chunk, error)
func (s *Store) Close() error
type RetrieveQuery struct{ Text string; TopK int }
type Chunk struct{ ID, DocID, Provenance string; Sources []SourceRef; ... }
```

It also drives **`scripts/ingest.sh`**, the ingestion seam already frozen by `gates/L2.4/CONTRACT.md` §2.
**The gate does not write a corpus row itself, and that is a clause.** The identifier under test has to be
the one the PRODUCT composes; a gate that manufactured it would be asserting over its own guess about a
format — see §5, where that guess is exactly what went wrong upstream.

## 4. `G-KSP-a` — the shape, and the four clauses that stop it being agreed with

**The fault is DISCOVERED, never named** (r47). Every table and view in the product's own store file, taken
from `sqlite_master`, removed one at a time.

**TWO WHENS, AND THE SECOND IS THE ONE THAT REACHES.** Removing an object *before* `Open` is repaired by the
product itself — `Open` creates the corpus schema idempotently, so the table returns empty and the read path
never notices. **A gate with only that family is GREEN on this finding**, and the reviewer shipped exactly
that gate first and measured it green (`REVIEW-r48-*.md`). Removing the object *after* `Open` is the
"already-migrated store" of the finding's transcript, and is what an IO error, a corruption, or an exhausted
scratch device look like from the read path.

**Clause 1 — THE DETECTOR IS BUILT FROM WHAT THE PRODUCT RETURNED.** The identifiers searched for are the
row's three named things (chunk id, doc id, provenance, plus per-source doc ids) **harvested from the
ordinary ask**, not a canary shape the reviewer chose. §5 is why.

**Clause 2 — THE CONTROL RUNS FIRST AND IS THE PRODUCT'S OWN CLEAN PATH.** The unbroken ask must succeed,
return chunks, and the fixture document's name must be present in them. All the assertions below are
ABSENCES; an absence over a store that never held the secret is true and worthless (`docs/04` #3).

**Clause 3 — ANTI-VACUITY ON FAILURE ITSELF.** The gate FAILS as INCONCLUSIVE if **no** injected fault
produced an error from the product. This gate asserts a property of error TEXT; with no errors it asserted
nothing while reporting clean.

**Clause 4 — THE FALSE-POSITIVE GUARD ERRS THE UNSAFE WAY, AND SAYS SO.** Identifiers shorter than 12
characters are not searched for, because a two-character doc id would match half of sqlite's error
vocabulary and make this gate a random red. That errs toward NOT reporting a leak — the unsafe direction —
which is why clauses 2 and 3 are not optional.

**The matrix is PRINTED, pass or fail** (r37).

**What this gate does NOT assert:** that any particular fault is reachable in the field, that the
enumeration of faults is complete, or that the corpus read path must stop knowing identities. `Retrieve`'s
whole job is citation (`gates/L2.2` `G2.2e`), so **an implementation that made the error clean by making the
chunk anonymous reds this gate's own control, deliberately.**

## 5. ⚠️ A MEASURED CORRECTION TO THE ROW, AND IT CHANGES THE ARGUMENT WITHOUT CHANGING THE VERDICT

`24SPILL-P4`'s transcript shows the leaked chunk id as `corpus:OPORD-BRAVO-KANDAHAR-TS-SCI-20260801.pdf#1` —
a **filename**. Driven through the product's own ingestion seam, a `corpus_chunk` id is
**`sha256(chunk text)`** (`ingestion/ingest.py:144`), and this gate measured exactly that:

```
knowledge: loading per-source locators for chunk
"d8b0be50305f290af3aabcf38f82c92859dc4df20520a542be722d6f44b38308": SQL logic error: no such table …
```

**So the row's stated harm — "a document identity coming to rest in plaintext" — is not what the product
leaks here.** It leaks a content digest. Three consequences, all load-bearing:

1. **A gate built around a canary planted in a document's NAME would have been GREEN on the id half of its
   own row.** That is why clause 1 harvests identifiers from the product instead. **This is the same trap
   `24SPILL-P5` caught the builder in one level down: the natural fixture holds fixed the very axis the
   defect lives on.**
2. **The finding survives, on b50's own argument.** `core/opaque` keys its handle under a per-process
   CSPRNG key precisely because *"a bare digest of a document filename is low-entropy enough to confirm by
   guessing"*. An unkeyed `sha256` of a chunk's text is the same object: a **confirmation oracle**. Anyone
   holding a candidate document can chunk it, hash it, and learn from a captured `target.log` that this box
   held that document — the corpus-membership fact the seal exists to protect. **The grade (LOW on reach)
   stands; the value is a weaker secret than the row claims and a real one.**
3. **The row's other two named things are one line away.** `doc id` and `provenance` **are** filenames, and
   the same `fmt.Errorf` habit applied to a chunk's source would put them on `target.log` verbatim. The
   property is written over all three for that reason, not just the one that leaks today.

**The reviewer does not edit `OPEN-FINDINGS.md`.** This section is the record; `REVIEW-r48-*.md` carries it
to the operator.

## 6. `G-KSP-b` — A SECOND GATE JOINS A FROZEN UNIT, AND THE REASON IS THAT ITS PREDICATE IS A DIFFERENT PREDICATE

*Added at reviewer round r49 against `OPEN-FINDINGS.md` `24SPILL-P7` (LOW on reach — mechanism CERTAIN and
measured, trigger UNPROVEN in the field; prover pass 82; **OPEN · BUILDER — gate first: REVIEWER**).*

| | |
|---|---|
| **`G-KSP-b`** | **No error returned by the corpus read path embeds the contents of a corpus CELL, in any role.** |

**WHY THIS IS NOT A WIDENING OF `G-KSP-a`, AND THE DISTINCTION IS THE FINDING.** `G-KSP-a` asks *does the
error name the CHUNK?* — it harvests the identifiers the product returned and searches for those, which is
what makes it red on `24SPILL-P4` and what makes it a good gate. **A gate that asserts "the IDENTITY is
absent" is satisfied by a line that discloses a CELL**, and no amount of care inside `G-KSP-a` would have
changed that: the fix's predicate and the property's predicate are not the same predicate. `24SPILL-P7`'s
own words for it — *the perimeter is a property of where a byte CAME FROM, not of the slot it occupies in a
message* — are a different perimeter, so they are a different gate. The unit's §0 freeze is not disturbed:
`G-KSP-a` is untouched, its assertions unchanged, its mutants unchanged.

**THE TARGETS ARE DISCOVERED, NEVER NAMED.** Every INTEGER-declared column of every table the product
created, from `sqlite_master` joined to `pragma_table_info`, poisoned one at a time with a corpus-shaped
string, followed by the same ordinary ask. Naming `loc_start` would make the gate a restatement of today's
schema, green the day a fourth locator field arrives.

**⚠️ THIS GATE PLANTS, AND §3's "the gate does not write a corpus row itself" CLAUSE DOES NOT REACH IT —
which is a limitation to state rather than a distinction to hide behind.** That clause exists because the
IDENTIFIER under test must be the one the product composes. Here the value under test is a CELL, and there
is no exported corpus write path on `Store` at all: ingestion writes the file directly, so the gate takes
the privilege ingestion has. The prover said the same in the row and this contract repeats it rather than
smoothing it: **no ingest has been measured producing a non-integer locator.** What licenses the plant is
that nothing between the extractor and the INSERT enforces the type — `ingestion/corpus.py` annotates
`loc_start: int` on a dataclass and Python does not enforce annotations at runtime — and that the path
least likely to yield clean integers is the paginated/OCR (Docling) locator, which `docs/02` L2.4 marks
LIVE and the suite exercises least. **The row is graded LOW on reach and this gate does not argue with the
grade.** It asserts the mechanism, which is certain.

**The clauses.** (1) The product's own clean path runs first and must return chunks. (2) Per cell, the
poison is read back **out of the file** before the ask — a check-then-use must ask the same OBJECT, not the
same NAME. (3) The gate FAILS as INCONCLUSIVE if nothing was plantable, or if no poisoned cell produced an
error from the product. (4) A column that could not be poisoned is REPORTED as *not injectable*, never
silently skipped. (5) The matrix is printed, pass or fail.

**⚠️ A MEASURED WIDENING OF THE ROW, RECORDED BECAUSE THE REVIEWER DOES NOT EDIT `OPEN-FINDINGS.md`.** The
row names `loc_start` and two arms. Measured at HEAD, **six columns across two tables disclose, in both
frames**: `corpus_chunk.{loc_start,loc_end,loc_page}` through `Retrieve`'s own main scan (where there is no
withholding at all), and `corpus_chunk_source.{loc_start,loc_end,loc_page}` through the per-source read
(where b51's withheld identity and the disclosed cell appear in the SAME LINE). `corpus_chunk_source.seq`
and `corpus_embedding.dim` are poisoned and stay clean, which is what makes the six mean something.

## 7. Change log (`docs/06` §3)

| date | change | reason |
|---|---|---|
| 2026-08-01 | created, `G-KSP-a`, RED at HEAD | `24SPILL-P4` (**OPEN · BUILDER**, gate first: REVIEWER). §0 records the after-the-code authoring; §5 records a measured correction to the row. |
| 2026-08-01 | ACCEPTED — two mutants, both RED | reviewer round r49. `G-KSP-a` unchanged. |
| 2026-08-01 | **added `G-KSP-b`, RED at HEAD** | `24SPILL-P7` (**OPEN · BUILDER**, gate first: REVIEWER), prover pass 82. A new row with a predicate `G-KSP-a` cannot express; §6 records why it joins this unit rather than widening the existing gate or standing alone. `G-KSP-a` is not reopened. |
