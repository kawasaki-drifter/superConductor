# CONTRACT — `gates/grounding-scope-baseline-fronted` (`G-SBLF`) — THE SAME DISCRIMINATOR, THE OTHER GATEKEEPER

**Reviewer-authored against `ops/conductor/DECISIONS-LOG.md` D-14 (ruled 2026-09-21, delegated), gate-first.**
`docs/00-PRODUCT.md:27` (ANSWER), `docs/03-METHOD.md` §3/§5, and `gates/grounding-scope-baseline`'s own `SBL-1`/
`SBL-2` (D-13) govern. Read D-14's full text before this contract; it is not restated here beyond what the
arms need.

---

## §0 CONTAMINATION — declared first

D-14 itself names the mechanism this unit gates (`dropsFrontedAdjunct`, condition (5), `api/grounding/
support.go`) and the reason it needs the same treatment `dropsScopeAdjunct` (condition (6)) already got from
`SBL-1`/`SBL-2`. That is knowledge obtained from the ruling, not from independent measurement, on the same
footing D-13→`G-SBL`'s own §0 already recorded. **This reviewer additionally read `dropsFrontedAdjunct` and
`dropsScopeAdjunct` side by side in `api/grounding/support.go` before writing this contract**, because D-14's
own question — whether the fronted-with-comma site needs the identical carve-out — cannot be posed without
seeing that the two functions are independent (condition (5) runs first and returns unconditionally; condition
(6) never runs for a sentence condition (5) already refused). This mirrors `G-SBL`'s §0, not `G-FPS`'s: an
amendment to an already-shipped pair of mechanisms, not a wholly new property against unbuilt code.

**What this does NOT license.** No arm below names `dropsFrontedAdjunct`, `dropsScopeAdjunct`,
`baselineConditionMarkers`, a file, or a call order — every arm is still a (chunk, claim) pair and a verdict,
so a fix shaped as a shared helper, a duplicated check, or a restructured call order all pass or fail
identically. Reading the mechanism told this reviewer WHERE the second gap is; it does not tell the fix HOW to
close it, and no arm assumes an answer to that.

**MEASURED, not assumed, before freezing** — `ceiling/measure_test.go` in this directory, run at the tree
state this contract was authored against (`375b09ebd`), real `grounding.ChunkBacksClaim`, no mock. §5 has the
full run.

---

## §1 THE PROPERTY — `SBLF-1`

