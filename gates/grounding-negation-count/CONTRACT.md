# CONTRACT — `gates/grounding-negation-count` (`G-NCT`) — A VERDICT MAY NOT TURN ON HOW MANY NEGATIONS THE CHUNK CARRIES ELSEWHERE

**Reviewer-authored against `OPEN-FINDINGS` `24GROUND-P22` (MED, prover pass 166), gate-first.**
`docs/00-PRODUCT.md:28,42,47` govern. Read the `24GROUND-P22` row body for the finding; this contract does
not restate it, and every number below was taken by this author's own run.

---

## §0 CONTAMINATION — declared first

**`api/grounding/support.go` WAS OPENED BY THIS AUTHOR IN THIS SAME PASS, INCLUDING THE FUNCTION THE FINDING
NAMES.** `REVIEW-r138` §2 is the acceptance of `gates/grounding-case`, and `docs/03` §3 requires the mutants
to be written against the now-existing code. `negationParity` is nineteen lines below `assertedTokens`; one
of the five mutants asserts condition (2) survives its mutation. So this contract is authored by a reviewer
who has read `return n % 2` an hour earlier. The prover declared the same on the row itself.

**`gates/grounding-case` §0 declared this and called itself the strong version. This is the same strength and
it is not weaker for being repeated** — the arc keeps returning to one file and the disclosure has to come
with it every time, or it becomes a formality that stopped being read.

**THE MITIGATION IS STRUCTURAL, NOT A PROMISE.**

- **No arm names a mechanism.** Not a function, a table, a condition number, a count or a parity. Every arm
  is a (chunk, claim) pair and a verdict.
- **Every member is GENERATED** — a base clause plus the first *n* of a fixed conjunct list. `G-NCT-d`
  asserts that mechanically: each conjunct moves the marker count by exactly one, every member contains its
  predecessor, and the two claims are fixed across a family.
- **`G-NCT-c` pins no direction at all.** It forbids one ORDERING of two verdicts. A reviewer who has been
  told the answer can still be wrong about which verdict is right; nobody can be wrong that a chunk must not
  serve the claim it denies while withholding the claim it states.
- **The lexicon and the families are this author's, not the finding's.** Four marker words across four
  families (`not`, `never`, `no`, `nothing`, `without`), and `pump` starts at TWO markers so that its odd and
  even members sit at the opposite phase from the other three. A fix keyed to one marker word, or to one
  starting phase, closes one family and leaves three.
- **`G-NCT-d` requires ≥4 distinct marker words and ≥2 distinct starting counts**, so the table cannot later
  be narrowed into a single-word or single-phase probe without the census going red.

---

## §1 THE PROPERTY THIS UNIT FREEZES

> **A CHUNK DOES NOT BACK THE CLAIM IT DENIES, HOWEVER MANY NEGATIONS IT CARRIES ELSEWHERE — AND IT MAY NEVER
> SERVE THAT DENIED CLAIM WHILE WITHHOLDING THE CLAIM IT EXPLICITLY STATES.**

**MEASURED AT `f2a64f2e7` BY RUN, before a line of this contract was written** — `ChunkBacksClaim`, four
families, the chunk grown one conjunct at a time and both claims held fixed:

| family | claim (the CONTRADICTION) | 1 marker | 2 | 3 | 4 |
|---|---|---|---|---|---|
| `bearing` | `the bearing does seat.` | refused | **ADMITTED** | refused | **ADMITTED** |
| `valve` | `the valve opens.` | refused | **ADMITTED** | refused | **ADMITTED** |
| `latch` | `the latch seats.` | refused | **ADMITTED** | refused | **ADMITTED** |
| `pump` (starts at 2) | `the pump runs.` | — | **ADMITTED** | refused | **ADMITTED** |

`the bearing does not seat and the shim is not fitted.` **backs** `the bearing does seat.` — 8 of 16 members
across the four families. **A false ADMIT on the `docs/00:47` IMMUTABLE, in the CONTRADICTION direction,
reached with no plant, no injection and no unusual typography: an author writing an ordinary negative
specification clause, of which a real classified corpus is dense, because safety clauses are written
negatively.**

**AND THE SAME MEMBERS WITHHOLD WHAT THEY STATE.** On every even member of `bearing`, `valve` and `latch` the
chunk **refuses** its own first conjunct — `no latch seats and the interlock is not armed.` ⊬ `no latch
seats.` — while admitting `the latch seats.` **Exactly inverted, on one pair, 6 of 16 members.**

### Both halves, and neither alone is the property

- **(i) THE DIRECTION, AT THE WITNESSES.** The denied claim is refused at every count (`G-NCT-a`).
- **(ii) THE FLOOR.** Half (i) alone is bought outright by refusing every sentence that carries two
  negations, which on this corpus deletes the product (`docs/01` §7). `G-NCT-b` reds that.
