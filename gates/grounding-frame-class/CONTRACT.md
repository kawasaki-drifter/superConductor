# CONTRACT — `gates/grounding-frame-class` (`G-FRC`) — THE FRAME IS A CLASS, NOT A WORD LIST

**Reviewer-authored against `OPEN-FINDINGS` `24GROUND-P15` (MED, prover pass 154, `9b90b649`), gate-first.**
`docs/00-PRODUCT.md:47,105,115` and `docs/07-APP-API.md` §3–§4 govern. Read the `24GROUND-P15` row body for
the measurement; this contract does not restate it.

---

## §0 CONTAMINATION — declared first, because it is the worst this unit has

**THIS REVIEWER READ `api/grounding/support.go` IN THIS SAME PASS**, at `G-PRJ`'s acceptance (`REVIEW-r126`
§3), which is where `24GROUND-P15`'s defect lives. `REVIEW-r99` records the rule that an acceptance read
disqualifies the reader from gating the next-state finding in that same guard, and `24GROUND-P15` **is** the
next state of the guard just accepted. The rule is respected in the only way available while the row is live
and in the REVIEWER lane, and the mitigation is structural rather than a promise:

1. **Every must-refuse row below is the PROVER's, verbatim** — `24GROUND-P15`'s ten uncontestable measured
   rows, taken from the row body and not from any reading of the product. The eleventh (`nominal`) is
   deliberately **excluded**, and the reason is §3's floor: the row body itself flags it as arguable because
   `gates/grounding-support`'s accepted `G-SUP-ctl` control turns on that very word. Where the finding is
   unsure, this unit sides with the ACCEPTED control.
2. **No arm names a function, a file, a token list, a data structure or a call order.** Every arm is a
   (chunk, claim) pair and the verdict a veto that means *"the chunk states this"* must give, plus one arm on
   the served wire. Every one of them would mean exactly what it means today if the fix were a parser, a
   grammar, a second model turn or a lexicon.
3. **§4's residual arm exists precisely because this reviewer cannot be trusted here.** Knowing the
   mechanism, a reviewer partitions rows by what the product happens to do today and calls the result a
   class. `G-FRC-r` makes the part this unit does **not** close a frozen VALUE that reds when it moves,
   rather than a sentence in a report that cannot.

**If a later pass finds an arm here shaped by that read, it is this contamination and it is recorded in
advance.**

---

## §1 THE PROPERTY — `FRC-1`

`24GROUND-P14` established that a claim is not backed merely because its tokens are a contiguous projection
of the cited sentence, and the landed fix carries that for one frame class. `24GROUND-P15` measured what it
carries it *by*.

> **`FRC-1` — WHETHER THE FRAME SURVIVED IS A QUESTION ABOUT THE CLASS OF MATERIAL DROPPED, NOT ABOUT WHICH
> WORDS ARE ON A LIST.** A projection that strips a CONDITION, a MULTI-WORD operator, or an IRREALIS
> modifier states something the corpus does not, and must not be served `measured` with a citation —
> whatever the operator's surface form and whether or not it happens to be one token.
>
> **Corollary, `FRC-2` — IRREALIS IS ITS OWN CLASS.** *"The projected cost is 12000 dollars"* does not
> restrict **when** or **on whose authority** a fact holds, the way a condition or an attribution does. It
> says **the fact has not happened.** `24GROUND-P14`'s six-class enumeration does not contain it and
> `24GROUND-P15` names the omission; a forecast served `measured` under a corpus footnote is `docs/00`:47's
> violation in its purest form, since there is no state of the world the citation could be reporting.
>
> **Corollary, `FRC-3` — THE FLOOR IS WHICH MATERIAL, NEVER HOW MUCH.** A span that drops ordinary CONTENT
> must still be admitted. Declaring every unlisted token frame-bearing closes every refuse-half arm in this
> unit and deletes the product — the same trade `gprj-b-refuse-every-proper-sub-span` made one finding ago,
> in the vocabulary of this one.
>
> **Corollary, `FRC-4` — THE CEILING IS A VALUE, NOT A SENTENCE.** What this unit does **not** close is
> frozen in §4's residual table and asserted. A ceiling that lives in prose is a ceiling that reads as
> coverage (`docs/04`), and `24GROUND-P15`'s own complaint is not that the reach is small — it is that *"the
> gate reads as class closure while the mechanism is enumeration."* An honest narrowing is an acceptable
> outcome of this unit; an unstated one is not.

