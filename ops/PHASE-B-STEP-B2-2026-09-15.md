# Phase B — B2 SHIPS: citation objects, section labeled advisory (never citation-grade)

Per `ops/CAMPAIGN-2026-09-10.md` B2: "citation objects {chunk_id, doc_id, section, store} resolved
server-side." Per the NEW B2 CONSTRAINT adjudicated 2026-09-13
(`ops/DEPLOY-WINDOW-RECORD-2026-09-10.md`): "section locators must be citation-grade or labeled advisory —
retrieval_text heading paths misattribute across chunk boundaries" (the Pantucci/GCHQ case: a quote
attributed to the wrong speaker because the heading path baked into retrieval_text at ingest had drifted
from the chunk it was prepended to).

## What changed

`cmd/scd/verbs.go`:
- New `wireCitation` struct: `{chunk_id, doc_id, section, section_grade, store}`, replacing the bare
  `Citations []string` + the separate `CitationStores map[string]string` side-map `wireClaim` used to
  carry. The app no longer keeps two arrays in lockstep or guesses a citation's provenance from an opaque
  id — every field is resolved server-side from the same `admitted` chunk set `backingOf` already reads.
- New `sectionOf(knowledge.Chunk) string`: recovers ingest's `heading_path` **exactly**, from data already
  stored, without any schema/ingest change. `ingestion/ingest.py` never persists `heading_path` as its own
  column — `retrieval_text` is written once, at ingest, as `heading_path + "\n" + chunk_text` (verified by
  reading `_chunk_full`/`_table_data_rows`/`_split_oversized` directly: every emission shape — plain chunk,
  oversized sub-chunk, table data row — ends the concatenation with the chunk's own exact `text`). Stripping
  that known suffix off `RetrievalText` recovers `heading_path` byte-for-byte. Returns `""` when there is
  nothing to recover (older-schema row, defaulted fixture, or a genuinely heading-less chunk — ingest emits
  `retrieval_text == chunk_text` verbatim in that case, so `""` is the true answer, not a fallback guess).
- **`SectionGrade` is ALWAYS `"advisory"` when `Section` is non-empty, and the constant text explains why
  it can never honestly say `"citation-grade"` today**: recovering `heading_path` exactly does not make the
  underlying value any less able to have drifted from the chunk it was prepended to — that drift is
  `heading_path`'s own computed-at-ingest property, not an artifact of how Go reads it back. Upgrading to
  `"citation-grade"` needs an ingest-time fix that anchors a heading to the exact span it describes; this
  commit does not attempt that (out of scope for the wire-emission pass) and does not claim it happened.
- `citationInfoByChunkID` replaces `storesByChunkID`; `toWireClaims` now builds one `wireCitation` per
  citation id instead of a bare string.

`superConductor/Answer.swift` / `App.swift` (minimal correctness follow-through — the app cannot decode
`/v1/ask` at all once the wire shape changes underneath it):
- New `Citation: Decodable` mirroring `wireCitation`. `Claim.citations` is now `[Citation]`.
- `AnswerView`'s source line renders a `displayLabel` (doc_id/store, then `section (advisory)` when
  present) instead of joining bare id strings. This is a **minimal** rendering, not the fuller "doc+section+
  store badge, hash behind disclosure" B2 names — that richer UI is app-side follow-up (see below), not
  built in this pass; what's here keeps the app honest (advisory marked, not hidden) and correct (compiles,
  decodes) without pretending to be the finished design.
- `AskClient.swift`/`App.swift`: also removed the `onToken`/`live`-stream plumbing B1 made dead (the server
  emits no pre-`result` content at all now — see the doc comment left in `AskClient.swift`). The waiting UI
  is now a plain "asking…" while `busy`, replacing dead code that could never fire again rather than leaving
  it to silently rot. This is the literal "App side — token-event handling deleted" line item from the
  Phase B directive; the richer "progress lane rendered, sources-consulted visually distinct from
  claims-asserted" half of that same line item depends on B6 (not yet built) and is deferred with it.

## Confirmed GREEN

```
CGO_ENABLED=1 go build ./...                                                                    # clean
CGO_ENABLED=1 go test -tags gate -count=1 -run TestWireV2_VerifiedClaimsOnly_TokenEventDeleted ./cmd/scd/
    ok
sh scripts/citations.sh --check                                                                 # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/                              # ok
xcodebuild -project superConductor.xcodeproj -scheme superConductor -configuration Release
    ** BUILD SUCCEEDED **
```

## Gate fallout

The `Citations` shape change (bare string -> object) has a much wider blast radius than B1's clean
deletion: 14 gate files reference the wire `citations` field. Investigation + prepared diffs for this
tranche were delegated to a forked subagent running the identical dual-hand protocol as B1 (scratch copy
outside `gates/`, `gofmt -e`, `git apply --check`, `git status --short gates/` empty throughout). That
tranche's disposition table and diff filenames are recorded in a follow-up entry to this file once the
fork reports back — not fabricated here ahead of its actual findings.

## Next

B3 (terminal event: partiality declaration, claim-set consistency check, deliberate refusal notice) is
next. The richer B2 citation-badge UI and B1's deferred progress-lane rendering are app-side follow-up,
legitimate to checkpoint into a separate session per the directive's own standing allowance.
