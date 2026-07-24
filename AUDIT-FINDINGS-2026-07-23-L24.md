# AUDIT FINDINGS — 2026-07-23 (L2.4 ingestion)

Out-of-loop pass over the newly-accepted L2.4 unit, HEAD `473cbac`. **Reason this pass exists:** only invariant
**(b)** (injection tags travel) was gated before the build. `PROPOSAL-L2.4-GATEABLE.md` §2 listed five; the
reviewer authored one; the builder then built the pipeline, and its own HOLES note says the build *"forecloses
(a)/(c)/(d)/(e) gate-window."* The reviewer subsequently declined to late-author them as *"shaped-to-code
disease."* So four invariants are observed by nothing. This pass measured them by hand.

**Provenance of the error, first.** The reviewer authored exactly one gate because **this audit told it to**:
`PROPOSAL` §2 ends *"If only one gate is authored from this proposal, author (b)."* That sentence was meant as
a priority ordering under scarcity and was read — reasonably — as a sufficiency claim. The foreclosed gate
window is a direct consequence of my wording, not of reviewer laziness.

---

## F1 — HIGH — dedup silently destroys provenance: an ingested document can vanish from the record entirely

**Measured.** Corpus of three text files: `doc1.txt` and `doc1-copy.txt` byte-identical, plus `doc2.txt`.
After `scripts/ingest.sh`:

| Query | Result |
|---|---|
| `select count(*) from corpus_chunk` | **2** (dedup works — 3 docs → 2 chunks) |
| `select doc_id, provenance from corpus_chunk` | `doc1-copy.txt`, `doc2.txt` |
| `select count(*) … where provenance like '%doc1.txt%'` | **0** |

`doc1.txt` was ingested successfully and is recorded **nowhere**. The chunk is attributed to whichever
duplicate the pipeline happened to process last. Dedup collapses content *and* provenance together, but only
content is genuinely duplicated — the sources are distinct facts and one is discarded.

**Why this is HIGH for this product specifically.** `docs/00`'s standing invariants are that provenance classes
never launder and citations trace to source. An operator asking *"which of my documents says the team reached
the ridge at 0600?"* gets one document when two said it. That is not a fabrication — it is an **omission
presented as complete**, which is the same family and arguably worse, because nothing on the surface signals
that a source was dropped. The corpus is also the substrate for the evidentiary record and for S.6's citation
accuracy: a metric computed over a store that silently loses sources measures the wrong thing.

**Shape of the fix (builder's, once gated):** chunk-to-provenance is **many-to-many**, not one-to-one. One
deduplicated chunk, N provenance rows. Dedup should collapse `corpus_chunk` while *accumulating* provenance.

## F2 — MEDIUM — provenance is filename-only: no locator, no ingest identity

`provenance` is byte-identical to `doc_id` (both `doc1-copy.txt`). `PROPOSAL` §2(a), from `docs/02` L2.4's
"mandatory provenance", asked for **source, locator, and ingest identity**. Only source is present. There is
no offset/page, so a citation can name a document but cannot point inside it, and no ingest timestamp or
run identity, so the corpus cannot say *when* or *by which provisioning run* a chunk entered. S.6's citation
accuracy needs the locator to be measurable at better than whole-document granularity.

## Measured PASS — recorded so they are not re-derived

- **(c) dedup** — 3 documents → 2 chunks. Works (the provenance side-effect is F1, not a dedup failure).
- **(d) embeddings** — 2 chunks, 2 embeddings, `dim=768`, `length(embedding)=3072` = 768 × float32. Present,
  dimensioned, consistent with the provisioned Nomic embedder. `corpus_embedding` FK-references
  `corpus_chunk(id)`; `corpus_fts` (FTS5) is populated alongside.
- **(e) fail-closed on partial ingest** — a corpus of one good document plus one undecodable binary exits
  **non-zero and leaves no store at all**. No half-provenanced corpus. This is the strongest of the four.

## On "shaped-to-code disease" — the objection is right in principle and too strong here

The reviewer is correct that a gate written after the code risks encoding the code's contours. But the test
for contamination is available and decisive: **a gate that is RED at HEAD cannot have been shaped to the
implementation it fails.** F1's gate — *every source document that contributed a chunk is recoverable from the
store* — is red at HEAD right now, from the frozen text of `docs/02` L2.4 and `PROPOSAL` §2(a), and would have
been red if written before a line existed. Authoring it is not late-gating; it is gating a defect.

The objection retains full force for **(d)** and **(e)**, which pass today: gates authored for them now would
be regression guards written with knowledge of the implementation, and should be **recorded as such** rather
than presented as drivers. That is an honest, weaker status — not a reason to leave them unwritten, given the
alternative is that a future change to either is observed by nothing.

**Recommended order:** gate F1 (red driver) → builder fixes to many-to-many provenance → decide F2's
provenance richness as a spec question (`docs/02` L2.4 says "mandatory provenance" without defining its
fields, and that under-specification is what let filename-only pass) → then, optionally, regression guards for
(d)/(e) labelled as such.
