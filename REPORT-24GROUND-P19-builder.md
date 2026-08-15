# REPORT — `24GROUND-P19` / `gates/grounding-determiner` (`G-DET`) — ONE TOKENISER AT THE ADJUNCT BOUND

**Builder pass, 2026-08-15.** Opened at `a8bdbf6b` (r136), landed at `f0d74209`.
**Unit:** `REVIEW-r136` §7 item 1 — the queue head, and the only product-invariant regression on the list.
**`TODO-24GROUND-P19-builder.md`** carries the plan, the pre-edit baseline, and the delta I wrote down
**before** applying it.

---

## 0. THE HEADLINE, AND THE PART OF IT THAT IS NOT GOOD NEWS

**`G-DET` is green on all six arms, and the axes agree at REFUSED rather than at ADMITTED.** Seven labels,
seven determiners, fourteen heads — one verdict each, the same verdict the product gave at `41399b19` before
the regression. The change is one line of semantics plus a function extraction, it buys no exported surface,
and on a corpus **shown to contain 90 witnesses** it moves 62 spans of 37,252 — every one of them
ADMIT → REFUSE, and **62 of 62 are spans whose `Valve B` twin the product was already refusing.**

**AND THE UNIT'S OWN §1 SENTENCE IS STILL FALSE ONE CASE-AXIS OVER. Measured, not suspected:**

```
Valve A Closes Under A Sustained Overpressure Condition.  |-  Valve A Closes.   ADMITTED
VALVE A CLOSES UNDER A SUSTAINED OVERPRESSURE CONDITION.  |-  VALVE A CLOSES.   ADMITTED
Valve B Closes Under A Sustained Overpressure Condition.  |-  Valve B Closes.   REFUSED
```

**Title-case a specification heading and the verdict turns on which letter the valve is named by again.**
This is NOT a regression I introduced — the three rows measure identically in a worktree pinned to the commit
before my change — and it is NOT closed by my fix, because the ambiguity it rests on is inside the tokeniser
rather than between two of them. It is HOLE 1, it is the highest-value thing in this report, and no arm of
`G-DET` reaches it.

---

## 1. WHAT I BUILT

`api/grounding/support.go`, one semantic line and one extraction. No new file, no new exported symbol, no new
table, no new lexicon entry, nothing added to `structuralStopwords` or `scopeAdjunctHeads`.

### THE DEFECT, TRACED TO A LINE BEFORE ANYTHING WAS EDITED

`dropsScopeAdjunct` bounds a scope adjunct at *"the material the claim KEPT"* (the 24GROUND-P17 bound), and it
asked that question of **two different tokenisers**:

```go
claimSet := …                       // built from contentTokens(claim)
…
    if claimSet[clean[j]] { break }  // clean[j] = the raw field, lowercased and trimmed. NOT contentTokens.
```

They agree on every input but one, and the one is ordinary English:

- `contentTokens` keeps a **single capital as an entity label** and lowercases it, so a claim naming
  `Valve A` carries the token **`a`**;
- the **article `a`** in the sentence lowercases to the same three bytes — but the article is a
  `structuralStopword`, so `contentTokens` would have **discarded** it. It is not a token the claim kept. It
  is not a token.

So the article truncated the adjunct to its own head; `under` and `for` are themselves structural stopwords,
so the residue was content-empty; `:390` skipped it as *"a phrase of pure structure"*; and the refusal
vanished. **That is why exactly two of fourteen swept heads flip: they are the only two that are stopwords.**

### THE FIX

`contentTokens`' per-field rule is lifted into `contentTokenOf(raw) (string, bool)` and **`contentTokens` IS
its loop**, so there is one rule and not two copies of one. The bound then asks `contentTokenOf` whether the
field is a content token **at all** before asking whether the claim kept it:

```go
if tok, isContent := contentTokenOf(fields[j]); isContent && claimSet[tok] { break }
```

**A field the tokeniser would have discarded is not material the claim could have kept, whatever it is spelled
like.** A capital `A` in the chunk is still a content token and still bounds the phrase — which is the
discrimination that makes this a fix rather than a deletion, and it is the reason `G-DET-d`'s floor stands.

**Why here and not in `contentTokens`.** The alternative repair — stop the entity-label branch producing the
token `a` — moves condition (1) coverage on **both** sides for every unit in the arc, to close a defect whose
whole reach is one membership test. The finding's own fix shape names this seam (*"a membership test must
range over sets produced by the SAME tokeniser"*), and `dropsFrontedAdjunct` is already written that way and
is already immune. This makes the third call site match the two that were right.

