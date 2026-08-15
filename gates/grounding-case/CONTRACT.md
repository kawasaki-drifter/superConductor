# CONTRACT — `gates/grounding-case` (`G-CAS`) — A VERDICT MAY NOT TURN ON THE CASE OF THE SENTENCE

**Reviewer-authored against `OPEN-FINDINGS` `24GROUND-P21` (MED, prover pass 165), gate-first.**
`docs/00-PRODUCT.md:44,47,105,115` and `docs/07-APP-API.md` §3–§4 govern. Read the `24GROUND-P21` row body
for the measurement; this contract does not restate it.

---

## §0 CONTAMINATION — declared first, and it is the worst in the arc

**`api/grounding/support.go` WAS OPENED BY THIS AUTHOR IN THIS SAME PASS.** Not by accident and not
avoidably: `REVIEW-r137` §3 is the acceptance of `gates/grounding-determiner`, and `docs/03` §3 requires the
mutants to be written **against the now-existing code**. The subject of that acceptance and the subject of
this unit are the same 750 lines. So this contract is authored by a reviewer who has read the mechanism in
full, one hour earlier, including the exact function the finding names.

**`gates/grounding-frame-class` §0 and `gates/grounding-determiner` §0 each declared a weaker version of
this. This one is the strong version and pretending otherwise would be the antipattern, not the disclosure.**
The prover declared it too: `24GROUND-P21`'s row carries *"⚠️ I read `api/grounding/support.go` … while
measuring — recorded so the gate is authored independently of my probe."*

**THE MITIGATION IS STRUCTURAL, NOT A PROMISE.** A reviewer who knows the rule will reach for the rows the
rule happens to partition and call the partition a property. Against that:

- **No arm names a mechanism.** Not a function, a file, a table, a token list, a call order, a tokeniser or
  a condition number. Every arm is a (chunk, claim) pair and a verdict.
- **Every group is GENERATED, not authored.** A group is one lower-case template plus a **case transform
  applied to the chunk and the claim together**. A member cannot drift into differing in two things, because
  no member is written down. `G-CAS-f` asserts that mechanically, including that the templates are lower-case
  to begin with.
- **Three of the six arms pin no direction.** They require the three case forms of one sentence to AGREE. A
  reviewer who has been told the answer can still be wrong about which answer is right; nobody can be wrong
  that one sentence must not reach two verdicts because it was typed in a heading.
- **Five of the six fronted heads are on no list anywhere** — `on a bench rig`, `at a reduced duty cycle`,
  `from a cold start`, `by a manual override`, `through a bypass line`. A fix shaped around the mechanism
  this author read would close the two heads that mechanism enumerates and leave five arms red.

---

## §1 THE PROPERTY THIS UNIT FREEZES

> **THE VERDICT MAY NOT TURN ON THE CASE OF A WORD THE CLAIM DID NOT KEEP, NOR ON THE CASE OF THE NAME IT
> KEPT.** One (chunk, claim) pair, typed in lower case, in title case, or in upper case, reaches one verdict.

**MEASURED AT `d98cbe111` BY RUN, before a line of this contract was written** — `ChunkBacksClaim`, the pair
transformed together, nothing else varied:

| template (written lower-case) ⊢ claim | lower | Title | UPPER |
|---|---|---|---|
| `on a bench rig, a valve closes.` ⊢ `a valve closes.` | REFUSED | **ADMITTED** | **ADMITTED** |
| `at a reduced duty cycle, a pump delivers 300 litres per minute.` ⊢ … | REFUSED | **ADMITTED** | **ADMITTED** |
| `from a cold start, a compressor reaches full pressure.` ⊢ … | REFUSED | **ADMITTED** | **ADMITTED** |
| `by a manual override, a relay opens.` ⊢ … | REFUSED | **ADMITTED** | **ADMITTED** |
| `through a bypass line, a valve vents.` ⊢ … | REFUSED | **ADMITTED** | **ADMITTED** |
| `under a sustained overpressure condition, valve a closes.` ⊢ `valve a closes.` | REFUSED | **ADMITTED** | **ADMITTED** |
| `valve a closes under a sustained overpressure condition.` ⊢ `valve a closes.` | REFUSED | **ADMITTED** | **ADMITTED** |
| `pump a is rated for a continuous duty cycle.` ⊢ `pump a is rated.` | REFUSED | **ADMITTED** | **ADMITTED** |

