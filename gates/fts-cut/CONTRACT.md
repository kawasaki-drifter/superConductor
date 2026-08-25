# gates/fts-cut — CONTRACT

**Unit:** the retrieval cut. **Subject:** `services/knowledge.ftsQuery` and the funnel it feeds.
**Finding:** `24INGEST-P5`. **Authority:** docs/02 L2.4 · docs/00 §2.

## 1. The property

A question whose content words identify a chunk must not lose that chunk to chunks admitted by its
**function words**.

That is a statement about the **cut**, not about any mechanism for producing it. `ftsQuery` currently
drops English function words before its OR-join; it could instead weight by IDF, require content terms
with `AND`, or abandon the disjunction entirely. Each of those passes this unit on its merits. A gate
that pinned the stopword list would forbid its own replacement (r47), so none of these tests reads it.

## 2. Why this needed a gate of its own

Every other gate in the suite was **true** while the defect was live. The chunk was ingested; its
locator was exact; its digest matched; provenance was present; the veto was correct about the chunks
it was handed. The failure sat between retrieval and the model — a fact that was *in the corpus* and
*in the index* and reached nothing — and it surfaced to the operator as the appliance calmly stating
that the corpus does not contain something it does contain.

Measured (2026-08-25, 361-chunk `docs/` corpus): `"the"` alone matched 345 chunks; the answer chunk
`| Go | **1.26.4** |` ranked **7** against `FinalMax = 5`.

## 3. The fixture is `docs/`, deliberately

A synthetic corpus was built first and **did not reproduce the defect**. In a small fixture the content
word "Go" appears only in the answer, so its IDF is high and the answer wins at rank 1 unconditionally.
Loading the crowd with "Go" to drop that IDF over-corrected and sank the answer to last.

The defect lives in a **ratio** — how common the content word is across the corpus, against how short
the answer chunk is. Hand-tuning a fixture into that band yields a gate that tests the tuning. `docs/`
is the corpus the finding was measured on, it is already in the tree, and it moves as the product moves.

The cost is accepted: this unit is `//go:build gate && livegate` because ingestion mandatorily embeds.

## 4. The arms

| arm | asserts | inconclusive when |
|---|---|---|
| **G-FTS-a** | the answer chunk ranks within `FinalMax` for its question | `docs/` no longer states the fact, or the question admits no crowd |
| **G-FTS-b** | an all-function-word question retrieves *something*, and does not error | — |
| **G-FTS-c** | a question about a docs/ term that is also a function word still retrieves | — |

G-FTS-a skips rather than fails when its premise is gone: an assertion about a fact the corpus lacks is
vacuous, and reporting that as a product failure would misname the fault.

G-FTS-b and G-FTS-c exist because of the **obvious fix and the obvious way to get it wrong**. Dropping
function words invites two defects: emptying the MATCH expression for a question made only of them
(a poor question must give a poor answer, never a broken one), and eating a word that is a function
word in English but a **content word in a mission corpus** — which fails silently, because the chunk is
present and the query is well-formed and the answer simply never appears.

## 5. Certifying mutant

`mutants/gfts-a-or-joins-every-term.sh` restores the unfiltered OR-join.

Measured: **G-FTS-a RED** (answer at rank 7, the same number the finding recorded), **G-FTS-b and
G-FTS-c GREEN** — so the mutant exercises the crowding axis alone and not retrieval in general.

## 6. Change log

| # | date | change | consequence |
|---|---|---|---|
| 1 | 2026-08-25 | Unit created with G-FTS-a/b/c and its certifying mutant. Fixed the cut against function-word crowding, and fixed in place the two failure modes the fix invites. | **OPEN-FINDINGS `24INGEST-P5`** gated. |
