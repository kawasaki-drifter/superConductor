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
outside `gates/`, `gofmt -e`, `git apply --check`, `git status --short gates/` empty throughout, plus a
standalone throwaway Go program unmarshaling sample wire- and record-shaped JSON to confirm both decode
paths behave as intended — the P27 precedent).

**Disposition — 6 of 14 need no change, 8 diffed:**

| File | Disposition | Reason |
|---|---|---|
| `gates/artefact-attestation/g_aa_attestation_test.go` | no change | `"citations":[]` feeds a fake MODEL response (`proposedClaim.Citations []string`), never touched by B2 |
| `gates/artefact-binding/g_ab_binding_test.go` | no change | same as above |
| `gates/citation-routing/g_cit_citation_routing_test.go` | no change | all hits are about `scripts/citations.sh` (the unrelated census tool), not wire citations |
| `gates/compute/g_compute_test.go` | no change | `wireComputation` (Compute verb) has no `Citations` field at all — untouched by B2 |
| `gates/guard-output/g_guard_citation_channel_test.go` | no change | raw `strings.Contains` substring matching on the SSE body, not a typed decode — the marker string still appears inside the new JSON object |
| `gates/record-wiring/harness_test.go` | no change | `"citations":[...]` there is an opaque forged byte blob for tamper-evidence hashing, never unmarshaled on this side |
| `gates/attribution-resolve/g_attr_test.go` | **diffed** (`01-attribution-resolve-citation-object.diff`) | local `wireClaim.Citations []string`, indexed `[0]` and `%v`-printed |
| `gates/grounding-frame-class/g_frc_the_frame_is_a_class_not_a_word_list_test.go` | **diffed** (`02-...`) | same pattern + `containsID`/`strings.Join` helpers |
| `gates/grounding-projection/g_prj_a_projection_is_not_a_citation_test.go` | **diffed** (`03-...`) | most complex: this file reuses one struct for BOTH the SSE wire (now B2-shaped) and the RECORDED envelope body (still `grounding.Claim`-shaped `[]string` — `AssembleAnswer` marshals that directly and B2 never touched it). Split into `wireClaim` (new object shape) and a new `recordedClaim` (unchanged `[]string`) so the record-side assertion is not silently defanged by reusing the wrong type. Spot-checked and confirmed correct. |
| `gates/grounding-veto-coverage/g_vcv_the_veto_governs_every_served_citation_test.go` | **diffed** (`04-...`) | `for _, id := range c.Citations { fixtureChunks[id] }` map-lookup loop + helpers |
| `gates/L1.3/g13_live_serving_test.go` | **diffed** (`05-...`) | `//go:build livegate` (real-hardware unit) — only ever `len(Citations)==0`, trivial type-only fix |
| `gates/provenance-class-closure/g_pcc_the_class_set_is_closed_by_the_product_test.go` | **diffed** (`06-...`) | same map-lookup-loop pattern; its separate `recordedClaimClassesOf` path only reads `Class`, confirmed untouched |
| `gates/verb-injection/g_inj_verb_test.go` | **diffed** (`07-...`) | local `citesID` helper did `cit == id`, now `cit.ChunkID == id` |
| `gates/verbs-substance/g_verbs_substance_test.go` | **diffed** (`08-...`) | only ever `len(Citations)`, trivial type-only fix. Spot-checked and confirmed correct. |

Every diff adds a local `wireCitation{ChunkID string}` mirror type (each file already black-boxes the real
server independently — none share a Go package with `cmd/scd`) and a `chunkIDs()` narrowing helper where
needed, then rewires existing assertions/helpers through it. **No assertion was weakened, removed, or
skipped** in any of the 8. All 8 verified via `git apply --check` against the current tree (re-confirmed
independently after the fork reported back). `git status --short gates/` empty throughout, before and
after. **None applied.**

## Next

B3 (terminal event: partiality declaration, claim-set consistency check, deliberate refusal notice) is
next. The richer B2 citation-badge UI and B1's deferred progress-lane rendering are app-side follow-up,
legitimate to checkpoint into a separate session per the directive's own standing allowance.