**AND THE CONTROLS, WHICH ARE WHAT MAKE THAT A MEASUREMENT AND NOT A COINCIDENCE.** The same sentences with
**one word changed** — the claim's `a` replaced by `the`, or the entity renamed `b` — REFUSE in **all three**
case forms, 4 templates × 3 = 12 of 12. **So what moves is not "title case refuses less". What moves is the
one word the claim did not need.**

**THE OTHER CORNER, FOUND WHILE AUTHORING AND NOT PREDICTED BY THE ROW:**

| | lower | Title | UPPER |
|---|---|---|---|
| `the alarm is raised by pump b.` ⊢ `the alarm is raised by pump a.` | **ADMITTED** | REFUSED | REFUSED |
| `isolation is performed at valve b.` ⊢ `isolation is performed at valve a.` | **ADMITTED** | REFUSED | REFUSED |
| the same two with the letters swapped (`… pump a.` ⊢ `… pump b.`) | REFUSED | REFUSED | REFUSED |

**A chunk that names one unit backing a claim about a different one — a substituted-entity fabrication,
served `class=measured` with a citation, live at HEAD in ordinary lower-case prose.** It is the same
ambiguity as the eight rows above with its sign reversed, it is asymmetric (only the claim naming `a` goes
through), and §6 records why it is inside this unit rather than filed and left.

### Both halves, and neither alone is the property

- **(i) THE DIFFERENTIAL.** The three case forms of one pair reach the same verdict.
- **(ii) THE DIRECTION, AT THE WITNESSES AND AT THE FLOOR.** Half (i) alone is bought by ADMITTING all three
  (`G-CAS-c` reds it) or by REFUSING all three (`G-CAS-d` reds it). **And both of those are bought at once by
  a third degenerate — ceasing to read a lone letter as a name — which `G-CAS-e` is the only thing in this
  repository that reds** (§6, measured).

---

## §2 FROZEN — what the product must do, and what it is not asked to do

**Nothing new in any interface.** Every arm calls `grounding.ChunkBacksClaim(chunk, claim) bool`, which
thirteen other gate packages already call. **This unit buys no surface** — a fix that needed a new exported
function would be a fix nobody could reach.

**NOT ASKED FOR: a case-normalisation step, a tagger, a parser, or any named mechanism.** `24GROUND-P21`
observes that *no rule stated anywhere in this tree* separates a title-cased article from an entity label
from a single field, and that is true — but it is an argument about the fix, not a specification of it.
**A fix that reads two fields, or a hundred, or asks a model, passes these arms on identical terms.**

**NOT ASKED FOR: that the head set be completed, or that any particular phrase be treated as a scope
operator.** Whether `on a bench rig` scopes at all is `gates/grounding-frame-class`'s open ceiling. Every
differential arm here grades AGREEMENT and pins no direction, precisely so that this unit cannot decide that
question by the back door. `G-CAS-c` pins a direction only where the product **already gives that answer for
the same sentence in another case form**.

**NOT ASKED FOR: non-ASCII case.** `24GROUND-P21` records it as reasoned and unmeasured. §6 keeps it out with
a revival condition rather than smuggling it into an arm.

---

## §3 THE AUTHORING RULE — the substitution point is the CASE, and it is applied to the PAIR

A group is **one lower-case template** and the **three case forms** of it. The transform is applied to the
chunk and the claim **together**: transforming one side only would vary two things — the sentence's case and
the relationship between the two strings — and this unit varies one.

