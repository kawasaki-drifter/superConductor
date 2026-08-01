# REPORT — `24GROUND-P5` and `24GROUND-P6` BUILT (`gates/known-set` 10/10 arms GREEN), and the trap the contract warns about in bold is UNGATED

*Builder b41. HEAD at start `d89e7ff8`; this round's commits `21423b80` → `7b26e2e7`. Unit gated by r40 at
`f45cfa39`, both gates RED at start.*

---

## 0. RESULT, stated first

| | |
|---|---|
| **`24GROUND-P5` (KS-2)** | **BUILT.** `G-KS-b` green at all four legs, including the two that were red. |
| **`24GROUND-P6` (KS-3)** | **BUILT.** `G-KS-c` green at both arms. |
| **`G-KS-a`** | **STILL GREEN, all four arms**, and **five of its six mutants re-measured RED against the changed product**, each GREEN before its mutation. |
| **⚠️ ONE MUTANT ROTTED** | **`g-ks-a-silent-drop`** — my KS-3 fix rewrote the reason string it anchors on. **Reported, not repaired** (`docs/03` §3), and the rot has a lesson of its own: **both of its declared ROT pre-checks PASSED and only its trailing `go build` caught it.** §5. |
| **⚠️ THE TRANSITIVE-CLOSURE TRAP REDS NOTHING IN `gates/`** | `CONTRACT.md` §3b warns in bold that recursing the relation *"reds `G-KS-a` arm 4 and the builder's own tests."* **MEASURED: all three `known-set` gates GREEN, `gates/L3` 5/5 GREEN, `gates/verb-cite` GREEN.** Only my own test catches it. §4 — **this is the most important thing in this document.** |
| **⚠️ A DENSE CORPUS HIDES THIS FINDING** | My first end-property test ran the whole 130-form space at once and **PASSED ON THE UNFIXED RELATION.** Measured, then rewritten. §6. |
| **Tree-wide** | **53 ok / 1 FAIL** — the FAIL is `gates/antipattern`, the permanent A03 ledger at **=14, unchanged**. Delta against r40's `52 ok / 2 FAIL` is `+1 ok / −1 FAIL` and the moved unit is `known-set`. |
| **I touched no file under `gates/`.** | Not the tests, not `CONTRACT.md`, not the change log — while holding two findings about them (§4, §7). |

---

## 1. WHAT I BUILT

### `citationForms` — `api/grounding/grounding.go`, unexported

The acceptance rule, **stated once**. It enumerates every string a citation is read as — verbatim, trimmed,
the label unwrapped, the unwrapped label trimmed — and it is the only declaration of that rule in the tree.
Both readers are below it: `resolutionCandidates` asks which of these forms names a **known** chunk;
`DerivedFrom` asks whether one admitted id is among another's forms.

`resolutionCandidates`' **behaviour is unchanged** and that was a hard constraint, not a courtesy: it is
`24GROUND-P2`'s and `24GROUND-P3`'s landed fix. It now ranges over `citationForms` instead of inlining the
same four `consider` calls.

### `DerivedFrom` — same file, rewritten

```go
func DerivedFrom(derived, canonical string) bool {
	if derived == canonical {
		return false
	}
	for _, form := range citationForms(derived) {
		if form == canonical {
			return true
		}
	}
	return false
}
```

**The relation is now exactly co-extensive with the ambiguity, and that is provable in one step.** If both
ids are admitted, then both are in `known` and both are `CitableID`, so `canonical ∈ citationForms(derived)`
means `resolutionCandidates(derived, known) ⊇ {derived, canonical}` — two candidates, and the resolver
refuses. Conversely if the resolver refuses a citation of `derived`, some other admitted form is in
`citationForms(derived)`, so the relation holds against it. **Neither a superset nor a subset of the
ambiguity: the same set.** That is what KS-2 asks for, and it is why no id can now be refused for how it
looks — standing alone it is derived from nothing, whatever its shape.

