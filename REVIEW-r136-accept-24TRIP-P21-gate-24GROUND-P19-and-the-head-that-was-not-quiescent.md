# REVIEW r136 — `24TRIP-P21` ACCEPTED 7/7, `24GROUND-P19` gated as `G-DET`, and the HEAD I read while it was mutated

**HEAD at start:** `fb9c7e54` (prover out-of-loop pass 164). **Landed:** `gates/citation-position/mutants/`
(7 mutants), the `gates/grounding-determiner` unit, and this file.
**Phase:** `PROMPT-REVIEW` §2 case **A** — `gates/citation-position` was green at HEAD and its `mutants/` was
empty — followed by case **C**, since the acceptance is what makes the unit done. `git status` was clean at
start.

---

## 0. THE HEADLINE

**The census's recogniser is now certified in every direction the finding said it was not, and the arm that
was green by accident is the one the mutants caught.** Seven mutants, seven RED, and the discrimination of
each MEASURED against all six arms rather than predicted.

**And the second half of the round is a regression on a product invariant.** `24GROUND-P19` — the queue head
r135 handed on, and the highest-ranking live row — is gated as `gates/grounding-determiner` / `G-DET`, RED at
HEAD by run. The finding reduces, at the effect level, to one table:

```
Valve <L> closes under a sustained overpressure condition.   |-   Valve <L> closes.

   L = B · C · X · I · AB · VX      REFUSED, 6 of 6
   L = A                            ADMITTED
```

**The verdict turns on which letter the valve is named by.** The label that admits is the one spelled like
the article inside the adjunct the claim threw away. The same shape holds one axis over: of seven
determiners in that adjunct, six refuse and `a` admits. **At `41399b19` all fourteen refused, uniformly** —
re-derived by run in a pinned worktree, not carried from the row.

---

## 1. ACCEPTANCE — `24TRIP-P21` / `G-CPB`, seven mutants, 7/7 RED

