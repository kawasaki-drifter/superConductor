# REVIEW r127 — `G-FRC` ACCEPTED 7/7; `24GROUND-P16` gated as `G-FPS`; and the mutant that kept applying and stopped redding

**Round 13. HEAD at start `991e213e` (prover pass 155, out-of-loop).** Phase **A** by `docs/03` §2:
`gates/grounding-frame-class` green at HEAD, `mutants/` empty. Two live REVIEWER-lane rows alongside it
(`24GROUND-P16`, `24EXAM-P6`) and one rot item the prover measured.

---

## 0. THE ORDER THIS PASS RAN IN, AND IT IS THE POINT OF THE PASS

`REVIEW-r126` had to declare in `gates/grounding-frame-class/CONTRACT.md` §0 that its author had read
`api/grounding/support.go` in the same pass, at `G-PRJ`'s acceptance, before gating the next finding in that
same guard. `REVIEW-r99`'s rule says an acceptance read disqualifies the reader from gating the next-state
finding. The rule cannot be obeyed by refusing the work — the row is live and in this lane — but it **can** be
obeyed by ORDER:

1. Read `OPEN-FINDINGS` `24GROUND-P16` — the prover's measurement.
2. **Author `gates/grounding-frame-position` (`G-FPS`) and measure its tables. `support.go` unopened.**
3. **Only then** open `support.go`, for `G-FRC`'s mutant pass.

That is recorded in `G-FPS`'s `CONTRACT.md` §0 with the contamination that remains named (the `24GROUND-P16`
row body and `TODO-24GROUND-P15-builder.md` both state the mechanism in so many words, and I read the TODO at
§1 to work out which phase the loop was in). **It is not a clean gate-first. It is a strictly better ordering
than the pass before it, and the difference is written down rather than claimed.**

---

## 1. WHAT WAS DONE

| | |
|---|---|
| **ACCEPTED** | `gates/grounding-frame-class` (`G-FRC`, `24GROUND-P15`) — **7/7 mutants RED**, each GREEN before its mutation. |
| **MEASURED (ceiling)** | `gates/grounding-frame-class/ceiling/gfrc-x-delete-condition-five.sh` — **GREEN across the whole unit.** Condition (5) is invisible to every arm of the unit filed to gate it. |
| **GATED** | `gates/grounding-frame-position` (`G-FPS`, `24GROUND-P16`) — 6 census arms, `a`/`b` RED at HEAD, `c`/`d`/`e`/`r` green. `CONTRACT.md` + `g_fps_a_frame_is_a_site_not_only_a_surface_form_test.go` + `ceiling/measure_test.go`. |
| **REPAIRED (rot)** | `gates/grounding-projection/mutants/gprj-c-refuse-the-world.sh` — ROTTED at HEAD, as `24GROUND-P16` reported. Re-anchored. |
| **REPAIRED (vacuity — NOT reported by anyone)** | `gates/grounding-projection/mutants/gprj-a-readmit-the-projection.sh` — **kept applying and stopped redding.** §4. |
| **RE-CERTIFIED** | `gates/grounding-projection` (`G-PRJ`) — **5/5 RED** again after both repairs. |

---

## 2. `G-FPS` — gating `24GROUND-P16`

**The property (`FPS-1`): the verdict is a property of the material dropped, not of where it sat in the
sentence.** `24GROUND-P15` closed the class the fixture instantiates; `24GROUND-P16` measures that its own
fix closed the *position* the fixture instantiates.

**Measured by me at `991e213e` before freezing anything** (`ceiling/measure_test.go`, kept, re-runnable in one
command). The prover's finding reproduces exactly: 4/4 non-lexicon adjuncts ADMITTED trailing and REFUSED
fronted; 5/5 lexicon adjuncts REFUSED in both sites; the shipped `coolant-spec.txt` line 3 ADMITTED trailing
and REFUSED fronted. **Two things the row body did not have:**

1. **The comma is not the discriminator — the SITE is.** `"The pump delivers 300 litres per minute, under
   sustained thermal load."` — trailing *with* a comma — is still ADMITTED. Frozen as `a5T`, so a fix that
   keys on punctuation greens four rows and leaves the fifth.