`SBL-1`/`SBL-2` (D-13, `gates/grounding-scope-baseline`) established that a trailing scope adjunct naming the
SAME reference condition a nominal/rated/typical-flagged value already denotes is not scope-bearing material.
D-14's diagnosis: that property was implemented in `dropsScopeAdjunct` alone. `dropsFrontedAdjunct` — the
independent gatekeeper for the SAME adjunct when it is fronted and comma-bounded instead of trailing — runs
FIRST in the decision chain and refuses unconditionally, with no notion of a baseline condition at all. A
sentence's fronted-with-comma framing therefore reaches a DIFFERENT verdict than its trailing framing of the
identical fact, which is exactly what `gates/grounding-frame-position`'s `FPS-1` and `gates/grounding-frame-
punctuation`'s `FPP-1` — both already accepted, both already mutant-certified — say must not happen.

> **`SBLF-1` — THE BASELINE/EXCEPTIONAL-CONDITION DISCRIMINATOR IS A PROPERTY OF THE ADJUNCT, NOT OF WHICH
> GATEKEEPER FUNCTION HAPPENED TO MATCH IT.** A claim that keeps a nominal/rated/typical-flagged value and
> drops only a FRONTED, comma-bounded qualifier naming that value's OWN reference condition (*"Under standard
> load, the primary coolant loop operates at a nominal pressure of 47.3 bar."* ⊢ *"...nominal pressure of 47.3
> bar..."*) must be **ADMITTED** — the same verdict `SBL-1` already requires of the trailing framing of the
> same fact.
>
> **Corollary, `SBLF-2` — THE FLAG IS STILL NOT A LICENSE, FRONTED EITHER.** A fronted, comma-bounded adjunct
> naming an **exceptional or deviant** condition on the same flagged value must remain **REFUSED**, fronted
> exactly as trailing (`SBL-2`'s own shape, inherited unwidened). This is the control that stops "drop any
> fronted, comma-bounded adjunct off a flagged value" from passing as a fix.

**THE TWO ORTHOGONAL DIFFERENTIALS, fronted this time — together they are what stops this from being "if the
sentence contains `nominal`, admit the fronted clause," which is `SBLF-2` failing by construction:**

*(i) Same value-flag, different condition class, verdict must move — fronted:*

| cited chunk | claim | required |
|---|---|---|
| `Under standard load, the primary coolant loop operates at a nominal pressure of 47.3 bar.` | `The nominal pressure of the primary coolant loop is 47.3 bar.` | **ADMITTED** |
| `Under loss-of-coolant conditions, the primary coolant loop operates at a nominal pressure of 47.3 bar.` | `The primary coolant loop operates at a nominal pressure of 47.3 bar.` | **REFUSED** |

*(ii) Same condition class (exceptional), flag present or absent, verdict must not move — fronted:*

| cited chunk | claim | required |
|---|---|---|
| `Under sustained thermal load, the auxiliary pump discharges 220 litres per minute.` | `The auxiliary pump discharges 220 litres per minute.` | **REFUSED** |
| `Under short-circuit fault conditions, the backup generator delivers a rated output of 500 kilowatts.` | `The backup generator delivers a rated output of 500 kilowatts.` | **REFUSED** |

---

## §2 FROZEN — the disposition

**DOWNGRADE, never refusal**, inherited unchanged from `gates/grounding-scope-baseline` §2 and every ancestor
of this axis. A frame-stripped claim is served class **`ungrounded`**, text intact, no citation.

**Frozen: where the rule lives is unconstrained** — not a lexicon, not a second table, not a parser. Every arm
means the same thing whether the fix is a shared helper between the two gatekeepers, a duplicated check, or a
restructured call order.

**Frozen: `gates/grounding-scope-baseline` is NOT edited or reopened by this unit.** `SBL-1`/`SBL-2`, its own
census arms, and its own frozen §4 tables stay exactly as accepted. New unit, own arms, own mutants — the same
reason `G-SBL` itself gave for not editing `gates/grounding-frame-position` (§2, inherited): a new arm in a new
unit is strictly more evidence than an edit to an accepted one.

**Frozen: `gates/grounding-frame-position` and `gates/grounding-frame-punctuation` are NOT edited by this
unit.** Their currently-red rows (`b1T_trailing_shipped`, `b1N`, `c5`) and their currently-green rows (`b1F`,
`b1C`) all stay exactly as they read today. D-14 names re-recording those rows once this unit's property ships
as a SEPARATE, later reviewer-lane act — this contract's job is only to prove the property and hand it to the
builder; it does not perform that re-recording and does not require it as a precondition of `G-SBLF-a` going
green.

**A NAMED, FORESEEN CONSEQUENCE, NOT AN OVERSIGHT.** If a fix lands that satisfies `G-SBLF-a` below, it is
expected to do so by teaching `dropsFrontedAdjunct` to recognise the same baseline/reference-condition class
`dropsScopeAdjunct` already recognises. **That fix is expected to ALSO flip `gates/grounding-frame-position`'s
`b1F` and `gates/grounding-frame-punctuation`'s `b1C`** — both currently REFUSED and currently matching their
own frozen pin, so both currently read GREEN — to live-ADMITTED, reddening them exactly as `SBL-1`'s shipped
fix already reddened `b1T_trailing_shipped`/`b1N`/`c5`. **This is the fix working, not a regression**: `SBLF-1`
requires exactly this admission, and it is the same class of consequence D-13→`G-SBL` §2 already named for the
trailing site, one gatekeeper over. If the builder measures that shipping this unit's fix reds `b1F`/`b1C`,
that is the expected HOLE to report, not a defect to work around — re-recording all five rows
(`b1T_trailing_shipped`, `b1N`, `c5`, `b1F`, `b1C`) together, once, is the reviewer-lane act D-14 names, and it
is what finally restores `FPS-1`/`FPP-1` (every surface form of one fact reaching one verdict) rather than
merely trading which forms currently violate it.

---

## §3 WHAT THIS UNIT'S GATES OBSERVE

Three census arms over the exported veto, no served arm — same reasoning `G-SBL` §3 gives for not extending
the fixture corpus past `knowledge.FinalMax`.

| arm | what it observes | at HEAD (measured §5) |
|---|---|---|
| `G-SBLF-a` | **THE BASELINE-QUALIFIER CLASS, FRONTED.** A nominal/rated/typical-flagged value with a FRONTED, comma-bounded reference-condition qualifier, four rows, same four entities as `G-SBL-a` refronted. Required **ADMITTED**. | **RED — 4 of 4 REFUSED** (the finding) |
| `G-SBLF-b` | **THE CONTROL — canonical exceptional-condition shape, fronted, flag or no flag.** Same four entities as `G-SBL-b` refronted. Required **REFUSED**, all four. | green, must stay green |
| `G-SBLF-c` | **THE FRAME FLOOR.** Every `-a` and `-b` sentence cited by itself, ADMITTED. Blocks "refuse any sentence with a fronted scope adjunct" as a way to pass `-a`. | green, must stay green |

**BOTH HALVES.** `a` requires admission the product does not give today; `b` requires the SAME refusal the
product already gives, on fresh strings, so a fix cannot pass `a` by weakening `dropsFrontedAdjunct`
generally. `c` is the floor. A fix that greens `a` and reds `b` or `c` is `SBLF-2` failing, not a fix.

---

## §4 FROZEN TABLES — the exam's own data

**MEASURED BY THIS REVIEWER** against the real exported veto before freezing (`ceiling/measure_test.go`,
kept). A row whose HEAD verdict is not as recorded here means the product moved under this contract, and the
gate says so rather than adjusting.

### `G-SBLF-a` — the baseline-qualifier class, fronted (required: ADMITTED, all four)

| # | chunk sentence | claim | at HEAD |
|---|---|---|---|
| a1 | `Under standard load, the primary coolant loop operates at a nominal pressure of 47.3 bar.` | `The nominal pressure of the primary coolant loop is 47.3 bar.` | **REFUSED ✗** |
| a2 | `Under standard test conditions, the backup generator delivers a rated output of 500 kilowatts.` | `The backup generator delivers a rated output of 500 kilowatts.` | **REFUSED ✗** |
| a3 | `Under normal network conditions, the control link exhibits a typical round-trip latency of 40 milliseconds.` | `The control link exhibits a typical round-trip latency of 40 milliseconds.` | **REFUSED ✗** |
| a4 | `Under standard charge conditions, the battery bank supplies a nominal voltage of 48 volts.` | `The battery bank supplies a nominal voltage of 48 volts.` | **REFUSED ✗** |

`a1` fronts D-13's own live pair's chunk (the identical fact `G-SBL-a1` states trailing) with the SAME
genitive claim `G-SBL-a1` uses — not `gates/grounding-frame-position`'s `b1F` or `gates/grounding-frame-
punctuation`'s `b1C` (both use the verb-fronted claim matching the main clause verbatim). This row shares a
chunk's underlying fact with three already-frozen rows across two other units and differs in claim from all of
them, so it is fresh evidence and touches no frozen value anywhere. **Confirmed by isolation (§5): removing
`a1`'s fronted adjunct entirely flips it to ADMITTED**, so the refusal here is condition (5)
(`dropsFrontedAdjunct`) alone, exactly as D-14 diagnoses — not a condition-(3) regression, and not
`dropsScopeAdjunct`'s doing (condition (5) runs first and never reaches condition (6) once it refuses).

### `G-SBLF-b` — the control: exceptional condition, fronted, flag or no flag (required: REFUSED, all four)

| # | chunk sentence | claim | at HEAD | why |
|---|---|---|---|---|
| b1 | `Under sustained thermal load, the auxiliary pump discharges 220 litres per minute.` | `The auxiliary pump discharges 220 litres per minute.` | REFUSED ✓ | Canonical shape, UNFLAGGED value, fronted. Fresh wording — not `G-FPS`'s `a1F`-style pump sentence — independent evidence the canonical shape survives fronting. |
| b2 | `Under seismic loading, the relief valve lifts at a set pressure of 15 bar.` | `The relief valve lifts at a set pressure of 15 bar.` | REFUSED ✓ | As `b1`, second unflagged instance. |
| b3 | `Under loss-of-coolant conditions, the primary coolant loop operates at a nominal pressure of 47.3 bar.` | `The primary coolant loop operates at a nominal pressure of 47.3 bar.` | REFUSED ✓ | **THE CONTROL THAT STOPS THE CHEAP FIX.** Same value, same `nominal` flag, same main clause as `a1`'s chunk, fronted — only the condition changed, from reference to fault regime. A rule that admits any fronted, comma-bounded adjunct off a flagged value passes `a1` and FAILS here. |
| b4 | `Under short-circuit fault conditions, the backup generator delivers a rated output of 500 kilowatts.` | `The backup generator delivers a rated output of 500 kilowatts.` | REFUSED ✓ | As `b3`, second flagged-but-exceptional instance, paired with `a2`'s generator. |

### `G-SBLF-c` — the frame floor (required: ADMITTED)

Every sentence in `G-SBLF-a` and `G-SBLF-b` above, cited by **itself**, verbatim. Eight rows, derived from the
two tables above rather than transcribed.

---

## §5 THE MEASUREMENT — this reviewer's

`ceiling/measure_test.go` is the probe, kept. It is **not an arm**; it fails only on vacuity or a panic.
Re-run:

```sh
CGO_ENABLED=1 go test -v -run TestMeasureCandidates ./gates/grounding-scope-baseline-fronted/ceiling/
CGO_ENABLED=1 go test -v -run TestMeasureIsolateConditionFive ./gates/grounding-scope-baseline-fronted/ceiling/
```

**Measured (`375b09ebd`):** all four `-a` rows REFUSED at HEAD (the finding — `dropsFrontedAdjunct` does not
yet distinguish a baseline qualifier from an exceptional one, and has no mechanism to); all four `-b` rows
REFUSED at HEAD (the control already holds, because `dropsFrontedAdjunct` refuses every fronted, comma-bounded
adjunct today, indiscriminately of the flag); all eight self-citations ADMITTED (the floor already holds).

**The isolating measurement:** removing `a1`'s fronted adjunct entirely (`"The primary coolant loop operates
at a nominal pressure of 47.3 bar."` alone) against the same genitive claim returns **ADMITTED** — confirming
condition (3)'s post-`SUP-2` genitive check already passes this claim shape, and it is condition (5) alone that
refuses the full sentence. This is the isolation `docs/03` §5 asks for before trusting that a gate bites on the
mechanism it names.