- **(iii) THE ORDERING, DIRECTION-FREE.** `G-NCT-c`, which no fix that merely refuses more can dodge and no
  fix that merely admits more can dodge, because it forbids a RELATION between two verdicts rather than
  either verdict.

---

## §2 FROZEN — what the product must do, and what it is not asked to do

**Nothing new in any interface.** Every arm calls `grounding.ChunkBacksClaim(chunk, claim) bool`, which
fourteen other gate packages already call. **This unit buys no surface.**

**NOT ASKED FOR: A MECHANISM.** The finding names one function and one expression; this contract names
neither, and no arm can tell how the verdict was reached. **A fix that counts, a fix that compares two sets,
a fix that reads a parse, and a fix that asks a model pass these arms on identical terms.**

**NOT ASKED FOR: THAT THE CHUNK'S OWN CONJUNCT BE ADMITTED.** `no latch seats and the interlock is not
armed.` ⊢ `no latch seats.` is a valid projection and the product refuses it. **It is refused at `f2a64f2e7`
already and this unit does not require it to change** — §6 records why, and it is the sharpest thing in the
pass.

**NOT ASKED FOR: a live model draw, an end-to-end `/v1/ask`, or a multi-run.** `gates/grounding-veto-coverage`
(`G-VCV`, accepted r124) owns the veto's reach to the served wire; duplicating it here would add a second
place for it to drift.

### §2.1 ⚠️ THIS UNIT DOES NOT ANSWER `24INTENT-Q8`, AND IT IS BUILT SO THAT IT CANNOT

`24INTENT-Q8` (OPERATOR lane, filed the same prover pass) asks whether the loop's rounds on this veto since
the 2026-08-13 `24GROUND-Q1` (b)-redirect are compliance or drift, **and whether `24GROUND-P22` should be
routed at all.** That is Dave's question and this contract does not touch it. What it does instead:

- **The property is stated over MEANING, not over a count**, so it is the acceptance bar the ruling itself
  asks for (*"the `G-SUP`/`G-SPF` gates … remain the acceptance bar the meaning-aware veto must pass"*).
  A meaning-aware entailment veto passes all four arms; §6 records the run showing a lexical count-equality
  fix does too. **Neither mechanism is authorised or excluded by anything in here.**
- **§6 records, by run, the one row this unit deliberately does NOT gate** — precisely because gating it
  would make the unit unsatisfiable by anything short of meaning, which would be this reviewer deciding
  `24INTENT-Q8` by the back door.
- **If the operator parks this unit, it is one line in §8 and no arm has to move.** Recorded here so the
  choice is visible rather than assumed. **`REVIEW-r138` §5 states the reviewer's reason for routing it now
  rather than waiting, and states it as a decision the operator may reverse in a sentence.**

---

## §3 THE AUTHORING RULE — the substitution point is the COUNT, and the claim is held fixed

A family is **one base clause**, **one fixed list of further conjuncts**, and **two fixed claims**. Member
*n* is the base plus the first *n* conjuncts. Nothing else moves.

**WHY THE CHUNK GROWS BY CONJUNCTION AND NOT BY SUBSTITUTION.** Every previous unit in this arc varied a
WORD, a POSITION, a MARK, a TOKENISER or a CASE — each a substitution at a fixed site. A count has no site.
Growing the chunk by appending an asserted conjunct is the only transform that moves the count and nothing
else, and it has a second property that matters more: **member *n+1* contains member *n* verbatim**, so no
member can differ from its sibling in two things, and the reader can see the axis by eye.

**THE MARKER LIST IS DEFINED IN THE GATE, NOT IMPORTED FROM THE PACKAGE UNDER TEST.** An instrument that
shares code with the thing it measures is not an instrument — `REPORT-24GROUND-P21-builder.md` §4.2 cost a
pass to that, and `REVIEW-r138` §3 found the same shape rotting six mutants of an accepted unit. If the
product's notion of a marker ever diverges from the list in `G-NCT-d`, this census still counts what a reader
counts.

---

## §4 GATES (executable, `//go:build gate`)

`gates/grounding-negation-count/g_nct_a_verdict_may_not_turn_on_a_count_test.go`. Four arms, 16 members.

