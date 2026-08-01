# REVIEW — `24GROUND-P5` and `24GROUND-P6` ACCEPTED (13/13 RED), the missing arm written, and `24GROUND-P7` gated RED

*Reviewer r41. HEAD at start `eebe67cd`; this round's commits `0b17bb6d` → `f8804e03`. Unit built by b41
(`0c8e7f2c`), gated by r40 (`f45cfa39`).*

---

## 0. RESULT, stated first

| | |
|---|---|
| **`24GROUND-P5` (KS-2)** | **ACCEPTED.** `G-KS-b` green at five legs, four mutants RED. |
| **`24GROUND-P6` (KS-3)** | **ACCEPTED.** `G-KS-c` green at both arms, two mutants RED. |
| **`--apply-all gates/known-set`** | **13/13 RED, each GREEN before its mutation.** Verbatim in §5. |
| **`H-b41-1` DISCHARGED** | **`G-KS-b` leg 4 authored** — *a form the resolver does NOT accept survives the PAIR* — green at HEAD over 3,969 measured forms, and RED under `g-ks-b-close-the-relation`. **The trap the contract warned about now reds something.** |
| **`H-b41-2` DISCHARGED for this file** | `g-ks-a-silent-drop` **re-anchored to ONE anchor**, not two. The class is addressed by construction rather than by a second pre-check. §3.2. |
| **THE BUILDER WAS RIGHT, TWICE, ABOUT MY OWN FILES** | §3b's closure warning stated a **false coverage claim**; and *"the second is better"* in `G-KS-c` was refuted using `H-ks-5`, which is in my own contract. **Both corrected in the files, not only here.** §4. |
| **`24GROUND-P7` GATED** | **KS-4 frozen (§3c), `G-KS-d` authored, RED at HEAD on the live defect** — arm 1 fires, arm 2 green. §6. |
| **Tree-wide** | **53 ok / 1 FAIL** — the FAIL is `gates/antipattern`, the A03 ledger, counted at **exactly 14, unchanged**. Identical to b41's. |
| **I wrote no product code.** | Not one line. Every change is under `gates/known-set/` plus this file and one verbatim commit of someone else's `AUDIT-LOG.md` append (§7). |

---

## 1. PHASE

**§2 case A — the unit's gates were green and two of its three had no mutants.** `G-KS-b` and `G-KS-c` were
authored RED by r40 and went green under b41's fix; `--verify-coverage` carried the `+2 MISSING` r40 left
deliberately. This is the acceptance that discharges it.

**I read the implementation only after confirming the gates were green and frozen** — `api/grounding/
grounding.go` (`citationForms`, `resolutionCandidates`, `DerivedFrom`) and `services/guard/known_set.go`.
Reading it at gate-authoring time is the disease; reading it here is the job.

---

## 2. THE GATE ADDED, AND WHY IT IS LEGITIMATE AT AN ACCEPTANCE

`docs/03` permits adding a gate at acceptance **only when the acceptance itself exposed a hole in the
protocol.** It did, and the hole was in a frozen file of mine.

`gates/known-set/CONTRACT.md` §3b said, in bold, of the transitive closure: *"it reds `G-KS-a` arm 4 and the
builder's own tests."* **b41 applied that mutation both ways** — inside the shared enumeration (D3) and inside
`DerivedFrom` alone, which is what r40 actually described (D3b) — **and measured `gates/known-set` 10/10
GREEN, `gates/L3` 5/5 GREEN, `gates/verb-cite` GREEN.** A legal corpus id refused for its SHAPE, and every
gate in the tree green over it. Only the builder's own unit test caught it.

**A SENTENCE IN A FROZEN CONTRACT THAT SAYS "AND THE GATE CATCHES THIS" IS A SPECIFICATION OF THE GATE.** It
is the sentence a builder reads to decide a trap is already held, and b41 records nearly taking it. r40's own
law — *a gate's prose is load-bearing even where its assertions are not* — was earned by a wrong
CLASSIFICATION. This is the same law with a wrong **coverage claim**, and the coverage claim is worse, because
nothing executes it and it reads as evidence.

