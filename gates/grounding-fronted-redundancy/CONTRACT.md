# CONTRACT — `gates/grounding-fronted-redundancy` (`G-FRA`) — A FRONTED APPOSITIVE THE SENTENCE ITSELF MAKES REDUNDANT

**Reviewer-authored against `OPEN-FINDINGS` `24GROUND-P48` (HIGH), gate-first, on top of the already-ACCEPTED
`gates/grounding-premise-construction` (`G-PCX`, `24GROUND-P45`).** `docs/00-PRODUCT.md` §2–§3 (the
no-fabrication guarantee) and the standing over-refusal-cost doctrine govern. Read the `24GROUND-P48` row
body in full for the measurement (a live replay, real entailer, against the `G-PCX`-fixed build: 7 of 13
true live claims admitted, 6 still refused, five of them the SAME facts `G-PCX`'s own gate just made
green, in a different phrasing); this contract does not restate it, and it does not attempt the whole row.

**Scope, named here so no later reader has to re-derive it from the fixture.** `24GROUND-P48` names AT LEAST
three distinct defect shapes: (a) the same fact refused when the claim drops a fronted, non-restrictive
appositive the sentence itself makes redundant (the `L22A2`/`variant` rows), (b) a coordinated list's SECOND
disjunct refused where the first is admitted (the `SpecterOS`/`SUSAT` row), (c) typographic non-folding
(U+2011 vs ASCII hyphen) and a frame-guard clause-boundary issue (`Project Grayburn`/`expected`). **This unit
gates (a) only.** (b) and (c) are different, unmeasured-by-this-unit mechanisms and stay OPEN under
`24GROUND-P48` — naming three mechanisms in one CONTRACT and then discovering only one of them is real is
exactly what happened to `G-PCX` at its own `D-32` correction, and this unit is written narrow from the
start rather than repeat that round trip.

---

## §0 CONTAMINATION, DECLARED FIRST

