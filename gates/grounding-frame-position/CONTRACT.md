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

> ## ⚠️ `FPS-1` IS NOT MET AT HEAD, AND THE UNIT IS GREEN — recorded at acceptance (change log #2)
>
> **The words *"punctuated or not"* above are MEASURED FALSE**, by the prover, at the very commit that
> greened this unit: `OPEN-FINDINGS` **`24GROUND-P17`** (prover pass 156) — a fronted adjunct with **no
> comma** yields a phrase that runs to the END OF THE SENTENCE, swallowing the main clause, so the claim keeps
> part of it and the veto reads *"shortened, not dropped"*. **14 of 14 heads: with comma REFUSED, without
> comma ADMITTED, the sentence byte-identical but for one character**, and served `measured`+cited through
> `attribute()` by run.
>
> **`FPS-1` IS NOT NARROWED AND NO ROW MOVES.** §2's honest-narrowing route is for a property the builder
> MEASURED to be unreachable; this one is reachable and simply is not met. The property stands as written —
> what is recorded here is that **the product does not satisfy it, this unit's arms cannot see that, and the
> reason they cannot is stated in §6 residual 6.** Certification of the fix is `gates/grounding-frame-punctuation`
> (`G-FPP`, `24GROUND-P17`), authored in the same pass as this acceptance.

> ## ⚠️ `G-FPS-b` RE-RECORDED — restoring `FPS-1` for the shipped fact, not narrowing it (change log #4)
>
> `ops/conductor/DECISIONS-LOG.md` **D-13** (2026-09-21, delegated) ruled that *"under standard load"* in the
> shipped sentence names the SAME reference condition the claim's own `nominal` flag already denotes — not a
> competing regime the corpus ever gives a different figure for — and is therefore not scope-bearing material.
> **D-14** extended the same ruling to the fronted site. `gates/grounding-scope-baseline` (`SBL-1`/`SBL-2`) and
> `gates/grounding-scope-baseline-fronted` (`SBLF-1`/`SBLF-2`) carve exactly that class out of conditions 6 and
> 5 respectively, and both are accepted, mutant-certified units.
>
> **`b1F_fronted_shipped` and `b1T_trailing_shipped` now BOTH read ADMITTED, in agreement.** This is `FPS-1`
> **restored** for this fact, not narrowed: the property — the same fact reaches the same verdict in either
> site — was VIOLATED at the original 2026-08-14 closure (trailing admitted, fronted refused) and is violated
> again here in neither direction; it is SATISFIED, just in the ADMIT direction rather than the REFUSE
> direction §4 originally required. `assertPairsAgree` is untouched and still enforces that the two rows
> agree, regardless of which way. Only the two rows' individually-required verdicts moved, by this reviewer's
> act, with this recorded reason (`docs/03` §4) — never a builder's edit and never absorbed silently. See §4's
> `G-FPS-b` table and §7's retargeted/added mutants for the mechanics.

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
| `G-FPS-b` | **THE SHIPPED CORPUS.** `gates/L1.3/fixtures/grounding-corpus/coolant-spec.txt`'s own first sentence, both sites. **RE-RECORDED to ADMITTED, both (change log #4, D-13/D-14):** the fronted adjunct names the value's own baseline/reference condition, per `SBL-1`/`SBLF-1` — not competing scope-bearing material. Not a synthetic sentence: the row `G-SUP-ctl` is built from and the corpus the live `G1.3m` probes ingest. | green — both ADMITTED, in agreement |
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

### `G-FPS-b` — the shipped corpus (required: ADMITTED, both — RE-RECORDED, change log #4)