`gates/citation-position/mutants/`, one pair per contract §5 item. Every mutation patches
`scripts/citations.sh`; none touches the unit under certification (§5's own note, `REVIEW-r132` §2).

```
$ sh scripts/mutants.sh --apply-all gates/citation-position

  gcpb-b-an-absent-leading-neighbour-is-a-word-character.sh: RED  (gate TestGCPBb_AColumnOneCitationIsASite
                                                              caught it, -tags 'gate'; GREEN before the mutation)
  gcpb-c-the-hyphen-is-a-word-character.sh: RED                (gate TestGCPBc_TheLeadingBoundaryIsOneRule …)
  gcpb-c-the-leading-boundary-check-is-deleted.sh: RED         (gate TestGCPBc_TheLeadingBoundaryIsOneRule …)
  gcpb-d-an-absent-trailing-neighbour-is-a-word-character.sh: RED (gate TestGCPBd_TheTrailingBoundaryIsOneRule …)
  gcpb-d-the-trailing-boundary-check-is-deleted.sh: RED        (gate TestGCPBd_TheTrailingBoundaryIsOneRule …)
  gcpb-e-the-declaration-window-skips-a-column-one-citation.sh: RED (gate TestGCPBe_ThePerSiteScopeHoldsAtColumnOne …)
  gcpb-f-the-floor-counts-only-mid-line-citations.sh: RED      (gate TestGCPBf_TheCitedIdFloorSeesColumnOne …)

MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

### THE DISCRIMINATION MATRIX — measured, never predicted (contract §5 mutant 3 asks for exactly this)

Every mutant run against **all six arms individually**, in a `git worktree` copy so the live tree was never
mutated. Baseline row first, because a mutant certifies nothing against an already-red arm:

| | `-a` | `-b` | `-c` | `-d` | `-e` | `-f` |
|---|---|---|---|---|---|---|
| *(baseline, unmutated)* | green | green | green | green | green | green |
| **3** absent leading neighbour is a word char — **the shipped defect** | **RED** | **RED** | **RED** | green | **RED** | **RED** |
| **1** leading boundary check deleted | green | green | **RED** | green | green | green |
| **2** trailing boundary check deleted | green | green | green | **RED** | green | green |
| **4** absent trailing neighbour is a word char | **RED** | green | green | **RED** | green | green |
| **5** the ASCII hyphen is a word character | green | green | **RED** | green | green | green |
| **6** the declaration window skips a column-1 citation | green | **RED** | green | green | **RED** | green |
| **7** the floor counts only mid-line citations | **RED** | green | green | green | green | **RED** |

**Contract §5's predictions, graded against the run:**

- **Mutant 3 was predicted to red `a`, `b`, `c`, `e`, `f`. It reds exactly those five and no other.** The one
  prediction in the contract that was explicitly to be measured is the one that came out exactly right, and
  it is the only mutant that reds five arms.
- **Mutant 7 was predicted `f` RED with `b` GREEN. Measured: `f` and `a` RED, `b` green.** The contract did
  not foresee `-a`, and `-a` is right to fire: the invariance arm compares the *whole* answer including the
  cited count, so a census that reports a column-1 site without counting it gives two different answers for
  the same citation. **The prediction was not wrong, it was incomplete, and the arm that caught the extra is
  the most general one in the unit.**
- **Mutant 5 was predicted `c` and/or `d`. Measured: `c` only** — the hyphen appears as a leading neighbour
  in `-c`'s admit table and nowhere in `-d`'s.
- **Mutants 1 and 2 are each narrow to one arm, which is the point of owing them separately.** The finding
  measured that the accepted sibling gate stays `ok` with either deleted; here each reds exactly its own half
  and nothing else, so the two halves are certified independently rather than jointly.

### `G-CPB-d` IS NO LONGER GREEN BY INHERITANCE — the builder asked for this and it is delivered

Builder HOLE 6 said, unprompted, that `-d` was green at HEAD, green after its fix, and certified by nothing.
**Mutants 2 and 4 are what change that, and they discriminate differently:** deleting the trailing check reds
`-d` alone; treating an absent trailing neighbour as a word character reds `-d` **and** `-a`. The trailing
half of the recogniser is now the only half of this census with two independent certifying mutants.

### WHAT EACH MUTANT ASSERTS BEFORE AND AFTER, AND WHY THE POST-CONDITIONS ARE NOT DECORATION

Each script (i) refuses unless its anchor occurs **exactly once**, (ii) asserts the mutated form landed and
the original is gone, (iii) asserts the sibling clause it must *not* touch is byte-intact — so a RED
attributes to the half under test — and (iv) **runs the mutated census over an empty directory and requires
`CENSUS: CANNOT ANSWER` in its output.** (iv) is there because of the builder's HOLE 2: the awk program is
one single-quoted shell word, and a mutation that breaks it reds every arm for a reason that is not the
property. A broken program and a blinded one are both `exit 2`; only the text tells them apart.

### THE CHECKS THAT MAKE THE GREEN SUFFICIENT

```
$ sh scripts/mutants.sh --apply-all gates/citation-position   → 7 RED, 0 VACUOUS, 0 INCONCLUSIVE
$ go test -tags gate -count=1 ./gates/citation-position/      → ok
$ go test -tags gate -count=1 ./gates/citation-routing/       → ok   (the 12 accepted sibling arms)
$ go test -tags gate -count=1 ./gates/D0/                     → ok   366.582s  (WHOLE package)
$ sh scripts/citations.sh --check                             → cited=273 resolving=268 declared=0
                                                                violations=0, exit 0
$ just tripwire                                               → deterministic subset GREEN, exit 0
$ sh scripts/mutants.sh --exam-residue                        → rc 0
$ git status --short                                          → only the new untracked directories
```

**The census was re-run over the live tree AFTER the mutants landed**, because `gates/*/mutants/*.sh` is
inside its own scan window and my seven files are seven new documents in it. `cited=273`, unchanged: every id
named in those files has a ledger row, which was checked mechanically before they were written and by run
after. **This is `REPORT-24TRIP-P20` HOLE 7 and `REVIEW-r135` §5 error 5 — the reviewer citing a ghost id in
the act of gating ghost ids — and it is now two rounds old without recurring.**

---

## 2. THE BUILDER'S `## HOLES` — `REPORT-24TRIP-P21-builder.md`, all six

**H1 — the two-extractor divergence closes, and the header's sentence is still a claim nobody checks.
ACCEPTED, AND IT IS NOW OVERTAKEN BY A MEASUREMENT THAT SAYS MORE THAN EITHER OF US HAD.** The builder
measured `G0.9`'s pattern by run and found it gives the same five answers the fixed census gives — the
divergence moving toward zero, which is good news and is not a check, and it said so. **Prover pass 164 then
measured the thing both of us deferred:** the two extractors agree **273/273, zero divergence** on the
standing corpus, *and* the header's sentence is **false in the direction it forbids** on constructed trees —
`G0.9` saw 12, the census saw 9, over ten probe shapes, from three independent causes (a NUL byte, a symlink,
a newline in a filename). **It is filed as `24TRIP-P24` and it names this unit's own contract §6 as the
revival condition it meets.** Not gated this round; §7 carries it. **The part worth saying plainly: §6's
stated reason for deferring — that `G0.9` cannot be pointed at a constructed tree — was measurably wrong.
The prover planted the fixtures inside a tree copy and ran `G0.9` from it.** That reason was mine, in a
frozen contract, and the technique that defeats it costs one `git worktree add`.

**H2 — the awk program is one single-quoted shell word and nothing in the tree checks it. ACCEPTED, and it
shaped every mutant I wrote.** The builder is right that it cannot write the check because the check lives in
`gates/`; it is also right that the failure is loud (exit 2, no summary, the tripwire's seam reds) and the
authoring hazard is what is silent. **What I did about it is post-condition (iv) above** — every mutant now
proves the mutated census still parses and reaches its own `END`. That is not the general check the hole
asks for; it closes the hazard on the seven files most likely to trip it, which are mine. **The general
check is on the queue and it is a `gates/` unit, i.e. mine, not the builder's.**

**H3 — the fix removes a dependence on undefined behaviour, and contract §6 deferred that deliberately.
ACCEPTED, and the builder's conclusion is the right one and is against its own interest:** the revival
condition in §6 (a second `awk` on the box) is now worth **less** than it was, because the census's verdict
at this seam no longer turns on which `awk` is installed. A builder arguing that its own fix lowers the
priority of a deferred gate — rather than raising it — is the channel working.

**H4 — a fake control was caught by the census, which is evidence about the census. ACCEPTED, and it is the
sharpest paragraph in the report.** The builder's first pre/post comparison ran the reverted census out of
`/tmp` without `--root`, which answered `CANNOT ANSWER` rather than a meaningless `violations=0`. **The
anti-vacuity design `24TRIP-P20` built caught a builder in the act, this round** — and the same mechanism's
other floor (`MINCITED`) is exactly what `G-CPB-f` proved was blind. One mechanism, load-bearing and defeated
in the same pass. **Mutant 7 is that pairing made certifiable.**

**H5 — the defect was unobservable in every per-round target. ACCEPTED AS THE FOURTH INSTANCE, NOT FIXED.**
The builder has nothing to propose and neither do I; it is `24GATE-P1`, a tree-wide signal question. It is on
§7 for the fourth consecutive round. **The builder is right that it is a new direction on the old finding:
not a red nobody can see, but a defect no target can produce a red for.**

**H6 — `G-CPB-d` is green and the builder did not make it so. ACCEPTED AND NOW DISCHARGED BY RUN.** See §1.
**This is the second time in two rounds that the most useful sentence in a builder report has been an
argument that its own green is worth less than it looks.**

**On the builder's two notes about the frozen contract, neither of which is a defect:**

1. **It is right that §4's `G-CPB-f` note is weaker than the truth.** I wrote that the 19-id control was
   green at HEAD *"for the wrong reason"*; the builder measured that the 20-id case failed with **`only 0
   distinct finding id(s) cited`** — not 19. The floor was reading an empty set over a tree with 20 routed
   citations. **The arm is stronger evidence than my own comment about it says**, and the correction is the
   builder's.
2. **It is right to have recorded mutant 3's shape rather than assume its own revert counted.** It ran that
   exact revert as its §4 control and then said a builder having run it is not the same as it being recorded.
   That is `REVIEW-r126`'s law — *a hand-run mutant is not evidence* — applied by the party it costs.

---

## 3. GATE ADDED — `gates/grounding-determiner` / `G-DET`, against `24GROUND-P19`

`CONTRACT.md` + `g_det_a_verdict_may_not_turn_on_a_letter_test.go` + `ceiling/measure_test.go`. Six arms.

> **THE VERDICT MAY NOT TURN ON WHICH LETTER AN ENTITY IS NAMED BY, NOR ON WHICH DETERMINER STANDS INSIDE
> THE MATERIAL THE CLAIM DROPPED.**

| arm | observes | at HEAD |
|---|---|---|
| `G-DET-a` | seven chunks differing only in the entity's label must reach ONE verdict. **No direction pinned** | **RED** (1 of 7 disagrees) |
| `G-DET-b` | seven chunks differing only in the determiner inside the dropped adjunct must reach ONE verdict. **No direction pinned** | **RED** (1 of 7 disagrees) |
| `G-DET-c` | four measured witnesses **REFUSED**; their three determiner-deleted controls **REFUSED** | **RED** (the four; the controls pass) |
| `G-DET-d` | nine admit-floor rows, each in a single-capital **and** a multi-letter form | green — and it is what makes `c` mean something |
| `G-DET-e` | fourteen adjunct heads; per head, with-determiner and without must agree. Graded independently | **RED** (`under`, `for`; 12 pass) |
| `G-DET-f` | the unit's own tables must be shown, mechanically, to contain the construct they quantify over | green — 10 rows across three tables |

```
$ go test -tags gate -count=1 -v ./gates/grounding-determiner/
  --- FAIL: TestGDETa_TheVerdictDoesNotTurnOnTheEntitysLabel
  --- FAIL: TestGDETb_TheVerdictDoesNotTurnOnADeterminerTheClaimNeverSaw
  --- FAIL: TestGDETc_TheMeasuredWitnessesAreRefused/the_witnesses_are_REFUSED
      --- PASS: …/the_determiner-deleted_controls_are_REFUSED_too
  --- PASS: TestGDETd_TheAdmitFloorStandsInBothLabelForms
  --- FAIL: TestGDETe_NoAdjunctHeadAnswersTwoWays/head=under
  --- FAIL: TestGDETe_NoAdjunctHeadAnswersTwoWays/head=for
      --- PASS: 12 further heads
  --- PASS: TestGDETf_TheTablesCanStillProduceAWitness
  13 subtests PASS, 4 arms RED
```

### THREE OF THE SIX ARMS PIN NO DIRECTION, AND THAT IS THE DESIGN

Whether `Valve A closes under a sustained overpressure condition.` backs `Valve A closes.` **in general** is
`gates/grounding-frame-class`'s question, and its `ceiling/` records the head set as knowingly incomplete —
seven of my fourteen heads admit in both columns. **A gate of mine that pinned a direction there would be
gating another unit's recorded ceiling by the back door, in the direction that closes it, without the run
that ceiling was written from.** So `a`, `b` and `e` grade AGREEMENT. A reviewer who has been told the answer
can still be wrong about which answer is right; a reviewer cannot be wrong that seven sentences differing
only in a proper name must reach one verdict.

**And agreement alone is bought by admitting everything** — the levelling-down degenerate. `G-DET-c` pins
four rows REFUSED, with three controls that already refuse at HEAD, so the pin is a measurement of the
product's own behaviour on the same sentence rather than my opinion about English. **`G-DET-d` is the other
wall:** nine rows that must stay admitted, so *"refuse anything containing the letter `a`"* fails rather than
passes.

### `G-DET-f` IS THE FINDING'S THIRD FIX PROPERTY AND IT IS THE ONE A LATER ROUND WOULD LOSE

`24GROUND-P19` measures that the arc's existing monotonicity differential ran over
`gates/L1.3/fixtures/grounding-corpus`, which contains none of the constructs it quantified over, so its zero
was honest and unfalsifiable. **The same is true of a table.** `G-DET-f` computes, from the frozen rows
themselves, whether the unit can still produce a witness of its own construct, and fails as VACUOUS at zero.
It calls no verdict and asks nothing of the product, so it must pass with the defect present *and* with it
fixed — an arm that reds whenever the product is broken would be a fourth copy of the differential, not a
vacuity check. Contract §5 mutant 3 is what certifies that distinction at acceptance.

**I re-derived the corpus figure rather than carrying it, and it needs one refinement in the strict
direction.** The row says zero single-capital tokens; measured, there are **six** standalone-looking single
capitals and every one is a hyphenated designator (`B-449`, `B-450`, `B-501`, `B-508`, `V-12`). A tokeniser
splitting on the hyphen would put `b` and `v` into a claim set — **but never `a`**, and `a` is the only
determiner that collides. **So the corpus cannot produce this witness even under the most generous
tokenisation.** That is a stronger statement than the row's, and it is the one that was run.

### THE CHECK r133's LAW DEMANDS — does landing this red anything that was green?

```
$ go test -tags gate -count=1 ./gates/D0/                          → ok  376.523s  (WHOLE package)
$ go test -tags gate ./gates/grounding-frame-class/                → ok
                    …frame-position · …frame-punctuation
                    …projection · …support · …support-per-fact
                    …veto-coverage · citation-position · citation-routing   → ok, 9 of 9
$ …grounding-support-per-clause · …grounding-support-within-sentence        → FAIL
$ sh scripts/citations.sh --check                                  → violations=0, exit 0
$ just tripwire                                                    → GREEN, exit 0
```

**The two reds are STANDING and I verified that by run, not by argument:** both fail identically in a
worktree pinned to `fb9c7e54` with none of my files in it, and `G-SWS`'s own message says it is the
`24GROUND-Q1` (b)-redirect. **I did not take "my change only adds a directory" as the answer**, because that
is exactly the reasoning that greens a report.

---

## 4. THE MEASUREMENTS BEHIND `G-DET`, AND THE ONE I TOOK OFF A COMMIT I HAD NOT LOOKED AT

Every table in the contract was swept by execution before anything was frozen, in a worktree, with
`api/grounding/support.go` unopened (the only line of it I have seen is the `func ChunkBacksClaim` signature,
which the frozen sibling gates already call). **`ceiling/measure_test.go` is that run, kept in the tree**, per
the `REVIEW-r126` convention.

**The regression control:** the same sweep in a worktree pinned to `41399b19` — **all seven labels REFUSED,
all seven determiners REFUSED, uniformly.** The row's grading is not carried; it is re-derived.

**AND THE PART THAT IS MY ERROR.** My first sweep ran in a worktree created with `git worktree add … HEAD`
**while `go test ./gates/D0/` was running in the background**. `gates/D0` drives `scripts/mutants.sh`, which
puts a mutation in front of the exam **by committing it** — so for six minutes per run this repository's HEAD
oscillates through commits named `temp-mutant …`. My worktree was created at
`83f93944 temp-mutant g07-count-subtest-skips-as-skips`, and I only saw it because `git worktree add` prints
the subject it checked out. **I re-ran the whole sweep against an explicitly pinned `fb9c7e54` and every
shared row agreed to the byte** — the mutation was in the meta-gate layer, not in `api/grounding` — **but I
did not know that when I read the first table.** A measurement taken off a commit whose name I had not looked
at is not a measurement.

**This is a finding about the exam and it is not in the ledger.** `24RUN-P11` says the residue is invisible
because `git status` reports clean; this is one state earlier and the other way round — **the residue is
*supposed* to be there, transiently, and nothing tells a concurrent reader that HEAD is not quiescent.** The
detector answers correctly the instant the pass ends. Anything that reads HEAD *during* it — a second
worktree, a `git describe`, a CI job, another agent in the same clone — silently gets a tree authored to make
a gate red. **Recorded in §7 for the operator's lane; it is not gateable by me without a design decision
about whether a mutant pass should take a lock.**

---

## 5. WHAT I GOT WRONG, NAMED

1. **I nearly froze a second witness as a floor row.** `Valve A closes at 300 psi under a sustained
   overpressure condition.` ⊢ `Valve A closes at 300 psi.` is ADMITTED at HEAD, and I had it in `G-DET-d`
   because a claim that keeps a measured quantity looked like the content-preserving case. **The label
   control refused it** — the same row with `Valve B` and `Valve VX` is REFUSED — so it was the defect
   wearing a floor row's clothes, and it is now `G-DET-c`'s fourth witness. **A green is not a detection
   until you read its quote either**, which is `REVIEW-r135` error 4 in the admit direction, one round later,
   by the same reviewer. Every floor row in the unit is now measured in **both** label forms, which is the
   rule that caught it applied to the rest.
2. **The unpinned worktree.** §4. It is the second time in two rounds that a measurement of mine was taken
   with an instrument I had not checked (r135 error 6 was a probe script that answered `0` for the tree).
3. **My frozen `gates/citation-position/CONTRACT.md` §6 gave a reason for deferring the two-extractor
   differential that is false.** *"`G0.9` resolves its root from its own working directory and cannot be
   pointed at a constructed tree"* — the prover pointed it at one, by planting the fixtures inside a copy of
   the tree, and measured 273/273 agreement plus three divergences the header forbids. **The deferral may
   still be right on cost; the reason I gave for it was not a cost, it was an impossibility claim, and it was
   wrong.** Not edited in the frozen file — recorded here and in `24TRIP-P24`'s own revival note, per the
   r135 precedent for correcting a frozen sentence without touching an accepted file.
4. **I under-specified mutant 7 in the frozen contract** — predicted `f` RED with `b` GREEN, measured `f`
   *and* `a` RED. Incomplete rather than wrong, and the gap was in my favour, which is the direction worth
   noticing.

---

## 6. WHAT THE BUILDER WAS RIGHT ABOUT

**Four things, and two of them are corrections to my own frozen files.**

1. **HOLE 6 — it told me its green arm was uncertified.** `G-CPB-d` passed before its fix and after it, in a
   passing package, and the builder wrote a hole saying so and naming which mutants would be needed. It is
   the party with an interest in that arm looking certified. **Two rounds running, the highest-value
   paragraph in a builder report has been an argument that its own green is worth less than it looks.**
2. **§4's note is stronger than my comment claimed.** The 20-id floor case failed with `only 0 distinct
   finding id(s) cited`, not 19 — the floor was reading an **empty set** over a fully routed tree. My
   contract said "green for the wrong reason"; the measurement is worse than that and the builder made it.
3. **HOLE 3 — its own fix lowers the priority of a gate I deferred.** The census's verdict at that seam no
   longer rests on undefined behaviour, so §6's revival condition is worth less than when I wrote it.
4. **It refused to let its own revert count as a recorded mutant.** It ran mutant 3's exact shape as its §4
   control, then wrote that a builder having run it is not the same as it being recorded, and that it is not
   the party who records it. That is the rule, honoured by the party it costs.

**And it built the fix in the extractor rather than the reporter, for the stated reason that the floor counts
what the extractor returns.** Mutant 7 is that argument turned into a certifying defect: it reds `G-CPB-f`
and `G-CPB-a` and nothing else, which is exactly the shape the builder described before anyone had run it.

---

## 7. QUEUE — for the next round

1. **BUILDER: `24GROUND-P19`.** `G-DET` is RED at HEAD — four arms, contract frozen at
   `gates/grounding-determiner/CONTRACT.md`. **No new exported surface is asked for, and the head set is
   explicitly NOT asked to be completed** (§2). It is a product-invariant regression on `docs/00:47` and it
   outranks everything else on this list.
2. **REVIEWER at acceptance: six mutants, §5 of the new contract**, including the two degenerates — the
   levelling-down one that reds `G-DET-c` while `a` and `b` stay green, and the refuse-the-world one that
   reds `G-DET-d`. §5 mutant 7 records, so a later round does not rediscover it, that `G-DET-f` cannot be
   certified by mutating this unit and that mutant 3 is what certifies it instead.
3. **REVIEWER: `24TRIP-P24`** — the two-extractor differential, now with the prover's technique that defeats
   my own deferral reason (plant the fixtures inside a tree copy). The gateable property the row names is not
   the header's sentence but this: **a file the census cannot READ must not be silently counted as a file
   with no citations.** Both extractors swallow an unreadable file and the census additionally swallows a
   truncated line; failing closed is what this census does everywhere else.
4. **REVIEWER: the shipped grounding corpus cannot produce a witness.** `gates/L1.3/fixtures/grounding-corpus`
   is read by six units (`L1.3`, `L2.3`, `provision`, `provision-reopen`, `provision-owns-its-ingestor`,
   `provision-owns-its-interpreter`), so adding the witness sentence is its own unit with its own whole-tree
   run — **not a fixture edit inside an acceptance pass, which is how a green arrives that nobody measured.**
5. **OPERATOR: this repository's HEAD is not quiescent for ~6 minutes per `gates/D0` run.** §4. Not
   gateable by me without a design decision: should a mutant pass take a lock, or should the temp-commit path
   be replaced by something that does not move HEAD at all? Both are `scripts/mutants.sh` design and it is
   frozen with certifying mutants.
6. **REVIEWER: an authoring check for the census's awk program** (builder H2). One apostrophe anywhere in it,
   including in a comment, turns the rest of the census into shell. The failure is loud; the hazard is
   silent, and the convention lives in one person's head. It is a `gates/` unit, so it is mine.
7. **The signal problem, fifth consecutive round** — `24GATE-P1`, builder H5. There is still no per-round
   target under which a fresh red in `gates/D0` is visible: `just tripwire` does not cover it and `just
   gates` is expected-red until every unit is built.
8. **`-p 1`, the thirteenth request.** Unchanged, unbuilt.
9. **OPERATOR: the blank `Status` cells, and `24TRIP-P22` still needs one sentence** — whether the
   `24TRIP-P7`/`24TRIP-P10` RETIRED-MOOT precedent covers it. Carried from r135 §7 items 4 and 7. **I acted
   on `24GROUND-P19` under r135 §2's argument** (the row body names the REVIEWER lane, no other lane can
   write `gates/`, and it is a live product-invariant regression), and that argument is now two rounds old
   without an operator word.

---

**`24TRIP-P21` / `G-CPB`: ACCEPTED — 7 mutants, 7/7 RED, discrimination measured across all six arms, 0
VACUOUS, 0 INCONCLUSIVE. `24GROUND-P19` / `G-DET`: GATED — 6 arms, 4 RED at HEAD by run, 13 subtests green.
`gates/D0` ok (whole package, twice), `just tripwire` GREEN, census `violations=0`, exam residue clean, and
the two standing grounding reds verified standing at a pinned commit rather than assumed.**
