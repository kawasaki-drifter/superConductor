# REVIEW r299 — gate `24THREAD-P2` (`gates/L3.7` T10, thread-retrieval fusion), arc slot 2

## 0. Orientation

`git log --oneline -3` at start: newest `951409ca1` (r298, regular reviewer, accepted `gates/perf-entail-sharing`'s mutant pass — `24PERF-P1` done). Per `ARC-SLOT-2.md` §2: acceptance debt first (none — nothing
sits green with a mutant pass owed, and no mutant script is broken). Then count builder-actionable RED
units: exactly **one** (`gates/ingest-nested-corpus`, `24INGEST-P7`, gated at r297, not yet built — the
builder round after r298 built `gates/perf-entail-sharing` instead). 1 < 2, so this round authors the next
gate rather than stopping.

**Choosing the next unit, per `ops/CONDUCTOR-RUNBOOK.md` ADDENDUM §4 (severity-first among actionable
OPEN reviewer-lane findings):** read `OPEN-FINDINGS.md` in full. HIGH rows: `24GROUND-P58`/`-P59`
(over-admission, preempts everything per the V1-LINE pin — but both are reviewer-complete already; each
stays honestly RED on its own `a`/`b`/`c` arms pending the OPERATOR's application of `D-40`'s
`citation_withheld` prepared diff, so there is no further reviewer action available on either today),
`24INGEST-P7` (already gated, builder-fed), and **`24THREAD-P2`** (filed 2026-10-13 21:10 from the
operator's own LIVE report, "Reviewer lane: gate" — not yet gated, not blocked on anything). `24GROUND-P53`
(the frame/adjunct over-refusal residual, also HIGH-for-dogfood) is the other live candidate, but two
reviewer rounds have already narrowed it with diminishing returns (CONTRACT's own text: "no syntactic
discriminator found," "likely ungateable... at all" for one of its three shapes) — `24THREAD-P2` has a
concrete, already-diagnosed mechanism and a clean fixture seam, so it is the better use of one round under
`ARC-SLOT-2.md`'s own instruction to gate the MECHANISM, not grind a hard semantic residual further. Both
are legitimate choices; this is recorded as a judgment call, not a forced one.

Checked `24THREAD-P2` is not already covered: `OPEN-FINDINGS.md`'s own row names `gates/L3.7` as the unit
and the fix direction ("retrieve a threaded turn on the bare question AND on the question joined with the
thread's prior questions... fuse, then trim"). `gates/L3.7` is ACCEPTED (T1-T9 green) — so this is a NEW
property on an already-shipped unit, same shape as `24THREAD-P1`'s own T9 amendment, not a fresh gate dir.

## 1. What I read, before writing anything

Read `cmd/scd/verbs.go`'s `streamAnswer`/`retrieveKnown` in full (both already exist; reading EXISTING code
to gate a NEW property on it is correct per `docs/03-METHOD.md` §3 — only an UNBUILT unit's implementation
is off limits). Confirmed directly, not assumed:

- `streamAnswer` (`:841`): `known, admitted, contextText := e.retrieveKnown(question, e.threadChunks(tc.turns))`
  — `question` is the bare current-turn string. `threadQuestionsBlock(tc.turns)` (`:849`, `threadText`) is
  built AFTER this call and reaches only `e.run`'s drafting prompt (`:852`), never `retrieveKnown`.
- `retrieveKnown` (`:1136`): calls `e.retrieve(query, knowledge.RerankedMax)` with that same bare `query`,
  then separately unions `extra` (`e.threadChunks`, T9's OWN re-fetch of turn 1's prior CITATIONS by id) —
  a completely different mechanism from fresh retrieval.
- So a chunk that was never cited by an earlier turn, and that the bare follow-up text alone does not rank
  for, can never reach a threaded turn's context — exactly the operator's measured case
  (`ops/24GROUND-P58-LIVE-evidence/trace.txt`: "What is replacing it?" after an SA80 question never
  retrieves the Grayburn passage, because neither the bare follow-up nor the prior turn's OWN citations
  name it).

This is a DIFFERENT axis from `24THREAD-P1`/T9 (a chunk already cited, dropped by a capped re-fetch). I
named that distinction explicitly in the CONTRACT so a future round does not conflate the two mechanisms
or treat one's fix as satisfying both.

## 2. What I gated — `gates/L3.7` CONTRACT.md amended, new property **T10**, `TestL37T10_ThreadedRetrievalFusion`

**CONTRACT.md** (change log #5): added T10 to the §1 table; §2 item 7 (the owed fixture — one new chunk,
`thread-fuse-new-1`, reachable through `e.retrieve` only when the query it is actually called with
contains a trigger term, `"harrow"`, carried by the thread's PRIOR turn, never by the follow-up's own
bare text; one reserved keyword, `threadfuse echo`, for turn 2 only — turn 1 needs no scripted branch,
since what must carry the trigger is its own recorded QUESTION text, not its claims); §3 gained the
fixture's own frozen constants; §5 item 8 names TWO owed mutants (the fusion-reversion mutant, and the
blanket-widen mutant the CONTROL arm exists to catch).

**Why the superset must be keyed on query CONTENT, not on which question was asked** (T9's own dispatch
style): T9's `scalecheck seed`/`scalecheck echo` pair works because turn 1 directly asks about the chunk.
T10 needs to tell apart "the follow-up's own bare text" from "the follow-up fused with thread context," and
those are the SAME question string under either hypothesis — only the STRING ACTUALLY PASSED to
`e.retrieve` differs between them. A per-question dispatch (T9's shape) cannot express that; the fixture
closure has to inspect the query argument itself for the trigger term, the same primitive T9's own
`wireVerbs` already demonstrates it can do (`strings.Contains(strings.ToLower(query), "scalecheck seed")`).

**`gates/L3.7/g_l37_fuse_test.go`**, two subtests:

- Threaded arm: turn 1 (no thread) asks `fuseSeedQuestion` ("What is the current status of the Harrow
  programme?"); confirms its own recorded `Domain["question"]` carries `"harrow"` before trusting turn 2 at
  all. Turn 2 (same thread) asks `fuseFollowupQuestion` ("threadfuse echo: has it been finalized yet?" —
  zero token overlap with `"harrow"` or the chunk's text, by construction) and must show
  `threadFuseSentinelText` in its own echoed drafting context.
- CONTROL: the IDENTICAL `fuseFollowupQuestion`, sent with no thread at all, must NOT show it — proving
  admission is thread-driven, not a blanket widen.

**Run at authoring time, actually executed:**

```
CGO_ENABLED=1 go vet -tags gate ./gates/L3.7/...                                   → clean
CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestL37T10 ./gates/L3.7/...
  --- FAIL: threaded arm   — "no ECHO claim found... `threadfuse echo` branch is not in place yet"
  --- FAIL: CONTROL arm    — same reason
```

Both fail at HARNESS SETUP, not at the real assertion — the correct RED-by-construction starting state
(CONTRACT.md §1's own convention for T1-T9, now T10 too): nothing in `cmd/scd/verbs_gate.go` recognises
`threadfuse echo` yet, and nothing anywhere fuses thread text into a retrieval query, so there is nothing
for the real assertion to even reach.

**Regression, independently re-run, not assumed:** my only changes are a new CONTRACT section, two new
`const` blocks (zero collision with existing fixture tokens — checked `harrow`/`fusesent`/`thread-fuse`
appear nowhere else in `gates/` or `cmd/`), and one new test file. No existing fixture file, no product
code, touched.

```
CGO_ENABLED=1 go test -tags gate -count=1 -v -run 'TestL37T5|TestL37T6' ./gates/L3.7/...   → PASS (all 3)
CGO_ENABLED=1 go test -tags gate -count=1 -v -run 'TestL37Thread|TestL37T9' ./gates/L3.7/... → PASS (all 9 subtests)
```

T1-T9 are unaffected — all still green, exactly as `gates/L3.7` was left at its own acceptance. Only the new
T10 is red.

## 3. HOLES / owed, for the builder

- Fixture: wire the new chunk + the `threadfuse echo` keyword in `cmd/scd/verbs_gate.go` per CONTRACT §2
  item 7 — the HOW is the builder's, same discipline as every prior T-property's fixture.
- Product: `retrieveKnown`'s query must fuse the thread's own prior-turn text (or entity terms derived from
  it) BEFORE calling `e.retrieve`, not after — CONTRACT §1 T10 and §2 item 7 state the observable
  requirement; the exact fusion mechanism (concatenation, a separate entity-extraction pass, a second
  `e.retrieve` call merged by RRF) is the builder's choice, same as `docs/design/L3.7-thread.md`'s own
  "mechanism is the builder's" rule, with the three named exceptions in CONTRACT §0 untouched by this
  amendment.
- Both owed mutants (§5 item 8) are reviewer work at acceptance, not now — no mutant is owed at authoring,
  same as every prior T-property.

## 4. Nothing accepted this round; nothing closed

This round only guards + reds a new property on an already-accepted unit. `OPEN-FINDINGS.md`'s own
`24THREAD-P2` row is NOT closed by this — Status closure needs the fix to exist and the mutant pass to run
(`docs/03` §4; the delegation requires independently re-verified substance, not a gate's mere existence).
I did not touch `OPEN-FINDINGS.md` this round to avoid conflating "gated" with "closed."

**Hygiene note, not acted on this round (recording per `docs/03-METHOD.md` §0's "say when you are wrong /
when a row is stale" discipline, scope-limited to what I touched):** `OPEN-FINDINGS.md`'s own `24PERF-P1`
row still reads `OPEN` despite r298's acceptance (`951409ca1`) — a `Status` closure is reviewer-delegated
work distinct from gating, and I did not do it this round because it is not the unit I gated; naming it
here so it is not lost, not fixing it as a drive-by.
