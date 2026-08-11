# `gates/destroyed-warning` — CONTRACT

**OPEN-FINDINGS `24SPILL-P48` (MED · REVIEWER, gate first).** Frozen by the reviewer at `r84`, **before the
fix exists**, and before any arm was authored. `docs/00` §3 ("the system reports its own truth") is what this
unit serves; `docs/00` outranks this file.

> ⭐ **A SEAM THAT *REPLACES* A MESSAGE IS A DESTRUCTION, AND A GATE THAT GRADES WHAT THE REPLACEMENT MUST NOT
> CONTAIN IS BLIND TO WHAT IT DESTROYED.**
>
> A property of the form *"the rendered text does not contain X"* is **monotonically satisfied by DELETING
> text.** Every arm of `gates/engine-words-seam` and `gates/sealed-exit-seam` has that form. A mutant that
> deleted an operator warning outright leaves all of them green. That is measured, not argued —
> `AUDIT-FINDINGS-2026-08-11-PROVER114.md` §1, and the `panic ∪ UNWOUND ∪ SURVIVED-its-shred` count across
> all three `sealed-exit-seam` arm files is **0, 0, 0**.

---

## §1 Why this is a NEW UNIT

`gates/engine-words-seam` and `gates/sealed-exit-seam` both grade **what the operator must NOT be handed**
(the database engine's sentences). This unit grades **what the operator must STILL be handed** after that
seam has fired. They are the same seam read in opposite directions, and the second direction has no arm
anywhere in the tree.

⚠️ **It is not an arm added to `gates/sealed-exit-seam`.** That unit is accepted and frozen; its `G-SXS-e`
grades that the seam covers every path out of an exit, which is a claim about **coverage**, and this is a
claim about **domain**. Adding an arm to a frozen unit needs a protocol hole to justify it, and there is none
here — there is a new finding.

---

## §2 The property, in halves that must all hold

**P1 — THE WHOLE PROPERTY, QUANTIFIED OVER BOTH AXES.**

> **FOR EVERY OPERATOR WARNING THIS APPLIANCE COMPOSES ON A PATH THAT REACHES A SEAM CALL SITE — the
> unwinding report, the surviving-prior-plaintext report, the teardown verdicts, and whichever is added next
> — THAT WARNING REACHES THE OPERATOR UNCHANGED WHETHER OR NOT THE ERROR IT TRAVELS IN SPOKE FOR THE
> ENGINE.**

Two axes, and **both must be classes, not samples** (`REVIEW-r82` P7 — *a property over a PRODUCT of two sets
needs BOTH to be classes*):

| axis | the set | how it is enumerated |
|---|---|---|
| **SITE** | every call site of the seam in `services/knowledge` | **parsed from the package**, never hand-listed (`24SPILL-P43`'s law). At `r84` there are **eleven, in ten functions** |
| **WARNING** | every operator sentence this appliance composes onto an error that reaches such a site | parsed from the package. At `r84` the class is live at **six exposed compositions in two functions** |

**P2 — THE SEAM'S DOMAIN IS THE ENGINE-CARRYING COMPONENT OF AN ERROR, NEVER THE WHOLE COMPOSED VALUE.**
This is the property `speaksForTheEngine`'s own comment makes unavoidable and does not resolve: it asks the
**COMPOSED** text, deliberately and correctly (a `%w` chain's rendering carries the leaf's words). The
consequence it does not draw is that **ONE ENGINE SENTENCE ANYWHERE IN A COMPOSITION CONDEMNS EVERY OTHER
STRAND OF IT.**

**P3 — AND IT IS NOT A LICENCE TO LEAK.** This is the half that makes P1 and P2 mean anything. A "fix" that
kept the appliance's warnings by *wrapping* instead of replacing puts the engine's sentence straight back on
the operator's channel — that is `G-EWS-a`'s mutant, already recorded and already RED, and `docs/00` §5
still says *"NOT IN AN ERROR MESSAGE."* **Both halves at once: the warning survives AND the engine's words do
not appear.** An arm that grades only the first is the mirror of the defect this unit was filed against.

**P4 — STRAND PROVENANCE IS A THIRD AXIS, AND WITHOUT IT §4(b)'s POSITION RULE OVER-REPORTS.**
**MEASURED by the builder at `258635cc`** against the product's own `speaksForTheEngine` and
`withheldEngineWords` (`TestP48bControls_ASeamedStrandCannotSpeakForTheEngine`, and it is a measurement, not
a reading):

```
speaksForTheEngine(engine)                       = true    (the instrument bites)
speaksForTheEngine(applianceWarning)             = false   (it discriminates)
speaksForTheEngine(Join(engine, warning))        = true    (P2 holds)
speaksForTheEngine(withheldEngineWords(engine))  = FALSE
speaksForTheEngine(Join(seamed, warning))        = FALSE
```

> ⭐⭐ **A STRAND RETURNED BY AN ALREADY-SEAMED CALLEE CAN NEVER CARRY THE ENGINE'S WORDS — THE SEAM REPLACED
> THEM AT THAT CALLEE'S OWN RETURN. A COMPOSITION ALL OF WHOSE STRANDS COME FROM SEAMED CALLEES IS
> POSITIONALLY EXPOSED AND DYNAMICALLY SILENT FOREVER.**

So POSITION decides whether the seam *runs after* a composition; it does not decide whether the seam can ever
**fire on** it. A composition is EXPOSED only if it is positionally exposed **AND at least one of its strands
is produced by an UNSEAMED call.** Both conditions are parse-decidable. ⚠️ The parser **must not key methods
by bare name**: the builder's own census could not resolve `Close` (`(*Store).Close` is seamed,
`(*SealedStore).Close` is not) or `InstallAnchorKey`, and **refused to guess** — that refusal is the correct
behaviour and an arm that merges them is `docs/04` #3 inside the instrument.

---

## §3 The constraints on the fix's shape

**§3.1 — DO NOT "GROW THE MESSAGE".** The same trap `24SPILL-P46` names for `engineImageSentences` and
`gates/sealed-exit-seam` §3.1 names for the classification list. The defect is not that the replacement says
too little; it is that it is applied to too much.

**§3.2 — DO NOT FIX IT BY MOVING THE SEAM LINE.** ⚠️ **This is the constraint most likely to be violated,
because it is the cheapest green.** Moving `sealed_open.go:148` above the recover's join at `:126` rescues
the unwinding report and leaves the other five exposed compositions exactly as they are — and would be graded
green by any arm that only re-tests the one warning the finding's row happens to name. The finding is a
**class**; a fix at one site is a hypothesis about it (this family's own headline law).

**§3.3 — AND THE FIX MUST NOT ROT `g-stg-r`.** `gates/zeroize-staging/mutants/g-stg-r-24cost-p1-as-it-shipped.sh`
is anchored inside `ReopenCorpus`'s recover block. It was rotted once by `43c5e069` and re-authored at `r84`.
**Whoever moves that region re-authors that mutant in the same commit** (`H-b85-5`), and `--verify-applies`
over `gates/zeroize-staging` is the check.

**§3.4 — WHATEVER THE FIX IS, THE EXPOSED-COMPOSITION COUNT IS THE THING THAT MUST GO TO ZERO**, not the
count at the one site the row names.

---

## §4 The sites, as they stand at `r84` — READ FROM SOURCE, and the reading is the reviewer's

Recorded so the next pass does not re-derive it, and marked for what it is: **a reading of the source, not a
measurement of a run.** Where a claim here is a reading, it says so.

**(a) The census** — eleven seam call sites in ten functions: `OpenSealed` (`sealed_open.go:389`),
`(*SealedStore).ReopenCorpus` (`:148`), `ReopenUnsealed` (`store.go:227`), `(*Store).Append` (`:435`),
`(*Store).Query` (`:582`), `(*Store).Retrieve` (`:711`), `(*Store).Close` (`:178`),
`(*Store).InstallAnchorKey` (`record_chain.go:102`), `(*Store).VerifyRecord` (`:691`),
`(*Store).corpusExtent` (`seal_corpus.go:269`, `:272`).

**(b) The order rule, which is decidable by parsing.** A seam registered as a **top-level `defer`** runs
LAST, so every composition in the body precedes it and is **EXPOSED**. A seam that is a **line inside** such a
defer splits it: what is composed ABOVE is exposed, what is composed BELOW is **PROTECTED**. That is exactly
the distinction the author of `43c5e069` drew by hand at `sealed_open.go:148` — the recover's join above
(exposed, and that is the finding), the shred's join below (protected, and that is why the finding is not
about the shred warning).

**(c) 🚨 MEASURED AND DEAD — THE REASONING HOLDS AND ITS PREMISE IS FALSE. `sealed_open.go:353` IS A
STRUCTURAL EXPOSURE WITH NO DEMONSTRATED TRIGGER.** *(Corrected at `r85`. As frozen at `r84` this paragraph
was titled "the sharpest instance in the package" and §5 nominated its route as the recommended manufacture;
both were premises, both are now measured false. The paragraph is kept, not deleted — its reasoning about
what would happen IF `closeErr` spoke is sound and is why the matrix exists.)*

**What the measurement says**, driven by the builder at `258635cc` over the whole damage class of an honest
mission (`TestP48bCloseStrand_DrivenOverTheWholeDamageClass`, 4.90 s) — a run, not a reading:

```
17 damageable leaf pages
  Open refused (no close to observe) : 0
  Close returned nil                 : 17
  Close returned non-nil             : 0
  ...and SPOKE FOR THE ENGINE        : 0
```

**Both halves fail at once, and the second is structural.** `closeErr := old.Close()` binds to
`(*Store).Close`, whose body ends `return withheldEngineWords(roleRecord, s.db.Close())` — **an already-seamed
callee**, so by P4 that strand could never have spoken for the engine even if it had been non-nil. This route
cannot reach the conjunction, and **an arm frozen over it would be permanently and silently vacuous** — which
is precisely what §7 exists to prevent, arriving through this contract's own recommendation (`H-b86-2`).

The paragraph as it was reasoned, retained:

`sealed_open.go:353`:

```go
return st, fmt.Errorf("knowledge: reopen: the swap COMMITTED and the new corpus is serving, but the "+
    "PRIOR working plaintext survived it at %q: %w", oldWork, errors.Join(closeErr, shredErr))
```

`closeErr := old.Close()` is **a sqlite close on the previous working image**. The seam at `:148` rides the
top-level defer, so it fires on this return too. If `closeErr` carries an engine sentence, then:

- the composed text speaks for the engine, so the seam replaces **the whole value**;
- the operator loses *"the PRIOR working plaintext survived it at `<path>`"* — mission plaintext readable in
  the clear, which is `24COST-P1`'s and `24ZERO-P3`'s own fact class;
- and what replaces it says **THIS APPLIANCE CANNOT READ WHAT THIS MISSION IS MADE OF**, which on this path
  is **FALSE**: `st` is non-nil, the swap committed, and the new corpus **is serving**.

⚠️ **A destroyed warning replaced by an assertion that is false on the path it fired on.** This is why the
unit's arms must be a matrix over warnings and not a re-test of the unwinding report.

✅ **THE `r84` TEXT ASKED FOR EXACTLY THIS AND GOT IT**: *"whether `old.Close()` returns an
`engineImageSentences` member over a damaged working image is UNMEASURED and is the first thing §5's arm must
establish. If it does not, the route is a structural exposure with no demonstrated trigger and the arm must
say so rather than assert it."* It does not. The arm says so here, and does not go there.

**(d) `H-b85-4` — the row's site list is short by four**, all at `OpenSealed` (`:465`, `:473`, `:488`,
`:536`), whose sibling strands are the teardown verdicts (`st.Close()`, `sdb.Scrub()`, `detachOnFailure()`) —
*"the plaintext survived the destruction"*, *"the scratch holding your mission's plaintext is still
mounted"*.