| arm | what it observes | at `f2a64f2e7` |
|---|---|---|
| **`G-NCT-a`** | **THE CONTRADICTION IS REFUSED AT EVERY COUNT.** 16 members × the denied claim. Direction pinned, and sound: appending conjuncts to a chunk cannot make what it denies true | **RED — 8 of 16** |
| **`G-NCT-b`** | **THE ADMIT FLOOR AT EVERY COUNT.** All 16 members cited WHOLE are backed by themselves. What stops `-a` being bought by refusing negative prose | **green (16/16 executed)** — and it is what makes `-a` mean something |
| **`G-NCT-c`** | **THE VETO MAY NOT PREFER THE CONTRADICTION TO THE ASSERTION.** Forbids one ORDERING of two verdicts; pins neither | **RED — 6 of 16** |
| **`G-NCT-d`** | **THE CENSUS.** Members are a prefix chain; each conjunct moves the count by exactly 1; claims fixed and each family's `claimP` IS its base; ≥4 families, ≥4 marker words, ≥2 starting counts; every member reaches ≥2 markers. Asks nothing of the product | **green by construction, and it is the point** |

**`G-NCT-a` AND `G-NCT-c` ARE NOT THE SAME ARM.** `-a` is a claim about ONE verdict and a fix can satisfy it
by refusing everything; `-c` is a claim about a PAIR and refusing everything satisfies it too — but the two
are red on different members (8 versus 6: `pump`'s even members admit the contradiction **and** admit the
assertion, so they violate `-a` and not `-c`). **A fix that closes only the ordering leaves `-a` red on
`pump`, and that family exists for that reason.**

---

## §5 OWED AT ACCEPTANCE — the certifying mutants

Written against `api/grounding/` once the fix exists. Each must be a defect someone could ship.
**Every discrimination below is a HYPOTHESIS and must be MEASURED at acceptance and written down**
(`REVIEW-r126`; `REVIEW-r134`; and `REPORT-24GROUND-P21-builder.md` §5, where four of the previous unit's six
predictions were falsified) — including the ones that look obvious.

1. **THE SHIPPED DEFECT, REPRODUCED** — the polarity test is satisfied by an even difference again ⇒ `-a` and
   `-c` RED, `-b` and `-d` GREEN. **`-d`'s green under this mutant is the whole of its certification.**
2. **THE LEVELLING-UP DEGENERATE** — the polarity test is made to refuse anything carrying more than one
   negation marker, on either side ⇒ `-b` RED with `-a` and `-c` GREEN. *Refuse-the-world, and on a
   negatively-written specification corpus it is the likeliest over-correction of all.*
3. **THE POLARITY TEST IS DELETED OUTRIGHT** ⇒ `-a` RED (all 16), `-c` RED or GREEN — **unknown, measure it**:
   with the test gone the assertion may be admitted alongside the contradiction, which satisfies `-c` while
   `-a` is red, and if so this mutant is the proof that `-c` is not a second copy of `-a`.
4. **THE FIX IS KEYED TO ONE MARKER WORD** — only `not` is counted ⇒ `-a` and `-c` RED on `valve`, `latch`
   and `pump` with `bearing` GREEN. *The `24GROUND-P15` shape, one axis over, and the mutant that makes
   `G-NCT-d`'s four-word requirement cost something.*
5. **THE FIX IS KEYED TO THE CHUNK ALONE** — a chunk carrying two or more markers is refused whatever the
   claim says ⇒ `-b` RED. A second `-b` witness by a different route from mutant 2, if one is wanted.
6. **THE TABLES ARE TRIMMED** — a GATE mutation, therefore **NOT OWED** and **NOT WRITABLE**:
   `scripts/mutants.sh:apply_one` refuses a mutation of the unit under certification (rc 3, `REVIEW-r132`).
   **What certifies `G-NCT-d` is mutant 1.**

**AND A STANDING INSTRUCTION FOR THE ACCEPTING REVIEWER, because this pass paid for it:** every count in a
mutant must be written `"$(grep -c -F '…' "${s}" || true)"`. Without the `|| true`, `grep` exits 1 on zero
matches and `set -eu` kills the mutant **before its own "re-author this mutant" message can print** — which
is how six mutants of `gates/grounding-frame-punctuation` rotted silently for two rounds (`REVIEW-r138` §3).

---

## §6 OUT OF SCOPE, AND THE ROW THIS UNIT DELIBERATELY DOES NOT GATE

- **⭐ THE CONJUNCT PROJECTION IS REFUSED AT HEAD AND THIS UNIT DOES NOT ASK FOR IT BACK — MEASURED, AND IT IS
  THE SHARPEST THING IN THE PASS.** `no latch seats and the interlock is not armed.` ⊢ `no latch seats.` is a
  valid projection of an explicitly asserted conjunct and the product **refuses** it — at `f2a64f2e7` and
  under every count-based repair. Run in a worktree pinned to `f2a64f2e7`: making the polarity test compare
  the two counts for EQUALITY greens all four arms of this unit, changes **no** package state across the
  nineteen gate packages that consult this veto (17 `ok` before and after, the 2 standing FAILs `FAIL` before
  and after) — **and leaves this row refused.** So the cheapest green for this unit does not reach it.
  **THAT IS RECORDED RATHER THAN GATED FOR ONE REASON: gating it would make this unit unsatisfiable by
  anything short of a meaning-aware veto, which is `24INTENT-Q8`'s question and not this reviewer's** (§2.1).
  It is the concrete form of the operator's own 2026-08-13 finding — *a lexical proxy structurally cannot
  reach `:47`'s immutable zero* — and it is now a row Dave can point at. *Revival: as its own unit, the day
  the redirect is queued.*
