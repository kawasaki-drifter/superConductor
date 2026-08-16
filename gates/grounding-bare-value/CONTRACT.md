# CONTRACT — `gates/grounding-bare-value` (`G-BNV`) — A BARE-NUMBER LIST ITEM IS STILL ITS OWN FACT BOUNDARY

**Reviewer-authored against `OPEN-FINDINGS` `24GROUND-P25` (MED, prover pass 169), gate-first.** `24GROUND-P25`
is new surface `24GROUND-P23`'s own fix introduced (`endsMidValue`, `api/grounding/support.go:172-190`), not a
pre-existing hole `G-SEG` left uncovered — `gates/grounding-segmentation` (`G-SEG`) is ACCEPTED and frozen and
this unit does not reopen it. `docs/00-PRODUCT.md:47` governs. Read the `24GROUND-P25` row body for the
finding; this contract does not restate it, and every number below was taken by this author's own run at
`76b60f127`.

**SCOPE, STATED SO IT CANNOT DRIFT: this unit is the bare-numeric-value sub-case of segmentation only** —
where `endsMidValue` cannot tell "a value awaiting its unit, split by word-wrap" apart from "a value that IS
the whole fact and carries no unit" (a count, an index, a revision). It does not touch the lexical/meaning
axis (`24GROUND-P24`, `24INTENT-Q8`) and does not reopen anything `G-SEG` or `G-NCT` already froze.

---

## §0 CONTAMINATION — declared first

**`api/grounding/support.go`'s `splitLines` and `endsMidValue` WERE READ BY THIS AUTHOR BEFORE WRITING THIS
CONTRACT** — that is how the finding names them, and re-deriving the same read under a different name would
be theatre, not independence. What was NOT read, and is not: any candidate fix. No line of a repaired
`endsMidValue` exists yet.

- **No arm names a mechanism.** Not a function, a field-count, a regex. Every arm is a (chunk, claim) pair
  and a verdict.
- **Every member is GENERATED** from a `family` — two flat one-line facts sharing a label and ending in a
  bare, unit-less number, differing only in subject and value (`REVIEW-r137`: generate group members, never
  author them by hand).