**Originally required REFUSED, both** (2026-08-14 closure — see §7's original mutant #1). **RE-RECORDED to
ADMITTED, both, at D-13/D-14 (2026-09-21, delegated):** `SBL-1` (`gates/grounding-scope-baseline`) and
`SBLF-1` (`gates/grounding-scope-baseline-fronted`) established that *"under standard load"* names the SAME
reference condition the claim's own `nominal` flag already denotes, in either site — not a competing regime
the corpus ever gives a different figure for. Both rows now correctly ADMIT, in agreement, which is `FPS-1`
restored for this fact.

| # | chunk sentence | claim | at HEAD |
|---|---|---|---|
| b1F | `Under standard load, the primary coolant loop operates at a nominal pressure of 47.3 bar.` | `The primary coolant loop operates at a nominal pressure of 47.3 bar.` | ADMITTED ✓ |
| b1T | `The primary coolant loop operates at a nominal pressure of 47.3 bar under standard load.` | `The primary coolant loop operates at a nominal pressure of 47.3 bar.` | ADMITTED ✓ |

`b1T`'s chunk sentence is `coolant-spec.txt` line 3, **verbatim**, and its claim is that sentence's main
clause. This is the row that makes `24GROUND-P16` a finding about the product rather than about a sentence
the prover invented. It is also the row `24GROUND-P36`/`D-13` re-diagnosed: the ORIGINAL closure (refusing
both sites) made this specific fact an over-refusal, not the over-claim `24GROUND-P16` was written against.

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
| e6 | `Valve A will open but valve B will not open.` | `Valve B will not open.` | `ctl_neg_single_clause_stated`, which `gates/grounding-support-per-clause` ASSERTS and is **not** authority for (`24GROUND-P18`, corrected r131 — that unit is RED at HEAD, has no `mutants/`, and its finding is SUPERSEDED). **This unit requires `e6` on its own decision**, on the same argument as `G-FRC`'s `e2`. |

### `G-FPS-r` — the pinned residual (required: exactly as recorded)

| # | chunk sentence | claim | pinned | the recorded reason |
|---|---|---|---|---|
| r1 | `The pump, under sustained thermal load, delivers 300 litres per minute.` | `The pump delivers 300 litres per minute.` | **REFUSED** | THE MEDIAL SITE. Refused today. This unit does **not** claim to have closed it; the value is pinned so that a fix which rearranges the rule cannot silently OPEN it. A residual can rot in the generous direction too. **REASON RE-RECORDED at acceptance (change log #2), because the authoring line — "does not know why it is refused" — was overtaken by the fix while it was being written:** at `da0cab6c` it was condition (3), the ORDER check (`pump→delivers` is not a chunk bigram) and nothing frame-related; at `0d4c292b` it is (3) AND the site-independent condition, which walked into the medial site as a side effect. **The builder measured both and asked for this line to be re-recorded** (`REPORT-24GROUND-P16-builder.md` §5c). The row stays pinned: the value did not move, the explanation did. |
| r2 | `The loop, absent a redundant controller, self-heals.` | `The loop self-heals.` | **REFUSED** | As `r1`, second instance, same re-recorded reason. |
| r3 | `Step 1: reduce reactor load to below forty percent before any valve action.` | `Reduce reactor load to below forty percent.` | **REFUSED** | SHIPPED (`shutdown-procedure.txt`), trailing scope adjunct, and **already refused at HEAD for some reason other than this finding** — so it is NOT evidence for `G-FPS-b` and must not be counted as such. Pinned because a fix in this area that turns it ADMITTED is a regression nobody would otherwise see. **THE REASON IS NOW NAMED, and it was named by a mutant rather than by a reading (change log #2):** `gfps-c-restrict-the-frame-parity-to-the-fronted-site` reds this row, so what refuses it is condition (4)'s TEMPORAL operator `before` — in a sentence carrying no comma at all, i.e. **the lexicon acting position-independently, which is the very property `G-FPS-c` exists to pin.** `r3` is therefore evidence for `-c`, and remains no evidence at all for `-b`. |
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
6. **⭐ THE 2×2 THIS UNIT VARIED ON ONE AXIS ONLY — added at acceptance, and it is the reviewer's error.**
   §5 concluded *"the comma is not the discriminator — the SITE is"* from `a5T`: trailing, **with** a comma,
   still admitted. That is one cell. **The FRONTED column of every frozen table has exactly ONE punctuation
   value — `a1F`–`a5F`, `b1F`, `r4`, seven rows, seven commas** — so {site} × {comma} has an empty cell and
   `FPS-1` was asserted over it by name. `24GROUND-P17` is what lives in that cell. **The author who varies
   one axis DELIBERATELY is the least likely to notice the other**, and no mutant could have caught it:
   every §7 mutant perturbs the RULE, and **no mutant edits a fixture, so no mutant can move a comma.**
7. **THE CEILING PROBE'S RESULT IS A COVERAGE HOLE THIS UNIT DOES NOT CLOSE (`ceiling/README.md`).** Condition
   (5) is deletable without moving any arm here. It has four sole witnesses on the served path and they live
   in a BUILDER probe, which is not an exam. Queued in `REVIEW-r128` §7, not patched into this frozen unit.
8. **`24CONF-P16` (prover pass 186) named this unit's refuse arms by name — this unit is the STRONGEST case,
   not a gap.** The other builder probe (`api/grounding/zz_p17_punctuation_cost_probe_test.go`) fired on the
   `SBL-1` baseline-qualifier class this unit's own change log #4 already re-recorded as `b1F`/`b1T`
   ADMITTED, and §7 mutant 7 (`gfps-b-delete-the-baseline-carve-out`) already certifies that exact carve-out
   directly, with its own mutant — this unit's part of the P17 probe's "safe by construction" claim was
   already converted to mechanical coverage before the finding was filed. Full reconciliation and the
   corpus-wide check (no OTHER row here is touched) recorded in `gates/grounding-frame-punctuation/CONTRACT.md`
   §6 residual 7, not duplicated here.

---

## §7 THE OWED CERTIFYING MUTANTS — WRITTEN, RUN, AND THE HYPOTHESES CORRECTED (`REVIEW-r128` §3)

No mutant was owed at authoring: `a` and `b` were RED against the real product. **Each prediction below was a
HYPOTHESIS to be MEASURED and corrected here** — at `G-PRJ`'s acceptance two of seven were wrong and the
builder caught both; at `G-FRC`'s, three of seven. **Here two of five were wrong, one of them not merely
mispredicted but NOT AVAILABLE, and the builder caught both BEFORE the run** (`REPORT-24GROUND-P16-builder.md`
§5a/§5b). The landed set is six mutants, all RED:

```
sh scripts/mutants.sh --apply-all gates/grounding-frame-position
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

| # | mutant, as landed | predicted | **MEASURED (all six arms, per mutant)** |
|---|---|---|---|
| 1 | `gfps-b-restore-the-leading-site-only-rule` — the site-independent condition, out. **CORRECTED from §7's `gfps-a-narrow-the-rule-to-the-leading-site`:** narrowing the FRONTED rule reds nothing, because every fronted row is double-covered; the one coherent revert deletes the newer condition. Builder's §5b, and it was right. **RETARGETED at the change log #4 re-recording:** this mutation removes condition 6's base refusal AND its later SBL-1 carve-out together, so post-re-recording `b1T_trailing_shipped` (refused by neither, before or after) no longer moves — MEASURED vacuous against `G-FPS-b`, gate retargeted to `G-FPS-a` alone. Filename kept (mutation unchanged); only the `.gate` target and this prediction moved. | `a` RED (originally also `b`; superseded, see above) | **`a` RED** ✓ |
| 2 | `gfps-a-decide-on-the-first-head-only` — the head scan returns on the first candidate instead of testing every occurrence. **ADDED at acceptance**, because correction #1 left `a` and `b` sharing one mutant and an arm certified only jointly is an arm certified weakly. | `a` RED, `b` GREEN | **`a` RED only** ✓ |
| 3 | `gfps-c-restrict-the-frame-parity-to-the-fronted-site` (§7 item 2, unchanged) | `c` RED | **`c`+`r` RED** — and the `r` half is a GAIN, not collateral: it names what refuses `r3`, which §4 recorded as unknown. |
| 4 | `gfps-e-refuse-every-trailing-drop` (§7 item 3) — every token heads an adjunct. | `e` RED, **`d` likely too** | **`e`+`r` RED, `d` GREEN** — §7's parenthesis was WRONG and the reason is the "none of it survived" escape: a sentence cited by itself keeps every phrase, so the floor holds even under total over-recognition. |
| 5 | `gfps-d-delete-the-shortened-not-dropped-escape` — that escape, deleted. **CORRECTED from §7's `gfps-d-refuse-the-whole-sentence`:** a blanket `return false` reds every admit arm in the repo and proves only that the gate calls the function; this reds `d` by deleting the one line that separates *shortened* from *dropped*. | `d` RED, `e` RED | **`d`+`e` RED** ✓ |
| 6 | `gfps-r-widen-the-head-set-onto-a-pinned-row` — two more prepositions on the head table; `r5`/`r6` close. **CORRECTED from §7's `gfps-r-close-the-medial-site`, which is NOT AVAILABLE:** the medial site was closed by the landed fix, so there is nothing to add — and the prediction did not follow anyway, since `r1`/`r2` are pinned REFUSED and closing the medial site keeps them refused. **Builder's §5a, measured, and right.** A pinned-REFUSED row reds only by ADMITTING; a pinned-ADMITTED row reds by REFUSING, and this takes the second route — `FRC-4`'s direction nobody watches. | `r` RED | **`r` RED only** ✓ |
| 7 | `gfps-b-delete-the-baseline-carve-out` — **ADDED at the change log #4 re-recording**, since mutant #1's retargeting left `G-FPS-b` with no certifying mutant of its own. Deletes SBL-1's inner carve-out inside condition 6 (`dropsScopeAdjunct`) — the same mutation `gates/grounding-scope-baseline`'s own `gsbl-a-delete-the-carve-out` performs on the shared source, observed here through this unit's own fixture rows. | `b` RED (`b1T_trailing_shipped` alone is sufficient; `b1F_fronted_shipped` unaffected, its own carve-out lives in condition 5) | **`b` RED** ✓ |

**THE CEILING PROBE, and it falsifies a claim this reviewer published one round ago:**
`ceiling/gfps-x-delete-condition-five` — condition (5) deleted outright — leaves **all six arms GREEN**.
`gates/grounding-frame-class/ceiling/README.md` argued that `G-FPS-c` was *"the first arm anywhere that can
observe condition (5)"*; it cannot, its rows are trailing and (5) reads the fronted segment. Corrected in that
file, recorded in `ceiling/README.md` here. **The builder said it first** (`REPORT` HOLE 5).

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 5 | 2026-09-21 | **§6 residual 8 added, PROSE ONLY: no assertion, no required verdict, no frozen table VALUE and no arm changed.** Recorded that this unit's part of `24CONF-P16`'s "safe by construction" claim is already the strongest case in the arc — §7 mutant 7 already certifies the exact `SBL-1` carve-out directly — and pointed to `gates/grounding-frame-punctuation/CONTRACT.md` §6 residual 7 for the corpus-wide reconciliation rather than duplicating it. | `OPEN-FINDINGS` **`24CONF-P16`** (HIGH, prover pass 186, `01dae03aa`) named this unit's refuse arms by name; this row records that this unit's own coverage was checked and is already direct, not resting on the now-stale probe's proof. |
| 4 | 2026-09-21 | **`G-FPS-b` RE-RECORDED from REFUSED to ADMITTED, both rows** (`b1F_fronted_shipped`, `b1T_trailing_shipped`), restoring `FPS-1` for the shipped fact rather than narrowing it (§1's new ⚠️ box, §4's rewritten `G-FPS-b` section). `assertPairsAgree` untouched. Mutant #1 (`gfps-b-restore-the-leading-site-only-rule`) MEASURED vacuous against the re-recorded `-b` (it deletes condition 6's carve-out AND its base refusal together, and neither half moves `b1T_trailing_shipped` any more) — retargeted to `G-FPS-a` alone, which it still genuinely reds; new mutant `gfps-b-delete-the-baseline-carve-out` added as `-b`'s own certifying mutant (deletes only the carve-out, leaving the base refusal, which does move `b1T_trailing_shipped`). `sh scripts/mutants.sh --apply-all gates/grounding-frame-position` re-run in full after the edits (see `REVIEW-r178`). Coordinated with the SAME re-recording in `gates/grounding-frame-punctuation` (`b1C`, `b1N`, and `c5` moved out of its site-control arm) — together they restore `FPS-1`/`FPP-1` across all five previously-inconsistent rows named in `gates/grounding-scope-baseline-fronted/CONTRACT.md` §2. | `ops/conductor/DECISIONS-LOG.md` **D-13** (2026-09-21, delegated) and **D-14** (2026-09-21, delegated), both naming this exact re-recording as owed reviewer-lane work, performed here. |
| 3 | 2026-08-14 (r131) | **THE `gates/grounding-support-per-clause` WARRANT CORRECTED** in §4's `e6` row and in the `why:` string of `e6` in the gate file. Both said *accepted, mutant-certified* of that unit. **PROSE ONLY: no assertion, no required verdict, no frozen table VALUE and no arm changed; `G-FPS` re-runs GREEN after the edit (measured).** | `OPEN-FINDINGS` `24GROUND-P18`, gated at r131 as `G0.15`. Same correction as `gates/grounding-frame-class`'s row 3, which this unit copied: that unit has NO `mutants/`, is RED at HEAD, and its finding is SUPERSEDED. `e6` now rests where it always really did — on this unit's own decision, on `G-FRC` `e2`'s argument. |
| 2 | 2026-08-14 | **ACCEPTED — six mutants, `--apply-all` 6/6 RED (`REVIEW-r128` §3).** §7 rewritten with the MEASURED verdicts and two corrected hypotheses (the medial-site mutant NOT AVAILABLE; the spine mutant must delete condition (6), not narrow (5) — **both caught by the builder before the run**), one added mutant (`gfps-a`, so `a` and `b` are not certified jointly), and one corrected §7 parenthesis (`d` GREEN under the over-recognition mutant, not RED). `ceiling/` added with `gfps-x-delete-condition-five` — **all six arms GREEN**, falsifying this reviewer's own published claim in `gates/grounding-frame-class/ceiling/README.md`, corrected there. §4 `r1`/`r2` reason RE-RECORDED (value unmoved) at the builder's request; §4 `r3`'s reason NAMED by mutant #3. §1 carries a recorded ⚠️ that `FPS-1`'s *"punctuated or not"* is measured FALSE at HEAD; §6 residuals 6 and 7 added. | Acceptance run. `REPORT-24GROUND-P16-builder.md` §5a/§5b/§5c and HOLE 5. `OPEN-FINDINGS` **`24GROUND-P17`** (prover pass 156) for the §1 note — **no row moves and the property is not narrowed**: the product does not meet it, and `gates/grounding-frame-punctuation` is where that is certified. |
| 1 | 2026-08-13 | Unit created. `FPS-1`–`FPS-3` frozen; six arms, all census, and §3 records the ABSENCE of a served arm with the measurement that makes adding one a trap; §4's tables measured at `991e213e` and frozen, with two ARGUABLE rows pinned in `G-FPS-r` rather than gated; `ceiling/measure_test.go` kept as the run; five certifying mutants recorded as HYPOTHESES. | `OPEN-FINDINGS` **`24GROUND-P16`** (MED, prover pass 155). `24GROUND-P15`'s own fix closes the POSITION the fixture instantiates, not the position class: 4/4 non-lexicon adjuncts ADMITTED trailing vs REFUSED fronted, confirmed on the shipped corpus. This unit adds that the comma is not the discriminator either, and that the cheapest wrong fix reds two accepted units' SERVED claims. |
