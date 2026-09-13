# A2-fix-3b STEP 2 — corpus-scale census, doc-identity role split, ALL-CAPS fold-in implemented

Per DIRECTIVE A2-fix-3b STEP 2 (amended per `00494a1e8`), implementing exactly what the ruling specified:
a store-derived, corpus-scale twin census computed at guard initialization; doc-identity's coverage-target
role kept unconditional while its vocabulary-harvest role is gated by the same check; and the fold-in that
routes the ALL-CAPS/"certain" harvest path through the identical discriminator. Eval instance only;
production untouched.

## What changed

**`api/grounding/support.go`**:
- `corpusLowercaseCensus` (a package-level `atomic.Pointer[map[string]int]`) replaces the per-request
  passage-scoped census. `SetCorpusLowercaseCensus(census)` installs it wholesale — REPLACE, never merge —
  following the same package-var-plus-setter idiom already used for `defaultVeto`/`UseEntailer` and
  `challengerWholeChunkMode`/`SetChallengerWholeChunkMode`.
- `BuildLowercaseCensus` (exported; was the private, passage-scoped `buildLowercaseCensus`) is now called
  by `cmd/scd` over the WHOLE corpus, not by `ExtractQuestionEntitiesFromCorpus` over one request's admitted
  pool.
- `ExtractQuestionEntitiesFromCorpus`'s three vocabulary-harvesting paths now share ONE discriminator,
  `corpusLowercaseCount(key) < lowercaseTwinThreshold`:
  1. the ordinary Title-Case **candidate** path (still ALSO gated by `candidateSeen >= 2`, unchanged),
  2. the ALL-CAPS/internal-caps **certain** path (previously trusted unconditionally — the STEP-2 fold-in),
  3. **doc-identity as harvested vocabulary** (`docIdentityTokens(d)` for every admitted `d`) — previously
     unconditional.
- Doc identity's OTHER role — a per-candidate COVERAGE TARGET inside `ChunkOrDocumentMentionsAllEntities`,
  checking whether a specific candidate's own filename satisfies an already-required entity — is untouched
  and stays unconditional (the ncsc pinned case's own mechanism; it matches against vocabulary, it never
  mints new vocabulary).

**`services/knowledge/lowercase_census_source.go`** (new): `Store.AllPrimaryTexts(ctx)` — one full scan of
`corpus_chunk LEFT JOIN corpus_parent`, applying `ScoredTextOf`'s own primary/fallback rule at corpus scale
(parent text when present and non-empty, deduplicated by parent id; chunk text otherwise), the same
`provenance <> ''` structural guard `Retrieve` already applies, ordered by `c.id` for the same determinism
reason `digestChunkTable` orders by id.

