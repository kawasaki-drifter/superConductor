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

## §0d AMENDMENT CONTAMINATION (`FCB-7`/`FCB-8`, 24GROUND-P60, 2026-10-14)

**Found by the prover against `FCB-5`/`FCB-6`'s own shipped fix** (`AUDIT-FINDINGS-2026-10-14-PROVER220.md`,
Finding 1), not guessed at — the fix `frameRestSubclauses` adds is exactly the thing this CONTRACT's own
§5 residual 2 named as unmeasured since `FCB-1`'s original authoring: *"this unit does not certify that
every comma inside a clause-unit bounds an independent sub-clause... a fix that treats EVERY comma as a
sub-clause boundary risks `G-FRA`'s or `G-CLD`'s own territory."* `frameRestSubclauses(rest) =
strings.Split(rest, ",")` has no discriminator between a comma that bounds an independently-hedged
sub-clause (`FCB-5`'s own shape) and one that merely coordinates a further bare complement of the SAME
hedged predicate.

**MEASURED BY THIS REVIEWER, isolating before freezing (same discipline as §0c), real backend activated**
— disposable external-package probe (`superconductor/api/grounding_test`, calling only the exported
`grounding.ChunkBacksClaim`/`grounding.UseEntailer`; deleted before this amendment was frozen, `git status
--short` clean before and after, `CGO_ENABLED=1 go build ./...` clean):

```
sharedHedgeChunk = "Project Grayburn replaces the SA80, expected to enter trials in 2027, with full
                    production in 2029."
```

`frameClauseSplit` cuts on the FIRST comma: `lead = "Project Grayburn replaces the SA80"`; `rest = "
expected to enter trials in 2027, with full production in 2029."` — a hedge ("expected") governing a
COORDINATED PAIR of facts ("enter trials in 2027" and "[achieve] full production in 2029", joined by
"with"), not two independently-hedged sub-facts. `frameRestSubclauses` splits `rest` on its own comma
into `[" expected to enter trials in 2027", " with full production in 2029."]` regardless; the second
piece carries no operator token of its own, so `frameOperatorsScoped` requires nothing of a claim stating
only it, and the shared hedge is silently dropped.

| claim | lexical default | real entailer |
|---|---|---|
| `"Project Grayburn will have full production in 2029."` (the finding) | `false` (refused — but for an UNRELATED reason, see below) | **`true` — WRONGLY ADMITTED** |
| `"Project Grayburn is expected to enter trials in 2027."` (sibling, hedge intact) | `true` | `true` (correctly admitted, both backends) |
| `"Project Grayburn will enter trials in 2027."` (operator's own sub-clause, overclaimed) | `false` | `false` (correctly refused, both backends) |

**Why this needs the real backend, same reasoning as `FCB-5`/`FCB-6`'s own §0c.** Under the lexical
default, the finding's claim is independently refused by `sentenceBacksClaim` condition (3)
(order/`admitsBlockRelocation`): reusing "full production ... 2029" without "expected to enter trials in
2027" requires excising a four-token middle span with nothing reinserted, which `admitsBlockRelocation`
does not recognise as a relocation. **This is redundant protection from an unrelated axis, not evidence
`frameGuard` is sound** — confirmed directly: the real entailer, which carries no bigram/order backstop at
all, admits the identical claim against the identical premise. The hoisted `frameGuard`/`adjunctGuard`
pair is the ONLY deterministic gate standing in front of the real backend (§3's own hoist-structure
citation), so this is a live gap in the appliance's normal mode, not a theoretical one.

**A bare, subject-dropped variant does NOT reach the defect, measured rather than assumed.**
`ChunkBacksClaim(sharedHedgeChunk, "With full production in 2029.")` = `false` under BOTH backends — the
real model does not treat a subject-less fragment as an entailed restatement either way, so this exact
phrasing is not part of the frozen fixture; the subject-restored claim above is what is measured to be
live.

**Why this is `§5` residual 2 measured again, a different sub-shape from `FCB-5`/`FCB-6`.** `FCB-5`/`FCB-6`
gated the case where `rest`'s later sub-clause is an INDEPENDENTLY fact-bearing clause that must NOT
inherit an earlier sub-clause's hedge. `FCB-7`/`FCB-8` gates the opposite failure of the SAME unexamined
split: a later sub-clause that is NOT independent — a bare coordinated complement of the same hedged
predicate — that MUST inherit the earlier hedge, and today does not. Both are instances of "not every
comma inside `rest` bounds an independent sub-clause," on opposite sides of the word "independent."

**Why this is not reopening `G-FRA`'s or `G-CLD`'s territory.** `adjunctGuard` is unaffected (not measured
to fire on this premise at all — no fronted scope-adjunct is present); this is purely a `frameOperatorsScoped`/
`frameRestSubclauses` defect, the same isolation discipline §0/§0c already use.

---

## §0e AMENDMENT CONTAMINATION (`FCB-9`/`FCB-10`, 24GROUND-P61, 2026-10-14)

**Found by the prover against `FCB-7`/`FCB-8`'s own shipped fix** (`24GROUND-P61`, prover pass 221), not
guessed at — this CONTRACT's own §5 residual 11, written at `FCB-7`/`FCB-8`'s own authoring, already named
both axes: *"a THIRD coordinated complement sharing the same hedge... or a different coordinator ('and'
rather than 'with')... are all UNMEASURED by this amendment."* The prover's own pass measured both axes
against `frameGuard` directly (a disposable in-package probe) and found it returns `true` (admits) for
both — but its own pass could not reach a real on-box entailer in its sandbox, so it explicitly left
open whether either axis reaches a live wrong-admission through the full `ChunkBacksClaim` pipeline
(`24GROUND-P61`'s own text: "whether that model's own semantic judgment independently catches either
phrasing is UNMEASURED by this pass").

**ACCEPTANCE NOTE (`FCB-9`/`FCB-10`, this reviewer, 2026-10-14) — §6 items 12-13 are certified by
RE-POINTING, not re-authoring.** The builder's own generalization (`i==1 && len(subs)==2` → `i>0`,
renaming the local from `prevOps` to `firstOps`) left `FCB-7`/`FCB-8`'s own items-9/10 mutants
(`gfcb-revert-shared-hedge-discriminator.sh`, `gfcb-widen-shared-hedge-to-every-with-piece.sh`) pointed
at a name that no longer exists in the source — re-pointing their regex at `firstOps`, with no other
change, makes the SAME two mutants certify items 12-13 as well: the N-piece generalization is the same
`if` block FCB-7/FCB-8's own mutants already target, not a new one. `sh scripts/mutants.sh --apply-all
gates/grounding-frame-clause-boundary` — 8/8 mutants RED, all controls green (full sweep output in
`REVIEW-24GROUND-P61-accept.md`). Item 14's sibling re-run (`grounding-frame-precision`,
`grounding-frame-class`, `grounding-frame-position`, `grounding-frame-punctuation`) confirmed green,
unmutated. **`24GROUND-P62`'s own recommendation is taken as the second of its two offered options**:
rather than widening items 12-14's mutants to also vary the coordinator word (which would conflate an
untouched axis with the one this amendment actually closes), the coordinator-word axis at N=3 is named
as its own residual, explicitly distinct from item 14's piece-count residual (§5 item 17) — see there.

**MEASURED BY THIS REVIEWER, isolating before freezing (same discipline as §0c/§0d), both backends** —
disposable in-package probe (`gates/grounding-frame-clause-boundary`, calling only the exported
`grounding.ChunkBacksClaim`; deleted before this amendment was frozen, `git status --short` clean before
and after, `CGO_ENABLED=1 go build ./...` clean):

```
coordWordChunk   = "Project Grayburn replaces the SA80, expected to enter trials in 2027, and full
                    production in 2029."
threePieceChunk  = "Project Grayburn replaces the SA80, expected to enter trials in 2027, with initial
                    production in 2028, with full production by 2029."
