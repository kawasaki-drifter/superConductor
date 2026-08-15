# CONTRACT — `gates/grounding-segmentation` (`G-SEG`) — A FACT BOUNDARY MAY NOT BE DECIDED BY WHETHER ITS AUTHOR TYPED A FULL STOP

**Reviewer-authored against `OPEN-FINDINGS` `24GROUND-P23` (HIGH, prover pass 167), gate-first, ROUTED under
the operator's 2026-08-15 `24INTENT-Q8` ruling** (`OPEN-FINDINGS.md` line 196: *"`24GROUND-P23` is
APPROVED — a bounded segmentation fix … further lexical-axis hardening beyond `P23` is not to be routed
without an explicit operator decision"*). `docs/00-PRODUCT.md:47` governs. Read the `24GROUND-P23` row body
for the finding; this contract does not restate it, and every number below was taken by this author's own
run at `8681be06`.

**SCOPE, STATED SO IT CANNOT DRIFT: this unit is the segmentation defect only** — where a chunk's facts are
divided for the per-fact veto `24GROUND-P9` established. It does not touch `negationCount`'s ASCII-only
apostrophe gap (`24GROUND-P22`'s sibling, `24GROUND-P24`), which the operator's ruling explicitly parks. A
fix that also happens to normalise a marker lexicon is not disqualified by that fact alone, but nothing in
this contract asks for one, and `24GROUND-P24` stays a separate, unrouted row.

---

## §0 CONTAMINATION — declared first

**`api/grounding/support.go`'s `splitSentences` AND `ingestion/ingest.py`'s chunker WERE BOTH READ BY THIS
AUTHOR BEFORE WRITING THIS CONTRACT** — that is how the finding names them, and re-deriving the same read
under a different name would be theatre, not independence. What was NOT read, and is not: any candidate fix.
No line of a repaired `splitSentences` exists yet. The mitigation is structural, not a promise, matching
`gates/grounding-negation-count/CONTRACT.md` §0's strength:

- **No arm names a mechanism.** Not a function, a delimiter character, a regex, or a parser. Every arm is a
  (chunk, claim) pair and a verdict.
- **Every member is GENERATED** from a `family` — two flat one-fact clauses, one hedge phrase — never
  authored by hand per-case (`REVIEW-r137`). `G-SEG-f` asserts the generation mechanically.
- **The hedge vocabulary is drawn from `support.go`'s OWN lexicon** (`scopeAdjunctHeads` /
  `frameOperators`), not invented — §7 records the one place that cut both ways.
- **The families span four unrelated specification domains** (valve pressure, pump flow, bearing torque,
  sensor threshold) and two hedge classes (ATTRIBUTION — "according"; AUTHORITY — "per"), so a fix keyed to
  one domain's vocabulary or one hedge word closes at most a quarter or a half of the table.

---

## §1 THE PROPERTY THIS UNIT FREEZES

> **A CHUNK'S FACT BOUNDARY MAY NOT BE DECIDED BY WHETHER ITS AUTHOR TYPED A FULL STOP. A CLAIM THAT
> RECOMBINES ONE LINE'S SUBJECT WITH ANOTHER LINE'S VALUE MUST BE REFUSED; A CLAIM ONE LINE STATES FLATLY
> MUST BE ADMITTED EVEN WHEN A NEIGHBOURING LINE CARRIES A HEDGE OR LACKS A TRAILING PERIOD.**