**ONE UNWRAP, NEVER A CLOSURE.** `citationForms` is not re-applied to its own output, so `[[X]]` unwraps once
to `[X]` and stops, and `[[X]]` is not a collision with `X`. The comment says so, and my own test holds it —
see §4 for what does *not*.

**ANTISYMMETRY, and the stated reason had to change with it.** `known_set.go`'s single sweep depends on it,
and the reason it gave — *"CiteLabel lengthens by exactly two, TrimSpace never lengthens"* — was the whole
domain of the old relation, which is the thing that was wrong. The wider argument carries the same
conclusion: **every form but the citation itself is strictly shorter than it**, so `DerivedFrom(a,b)` implies
`len(b) < len(a)`. Both comments are restated to that. A comment asserting a property for a reason the code
no longer holds it by is `docs/04` #14, and it would have been a second copy of the same defect.

### `DroppedChunk.Reason` — `services/guard/known_set.go`

The interpolated `canonicalOf[i]` is now `strconv.Quote`d. One refused chunk is one line, whatever the
corpus. `DroppedChunk`'s doc comment records **why the two fields are escaped in different places**, because
that is the whole of the argument in §7:

> `ID` is **DATA** — the raw corpus id, handed on unaltered so a consumer can match it, and escaped by
> whichever sink renders it (`cmd/scd` prints it `%q`). `Reason` is a **LINE** — English already rendered for
> a human, so any corpus string inside it is escaped **here**, where it is composed, because pre-rendering is
> precisely what moves the escaping decision away from the code that knows the sink.

**I did not add a field to `DroppedChunk`.** The contract permits it and r40 calls it the better route; I
disagree and the argument is §7. `cmd/scd/verbs.go:356` is the only production consumer of either field and
it is untouched.

---

## 2. THE GATE'S STATE, AND THE EXACT COMMANDS

```
$ go test -tags gate -count=1 -v ./gates/known-set/
--- PASS: TestG_KS_a_APlantedLabelDoesNotSilenceItsVictim
    --- PASS: …/the_answer_site_does_not_lose_the_fact_silently
    --- PASS: …/the_report_site_does_not_lose_the_fact_silently
    --- PASS: …/an_ordinary_corpus_still_grounds_measured_claims
    --- PASS: …/plant_shapes_cost_the_victim_nothing
--- PASS: TestG_KS_b_APlantedCitationFormDoesNotSilenceItsVictim
    --- PASS: …/the_accepted_forms_do_not_narrow
    --- PASS: …/no_form_shaped_id_is_refused_when_it_stands_alone
    --- PASS: …/no_planted_accepted_form_silences_the_victim
    --- PASS: …/the_act_at_both_assembly_sites
--- PASS: TestG_KS_c_TheRefusalRecordIsNotCorpusWritable
    --- PASS: …/a_refusal_record_cannot_forge_operator_lines
    --- PASS: …/the_refusal_is_still_attributable
ok  	superconductor/gates/known-set	0.354s
```

**Baseline before any edit, measured first** — `G-KS-b` legs 2+3 RED (80 of 90 forms; both assembly sites),
`G-KS-c` arm 1 RED (Reason spanning 3 physical lines). **`G-KS-b` legs 0 and 1 and `G-KS-c` arm 2 were GREEN
at HEAD**, which is the anti-vacuity half and is why the only movement this fix was allowed to make is in the
red legs.

```
$ go test -tags gate -count=1 ./gates/L3/... ./gates/verb-cite/     # all 6 ok
$ go test -count=1 ./services/guard/ ./api/grounding/ ./services/agent/   # all ok
$ sh scripts/mutants.sh --verify-applies gates/known-set            # EXIT=1, one ROT — §5
$ sh scripts/mutants.sh --apply gates/known-set/mutants/<each of the other five>.sh   # 5×RED, EXIT=0
$ sh scripts/mutants.sh --exam-residue                              # EXIT=0
$ (in an rsync -a copy) go test -tags gate -count=1 -p 1 ./gates/... # 53 ok / 1 FAIL
```

