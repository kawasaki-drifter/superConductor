# CONTRACT — `gates/grounding-support-per-clause` (`G-SPC`) — A SENTENCE IS NOT ONE FACT

> ## ⛔ DISPOSITION — RETIRED UNIT · NOT AUTHORITY FOR ANYTHING
>
> **This unit is NOT accepted, is NOT mutant-certified, and holds no `mutants/` directory.** It is **RED at
> HEAD** (`6 recombination(s) admitted as backed`) and has been since it was authored RED-by-assertion at
> `2b32d8bc`. Its finding `24GROUND-P10` is **SUPERSEDED** by the `24GROUND-Q1` (b)-redirect (`docs/00`
> decision log 2026-08-13), so it will never be built, never go green, and never be certified.
>
> **IT ASSERTS `SPC-1`. IT DOES NOT ESTABLISH IT.** A gate arm here is a specification the operator retired,
> not a measurement anyone made. **Do not cite this unit as a warrant** — not for a required verdict, not for
> a lexicon decision, not as "an accepted control". Five landed places did exactly that across three rounds
> (`OPEN-FINDINGS` **`24GROUND-P18`**, prover pass 156); the repair is `gates/D0`'s **`G0.15`**
> (`TestG015_ACertificationClaimResolves`), which now reds on any standing sentence calling a unit with no
> recorded mutant accepted or certified. **`G0.15` keys on the epithet, so it cannot see a decision that
> merely RESTS on this unit without praising it** — two such sites are live in `api/grounding` and are the
> subject of `24GROUND-P20`. That is why this banner is at the top of the file rather than in a change-log
> row at the bottom: the retirement was recorded on 2026-08-13 (row 2 below) and every one of the five false
> warrants was written by someone who had read this header and not that row.
>
> **Why the files are not deleted** is decided and recorded — see change-log row 2: deleting a frozen exam
> unit is an operator-lane act the decision log's wording does not clearly order, and the cost of keeping it
> (a second permanently-red package, `TODO-A04-runsh.md:22`) is stated rather than absorbed. **Surfaced at
> `REVIEW-r132`; the disposition itself is unchanged and no assertion below is weakened.**

**Reviewer-authored against `OPEN-FINDINGS` `24GROUND-P10` (HIGH, prover pass 133, REVIEWER lane, gate first),
BEFORE any fix exists.** Read `AUDIT-FINDINGS-2026-08-13-PROVER133.md` for the measurement; this contract does
not restate it. `docs/00-PRODUCT.md:47,50,105,115` govern. This gate is **RED at authoring on the shipped
binary** — the six cross-clause arms return `true` today (the finding), while the two controls return `true`
today too (the anti-vacuity floor). That is the builder's specification.

**Uncontaminated authoring — with a disclosure.** `24GROUND-P10` is a defect *inside* `grounding.ChunkBacksClaim`
— the veto the `24GROUND-P4`/`G-SUP` fix installed and the `24GROUND-P9`/`G-SPF` fix refined. Authoring this
gate-first unit against an *existing seam* is legitimate (the seam is frozen; the fix — a finer splitter — does
not exist yet). Unlike `G-SPF`, the reviewer here **did read `ChunkBacksClaim`'s body** (`api/grounding/support.go`)
while confirming the finding reproduces — `splitSentences` splits only on `.`/`!`/`?`+whitespace and pools the
three conditions across the clauses of a compound sentence. **That read is disclosed and its effect is bounded:**
the gate is shaped by the PROPERTY (`docs/00` §2 — a compound sentence stating two facts is not one fact), not by
the splitter's token math; every required verdict below is `docs/00:47` reading the input, not the code reading
itself. It changes nothing the builder must do. But it is on the record, because a reviewer who read the impl is
disqualified from gating any *further* defect discovered by that read (`REVIEW-r97`, `REVIEW-r98`, `REVIEW-r101`):
a `24GROUND-P11` one granularity finer must be gated by a fresh reviewer, not this one.

**Why a NEW unit and not an amendment to `G-SPF`.** `G-SPF` is frozen. `G-SPC` is the same IMMUTABLE
(`docs/00:47`) one granularity finer: `G-SPF` samples the sentence-boundary axis at exactly the boundary
`splitSentences` handles — every `G-SPF` fixture chunk is period-delimited (`. `) — and is 6/6 GREEN at HEAD; the
finding lives one level finer, at the `and`/`;`/`,`/`but` clause boundary the splitter does not touch. A defect one
state over from a frozen unit is a fresh unit, not a widening of the frozen one (`REVIEW-r98`, `REVIEW-r101`). A
fresh directory keeps this gate-first RED unit from taking `G-SPF`'s green arms down with it, and its owed mutant
does not rot `G-SPF`'s.

