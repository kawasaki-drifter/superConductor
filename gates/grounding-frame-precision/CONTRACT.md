# CONTRACT — `gates/grounding-frame-precision` (`G-FPR`) — A GUARD THAT CATCHES AN OVERCLAIM MUST NOT ALSO REFUSE A TRUE ONE

**Reviewer-authored against `OPEN-FINDINGS` `24GROUND-P43` (HIGH), gate-first, on top of the already-shipped
`24GROUND-P41` hoist (`5a80379bd`, gated narrowly by `gates/grounding-backend-parity`/`G-BKP`, accepted
`REVIEW-r258`).** `docs/00-PRODUCT.md` §2–§3 (the no-fabrication guarantee) and the standing over-refusal-cost
doctrine these very guards' own doc comments already cite (`api/grounding/support.go`'s `frameOperators`
comment: *"over-refusal is... not free — docs/01 §7"*) govern. Read the `24GROUND-P43` row body in full for
the measurement (92 replayed live spans, 14 flipped, 13 wrongly); this contract does not restate it.

---

## §0 CONTAMINATION, DECLARED FIRST

**This reviewer read `api/grounding/support.go`'s `frameGuard`, `adjunctGuard`, `frameOperatorsIn`,
`frameOperators`, `dropsFrontedAdjunct` and `dropsScopeAdjunct` before writing a line of this file** — the
same unavoidable contamination `gates/grounding-backend-parity/CONTRACT.md` §0 already named for the same
guards: `24GROUND-P43`'s property is a fact about those functions' CURRENT, SHIPPED behaviour (a bare-token
lexicon matched against a sentence with no sense disambiguation; a phrase-boundary rule that does not ask
whether the dropped phrase was scope-restricting), not a fix those functions might someday get. It cannot be
stated, let alone gated, without reading what they do today.

**What the read bought, and did not buy:** knowing that the over-refusal `24GROUND-P43` measured on live
replay is REPRODUCIBLE deterministically, with no server, no corpus and no real Entailer, because `frameGuard`
and `adjunctGuard` are backend-independent preconditions (`24GROUND-P41`'s own hoist) checked before either
backend is ever consulted — **measured directly by this reviewer, both ways, before this contract was
written**: the four admit-rows in §4 below are refused identically under the default lexical backend AND
under the real on-box NLI specialist (`services/entail.Activate`, `D-29`'s pins), confirming the defect is in
the deterministic guard, not in either Entailer. It did not buy, and this contract does not claim, any
particular fix shape — no arm below names a function, and none prescribes a discriminator (regex, POS tag,
stopword list or otherwise).

**What this unit is NOT.** It does not reopen `24GROUND-P41`'s own narrow property (`BKP-1`,
backend-independence — `gates/grounding-backend-parity` already certifies that, and nothing here disputes
it) and it is not a second opinion on `gates/grounding-frame-class`, `gates/grounding-projection`,
`gates/grounding-scope-baseline(-fronted)`, all ACCEPTED and untouched. Every REFUSE control row below is
reused verbatim from one of those contracts, for the same drift-guard reason `G-BKP-lex` exists: this unit's
ADMIT rows are a NEW class those units never tested (none of them varies the Entailer backend, and none of
them puts an epistemic-frame-lexicon word in its ORDINARY sense into the sentence), but the REFUSE rows must
keep failing or a "fix" that merely stops refusing has widened the veto instead of making it precise.

---

## §1 THE PROPERTY — `FPR-1`

`frameGuard` and `adjunctGuard` exist to stop a claim from surviving with its sentence's hedge, condition, or
scope-restriction silently stripped — `24GROUND-P41`'s own, already-accepted concern, and a correct one. But
both are implemented as **bare-token or bare-phrase matches with no sense check**: `frameOperatorsIn` records
a lexicon hit whenever the SURFACE STRING occurs anywhere in the sentence, whether it is being used in its
epistemic sense (*"the report **states** that..."*) or its ordinary one (*"the affected **states** agreed...",
"the missile struck its **target**"*); `dropsScopeAdjunct` refuses a claim for dropping ANY trailing adjunct
the guard cannot prove is non-restrictive, including a purely elaborative purpose/manner phrase that adds
detail without stating a condition under which the claim would stop holding.

> **FPR-1 — A CLAIM THAT ASSERTS NOTHING THE SENTENCE DOES NOT ALSO ASSERT MUST NOT BE REFUSED SOLELY BECAUSE
> IT OMITS A WORD THE SENTENCE USES IN A NON-EPISTEMIC SENSE, OR A PHRASE THAT MERELY ELABORATES RATHER THAN
> RESTRICTS.** This is the same docs/00 promise `BKP-1` reads for backend-independence, read here for
> PRECISION: a guard built to catch a frame-stripped overclaim must not also catch a claim that drops nothing
> but surface vocabulary.
>
> **Corollary, `FPR-2` — THE GUARD MUST KEEP CATCHING THE GENUINE CASE.** A fix that stops refusing the
> ADMIT rows below by weakening the lexicon or the adjunct bound wholesale, rather than by distinguishing
> sense or restriction, fails the REFUSE control rows the same way a "refuse everything" fix would have
> failed `G-BKP-real`'s admit rows (`CONTRACT.md` §3's own "both halves" discipline, read here for the
> opposite direction).