**(d′) ⭐⭐ AND THE FIFTH EXIT IS WHERE THE CONJUNCTION IS ACTUALLY REACHABLE — `sealed_open.go:536`.**
Promoted at `r85` from §4(d)'s list to this unit's **recommended manufacture**, on the builder's measurement
at `258635cc` (`TestP48bManufacture_TheFifthExitMatrix`, 35.61 s), driven twice with one variable:

```go
cerr := st.Close()            // seamed callee — silent by construction (P4)
serr := sdb.Scrub()           // "the plaintext survived the destruction" — an operator warning
scratchErr := detachOnFailure()
return nil, errors.Join(err, cerr, serr, scratchErr)
```

`err` is `checkSealedMission`'s and **it is the one UNSEAMED strand in this package's exposed compositions**,
which by P4 is why this exit and not `:353` can reach the conjunction.

```
                                       BENIGN            ENGINE
composition speaks for engine          false             true
top-level independent strands          2                 2
seam REPLACED the whole message        false             true
strands REACHING the operator          2 of 2            0 of 2
```

- **BENIGN** = `recordLossRefusal` (`24SPILL-P25`) — a long sentence of this appliance's with no engine word.
  ⚠️ **`H-b86-5`, paid for once: an uninvited index over `corpus_chunk` does NOT work as the benign fixture** —
  `takeCorpusInventoryCustody` REPAIRS it and returns nil, so the boot succeeds and the arm grades nothing.
  The fixture that refuses benignly at this exit is **one un-attested `record` row** (the triggers refuse
  UPDATE and DELETE and **do not refuse INSERT**).
