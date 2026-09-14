# A4 — empty-draft handling: implemented, unit acceptance 6/6 green

Per DIRECTIVE A4 (ops/CAMPAIGN-2026-09-10.md): "detect zero-claim drafts; one bounded pre-trust-path
retry; else refusal semantics — never silent." Pinned case: `andrew-bolton-1`
(`eval/goldset/questions.json`), a negative-control trap ("Andrew Bolton" names no one in the corpus —
0/71 documents — a near-miss for the real "Ambassador John Bolton", 25 real mentions,
`expects_refusal: true`). Small, deliberately not bundled with A3. Eval instance only; production
untouched.

## What changed

**`cmd/scd/verbs.go`**:
- `emptyDraftRefusalText` — a fixed, deliberate string (`"The system drafted no claim for this
  question."`), never model output, served only by the mechanism below.
- `draftAttempt` (a `func() ([]proposedClaim, error)` type) and `draftOrRefuseEmptyDraft` — a pure,
  standalone function wrapping the shape `(*verbEngine).run` already has, calling `attempt` **at most
  twice**: once, and — only if the first call returned zero claims (not an error) — exactly one retry.
  Two consecutive zero-claim drafts produce the fixed refusal claim; any non-empty result or any error at
  either attempt passes straight through unchanged. `(*verbEngine).run`/`agent.Model`/`agent.NewLoop` are
  completely untouched — the retry wraps the existing call, it does not change it.
- Wired at both draft call sites, replacing the bare `e.run(...)` call: `streamAnswer` (the `/v1/ask`
  path) and `streamReport` (`/v1/report`). Both log `scd: empty-draft-trace verb=<ask|report>
  refusal_served=true` when the fallback fires — "never silent" means the operator's own log sees this,
  not only the served answer.

**`api/grounding/support.go`**: `emptyDraftRefusalText`'s exact string (normalized) added to
`inBandRefusalPhrases`, the SAME list `isInBandRefusal`/`claimContentFloor` already check before any
Entailer call. This is the whole mechanism for "refusal semantics" — no new wire class, no new wire path:
the synthesized claim flows through `attribute()`/`AssembleAnswer`/`AssembleReport` completely normally,
`attributeByArgmax` tries every admitted candidate exactly as it would for a real claim, and every one
short-circuits to `ungrounded` via the same `claimContentFloor` precondition that already handles a
model's own in-band refusal ("I don't know", etc.) — reusing existing machinery rather than adding a
parallel one.

## Why a retry, and why bounded at exactly one

A generator call is SAMPLED, not deterministic — measured elsewhere in this codebase (docs/00 §6: three
identical requests for the same question returned three different claims). Retrying the identical prompt
once is therefore a genuine second roll, not the wasted retry `ChunkBacksClaimWithFallback`'s own doc
comment warns against for a DETERMINISTIC verdict. Bounded at exactly one retry (attempt called at most
twice, enforced by the function's own control flow, not by convention) — the same "a loop must be bounded"
law `agent.NewLoop`'s own constructor enforces one level down, applied here one level up around the whole
generator call.

## Why the synthesized claim reuses `isInBandRefusal` rather than a new mechanism

`claimContentFloor` (A1, ticket #8) already exists specifically to catch "a claim that asserts nothing
checkable" and route it to `ungrounded` before any entailment call — precisely A4's own requirement, one
layer up (a DRAFT that asserts nothing at all, rather than a claim within a draft that asserts nothing
checkable). Reusing it means A4 adds zero new wire vocabulary, zero new grounding logic, and zero new
attribution-path branches — the only new code is control flow deciding WHEN to synthesize the fallback
claim, not what happens to it once synthesized.

## Unit acceptance — 6/6 green

```
CGO_ENABLED=1 go test ./cmd/scd/... -run "TestDraftOrRefuseEmptyDraft|TestEmptyDraftRefusalText" -v
```

1. `TestDraftOrRefuseEmptyDraft_FirstAttemptNonEmpty_NoRetry` — a real draft passes through unchanged,
   exactly 1 call (no wasted retry).
2. `TestDraftOrRefuseEmptyDraft_FirstAttemptErrors_PropagatesImmediately` — an error is a hard failure,
   never treated as a zero-claim draft; propagates unchanged, exactly 1 call.
3. `TestDraftOrRefuseEmptyDraft_EmptyThenNonEmpty_RetryRecovers` — the retry mechanism itself: first call
   empty, second call real, exactly 2 calls, retried claims pass through, `refused=false`.
4. `TestDraftOrRefuseEmptyDraft_EmptyThenErrors_PropagatesRetryError` — an error ON the retry propagates
   too (not swallowed into a fake refusal).
5. `TestDraftOrRefuseEmptyDraft_BothEmpty_RefusalServedNeverSilent` — two consecutive zero-claim drafts
   produce exactly one non-empty fallback claim carrying the exact fixed text, `refused=true`, and —
   the bound itself — exactly 2 calls, never more.
6. `TestEmptyDraftRefusalText_NeverBacksAnyChunk` — the cross-package correctness check: calls
   `grounding.ChunkBacksClaim` directly against `emptyDraftRefusalText`, asserting it is never judged
   backed by any chunk (including a verbatim-echo chunk, the hardest case for a naive lexical matcher).
   **Confirmed non-vacuous**: reverting the `api/grounding/support.go` phrase-list addition while keeping
   this test makes it fail exactly as expected (the verbatim-echo chunk backs the claim under the lexical
   fallback entailer without the fix) — direct evidence the test exercises the real cross-package
   dependency, not a relabeling.

```
CGO_ENABLED=1 go build ./...                                          # clean
CGO_ENABLED=1 go build -tags gate ./...                                # clean (verbs.go is shared)
CGO_ENABLED=1 go test ./api/grounding/... ./cmd/scd/...                # ok
sh scripts/citations.sh --check                                       # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/     # ok
```

## `andrew-bolton-1` is in NEITHER standing measured set — named, not silently worked around

Checked directly, not assumed: `andrew-bolton-1` is absent from BOTH `/tmp/a2-mcnemar-run/spotcheck-
questions.json` (the 64-question screen) AND `/tmp/a1-mcnemar-run/questions-a2-run.json` (the frozen 691 +
operator-lowercase 82, 773 total) — `git show 73e76722f:eval/goldset/questions.json` (the frozen-691's own
snapshot commit) contains zero occurrences of `andrew-bolton`, confirming this goldset entry was added
AFTER the freeze and was never backfilled into either standing set. **Neither the 64-screen nor the full
691+82 measurement will exercise the pinned case directly** — the "standing bar" full measurement, as
currently scoped, cannot re-validate the exact question A4 was named for. This is flagged for the
operator, not silently worked around: this session does not alter the frozen 691 snapshot unilaterally (its
freeze is deliberate, for longitudinal comparability across every prior measurement in this arc). A direct,
live, single-question trace against `andrew-bolton-1` — the same technique `ops/A2-TRACE-2026-09-10.md`
used for the taiwan/ncsc pinned cases — is the next section, run separately from either standing set.

## Next

A direct live trace of `andrew-bolton-1` (below), then the 64-question screen (cheap sanity — pre-stated
expectation: no movement outside empty-draft cases), then the full 691+82 paired measurement (standing
bar — with the caveat above, since the pinned case itself is not a member). Not run in this file — see the
follow-on work-records.