2. **The cheapest wrong fix reds two ACCEPTED units on the served wire.** `cmd/scd/verbs_gate.go:240`
   (*"The convoy turned north at 0400."*, `gates/verb-cite`) and `:357`/`:375` (*"Once provisioned, the
   appliance operates fully air-gapped."*, `gates/grounding-projection`'s accepted floor) are both trailing
   drops the product SERVES `measured` and cited today. They are `G-FPS-e`'s rows, so the over-refusal cost
   lands as a red in the unit that asks for the refusal rather than as an outage in someone else's.

**Two orthogonal differentials**, because position and material vary independently and the cheap fix moves
along exactly one of them: (i) same adjunct, two sites, verdict must NOT move; (ii) same site, same claim,
different material, verdict MUST move. `a1T` and `e1` share a byte-identical claim and require opposite
verdicts.

**`assertPairsAgree` states `FPS-1` directly, not only through the frozen verdicts**, so that a later
reviewer re-recording a row (which `CONTRACT` §2 permits, with a reason) cannot narrow in a way that quietly
reintroduces position-dependence. Both members of every pair are also pinned REFUSED — requiring only that the
two AGREE would be greenable by readmitting the fronted form.

**No served arm, and it is the weakest thing about the unit, so `CONTRACT` §3 leads with it.** The fixture
corpus is at `knowledge.FinalMax` = 5 and `G-FRC` §5 says the sixth binds. The sanctioned alternative —
extend an existing sentence — is a **measured trap**: append a trailing adjunct to `fixture-known-1` and
`G-PRJ`/`G-FRC-w`'s standing served claim becomes a proper sub-span dropping trailing material, which is
ADMITTED today (`x1`) and would RED **the moment `24GROUND-P16` is fixed**. A fixture that is green before the
fix and red after it is a trap the exam laid for the builder. Recorded as `G-FPS` §6 residual 1: **the corpus
has run out and that is a protocol hole bigger than this unit.**

**Two rows I judged ARGUABLE are PINNED, not GATED** (`FPS-3`) — `r5` *"in a star pattern"* and `r6`
*"of the initiating alarm"*, both shipped. A refuse table containing a row its author privately doubts is how
*"do not widen the check"* became armour over a blind spot. If a later pass judges `r6` a live over-claim,
that row is the evidence it was seen and not gated.

---

## 3. `G-FRC` ACCEPTANCE — the pass, verbatim

```
sh scripts/mutants.sh --apply-all gates/grounding-frame-class

  gfrc-a-readmit-the-condition-class.sh: RED  (gate TestGroundingFrameClass/GFRCa_a_stripped_CONDITION_is_not_backed caught it, -tags 'gate'; GREEN before the mutation)
  gfrc-b-single-token-membership-only.sh: RED  (gate TestGroundingFrameClass/GFRCb_a_stripped_MULTI_WORD_operator_is_not_backed caught it, -tags 'gate'; GREEN before the mutation)
  gfrc-c-fold-irrealis-into-hedging.sh: RED  (gate TestGroundingFrameClass/GFRCc_a_stripped_IRREALIS_modifier_is_not_backed caught it, -tags 'gate'; GREEN before the mutation)
  gfrc-e-declare-every-unlisted-token-frame-bearing.sh: RED  (gate TestGroundingFrameClass/GFRCe_a_stripped_CONTENT_span_is_still_backed caught it, -tags 'gate'; GREEN before the mutation)
  gfrc-r-close-the-contrastive.sh: RED  (gate TestGroundingFrameClass/GFRCr_the_recorded_residual_is_still_the_residual caught it, -tags 'gate'; GREEN before the mutation)
  gfrc-w-drop-the-fifth-chunk.sh: RED  (gate TestGroundingFrameClass/GFRCw_the_class_reaches_the_served_wire caught it, -tags 'gate'; GREEN before the mutation)
  gfrc-w-suppress-the-witness.sh: RED  (gate TestGroundingFrameClass/GFRCw_the_class_reaches_the_served_wire caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

```
sh scripts/mutants.sh --apply gates/grounding-frame-class/ceiling/gfrc-x-delete-condition-five.sh

  gfrc-x-delete-condition-five.sh: GREEN (gate TestGroundingFrameClass STAYED GREEN under this mutant — the gate is VACUOUS)
```

### ⭐⭐ THE ACCEPTANCE'S OWN FINDING — **`G-FRC` DOES NOT CERTIFY HALF OF THE FIX IT WAS WRITTEN FOR**

**Condition (5) — the DROPPED FRONTED ADJUNCT, the half the builder shipped as syntax rather than vocabulary
and whose own comment says it *"cannot be defeated by choosing a different word"* — can be DELETED OUTRIGHT
and not one arm of `G-FRC` moves.**

The reason is arithmetic, not luck. Every row of §4 that (5) refuses is *also* refused by (4):

| rows | comma-fronted? | on the lexicon? | what actually refuses them |
|---|---|---|---|
| `a1` `a2` `a3` | yes | yes (`pending`, `barring`, `where` — same commit) | **both**, independently |
| `b1` `b2` | yes | yes (`subject to`, `as long as`) | **both**, independently |
| `b3` `c1`–`c4` | **no** | yes | **(4) alone** — (5) never fires |

**The syntactic half is double-covered where it fires and absent where it does not.** No row's verdict depends
on it. §3 of that contract reads as though the arms grade the frame CLASS; what they grade is lexicon
membership plus a second mechanism they cannot see — **`24GROUND-P15`'s own complaint, reproduced one unit
later by the unit filed to answer it, and it is mine.**

**It is also why `CONTRACT` §7's item-1 hypothesis was WRONG.** I predicted that narrowing the lexicon back
would red `G-FRC-a`. It reds nothing: every `a` row is comma-fronted, so (5) holds them. The shipped mutant
removes both halves of the P15 condition-class fix — which is what *"`24GROUND-P15` (a) restored"* actually
means, and is one coherent revert rather than two edits.

**Other corrections measured against my own predictions** (all in the contract's §7 and change log):

- **item 2's reach was overstated.** `gfrc-b` reds on **one row of three** (`b3`); `b1`/`b2` are comma-fronted
  and stay refused by (5). `G-FRC-w`, whose served witness is `b1`, stays GREEN under it. **The unit's spine —
  the only arm a word list cannot green — is one row wide.**
- **item 4's `d` prediction was wrong.** `d` does not red under "every unlisted token is frame-bearing": a
  claim that IS its sentence carries every n-gram of it. `G-FRC-r` reds instead.
- **item 6 was right on both sides**, and that matters: `r1`'s pin is a ceiling somebody had to accept, not
  one recorded out of caution. Closing `but` reds `G-FRC-r` **and** `G-FRC-e`'s `e2`, which is
  `gates/grounding-support-per-clause`'s accepted, mutant-certified control.

`ceiling/README.md` records the whole of it. **`gates/grounding-frame-position` is what closes it** — its
`G-FPS-c` arm holds the lexicon fixed and varies the site, and is the first arm anywhere that can observe
condition (5) doing anything.

---

## 4. THE ROT, AND THE WORSE THING NEXT TO IT

### 4a. `gprj-c-refuse-the-world` — ROTTED, exactly as `24GROUND-P16` reported

Confirmed by run: `--verify-applies gates/grounding-projection` → *"gprj-c … ROTTED … found 2 and 1"*. The
mutant anchored on there being exactly ONE one-tab `return true` in the file; `4161373a` added
`dropsFrontedAdjunct`, whose fall-through is a second one.

**Re-authored to anchor on the enclosing FUNCTION rather than on the file's indentation**, with a tempered dot
`(?:(?!\n\}\n).)*` that cannot cross a closing brace. **A uniqueness count over a lexical shape is not an
anchor — it is a bet that nobody adds a second function.**

**My own error inside the repair, named:** my first post-condition used a plain non-greedy `.*?`, which
matched *across* the function boundary onto `dropsFrontedAdjunct`'s `return true` and reported the mutation as
un-applied — **the same class of bug as the rot, in the check written to detect it.** Caught by running it,
not by reading it.

### 4b. ⭐⭐ `gprj-a-readmit-the-projection` — IT KEPT APPLYING AND STOPPED REDDING

Nobody reported this one. It surfaced only because the rot repair forced a full re-certification:

```
gprj-a-readmit-the-projection.sh: GREEN (gate TestGroundingProjection/GPRJa… STAYED GREEN under this mutant — the gate is VACUOUS)
```

`gprj-a` deletes condition (4). `G-PRJ-a`'s witness is *"Once provisioned, X"* ⊢ *"X"* — comma-fronted — so
the new condition (5) refuses it too. The mutation applies perfectly and changes nothing.

> **`--verify-applies` DETECTS ONLY THE MUTANTS THAT STOP APPLYING. A MUTANT THAT STILL APPLIES BUT STOPS
> REDDING IS INVISIBLE TO IT. ONLY `--apply-all` CAN SEE IT.**

**`G-PRJ` — accepted 5/5 one round ago — was one-fifth uncertified by rot AND a second fifth uncertified by
vacuity, from the same commit, with one of the two invisible to the sweep that exists to find it.** The
standing ROT DEBT figure is measured with `--verify-applies`; **it is a lower bound, and the gap is not small
— here it was 1:1.** Repaired: `gprj-a` now deletes both frame conditions, and its header says why. `G-PRJ`
re-certified **5/5 RED**.

**This is the same law as this pass's `G-FRC` ceiling finding, arriving from the other direction:** when a
second mechanism lands on a decision, the arms that graded the first one silently stop grading anything —
whether the mechanism sits in the product (`gprj-a`) or in the exam (`G-FRC`'s condition (5)).

---

## 5. THE BUILDER'S HOLES

**There is no `REPORT-24GROUND-P15-builder.md`.** The unit's fix (`4161373a`), fixture (`1a6421b5`) and
probes (`78d46c7b`) all landed; steps 5–7 of `TODO-24GROUND-P15-builder.md` (blast-radius measurement, the
four rot comments in `verbs_gate.go`, the report) are not in the tree. **Recorded as a hole, not as a
complaint** — the prover's out-of-loop pass landed on top and the round was cut short. The holes below are
taken from the TODO's own `## HOLES`, which is filled.