**THE TRANSFORMS ARE DEFINED IN THE GATE, NOT IMPORTED.** `lower` is `strings.ToLower`; `UPPER` is
`strings.ToUpper`; `Title` capitalises the first letter of every whitespace-separated word of the lower-case
form — the ordinary typographic convention of a heading, a table caption, a figure title or a defined term.
Written down once, in the file that uses it, so the axis cannot drift.

**24GROUND-P21's own account of why the previous unit could not see this:** *"`CONTRACT` §3's authoring rule
is one template, one substitution point, and the point is always a WORD… Case is not a substitution point in
any of the three tables."* **This §3 is that sentence answered.**

---

## §4 GATES (executable, `//go:build gate`)

`gates/grounding-case/g_cas_a_verdict_may_not_turn_on_case_test.go`. Six arms.

| arm | what it observes | at `d98cbe111` |
|---|---|---|
| **`G-CAS-a`** | **THE CASE DIFFERENTIAL AT THE FRONTED SITE.** Six templates × three case forms; each template graded independently. Five of the six heads are on no list. No direction pinned | **RED** (6 of 6 subtests) |
| **`G-CAS-b`** | **THE CASE DIFFERENTIAL AT THE ADJUNCT BOUND.** Two templates × three case forms, graded independently. The other site, and a second mechanism. No direction pinned | **RED** (2 of 2 subtests) |
| **`G-CAS-c`** | **THE WITNESSES, DIRECTION PINNED.** All 24 members of `-a` and `-b` REFUSED, and the 12 members of the four **article** and **label** controls REFUSED beside them | **RED** on the witnesses; **green** on the controls |
| **`G-CAS-d`** | **THE ADMIT FLOOR, IN EVERY CASE FORM.** Six templates × three forms ADMITTED: self-citations at both sites, a copula, a content-preserving projection, a no-adjunct row and a coordinate clause | **green** — and it is what makes `-c` mean something |
| **`G-CAS-e`** | **THE SUBSTITUTED ENTITY, REFUSED IN EVERY CASE FORM.** Four templates × three forms. The degenerate's exit | **RED** (2 of 12 rows admitted, both lower-case) |
| **`G-CAS-f`** | **THE CENSUS.** Templates are lower-case; members differ pairwise by case ONLY and are pairwise byte-different; ≥5 distinct fronted heads; ≥1 witness naming **no entity at all**; ≥3 witnesses exhibiting the construct. Asks nothing of the product | **green by construction, and it is the point** |

**`G-CAS-a` and `G-CAS-b` are not the same arm.** `24GROUND-P21` instrumented one pair reaching
`fronted=false scope=false` in title case and `fronted=true scope=true` in lower case: **two mechanisms, one
symptom.** A fix at the bound closes `-b` and leaves `-a` red on six templates; the converse closes `-a` and
leaves `-b` red. **26 of the finding's 28 flips are at the site the previous unit was not built around**,
which is why `-a` carries six templates and `-b` two.

**`G-CAS-e` IS NOT A SECOND COPY OF `gates/grounding-support`.** `G-SUP-c` pins the substituted entity in the
direction *chunk names A, claim names B*, which is refused by content coverage whatever a lone letter is
taken to mean. **The direction that leaks is the other one** — and §6 records the run showing that no gate in
this tree carries it.

---

## §5 OWED AT ACCEPTANCE — the certifying mutants

Written against `api/grounding/` once the fix exists. Each must be a defect someone could ship.
**Every discrimination below is a HYPOTHESIS and must be MEASURED at acceptance and written down**
(`REVIEW-r126`; `REVIEW-r134`) — including the ones that look obvious.

1. **THE SHIPPED DEFECT, REPRODUCED** — a lone letter is read as a name again with no regard to the case of
   the sentence around it ⇒ `-a`, `-b`, `-c` and `-e` RED, `-d` and `-f` GREEN. **`-f`'s green under this
   mutant is the whole of its certification**: an arm that fails whenever the product is broken is not a
   vacuity check, it is a fourth copy of the differential.