**MEASURED AT `8681be06` BY RUN, before a line of this contract was written** — `ChunkBacksClaim`, four
families, two unpunctuated renderings each (a markdown bullet list and a plain wrapped pair, the two shapes
`ingest.py`'s blank-line-only chunker actually produces):

| family | cross-line claim | bulleted | plain | punctuated control |
|---|---|---|---|---|
| `valve` | `Valve A opens at 900 psi` | **ADMITTED** | **ADMITTED** | refused |
| `pump` | `Pump 1 delivers 180 litres each minute` | **ADMITTED** | **ADMITTED** | refused |
| `bearing` | `The main bearing is torqued to 60 Nm` | **ADMITTED** | **ADMITTED** | refused |
| `sensor` | `The intake sensor trips at 95 C` | **ADMITTED** | **ADMITTED** | refused |

`- Valve A opens at 300 psi\n- Valve B opens at 900 psi` **backs** `Valve A opens at 900 psi` — this line's
subject with the next line's value. **8 of 8 renderings ADMIT a false cross-line recombination; the
punctuated twin of every one of the same four facts already REFUSES it, today, with no fix at all** — the
only variable is the boundary mark.

**AND THE SAME SHAPE INVERTS THE OTHER WAY.** Hedge line 1 only (`According to the draft manual, Valve A
opens at 300 psi\n- Valve B opens at 900 psi`) and cite line 2's own flat, unhedged claim
(`Valve B opens at 900 psi`) — a fact the corpus states in so many words, on a line that carries no hedge at
all: **REFUSED, 8 of 8 renderings, all four families, both bulleted and plain.**

### Three arms, and none alone is the property

- **(i) THE DIRECTION.** The cross-line recombination is refused at every family and rendering (`G-SEG-a`).
- **(ii) THE FLOOR.** (i) alone is bought outright by treating every newline as a hard fact boundary, which
  breaks any word-wrapped sentence a real document contains — `G-SEG-b` (per-line claims) and `G-SEG-d` (a
  sentence wrapped by word-wrap alone, no terminal punctuation at the break — the exact shape of
  `gates/L1.3/fixtures/grounding-corpus/coolant-spec.txt`'s own lines) both red that degenerate.
- **(iii) THE CONVERSE.** A hedge on one line must not suppress a flat claim on another (`G-SEG-c`), and the
  fix must not earn (i)–(ii) by making every claim near a hedge unreachable.

---

## §2 FROZEN — what the product must do, and what it is not asked to do

**Nothing new in any interface.** Every arm calls `grounding.ChunkBacksClaim(chunk, claim) bool`, the same
export fifteen other gate packages already call. **This unit buys no surface.**

**NOT ASKED FOR: A MECHANISM.** A fix that changes `splitSentences` to also break on a blank-line-free
single `\n`, a fix that pre-processes bullet markers into synthetic terminators, a fix that asks
`ingest.py` to encode facts as JSON lines instead of prose, and a fix that consults a real parser all pass
these arms on identical terms, provided each also passes `G-SEG-b`/`-d`/`-e`.

**NOT ASKED FOR: HANDLING OF MARKDOWN TABLES, NUMBERED LISTS BEYOND THE `-`/no-marker SHAPES TESTED, OR
NESTED LISTS.** `24GROUND-P23`'s own §5 records markdown table chunks as refused in all three rows including
the floor at HEAD (over-refusal, not fabrication) — this unit does not require that to change; a census
mutant is not owed for a shape this contract does not exercise.

**NOT ASKED FOR: a live model draw, an end-to-end `/v1/ask`, or a multi-run.**
`gates/grounding-veto-coverage` (`G-VCV`, accepted r124) owns the veto's reach to the served wire; this unit
observes `ChunkBacksClaim` directly, the same as every sibling in the arc.

**NOT ASKED FOR: the conjunct-projection ceiling `gates/grounding-negation-count/CONTRACT.md` §6 named and
deliberately left open.** That row is `24GROUND-P22`'s and is unrelated to where a fact boundary falls.

### §2.1 THIS UNIT DOES NOT TOUCH THE LEXICAL/MEANING AXIS, AND IT IS BUILT SO IT CANNOT

`24INTENT-Q8`'s ruling approved `24GROUND-P23` by name as *"a bounded segmentation fix"* while parking
*"further lexical-axis hardening"* pending an explicit operator decision. Nothing here asks for a new marker,
a new hedge word, or a change to `negationCount`, `frameOperators`, or `scopeAdjunctHeads`'s membership —
`G-SEG-c` uses the EXISTING hedge lexicon precisely so that a correct fix can leave it untouched. If a fix
happens to also touch that lexicon, `G-SEG-f`'s hedge-vocabulary assertions and `G-SEG-e`'s control still
apply unchanged; this contract just does not ask for that work and does not gate it.

---

## §3 THE AUTHORING RULE — the substitution point is the BOUNDARY MARK, held against fixed facts

A family is **two flat one-line facts** (`line1`, `line2`, sharing a verb and value shape, differing only in
subject and value) and **one hedge phrase**. What varies across a family's six derived strings is never the
facts' words, order or subject labels — only whether the boundary between them is a raw `\n` (`bulleted`,
`plain`) or a full stop (`punctuated`), and whether line 1 carries the hedge (`hedgedBulleted`,
`hedgedPlain`) or neither line does.

**WHY A WRAPPED SENTENCE IS A FIFTH DERIVED STRING AND NOT A FIFTH FAMILY.** `wrapped` is not a family
variant testing the same recombination — it is the counterweight `G-NCT-b`'s law generalises: whatever
buys `G-SEG-a` must not be bought by treating a newline as always meaning "new fact". A word-wrap has no
substitution point in `line1`/`line2` at all; it needs its own longer sentence, so it is generated from
`line1` by suffixing a fixed clause and folding at the midpoint word — mechanical, not authored per case.

**THE HEDGE VOCABULARY IS THE PRODUCT'S OWN**, not invented for this file (§0). `pump` and `sensor` originally
shared a value phrase containing the bare word **"per"** — one of `scopeAdjunctHeads`'s own AUTHORITY
entries — and it silently made `G-SEG-c`'s `pump` witness pass at HEAD by accident (the claim's own text
satisfied the frame condition the hedge was supposed to defeat, for a reason having nothing to do with
segmentation). Measured, not guessed, and corrected to `"litres each minute"` — §7 records it because a
witness that passes by coincidence is worse than one that is simply absent.