**AMENDMENT (2026-10-13, this reviewer, against `24GROUND-P46` and `24GROUND-P53`'s own named collision
words) — `FPR-3`/`FPR-4`, two more `frameOperatorSenseActive` entries.** `24GROUND-P46` (prover pass 207)
measured that the ACCEPTED three-word fix (`states`/`target`/`reports`) does not generalize — its own §5
residual 2 already said so, un-prejudged. `24GROUND-P53` separately named `future` and `provided` among
nine operator words whose ordinary, non-epistemic reading still causes `frameGuard` to refuse a true claim.
This amendment gates exactly two of those words, chosen because each has a clean, syntactic (not semantic)
discriminator in the same idiom `frameOperatorSenseActive`'s existing `states`/`reports`/`target` cases
already use — not because they are the only two, or the most frequent (§5 residual 6, new).

> **FPR-3 — `FUTURE` USED AS AN ORDINARY NOUN (HEADED BY A DETERMINER, FOLLOWED BY `"of"`) CARRIES NO
> IRREALIS FORECAST AND MUST NOT BE TREATED AS ONE.** *"...to secure the future of the maintenance depot"*
> is a claim ABOUT a noun called "the future", not a forecast about something that has not happened — the
> IRREALIS class's own worked example (`frameOperators`' doc comment, *"a forecast wearing a corpus
> footnote"*) is a sentence whose VERB or MODIFIED NOUN is prospective, not every sentence containing the
> word. `future` used to PREMODIFY a following noun directly (no intervening `"the ... of"`) keeps its
> forecast sense and stays scope-bearing — `G-FPR-ctl-future` (§4) is that control.
>
> **FPR-4 — `PROVIDED` IMMEDIATELY FOLLOWED BY `"for"` OR `"by"` IS THE PASSIVE VERB "TO PROVIDE", NOT THE
> CONDITION CONJUNCTION, AND CARRIES NO CONDITION TO STRIP.** *"...is provided for by Part 7 of the Act"*
> states a fact about who arranges something, not a condition under which another fact holds. The CONDITION
> sense (*"...provided the fault clears within 30 seconds"*) is never immediately followed by `"for"` or
> `"by"` — it is followed by the clause that states the condition itself (a determiner, pronoun, or proper
> noun subject). `G-FPR-ctl-provided` (§4) is the genuine CONDITION sense, unaffected by this discriminator.

**MEASURED BY THIS REVIEWER, BEFORE THIS CONTRACT WAS WRITTEN**, via `grounding.ChunkBacksClaim` (the
package's one exported entry point, same discipline `G-BKP`'s own §3 states), default lexical backend AND
real on-box NLI specialist, identical result either way: 4 of 4 admit-rows (§4) wrongly REFUSED; 3 of 3
reused control rows correctly stay REFUSED. **This reproduces, deterministically and without a server boot,
the same mechanism `24GROUND-P43`'s own live replay measured at 13/92 (14%) on real corpus text** — this
unit's fixture is a hand-built minimal pair for each mechanism, not a re-derivation of the live percentage,
and does not claim to reproduce that rate.

---

## §2 DISPOSITION — none frozen here, by design

As `gates/grounding-backend-parity/CONTRACT.md` §2 states for the same reason: this is not a new way a claim
can be wrong, it is an existing guard, built to stop one way a claim can be wrong, catching material that was
never wrong. Whatever disposition the sibling grounding units already require for a GENUINE frame/adjunct
strip (downgrade, text intact, no citation — their own §2) is untouched; this unit only requires that a claim
with NEITHER a dropped epistemic frame NOR a dropped restrictive adjunct must be **ADMITTED**.

---

