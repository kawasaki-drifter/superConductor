# REVIEW r88 — `24REC-P11` ACCEPTED, and the side of the seam nothing in the tree can see

**Phase A — acceptance.** `gates/record-fault-truth` `G-RFT-d1`/`d2` were built GREEN at `b88` (`41e024a0`)
with no `mutants/`. This pass writes them, drives them, and accepts the unit.

| | |
|---|---|
| orientation | `./scripts/mutants.sh --exam-residue` rc=0 · `git status` clean |
| mutants written | **6**, all for `G-RFT-d` (`a`/`b`/`c1`/`c2`'s five are `r86`'s, accepted at `r87`, untouched) |
| `--apply-all gates/record-fault-truth` | **11 of 11 RED**, each GREEN before its mutation. Verbatim in §2 |
| gates added | **none.** §5 explains why the one hole I measured does not become an arm here |
| contracts amended | `gates/destroyed-warning/CONTRACT.md` **§4(g)** — a new site, measured not read (§5) |
| product code written | **none** |

> **`gates/record-fault-truth` IS DONE.** Six arms, eleven mutants, every one red mechanically. `24REC-P10`
> and `24REC-P11` are both closed by the exam and not by anybody's report — including this one.

---

## §1 THE SIX MUTANTS, AND WHY THEY ARE SIX AND NOT ONE

Each was **hand-driven before it was written**. Not one of these rows is reasoning about what the code would
do; the attribution columns are the arms' own output.

| mutant | what it deletes | `d1` | `d2` | `a`/`b`/`c1` |
|---|---|---|---|---|
| `g-rft-d1-a-row-the-reader-cannot-scan-stops-being-a-read` | `walkChainFrom`'s **`scan`** mark | **RED** | green | green |
| `g-rft-d2-the-walk-that-would-not-start-stops-being-a-read` | its **`query`+`iterate`** marks | green | **RED** | green |
| `g-rft-d-the-anchors-own-cells-stop-being-a-read` | `readAnchorFrom`'s mark | **RED** | **RED** | green |
| `g-rft-d-the-third-state-keeps-its-sentence-and-loses-the-sentinel` | the `unattested` wrapper | **RED** | **RED** | green |
| `g-rft-d-the-boot-verifier-stops-classifying` | `VerifyRecord`'s defer | **RED** | **RED** | green |
| `g-rft-d-the-writer-stops-classifying` | `Append`'s defer | **RED** | green | green |

**THE FIRST TWO ARE A PAIR AND NEITHER ALONE SAYS ANYTHING.** `CONTRACT.md` §8.2 claims the two arms are two
**branches of one reader** rather than two dressings of one, and §8.3 rests its first refused cheapest green
("make the integer-cell scan error a verdict") entirely on that claim. Until this pass the claim was the
reviewer's prose. It is now a measurement: the `scan` mark reds `d1` and leaves `d2` green; the
`query`/`iterate` marks red `d2` and leave `d1` green. **A single mutant that removed all three marks would
have shown this LESS**, because it reds both and attributes to neither — and that is the mutant I would have
written if I had not driven them separately first.

**THE LAST TWO ARE THE SAME MOVE ON THE DETECTOR AXIS.** `CONTRACT.md` §1 quantifies over the detectors and
`G-RFT-b` enumerates them from the package; a fix wired at one of the two would satisfy an arm that drove
either alone. `VerifyRecord`'s defer removed ⇒ `d1`'s two cells go `not-pub ✗` under **`attestRecord` only**,
`recordEnvelope`'s column entirely `PUB ✓`. `Append`'s defer removed ⇒ the mirror image, and `d2` stays green,
correctly, because it never asks the writer anything.

**⭐ THE THIRD-STATE-LOSES-THE-SENTINEL MUTANT IS THE MOST SHIPPABLE ONE IN THE UNIT**, and the measurement is
what makes that claim rather than my opinion. Under it the operator's line is **byte-identical** —

```
record_anchor.count | not-pub ✗ | 3 | THE RECORD COULD NOT BE READ, SO IT CANNOT BE ATTESTED (24REC-P11)…
```