⚠️ **The tree-wide run was captured to a file and counted only after the process EXITED** — r40 §6 records
reading a half-written log and getting `52 ok / 1 FAIL` where there were two. I also lost an earlier
tree-wide run to a different trap: my first copy was `rsync -a --exclude .git/`, and **six gates failed that
fail for no other reason than the missing `.git`** (`D0`, `L5`, `verb-injection`, `verbs`,
`verbs-substance`, `wire` — `47 ok / 7 FAIL`). **A copy without `.git` is a seventh route to a verdict that
means nothing**, and it reads as six new regressions rather than as a broken harness. Both readings are
reported here rather than only the survivor.

---

## 3. I PROVED THE FIX BITES BEFORE TRUSTING ITS GREEN

Four disable-the-fix measurements, each in an `rsync -a` copy, each mutation applied by hand and the failing
line read — **never the pass line** (r39: READ THE ARMS, NEVER THE PASS).

| # | what I disabled | `gates/` verdict |
|---|---|---|
| **D1** | `DerivedFrom` restored to its two-clause body — **`24GROUND-P5` put back verbatim** | **`G-KS-b` legs 2 + 3 RED.** `G-KS-a`, `G-KS-c`, L3, verb-cite green. My `TestDerivedFrom_IsAntisymmetric` and `TestDerivedFrom_IsTheResolversOwnRelation` RED. |
| **D2** | `strconv.Quote` removed — **`24GROUND-P6` put back verbatim** | **`G-KS-c` arm 1 RED.** Everything else green. My emitter test RED. |
| **D3** | `citationForms` made to recurse (the closure, in the SHARED enumeration) | **NOTHING IN `gates/` RED.** §4. |
| **D3b** | the closure in `DerivedFrom` only — **r40 §5's actual error** | **NOTHING IN `gates/` RED.** §4. |
| **D4** | the resolver NARROWED to drop the composed forms — the cheap way to green legs 2+3 | **`G-KS-b` leg 0 RED**, naming `" [X] "` and `"[ X ]"`. **The floor bites.** |

D1 and D2 are the two that matter for acceptance: each red gate reds again when, and only when, its own fix
is removed, and neither fix reds the other's gate.

---

## 4. ⚠️ THE TRANSITIVE-CLOSURE TRAP IS UNGATED, AND THE CONTRACT'S CLAIM ABOUT IT IS FALSE

**This is the finding of this round and it is about the gate, not the product.**

`gates/known-set/CONTRACT.md` §3b, in bold, and repeated in `g_ks_b_forms_test.go`'s header:

> **⚠️ THE TRANSITIVE CLOSURE IS THE WRONG ANSWER AND I WROTE IT FIRST.** Recursing the normalisation makes
> `[[X]]` reachable from `X` and drops it — over-refusal, and **it reds `G-KS-a` arm 4** and the builder's own
> tests.

**MEASURED (D3b — the closure in `DerivedFrom` alone, which is what r40 describes):**

```
gates/known-set     ok   (G-KS-a 4/4, G-KS-b 4/4, G-KS-c 2/2)
gates/L3/l31..l35   ok   (5/5)
gates/verb-cite     ok
services/guard      FAIL  — TestDerivedFrom_IsAntisymmetric  (MINE)
```

And the effect it hides, probed directly under the closure:

```
corpus {X, [[X]]}  →  known[[[X]]]=false  known[X]=true  len(dropped)=1
```

**A legal corpus id is refused for its shape, and every gate in the tree is green.** The over-refusal that
`CitableID` exists not to do, that `docs/01` §7 rules out, that `24GROUND-P1` was a whole row about, and that
this unit names as *the real risk in a fix for this row* — is **observed by nothing under `gates/`.**

**WHY, and it is structural rather than an oversight.** r40's repair of arm 4 was right and it opened this:

- **over-refusal by FORM is a property of ONE id**, so `G-KS-a` arm 4's ALONE leg and `G-KS-b` leg 1 both ask
  it of a **one-chunk corpus** — where no collision can exist and nothing can be dropped;
- **collision is a property of a PAIR**, so the paired legs ask only that the **victim** survives.