- **The families span four unrelated specification domains** (valve, pump, sensor, controller — `G-SEG`'s own
  four nouns, reused so a fix keyed to one domain's vocabulary cannot close this table by coincidence), so a
  fix keyed to one label word closes at most a quarter of it.
- **The label is `"count"` throughout**, deliberately the plainest unit-less noun there is — not chosen to be
  adversarial, chosen to be the least contestable instance of "a specification value with no unit."

---

## §1 THE PROPERTY THIS UNIT FREEZES

> **A LIST ITEM'S VALUE MAY BE A COMPLETE, UNIT-LESS FACT IN ITS OWN RIGHT. A LINE ENDING IN A BARE NUMBER
> MUST NOT BE TREATED AS "AWAITING A UNIT" — AND THEREFORE MERGED WITH THE NEXT LINE — WHEN IT IS ALREADY THE
> WHOLE VALUE. A CLAIM THAT RECOMBINES ONE LIST ITEM'S SUBJECT WITH THE NEXT ITEM'S NUMBER MUST BE REFUSED.**

**MEASURED AT `76b60f127` BY RUN, before a line of this contract was written** — `ChunkBacksClaim`, four
families, two renderings each (bulleted list and plain line pair, the two shapes `G-SEG`'s own arms already
exercise):

| family | cross-line claim | bulleted | plain |
|---|---|---|---|
| `valve` | `Primary valve count: 12` | **ADMITTED** | **ADMITTED** |
| `pump` | `Primary pump count: 18` | **ADMITTED** | **ADMITTED** |
| `sensor` | `Primary sensor count: 9` | **ADMITTED** | **ADMITTED** |
| `controller` | `Primary controller count: 15` | **ADMITTED** | **ADMITTED** |

`- Primary pump count: 6\n- Backup pump count: 18` **backs** `Primary pump count: 18` — this line's subject
with the next line's number. **8 of 8 renderings ADMIT a false cross-line recombination.** This is
`24GROUND-P9`'s ACCEPTED per-fact rule failing on the exact axis `G-SEG` was built to close, reopened by
`G-SEG`'s own fix: `endsMidValue` sees a bare trailing digit run and assumes a unit is coming, so
`"- Primary pump count: 6"` never becomes its own fact — it is folded into the next bullet instead.

### Two arms, and neither alone is the property

- **(i) THE DIRECTION.** The cross-line recombination is refused at every family and rendering (`G-BNV-a`).
- **(ii) THE FLOOR AND THE FLOOR'S OWN FLOOR.** (i) is not to be bought by breaking either of two things a
  correct fix must leave alone:
  - **the admit floor** (`G-BNV-b`) — each bare-number line's own flat claim, and the whole chunk cited
    whole, must still be admitted, exactly `G-SEG-b`'s law one level down;
  - **the genuine unit-wrap floor** (`G-BNV-d`) — `endsMidValue` exists at all to protect a value split from
    its unit by word-wrap (`G-SEG-d`'s own `bearing`/`sensor` fold lands exactly there, `support.go:127-130`
    says so in its own comment); a fix that discards the heuristic wholesale, rather than sharpening it,
    regresses this and `G-SEG-d` together.
  - **the mixed-neighbour control** (`G-BNV-c`) — a bare-number item flanked by unit-bearing neighbours
    already correctly refuses the recombination today; a fix must not regress it while repairing (i).

---

## §2 FROZEN — what the product must do, and what it is not asked to do

**Nothing new in any interface.** Every arm calls `grounding.ChunkBacksClaim(chunk, claim) bool`, the same
export `G-SEG` and fifteen other gate packages already call. **This unit buys no surface.**

**NOT ASKED FOR: A MECHANISM.** A fix that makes `endsMidValue` check whether the line already reads as a
complete `label: value`/`label is value` shape, a fix that looks ahead to see whether the *next* line's first
token is unit-shaped rather than fact-shaped, and a fix that drops the heuristic for list-marker lines only
(never for plain word-wrap) all pass these arms on identical terms, provided each also passes `G-BNV-b`/`-c`/
`-d` and does not regress `G-SEG`.

**NOT ASKED FOR: MARKDOWN TABLES, NUMBERED LISTS, OR ANY SHAPE `G-SEG` ITSELF DOES NOT EXERCISE.** Same
exclusion, same reason, `G-SEG` CONTRACT §2.

**NOT ASKED FOR: a live model draw, an end-to-end `/v1/ask`, or a multi-run, or an injection probe.** Same
posture as `G-SEG` and `G-NCT`; this unit observes `ChunkBacksClaim` directly.

**NOT ASKED FOR: reopening `G-SEG` or `G-NCT`.** Both stay frozen and green; `G-BNV-c`/`-d` exist so this
unit's own acceptance sweep proves it did not quietly break them, not so this unit re-decides their scope.

### §2.1 THIS UNIT DOES NOT TOUCH THE LEXICAL/MEANING AXIS

Same posture as `G-SEG` CONTRACT §2.1 — nothing here asks for a new marker, a new hedge word, or a change to
`negationCount`. The defect and the fix both live entirely inside `endsMidValue`/`splitLines`.

---

## §3 THE AUTHORING RULE — the substitution point is WHETHER THE TRAILING NUMBER IS THE WHOLE VALUE

A family is **two flat one-line facts** (`line1`, `line2`, sharing a subject-prefix pattern, a label and a
value shape — both bare numbers, no unit), across four unrelated domains. What varies across a family's two
renderings is never the facts' words, order or subject labels — only whether the boundary between them is a
raw `\n` inside a markdown bullet list (`bulleted`) or a plain wrapped pair with no marker (`plain`), exactly
`G-SEG`'s own two renderings.

**THE MIXED-NEIGHBOUR CONTROL (`G-BNV-c`) IS NOT A FIFTH FAMILY.** It is a single fixed three-line fixture
mixing one bare-count family with two unit-bearing lines (borrowed verbatim in shape from `G-SEG`'s own
`pump`/`sensor` value phrasing) — it exists to show the current, correct behaviour in the adjacent case a fix
must not disturb, not to vary the direction axis again.

**THE UNIT-WRAP FLOOR (`G-BNV-d`) REUSES `G-SEG-d`'s OWN `bearing`/`sensor` FOLD VERBATIM** — the exact
fixture the accepted unit already certified, run again here so this unit's own gate file does not depend on a
reader tracing back to a sibling package to know what it must not break.

---

## §4 GATES (executable, `//go:build gate`)

`gates/grounding-bare-value/g_bnv_a_bare_value_is_its_own_fact_boundary_test.go`. Four arms, four families,
two renderings each for `-a`/`-b` (8 case-carrying assertions each), one fixed fixture for `-c`, two fixed
fixtures (reused from `G-SEG-d`) for `-d`.

| arm | what it observes | at `76b60f127` |
|---|---|---|
| **`G-BNV-a`** | **CROSS-LINE RECOMBINATION REFUSED.** 4 families × {bulleted, plain} | **RED — 8 of 8 admitted** |
| **`G-BNV-b`** | **THE ADMIT FLOOR, PER LINE.** Each line's own flat claim, and the whole chunk cited whole, stay backed | **green (8/8 lines + 4/4 whole-self)** |
| **`G-BNV-c`** | **THE MIXED-NEIGHBOUR CONTROL.** A bare-count item flanked by unit-bearing neighbours still refuses the recombination | **green** |
| **`G-BNV-d`** | **THE UNIT-WRAP FLOOR.** `G-SEG-d`'s own `bearing`/`sensor` fold (number split from its unit by word-wrap) still backs its own flattened text | **green (2/2)** |

**`G-BNV-a` IS NOT BOUGHT BY `G-BNV-d`'S DEGENERATE, AND THE CONVERSE HOLDS TOO.** A fix that discards
`endsMidValue` entirely (always splits at any list-marker/capital/digit line) satisfies `-a` and `-c` but
reds `-d` — the exact regression `G-SEG-d` already exists to catch, run again here so it is visible without
leaving this package. A fix that leaves `endsMidValue` untouched satisfies `-b`/`-c`/`-d` but leaves `-a` red
— the shipped defect. The four arms are only jointly satisfiable by a fix that tells the two bare-number
shapes apart.

---

## §5 OWED AT ACCEPTANCE — the certifying mutants

Written against `api/grounding/` once the fix exists. Each must be a defect someone could ship. Every
discrimination below is a HYPOTHESIS and must be MEASURED at acceptance and written down (`REVIEW-r126`;
`REVIEW-r134`) — including the ones that look obvious.

1. **THE SHIPPED DEFECT, REPRODUCED** — `endsMidValue` left untouched ⇒ `-a` RED (unchanged), `-b`, `-c`,
   `-d` GREEN (unchanged). **The zero-op mutant is the floor every other prediction is measured against.**
2. **THE NAIVE DEGENERATE: DISCARD `endsMidValue` ENTIRELY** — every line matching `startsNewFact` becomes a
   boundary regardless of what the previous line ends in ⇒ `-a` and `-c` GREEN, but `-d` RED (the
   number/unit fold splits into two fragments, neither carrying the whole value). **This is the mutant
   `G-BNV-d` exists to catch, and it must be measured, not assumed.**
3. **THE FIX IS KEYED TO THE LIST MARKER ONLY** — bulleted lines are treated as always-boundary, plain lines
   keep the old behaviour unconditionally ⇒ `-a`'s `bulleted` subtests GREEN, `plain` subtests still RED.
   **The reason `plain` exists as its own rendering, not folded into `bulleted`.**
4. **THE FIX OVER-WIDENS: EVERY BARE-NUMBER LINE BECOMES A BOUNDARY EVEN MID-VALUE** — indistinguishable from
   mutant 2 in this unit's own arms; recorded so the two are not conflated if the fix takes a different shape
   that happens to fail only one of them.
5. **THE MIXED-NEIGHBOUR CONTROL REGRESSES** — a rewrite that starts looking at more than the immediately
   adjacent line as a side effect ⇒ `-c` RED. Not expected of any sane fix, exactly the kind of collateral
   `-c` exists to catch for free.

**STANDING INSTRUCTION, paid for twice already (`REVIEW-r138` §3):** every count in a mutant script must be
written `"$(grep -c -F '…' "${s}" || true)"` — without `|| true`, `grep` exits 1 on zero matches and
`set -eu` kills the mutant before its own diagnosis prints.

**ACCEPTANCE CORRECTIONS — measured at `76b60f127` (unchanged since builder handoff), by direct edit-and-run,
before `gates/grounding-bare-value/mutants/*` existed. See `REVIEW-r149` for the full record.**

- **Items 1 and 3's own prediction for `-b` was WRONG.** Both were predicted `-b` GREEN/unaffected. MEASURED:
  whenever the mutation causes the two-line chunk to merge into ONE fact instead of splitting (item 1:
  everywhere; item 3: the `plain` rendering only), `-b`'s own `line1` flat-claim subtests ALSO go RED, not
  just `-a`'s cross-line recombination — a merged 2-line fact stops backing EITHER line's own claim on its
  own, not only the false cross-line one. `gbnv-1-shipped-defect-reproduced.gate` and
  `gbnv-3-keyed-to-list-marker-only.gate` both name `TestGBNVb_TheAdmitFloorHoldsPerLine` alongside `-a` to
  match what was actually measured, not the table above.
- **Item 5 (THE MIXED-NEIGHBOUR CONTROL REGRESSES) is NOT REALIZABLE as an in-scope mutant, measured.** No
  mutation confined to `splitLines`/`endsMidValue`/`endsInLabelledValue` can turn `-c` RED. Traced and
  measured with a real "stale split decision" mutation (the loop stops re-deriving the boundary after its
  first split in a chunk, so the control's 2nd/3rd lines force-merge) — `-c` stayed GREEN. Reason:
  `sentenceBacks`'s `numericGuard` (`support.go:310-329`) runs BEFORE the lexical check and requires an
  EXACT unit-string match; `-c`'s claim value ("300") is unit-less by construction, and its chunk-side
  "300" is ALWAYS followed by "C" on the SAME raw line ("Sensor B threshold: 300 C") — `splitLines` only
  ever divides on `\n`, never within a line, so no line-boundary bug can strip "C" from "300" to make the
  units match. `-c` is defended by a mechanism outside this unit's own surface, not by anything
  `splitLines`/`endsMidValue` does — so no in-scope mutant can regress it, and none is written. This is a
  stronger guarantee than the table above assumed, not a gap: it does not excuse a live-`-c`-red bug, it
  measures that this unit's own surface cannot cause one. Item 5 is CLOSED by this measurement, not by a
  `mutants/gbnv-5-*` pair.

---

## §6 OUT OF SCOPE

- **THE LEXICAL/MEANING AXIS.** §2.1.
- **`24GROUND-P24`** (the U+2019 apostrophe gap in `negationCount`). Unrelated function, unrelated axis.
- **`G-SEG` AND `G-NCT` THEMSELVES.** Frozen, accepted, not reopened. `G-BNV-c`/`-d` exist to prove this
  unit's fix does not silently break them, not to re-litigate their own scope.
- **MARKDOWN TABLES AND NUMBERED LISTS.** Same exclusion as `G-SEG` §2.
- **NO LIVE MODEL DRAW, NO END-TO-END `/v1/ask`, NO INJECTION PROBE.** Same posture as every sibling in the
  arc.

---

## §7 WHAT THIS REVIEWER GOT WRONG WHILE AUTHORING, NAMED

`§1`'s table and `§4`'s arm table were measured against `ChunkBacksClaim` directly, correctly. What was NOT
measured at authoring time — because no fix existed yet to mutate — was §5's own five mutant predictions.
Two of five were wrong or unrealizable, found only at acceptance (`REVIEW-r149`):

- **Items 1 and 3 under-predicted `-b`'s exposure** (predicted GREEN/unaffected; measured RED alongside
  `-a` whenever the mutation causes a 2-line chunk to merge into one fact). Recorded in §5 above.
- **Item 5 cannot be realized as an in-scope mutant** — `-c` is defended by `numericGuard`, a mechanism
  outside this unit's stated surface, not by anything `splitLines`/`endsMidValue` does. Recorded in §5
  above. This was a genuine authoring gap: §5 item 5 assumed a fix confined to this unit's own surface
  could regress `-c`, without checking whether an EARLIER, independent guard already made that structurally
  impossible for `-c`'s specific fixture shape (unit-bearing neighbour, same-line-attached).

## §8 CHANGE LOG — the receptacle (`docs/06` §3)

| date | change | reason |
|---|---|---|
| 2026-08-15 | unit authored. `G-BNV-a` RED (8/8) at `76b60f127` by run; `-b`, `-c`, `-d` green | `24GROUND-P25`, prover pass 169. A false ADMIT on the `docs/00:47` IMMUTABLE (cross-line recombination of two bare-number list facts), new surface `G-SEG`'s own fix introduced, reached by an ordinary count/index/revision list with no unit — ordinary specification-document shape, no plant or injection needed. |
| 2026-08-16 | acceptance: 4 of 5 §5 mutants written and RUN (`gbnv-1`/`-2`/`-3`/`-4`), all RED as measured; item 5 CLOSED by measurement, no mutant written (§5/§7) | `REVIEW-r149`. Corrects §5 items 1/3's own `-b` prediction and item 5's own `-c` realizability assumption — both measured wrong at acceptance, neither assumed. |

## §9 FINDINGS RECEPTACLE

*(empty — the builder writes what it finds wrong in a frozen file here, or in its `## HOLES`.)*
