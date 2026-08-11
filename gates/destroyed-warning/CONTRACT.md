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

**(c) ⭐ THE SHARPEST INSTANCE IN THE PACKAGE IS NOT THE ONE THE FINDING'S ROW NAMES, AND IT IS ON THE
SUCCESS PATH.** `sealed_open.go:353`:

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

⚠️ **STATED AS WHAT IT IS: this is a reading of `sealed_open.go:342-355`, not a driven run.** Whether
`old.Close()` returns an `engineImageSentences` member over a damaged working image is **UNMEASURED** and is
the first thing §5's arm must establish. If it does not, the route is a structural exposure with no
demonstrated trigger and the arm must say so rather than assert it.

**(d) `H-b85-4` — the row's site list is short by four**, all at `OpenSealed` (`:465`, `:473`, `:488`,
`:536`), whose sibling strands are the teardown verdicts (`st.Close()`, `sdb.Scrub()`, `detachOnFailure()`) —
*"the plaintext survived the destruction"*, *"the scratch holding your mission's plaintext is still
mounted"*.

**(e) What is NOT this finding.** `unopenableSealedMission` (`seal_image.go:556`) **replaces** rather than
wraps when the engine speaks, so its sentence carries no engine words and the seam is a no-op on it. The
claim `sealed_open.go:381-384` makes about it holds. **Read and confirmed at `r84`** — recorded because an
arm that assumed otherwise would report a destruction that is not there.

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
warning present in the BENIGN rendering is still present in the ENGINE rendering. The `:353` route of §4(c)
is the recommended manufacture, because both strands are externally forceable — a read-only scratch dir for
`shredErr` (benign, no engine words) and a damaged working image for `closeErr` (engine words).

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
call site and every `errors.Join` in every seam-calling function; classify each by §4(b); the exposed count
must be **ZERO**.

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

## §7 Status at `r84` — **THIS UNIT IS NOT YET GATED**

🚨 **CONTRACT ONLY. NO ARM IS AUTHORED. THE BUILDER MUST NOT TREAT THIS DIRECTORY AS BUILDABLE WORK**, and
the absence of a `g_dw_*_test.go` is the mechanical fact that says so — there is nothing here to run, so
there is no green to mistake for done.

The reviewer's reason, recorded rather than dressed up: `G-DW-a`'s manufacture is **unmeasured** (§4(c)), and
an arm whose fixture cannot reach its own precondition is **permanently and silently vacuous** — the exact
failure this unit was filed to describe. Authoring it against an unverified trigger would be the reviewer
committing the defect it is grading. **The next reviewer pass's first work is to drive §4(c)'s manufacture
and then author both arms.**

---

## §8 Change log

1. **2026-08-11, `r84`** — created. Property, both axes, the fix-shape constraints and the arm designs frozen
   before the fix exists. §4(c) added: the `sealed_open.go:353` success-path route, found by reading during
   this authoring and **not named by `24SPILL-P48`'s row** — the row should be read as short by it. §4(e)
   records `unopenableSealedMission` as confirmed NOT an instance. §7 records the unit as un-gated and why.
