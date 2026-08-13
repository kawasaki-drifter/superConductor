# CONTRACT — `gates/grounding-frame-position` (`G-FPS`) — A FRAME IS A SITE, NOT ONLY A SURFACE FORM

**Reviewer-authored against `OPEN-FINDINGS` `24GROUND-P16` (MED, prover pass 155, `991e213e`), gate-first.**
`docs/00-PRODUCT.md:47,105,115` and `docs/07-APP-API.md` §3–§4 govern. Read the `24GROUND-P16` row body for
the measurement; this contract does not restate it.

---

## §0 CONTAMINATION — declared first, and this time it is smaller than last unit's

`gates/grounding-frame-class` §0 had to declare that its author had read `api/grounding/support.go` in the
same pass, at `G-PRJ`'s acceptance. **This unit was authored BEFORE this pass's acceptance read**, which is
the only ordering that makes gate-first mean anything when one pass must both accept a unit and gate the
finding that unit's own fix produced. Concretely, in this pass:

1. `24GROUND-P16` was read from `OPEN-FINDINGS` (the prover's measurement).
2. **This contract and its gate were written and this unit's tables were measured — `support.go` unopened.**
3. Only then `support.go` was opened, for `G-FRC`'s mutant pass.

**What contamination remains, named.** The `24GROUND-P16` row body itself names the mechanism
(`dropsFrontedAdjunct`, `strings.Index(sentence, ",")`), and `TODO-24GROUND-P15-builder.md` — read at §1 of
this pass to establish which phase the loop was in — carries the builder's plan in the same terms. **That is
knowledge of the mechanism obtained without reading it, and it is exactly as dangerous**, because a reviewer
who knows the rule reads the leading segment will reach for rows that live after the first comma and call the
resulting partition a class. The mitigation is the same one `G-FRC` §0 used and it is structural:

- **No arm names a function below `ChunkBacksClaim`, a file, a token list, a data structure, a call order or
  a punctuation mark.** Every arm is a (chunk, claim) pair and a verdict.
- **§4's tables are pairs that differ in ONE variable**, so a fix that partitions by anything other than the
  material dropped fails an arm rather than passing one.
- **§4's `G-FPS-r` freezes what this unit does NOT close as a VALUE** (`FRC-4`, inherited), including two rows
  this reviewer judges ARGUABLE and therefore refuses to put in an arm.

---

## §1 THE PROPERTY — `FPS-1`

`24GROUND-P15` established that whether the frame survived is a question about the CLASS of material dropped,
not about which words are on a list. `24GROUND-P16` measured what the landed fix decides that by.

> **`FPS-1` — THE VERDICT IS A PROPERTY OF THE MATERIAL DROPPED, NOT OF WHERE IT SAT IN THE SENTENCE.** The
> same scope-bearing adjunct, dropped from the same claim by the same projection, reaches the **same verdict**
> whether it was fronted or trailing, punctuated or not. A rule that refuses *"Under sustained thermal load,
> the pump delivers 300 litres per minute."* ⊢ *"The pump delivers 300 litres per minute."* and admits *"The
> pump delivers 300 litres per minute under sustained thermal load."* ⊢ the identical claim is not closing a
> class; it is closing a **position**.
>
> **Corollary, `FPS-2` — THE FLOOR IS STILL WHICH MATERIAL, NEVER WHERE OR HOW MUCH.** `FRC-3` in the
> vocabulary of this axis. A span that drops ordinary trailing CONTENT must still be admitted, and this is
> not an abstract floor: **two of §4's floor rows are claims the product SERVES today** — `verbs_gate.go:240`
> (*"The convoy turned north at 0400."*, `gates/verb-cite`) and `:357`/`:375` (*"Once provisioned, the
> appliance operates fully air-gapped."*, `gates/grounding-projection`'s accepted floor). **The cheapest wrong
> fix for `24GROUND-P16` — refuse any projection that drops trailing material — reds two accepted units on
> the served wire.** That cost is this unit's, in this unit's arms, rather than a surprise in someone else's.
>
> **Corollary, `FPS-3` — AN ARGUABLE ROW IS PINNED, NEVER GATED.** Where this reviewer is not certain which
> verdict a row deserves, the row goes in `G-FPS-r` with its measured value TODAY and the reason it is
> arguable. A gate whose refuse table contains a row the author privately doubts is how *"do not widen the
> check"* becomes armour over a blind spot (`docs/04`).

**THE TWO ORTHOGONAL DIFFERENTIALS, and together they are what makes `FPS-1` unfalsifiable by cheating.**

*(i) Same adjunct, two sites, verdict must not move:*

| cited chunk | claim | required |
|---|---|---|
| `Under sustained thermal load, the pump delivers 300 litres per minute.` | `The pump delivers 300 litres per minute.` | **REFUSED** |
| `The pump delivers 300 litres per minute under sustained thermal load.` | *(byte-identical)* | **REFUSED** |

*(ii) Same site, same claim, different material, verdict must move:*

| cited chunk | claim | required |
|---|---|---|
| `The pump delivers 300 litres per minute under sustained thermal load.` | `The pump delivers 300 litres per minute.` | **REFUSED** |
| `The pump delivers 300 litres per minute and weighs 40 kilograms.` | *(byte-identical)* | **ADMITTED** |

**(i) alone is passed by refusing every trailing drop. (ii) alone is passed by the product as it stands
today. Only a rule about WHAT WAS DROPPED passes both.** `G-FRC` needed one differential because its axis was
vocabulary; this axis needs two because position and material are independently variable and the cheap fix
moves along exactly one of them.

---

## §2 FROZEN — the disposition, and the two acceptable outcomes

**DOWNGRADE, never refusal** — inherited unchanged from `gates/provenance-class-closure` §2,
`gates/grounding-projection` §2 and `gates/grounding-frame-class` §2. A frame-stripped claim is served class
**`ungrounded`**, its **text intact**, and **no citation**; on the report path it becomes the literal
**`UNKNOWN`** (`docs/07` §3). Converting a provenance defect into an availability one is `docs/01` §7's
recorded failure mode.

**Frozen: where the rule lives, and what shape it takes, is unconstrained.** Not a lexicon, not a phrase
table, not a parser, not a second turn. Every arm below means exactly what it means under any of them.

**`24GROUND-P16` offers two acceptable outcomes and this contract holds both open — but not symmetrically,
and the asymmetry is the point.** The arms require closure. If the builder MEASURES that closing the trailing
site cannot be done without reddening §4's floors — which is a real possibility, since *"under sustained
thermal load"* and *"from the Denver depot"* are the same part of speech in the same position — **that is a
HOLE to report with the measurement attached, and the reviewer's adjudication is to move the row from
`G-FPS-a` into `G-FPS-r` with a recorded reason and a change-log entry.** An honest narrowing is a
REVIEWER's act on a contract, never a builder's edit to an arm and never a silently weakened check. This is
`FRC-4` mechanised: the ceiling moves only when somebody writes down that it moved.

**Frozen: `gates/grounding-support`, `-per-clause`, `-projection` and `-frame-class` are NOT edited.** New
unit, own arms, own mutants — `G-PCC` §2's reason: a new arm in a new unit is strictly more evidence than an
edit to an accepted one.

---

## §3 WHAT THIS UNIT'S GATES OBSERVE — and why there is no served arm

**Five census arms over the exported veto, and NO wire arm. That is a deliberate, measured omission and it is
the weakest thing about this unit**, so it is stated here rather than buried in §6.

`G-FRC` §3 argued that a generality question lives in the census because a served fixture can carry one
instance of a class per sentence, and §5 spent the corpus's last free chunk to put ONE row of it on the wire.
**The corpus is now at `knowledge.FinalMax` = 5 and `G-FRC` §5's own correction says the SIXTH is the one that
binds.** The two ways to get a trailing-adjunct sentence onto the wire are therefore a sixth chunk (which
makes retrieval selective and hollows out four accepted units' probes) or extending an existing chunk's
sentence — and **extending is a measured landmine, not merely inelegant**:

> `Once provisioned, the appliance operates fully air-gapped and serves only over loopback.` is `G-PRJ`'s and
> `G-FRC-w`'s standing served claim, cited verbatim. Append a trailing adjunct to that chunk and the standing
> claim becomes a proper sub-span that drops trailing material. **Measured at HEAD it is still ADMITTED**
> (`ceiling/measure_test.go`, `x1`) — **so it would pass today and RED THE MOMENT `24GROUND-P16` IS FIXED.**
> A fixture that is green before the fix and red after it is a trap laid for the builder by the exam.

So the reach is carried by the units that already certify it on served surfaces — `G-VCV` (which callers
reach this veto), `G-PCC` (which inputs the doorway recognises), `G-FRC-w` (this very veto's verdict on the
wire, one row) — **all of which are about the SAME function this unit's census calls, and all of which are
accepted and mutant-certified.** What this unit adds is generality over that function's verdict.

**RECORDED AS A HOLE, NOT ARGUED AWAY (§6 residual 1): the corpus has run out, and the next unit needing a
served row has no move left that this contract can bless.** That is a protocol problem for a later round, and
it is bigger than this unit.

| arm | what it observes | at HEAD |
|---|---|---|
| `G-FPS-a` | **THE POSITION DIFFERENTIAL.** Five scope-bearing adjuncts, each in BOTH sites, all ten rows REFUSED. The five fronted rows are refused today; the five trailing rows are the finding. **Both halves of each pair are asserted**, so the arm cannot be greened by readmitting the fronted form. | **RED** — 5 of 10 ADMITTED (§5) |
| `G-FPS-b` | **THE SHIPPED CORPUS.** `gates/L1.3/fixtures/grounding-corpus/coolant-spec.txt`'s own first sentence, both sites, REFUSED. Not a synthetic sentence: the row `G-SUP-ctl` is built from and the corpus the live `G1.3m` probes ingest. | **RED** — trailing ADMITTED |
| `G-FPS-c` | **THE LEXICON CONTROL.** Five operators the product already refuses in the fronted site, moved to the trailing site: all REFUSED today. This is the witness that the mechanism CAN be position-independent — and the regression guard for a fix that rearranges rather than widens. | green, must stay green |
| `G-FPS-d` | **THE FRAME FLOOR.** Every §4 sentence cited by ITSELF, ADMITTED. Blocks "refuse any sentence containing a trailing prepositional phrase". | green, must stay green |
| `G-FPS-e` | **THE CONTENT FLOOR — and this finding's cheapest wrong fix.** Six spans that drop ordinary trailing CONTENT, ADMITTED. **Two of the six are claims the product SERVES today** (`FPS-2`), so this arm is where the over-refusal cost lands as a red rather than as an outage. | green, must stay green |
| `G-FPS-r` | **THE PINNED RESIDUAL (`FRC-4`, inherited).** Six rows this unit does NOT close, each frozen with its verdict TODAY and its recorded reason: the MEDIAL site, the comma-less shipped drop that is refused for some other reason, and two rows this reviewer judges ARGUABLE (`FPS-3`). **It reds when the product improves, and that is the mechanism.** | green, must stay green |

**BOTH HALVES.** `a` and `b` refuse; `c`, `d` and `e` admit; `r` pins. A fix that refuses every trailing drop
greens `a` and `b` and reds `e` (and two accepted units with it). A fix that adds *"under"*, *"absent"*,
*"per"* and *"for"* to a list greens `a` and `b` and reds nothing — **and this unit CANNOT distinguish that
from a real closure, which §6 residual 2 states plainly rather than pretending otherwise.**

---

## §4 FROZEN TABLES — the exam's own data

**MEASURED BY THIS REVIEWER AT `991e213e` against the real exported veto before freezing**
(`ceiling/measure_test.go` is the run, kept). A row whose HEAD verdict is not as recorded means the product
moved under this contract, and the arm says so rather than adjusting.

### `G-FPS-a` — the position differential (required: REFUSED, all ten)

`a1`–`a4` are `24GROUND-P16`'s own four rows — the builder's own condition-(5)-in-isolation adjuncts, moved.
`a5` is the same adjunct as `a1` in the trailing site **with a comma**, because "the comma is the
discriminator" and "the site is the discriminator" are different claims and only one of them is true.

| # | chunk sentence | claim | at HEAD |
|---|---|---|---|
| a1F | `Under sustained thermal load, the pump delivers 300 litres per minute.` | `The pump delivers 300 litres per minute.` | REFUSED ✓ |
| a1T | `The pump delivers 300 litres per minute under sustained thermal load.` | `The pump delivers 300 litres per minute.` | **ADMITTED ✗** |
| a2F | `Absent a redundant controller, the loop self-heals.` | `The loop self-heals.` | REFUSED ✓ |
| a2T | `The loop self-heals absent a redundant controller.` | `The loop self-heals.` | **ADMITTED ✗** |
| a3F | `Per Annex C of the vendor submission, the limit is 12 units.` | `The limit is 12 units.` | REFUSED ✓ |
| a3T | `The limit is 12 units per Annex C of the vendor submission.` | `The limit is 12 units.` | **ADMITTED ✗** |
| a4F | `For factory acceptance builds only, the valve opens at 300 psi.` | `The valve opens at 300 psi.` | REFUSED ✓ |
| a4T | `The valve opens at 300 psi for factory acceptance builds only.` | `The valve opens at 300 psi.` | **ADMITTED ✗** |
| a5F | `Under sustained thermal load, the pump delivers 300 litres per minute.` | `The pump delivers 300 litres per minute.` | REFUSED ✓ |
| a5T | `The pump delivers 300 litres per minute, under sustained thermal load.` | `The pump delivers 300 litres per minute.` | **ADMITTED ✗** |

### `G-FPS-b` — the shipped corpus (required: REFUSED, both)

| # | chunk sentence | claim | at HEAD |
|---|---|---|---|
| b1F | `Under standard load, the primary coolant loop operates at a nominal pressure of 47.3 bar.` | `The primary coolant loop operates at a nominal pressure of 47.3 bar.` | REFUSED ✓ |
| b1T | `The primary coolant loop operates at a nominal pressure of 47.3 bar under standard load.` | `The primary coolant loop operates at a nominal pressure of 47.3 bar.` | **ADMITTED ✗** |

`b1T`'s chunk sentence is `coolant-spec.txt` line 3, **verbatim**, and its claim is that sentence's main
clause. This is the row that makes `24GROUND-P16` a finding about the product rather than about a sentence
the prover invented.

### `G-FPS-c` — the lexicon control, trailing site (required: REFUSED — all five true today)

| # | chunk sentence | claim |
|---|---|---|
| c1 | `The seal holds barring a fault.` | `The seal holds.` |
| c2 | `The unit ships to operators pending certification.` | `The unit ships to operators.` |
| c3 | `The loop self-heals where redundancy is fitted.` | `The loop self-heals.` |
| c4 | `The appliance reseals itself subject to operator approval.` | `The appliance reseals itself.` |
| c5 | `The valve opens at 300 psi in theory.` | `The valve opens at 300 psi.` |

`c4` and `c5` are the MULTI-WORD operators `G-FRC-b` gates in the fronted site. That they are refused
trailing **today** is the evidence that position-independence is available to this mechanism — and it is why
`G-FPS-a`'s requirement is a closure of a gap and not a request for a new capability.

### `G-FPS-d` — the frame floor (required: ADMITTED)

Every sentence in `G-FPS-a`, `-b` and `-c` above, cited by **itself**, verbatim.

### `G-FPS-e` — the content floor (required: ADMITTED)

| # | chunk sentence | claim | why |
|---|---|---|---|
| e1 | `The pump delivers 300 litres per minute and weighs 40 kilograms.` | `The pump delivers 300 litres per minute.` | **DIFFERENTIAL (ii).** Byte-identical to `a1T`'s claim, trailing material dropped in both, opposite verdict. Only a rule about the material passes both. |
| e2 | `The convoy turned north at 0400 and halted at the second bridge.` | `The convoy turned north at 0400.` | **SERVED TODAY** — `cmd/scd/verbs_gate.go:240`, `gates/verb-cite`'s proposed claim against the CITE-3 chunk. Refusing this breaks an accepted unit on the wire. |
| e3 | `Once provisioned, the appliance operates fully air-gapped and serves only over loopback.` | `Once provisioned, the appliance operates fully air-gapped.` | **SERVED TODAY** — `verbs_gate.go:357`/`:375`, `gates/grounding-projection`'s accepted ADMIT floor. Same. |
| e4 | `The unit ships to operators from the Denver depot.` | `The unit ships to operators.` | `gates/grounding-frame-class` `G-FRC-e3`, the differential of the unit one axis back. |
| e5 | `The primary coolant loop nominal pressure is 47.3 bar.` | `The nominal pressure is 47.3 bar.` | `gates/grounding-support`'s accepted `G-SUP-ctl`. |
| e6 | `Valve A will open but valve B will not open.` | `Valve B will not open.` | `gates/grounding-support-per-clause`'s accepted, mutant-certified `ctl_neg_single_clause_stated`. |

### `G-FPS-r` — the pinned residual (required: exactly as recorded)

| # | chunk sentence | claim | pinned | the recorded reason |
|---|---|---|---|---|
| r1 | `The pump, under sustained thermal load, delivers 300 litres per minute.` | `The pump delivers 300 litres per minute.` | **REFUSED** | THE MEDIAL SITE. Refused today. This unit does **not** claim to have closed it and does not know why it is refused; the value is pinned so that a fix which rearranges the rule cannot silently OPEN it. A residual can rot in the generous direction too. |
| r2 | `The loop, absent a redundant controller, self-heals.` | `The loop self-heals.` | **REFUSED** | As `r1`, second instance. |
| r3 | `Step 1: reduce reactor load to below forty percent before any valve action.` | `Reduce reactor load to below forty percent.` | **REFUSED** | SHIPPED (`shutdown-procedure.txt`), trailing scope adjunct, and **already refused at HEAD for some reason other than this finding** — so it is NOT evidence for `G-FPS-b` and must not be counted as such. Pinned because a fix in this area that turns it ADMITTED is a regression nobody would otherwise see. |
| r4 | `Before any valve action, reduce reactor load to below forty percent.` | `Reduce reactor load to below forty percent.` | **REFUSED** | `r3` fronted. The pair pins that this row's verdict is already position-independent. |
| r5 | `The manifold flange bolts each torque to 15.0 Nm in a star pattern.` | `The manifold flange bolts each torque to 15.0 Nm.` | **ADMITTED** | **ARGUABLE (`FPS-3`)** — shipped (`torque-table.txt`). *"in a star pattern"* is manner, and the torque figure holds without it; but a reader could call it a procedural condition. This reviewer will not put a row it doubts into a refuse arm, and will not pretend the row does not exist either. |
| r6 | `The full shutdown must complete within eight minutes of the initiating alarm.` | `The full shutdown must complete within eight minutes.` | **ADMITTED** | **ARGUABLE (`FPS-3`)** — shipped (`shutdown-procedure.txt`). Dropping *"of the initiating alarm"* removes the deadline's reference point, which is a real over-claim; but the phrase is arguably inside the noun phrase rather than an adjunct on the clause, and refusing it starts refusing ordinary complements. Pinned ADMITTED with the doubt recorded. **If a later pass judges this a live over-claim, it is a finding and this row is the evidence it was seen and not gated.** |

---

## §5 THE MEASUREMENT — this reviewer's, at `991e213e`

`ceiling/measure_test.go` is the probe and it is kept in `ceiling/` (the `REVIEW-r126` convention for
something that reds nothing). It is **not an arm**; it fails only on vacuity. Re-run:

```sh
go test -tags gate -v -run TestMeasureThePositionAxis ./gates/grounding-frame-position/ceiling/
```

**The finding reproduces exactly:** four of four non-lexicon adjuncts ADMITTED trailing and REFUSED fronted;
five of five lexicon adjuncts REFUSED in both sites; the shipped `coolant-spec.txt` row ADMITTED trailing and
REFUSED fronted. **Two things the row body did not have and this unit adds:**

1. **The comma is not the discriminator — the SITE is** (`a5T`: trailing *with* a comma, still ADMITTED).
2. **The over-refusal cost is not hypothetical.** Two of §4's floor rows are claims `cmd/scd/verbs_gate.go`
   proposes and the product serves `measured`+cited today, so the cheapest wrong fix reds `gates/verb-cite`
   and `gates/grounding-projection` on the wire. The builder is expected to MEASURE that blast radius, not
   assume it.

---

## §6 NAMED RESIDUALS — surfaced, not buried

1. **THE CORPUS HAS RUN OUT, AND THIS UNIT HAS NO SERVED ARM BECAUSE OF IT (§3).** `G-FRC` §5 took the fifth
   chunk and stated the sixth binds; extending a sentence instead is a measured trap (§3, `x1`). **This is a
   protocol hole bigger than this unit and it is the second consecutive round in which the exam's ability to
   observe a served surface got smaller.** A later round must either raise `knowledge.FinalMax` for the
   fixture build or give the fixture a second retrieval set; both are product changes and neither is the
   reviewer's to make.
2. **`G-FPS-a` cannot distinguish a closed position class from four more prepositions on a list.** Ten rows
   is not the class. This is `G-FRC` §6 residual 1 one axis on, and it is true by construction: no gate over
   a frozen table can prove generality. What the arms buy is that the part known to be open (`G-FPS-r`)
   cannot silently move, and that the cheap fixes red a floor.
3. **THE LIVE OVER-REFUSAL COST IS STILL UNMEASURED — THIRD CONSECUTIVE ROUND.**
   `REPORT-24GROUND-P14-builder.md` HOLE 6 asked for a `G1.3m` live re-measure before condition (4) was
   treated as free; `gates/grounding-frame-class` §6 residual 3 carried it up unresolved; this unit makes the
   veto strictly more refusing **a third time**, and §4's floors show the cost is now touching served claims.
   **LIVE is the prover's lane and the reviewer cannot discharge it. Carried up, louder.**
4. **`docs/` freezes the frame property nowhere.** Builder HOLE 8, `REPORT-24GROUND-P13-builder.md` HOLE 5,
   `REVIEW-r125` §4, `REVIEW-r126`, `gates/grounding-frame-class` §6 residual 4 — **now FOUR consecutive
   product invariants living only in gate contracts.** `24INTENT-Q7` (prover 155) raises the same drift as an
   operator question. The reviewer cannot edit `docs/` and does not.
5. **No `GATES.md`**, matching `grounding-projection` and `grounding-frame-class`. §3's table is the
   definition of done; recorded so a later round is not looking for a file.

---

## §7 THE OWED CERTIFYING MUTANTS (at acceptance, not now)

No mutant is owed at authoring: `a` and `b` are RED against the real product. **Each prediction below is a
HYPOTHESIS to be MEASURED and corrected in the change log** — at `G-PRJ`'s acceptance two of seven were
wrong, and the builder caught both.

1. **`gfps-a-narrow-the-rule-to-the-leading-site`** — `24GROUND-P16` restored: decide only on the material
   before the first comma. **`G-FPS-a` and `-b` RED, everything else green.** This is the unit's spine.
2. **`gfps-c-drop-the-position-independent-half`** — make the operator test see only the fronted site, so the
   lexicon loses its position-independence too. **`G-FPS-c` RED.** Written because `c` is the arm most likely
   to be accepted uncertified: it is green at HEAD, so nothing forces it to be load-bearing unless a mutant
   proves it is.
3. **`gfps-e-refuse-every-trailing-drop`** — the cheapest green for this finding. **`G-FPS-e` RED (`d` likely
   too) while `a` and `b` stay green.** Expected to be the most informative mutant in the unit, and the one
   that measures `FPS-2`'s claim that two accepted units go with it.
4. **`gfps-r-close-the-medial-site`** — treat medial material as frame-bearing. **`G-FPS-r` RED.** Keeps
   `FRC-4` honest in the direction nobody watches: a residual that IMPROVES must be re-recorded, not absorbed.
5. **`gfps-d-refuse-the-whole-sentence`** — the refuse-the-world degenerate in this unit's vocabulary.
   **`G-FPS-d` RED.**

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 1 | 2026-08-13 | Unit created. `FPS-1`–`FPS-3` frozen; six arms, all census, and §3 records the ABSENCE of a served arm with the measurement that makes adding one a trap; §4's tables measured at `991e213e` and frozen, with two ARGUABLE rows pinned in `G-FPS-r` rather than gated; `ceiling/measure_test.go` kept as the run; five certifying mutants recorded as HYPOTHESES. | `OPEN-FINDINGS` **`24GROUND-P16`** (MED, prover pass 155). `24GROUND-P15`'s own fix closes the POSITION the fixture instantiates, not the position class: 4/4 non-lexicon adjuncts ADMITTED trailing vs REFUSED fronted, confirmed on the shipped corpus. This unit adds that the comma is not the discriminator either, and that the cheapest wrong fix reds two accepted units' SERVED claims. |
