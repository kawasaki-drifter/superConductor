---
name: 24l24-f1-fixed-dedup-accumulates-provenance
description: 24L24-F1 BUILDER fix landed — g24f GREEN live both halves, dedup accumulates provenance; reviewer owes g24f-* mutant
metadata:
  type: project
---

2026-07-24 HEAD 968158a (fix 3f9f314), **NEWEST builder word**. Discharged the BUILDER lane of 24L24-F1 that
[[24l24-f1-g24f-provenance-dedup-red-at-head]] left open (reviewer had authored g24f RED-at-HEAD, "builder is up").

**Defect:** `ingestion/ingest.py` dedup loop `continue`d on a content-hash hit, dropping the duplicate chunk
WHOLE → the contributing document's provenance was discarded. Byte-identical twins collapsed to one chunk
carrying only `twin-a.txt`; `twin-b.txt` vanished from the store.

**Fix (named remediation, inside frozen seam):** track surviving chunk by content hash (`by_hash: dict→index`
replacing the `seen` set); on a dedup hit MERGE the document's provenance onto the surviving row via new
`_merge_provenance` (` | `-delimited distinct sources, order-preserving, no double-count; within-source ` · `
fold kept) using `dataclasses.replace` on the frozen ChunkRow. **NO schema change** — `provenance TEXT` owned
by `services/knowledge/store.go`; g24f is blind to delimited-string vs join-table (its header), and a join
table would drag in L2.5's Go store. dedup still collapses to ONE `corpus_chunk` row (half 1 stays green).

**Verified by execution** (embedder `nomic-embed-text` resident): reproduced RED-at-HEAD first (twin-b
discarded), then both `TestG24f_*` GREEN live + g24b no regression + plain `-tags gate` ok. Proven-to-bite,
not trusted.

**Reviewer owes `g24f-*` mutant at acceptance** — fix now exists to mutate: revert accumulation (bare
`continue`) → discard returns → RED; or smear-all → anti-vacuous half 3 RED. Did NOT author it (mutant vs own
fix = shaped-to-code) and did NOT edit OPEN-FINDINGS (row stays OPEN·BUILDER until Dave moves it).

HOLES: doc_id stays FIRST contributor (single-value column; provenance is the many-to-many field per finding —
every-contributing-doc_id would be an L2.5 schema change + fresh reviewer-lane row); delimiter is
representational not gated. Full detail in REPORT-24L24-F1.md.