`api/grounding/zz_p19_determiner_cost_probe_test.go` — a **builder probe**, not a gate. §3 says why it exists.

---

## 2. THE GATES' STATE

```
$ go test -tags gate -count=1 -v ./gates/grounding-determiner/
    PASS  TestGDETa_TheVerdictDoesNotTurnOnTheEntitysLabel
    PASS  TestGDETb_TheVerdictDoesNotTurnOnADeterminerTheClaimNeverSaw
    PASS  TestGDETc_TheMeasuredWitnessesAreRefused          (2 subtests: the witnesses, and the controls)
    PASS  TestGDETd_TheAdmitFloorStandsInBothLabelForms
    PASS  TestGDETe_NoAdjunctHeadAnswersTwoWays             (14 subtests, one per head)
    PASS  TestGDETf_TheTablesCanStillProduceAWitness        (10 rows across three tables)
  ok  superconductor/gates/grounding-determiner  0.282s        6 arms, 16 subtests
```

**The direction, which a green on three agreement arms does not tell you.** `ceiling/measure_test.go` prints
the verdicts, and after the fix `backs=false` is uniform down both axes: the groups agree at **REFUSED**, not
at ADMITTED. `G-DET-c`'s four pinned witnesses are refused; `G-DET-d`'s nine floor rows are admitted; the
seven heads that admit in both columns still admit in both columns, so `gates/grounding-frame-class`'s
recorded ceiling is where it was. `an` is still REFUSED, corroborating that the collision was with the exact
token.

### EVERY COMMAND I RAN, AND WHAT IT SAID

```
$ go test -tags gate -count=1 ./gates/grounding-determiner/        → ok  (6/6)
$ go test -tags gate -count=1 -v …/grounding-determiner/ceiling/   → the verdict table above
$ go test -tags gate -count=1 ./gates/D0/                          → ok  366.133s  (WHOLE package, run ALONE)
$ just tripwire                                                    → deterministic subset GREEN, exit 0
$ sh scripts/citations.sh --check                                  → cited=274 resolving=269 violations=0, exit 0
$ sh scripts/mutants.sh --exam-residue                             → rc 0
$ go build ./... ; go vet ./...                                    → clean
$ git status --short                                               → empty
```

**The whole-tree gate sweep, before the edit and after it, package by package.** Every package that imports
`api/grounding`:

| | before (`2f5fdf9cc`) | after (`f0d74209f`) |
|---|---|---|
| `grounding-frame-class` `-position` `-punctuation` `grounding-projection` `grounding-support` `-per-fact` `grounding-veto-coverage` `known-set` `provenance-class-closure` `verb-injection` `verb-cite` `guard-output` `L2.1` `L3/l33` `L3/l34` `SPINE/s2` `SPINE/s3` | ok | ok |
| `grounding-determiner` | **FAIL** (4 arms) | **ok** |
| `grounding-support-per-clause` · `grounding-support-within-sentence` · `antipattern` | FAIL | FAIL |

**The three standing FAILs were diffed, not assumed.** I ran each in a worktree pinned to `2f5fdf9cc` — an
explicit SHA, never `HEAD`, per `REVIEW-r136` §4 — and diffed the failing lines: **identical, 16 / 6 / 2
lines, byte for byte.** `services/knowledge`'s three failing prover probes were diffed the same way and are
identical too (§4 has a note about what happens when they are not run alone).

---

## 3. THE COST, AND WHY THE TREE'S EXISTING INSTRUMENT COULD NOT MEASURE IT

The change moves verdicts in the **ADMIT → REFUSE** direction only — `docs/01` §7's over-refusal wall, and the
only direction in which it can hurt. `api/grounding/zz_p17_punctuation_cost_probe_test.go` is the instrument
built for exactly this question, over the shipped corpus. I ran it in both trees:

```
PER SENTENCE   1344 projections, NEWLY REFUSED 10, NEWLY ADMITTED 0     — identical before and after
PER PARAGRAPH  3868 projections, NEWLY REFUSED 17, NEWLY ADMITTED 0     — identical before and after
```

**My change moved ZERO spans, and that zero is worthless.** It is the finding's own third property, applied
to the probe rather than to the arc: `gates/L1.3/fixtures/grounding-corpus` holds **no single-capital entity
label**, so it cannot contain the construct — *a census that cannot produce a witness is not evidence, however
honest its zero*, which is the sentence that explains why this defect shipped past a monotonicity
differential in the first place. **A builder reporting that zero as "no cost" would be repeating the defect
in the act of fixing it.**

