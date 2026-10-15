# CONTRACT — `gates/report-scoped-retrieval` (`G-RSR`)

**Finding:** `OPEN-FINDINGS.md` `24REPORT-P1` (FEATURE-rank, `ops/conductor/ADDENDUM.md` "REPORT FROM NAMED
DOCUMENTS, SHAPED BY A TEMPLATE", 2026-10-15). **Design:** `ops/24REPORT-design/DESIGN.md` §"24REPORT-P1 —
scoped retrieval". **Pin:** the addendum names P1 as gateable NOW, "additive, inside the ratified API's own
scope rule for `/v1/library`" — i.e. the bar G-LSR already set for an additive, scale-honest scoped read is
the bar this unit holds itself to, not a lighter one.

## §0 Authoring-time orientation (read, not yet built)

The funnel is two independent arms, each retrieved wide and fused (`cmd/scd/verbs_prod.go:247-346`,
`!gate`-only, production composition): `queryAwareRetrieve` → `retrieveFunnel` calls
`store.Retrieve(ctx, knowledge.RetrieveQuery{Text: query, TopK: wideK})` (BM25, `wideK = 75`,
`verbs_prod.go:225`) and, if an embedder is wired, `store.RetrieveDense(ctx, queryVec, wideK)` (brute-force
cosine over `corpus_embedding`, `services/knowledge/dense.go:32`) — then `knowledge.FuseRRF` and
`knowledge.FusedOnlyTrim` cut to `k` (`knowledge.RerankedMax = 8`). **Neither `RetrieveQuery` nor
`RetrieveDense` has any document-scoping field today** (confirmed by reading both: `RetrieveQuery` is
`{Text string; TopK int}`, `services/knowledge/store.go:1376`; `RetrieveDense`'s only filter is
`c.provenance <> ''`). This unit does not read or predict the fix; it freezes the two additive seams a
document-scoped ask/report must exist through, and gates the one failure mode the design doc names by name:
*"restricting the funnel's candidate set BEFORE fusion (not a post-filter on the top 8 — a post-filter
starves the set)"* — generalized here to EITHER arm's own wide-retrieve cut, not only the final trim, because
a post-filter applied after `wideK` starves exactly as badly as one applied after `k`.

## §1 Scope of THIS unit — the retrieval-layer mechanism only, not the wire