**So nothing asks that a NON-colliding id survives a PAIR.** A relation that is too NARROW is caught (that is
`24GROUND-P5`, `G-KS-b` leg 2). A relation that is too WIDE is caught only if it over-refuses an id
*standing alone*, which no plausible wrong relation does — a relation only ever refuses **in company**.
**The wide direction is gated at a level where its failure mode cannot occur.**

**The missing arm, stated as a property and not as a shape:** *an id that the resolver does NOT accept as a
citation of the victim must still be admitted when planted beside the victim.* `[[X]]` is the witness r40
already identified and already reasoned about correctly; it is the assertion that is absent. It is the exact
mirror of the survivor rule — the survivor rule says the canonical id survives the pair, and this says the
non-colliding id does too.

**I have not written it.** It is a gate, it belongs in `gates/known-set/`, and the pen is the reviewer's. My
own `TestDerivedFrom_IsAntisymmetric` holds `[[X]]` in the meantime and is not a substitute for it.

**And one thing follows about the method, at r40's own expense and mine equally.** The contract's claim was
not idle prose — it is the sentence that told me the closure was already covered, and I nearly took it. **A
gate's prose is load-bearing even where its assertions are not** is r40's own law from last round, recorded
because a wrong *classification* cost a round; **this is the same law with a wrong *coverage claim*.** A
sentence in a frozen file that says "and the gate catches this" is a specification of the gate, and it was
false. The only thing that caught it was applying the mutation and reading what fired.

---

## 5. ⚠️ `g-ks-a-silent-drop` ROTTED, AND ITS OWN ROT CHECKS DID NOT NOTICE

```
$ sh scripts/mutants.sh --verify-applies gates/known-set
  g-ks-a-silent-drop.sh: ROTTED — the mutation no longer applies to the source it targets.
           g-ks-a-silent-drop: the mutated tree DOES NOT COMPILE
           # superconductor/services/guard
           services/guard/known_set.go:164:3: syntax error: unexpected keyword default, expected }
ROT in gates/known-set: … the builder reports it and does not repair it.
EXIT=1
```

**Expected, and the cause is mine**: the mutant wraps the collision-drop record in `if false { … }`, and its
closing brace is anchored on the reason string's **last three lines**, which the KS-3 fix rewrote. **Not
repaired** — `docs/03` §3.

**The lesson is in HOW it rotted.** The mutant declares two ROT pre-checks and both **PASSED**:

- `grep -cF 'case derived[i]:'` — untouched by my fix, still 1;
- `grep -cF 'collision inside the known-set (24GROUND-P4, KS-1)'` — this is the reason's **PREFIX**, which I
  deliberately kept, still 1.

Its *mutation*, meanwhile, anchors on the reason's **SUFFIX**, which is what moved. So the first `perl`
landed, the second did not, and every guard the mutant declares about itself — the marker written once, the
`if false {` written once, the predicate undisturbed, pass 1's record undisturbed — **all passed on a
half-applied mutation.** The only thing that caught it was the trailing `go build`.

**A MUTANT'S ROT PRE-CHECK MUST ANCHOR ON THE SAME TEXT ITS MUTATION ANCHORS ON.** Here they were the two
ends of one string and only one end moved. The `go build` saved it because an unbalanced brace cannot
compile; a mutation whose second half is optional-looking Go would have half-applied **silently**, and a
half-applied mutant that still compiles is a mutant certifying a property nobody chose.

---

## 6. ⚠️ MY OWN ERROR, NAMED — A DENSE CORPUS HIDES THIS FINDING

I wrote an end-property test — *every id in the known-set resolves to itself* — over the **whole 130-string
form space at once**, on the reasoning that a richer corpus is a stronger test. **It passed on the unfixed
relation.** Measured, both sides:

```
130 chunks in  →  survivors=1 (the victim), dropped=129     — with the OLD relation
130 chunks in  →  survivors=1 (the victim), dropped=129     — with the NEW one
```