So `zz_p19_determiner_cost_probe_test.go` runs the same measurement over a corpus **shown, by its own
census, to hold the construct** — 4 labels × every head in `scopeAdjunctHeads` including the multi-word ones
× 7 determiners, plus the no-adjunct and retained-quantity rows a change in the refusal direction would break
first. It prints its witness count first and refuses as VACUOUS at zero. Run in both trees and diffed:

```
796 sentence(s), 90 of them carrying the construct, 37252 contiguous projection(s)
  ADMITTED before 19338  →  after 19276
  moved ADMITTED -> REFUSED : 62
  moved REFUSED  -> ADMITTED:  0        (monotone in the refusal direction, by run)
```

**And the 62 were not counted, they were read.** Every one carries the entity label `A` **and** the article
`a`; not one row labelled `B`, `I` or `VX` moved; only the stopword-headed adjuncts (`under`, `for`, and the
inner `for` of `except for`) moved. Then the check that prices it:

> **62 of 62 moved spans are spans whose `Valve B` twin the product was ALREADY REFUSING before the fix.**
> (Mechanical: substitute the whole-word label `A → B` in both chunk and span, look it up in the pre-fix
> admitted set.) **The change costs nothing the product was not already refusing for every other letter of
> the alphabet.** It removes an admission that existed only for `A`.

**The refactor was proved behaviour-preserving on its own, first**, so that the semantic line was judged
alone and not two changes deep: a temporary probe compared the new `contentTokens` against its inlined
pre-refactor body over **911 strings** — every structural stopword, every negation marker, every scope-adjunct
head, every single ASCII character in `0x21`–`0x7e`, every surrounding-punctuation form of each, and the
unit's own rows — **byte-identical, 0 divergences**. The whole gate sweep was then re-run with only the
refactor applied and moved nothing. The probe was deleted before the commit that landed the semantic change,
because keeping it would keep a stale copy of a function body in the tree; the run is recorded here.

---

## 4. WHAT I THINK IS WRONG IN THE FROZEN FILES, WITH THE ARGUMENT

**Nothing in `CONTRACT.md` §1–§4 is wrong.** The four RED arms reproduced exactly, `-d` and `-f` were green
exactly, and every "at HEAD" figure I re-derived matched. Two smaller things:

1. **§5 mutants 1 and 2 assume the fix has two sides, and this one has one.** *"the fix is applied to the
   label side only ⇒ `G-DET-b` RED, `G-DET-a` green"* describes a repair that treats the entity label and the
   determiner as separable. **After this fix they are the same three bytes at the same membership test** —
   there is no label half and no determiner half to apply separately, and mutating "half" of a single
   `isContent &&` conjunct is not a defect anyone could ship. **Mutants 1 and 2 are still WRITABLE and still
   worth writing** — a mutant that special-cases one determiner (say, makes `the` bypass the stopword table)
   reds `-b` and leaves `-a` green, and one that makes the entity-label branch fire for two-letter labels
   reds `-a` and leaves `-b` green — but they would be **independent defects, not partial applications of
   this fix**, and §5's wording invites the reviewer to look for something that is not there. Recorded here
   rather than edited, because the change log is the exam's provenance and a builder's pen has not touched it.
2. **§5 mutant 3's discrimination is already visible and I am not the one who may record it.** The pre-fix
   tree *is* mutant 3 — the shipped defect, in place — and it reds `-a`, `-b`, `-c` and `-e` while `-d` and
   `-f` stay green, which is §5's prediction exactly, including the part that certifies `G-DET-f` is not a
   fourth copy of the differential. **A builder having run it is not the same as it being recorded**
   (`REVIEW-r126`), and I am the party whose green it would flatter.

**And one correction to `24GROUND-P19`'s own fix shape, which is a finding row and not a frozen file.** The
row's second property — *"an empty phrase AFTER truncation is not a neutral skip"* — is **false as stated**,
and taken literally it would red the admit floor. `Valve A closes under a sustained overpressure condition.`
cited **for itself** truncates at `sustained`, a token the claim genuinely kept, and the residue `under a`
genuinely is pure structure: nothing was dropped, and refusing it is `docs/01` §7's over-refusal wall with
every self-citation behind it. The property is true only of a truncation at a token the claim did **not**
keep — and the same-tokeniser fix is precisely what makes that the only kind of truncation there is. **The
first property subsumes the second; implementing both would have broken `G-DET-d`.**

