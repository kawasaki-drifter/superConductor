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

---

## §3 WHAT THIS UNIT'S GATES OBSERVE

**Direct calls to `grounding.ChunkBacksClaim`**, the same discipline every sibling unit in this arc
establishes. No arm reads `frameGuard`'s or `frameOperatorsIn`'s internals — only the boolean
`ChunkBacksClaim` returns.

**This unit does NOT need the real entailer backend.** `frameGuard`/`adjunctGuard` are backend-independent
preconditions checked before either Entailer backend is consulted (`24GROUND-P41`'s own hoist structure,
the same reasoning `G-FRA/CONTRACT.md` §3 already gives for why it needed no real-backend arm) — MEASURED
directly: every row below produces the SAME verdict under the default lexical stub as under the real
backend (§0's own measurement was taken under the real backend first; re-measured under the lexical
default, identically, before this CONTRACT was written). Gates run under the lexical default, matching
`G-FRA`'s own posture, not `G-CLD`'s (which needed the real backend for a different reason: an
entailment-recognition gap outside `frameGuard` entirely).

| arm | what it observes | at HEAD |
|---|---|---|
| `G-FCB-first-fact` | **The finding.** A claim stating only the FIRST of the sentence's two comma-joined sub-facts, correctly omitting the hedge ("expected") that qualifies only the SECOND. | RED — refused |
| `G-FCB-ctl-second-fact` | **Regression control: the SECOND sub-fact, correctly carrying the hedge, must stay admitted.** Already correctly admitted — guards against a fix that disables the operator check broadly enough to stop mattering for the fact it is supposed to still guard. | green (must stay green) |
| `G-FCB-ctl-overclaim` | **Control: the SAME claim as the finding, but overclaiming the SECOND sub-fact too** (`"Project Grayburn will be delivered in 2026."`, dropping "expected" from the fact it DOES scope) **must stay refused.** Named at authoring to rule out "disable frameGuard's operator requirement for this sentence" as the fix — **MEASURED AT ACCEPTANCE (change-log #2) to certify nothing for that purpose**: it is independently refused by condition (1) COVERAGE alone (`"will"` has no match anywhere in the chunk), so it stays refused under the owed widening mutant (§6 item 2) whether or not that mutant actually applies. Kept as a regression control (CONTRACT §2's disposition still requires it refused); superseded for §6 item 2's certification by the row below. | green (refused, correctly, today — for a reason independent of this unit) |
| `G-FCB-ctl-overclaim-isolated` | **Control, added at acceptance (change-log #2): the SAME overclaim, reworded so every token the claim carries is already present in the chunk** (`"Project Grayburn is delivered in 2026."` — conditions (1) coverage and (3) order/block-relocation both pass on this wording, MEASURED). **Must stay refused** — only this unit's own clause-boundary scoping stands between it and a wrong admission, so this is the row that actually certifies §6 item 2's owed mutant. | green (refused, correctly, today) |
| `G-FCB-ctl-unrelated` | **Control (sanity floor): an adjacent, unrelated sentence in the same chunk, with no frame operator at all, must stay admitted on its own terms.** Confirms the premise's other sentence is not collaterally affected by whatever this unit's fix touches. | green (must stay green) |
| `G-FCB-trailing-condition` | **The finding (amendment, `FCB-3`, `24GROUND-P56`).** A TRAILING CONDITION operator ("provided") with no token overlap between its own clause and the claim. Must be REFUSED — unlike `G-FCB-first-fact`'s trailing ATTRIBUTION/EVIDENTIALITY hedge, a CONDITION operator conditions the whole preceding clause regardless of overlap. | **RED — wrongly admitted** |
| `G-FCB-ctl-leading-condition` | **Regression control (amendment, `FCB-4`): the SAME condition, fronted.** Already correctly refused via `frameClauseSplit`'s `lead` half, untouched by this amendment — guards against a fix that changes `frameClauseSplit` itself rather than scoping `rest`'s overlap exemption by operator class. | green (must stay green) |

**MEASURED AT AUTHORING** (`CGO_ENABLED=1 go test -tags gate -run TestGroundingFrameClauseBoundary -v
./gates/grounding-frame-clause-boundary/`, this box, default lexical backend AND re-confirmed under the
real on-box entailer, both identical): `G-FCB-first-fact` (already fixed, this unit's own prior
acceptance) **PASSES**; `G-FCB-trailing-condition` (this amendment's own finding) **FAILS** (wrongly
admitted, want refused); every other row, including the new `G-FCB-ctl-leading-condition`, **PASSES**.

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

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 1 | 2026-10-12 | Unit created. `FCB-1`/`FCB-2` frozen; one admit arm (`G-FCB-first-fact`, the finding) and three control arms (one regression, one overclaim, one sanity floor); fixture reused verbatim from `ops/24GROUND-P41-LIVE-evidence/p43-candidate-rows.json` rows 12/13; two mutants predicted for acceptance, plus a named list of sibling frame-guard units owed a regression re-run. | `OPEN-FINDINGS` **`24GROUND-P48`** (HIGH), the frame-guard clause-boundary half of mechanism (c) — named but ungated by `G-FRA`'s and `G-CLD`'s own scope notes. |
| 2 | 2026-10-12 | **At acceptance.** MEASURED (reviewer, before writing the owed widening mutant): `G-FCB-ctl-overclaim` is refused by condition (1) COVERAGE alone (`"will"`, its claim's only distinguishing token, matches nothing in the chunk) — independent of this unit's own clause-boundary mechanism, confirmed by applying the widening mutation directly and observing the row stay refused regardless. The CONTRACT's own named control for §6 item 2 is therefore UNREALIZABLE as a certification of that mutant (the same shape `G-FRA`'s own change-log #2 and `24GROUND-P49`'s prover pass both already found elsewhere in this arc) — surfaced, not patched over. Added `G-FCB-ctl-overclaim-isolated` (claim reworded so every token already appears in the chunk and the claim is a contiguous-block excision of it, both MEASURED to pass conditions (1) and (3) independently of frameGuard): this row IS flipped to wrongly-admitted by the widening mutation, confirmed directly before authoring the mutant script. `G-FCB-ctl-overclaim` is kept as a regression control under CONTRACT §2's disposition (a genuine overclaim must still be refused, by whatever mechanism); it no longer certifies §6 item 2. | Reviewer's own acceptance-pass measurement, same discipline as `G-FRA`'s change-log #2 — a CONTRACT's owed mutant can target a row backstopped by an unrelated guard, and the only fix is a row that isolates the mechanism, not a weaker mutant. |
| 3 | 2026-10-13 | Amendment. `FCB-3`/`FCB-4` frozen (§0b); two new arms (`G-FCB-trailing-condition` the finding, `G-FCB-ctl-leading-condition` the regression control), fresh minimal pairs, measured RED/PASS at authoring under both the default lexical backend and the real on-box entailer. Two new mutants predicted for acceptance (§6 items 4-5). Residuals added: only one of ≥16 named CONDITION-class operators covered (§5 item 6); trailing-condition-with-overlap unmeasured (§5 item 7). | `OPEN-FINDINGS` **`24GROUND-P56`** (HIGH for dogfood — an over-admission, the unsafe side of `docs/00` §3's asymmetry), found and excluded during `gates/grounding-frame-precision`'s own `FPR-4` authoring: a trailing CONDITION operator is wrongly exempted by the SAME no-overlap rule that correctly exempts a trailing ATTRIBUTION/EVIDENTIALITY hedge, because `frameOperatorsScoped`'s exemption does not discriminate by operator class. |
