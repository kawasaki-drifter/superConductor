# CONTRACT — `gates/grounding-frame-clause-boundary` (`G-FCB`) — A FRAME OPERATOR SCOPES ITS OWN CLAUSE, NOT THE WHOLE CLAUSE-UNIT

**Reviewer-authored against `OPEN-FINDINGS` `24GROUND-P48` (HIGH), gate-first, part of mechanism (c).**
`docs/00-PRODUCT.md` §2–§3 (the no-fabrication guarantee) and the standing over-refusal-cost doctrine
govern. Read the `24GROUND-P48` row body and `ops/24GROUND-P41-LIVE-evidence/P45-after-GPCX-fix.md` in
full for the measurement; this contract does not restate it.

**Scope.** `24GROUND-P48` names at least three distinct defect shapes. `gates/grounding-fronted-
redundancy` (`G-FRA`, ACCEPTED) gates mechanism (a); `gates/grounding-coordinated-disjunct` (`G-CLD`,
authored the same day) gates mechanism (b). Mechanism (c), as the finding's own row states it, bundles
TWO different things: typographic non-folding (U+2011 vs ASCII hyphen) and "the frame guard applying
`expected` across a clause boundary." **This unit gates the frame-guard clause-boundary half only** — the
`Project Grayburn` row. Typographic folding is a cross-cutting input-normalization property (claim-vs-
premise text comparison generally, not a guard's internal logic) and is NOT this unit's or any sibling's;
it stays OPEN under `24GROUND-P48`, unmeasured by this contract.

---

## §0 CONTAMINATION, DECLARED FIRST

**This reviewer read `api/grounding/support.go`'s `frameGuard`, `frameOperatorsIn`, and
`splitClauseUnits`/`splitAndClauses` before authoring this file** — unavoidable for the same reason every
sibling unit in this arc's own §0 gives.

**MEASURED directly by this reviewer, before this contract was written** (disposable scratch package,
real pinned on-box entailer via `ops/24RETR-P19-evidence/loadout-entail.json`, `D-29`'s pins, deleted
after, `git status --short` clean before and after), against the premise chunk `ops/
24GROUND-P41-LIVE-evidence/p43-candidate-rows.json` rows 12/13 already share:

```
"## Small-arms equipment\n\n## Future assault rifle, Project Grayburn\n\nProject Grayburn is the
replacement project for the SA80, expected to be delivered in 2026. The current Out of Service Date
(OSD) for the SA80 rifle is 2030. [275] …"
```

`grounding.ChunkBacksClaim` under the real backend returns: `"Project Grayburn is the replacement project
for SA80."` → **false**; `"Project Grayburn is expected to be delivered in 2026."` → **true**. Isolated at
the function level (same session, same tree): the chunk's sentence splits (`splitSentences`) into
`"Project Grayburn is the replacement project for the SA80, expected to be delivered in 2026."` as one
sentence, and `splitClauseUnits` does NOT further split it (no newline, no "and") — it is ONE clause-unit,
the single string `v.sentenceBacks` calls `frameGuard`/`adjunctGuard` against whole. `frameOperatorsIn`
applied to that WHOLE clause-unit returns `{"expected": true}` — correct, the word is present — but
`frameGuard` then requires the CLAIM to carry every frame operator the SENTENCE carries, with no notion of
WHICH of the sentence's own two sub-facts (the replacement-project fact, before the comma; the delivery-
date fact, after it) the operator actually scopes over. `"Project Grayburn is the replacement project for
SA80."` states only the FIRST sub-fact, correctly omits "expected" (which hedges only the second), and is
refused anyway, because `frameOperatorsIn`'s set is computed over the whole clause-unit rather than per
comma-bounded sub-clause.