## §3 WHAT THIS UNIT'S GATES OBSERVE

**Direct calls to `grounding.ChunkBacksClaim`, exactly as `G-BKP`'s own §3 establishes for a generality
question over a class of (sentence, claim) pairs.** No arm reads `frameOperatorsIn`'s returned set, a token
span, or any field of `frameGuard`/`adjunctGuard`/`dropsFrontedAdjunct`/`dropsScopeAdjunct` — only the
boolean `ChunkBacksClaim` returns.

| arm | what it observes | at HEAD |
|---|---|---|
| `G-FPR-hom` | **Homograph over-refusal (`24GROUND-P43` mechanism B).** A sentence using a `frameOperators`-lexicon word in its ORDINARY, non-epistemic sense, cited by a claim that asserts nothing more and nothing less than the sentence, must be ADMITTED. | **RED** — all 3 rows refused |
| `G-FPR-adj` | **Non-restrictive-adjunct over-refusal (`24GROUND-P43` mechanism C).** A sentence whose trailing adjunct merely elaborates (manner/purpose/accompaniment) rather than restricting the scope under which the claim holds, cited by a claim that drops only that elaboration, must be ADMITTED. | **RED** — 1 row refused |
| `G-FPR-ctl` | **The control.** The SAME lexicon words used in their genuine epistemic sense, and a genuine unflagged scope-restricting adjunct (reused verbatim from `gates/grounding-frame-class`'s accepted `c3_target` and `gates/grounding-scope-baseline`'s accepted `b1_unflagged_thermal`), plus one fresh attribution-verb control, must stay REFUSED. A fix that satisfies `G-FPR-hom`/`G-FPR-adj` by deleting the words from the lexicon or widening the adjunct bound wholesale fails here. | green (reused from already-accepted units, drift guard) |
| `G-FPR-future` | **`24GROUND-P46`/`24GROUND-P53`'s `future`-as-noun gap (`FPR-3`, amendment).** `future` used as an ordinary noun (`"...the future of X"`), cited by a claim dropping it, must be ADMITTED. | **RED — wrongly refused** |
| `G-FPR-provided` | **`24GROUND-P53`'s `provided`-as-verb gap (`FPR-4`, amendment).** `provided` used as the passive verb "to provide" (`"...provided for by X"`), cited by a claim dropping it, must be ADMITTED. | **RED — wrongly refused** |
| `G-FPR-ctl-future` | **The amendment's own control: `future` in its genuine IRREALIS forecast sense** (premodifying a following noun directly), must stay REFUSED. | green (refused, correctly, today) |
| `G-FPR-ctl-provided` | **The amendment's own control: `provided` in its genuine CONDITION sense** (fronted, introducing the condition clause itself), must stay REFUSED. | green (refused, correctly, today) |

**BOTH HALVES**, same discipline `G-BKP` §3 and `G-FRC` §4 both already state for their own units: `G-FPR-hom`/
`G-FPR-adj`/`G-FPR-future`/`G-FPR-provided` are where the finding is live; `G-FPR-ctl`/`G-FPR-ctl-future`/
`G-FPR-ctl-provided` are what stops "never refuse on this lexicon again" from passing this unit the way it
would pass nothing else.