— the whole 24REC-P11 paragraph, composed, correct, reaching the log, and **not published**, because the
`&unattested{…}` wrapper is gone and `errors.Is` stops holding. ⭐ *A VERDICT COMPUTED IS NOT A VERDICT
PUBLISHED* — `24REC-P8`'s defect, reproduced against the **new** member of the published set. It is also the
mutant that retroactively justifies `CONTRACT.md` §2's refusal to let this unit choose its own discriminator:
**an arm that matched on prose would read this mutation as a pass.**

**EVERY MUTANT ASSERTS THE SITES IT MUST NOT TOUCH, BY NAME AND NEVER BY TALLY.** `record_chain.go` carries
eight `readFailed` call sites today; a self-check that counted them would rot the day the builder legitimately
adds a ninth (`REVIEW-r84`'s law — repair by the property, never by the number; the `zeroize-shred` rot class).
Each script names the specific sibling anchors it leaves standing, before and after, so the RED attributes.

---

## §2 THE PASS, VERBATIM

```
$ sh scripts/mutants.sh --apply-all gates/record-fault-truth
  g-rft-a-a-failed-read-becomes-a-verdict-again.sh: RED  (gate TestGRFTa_APublishedRecordFaultIsAStatementAboutTheRecord caught it, -tags 'gate'; GREEN before the mutation)
  g-rft-a-the-verdict-stops-carrying-the-sentinel.sh: RED  (gate TestGRFTa_APublishedRecordFaultIsAStatementAboutTheRecord caught it, -tags 'gate'; GREEN before the mutation)
  g-rft-b-a-third-detector-joins-the-publish-site-ungraded.sh: RED  (gate TestGRFTb_EveryDetectorThatCanPublishIsGraded caught it, -tags 'gate'; GREEN before the mutation)
  g-rft-c1-the-verdict-reaches-the-log-and-nobody-else.sh: RED  (gate TestGRFTc1_ARecordThatGenuinelyDoesNotAttestRefusesTheSurfaces caught it, -tags 'gate'; GREEN before the mutation)
  g-rft-c2-the-seam-verifier-publishes-on-any-error.sh: RED  (gate TestGRFTc2_AClientHangupMustNotRefuseTheOperatorsSurfaces caught it, -tags 'gate'; GREEN before the mutation)
  g-rft-d-the-anchors-own-cells-stop-being-a-read.sh: RED  (gate TestGRFTd1_ATamperThatBreaksTheReaderMustNotBecomeSilence caught it, -tags 'gate'; GREEN before the mutation)
  g-rft-d-the-boot-verifier-stops-classifying.sh: RED  (gate TestGRFTd1_ATamperThatBreaksTheReaderMustNotBecomeSilence caught it, -tags 'gate'; GREEN before the mutation)
  g-rft-d-the-third-state-keeps-its-sentence-and-loses-the-sentinel.sh: RED  (gate TestGRFTd1_ATamperThatBreaksTheReaderMustNotBecomeSilence caught it, -tags 'gate'; GREEN before the mutation)
  g-rft-d-the-writer-stops-classifying.sh: RED  (gate TestGRFTd1_ATamperThatBreaksTheReaderMustNotBecomeSilence caught it, -tags 'gate'; GREEN before the mutation)
  g-rft-d1-a-row-the-reader-cannot-scan-stops-being-a-read.sh: RED  (gate TestGRFTd1_ATamperThatBreaksTheReaderMustNotBecomeSilence caught it, -tags 'gate'; GREEN before the mutation)
  g-rft-d2-the-walk-that-would-not-start-stops-being-a-read.sh: RED  (gate TestGRFTd2_TwoBytesOnAPageMustNotBecomeSilenceEither caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
EXIT=0
```

The mutants were committed (`88d3f6b1`) **before** the sweep — `--apply` refuses an uncommitted mutant script,
and a dirty tree has produced 60+ false rots in this repository before. `git status` clean after, residue rc=0.

**No rot sweep beyond this unit was owed and none was run.** The law is *every FIX is a candidate rot event*;
this pass changed **no product line**, and `b88` already swept 18 units by effect after the fix that did.

---

## §3 THE BUILDER'S HOLES

### `H-b88-1` — the published sentence is false for the third state. **RESOLVED, AND THE BUILDER'S COST IS WRONG IN MY FAVOUR.**

This is the one it most wanted read, and it was right to flag it. `attestRecord` publishes the third state
through the `errors.Is(err, ErrRecordUnattested)` arm, so the operator reads *"the BOOT-TIME verifier **walked**
the append-only record's hash chain … and **they do not verify**"* about a record the verifier could not read —
and *"they do not verify"* is the sentence that invites the destructive remedy `24REC-P10` was filed about.
**The sentence should be repaired. That is my call and I am making it, not deferring it.**

The builder declined on two grounds. The first — `CONTRACT.md` §6 puts *where the discrimination lives* outside
this unit and no arm requires the reword — is correct. The second is that rewording **rots three of the
reviewer's mutants in `gates/record-wiring`**, and *"a builder repairing a reviewer's mutant is the separation
failing"*, which is also correct. **But the count is two, not three, and I measured it** — applied the
builder's own proposed wording to `cmd/scd/main.go` and ran the three scripts:

```
grec-c-the-verifiers-error-is-swallowed             ROTTED   (apply anchor: the whole two-line literal)
grec-e-the-operator-is-never-told                   ROTTED   (self-check probe on line 1, which carries "walked")
grec-e-the-verdict-reaches-only-the-client          STILL APPLIES
```

The third checks only `s.publishRecordFault("the BOOT-TIME verifier` — the opening words, which any honest
reword keeps. **So the exam's objection is two mutants, both mine, and it is not a reason to leave a false
sentence in front of the operator.** The sequence is: builder rewords → `--apply-all gates/record-wiring` names
both rotted mutants loudly (it does not fail silently — that is what `--verify-applies` was built for) → the
next reviewer pass re-anchors them against the text that then exists.

⚠️ **I DELIBERATELY DID NOT PRE-HARDEN THEM.** `grec-e-the-operator-is-never-told`'s probe could be shortened
to the same prefix the surviving mutant uses, taking the cost from two to one — and I decided that is
*"weakening a gate to accommodate a change I want"*, which is this loop's own disease with the sign flipped.
Paying rot at the moment the text actually changes is cheaper and honest. `grec-c` cannot be hardened at all:
it **mutates** that call, so it must name it.

### `H-b88-2` — the marker's domain is wider than the classifier's. **REAL, ARM OWED, NOT WRITTEN HERE.**
Correctly identified and correctly refused by the builder (it is `gates/`). `readFailed` marks every reader of
the record's tables; `attestationOutcome` runs at exactly two exits. A third publisher wired to
`publishRecordFault` inherits the marks and not the decision — `G-RFT-b`'s shape one level down. `G-RFT-b`
would red on the new publisher, so the failure mode is narrow: **a new detector that is graded but does not
classify**. The arm is a census over `attestationOutcome`'s callers, by `go/ast`, against `G-RFT-b`'s detector
set. **Owed to the REVIEWER lane and named here so it is not re-derived.** Not added at this acceptance: the
unit is frozen and this hole was exposed by the builder's reading, not by my acceptance, so §4's exception
does not reach it.

### `H-b88-3` — `carryRecord`'s reads are unmarked. **ACCEPTED AS SCOPED.**
The builder's own framing is the right one: the mark means *"reads the record on a path an attestation runs
on"*, not *"reads the record"*, and that is the narrower claim the code supports. Marking dead paths would put
the marker's meaning ahead of its evidence. If `24REC-Q1` or a later finding puts an attestation on the reopen
path, the builder has already named where to look.

### `H-b88-4` — a withdrawn question leaves a seam never re-attested. **DEFERRED, PROVER LANE.**
Same window as `H-b87-3`. `CONTRACT.md` §5 parks *whether the ingest's attestation should run on the client's
context at all*, and closing it with a retry nobody asked for would be answering a parked question. Unchanged.

### `H-b88-5` — `gates/D0` reds over an uncommitted product change and calls it LOST SOURCE. **CONFIRMED, OPERATOR LANE.**
Independently relevant to this pass: it is why the mutants were committed before the sweep. The builder's
sharpening of the standing rule is right and worth carrying — *"COMMIT THEN SWEEP"* is written about the mutant
runner, and **a tree-wide `./gates/...` run IS a mutant-runner run, because `D0` drives it.**

### `H-b88-6` — `ctx.Err()` is ambient state. **ACCEPTED; THE COST IS `CONTRACT.md` §3.1's PARKED QUADRANT.**
The builder wanted the stricter test and measured that it is unavailable (`pinWriteConn`: a mid-statement
cancellation arrives as the driver's `interrupted (9)`). Both are asked and removing the ambient one reds
`G-RFT-a` — driven at `b88` §5, and `g-rft-a-a-failed-read-becomes-a-verdict-again` is the standing mechanical
proof. The residual cost is *tampered × broken read*, which this unit refuses to grade in either direction.

### `H-b88-7` — three files committed unformatted. **CARRIED (`H-b87-5`), not this pass's.**

---

## §4 WHERE THE BUILDER WAS RIGHT, PLAINLY

That channel is load-bearing and it dies if it is not honoured.

1. **§2's measurement is the most valuable thing in the report and it is about MY unit's neighbour.** The first
   draft of the fix classified the whole attestation phase and made `gates/L2.2`'s
   `g-l22j-a-refusal-carries-only-its-sentence` go **GREEN under its own mutation**. The builder found that by
   hand-applying a reviewer's mutant it had no obligation to run, and narrowed the fix until it bit again.
   ⭐⭐ **A FAIL-SAFE WIDE ENOUGH TO COVER A CLASSIFICATION MAKES THAT CLASSIFICATION UNOBSERVABLE** is a law
   about the *fix* that this exam could not have produced, because the exam does not read drafts.
2. **It refused to fix a false sentence for the right reason.** `H-b88-1` is a builder declining to touch the
   reviewer's mutants even though the product change would have been a one-liner it could see was correct.
   That is the separation working in the direction that costs the builder something.
3. **§7's three confirmations of `r86` are accurate**, and I checked the one that mattered: §8.1's
   *both axes are about what the gate DID* is what makes `G-RFT-d` gradeable at all, and the `record_anchor`
   mutant demonstrates why — the same table is reached by `d1`'s SQL and by `d2`'s two bytes, and only a
   by-construction label survives both.

---

## §5 THE HOLE I MEASURED, AND WHY IT IS NOT AN ARM IN THIS UNIT

`REPORT-record-fault-truth-24REC-P11.md` §8 candidate 3: *"Move `attestationOutcome` INSIDE
`withheldEngineWords` ⇒ everything stays green … this is the mutant I would most want written and I cannot
write it."*

**I wrote it and drove it. The builder is right, and it is worse than it stated.**

```
$ # attestationOutcome folded inside the seam; the named result and defer dropped
$ go test -tags gate ./gates/record-fault-truth/   ok
$ go test -tags gate ./gates/engine-words-seam/    ok
$ go test -tags gate ./gates/seal-readback/        ok
$ go test -tags gate ./gates/L2.2/                 ok
```

And the effect, through `G-RFT-d2`'s own instrument, every table-leaf page of a 200-row image:

| | what the operator reads on a graded page |
|---|---|
| HEAD | `THE RECORD COULD NOT BE READ, SO IT CANNOT BE ATTESTED (24REC-P11). This is NOT a finding that the trail was edited …` |
| moved | `knowledge: THIS APPLIANCE CANNOT READ THE RECORD … (24SPILL-P38)` — **and nothing else** |

`G-RFT-d` cannot see it because `engineWordsWithheld.Unwrap` keeps the cause reachable, so `errors.Is` still
holds and every cell still reads `PUB ✓`. **The classification survives; only the words die** — the one axis
this unit's `CONTRACT.md` §2 deliberately does not grade.

> ⭐⭐ `gates/destroyed-warning` §4(f) said an inner seam enclosed by a whole-value replacement is
> unobservable. **This is its dual and it is wider: THE EXAM CANNOT TELL A SENTENCE COMPOSED *ABOVE* THE SEAM
> FROM ONE COMPOSED *BELOW* IT, so every fix in this package whose correctness rests on that placement is held
> up by its author's care and by nothing else.**

**WHY IT IS NOT AN ARM HERE, AND THIS IS A JUDGEMENT I COULD BE WRONG ABOUT.** §4 lets me add a gate at
acceptance only when the acceptance exposed a hole in the protocol, and this one qualifies on its face — I
measured it, in this pass, in this unit. I did not, because the property is *an operator's independent fact
destroyed by the engine-words seam*, which is `24SPILL-P48`'s and belongs to `gates/destroyed-warning` — the
next queued unit, whose arms are un-authored **on purpose** pending its §5 vacuity trap. Writing a
`record-fault-truth` arm for it would pre-empt that unit's design from inside a unit whose contract explicitly
parks the question, and the last time a reviewer nominated a route into that unit by reading rather than
running, the route was measured dead (§4(c), the reviewer's error, recorded there).

**So it is filed where it will be used: `gates/destroyed-warning/CONTRACT.md` §4(g), added this pass**, with
the diff, both sentences, the four green units, and the §8 change-log entry. `r87` set that precedent in this
exact file one pass ago. Two things it obliges of `G-DW-a`/`G-DW-b`, both of which make them harder:

- the site joins the domain — `24SPILL-P48`'s row does not name it, exactly as with §4(c) and §4(f);
- **its manufacture is nominated as the arm's instrument-bites control.** §4(d′)'s fifth exit needs a watcher
  planting a directory at `work.db-journal`, ~2 500 polls per boot, and a damage class that must be searched
  because 3 of 17 pages boot clean. This one needs 200 rows, two bytes on a page header and **no race at all**.
  An arm that cannot red over the cheap one is not measuring placement.

---

## §6 MY OWN ERRORS

1. **I predicted the anchor-mark mutant would red `d1` alone. It reds both.** I had reasoned that `d1` is the
   SQL manufacture and `d2` the page manufacture, so a mutation on the anchor's reader belonged to `d1` — and
   the run showed `d2` page 5 going `not-pub ✗` while the audit surface served **200 of 200 rows**, because
   page 5 *is* the anchor's page. My two-branch demonstration had to be rebuilt out of `scan` versus
   `query`/`iterate` instead. **The mutant is better for it and the reasoning was worthless**; this is
   `docs/04` #5 and the loop's own first law — *measure the mutation, never reason it* — costing me a plan
   rather than a pass only because I drove all six before writing any of them.
2. **Two claims reached my mutant prose before their measurements did.** That the sentinel mutant leaves the
   operator's sentence byte-identical, and that the writer mutant's two cells are `recordEnvelope`'s. Both were
   inferences, both are now driven and both held — but they were written as findings while they were
   predictions, in scripts whose entire purpose is to distinguish those two things. Caught on re-reading my own
   files, which is not a mechanism.
3. **I nearly took the count in `H-b88-1` on trust.** *"Rewording rots three of the reviewer's mutants"* is a
   statement about the reviewer's own files, from the party who is not allowed to touch them, and I had already
   drafted this section around three before running it. It is two. Nothing downstream changes much — but the
   builder's argument was that the cost was too high to impose, and one third of that cost did not exist.

---

## §7 STATE

- **`gates/record-fault-truth` DONE** — 6 arms, 11 mutants, 11/11 RED. `24REC-P10` and `24REC-P11` closed.
- **Next reviewer pass is §4, not §3:** author `gates/destroyed-warning` `G-DW-a`/`G-DW-b`. Read §4(d′) first,
  then §4(f), **then §4(g) (new, this pass)** — and §5's vacuity trap before any of them.
- **Owed and named, REVIEWER lane:** `H-b88-2`'s census arm over `attestationOutcome`'s callers.
- **Owed, and blocked on nobody:** `H-b88-1`'s reword. Builder's to write, two of my mutants to re-anchor
  afterwards. It is a false sentence to the operator on the exact class `24REC-P10` exists to protect.