**`cmd/scd/main.go` / `cmd/scd/provision_ingest.go`**: `primeLowercaseCensus(ctx, st)` — same shape as the
existing `attestRecord`/`reportCorpusIndex` calls — scans the store via `AllPrimaryTexts`, builds the census
via `grounding.BuildLowercaseCensus`, and installs it via `grounding.SetCorpusLowercaseCensus`. Called at
BOTH seams that ever publish a new served store: right after boot (`main.go`, beside `reportCorpusIndex`)
and right after a provisioning reopen (`provision_ingest.go`, beside its own `reportCorpusIndex` call) — the
only two places `s.store.Store(...)` is ever called, confirmed by direct inspection, not assumed. A scan
failure logs and leaves the prior census in place (fail-open on the TWIN CHECK specifically, matching
`SetCorpusLowercaseCensus`'s own documented degradation posture — not a refusal to serve).

## Unit acceptance — 16/16 green in `api/grounding`

The original three (Taiwan, NCSC, Bolton-retention) plus every A2-fix-2/3 regression test now prime the
census explicitly before calling `ExtractQuestionEntitiesFromCorpus` (via a small test helper,
`extractQuestionEntitiesFromCorpusForTest`, since the census is no longer auto-derived from the call's own
`chunkTexts` argument) — all still pass, confirming no behavioral regression from the scope change itself.

Four NEW tests, one per directive requirement, each constructed so the corpus-scale evidence is installed
from text OUTSIDE the admitted pool passed to `ExtractQuestionEntitiesFromCorpus` — proving the fix is
genuinely corpus-scale, not a relabeled passage-scale check that happens to pass on a small fixture:

1. `TestA2Fix3b_DocIdentityHarvestExcludesRegisterFilenameToken` — "land" (jdp020-2's own root cause,
   `ops/A2-FIX3B-STEP1-ATTRIBUTION-2026-09-13.md`), harvested from a candidate's own filename, excluded
   once the corpus-scale census (built from text never in the admitted pool) shows it recurs lowercase.
2. `TestA2Fix3b_CandidatePathExcludesArmyViaCorpusScaleTwin` — "Army" (jdp020-2/comms-1, corpus-validated at
   253 lowercase occurrences per the ruling), same corpus-vs-admitted-pool separation.
3. `TestA2Fix3b_AllCapsTableHeaderArtifactExcludedByTwinCheck` — "ENDED" (isc-ar2223-3's markdown
   table-header artifact), excluded via the certain-path fold-in.
4. `TestA2Fix3b_AllCapsVocabularySurvivesCorpusScaleTwinCheck` — GCHQ/TALON/SA80 (the directive's own named
   tenure examples) survive the fold-in exactly as before, since none ever occurs lowercase anywhere.

**Confirmed these are new, not vacuous**: reverting `support.go` to its pre-STEP-2 state (`cb959f1f3`)
while keeping the test file fails to even COMPILE (`SetCorpusLowercaseCensus`/`BuildLowercaseCensus` are new
exported symbols) — direct evidence these tests exercise genuinely new code, not a relabeling.

```
CGO_ENABLED=1 go build ./...                                          # clean
CGO_ENABLED=1 go test ./api/grounding/... -run TestA2 -v              # 16/16 PASS
sh scripts/citations.sh --check                                       # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/    # ok
```

## A real defect found and fixed in this session's OWN new code, not shipped uncaught

`services/knowledge`'s own damage-class exam (`zz_p43_sealed_class_probe_test.go`, H-b82-4) drives every
exported `*SealedStore`/`*Store` method over pages of a deliberately-corrupted mission database and requires
each one to answer with this appliance's OWN legible sentence, never the raw sqlite engine diagnostic
(docs/00 §5). Adding `AllPrimaryTexts` widened that exported surface, and the exam caught two real problems
on first cut, BEFORE this reached a commit:

1. **Census-completeness**: the new method was driven by no arm and excluded by nothing — fixed by adding
   it to `p43cDriveSealedSurface`, the same treatment `Retrieve` already gets.
2. **A genuine engine-words leak**: `AllPrimaryTexts` handed the operator `"knowledge: corpus census
   source: database disk image is malformed (11)"` verbatim on a damaged page — sqlite's own diagnostic,
   exactly the class of leak `withheldEngineWords` (`services/knowledge/engine_words.go`) exists to close,
   already applied to `Retrieve`/`Query`/`VerifyRecord`. Fixed by routing `AllPrimaryTexts`'s error through
   the SAME `withheldEngineWords(roleCorpus, ...)` call.

Both confirmed fixed: `TestP43Class_TheSealedSurfaceOverTheWholeDamageClass` no longer lists
`AllPrimaryTexts` as undriven or as a leak source.

A THIRD, related exam in the same package caught the same new code from a different angle:
`zz_p48_destroyed_message_probe_test.go`'s `TestP48Domain_WhatTheSeamDestroysAtEverySite` parses the
package's own source (never greps it, per its own doc comment — "a grep cannot tell code from prose") for
every call site of `withheldEngineWords` and requires each to be named in a static `p48SiteRoute` map. The
new call site inside `AllPrimaryTexts`'s wrapper was, correctly, flagged as unrouted — fixed by adding
`"(*Store).AllPrimaryTexts"` to `p48SiteRoute` and driving it in `p48Drive`, both mirroring `Retrieve`'s own
entries exactly.

**Pre-existing gaps named, not fixed, in both exams, confirmed unrelated to this session's diff**:
`services/knowledge`'s own `H-b82-4` baseline (`OPEN-FINDINGS.md`) is stale — `ReopenCorpus` is recorded as
this fixture's sole leaking method but leaks on none of the 30 pages measured this session, in both this
session's code and a git-stash baseline predating it. `TestP48Domain`'s SITE census separately flags
`RepairRecordAnchor` (`record_repair.go:102`) as unrouted — present identically before this session's diff
(confirmed via `git diff`, which touches only the `AllPrimaryTexts` entries in both files). Neither is
touched here — both are reviewer-adjudicated finding-lifecycle items with no relationship to A2-fix-3b.

## A reviewer-owned gate is affected — NOT edited, a proposed diff left for the reviewer

`gates/engine-words-seam` (G-EWS-a, `CONTRACT.md`) runs the SAME kind of method-census check directly over
`*knowledge.Store` and would ALSO flag `AllPrimaryTexts` as undriven. Per the standing rule ("NEVER write
to `gates/` — the reviewer owns that directory entirely"), this was NOT fixed in place: a candidate edit
(driving `AllPrimaryTexts` in `driveEveryEntryPoint`, mirroring `Retrieve`'s own treatment) was authored,
tested to confirm it resolves the `AllPrimaryTexts` complaint, then fully reverted — `git diff --stat
gates/` is empty at the end of this session. The would-be diff is saved, not applied, at
`/tmp/a2-mcnemar-run/proposed-gate-diff-g-ews-a.diff` for the reviewer's own action.

**Named, not caused, while testing that diff**: `gates/engine-words-seam` ALREADY has an unrelated,
pre-existing gap — `RetrieveDense` is undriven and unexcluded there too, and this predates this session
entirely (that method was never added to this gate file at all; `services/knowledge`'s own sibling P43 test
already drives it correctly, so the two exams have simply drifted apart over time). Not fixed here — out of
this directive's scope, and touching `gates/` is not this session's to do regardless.

## A second pre-existing finding surfaced, not caused, by this work

`services/knowledge`'s `TestP43Class_TheSealedSurfaceOverTheWholeDamageClass` now reaches a LATER assertion
than it used to (the census-completeness failure that used to abort it early is now fixed), which reveals
that `OPEN-FINDINGS.md`'s `H-b82-4` baseline is stale: it records `ReopenCorpus` as the sole leaking method
on this fixture, but measured on all 30 damageable pages this session, `ReopenCorpus` no longer leaks on
any of them. Confirmed by `git diff` that this session's ONLY edit to
`zz_p43_sealed_class_probe_test.go` is the `AllPrimaryTexts`-driving addition (see diff below) — this
staleness was always going to surface the next time anything let the test run past the earlier failure; it
is not something this change introduced. `H-b82-4` already has its own history in `OPEN-FINDINGS.md`
(previously partially subsumed into `24SPILL-P46`) and is a reviewer-adjudicated finding-lifecycle item —
not touched here.

```diff
+	// AllPrimaryTexts (A2-fix-3b STEP 2): a full corpus_chunk/corpus_parent scan over the SAME tables
+	// Retrieve reads, added for the question-entity guard's corpus-scale lowercase census. Driven here
+	// for the same reason Retrieve is: it is a corpus-reading entry point that can encounter the SAME
+	// page damage and must degrade to the same legible operator sentence, not a silent or opaque one.
+	_, aerr := ss.AllPrimaryTexts(ctx)
+	out = append(out, p43cReading{"AllPrimaryTexts", aerr})
```
(the full diff to `services/knowledge/zz_p43_sealed_class_probe_test.go` — this is the file's ENTIRE change)

## Next

STEP 3, the re-derived screen: the 10 attributed questions (9 mechanism A/B + the `ENDED` fold-in case) all
resolve; zero new regressions anywhere in the 64. The 13 re-assigned questions (2 retrieval misses, 11
downstream) are measured and reported but do not count against this bar. Not run in this file — see the
follow-on screen work-record.