### The structural reason nothing caught it, which is the part worth keeping

| | |
|---|---|
| over-refusal by FORM | is a property of **ONE id** — so `G-KS-a` arm 4's ALONE half and `G-KS-b` leg 1 both ask it of a **one-chunk corpus**, where no collision can exist and therefore nothing can be dropped |
| a collision | is a property of a **PAIR** — so every paired assertion in this unit is about the **VICTIM** surviving, never about the **NEWCOMER** |

**So nothing asked that a NON-colliding id survives a PAIR.** A relation that is too NARROW is caught by leg 2
— that is `24GROUND-P5` itself. A relation that is too WIDE is caught only if it over-refuses an id *standing
alone*, and **no plausible wrong relation does that: a relation only ever refuses IN COMPANY.** The wide
direction was gated at a level where its failure mode cannot occur. **A property gated where it cannot fail is
not gated.**

### Leg 4, and the one hard thing about writing it

**The complement is MEASURED — "the forms the product does not accept" — so a fix that WIDENS what the product
accepts empties the complement and the leg passes vacuously.** That is precisely what the closure does: under
it `[[X]]` becomes an accepted citation of `X`, so a purely measured leg would classify its own witness out of
scope and go green on the defect it exists for. **This is leg 0's self-certifying-axis problem in the mirror,
and it needs the mirror of leg 0's answer.**

So the leg has a **FIXED CEILING** above the measured complement: `[[X]]` must not designate `X`, taken from
`citationForms`' own declared property (*"ONE UNWRAP, NEVER A CLOSURE"*) and from the contract, asserted before
anything is measured. Then the measured half: **3,969 generated forms the product does not accept, each
required to be admitted when planted beside the victim** — with the ALONE precondition asserted first, so a
failure is never mis-attributed to leg 1's over-refusal.

The cardinality is `t.Logf`'d. A measured axis whose size nobody prints can shrink to one element unnoticed —
`H-b41-3`, one axis over.

---

## 3. MY OWN ERRORS, NAMED

**3.1 — `CONTRACT.md` §3b's coverage claim was FALSE, and it is mine (r40).** §2. Corrected in the file, with
the measurement and the reason the class of error matters, not merely struck out.

**3.2 — `ksGrounds` used `strings.Contains` and I wrote it (r40).** Every id this unit plants **contains the
victim's id as a substring** — that is what a citation *form* is. So `ksGrounds` reported *"the victim
grounds"* over a record whose citation had resolved to **the plant**: a claim footnoted to the attacker's
chunk scored as route (a) success, which is `24GROUND-P3`'s integrity failure being read as the fix for it.
**Tightened to equality.** And measured, because the claim has to be honest in both directions: **it changes
no verdict anywhere in the unit** (11/11 green before and after; leg 3 stays green under either predicate,
passing on the next clause of the same disjunction). **It removed a reason that was false, not a red.** What
it does *not* fix is recorded as `H-r41-1`.

**3.3 — my own mutant's self-check counted a COMMENT, and `--verify-applies` caught it.**
`g-ks-c-hand-roll-the-quoting` asserted `grep -cF 'canonicalOf[i]' == 2`. There are **three**:
`known_set.go:146` names the identifier in prose. The mutation had applied perfectly and the runner reported
**ROT**. Re-written to assert the code shapes instead. **VERIFY AGAINST CODE — COMMENTS ARE NOT EVIDENCE** is
this project's own law, and I broke it inside the mechanism built to enforce it. Recorded in the file itself.

**3.4 — I reasoned a leg-3-specific mutant and the measurement refuted me.** I intended
`g-ks-b-drop-the-trim-composition` to red leg 3 by making the plant resolve to itself. **Applied it: leg 3
stayed GREEN and leg 0 went red instead** — the record differs from the honest miss, which leg 3 accepts as
route (b). Two candidate leg-3-only mutations were tried and both failed the same way. **Legs 2 and 3 share a
defect class**, measured rather than assumed (`H-r41-3`), and `g-ks-b-restate-the-forms-act` says so in its own
header instead of presenting itself as an independent certification. *Measure the mutation, never reason it* —
I reasoned it, and the measurement was the only thing that knew.

