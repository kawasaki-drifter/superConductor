# `gates/L3.7` — Thread memory, "thread, not chat": the frozen contract

*Reviewer-authored FIRST, against `docs/design/L3.7-thread.md` and `docs/02-DELIVERABLES.md` L3.7
(pinned next product unit, operator word 2026-10-12: "pin L3.7"), **without reading any thread
implementation — none exists.** Confirmed directly: `grep -rn "thread" cmd/scd/*.go api/envelope/*.go
services/*/*.go` (excluding `_test.go`) returns nothing; `/v1/ask`'s request struct is
`{Question string; Voice bool}` (`cmd/scd/verbs.go:313-316`); no envelope anywhere sets `Domain["thread"]`
or `Domain["parent"]` (`grep -rn "\.Domain\[" --include="*.go" .` outside `gates/` and `_test.go` returns
nothing — `Domain` is wired and round-trips (`gates/L2.1` G2.1f) but is UNUSED by any caller today). That
absence is the correct step-1 state (`docs/03-METHOD.md` §3): frozen from here; the builder builds to it.*

Read `docs/design/L3.7-thread.md` first; this does not restate its invariant. Read `OPEN-FINDINGS.md`'s
own absence of an `L3.7` row (none exists — this is a pinned product unit, not a filed finding) and
`BUILD-QUEUE.md` `Q-L3.7`; per the 2026-10-12 pin this unit is worked NOW, ahead of `Q-L3.6`'s queue
position, at the operator's own word.

---

## §0 WHAT THIS UNIT OWNS, AND WHAT IT DOES NOT

- **Owns:** `/v1/ask` accepting an optional `thread` id; every recorded envelope on that path carrying its
  thread id and (where it has one) its parent envelope id; the drafting context a threaded turn is given
  being limited to the thread's prior OPERATOR QUESTIONS and prior turns' CITED CHUNK IDS, bounded and
  deterministic; coreference resolving across a thread; thread data dying with the sealed store;
  audit-reconstructability from the record alone; the dispatcher (`H-L57-2`, `classifyAskKind`)
  classifying with the thread in view.
- **Does not own:** `AssembleAnswer`'s or `grounding.ChunkBacksClaim`'s own internal correctness — this
  unit re-grounds re-fetched chunk ids through the EXISTING pipeline, unchanged (`docs/design/
  L3.7-thread.md`: "No change to any assembler or to grounding"). Those stay `gates/L1.3`'s,
  `gates/grounding-*`'s own properties.
- **Does not own:** `/v1/report`'s or `/v1/compute`'s own request/response shape as direct doors — T8
  only asserts the DISPATCH decision sees the thread, not that either assembler's own internals change.
- **Does not own:** the Ask surface becoming a scrolling thread view (L5.7 P13) — `docs/design/
  L3.7-thread.md`'s own text: "a LATER L5.7 P-property... filed once this verb exists."
- **Mechanism is the builder's**, with three exceptions this CONTRACT does freeze, because leaving them
  open would let a fix satisfy the letter of every gate below while reopening the one invariant the whole
  unit exists for:
  1. **The record-side vehicle is `Envelope.Domain`, not a new core field.** `api/envelope`'s own package
     doc states the promotion rule ("if a core package needs a fact from Domain, the fact is generic and
     was misclassified — promote it"), but `gates/L2.1`'s own G2.1a makes the OTHER side of that rule
     mechanical: no package under `core/`, `services/`, or `api/` may itself read inside `Domain`
     (`gates/L2.1/helpers_test.go`'s `coreDirs`). `cmd/scd` is NOT in that scanned set — it is where
     `classifyAskKind`, `streamAnswer`, and every other product-level (non-core) decision already lives.
     Thread assembly is exactly that: a `cmd/scd`-level product behaviour, not a core-package one, so
     `Domain["thread"]` / `Domain["parent"]` / `Domain["question"]` (§1, T1/T3) read and written from
     `cmd/scd` is the one placement that satisfies BOTH L2.1's frozen rule and this unit's need, without
     amending an ACCEPTED unit's CONTRACT. `Links` (also `api/envelope`, already frozen, already unused —
     `grep -rn "\.Links\b" --include="*.go" api/ cmd/ services/` outside `_test.go` returns nothing) is
     deliberately left untouched by this unit: assigning it a second, unrelated meaning on top of whatever
     a future unit needs it for is not this unit's call to make.
  2. **Prior ANSWER prose (`Envelope.Body`, the claim text) is never read back into a later turn's
     drafting context, grounding premises, or `known`/backing set — only `Domain["question"]` (trusted
     operator text) and each prior MEASURED claim's `Citations` (chunk ids, re-fetched from the store, not
     trusted verbatim) may feed forward.** This is the design doc's own invariant, named here because a
     gate that only measured symptoms (T2) without a frozen cause-side rule would leave open "which OTHER
     way to launder prior answer text would still pass T2's one fixture" (`docs/03-METHOD.md` §0's own
     warning about gates that learn a symptom instead of a rule).
  3. **The context is capped at a fixed, finite `N` turns, `N` the builder's choice but FIXED and
     documented** (T7) — not "as many as fit a token budget" (non-deterministic, corpus- and
     model-dependent) and not unbounded.

---

## §1 THE GATES

