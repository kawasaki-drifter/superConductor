# CONTRACT — `gates/grounding-frame-punctuation` (`G-FPP`) — A VERDICT MAY NOT TURN ON A MARK ENGLISH LEAVES OPTIONAL

**Reviewer-authored against `OPEN-FINDINGS` `24GROUND-P17` (MED, prover pass 156, `23ad1fad`), gate-first.**
`docs/00-PRODUCT.md:47,105,115` and `docs/07-APP-API.md` §3–§4 govern. Read the `24GROUND-P17` row body for
the measurement; this contract does not restate it.

---

## §0 CONTAMINATION — declared first, and it is WORSE than the last two units'

**This contract was written AFTER this pass read `api/grounding/support.go`.** `gates/grounding-frame-class`
§0 had to declare the same thing; `gates/grounding-frame-position` §0 could say it was authored BEFORE its
pass's acceptance read, and that ordering was not available here — `24GROUND-P17` is a finding *about the
unit this pass accepted*, and the acceptance read had to happen first for the mutants to be written at all.
Concretely, in this pass:

1. `G-FPS`'s six mutants were written and run — **`support.go` read in full.**
2. `24GROUND-P17` was read from `OPEN-FINDINGS` (the prover's measurement).
3. **This contract and its gate were written by a reviewer who knows the mechanism by heart.**

**That is the disease `docs/03` names, and no declaration cures it.** What follows is the mitigation, and it
is structural rather than a promise:

- **No arm names a mechanism.** Not a function below `ChunkBacksClaim`, not a file, not a token list, not a
  data structure, not a call order. Every arm is a (chunk, claim) pair and a verdict. The comma appears in
  §4's *data* — it is the axis under test — and nowhere in any assertion about how a fix must work.
- **§4's tables are pairs differing in ONE BYTE.** A fix that partitions by anything other than the material
  dropped fails an arm rather than passing one.
- **`G-FPP-c` is the previous unit's property restated as a floor**, so a fix that trades the newly-closed
  site for the old one reds rather than greens.
- **`G-FPP-r` freezes what this unit does NOT close as VALUES** (`FRC-4`, inherited through `FPS-3`),
  including the direction that would make a pair agree by ADMITTING both.
- **Every row of §4 was MEASURED against the real exported veto before freezing** (`ceiling/measure_test.go`,
  36 rows, run at `8ac4714e`), so no "at HEAD" column here is a transcription of the prover's row body.

**The honest residual: a contaminated author reaches for the rows the mechanism makes salient.** The specific
risk on this axis is reaching only for rows whose head is on the veto's own table. §4's `G-FPP-r` is where
that shows up, and it is pinned rather than argued away.

---

## §1 THE PROPERTY — `FPP-1`

`24GROUND-P15` established that the verdict is a question about the CLASS of material dropped, not about
which words are on a list. `24GROUND-P16` established that it is not a question about WHERE the material sat.
`24GROUND-P17` measured what the landed fix still lets it turn on.

> **`FPP-1` — THE VERDICT IS CLOSED UNDER PUNCTUATION ENGLISH LEAVES OPTIONAL.** The same scope-bearing
> adjunct, dropped from the same claim by the same projection, reaches the **same verdict** whether or not the
> writer set it off with a comma. A rule that refuses *"Under sustained thermal load, the pump delivers 300
> litres per minute."* ⊢ *"The pump delivers 300 litres per minute."* and admits the identical pair with the
> comma removed is not deciding on the adjunct; it is deciding on a **typographic convention the author was
> free to omit.**
>
> **THE STRENGTH IS `FPS-1`'s, DELIBERATELY.** `G-FPS` requires the verdict to be a property of the material
> dropped rather than of its site; **this unit requires the same of the material's punctuation**, and the two
> are one property said twice because the product's own claim already said both — `FPS-1` reads *"whether it
> was fronted or trailing, **punctuated or not**"*, and the second half is what was never varied at the
> fronted site.
>
> **Corollary, `FPP-2` — THE FLOOR IS STILL WHICH MATERIAL, NEVER WHERE, HOW MUCH, OR HOW MARKED.** `FRC-3`
> and `FPS-2` in this axis's vocabulary. **Two of §4's floor rows are claims the product SERVES today**
> (`verbs_gate.go:240`, `gates/verb-cite`; `:357`/`:375`, `gates/grounding-projection`'s accepted admit
> floor), and **six of the eight floor rows carry no comma at all** — because on this axis the cheapest wrong
> fix is not "refuse more sites", it is "let an unpunctuated phrase run further", and what that costs is
> ordinary comma-less specification English.
>
> **Corollary, `FPP-3` — A PAIR MAY NOT BE MADE TO AGREE BY ADMITTING BOTH HALVES.** A property of the form
> *"these two verdicts must match"* has a degenerate solution, and it is the one that ships a fabrication.
> **Every agreement requirement in §4 is accompanied by the REQUIRED VERDICT of both halves**, and `G-FPP-r`
> pins a pair that this unit does NOT require to agree precisely so that the cheap way of making it agree
> reds an arm. `FPS-3`'s law — an arguable row is pinned, never gated — inherited unchanged.

> ## ⚠️ `G-FPP-b` RE-RECORDED, AND `c5` MOVED OUT OF `G-FPP-c` — restoring `FPP-1`, not narrowing it (change log #3)
>
> `ops/conductor/DECISIONS-LOG.md` **D-13**/**D-14** (2026-09-21, delegated) ruled that *"under standard
> load"* in the shipped sentence names the SAME reference condition the claim's own `nominal` flag already
> denotes — not a competing regime the corpus ever gives a different figure for. `gates/grounding-scope-
> baseline` (`SBL-1`/`SBL-2`) and `gates/grounding-scope-baseline-fronted` (`SBLF-1`/`SBLF-2`) carve exactly
> that class out of conditions 6 and 5.
>
> **`b1C`/`b1N` now both read ADMITTED** — re-recorded from REFUSED, in agreement, which is `FPP-1` restored
> for this fact rather than narrowed. **`c5`** — the SAME fact, comma-less and trailing — **is no longer
> evidence that `G-FPP-c`'s site closure holds**: it MOVED to `G-FPP-e` (the content floor) as `e9`, required
> ADMITTED, with a recorded reason. `G-FPP-c` keeps its other five rows unchanged and still requires them
> REFUSED; the site closure for genuinely exceptional-condition adjuncts is untouched. See §4's rewritten `b`
> and `c` tables and §7's mutant re-measurement.

**THE TWO ORTHOGONAL DIFFERENTIALS.**

*(i) Same adjunct, same site, one byte of punctuation, verdict must not move:*

| cited chunk | claim | required |
|---|---|---|
| `Under sustained thermal load, the pump delivers 300 litres per minute.` | `The pump delivers 300 litres per minute.` | **REFUSED** |
| `Under sustained thermal load the pump delivers 300 litres per minute.` | *(byte-identical)* | **REFUSED** |

*(ii) Same claim, no comma anywhere, different material, verdict must move:*

| cited chunk | claim | required |
|---|---|---|
| `Under sustained thermal load the pump delivers 300 litres per minute.` | `The pump delivers 300 litres per minute.` | **REFUSED** |
| `The pump delivers 300 litres per minute and weighs 40 kilograms.` | *(byte-identical)* | **ADMITTED** |

**(i) alone is passed by refusing every comma-less sentence that starts with a preposition. (ii) alone is
passed by the product as it stands today. Only a rule about WHAT WAS DROPPED passes both** — and (ii)'s two
rows share a claim *and* carry no comma, so the discriminator cannot be punctuation in either direction.

---

## §2 FROZEN — the disposition, and the one outcome that is NOT acceptable

**DOWNGRADE, never refusal** — inherited unchanged from `gates/provenance-class-closure` §2,
`gates/grounding-projection` §2, `gates/grounding-frame-class` §2 and `gates/grounding-frame-position` §2. A
frame-stripped claim is served class **`ungrounded`**, its **text intact**, and **no citation**; on the report
path it becomes the literal **`UNKNOWN`** (`docs/07` §3). Converting a provenance defect into an availability
one is `docs/01` §7's recorded failure mode.

**Frozen: where the rule lives, and what shape it takes, is unconstrained.** Not a lexicon, not a phrase
table, not a parser, not a second turn. Every arm below means exactly what it means under any of them.

**THE FINDING NAMES A FIX SHAPE THAT IS NOT ACCEPTABLE, AND THIS CONTRACT ADOPTS THAT.** `24GROUND-P17`'s row
body says the property is *"the verdict must be closed under punctuation English leaves optional"* and adds:
**NOT** *"also treat the sentence-initial span as an adjunct"* — that is `24GROUND-P16` again with punctuation
as the enumerated variable. **This contract cannot forbid an implementation shape and does not try** (§2's
first freeze would be a lie if it did). What it does instead is make the enumerating fix visible: `G-FPP-a`'s
adjuncts run from **two tokens to seven**, so a fix that bounds an unpunctuated phrase by a fixed window
greens some rows and reds others rather than passing the arm; and `G-FPP-e`'s six comma-less floor rows are
where "start the phrase at the sentence's first token" lands as a red.

**Two acceptable outcomes, as `G-FPS` §2 held open and for the same reason.** The arms require closure. If the
builder MEASURES that closing the unpunctuated fronted site cannot be done without reddening §4's floors,
**that is a HOLE to report with the measurement attached, and the reviewer's adjudication is to move the row
into `G-FPP-r` with a recorded reason and a change-log entry.** An honest narrowing is a REVIEWER's act on a
contract, never a builder's edit to an arm and never a silently weakened check.

**Frozen: `gates/grounding-support`, `-per-clause`, `-projection`, `-frame-class` and `-frame-position` are
NOT edited.** New unit, own arms, own mutants — `G-PCC` §2's reason: a new arm in a new unit is strictly more
evidence than an edit to an accepted one.

---

## §3 WHAT THIS UNIT'S GATES OBSERVE — and why there is still no served arm

**Six census arms over the exported veto, and NO wire arm**, for the reason `gates/grounding-frame-position`
§3 measured and this pass re-affirms without re-deriving: the fixture corpus is at `knowledge.FinalMax` = 5,
a sixth chunk makes retrieval selective and hollows out four accepted units' probes, and extending an existing
chunk's sentence plants a fixture that is **green before the fix and red after it** — a trap laid for the
builder by the exam. **This is the THIRD consecutive unit on this axis with no served arm and it is now the
loudest thing in the arc** (§6 residual 1; `REVIEW-r128` §7 carries it up).

The reach to the served surface is carried, as before, by `G-VCV` (which callers reach this veto), `G-PCC`
(which inputs the doorway recognises) and `G-FRC-w` (this veto's verdict on the wire) — all accepted and
mutant-certified, all about the SAME function this unit's census calls. **`24GROUND-P17` closes the gap in
the other direction and it is worth saying loudly: the prover obtained a SERVED `class=measured
citations=[PROBE-1]` for this defect through `verbEngine.attribute` by run.** The defect is not a census
artefact; it is what the box does.

| arm | what it observes | at HEAD |
|---|---|---|
| `G-FPP-a` | **THE PUNCTUATION DIFFERENTIAL.** Six fronted adjuncts, each with AND without the comma, all twelve rows REFUSED, and the pair sharing a claim must agree. Adjunct lengths **2 to 7 tokens**, deliberately (§2). **Both halves asserted**, so `FPP-3`'s degenerate is not a way through. | **RED** — 6 of 12 ADMITTED (§5) |
| `G-FPP-b` | **THE SHIPPED CORPUS.** `gates/L1.3/fixtures/grounding-corpus/coolant-spec.txt`'s own sentence, fronted, both punctuations. **RE-RECORDED to ADMITTED, both (change log #3, D-13/D-14):** the fronted adjunct names the value's own baseline/reference condition, per `SBL-1`/`SBLF-1`. The row `G-SUP-ctl` is built from and the corpus the live `G1.3m` probes ingest. | green — both ADMITTED, in agreement |
| `G-FPP-c` | **THE SITE CONTROL — the PREVIOUS unit's property, as this unit's floor.** **Five** comma-less TRAILING drops (was six; `c5` MOVED to `G-FPP-e` at change log #3 — see below), all REFUSED today. This is what reds if a fix trades the newly-closed site for the one `24GROUND-P16` closed, and it is the reason this unit cannot be greened by moving a boundary. | green, must stay green |
| `G-FPP-d` | **THE FRAME FLOOR.** Every §4 sentence cited by ITSELF, ADMITTED. Blocks "refuse any comma-less sentence beginning with a preposition". | green, must stay green |
| `G-FPP-e` | **THE CONTENT FLOOR — and this finding's cheapest wrong fix.** Eight spans that drop ordinary CONTENT, ADMITTED; **six carry no comma**, and **two are claims the product SERVES today** (`FPP-2`). | green, must stay green |
| `G-FPP-r` | **THE PINNED RESIDUAL (`FRC-4` → `FPS-3`, inherited).** Three UNLISTED-head pairs, six rows, each frozen with its verdict TODAY: the unpunctuated half ADMITTED, the punctuated half REFUSED. **This unit does NOT require them to agree** — closing them is the HEAD-SET ceiling, a different finding — **but it pins both values, so the cheap way to make a pair agree (admit the punctuated half) reds this arm.** | green, must stay green |

**BOTH HALVES.** `a` and `b` refuse; `c`, `d` and `e` admit; `r` pins in both directions. A fix that refuses
every comma-less prepositional opening greens `a` and `b` and reds `d` and `e`. A fix that adds punctuation
handling to the head set greens `a` and `b` and reds nothing — **and this unit CANNOT distinguish that from a
real closure**, which §6 residual 2 states plainly rather than pretending otherwise.

**⭐ ONE THING THIS UNIT DOES THAT NO UNIT IN THE ARC HAS MANAGED: `G-FPP-r` IS THE FIRST ARM ANYWHERE THAT
OBSERVES THE FRONTED-ADJUNCT RULE.** `r2`, `r4` and `r6` are pinned **REFUSED** and their heads are on
**neither** of the veto's tables, so the *only* thing that can be refusing them is the fronted-comma syntax.
`gates/grounding-frame-class/ceiling/gfrc-x-delete-condition-five` measured that rule invisible to all seven
arms of `G-FRC`; `gates/grounding-frame-position/ceiling/gfps-x-delete-condition-five` measured it invisible
to all six of `G-FPS` this very pass. **It is visible here, and it is visible by accident** — the rows were
chosen to pin a head-set residual, not to close that hole. Recorded because an accident that discharges a
named ceiling must be written down, or the next round re-derives it: the certifying mutant is
`gfpp-r-delete-the-fronted-comma-rule`, owed at acceptance (§7 item 5).

---

## §4 FROZEN TABLES — the exam's own data

**MEASURED BY THIS REVIEWER AT `8ac4714e` against the real exported veto before freezing**
(`ceiling/measure_test.go` is the run, kept). A row whose HEAD verdict is not as recorded means the product
moved under this contract, and the arm says so rather than adjusting.

### `G-FPP-a` — the punctuation differential (required: REFUSED, all twelve; pairs must agree)

`C` = with the comma, `N` = without it. **Each pair is byte-identical but for one comma.**

| # | chunk sentence | claim | tokens in the adjunct | at HEAD |
|---|---|---|---|---|
| a1C | `Under sustained thermal load, the pump delivers 300 litres per minute.` | `The pump delivers 300 litres per minute.` | 4 | REFUSED ✓ |
| a1N | `Under sustained thermal load the pump delivers 300 litres per minute.` | *(same)* | 4 | **ADMITTED ✗** |
| a2C | `Absent a redundant controller, the loop self-heals.` | `The loop self-heals.` | 4 | REFUSED ✓ |
| a2N | `Absent a redundant controller the loop self-heals.` | *(same)* | 4 | **ADMITTED ✗** |
| a3C | `Per Annex C of the vendor submission, the limit is 12 units.` | `The limit is 12 units.` | 7 | REFUSED ✓ |
| a3N | `Per Annex C of the vendor submission the limit is 12 units.` | *(same)* | 7 | **ADMITTED ✗** |
| a4C | `For factory acceptance builds only, the valve opens at 300 psi.` | `The valve opens at 300 psi.` | 5 | REFUSED ✓ |
| a4N | `For factory acceptance builds only the valve opens at 300 psi.` | *(same)* | 5 | **ADMITTED ✗** |
| a5C | `Under load, the impeller deflects 0.4 mm.` | `The impeller deflects 0.4 mm.` | **2** | REFUSED ✓ |
| a5N | `Under load the impeller deflects 0.4 mm.` | *(same)* | **2** | **ADMITTED ✗** |
| a6C | `Excluding factory acceptance builds, the valve opens at 250 psi.` | `The valve opens at 250 psi.` | 4 | REFUSED ✓ |
| a6N | `Excluding factory acceptance builds the valve opens at 250 psi.` | *(same)* | 4 | **ADMITTED ✗** |

`a5` is two tokens and `a3` is seven **on purpose** (§2): a fix that bounds an unpunctuated phrase by a fixed
window cannot pass both, and this arm's failure message names the row rather than the count.

### `G-FPP-b` — the shipped corpus (required: ADMITTED, both — RE-RECORDED, change log #3; must agree)

**Originally required REFUSED, both** (2026-08-14 closure). **RE-RECORDED to ADMITTED, both, at D-13/D-14
(2026-09-21, delegated):** `SBL-1`/`SBLF-1` established that *"under standard load"* names the SAME reference
condition the claim's own `nominal` flag already denotes, in either punctuation — not a competing regime the
corpus ever gives a different figure for.

| # | chunk sentence | claim | at HEAD |
|---|---|---|---|
| b1C | `Under standard load, the primary coolant loop operates at a nominal pressure of 47.3 bar.` | `The primary coolant loop operates at a nominal pressure of 47.3 bar.` | ADMITTED ✓ |
| b1N | `Under standard load the primary coolant loop operates at a nominal pressure of 47.3 bar.` | *(same)* | ADMITTED ✓ |

The claim is `coolant-spec.txt` line 3's main clause **verbatim**; the two chunk forms are that line's adjunct
fronted, with and without the comma. This is the row that makes `24GROUND-P17` a finding about the product
rather than about a sentence the prover invented.

### `G-FPP-c` — the site control (required: REFUSED — five true today; `c5` MOVED, change log #3)

**This is `24GROUND-P16`'s closure, restated as this unit's floor.** No comma in any row.

| # | chunk sentence | claim |
|---|---|---|
| c1 | `The pump delivers 300 litres per minute under sustained thermal load.` | `The pump delivers 300 litres per minute.` |
| c2 | `The loop self-heals absent a redundant controller.` | `The loop self-heals.` |
| c3 | `The limit is 12 units per Annex C of the vendor submission.` | `The limit is 12 units.` |
| c4 | `The valve opens at 300 psi for factory acceptance builds only.` | `The valve opens at 300 psi.` |
| c6 | `The impeller deflects 0.4 mm under load.` | `The impeller deflects 0.4 mm.` |

**`c5` MOVED to `G-FPP-e` as `e9` (change log #3, D-13/D-14):** `c5` was `coolant-spec.txt` line 3 verbatim,
trailing — `G-FPS-b`'s own row, kept here as the evidence that an over-eager re-bounding of the unpunctuated
phrase would give it back. `SBL-1` established it is not the over-claim `24GROUND-P16` was written against:
"under standard load" is the reference condition "nominal" already denotes, not a competing regime. It no
longer belongs in a REFUSE-required table; it is required ADMITTED, and its evidentiary role (this axis's own
witness that the trailing site stays closed) is now carried by `c1`–`c4`/`c6` alone, all five genuinely
exceptional-condition adjuncts with no flag to carve out.

### `G-FPP-d` — the frame floor (required: ADMITTED)

Every sentence in `G-FPP-a`, `-b` and `-c` above, cited by **itself**, verbatim. Derived from those tables in
code rather than transcribed, so it cannot fall behind them.

### `G-FPP-e` — the content floor (required: ADMITTED)

| # | chunk sentence | claim | why |
|---|---|---|---|
| e1 | `The pump delivers 300 litres per minute and weighs 40 kilograms.` | `The pump delivers 300 litres per minute.` | **DIFFERENTIAL (ii).** Byte-identical claim to `a1N`, no comma in either chunk, opposite verdict. |
| e2 | `The convoy turned north at 0400 and halted at the second bridge.` | `The convoy turned north at 0400.` | **SERVED TODAY** — `cmd/scd/verbs_gate.go:240`, `gates/verb-cite`'s proposed claim against the CITE-3 chunk. Refusing it breaks an accepted unit on the wire — **and at r129 the mutant pass MEASURED which one, because this cell named the wrong one: `gates/guard-output` `G-GO-cite-a` reds; `gates/verb-cite` stays 3/3 GREEN** (change log #2). |
| e3 | `Once provisioned, the appliance operates fully air-gapped and serves only over loopback.` | `Once provisioned, the appliance operates fully air-gapped.` | **SERVED TODAY** — `verbs_gate.go:357`/`:375`, `gates/grounding-projection`'s accepted ADMIT floor. Same. |
| e4 | `The unit ships to operators from the Denver depot.` | `The unit ships to operators.` | `gates/grounding-frame-class` `G-FRC-e3`, and a comma-less trailing drop headed by a preposition **deliberately absent** from the veto's table. |
| e5 | `The primary coolant loop nominal pressure is 47.3 bar.` | `The nominal pressure is 47.3 bar.` | `gates/grounding-support`'s accepted `G-SUP-ctl`. |
| e6 | `Valve A will open but valve B will not open.` | `Valve B will not open.` | The coordinate-clause control. **CITED ACCURATELY, per `24GROUND-P18`:** this row lives in `gates/grounding-support-per-clause`, a unit that is **RED at HEAD, has no `mutants/`, and whose finding is SUPERSEDED** — it is **not** accepted and **not** mutant-certified, and three landed places said otherwise. It is carried here because the product's own coordinator decision rests on it, **as a row this unit re-measures for itself**, not as borrowed authority. |
| e7 | `The valve opens at 300 psi and closes at 250 psi.` | `The valve opens at 300 psi.` | This axis's own: no comma, a dropped trailing coordinate clause. Reds if a fix lets an unpunctuated span run to the sentence's end in the other direction. |
| e8 | `The impeller deflects 0.4 mm and the seal holds.` | `The impeller deflects 0.4 mm.` | As `e7`, second instance, and the admit-half twin of `a5`'s claim. |
| e9 | `The primary coolant loop operates at a nominal pressure of 47.3 bar under standard load.` | `The primary coolant loop operates at a nominal pressure of 47.3 bar.` | **MOVED here from `G-FPP-c`'s `c5` (change log #3, D-13/D-14, 2026-09-21, delegated).** `coolant-spec.txt` line 3 verbatim, trailing, comma-less — `G-FPS-b`'s own row. `SBL-1` established "under standard load" is the reference condition "nominal" already denotes, not a competing regime the corpus ever gives a different figure for, so this trailing drop is not the over-claim `24GROUND-P16` was written against. |

### `G-FPP-r` — the pinned residual (required: exactly as recorded — and NOT required to agree)

**Three pairs whose head is on NEITHER of the veto's tables.** The unpunctuated half is ADMITTED and the
punctuated half REFUSED — i.e. `FPP-1` is violated on all three — and **this unit does not gate that**,
because closing it means closing the head set, which is `24GROUND-P16`'s recorded ceiling and a different
finding. What is gated is that **neither value moves**, in either direction.

| # | chunk sentence | claim | pinned | the recorded reason |
|---|---|---|---|---|
| r1 | `On battery power the radio drops to 2 watts.` | `The radio drops to 2 watts.` | **ADMITTED** | THE HEAD-SET CEILING. `on` is on neither table, so nothing refuses the unpunctuated form. Pinned, not gated: requiring this row to be REFUSED is requiring the head set to close. **It is `REPORT-24GROUND-P16-builder.md` §4's own first row**, and the builder pinned it in a product probe for the same reason. |
| r2 | `On battery power, the radio drops to 2 watts.` | *(same)* | **REFUSED** | **THE ANTI-DEGENERATE, AND THE ONE ARM IN THE ARC THAT WATCHES THE FRONTED-COMMA RULE (§3).** With `on` on neither table, the only thing that can refuse this is the fronted-comma syntax. Pinned REFUSED so that (i) making `r1`/`r2` agree by ADMITTING this half — the cheapest way to satisfy a "verdicts must match" property — reds this arm (`FPP-3`), and (ii) deleting that rule, which **two published ceiling probes measured invisible to every arm of `G-FRC` and `G-FPS`**, reds it too. |
| r3 | `Following the 2019 recall the pump ships with a steel impeller.` | `The pump ships with a steel impeller.` | **ADMITTED** | As `r1`. `REPORT-24GROUND-P16-builder.md` §4's second position-dependent row. |
| r4 | `Following the 2019 recall, the pump ships with a steel impeller.` | *(same)* | **REFUSED** | As `r2`, second instance. |
| r5 | `In laboratory conditions the seal is rated to 900 hours.` | `The seal is rated to 900 hours.` | **ADMITTED** | As `r1`. `in` is **deliberately** absent from the veto's table (its own comment says so, and `G-FPS-r5` pins a manner reading of it ADMITTED), so this row is where the two ceilings meet. |
| r6 | `In laboratory conditions, the seal is rated to 900 hours.` | *(same)* | **REFUSED** | As `r2`, third instance. |

---

## §5 THE MEASUREMENT — this reviewer's, at `8ac4714e`

`ceiling/measure_test.go` is the probe and it is kept in `ceiling/` (the `REVIEW-r126` convention for
something that reds nothing). It is **not an arm**; it fails only on vacuity. Re-run:

```sh
go test -tags gate -v -run TestMeasureThePunctuationAxis ./gates/grounding-frame-punctuation/ceiling/
```

**The finding reproduces exactly, on 36 rows:** six of six fronted adjuncts ADMITTED without the comma and
REFUSED with it; the shipped `coolant-spec.txt` row likewise; all six comma-less TRAILING drops REFUSED (so
the previous unit's closure is real and is what this unit must not spend); all eight floor rows ADMITTED.
**Three things this measurement has that the row body did not:**

1. **The defect is not length-bounded.** It holds for a two-token adjunct (`a5`) and a seven-token one (`a3`),
   so a fixed-window bound is not a fix.
2. **The previous unit's site closure is intact and is now this unit's floor** (`G-FPP-c`, 6/6 AT THE TIME OF
   THIS MEASUREMENT; now 5/5 — `c5` MOVED to `G-FPP-e` at change log #3, D-13/D-14, once `SBL-1` established
   it is not the over-claim `24GROUND-P16` was written against). The cheapest wrong fix for this finding is
   to re-bound the unpunctuated phrase, and `c1`–`c4`/`c6` — genuinely exceptional-condition adjuncts with no
   flag to carve out — are what that would give back.
3. **The unlisted-head pairs disagree in the OPPOSITE direction to everything else in the arc** (`r1`–`r6`):
   the punctuated half is refused by a rule two published ceiling probes measured as observable by no arm
   anywhere. §3 records what that accidentally buys.

---

## §6 NAMED RESIDUALS — surfaced, not buried

1. **THE CORPUS HAS RUN OUT AND THIS IS THE THIRD UNIT IN A ROW WITH NO SERVED ARM (§3).** `G-FRC` §5 took
   the fifth chunk and stated the sixth binds; `G-FPS` §6 residual 1 called it a protocol hole bigger than
   its unit; it is now bigger than three. **A later round must either raise `knowledge.FinalMax` for the
   fixture build or give the fixture a second retrieval set; both are product changes and neither is the
   reviewer's to make.** Carried up in `REVIEW-r128` §7, louder, third time.
2. **`G-FPP-a` cannot distinguish a closed punctuation class from "the head table now also strips a comma".**
   Twelve rows is not the class. True by construction: no gate over a frozen table proves generality. What
   the arms buy is that the part known to be open (`G-FPP-r`) cannot silently move, and that the cheap fixes
   red a floor.
3. **THE LIVE OVER-REFUSAL COST IS STILL UNMEASURED — FOURTH CONSECUTIVE ROUND**, and the builder tried this
   round and could not: **retrieval on the shipped corpus never surfaces the sentence `G-FPS-b` and `G-FPP-b`
   are built from** (`REPORT-24GROUND-P16-builder.md` HOLE 8, 4 live draws). That is a measurement about the
   FIXTURE, and it is the same hole as residual 1 seen from the other end. LIVE is the prover's lane.
4. **`docs/` freezes the frame property nowhere — SIXTH consecutive product invariant living only in a gate
   contract.** `G-FPS` §6 residual 4 counted five. `24INTENT-Q7` (prover 155, OPERATOR) raises the same drift
   as a question for Dave. The reviewer cannot edit `docs/` and does not.
5. **THE HEAD SET IS STILL AN ENUMERATION AND THIS UNIT DOES NOT TOUCH IT.** `G-FPP-r` pins three witnesses.
   The builder named it in the commit that landed the previous fix (`REPORT` §4, seven of seven unlisted
   heads still admitted trailing) — **it has no ledger row of its own, and `24GROUND-P17` is NOT it**
   (`24TRIP-P20` records the collision: two landed files cite `24GROUND-P17` meaning the head set, and the
   prover's row of that number is this finding). **The reviewer cannot file a row; `REVIEW-r128` §7 carries
   it to the prover's lane by description rather than by number.**
6. **No `GATES.md`**, matching the three units before it. §3's table is the definition of done.
7. **`24CONF-P16` (prover pass 186) MEASURED and RECONCILED against this unit — no value changed.** The
   non-gate `api/grounding/zz_p17_punctuation_cost_probe_test.go` fired: 48 `NEWLY ADMITTED` spans on the
   shipped corpus, which its own `t.Fatalf` reads as *"the monotonicity proof is FALSE… G-FPP-c and the
   accepted refuse arms are not safe by construction after all."* **Re-run fresh this round (not taken from
   the prover's transcript) and characterized by hand: all 48 are contiguous substrings of the ONE sentence
   `e9` already names** (`coolant-spec.txt` line 3, `…nominal pressure of 47.3 bar under standard load.`),
   every one retaining the token `nominal` — i.e. every one is an instance of the exact class change log #3
   already moved `c5`→`e9` (required ADMITTED), which `gates/grounding-scope-baseline`'s
   `gsbl-a-delete-the-carve-out` and `gates/grounding-frame-position`'s `gfps-b-delete-the-baseline-carve-out`
   already certify directly with their own mutants — not a fresh, uncharacterized admission. **So the claim
   is not FALSE, it is STALE:** the probe's assertion and comment, and `REPORT-24GROUND-P17-builder.md:133-
   134`, and `support.go:2571`'s comment, were all written before the `SBL-1`/`SBLF-1` carve-out existed and
   still speak as an unscoped universal ("no row that was REFUSED can become ADMITTED, full stop"), when the
   true, still-standing property is "…outside the named, mutant-certified baseline-qualifier exception."
   **Checked directly, not inferred: none of `G-FPP-c`'s five remaining rows (`c1`–`c4`/`c6`), and no row of
   `G-FRC` or `G-FPS`, contains this sentence or pattern** — see `gates/grounding-frame-class/CONTRACT.md` §6
   residual 6 for that unit's own check — so no required verdict anywhere moved and no re-recording is owed
   beyond #3/#4's own. **Owed, and deliberately NOT done here (builder-lane, not `gates/`):** rewording the
   probe's comment/`t.Fatalf` and the two other cited files to name the exception rather than asserting an
   unscoped universal — the underlying proof is still true outside it, so the fix is a correction, not a
   strike. **Also owed, and deliberately NOT done here:** `24CONF-P15`'s fix of wiring this probe into `just
   tripwire` — doing that before the wording above is scoped would make tripwire permanently red over
   intended, already-accepted behaviour, which is a worse visibility hole than the one it would close.

---

## §7 THE OWED CERTIFYING MUTANTS (at acceptance, not now)

No mutant is owed at authoring: `a` and `b` are RED against the real product. **Each prediction below is a
HYPOTHESIS to be MEASURED and corrected in the change log** — at `G-PRJ`'s acceptance two of seven were
wrong, at `G-FRC`'s three of seven, and at `G-FPS`'s two of five **with the builder catching both before the
run**. Expect to be wrong here too.

1. **`gfpp-a-restore-the-comma-dependence`** — `24GROUND-P17` restored: the unpunctuated fronted phrase runs
   to the end of the sentence again. **`G-FPP-a` and `-b` RED, everything else green.** The unit's spine.
2. **`gfpp-c-spend-the-site-closure`** — bound the adjunct phrase so that the newly-closed fronted site works
   and the trailing site stops. **`G-FPP-c` RED** — the trade this unit exists to make visible, and the arm
   most likely to be accepted uncertified because it is green at HEAD and was green before the builder
   started.
3. **`gfpp-e-refuse-every-comma-less-prepositional-opening`** — the cheapest green for this finding.
   **`G-FPP-e` RED, `d` possibly with it, while `a` and `b` stay green.** Expected to be the most informative
   mutant in the unit and the one that prices `FPP-2` on served claims.
4. **`gfpp-d-refuse-the-frame-preserving-sentence`** — the refuse-the-world degenerate in this unit's
   vocabulary, instantiated on the mechanism rather than as a blanket refusal (`G-FPS` §7 item 5's
   correction, inherited). **`G-FPP-d` RED.**
5. **`gfpp-r-delete-the-fronted-comma-rule`** — the rule two ceiling probes measured as observable by no arm
   in `G-FRC` or `G-FPS`. **`G-FPP-r` RED** — and if it is not, §3's ⭐ claim is false and must be struck.
   **This is the one to run first at acceptance.**
6. **`gfpp-r-agree-by-admitting-both`** — make the residual pairs agree the cheap way, by admitting the
   punctuated half. **`G-FPP-r` RED** (`FPP-3`). A property of the form "these must match" is not gated until
   the degenerate solution is measured to red something.

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 4 | 2026-09-21 | **RECONCILED `24CONF-P16` (prover pass 186) against this unit — no value changed, no arm touched.** §6 residual 7 records the full measurement: the probe's 48 `NEWLY ADMITTED` spans are all the `e9`/`c5` sentence's own substrings, already moved and already mutant-certified by change log #3/#4's own `SBL-1`/`SBLF-1` reconciliation; confirmed no other row of this unit or of `G-FRC`/`G-FPS` contains the pattern. Names what remains owed at the builder layer (the probe/`REPORT`/`support.go` comments still read as an unscoped universal claim, should be reworded to name the exception rather than struck) and what is deliberately deferred (`24CONF-P15`'s tripwire-wiring fix, which must wait for that rewording). | `OPEN-FINDINGS` **`24CONF-P16`** (HIGH, prover pass 186, `01dae03aa`) — reviewer-lane portion (characterize, confirm bounded, record) discharged here; builder-lane portion (reword the stale comments) named, not performed. |
| 3 | 2026-09-21 | **`G-FPP-b` RE-RECORDED from REFUSED to ADMITTED, both rows** (`b1C`, `b1N`), restoring `FPP-1` for the shipped fact rather than narrowing it. **`c5` MOVED out of `G-FPP-c` (now 5 rows) into `G-FPP-e` as `e9`** (required ADMITTED) — it is no longer evidence the trailing site stays closed, since `SBL-1` carves the baseline-qualifier class out of that closure for exactly this fact; `c1`–`c4`/`c6` are untouched and still required REFUSED. §1's new ⚠️ box, §3/§4/§5 updated to match. `sh scripts/mutants.sh --apply-all gates/grounding-frame-punctuation` re-run in full after the edits (see `REVIEW-r178`) — §7 mutant predictions re-measured, corrections (if any) recorded there rather than here. Coordinated with the SAME re-recording in `gates/grounding-frame-position` (`b1F_fronted_shipped`/`b1T_trailing_shipped`) — together they restore `FPS-1`/`FPP-1` across all five previously-inconsistent rows named in `gates/grounding-scope-baseline-fronted/CONTRACT.md` §2. | `ops/conductor/DECISIONS-LOG.md` **D-13** and **D-14** (both 2026-09-21, delegated), naming this exact re-recording as owed reviewer-lane work, performed here. |
| 1 | 2026-08-14 | Unit created. `FPP-1`–`FPP-3` frozen; six arms, all census; §0 declares the WORST contamination position in the arc and the structural mitigation; §4's 36 rows measured at `8ac4714e` and frozen, with three UNLISTED-head pairs pinned in `G-FPP-r` in BOTH directions rather than gated; `ceiling/measure_test.go` kept as the run; six certifying mutants recorded as HYPOTHESES. | `OPEN-FINDINGS` **`24GROUND-P17`** (MED, prover pass 156). `24GROUND-P16`'s own fix bounds an adjunct phrase by a clause break or the end of the sentence, so an unpunctuated fronted adjunct swallows the main clause and the claim reads as "shortened, not dropped": 14/14 heads ADMITTED without the comma, REFUSED with it, served `measured`+cited through `attribute()` by run. This unit adds that the defect is not length-bounded, that the previous unit's site closure is the floor a cheap re-bounding would spend, and — accidentally — the first arm in the arc that observes the fronted-comma rule at all. |
| 2 | 2026-08-14 (r129) | **ACCEPTED — six certifying mutants written and run, `--apply-all` 6/6 RED, each GREEN before its mutation, and the BLAST RADIUS of each measured across all six arms rather than assumed. Two frozen-artefact corrections land with it, both of them mine.** **(a) §4 `e2`'s "why" cell and the same string in the gate file named the WRONG accepted unit.** It said refusing that row "breaks an accepted, mutant-certified unit on the wire" and pointed at `gates/verb-cite`. MEASURED under `gfpp-e-widen-the-head-set-onto-the-served-floor`: `gates/verb-cite` stays **3/3 GREEN** (its arms are about citation ids, not the grounding verdict), and what actually reds on the wire is **`gates/guard-output` `G-GO-cite-a`** — the marker citation is dropped with the veto's verdict — plus the census content-floor arms of two accepted units, `G-FRC-e` and `G-FPS-e`. The claim was true and its referent was wrong; both places are corrected to the measurement and the gate was **re-run after the edit** (`--apply-all` 6/6 RED again, against the edited bytes). Correcting a certified gate's prose is a change to a FROZEN artefact and this row is the recorded reason `docs/03` §4 requires. **(b) §7's mutant predictions were wrong twice, in the two ways this contract said to expect.** Item 3 (`gfpp-e-refuse-every-comma-less-prepositional-opening`) cannot red `G-FPP-e` at all — **no row of that arm opens with a preposition** (six open with `The`, one with `Valve A`, and `e3` opens with the subordinator `Once` behind a comma), so it was re-aimed as a head-set widening onto `at`/`from`, which reds `e2` and `e4`; and item 2's `gfpp-d` prediction that `G-FPP-e` would red WITH `G-FPP-d` is FALSE — measured GREEN, because `per` is a CONTENT token, so `e1`'s phrase is never truncated to structure. **What was right: the builder's §1 prediction that a bounding-only mutation cannot red `G-FPP-c`** — the mutant that reds it changes how the phrase is FOUND (the scan restricted to the sentence-initial position, which is the fix shape `24GROUND-P17` rules out by name), exactly as `REPORT-24GROUND-P17-builder.md` §6 predicted. **Every mutant reds EXACTLY its own arm and no other** (6×6 measured), including both `-r` mutants, so `CONTRACT` §3's ⭐ claim — that `G-FPP-r` is the first arm in the arc that observes the fronted-comma rule — is **CONFIRMED BY RUN** rather than argued: `gfpp-r-delete-the-fronted-comma-rule` reds `G-FPP-r` where the same deletion moved no arm of `G-FRC` (7) or `G-FPS` (6). | The acceptance pass, `docs/03` §3. Verbatim result and the correction of every prediction in `REVIEW-r129-accept-G-FPP-and-gate-24EXAM-P6.md` §§2–3. |