---

## §4 GATES (executable, `//go:build gate`)

`gates/grounding-segmentation/g_seg_a_fact_boundary_is_not_only_a_full_stop_test.go`. Six arms, four
families, two unpunctuated renderings each (8 case-carrying assertions each in `-a` and `-c`, 20 in `-b`).

| arm | what it observes | at `8681be06` |
|---|---|---|
| **`G-SEG-a`** | **CROSS-LINE RECOMBINATION REFUSED.** 4 families × {bulleted, plain} | **RED — 8 of 8 admitted** |
| **`G-SEG-b`** | **THE ADMIT FLOOR, PER LINE.** Each line's own flat claim, and the whole chunk cited whole, stay backed | **green (20/20)** — what stops `-a` being bought by refusing every newline |
| **`G-SEG-c`** | **THE CONVERSE.** A hedge on line 1 must not refuse line 2's flat, unhedged claim | **RED — 8 of 8 refused** |
| **`G-SEG-d`** | **THE WRAP FLOOR.** A word-wrapped single sentence (no punctuation at the break) still backs its own flattened text | **green (4/4)** — forbids the "split on every `\n`" degenerate directly |
| **`G-SEG-e`** | **THE PUNCTUATED CONTROL.** The same four facts, full-stop-joined, already refuse the recombination | **green (4/4)** — proves the axis is the mark, not the words |
| **`G-SEG-f`** | **THE CENSUS.** ≥4 families; unpunctuated renderings carry zero terminators and one newline; the punctuated control carries exactly two terminators and no newline; the wrap break sits at a letter-to-letter boundary; cross-claims differ from both flat lines; ≥2 distinct hedge openers; no duplicate chunk across families | **green by construction** |

**`G-SEG-a` AND `G-SEG-c` ARE NOT THE SAME ARM, AND NEITHER IS BOUGHT BY THE OTHER.** `-a` is red because a
false fact is admitted; `-c` is red because a true fact is refused. A fix that pools nothing at all (treats
every character as its own fact) would trivially satisfy `-a` by refusing everything, and would then fail
`-b`/`-d` outright — and separately would still need to *find* line 2's fact to satisfy `-c`, which a
maximally-fine split does not on its own guarantee either (it still needs frame scoping done per-fragment,
which is exactly the mechanism this unit is silent about). The four arms are only jointly satisfiable by a
fix that draws the boundary at the LINE, not narrower and not wider.

---

## §5 OWED AT ACCEPTANCE — the certifying mutants

Written against `api/grounding/` once the fix exists. Each must be a defect someone could ship. Every
discrimination below is a HYPOTHESIS and must be MEASURED at acceptance and written down (`REVIEW-r126`;
`REVIEW-r134`; `REPORT-24GROUND-P21-builder.md` §5, where four of six predictions were falsified by running
them) — including the ones that look obvious.

1. **THE SHIPPED DEFECT, REPRODUCED** — segmentation left untouched ⇒ `-a` and `-c` RED (unchanged), `-b`,
   `-d`, `-e` GREEN (unchanged). **The zero-op mutant is the floor every other prediction is measured against.**
2. **THE NAIVE DEGENERATE: SPLIT ON EVERY `\n`** — a fact boundary becomes any terminator OR any newline,
   with no other change ⇒ `-a` and `-e` GREEN (recombination now refused, both ways), but `-d` RED (the
   word-wrapped sentence splits into two fragments, neither carrying every claim token) and, if the fold
   also stops the two lines' frames from being scoped per-line, possibly `-c` still RED. **This is the
   mutant `G-SEG-d` exists to catch, and it must be measured, not assumed, exactly as the finding's own §5
   self-correction records a hand-traced prediction the run later refused.**
3. **THE FRAME/HEDGE SCOPING IS NOT RE-DERIVED PER LINE** — segmentation is fixed (facts correctly split at
   `\n`) but the frame conditions ((4)-(6)) keep pooling across the whole original chunk rather than the
   newly-split fact ⇒ `-a` GREEN, `-c` still RED. **The mutant that shows segmentation alone does not buy
   the converse — the two are independent repairs to the same function, and this contract does not assume
   one implies the other.**
4. **THE FIX IS KEYED TO THE LITERAL `"- "` BULLET MARKER** — only lines starting with a dash are split,
   plain wrapped lines are not ⇒ `-a`/`-c`'s `bulleted` subtests GREEN, `plain` subtests still RED. **The
   reason `plain` exists as its own rendering in every arm, not folded into `bulleted`.**