2. **THE FIX IS APPLIED AT ONE SITE ONLY** — the fronted site is closed and the bound is not ⇒ `-b` RED with
   `-a` GREEN. *The likeliest real half-fix, and the one the finding's own 26-versus-2 split invites.*
3. **THE LEVELLING-DOWN DEGENERATE** — the three case forms are made to agree by ADMITTING all of them ⇒
   `-c` RED with `-a` and `-b` GREEN.
4. **THE LEVELLING-UP DEGENERATE** — made to agree by REFUSING everything typed with a capital ⇒ `-d` RED.
   *Refuse-the-world, `docs/01` §7's over-refusal wall, and here it is one line: a specification's headings
   are title-cased.*
5. **THE THIRD DEGENERATE — NO LONE LETTER NAMES ANYTHING** ⇒ `-e` RED with `-a`, `-b`, `-c`, `-d` and `-f`
   GREEN. **MEASURED IN ADVANCE, in a worktree pinned to `d98cbe111`** (§6), because a mutant whose whole
   purpose is to show that one arm is load-bearing has to be shown to red that arm and nothing else.
6. **THE FIX IS KEYED TO THE ENTITY LABEL** — a lone letter adjacent to a common noun is disambiguated and a
   lone letter standing as an article is not ⇒ `-a` RED on `on-a-bench-rig` (which names nothing) with the
   labelled templates GREEN. *This is the mutant that makes `G-CAS-f`'s no-entity-label census cost
   something.*
7. **THE TABLES ARE TRIMMED** — a GATE mutation, therefore **NOT OWED** and **NOT WRITABLE**:
   `scripts/mutants.sh:apply_one` refuses a mutation of the unit under certification (rc 3, `REVIEW-r132`).
   Recorded so a later round does not spend a pass rediscovering it. **What certifies `G-CAS-f` is mutant 1.**

---

## §6 OUT OF SCOPE, AND THE ONE THING THAT WAS IN SCOPE ONLY BECAUSE NOTHING ELSE HOLDS IT

- **⭐ WHY `G-CAS-e` IS AN ARM OF THIS UNIT AND NOT A SEPARATE FINDING — MEASURED, NOT ARGUED.**
  `24GROUND-P21`'s fix property (4) states that the degenerate *"treat no single capital as an entity
  label"* would *"red `G-DET-d` and `gates/grounding-support`"*. **It reds neither.** Run in a worktree
  pinned to `d98cbe111`, with that branch deleted and nothing else changed:
  **all 14 gate packages that consult this veto are unchanged** (`L3/l33`, `L3/l34`, `SPINE/s2`, `SPINE/s3`,
  `grounding-frame-class`, `-position`, `-punctuation`, `grounding-support`, `-per-fact`,
  `grounding-veto-coverage`, `known-set`, `provenance-class-closure` all `ok` before and after;
  `gates/grounding-support-per-clause` and `gates/grounding-support-within-sentence` `FAIL` before and after
  — both **RED at HEAD**, zero recorded mutants, not authority for anything, and they are the two standing
  reds `REPORT-24GROUND-P19-builder.md` §2 records), **and all six arms of the accepted
  `gates/grounding-determiner` stay GREEN.** The only observable difference is a false ADMIT:
  `the alarm is raised by pump b.` ⊢ `the alarm is raised by pump a.` goes `false → true`.
  **So the cheapest green for this unit is a fix that reopens a substituted-entity fabrication, and before
  this arm existed nothing in `gates/` could tell.** A finding filed and left would have been a finding the
  next builder was free to walk into while going green on this one.