```

| claim | premise | lexical default | real entailer |
|---|---|---|---|
| "...will have full production in 2029." (coordinator-word axis, "and") | `coordWordChunk` | `false` | **`false` — stays REFUSED** |
| "...is expected to enter trials in 2027." (sibling control) | `coordWordChunk` | `true` | `true` |
| "...will enter trials in 2027." (overclaim control) | `coordWordChunk` | `false` | `false` |
| "...will have full production by 2029." (N-piece axis, last piece, the finding) | `threePieceChunk` | `false` | **`true` — WRONGLY ADMITTED** |
| "...will have initial production in 2028." (N-piece axis, MIDDLE piece, a second finding) | `threePieceChunk` | `false` | **`true` — WRONGLY ADMITTED** |
| "...is expected to enter trials in 2027." (sibling control) | `threePieceChunk` | `true` | `true` |
| "...will enter trials in 2027." (overclaim control) | `threePieceChunk` | `false` | `false` |

**The two axes residual 11 named do NOT behave alike — measured, not assumed.** The coordinator-word
swap (`"and"` for `"with"`) does not reach a live wrong-admission through `ChunkBacksClaim` under
either backend: `frameGuard` itself still returns `true` internally (the prover's own direct measurement,
unchanged — this reviewer did not re-probe `frameGuard` itself, only the full pipeline's boolean), but the
real entailer's own semantic judgment independently refuses this exact wording, the same "redundant
protection from an unrelated mechanism" shape CONTRACT change-log #2 (`ctl_overclaim`) and §0d already
established elsewhere in this unit. **This is not evidence the coordinator-word axis is safe by
construction** — it rests on this one entailer's current judgment of this one wording, not on any
discriminator in `frameRestSubclauses` itself, which remains exactly as defeatable as the prover measured.
It is carried forward as a named, now-measured (not merely asserted) residual (§5 item 14), not frozen as
an admit row here — freezing a row that is not RED today would not be a finding, and a future prover
pass is free to vary the wording until the entailer's own redundant save stops holding.

**The N-piece axis DOES reach a live wrong-admission, under the real backend — the appliance's normal
mode, same posture as `FCB-7`/`FCB-8`'s own §0d.** `frameOperatorsScoped`'s discriminator (`support.go:1467`)
guards `len(subs) == 2` specifically; a `rest` split into three comma-bounded pieces under one shared
leading hedge falls outside that guard entirely, and BOTH non-first pieces (not only the last) wrongly
drop the shared hedge. The middle-piece claim is a second, independent instance of the same generalization
gap `FCB-7`/`FCB-8` left two-piece-only — included because the obvious generalization of a two-piece fix
("check the LAST piece") would still miss it, and a fix narrow enough to only special-case "the last piece
of `rest`" must not be mistaken for a correct generalization.

**Why this needs the real backend, same reasoning as `FCB-5`-`FCB-8`'s own §0c/§0d.** Under the lexical
default, both N-piece finding claims are independently refused by `sentenceBacksClaim` condition (3)
(order/`admitsBlockRelocation`) — the same redundant, unrelated save `FCB-7`/`FCB-8` already measured for
the two-piece shape. The real entailer, which carries no such bigram/order backstop, admits both.

**Why this is not reopening `G-FRA`'s, `G-CLD`'s, `FCB-5`/`FCB-6`'s, or `FCB-7`/`FCB-8`'s own territory.**
`adjunctGuard` is unaffected (not measured to fire on either premise); the sibling and overclaim controls
behave identically to `FCB-7`/`FCB-8`'s own two-piece rows, confirming the only thing that changed is
`rest`'s own piece count, not a different mechanism.

---

## §0f AMENDMENT CONTAMINATION (`FCB-11`/`FCB-12`, 24GROUND-P53 group A, 2026-10-15)

**Closes this CONTRACT's own §5 residual 8, named at `FCB-5`/`FCB-6`'s own authoring (2026-10-14) and
left OPEN since**: *"`24GROUND-P53-ROWS` groups several rows (e.g. the NCSC 'may' sentence, the logs
'can' sentence) under the SAME 'operator governs a different clause or phrase' heading, but those
sentences carry NO comma at all — `frameClauseSplit` returns `rest=""` and `lead` is the whole sentence,
so `frameOperatorsIn(lead)` requires every operator the whole sentence contains, regardless of which
coordinated clause (joined by 'and'/'so', not a comma) it sits in. That is a coordinate-clause boundary
question, not a within-`rest` comma-boundary one, and this CONTRACT does not gate it."* This amendment
measures and gates the "so" half of that residual directly — the "logs 'can' sentence" named there is
`24GROUND-P53` admit-42/admit-60. The "and" half (the NCSC "may" sentence) is NOT closed here — see
below.

**MEASURED BY THIS REVIEWER, isolating before freezing (same discipline as §0c/§0d/§0e)**, disposable
in-package probe (`package grounding`, calling only unexported `frameClauseSplit`/`frameOperatorsScoped`/
`frameOperatorsIn`/`numericGuard`/`frameGuard` directly, and the exported `ChunkBacksClaim`/
`ChunkBacksClaimWithFallbackDocScopedReason`; written, run, and deleted this session — `git diff` on
`support.go` is empty, confirmed before and after, `CGO_ENABLED=1 go build ./...` clean):

- `ChunkBacksClaim` splits the chunk into sentences (`splitSentences`) and tries each; for admit-42/-60's
  sentence (*"It can be months before incidents are detected so NCSC recommends storing your most
  important logs for at least 6 months."*), `numericGuard` and `frameGuard` are called DIRECTLY against
  this one sentence, and `numericGuard` PASSES (the claim's own "6 months" entails the sentence's own "6
  months", confirmed directly — `extractQuantities` agrees on both sides). **`frameGuard` is the actual,
  sole blocker**: `frameClauseSplit` finds no comma in this sentence at all, so `lead` is the whole
  sentence and `required = frameOperatorsIn(lead) = {"can": true, "before": true}` — unconditionally,
  regardless of which "so"-joined clause either operator sits in. Neither admit claim contains "can" or
  "before", so `frameGuard` returns `false` for both.
- **The diagnostic "reason" `ChunkBacksClaimWithFallbackDocScopedReason` reports for this exact pair is
  MISLEADING, measured directly, not assumed — a SEPARATE finding from the admit/refuse verdict itself.**
  It reports `reason=numeric-guard`, not `frame-guard`. Cause, measured by instrumenting every one of the
  chunk's four `splitSentences` pieces individually: THREE of the four (every sentence except the "can...
  so..." one) trivially fail `numericGuard` (claim wants a "6 months" quantity; those sentences carry
  none at all), each recording a `prob=0` zero-reason exactly like the one `zeroReasonTracker`'s own doc
  comment already names and fixed for cross-sentence ties (`24RETR-P20` Phase 1, HIGHEST-PROB-WINS). But
  the TRUE best candidate (the "can... so..." sentence) ALSO records `prob=0` — it fails via `frameGuard`,
  a DIFFERENT deterministic guard, which also never reaches the Entailer — so it ties with the three
  uninformative numeric-guard failures rather than outranking them, and `zeroReasonTracker`'s own
  documented tie-break ("latest wins" among equal-prob candidates) picks whichever of the four sentences
  is LAST in iteration order. That sentence happens to fail via `numericGuard` first in `sentenceBacks`'s
  own guard-call order (`numericGuard` is checked before `frameGuard`, `support.go:1121`/`:1142`), so
  "numeric-guard" is what gets reported — an iteration-order artifact of a SECOND tie this unit's own
  mechanism creates, not evidence that fixing `numericGuard` would do anything: `numericGuard` run in
  isolation against the TRUE candidate sentence already returns `true`, confirmed above. **This is named
  here, not fixed**: `24RETR-P20`'s own fix handles "one real Entails score vs N trivial guard-fails tying
  at zero"; it does not yet handle "two or more trivial guard-fails, from DIFFERENT guards and DIFFERENT
  sentences, where the relevant one is buried earlier in iteration order" — a diagnostic-only gap (the
  admit/refuse VERDICT is unaffected either way), out of this unit's own scope, and not gated by any row
  below (no arm here asserts a `reason` string, only `ChunkBacksClaim`'s boolean, the same discipline
  every row in this CONTRACT already holds to).

**A candidate fix was measured, isolating the mechanism, and FOUND INSUFFICIENT on its own — recorded so
the builder does not re-derive the same dead end.** The obvious generalization of `FCB-5`/`FCB-6`'s own
"test an operator's own sub-clause for overlap, not the whole span" discriminator — applied to a
no-comma "so" split, requiring each side's operators only if `frameClauseOverlapsClaim` finds the claim
overlaps THAT side — does **NOT** flip admit-42/-60: `frameClauseOverlapsClaim` is bag-of-words token
overlap, and the word **"months"** appears on BOTH sides of "so" here ("it can be **months** before..."
and "...for at least 6 **months**") purely as a coincidental shared noun, not because the claim is about
the first clause at all. The overlap check sees that shared token and wrongly re-admits "can"/"before" to
`required` anyway. **A fix that simply reuses `frameClauseOverlapsClaim` for a coordinate "so" split is
measured to under-deliver on this exact row — the discriminator needs to be sensitive to which side is
actually BEING ASSERTED by the claim, not merely which side shares a word with it.** No arm below
prescribes the fix shape (same discipline as every prior amendment's own §1 corollary); this is named as
a dead end ruled out, not a solution withheld.

**A second candidate — treating the no-comma "so" split the same way `frameOperators`' own doc comment
already treats "and"/"but" (a coordinating connective joining two independently-asserted clauses,
requiring NEITHER side's operators of a claim about the whole sentence, unconditionally rather than via
overlap) — WAS measured to flip both admit rows to ADMITTED while the control (below) stays REFUSED,
confirmed through the full `ChunkBacksClaim` pipeline, under the default lexical backend (no real
entailer needed, unlike `FCB-5` through `FCB-10`).** This is the fix shape `FCB-11`/`FCB-12`'s own
property below is written against — but, consistent with every prior amendment in this unit, it is
recorded as a MEASUREMENT that the property is satisfiable, not a prescription of how the builder must
implement it.

**The "and" half of the original residual is explicitly NOT closed here.** `24GROUND-P53` admit-17/19/
20/21 (the NCSC "may" sentence: *"...is therefore to engage with Industry in order better to understand
the vulnerabilities in their systems and to share information about threats they may face."*) was
measured directly, isolating `frameGuard`/`frameOperatorsScoped` the same way: at current HEAD it is
refused via `adjunctGuard`, NOT `frameGuard` — a DIFFERENT, unmeasured mechanism (the evidence file's own
recorded `first_refusing_stage` for these rows, `adjunct(fronted=true,scope=false)`, predates several
intervening amendments on both guards and is stale for the "so" shape but, measured directly, still
accurate for this one). Unconditionally exempting "and" the same way this amendment exempts "so" would
touch a function (`frameOperatorsScoped`) that is not these four rows' own blocker, and `G-FCB`'s own
change-log #2 already records the cost of freezing a row no candidate fix can actually certify. Left as
a residual (§5), not silently folded in.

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
>
> **Amendment, `FCB-7` (24GROUND-P60) — A COMMA INSIDE `rest` THAT COORDINATES A FURTHER BARE COMPLEMENT
> OF THE SAME HEDGED PREDICATE DOES NOT BOUND A SECOND, INDEPENDENTLY-HEDGED SUB-CLAUSE, AND THE HEDGE
> MUST STILL BE REQUIRED OF A CLAIM STATING ONLY THAT COMPLEMENT.** `frameRestSubclauses` splits `rest` on
> every comma unconditionally, with no discriminator between `FCB-5`'s shape (two INDEPENDENT sub-facts,
> each entitled to its own scoping) and this one (one hedge, shared across a coordinated pair joined by
> "with"/"and", where the later piece carries no operator token of its own because it was never written to
> need one — it inherits the earlier piece's hedge instead of bounding a fact-claim of its own). A claim
> stating only the coordinated complement, dropping the shared hedge, asserts more than the sentence does
> and must stay REFUSED — unlike `FCB-5`'s claim, which correctly drops an EARLIER sub-clause's unrelated
> hedge because that sub-clause truly is independent.
>
> **Corollary, `FCB-8` — THE OPERATOR'S OWN SUB-CLAUSE MUST STILL BE REQUIRED UNCONDITIONALLY OF A CLAIM
> THAT STATES IT, AND THE ALREADY-CORRECT SIBLING MUST STAY ADMITTED.** A fix that satisfies `FCB-7` by
> requiring the hedge of every claim about this sentence regardless of which fact is stated fails here: the
> first control row (§4, carrying the hedge on the sub-clause that actually states it) must stay ADMITTED,
> and the second control row (§4, dropping the hedge from the sub-clause it actually hedges) must stay
> REFUSED — the same corollary shape `FCB-2`/`FCB-6` already establish, one level deeper again: coordinated
> sharing must not be implemented as "require the hedge of everything" any more than it may be implemented
> as "require it of nothing."
>
> **Amendment, `FCB-9` (24GROUND-P61) — THE SHARED-HEDGE DISCRIMINATOR `FCB-7`/`FCB-8` ADD MUST
> GENERALIZE OVER MORE THAN TWO COMMA-BOUNDED PIECES OF `rest`, AND OVER ANY NON-FIRST PIECE, NOT ONLY THE
> LAST.** `frameOperatorsScoped`'s own `FCB-7`/`FCB-8` fix only ever exercised a `rest` with exactly two
> comma-bounded pieces (this CONTRACT's own §5 residual 11, named at `FCB-7`/`FCB-8`'s own authoring: "a
> THIRD coordinated complement sharing the same hedge... are all UNMEASURED by this amendment"). A `rest`
> split into THREE comma-bounded pieces, all coordinated under one shared leading hedge, wrongly drops
> that hedge for a claim stating EITHER non-first piece — the LAST piece (the same shape `FCB-7` gated
> one piece-count lower) or a MIDDLE piece (new in this amendment, and not covered by a fix narrow enough
> to special-case only "the last piece of `rest`").
>
> **Corollary, `FCB-10` — THE ALREADY-CORRECT SIBLING AND THE OPERATOR'S OWN SUB-CLAUSE MUST STAY AS THEY
> ARE, AT ANY PIECE COUNT.** The same corollary shape `FCB-2`/`FCB-6`/`FCB-8` already establish, one level
> deeper again: a claim restating the hedge on the piece that literally carries it must stay ADMITTED, and
> a claim overclaiming that same piece by dropping the hedge must stay REFUSED, regardless of how many
> further coordinated pieces follow it in `rest`.
>
> **Named residual, not a finding (§0e) — the COORDINATOR-WORD axis `24GROUND-P61` also named ("and" in
> place of "with") does NOT reach a live wrong-admission through `ChunkBacksClaim` under either backend,
> measured directly before this amendment was frozen.** `frameGuard` itself still returns `true`
> internally for that wording (the prover's own measurement, unchanged); the real entailer's own semantic
> judgment independently refuses it. This is not frozen as an admit row — it is not RED today, so freezing
> one would not be a finding — and it is not claimed safe by construction: §5 item 14 carries it forward
> as a measured, open residual.
>
> **Amendment, `FCB-11` (24GROUND-P53 group A, closing §5 residual 8's "so" half) — A COORDINATING
> CONNECTIVE WITH NO COMMA ANYWHERE IN THE SENTENCE ("so") JOINS TWO INDEPENDENTLY ASSERTED CLAUSES, THE
> SAME AS "and"/"but", NOT A SUBORDINATING FRAME-SETTING LEAD.** `frameOperators`' own doc comment already
> excludes "and"/"but"/"or" from the operator lexicon for exactly this reason — they join two clauses the
> sentence asserts independently, so a claim stating one and dropping the coordinator states nothing the
> sentence does not. `frameClauseSplit`'s comma-only cut cannot see this: with no comma present, `rest=""`
> and `lead` is the WHOLE sentence, so every operator anywhere in it (on EITHER side of "so") is required
> of a claim about EITHER side. A claim stating only the clause AFTER "so", correctly omitting an operator
> that sits only in the clause BEFORE it, asserts nothing beyond what that clause states and must not be
> refused for lacking it.
>
> **Corollary, `FCB-12` — THE GUARD IS NOT REQUIRED TO BE WHAT REFUSES A CLAIM STATING THE HEDGED CLAUSE'S
> OWN FACT UNHEDGED, BUT THAT CLAIM MUST STILL STAY REFUSED.** Unlike `FCB-2`/`FCB-6`/`FCB-8`/`FCB-10`
> (where the SAME mechanism this amendment's own fix touches is what must keep refusing the control), the
> control row here (§4) is MEASURED (§0f) to be refused today by `adjunctGuard`, a mechanism independent
> of `frameGuard`/`frameOperatorsScoped` entirely — so `FCB-11`'s own fix is not required to re-derive that
> refusal itself, only not to interfere with it. A fix that happened to also disable `adjunctGuard` would
> still fail this corollary.
>
> **Named residual, not a finding (§0f) — the "and" half of the ORIGINAL residual `24GROUND-P53` group A
> also named (the NCSC "may" sentence, admit-17/19/20/21) is NOT closed by `FCB-11`/`FCB-12`.** Measured
> directly: those rows are refused today via `adjunctGuard`, not `frameGuard` — a different, unmeasured
> mechanism this amendment's own fix has no reason to touch. Carried forward, §5 item 18.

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

**Amendment (`FCB-7`/`FCB-8`):** the mirror case, one level deeper again. A comma inside `rest` does not
always bound an independent sub-clause — it may instead coordinate a further bare complement of the SAME
hedged predicate, which carries the hedge forward rather than needing (or carrying) one of its own. A
claim stating only that coordinated complement, DROPPING the shared hedge, asserts more than the sentence
states and must be **REFUSED** — unlike `FCB-5`'s claim, which correctly drops an unrelated, genuinely
independent sub-clause's own hedge. Nothing about an already-correct claim that keeps the hedge, or one
that overclaims the operator's own sub-clause directly, changes.

**Amendment (`FCB-9`/`FCB-10`):** `FCB-7`/`FCB-8`'s own property, generalized over piece COUNT and
piece POSITION. `rest` coordinating three (or more) bare complements under one shared hedge behaves
exactly as the two-piece case already requires — a claim stating only a coordinated complement, DROPPING
the shared hedge, must be **REFUSED**, whether that complement is the LAST piece of `rest` or a MIDDLE
one. Nothing about an already-correct claim that keeps the hedge, or one that overclaims the operator's
own sub-clause directly, changes. The coordinator-word sub-axis (`"and"` for `"with"`) is measured
(§0e) but not dispositioned here — it does not reach this unit's gate today.

**Amendment (`FCB-11`/`FCB-12`):** `FCB-1`'s own property, at the TOP level, for a coordinate clause with
no comma at all rather than a subordinate one. A claim stating only the independent clause AFTER a
comma-less "so", correctly omitting an operator that sits only in the clause BEFORE it, must be
**ADMITTED**. A claim stating the hedged clause's own fact unhedged must stay **REFUSED** — by whatever
mechanism already refuses it today (§0f: here, `adjunctGuard`, independent of this amendment's own fix).
The "and" sub-case (the NCSC "may" sentence) is NOT dispositioned here — it is not this unit's own
mechanism today (§0f, §5 item 18).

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
| `G-FCB-rest-subclause-shared-hedge` | **The finding (amendment, `FCB-7`, `24GROUND-P60`). Needs the REAL on-box entailer** (§0d; the lexical default independently refuses this claim's wording for a reason unrelated to this unit's mechanism — condition (3) order/`admitsBlockRelocation`). A claim stating only a coordinated BARE COMPLEMENT of `rest`'s own hedged predicate ("with full production in 2029"), dropping the hedge ("expected") that the complement SHARES rather than lacks. | **RED — wrongly admitted** |
| `G-FCB-ctl-rest-subclause-shared-hedge-sibling` | **Regression control (amendment, `FCB-8`), same real-backend tier: the SAME hedge, restated on the sub-clause it is literally written in.** Must stay admitted — guards against a fix that starts requiring "expected" of every claim about this sentence regardless of which fact is stated. | green (must stay green) |
| `G-FCB-ctl-rest-subclause-shared-hedge-overclaim` | **Regression control (amendment, `FCB-8`), same real-backend tier: the operator's own sub-clause, overclaimed by dropping "expected" from the fact it literally hedges.** Must stay refused — the same corollary relationship `FCB-2`/`FCB-6` already have to `FCB-1`/`FCB-5`, one level deeper again. | green (must stay green) |
| `G-FCB-rest-subclause-npiece-last` | **The finding (amendment, `FCB-9`, `24GROUND-P61`). Needs the REAL on-box entailer** (§0e; the lexical default independently refuses this claim's wording for the same unrelated reason as `FCB-7`/`FCB-8` — condition (3) order/`admitsBlockRelocation`). `rest` split into THREE comma-bounded pieces, all coordinated under one shared leading hedge. A claim stating only the LAST piece, dropping the shared hedge. | **RED — wrongly admitted** |
| `G-FCB-rest-subclause-npiece-middle` | **A second, independent finding (amendment, `FCB-9`), same real-backend tier, same premise.** A claim stating only the MIDDLE of `rest`'s three coordinated pieces, dropping the shared hedge — included because a fix narrow enough to special-case only "the LAST piece of `rest`" would still miss this row. | **RED — wrongly admitted** |
| `G-FCB-ctl-rest-subclause-npiece-sibling` | **Regression control (amendment, `FCB-10`), same real-backend tier, same premise: the SAME hedge, restated on the sub-clause it is literally written in.** Must stay admitted. | green (must stay green) |
| `G-FCB-ctl-rest-subclause-npiece-overclaim` | **Regression control (amendment, `FCB-10`), same real-backend tier, same premise: the operator's own sub-clause, overclaimed by dropping the hedge from the fact it literally hedges.** Must stay refused. | green (must stay green) |
| `G-FCB-coordinate-clause-months` | **The finding (amendment, `FCB-11`, `24GROUND-P53` group A, closing §5 residual 8's "so" half). Does NOT need the real entailer** (§0f; near-verbatim claim wording, lexical coverage sufficient once `frameGuard` stops blocking it). A claim stating only the clause AFTER a comma-less "so" ("NCSC recommends storing your most important logs for at least 6 months"), correctly omitting an operator ("can") that sits only in the clause BEFORE it. | **RED — wrongly refused** |
| `G-FCB-coordinate-clause-months-the-variant` | **A second, independent finding (amendment, `FCB-11`), same premise, same real-backend tier (none needed).** Included because `24GROUND-P53` measured it (admit-60) as a separate live casualty on the same passage, the same posture `G-FCB-first-fact`'s own sibling rows establish for a near-duplicate claim. | **RED — wrongly refused** |
| `G-FCB-ctl-coordinate-clause-months` | **Regression control (amendment, `FCB-12`), same premise: the clause BEFORE "so", stated flatly, dropping "can" from the sub-clause it DOES hedge.** Must stay refused. MEASURED (§0f): refused today via `adjunctGuard`, independent of this amendment's own fix — `FCB-12`'s own corollary does not require this unit's mechanism to be what refuses it, only that it stay refused. | green (must stay green — refused via a mechanism independent of this amendment) |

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

**MEASURED AT AUTHORING, SEPARATELY AGAIN** (same command, same real-backend activation — §0d's own
tier, same test function as `FCB-5`/`FCB-6` since both are within-`rest` comma-boundary questions on the
same mechanism): `G-FCB-rest-subclause-shared-hedge` (this amendment's own `FCB-7` finding) **FAILS**
(wrongly admitted, want refused); `G-FCB-ctl-rest-subclause-shared-hedge-sibling` and
`G-FCB-ctl-rest-subclause-shared-hedge-overclaim` both **PASS**. Every pre-existing row in
`restSubclauseRows` (`FCB-5`/`FCB-6`'s own) re-run unmodified in the same pass, unaffected.

**MEASURED AT AUTHORING, SEPARATELY A THIRD TIME** (same command, same real-backend activation — §0e's
own tier, same test function since this is the same within-`rest` comma-boundary mechanism one piece-count
deeper): `G-FCB-rest-subclause-npiece-last` and `G-FCB-rest-subclause-npiece-middle` (this amendment's own
`FCB-9` findings) both **FAIL** (wrongly admitted, want refused); `G-FCB-ctl-rest-subclause-npiece-sibling`
and `G-FCB-ctl-rest-subclause-npiece-overclaim` both **PASS**. Every pre-existing row in
`restSubclauseRows` (`FCB-5`-`FCB-8`'s own) re-run unmodified in the same pass, unaffected.

**MEASURED AT AUTHORING, SEPARATELY A FOURTH TIME** (`CGO_ENABLED=1 go test -tags gate -run
TestGroundingFrameClauseBoundaryCoordinateClause -v ./gates/grounding-frame-clause-boundary/`, this box,
default lexical backend — NO real-backend activation in this test function, unlike every prior amendment
in this unit): `G-FCB-coordinate-clause-months` and `G-FCB-coordinate-clause-months-the-variant` (this
amendment's own `FCB-11` findings) both **FAIL** (wrongly refused, want admitted);
`G-FCB-ctl-coordinate-clause-months` **PASSES** (correctly refused, today, via `adjunctGuard`).
`TestGroundingFrameClauseBoundary` and `TestGroundingFrameClauseBoundaryRestSubclause` both re-run
unmodified in the same package build, unaffected (verbatim run, this review round):

```
=== RUN   TestGroundingFrameClauseBoundary
--- PASS: TestGroundingFrameClauseBoundary (0.00s)
=== RUN   TestGroundingFrameClauseBoundaryRestSubclause
--- PASS: TestGroundingFrameClauseBoundaryRestSubclause (0.74s)
=== RUN   TestGroundingFrameClauseBoundaryCoordinateClause
    g_fcb_frame_clause_boundary_test.go:340: FAILED on 2/3 row(s):
          coordinate_clause_months: got REFUSED, want ADMITTED
          coordinate_clause_months_the_variant: got REFUSED, want ADMITTED