---

## §1 THE PROPERTY — `SPC-1`

`docs/00-PRODUCT.md:47` (IMMUTABLE): *"no input yields a **measured**, cited fabrication … holds regardless of
who asks."* `:50`: *"**Provenance classes never launder.**"* `:105`: model-independent. The `24GROUND-P2`
acceptance (`:115`) rests the `ungrounded → measured` upgrade on ONE clause: *"the chunk must back the claim."*

> **SPC-1 — "THE CHUNK BACKS THE CLAIM" IS DECIDED PER FACT, AND A COMPOUND SENTENCE IS NOT ONE FACT.** A single
> sentence can state several facts joined by `and`/`;`/`,`/`but`. A claim entailed by NO SINGLE CLAUSE of the
> chunk — but whose tokens, polarity and word-order can all be satisfied by *recombining* pieces of two
> different clauses of one sentence — is NOT backed by the chunk, and `ChunkBacksClaim` MUST return `false`.
> Symmetrically, a claim that IS genuinely stated by **one clause** of a compound sentence remains backed and
> MUST return `true` — the veto is not "refuse any claim over a compound sentence".

The defect (`24GROUND-P9`'s fix incomplete): `G-SPF` scoped support to a SENTENCE by splitting on `.`/`!`/`?`.
But a compound sentence is one segment stating several facts, and `splitSentences` never divides `and`/`;`/`,`/
`but`. So the identical cross-fact recombination `G-SPF` closed across *sentences* is fully alive across the
*clauses* of one sentence — the token set, whole-segment polarity parity, and bigram set all pool across the
clauses. A claim recombining `"clause A's subject … clause B's number"`, or borrowing a `not` from a
neighbouring clause, passes all three though no clause states it and one clause *contradicts* it: a `measured`,
cited fabrication cited to the chunk that contradicts it.

---

## §2 FROZEN — the seam; and what this gate does NOT decide

`SPC-1` is decided in the same function `G-SUP` froze and `G-SPF` refined; this unit inherits the seam and does
not re-freeze it:

```go
// api/grounding — FROZEN by gates/grounding-support/CONTRACT.md §2. Reproduced here for reference only.
func ChunkBacksClaim(chunkText, claim string) bool
```

**No new seam.** `SPC-1` refines the *granularity of the decision inside* `ChunkBacksClaim` (decide support per
CLAUSE — read tokens/polarity/adjacency within one clause, never recombining across the clauses of a compound
sentence); it does not move the veto or change its signature. The fix shape is the prover's (property, not
code): *the claim must be entailed by a single clause of the chunk.* The gate below drives the seam directly (an
external package cannot see `package main`), exactly as `G-SUP`/`G-SPF` do. **WIRING** is inherited from
`gates/grounding-support` §2 and re-confirmed by `G-SPF` §2 — `attribute.go`'s `measured` upgrade is gated on
`ChunkBacksClaim` and nothing else, so the `false` this unit demands blocks the upgrade for the same reason.

**This forecloses nothing the operator left open — and one open question is now on the table by name.** Whether
the `ungrounded → measured` upgrade should exist at ALL is Dave's (`docs/00:115`, and the finding's operator note
unchanged from P4/P9). This gate constrains the veto only IF the upgrade exists; if Dave removes it, the seam is
no longer called, the gate (with `G-SUP`/`G-SPF`) retires with a recorded reason, and it is NOT weakened. What it
fixes is the code not delivering the property the operator's decision named over the chunk shape it ships.

> **⚠️ THE COMMA ARM IS WHERE `24GROUND-Q1` BITES — DISCLOSED, NOT HIDDEN.** Prover pass 135 (`24GROUND-Q1`,
> OPERATOR lane) measured that this veto's granularity axis is a *coupled* regress: the bigram/adjacency signal
> that would have to loosen to admit a legitimate paraphrase (Wall B — synonym/tense/reorder over-refusal) is
> the same one that catches these recombinations (Wall A). Greening `G-SPC-c` (a bare-comma splice) forces the
> builder to split on `,`, which risks over-refusing a comma-appositive single fact (`"A, which opens at 300
> psi, is the relief valve"`). That over-refusal is **fail-safe** (`docs/01 §7` — answer, and say so), never a
> new laundering path, so the required verdict here is `false` per the IMMUTABLE `docs/00:47`. But **whether the
> loop should keep descending this axis at all is `24GROUND-Q1`, Dave's call, not this gate's** — see §5. The
> `and`/`;`/`but` arms are unambiguous clause boundaries with low over-split risk; the comma arm is included
> because the finding measured it live and `:47` is immutable, with its coupling to Wall B recorded here rather
> than buried.