---

## HOLES

**Everything the docs and the contract did not answer, and the two measurements nobody asked me for.**

### 1. ⭐ THE COLLISION SURVIVES IN TITLE CASE, AND `G-DET` CANNOT SEE IT — MEASURED, BOTH TREES

The unit's property is *"the verdict may not turn on which letter an entity is named by"*. **It still does,
whenever the article is capitalised.** Measured at `f0d74209f` and, identically, in a worktree pinned to the
pre-fix `2f5fdf9cc`:

| chunk ⊢ claim | before | after |
|---|---|---|
| `Valve A Closes Under A Sustained Overpressure Condition.` ⊢ `Valve A Closes.` | ADMITTED | **ADMITTED** |
| `VALVE A CLOSES UNDER A SUSTAINED OVERPRESSURE CONDITION.` ⊢ `VALVE A CLOSES.` | ADMITTED | **ADMITTED** |
| `Valve A closes under A sustained overpressure condition.` ⊢ `Valve A closes.` | ADMITTED | **ADMITTED** |
| `Valve B Closes Under A Sustained Overpressure Condition.` ⊢ `Valve B Closes.` | REFUSED | REFUSED |

**It is not a regression I caused and it is not closed by my fix.** My fix removed a disagreement *between*
two tokenisers. This one is *inside* the tokeniser: `contentTokenOf` cannot tell a title-cased **article `A`**
from an **entity label `A`**, so it returns the same content token for both, the bound truncates for a reason
that is now internally consistent, and the residue is content-empty exactly as before. Both sides of the
membership test are right; the tokeniser is wrong.

**Why it matters more than a curiosity.** `contentTokens`' comment records the residual it knows about — *"a
genuinely lowercase single-letter label is indistinguishable from the article"* — which is a false **REFUSE**
and lands on the safe side of `docs/01` §7. **This is the same ambiguity in the other direction and it is a
false ADMIT**: a `measured`, cited claim, the `docs/00:47` IMMUTABLE. It is not recorded anywhere. And
**title case is not exotic in a specification** — headings, table captions, figure titles and defined terms
are routinely title-cased, `docs/00:44` makes the corpus untrusted text, so the trigger is SELECTABLE by
whoever authors the document. That is the same argument the `24GROUND-P19` row itself used to grade the
lowercase case UP.

**Why I did not fix it.** Every rule I can state that separates a title-cased article from a label
(sentence-position, neighbouring capitalisation, a case-run heuristic) is a change to `contentTokens`
itself — which feeds condition (1) coverage on **both** sides for every unit in the arc, and would move
verdicts under seven accepted gates to close a case no arm asks for. **That is an ungated unit, and a builder
that builds one is a builder teaching a gate its shape.** It is reviewer-first work, and the property it
needs is stateable without naming a mechanism, in exactly `G-DET`'s own grammar: *a group of sentences
differing only in the CASE of a word the claim did not keep must reach one verdict.*

**I am deliberately not minting a finding id for it.** `24GROUND-P20` is taken; the next number is the
reviewer's to allocate against a row that exists, and `REVIEW-r133`'s accident — a builder's forward
reference greened by coincidence onto the wrong subject — is what happens when a builder allocates one.

### 2. ⭐ AFTER 24GROUND-P17'S BOUND, THE "NONE OF IT SURVIVED" TEST CAN ONLY BE FALSIFIED BY THE HEAD — 19,860 FIRINGS, 0 FROM THE PHRASE BODY

`dropsScopeAdjunct:392` asks whether any token of the phrase survived into the claim, and its comment calls
that this rule's **recorded ceiling**: *"a claim that keeps part of a real adjunct still slips through."*

**That sentence no longer describes the code.** The bound above it breaks at the **first** retained content
token and excludes it, so every content token strictly after the head is, by construction, one the claim did
**not** keep. Only the head's own content tokens can falsify `dropped` — which is why `per` never flipped
while `under` and `for` did.

Proven by run, not by argument: instrumented in a worktree pinned to `f0d74209f`, over the 37,252 projections
of §3's corpus —

```
the "none of it survived" test falsified `dropped` 19860 time(s);
of those, 0 were falsified by a token in the phrase BODY rather than in its HEAD.
```

