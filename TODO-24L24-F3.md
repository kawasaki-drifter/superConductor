# TODO — 24L24-F3: locator + ingest identity (L2.4 provenance fields 2 & 3)

Reviewer authored `g24g` gate-first at `420b7c9` (LIVE), RED at HEAD by signature drift:
`knowledge.Chunk` lacks `Locator`, `IngestID`, `IngestTime`. Builder must add the frozen surface
(CONTRACT §6a) and populate it in `ingestion/`. Green with:
`go test -tags 'gate livegate' -run TestG24g ./gates/L2.4/` (needs resident embedder).

## Plan (prioritised)

1. **[Go] `services/knowledge/store.go`** — add `Locator{Start,End,Page int}` type; extend `Chunk`
   with `Locator Locator`, `IngestID string`, `IngestTime string`. Add the five columns to the
   `corpus_chunk` schema in `migrate()` (`loc_start,loc_end,loc_page` INTEGER, `ingest_id,ingest_time`
   TEXT, all with defaults so existing 5-col inserts and cold stores still work). Extend `Retrieve`
   SELECT + Scan (both the FTS and the plain branch).
2. **[Py] `ingestion/corpus.py`** — mirror the five columns in `_CORPUS_SCHEMA` (must stay agreeing
   with store.go so `migrate()` IF NOT EXISTS is a no-op); extend `ChunkRow`; extend the INSERT.
3. **[Py] `ingestion/ingest.py`** — compute a per-chunk character-offset locator span (`text[start:end]
   == chunk_text`, page 0 for text); generate ONE provisioning-run id + RFC3339 UTC admission timestamp
   per `ingest_dir` call (must differ across two runs → `uuid4`); thread onto every `ChunkRow`.
4. Run `go build ./...`, `go test -tags gate -run TestL24IsLiveOnly ./gates/L2.4/` (det tree stays
   green), then `go test -tags 'gate livegate' -run TestG24g ./gates/L2.4/` (green on box).
5. Commit at green. Write `REPORT-24L24-F3.md` with HOLES.

## Notes / decisions

- Locator stored as CHARACTER offsets (docs/02 L2.4 names "character-offset span for text"). Fixture is
  pure ASCII so char==byte; the gate slices source bytes — equal for ASCII.
- Locator on the SURVIVING chunk of a dedup collision stays the first source's span (not touched on
  merge) — g24g's fixture is single-doc with a unique marker, no collision on it.
- IngestID/IngestTime are per-RUN facts (not deterministic): the gate REQUIRES two runs to differ.
  `uuid4().hex` guarantees distinctness; timestamp via `datetime.now(timezone.utc)`.

## STATUS

DONE (builder half) at `f9605fc` — `g24g` GREEN both halves. Awaits reviewer mutant pass + Status flip.
See `REPORT-24L24-F3.md`.

## HOLES (full text in REPORT-24L24-F3.md)

1. char-offset (deliverable) vs byte-offset (gate slices bytes) — undecided; ASCII fixture cannot tell.
2. dedup accumulates provenance many-to-many, but locator kept only first-seen source's span (single-doc
   fixture never exercises it) — is a per-source locator wanted?
3. `loc_page=0` = "not paginated" sentinel — a chosen convention, contract silent.
4. whole-second timestamp; run distinctness rests on uuid4 `ingest_id`, not the stamp.