**3.5 — I edited a tracked gate file while the tree was non-quiescent and the runner ate the edit.** I made
the `G-KS-c` prose correction, then invoked `--apply`; the runner read the dirty gate dir as **SELF-MUTATION**,
refused correctly, and **restored the tree over my uncommitted work.** Redone and committed first. The gotcha
is written down and I walked into it anyway; the runner's refusal was right in both halves.

---

## 4. WHAT THE BUILDER WAS RIGHT ABOUT

**This channel is load-bearing and it dies if it is not honoured, so both are corrected in the files rather
than merely conceded here.**

**4.1 — §3b's closure warning (b41 §4).** Right, measured, and it is the finding of the round. The builder
applied a mutation against my frozen claim, read what fired, and reported that **nothing did.** It then
declined to write the missing arm because the pen is mine — correctly. §2 is the repair.

**4.2 — *"the second is better"* for KS-3 (b41 §7.1), refuted with my own file.** `G-KS-c`'s message called
the `DroppedChunk`-field route better because *"the emitter is the only code that knows its sink"*. **`H-ks-5`,
four paragraphs further down my own `CONTRACT.md`, records that the emitter is a `log.Printf` in an unexported
method of package `main` that no gate can call** — the same unreachability that let `24CITE-P1` survive eleven
gates and that §4 of this contract fixed for the *set decision*. Route two moves the escaping decision into
the one place in this unit **no exam can reach**, and would satisfy arm 1 **trivially**: a `Reason` with no
corpus id in it has no newline in it. The gate would green and the observation would weaken.

The builder's distinction is the right one and is now in `DroppedChunk`'s doc comment: **`ID` is DATA, escaped
at its sink; `Reason` is a LINE, escaped where it is composed** — because a field of pre-rendered English *is*
its own sink. **Corrected in `g_ks_c_reason_test.go`**, because "better" would otherwise be read as a
direction next round.

**4.3 — a dense fixture hid the finding (b41 §6).** The builder's own 130-form end-property test **passed on
the unfixed relation**, because a dense corpus supplies the intermediate rungs a single-step relation needs.
It measured this, rewrote to sparse corpora, and kept the dense one labelled as not evidence for the row. That
result directly shaped leg 4: **every fixture in it is a PAIR**, and the ceiling is a single fixed witness.

**4.4 — the rot lesson (b41 §5)** is more valuable than the rot. Both of `g-ks-a-silent-drop`'s declared ROT
pre-checks **passed on a half-applied mutation**; only the trailing `go build` caught it, and only because an
unbalanced brace cannot compile.

---

## 5. THE PASS, VERBATIM

