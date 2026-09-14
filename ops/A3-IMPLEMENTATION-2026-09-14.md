# A3 — cross-store routing: implemented, unit acceptance 10/10 green

Per DIRECTIVE A3 (adopted design): "the appliance store participates in retrieval only when the question
matches its fixed identity set via the shipped doc-identity machinery; no match = appliance-off." Built
exactly as proposed in `ops/A3-DESIGN-NOTE-2026-09-14.md`. Eval instance only; production untouched.

## What changed

**`services/knowledge/doc_identity_source.go`** (new): `Store.DistinctDocIDs(ctx)` — one
`SELECT DISTINCT doc_id FROM corpus_chunk WHERE provenance <> ''` scan, wrapped through
`withheldEngineWords(roleCorpus, ...)` from the start (the A2-fix-3b `AllPrimaryTexts` lesson — a new
corpus-reading `Store` method must not leak raw engine diagnostics on first cut). Called once, at boot,
on the APPLIANCE store specifically — never a hand-copied parallel list of
`scripts/build-self-knowledge.sh`'s own doc names, which could drift from what the store actually ships
the same way A2-fix-3b's own `H-b82-4`/`RetrieveDense` census gaps measured a parallel list drifting.

**`api/grounding/support.go`**: `QuestionMatchesAnyDocIdentity(question string, docIDs []string) bool` —
the SAME `docIdentityTokens` token-for-token matching `ExtractQuestionEntitiesFromCorpus` already uses for
mission doc-scoping (C1), exposed generically. One refinement beyond the design note's own text, found
while implementing: a token EVERY given `docID` shares (e.g. every appliance file's own `.md` extension)
discriminates none of them and is dropped before matching — general, not appliance-specific (works for
any docID list), and necessary because without it the bare word "md" anywhere in an ordinary mission
question would unconditionally turn the appliance store on.

**`cmd/scd/main.go`**: new `server.applianceDocIDs []string` field, populated once at boot right after
`s.selfStore = openSelfKnowledgeStore()` via `DistinctDocIDs`. A failed query (or no self-knowledge store
at all) leaves it nil — `QuestionMatchesAnyDocIdentity` never matches against a nil/empty list, so this
degrades to the SAME safe default as no self-knowledge store: appliance participates in nothing.

**`cmd/scd/verbs_prod.go`**: `queryAwareRetrieve`'s appliance funnel call is now gated —
`s.selfStore != nil && grounding.QuestionMatchesAnyDocIdentity(query, s.applianceDocIDs)` — replacing the
previous unconditional `if s.selfStore != nil`. This is the WHOLE fix: one boolean added to one
pre-existing condition. `retrieveFunnel` itself, `CitationStores`, and the mission side are untouched.

## Unit acceptance — 10/10 green

```
CGO_ENABLED=1 go test ./api/grounding/... -run TestQuestionMatchesAnyDocIdentity -v   # 7/7
CGO_ENABLED=1 go test ./services/knowledge/... -run TestDistinctDocIDs -v             # 3/3
```

1. `TestQuestionMatchesAnyDocIdentity_NamedDoc_Matches` / `_FilenameVerbatim_Matches` — the positive
   control: a question naming an appliance doc's identity (by natural reference or by filename) matches.
2. `TestQuestionMatchesAnyDocIdentity_ContextlessFollowUp_NoMatch` — pinned negative control #1
   ("expand on the answer", ticket #6/#7's own measured leak): no document named, no match.
3. `TestQuestionMatchesAnyDocIdentity_MissionDocNamed_NoMatch` — pinned negative control #2 (docket
   #7/ticket #8's own dogfood case, "…in ncsc_annual-review_2022"): a MISSION doc's identity must not
   match the APPLIANCE's own identity set — the two stores' identities do not bleed into each other.
4. `TestQuestionMatchesAnyDocIdentity_SharedExtensionAlone_NoMatch` — the universal-token-drop
   refinement's own regression test. **Confirmed non-vacuous**: temporarily disabling the universal-token
   rule makes this fail exactly as expected (the bare word "md" matches under the naive version).
5. `TestQuestionMatchesAnyDocIdentity_NoDocIDs_NeverMatches` — the boot-failure/no-store degrade path.
6. `TestQuestionMatchesAnyDocIdentity_SingleDocID_UniversalRuleDoesNotOverStrip` — the
   `len(docIDs)==1` edge case the universal-token rule must not degenerate on.
7. `TestDistinctDocIDs_ReturnsEveryDocOnce` / `_UncitableChunkContributesNoIdentity` /
   `_EmptyStoreReturnsEmpty` — the identity-set source itself: dedup across chunks, the same
   `provenance <> ''` structural guard `Retrieve`/`AllPrimaryTexts` already apply, and the honest-empty
   case for a never-ingested store.

```
CGO_ENABLED=1 go build ./...                                          # clean
CGO_ENABLED=1 go test ./api/grounding/... ./cmd/scd/... ./services/knowledge/...   # ok
sh scripts/citations.sh --check                                       # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/    # ok
```

## The A2-fix-3b lesson, applied proactively this time

Adding `Store.DistinctDocIDs` widens `*Store`'s exported surface exactly the way `AllPrimaryTexts` did.
This time, BOTH `services/knowledge`'s own damage-class exams (P43, P48) were updated in the SAME commit
as the new method, not discovered as a build-breaking surprise afterward:
`TestP43Class_TheSealedSurfaceOverTheWholeDamageClass` and `TestP48Domain_WhatTheSeamDestroysAtEverySite`
both drive `DistinctDocIDs` now and confirm it degrades to the appliance's own legible sentence on a
damaged page, never a raw engine diagnostic. `gates/engine-words-seam` (reviewer-owned, not touched) would
need the identical entry; a proposed diff, verified to turn that gate green, is left at
`/tmp/a2-mcnemar-run/proposed-gate-diff-g-ews-a-A3.diff` for the reviewer. `TestP48Domain`'s own
pre-existing, unrelated `RepairRecordAnchor` gap (named in `ops/A2-FIX3B-STEP2-IMPLEMENTATION-
2026-09-13.md`) is unchanged — not touched, not caused here.

## Next

Gold additions (Phase-0 style, appliance-directed positive/negative controls), then the 64-screen
(pre-state: no movement — the screen never touches the appliance store) and the full 691+82 measurement
(pre-state: ≈no movement everywhere except the pinned cases and new controls). Not run in this file — see
the follow-on work-records.