`24REPORT-P1`'s full design also specifies a wire shape: `documents: [doc_id…]` on `/v1/ask` and
`/v1/report`, an unknown id refusing with a 4xx naming it, and unscoped behaviour staying byte-identical.
**That wire integration is explicitly NOT gated by this unit** — see §5 residual 1 for why (the seam it must
thread through, `cmd/scd/verbs_gate.go`'s `fixtureCorpus`/`e.retrieve`, is a single shared fixture file
roughly a dozen ACCEPTED units depend on at an exact chunk count and exact retrieval-selectivity boundary —
its own comments say so four times over: *"a sixth chunk makes retrieval selective"*, *"four other ACCEPTED
gates' own fixed fixture questions depend on NOT happening"*). Threading a new `verbEngine` field through
that file safely is real work and deserves a round that starts with it. This unit gates the layer
underneath it — `services/knowledge` — which is where the design doc's own named failure mode
("post-filter starves the set") actually lives, is independently testable with zero risk to any existing
fixture, and must be correct before the wire half can be built on top of it at all.

## §2 The properties (`RSR-1` BM25 arm, `RSR-2` dense arm, `RSR-3` regression, `RSR-4` unknown id)

**Frozen additive signatures** (the builder implements; this freezes the shape the gate below compiles
against):

- `knowledge.RetrieveQuery` gains one new field: `DocIDs []string`. Nil or empty = unscoped, byte-identical
  to today (`RSR-3`). Non-empty = the SQL `WHERE` clause (both the FTS-match branch and the no-text branch)
  restricts to `doc_id IN (...)` **before** the `ORDER BY ... LIMIT TopK` cut — not a Go-side filter applied
  to an already-capped result.
- A **new** function `func (s *Store) RetrieveDenseScoped(ctx context.Context, queryVec []float32, topK
  int, docIDs []string) ([]Chunk, error)`, sibling to `RetrieveDense`, scoped the same way: candidates
  outside `docIDs` are excluded from the scored/sorted set **before** the `topK` cut. `RetrieveDense`
  itself is left untouched — a new function, not a changed signature, because three existing call sites
  (`cmd/scd/verbs_prod.go`, `services/knowledge/zz_p43_sealed_class_probe_test.go`,
  `services/knowledge/zz_p48_destroyed_message_probe_test.go`) and one FROZEN gate
  (`gates/engine-words-seam/g_ews_engine_words_seam_test.go`) call the three-argument form today; changing
  it would force an edit to a gate this unit has no standing reason to touch.

**`RSR-1` (BM25 arm, survives a cap-defeating scale, mirrors `G-LSR-a`'s proven technique):** seed a corpus
where an UNSCOPED `Retrieve(RetrieveQuery{Text: term, TopK: wideK})` returns `wideK` rows belonging to one
document and ZERO belonging to a second, genuinely-matching document — i.e. the second document's own
matching chunk would never survive an unscoped cut at this scale. `Retrieve(RetrieveQuery{Text: term,
TopK: wideK, DocIDs: [doc-B]})` must still return doc-B's chunk. A fix that retrieves unscoped at `TopK`
and filters the Go slice by `doc_id` afterward reproduces exactly the starved-empty-result the design doc
names.

**`RSR-2` (dense arm, same shape):** seed one document's worth of chunks (`wideK` of them) whose embeddings
cosine-dominate a query vector, and a second document's one chunk with a real but weaker cosine match that
would not survive an unscoped top-`wideK` cut across the combined 76-candidate pool.
`RetrieveDenseScoped(ctx, queryVec, wideK, [doc-B])` must still return doc-B's chunk.

**`RSR-3` (regression, byte-identical unscoped):** `DocIDs` absent, nil, and `[]string{}` must all produce
the identical result, in the identical order, as calling `Retrieve`/the dense arm with no scoping concept
at all — proven against a small, cheap, mixed-document fixture (no scale needed; this is a logic check, not
a capacity one).

**`RSR-4` (unknown id refuses by absence, never widens):** `DocIDs: [doc-id-that-does-not-exist]` returns
zero rows and no error — never falls back to the unscoped result. (The wire-level 4xx *naming* the unknown
id is `§1`'s residual; at this layer "no matching rows" is the correct and sufficient primitive the wire
layer will build the 4xx check on top of, by comparing the requested ids against `DistinctDocIDs`.)

## §3 Harness

Pure `services/knowledge`-level Go tests, no daemon, no HTTP, no model — `knowledge.Open(path)` against a
fresh `t.TempDir()` file, then raw `database/sql` INSERTs into `corpus_chunk` (for `RSR-1`/`RSR-3`/`RSR-4`)
and `corpus_embedding` (for `RSR-2`, which `Open` does not create — `CREATE TABLE IF NOT EXISTS
corpus_embedding (chunk_id TEXT PRIMARY KEY, dim INTEGER, embedding BLOB)`, `ingestion/corpus.py`'s own
DDL, reproduced here because `Open` never creates it — ingestion-owned, `services/knowledge/dense.go`'s own
comment). `corpus_fts` itself does not need manual `CREATE VIRTUAL TABLE`: `knowledge.Open` already ensures
it exists (`services/knowledge/corpus_schema.go`'s `corpusIndexDDL`, confirmed by `gates/corpus-live` and
`gates/seal-corpus` both inserting into it directly post-`Open` with no prior `CREATE`) — only the INSERT
into `corpus_fts(rowid, retrieval_text)` alongside each `corpus_chunk` row is this harness's own job, same
idiom both of those gates already use.

## §4 Fixture shapes

**`G-RSR-a` (`RSR-1`):** `filler-doc` — 75 chunks (`wideK`), each `retrieval_text` exactly `"rsrterm"` (a
nonce token used nowhere else in this corpus or any other gate's fixtures, checked at authoring). `doc-b` —
1 chunk, `retrieval_text` `"rsrterm padded with twenty more unrelated filler words so bm25's length
normalisation ranks it below every single-word filler-doc row"`. Assert: unscoped `TopK: 75` returns 75
rows, all `filler-doc`, zero `doc-b` (the starvation premise, measured before trusting it). Scoped to
`doc-b` at the same `TopK: 75` returns exactly 1 row, `doc_id == doc-b`.

**`G-RSR-b` (`RSR-2`):** `filler-doc` — 75 chunks, 4-dimensional embeddings `[1,0,0,0]` (cosine 1.0 against
query vector `[1,0,0,0]`). `doc-b` — 1 chunk, embedding `[0.6,0.8,0,0]` (cosine 0.6 against the same query
vector — real, positive, but strictly below every filler row, so it ranks 76th of 76 and is cut by an
unscoped `topK: 75`). Assert: unscoped `RetrieveDenseScoped`-equivalent — i.e. calling the arm with no
`docIDs` restriction at `topK: 75` — returns 75 rows, all `filler-doc`. Scoped `RetrieveDenseScoped(ctx,
[1,0,0,0], 75, [doc-b])` returns exactly 1 row, `doc_id == doc-b`.

**`G-RSR-c` (`RSR-3`):** 3 chunks across 2 documents, a term both can plausibly match, `TopK` small (e.g.
5). Assert `Retrieve` with `DocIDs` unset, `DocIDs: nil` (explicit), and `DocIDs: []string{}` all return the
identical ordered id list.

**`G-RSR-d` (`RSR-4`):** the `G-RSR-a` corpus, scoped to `DocIDs: ["does-not-exist"]`. Assert zero rows, nil
error.

## §5 NAMED RESIDUALS

1. **The wire integration — `documents` on `/v1/ask`/`/v1/report`, the unknown-id 4xx, and threading a
   scope through `verbEngine`/`e.retrieve` (both the `!gate` and `gate` compositions) — is NOT this unit.**
   See §1. Recommended shape for the follow-up unit, recorded so it is not re-derived: add `verbEngine`
   field `retrieveScoped func(query string, k int, docIDs []string) []knowledge.Chunk`, additive and
   nil-able, so every EXISTING closure in `cmd/scd/verbs_gate.go` (`plainRetrieve`, `scaleSeededRetrieve`,
   `fuseSeededRetrieve`, and the `fixtureCorpus`/selectivity invariants four separate comments protect) is
   untouched; `retrieveKnown` calls `e.retrieveScoped` only when the request named a non-empty scope, else
   falls through to today's `e.retrieve` byte-for-byte. The gate-build fixture closure for
   `retrieveScoped` can be `plainRetrieve(query, k)` then filter by the existing per-chunk `DocID` the
   fixture corpus already carries — a Go-side post-filter is fine THERE because the fixture corpus is 7
   chunks, not `wideK`; the scale property this unit proves is `services/knowledge`'s alone, not the
   fixture's.
2. **The dense arm's "no-text" `RetrieveQuery` branch (`store.go`'s `ELSE` query, no `Text`) is not
   fixture-tested for `DocIDs` scoping**, only asserted as part of the frozen signature in §2. Production
   never calls the funnel's BM25 arm without `Text` (`verbs_prod.go:268` always sets it), so this is a
   consistency requirement on the signature, not a load-bearing path `/v1/ask`/`/v1/report` reach today.
3. **`24REPORT-P2`/`P3` (the template input, per-section composition) are untouched — not this unit, not
   this design doc's other two rows.**

## §6 THE OWED CERTIFYING MUTANTS (at acceptance, not now)

No mutant is owed at authoring — `DocIDs` and `RetrieveDenseScoped` do not exist, so `G-RSR-a`/`b`/`d` are
RED by construction (the field/function do not compile) and this is correct per `docs/03`. At acceptance,
once the builder implements both seams, the predicted mutants are:

1. **`grsr-a-filter-after-cap`** — implement `DocIDs` as a Go-side filter applied to the result of an
   UNSCOPED `Retrieve(TopK: wideK)` call, rather than a SQL `WHERE doc_id IN (...)` clause evaluated before
   `LIMIT`. `G-RSR-a` must go RED (green-before) — `doc-b`'s chunk never survives the unscoped cut to be
   filtered from.
2. **`grsr-b-filter-after-cap`** — same mutation, dense arm: score/sort the full unscoped candidate set,
   trim to `topK`, then filter by `doc_id`. `G-RSR-b` must go RED for the identical reason.
3. **`grsr-d-widen-on-miss`** — implement an unknown/empty-match `DocIDs` scope as "fall back to
   unscoped" instead of "return zero rows". `G-RSR-d` must go RED (the scoped-to-nothing call would start
   returning `filler-doc` rows).

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 1 | 2026-10-15 | Unit created. `RSR-1`/`RSR-2`/`RSR-3`/`RSR-4` frozen against `services/knowledge` only (wire integration named OUT of scope, §5 residual 1, pending a safer round against `cmd/scd/verbs_gate.go`'s shared fixture); four arms, three mutants predicted. | `OPEN-FINDINGS` **`24REPORT-P1`** (FEATURE-rank), pinned gateable now by `ops/conductor/ADDENDUM.md` (2026-10-15). |