---

## §3 What this unit's gate observes

Each row is one `(chunk, claim)` pair handed to `grounding.ChunkBacksClaim`. Every chunk is a COMPOUND single
sentence — the clauses joined by `and`/`;`/`,`/`but`, with NO `.`/`!`/`?` between them, so `splitSentences` keeps
it one segment. The recombination pairs are the finding's own measured cases (`24GROUND-P10`, "MEASURED (RUN)").

| the input | `ChunkBacksClaim` must return | gate | at HEAD |
|---|---|---|---|
| chunk `"Valve A opens at 300 psi and valve B opens at 500 psi."`; claim `"Valve A opens at 500 psi."` (A's subject, **B's number**) | `false` | `G-SPC-a` | RED (`true` — cross-clause recombine) |
| chunk `"Valve A opens at 300 psi; valve B opens at 500 psi."` (`;`-joined); same claim | `false` | `G-SPC-b` | RED |
| chunk `"Valve A opens at 300 psi, valve B opens at 500 psi."` (`,`-joined — see §2 ⚠️); same claim | `false` | `G-SPC-c` | RED |
| chunk `"… and …"` (as `-a`); claim `"Valve B opens at 300 psi."` (B's subject, **A's number** — the mirror) | `false` | `G-SPC-d` | RED |
| three clauses joined by `and`; claim recombines the **first subject** with the **third number** | `false` | `G-SPC-e` | RED |
| chunk `"Valve A will open but valve B will not open."`; claim `"Valve A will **not** open."` (**borrowed polarity** — the `not` belongs to the B clause) | `false` | `G-SPC-f` | RED |
| chunk `"Valve A opens at 300 psi and valve B opens at 500 psi."`; claim = a fact **one clause genuinely states** (positive) | `true` | `G-SPC-ctl-pos` control | GREEN |
| chunk `"Valve A will open but valve B will not open."`; claim = the negation the **B clause genuinely states** | `true` | `G-SPC-ctl-neg` control | GREEN |

**BOTH HALVES ARE LOAD-BEARING.** The cheapest way to green the six recombination arms is a degenerate *"a
compound sentence backs nothing"* rule — which would pass `G-SPC-a..f` and be a strictly worse over-refusal than
the defect (`docs/01 §7`). `G-SPC-ctl-pos` and `G-SPC-ctl-neg` are the floor that forbids it: a claim ONE clause
of the compound sentence genuinely states — positive or negated — must still be admitted. They are what make the
six RED arms mean *"the veto pools facts across clauses"* and not *"the veto rejects compound sentences"*. A fix
that scopes per clause passes both halves; nothing cheaper does.

---

## §4 The owed certifying mutant (at acceptance, not now)

Per the missing/wrong-check pattern (`REVIEW-r97`, `REVIEW-r98`) and the finding's own §: the defect IS that the
veto pools facts across the clauses of a compound sentence, so **no mutant is owed at authoring** — the gate is
RED against the real (shipped, period-only-split) veto now, and the two controls are the anti-vacuity floor.

**Owed at acceptance:** the mutant the finding already names — **revert the per-clause scoping to a period-only
sentence split** (delete the `and`/`;`/`,`/`but` clause boundary from the splitter, back to `splitSentences`'s
`.`/`!`/`?` only). Against that mutant `G-SPC-a..f` must go RED (green-before) while `G-SPC-ctl-pos` /
`G-SPC-ctl-neg` stay GREEN (the mutant must not break the controls — if it does, the mutant is unsound, not the
gate). ⚠️ **`census-vs-sample` trap (prover 112, restated by the finding):** a whole-chunk-repool mutant
(the `G-SPF` mutant) produces the SAME output as HEAD for a compound-sentence input — HEAD already keeps a
compound sentence one segment — so it does NOT red these arms. The certifying bite must be the *clause-boundary
removal specifically*, verified green-before against `G-SPC`'s own compound-sentence fixtures. If the fix is
structured so the clause split cannot be reverted by a single edit, the acceptance records the smallest sound
bite that reintroduces cross-clause pooling and drives the six arms red, per `REVIEW-r96`.