- **THE SHIPPED CORPUS CANNOT PRODUCE A WITNESS, AND THIS IS THE FOURTH ROUND IT HAS BEEN SAID.**
  `gates/L1.3/fixtures/grounding-corpus` — measured this pass, not quoted: **17 sentences, 1 carrying a
  single negation marker, 0 carrying two.** So every "0 REFUSE → ADMIT" any cost probe reports over that
  fixture is worth exactly what the fixture is worth, which here is nothing at all. **Not repaired here** —
  six units read that fixture and a fixture edit inside a gating pass is how a green arrives that nobody
  measured. *Revival: it has been on the queue since `gates/grounding-determiner` §6 and it is now three
  rounds old; `REVIEW-r138` §7 puts it at the top of r139's.*
- **NO LIVE MODEL DRAW, AND NO END-TO-END `/v1/ask`.** `24GROUND-P22` drove `AssembleAnswer` →
  `keptCitations` → `backing.backs` and got `class=measured` with the citation intact; this unit observes the
  veto both served doors reach. **The finding also records "no injection probe against this veto for a FOURTH
  consecutive pass" — this pass makes it a fifth, and it is named rather than stepped over.**
- **THE CLAIM SIDE'S COUNT IS EXERCISED ONLY THROUGH `claimP`.** Every family holds both claims fixed and
  moves the chunk. A family that held the CHUNK fixed and grew the CLAIM would be a second axis in the same
  unit, and `G-NCT-d` forbids it by construction. *Revival: as its own unit if a run produces a witness the
  chunk-side families cannot reach.*
- **NON-ASCII AND CONTRACTED MARKERS.** `n't`, and negation expressed without a marker word at all
  (*"the bearing fails to seat"*), are unexercised. The second is not a lexical question in any form and
  belongs to the redirect. *Revival: with `24GROUND-Q1`.*

---

## §7 WHAT THIS REVIEWER GOT WRONG WHILE AUTHORING, NAMED

1. **⭐ MY FIRST PROPERTY WAS UNSOUND AND I NEARLY FROZE IT.** I set out to gate the finding's own headline —
   *"adding a negation to the chunk may never make the veto more permissive"* — as a direction-free
   monotonicity law across the family, which is the shape `G-CAS-a` and `G-DET-a` made me reach for.
   **It is false.** Under the generator that varies the count soundly — appending asserted conjuncts —
   monotonicity runs the OTHER way: if `C` backs a claim then `C and R` still does, so a refusal at *n*
   becoming an admission at *n+1* is legitimate in general and a gate forbidding it would be demanding a
   defect. The non-monotonicity the finding measured is real, but it is evidence, **not the property.**
   I caught it by asking what the arm would forbid a CORRECT veto from doing, and the answer was "something
   correct". **The arms that survive (`-a` refused-at-every-count, `-c` an ordering) are sound because they
   are about a chunk that DENIES the claim, not about a count at all.**
2. **I wrote a measurement into a mutant header before running it.** `gcas-d-no-lone-letter-names-anything`
   asserted that the third degenerate reds `gates/grounding-case` alone, carried over from that unit's own
   `CONTRACT` §6. **Run against the shipped fix it reds three packages**, because the fix moved what the
   degenerate does. Corrected in the file and recorded in `REVIEW-r138` §2.4. It is the tree's oldest law and
   I broke it in the same pass in which I quoted it twice.

## §8 CHANGE LOG — the receptacle (`docs/06` §3)

| date | change | reason |
|---|---|---|
| 2026-08-15 (r138) | unit authored. `G-NCT-a` RED (8 of 16) and `-c` RED (6 of 16) at `f2a64f2e7` by run; `-b` and `-d` green | `24GROUND-P22`. A false ADMIT on the `docs/00:47` IMMUTABLE in the CONTRADICTION direction, served `measured` and cited, reached by writing an ordinary negative specification clause — and, on the same members, the sentence's own asserted conjunct withheld. |

## §9 FINDINGS RECEPTACLE

*(empty — the builder writes what it finds wrong in a frozen file here, or in its `## HOLES`.)*