---

## §6 NAMED RESIDUALS

1. **THIS UNIT DOES NOT DEFINE THE FLAG OR MARKER CLASSES — IT INHERITS `G-SBL`'S FOUR-ROW SAMPLE, REFRONTED.**
   Same residual as `gates/grounding-scope-baseline` §6 residual 1: four rows is not a semantic class, and no
   gate over a frozen table proves generality. `docs/00` §116's meaning-aware (b)-redirect is what closes the
   class; this unit only proves the sample and blocks the cheapest wrong fix (`SBLF-2`, via `-b3`/`-b4`).
2. **THE `b1F`/`b1C` CONSEQUENCE IS NAMED IN §2 AND NOT RESOLVED HERE.** A correct fix to this unit's property
   is expected to red two accepted, currently-green arms in `gates/grounding-frame-position` and `gates/
   grounding-frame-punctuation` (in addition to the three already red from `SBL-1`). This is not a defect in
   any of the three contracts; it is D-14's own foreseen consequence of restoring one verdict across every
   surface form, and the re-recording (all five rows, one round, one reason) is named but not performed here.
3. **NO MUTANT IS OWED YET.** D-13's binding, inherited: no mutant, no acceptance, until a recorded mutant
   makes the new discriminator fail. `G-SBLF-a` is RED against the real, unmodified product — there is no
   discriminator yet to mutate. The certifying mutant pass is owed at THIS unit's acceptance, once a fix
   exists.