5. **THE PUNCTUATED-CONTROL PATH REGRESSES** — a rewrite of `splitSentences` that changes how it treats a
   trailing full stop as a side effect ⇒ `-e` RED. Not expected of any sane fix, and exactly the kind of
   collateral `-e` exists to catch for free.
6. **THE CENSUS ARMS ARE GATE-SHAPE, NOT PRODUCT-SHAPE, AND ARE NOT WRITABLE AS MUTANTS**:
   `scripts/mutants.sh:apply_one` refuses a mutation of the unit under certification (rc 3, `REVIEW-r132`).
   **What certifies `G-SEG-f` is mutant 1 (and every other mutant, incidentally: it never moves).**

**STANDING INSTRUCTION, paid for twice already (`REVIEW-r138` §3):** every count in a mutant script must be
written `"$(grep -c -F '…' "${s}" || true)"` — without `|| true`, `grep` exits 1 on zero matches and
`set -eu` kills the mutant before its own diagnosis prints.

---

## §6 OUT OF SCOPE

- **THE CONJUNCT-PROJECTION CEILING.** `gates/grounding-negation-count/CONTRACT.md` §6's *"a hedge in a
  neighbouring sentence must never refuse a claim the sentence beside it asserts flatly"* is the SAME LAW
  this unit's `G-SEG-c` states, one level down — that unit scoped it to *sentences* (full-stop-delimited);
  this one extends it to *lines* (newline-delimited). Nothing here reopens `G-NCT`'s own deliberately
  ungated row (the conjunct `no latch seats and the interlock is not armed.` ⊢ `no latch seats.`); that stays
  `24INTENT-Q8`'s question.
- **MARKDOWN TABLES AND NUMBERED LISTS.** Named in §2; not exercised, not required to change.
- **NO LIVE MODEL DRAW, NO END-TO-END `/v1/ask`, NO INJECTION PROBE.** The finding names a fifth consecutive
  pass with this gap open; this unit does not close it — it observes `ChunkBacksClaim` directly, the
  established shape for this arc.
- **THE LEXICAL/MEANING AXIS.** §2.1.
- **`24GROUND-P24`** (the U+2019 apostrophe gap in `negationCount`). A distinct defect in a distinct
  function, explicitly unrouted by the same `24INTENT-Q8` ruling this ROW's approval depends on. If routed
  later it is its own unit; nothing here should need to move for it to land.

---

## §7 WHAT THIS REVIEWER GOT WRONG WHILE AUTHORING, NAMED

1. **A WITNESS PASSED BY COINCIDENCE AND I ALMOST SHIPPED IT.** The first `pump`/`sensor` value phrase was
   `"220 litres per minute"` / matching the bare word `"per"` — one of `support.go`'s own `scopeAdjunctHeads`
   AUTHORITY entries. Run against the real function, `G-SEG-c`'s `pump` case ADMITTED (passed) while the
   other three families REFUSED (the defect) — not because segmentation behaved differently for pump, but
   because the claim `Pump 2 delivers 180 litres per minute` itself contained an AUTHORITY-class token,
   which happened to satisfy whatever frame condition the hedge was meant to be exercising, for a reason
   having nothing to do with this unit's property. Caught by running all four families side by side and
   noticing one disagreed for no stated reason, not by inspecting the mechanism — I do not know, and this
   contract does not claim to know, exactly which of conditions (4)–(6) the collision satisfied. Fixed by
   choosing a value phrase (`"litres each minute"`) with no lexicon collision, and re-run to confirm all four
   families now agree.
2. **THE FIRST WRAP FIXTURE COLLIDED WITH AN UNRELATED FRAME CONDITION.** An early `G-SEG-d` candidate spliced
   a semicolon-joined second clause onto the wrapped sentence (mirroring `coolant-spec.txt`'s literal text)
   and a claim covering only the first clause; it REFUSED at HEAD — not because of the newline, but because
   the claim dropped an independently-asserted coordinator clause, an orthogonal condition. Replaced with a
   single-clause wrapped sentence and re-measured GREEN, isolating the newline as the only variable.

## §8 CHANGE LOG — the receptacle (`docs/06` §3)

| date | change | reason |
|---|---|---|
| 2026-08-15 | unit authored. `G-SEG-a` RED (8/8) and `-c` RED (8/8) at `8681be06` by run; `-b`, `-d`, `-e`, `-f` green | `24GROUND-P23`, routed under `24INTENT-Q8`'s ruling. A false ADMIT on the `docs/00:47` IMMUTABLE (cross-line recombination) and a false REFUSE on the same mechanism (hedge pooled across a line it does not belong to), both reached by an ordinary bullet list or wrapped plain line, no plant or injection needed. |

## §9 FINDINGS RECEPTACLE

*(empty — the builder writes what it finds wrong in a frozen file here, or in its `## HOLES`.)*