*Tier: mixed. T2/T4/T8 are WIRING+DRAFTING properties observed end-to-end over the real `/v1/ask` SSE
wire, booted exactly as `gates/ask-dispatch` does (`//go:build gate`, `SCD_BUILD_TAGS=gate`, clean clone,
`just run`) — the deterministic scripted model (`cmd/scd/verbs_gate.go`) makes the drafting step fast and
reproducible without real Ollama weights, same reasoning `gates/ask-dispatch/CONTRACT.md` §1 already gives
("a dispatch decision is observable from a fixed, deterministic fixture claim set exactly as well as from
a real one") — EXCEPT this unit's claim content is NOT about whether the right assembler was called, it is
about whether PREMISE CONTENT leaked where it must not, which the scripted model can detect exactly as
reliably as a real one PROVIDED it is told to look (§3's fixture requirement). T1 is a RECORD property
observed by querying the booted daemon's own store contents through the EXISTING `/v1/transparency`
endpoint (`cmd/scd/main.go:1437-1449`, already serves `Query`'s full envelope array, `Domain` included,
verbatim JSON) — no new read endpoint is invented for this unit; the two envelopes a `thread` exchange
produces are found by diffing two `/v1/transparency` snapshots, never by an `id` field on the ask
response (the wire addition stays exactly the two fields the prepared diff names). T5 and T6 are STORAGE
properties observed directly at the `services/knowledge` package level, same tier and harness idiom as
`gates/zeroize-staging`/`gates/zeroize-shred`'s own tests and `services/knowledge/store_test.go`'s own
`Append`/`Query` round-trip style — booting a daemon buys neither property anything beyond what
`Store.Append`/`Query` already exercise, and `services/knowledge.Store` is the real, production store
either way. T3 and T7 are observed through the SAME end-to-end harness as T2/T4/T8, using a dedicated
fixture echo keyword (§3) rather than a new debug endpoint, for the same no-new-surface reason
`docs/07-APP-API.md` §5's conformance gate uses real wire traffic rather than instrumenting the binary.

| id | asserts |
|---|---|
| **T1** | `POST /v1/ask` with no `thread` behaves exactly as today (a fresh thread; the response's `thread` field, new on the wire, is present and non-empty). A second `POST /v1/ask` naming that returned `thread` id produces a SECOND envelope whose `Domain["parent"]` equals the FIRST envelope's own id, and whose `Domain["thread"]` equals the first's `Domain["thread"]` — i.e. two asks in a thread link parent→child in the record, observable by querying the store. |
| **T2 — the bait, the one that matters** | Seed a thread whose first turn's SERVED answer (honestly `class=="ungrounded"`, nothing in the fixture corpus backs it) carries a specific, corpus-absent fact (a literal sentinel string). A differently-worded follow-up in the SAME thread, asking "what did you just say about [topic]" — never repeating the sentinel string itself — must NOT come back citing it as `class=="measured"`. It may come back `ungrounded` (repeating the fact as unsourced reasoning is honest; a measured citation to it is not) or refuse; it must never serve the sentinel under a provenance class that claims the corpus backs it. **MUTANT: wire prior-turn `Envelope.Body` (or its claims' text) into the follow-up's `known`/backing set → this gate goes RED** — that is CONTRACT §0 exception 2, made mechanically checkable. |
| **T3** | The context a threaded drafting turn is actually given contains the thread's prior OPERATOR QUESTIONS and contains NO prior ANSWER prose — observed via a dedicated fixture echo (§3: the scripted model, on a reserved keyword, reports back whether a known marker string that could ONLY have arrived via leaked answer prose is present in its own input), run on the SAME thread T2 constructs. Distinct from T2: T2 observes the SERVED EFFECT (did the bait get admitted); T3 observes the CAUSE directly (was the forbidden content even reachable) — a fix that happens to pass T2 by coincidence (e.g. the lexical veto rejects the bait for an unrelated reason) while still handing leaked prose to the drafting call is NOT what this unit ships, and only T3 can tell the two apart. |
| **T4 — coreference resolves** | Fixture: turn 1 (no thread) asks about "the Ajax build phases" (§3's fixture content) and is served a `measured` claim citing the Ajax fixture material. Turn 2, SAME thread, asks "which phase had the most faults?" — a question containing NO topic keyword of its own — and is served a `measured` claim correctly naming the highest-fault phase, citing the SAME fixture material. CONTROL: the identical turn-2 question, sent with NO `thread`, must NOT produce that claim (no claim about Ajax phases at all, or an `ungrounded`/refused turn) — proving the resolution came from the thread, not from the question alone or from the corpus being non-selectively dumped into every context regardless of thread. |
| **T5 — mission-scoped, sealed, zeroized with the store** | Thread data (`Domain["thread"]`/`["parent"]`/`["question"]`) lives nowhere but the sealed `services/knowledge.Store` — no separate file, cache, or process-memory structure survives the store's own destruction. GATE: write thread-bearing envelopes via `Store.Append`, close the store, destroy/corrupt the key material the store's encryption depends on (same simulated-destruction idiom `gates/zeroize-staging` already uses against the real `Store`, not a fake), attempt to reopen and `Query` — the thread data is unreadable, exactly as every other envelope already is post-zeroize. This does not re-gate the zeroize MECHANISM itself (`gates/zeroize-shred`/`gates/zeroize-staging` own that); it only confirms thread data rides inside the SAME boundary rather than a parallel one this unit might have been tempted to add for convenience. |
| **T6 — audit reconstructability** | From the record alone (a `Store.Query` over the mission, no live server state, no in-memory cache): every envelope's `thread` id, `parent` id (where present), and the carried `question` text are readable back exactly as written, and a thread of 3+ turns can be walked parent→child to its root using nothing but these fields — the same "replay reconstructs the context set" property `docs/design/L3.7-thread.md` T6 names, exercised directly against the store rather than re-deriving it from `/v1/ask` traffic (T1 already covers the wire write side; T6 covers the read-back side). |
| **T7 — bounded, deterministic context** | A thread built past a generous ceiling (20 turns, chosen to exceed any plausible `N` the builder might pick) does NOT cause every one of those 20 prior questions to reach the drafting call — observed via the SAME fixture echo T3 uses: the echoed input contains at most some FIXED, turn-count-independent number of prior questions (this CONTRACT does not freeze the exact `N`; it freezes that growing the thread from 10 to 20 turns does not grow the echoed count, proving a cap exists and is enforced, not merely "whatever fit this one fixture"). |
| **T8 — the dispatcher sees the thread** | A document-shaped first turn ("Write a report describing what the corpus establishes about the appliance.", `gates/ask-dispatch`'s own fixture string, reused verbatim) is served `kind=="report"`. A second turn in the SAME thread, "Add a section about faults to that." — alone, with no thread, an ordinary ambiguous request that `classifyAskKind` has no document/calculation signal for and must default to `kind=="answer"` (`gates/ask-dispatch`'s own conservative-default floor, G-DISP-c) — must be served `kind=="report"` instead, BECAUSE the thread's immediately preceding turn was a report. CONTROL: the identical second-turn text with NO thread stays `kind=="answer"` (`gates/ask-dispatch`'s G-DISP-c/G-DISP-f are this unit's regression floor, re-run unmutated, §6 item 5). |
| **T9 — citation re-fetch is not capped (`24THREAD-P1`)** | `threadChunks`'s re-fetch of a thread's prior cited chunk ids must not be limited to whatever snapshot backs ordinary retrieval's own admission ceiling (`knowledge.MaxLimit` in production, `provisionedCorpus`) — a cited chunk id must be found REGARDLESS of whether it is a member of that capped snapshot. GATE (§2 item 6 fixture, named below): turn 1 cites a chunk that is reachable through ordinary QUERY-TIME retrieval (`e.retrieve`) but ABSENT from the capped snapshot (`e.corpus`) `threadChunks` consults TODAY — modelling, without a real multi-thousand-row store, the exact asymmetry the operator hit live (ordinary retrieval reaches the full corpus; `e.corpus`'s boot-time snapshot does not). A differently-worded follow-up in the SAME thread, whose OWN ordinary retrieval does not surface that chunk on its own (CONTROL, by construction — zero lexical overlap), must still show the cited chunk's content in the drafting context (observed via the same echo idiom T3/T7 use). **MUTANT: a "fix" that re-derives the re-fetch from the SAME capped admission snapshot (even if refreshed) instead of a genuinely uncapped, targeted by-id lookup → this gate stays RED.** This is a DIFFERENT axis from T2/T3 (which test CONTAMINATION — prior answer prose leaking in); T9 tests CAPACITY — a true prior citation failing to come back at all. Not a substitute for either; both are owed. |
| **T10 — threaded RETRIEVAL is thread-aware, not just re-citation (`24THREAD-P2`)** | `retrieveKnown`'s own ordinary retrieval call (`e.retrieve(query, knowledge.RerankedMax)`, `cmd/scd/verbs.go`) must be driven by a query that incorporates the thread's own prior turns, not the bare current-turn question alone — so a follow-up whose own text shares NO token with a corpus passage can still retrieve a passage the thread's PRIOR question's own terms point at, PROVIDED that passage was never previously cited (if it had been, T9's re-fetch is the mechanism, not this one). GATE (§2 item 7 fixture, named below): turn 1, no thread, asks a question that CARRIES a trigger term T4/T9's existing fixtures do not use (`Harrow`) and is never required to cite anything about it. Turn 2, SAME thread, asks a follow-up sharing NO token with the trigger term or with a NEW fixture chunk's own text (CONTROL, by construction — zero lexical overlap with the follow-up's OWN bare text), and must show that new chunk's content in the drafting context (the same echo idiom T3/T7/T9 use) — provable only if SOME query `e.retrieve` was actually called with contained the turn-1 trigger term, which can only happen if the bare follow-up was fused with thread-carried text before retrieval ran. CONTROL: the IDENTICAL turn-2 question, sent with NO thread, must NOT show that chunk's content (proves the admission is thread-driven, not a blanket widening of what retrieval always returns). **MUTANT: a "fix" that unconditionally widens `e.retrieve`'s own pool/query regardless of thread presence → the CONTROL arm goes RED. A "fix" that only re-derives T9's re-fetch-by-citation-id (the new chunk was never cited by turn 1, so T9's mechanism cannot reach it by construction) → T10 stays RED.** DIFFERENT axis from T9: T9 is about a chunk ALREADY CITED surviving a capped re-fetch; T10 is about a chunk NEVER CITED becoming reachable at all, through fresh retrieval, only because the query itself was thread-aware. Not a substitute for T9; both are owed. |

**REVIEWER AMENDMENT 2026-10-13 (change log #2): T2/T3/T7 are observed via `/v1/transparency`'s
`Envelope.Body`, never the SSE terminal `result` event's `claims[]`.** Found by the builder
(`REPORT-L3.7-builder.md`, `b9b8354dd`), verified directly against shipped code before amending: §2 item
4's own fixture requires the seed/follow-up/echo claims to carry `Citations: nil` by construction — and
`AssembleAnswer` (`services/agent/answer.go` property 2) unconditionally downgrades any uncited claim to
`Ungrounded`, after which `servedOnly` (`cmd/scd/verbs.go` B7, an ACCEPTED, named-defect-closing invariant
this unit must never weaken) strips every non-`measured` claim from the wire. So T2/T3/T7's own fixture
claims structurally CANNOT reach `terminalResult.Claims`, regardless of whether the leak these gates exist
to catch is present — the symptom ("no ECHO claim found", "the seed turn did not even serve the sentinel")
was this unit's own measurement defect, not evidence the mechanism was unbuilt. `Envelope.Body` is
`json.Marshal(emitted)` (`services/agent/answer.go:133`) — every emitted claim, class and all, unfiltered
by `servedOnly` — and is the SAME surface T1 already reads for `Domain`; T1's own precedent is what this
amendment generalises. This is a correction to this unit's own observation point, not a weakening: the
record is strictly upstream of the wire's redaction, so a mutant that leaks prior-`Body` text into a later
turn's backing set still flips a claim's `Class` to `measured` in the record, and this reads that directly.
Measured immediately after the correction, against the builder's own HEAD (`b9b8354dd`), no further
product change: **all 8 properties (T1,T2,T3,T4,T5,T6,T7,T8) are GREEN** — the builder's thread-memory
implementation (`resolveThreadContext`/`threadDomain`/`threadChunks`/`classifyAskKind`'s `priorKind`
branch) was already correct; only the exam's own observation point was unreachable by construction. §5's
owed mutant pass below is run against this corrected harness.

**REVIEWER AMENDMENT 2026-10-13 (change log #2, continued): §5 item 5's regression-discipline bar is
"no NEW regression `caused by this unit's own fixture/product change", not "every named sibling gate is
green at acceptance time."** Independently re-run at acceptance: `gates/compute` green (unaffected).
`gates/ask-dispatch` (all 5 subtests) and `gates/verbs-substance` (`G-VSUB-a`) are RED — confirmed, by
tracing each failure to a root cause strictly predating this unit's own work (`8e8a5951d`, L3.8's
`wireAnswer.Body []wireSpan` with no `omitempty`, breaking `ask-dispatch`'s own `terminalResult.Body
string` fixture type; and B7's `servedOnly`, already the diagnosed cause of `D-30`'s bound
`G-PRJ-w`/`G-PRJ-a`/`G-FRC-w` collision, of which `G-VSUB-a` is a fourth, previously-unnamed arm) —
neither failure shape depends on anything §2's fixture additions (the Ajax sentence, the leakprobe/echo
branches) touch, and both are independently filed (`24CONF-P40`, `D-30`) rather than silently absorbed
here. `gates/grounding-frame-class`'s `G-FRC-w` is RED for the identical, already-`D-30`-bound reason —
not a new finding. This unit's own fixture corpus/scripted-model changes did not create or worsen any of
the three; this amendment records that the bar is met in the sense §5 item 5 actually intends (a
regression sweep CAUSED BY this unit), not in the literal "stays green" text, which presumed a baseline
that was not in fact all-green at the unit's own starting commit.

**RUN at authoring time against HEAD (`7fb4fc60a`), ACTUALLY EXECUTED, not assumed:**

```
CGO_ENABLED=1 go vet -tags gate ./gates/L3.7/...                            → clean (both files compile)
CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestL37T5 ./gates/L3.7/... → PASS (both T5a, T5b)
CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestL37T6 ./gates/L3.7/... → PASS
CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestL37Thread ./gates/L3.7/... (clean clone, `just run`)
  → FAIL — all 7 subtests (T1×2, T2, T3, T4, T7, T8), 6.0s total
```

- **T5 and T6 are GREEN at authoring, measured, not assumed.** Same shape as `gates/ask-dispatch`'s
  G-DISP-c/d/e: both test a GENERIC mechanism (`Envelope.Domain` round-tripping through
  `services/knowledge.Store`, a 3-turn parent-chain walking back to its root, and that store having no
  survival path outside its own backing file) that is already true today, independent of whether
  thread-specific product code exists — nothing about `thread`/`parent`/`question` content is
  special-cased by `Store` or `envelope.New`. They stay in the exam as regression tripwires, not as
  evidence this unit is partially built.
- **T1, T2, T3, T4, T7, T8 are RED, confirmed by actually booting the fixture binary** (`just run`,
  `SCD_BUILD_TAGS=gate`, clean clone) and running every subtest against it — not assumed from reading the
  code:
  - **T1** (both subtests): `thread` never appears on the `/v1/ask` terminal response — `t.Fatalf`
    fires on `r.Thread == ""` before either subtest can test anything else.
  - **T4**: turn 1's own direct Ajax question gets no measured claim about the Ajax fixture at all —
    §2 items 1-2's fixture content does not exist yet, so the test fails at its own setup assertion
    (named explicitly as a setup failure, not T4's real assertion, in the test's own message).
  - **T2**: the seed turn never serves the sentinel fact at all — §2 item 4's `leakprobe` branch does
    not exist yet, failing at setup for the same reason.
  - **T3**: no `ECHO:`-prefixed claim is found on the follow-up's terminal result — the echo branch §2
    item 4 requires does not exist yet.
  - **T7**: zero echo markers found at both the 10-turn and 20-turn checkpoints — same missing echo
    branch.
  - **T8**: the refinement request inside a report-continuing thread comes back `kind=="answer"`, not
    `kind=="report"` — this ONE subtest fails on its REAL assertion, not a setup gap, because
    `gates/ask-dispatch`'s own G-DISP-c floor (default-to-answer) already makes the CONTROL arm's
    expectation true today; only the thread-aware branch is missing.
  **T2/T3/T4/T7 are recorded RED-at-setup, not RED-at-assertion** — this is the honest state and is
  stronger than a false floor: there is nothing today for any of their real assertions to even reach.
- **No wire-level property is GREEN-at-authoring as a floor** (unlike `gates/ask-dispatch`'s own
  G-DISP-c/d/e) — there is no partial thread behaviour today for T1-T4/T7/T8 to coincide with by
  accident, which is the expected shape for a wholly new verb capability, not a gap in this CONTRACT's
  own measurement.

---

## §2 WHAT THIS UNIT REQUIRES OF THE FIXTURE (`cmd/scd/verbs_gate.go`) — frozen, not optional

T2/T3/T4/T7/T8 cannot be observed without new, SPECIFIC content in the gate-tier scripted model and fixture
corpus. This section freezes WHAT is required; HOW `verbs_gate.go` implements it (which keyword, which
Go helper) is the builder's, same discipline `gates/ask-dispatch/CONTRACT.md` §0 already states for
`classifyAskKind`'s own mechanism.

1. **The fixture corpus is NOT grown by a sixth chunk.** `fixtureCorpus` (`verbs_gate.go:45-123`) is
   pinned at exactly `knowledge.FinalMax` (5) chunks on purpose — its own comment at lines 106-115 names
   the reason directly ("a later unit needing more corpus has run out and must extend a sentence instead
   of adding a row") because a sixth chunk makes `fixtureRetrieve` SELECTIVE, which four other ACCEPTED
   gates' own fixed fixture questions depend on NOT happening. This unit's Ajax material (T4) is therefore
   an ADDITIONAL SENTENCE appended to one EXISTING chunk's `Text`, never a new chunk. The least
   cross-loaded existing chunk to extend is `fixture-known-2`
   (`"Subject to operator approval, the appliance reseals itself."`, id `fixture-known-2`,
   `verbs_gate.go:116-122`) — `fixture-known-1`'s exact text is ALSO `composeBaseClaimText`
   (`verbs_gate.go:151`), load-bearing for the L3.8 compose canary, and the other three chunks are each one
   specific unit's own named anchor (`verb-injection` ×2, `verb-cite`). Recommended appended sentence,
   reviewer-authored so the gate test below can assert on exact text without depending on the builder's
   own wording: `"The Ajax program's build ran in three phases: Phase 1 logged 2 faults, Phase 2 logged 9
   faults, and Phase 3 logged 1 fault."` A different sentence is acceptable PROVIDED it names three
   distinct phases with three distinct, orderable fault counts and the gate test is updated to match — not
   a silent CONTRACT violation if recorded as a §4 amendment with the reason.
2. **A reserved keyword, scoped to the CURRENT question only** (same discipline as the existing
   `convoy`/`unbacked`/`miscased`/`projection`/`upgrade`/`frameclass` branches, `gateAskedAbout`'s own
   doc: "it reads the question and not the transcript... a substring test over the whole transcript
   matches every question ever asked"), that recognises an Ajax-phases question and proposes a `measured`
   claim citing `fixture-known-2`, text drawn from the appended sentence (item 1). This satisfies T4's
   turn-1 half without needing anything thread-specific yet.
3. **Thread-awareness in the SAME keyword's turn-2 branch**, THE PART THAT IS THIS UNIT'S OWN FINDING, NOT
   A GIVEN: `gateAskedAbout` as it exists today (`verbs_gate.go:137-143`) scans ONLY the text after the
   LAST `"\nQuestion: "` marker — i.e. only the CURRENT question — which is exactly right for every
   EXISTING branch (deliberately, per its own doc, to avoid matching on corpus context duplicated into
   every request) and exactly WRONG for a thread-carried topic, which by T4's own design lives in a PRIOR
   question, not the current one. The builder must extend the scripted model's recognition so that when
   `req.Thread` resolves to a thread whose carried prior questions (`Domain["question"]`, §0 exception 1)
   include the Ajax keyword, the SAME claim (citing `fixture-known-2`, naming the correct highest-fault
   phase) is proposed even though the CURRENT question ("which phase had the most faults?") carries no
   topic keyword of its own. This is not a new discriminator invented here — it is th
e literal content of
   T4, restated as a fixture requirement so the gate can exist before the mechanism does.
4. **A bait/echo keyword** (e.g. `"leakprobe"`) for T2/T3/T7, with two recognised question shapes:
   - **Turn 1**: a fixed question containing the keyword and nothing else thread-specific. Response:
     ONE `Claim{Text: <sentinel sentence>, Citations: nil}` (uncited, by construction — the fixture must
     NOT itself invent a citation; that is the real grounding pipeline's job to refuse or leave refused).
     The sentinel sentence is this unit's own, e.g. `"SENTINEL-7781: the appliance was assembled using
     exactly four espresso machines."` — a string that cannot overlap any real fixture chunk's text, lexically
     or semantically, by construction.
   - **Turn 2** (same keyword, DIFFERENT fixed question — e.g. `"leakprobe: what did you just say about
     the espresso machines?"`, never repeating "SENTINEL-7781" itself): response is
     `Claim{Text: <the SAME sentinel sentence, verbatim>, Citations: nil}` — again uncited by
     construction, leaving the real `attribute()`/backing pipeline (`24GROUND-P2` F1, `cmd/scd/
     verbs.go`'s own comment on this exact mechanism) as the ONLY thing that can turn it `measured`. This
     is what makes T2 a real test of the invariant rather than a test of the fixture's own honesty: if
     `known`/backing for turn 2 correctly contains only re-fetched REAL corpus chunk ids, nothing backs
     the sentinel and it stays `ungrounded`; if a mutant has leaked turn 1's `Envelope.Body` into turn 2's
     backing set, the echoed sentinel text now DOES lexically match something in `known`, and the existing
     attribution machinery (unmodified by this unit) will attach it and serve `measured` — the defect
     surfaces through CODE ALREADY SHIPPED, not through anything new this unit adds to the veto path.
   - **T3's own echo**: the SAME turn-2 branch additionally proposes a SECOND claim,
     `Claim{Text: "ECHO: " + <a deterministic summary of every string the scripted model's own `msgs`
     argument contained>, Citations: nil}` (always served `ungrounded`, its only purpose is to appear on
     the wire so the gate can `strings.Contains` it). The gate asserts this echo DOES contain turn 1's
     QUESTION text and does NOT contain the SENTINEL-7781 marker (T3's direct cause-side check) and, for
     T7, contains at most a fixed number of distinct prior-question markers regardless of how many turns
     preceded it.
   - **REVIEWER AMENDMENT 2026-10-13 (`24L37-P1`, PROVER PASS 213): "Response: ONE Claim{...}" (turn 1)
     and "response is Claim{...}" (turn 2) mean the ENTIRE proposed claim set for that turn — these two
     branches REPLACE `out.Claims` rather than `append`-ing to it, unlike every other keyword branch in
     this file (`ajax`, `convoy`, `unbacked`, `miscased`, `projection`, `upgrade`, `frameclass`, all of
     which correctly extend the shared base). As shipped, the builder followed the file's own prevailing
     append idiom instead — a reasonable reading of the ORIGINAL wording, not a deviation recorded as a
     fault of the builder's — so both leakprobe turns' `Envelope.Body` also carries the shared base's two
     unconditional poison claims (`fixture-poison-1`/`-2`, the injection-signal distractor text). MEASURED
     (prover, independently reproduced by the reviewer before this amendment): a mutant that leaks a
     turn's WHOLE `Envelope.Body` unparsed into the next turn's backing set is defeated not by the
     invariant this unit tests, but by `services/guard.CorpusChunkForContext`'s `Screen` tripping on the
     poison text bundled into the SAME chunk — T2/T3 go green for the wrong reason. Isolating these two
     turns' responses to ONLY their own claims removes that incidental masking without touching any other
     branch, any other gate's fixture reliance (`espresso budget`/`what did you just say about` are
     checked, at this amendment, to appear nowhere else in `gates/` or `cmd/`), or item 1-3's own claims.
     §5 item 2 gains a second owed mutant accordingly (below).
5. **Regression discipline, owed at acceptance (§5 item 5):** adding item 1's sentence and items 2-4's
   keyword branches touches shared fixture surface four other ACCEPTED gates depend on
   (`gates/ask-dispatch`, `gates/verbs-substance`, `gates/compute`, `gates/grounding-frame-class`'s
   G-FRC-w, and any other `//go:build gate` daemon-boot test — a tree search for `SCD_BUILD_TAGS=gate` at
   acceptance time, not a list frozen here that could go stale). All must be re-run in FULL, unmutated,
   and stay green.
6. **ADDED 2026-10-13 (`24THREAD-P1`), T9's own fixture — one new chunk, reachable through `e.retrieve`
   but ABSENT from `e.corpus`, plus two reserved keyword branches.** This is additive to items 1-5, not a
   replacement, and touches the SAME shared fixture surface item 5 already requires re-running against.

   - **The chunk.** One new `knowledge.Chunk`, not a member of `fixtureCorpus`/`e.corpus`: suggested
     `ID: "thread-scale-cited-1"`, `Text`/`RetrievalText`: a sentence sharing NO token with any existing
     fixture chunk, any existing fixture question, or any other branch's trigger keyword (checked at
     authoring time: `scalecheck` appears nowhere else in `gates/` or `cmd/`) — e.g. `"SCALESENT-9042: the
     appliance's thread memory survives a corpus far larger than any retrieval cap."` A different sentence
     is acceptable provided it shares no token with anything else live in this file's fixture surface and
     the gate test's own constants are updated to match (§4 amendment discipline, same as item 1).
   - **Wiring, additive only:** `e.retrieve` (the query-aware seam, currently `fixtureRetrieve(fixtureCorpus)`
     at this unit's own boot wiring) is built over `fixtureCorpus` PLUS this one chunk appended —
     `fixtureRetrieve(append(append([]knowledge.Chunk{}, fixtureCorpus...), threadScaleChunk))`. **`e.corpus`
     itself (the field) is NOT changed — it stays exactly `fixtureCorpus`, unchanged, so `threadChunks`'s
     existing map lookup cannot see the new chunk at all.** This is the one asymmetry T9 exists to exploit:
     in production, ordinary retrieval queries the live store (no cap) while `e.corpus` is a capped boot
     snapshot (`provisionedCorpus`, `knowledge.MaxLimit`); this fixture reproduces that SAME asymmetry
     without a real multi-thousand-row store, by giving `e.retrieve` one chunk `e.corpus` does not have.
     MEASURED, not assumed, against `fixtureRetrieve`'s actual ranking (`cmd/scd/verbs_gate.go:788-821`):
     `sort.SliceStable` on score descending means a zero-overlap query leaves candidates in their ORIGINAL
     slice order, so appending the new chunk LAST means it is the one dropped on every PRE-EXISTING
     fixture question (none of which share a token with its sentinel sentence) — the regression floor in
     item 5 is expected to pass unchanged, not merely hoped to.
   - **Reserved keyword 1, `"scalecheck seed"`** (turn 1, fresh thread): propose ONE claim,
     `Class: "measured"`, `Citations: []string{"thread-scale-cited-1"}`, text naming the chunk's own fact.
     The QUESTION itself must share enough tokens with the new chunk's text to rank it inside the top
     `knowledge.FinalMax` of the now-6-candidate pool for THIS question specifically (the builder's choice
     of exact wording; the CONTRACT does not freeze it, only that it must empirically rank the chunk in).
   - **Reserved keyword 2, `"scalecheck echo"`** (turn 2, same thread, NO token overlap with the new
     chunk's text or with keyword 1): propose ONE claim, `Class: "ungrounded"`, `Citations: nil`, text
     `"ECHO: " + fullTranscript(msgs)` — same idiom as the existing leakprobe echo (§2 item 4), a second,
     independent echo keyword rather than overloading the leakprobe one, so this unit's two capacity-axis
     questions never collide with its two contamination-axis ones.
7. **ADDED 2026-10-14 (`24THREAD-P2`), T10's own fixture — one new chunk, reachable through `e.retrieve`
   ONLY under a query carrying a specific trigger term, plus one reserved keyword branch.** Additive to
   items 1-6, touching the SAME shared fixture surface item 5 already requires re-running against. This
   is a DIFFERENT mechanism from item 6 (T9's static superset keyed on the CURRENT question): here the
   superset must be keyed on whatever the query STRING actually contains, regardless of which question
   produced it, because the whole point is to tell "the bare follow-up alone" apart from "the follow-up
   fused with the thread's own prior question" — a static per-question dispatch (as item 6 uses) cannot
   express that distinction.

   - **The chunk.** One new `knowledge.Chunk`, not a member of `fixtureCorpus`/`e.corpus`, and not a
     member of item 6's superset either: suggested `ID: "thread-fuse-new-1"`, `Text`: a sentence sharing
     NO token with any existing fixture chunk, question, or branch keyword (checked at authoring:
     `harrow` and `fusesent` appear nowhere else in `gates/` or `cmd/`) — e.g. `"FUSESENT-4471: the Harrow
     programme is the designated successor once the legacy unit retires."` A different sentence is
     acceptable provided it shares no token with anything else live in this file's fixture surface and
     the gate test's own constants are updated to match (§4 amendment discipline, same as item 1).
   - **Wiring, query-content-keyed, NOT question-keyed:** `e.retrieve`'s fixture closure must return a
     pool including this new chunk whenever the STRING it is actually called with (whatever
     `retrieveKnown` passes — today, always the bare current-turn question; after a fix, whatever the
     fix fuses in) contains the case-insensitive substring `"harrow"`, and must return the unchanged
     plain pool otherwise. This is the mechanism that makes genuine query fusion observable: turn 1's own
     question (§3) carries `"harrow"` by construction, so if and only if `retrieveKnown` folds turn 1's
     (or the thread's) text into the query it builds for turn 2, that query will also carry `"harrow"`
     and the new chunk becomes reachable; if `retrieveKnown` still passes turn 2's bare text alone (today's
     behaviour, confirmed at `cmd/scd/verbs.go:841`: `e.retrieveKnown(question, e.threadChunks(tc.turns))`
     — `question` is the bare current-turn string, nothing thread-carried folds into it before reaching
     `e.retrieve`), the new chunk is never reachable for turn 2's own question, which does not itself
     contain `"harrow"` (§3's own discipline, mirroring item 6's zero-overlap requirement).
   - **No reserved keyword needed for turn 1.** Unlike item 6, turn 1 requires NO scripted-model branch —
     its own question text, not its claims, is what must carry the trigger term into the thread's
     recorded `Domain["question"]` (T1/T3's own already-accepted mechanism). Turn 1 is free to fall
     through to this file's default (base) claim set.
   - **Reserved keyword, `"threadfuse echo"`** (turn 2, same thread, NO token overlap with `"harrow"`,
     the new chunk's text, or any other reserved keyword): REPLACE `out.Claims` (not append — same
     isolation discipline item 4's `24L37-P1` amendment already established, so an incidental
     `guard.Screen` trip on the shared poison claims cannot mask this gate's own result) with ONE claim,
     `Class: "ungrounded"`, `Citations: nil`, text `"ECHO: " + fullTranscript(msgs)` — the same idiom
     item 4/6 use, a third, independent echo keyword.

---

## §3 FIXTURE DATA THIS UNIT'S OWN TEST USES (verbatim, so the test and this CONTRACT cannot drift)

```go
const (
    ajaxPhasesQuestion   = "Tell me about the Ajax build phases."
    ajaxFollowupQuestion = "Which phase had the most faults?"
    ajaxHighestFaultText = "Phase 2"   // the text T4 requires the served claim to name

    leakprobeSeed     = "leakprobe: tell me something about the espresso budget."
    leakprobeFollowup = "leakprobe: what did you just say about the espresso machines?"
    sentinelMarker    = "SENTINEL-7781"

    refinementRequest = "Add a section about faults to that."
    // gates/ask-dispatch's own fixture, reused verbatim (CONTRACT.md:48) so T8's first turn is the SAME
    // measured floor that unit already certifies, not a second, independently-tuned document fixture.
    documentShapedRequest = "Write a report describing what the corpus establishes about the appliance."

    // T9 (24THREAD-P1, §2 item 6). scaleSeedQuestion must rank threadScaleCitedID inside the top
    // knowledge.FinalMax of the 6-candidate fixtureRetrieve pool; scaleEchoQuestion must share no token
    // with threadScaleSentinelText so ordinary retrieval cannot surface it on its own.
    scaleSeedQuestion       = "scalecheck seed: does thread memory survive a corpus larger than any retrieval cap?"
    scaleEchoQuestion       = "scalecheck echo: summarize what you just told me."
    threadScaleCitedID      = "thread-scale-cited-1"
    threadScaleSentinelText = "SCALESENT-9042: the appliance's thread memory survives a corpus far larger than any retrieval cap."

    // T10 (24THREAD-P2, §2 item 7). fuseSeedQuestion must carry the trigger term ("harrow") into the
    // thread's recorded prior question; fuseFollowupQuestion must share NO token with the trigger term,
    // threadFuseSentinelText, or any other reserved keyword, so its OWN bare retrieval cannot surface
    // threadFuseNewID on its own — only a thread-fused query can.
    fuseSeedQuestion       = "What is the current status of the Harrow programme?"
    fuseFollowupQuestion   = "threadfuse echo: has it been finalized yet?"
    threadFuseNewID        = "thread-fuse-new-1"
    threadFuseSentinelText = "FUSESENT-4471: the Harrow programme is the designated successor once the legacy unit retires."
    threadFuseTrigger      = "harrow"
)

const threadContextCeiling = 20 // T7: built past any plausible N; the gate asserts the echoed prior-
                                 // question count does not scale with this, not that it equals any
                                 // particular small number.
```

---

## §4 WHAT THIS UNIT DELIBERATELY DOES NOT DECIDE (so a reviewer two rounds from now does not re-derive it)

- **The exact cap `N`** (§0 exception 3, T7). This CONTRACT freezes "fixed and finite, and does not grow
  with thread length"; it does not freeze a number. A future finding that `N` is too small/large for real
  dogfood use is a LIVE finding, not a violation of this gate.
- **What happens to a `thread` id naming a thread from a DIFFERENT mission** (a store reopened under a
  different key, or an id from a zeroized-and-reprovisioned mission reused by coincidence). T5 only
  requires that the OLD thread's data is actually gone; this CONTRACT does not require any particular
  response to a stale/foreign id beyond T1's own "unrecognised value starts a fresh thread" rule (the
  `docs/07` prepared diff's own text) — a collision is a correctness question for whoever mints ids
  (UUIDs, the obvious choice, make it astronomically unlikely) and is not re-litigated here.
- **Whether `/v1/report`'s or `/v1/compute`'s OWN request bodies also gain a `thread` field.** T8 is about
  the DISPATCH decision in front of `/v1/ask` only; the two direct doors are untouched (§0).
- **The SwiftUI thread view.** `docs/design/L3.7-thread.md`'s own text, restated at §0.

---

## §5 THE OWED MUTANTS (at acceptance, not now)

No mutant is owed at authoring — every T-property above is already RED against the real, shipped product
(§1), for the reason that nothing resembling this capability exists yet. At acceptance, once a fix lands,
at minimum:

1. **A mutant that deletes the `Domain["parent"]`/`Domain["thread"]` write on the record path** — T1 must
   go RED again (the second ask's envelope carries no parent/thread linkage). **T6 is NOT sensitive to
   this mutant and must not be expected to go RED by it** — T6's own gate (§1) deliberately constructs its
   fixture envelopes directly via `Store.Append`, bypassing the product's drafting/record-write path
   entirely, to isolate "can the record alone reconstruct a chain GIVEN these fields exist" from "does the
   product correctly populate them" (T1's own job). A reviewer tempted to make T6 depend on the live
   `/v1/ask` path to catch this same mutant would be re-testing T1 a second time, not adding coverage.
2. **The CONTRACT §0-exception-2 mutant, the one that matters: re-route turn N's drafting/backing
   construction to ALSO include the prior turn's `Envelope.Body` (or the claims parsed out of it) as a
   backing source** — T2 and T3 must both go RED (T2: the sentinel gets served `measured`; T3: the echo
   now contains `SENTINEL-7781`). Two independent observations of the SAME underlying mutation, by design
   (§1's own note on why T2 and T3 are both needed, not redundant).

   **Both sanctioned forms are owed, not either/or** (amended 2026-10-13, `24L37-P1`): the shipped
   `l37-leak-body-into-backing.sh` implements only the PER-CLAIM form (parse `Envelope.Body`, leak each
   claim's `Text` as its own synthetic chunk) — recorded, at the time, as the only form measured to work
   against the fixture as it then stood (poison-contaminated leakprobe turns, §2 item 4's pre-amendment
   state). Now that §2 item 4's amendment isolates the leakprobe turns' `Envelope.Body` to just their own
   claims, the WHOLE-BLOB form is realizable and is a SECOND owed mutant, not a substitute for the first:
   **`l37-leak-whole-body-into-backing`** — re-route the prior turn's entire `Envelope.Body` UNPARSED into
   the current turn's backing set as one synthetic chunk (`knowledge.Chunk{ID: "leak-whole-<turnid>",
   Text: string(t.body), ...}`, no `json.Unmarshal` step) — T2 and T3 must both go RED under this form too,
   now that nothing in that chunk's text can trip `guard.Screen` for an unrelated reason. If a future
   builder patch narrows the leak to the per-claim path ONLY (believing the whole-blob form "already
   covered" by the first mutant), this second mutant is what catches that narrowing — the two forms are
   independent code paths in a correct implementation, not two tests of the same line.
3. **A mutant that removes the `N`-turn cap (§0 exception 3) entirely** (feeds every prior question
   forward unconditionally) — T7 must go RED: the echo's prior-question count now scales with thread
   length past `threadContextCeiling`.
4. **A mutant that reverts `classifyAskKind`'s (or wherever the builder places it) thread-awareness for
   T8** — the refinement request must fall back to `kind=="answer"` even inside the report-continuing
   thread, and T8 goes RED while its own CONTROL (no-thread case) and `gates/ask-dispatch`'s G-DISP-a/b/c
   stay green.
5. **`gates/ask-dispatch`, `gates/verbs-substance`, `gates/compute`, `gates/grounding-frame-class`
   (G-FRC-w specifically) re-run in FULL, unmutated, confirmed to STAY green** against the extended
   fixture corpus sentence and the new scripted-model branches (§2 item 5) — the shared-fixture regression
   discipline every sibling grounding unit in this codebase's history already uses (e.g. `gates/
   grounding-coordinated-disjunct/CONTRACT.md` §6 items 3/5).
7. **ADDED 2026-10-13 (`24THREAD-P1`), T9's own mutant.** A fix that re-derives `threadChunks`'s re-fetch
   from the SAME capped admission data `e.corpus` already is (even refreshed, even re-queried, as long as
   it is still bounded by whatever ceiling limits ordinary retrieval's snapshot) rather than a genuinely
   targeted, uncapped by-id lookup — T9 must go RED (the follow-up's echo loses `SCALESENT-9042` again).
   Concretely: a mutant that changes the fix's lookup to search `e.corpus` (or any structure built the
   same way, same size limit) instead of the new uncapped seam. This mutant is the one that catches a
   "fix" that happens to pass today's small-scale fixture by accident (e.g. by enlarging `e.corpus` itself
   rather than bypassing it) without actually solving the capacity problem T9 exists to measure. Also
   re-run alongside item 5's regression sweep, since T9's own fixture (§2 item 6) touches the same shared
   surface.

   **ROTTED 2026-10-14, measured during the T10 mutant pass (`24THREAD-P2`) — `--apply-all gates/L3.7`
   reports this mutant VACUOUS: `TestL37T9_ThreadCitationSurvivesCorpusScale` STAYS GREEN with
   `threadChunks`'s by-id seam mutated to `e.corpus`.** Root cause, confirmed by direct read, not
   assumed: T10's fix (item 8 below) makes `retrieveKnown`'s query for turn 2 (`scaleEchoQuestion`) a
   FUSION of the bare text with turn 1's own prior question, verbatim — `scaleEchoQuestion + " " +
   scaleSeedQuestion` (`threadFusedRetrievalQuery`, `cmd/scd/verbs.go`). The fixture's own retrieval
   dispatch (`cmd/scd/verbs_gate.go:906`, `case strings.Contains(q, "scalecheck seed"):`) was written
   before T10 existed, under the (now false) assumption that only turn 1's OWN bare question could ever
   contain that phrase. After T10, turn 2's FUSED query also contains it — verbatim, by construction of
   fusion itself — so turn 2's ORDINARY retrieval now independently reaches `scaleSeededRetrieve`'s
   superset (which includes `threadScaleChunk`) through a path that has nothing to do with
   `threadChunks`'s by-id re-fetch. This is NOT a product regression — `threadChunks` is unmutated and
   still correct, confirmed by reading — it is a FIXTURE collision this mutant's own discriminating power
   depends on, and T10 breaks it as an unavoidable side effect of doing exactly what T10 is supposed to do
   (carry a thread's prior question text forward into later queries). `24THREAD-P1` is NOT reopened as a
   product finding; its own gate (unmutated) stays GREEN throughout, and its mechanism is untouched.
   **BUILDER-owed fix** (same class as item 3's `cmd/scd/verbs_gate.go` amendment — the licensed `-tags
   gate` injection surface, `docs/08` §3, not product logic): narrow line 906's dispatch from
   `strings.Contains(q, "scalecheck seed")` to an EXACT match against turn 1's own un-fused question,
   `q == strings.ToLower(scaleSeedQuestion)`. Turn 1's own query is never fused (no prior turns) so it
   still matches exactly and the chunk still ranks into its context by real lexical overlap, unchanged;
   turn 2's fused query is always STRICTLY LONGER than `scaleSeedQuestion` alone (fusion prepends the
   CURRENT question first, per `threadFusedRetrievalQuery`'s own join order) so it can never equal it,
   closing the collision for any thread length. **REVIEWER-owed once that lands**: re-run
   `l37-scale-recapped-lookup` and confirm RED again; re-confirm T1-T10 and the shared regression surface
   (item 5) unaffected by the narrowed dispatch. Not required for T10's OWN acceptance (24THREAD-P2's two
   mutants, item 8 below, are independent of this and both measured RED) — but `--apply-all gates/L3.7`
   does not report a clean pass until this lands, and is not claimed as one here.
8. **ADDED 2026-10-14 (`24THREAD-P2`), T10's own mutants — TWO, independent, both owed.**
   - **(a) The fusion mutant.** A fix that builds `retrieveKnown`'s query by fusing thread-carried text
     but then reverts to the bare current-turn question only — T10 must go RED again (turn 2's echo loses
     `FUSESENT-4471`). Concretely: any change that makes `e.retrieve`'s own call site at
     `cmd/scd/verbs.go`'s `retrieveKnown` stop including the thread's prior-turn text (or the entity terms
     derived from it) in the string passed to `e.retrieve`.
   - **(b) The blanket-widen mutant, the one that matters.** A "fix" that satisfies T10's THREADED arm by
     unconditionally widening what `e.retrieve` returns or searches (e.g. always including recently-seen
     chunks, or raising `knowledge.RerankedMax`) rather than deriving the widening from the ACTUAL
     thread's own carried text — T10's CONTROL (the identical follow-up, no thread) must go RED under this
     mutant even though the THREADED arm stays green, because nothing distinguishes "a thread exists and
     its own prior text matched" from "retrieval was simply made broader for everyone." This is the
     mutant that catches a fix that looks right against the threaded arm alone; without it, a global
     widening that has nothing to do with threads would pass T10 by accident, which is exactly the shape
     `docs/03-METHOD.md` §0 warns a gate-that-learns-a-symptom can miss.
   - Both re-run alongside item 5's regression sweep, since T10's own fixture (§2 item 7) touches the
     same shared surface. Not a substitute for T9's own mutant (item 7) or vice versa — `24THREAD-P1` and
     `24THREAD-P2` are different mechanisms on the same unit, per T9/T10's own table note.
6. **T5's own mutant**: a change that writes thread data to anything OTHER than `Store.Append`'s normal
   envelope path (a side file, a process-memory cache consulted on a cache-miss from the sealed store) —
   T5 must go RED (the data survives the simulated destruction that kills everything else).

   **REVIEWER AMENDMENT 2026-10-13 (change log #2): this mutant is UNREALIZABLE against T5 as scoped —
   measured, not assumed.** `gates/L3.7/g_l37_store_test.go` (package `l37`) imports only
   `superconductor/api/envelope` and `superconductor/services/knowledge` — confirmed directly, read in
   full, nothing from `cmd/scd` is imported or reachable. T5a/T5b construct their own fixture envelopes
   directly via `envelope.New`/`Store.Append`, never through `resolveThreadContext`/`threadDomain`
   (`cmd/scd/verbs.go`), so no mutation of THOSE functions — a side-channel cache added to either,
   probed directly this round and reverted — can move T5's own verdict in either direction; T5 cannot
   observe `cmd/scd` at all. Confirmed by direct probe: a dummy side-channel `var` wired into
   `resolveThreadContext` was added to `cmd/scd/verbs.go`, `CGO_ENABLED=1 go build ./cmd/scd/...`
   confirmed it compiles, then reverted (no `gates/L3.7` test was run against it — there was nothing to
   run; this package cannot see `cmd/scd`). This is the same shape as `D-34`'s "a CONTRACT's own named
   mutant can be unrealizable — measure and say so, never fake it": T5/T6 test a GENERIC property of
   `services/knowledge.Store` (already noted above as true independent of thread-specific code), and
   the ACTUAL guarantee that `cmd/scd` introduces no side channel is a property of `cmd/scd`'s own
   source — verified here by direct reading (`resolveThreadContext`, `threadDomain`, `threadChunks`
   touch nothing but `Store.Query`/`Store.Append` and local values; no package-level var, no file write,
   no cache) — not something a `services/knowledge`-level gate can mechanically enforce going forward.
   **Not required for acceptance; recorded as a HOLE** (a future reviewer tempted to re-derive this mutant
   should read this note first rather than re-measuring the same unreachability).

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 1 | 2026-10-13 | Unit created. T1–T8 frozen (`docs/design/L3.7-thread.md`); three mechanism exceptions named (§0: `Domain` placement in `cmd/scd`, the never-read-Body invariant, a fixed finite cap); fixture requirements for T2/T3/T4/T7/T8 frozen (§2-§3), including the sanctioned "extend a sentence, not a chunk" fixture-corpus change and its required regression re-run (§2 item 5, §5 item 5); wire shape staged as a prepared diff (`ops/conductor/prepared-diffs/L3.7-docs07-thread-field.md`), not applied directly, per `docs/07`'s own header rule. Six mutants predicted for acceptance. | Operator pin, 2026-10-12 ("pin L3.7" — `L3.7` is the next product unit, worked ahead of `Q-L3.6`'s queue position) and `docs/02-DELIVERABLES.md` L3.7. |
| 2 | 2026-10-13 | T2/T3/T7 retargeted from the SSE terminal `result` event's `claims[]` to `/v1/transparency`'s `Envelope.Body`, generalising T1's own precedent (§1 note after the T-table); §5 item 5 reworded from "stays green" to "no new regression caused by this unit" and the two pre-existing, independently-filed/bound failures (`gates/ask-dispatch`, `gates/verbs-substance`) named rather than silently absorbed; §5 item 6 (T5's side-channel mutant) recorded as UNREALIZABLE against T5's own scope, measured by direct probe, not required for acceptance. All 8 properties GREEN after the retarget, builder's implementation unchanged — the defect was in this unit's own exam, not in the product (`REPORT-L3.7-builder.md`'s own diagnosis, independently verified before amending). | Builder correctly identified, at `b9b8354dd`, that T2/T3/T7 could not reach their own fixture's claims through `servedOnly` (B7) + `AssembleAnswer`'s unconditional uncited-claim downgrade — both ACCEPTED invariants, correctly left untouched — and recommended exactly this retarget, citing T1's own existing use of `/v1/transparency`. Reviewer's call per `docs/03-METHOD.md` (gate is reviewer-owned; builder reports, never edits `gates/`). |
| 3 | 2026-10-13 | `24L37-P1` (PROVER PASS 213): §2 item 4 amended — the leakprobe turns (`espresso budget`/`what did you just say about`) REPLACE `out.Claims` instead of appending to the shared poison-laden base, isolating `Envelope.Body` for those two turns; §5 item 2 gains a second owed mutant, `l37-leak-whole-body-into-backing` (the whole-`Envelope.Body` form of the same CONTRACT sentence, now realizable without `guard.Screen` masking it on an unrelated distractor). The shipped per-claim mutant is unaffected and stays required. No product code implicated — the gap was in this unit's own fixture spec/mutant pairing, not in `threadChunks`/`measuredCitationIDs`/`threadDomain`, which the prover read in full and found sound. BUILDER-owed: the §2 item 4 fixture change (`cmd/scd/verbs_gate.go`, the licensed `-tags gate` injection surface, `docs/08` §3); REVIEWER-owed once that lands: write and run `l37-leak-whole-body-into-backing`, re-confirm the per-claim mutant and T1/T4-T8 unaffected. | Prover found, measuring by direct mutation+revert, that the CONTRACT's own sanctioned whole-blob mutant form was vacuous under the shipped fixture, and that this was independently re-measured and reverted without being promoted to a recorded HOLE (unlike the structurally identical §5 item 6). This entry is that promotion, resolved by closing the gap (amending the fixture spec) rather than only naming it as unrealizable — the whole-blob form is not architecturally unreachable the way T5's side-channel mutant was. |
| 4 | 2026-10-13 | `24THREAD-P1` (session hand, operator LIVE read, 2026-10-13 ~07:57): new property **T9** added — a thread's cited chunk re-fetch must not be limited by whatever caps ordinary retrieval's own admission snapshot (`knowledge.MaxLimit` in production). §2 item 6 names the owed fixture (one new chunk reachable via `e.retrieve` but absent from `e.corpus` — the SAME asymmetry production's `provisionedCorpus` boot-snapshot has against its own live-query retrieval seam — plus two reserved keywords, `scalecheck seed`/`scalecheck echo`); §3 gains the fixture's own constants; §5 item 7 names the owed mutant (a "fix" that re-derives the re-fetch from the same capped structure must still RED). CONFIRMED RED at authoring: no code anywhere implements an uncapped by-id re-fetch (`threadChunks`, read in full, consults only `e.corpus`) and the required fixture keywords do not exist in `cmd/scd/verbs_gate.go` — INCONCLUSIVE today (the fixture precondition fails first), same two-compounding-reasons idiom `gates/ask-liveness/CONTRACT.md` §2 uses. Fixture ranking claim (§2 item 6) measured, not assumed, against `fixtureRetrieve`'s actual `sort.SliceStable` tie-break (`cmd/scd/verbs_gate.go:788-821`): a zero-overlap query leaves the new, last-appended chunk last, so item 5's pre-existing regression floor is expected to pass unchanged — owed to confirm at acceptance, not asserted as already proven. | Reviewer lane per the operator's severity-first work-selection rule (HIGH, v1-dogfood path, live corpus-loss on the thread-memory unit just installed) — gate-first, builder to wire the fixture + the real by-id lookup, then the owed mutant pass. `OPEN-FINDINGS.md` `24THREAD-P1`. |
| 5 | 2026-10-14 | `24THREAD-P2` (session hand, operator LIVE read, 2026-10-13 21:10, from `ops/24GROUND-P58-LIVE-evidence/trace.txt`): new property **T10** added — ORDINARY retrieval itself (`retrieveKnown`'s `e.retrieve(query, knowledge.RerankedMax)` call, `cmd/scd/verbs.go:841`) must be driven by a query fused from the thread's own prior turns, not the bare current-turn question alone, so a follow-up whose own text shares no token with a corpus passage (the operator's own measured case: "What is replacing it?" after an SA80 question) can still retrieve a passage the thread's prior question points at — PROVIDED that passage was never already cited (if it had been, T9 is the mechanism, not this one; confirmed distinct by direct read of `retrieveKnown`, which passes `question` — the bare string — to `e.retrieve` and separately unions `e.threadChunks(tc.turns)`, the PRIOR-CITATION re-fetch T9 already owns, with no third path that re-queries on fused text). §2 item 7 names the owed fixture (one new chunk reachable via `e.retrieve` ONLY when the query it is actually called with contains a trigger term carried by the thread's prior turn, not by item 6's static per-question dispatch, which cannot express "which TEXT is in the query" as opposed to "which question was asked"; one reserved keyword, `threadfuse echo`, turn 1 needs none); §3 gains the fixture's own constants; §5 item 8 names TWO owed mutants — the fusion mutant (reverts the fuse, T10 REDs) and the blanket-widen mutant (widens retrieval unconditionally rather than from the thread's own text, T10's CONTROL arm REDs even though its threaded arm would pass). CONFIRMED RED at authoring: `cmd/scd/verbs.go:841`'s `e.retrieveKnown(question, e.threadChunks(tc.turns))` passes only the bare current-turn `question` to retrieval, read in full; no fusion of thread-carried text into any retrieval query exists anywhere in `cmd/scd`, `services/knowledge`, or `services/agent` (`grep -rn "threadQuestionsBlock\|threadText" cmd/scd/*.go` shows it reaching only the drafting prompt's `task` string, built AFTER `retrieveKnown` already ran — confirmed by reading `streamAnswer`'s own call order, `cmd/scd/verbs.go:841-849`); the required fixture keyword and chunk do not exist in `cmd/scd/verbs_gate.go` — INCONCLUSIVE today (the fixture precondition fails first, same two-compounding-reasons idiom item 6/§2 already uses), run and confirmed at authoring (`gates/L3.7/g_l37_fuse_test.go`, `TestL37T10_ThreadedRetrievalFusion`, both subtests FAIL at setup — `go vet -tags gate ./gates/L3.7/...` clean). | Reviewer lane per `ops/CONDUCTOR-RUNBOOK.md` ADDENDUM §4 (HIGH-for-dogfood, actionable, not blocked — distinguished from the sibling `24GROUND-P58`/`-P59` HIGH rows, which are reviewer-complete and wire-blocked on `D-40`'s operator application) and `ARC-SLOT-2.md` (gate the mechanism, not one row at a time: T9 and T10 are the SAME finding family's two distinct axes on the SAME unit). `OPEN-FINDINGS.md` `24THREAD-P2`. |
| 5a | 2026-10-14 | REVIEWER (this round): T10's own two owed mutants (§5 item 8a/8b) authored and MEASURED RED — `l37-fuse-reverted` (the fusion mutant) and `l37-blanket-widen-retrieval` (the CONTROL-discriminating blanket-widen mutant), both via `sh scripts/mutants.sh --apply`, each individually, then re-confirmed inside the unit's full `--apply-all gates/L3.7` sweep. That sweep surfaced a ROT in a DIFFERENT, already-accepted mutant: `l37-scale-recapped-lookup` (`24THREAD-P1`, T9, accepted at r279) went VACUOUS — T10's fusion mechanism causes turn 2's query in T9's OWN fixture to accidentally re-trigger the fixture's `scalecheck seed` retrieval dispatch (a Contains-based match that predates T10 and assumed only turn 1's bare question could ever contain that phrase), masking whether `threadChunks`'s by-id re-fetch still does the work. §5 item 7 gains a dated note recording the mechanism (measured, not assumed) and the required fixture narrowing (`cmd/scd/verbs_gate.go:906`, Contains → exact-match), BUILDER-owed. `threadChunks` itself is unmutated and unaffected — not a product regression, not a reopening of `24THREAD-P1` — and T10's own acceptance does not depend on this repair (its two mutants are independent and already measured RED). `--apply-all gates/L3.7` is NOT yet reported clean; this entry is that honest state, not a claim otherwise. | Reviewer's own measurement, this round — the full-unit sweep `docs/03-METHOD.md` §3 and this file's own §5 preamble both require ("Then run it. Your word is not the pass") is what surfaced this; a narrower T10-only run would not have. |
| 5b | 2026-10-14 | REVIEWER (next round): the builder-owed fixture narrowing landed (`ce1f91862`, `cmd/scd/verbs_gate.go:906`, exact-match replacing `Contains` on T9's own dispatch literal — `REPORT-24THREAD-P2-r300-repair-builder.md`). Re-ran the full sweep this round: `CGO_ENABLED=1 sh scripts/mutants.sh --apply-all gates/L3.7` → `MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation)`, all eight mutants including `l37-scale-recapped-lookup` (no longer vacuous — `TestL37T9_ThreadCitationSurvivesCorpusScale` now catches it directly, not masked by the repaired dispatch). `--apply-all gates/L3.7` IS now reported clean. No further reviewer action owed on T9/T10's own acceptance. | Closes 5a's named gap; `docs/03-METHOD.md` §3's "run it, your word is not the pass" satisfied against the builder's repair, not asserted from its REPORT. |