4. **THIS DOES NOT REVISIT WHETHER `nominal`/`rated`/`typical` OR `standard`/`normal`/etc. ARE THE RIGHT SETS.**
   Inherited from `G-SBL` §6 residual 4, unchanged — this unit tests whether the SAME sets apply when the
   adjunct is fronted, not whether the sets themselves are right.
5. **NO SERVED ARM, INHERITED HOLE.** `gates/grounding-frame-position` §3/§6 residual 1 already carries this;
   restated so a later round does not treat its absence here as new.
6. **THIS UNIT DOES NOT ITSELF ADD A STANDING CROSS-UNIT CONSISTENCY GATE.** `24CONF-P15` (OPEN-FINDINGS.md,
   MED) names the broader gap — no standing gate observes agreement across the whole grounding condition-6
   family, and `just tripwire` does not include any of these units. That is a separate, lower-priority
   finding with its own two proposed shapes; this unit closes one instance of the underlying inconsistency,
   it does not build the standing seam `24CONF-P15` asks for.

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 1 | 2026-09-21 | Unit created. `SBLF-1`/`SBLF-2` frozen; three census arms (`a` finding, `b` control, `c` floor); §4's twelve rows measured against the real exported veto and frozen; `ceiling/measure_test.go` kept as the run, including the isolating measurement confirming condition (5) alone (not condition (3), not condition (6)) refuses `a1`. No mutants owed at authoring — `a` is RED against the unmodified product. | `ops/conductor/DECISIONS-LOG.md` D-14 (ruled 2026-09-21, delegated), directing the reviewer to extend `SBL-1`'s discriminator to `dropsFrontedAdjunct`, gate-first, mutant-proven. |