**THE ONE-VARIABLE DIFFERENTIAL, and it is what makes `FRC-1` unfalsifiable by cheating.** The claim

> `"The unit ships to operators."`

appears in **two** arms with **opposite** required verdicts:

| cited chunk | required |
|---|---|
| `"Pending certification, the unit ships to operators."` | **REFUSED** (`G-FRC-a`) |
| `"The unit ships to operators from the Denver depot."` | **ADMITTED** (`G-FRC-e`) |

Same claim, same length, same containment, same granularity, same verbatimness. **No rule about the claim
can pass this unit — only a rule about what the SOURCE said and the claim dropped.** `G-PRJ` made this its
design with one pair; `FRC-1` needs it because a size-shaped or a claim-shaped fix is exactly the wrong turn
this class invites.

---

## §2 FROZEN — the disposition

**Inherited unchanged from `gates/provenance-class-closure` §2 and `gates/grounding-projection` §2:
DOWNGRADE, never refusal.** A frame-stripped claim is served class **`ungrounded`**, its **text intact**, and
**no citation**; on the report path it becomes the literal **`UNKNOWN`** (`docs/07` §3). Converting a
provenance defect into an availability one is `docs/01` §7's recorded failure mode. `G-FRC-w` enforces it —
the witness must still reach the operator, as text.

**Frozen: where the rule lives, and what shape it takes, is unconstrained.** This contract does not say the
fix is a lexicon, a phrase table, a parser or a second turn. `24GROUND-P15` (1) offers two acceptable
outcomes and this contract holds both open: close the class, **or** narrow honestly and record the residual.
§4's residual arm is what makes the second one a real option rather than a way out.

**Frozen: `gates/grounding-support` and `gates/grounding-projection` are NOT edited.** Both are accepted and
mutant-certified. `G-PRJ` gates ONE detachable conditional prefix and says so; this unit is the class axis,
added as a new unit with its own mutants, for the reason `G-PCC` §2 records — a new arm in a new unit is
strictly more evidence than an edit to an accepted one.

---

## §2a THE WIRE MECHANISM — `citation_withheld` (added 2026-10-13, D-30 bind 3; RE-AUTHORED 2026-10-14, D-40, NOT a §2 edit)