**This reviewer read `api/grounding/support.go`'s `dropsFrontedAdjunct`, `adjunctGuard`, and
`sentenceBacksClaim`'s condition (5) before authoring this file** — the same unavoidable contamination
`G-FPR`/`G-PCX`'s own §0 sections declare for the shared guards. **MEASURED, isolating the mutation and
reverting after, before a single row below was written:** disabling BOTH of `dropsFrontedAdjunct`'s two
call sites (the hoisted `adjunctGuard` copy and `sentenceBacksClaim`'s own redundant copy) is necessary
and sufficient to flip the two admit-rows below from refused to admitted; disabling `dropsScopeAdjunct`
alone, or either `dropsFrontedAdjunct` call site alone while leaving the other active, changes nothing —
this unit's finding is `dropsFrontedAdjunct` and only `dropsFrontedAdjunct`.

**The mechanism.** `dropsFrontedAdjunct`'s own doc comment (`support.go`, immediately above the function)
states its rule plainly: a claim that keeps the sentence's main clause while discarding the WHOLE of a
fronted segment (the material before the first comma) is refused unless the claim retains at least one
content token of that segment. This is right for an epistemic or conditional frame-setter (*"Once
provisioned, X"*, *"Pending certification, X"*) — dropping it changes what is asserted. It is wrong for a
**purely descriptive, non-restrictive appositive NP whose own referent the main clause independently and
redundantly renames** — here, `"A shortened carbine variant,"` fronts `"the L22A2, is used primarily
by…"`: the fronted NP and the main clause's own subject name the SAME entity twice, the first time
descriptively and the second by its model number. A claim that drops the fronted mention entirely but
keeps the main clause's own restatement of the identical referent (`"L22A2 is used primarily by…"` or
`"The L22A2 is used primarily by…"`) asserts exactly what the sentence asserts — it has lost no information,
because the referent survives via the clause's OWN second naming of it, not via anything the fronted
segment alone supplied. `dropsFrontedAdjunct`'s "did the claim keep any content token of the fronted
segment" test cannot see this: it asks whether the fronted segment's OWN vocabulary survived, not whether
the referent it names survives through some OTHER route.

**Why this is not `G-PCX`'s `head`/`headop`/`foot` again.** `head` was `dropsFrontedAdjunct` failing to
recognise a full designation standing in apposition to ITS OWN acronym inside the SAME fronted segment
(`"Sight Unit Small Arms, Trilux (SUSAT)"`) — a within-segment gap, now fixed. This unit's gap is
across-clause: the fronted segment and the main clause's subject are two DIFFERENT spans of the sentence
that happen to name the same thing, and the fronted one is droppable only because the main clause's own
subject already carries the referent forward. `headop` and `foot` are `dropsScopeAdjunct`/
`admitsBlockRelocation` entirely and do not bear on this finding at all (confirmed in §0's own isolation
measurement above — disabling `dropsScopeAdjunct` changes nothing for either control row below either).

---

## §1 THE PROPERTY — `FRA-1`

> **FRA-1 — A CLAIM THAT NAMES THE SENTENCE'S SUBJECT BY A FORM THE SENTENCE ITSELF ALSO USES, INDEPENDENTLY
> OF ITS FRONTED SEGMENT, MUST NOT BE REFUSED MERELY FOR DROPPING THAT FRONTED SEGMENT ENTIRELY.** When a
> sentence fronts a purely descriptive appositive NP and then names the identical referent again in its own
> main clause (by a different surface form — an abbreviation, a model number, a bare noun), a claim that
> states the main clause's fact using the main-clause's own naming of the subject, with no trace of the
> fronted segment's vocabulary, asserts nothing beyond what the sentence asserts. The referent is not lost;
> it was never carried SOLELY by the fronted segment in the first place.
>
> **Corollary, `FRA-2` — THE ADJUNCT GUARD MUST KEEP REFUSING A CLAIM THAT ACTUALLY CHANGES WHAT IS
> ASSERTED, EVEN WHEN IT ALSO DROPS THE FRONTED SEGMENT.** A fix that satisfies the admit-rows below by
> treating EVERY dropped fronted segment as harmless once the claim names the subject by ANY form — rather
> than specifically because the main clause's OWN text already re-names the referent — fails here. The
> control rows (§4) are what a fix of that unconditional shape would wrongly admit: each drops the SAME
> fronted segment but also changes the relation the sentence states (reassigns a predicate, or drops an
> argument the main clause itself asserts), and must stay REFUSED.

**MEASURED BY THIS REVIEWER before authoring (§0), via `grounding.ChunkBacksClaim`, default lexical
backend:** 2 of 2 admit-rows (§4) wrongly REFUSED, both for `dropsFrontedAdjunct`'s gap named above; both
control rows (§4) correctly REFUSED, independent of this mechanism (§0's own isolation measurement: both
stay refused even with `dropsFrontedAdjunct` fully disabled). This reproduces, on the gate's own fixture,
two of the five "same fact, other phrasing" casualties `24GROUND-P48`'s live replay measured against the
real entailer (`ops/24GROUND-P41-LIVE-evidence/P45-after-GPCX-fix.md`) — this unit's rows are the lexical
default's reproduction of a live-measured defect, not a fresh derivation of the live rate, and `frameGuard`/
`adjunctGuard` are backend-independent (hoisted, `24GROUND-P41`), so the same two rows are expected to
reproduce under the real backend too (UNMEASURED by this contract under the real backend specifically; see
§5).

---

## §2 DISPOSITION — none frozen here, by design

Same reasoning as `G-FPR`/`G-PCX/CONTRACT.md` §2: this is not a new way a claim can be wrong, it is an
existing guard, built to stop one way a claim can be wrong, refusing a claim over material the sentence's
own text makes redundant. Whatever disposition the sibling grounding units already require for a GENUINE
dropped fronted frame is untouched; this unit only requires that a claim which independently carries the
fronted segment's own referent forward through the main clause's own text must be **ADMITTED**.

---

## §3 WHAT THIS UNIT'S GATES OBSERVE

**Direct calls to `grounding.ChunkBacksClaim`**, the same discipline `G-FPR`/`G-PCX`/`G-BKP` all already
establish. No arm reads `dropsFrontedAdjunct`'s internals or `adjunctGuard`'s fields — only the boolean
`ChunkBacksClaim` returns. Premise chunk is copied VERBATIM from `ops/24GROUND-P41-LIVE-evidence/
p43-candidate-rows.json` (the SAME chunk `G-PCX`'s own `foot`/`ctl-isolated` rows already use, reused for
the identical drift-guard reason `G-PCX/CONTRACT.md` §4 gives); the two admit claims are copied VERBATIM
from `ops/24GROUND-P41-LIVE-evidence/p41probe.json`'s own recorded generator output (`24COND-GATELIVE-1`'s
"never a hand-built row" discipline, applied here to the claim text as well as the premise).

