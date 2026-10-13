# TODO — builder, `gates/L3.7` (thread memory, "thread, not chat") — session state

## State at session start

`REVIEW-r272` gated `gates/L3.7/` CONTRACT-first: T1–T8, RED by construction (T5/T6 green as regression
floors — generic `Envelope.Domain`/`Store` properties already true today). `24GROUND-P54` (CWP-4) was
built first this session (preempts per the v1-line work-selection rule); once that closed, `L3.7` was the
only unblocked builder-lane item.

## Built this session

Full detail in `REPORT-L3.7-builder.md`. Summary:

- `cmd/scd/verbs.go`: `/v1/ask` gains `thread` (request, optional) / `thread` (response, always present) —
  `resolveThreadContext` queries the record (newest-first, bounded at `threadContextN=5`) for a named
  thread's own prior turns; `Domain["thread"]/["parent"]/["question"]/["citations"]` stamped on every
  answer/report envelope (`threadDomain`); `threadChunks` re-fetches a thread's prior MEASURED citations
  by id and unions them into `retrieveKnown`'s admission pass; `threadQuestionsBlock` renders prior
  QUESTIONS ONLY into a new, distinctly-marked prompt section (never prior answer prose); `classifyAskKind`
  gained a `priorKind` parameter for T8 (an ambiguous refinement defaults to Report when the thread's own
  last turn was one).
- `cmd/scd/verbs_gate.go`: the Ajax sentence appended to `fixture-known-2` (not a new chunk, per CONTRACT
  §2 item 1); `gateThreadAskedAbout` (reads the new prompt section only); an Ajax witness branch (T4); a
  leakprobe seed/followup/echo branch (T2/T3/T7), per CONTRACT §2 items 2–4.
- `cmd/scd/verbs_knownset_test.go`: updated for `retrieveKnown`'s new `extra` parameter (builder's own
  test, not a gate).

## Gate state at session end

```
go test -tags gate -count=1 -v ./gates/L3.7/...
  T1 (both subtests)  PASS
  T4                  PASS
  T5a/T5b/T6          PASS (unchanged, generic regression floors)
  T8                  PASS
  T2                  FAIL — setup check itself
  T3                  FAIL — setup check itself
  T7                  FAIL — setup check itself
```

**5 of 8 properties green. T2/T3/T7 are blocked by a single, named structural conflict — not three
separate failures** (full argument, `REPORT-L3.7-builder.md` §"Why T2/T3/T7 cannot pass as specified"):
an honestly-ungrounded claim's TEXT cannot reach `/v1/ask`'s wire `claims[]` under the ALREADY-ACCEPTED
`servedOnly` invariant (B7, `cmd/scd/verbs.go`), and cannot reach `/v1/report`'s `lines[]` either —
`AssembleReport` unconditionally replaces an ungroundable line's text with the literal `UNKNOWN`
(`services/agent/report.go`). CONTRACT §2 item 4's own fixture text ("always served ungrounded... its
only purpose is to appear on the wire") assumes a path that does not exist in the shipped product. I did
not weaken `servedOnly` or `AssembleReport`'s substitution to force this green — both are frozen,
ACCEPTED invariants with their own named defects they close, and routing around either to pass a gate is
exactly `docs/03`'s "no fake controls" rule.

## A separate, more severe finding surfaced while re-running CONTRACT §2 item 5's owed regression sweep