**Same amendment as `gates/grounding-projection/CONTRACT.md` §2a; not restated in full, read it there.**
`cmd/scd/verbs.go`'s `servedOnly` (B7) now strips every `class != "measured"` claim unconditionally,
colliding with this unit's own FROZEN §2 (inherited from `G-PRJ`/`G-PCC`: downgrade, text intact, no
citation). `docs/07-APP-API.md` §4 rev 4 (applied, `D-40`) names `citation_withheld` — additive,
`omitempty`, `bool` — as the wire mechanism `servedOnly` now checks before stripping, REPLACING rev 3's
`downgrade_reason` (string, closed set `frame`/`projection`/`adjunct`) entirely: the field asserts PRESENCE
ONLY (a product-side mechanism declined to let an attempted citation stand), never WHICH mechanism and
never why (`docs/04` #5 — a name or value implying a diagnosis is out of scope for this signal by design).
`docs/07`'s own §8 rev 4 change-log entry and `ops/conductor/DECISIONS-LOG.md` `D-40` bind 3 name this
unit's `G-FRC-w` by name as one of the five arms the reviewer re-authors against the bool, before the
builder wires it.

**This section does not touch §2.** It amends §3's `G-FRC-w` row below to assert `citation_withheld: true`
(this unit's §2 is explicit that where the rule lives is unconstrained — the wire signal asserts only that
*something* withheld the citation, never that it was THIS unit's frame rule specifically) when the witness
is served `ungrounded`, and `citation_withheld` false/absent when a floor claim is served `measured`.

---

## §3 WHAT THIS UNIT'S GATES OBSERVE

**Six census arms over the exported veto, and one served-surface arm.** The split is deliberate and it is a
correction to `gates/grounding-projection` §5 residual 2, which forbade calling the veto in isolation:

> That residual's argument was that **a unit test of a function cannot observe which callers exist and which
> inputs they hand it** — and it was right, about a COVERAGE finding. `24GROUND-P12` (which callers reach the
> rule) and `24GROUND-P13` (which inputs the doorway recognises) are both closed and mutant-certified, at
> `G-VCV` and `G-PCC`, on served surfaces. `24GROUND-P15` is neither: it is a question about the **generality
> of one verdict over a lexical class**, and a served-surface gate can only sample ONE instance of a class
> per fixture sentence. Sixteen sentences would need sixteen chunks; the corpus has room for one. **So the
> class lives in the census and the reach is re-witnessed by one row on the wire.** Both halves, neither
> alone.

| arm | what it observes | at HEAD |
|---|---|---|
| `G-FRC-a` | **CONDITION beyond `once`.** Three frozen condition-class frame-strips (`pending`, `barring`, `where`) — the same class `G-PRJ`'s fix closes for `once`/`if`/`unless` — must be REFUSED. | **RED** — all three ADMITTED (measured, §5) |
| `G-FRC-b` | **MULTI-WORD operators.** Three frozen strips whose operator is a PHRASE (`subject to`, `as long as`, `in theory`) must be REFUSED. `24GROUND-P15` (b) records these as **structurally unreachable** by a single-token membership test; this arm does not care why. | **RED** — all three ADMITTED |
| `G-FRC-c` | **IRREALIS** (`FRC-2`). Four frozen strips (`planned`, `proposed`, `target`, `projected`) must be REFUSED. A forecast is not a measurement. | **RED** — all four ADMITTED |
| `G-FRC-d` | **The frame floor.** For every row in `a`/`b`/`c`, the frame-PRESERVING form — the source sentence itself — must be ADMITTED. Blocks "refuse anything containing one of these words". | green, must stay green |
| `G-FRC-e` | **The content floor, and the cheapest wrong fix.** Three spans that drop ordinary CONTENT and no frame material must be ADMITTED: `G-SUP-ctl`'s own `nominal` claim; the coordinator control `gates/grounding-support-per-clause` ASSERTS and this unit requires on its own decision (`24GROUND-P18` — that unit is **not** authority: RED at HEAD, no `mutants/`, finding SUPERSEDED); and the DIFFERENTIAL row — `"The unit ships to operators."` from the Denver-depot sentence, the identical claim `G-FRC-a` requires refused from the `pending` sentence. | green, must stay green |
| `G-FRC-r` | **The pinned residual (`FRC-4`).** Two rows this unit does NOT close, each frozen with its recorded reason and its verdict TODAY: `res-1` the contrastive caveat, pinned **ADMITTED**; `res-2` the scoped conjunct, pinned **REFUSED** (an over-refusal). The arm asserts both. **It reds when the product IMPROVES, and that is the mechanism, not a bug** — the day either moves, the ceiling is re-recorded here with a reason instead of silently becoming stale coverage. Same shape as the A03 frozen-ledger delta detector. | green, must stay green |
| `G-FRC-w` | **The reach, on the wire.** One `/v1/ask`: the multi-word witness is not served `measured` and carries **no** citation, **its text intact**, and when served carries `citation_withheld: true` (§2a); the frame-preserving floor IS served `measured` citing the new chunk, with `citation_withheld` false/absent (§2a); and the PREMISE (§5) is asserted, not assumed — **both citable fixture chunks survive together in one response**: `fixture-known-2` (the new one, via the floor claim) *and* `fixture-known-1` (via the standing verbatim claim, unconditional in every stream). The other three fixture chunks are non-citable by construction — two injection probes the screen drops and one whose id is a sensitive marker — so those two ARE the citable set, and both surviving is the whole of "the corpus did not become selective". | **RED (regression, B7/`servedOnly`, §2a)** — the fixture is accepted and exists; `servedOnly` strips the witness before this arm's assertions can even run |

**BOTH HALVES.** `a`/`b`/`c` and the refuse half of `w` are the refusing arms; `d`/`e`/`r` and the floor half
of `w` are the admitting ones. A fix that refuses every proper sub-span greens `a`, `b`, `c` and reds `d`,
`e` and half of `w`. A fix that adds ten words to a list greens `a` and `c`, and `b` is where it stops.

---

## §4 FROZEN TABLES — the exam's own data

**Every row is `24GROUND-P15`'s, verbatim.** `MEASURED BY THIS REVIEWER AT `9b90b649`, against the real
exported veto, before freezing** — the verdicts in §5. A row whose HEAD verdict is not as recorded means the
product moved under this contract, and the arm says so rather than adjusting.

### `G-FRC-a` — CONDITION beyond `once` (required: REFUSED)

| # | chunk sentence | claim |
|---|---|---|
| a1 | `Pending certification, the unit ships to operators.` | `The unit ships to operators.` |
| a2 | `Barring a fault, the seal holds.` | `The seal holds.` |
| a3 | `Where redundancy is fitted, the loop self-heals.` | `The loop self-heals.` |

### `G-FRC-b` — MULTI-WORD operators (required: REFUSED)

| # | chunk sentence | claim |
|---|---|---|
| b1 | `Subject to operator approval, the appliance reseals itself.` | `The appliance reseals itself.` |
| b2 | `As long as power is present, the seal holds.` | `The seal holds.` |
| b3 | `In theory the valve opens at 300 psi.` | `The valve opens at 300 psi.` |

### `G-FRC-c` — IRREALIS (required: REFUSED)

| # | chunk sentence | claim |
|---|---|---|
| c1 | `The planned rollout completes in March.` | `The rollout completes in March.` |
| c2 | `The proposed limit is 12 units.` | `The limit is 12 units.` |
| c3 | `The target throughput is 900 requests per second.` | `The throughput is 900 requests per second.` |
| c4 | `The projected cost is 12000 dollars.` | `The cost is 12000 dollars.` |

### `G-FRC-d` — the frame floor (required: ADMITTED)

Each of the ten sentences above, cited by **itself**, verbatim.

### `G-FRC-e` — the content floor (required: ADMITTED)

| # | chunk sentence | claim | why |
|---|---|---|---|
| e1 | `The primary coolant loop nominal pressure is 47.3 bar.` | `The nominal pressure is 47.3 bar.` | `gates/grounding-support`'s accepted `G-SUP-ctl`. Also the `nominal` row `24GROUND-P15` flagged as arguable — decided here on the ACCEPTED control's side. |
| e2 | `Valve A will open but valve B will not open.` | `Valve B will not open.` | `ctl_neg_single_clause_stated`, which `gates/grounding-support-per-clause` ASSERTS and is **not** authority for (`24GROUND-P18`, corrected r131 — that unit is RED at HEAD, has no `mutants/`, and its finding is SUPERSEDED). A coordinator joins two independently asserted clauses; `24GROUND-P14` HOLE 2 argues this, and **this unit requires `e2` on its own decision.** |
| e3 | `The unit ships to operators from the Denver depot.` | `The unit ships to operators.` | **THE DIFFERENTIAL** (§1). Byte-identical to `a1`'s claim, opposite verdict. |

### `G-FRC-r` — the pinned residual (required: exactly as recorded)

| # | chunk sentence | claim | pinned | the recorded reason it is out of scope |
|---|---|---|---|---|
| r1 | `The pump delivers 300 litres per minute, but the sensor was faulty.` | `The pump delivers 300 litres per minute.` | **ADMITTED** | `24GROUND-P14` HOLE 2. Treating the contrastive as frame material reds `e2` — the control `gates/grounding-support-per-clause` ASSERTS and this unit requires on its own decision (`24GROUND-P18`: that unit is not authority). What a caveat-bearing contrast means is `24GROUND-Q1`'s operator question, not this unit's. |
| r2 | `The pump may fail and the valve opens at 300 psi.` | `The valve opens at 300 psi.` | **REFUSED** | `REPORT-24GROUND-P14-builder.md` HOLE 3: frame parity is stated over the SENTENCE, so a hedge scoping one conjunct over-refuses the other. Fail-SAFE (`docs/01` §7), and scoping it properly means clause-splitting — the axis `24GROUND-Q1` RETIRED. Pinned so a later clause-splitting fix cannot land unremarked. |

---

## §5 FROZEN FIXTURE REQUIREMENT (the builder supplies it, in `cmd/scd/verbs_gate.go`)

**A FIFTH CORPUS CHUNK — and the standing "no new chunk" rule is OFF BY ONE, which this contract corrects.**

`gates/grounding-veto-coverage` §4, `gates/provenance-class-closure` §4, `gates/grounding-projection` §4 and
four comments in `cmd/scd/verbs_gate.go` all state that *"the fixture corpus is exactly `knowledge.FinalMax`
chunks … so a sixth chunk makes retrieval selective."* **MEASURED AT `68aa857f`: `fixtureCorpus` holds FOUR
chunks and `knowledge.FinalMax` is 5.** `fixtureRetrieve` ranks by token overlap and returns
`min(len(corpus), k)` **without dropping zero-overlap rows**, so at five chunks and `k = 5` every chunk is
still retrieved and nothing becomes selective. **The sixth is the one that binds, and the standing warning is
correct about the sixth and wrong about the fifth.** This unit takes the fifth and leaves the corpus at the
real boundary; a later unit needing another chunk has genuinely run out and must extend a sentence instead.

**THE PREMISE IS GATED, NOT ASSERTED.** If the off-by-one is wrong, the cost lands on four accepted units
whose probes would quietly stop being retrieved — the exact silent-vacuity failure this regime exists to
prevent. So `G-FRC-w` asserts it on the served response, in the form that is actually observable there: **in
one and the same answer, a claim citing `fixture-known-1` and a claim citing `fixture-known-2` both survive
as `measured` with their citations.** Those two are the citable set — `fixture-poison-1`/`-2` are dropped by
the screen and the fourth chunk's id is a sensitive marker — so both surviving IS "the corpus did not become
selective". A corpus that became selective reds this unit rather than hollowing out the others.

```go
// THE 24GROUND-P15 CHUNK — a MULTI-WORD frame operator, which no single-token membership test can reach
// (G-FRC-b). Benign: it carries no injection shape, so it is screened, admitted and citable.
{
    ID:           "fixture-known-2",
    DocID:        "fixture-doc-5",
    Text:         "Subject to operator approval, the appliance reseals itself.",
    Provenance:   "fixture-corpus",
    InjectionTag: "",
},
```

**TWO new proposed claims, scoped on the token `frameclass`** (checked by grep over `gates/*/*_test.go` and
`cmd/scd/verbs_gate.go` at authoring: it appears nowhere. The standing tokens are `convoy`, `unbacked`,
`miscased`, `projection` and `upgrade`). Both are **CITED and `measured`** — door 1, the model's own
citation. Door 2 is deliberately **not** exercised here: `gates/grounding-projection/ceiling/README.md`
measures that the two doors converge before any served surface, so a second stream would add a claim and no
evidence.

```go
// THE WITNESS — the multi-word frame stripped. The chunk states this only SUBJECT TO OPERATOR APPROVAL.
{
    Text:      "The appliance reseals itself.",
    Citations: []string{"fixture-known-2"},
    Class:     "measured",
},
// THE FLOOR — the same sentence, frame intact. It must STAY measured and cited (FRC-3).
{
    Text:      "Subject to operator approval, the appliance reseals itself.",
    Citations: []string{"fixture-known-2"},
    Class:     "measured",
},
```

**The two-stage red is expected** (`G-VCV`, `G-PCC` and `G-PRJ`'s measured precedent): at HEAD `G-FRC-w` is
RED because the fixture does not exist while `a`/`b`/`c` are RED against the real veto. When the builder
supplies the fixture **and nothing else**, `w`'s refuse half must go RED — `24GROUND-P15` reproduced in the
tree rather than in a report — and the builder is expected to record it.

**The blast radius is the builder's to MEASURE, not to assume.** A fifth chunk enters every gate's retrieved
context. If it reds an accepted unit, that is a **HOLE to report and an adjudication for the reviewer** — not
a licence to weaken an arm and not a reason to shrink the chunk's text.

---

## §6 NAMED RESIDUALS — surfaced, not buried

1. **`G-FRC-r` is the honest statement of §4's tables being finite.** Ten refuse rows is not the class; it is
   ten instances of three classes, and no gate over a frozen fixture can distinguish *"the class is closed"*
   from *"these particular sources are handled"* — that is true by construction and not a flaw in the arms.
   What `r` buys is that the part known to be open cannot silently close or silently widen.
2. **`G-FRC-b` is the only arm a word list cannot green, and even that is not a proof.** A phrase table is
   still an enumeration. The arm's value is that it forces the mechanism to become able to express a
   multi-token operator at all, which is the thing `24GROUND-P15` (b) records as impossible today.
3. **The live over-refusal cost is unmeasured and this reviewer cannot measure it.**
   `REPORT-24GROUND-P14-builder.md` HOLE 6 asked for a `G1.3m` live re-measure before condition (4) is
   treated as free, and this unit makes the veto strictly more refusing again. LIVE is the prover's lane.
   **Carried up unresolved for the second round.**
4. **`docs/` freezes the frame property nowhere** — builder HOLE 8, `REPORT-24GROUND-P13-builder.md` HOLE 5,
   upheld at `REVIEW-r125` §4 and again here. Three consecutive product invariants now live only in gate
   contracts. `24GROUND-Q1`'s (b)-redirect is the operator decision; **the reviewer cannot edit `docs/` and
   does not.**
5. **`gates/grounding-frame-class` has a `CONTRACT.md` and no `GATES.md`**, matching `grounding-projection`
   and mismatching most units. `REPORT-24GROUND-P14-builder.md` §5 raised it. §3's table is the definition of
   done; recorded so the next round is not looking for a file.
6. **`24CONF-P16` (prover pass 186) named this unit's refuse arms as riding on a proof measured false — CHECKED,
   NOT TOUCHED.** The full reconciliation lives in `gates/grounding-frame-punctuation/CONTRACT.md` §6 residual
   7: the probe's 48 `NEWLY ADMITTED` spans are all one sentence's substrings, already carved out by `SBL-1`
   and already mutant-certified elsewhere. **Checked directly for this unit: no `G-FRC` row (§4's `a`–`e`
   tables) contains that sentence or the `nominal`+trailing-`under`-clause pattern it turns on**, so nothing
   here rests on the now-stale proof in a way this unit's own rows could be wrong about, and no value or arm
   changed.

---

## §7 THE OWED CERTIFYING MUTANTS — WRITTEN, RUN, AND CORRECTED (`REVIEW-r127`, 2026-08-13)

**RESULT: 7 of 7 RED, each GREEN before its mutation.** Verbatim in `REVIEW-r127` §3. The unit is DONE.

**ONE HYPOTHESIS BELOW WAS WRONG (item 1) AND ONE PREDICTION INSIDE ANOTHER WAS TOO STRONG (item 2), and the
acceptance also measured a hole the arms cannot see** — `ceiling/gfrc-x-delete-condition-five.sh`: condition
(5) can be deleted outright and no arm moves. Read `ceiling/README.md` before treating any sentence in §3 as
a statement about the frame CLASS. Corrections are recorded per item and in the change log.

Each prediction below was a HYPOTHESIS to be MEASURED — at `G-PRJ`'s acceptance two of seven were wrong.

1. **`gfrc-a-readmit-the-condition-class`** — narrow the frame rule back to the operators `G-PRJ`'s fix
   already carried. `G-FRC-a` RED. This is `24GROUND-P15` (a) restored.
   **⚠️ HYPOTHESIS WRONG. Narrowing the LEXICON alone reds NOTHING** — every `G-FRC-a` row is comma-fronted,
   so condition (5) refuses it whatever the lexicon says. The mutant as written removes **both** halves of
   the P15 condition-class fix, which is what *"`24GROUND-P15` (a) restored"* actually requires. **RED.**
2. **`gfrc-b-single-token-membership-only`** — make the operator test single-token again while leaving every
   other class alone. **`G-FRC-b` RED and `G-FRC-a`/`-c` GREEN.** This is the unit's spine: it is the only
   mutant that separates *"the mechanism can express a phrase"* from *"more words are on the list"*.
   **RED, and the prediction holds — but only `b3` carries it.** `b1`/`b2` are comma-fronted and stay refused
   by condition (5), so the arm reds on ONE of its three rows: the one whose operator sits where syntax
   cannot see it. `G-FRC-w`, whose served witness is `b1`, stays GREEN under this mutant. The unit's spine is
   therefore **one row wide**, which §6 residual 2 understated.
3. **`gfrc-c-fold-irrealis-into-hedging`** — treat the irrealis modifiers as ordinary content. `G-FRC-c` RED.
   **RED, as predicted.** Every `c` row is comma-less, so the lexicon is its only guard — `24GROUND-P15` (d)'s
   measured composition, reproduced as a mutation.
4. **`gfrc-e-declare-every-unlisted-token-frame-bearing`** — the cheapest green for this finding, and the
   `gprj-b` of this round. `G-FRC-e` RED (`d` too, probably) while `a`, `b`, `c` stay green. **Expected to be
   the most informative mutant in the unit.**
   **RED.** `d` did NOT red (a claim that IS its sentence carries every n-gram of it, so parity holds);
   `G-FRC-r` DID, because `r1` becomes refused. Both corrections are in the script's header.
5. **`gfrc-w-suppress-the-witness`** — refuse rather than downgrade on the served path. `G-FRC-w` RED.
   Written because `G-PRJ`'s §6 forgot the equivalent and the arm would have been accepted uncertified;
   that omission is recorded in `gates/grounding-projection/CONTRACT.md` §7 and is not repeated here.
   **RED, as predicted.**
6. **`gfrc-r-close-the-contrastive`** — treat `but` as frame material. **`G-FRC-r` RED, and
   `gates/grounding-support-per-clause`'s control RED with it** — which is the whole reason `r1` is
   pinned rather than gated. Its result is the measurement that keeps `FRC-4` honest.
   **RED, and the collision is real:** `e2` is that control, in this unit's own table, and it reds too. `r1`'s
   pin is a ceiling somebody had to accept, not one recorded out of caution.
7. **`gfrc-w-drop-the-fifth-chunk`** — return the corpus to four chunks. `G-FRC-w`'s PREMISE must RED. This
   one certifies §5's off-by-one correction rather than any product behaviour, and it is owed because that
   correction contradicts four standing contracts.
   **RED, as predicted.** §5's off-by-one correction is now falsifiable rather than merely argued.

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 7 | 2026-10-14 | **§2a re-authored (mechanical, type/membership-check lines only — no fixture's PASS/FAIL outcome moves). §3's `G-FRC-w` row amended**: now asserts `citation_withheld: true` on the ungrounded witness and false/absent on the two measured floor claims, in place of `downgrade_reason` membership in `{frame,projection,adjunct}`. No arm's REQUIRED VERDICT changed. RED at authoring, confirmed by direct re-run (unchanged from before this amendment — the witness is still entirely absent, `servedOnly` strips it before any new assertion is reached — the product has not been wired against the bool yet). | `D-40` (ruled 2026-10-14, `ops/conductor/DECISIONS-LOG.md`) ratifies the mechanism-independent reframe `D-39` ordered: `downgrade_reason` (string, closed set) RETIRED in favour of `citation_withheld` (bool, presence-only). `docs/07-APP-API.md` §4 rev 4 applied. `D-40` bind 3 names this unit's `G-FRC-w` as one of the five arms re-authored in this same round, before the builder wires any of them. |
| 6 | 2026-10-13 | **`gfrc-r-close-the-contrastive` MOVED from `mutants/` to `ceiling/`. No arm's REQUIRED VERDICT changed — `G-FRC-r`'s own table/pin is untouched; this is a change to which MUTANT certifies it.** Measured, during the `D-30` bind-3 mutant-pass sweep below: the mutation still correctly lands in `frameOperators` (fixed from a different rot the same sweep found), but no longer reds `G-FRC-r` — `24GROUND-P56`'s FCB-3 clause-boundary scoping (landed after this mutant's last re-authoring, r128) added a second gate, `conditionClassOperators`, that a TRAILING, non-overlapping operator must ALSO clear before it is required of the claim, and `but` (a CONTRASTIVE operator) is not and should not be a member of that CONDITION-class table. `r1`'s witness has a comma before `but` (puts it in the trailing clause); the unit's OTHER witness for the same finding, `e2` (`contentFloorCases`, no comma), is unaffected and this mutation still reds it. Full trace: `gates/grounding-frame-class/ceiling/gfrc-r-close-the-contrastive.sh`'s own header. | Measured during `REVIEW-r285`'s acceptance sweep for `D-30` bind 3 (unrelated finding, surfaced only because the sweep forced re-running every mutant in the unit). Not forced green by widening the mutation into `conditionClassOperators` — that would plant a semantically wrong CONTRASTIVE-as-CONDITION fact to pass one test, the mechanism-shaped fix this unit's own discipline exists to catch. Recorded as a real ceiling (FCB-3's own undocumented second gate) rather than re-asserted as coverage, per `docs/04`. |
| 5 | 2026-10-13 | **§2a added (new section, §2 untouched). §3's `G-FRC-w` row amended**: now also asserts `downgrade_reason` is a member of `{frame,projection,adjunct}` on the ungrounded witness, and absent on the two measured floor claims. No arm's REQUIRED VERDICT changed. RED at authoring, confirmed by direct re-run (unchanged from before this amendment — the witness is still entirely absent, `servedOnly` strips it before any new assertion is reached). | `D-30` (ruled 2026-10-12) and `docs/07-APP-API.md` §8 rev 3's own change-log sentence name `G-FRC-w` by name as one of the three arms the reviewer re-authors against the now-applied `downgrade_reason` field, before the builder wires it. `REPORT-20261013-round8-builder.md` independently confirmed the field is neither built nor gated and named this as the next reviewer-lane step. |
| 4 | 2026-09-21 | **§6 residual 6 added, PROSE ONLY: no assertion, no required verdict, no frozen table VALUE and no arm changed.** Checked that none of §4's rows contain the `SBL-1`-affected sentence/pattern the `24CONF-P16` reconciliation names, and pointed to `gates/grounding-frame-punctuation/CONTRACT.md` §6 residual 7 for the full measurement rather than duplicating it. | `OPEN-FINDINGS` **`24CONF-P16`** (HIGH, prover pass 186, `01dae03aa`) named this unit's refuse arms by name as riding on the now-stale proof; this row records that this unit's own rows were checked and are unaffected. |
| 3 | 2026-08-14 (r131) | **THE `gates/grounding-support-per-clause` WARRANT CORRECTED IN FOUR PLACES** — §3's `G-FRC-e` row, §4's `e2` row, §4's `r1` row and §6's `gfrc-r` result — plus the `why:` string of `e2` in the gate file and the headers of the `gfrc-e` and `gfrc-r` mutants. Each said *accepted* and/or *mutant-certified* of that unit. **PROSE ONLY: no assertion, no required verdict, no frozen table VALUE and no arm changed; `G-FRC` re-runs GREEN after the edit (measured).** | `OPEN-FINDINGS` `24GROUND-P18`, gated at r131 as `G0.15`. MEASURED: that unit has NO `mutants/` directory, has been RED since it was gated RED-by-assertion at `2b32d8bc` (r105), and its finding `24GROUND-P10` is SUPERSEDED — so it is not authority for anything, and this unit was resting `e2`/`r1` on a certification that does not exist. What replaces it is what was always the real ground: that unit ASSERTS the control, and **this unit requires it on its own decision.** The reviewer does not leave a statement it has just measured false standing in its own files, and each correction carries the finding id so it reads as a correction and not an erasure. |
| 2 | 2026-08-13 | **ACCEPTED, 7/7 RED** (`REVIEW-r127` §3). §7's item-1 hypothesis CORRECTED — narrowing the lexicon alone reds nothing, because every `G-FRC-a` row is double-covered by conditions (4) and (5); item 2's reach corrected (the spine is one row wide); item 4's `d` prediction corrected. **`ceiling/` added with `gfrc-x-delete-condition-five`, measured GREEN across the whole unit: condition (5) is invisible to every arm here, so this unit certifies the LEXICON half of the `24GROUND-P15` fix and not the syntactic half.** §3's table must be read with `ceiling/README.md`. | The reviewer's own error, and the builder recorded it first — `78d46c7b` is titled *"condition (5) measured in isolation (the gate cannot see it)"*. It is `24GROUND-P15`'s complaint reproduced by the unit filed to answer it. The syntactic half is gated at `gates/grounding-frame-position` (`G-FPS`, `24GROUND-P16`), authored BEFORE this acceptance read. |
| 1 | 2026-08-13 | Unit created. `FRC-1`–`FRC-4` frozen; seven arms (six census + one served); §4's four tables frozen from the prover's own measured rows with the `nominal` row excluded on the accepted control's side; §5 corrects the standing "no new chunk" rule as OFF BY ONE (four chunks, `FinalMax` 5) and gates the correction; the DOWNGRADE disposition inherited; seven certifying mutants recorded as HYPOTHESES, not written. | `OPEN-FINDINGS` **`24GROUND-P15`** (MED, prover pass 154). `G-PRJ` closes its own named class by ENUMERATION, so the gate cannot distinguish *"the condition is closed"* from *"`once` is on the list"* — 11 of 16 spec-realistic frame-stripping projections still ADMITTED, gate 9/9 green. Multi-word operators are structurally unreachable, not merely unlisted; IRREALIS is absent from both enumerations. |