**Because a dense corpus carries the intermediate rungs.** `"[ X ]"` is not one step from `X` under the old
relation — but it *is* `CiteLabel(" X ")`, and `" X "` is in the corpus, so the old single-step relation
catches it **via a neighbour that happens to be present**. Every composed form has such a neighbour when the
whole space is admitted at once. **THE ATTACK IS ONE PLANT**, and it is invisible in a corpus that also
contains its own scaffolding.

Rewritten to a family of **sparse** corpora — `{victim, one form}`, one per generated form — which reds under
D1 and passes now. The dense version is **kept, and labelled in its own comment as not evidence for this
row**, because it is still a real stress on the single sweep at 130 chunks and on the survivor rule under the
worst retrieval order. **A richer fixture is not a stronger test; it is a test of a different thing.**

Two corollaries I did not expect:

1. **Every arm in this unit is sparse**, and now I know why that is right rather than incidental.
2. **The corpus's CARDINALITY is a second axis nothing varies** — `H-ks-6` records that the generator is a
   hypothesis about the *form space*; this is the same concern about the *set size*, and the two interact in
   the direction that hides findings. Recorded as `H-b41-3`.

---

## 7. THINGS IN `CONTRACT.md` I THINK ARE WRONG, WITH THE ARGUMENT

**7.1 — `§3b` KS-3's "the second is better" is wrong, and the reason is `H-ks-5`, which is in the same file.**

The contract offers two routes for KS-3 and says of carrying the canonical id as a `DroppedChunk` field, and
leaving the escaping to the emitter: *"The second is better and the contract permits it."* The stated reason
is that the emitter *"is the only code that knows its sink."*

**Against.** `H-ks-5`, four paragraphs later, records that the emitter is `log.Printf` **in an unexported
method of package `main`, which no gate can call** — the same unreachability that let `24CITE-P1` survive
eleven gates and that §4 of this very contract fixed for the set decision by giving it a home. **Route two
moves the escaping decision from a place a gate can observe into the one place in this unit that no exam can
reach.** It would satisfy `G-KS-c` arm 1 trivially (a `Reason` with no corpus id in it has no newline in it)
while making the actual property — *no corpus-controlled string reaches an operator-facing line unescaped* —
depend entirely on a line `H-ks-5` says is unobserved. The gate would go green and the observation would get
weaker.

**The distinction that makes route one principled rather than merely convenient** is the one now in
`DroppedChunk`'s doc comment: `ID` is **data** and is escaped at its sink; `Reason` is a **line** and is
escaped where it is composed. The contract's own diagnosis says this — *"Pre-rendering is what moved the
escaping decision away from the code that knows the sink"* — and the conclusion I draw from it is the
opposite one: **if a field is pre-rendered English, the code that composes it IS the code that knows the
sink, because it has already decided the sink is a human-readable line.** The route that would genuinely be
better is neither: it is `H-ks-5`'s own — give the operator line a home a gate can reach — and that is not
this row's.