| arm | what it observes | at HEAD |
|---|---|---|
| `G-FRA-bare` | **`dropsFrontedAdjunct` gap: fronted NP dropped, referent independently renamed.** The claim states the sentence's main-clause fact using the bare model number (`"L22A2"`), with no trace of the fronted `"A shortened carbine variant,"` segment's own vocabulary — refused because the function cannot see that the main clause's own text (`"the L22A2"`) already carries the referent forward. | RED — refused |
| `G-FRA-the-bare` | **The same gap, the definite-article phrasing.** Same mechanism, the generator's other recorded phrasing (`"The L22A2 is used primarily…"`) — included because `24GROUND-P48` measured BOTH as live casualties, not because it is a second mechanism. | RED — refused |
| `G-FRA-ctl-relocated` | **Control: drops the fronted segment too, but reassigns "primarily."** Same premise, drops `"A shortened carbine variant,"` AND relocates "primarily" from the vehicle/helicopter clause to the dog-handlers clause — must stay REFUSED. MEASURED (§0): refused independent of `dropsFrontedAdjunct` (stays refused with that function disabled) — the order/relocation mechanism `G-PCX`'s own `ctl-isolated` exercises is what refuses it, confirming a fix here cannot be "drop the fronted segment and ignore order." | green (refused, correctly, today) |
| `G-FRA-ctl-dropped` | **Control: drops the fronted segment AND the main clause's own supporting argument.** Same premise, drops `"A shortened carbine variant,"` AND drops `"vehicle and helicopter crews … for self-defence"` entirely, keeping only `"L22A2 is used primarily by dog handlers."` — must stay REFUSED (the sentence does not say dog handlers are the primary or sole users). MEASURED (§0): refused independent of `dropsFrontedAdjunct` (stays refused with that function disabled) — confirming a fix here cannot be "any claim naming the subject by its main-clause form is safe to admit regardless of what else it drops." | green (refused, correctly, today) |
| `G-FRA-ctl-no-referent` | **Control, added at acceptance (change-log #2): drops the fronted segment's vocabulary AND the main clause's own renaming — no form of the referent survives anywhere in the claim.** Must stay REFUSED. Unlike the two rows above, this one's refusal DOES route through `dropsFrontedAdjunct`/`mainClauseRenamesLead` — it is the row the acceptance mutant pass added because neither `ctl-relocated` nor `ctl-dropped` can ever distinguish a correctly-bounded carve-out from an unconditionally-admitting one (both are refused by mechanisms §0 already measured as independent of this function). | green (refused, correctly, by the fix's own claimSet check) |

**BOTH HALVES**: `G-FRA-bare`/`G-FRA-the-bare` are where `24GROUND-P48` is live (for this one mechanism);
`G-FRA-ctl-relocated`/`G-FRA-ctl-dropped`/`G-FRA-ctl-no-referent` are what stop a fix from treating "drops
the fronted segment" as sufficient, on its own, for admission — the first two guard against the fix
leaking into territory already covered by OTHER, independent guards (order/relocation, content coverage);
`ctl-no-referent` guards the fix's OWN internal boundary, which is the one neither older control reaches.

**MEASURED AT AUTHORING** (`CGO_ENABLED=1 go test -tags gate -run TestGroundingFrontedRedundancy -v
./gates/grounding-fronted-redundancy/`, this box, default lexical backend): `G-FRA-bare`/`G-FRA-the-bare`
**FAIL, both admit-rows refused**; `G-FRA-ctl-relocated`/`G-FRA-ctl-dropped` **PASS** (correctly refused).

**Why no real-on-box-entailer arm is owed, same reasoning as `G-PCX`'s `head`/`headop`.**
`dropsFrontedAdjunct` is called from `adjunctGuard`, a backend-independent precondition checked before
either Entailer backend is ever consulted (`24GROUND-P41`'s own hoist structure) — so this cannot vary by
backend; a mutant that proved otherwise would be the finding, not a gap in this unit's coverage. This
CONTRACT does NOT claim the live replay's own real-backend measurement is thereby redundant — `24GROUND-P48`
measured the live casualty under the real entailer and this unit reproduces it under the lexical default;
the hoist structure is why those two are expected to agree, not a substitute for having measured the real
backend directly (which `24GROUND-P48`'s own replay already did, independently of this gate).

---

## §4 FIXTURE

**Premise chunk — IDENTICAL to `gates/grounding-premise-construction`'s `foot`/`ctl-isolated` rows,
verbatim from `ops/24GROUND-P41-LIVE-evidence/p43-candidate-rows.json`:**

```
chunk = "| SA80 L85A2, L85A3, L22A2 | United Kingdom | Assault rifle (L85A2/A3) Carbine (L22A2) |
         5.56×45mm NATO | Standard issue assault rifle, known as the SA80. Primarily fitted with either
         SUSAT, ACOG, Elcan SpecterOS 4X or Thermal Viper 2 sights. The Laser Light Module Mk3 and the
         L123 Underslung Grenade Launcher (UGL) can also be attached. [7][27] A shortened carbine variant,
         the L22A2, is used primarily by vehicle and helicopter crews for self-defence and by dog
         handlers. [28] As of February 2025, there was a total inventory of 125,276 SA80 A2 rifles and
         40,144 SA80 A3 rifles across the MOD. [29] |"
```

**Admit rows — the generator's own recorded output, verbatim from `ops/24GROUND-P41-LIVE-evidence/
p41probe.json` (the two `"L22A2 is used primarily…"` / `"The L22A2 is used primarily…"` entries), the exact
two phrasings `24GROUND-P48`'s own live replay measured still refused after the `G-PCX` fix:**

```
bare     : claim = "L22A2 is used primarily by vehicle and helicopter crews for self-defence and by dog
                    handlers."
           why   = dropsFrontedAdjunct refuses because the claim retains NO content token of the fronted
                    segment "A shortened carbine variant," — but the main clause's own subject ("the
                    L22A2") already renames the identical referent, independently of the fronted segment,
                    so nothing the claim needed is actually lost.

the-bare : claim = "The L22A2 is used primarily by vehicle and helicopter crews for self-defence and by
                    dog handlers."
           why   = the same gap, the definite-article phrasing — the generator's other recorded wording
                    for the identical fact (p41probe.json carries both, from different saved answers).
```

**Control (REFUSE) rows:**

```
ctl_relocated : claim = "L22A2 is used by vehicle and helicopter crews for self-defence and primarily by
                         dog handlers."
                why   = drops the fronted segment exactly as the admit rows do, but relocates "primarily"
                        from the vehicle/helicopter clause to the dog-handlers clause, reassigning the
                        predicate. Must stay REFUSED — MEASURED independent of dropsFrontedAdjunct (§0):
                        refused by the order/relocation mechanism even with dropsFrontedAdjunct disabled.

ctl_dropped   : claim = "L22A2 is used primarily by dog handlers."
                why   = drops the fronted segment AND the main clause's own "vehicle and helicopter crews
                        … for self-defence" argument, keeping only the dog-handlers half. The sentence
                        does not say dog handlers are the primary or sole users. Must stay REFUSED —
                        MEASURED independent of dropsFrontedAdjunct (§0): refused even with that function
                        disabled.

ctl_no_referent : claim = "It is used primarily by vehicle and helicopter crews for self-defence and by
                           dog handlers."
                  why   = added at acceptance (change-log #2). Drops the fronted segment's own vocabulary
                          AND the main clause's renaming ("L22A2") — no content token names the referent
                          at all. Must stay REFUSED. This is the row that actually exercises
                          `mainClauseRenamesLead`'s own "did the claim use this renaming" check: MEASURED,
                          with the real (correct) fix in place, `ChunkBacksClaim` = false; with that check's
                          final loop deleted (the carve-out returns true unconditionally once the structural
                          shape matches), `ChunkBacksClaim` flips to true — the SAME over-generalization
                          `bare`/`the-bare` exist to catch, now admitted with no subject named anywhere in
                          the claim. Unlike `ctl_relocated`/`ctl_dropped`, this row's refusal routes THROUGH
                          `dropsFrontedAdjunct`'s own base "did the claim keep any fronted-segment content
                          token" fallback, which only runs when `mainClauseRenamesLead` correctly declines —
                          confirmed by reverting the fix check with `ctl_relocated`/`ctl_dropped`'s own claims
                          unchanged: both still passed (see change-log #2).
```

**No corpus, retrieval or server needed.** `ChunkBacksClaim` takes two strings; `knowledge.MaxLimit`/
`FinalMax` do not apply, for the identical reason `G-FPR §4`/`G-PCX §4` both already state.

---

## §5 NAMED RESIDUALS — surfaced, not buried

1. **This unit gates mechanism (a) of `24GROUND-P48` only** (see the scope note at the top of this file).
   Mechanisms (b) (the coordinated-list second-disjunct refusal, `"SpecterOS Lightweight Day Sights are
   used with SA80."`) and (c) (typographic non-folding of U+2011 vs ASCII hyphen; the frame-guard
   clause-boundary issue on `"Project Grayburn … expected"`) are UNMEASURED by this unit and stay OPEN
   under `24GROUND-P48`. A fix for this unit's two rows does not close that finding.
2. **This unit does not certify that `bare`/`the-bare` exhaust the "fronted NP made redundant by the main
   clause" gap class.** Both rows share one trigger shape: a fronted DESCRIPTIVE appositive NP, no comma
   elsewhere inside it, whose referent the main clause renames by a model number. It does not vary: the
   main clause renaming the referent by a different KIND of form (a pronoun, a different abbreviation), a
   fronted segment containing more than one clause, or a fronted segment that is NOT purely descriptive (a
   genuine temporal/conditional frame that happens to share a word with the main clause). A fix narrow
   enough to green exactly these two rows and no others would be defensible only if the owed mutant (§6)
   cannot tell the difference.
3. **Real-on-box-entailer behaviour for this exact pair is UNMEASURED BY THIS GATE**, though `24GROUND-P48`
   measured the live, real-backend casualty independently (§3). This contract's own fixture runs only
   under the lexical default; the hoist structure is why they are expected to agree, not a substitute for
   re-running this exact fixture against the real backend (a residual this contract names rather than
   closes, same posture `G-PCX §5` item 2 takes for `foot`).
4. **Served-wire half not gated here**, the same residual `G-FPR §5`/`G-PCX §5` both already name: this
   unit is at the `ChunkBacksClaim` level and does not observe whether a fix, once applied, actually
   reaches `/v1/ask`.
5. **`G-PCX`'s own ACCEPTED mechanisms (`dropsScopeAdjunct`'s essential-restriction carve-out,
   `admitsBlockRelocation`'s appositive-reversal and general-relocation checks) are untouched and
   unrelated** — confirmed by this unit's own §0 isolation measurement, not merely asserted.

---

## §6 THE OWED CERTIFYING MUTANT (at acceptance, not now)

No mutant is owed at authoring: `G-FRA-bare`/`G-FRA-the-bare` are already RED against the real, shipped
product (§1, §3, measured by this reviewer), so the finding is reproduced, not hypothesised. At acceptance,
once a fix lands, at minimum the following must be measured:

1. **A mutant that deletes whichever fix the builder adds** to `dropsFrontedAdjunct` — `G-FRA-bare`/
   `G-FRA-the-bare` must go RED again (green-before), while `G-FRA-ctl-relocated`/`G-FRA-ctl-dropped`/
   `G-FRA-ctl-no-referent` stay green.
2. **A mutant that widens the fix to swallow a control row** (e.g. treating ANY claim that drops a fronted
   segment as safe once it names the subject by ANY main-clause form, regardless of whether the rest of
   the claim still matches the sentence) — **MEASURED AT ACCEPTANCE, before this item's own mutant was
   written: against the ORIGINAL two controls (`ctl-relocated`/`ctl-dropped`) this prediction is
   UNREALIZABLE.** Both are refused by mechanisms §0 already measured as independent of
   `dropsFrontedAdjunct` — confirmed again directly: removing `mainClauseRenamesLead`'s final claimSet
   loop entirely (the maximal widening of this carve-out) leaves `G-FRA-ctl-relocated`/`G-FRA-ctl-dropped`
   refused and the gate green. `G-FRA-ctl-no-referent` (added this same acceptance, change-log #2) is the
   row that actually depends on this check — that row, and only that row, must go RED under this mutant,
   while `G-FRA-bare`/`G-FRA-the-bare`/`G-FRA-ctl-relocated`/`G-FRA-ctl-dropped` stay green.
3. **`gates/grounding-premise-construction` re-run in FULL, unmutated, confirmed to STAY green** against
   the widened `dropsFrontedAdjunct` — the same shared-function regression check `D-32` bind 4(b) and
   `G-PCX/CONTRACT.md` §6 item 3 both already use, since `G-PCX`'s own (ACCEPTED) `leadNamesOwnAcronym`
   addition lives in the same function this unit's fix will also touch.

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 1 | 2026-10-12 | Unit created. `FRA-1`/`FRA-2` frozen; four arms (`G-FRA-bare`, `G-FRA-the-bare` the finding; `G-FRA-ctl-relocated`, `G-FRA-ctl-dropped` the controls, same premise chunk as `G-PCX`'s `foot`/`ctl-isolated`, reused verbatim); scope explicitly narrowed to one of `24GROUND-P48`'s named mechanisms; two mutants predicted for acceptance. | `OPEN-FINDINGS` **`24GROUND-P48`** (HIGH). `G-PCX`'s own acceptance (this same day) left mechanism (a) of this finding ungated — a live-measured casualty of the SAME `dropsFrontedAdjunct` function `G-PCX` itself widened, on a shape `G-PCX`'s own fixture never exercised (a dropped fronted NP whose referent the main clause independently renames). |
| 2 | 2026-10-12 | **Acceptance correction (reviewer, mutant pass, this same day).** §6 item 2's predicted widening mutant, run against the ORIGINAL two controls, MEASURED unrealizable: `ctl-relocated`/`ctl-dropped` are refused entirely by mechanisms independent of `dropsFrontedAdjunct` (§0's own isolation measurement already said so for the deletion direction; this pass confirmed the same holds for the widening direction — even an unconditional `return true` inside `mainClauseRenamesLead` leaves the gate green). Added a fifth row, `G-FRA-ctl-no-referent` (claim: `"It is used primarily by…"`, the subject named nowhere) — this row's refusal DOES route through `dropsFrontedAdjunct`'s own fallback, confirmed by direct function-level measurement (correctly refused with the real fix; flips to wrongly admitted with the claimSet-usage loop deleted). §3/§4/§6 item 2 updated to key the owed widening mutant to this row instead. | Builder's own REPORT concern 1 ("the no-shared-vocabulary guard may be unreachable by this unit's own fixture") flagged the right CLASS of problem one check over; measuring it found the same unreachability in the claimSet-usage check specifically, and that one row's own controls provide no other mechanism to catch it. `docs/03-METHOD.md` §4's "adding a gate at acceptance is legitimate when the acceptance itself exposed a hole" — this is that case. |