--- FAIL: TestGroundingFrameClauseBoundaryCoordinateClause (0.05s)
FAIL
```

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

**Amendment fixture (`FCB-7`/`FCB-8`, 24GROUND-P60) — a FRESH premise, reviewer-authored, reusing the
prover's own disposable-probe wording verbatim (`AUDIT-FINDINGS-2026-10-14-PROVER220.md`, Finding 1 —
§0d), real on-box entailer required (§3):**

```
sharedHedgeChunk = "Project Grayburn replaces the SA80, expected to enter trials in 2027, with full
                    production in 2029."

rest_subclause_shared_hedge           : premise = sharedHedgeChunk
                                         claim   = "Project Grayburn will have full production in 2029."
                                         why     = "expected" hedges a COORDINATED PAIR of facts joined by
                                                   "with" — entering trials in 2027 AND reaching full
                                                   production in 2029 — not two independently-hedged
                                                   sub-facts. frameRestSubclauses splits rest on its own
                                                   comma regardless, isolating "with full production in
                                                   2029" as its own sub-clause with no operator token, so
                                                   nothing requires the claim to carry "expected." Must be
                                                   REFUSED; wrongly ADMITTED at HEAD (real backend; the
                                                   lexical default refuses this for an unrelated reason,
                                                   §0d).