**The direction is safe** (the check only ever ADMITS, so a near-dead one refuses more), and I have changed
nothing about it. **The hazard is that people reason from that comment** — the 24GROUND-P17 monotonicity
proof in the same file's header is written from exactly this kind of premise, and `PROMPT-BUILD` §6's own
rule is that *comments are not evidence, and two reviewer mutants were defeated by prose describing a
behaviour the code no longer had.* This one is prose describing a **ceiling** the code no longer has, which
is the same failure wearing the opposite sign.

### 3. ⭐ `just tripwire` FAILED ONCE AND PASSED THREE TIMES, AND THE DIFFERENCE WAS LOAD

My first `just tripwire` of this pass printed **`TRIPWIRE FAILED: a load-bearing property regressed`** and
exited 1. Three subsequent runs — two in this tree, one in a pinned worktree — printed **`deterministic
subset GREEN`** and exited 0, with output **byte-identical between the trees** after normalising timings.

**The one difference I can name: the failing run overlapped a `go test ./services/knowledge/` in another
worktree**, which builds disk images and drives the seal. The same contention is visible in the other
direction: `services/knowledge` reported **six** failing probes when run alongside other work and
**three** when run alone — and the three are identical before and after my change, diffed at a pinned commit.

**This is r136 §4's finding with a different mechanism and the same shape: this tree's checks assume they are
the only thing running, and nothing says so.** A HEAD that is not quiescent for six minutes per `gates/D0`
run is one instance; a tripwire whose verdict depends on whether a sibling test is holding a disk image is
another. **A red that means "something else was running" is indistinguishable, at the terminal, from a red
that means "a load-bearing property regressed"** — and the second sentence is the one the recipe prints.
I could not capture which line failed (I had tailed the output), which is itself the report: a flake I cannot
name is a flake nobody can fix. Operator lane, alongside r136 §7 item 5.

### 4. `G-DET-d` WAS GREEN BEFORE THIS PASS AND IS GREEN AFTER IT, AND I DID NOT MAKE IT SO

The admit floor passed at `a8bdbf6b` with the defect fully present, and passes now. **Nothing in this pass is
evidence that it works.** Its certification is `CONTRACT` §5 mutant 5 — refuse-the-world — and that is the
reviewer's to write. Same shape as `REPORT-24TRIP-P21` HOLE 6, and I would rather say it twice than have a
green counted that nobody bought.

### 5. THE FLOOR AND THE WITNESSES SHARE A CHUNK BYTE FOR BYTE, AND THE CONTRACT DOES NOT SAY SO

`G-DET-d`'s `self-closes-A` and `G-DET-c`'s `w1` are the **same sentence**; only the claim differs. That is
the design and it is what makes the unit sharp — but it is also precisely how `CONTRACT` §7 error 1 nearly
happened, and a reader who does not notice it will read the two tables as being about different sentences.
One sentence in §4 would fix it. Not a defect; an omission I would want if I were reading this cold.

### 6. THE SHIPPED CORPUS STILL CANNOT PRODUCE A WITNESS, AND MY PROBE IS NOT A SUBSTITUTE

`CONTRACT` §6 and `REVIEW-r136` §7 item 4 both record it, and my §3 measurement is the first thing in the
tree to *demonstrate* it rather than assert it: the tree's own cost probe returns a clean zero over a corpus
that cannot hold the construct. **`zz_p19_determiner_cost_probe_test.go` is a builder probe and certifies
nothing.** Until the corpus carries the construct, the arc's monotonicity differential remains an instrument
that cannot fail for the right reason — and that is a `gates/` unit with a whole-tree run behind it, because
six units read that fixture.

### 7. THE ONE THING THE FIX RELIES ON THAT NOTHING GRADES

`contentTokenOf` and `contentTokens` cannot drift, because the second **is** the first's loop. **Nothing in
`gates/` asserts that.** A future edit that re-inlines the rule into `contentTokens` "for clarity" restores
exactly the two-tokeniser condition this finding is about, and every arm of `G-DET` would stay green as long
as the two copies happened to agree — which they would, on the day of the edit. The property is
one-line-checkable (*the bound and the claim's token set are produced by the same function*) and it is a
`gates/` unit, so it is not mine to write.

### 8. THE A03 LEDGER, READ IN PASSING AND UNMOVED

`gates/antipattern` fails at 14 entries before and after, two of them in `api/grounding`
(`grounding.go:329 Validate`, `provenance.go:65 CanCiteAs`). Not this unit's business and not touched.
Recorded because a builder who reads a red and says nothing is how a red becomes furniture.