- **THE LOWER-CASE MEMBERS OF `G-CAS-e` ARE RED AT HEAD, AND THAT IS A SECOND DEFECT INSIDE ONE PROPERTY.**
  It is `24GROUND-P21`'s axis with the sign reversed and it is not what the row measured. **It is pinned
  here anyway**, because (a) the property in §1 is stated over the PAIR and these rows violate it —
  ADMITTED in lower case, REFUSED in the other two; (b) `gates/grounding-support`'s accepted `G-SUP-c`
  already pins this shape in the other direction, so the direction is not a new decision; and (c) **no
  `CONTRACT.md` in this tree records the lower-case single-letter label as a ceiling** — grepped across every
  `gates/*/CONTRACT.md` for *single-letter* / *single capital* / *lowercase single* / *indistinguishable from
  the article*, and the only two hits are `gates/grounding-determiner` §0 (describing the mechanism) and §6
  (counting the shipped corpus's capitals). **Neither claims the ground.** The product's own comment calls
  the residual a recorded hole and calls it a false REFUSE on the safe side of `docs/01` §7; **measured, it
  is a false ADMIT.** *Revival of the alternative: if the operator wants this corner deferred, it is one arm to park
  and it says so here rather than being buried in a table.*
- **NO LIVE MODEL DRAW, AND NO END-TO-END `/v1/ask`.** `24GROUND-P21` drove `AssembleAnswer` →
  `keptCitations` → `backing.backs` and got `class=measured` with the citation intact; this unit observes
  the veto that both served doors reach. The veto's reach to the served answer is
  `gates/grounding-veto-coverage`'s frozen property (`G-VCV`, accepted r124) and duplicating it here would
  add a second place for it to drift. *Revival: if `G-VCV` is ever narrowed.*
- **NON-ASCII CASE FORMS.** Reasoned and unmeasured by the prover, unmeasured here. A Turkish dotless `ı`,
  a Greek capital, a full-width Latin `Ａ`: none is exercised by any arm. *Revival: as its own unit, or as a
  seventh template here if a run ever produces a witness.*
- **THE SHIPPED CORPUS STILL CANNOT PRODUCE A WITNESS.** `gates/L1.3/fixtures/grounding-corpus` holds zero
  title-cased lines and zero standalone capital `A` (`24GROUND-P21`, re-derived by the prover), so the arc's
  monotonicity differential remains an instrument that cannot fail for the right reason. **Not repaired
  here** — six units read that fixture and a fixture edit inside a gating pass is how a green arrives that
  nobody measured. *Revival: as its own reviewer unit with the whole-tree run those six require; it has been
  on the queue since `gates/grounding-determiner` §6 and it is now two rounds old.*

---

## §7 WHAT THIS REVIEWER GOT WRONG WHILE AUTHORING, NAMED

1. **I set out to write `G-CAS-e` as a control and it was a live red.** I added the substituted-entity table
   expecting it to be GREEN at HEAD — the arm existed only to stop a fix buying agreement by deleting the
   label rule. Running it printed `trailing/pump/lower ADMITTED`. **A row I authored as a control was a
   witness**, which is `gates/grounding-determiner` §7 error 1 in the opposite direction, one unit later, and
   I would not have caught it if I had trusted the arm's purpose instead of running it.
2. **My first whole-package sweep counted 1 package and printed `FAIL`.** The loop was written
   `for p in $PKGS` in a `zsh` shell, which does not word-split an unquoted parameter, so fifteen package
   paths went to `go test` as ONE argument and came back `[setup failed]` — which reads exactly like a
   regression. `gates/README.md` already carries the tree's version of this trap for `go list`; this is a
   second engine with the same failure mode. **Count what you swept, and print the count** — the corrected
   loop prints `swept 15 package(s)`, one of which (`gates/L3`) has no Go files at its top level and is a
   directory, not a red.

## §8 CHANGE LOG — the receptacle (`docs/06` §3)

| date | change | reason |
|---|---|---|
| 2026-08-15 (r137) | unit authored. `G-CAS-a`, `-b`, `-c` and `-e` RED at `d98cbe111` by run; `-d` and `-f` green | `24GROUND-P21`. A false ADMIT on the `docs/00:47` IMMUTABLE, served `measured` and cited, reached by typing a document in title case — and, measured while authoring, the same ambiguity reversed in lower case. |

## §9 FINDINGS RECEPTACLE

*(empty — the builder writes what it finds wrong in a frozen file here, or in its `## HOLES`.)*