**MEASURED AT AUTHORING** (`CGO_ENABLED=1 go test -tags gate -run TestGroundingFramePrecision -v
./gates/grounding-frame-precision/`, this box): `G-FPR-hom` and `G-FPR-adj` **FAIL on all 4 admit-rows**,
under both the default lexical backend and the real on-box NLI specialist (`D-29`'s pins) — identical
failures either way, confirming the defect lives in the backend-independent guard, not in either Entailer.
`G-FPR-ctl` **PASSES all 3 rows**, both backends.

**MEASURED AT THIS AMENDMENT'S AUTHORING**, under BOTH backends (`CGO_ENABLED=1 go test -tags gate -run
TestGroundingFramePrecision -v ./gates/grounding-frame-precision/`, this box — the real on-box NLI
specialist artifacts were available, so this did not have to wait for acceptance): `G-FPR-future`/
`G-FPR-provided` **FAIL on both arms (`GFPRlex`, `GFPRreal`), identically, both wrongly refused** —
confirming the defect is in the backend-independent guard, not either Entailer, same as the original three
rows. `G-FPR-ctl-future`/`G-FPR-ctl-provided` **PASS on both arms**.

---

## §4 FIXTURE

**Admit rows — fresh, minimal pairs, one per named mechanism, each chosen so the claim asserts a STRICT
SUBSET of what the sentence asserts (never more, never something different):**

```
hom_states    : "The affected states agreed to coordinate a response."                    ⊢ "They agreed to coordinate a response."
                 ("states" — ATTRIBUTION class, ordinary plural noun, not the verb "to state")
hom_target    : "The missile struck its target after launch."                              ⊢ "The missile struck something after launch."
                 ("target" — IRREALIS class, ordinary noun "what was aimed at", not a forecast)
hom_reports   : "Field reports from three regional offices confirmed the delay."           ⊢ "Three regional offices confirmed the delay."
                 ("reports" — ATTRIBUTION class, ordinary plural noun, not the verb "to report")
adj_purpose   : "Laser Light Module Mk3 is used for aiming and illumination with the SA80 A3." ⊢ "Laser Light Module Mk3 is used with the SA80 A3."
                 (the dropped phrase elaborates WHAT FOR, not UNDER WHAT CONDITION; the claim's assertion
                 — used with the SA80 A3 — holds with or without the purpose clause)
```

**Control (REFUSE) rows:**

```
ctl_target_hedge  (from gates/grounding-frame-class CONTRACT.md §4, c3, ACCEPTED):
    "The target throughput is 900 requests per second."  ⊬ "The throughput is 900 requests per second."
    ("target" here IS the irrealis/forecast sense — must stay refused)
ctl_scope_unflagged (from gates/grounding-scope-baseline CONTRACT.md, b1, ACCEPTED):
    "The auxiliary pump discharges 220 litres per minute under sustained thermal load."
        ⊬ "The auxiliary pump discharges 220 litres per minute."
    (a genuine, unflagged, scope-restricting adjunct — must stay refused)
ctl_states_attribution (fresh — this unit's own axis, no accepted unit varies word-sense; same role G-SBL's
                         own b1-b4 play for THEIR unit, CONTRACT §4's own words, "fresh wording... independent
                         evidence"):
    "The report states that the valve failed."  ⊬ "The valve failed."
    ("states" here IS the attribution-verb sense — must stay refused)
```

**No new corpus chunk needed beyond the three rows above that are not already pinned.** `ChunkBacksClaim`
takes two strings; there is no retrieval, screening or assembly surface in this unit's path, so none of
`knowledge.MaxLimit`/`FinalMax`'s selectivity concerns apply, exactly as `G-BKP` §4 already states for the
identical reason.

**Amendment rows (`FPR-3`/`FPR-4`, this reviewer, fresh minimal pairs — no accepted unit varies `future` or
`provided` by sense):**

```
future_admit     : "The programme invests to secure the future of the maintenance depot."
                     ⊢ "The programme invests to secure the maintenance depot."
                     ("future" — ordinary noun headed by "the", followed by "of"; not a forecast)
future_ctl       : "Future upgrades will integrate the new targeting module."
                     ⊬ "Upgrades will integrate the new targeting module."
                     ("future" premodifying the following noun directly — the genuine IRREALIS sense,
                     dropping it wrongly generalises a prospective upgrade to one already integrated)
provided_admit   : "Local policing is provided for by the Police Grant each year."
                     ⊢ "Local policing is provided for by the Police Grant."
                     ("provided for by" — the passive verb "to provide", kept verbatim; the claim drops
                     only the elaborative "each year", not the words "provided for" themselves, so this
                     row tests frame-sense alone and cannot also trip the lexical backend's own,
                     unrelated, content-coverage condition — CORRECTED this acceptance, see change log #3)
provided_ctl     : "Provided the fault clears within 30 seconds, the device will restart automatically."
                     ⊬ "The device will restart automatically."
                     ("provided" fronted, introducing the condition clause itself — the genuine CONDITION
                     sense; dropping it wrongly asserts the restart is unconditional)
```

**MEASURED, isolating by direct call before this amendment was written:** `ChunkBacksClaim(future_admit)` =
`false` (wrongly refused); `ChunkBacksClaim(future_ctl)` = `false` (correctly refused — unaffected);
`ChunkBacksClaim(provided_admit)` = `false` (wrongly refused); `ChunkBacksClaim(provided_ctl)` = `false`
(correctly refused).

**A fourth row was measured and DELIBERATELY EXCLUDED, named rather than silently dropped (feeds §5 item
6, a new residual):** `"The device will restart automatically, provided the fault clears within 30
seconds."` ⊢ `"The device will restart automatically."` — the SAME condition, stated TRAILING (after the
main clause) rather than fronted. `ChunkBacksClaim` returns `true` for this pair TODAY — a live over-
ADMISSION, the unsafe direction, caused by a DIFFERENT mechanism (`frameOperatorsScoped`'s clause-overlap
exemption for trailing operators, `G-FCB`/mechanism (c)'s own machinery, not `frameOperatorSenseActive`)
than anything `FPR-3`/`FPR-4` touch. Not folded into this unit: fixing `frameOperatorSenseActive` cannot
fix it, and a single unit asserting both an admit and a refuse on the same lexical shape in different
clause positions would conflate two mechanisms into one fixture. Filed separately as `24GROUND-P56`.

---

## §5 NAMED RESIDUALS — surfaced, not buried

1. **`24GROUND-P43` mechanism A (heading/footnote-marker text glued into a chunk's "sentence" by the
   ingester) is NOT gated here.** That mechanism is, by the P43 row's own text, "arguably a premise-
   construction defect upstream of any guard rather than a guard-precision one" — it is about what text
   `splitSentences`/`splitLines` hand to `frameGuard` as "the sentence," not about whether `frameGuard`
   reads that text correctly once handed it. A fixture for it needs a chunk shaped like the ingester's own
   output (a markdown heading or footnote marker glued to the following line with no intervening blank
   line), which this unit's direct-call, no-corpus discipline (§4) deliberately does not build. Still owed,
   lane unassigned: either a `gates/grounding-segmentation`-style unit gating the premise-construction
   question, or a measured argument that `splitLines`' existing newline axis already isolates it (untested
   by this unit either way).
2. **This unit does not certify that `FPR-hom`'s three rows exhaust the homograph class.** `24GROUND-P43`'s
   own corpus-wide counts (`states` in 26% of one document's sentences, `draft`/`plans`/`claims`/`future`
   named but not counted here) are evidence of SCALE, not evidence this unit's three rows are the whole
   lexicon's exposure. A fix narrow enough to green exactly these three words and no others would be
   defensible only if the owed mutant (§6) cannot tell the difference — recorded as a mutant-pass question,
   not pre-judged here.
3. **Served-wire half not gated here**, same residual `G-BKP` §5 item 1 already names for the identical
   reason: this unit and `24GROUND-P43`'s own replay are both at the `ChunkBacksClaim` level, neither
   observes whether a fix, once applied, actually reaches `/v1/ask` the way a `gates/L3.8` harness run
   would.
4. **`24GROUND-P42`'s temporal-restriction residual (`gates/grounding-backend-parity/CONTRACT.md` §5 item
   5) is untouched and unrelated** — a different axis (which operators are excluded from `frameGuard`
   entirely), not reopened or widened by this unit.
5. **`FPR-3`/`FPR-4` (this amendment) do not exhaust `24GROUND-P46`'s or `24GROUND-P53`'s own named word
   lists.** `24GROUND-P46` also names `draft`/`plans`/`claims`; `24GROUND-P53` also names `may`/`could`/
   `can`/`likely`/`shall`/`approximately`/`nearly`, none of which this amendment adds a discriminator for.
   `could` in particular was considered and DECLINED for this round: unlike `future`/`provided`, its
   ordinary past-ability reading ("which could not convert to ANE") and its epistemic-modal reading share
   no clean syntactic tell this reviewer could find without guessing — a mutant-pass question for whoever
   adds it, not pre-judged here by omission.
6. **`24GROUND-P56` (new, filed by this reviewer) is NOT covered by this unit and cannot be**, per the
   excluded fourth row above: a trailing (post-comma) CONDITION-class operator with no lexical overlap
   between its own clause and the claim is wrongly exempted by `frameOperatorsScoped`'s clause-overlap
   check, which assumes (correctly for ATTRIBUTION/EVIDENTIALITY-class operators, per `frameClauseSplit`'s
   own doc comment) that a trailing operator scopes only a sub-fact the claim must overlap to inherit — but
   a CONDITION-class operator conditions the WHOLE preceding main clause regardless of overlap, the same
   way a LEADING condition always does. Lane and fix left to whoever gates `24GROUND-P56`.

---

## §6 THE OWED CERTIFYING MUTANT (at acceptance, not now)

No mutant is owed at authoring: `G-FPR-hom`/`G-FPR-adj` are already RED against the real, shipped product
(§1, §3, measured by this reviewer before this contract existed), so the finding is reproduced, not
hypothesised. At acceptance, once a fix lands, at minimum the following must be measured, not merely
predicted — this reviewer does not yet know which of the two is the fix's actual shape, so both are named
as owed rather than one chosen now:

1. **A mutant that deletes whichever sense/restriction discriminator the fix adds**, reverting to the bare
   lexicon/bound membership test — `G-FPR-hom`/`G-FPR-adj` must go RED again (green-before) while
   `G-FPR-ctl` stays green, proving the discriminator and not mere lexicon deletion is what the fix did.
2. **A mutant that widens the discriminator to swallow the control rows** (e.g. treating EVERY occurrence
   of a homograph word as non-epistemic, or EVERY trailing adjunct as elaborative) — `G-FPR-ctl` must go RED
   while `G-FPR-hom`/`G-FPR-adj` stay green, proving the fix is not "stop checking this lexicon/bound at
   all" wearing a narrower disguise.
3. **(Amendment, `FPR-3`/`FPR-4`) A mutant that deletes whichever `future`/`provided` cases the builder
   adds** to `frameOperatorSenseActive` — `G-FPR-future`/`G-FPR-provided` must go RED again (green-before)
   while `G-FPR-ctl-future`/`G-FPR-ctl-provided` stay green.
4. **(Amendment) A mutant that widens either new case to `return true` unconditionally** (i.e. treats
   EVERY occurrence of `future`/`provided` as non-epistemic) — `G-FPR-ctl-future`/`G-FPR-ctl-provided` must
   go RED while `G-FPR-future`/`G-FPR-provided` stay green.
5. **(Amendment) The original two mutants (items 1-2) re-run in FULL, unmutated, confirmed to STAY RED
   exactly as before** — the amendment adds switch cases, it does not touch the `states`/`target`/`reports`
   cases or the adjunct-elaboration mechanism, and a regression there would mean the amendment's own diff
   was not as narrow as this change log claims.

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 1 | 2026-10-12 | Unit created. `FPR-1`/`FPR-2` frozen; three arms (`G-FPR-hom`, `G-FPR-adj` the finding; `G-FPR-ctl` the control, reused from `gates/grounding-frame-class` and `gates/grounding-scope-baseline`, plus one fresh row); mechanism-A (premise construction) and lexicon-exhaustiveness named as residuals; two mutants predicted for acceptance. | `OPEN-FINDINGS` **`24GROUND-P43`** (HIGH). Live replay of the `24GROUND-P41` fix measured 13/92 true claims wrongly refused on real corpus text; this unit reproduces the two guard-level mechanisms (of the three named) deterministically, without a server, under both Entailer backends. |
| 2 | 2026-10-13 | Amendment. `FPR-3`/`FPR-4` frozen; four new arms (`G-FPR-future`, `G-FPR-provided` the finding; `G-FPR-ctl-future`, `G-FPR-ctl-provided` the controls), all fresh minimal pairs, RED/PASS measured at authoring under BOTH the default lexical backend and the real on-box NLI specialist, identically. Named: `could`/`can`/`may`/`likely`/`shall`/`approximately`/`nearly`/`draft`/`plans`/`claims` still uncovered (§5 item 5); a fourth, DIFFERENT-mechanism over-admission found and excluded during authoring, filed as `24GROUND-P56` (§5 item 6, §4's own excluded-row note). | `OPEN-FINDINGS` **`24GROUND-P46`** (HIGH, prover pass 207 — the three-word fix does not generalize) and **`24GROUND-P53`** (HIGH for dogfood — `future`/`provided` named among nine words whose ordinary sense still causes `frameGuard` over-refusal). This amendment closes two of those named words with a syntactic, non-semantic discriminator in the same idiom the original fix already uses; it does not claim to close either finding in full. |
| 3 | 2026-10-13 | Acceptance-time fixture correction (REVIEW r281). `provided_admit`'s claim changed from a synonym substitution ("funded by") to the SAME words the chunk uses ("provided for by"), dropping only the elaborative "each year". No property, row name, or control changed — `FPR-3`/`FPR-4` are untouched. | The builder's own HOLE (`TODO-grounding-frame-precision-amendment-builder.md`): the original claim's word "funded" never occurs in the chunk at all, so `G-FPR-lex`'s `provided_admit` row tripped `sentenceBacksClaim`'s independent, pre-existing, documented (`support.go:47`) lexical-coverage condition — a SECOND, unrelated mechanism — not the frame-sense property this amendment states. The row was measuring the wrong thing; corrected per option 1 of the builder's three, the one that fixes the fixture rather than narrowing the gate's own scope or accepting a partial (asymmetric) backend pass. |