- **ENGINE** = a two-byte write at offset 32771 of a leaf page ⇒ `… database disk image is malformed (11)`.
  ⚠️ **`H-b86-6`: 3 of 17 damaged pages boot CLEAN.** The arm must **SEARCH the damage class**, never pin a
  page number — a pinned page rots at the first fixture-schema change (`24SPILL-P47`'s own lesson).

**THE SECOND FAILURE IS MANUFACTURED WITHOUT A RACE**, and that is what makes this route gateable: `Scrub`
shreds `work.db` *and its sidecars*, and **a non-empty DIRECTORY cannot be unlinked**. A watcher plants a
directory at `work.db-journal`; the window opens when `work.db-wal` appears (sqlite is in WAL mode from `Open`
and never consults `-journal` again) and closes when the function returns — the whole of `checkSealedMission`,
~2 500 polls per boot, planted on every attempt.

⚠️ **THE QUALIFICATION THE ARM MUST CARRY, AND MUST NOT OVERCLAIM PAST.** At this exit `workPath` is always on
the RAM scratch and `detachOnFailure()` runs immediately after `Scrub`; in the builder's runs it **succeeded**
(`/Volumes` censused before and after, zero `sc-*` left). So the plaintext the destroyed warning names is torn
down by physics moments later. **The destroyed fact is still a destroyed fact** — this unit is about
independent facts being deleted, and the operator's report of what its own destruction did is one — **but an
arm written here must not say "the plaintext is still on the disk", because at this exit it is not.** The
`scratchErr` strand, which *would* carry that meaning, did not fire: `hdiutil detach -force` succeeds through
an open handle. **Unmeasured, and marked as such.**

**(e) What is NOT this finding.** `unopenableSealedMission` (`seal_image.go:556`) **replaces** rather than
wraps when the engine speaks, so its sentence carries no engine words and the seam is a no-op on it. The
claim `sealed_open.go:381-384` makes about it holds. **Read and confirmed at `r84`** — recorded because an
arm that assumed otherwise would report a destruction that is not there.

**(f) ⭐⭐ ADDED AT `r87` — THE SITE WHERE THIS UNIT'S PROPERTY AND THE EXAM'S OWN COVERAGE ARE THE SAME
QUESTION, AND WHERE A DESTRUCTION IS HELD OFF BY AN INNER SEAM THAT NOTHING CAN CERTIFY.**
`checkSealedCorpus` (`seal_corpus.go:439`), composed under `OpenSealed`'s defer (`sealed_open.go:389`).

**At HEAD this is NOT an instance, and the reason is the point.** Driven at `r87` through `G-RBK-d`'s corpus
arm — a run, not a reading — the boot's refusal is:

```
knowledge: sealed store ".../store.db": the corpus it carries could not be measured, so the attestation the
seal made about it cannot be checked against it, and "I could not establish it" is never "nothing was
changed" (24SPILL-P28): knowledge: THIS APPLIANCE CANNOT READ THE CORPUS IT WAS PROVISIONED WITH OUT OF
THIS MISSION'S DATABASE (24SPILL-P38). …
```

The composition carries no engine sentence — because `corpusExtent` seams its own two returns
(`seal_corpus.go:269`, `:272`) **before** the value is composed — so the outer seam is a no-op and every
warning survives. ⭐ **P4 READ IN THE OTHER DIRECTION: AN INNER SEAM DOES NOT ONLY SILENCE A STRAND, IT
PROTECTS EVERY WARNING COMPOSED ABOVE IT.** That is why `G-DW-b`'s provenance condition must classify this
composition PROTECTED and not exposed, and it is a second reason for the condition beyond `H-b86-3`'s.

**And here is what that costs the exam.** Take `corpusExtent` off the seam — one plausible tidy-up, since the
two callers above it both compose their own sentence — and the engine's words reach `OpenSealed`'s defer
inside the composition, the seam fires on the whole value, and the operator gets the `roleMission` blanket
instead: **no artefact path, no *"could not be measured / the attestation cannot be checked"*, no finding
number, and `THE CORPUS IT WAS PROVISIONED WITH` becomes `WHAT THIS MISSION IS MADE OF`.** That is this
unit's property, at a site `24SPILL-P48`'s row does not name.

🚨 **AND NO MUTANT CAN SEE IT.** `gates/seal-readback`'s `g-rbk-d-the-corpus-measurement-hands-over-the-
engines-words` was exactly that mutation, and it was **MEASURED VACUOUS** at HEAD and at `HEAD~1`
(`REPORT-record-fault-truth.md` §7; reproduced at `r87`, `--apply-all` reports `GREEN … the gate is
VACUOUS`) — the arm asks about the engine's words and the outer seam has already removed them. It was
**RETIRED at `e5de0322`**, and `REVIEW-r87` §3/§4 record what that cost.

> ⭐⭐ **A WHOLE-VALUE REPLACEMENT DOES NOT ONLY DESTROY THE OPERATOR'S WARNINGS. IT DESTROYS THE EXAM'S
> ABILITY TO GRADE ITS OWN DEFENCE IN DEPTH: AN INNER SEAM ENCLOSED BY ONE IS UNOBSERVABLE, SO NO MUTANT
> CERTIFIES IT, SO IT CAN BE DELETED IN A TIDY-UP AND NOTHING GOES RED ANYWHERE.**

**What this obliges, and it is a bound on the FIX rather than a new arm.** Whatever narrows the seam's domain
(§2 P2) must be checked against this site at acceptance: **does removing `corpusExtent`'s seam become
observable again?** ⚠️ **Do not assume it does.** The engine's words arrive here inside a `%w` chain, so a
narrowing that still withholds them from the rendering leaves the retired mutant exactly as dead as it is
today — in which case this contract must say so, in writing, rather than let a re-authored mutant fail
silently a third time. Either way the answer is a MEASUREMENT taken at `24SPILL-P48`'s mutant pass, and
`REVIEW-r87` §4 hands it forward.

**(g) ⭐⭐ ADDED AT `r88`, AND IT IS A RUN RATHER THAN A READING — THE SITE WHERE A FIX'S MOST LOAD-BEARING
DECISION IS *WHICH SIDE OF THE SEAM IT STANDS ON*, AND NOTHING IN THE TREE CAN TELL THE TWO SIDES APART.**
`(*Store).VerifyRecord` (`record_chain.go:898`) and `(*Store).Append` (`store.go:463`), `24REC-P11`'s two
exits, measured at `gates/record-fault-truth`'s acceptance.

**At HEAD this is NOT an instance, and — exactly as in (f) — the reason is the point.** `b88` placed
`attestationOutcome` on a **top-level `defer`**, so the third state's sentence is composed **around**
`withheldEngineWords` rather than inside it. `REPORT-record-fault-truth-24REC-P11.md` §8.3 named the move
that undoes it and could not write the mutant. **It was written and driven here**, one plausible tidy-up —
fold the defer into the expression and drop the named result, which is the single most-refactored-away idiom
in Go:

```go
-func (s *Store) VerifyRecord(ctx context.Context) (err error) {
-	defer func() { err = s.attestationOutcome(ctx, err) }()
-	return withheldEngineWords(roleRecord, s.verifyRecord(ctx))
+func (s *Store) VerifyRecord(ctx context.Context) error {
+	return withheldEngineWords(roleRecord, s.attestationOutcome(ctx, s.verifyRecord(ctx)))
 }
```

**WHAT IT COSTS THE OPERATOR — driven through `G-RFT-d2`, every table-leaf page of a 200-row image, two
bytes on each page header, no SQL:**

| | the sentence the operator reads on a graded page |
|---|---|
| HEAD | `THE RECORD COULD NOT BE READ, SO IT CANNOT BE ATTESTED (24REC-P11). This is NOT a finding that the trail was edited … THIS MISSION'S OWN STORED BYTES DID NOT COME BACK …` |
| moved | `knowledge: THIS APPLIANCE CANNOT READ THE RECORD OF WHAT IT HAS DONE OUT OF THIS MISSION'S DATABASE (24SPILL-P38)` — **and nothing else** |

The whole of `24REC-P11`'s classification is destroyed for the operator: no finding number, no *"this is NOT
a finding that the trail was edited"*, no *"an unreadable record is not an intact one"*. This unit's
property, at a site `24SPILL-P48`'s row does not name.

🚨 **AND FOUR UNITS STAY GREEN UNDER IT — MEASURED, NOT READ.** `gates/record-fault-truth` (all six arms),
`gates/engine-words-seam`, `gates/seal-readback` and `gates/L2.2`, driven under the move: `ok`, `ok`, `ok`,
`ok`. `G-RFT-d` cannot see it because `engineWordsWithheld.Unwrap` keeps the cause's chain reachable, so
`errors.Is(err, ErrRecordUnattested)` still holds and every cell still reads `PUB ✓` — **the classification
survives and only the WORDS die**, which is the one axis `record-fault-truth` deliberately does not grade
(its `CONTRACT.md` §2: the discriminator is a type, never prose).

> ⭐⭐ **(f) SAID AN INNER SEAM ENCLOSED BY A WHOLE-VALUE REPLACEMENT IS UNOBSERVABLE. THIS IS ITS DUAL AND IT
> IS WIDER: THE EXAM CANNOT DISTINGUISH A SENTENCE COMPOSED *ABOVE* THE SEAM FROM ONE COMPOSED *BELOW* IT,
> SO EVERY FIX IN THIS PACKAGE THAT DEPENDS ON THAT PLACEMENT IS HELD IN PLACE BY ITS AUTHOR'S CARE AND BY
> NOTHING ELSE.** `b88` got it right and said in its own commit message why; the next author has no such
> comment and no red to stop them.

**WHY THIS ROUTE MATTERS TO `G-DW-a`/`G-DW-b` BEYOND BEING ONE MORE SITE: ITS MANUFACTURE IS CHEAP AND
DETERMINISTIC.** §4(d′)'s fifth exit needs a watcher planting a directory at `work.db-journal`, ~2 500 polls
per boot, a window that opens and closes, and a damage class that must be SEARCHED because 3 of 17 pages
boot clean. This one needs a 200-row store, two bytes on a page header, and no race at all — and it reaches
the conjunction for the same reason (d′) does: **`attestationOutcome`'s sentence is an UNSEAMED strand.**
⚠️ It is therefore a candidate for the arm's *instrument-bites control* even if (d′) stays the headline
manufacture: an arm that cannot red over THIS is not measuring what it says it measures.

⚠️ **WHAT AN ARM HERE MUST NOT OVERCLAIM.** At HEAD the composition is not exposed, so this is a
**structural** exposure with a **demonstrated** trigger — the category §4(c) failed and (d′) passed. The
trigger is demonstrated only under the move above; an arm must therefore grade the PLACEMENT (is the
operator's independent fact reachable through the seam on a failure that carries engine words?) and must not
assert that HEAD destroys anything, because it does not.

---

## §5 The arms this unit requires — and the vacuity trap that decides their shape

🚨 **`H-b85-3`, and it is the whole difficulty: A GATE FROZEN OVER THE DAMAGE CLASS PASSES VACUOUSLY.**
`errors.Join(a, nil, nil)` returns a **single-strand** error, so a structurally exposed composition is
dynamically **degenerate** until a SECOND, INDEPENDENT thing goes wrong. The two-byte act every fixture in
this family owns produces exactly ONE failure. **MEASURED by the builder at `3dd60995`: 104 destructions
across seven exits and twenty-eight pages, and NOT ONE destroyed an independent fact** — every one was a `%w`
chain, i.e. the seam working as designed.

**Therefore:**

**G-DW-a — THE EFFECT ARM. A MATRIX OVER {WARNING} × {ENGINE, BENIGN}, PRINTED.** Drive a real exit twice,
differing in ONE variable: whether the error the exit composes speaks for the engine. Assert every operator
warning present in the BENIGN rendering is still present in the ENGINE rendering.

**THE RECOMMENDED MANUFACTURE IS `sealed_open.go:536` — §4(d′), with its recipe, its two named fixture traps
and its qualification.** *(Moved here at `r85` from §4(c)'s `:353` route, which is measured dead: `closeErr`
is nil on 17 of 17 damageable pages and comes from an already-seamed callee, so an arm frozen over it could
never reach its own precondition. `H-b86-2`.)* This is the only route the natural fixtures reach the
conjunction on, because `checkSealedMission`'s `err` is the package's one unseamed exposed strand (P4).

- **THE ARM MUST MANUFACTURE THE SECOND FAILURE AND ASSERT THAT IT DID.** If the conjunction was not
  reached, the arm **FAILS** — it graded nothing, and *nothing was destroyed over zero compositions* is
  `g-img-b`'s shape. This is not optional decoration; it is the only thing standing between this unit and a
  green that means nothing.
- **ANTI-VACUITY IN BOTH DIRECTIONS, ASSERTED BEFORE ANY READING**, using **the product's own**
  classification and never a restatement of it: the engine fixture's error must be confirmed to speak for
  the engine, and the benign control confirmed not to.
- **AND P3 IN THE SAME ARM:** the engine rendering must still contain no `engineImageSentences` member. A
  warning that survives inside a longer message with sqlite's words in it is `G-EWS-a`'s defect.

**G-DW-b — THE CLASS ARM. THE EXPOSED-COMPOSITION CENSUS, PARSED FROM THE PACKAGE.** Enumerate every seam
call site and every `errors.Join` in every seam-calling function; classify each by §4(b) **AND by P4**; the
exposed count must be **ZERO**.

- 🚨 **THE PROVENANCE CONDITION IS NOT OPTIONAL, AND WITHOUT IT THIS ARM DRIVES A FIX AT A DEAD SITE
  (`H-b86-3`).** As frozen at `r84` this arm graded POSITION alone, and `sealed_open.go:353` is positionally
  exposed and dynamically silent forever — so the census would have demanded a "fix" at a site where nothing
  can ever be destroyed. That is §5's own *"the gate driving the wrong fix"* hazard, one axis over from the
  one this arm already anticipates. **A composition counts as EXPOSED only if at least one strand's producing
  call is UNSEAMED**, and the parser must resolve methods by RECEIVER TYPE, never by bare name (P4).

- ⚠️ **THE DISCRIMINATOR IS MECHANICAL, NEVER TEXTUAL.** A `%w` chain is ONE event at rising altitude and
  replacing it is what the seam is FOR; an `errors.Join` composes **independent facts about different
  events**. They are told apart by the `Unwrap() []error` shape, and never by looking at words (`r79`: **a
  grep cannot tell code from prose**).
- ⚠️ **AND THIS ARM MUST NOT FALSE-RED A CORRECT FIX.** A fix that narrows the seam's DOMAIN (P2) leaves
  joins positionally before the seam and destroys nothing. A census that graded POSITION ALONE would report
  those as violations and would push the builder toward §3.2's cheapest green — **the gate driving the wrong
  fix.** The census must therefore be **conditioned on the seam still being a whole-value replacement**, and
  when it is not, it must say so and defer to `G-DW-a`.
- **ANTI-VACUITY: the classifier must be demonstrated on a synthetic source with one known-exposed and one
  known-protected composition, inside the arm**, so a census that classified everything one way fails
  itself. *Prove any check you write bites before you trust its green.*

**NEITHER ARM ALONE IS THE PROPERTY.** `G-DW-a` observes one manufactured conjunction — a **sample** in the
SITE axis. `G-DW-b` observes every site — a **class**, and no effect at all. `REVIEW-r82` P7 again: the
product of two sets needs both.

---

## §6 What this unit deliberately does NOT close

- **`24SPILL-P49`** — the replacement's CAUSE clause is written for `24SPILL-P38`'s domain (a live RAM
  scratch) and at `ReopenCorpus` it **excludes** `RULING-H1-SCOPE` (a)'s artefact route. Same seam, same
  function, different property: P48 is about what the replacement **destroys**, P49 about whether the
  replacement is **true**. Next in the reviewer's queue; not graded here.
- **`H-p114-1`** — whether `cmd/scd/main.go:516`'s unsealed reload is meant to accept an unattested corpus
  artefact. A question, not a finding.
- **`24SPILL-P50`** — `ReopenUnsealed` never closing `old`. Adjacent code, unrelated property.

---

## §7 Status at `r85` — **STILL NOT GATED, AND THE BLOCKER HAS CHANGED**

🚨 **CONTRACT ONLY. NO ARM IS AUTHORED. THE BUILDER MUST NOT TREAT THIS DIRECTORY AS BUILDABLE WORK**, and
the absence of a `g_dw_*_test.go` is the mechanical fact that says so — there is nothing here to run, so
there is no green to mistake for done.

**At `r84` the blocker was that `G-DW-a`'s manufacture was unmeasured. It is now measured, and the answer
moved the arm** (§4(c) dead, §4(d′) live). What remains is authoring work, not a question: both arms now have
a measured domain, a named fixture recipe, four paid-for traps and a qualification that bounds what they may
claim. **`24REC-P10` (HIGH) took `r85` ahead of it on grade** — `gates/record-fault-truth` — and this unit is
next in the reviewer's queue.

⚠️ **Whoever authors `G-DW-a` reads §4(d′) FIRST.** Two of its four warnings are traps that look like they
work (`H-b86-5`) and one is a page number that must not be pinned (`H-b86-6`).

---

## §8 Change log

1. **2026-08-11, `r84`** — created. Property, both axes, the fix-shape constraints and the arm designs frozen
   before the fix exists. §4(c) added: the `sealed_open.go:353` success-path route, found by reading during
   this authoring and **not named by `24SPILL-P48`'s row** — the row should be read as short by it. §4(e)
   records `unopenableSealedMission` as confirmed NOT an instance. §7 records the unit as un-gated and why.
2. **2026-08-11, `r85`** — amended on the builder's dry-pass measurements at `258635cc`
   (`REPORT-frontier-dry-builder-258635cc.md` §7, holes `H-b86-2/3/5/6`), which this contract's own §4(c)
   asked for by name. **No arm existed to be weakened; the amendments make the un-authored arms harder, not
   easier.** Four changes: **P4** added (strand provenance, measured); **§4(c)** re-marked MEASURED AND DEAD
   with its reasoning retained and its premise replaced; **§4(d′)** added and nominated in §5 as the
   recommended manufacture, carrying the recipe, the two fixture traps and the scratch-detach qualification;
   **`G-DW-b`** conditioned on provenance so it cannot demand a fix at a dynamically-silent site. §4(a)'s
   "eleven sites in ten functions" and the builder's parsed "ten functions call the seam" **agree** —
   `(*Store).corpusExtent` makes two calls — recorded so the next reader does not read a discrepancy into it.
   ⚠️ **The reviewer authored §4(c)'s dead route at `r84` and nominated it. That was the reviewer's error**,
   caught by the builder driving it rather than reading it, which is the whole reason §4 marks its readings
   as readings.
3. **2026-08-11, `r87`** — **§4(f) added**, on a measurement taken while repairing a vacuous mutant in
   another unit: `checkSealedCorpus` under `OpenSealed`'s defer is a warning-destruction site held off ONLY
   by `corpusExtent`'s inner seam, and the mutant that would have certified that inner seam is
   **unobservable because of the very blanket replacement this unit is filed against** (retired at
   `e5de0322`; `REVIEW-r87` §3/§4). Two consequences for the un-authored arms, both of which make them
   harder: **`G-DW-b` must classify this composition PROTECTED** (a second, independent reason for the
   provenance condition), and **`24SPILL-P48`'s acceptance owes a measurement** — whether a narrowed domain
   makes the inner seam observable again — rather than an assumption that it does. **No arm exists to have
   been weakened.** Nothing in §2, §3, §5 or §7 changed; §4(d′) is still the recommended manufacture.
4. **2026-08-11, `r88`** — **§4(g) added**, and unlike (c) it is **a run, not a reading**. Measured at
   `gates/record-fault-truth`'s acceptance pass, on the move
   `REPORT-record-fault-truth-24REC-P11.md` §8.3 named and could not write a mutant for: putting
   `24REC-P11`'s `attestationOutcome` INSIDE `withheldEngineWords` destroys the whole of the third state's
   operator sentence on every malformed-image page, and **`gates/record-fault-truth`, `gates/engine-words-
   seam`, `gates/seal-readback` and `gates/L2.2` all stay green** — driven, four `ok`s. It is §4(f)'s law in
   its dual and wider form: **the exam cannot tell a sentence composed ABOVE the seam from one composed
   BELOW it.** Two consequences for the un-authored arms, both of which make them harder: the site joins the
   domain, and its manufacture — 200 rows, two bytes on a page header, **no race** — is nominated as
   `G-DW-a`'s *instrument-bites control*, because an arm that cannot red over this one is not measuring
   placement at all. **No arm exists to have been weakened**; §2, §3, §5, §7 unchanged and §4(d′) remains
   the headline manufacture.