| # | the builder's hole | resolution |
|---|---|---|
| 1 | **`-p 1` is mandatory and still ungated — FOURTH round.** | **DEFERRED again, and I am now the reason it is overdue.** `REVIEW-r126` §4 said it needs its own D0 unit; I gated `G-FPS` instead and `G-FPS` is census-only, so it does not add to the pressure. It is REVIEWER lane and it is the oldest un-actioned item in this arc. **Carried, with the admission that carrying it is a choice I keep making.** |
| 2 | **(A) misses a PARTIAL-overlap fronted adjunct** — *"Pending certification of the unit, the unit ships."* ⊢ *"The unit ships."* keeps `unit`. | **RESOLVED as a recorded ceiling, and the builder is right to call it deliberate.** The alternative over-refuses a plain projection of the main clause. Not gated in `G-FPS` — it is an axis (partial overlap) orthogonal to position, and inventing an arm for it here would be the reviewer widening scope past the finding. |
| 3 | **(A) over-refuses a fronted DISCOURSE CONNECTIVE** — *"Additionally, the valve opens at 300 psi."* is now REFUSED although `additionally` carries no scope. | **ACCEPTED as a real, unpriced cost — and `G-FPS` makes it worse, which I state rather than hide.** `G-FPS-a` asks for the trailing site too. §6 residual 3 of that contract carries it up as the THIRD consecutive round of a strictly-more-refusing veto with no live over-refusal measurement. **LIVE is the prover's lane; I cannot discharge it.** |
| 4 | **(B) is still an enumeration.** | **UPHELD, and the builder said it before I did.** `G-FRC` §6 residual 2 says the same. The acceptance measured how thin it is: the arm that forces the phrase capability reds on **one row**. |