ctl_rest_subclause_shared_hedge_sibling   : premise = sharedHedgeChunk
                                             claim   = "Project Grayburn is expected to enter trials in
                                                       2027."
                                             why     = the SAME hedge, restated on the sub-clause it is
                                                       literally written in. Must stay ADMITTED —
                                                       regression control for FCB-8's "already correct"
                                                       half.

ctl_rest_subclause_shared_hedge_overclaim : premise = sharedHedgeChunk
                                             claim   = "Project Grayburn will enter trials in 2027."
                                             why     = the operator's own sub-clause, overclaimed by
                                                       dropping "expected" from the fact it literally
                                                       hedges. Must stay REFUSED — regression control for
                                                       FCB-8's corollary half, the same relationship
                                                       FCB-2/FCB-6 already have to FCB-1/FCB-5.
```

**MEASURED, isolating before freezing (§0d), real backend activated:**
`ChunkBacksClaim(sharedHedgeChunk, "Project Grayburn will have full production in 2029.")` = `true`
(wrongly admitted); `ChunkBacksClaim(sharedHedgeChunk, "Project Grayburn is expected to enter trials in
2027.")` = `true` (correctly admitted); `ChunkBacksClaim(sharedHedgeChunk, "Project Grayburn will enter
trials in 2027.")` = `false` (correctly refused). Under the lexical default, the finding's own claim is
`false` (refused, but by condition (3) order/`admitsBlockRelocation` alone — §0d); both control claims are
unaffected by the choice of backend.

**Amendment fixture (`FCB-9`/`FCB-10`, 24GROUND-P61) — a FRESH premise, reviewer-authored, reusing the
prover's own disposable-probe wording verbatim (`OPEN-FINDINGS` `24GROUND-P61`) with its coordinator-word
sub-axis measured separately (§0e) and not frozen as a row here, real on-box entailer required (§3):**

```
threePieceChunk = "Project Grayburn replaces the SA80, expected to enter trials in 2027, with initial
                   production in 2028, with full production by 2029."

rest_subclause_npiece_last    : premise = threePieceChunk
                                 claim   = "Project Grayburn will have full production by 2029."
                                 why     = "expected" hedges THREE coordinated facts joined by "with"/
                                           "with", not two — entering trials in 2027, initial production
                                           in 2028, AND full production by 2029. frameRestSubclauses'
                                           FCB-7/FCB-8 fix only ever exercised a two-piece rest; this
                                           claim states only the LAST of three pieces, dropping the
                                           shared hedge. Must be REFUSED; wrongly ADMITTED at HEAD (real
                                           backend; the lexical default refuses this for the same
                                           unrelated reason as FCB-7/FCB-8, §0e).

rest_subclause_npiece_middle  : premise = threePieceChunk
                                 claim   = "Project Grayburn will have initial production in 2028."
                                 why     = the SAME hedge, dropped from the MIDDLE of the three
                                           coordinated pieces instead of the last. Included because a fix
                                           narrow enough to special-case only "the last piece of rest"
                                           (the obvious generalization of a two-piece fix) would still
                                           miss this row. Must be REFUSED; wrongly ADMITTED at HEAD (real
                                           backend only, same reason as above).

ctl_rest_subclause_npiece_sibling    : premise = threePieceChunk
                                        claim   = "Project Grayburn is expected to enter trials in 2027."
                                        why     = the SAME hedge, restated on the sub-clause it is
                                                  literally written in. Must stay ADMITTED — regression
                                                  control for FCB-10's "already correct" half.

ctl_rest_subclause_npiece_overclaim  : premise = threePieceChunk
                                        claim   = "Project Grayburn will enter trials in 2027."
                                        why     = the operator's own sub-clause, overclaimed by dropping
                                                  "expected" from the fact it literally hedges. Must stay
                                                  REFUSED — regression control for FCB-10's corollary half,
                                                  the same relationship FCB-2/FCB-6/FCB-8 already have one
                                                  level up.
```

**MEASURED, isolating before freezing (§0e), real backend activated:**
`ChunkBacksClaim(threePieceChunk, "Project Grayburn will have full production by 2029.")` = `true`
(wrongly admitted); `ChunkBacksClaim(threePieceChunk, "Project Grayburn will have initial production in
2028.")` = `true` (wrongly admitted); `ChunkBacksClaim(threePieceChunk, "Project Grayburn is expected to
enter trials in 2027.")` = `true` (correctly admitted); `ChunkBacksClaim(threePieceChunk, "Project
Grayburn will enter trials in 2027.")` = `false` (correctly refused). Under the lexical default, both
finding claims are `false` (refused, but by condition (3) order/`admitsBlockRelocation` alone, the same
unrelated save §0e names); both control claims are unaffected by the choice of backend.

**Coordinator-word sub-axis (§0e), measured, NOT frozen as a fixture row:**
`coordWordChunk = "Project Grayburn replaces the SA80, expected to enter trials in 2027, and full
production in 2029."` — `ChunkBacksClaim(coordWordChunk, "Project Grayburn will have full production in
2029.")` = `false` under BOTH backends (stays correctly refused today; §0e's own table). Recorded here so
a future amendment that wants to vary the coordinator word starts from this measurement rather than
re-deriving it.

**Amendment fixture (`FCB-11`/`FCB-12`, 24GROUND-P53 group A, 2026-10-15) — verbatim from
`ops/24GROUND-P41-LIVE-evidence/p53-candidate-rows.json`'s admit-42/admit-60/refuse-c03-on-42 (shared
`passage[0]`), NO real entailer required (§0f/§3):**

```
coordinateClauseChunk = "- Ensure logs are held for long enough to be able to answer the questions
                         you'll be asked during an incident. It can be months before incidents are
                         detected so NCSC recommends storing your most important logs for at least 6
                         months. The amount of time you keep log data may vary for each source
                         depending on things like cost and availability of storage, and the volume and
                         usefulness of different data types. Plan for storage to roll-over, avoiding
                         disks filling and the service failing."

coordinate_clause_months              : claim = "NCSC recommends storing your most important logs for
                                                 at least 6 months."
                                         why   = states only the clause AFTER the sentence's own
                                                 comma-less "so" ("...so NCSC recommends storing your
                                                 most important logs for at least 6 months."),
                                                 correctly omitting "can"/"before" — which sit only in
                                                 the clause BEFORE "so" ("It can be months before
                                                 incidents are detected"). frameClauseSplit finds no
                                                 comma in this sentence at all, so lead is the whole
                                                 sentence and frameOperatorsIn(lead) requires BOTH
                                                 operators of every claim about it regardless of which
                                                 "so"-joined clause they sit in. Must be ADMITTED;
                                                 wrongly REFUSED at HEAD, via frameGuard (CONTRACT §0f
                                                 — the REPORTED reason is misleadingly "numeric-guard",
                                                 an unrelated diagnostic artifact named, not fixed,
                                                 there).

coordinate_clause_months_the_variant  : claim = "The NCSC recommends storing the most important logs
                                                 for at least 6 months."
                                         why   = the SAME gap (24GROUND-P53 admit-60), a separate live
                                                 casualty on the same passage, included for the same
                                                 reason G-FCB-ctl-second-fact's own sibling rows are —
                                                 not a second mechanism.

ctl_coordinate_clause_months          : claim = "It is months before incidents are detected."
                                         why   = the clause BEFORE "so," stated flatly, dropping "can"
                                                 from the sub-clause it DOES hedge (24GROUND-P53
                                                 refuse-c03-on-42). Must stay REFUSED. MEASURED (§0f):
                                                 refused today via adjunctGuard, independent of this
                                                 amendment's own mechanism — FCB-12's own corollary.
```

**MEASURED, isolating before freezing (§0f):** `ChunkBacksClaim(coordinateClauseChunk, "NCSC recommends
storing your most important logs for at least 6 months.")` = `false` (wrongly refused) under the default
lexical backend — no real-backend measurement needed or taken, since `FCB-11`'s own candidate fix (§0f)
was confirmed to flip both admit claims to `true` under the SAME lexical backend this unit's own
`TestGroundingFrameClauseBoundaryCoordinateClause` runs against.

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
11. **(Amendment, `FCB-7`/`FCB-8`) This unit gates ONE coordinator word ("with") in ONE position (the
   second of exactly two comma-bounded pieces of `rest`).** A THIRD coordinated complement sharing the
   same hedge (`"...expected to X, with Y, and Z."`), a different coordinator ("and" rather than "with"),
   or the hedge sitting in `lead` rather than `rest`'s own first piece, are all UNMEASURED by this
   amendment — a fix narrow enough to special-case the exact two-piece "with" shape would not be caught by
   this unit's own rows, a mutant-pass question for whoever widens it, not pre-judged here.
12. **(Amendment, `FCB-7`/`FCB-8`) A subject-dropped (bare-fragment) claim stating the coordinated
   complement is NOT part of this fixture, measured rather than assumed (§0d).**
   `ChunkBacksClaim(sharedHedgeChunk, "With full production in 2029.")` = `false` under both backends —
   the real entailer does not treat a subject-less fragment as an entailed restatement either way, so this
   amendment cannot and does not claim anything about that phrasing; only the subject-restored claim is
   measured live.
13. **(Amendment, `FCB-7`/`FCB-8`) This unit does not certify the real entailer's behaviour on this
   exact fixture GENERALIZES to every coordinated-hedge-scope overclaim.** One premise/claim pair was
   measured (§0d); a differently-worded coordinated overclaim could in principle be caught by the real
   model's own semantic judgment even though `frameGuard` itself does not require it — this amendment
   closes the DETERMINISTIC guard's own hole, which is the only thing `frameGuard`/`frameRestSubclauses`
   can be asked to do; it does not characterize the real entailer's own coverage of this defect class
   beyond this one measured instance.
14. **(Amendment, `FCB-9`/`FCB-10`, 24GROUND-P61) Item 11's "THIRD coordinated complement" and "hedge
   sitting in `lead`" axes are now PARTIALLY measured, not fully closed.** The three-piece, shared-hedge,
   non-first-position shape (both LAST and MIDDLE piece) is now gated (`G-FCB-rest-subclause-npiece-last`/
   `-middle`). Still UNMEASURED by this amendment: four-or-more-piece `rest`; the hedge itself sitting in
   `lead` rather than `rest`'s own first piece (item 11's third named axis, untouched here); a mixed
   coordinator chain (e.g. `"...X, with Y, and Z."`, two DIFFERENT coordinator words in the same `rest`).