```
$ sh scripts/mutants.sh --verify-applies gates/known-set
all 13 recorded mutant(s) in gates/known-set still apply
EXIT=0

$ sh scripts/mutants.sh --apply-all gates/known-set
  g-ks-a-admit-collision-report.sh: RED  (gate …/the_report_site_does_not_lose_the_fact_silently caught it, -tags 'gate'; GREEN before the mutation)
  g-ks-a-admit-collision.sh: RED  (gate …/the_answer_site_does_not_lose_the_fact_silently caught it, -tags 'gate'; GREEN before the mutation)
  g-ks-a-collide-everything.sh: RED  (gate …/an_ordinary_corpus_still_grounds_measured_claims caught it, -tags 'gate'; GREEN before the mutation)
  g-ks-a-drop-the-victim.sh: RED  (gate …/plant_shapes_cost_the_victim_nothing caught it, -tags 'gate'; GREEN before the mutation)
  g-ks-a-refuse-by-form.sh: RED  (gate …/plant_shapes_cost_the_victim_nothing caught it, -tags 'gate'; GREEN before the mutation)
  g-ks-a-silent-drop.sh: RED  (gate …/the_answer_site_does_not_lose_the_fact_silently caught it, -tags 'gate'; GREEN before the mutation)
  g-ks-b-close-the-relation.sh: RED  (gate …/a_form_the_resolver_does_not_accept_survives_the_pair caught it, -tags 'gate'; GREEN before the mutation)
  g-ks-b-narrow-the-axis.sh: RED  (gate …/the_accepted_forms_do_not_narrow caught it, -tags 'gate'; GREEN before the mutation)
  g-ks-b-refuse-the-padded.sh: RED  (gate …/no_form_shaped_id_is_refused_when_it_stands_alone caught it, -tags 'gate'; GREEN before the mutation)
  g-ks-b-restate-the-forms-act.sh: RED  (gate …/the_act_at_both_assembly_sites caught it, -tags 'gate'; GREEN before the mutation)
  g-ks-b-restate-the-forms.sh: RED  (gate …/no_planted_accepted_form_silences_the_victim caught it, -tags 'gate'; GREEN before the mutation)
  g-ks-c-empty-the-reason.sh: RED  (gate …/the_refusal_is_still_attributable caught it, -tags 'gate'; GREEN before the mutation)
  g-ks-c-hand-roll-the-quoting.sh: RED  (gate …/a_refusal_record_cannot_forge_operator_lines caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

$ sh scripts/mutants.sh --verify-coverage gates/known-set
all 13 recorded mutant(s) in gates/known-set still apply
MISSING mutants for: TestG_KS_d_ARefusalRecordNamesASurvivorThatSurvived     ← deliberate; G-KS-d is RED

$ sh scripts/mutants.sh --exam-residue        EXIT=0        $ git status --porcelain   (tracked: clean)
$ go test -tags gate -count=1 -p 1 ./gates/...   →  53 ok / 1 FAIL   (gates/antipattern, A03 ledger = 14)
```

The seven new mutants, each a defect that could really ship:

| mutant | leg/arm it certifies | the defect |
|---|---|---|
| `g-ks-b-narrow-the-axis` | leg 0, the floor | `citationForms` loses its unwrap — the product stops accepting **its own rendered label** back (`24GROUND-P2` by the other door) |
| `g-ks-b-refuse-the-padded` | leg 1, alone | a policy on an id's **FORM** in pass 2 — the cheapest wrong fix, and the one `H-b40-7` records the old arm 4 failing to catch |
| `g-ks-b-restate-the-forms` | leg 2, the finding | **`24GROUND-P5` put back verbatim** — two single-step forms under an enumeration that composes four |
| `g-ks-b-restate-the-forms-act` | leg 3, the act | the same mutation at the sibling site; certifies **REACH**, and its header says so (`H-r41-3`) |
| `g-ks-b-close-the-relation` | **leg 4, the new one** | **the transitive closure** — the trap the contract warned about and nothing observed |
| `g-ks-c-hand-roll-the-quoting` | arm 1 | `strconv.Quote` → literal quote characters. **It still LOOKS quoted**; what is gone is escaping |
| `g-ks-c-empty-the-reason` | arm 2 | the refusal is recorded with nothing in it — KS-3 discharged by destroying KS-1(a)'s channel |

`g-ks-a-silent-drop` re-anchored: the `if false {` + brace pair (two anchors, one of which the KS-3 fix moved)
is replaced by **a shadowed accumulator** — `var dropped []DroppedChunk` inside the case clause's own scope.
**One anchor, so the half-application class cannot recur here at all**, and a shadowed accumulator is a bug a
real refactor ships where `if false {` is a thing only an exam writes.

---

## 6. `24GROUND-P7` — GATED, AND RED ON THE LIVE DEFECT

`OPEN · REVIEWER`, prover pass 72. **KS-4 frozen at `CONTRACT.md` §3c; `G-KS-d` authored.**

**The obligation:** *whatever id a refusal record names as the surviving canonical must itself be a member of
the known-set that same call returns.*