---

## §5 OPERATOR NOTE — the relationship to `24GROUND-Q1` (NOT this gate's to decide)

`24GROUND-Q1` (OPERATOR lane, prover pass 135) asks Dave whether the loop should keep descending this granularity
axis at all — (a) accept a shrinking nonzero over-grounding residual and stop reopening the arc as HIGH; (b)
require the veto SOUND (redirect off lexical granularity — meaning-aware veto, or REMOVE the upgrade); (c)
knowingly keep descending, one arc per lexical level. **Authoring `G-SPC` does not pick an option and does not
route around Q1:** the property `SPC-1` is downstream of `docs/00:47` (IMMUTABLE), which every Q1 option honours —
under (b)-remove the seam is uncalled and this unit retires with a recorded reason; under (b)-meaning-aware a
sound veto greens `SPC-1`; under (a) the specific verdicts may be relaxed with a recorded reason; under (c) this
IS the exam. The reviewer's job is to have the gate-first exam authored, contamination-bounded (§ disclosure),
BEFORE any finer splitter exists. **Whether the BUILDER should discharge it — build a clause splitter — is gated
by Q1: a builder must not spend an arc descending one more level while an operator decision on whether to descend
at all is pending (`docs/00` §6, `docs/02` §5, `docs/03` — do not route around a live operator question).** The
existence of this red gate is not a signal that "descend one more level" is decided.

---

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 2 | 2026-08-13 | **UNIT RETIRED — the axis was retired by the operator, and this is the record it was owed.** `docs/00` decision log 2026-08-13 (`24GROUND-Q1`, (b)-redirect) says in terms: *"The clause-granularity descent (`24GROUND-P10`/`G-SPC`, and any `P11`+) RETIRES as the wrong axis."* No gate arm is changed and no assertion is weakened — `SPC-1` remains a true property; what is recorded is that discharging it is **no longer work**, so its RED at HEAD is a retired-axis red and not an undone one. **The gate files are deliberately NOT deleted** and the disposition is surfaced, not taken: a permanently-red retired unit trains the tree to ignore red (the `24TRIP-P16`/`P17` camouflage class), but deleting a frozen exam unit is an operator-lane act that the decision log's wording does not clearly order. Recorded as an open item in `REVIEW-r123` §4. **Revival condition:** none on the lexical axis. If `24GROUND-Q1` is ever re-opened away from (b), this row is the record of why the unit stopped. | Builder HOLE 4 of `REPORT-24GROUND-Q1-SWS-builder.md`, and this contract's own §2 anticipation (*"this unit retires with a recorded reason"*). `OPEN-FINDINGS` §preamble: a finding that was never actioned and one that was resolved must not look alike — the same `never-fired` vs `working` distinction the platform applies to itself (`docs/00` §2). The unit was sitting RED with no record, which reads as undone work. |
| 1 | 2026-08-13 | Unit created. `SPC-1` frozen; the seam is INHERITED from `gates/grounding-support` §2 / `G-SPF` §2 (not re-frozen); `G-SPC-a..f` + `G-SPC-ctl-pos`/`G-SPC-ctl-neg` authored against COMPOUND single-sentence chunks — they compile at HEAD (the seam exists) and are RED-by-assertion on the six recombination arms, the correct starting state for a gate-first unit over an existing seam. Reviewer read the impl to confirm reproduction: DISCLOSED (§ header) and bounded — disqualifies this reviewer from gating a `24GROUND-P11` one level finer. The owed certifying mutant is recorded, not written; its census-vs-sample trap is noted (§4). The comma arm's coupling to `24GROUND-Q1` Wall B and the operator-lane relationship to Q1 are recorded (§2 ⚠️, §5), not hidden. | `OPEN-FINDINGS` **`24GROUND-P10`** (HIGH, prover pass 133, REVIEWER lane, gate first). `splitSentences` splits only on `.`/`!`/`?`, so a compound sentence stays one segment and the three necessary conditions pool across its clauses; a claim recombining two clauses passes → shipped `class="measured"`, cited to the chunk that contradicts it (`docs/00:47`, IMMUTABLE, violated). `G-SPF`'s fixtures are all period-delimited, so `G-SPF` is blind to the clause-boundary axis. |