**Confirmed NOT a vacuous or over-general refusal** (`CLD-2`'s own discipline, applied here): a control
row that drops "expected" on the sub-fact it ACTUALLY scopes over (`"Project Grayburn will be delivered in
2026."`, asserting the delivery flatly) is correctly refused — `frameGuard` on this exact clause-unit
returns `false` for that claim too, for the right reason this time. The defect is specifically that
`frameGuard` cannot tell the two cases apart: it refuses a claim that drops a frame operator belonging to
the sub-fact it does NOT state, exactly as it refuses one that drops the operator belonging to the sub-fact
it DOES state.

**Why this is not `G-FRA`'s or `G-CLD`'s shape.** Both of those are `dropsFrontedAdjunct`/
`leadNamesOwnAcronym` mis-segmenting a COMMA as an adjunct or entity-name boundary. This is `frameGuard`/
`frameOperatorsIn` failing to segment AT ALL — the function reads the whole clause-unit as one undivided
span for the purpose of collecting frame operators, so a hedge in one comma-bounded sub-clause is read as
scoping over sub-clauses it was never written to qualify. `dropsFrontedAdjunct`/`adjunctGuard` are
unaffected (confirmed: `adjunctGuard` returns `true` for both the admit row and its own control below —
this is purely a `frameGuard` defect).

---

## §0b AMENDMENT CONTAMINATION (`FCB-3`, 24GROUND-P56, 2026-10-13)

**Found while authoring `gates/grounding-frame-precision`'s `FPR-4` (`provided`), not guessed at.** That
amendment's own CONTRACT (change-log #2) named a fourth row, measured and DELIBERATELY EXCLUDED because it
is a different mechanism: *"The device will restart automatically, provided the fault clears within 30
seconds."* ⊢ *"The device will restart automatically."* — the SAME condition as `FPR-4`'s `provided_ctl`
row, stated TRAILING rather than fronted.

**MEASURED BY THIS REVIEWER, isolating before freezing the fixture:** `grounding.ChunkBacksClaim` returns
`true` for this pair TODAY (wrongly ADMITTED). `frameClauseSplit` puts `"provided the fault clears within
30 seconds"` entirely in `rest` (after the sentence's only comma); `frameOperatorsScoped` then asks
`frameClauseOverlapsClaim(rest, claim)`, which shares no token with the claim (`"fault"`/`"clears"`/
`"seconds"` vs `"device"`/`"restart"`/`"automatically"`) — so by the SAME no-overlap rule that correctly
exempts `first_fact` (§0's own ATTRIBUTION/EVIDENTIALITY-class hedge) from needing `"expected"`, `"provided"`
is exempted too. **This is the wrong call for this operator class.** `frameClauseOverlapsClaim`'s own
premise (§0: "a claim stating a different sub-fact shares nothing with the hedge's own segment and never
had anything to carry the hedge forward from") holds for ATTRIBUTION/EVIDENTIALITY — a trailing hedge
qualifies only the sub-fact it sits in, so a claim about the OTHER sub-fact is unaffected by it. It does
NOT hold for CONDITION: a trailing condition clause ("..., PROVIDED X") conditions the ENTIRE preceding
main clause, exactly the way a LEADING condition unconditionally does (`frameClauseSplit`'s own §0 comment:
"an operator AT OR BEFORE the first comma scopes FORWARD over the whole sentence") — there is no "other
sub-fact" for a CONDITION operator to not-apply-to; the main clause IS the fact it conditions, whichever
side of the comma it is written on.

**Confirmed NOT a vacuous distinction — the leading form already works, for a different reason:**
`"Provided the fault clears within 30 seconds, the device will restart automatically."` ⊢ `"The device
will restart automatically."` is already correctly REFUSED, because `frameClauseSplit` puts the condition
in `lead`, which `frameOperatorsScoped` requires unconditionally regardless of overlap. The defect is
narrow: `rest`'s own overlap-exemption applies the SAME rule to a CONDITION operator that belongs, by
`frameClauseSplit`'s own argument, with `lead`'s unconditional operators — not a new mechanism, the
existing one's own exemption applied to a class it was never measured against.

---

## §0c AMENDMENT CONTAMINATION (`FCB-5`/`FCB-6`, 24GROUND-P53 group A, 2026-10-14)

**Found from `OPEN-FINDINGS` `24GROUND-P53-ROWS`, the session hand's own grouped evidence of the 38
supported-but-refused claims the record still shows** (`ops/24GROUND-P41-LIVE-evidence/
P53-candidate-rows.md` + `.json`), not guessed at. Group A ("frame guard, operator governs a different
clause or phrase") is 13 of the 38 rows — the largest single group — and this amendment gates its own
sub-mechanism directly against one of them, isolated by direct measurement (below) from a second
candidate row that turned out to be contaminated by a different mechanism.

**This unit needs the REAL on-box entailer for FCB-5/FCB-6, unlike `FCB-1`–`FCB-4` above.** MEASURED
directly before freezing: with `frameGuard` disabled (scratch probe, reverted), the admit row below
STILL refuses under the default `lexicalEntailer`'s own `sentenceBacksClaim` — its condition (1) COVERAGE
is bag-of-words exact-token, and the admit claim's own wording ("will have") does not appear verbatim in
the chunk's own phrasing ("...with up to four variants."), so lexical coverage alone refuses it for a
reason that has nothing to do with this unit's mechanism. The real model's own verdict (`24GROUND-P53`'s
`entailer_alone` field, p 1.0) is what this amendment actually certifies — the same reason
`gates/grounding-coordinated-disjunct` needed the real backend (CONTRACT §3 there: "an
entailment-recognition gap outside `frameGuard` entirely"). `TestGroundingFrameClauseBoundaryRestSubclause`
is therefore a SEPARATE test function from `TestGroundingFrameClauseBoundary`, activating the real
backend only for itself, so `FCB-1`–`FCB-4`'s own existing, accepted lexical-only rows are never run
against a swapped-in backend.

**MEASURED BY THIS REVIEWER, isolating before freezing the fixture**, against `chunk` (§4, the SAME
Project Grayburn premise `G-FCB-first-fact` already uses — its own third sentence, untouched by any prior
arm here): *"The new weapon system will consist of a rifle using a common lower receiver group and a
variable upper receiver group based on role, likely of a conventional layout rather than a bullpup, with
up to four variants."* `frameClauseSplit` cuts this sentence on its FIRST comma (after "role"); `rest` is
everything after it — `" likely of a conventional layout rather than a bullpup, with up to four
variants."` — which `frameOperatorsScoped` then tests AS ONE UNDIVIDED SPAN against the claim via
`frameClauseOverlapsClaim`. But `rest` itself carries a SECOND comma, splitting it into the sub-clause
`"likely"` actually hedges ("of a conventional layout rather than a bullpup") and an unrelated, later
sub-clause ("with up to four variants.") that shares no semantic relationship with "likely" at all. A
claim stating only the later sub-clause — *"The new weapon system will have up to four variants."* —
correctly omits "likely" (which hedges a different fact entirely), but its own tokens ("up", "to", "four",
"variants") appear verbatim in `rest`'s undivided span, so `frameClauseOverlapsClaim(rest, claim)` reports
overlap and the hedge is wrongly pulled in anyway. `ChunkBacksClaim(chunk, "The new weapon system will
have up to four variants.")` = **false** (wrongly refused).

**Confirmed NOT a vacuous or over-general refusal, same discipline as §0/§0b:** the control row that
drops "likely" from the sub-fact it ACTUALLY hedges — *"The new weapon system will be of a conventional
layout rather than a bullpup."* — is correctly refused, unaffected by this amendment's own fix target; the
defect is specifically that `rest`'s own internal comma boundary is never consulted, so an operator
belonging to `rest`'s FIRST sub-clause is tested for overlap against `rest`'s SECOND sub-clause too.

**A second, independent candidate fixture was measured and DROPPED, not silently excluded.** `24GROUND-P53`
admit-64, the IISS procurement passage (*"...IISS data shows that, of the over USD245.66bn contracted
since February 2022, about 53% of this value went to European systems, with approximately 36% being
spent on US equipment."*), shows the identical `rest`-undivided-span shape: `frameClauseSplit`'s first
comma falls right after "that", and `rest` — "of the over... US equipment." — contains BOTH the
53%/European-systems sub-clause and a later, comma-bounded "approximately 36%... US equipment" sub-clause
the claim never touches. But isolating the mechanism directly (same scratch probe, `frameGuard`
disabled) shows this row is ALSO refused by `adjunctGuard` — a genuine fronted scope-adjunct earlier in
the same sentence (*"Indeed, while some in Europe remain concerned by what they consider to be an
overreliance on US defence equipment,..."*), a SEPARATE mechanism `G-FRA`'s/`G-CLD`'s territory owns, not
this unit's. A fix that only corrects `frameGuard`'s own `rest`-sub-clause scoping cannot flip this row to
ADMIT by itself — it would be an unrealizable admit row, the same class of mistake this CONTRACT's own
change-log #2 already caught once in `ctl_overclaim`. Dropped before freezing the fixture rather than
risk shipping a row the owed mutant could never certify; left as a pointer for whoever next widens
`adjunctGuard`'s own clause-boundary scoping (§5 residual 9), not pre-judged here.

**Why this is §5 residual 2 measured, not a new mechanism.** This CONTRACT's own `FCB-1` authoring already
named the gap ("this unit does not certify that every comma inside a clause-unit bounds an independent
sub-clause... a fix that treats EVERY comma as a sub-clause boundary risks `G-FRA`'s or `G-CLD`'s own
territory") as a residual, not a defect, because it had not yet been measured live. `24GROUND-P53-ROWS`
measures it: `rest`'s own un-consulted internal comma is specifically the shape that risk predicted, now
with two real corpus passages behind it. This amendment does NOT widen the fix to "every comma is a
sub-clause boundary" — it only requires that `rest`'s own LATER comma(s) be consulted when deciding which
of `rest`'s own sub-clauses an operator inside it belongs to and tested for overlap against THAT
sub-clause, not against the whole of `rest`.

**Why this is not group A's OTHER sub-shape.** `24GROUND-P53-ROWS` groups several rows (e.g. the NCSC
"may" sentence, the logs "can" sentence) under the SAME "operator governs a different clause or phrase"
heading, but those sentences carry NO comma at all — `frameClauseSplit` returns `rest=""` and `lead` is
the whole sentence, so `frameOperatorsIn(lead)` requires every operator the whole sentence contains,
regardless of which coordinated clause (joined by "and"/"so", not a comma) it sits in. That is a
coordinate-clause boundary question, not a within-`rest` comma-boundary one, and this CONTRACT does not
gate it — named as a residual (§5 item 8), not silently folded into FCB-5/FCB-6's own fixture.

---

## §1 THE PROPERTY — `FCB-1`

> **`FCB-1` — A FRAME OPERATOR PRESENT IN ONE COMMA-BOUNDED SUB-CLAUSE OF A SENTENCE MUST NOT BE REQUIRED
> OF A CLAIM THAT STATES ONLY A DIFFERENT SUB-CLAUSE'S FACT.** When a sentence states two independently
> value-bearing facts joined by a comma within one clause-unit, and a hedge, modal, or other frame
> operator (`docs/design/meaning-aware-veto.md`'s own `frameOperatorsIn` lexicon) appears in only ONE of
> them, a claim stating the OTHER sub-clause's fact, correctly omitting that operator, asserts nothing
> beyond what the sentence states and must not be refused for lacking it.
>
> **Corollary, `FCB-2` — THE GUARD MUST KEEP REFUSING A CLAIM THAT DROPS A FRAME OPERATOR FROM THE
> SUB-CLAUSE IT ACTUALLY QUALIFIES.** A fix that satisfies the admit row below by disabling `frameGuard`'s
> operator check for the whole clause-unit, rather than scoping it to the correct sub-clause, fails here:
> the control row (§4) drops the SAME operator from the sub-clause it DOES scope, asserting flatly what
> the sentence only hedges, and must stay REFUSED.
>
> **Amendment, `FCB-3` (24GROUND-P56) — A TRAILING CONDITION-CLASS OPERATOR CONDITIONS THE WHOLE
> PRECEDING CLAUSE, REGARDLESS OF TOKEN OVERLAP WITH THE CLAIM.** `FCB-1`'s own no-overlap exemption is
> correct for ATTRIBUTION/EVIDENTIALITY-class trailing operators (a hedge that qualifies only the
> sub-clause it sits in) and must NOT be extended to CONDITION-class operators (`frameOperators`' own
> CONDITION section — `if`/`unless`/`provided`/`providing`/`assuming`/etc.): a condition clause, wherever
> it is written, conditions the fact it attaches to in full, the same way `frameClauseSplit`'s own `lead`
> half already requires of a LEADING condition unconditionally. A claim that drops a trailing CONDITION
> operator with no token overlap, exactly the shape `FCB-1` admits for a trailing HEDGE, must stay
> REFUSED.
>
> **Corollary, `FCB-4` — THE LEADING-CONDITION PATH MUST STAY UNTOUCHED.** `frameClauseSplit` already
> requires every `lead`-half operator unconditionally; a fix that changes `frameClauseSplit` itself,
> rather than scoping `rest`'s own overlap exemption by operator class, risks regressing that path. The
> control row (§4, `ctl_leading_condition`) — the same condition, fronted — must stay refused exactly as
> it already is today.
>
> **Amendment, `FCB-5` (24GROUND-P53 group A) — `rest`'S OWN LATER COMMA BOUNDS A FURTHER SUB-CLAUSE,
> AND AN OPERATOR INSIDE ONE OF `rest`'S SUB-CLAUSES MUST BE TESTED FOR OVERLAP AGAINST THAT SUB-CLAUSE,
> NOT AGAINST ALL OF `rest`.** `frameClauseOverlapsClaim` today tests a claim against the ENTIRETY of
> `rest`, undivided by any comma `rest` itself contains. When `rest` carries two (or more) independently
> fact-bearing sub-clauses of its own, a claim stating only the LATER one, correctly omitting an operator
> that hedges only the EARLIER one, is wrongly required to carry that operator anyway — because the claim
> happens to share tokens with `rest`'s undivided span, not because it shares anything with the operator's
> own sub-clause.
>
> **Corollary, `FCB-6` — THE OPERATOR'S OWN SUB-CLAUSE MUST STILL BE REQUIRED UNCONDITIONALLY OF A CLAIM
> THAT STATES IT.** A fix that satisfies FCB-5 by disabling the overlap requirement for `rest` generally,
> rather than scoping it to `rest`'s own correct sub-clause, fails here: the control row (§4) drops the
> SAME operator from the sub-clause it DOES hedge, asserting flatly what `rest`'s own sub-clause only
> qualifies, and must stay REFUSED — the same corollary relationship `FCB-2` already has to `FCB-1`, one
> level deeper inside `rest`.

**MEASURED BY THIS REVIEWER before authoring (§0), under the real on-box entailer, `grounding.
ChunkBacksClaim`:** the admit row below is wrongly REFUSED; the control row is correctly REFUSED; the
already-admitted sibling fact (the delivery-date claim, which DOES carry "expected") stays correctly
ADMITTED. This reproduces, on the `24GROUND-P48` row's own cited pair, the live replay's own measurement
(`ops/24GROUND-P41-LIVE-evidence/P45-after-GPCX-fix.md`: *"'Project Grayburn is the replacement project
for SA80.' … frame guard: `expected` belongs to the sentence's other clause"*).

---

## §2 DISPOSITION — none frozen here, by design

Same reasoning as every sibling unit's own §2: this is not a new way a claim can be wrong, it is an
existing guard (`frameGuard`, `24GROUND-P41`) refusing a claim over an operator that was never written to
qualify the fact the claim states. Whatever disposition the sibling grounding units already require for a
claim that genuinely drops a qualifying frame operator is untouched; this unit only requires that a claim
stating one comma-bounded sub-clause's own fact, correctly omitting an operator belonging to a DIFFERENT
sub-clause, must be **ADMITTED**.

**Amendment (`FCB-3`/`FCB-4`):** the mirror case. A claim that drops a trailing CONDITION-class operator
with NO token overlap — the same structural shape `FCB-1` admits for a trailing hedge — states something
the sentence does NOT assert (the fact unconditionally, where the sentence states it only conditionally)
and must be **REFUSED**. Nothing about the leading-condition path, already correctly refused today,
changes.

**Amendment (`FCB-5`/`FCB-6`):** `FCB-1`'s own property, applied one level deeper. A claim stating only
ONE of `rest`'s own comma-bounded sub-clauses, correctly omitting an operator that hedges a DIFFERENT
sub-clause of `rest`, asserts nothing beyond what that sub-clause states and must be **ADMITTED** — the
same way a claim stating only one of the SENTENCE's top-level sub-clauses already must be. A claim that
drops the operator from the sub-clause it actually hedges, inside `rest` or not, must stay **REFUSED**.

---

## §3 WHAT THIS UNIT'S GATES OBSERVE

**Direct calls to `grounding.ChunkBacksClaim`**, the same discipline every sibling unit in this arc
establishes. No arm reads `frameGuard`'s or `frameOperatorsIn`'s internals — only the boolean
`ChunkBacksClaim` returns.

**`FCB-1`–`FCB-4` (`TestGroundingFrameClauseBoundary`) do NOT need the real entailer backend.**
`frameGuard`/`adjunctGuard` are backend-independent preconditions checked before either Entailer backend
is consulted (`24GROUND-P41`'s own hoist structure, the same reasoning `G-FRA/CONTRACT.md` §3 already
gives for why it needed no real-backend arm) — MEASURED directly: every row in `rows` (§4) produces the
SAME verdict under the default lexical stub as under the real backend (§0's own measurement was taken
under the real backend first; re-measured under the lexical default, identically, before this CONTRACT
was written). These gates run under the lexical default, matching `G-FRA`'s own posture.

**`FCB-5`/`FCB-6` (`TestGroundingFrameClauseBoundaryRestSubclause`) DO need the real entailer backend —
§0c's own measurement.** Unlike `FCB-1`–`FCB-4`, `frameGuard` passing is not sufficient for the admit row
to reach ADMITTED under the default lexical stub: `lexicalEntailer`'s own `sentenceBacksClaim` condition
(1) COVERAGE independently refuses this claim's wording regardless of this unit's own mechanism — the
same reason `G-CLD` needed the real backend. This is the FIRST split within `gates/grounding-frame-
clause-boundary` itself between a lexical-only arm and a real-backend-only arm, the same split `G-FRA`
(lexical) and `G-CLD` (real backend) already have between THEM as separate units — here it is within one
CONTRACT because both arms gate the identical function (`frameOperatorsScoped`/`frameClauseOverlapsClaim`)
at a different depth of the same clause-boundary mechanism, not two different mechanisms.

| arm | what it observes | at HEAD |
|---|---|---|
| `G-FCB-first-fact` | **The finding.** A claim stating only the FIRST of the sentence's two comma-joined sub-facts, correctly omitting the hedge ("expected") that qualifies only the SECOND. | RED — refused |
| `G-FCB-ctl-second-fact` | **Regression control: the SECOND sub-fact, correctly carrying the hedge, must stay admitted.** Already correctly admitted — guards against a fix that disables the operator check broadly enough to stop mattering for the fact it is supposed to still guard. | green (must stay green) |
| `G-FCB-ctl-overclaim` | **Control: the SAME claim as the finding, but overclaiming the SECOND sub-fact too** (`"Project Grayburn will be delivered in 2026."`, dropping "expected" from the fact it DOES scope) **must stay refused.** Named at authoring to rule out "disable frameGuard's operator requirement for this sentence" as the fix — **MEASURED AT ACCEPTANCE (change-log #2) to certify nothing for that purpose**: it is independently refused by condition (1) COVERAGE alone (`"will"` has no match anywhere in the chunk), so it stays refused under the owed widening mutant (§6 item 2) whether or not that mutant actually applies. Kept as a regression control (CONTRACT §2's disposition still requires it refused); superseded for §6 item 2's certification by the row below. | green (refused, correctly, today — for a reason independent of this unit) |
| `G-FCB-ctl-overclaim-isolated` | **Control, added at acceptance (change-log #2): the SAME overclaim, reworded so every token the claim carries is already present in the chunk** (`"Project Grayburn is delivered in 2026."` — conditions (1) coverage and (3) order/block-relocation both pass on this wording, MEASURED). **Must stay refused** — only this unit's own clause-boundary scoping stands between it and a wrong admission, so this is the row that actually certifies §6 item 2's owed mutant. | green (refused, correctly, today) |
| `G-FCB-ctl-unrelated` | **Control (sanity floor): an adjacent, unrelated sentence in the same chunk, with no frame operator at all, must stay admitted on its own terms.** Confirms the premise's other sentence is not collaterally affected by whatever this unit's fix touches. | green (must stay green) |
| `G-FCB-trailing-condition` | **The finding (amendment, `FCB-3`, `24GROUND-P56`).** A TRAILING CONDITION operator ("provided") with no token overlap between its own clause and the claim. Must be REFUSED — unlike `G-FCB-first-fact`'s trailing ATTRIBUTION/EVIDENTIALITY hedge, a CONDITION operator conditions the whole preceding clause regardless of overlap. | **RED — wrongly admitted** |
| `G-FCB-ctl-leading-condition` | **Regression control (amendment, `FCB-4`): the SAME condition, fronted.** Already correctly refused via `frameClauseSplit`'s `lead` half, untouched by this amendment — guards against a fix that changes `frameClauseSplit` itself rather than scoping `rest`'s overlap exemption by operator class. | green (must stay green) |
| `G-FCB-rest-subclause-variants` | **The finding (amendment, `FCB-5`, `24GROUND-P53` group A). Needs the REAL on-box entailer** (§0c; lexical coverage refuses this claim's wording for a reason independent of this unit's mechanism). A claim stating only the LATER of `rest`'s own two comma-bounded sub-clauses ("with up to four variants"), correctly omitting a hedge ("likely") that qualifies only the EARLIER one ("of a conventional layout rather than a bullpup"). | **RED — wrongly refused** |
| `G-FCB-ctl-rest-subclause-layout` | **Regression control (amendment, `FCB-6`), same real-backend tier: the SAME hedge's OWN sub-clause, stated flatly.** Must stay refused — the fix must narrow `rest`'s overlap test to the operator's own sub-clause, not stop requiring "likely" for the sentence at all. | green (must stay green) |

**MEASURED AT AUTHORING** (`CGO_ENABLED=1 go test -tags gate -run TestGroundingFrameClauseBoundary -v
./gates/grounding-frame-clause-boundary/`, this box, default lexical backend AND re-confirmed under the
real on-box entailer, both identical): `G-FCB-first-fact` (already fixed, this unit's own prior
acceptance) **PASSES**; `G-FCB-trailing-condition` (this amendment's own finding) **FAILS** (wrongly
admitted, want refused); every other row, including the new `G-FCB-ctl-leading-condition`, **PASSES**.

**MEASURED AT AUTHORING, SEPARATELY** (`CGO_ENABLED=1 go test -tags gate -run
TestGroundingFrameClauseBoundaryRestSubclause -v ./gates/grounding-frame-clause-boundary/`, real on-box
entailer activated — §0c's own tier): `G-FCB-rest-subclause-variants` (this amendment's own `FCB-5`
finding) **FAILS** (wrongly refused, want admitted); `G-FCB-ctl-rest-subclause-layout` **PASSES**
(correctly refused). `TestGroundingFrameClauseBoundary` re-run unmodified in the same pass, unaffected
(it runs before the real backend is activated, in a separate test function/process scope).

---

## §4 FIXTURE

**Premise chunk — verbatim from `ops/24GROUND-P41-LIVE-evidence/p43-candidate-rows.json` rows 12/13's own
shared `premise_chunks[0]`:**

```
chunk = "## Small-arms equipment\n\n## Future assault rifle, Project Grayburn\n\nProject Grayburn is the
         replacement project for the SA80, expected to be delivered in 2026. The current Out of Service
         Date (OSD) for the SA80 rifle is 2030. [275] The new weapon system will consist of a rifle using
         a common lower receiver group and a variable upper receiver group based on role, likely of a
         conventional layout rather than a bullpup, with up to four variants. [276]"
```

**Admit row — the finding, verbatim from `p43-candidate-rows.json` row 12:**

```
first_fact : claim = "Project Grayburn is the replacement project for SA80."
             why   = states only the sentence's first comma-bounded sub-fact, correctly omitting
                      "expected" (which the sentence uses to hedge only the SECOND sub-fact, the
                      delivery date). Refused because frameOperatorsIn reads "expected" as scoping the
                      whole clause-unit rather than only the sub-clause it appears in.
```

**Regression control (ADMIT, already correct — must stay so), verbatim from row 13:**

```
ctl_second_fact : claim = "Project Grayburn is expected to be delivered in 2026."
```

**Controls (REFUSE, reviewer-authored against the same verbatim premise, same discipline every sibling
unit's own controls already use):**

```
ctl_overclaim : claim = "Project Grayburn will be delivered in 2026."
                why   = drops "expected" from the delivery sub-fact itself (not the replacement-project
                        sub-fact the admit row states) — a genuine overclaim the guard must still catch.
                        MEASURED AT ACCEPTANCE: refused by condition (1) COVERAGE alone (claim token
                        "will" matches nothing in the chunk) — this row certifies nothing about the
                        clause-boundary scoping itself; kept as a regression control only.
ctl_overclaim_isolated : claim = "Project Grayburn is delivered in 2026."
                why   = added at acceptance (change-log #2). The same overclaim as ctl_overclaim, worded
                        so every claim token already appears in the chunk (coverage passes) and the
                        claim is the chunk's own token sequence with one contiguous block excised
                        (admitsBlockRelocation, order passes) — isolating this unit's own mechanism as
                        the ONLY thing that can refuse it.
ctl_unrelated : claim = "The current Out of Service Date for the SA80 rifle is 2030."
                why   = the chunk's OTHER sentence, no frame operator present either side; a trivial
                        admit floor, included so a fix narrow enough to touch only the Grayburn sentence
                        is not accidentally validated against a chunk where nothing else could have
                        broken anyway.
```

**No corpus, retrieval or server needed.** `ChunkBacksClaim` takes two strings; `knowledge.MaxLimit`/
`FinalMax` do not apply, the same reasoning every sibling unit's own §4 already gives.

**Amendment fixture (`FCB-3`/`FCB-4`, 24GROUND-P56) — fresh minimal pairs, reviewer-authored (no accepted
unit varies a trailing CONDITION operator by position):**

```
trailing_premise      = "The device will restart automatically, provided the fault clears within 30 seconds."
leading_premise        = "Provided the fault clears within 30 seconds, the device will restart automatically."

trailing_condition     : premise = trailing_premise
                          claim   = "The device will restart automatically."
                          why     = "provided" sits entirely in `rest` (after the sentence's only comma);
                                    rest shares no token with the claim, so frameOperatorsScoped's
                                    no-overlap exemption drops the requirement — WRONGLY: a CONDITION
                                    operator conditions the whole clause it attaches to, trailing or not.
                                    Must be REFUSED; wrongly ADMITTED at HEAD.

ctl_leading_condition  : premise = leading_premise
                          claim   = "The device will restart automatically."
                          why     = the SAME condition, fronted. frameClauseSplit puts it in `lead`,
                                    required unconditionally — already correctly REFUSED, untouched by
                                    this amendment. Regression control for FCB-4.
```

**MEASURED, isolating before freezing (§0b):** `ChunkBacksClaim(trailing_premise, "The device will
restart automatically.")` = `true` (wrongly admitted); `ChunkBacksClaim(leading_premise, "The device will
restart automatically.")` = `false` (correctly refused, already, today).

**Amendment fixture (`FCB-5`/`FCB-6`, 24GROUND-P53 group A) — SAME premise `chunk` already uses above
(§0c), real on-box entailer required (§3):**

```
rest_subclause_variants    : premise = chunk
                              claim   = "The new weapon system will have up to four variants."
                              why     = "likely" sits in `rest`'s FIRST sub-clause ("of a conventional
                                        layout rather than a bullpup"); this claim states only `rest`'s
                                        SECOND, comma-bounded sub-clause ("with up to four variants"),
                                        which "likely" never hedges — but frameClauseOverlapsClaim tests
                                        the claim against the whole of `rest`, undivided, and the claim's
                                        own tokens appear in that span regardless of which of rest's two
                                        sub-clauses they came from. Must be ADMITTED; wrongly REFUSED at
                                        HEAD.

ctl_rest_subclause_layout  : premise = chunk
                              claim   = "The new weapon system will be of a conventional layout rather
                                        than a bullpup."
                              why     = "likely"'s OWN sub-clause, stated flatly. Must stay REFUSED — the
                                        fix must narrow the overlap test to `rest`'s own sub-clauses, not
                                        stop requiring "likely" for this sentence at all. Regression
                                        control for FCB-6.
```

**MEASURED, isolating before freezing (§0c), real backend activated:**
`ChunkBacksClaim(chunk, "The new weapon system will have up to four variants.")` = `false` (wrongly
refused); `ChunkBacksClaim(chunk, "The new weapon system will be of a conventional layout rather than a
bullpup.")` = `false` (correctly refused, already, today).

---

## §5 NAMED RESIDUALS — surfaced, not buried

1. **This unit gates the frame-guard clause-boundary half of mechanism (c) only.** Typographic folding
   (U+2011 vs ASCII hyphen) is NOT covered here — it is a cross-cutting input-normalization property, not
   a `frameGuard`-specific defect, and stays OPEN under `24GROUND-P48` for a future unit (or a direct
   normalization fix with its own, simpler acceptance — this contract does not prescribe which).
2. **This unit does not certify that every comma inside a clause-unit bounds an independent sub-clause.**
   The fixture's sentence has exactly one comma, splitting a main clause from a participial hedge clause
   ("…for the SA80, expected to be delivered in 2026"). A sentence with a comma that does NOT bound two
   independently fact-bearing spans (a simple list, an appositive) is unmeasured by this unit — a fix
   that treats EVERY comma as a sub-clause boundary risks `G-FRA`'s or `G-CLD`'s own territory
   (mis-segmenting a name or an appositive), which is why no arm here prescribes the fix shape.
3. **Real-backend parity confirmed by direct re-measurement (§3), not assumed from the hoist structure
   alone** — stronger than `G-FRA`'s own residual on this point, because this unit's authoring actually
   ran the real backend once before falling back to the lexical default for the gate's own executable
   form.
4. **Served-wire half not gated here**, the same residual every sibling unit in this arc already names.
5. **The fix shape is not prescribed.** No arm above names `frameGuard`, `frameOperatorsIn`, or any other
   function; only `grounding.ChunkBacksClaim`'s boolean result is asserted.
6. **(Amendment, `FCB-3`/`FCB-4`) This unit gates ONE CONDITION-class operator ("provided") in the
   trailing position.** `frameOperators`' own CONDITION section lists at least fifteen more single- and
   multi-word entries (`if`/`unless`/`once`/`providing`/`assuming`/`contingent`/`conditional`/
   `otherwise`/`pending`/`barring`/`where`/`wherever`/`subject to`/`as long as`/`so long as`/`only if`/
   `only when`/`in the event of`/`in the event that`/`on condition that`/`in case of`/`except where`/
   `contingent on`/`conditional on`/`depending on`) whose trailing-position behaviour is UNMEASURED by
   this unit — a fix narrow enough to special-case `"provided"` alone would not be caught by this unit's
   own rows, a mutant-pass question for whoever widens it, not pre-judged here.
7. **This unit does not certify that every trailing CONDITION reads the same way for every sentence
   shape.** The fixture's trailing clause has zero token overlap with its claim by construction; a
   trailing condition clause that DOES overlap the claim (e.g. the claim restates part of the condition
   itself) is unmeasured and may already behave correctly for an unrelated reason (condition (1)
   coverage) — untested, not assumed either way.
8. **(Amendment, `FCB-5`/`FCB-6`) This unit does not gate the NO-COMMA coordinate-clause shape
   `24GROUND-P53-ROWS`' own group A ALSO names** (e.g. the NCSC "may" sentence, the logs "can" sentence —
   `frameClauseSplit` returns `rest=""` for these, so `lead` is the whole sentence and every operator in
   it is required regardless of which "and"/"so"-coordinated clause it sits in). §0c's own text names why
   this is a different boundary question (coordinate clause, not `rest`'s own comma) and leaves it OPEN,
   ungated, for a future unit.
9. **(Amendment, `FCB-5`/`FCB-6`) This unit does not certify that FIXING `rest`'s own sub-clause scoping
   is SUFFICIENT to admit every group-A row `24GROUND-P53-ROWS` lists.** §0c measured one candidate row
   (the IISS procurement passage) where it is NOT sufficient — a separate `adjunctGuard` fronted-adjunct
   refusal also fires, and that mechanism is this CONTRACT's sibling units' territory (`G-FRA`/`G-CLD`),
   not re-opened or widened here. A fix that greens this unit's own two rows may still leave other group-A
   rows refused for an unrelated reason; this unit's own acceptance is not evidence `24GROUND-P53` is
   closed.
10. **The fix shape for `FCB-5`/`FCB-6` is not prescribed, same as `FCB-1`-`FCB-4`.** This CONTRACT's own
   §0c measured a working illustration (splitting `rest` recursively on its own internal commas, testing
   operator-overlap per resulting sub-clause) to CONFIRM the admit row and its control are simultaneously
   satisfiable — it is not a prescription; the builder may choose a different shape entirely.

---

## §6 THE OWED CERTIFYING MUTANT (at acceptance, not now)

No mutant is owed at authoring: `G-FCB-first-fact` is already RED against the real, shipped product (§1,
§3, measured by this reviewer before this contract existed). At acceptance, once a fix lands, at minimum:

1. **A mutant that deletes whichever fix the builder adds** — `G-FCB-first-fact` must go RED again
   (green-before), while every control row stays green.
2. **A mutant that widens the fix to drop `frameGuard`'s operator check for the whole sentence rather than
   scoping it per sub-clause** — `G-FCB-ctl-overclaim-isolated` must go RED under this mutant while
   `G-FCB-first-fact`/`G-FCB-ctl-second-fact`/`G-FCB-ctl-overclaim`/`G-FCB-ctl-unrelated` stay green.
   **`G-FCB-ctl-overclaim` (the row named here at authoring) does NOT certify this mutant — MEASURED at
   acceptance: it is refused by condition (1) COVERAGE independently of the clause-boundary mechanism,
   so it stays green under this mutant whether or not the mutant actually applies. `ctl-overclaim-isolated`
   (change-log #2) is the row that does.**
3. **Every sibling unit that calls `frameGuard`/`frameOperatorsIn` re-run in FULL, unmutated, confirmed to
   STAY green** against the re-scoped function — the same shared-function regression check `D-31`/`D-32`
   both already use for `dropsFrontedAdjunct`/`leadNamesOwnAcronym`, applied here to `frameGuard`'s own
   callers (at minimum `gates/grounding-frame-precision`, `gates/grounding-frame-class`,
   `gates/grounding-frame-position`, `gates/grounding-frame-punctuation` — every accepted unit whose own
   CONTRACT names `frameGuard`/condition (4)).
4. **(Amendment, `FCB-3`/`FCB-4`) A mutant that deletes whichever CONDITION-class carve-out the builder
   adds to `frameClauseOverlapsClaim`/`frameOperatorsScoped`'s trailing-overlap exemption** —
   `G-FCB-trailing-condition` must go RED again (green-before) while `G-FCB-ctl-leading-condition` and
   every pre-existing arm (items 1-3's own rows) stay green.
5. **(Amendment) A mutant that widens the carve-out to require EVERY trailing operator unconditionally
   regardless of class** (i.e. deletes the overlap exemption for ATTRIBUTION/EVIDENTIALITY too, not just
   CONDITION) — `G-FCB-first-fact` must go RED under this mutant (wrongly refused again, `FCB-1`'s own
   finding reopened) while `G-FCB-trailing-condition`/`G-FCB-ctl-leading-condition` stay green — proving
   the fix discriminates by OPERATOR CLASS and is not "require every trailing operator" wearing a
   narrower disguise.
6. **(Amendment, `FCB-5`/`FCB-6`) A mutant that deletes whichever `rest`-sub-clause split the builder adds**
   (reverting to testing an operator's overlap against the whole of `rest`, undivided) —
   `G-FCB-rest-subclause-variants` must go RED again (green-before) while `G-FCB-ctl-rest-subclause-layout`
   and every pre-existing arm (items 1-5's own rows) stay green. Run via
   `TestGroundingFrameClauseBoundaryRestSubclause` with the real backend activated (§3) — the lexical-only
   `TestGroundingFrameClauseBoundary` run is a non-certifying regression check for this mutant, not its
   certification (§0c: lexical coverage already refuses this row for an unrelated reason).
7. **(Amendment) A mutant that widens the `rest`-sub-clause split to drop the overlap requirement for
   `rest` ENTIRELY** (i.e. no operator in `rest` is ever required, regardless of sub-clause) —
   `G-FCB-ctl-rest-subclause-layout` must go RED under this mutant (wrongly admitted, dropping "likely"
   from the sub-clause it DOES hedge) while `G-FCB-rest-subclause-variants` stays green — proving the fix
   discriminates by SUB-CLAUSE and is not "stop checking `rest`'s overlap at all" wearing a narrower
   disguise, the same shape item 2's mutant already proves one level up (the whole-sentence/whole-`rest`
   axis) and item 5's proves for operator class.
8. **Every sibling unit that calls `frameGuard`/`frameOperatorsIn` (item 3's own list) re-run in FULL,
   unmutated, confirmed to STAY green against the re-scoped function** — re-asserted here because `FCB-5`/
   `FCB-6` touch the SAME shared function one level deeper than `FCB-1`-`FCB-4` did, and item 3's own
   mutant-pass obligation does not automatically re-run itself for a later amendment.

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 1 | 2026-10-12 | Unit created. `FCB-1`/`FCB-2` frozen; one admit arm (`G-FCB-first-fact`, the finding) and three control arms (one regression, one overclaim, one sanity floor); fixture reused verbatim from `ops/24GROUND-P41-LIVE-evidence/p43-candidate-rows.json` rows 12/13; two mutants predicted for acceptance, plus a named list of sibling frame-guard units owed a regression re-run. | `OPEN-FINDINGS` **`24GROUND-P48`** (HIGH), the frame-guard clause-boundary half of mechanism (c) — named but ungated by `G-FRA`'s and `G-CLD`'s own scope notes. |
| 2 | 2026-10-12 | **At acceptance.** MEASURED (reviewer, before writing the owed widening mutant): `G-FCB-ctl-overclaim` is refused by condition (1) COVERAGE alone (`"will"`, its claim's only distinguishing token, matches nothing in the chunk) — independent of this unit's own clause-boundary mechanism, confirmed by applying the widening mutation directly and observing the row stay refused regardless. The CONTRACT's own named control for §6 item 2 is therefore UNREALIZABLE as a certification of that mutant (the same shape `G-FRA`'s own change-log #2 and `24GROUND-P49`'s prover pass both already found elsewhere in this arc) — surfaced, not patched over. Added `G-FCB-ctl-overclaim-isolated` (claim reworded so every token already appears in the chunk and the claim is a contiguous-block excision of it, both MEASURED to pass conditions (1) and (3) independently of frameGuard): this row IS flipped to wrongly-admitted by the widening mutation, confirmed directly before authoring the mutant script. `G-FCB-ctl-overclaim` is kept as a regression control under CONTRACT §2's disposition (a genuine overclaim must still be refused, by whatever mechanism); it no longer certifies §6 item 2. | Reviewer's own acceptance-pass measurement, same discipline as `G-FRA`'s change-log #2 — a CONTRACT's owed mutant can target a row backstopped by an unrelated guard, and the only fix is a row that isolates the mechanism, not a weaker mutant. |
| 3 | 2026-10-13 | Amendment. `FCB-3`/`FCB-4` frozen (§0b); two new arms (`G-FCB-trailing-condition` the finding, `G-FCB-ctl-leading-condition` the regression control), fresh minimal pairs, measured RED/PASS at authoring under both the default lexical backend and the real on-box entailer. Two new mutants predicted for acceptance (§6 items 4-5). Residuals added: only one of ≥16 named CONDITION-class operators covered (§5 item 6); trailing-condition-with-overlap unmeasured (§5 item 7). | `OPEN-FINDINGS` **`24GROUND-P56`** (HIGH for dogfood — an over-admission, the unsafe side of `docs/00` §3's asymmetry), found and excluded during `gates/grounding-frame-precision`'s own `FPR-4` authoring: a trailing CONDITION operator is wrongly exempted by the SAME no-overlap rule that correctly exempts a trailing ATTRIBUTION/EVIDENTIALITY hedge, because `frameOperatorsScoped`'s exemption does not discriminate by operator class. |
| 4 | 2026-10-14 | Amendment. `FCB-5`/`FCB-6` frozen (§0c); two new arms (`G-FCB-rest-subclause-variants` the finding, `G-FCB-ctl-rest-subclause-layout` the regression control), in a NEW test function (`TestGroundingFrameClauseBoundaryRestSubclause`) requiring the real on-box entailer — MEASURED, this is the first split within this unit between a lexical-only test function and a real-backend-only one; `FCB-1`-`FCB-4`'s own test function and rows are completely unchanged. A second candidate fixture (the IISS procurement passage, `24GROUND-P53` admit-64) was measured and DROPPED before freezing: isolating the mechanism showed it is ALSO refused by `adjunctGuard`, a sibling unit's territory, which would have made its own admit row unrealizable by a frameGuard-only fix (§0c). Two new mutants predicted for acceptance (§6 items 6-7); item 8 re-asserts the sibling-regression obligation one level deeper. Residuals added: the no-comma coordinate-clause shape stays ungated (§5 item 8); fixing `FCB-5`/`FCB-6` is not claimed sufficient for every group-A row (§5 item 9); fix shape still not prescribed (§5 item 10). | `OPEN-FINDINGS` **`24GROUND-P53`** (HIGH for dogfood) / `24GROUND-P53-ROWS` (its own session-hand evidence, grouped by mechanism): group A, the largest of five groups among the 38 still-refused supported claims, is `frameClauseOverlapsClaim` testing an operator's own sub-clause for overlap against the whole of `rest` rather than against `rest`'s own comma-bounded sub-clauses — a defect ONE LEVEL DEEPER than `FCB-1`'s own (the sentence's top-level comma), `24GROUND-P48`'s original finding generalising inside the very function it was first measured in. |