**Three ALREADY-ACCEPTED gates are silently broken on `main`, independent of this session's own work:**
`gates/ask-dispatch`, `gates/verbs-substance`, `gates/grounding-frame-class` (`G-FRC-w`). Verified
pre-existing (full argument and git archaeology, `REPORT-L3.7-builder.md`'s own section) — not caused by
this session. `gates/compute` stays green. This is the SAME root cause as the T2/T3/T7 blocker above,
seen from the other side: `gates/ask-dispatch`'s own `terminalResult.Body string` field has decoded the
wrong JSON type ever since L3.8 added `Body []wireSpan` to the wire (commit `8e8a5951d`, which the
ask-dispatch test file itself was never updated to match); `gates/verbs-substance`'s `G-VSUB-a` and
`gates/grounding-frame-class`'s `G-FRC-w` both assert that an UNCITED/downgraded claim's text reaches the
served `claims[]` array, which `servedOnly` (B7, commit `4505a86f8`) has filtered out ever since — and
`verbs-substance`'s own last confirmed-green commit (`632d667a8`) is a strict ancestor of B7's commit, so
it has never been re-measured since B7 shipped.

**This is reviewer-lane, not builder-lane**: `gates/ask-dispatch/g_dispatch_seam_test.go`,
`gates/verbs-substance/g_verbs_substance_test.go` and the `G-FRC-w` test file are all under `gates/` —
mine to report, never to edit. `servedOnly`/`AssembleReport`'s substitution are product code I could
technically touch, but both are ACCEPTED invariants closing their own named defects (B7: "a refused
claim's drafted Text rode along in claims[] ... the operator saw a verifier-refused sentence displayed as
if it were the answer"); weakening either to green a sibling gate would reopen B7's own finding.

## HOLES

1. **T2/T3/T7 cannot be built to green under the CONTRACT as written** — named above and in the REPORT at
   length. The fixture branches (Ajax/leakprobe/echo) ARE built exactly to CONTRACT §2 item 4's own text;
   the blocker is the gate's OWN observation point (`/v1/ask`'s SSE terminal `claims[]`), not anything
   missing from the fixture. Recommend the reviewer either (a) retarget T2/T3/T7's observation to
   `/v1/transparency`'s own record read (which serves `Envelope.Body` verbatim, unfiltered by
   `servedOnly` — T1's own test already uses exactly this surface for its record-linkage checks), or (b) a
   CONTRACT amendment naming a different fixture shape that can reach the wire while honestly ungrounded
   (there may not be one, given AssembleAnswer's property 2 / AssembleReport's own invariant).
2. **`gates/ask-dispatch`, `gates/verbs-substance`, `gates/grounding-frame-class` are silently red on
   `main`**, unrelated to this unit, found only because CONTRACT §2 item 5 directed the regression sweep.
   This is the single highest-severity item in this report — three ACCEPTED units' own exam is not
   measuring what they were accepted for, and `24CONF-P37` (cited in this repo's own recent history) named
   exactly this class of gap in the mechanical tripwire's reach. Filed here rather than invented as a new
   `OPEN-FINDINGS` row — that disposition is the reviewer's call, not mine.
3. **`threadContextN=5` is this builder's own choice** (CONTRACT §0 exception 3 leaves it open), not
   measured against any real dogfood thread length. A future finding that 5 is too small/large for real
   use is a LIVE finding per CONTRACT §4, not a defect in this round.
4. **The "citations" Domain key is this builder's own mechanism choice**, not named in CONTRACT §0
   exception 1's own enumerated three keys (`thread`/`parent`/`question`). Reasoned through in the REPORT:
   T3's own design text ("the re-fetched chunks behind their citations") needs SOME way to recover a prior
   turn's citations without ever reading `Envelope.Body` (which carries claim TEXT, forbidden by §0
   exception 2) — a fourth, ids-only Domain key is the one mechanism satisfying both constraints at once.
   Not reviewer-ratified; flagged so a future round does not assume it was.
5. **Not independently verified against a REAL (non-fixture) corpus or model** — this unit's own CONTRACT
   §1 scopes T2–T4/T7/T8 to the deterministic `-tags gate` harness; CONTRACT's own Acceptance line
   ("then the operator runs a real follow-up chain on the glass") is explicitly post-acceptance, not this
   round's job.

## Next

T1/T4/T5/T6/T8 are genuinely green and worth landing; T2/T3/T7 need the reviewer's own call on CONTRACT's
observation mechanism before any builder work can move them. The sibling-gate regressions (HOLE #2) are,
I think, the thing that should actually get picked up first — three already-shipped exams reading green
on the ledger while silently measuring nothing.