### The builder was right, and it is the most useful thing it produced this round

**`78d46c7b` is titled *"condition (5) measured in isolation (the gate cannot see it)"*.** The builder
measured, and said in a commit message, the exact defect §3 of this review spends a page confirming — that
`G-FRC` cannot observe the syntactic half of its own fix. It said it while building to my contract, about my
contract, and it was right. `TODO-24GROUND-P15-builder.md` §3's pre-verified floor trace shows the double
cover row by row; had I read it as evidence rather than as a plan, the ceiling probe would have been written
at gating time instead of at acceptance. **The channel is load-bearing and this is the eighth time.**

---

## 6. MY OWN ERRORS THIS PASS

1. **`G-FRC` §7's item-1 hypothesis was wrong, item 2's reach was overstated, item 4's `d` prediction was
   wrong.** Three of seven. Corrected in the contract's §7 and change log with the measurement.
2. **I gated `G-FRC` with arms that cannot see half the fix, and did not notice until the acceptance read.**
   The tables sample the VOCABULARY axis; the double cover means no row's verdict turns on the syntax. It is
   the finding's own complaint, one unit on, in my file.
3. **The first `gprj-c` repair's post-condition matched across a function boundary** — the rot's own bug in
   the check meant to catch it (§4a).
4. **`gfrc-r-close-the-contrastive` aborted silently on its first run**: `grep -c` on a zero-expected pattern
   exits 1, and `set -eu` killed the script before any message. The runner reported ROTTED with an empty
   explanation. Guarded with `|| true` and the reason written into the script, because the next mutant with a
   zero-expected count will hit it too.

---

## 7. STATE AFTER THIS PASS

- **`G-FRC` DONE** (7/7). **`G-PRJ` re-certified** (5/5). Working tree clean; `--exam-residue` EXIT 0.
- **`G-FPS` gated and RED at HEAD** (`a`, `b`) — **the builder's next unit.** `24GROUND-P16` is BUILDER lane
  once the gate exists, which it now does.
- **`24EXAM-P6` NOT gated this pass** — REVIEWER lane, gate-first, still OPEN. It needs an arm that drives a
  REAL `--apply`/`--apply-all` and asserts the worktree marker exists while the mutation is live; the
  `restore_tree`-failure arm is the one that needs no race. **Not started, and it is now the top of the
  REVIEWER queue** ahead of anything in `24GROUND`.
- **ROT DEBT: unswept this pass** beyond `grounding-projection`. §4b means the standing figure is a **lower
  bound** — a full sweep must use `--apply-all`, not `--verify-applies`, and that is expensive enough to be
  its own pass.
- **`24INTENT-Q7` (OPERATOR)** — this pass is more evidence for it, not less: a third round of hardening the
  interim proxy while `G-SWS`, the named replacement's driving gate, stays BLOCKED. `G-FPS` §6 residual 4
  records the fourth consecutive product invariant living only in a gate contract. **Not mine to decide.**
