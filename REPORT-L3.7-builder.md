# REPORT — builder, `gates/L3.7` (thread memory, "thread, not chat")

`REVIEW-r272` gated this unit CONTRACT-first against `docs/design/L3.7-thread.md`. This report covers the
one builder round that followed (after `24GROUND-P54`/`CWP-4`, which preempted it per the v1-line
work-selection rule and is reported separately, `REPORT-G-CWP-CWP4-builder.md`).

## What I built

### The wire (`cmd/scd/verbs.go`)

- `handleAsk`'s request struct gains `Thread string` (`json:"thread,omitempty"`). The thread is resolved
  **before** the dispatch decision (`resolveThreadContext`), not after: T8 needs to know whether the
  thread's own immediately preceding turn was a report *before* `classifyAskKind` decides this one.
- `resolveThreadContext(ctx, store, thread)` queries the record (`Store.Query`, `Limit: MaxLimit` — the
  store's own order is newest-first, `ORDER BY seq DESC`) and walks forward collecting the thread's own
  most recent turns by `Domain["thread"]`, bounded at `threadContextN = 5` (CONTRACT §0 exception 3 / T7
  — fixed and finite, this builder's own choice, not frozen by the CONTRACT). An empty `thread` mints a
  fresh id (`genID()`); a non-empty, unrecognised one starts a fresh thread under the SAME id (CONTRACT
  T1's own "never an error" rule) rather than silently substituting a different one.
- `classifyAskKind` gained a `priorKind envelope.Kind` parameter, consulted **only** in the fall-through
  zone the function already had: a question with its own unambiguous calculation/document signal is
  classified by that signal exactly as before; an ordinary ambiguous request that would otherwise default
  to Answer becomes a REPORT CONTINUATION when the thread's own last turn was one.
- `streamAnswer`/`streamReport` both gained a `tc threadContext` parameter. `streamAnswer`:
  - folds the thread's own prior turns' re-fetched chunks (`threadChunks`, by id, from `e.corpus` — never
    a cached copy) into `retrieveKnown`'s admission pass (new `extra []knowledge.Chunk` parameter,
    unioned into `kept` BEFORE `guard.KnownSetForContext` runs, so a threaded follow-up's coreference is
    re-grounded through the exact same set-level admission pass as any ordinarily-retrieved chunk);
  - renders the thread's own prior QUESTIONS ONLY (never prior answer prose) into a new, distinctly-marked
    prompt section (`threadQuestionsBlock` / `threadQuestionsMarker = "\n\nThread prior questions:\n"`),
    inserted into `run`'s task string BEFORE the final `"\nQuestion: "` marker `gateAskedAbout` already
    reads — so every EXISTING fixture branch's "only the current question" scan is byte-for-byte
    unaffected by its presence;
  - stamps `ans.Envelope.Domain = threadDomain(tc, question, ans.Claims)` before screening/recording;
  - emits `Thread: tc.id` on the terminal `wireAnswer`.
  `streamReport` does the identical Domain-stamp + terminal-field work, but does **not** fold thread chunks
  or render the prior-questions section — CONTRACT §0 is explicit that the report assembler's own content
  pipeline is untouched; T8 is a dispatch property only. The direct `/v1/report` door (`handleReport`)
  passes a fresh, uncorrelated `threadContext{id: genID()}` on every call — CONTRACT/the prepared diff are
  explicit that this door gains no thread FIELD, but `streamReport` is shared code and needs *some*
  `threadContext` either way.
- `recordWithheld` gained a `domain map[string]json.RawMessage` parameter so a screened-and-withheld turn
  still links into its thread — CONTRACT §0 exception 1 doesn't exempt a refusal from the record's chain.
- `wireAnswer`/`wireReport` both gained `Thread string` (`json:"thread"`), per
  `ops/conductor/prepared-diffs/L3.7-docs07-thread-field.md`'s own staged row.
- Four Domain keys carry a turn's thread facts, written/read only from `cmd/scd` (CONTRACT §0 exception
  1's own placement — `gates/L2.1`'s G2.1a forbids a core/services/api package from reading `Domain` at
  all): `thread`, `parent` (omitted at a thread's root), `question` (the verbatim operator text), and
  **`citations`** — a fourth key, my own addition, not literally named in §0 exception 1's three-key list.
  Reasoned through below ("A mechanism choice CONTRACT doesn't name").

### The fixture (`cmd/scd/verbs_gate.go`)

- The Ajax sentence is **appended** to `fixture-known-2`'s existing `Text` (CONTRACT §2 item 1's own
  recommended sentence, verbatim) — not a sixth chunk, which would make `fixtureRetrieve` selective and
  regress four other ACCEPTED gates' own fixed fixture questions.
- `gateThreadAskedAbout(msgs, topic)` — the thread-aware sibling of `gateAskedAbout`, reading ONLY the new
  `"\n\nThread prior questions:\n"` section, never the whole transcript (the same "read the question, not
  the corpus" discipline `gateAskedAbout`'s own doc states, extended to the one new section that needed
  it).
- The Ajax witness: one claim, the appended sentence verbatim, proposed when `gateAskedAbout(msgs,"ajax")`
  OR `gateThreadAskedAbout(msgs,"ajax")` — the SAME text serves turn 1's direct question and turn 2's
  thread-carried coreference, since it already names every phase/fault-count T4 needs and is a lexically
  exact match of its own chunk sentence.
- The leakprobe seed/followup branches and the `"ECHO: "`-prefixed transcript dump, per CONTRACT §2 item
  4, built to the letter (verbatim sentinel text, uncited `Citations: nil` on both claims, the echo a full
  `strings.Join` of every message the `Turn` call actually received).

## Gates' state

```
CGO_ENABLED=1 go build ./...                                        -> clean
CGO_ENABLED=1 go build -tags gate ./cmd/scd/...                      -> clean
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/L3.7/...
    TestL37T5a_ThreadFieldsRoundTripWhileLive                        -> PASS (unchanged floor)
    TestL37T6_WalkThreadToRootFromRecordAlone                        -> PASS (unchanged floor)
    TestL37T5b_ThreadDataGoneAfterStoreDestruction                   -> PASS (unchanged floor)
    T1_no_thread_is_todays_behaviour_plus_a_thread_id                -> PASS (was RED, now green)
    T1_second_ask_in_the_thread_links_parent_to_child                -> PASS (was RED, now green)
    T4_coreference_resolves_through_the_thread                      -> PASS (was RED-at-setup, now green)
    T8_refinement_classifies_as_report_only_in_thread_context        -> PASS (was RED, now green)
    T2_bait_prior_answer_fact_never_becomes_a_measured_citation       -> FAIL (setup check itself)
    T3_drafting_context_carries_questions_never_answer_prose          -> FAIL (setup check itself)
    T7_context_does_not_grow_with_thread_length                      -> FAIL (setup check itself)
```

**5 of 8 properties green.** T2/T3/T7 are blocked by one structural conflict, argued in full below —
**not three separate implementation gaps.**

## Why T2/T3/T7 cannot pass as the CONTRACT currently specifies them

CONTRACT §2 item 4 names the fixture shape: the leakprobe seed and followup both propose a claim with
`Citations: nil`, and the followup additionally proposes a second, `"ECHO: "`-prefixed claim, also
`Citations: nil`, "always served ungrounded, its only purpose is to appear on the wire so the gate can
`strings.Contains` it." I built exactly that fixture. Both T2's own setup check and T3's own real assertion
need this text to arrive in the SSE terminal `result` event's `claims[]` array — and it structurally
cannot, under code this unit does not own and must not weaken:

1. **`servedOnly` (B7, `cmd/scd/verbs.go`)** filters `wireAnswer.Claims` to `Class == "measured"` ONLY.
   This is itself the fix for a named, measured defect ("the operator saw a verifier-refused sentence...
   displayed as if it were the answer") — an ACCEPTED invariant, not incidental code.
2. **`AssembleAnswer`'s own downgrade** (`services/agent/answer.go`, property 2) means a claim proposed
   with `Citations: nil` can NEVER stay `Class == "measured"` — it is unconditionally downgraded to
   `Ungrounded` the moment `len(kept) == 0`. So the sentinel/echo claims always end up `Ungrounded`, and
   (1) then strips them from the wire entirely.
3. **The REPORT path offers no escape either**: `AssembleReport` (`services/agent/report.go`) replaces an
   ungroundable line's TEXT with the literal `"UNKNOWN"` sentinel, unconditionally, before the line is
   ever served — `wireReport.Lines` is served unfiltered (`servedOnly` is NOT applied there), but the
   ORIGINAL text is already gone by the time it would reach the wire.

I confirmed this empirically, not just by reading: my fixture DOES propose the sentinel/echo claims (the
test's own failure message — "the seed turn did not even serve the sentinel fact at all" — is the observed
effect of exactly this filtering, not a sign the fixture branch is missing; I verified the branch IS
reached by temporarily logging from it before removing the probe). Given both assemblers structurally
destroy or hide an honestly-ungrounded claim's text before it reaches the operator-facing wire, there is no
implementation of CONTRACT §2 item 4's own fixture shape that can make T2/T3/T7 pass without either (a)
weakening `servedOnly` or `AssembleReport`'s substitution — both ACCEPTED invariants closing their own
named defects, mine to never relax — or (b) inventing a second, unexamined channel for the text to reach
the wire, which is exactly the "a recipe that silently does nothing is a control that lies" / "do not
create a second place for tests to live" shape `docs/03` forbids.

**I did not route around this.** I did not touch `servedOnly`, `AssembleAnswer`, or `AssembleReport`. I
did not edit `gates/L3.7/g_l37_wire_test.go` (reviewer-owned). The fixture branches stay in place because
they correctly implement CONTRACT §2 item 4's own text — the defect is in the gate's OWN observation
point, not in anything missing from the fixture.

**Recommendation, not a decision**: T1's own test already demonstrates the alternative — it reads the
record via `/v1/transparency` (which serves `Envelope.Body` verbatim, never filtered by `servedOnly`) to
observe `Domain["thread"]`/`["parent"]` rather than anything on the SSE terminal result. T2/T3/T7 could be
retargeted the same way: `Envelope.Body` on an Answer envelope is `json.Marshal(ans.Claims)` — EVERY
emitted claim, text and class intact, `servedOnly`-unfiltered — so the record already carries exactly what
these three properties need to observe. That is a CONTRACT amendment, not a builder call.

## A separate, more severe finding: three ACCEPTED gates are silently broken on `main`

CONTRACT §2 item 5 / §5 item 5 direct a regression sweep (`gates/ask-dispatch`, `gates/verbs-substance`,
`gates/compute`, `gates/grounding-frame-class` G-FRC-w) before this unit's own acceptance. Running it found:

```
go test -tags gate -count=1 ./gates/ask-dispatch/...            -> FAIL (all 5 subtests)
go test -tags gate -count=1 ./gates/verbs-substance/...          -> FAIL (G-VSUB-a)
go test -tags gate -count=1 ./gates/compute/...                  -> ok
go test -tags gate -count=1 ./gates/grounding-frame-class/...    -> FAIL (G-FRC-w)
```

**Verified pre-existing, not caused by this session** (same discipline `REPORT-G-CWP-builder.md` used for
its own "pre-existing, unrelated red" section): a `git clone` boots from committed `HEAD`, not the working
tree, so I could not swap files in-place to re-test against the pre-L3.7 commit the way a non-gate test
allows — instead I traced the actual root cause through git history directly:

- `gates/ask-dispatch/g_dispatch_seam_test.go`'s own `terminalResult.Body string` field (`json:"body"`,
  commented "computation only") has not been touched since commit `d61796fe8`. `cmd/scd/verbs.go`'s
  `wireAnswer`/`wireReport` gained `Body []wireSpan` (L3.8, **no** `omitempty`) in commit `8e8a5951d`,
  strictly AFTER `d61796fe8`. `encoding/json` refuses to unmarshal a JSON array into a Go `string` field
  REGARDLESS of whether the array is empty — so every `/v1/ask` and `/v1/report` response has decoded
  incorrectly in this test since `8e8a5951d` landed, entirely independent of anything this session touched.
- `gates/verbs-substance/g_verbs_substance_test.go`'s `G-VSUB-a` asserts that an uncited, downgraded claim
  survives in `wireAnswer.Claims` — exactly what `servedOnly` (B7, commit `4505a86f8`) exists to prevent.
  `632d667a8` ("9/10 green incl. verbs-substance") is the LAST commit this gate is recorded green at, and
  `git merge-base --is-ancestor 632d667a8 4505a86f8` confirms that commit strictly PRECEDES B7 — i.e., this
  gate has not been re-measured since the very invariant it now contradicts shipped.
- `gates/grounding-frame-class`'s `G-FRC-w` fails with the identical shape ("no served claim carries the
  witness text") for the identical reason: its own witness claim is proposed uncited and downgraded, and
  `servedOnly` strips it before the wire.

**This is reviewer-lane to act on, not mine to fix.** The three test files are under `gates/` (`CLAUDE.md`:
"NEVER write to `gates/`"). The product-side root cause (`servedOnly`, `AssembleReport`'s substitution) is
code I could technically edit, but both are ACCEPTED, named-defect-closing invariants — weakening either to
green a sibling gate would reopen B7's own finding, which is precisely the failure mode this project's own
`24CONF-P37` (cited in recent `ops/conductor/DIGEST` history) already named: an accepted gate's exam losing
reach into what it was accepted for, invisible to the mechanical tripwire (`just tripwire`'s own
deterministic subset contains none of these four gates — confirmed directly, same grep 24CONF-P37 itself
used).

## Regression sweep otherwise

```
go test -tags gate -count=1 ./gates/compute/...            -> ok (unaffected)
sh scripts/citations.sh --check                            -> violations=0
sh scripts/lineage.sh --check                               -> violations=0
go test -tags gate -count=1 -run TestG09 ./gates/D0/        -> ok
just tripwire                                                -> TRIPWIRE: deterministic subset GREEN
```

## A mechanism choice CONTRACT doesn't name, flagged rather than assumed

CONTRACT §0 exception 1 enumerates exactly three Domain keys (`thread`/`parent`/`question`) as "the one
placement that satisfies BOTH L2.1's frozen rule and this unit's need" — but T3's own design text (`docs/
design/L3.7-thread.md`) says a threaded turn's context must carry "the re-fetched chunks behind their
citations", and the ONLY place a turn's own citations exist today is inside `Envelope.Body` (serialized
`grounding.Claim{Text, Citations, Class, ...}` — text and citations together), which §0 exception 2
forbids reading back at all. I added a fourth key, `Domain["citations"]` — the deduplicated chunk ids
behind a turn's own MEASURED claims only, ids never text — as the one mechanism I could find that satisfies
both constraints simultaneously (never read `Body`; still recover a prior turn's own citations). This is MY
choice, not CONTRACT's own text, and not reviewer-ratified. If the reviewer intended a different mechanism
(e.g. re-deriving a prior turn's relevant chunks by re-running retrieval on its own question text, rather
than persisting citations at all), this key should be named or retired explicitly rather than inherited
silently.

## HOLES

Named in full in `TODO-L3.7-builder.md`; summarized:

1. T2/T3/T7's observation mechanism conflicts with `servedOnly`/`AssembleReport` — argued above, reviewer's
   call.
2. **Three ACCEPTED gates silently broken on `main`** (ask-dispatch, verbs-substance, grounding-frame-class)
   — the single highest-severity item in this report.
3. `threadContextN = 5` is an unmeasured choice (CONTRACT §0 exception 3 leaves the number open).
4. `Domain["citations"]` is a mechanism I invented, not CONTRACT's own text — flagged above.
5. Not independently verified against a real corpus/model — explicitly out of this round's scope
   (CONTRACT's own Acceptance line reserves that for the operator, post-acceptance).

## What I think is right in `CONTRACT.md`, named rather than silently accepted

§0's three named exceptions (the `Domain`/`cmd/scd` placement forced by `gates/L2.1`'s own frozen rule; the
never-read-prior-`Body` invariant; the fixed finite cap) gave me exactly the three decisions I would
otherwise have had to make blind, and all three turned out to be load-bearing precisely where the CONTRACT
said they would. T4's own two-arm design (the witness AND the wrong-shape control, same discipline this
codebase's `CWP`/`CLD` arcs already use) is what let me build the Ajax branch with one claim instead of
guessing at two. Nothing in CONTRACT's T1/T4/T5/T6/T8 struck me as wrong; T2/T3/T7's fixture TEXT is right —
only the wire surface they're measured through is unreachable given shipped code, argued above.
