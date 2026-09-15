# Phase B — B3 PARTIALLY SHIPS: partiality declaration + deliberate refusal notice; consistency check DEFERRED

Per `ops/CAMPAIGN-2026-09-10.md` B3: "Terminal event: partiality declaration (refused-claim COUNT, never
text), claim-set consistency check (taiwan shape demotes to enumerated alternatives), deliberate refusal
notice for empty/fully-refused answers."

Three sub-items. Two ship in this commit. The third — the claim-set consistency check — is explicitly
**not attempted here**, for a reason stated below rather than silently dropped.

## What shipped

`cmd/scd/verbs.go`: `wireAnswer`/`wireReport` each gain two fields, computed by the new `partiality()`
helper from the already-built `[]wireClaim`:

- `refused_claims int` — the COUNT of served claims/lines that are `class=ungrounded`. Never their text:
  the refused draft's own words never reach this field (B1 already keeps everything upstream of the veto
  off the wire; this is a pure count derived from the already-screened, already-served claim set).
- `refusal bool` — true iff EVERY served claim/line is ungrounded. This is the "deliberate refusal
  notice": it closes the andrew-bolton silence (A4) automatically, with no new plumbing from
  `refusedEmptyDraft` — an empty draft refused after one bounded retry synthesizes into exactly one
  `class=ungrounded` claim (`emptyDraftRefusalText`), which trips `refused == len(claims)` the same as any
  other all-refused answer. One structural rule covers both "the model drafted nothing, twice" and "the
  model drafted claims that all failed to ground."

`superConductor/Answer.swift` / `App.swift`: `Answer` decodes both new fields (defaulted false/0 for an
older server); `AnswerView` renders the deliberate-refusal notice as a distinct orange warning line, and
the ordinary partial count as a secondary caption — visually distinct, per the directive's own framing of
this as a signal the operator should be able to act on directly.

## Confirmed GREEN

Two new pinned tests, mirroring the STEP-1 pattern:

- `cmd/scd/wire_v2_partiality_test.go` — `TestPartiality`, pure unit coverage of the helper (empty / all-
  measured / mixed / all-ungrounded / inferred+computed-don't-count-as-refused). No build tag.
- `cmd/scd/wire_v2_b3_partiality_e2e_test.go` — `TestWireV2_B3_PartialityDeclaration` (`-tags gate`), end-
  to-end against the real fixture pipeline (same composition as the B1 pinned test): scriptedModel's
  unconditional 4-claim proposal grounds exactly one, so the terminal `result` must carry
  `refused_claims=3`, `refusal=false`. Pinned so a future fixture change that breaks this assumption fails
  loudly rather than the count silently going stale.

```
CGO_ENABLED=1 go build ./...                                                       # clean
CGO_ENABLED=1 go test -count=1 -run TestPartiality -v ./cmd/scd/                   # 5/5 subtests PASS
CGO_ENABLED=1 go test -tags gate -count=1 -run TestWireV2_B3_PartialityDeclaration -v ./cmd/scd/   # PASS
CGO_ENABLED=1 go test -tags gate -count=1 -run TestWireV2_VerifiedClaimsOnly_TokenEventDeleted ./cmd/scd/  # still PASS
sh scripts/citations.sh --check                                                    # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/                 # ok
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/guard-output/...                 # same 2 pre-known B1 REDs, nothing new
xcodebuild -project superConductor.xcodeproj -scheme superConductor -configuration Release
    ** BUILD SUCCEEDED **
```

Both new fields are additive (`omitempty` not used deliberately — always present, even at zero, so a
consumer can distinguish "0 refused" from "field absent" without a schema-version check) — nothing decodes
`wireAnswer`/`wireReport` by strict full-struct match anywhere found in `gates/`, so no new gate fallout
beyond the already-tracked B1/B2 tranches. Spot-checked `gates/guard-output` post-change: identical two
pre-existing REDs, nothing new.

## The claim-set consistency check — DEFERRED, not silently dropped

"Taiwan shape demotes to enumerated alternatives" names a real, measured defect
(`eval/decomposition/qualifier-preservation-criterion.md`'s `dcp-x4`, the pinned `taiwan-3-horizons` case):
three `class=measured` claims — "China's aspirations are out to 2049." / "...2039." / "...2025." — all
citing the SAME chunk, each a flat single-value assertion where the source states three alternatives under
one shared qualifier ("depending on which of their documents you read"). Fixing this needs claims that are
mutually contradictory yet identically-sourced to be MERGED into one enumerated-alternatives claim before
the terminal event, rather than shipped as N claims each individually false-precision.

**Not implemented in this commit, for a specific, stated reason**: any merge changes the SERVED CLAIM
COUNT, and that count is an invariant several `gates/` files assert on directly or index into positionally
(streamReport's own prior comment — since deleted by B1 — documented `rep.Lines` as 1:1 with `proposed` by
count, a guarantee some gate may still depend on even after B1 removed the code that stated it). A merge
step also has to run BEFORE content screening, not after (24REDACT-P2's invariant: screened-text ⊇
streamed-text — a merged claim's NEW template words, e.g. "one of X, Y, or Z", were never fed to the guard
if assembled post-screen), which means touching the shared `agent.Answer`/`agent.Report` claim slice inside
`streamAnswer`/`streamReport`, not a wire-layer-only change the way B1–B3's other items were.

This project's own history (this session's memory: A2-fix's rejection, "third catch of the correct-idea/
disqualified-implementation pattern"; "LESSON CODIFIED: reuse is a change — components revalidate at new
scale/context") is a direct, repeated warning against shipping exactly this shape of change — a
heuristic that looks right on the one pinned case — without validating it against a broader sample first,
which this session cannot do (the campaign's own comparable validation, A2-fix-2's 64-question screening
probe, took real wall-clock time this pass did not have). Rather than guess at a heuristic (e.g. "same
citation set + claim texts identical except one differing digit run") and ship it unvalidated against only
the one case it was written to fix, this item is left OPEN, with its own acceptance shape named precisely
so a follow-up pass can pin a RED test first (dcp-x4 as the positive case; an ordinary multi-fact answer
with genuinely distinct claims as the negative control, so the merge cannot become a general "claims that
share a citation get merged" over-trigger) exactly as B1's own STEP 1 did.

## Next

B6 (the progress lane) is next — it is the piece the app-side directive most directly depends on
("claim events, terminal states, and the progress lane rendered"), and unlike the consistency check it has
a concrete, boundable shape already named in the campaign (admitted chunks as citation objects, stage
events, per-claim adjudication status — explicitly excluding draft/think/refused text).