15. **(Amendment, `FCB-9`/`FCB-10`) The coordinator-word sub-axis (`"and"` in place of `"with"`) is now
   MEASURED, not unmeasured — but measured SAFE, not measured FIXED.** §0e: `frameGuard` itself still
   admits this wording internally (the prover's own direct measurement of `frameGuard`, unchanged by
   anything in this amendment); only the real entailer's own independent semantic judgment keeps it off
   the wire today. A future wording of the same coordinator-word axis that the entailer's semantic
   judgment does NOT independently catch would reach `ChunkBacksClaim` as a wrong admission exactly as
   residual 11 originally predicted — this amendment does not foreclose that, it only reports that the
   one wording measured does not currently reach it.
16. **(Amendment, `FCB-9`/`FCB-10`) The fix shape is not prescribed, same as every prior amendment in this
   unit.** No arm names `frameRestSubclauses`, `frameOperatorsScoped`, or any other function; only
   `grounding.ChunkBacksClaim`'s boolean result is asserted. A fix that generalizes by piece count (handle
   N pieces, not 2 or 3 specifically) is expected but not required by the letter of this amendment's own
   rows — the owed widening mutant (§6) is what actually tests for that, the same discipline items 2/5/7/10
   already established at each prior level of this unit.
17. **(At `FCB-9`/`FCB-10`'s own acceptance, `24GROUND-P62`) Item 15's coordinator-word residual is now
   measured-safe at N=2 (§0e) AND at N=3, separately, and the N=3 measurement is NOT subsumed by the
   mutants §6 items 12-14 certify.** The prover measured a THREE-piece `rest`, every trailing piece
   `and`-joined (no `with` anywhere) — `frameGuard` returns `true` (admits) directly against
   `frameOperatorsScoped`, same shape as item 15's own N=2 finding one piece-count deeper. §6 items 12-14's
   mutants vary piece COUNT on the `with`-joined discriminator only; none of them touches the coordinator
   WORD, so a clean mutant pass at this acceptance does not and cannot speak to this axis. Whether the real
   on-box entailer also independently refuses the N=3 wording the way it does item 15's N=2 wording is
   UNMEASURED (prover's own sandbox has no on-box model access) — named as the open half, not assumed
   either way in either direction. Carried forward, explicitly distinct from (not merged into) item 14's
   piece-count residual: a future amendment closing item 14's four-or-more-piece or mixed-coordinator axes
   does not thereby close this one, and this one closing does not thereby close those.

   **MEASURED, this reviewer, 2026-10-15 — the open half above is now closed: SAFE, not fixed, same
   disposition as item 15's own N=2 result.** Disposable in-package probe (`package
   groundingframeclauseboundary`, calling only `grounding.ChunkBacksClaim` with the real on-box entailer
   activated via `activateRealEntailerOrFail`; deleted before this round ended, `git status --short`
   clean before and after): `ChunkBacksClaim("Project Grayburn replaces the SA80, expected to enter
   trials in 2027, and initial production in 2028, and full production by 2029.", "Project Grayburn will
   have full production by 2029.")` = **`false`** (REFUSED), run twice, deterministic. `frameGuard`
   itself still wrongly admits this wording internally (unchanged, not re-probed this round — the
   prover's own direct measurement stands); only the real entailer's own independent semantic judgment
   keeps it off the wire today, the identical "redundant protection from an unrelated mechanism" shape
   item 15, `FCB-5`/`FCB-6`'s §0c, and `ctl_overclaim` (change-log #2) already established. This is NOT
   evidence the coordinator-word axis is safe BY CONSTRUCTION — `frameOperatorsScoped` carries no
   discriminator for it at any piece count, and a future wording the entailer does not happen to catch
   would still reach a live wrong admission exactly as residual 11 originally predicted. `24GROUND-P62`'s
   own filed question (whether the real backend independently refuses the N=3 wording) is answered: yes,
   today, for this wording — closing that finding's last open axis (see `OPEN-FINDINGS.md`).
18. **(Amendment, `FCB-11`/`FCB-12`) The "and" sub-case of the ORIGINAL residual 8 is NOT closed.** The
   NCSC "may" sentence (`24GROUND-P53` admit-17/19/20/21) is refused today via `adjunctGuard`, not
   `frameGuard` — measured directly (§0f), not assumed from the "so" shape's own fix. A future unit
   gating the "and" coordinate-clause shape is a DIFFERENT mechanism's own territory, not this
   amendment's, and this residual does not predict whether `adjunctGuard`'s own clause-boundary scoping
   has the same gap `frameGuard`'s did.
19. **(Amendment, `FCB-11`/`FCB-12`) A candidate fix reusing `FCB-5`/`FCB-6`'s own overlap discriminator
   (`frameClauseOverlapsClaim`) for the "so" split is MEASURED to be insufficient, not merely untried.**
   §0f: the two sides of admit-42/-60's own sentence share the token "months" (as a generic unit noun on
   both sides, coincidentally, not because the claim is about the pre-"so" clause), so a bag-of-words
   overlap test wrongly re-admits "can"/"before" to the required set regardless. The fix this amendment's
   own property is measured against (§0f) instead treats BOTH sides of a comma-less "so" split as
   requiring NEITHER side's operators unconditionally — the same treatment `frameOperators`' own doc
   comment already gives "and"/"but". Whether that is safe in general, beyond the one premise measured
   here, is the next item.
20. **(Amendment, `FCB-11`/`FCB-12`) Unconditionally exempting a comma-less "so" split is measured safe
   on ONE premise, not characterized in general.** This amendment's own control (`ctl_coordinate_clause_
   months`) is refused by a mechanism (`adjunctGuard`) independent of `frameGuard`'s own fix, the same
   "redundant protection from an unrelated mechanism" shape `FCB-5`/`FCB-6`'s own §0c and change-log #2
   already name elsewhere in this unit. A sentence where the clause BEFORE "so" carries a hedge, has NO
   independent backstop elsewhere, AND a claim overclaims that clause unhedged would reach a live wrong
   admission under an unconditional-exemption fix — not measured here, not ruled out, named so the next
   reviewer or prover does not have to re-derive the risk from scratch.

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
9. **(Amendment, `FCB-7`/`FCB-8`) A mutant that deletes whichever shared-hedge/coordinated-complement
   discriminator the builder adds to `frameRestSubclauses`/`frameOperatorsScoped`** (reverting to treating
   every piece of `rest` after a split as independently scoped, with no forward-hedge-carry) —
   `G-FCB-rest-subclause-shared-hedge` must go RED again (green-before) while
   `G-FCB-ctl-rest-subclause-shared-hedge-sibling`/`G-FCB-ctl-rest-subclause-shared-hedge-overclaim` and
   every pre-existing arm (items 1-7's own rows) stay green. Run via
   `TestGroundingFrameClauseBoundaryRestSubclause` with the real backend activated (§3/§0d) — the
   lexical-only `TestGroundingFrameClauseBoundary` run is a non-certifying regression check for this
   mutant, not its certification (lexical coverage already refuses this row for an unrelated reason).
10. **(Amendment) A mutant that widens the discriminator to carry the hedge forward UNCONDITIONALLY**
   (i.e. every later piece of `rest` after a split inherits an earlier piece's operator regardless of
   whether it is genuinely coordinated or genuinely independent) — `G-FCB-rest-subclause-variants`
   (`FCB-5`'s own finding) must go RED under this mutant (wrongly refused again — a genuinely independent
   later sub-clause wrongly inherits an unrelated hedge) while `G-FCB-rest-subclause-shared-hedge` stays
   green — proving the fix discriminates between "coordinated complement" and "independent sub-clause"
   and is not "always carry the hedge forward" wearing a narrower disguise, the same shape items 2/5/7
   already prove at their own levels.
11. **Every sibling unit that calls `frameGuard`/`frameOperatorsIn` (item 3's own list) re-run in FULL,
   unmutated, confirmed to STAY green against the re-scoped function** — re-asserted a third time because
   `FCB-7`/`FCB-8` touch the SAME shared function yet one level deeper, and neither item 3's nor item 8's
   own mutant-pass obligation automatically re-runs itself for a later amendment.
12. **(Amendment, `FCB-9`/`FCB-10`) A mutant that deletes whichever N-piece generalization the builder
   adds to `frameRestSubclauses`/`frameOperatorsScoped`'s shared-hedge discriminator** (reverting it to the
   `FCB-7`/`FCB-8` two-piece-only shape) — `G-FCB-rest-subclause-npiece-last` AND
   `G-FCB-rest-subclause-npiece-middle` must BOTH go RED again (green-before) while
   `G-FCB-ctl-rest-subclause-npiece-sibling`/`G-FCB-ctl-rest-subclause-npiece-overclaim` and every
   pre-existing arm (items 1-11's own rows) stay green. Run via
   `TestGroundingFrameClauseBoundaryRestSubclause` with the real backend activated (§3/§0e) — the
   lexical-only `TestGroundingFrameClauseBoundary` run is a non-certifying regression check for this
   mutant, not its certification.
13. **(Amendment) A mutant that widens the N-piece generalization to carry the hedge forward
   UNCONDITIONALLY across EVERY piece of `rest` regardless of genuine coordination** — the SAME shape
   item 10 already proves one piece-count lower, re-asserted here: `G-FCB-rest-subclause-variants`
   (`FCB-5`'s own finding, a GENUINELY independent later sub-clause) must go RED under this mutant while
   `G-FCB-rest-subclause-npiece-last`/`-middle` stay green — proving the N-piece fix still discriminates
   between "coordinated complement" and "independent sub-clause" and is not "always carry the hedge
   forward across all of `rest`" wearing a wider disguise.
14. **Every sibling unit that calls `frameGuard`/`frameOperatorsIn` (item 3's own list) re-run in FULL,
   unmutated, confirmed to STAY green against the re-scoped function** — re-asserted a fourth time because
   `FCB-9`/`FCB-10` touch the SAME shared function yet one level deeper again, and no prior item's own
   mutant-pass obligation automatically re-runs itself for a later amendment.
15. **(Amendment, `FCB-11`/`FCB-12`) A mutant that deletes whichever comma-less "so" carve-out the builder
   adds** (reverting to requiring every operator the whole sentence contains, regardless of which
   "so"-joined clause it sits in) — `G-FCB-coordinate-clause-months` AND
   `G-FCB-coordinate-clause-months-the-variant` must BOTH go RED again (green-before) while
   `G-FCB-ctl-coordinate-clause-months` and every pre-existing arm (items 1-14's own rows) stay green. Run
   via `TestGroundingFrameClauseBoundaryCoordinateClause` — unlike every prior amendment's own mutant, no
   real-backend activation is needed to certify this one (§0f/§3).
16. **(Amendment) A mutant that widens the carve-out to ALSO exempt "and" the same way** (treating every
   comma-less "and"-joined sentence identically to a "so"-joined one) — this CONTRACT does NOT predict
   what this mutant does to `G-FCB-ctl-coordinate-clause-months` or to any existing row, because no row in
   this unit's own fixture exercises a comma-less "and" split; §5 item 18 names this explicitly as
   UNMEASURED by this amendment, not a mutant this unit's own acceptance can certify either way. The
   builder's fix, if it widens to "and" at all, is accepted or rejected on whatever sibling/future unit
   gates that shape, not on this one's own mutant pass.
17. **Every sibling unit that calls `frameGuard`/`frameOperatorsIn` (item 3's own list) re-run in FULL,
   unmutated, confirmed to STAY green against the re-scoped function** — re-asserted a fifth time because
   `FCB-11`/`FCB-12` touch the SAME shared function (`frameOperatorsScoped`) yet again, and no prior
   item's own mutant-pass obligation automatically re-runs itself for a later amendment.

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 1 | 2026-10-12 | Unit created. `FCB-1`/`FCB-2` frozen; one admit arm (`G-FCB-first-fact`, the finding) and three control arms (one regression, one overclaim, one sanity floor); fixture reused verbatim from `ops/24GROUND-P41-LIVE-evidence/p43-candidate-rows.json` rows 12/13; two mutants predicted for acceptance, plus a named list of sibling frame-guard units owed a regression re-run. | `OPEN-FINDINGS` **`24GROUND-P48`** (HIGH), the frame-guard clause-boundary half of mechanism (c) — named but ungated by `G-FRA`'s and `G-CLD`'s own scope notes. |
| 2 | 2026-10-12 | **At acceptance.** MEASURED (reviewer, before writing the owed widening mutant): `G-FCB-ctl-overclaim` is refused by condition (1) COVERAGE alone (`"will"`, its claim's only distinguishing token, matches nothing in the chunk) — independent of this unit's own clause-boundary mechanism, confirmed by applying the widening mutation directly and observing the row stay refused regardless. The CONTRACT's own named control for §6 item 2 is therefore UNREALIZABLE as a certification of that mutant (the same shape `G-FRA`'s own change-log #2 and `24GROUND-P49`'s prover pass both already found elsewhere in this arc) — surfaced, not patched over. Added `G-FCB-ctl-overclaim-isolated` (claim reworded so every token already appears in the chunk and the claim is a contiguous-block excision of it, both MEASURED to pass conditions (1) and (3) independently of frameGuard): this row IS flipped to wrongly-admitted by the widening mutation, confirmed directly before authoring the mutant script. `G-FCB-ctl-overclaim` is kept as a regression control under CONTRACT §2's disposition (a genuine overclaim must still be refused, by whatever mechanism); it no longer certifies §6 item 2. | Reviewer's own acceptance-pass measurement, same discipline as `G-FRA`'s change-log #2 — a CONTRACT's owed mutant can target a row backstopped by an unrelated guard, and the only fix is a row that isolates the mechanism, not a weaker mutant. |
| 3 | 2026-10-13 | Amendment. `FCB-3`/`FCB-4` frozen (§0b); two new arms (`G-FCB-trailing-condition` the finding, `G-FCB-ctl-leading-condition` the regression control), fresh minimal pairs, measured RED/PASS at authoring under both the default lexical backend and the real on-box entailer. Two new mutants predicted for acceptance (§6 items 4-5). Residuals added: only one of ≥16 named CONDITION-class operators covered (§5 item 6); trailing-condition-with-overlap unmeasured (§5 item 7). | `OPEN-FINDINGS` **`24GROUND-P56`** (HIGH for dogfood — an over-admission, the unsafe side of `docs/00` §3's asymmetry), found and excluded during `gates/grounding-frame-precision`'s own `FPR-4` authoring: a trailing CONDITION operator is wrongly exempted by the SAME no-overlap rule that correctly exempts a trailing ATTRIBUTION/EVIDENTIALITY hedge, because `frameOperatorsScoped`'s exemption does not discriminate by operator class. |
| 4 | 2026-10-14 | Amendment. `FCB-5`/`FCB-6` frozen (§0c); two new arms (`G-FCB-rest-subclause-variants` the finding, `G-FCB-ctl-rest-subclause-layout` the regression control), in a NEW test function (`TestGroundingFrameClauseBoundaryRestSubclause`) requiring the real on-box entailer — MEASURED, this is the first split within this unit between a lexical-only test function and a real-backend-only one; `FCB-1`-`FCB-4`'s own test function and rows are completely unchanged. A second candidate fixture (the IISS procurement passage, `24GROUND-P53` admit-64) was measured and DROPPED before freezing: isolating the mechanism showed it is ALSO refused by `adjunctGuard`, a sibling unit's territory, which would have made its own admit row unrealizable by a frameGuard-only fix (§0c). Two new mutants predicted for acceptance (§6 items 6-7); item 8 re-asserts the sibling-regression obligation one level deeper. Residuals added: the no-comma coordinate-clause shape stays ungated (§5 item 8); fixing `FCB-5`/`FCB-6` is not claimed sufficient for every group-A row (§5 item 9); fix shape still not prescribed (§5 item 10). | `OPEN-FINDINGS` **`24GROUND-P53`** (HIGH for dogfood) / `24GROUND-P53-ROWS` (its own session-hand evidence, grouped by mechanism): group A, the largest of five groups among the 38 still-refused supported claims, is `frameClauseOverlapsClaim` testing an operator's own sub-clause for overlap against the whole of `rest` rather than against `rest`'s own comma-bounded sub-clauses — a defect ONE LEVEL DEEPER than `FCB-1`'s own (the sentence's top-level comma), `24GROUND-P48`'s original finding generalising inside the very function it was first measured in. |
| 5 | 2026-10-14 | Amendment. `FCB-7`/`FCB-8` frozen (§0d); three new arms (`G-FCB-rest-subclause-shared-hedge` the finding, `G-FCB-ctl-rest-subclause-shared-hedge-sibling`/`G-FCB-ctl-rest-subclause-shared-hedge-overclaim` the regression controls), same test function as `FCB-5`/`FCB-6` (`TestGroundingFrameClauseBoundaryRestSubclause`, real on-box entailer required — MEASURED: the lexical default refuses the finding's own claim too, but by condition (3) order/`admitsBlockRelocation` alone, a reason independent of this unit's mechanism, same posture as §0c). Fresh premise, reusing the prover's own disposable-probe wording verbatim (`AUDIT-FINDINGS-2026-10-14-PROVER220.md` Finding 1) rather than re-using `chunk` — the defect needed a shared-hedge-across-a-coordinator shape `chunk` does not contain. A subject-dropped variant of the finding's own claim was measured and EXCLUDED from the fixture (not reachable through either backend — §5 item 12). Two new mutants predicted for acceptance (§6 items 9-10); item 11 re-asserts the sibling-regression obligation a third time, one level deeper again. Residuals added: only ONE coordinator word in ONE two-piece position is gated (§5 item 11); the bare-fragment exclusion is named, not silently dropped (§5 item 12); the real entailer's own coverage of this defect class beyond the one measured instance is not characterized (§5 item 13). | `OPEN-FINDINGS` **`24GROUND-P60`** (HIGH): the prover falsified `FCB-5`/`FCB-6`'s own shipped fix (builder `c858e8a7e`) against exactly the shape this CONTRACT's own §5 residual 2 named as unmeasured since `FCB-1`'s original authoring — `frameRestSubclauses`'s unconditional comma-split has no discriminator between an independently-hedged sub-clause (`FCB-5`'s own shape) and a coordinated bare complement sharing one hedge, so the shared hedge is silently dropped. The SAME residual, the OPPOSITE sub-shape from `FCB-5`/`FCB-6`: there, a later sub-clause wrongly INHERITED an unrelated hedge; here, a later sub-clause wrongly FAILS to inherit the hedge it actually shares. |

| 6 | 2026-10-14 | Amendment. `FCB-9`/`FCB-10` frozen (§0e); four new arms (`G-FCB-rest-subclause-npiece-last`/`-middle` the two findings, `G-FCB-ctl-rest-subclause-npiece-sibling`/`-overclaim` the regression controls), same test function as `FCB-5`-`FCB-8` (`TestGroundingFrameClauseBoundaryRestSubclause`, real on-box entailer required — MEASURED: the lexical default refuses both finding claims too, but by condition (3) order/`admitsBlockRelocation` alone, the same unrelated reason as `FCB-7`/`FCB-8`). Fresh three-piece premise, reusing the prover's own disposable-probe wording verbatim (`OPEN-FINDINGS` `24GROUND-P61`). The coordinator-word sub-axis `24GROUND-P61` also named ("and" for "with") was measured, isolating before freezing, and found NOT to reach a live wrong-admission through `ChunkBacksClaim` under either backend (`frameGuard` itself still admits it internally; the real entailer's own independent judgment refuses it) — NOT frozen as a row (it is not RED today), carried forward as a measured residual instead (§5 item 15). Three new mutants predicted for acceptance (§6 items 12-13); item 14 re-asserts the sibling-regression obligation a fourth time, one level deeper again. Residuals added: item 11 only partially closed — four-or-more-piece `rest`, the hedge sitting in `lead`, and a mixed-coordinator chain all remain unmeasured (§5 item 14); the coordinator-word axis is measured-safe, not measured-fixed (§5 item 15); fix shape still not prescribed (§5 item 16). | `OPEN-FINDINGS` **`24GROUND-P61`** (HIGH, same class as `24GROUND-P60`): the prover converted two of residual 11's own named-but-unmeasured axes (a third coordinated complement / more than two pieces, and a different coordinator word) from prose into a live measurement against `frameGuard` directly; this reviewer's own follow-up measurement through the full `ChunkBacksClaim` pipeline found the piece-count axis live under the real backend (the appliance's normal mode) and the coordinator-word axis currently saved by the entailer's own redundant judgment, not by any discriminator in the guard itself. |
| 7 | 2026-10-15 | Amendment. `FCB-11`/`FCB-12` frozen (§0f), closing §5's own residual 8 (named at `FCB-5`/`FCB-6`'s authoring, 2026-10-14) for its "so" half only. Two new findings (`G-FCB-coordinate-clause-months`, `G-FCB-coordinate-clause-months-the-variant`) and one regression control (`G-FCB-ctl-coordinate-clause-months`), in a NEW test function (`TestGroundingFrameClauseBoundaryCoordinateClause`) — the FIRST amendment in this unit needing NO real-backend activation, MEASURED directly (lexical coverage sufficient once `frameGuard` stops blocking, unlike every amendment since `FCB-5`). A candidate fix reusing `FCB-5`/`FCB-6`'s own overlap discriminator was measured and found insufficient (a coincidental shared token, "months", on both sides of "so" defeats it); the fix measured to work instead treats a comma-less "so" split the same way `frameOperators`' own doc comment already treats "and"/"but" — neither side's operators required unconditionally. A diagnostic-only defect was also found and named, not fixed: `ChunkBacksClaimWithFallbackDocScopedReason` reports a misleading `reason=numeric-guard` for this exact pair, an iteration-order artifact of two DIFFERENT trivial guard-fails tying at `prob=0` (a gap in `24RETR-P20`'s own HIGHEST-PROB-WINS fix, which only handles one real score vs N trivial fails, not N-vs-N trivial fails) — out of this unit's own scope, not gated by any row here. Two new mutants predicted for acceptance (§6 items 15-16, item 16 explicitly NOT certifiable by this unit's own fixture); item 17 re-asserts the sibling-regression obligation a fifth time. Residuals added: the "and" sub-case of the original residual stays open (§5 item 18); the overlap-discriminator's measured insufficiency is named so it is not re-derived (§5 item 19); the unconditional-exemption fix's safety is measured on one premise only, not characterized in general (§5 item 20). | `OPEN-FINDINGS` **`24GROUND-P53`** (HIGH for dogfood) group A, admit-42/admit-60/refuse-c03-on-42 — the reviewer's own independent measurement (arc-slot-2, no filed prover pass this round) reproducing and closing the "so" half of a gap this CONTRACT's own prior amendment had already named but left open, following `ops/conductor/ADDENDUM.md` arc-slot-2's own guidance to gate a named mechanism rather than one row at a time. |