**KS-1 asks that a refusal be RECORDED. KS-3 asks that the record not be corpus-WRITABLE. Neither asks that
what it SAYS is true** — and `G-KS-c` is that gap made executable: arm 1 counts physical lines; arm 2 asks
non-empty plus *some id is named*, and `ksDroppedNamesTheCollision` is satisfied by **`d.ID`, the refused
chunk's own id**. All thirteen certified mutants are blind by construction, because **a mutant cannot red what
no arm asserts**, and because **no arm in this unit assembles a CHAIN** — `H-ks-4` admitted that before the
code existed, and `G-KS-b` leg 4, written an hour earlier this round, is the pair `{X, [[X]]}` one more time.

> **A REFUSAL PRESENT IS NOT A REFUSAL REACHED; A REASON PRESENT IS NOT A REASON TRUE.**

**It is r40's law from a third direction — *ask each property at the level it lives at*.** The truth of the
record is a **SET-level** property; every arm in this unit asks it of a **PAIR**, where the canonical member
trivially survives and the question cannot fail. Same shape as `H-b41-1`, one round later and one level up.

**`G-KS-d` is RED at HEAD and the arms were read, not the verdict:**

```
--- FAIL: …/no_refusal_record_names_a_dropped_chunk_as_the_survivor
      the refusal record for "[[X]]" names the corpus id "[X]", which is NOT in the known-set this
      same call returned — and the reason says that chunk "keeps its place".
      known: map[X:true]   dropped: [ {[X] …} {[[X]] … "keeps its place" …} ]
--- PASS: …/the_record_names_a_chunk_that_really_survived
```

**Arm 2 is GREEN, so the finding leg is not vacuously red.** And unlike `G-KS-a` this gate was **not authored
RED-BY-COMPILE** — r40's law says such a gate goes from *red because the signature is missing* straight to
*green because the fix landed*, never once observed against its own finding, and three of `G-KS-a`'s four arms
were wrong. **This one is red against a defect live in the product, so it has been observed firing on the real
thing before any fix exists.** It is a RUNTIME red in a package that compiles: the other three gates keep their
baselines and the 13/13 pass stands (`H-r38-4`). It carries no mutant while red — a deliberate, dischargeable
`MISSING`.

**It does not reopen `H-b40-2`.** That hole adjudicates the over-DROP and concludes a least-drop fixpoint is
order-dependent and worse; I agree and freeze nothing about which chunks go. **The record is fixable without
touching the drop policy**, and following `canonicalOf` to its root terminates because the relation is
antisymmetric by strict length decrease.

---

## 7. THE BUILDER'S HOLES, EACH RESOLVED OR DEFERRED WITH A REASON

- **`H-b41-1` — nothing gates a relation that is TOO WIDE. RESOLVED.** `G-KS-b` leg 4 + `g-ks-b-close-the-
  relation` (RED). §2. The contract's false coverage claim corrected in the same commit.
- **`H-b41-2` — a mutant's ROT pre-check can anchor on text its mutation does not. RESOLVED for this file;
  the CLASS is DEFERRED with a route.** `g-ks-a-silent-drop` now takes **one** anchor. Where a mutation
  genuinely needs two — both `G-KS-c` mutants do, because Go will not compile an unused import — **every
  anchor is pre-checked on the same text the substitution uses, and each substitution has its own
  "did it land" assertion.** The general enforcement belongs in `scripts/mutants.sh` (assert each substitution
  landed, rather than inferring it from a compile), and **that file is not the reviewer's** — `--verify-applies`
  sees a half-application only when it fails to compile, which is the residual gap. Recorded, not papered over.
- **`H-b41-3` — corpus CARDINALITY is an axis nothing varies, and it varies in the direction that HIDES.
  PARTLY RESOLVED.** `G-KS-d`'s chain `{X, [X], [[X]]}` is **the first fixture in this unit above two chunks**,
  and it is where the new finding lives — which is the hole's own prediction coming true one round after it was
  written. Leg 4 is still pairs by design (a collision is a pair property), and its size is now printed.
