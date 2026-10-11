# Prepared: `docs/07-APP-API.md` §3 amendment — one additive field, chunk store-order on `/v1/library`

> **APPLIED 2026-10-11 (operator word), AMENDED: `loc_start` as prepared, plus two scoped reads (`?doc_id=`, `?view=documents`) because the bare `/v1/library` is a `MaxLimit` sample at corpus scale (`24LIB-P1`) — the "already fully returned" premise below is false. See `docs/07-APP-API.md` §8 rev 2. This file is now history.**

`docs/07-APP-API.md` is not one of the four constitution docs mechanically denied to every conductor role
(00/01/02/03/04), but the same channel D-15 used for H-L57-1 applies here, under `docs/07`'s own header
rule — **"the reviewer and builder are forbidden from inventing the product API"** — so this stages a
diff for the operator to apply rather than editing the live file. It does not touch `docs/07-APP-API.md`.

## What this is, and is not

**Is:** the one field `OPEN-FINDINGS.md` `R3-4` (document reader, filed alongside this) names as missing
to reassemble a document's chunks in their true store order. The field is additive and read-only, exposes
a value ALREADY COMPUTED internally on every `Retrieve` call, and touches no VERB's grounding/routing/
provisioning decision — same shape as D-15's Row 1 (`/v1/roster` `digest`/`lineage`).

**Is not:** a claim that a document reader is being gated or built now — `docs/07`'s own header forbids
gating a shape nobody has committed yet (D-15's precedent, "Not done here" below). This is the field
proposal only.

## Grounds

- `TODO-L5.7-shell.md` ROUND 3 cont., R3-4: "a chunk row carries no explicit ordinal... If store order is
  not currently exposed, that is a small additive wire field (a per-chunk index), gated — do NOT
  reassemble in a guessed order; a document shown out of order is a correctness failure, not a cosmetic
  one."
- MEASURED this session, against the actual code (not the design doc's wishes):
  - `services/knowledge/store.go:1219` — `Chunk.Locator` is "the DocID (first-seen) source's span — one
    scalar span," populated at `store.go:897` (`c.Locator.Start, c.Locator.End, c.Locator.Page = int(start),
    int(end), int(page)`) on **every** `Retrieve` call, from the `corpus_chunk.loc_start`/`loc_end`/
    `loc_page` columns (`store.go:445-447`) that ingestion stamps once per chunk at admission
    (`ingestion/corpus.py:126-128`, a character-offset span `[loc_start, loc_end)` into the source
    document — i.e., ascending `loc_start` **is** the document's true store order, already computed, not
    a new derivation).
  - `cmd/scd/main.go:1235-1247` — the wire struct `libraryRow` (served by `handleLibrary`,
    `main.go:1249-1272`) carries `id`/`doc_id`/`provenance`/`text`/`store`/`parent_text` and drops
    `Locator` entirely. The ordering data exists end-to-end in the server process; it simply is not
    marshaled onto `/v1/library`'s JSON today.
  - No existing wire field can substitute: the library arm's SQL orders by `c.id` (`store.go:873`,
    `ORDER BY c.id`), and chunk `id`s are content-derived, not sequential per document — sorting the
    existing wire response by `id` does not reconstruct document order (unverified whether it ever
    coincidentally does; not something a reader should rely on).
- Same precedent D-15 set for H-L57-1's `/v1/roster` row: expose an already-attested internal value,
  compute nothing new, one additive key beside existing ones.

---

## Row — `/v1/library`: `loc_start` (int). Unambiguously additive; exposes an existing internal value.

Backs the R3-4 document-reader's ordering requirement: a client groups the (already fully returned,
`TopK: MaxLimit`) library rows by `doc_id` client-side (as `LibraryView.swift`'s `LibraryDocument`
aggregation already does, `superConductor/ApplianceClient.swift:60-69`) and sorts ascending by
`loc_start` to reassemble a document's chunks in true store order. A client reading only
`{id, doc_id, provenance, text, store, parent_text}` is unaffected — new key, old parsers ignore it.

Replace (`docs/07-APP-API.md` line 103, as already amended by D-15's Row 2 — apply on top of that diff,
or independently if D-15 has not yet landed):
```
| `GET /v1/library` | L5.3 Library | `services/knowledge` corpus/store (`store.Open`) + the appliance's own pre-built self-knowledge store, both read | array of onboard docs. **`provenance` is sourceable now** (chunk-level, `corpus_chunk`); `source` and **`last_refreshed`** (`docs/02` §D-L5) require a document-level read-model that **provisioning stamps at ingest (Phase 4)** — the store has no `last_refreshed` today. Phase 1 serves the onboard list + `provenance`; the fuller shape completes with provisioning. Read-only. Each row also carries **`store`**: `"mission"` (the operator's provisioned corpus) or `"appliance"` (the appliance's own shipped documentation, `docs/00` §6) — the two are never merged unlabeled. |
```
With (adds one sentence and one field; independent of D-15's category/ingested/attestation growth):
```
| `GET /v1/library` | L5.3 Library; L5.7 R3-4 document reader (store-order reassembly) | `services/knowledge` corpus/store (`store.Open`) + the appliance's own pre-built self-knowledge store, both read | array of onboard docs. **`provenance` is sourceable now** (chunk-level, `corpus_chunk`); `source` and **`last_refreshed`** (`docs/02` §D-L5) require a document-level read-model that **provisioning stamps at ingest (Phase 4)** — the store has no `last_refreshed` today. Phase 1 serves the onboard list + `provenance`; the fuller shape completes with provisioning. **`loc_start` (int, R3-4, `OPEN-FINDINGS.md`) surfaces `Chunk.Locator.Start` — a value ALREADY COMPUTED on every `Retrieve` call from ingest-time `corpus_chunk.loc_start` — not a new computation, an exposure of an already-attested value; sorting a `doc_id`'s rows ascending by `loc_start` is the document's true store order.** Read-only. Each row also carries **`store`**: `"mission"` (the operator's provisioned corpus) or `"appliance"` (the appliance's own shipped documentation, `docs/00` §6) — the two are never merged unlabeled. |
```

## Not done here

- No code changes — this is prose for `docs/07-APP-API.md`, staged, not applied.
- No `gates/` unit is authored against this field — `docs/07`'s own header forbids gating a shape nobody
  has committed yet; that is next, once this diff (or the operator's own amendment) lands. The reader-
  assembly gate itself (per `24COND-GATELIVE-1`: a real multi-section fixture doc ingested for real,
  `/v1/library` hit for real, sorted by `loc_start`, reassembly checked against the source, target chunk
  located) is the very next reviewer step once `loc_start` exists on the wire.
- No SwiftUI `ReaderView` is designed or built here — that is builder work, gated once the field lands.
- `OPEN-FINDINGS.md` row `R3-4` filed alongside this, per the same D-15 binding, so this need does not
  silently vanish.