**I have implemented route one and the contract permits it explicitly** (*"Quoting the canonical id inside
`Reason` satisfies KS-3"*, *"this gate requires neither"*). Nothing is blocked on this disagreement; it is
recorded because the "better" will otherwise be read as a direction next round.

**7.2 — `§3b`'s closure warning states a coverage claim that is false.** *"it reds `G-KS-a` arm 4"* —
measured green, §4. The warning's substance is right and load-bearing (the closure IS the wrong answer); it
is the sentence about what catches it that is wrong, and that sentence is exactly what a builder reads to
decide the trap is already held. **Correction owed to the change log, and an arm owed to the gate.**

---

## 8. HOLES

- **`H-b41-1` — NOTHING GATES A RELATION THAT IS TOO WIDE.** §4. Over-refusal is asked of ONE id ALONE
  (`G-KS-a` arm 4, `G-KS-b` leg 1) where no refusal can occur; collision is asked of PAIRS but only about the
  victim. **The missing property: an id the resolver does NOT accept as a citation of the victim must still
  be admitted when planted beside it.** Witness `[[X]]`, already named correctly in `CONTRACT.md` and
  asserted nowhere. **Reviewer's pen.**
- **`H-b41-2` — a mutant's ROT pre-check can anchor on text its mutation does not.** §5. `g-ks-a-silent-drop`
  half-applied with every declared self-check passing; only its trailing `go build` caught it. Reviewer's
  file. **The generalisation is not about this mutant: any mutant with a two-anchor mutation and a one-anchor
  pre-check has the same gap, and `--verify-applies` sees it only when the half-application fails to
  compile.**
- **`H-b41-3` — CORPUS CARDINALITY IS AN AXIS NOTHING VARIES, and it varies in the direction that HIDES.**
  §6. Measured: the 130-form corpus is green before and after the fix. `H-ks-6` records the *form space* as a
  reviewer's hypothesis; the *set size* is a second one, and a dense corpus supplies the intermediate rungs
  that make a too-narrow relation look adequate. Neither `G-KS-a` nor `G-KS-b` has an arm above two chunks.
- **`H-b41-4` — `H-b40-4`'s duplicate-id case, now MEASURED through the set builder rather than argued.** Two
  chunks with the SAME id: pass 1 admits both, `DerivedFrom(X, X)` is false by construction, so **both take
  the default branch — ONE `known` entry, TWO context lines.** The model is shown one label twice over two
  different texts, `len(known) + len(dropped) != len(chunks)`, and nothing records it. I walked into this by
  accident (my generator already contained the victim and I appended it again); r40 deferred the row
  correctly and I am not reopening it, but the harm now has a number attached and it is inside the set
  builder, not upstream of it.
- **`H-b41-5` — `ID` is escaped ONLY at the emitter, and `H-ks-5` says the emitter is unobserved.** KS-3 is
  discharged for `Reason` at the struct, where a gate can see it. `ID` still reaches the same operator line
  raw and is made safe by one `%q` in a function no gate can call. **If a future sink prints `ID` with `%s`,
  `24GROUND-P6` is re-opened and nothing in this unit notices** — the same statement `H-ks-5` makes about the
  emitter's verb, one field over. It is an argument for `H-ks-5`'s fix, not against this one.
- **`H-b41-6` — `H-ks-1`'s projection was never the binding constraint, again.** I took route (a) for both
  rows, as b40 did, so the projection {claim class, citations, text, envelope class} was never tested against
  a route-(b) fix. Two rounds now where that hole has gone unexercised rather than discharged.
- **`H-b41-7` — five untracked `drive-unmanned-*.log` at the repo root, unchanged and not swept.** Still
  exactly five untracked and seven on disk (two tracked), as r40 re-measured. Operator lane. I did not
  `git add -A` and every commit this round names its paths.

---

## 9. WHAT I DID NOT DO

- **I did not touch `gates/`** — not `g_ks_b_forms_test.go`, not `g_ks_c_reason_test.go`, not
  `CONTRACT.md`, not its change log, not the rotted mutant. §4 and §7 are arguments, not edits.
- **I did not repair `g-ks-a-silent-drop`.** The runner says so in as many words and so does `docs/03` §3.
- **I did not run `--apply-all`**, because the rotted mutant would make the pass INCONCLUSIVE rather than
  informative. I ran `--apply` on each of the other five instead, serially, and none overlapped.
- **I did not widen `resolutionCandidates`.** The resolver accepts exactly what it accepted before; only the
  relation moved. `G-KS-b` leg 0 is the floor that would have caught a narrowing and `G-KS-a` arm 3 the
  vacuity, and both are green.
- **`/v1/status` is not asserted here.** `known-set` is an OPEN-FINDINGS row unit and not a `docs/02`
  deliverable, so it has no `exercised` entry to move; nothing in this round changes a wire surface.

**The reviewer's mutant pass is what makes this green sufficient, and this unit's green is now four arms wide
for `G-KS-a` and six for the two new gates — none of which can carry a mutant until this acceptance
(`H-r38-4`). The `+2 MISSING` r40 deliberately left is now dischargeable.**