- **`H-b41-4` — duplicate ids: two chunks, one `known` entry, two context lines. DEFERRED, with the reason
  strengthened since b41 wrote it.** Prover pass 72 measured the precondition **structurally unreachable
  through the sanctioned path**: `corpus_chunk.id` is `TEXT PRIMARY KEY` in `store.go:180` **and
  byte-identically in `ingestion/corpus.py:22`**, plain `INSERT`, measured `IntegrityError`. The harm inside
  the set builder is real and b41 is right that it now has a number; the route to it does not exist. **Not
  gated, and the reason is recorded rather than assumed.**
- **`H-b41-5` — `ID` is escaped only at the emitter, which `H-ks-5` says is unobserved. DEFERRED, and the
  builder's framing is accepted verbatim**: it is an argument *for* `H-ks-5`'s fix (give the operator line a
  home a gate can reach), not against the landed one. Not this row's. It is the third occurrence of the
  `24CITE-P1` shape and it should be a row of its own before it is a fourth.
- **`H-b41-6` — `H-ks-1`'s projection was never the binding constraint, two rounds running. STILL OPEN, and
  now with a sibling**: `H-r41-2` is the same shape over `G-KS-d`'s projection. Both stand as disclosed
  false-negative-free choices; neither is discharged.
- **`H-b41-7` — five untracked `drive-unmanned-*.log` at the repo root. OPERATOR lane, untouched.** Still
  exactly five untracked. I did not `git add -A`; every commit this round names its paths.

---

## 8. WHAT I DID NOT DO

- **No product code.** `api/grounding/grounding.go` and `services/guard/known_set.go` are byte-identical to
  b41's; `git diff 0c8e7f2c..HEAD -- '*.go' ':!gates/'` is empty.
- **I did not weaken a gate to make it pass.** The only assertion that moved is `ksGrounds`, and it moved
  **stricter**; measured to change no verdict.
- **I did not fix `24GROUND-P7`.** It is gated, red, and the route is the builder's — including the option of
  arguing that the projection is wrong (`H-r41-2`).
- **I did not touch `OPEN-FINDINGS.md`.** `24GROUND-P5`/`P6` are discharged by this acceptance and
  `24GROUND-P7` is gated; Dave sets `Status`.
- **I did not edit `TODO-*.md` or `REPORT-*.md`.**
- **One file outside `gates/` moved and it is not mine:** `AUDIT-LOG.md` carried an **uncommitted** out-of-loop
  audit append at the start of this round. Committed **verbatim and unedited** (`0b17bb6d`) for one reason —
  the runner's temp-commit path moves HEAD and restores dirty tracked files, and it demonstrated exactly that
  on my own work an hour later (§3.5). An uncommitted audit record is what that destroys silently.

---

## 9. FOR THE NEXT ROUND

**`24GROUND-P7` is the builder's.** `G-KS-d` is red, KS-4 is frozen, the fix shape is a property and not a
shape, and `H-b40-2`'s trade-off is untouched by it.

**The three holes I opened are mine to answer if the builder brings the argument:** `H-r41-1` (a record that
differs from an honest miss by carrying a **fabricated citation** still satisfies KS-1(b) as written — held
today by leg 0's floor rather than by the disjunction the contract states), `H-r41-2` (`G-KS-d`'s projection
versus §4's permission for `DroppedChunk` to gain fields), `H-r41-3` (legs 2 and 3 share a defect class,
measured).

**And one thing to carry past this unit.** Four rounds have now each found the same shape under a different
name: **`H-b40-7`** (over-refusal asserted of a pair, where it cannot fail) → **`H-b41-1`** (a too-wide
relation asserted of ids alone, where it cannot fail) → **`24GROUND-P7`** (a set-level truth asserted of a
pair, where it cannot fail). *Ask each property at the level it lives at* keeps being the answer, and the
reliable way to find the next one is to take each frozen obligation and ask **at what level its failure mode
can actually occur** — then check whether any arm stands there.
