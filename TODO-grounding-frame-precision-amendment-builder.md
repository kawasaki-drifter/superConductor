# TODO — `gates/grounding-frame-precision` (`G-FPR`) amendment `FPR-3`/`FPR-4` — builder

Source: `REVIEW-r280-ledger-hygiene-gate-24GROUND-P55-and-P46-P53-amendment.md` §3, amending
`gates/grounding-frame-precision/CONTRACT.md` change-log row 2, against `24GROUND-P46`/`24GROUND-P53`.

## Fix applied

`api/grounding/frameOperatorSenseActive` (`api/grounding/support.go`) gains two new cases, same idiom
the existing `states`/`reports`/`target` cases already use — check the token immediately following the
operator, no lexicon beyond the single word already in `frameOperators`:

- `"future"` — IRREALIS forecast sense premodifies the following noun directly (`"FUTURE upgrades
  will integrate..."`). Ordinary noun sense is headed by a determiner, followed by `"of"` (`"secure the
  FUTURE of the maintenance depot"`). Discriminator: active unless the next token is `"of"`.
- `"provided"` — CONDITION sense fronts the clause it conditions. Ordinary sense is the passive verb
  "to provide", continued by `"for"` (`"policing is PROVIDED FOR by the Police Grant"`). Discriminator:
  active unless the next token is `"for"`.

## Measured result (both backends, CONTRACT §6 items 3/4 style)

```
CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestGroundingFramePrecision ./gates/grounding-frame-precision/
  GFPRreal (real on-box NLI specialist): PASS, 11/11 — future_admit, future_ctl, provided_admit,
    provided_ctl and all seven pre-existing rows all correct.
  GFPRlex  (default lexical backend):    FAIL, 1/11 — provided_admit only. future_admit/future_ctl and
    provided_ctl all correct; the other six pre-existing rows unaffected.
```

Regression (direct call, isolating the mutation and reverting — same discipline `REVIEW-r280` §0/§6 use):
confirmed by temporarily reverting to the pre-fix call and re-running — `future_admit`/`provided_admit`
(under GFPRreal) revert to the original two-row RED, `GFPRlex`'s pre-existing 9 rows are unaffected
either way. The two new switch cases are the complete, isolated diff (6 lines + comments); no other
function touched.

Package-wide regression: `CGO_ENABLED=1 go test ./api/grounding/...` has 4 FAILING tests
(`TestChunkEntailmentScoreWithFallbackDocScoped_ProductionWiring`,
`TestZeroReason_Native_NonEntailment_CarriesRawProb`, `TestZeroReason_Native_EntailerError`,
`TestZeroReason_Native_ScoreAboveZero_ReasonAbsent`, `TestZeroReason_Native_HighestProbWins_...`) —
**measured identical with this diff reverted** (temporarily removed both switch cases, re-ran, same 4
failures, same messages) — **pre-existing at `HEAD` (`29079dc6c`), not a regression introduced here.**
Not filed as a fresh finding by this builder (out of lane — a prover/reviewer finding, not mine to name);
recorded here only so the next context does not re-diagnose it as caused by this amendment.

## HOLE — `G-FPR-lex`'s `provided_admit` row is unreachable by ANY fix in this amendment's own scope

**This is a CONTRACT/fixture defect, argued, not routed around** (`PROMPT-BUILDER.md` §3: "If a gate is
wrong: say so with the argument, in your report, and stop. Do not route around it.").

`provided_admit`'s claim (`"...is funded by the Police Grant..."`) is a PARAPHRASE of the chunk's
passive verb (`"...is provided for by the Police Grant..."`) — the row is deliberately built this way,
per the CONTRACT's own note, to show `"provided"` is here the ordinary verb sense, not the CONDITION
operator. But `sentenceBacksClaim`'s condition (1) (`support.go:2477`, "CONTENT COVERAGE... every
significant token the claim asserts must actually occur in the chunk... exact-token, not substring")
runs independently of, and after, the frame-operator check this amendment fixes — and the claim's word
`"funded"` never occurs in the chunk at all. This is not a frame-sense question; it is the lexical
veto's own, pre-existing, DOCUMENTED design limit (`support.go:47`: "It does not police morphology or
synonymy"). No fix to `frameOperatorSenseActive` — or to anything else `FPR-3`/`FPR-4`'s own scope
names — can make a synonym-substituted claim pass a backend that is, by design, blind to synonymy.

**Measured, isolating before concluding:** reverted this amendment entirely, confirmed the SAME `false`
on `ChunkBacksClaim(provided_admit)` for the SAME condition-(1) reason (`"funded"` not in the chunk's
token set) — i.e. this row was never fixable by this amendment's mechanism in the first place; the
CONTRACT's own authoring-time measurement (`"ChunkBacksClaim(provided_admit) = false (wrongly
refused)"`) was measured under the backend that was ALSO blocking it via frame-guard at the time, and
removing that block exposes the second, independent, orthogonal block underneath — not something the
reviewer could have seen without removing the first block, so this is a found gap, not a missed check.

**Not fixed by this builder:** adding a synonym/paraphrase table to the lexical veto is new machinery
far outside `FPR-3`/`FPR-4`'s own named fix-shape ("a syntactic, non-semantic discriminator in the same
idiom the original fix already uses") and outside this CONTRACT's scope entirely — exactly the kind of
unreviewed widening `gates/` ownership exists to prevent. The lexical veto's synonym-blindness is a
cross-cutting, long-standing, documented design choice (`support.go:47`), not specific to this row.

**Options for the reviewer, not decided here:**
1. Re-word `provided_admit`'s claim to restate the SAME words (`"...is provided for by the Police
   Grant..."` minus some droppable tail) rather than a synonym substitution — tests the frame-sense fix
   without also requiring synonymy the lexical backend cannot do.
2. Scope `G-FPR-lex`'s census to exclude `provided_admit` (same posture `G-BKP`/`G-HOS`/etc. already
   take toward "no real-backend arm owed" for backend-INdependent mechanisms — this would be the mirror,
   "no lexical-backend arm owed for a row whose admit side requires synonymy").
3. Accept `GFPRreal`'s full pass (11/11) as sufficient certification for `FPR-4`, since the mechanism
   fixed (`frameOperatorSenseActive`) is itself backend-independent — reached before either backend is
   consulted, same hoist-structure argument every sibling CONTRACT in this arc already uses — and the
   lexical arm's one remaining failure is provably a DIFFERENT, unrelated mechanism's limit, not this
   one's.

## Status: NOT committed, NOT done

Per `docs/03`/`PROMPT-BUILDER.md` discipline, code is left in the working tree (verified, not reverted)
rather than landed as a false "done" — but per `REVIEW-r255`'s own finding (an uncommitted builder diff
is itself a hole), this TODO is committed alongside it so the diff has a paper trail and a named
argument rather than sitting dirty. `TestGroundingFramePrecision` is RED (`go test` exit 1) on exactly
the one row named above; this is not silently claimed green.

## Next (builder, unblocked)

Moving to the next unblocked item while this is reviewer-owed. Per the work-selection rule and the
current pin (`ops/conductor/ADDENDUM.md` §4), `24GROUND-P56` (`gates/grounding-frame-clause-boundary`,
the trailing CONDITION-class scope gap found during this same CONTRACT's own authoring) is
reviewer-owed, not builder-ready — nothing else in this family is gated yet. Checking
`DECISIONS-PENDING.md`/`BUILD-QUEUE.md` for the next queued, gated unit.
