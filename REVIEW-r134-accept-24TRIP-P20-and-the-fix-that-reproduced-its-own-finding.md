# REVIEW r134 — `24TRIP-P20` / `G-CIT` ACCEPTED, 12/12 by run, and the fix that reproduced its own finding

**HEAD at start:** `6608c17b` (prover out-of-loop, round 4). **Landed:** `46f1702d` (gates) + this file.
**Phase:** `PROMPT-REVIEW` §2 case **A** — `gates/citation-routing` green, `gates/citation-routing/mutants/`
empty. This is the mutant pass.

---

## 0. THE HEADLINE, BECAUSE IT IS NOT THE ACCEPTANCE

**`G-CIT` is ACCEPTED: 12 recorded mutants, 12 RED, each GREEN before its mutation.**

**AND THE SAME COMMIT LEFT `gates/D0` RED IN THE EXACT SHAPE OF THE FINDING IT FIXED.** `G0.7` — *no
hand-printed line in the tripwire's executed block may claim `green`* — reds on the builder's own census
abort text:

```
echo "  CANNOT ANSWER (exit 2) — the census could not observe; a summary it cannot make is not green."
```

Bisected, by run: `d70e73d3` (r133, before the build) → **0 occurrences**; `19bf8fa3` (the landing) → **1**.
The sentence is a *negation* in a help text, so this is a **false positive of `G0.7`** — and `G0.7` is a
frozen gate, so it is red all the same.

**The second effect is the one that matters.** All **eight** `g07-*` mutants now report `INCONCLUSIVE`
(*"the gate was already failing on the UNMUTATED tree; this mutant certifies nothing"*), so **`G0.7` is an
uncertified gate**, and **`G0.3c` — the meta-gate whose whole job is *every recorded mutant makes its gate
RED* — is red carrying it.** One echo line, three effects.

That is `24TRIP-P20`'s own ledger row, verbatim, one artefact over:

> ⭐ **AND THE RED DISARMS THE MACHINERY THAT WOULD CERTIFY IT** … *"`G0.9` is now an uncertified gate and
> the meta-gate whose job is 'every recorded mutant makes its gate RED' is red carrying it. One un-filed id,
> three effects."*

**`just tripwire` is GREEN over it, exit 0** — `G0.7` is not in the tripwire's own observed subset — which
is why nothing stopped three commits landing on it, again. **Remedy is the builder's** (the justfile is the
builder's file; I may not edit it) **and it is a rewording, not a design change:** drop the token `green`
from that line — *"a summary it cannot make is not a pass"* — then re-run `--apply-all gates/D0` so the
eight `g07` mutants certify again. Recorded in `gates/citation-routing/CONTRACT.md` §7.

---

## 1. GATES ADDED

**`G-CIT-i` — THE EXEMPTION PATH.** One arm, three subtests, added at ACCEPTANCE. This is a frozen-gate
edit under `PROMPT-REVIEW` §4 and it is recorded in the contract's change log with its reason. **It is
weaker evidence than the eight arms above it** — those were authored against no implementation and this one
was written after reading `scripts/citations.sh`. Saying so is the point of recording it.

**Why it is legitimate anyway.** The acceptance exposed a hole in the contract, not in the code. §3 freezes
a **five-class** verdict and the census ships a **sixth path**: an exemption read out of
`gates/D0/g09_finding_routing_test.go`. The builder declared it (Deviation 1 / HOLE 1) rather than leaving
it to be found. **The hole is that nothing observed it** — all eight frozen arms drive a constructed tree
with **no `gates/D0/` in it**, so the exemption set is EMPTY in every one of them, and a parse of arbitrary
width would have left all eight green. `docs/03` §3: *ask of every gate what a defect it cannot see looks
like, then gate that.*

| subtest | observes |
|---|---|
| *an id the exam control declares is exempt, and the census says so* | the hatch is READ from the control **and the exempted id is NAMED in the output** — an exemption nobody sees is the thing this unit was filed about |
| *an id the control merely MENTIONS is not exempt* | **presence anywhere in a file is not a declaration** — `24LEDGER-P1`'s law, applied to a file whose entire subject is discussing ids |
| *past the control's own ceiling the census refuses to answer* | exit **2**, no summary — refusing is loud; guessing leniently is silent and is how an exemption list becomes permanent |

**The property is frozen, not the implementation's shape.** Each subtest is redded by exactly one mutant and
by no other — measured, per subtest, below.

**Two §3 corrections landed with it, neither of which changes a single arm:** `missing id` struck from the
`MALFORMED` cases (builder HOLE 2, argued in §5 below), and the four summary counts **defined** (builder
HOLE 3). Both are corrections to text I froze wrong. Change log carries both.

---

## 2. THE MUTANT PASS — `--apply-all`, verbatim

Twelve recorded mutants in `gates/citation-routing/mutants/`. Contract §5 owes six; four of them are owed in
**both directions or both halves**, which is nine, and `G-CIT-i` adds three.

```
$ sh scripts/mutants.sh --apply-all gates/citation-routing ; echo $?
mutant applied: a declared id that has a ledger row is treated as resolving, by number alone
  gcit-c-a-declared-id-with-a-row-simply-resolves.sh: RED  (gate TestGCITc_ADeclaredIdAndARowMayNotCoexist caught it, -tags 'gate'; GREEN before the mutation)
mutant applied: a bare PROSPECTIVE marker naming an id declares — no separator, no subject, no words
  gcit-d-any-marker-with-an-id-declares.sh: RED  (gate TestGCITd_TheSubjectFloorIsRealInBothDirections caught it, -tags 'gate'; GREEN before the mutation)
mutant applied: a declaration licenses every citation of its id anywhere in the same file
  gcit-e-the-declaration-licenses-the-whole-file.sh: RED  (gate TestGCITe_ADeclarationCoversItsSiteAndNotTheFile caught it, -tags 'gate'; GREEN before the mutation)
mutant applied: a census that finds no citations at all reports violations=0 and exits 0
  gcit-f-the-cited-id-floor-is-dropped.sh: RED  (gate TestGCITf_TheCensusRefusesToAnswerOverAnEmptyWindow caught it, -tags 'gate'; GREEN before the mutation)
mutant applied: a census whose row parser reads almost nothing answers anyway
  gcit-f-the-ledger-row-floor-is-dropped.sh: RED  (gate TestGCITf_TheCensusRefusesToAnswerOverAnEmptyWindow caught it, -tags 'gate'; GREEN before the mutation)
mutant applied: only an em dash separates, so a hyphen or en dash declaration is MALFORMED
  gcit-g-only-the-em-dash-separates.sh: RED  (gate TestGCITg_TheFormIsReadInEverySpellingAndNoNearMiss caught it, -tags 'gate'; GREEN before the mutation)
mutant applied: the PROSPECTIVE marker is matched case-insensitively, so the word in prose declares
  gcit-g-the-marker-is-matched-case-insensitively.sh: RED  (gate TestGCITg_TheFormIsReadInEverySpellingAndNoNearMiss caught it, -tags 'gate'; GREEN before the mutation)
mutant applied: the census runs after the tripwire has printed its own GREEN verdict
  gcit-h-the-census-runs-after-the-verdict.sh: RED  (gate TestGCITh_TheTripwireVerdictDependsOnTheCensus caught it, -tags 'gate'; GREEN before the mutation)
mutant applied: the tripwire prints the census failure and certifies the round anyway
  gcit-h-the-tripwire-swallows-the-census-exit.sh: RED  (gate TestGCITh_TheTripwireVerdictDependsOnTheCensus caught it, -tags 'gate'; GREEN before the mutation)
mutant applied: any id-shaped token anywhere in the exam control file is exempt from the census
  gcit-i-any-id-in-the-control-file-is-exempt.sh: RED  (gate TestGCITi_TheExemptionIsTheExamsAndIsAnnounced caught it, -tags 'gate'; GREEN before the mutation)
mutant applied: the census exempts however many ids parse, past the exam control's own ceiling
  gcit-i-the-control-ceiling-is-not-enforced.sh: RED  (gate TestGCITi_TheExemptionIsTheExamsAndIsAnnounced caught it, -tags 'gate'; GREEN before the mutation)
mutant applied: the census exempts ids from the count and never names them
  gcit-i-the-exemption-is-silent.sh: RED  (gate TestGCITi_TheExemptionIsTheExamsAndIsAnnounced caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
0
```

`git status` empty before and after.

### Where the contract said "or", and the two halves are not alternatives

Contract §5 mutant 6: *"the tripwire's census step is **moved after the other sections, or** its exit code is
swallowed."* **They are not interchangeable, and I wrote both.**

- `gcit-h-the-tripwire-swallows-the-census-exit` deletes **one line** (the abort's `exit 1`). The census
  still runs first, its violations still print at the top, the whole three-remedy paragraph still prints —
  and the transcript ends `TRIPWIRE: deterministic subset GREEN`, exit 0. It reds **`G-CIT-h`'s first
  clause**.
- `gcit-h-the-census-runs-after-the-verdict` **deletes nothing**: it relocates the entire block, invocation
  and abort together, below the verdict echo. The tripwire still exits 1. It reds **`G-CIT-h`'s third
  clause** — *printed GREEN and then failed* — which the first mutant cannot reach. This is the half the
  builder named as unprobed (a 40-line relocation, not a one-token edit), and nothing else in the tree
  observes that clause.

Same reasoning for the other two doublings. **Mutant 4 (grammar) in both directions**: loosening
(case-insensitive marker) reds `G-CIT-g`'s refuse half, tightening (em dash only) reds its admit half, and a
matcher wrong in only one direction passes a corpus that only exercises the other. **Mutant 5 (anti-vacuity)
on both floors**: the cited-id floor catches a WALK that reached no files; the ledger-row floor catches a
PARSER that misread the ledger — and each is invisible in the other's fixture, measured below.

### Per-mutant discrimination — measured, not asserted

**A red is not a detection until you read what went red.** Each mutant was run against the arms it must NOT
disturb, and the claims in the mutant headers are these measurements and not predictions:

| mutant | reds | leaves green (measured) |
|---|---|---|
| `gcit-d-any-marker-with-an-id-declares` | `G-CIT-d`, all **three** below-floor subtests | `G-CIT-g` — all nine spellings still read, all five near-misses still refused |
| `gcit-g-the-marker-is-matched-case-insensitively` | `G-CIT-g`, **refuse** half only | `G-CIT-a`, `G-CIT-d`, `G-CIT-e` |
| `gcit-g-only-the-em-dash-separates` | `G-CIT-g`, **admit** half only | `G-CIT-a`, `G-CIT-c`, `G-CIT-d`, `G-CIT-e` — *every one of them writes its declaration with an em dash*, which is exactly the blindness the arm was authored against |
| `gcit-f-the-cited-id-floor-is-dropped` | `G-CIT-f`, **third** case only | the 3-row-ledger and absent-ledger cases |
| `gcit-f-the-ledger-row-floor-is-dropped` | `G-CIT-f`, **first** case only | the other two |
| `gcit-i-any-id-in-the-control-file-is-exempt` | `G-CIT-i`, **mention** subtest only | the read-and-announce and ceiling subtests |
| `gcit-i-the-exemption-is-silent` | `G-CIT-i`, **announce** subtest only | the other two |
| `gcit-i-the-control-ceiling-is-not-enforced` | `G-CIT-i`, **ceiling** subtest only | the other two |

Every mutant asserts, after mutating, that the **sibling mechanisms it must not touch are still present in
the code** — the declaration reader, the per-site window, the row parser, the summary line, the resolution
check. A mutant that removed two things at once would red for a reason nobody could attribute.

---

## 3. VERIFIED BY RUN

```
$ go test -tags gate -count=1 ./gates/citation-routing/       → ok  0.696s   (9 arms incl. G-CIT-i, 19 subtests)
$ sh scripts/citations.sh --check ; echo $?                   → cited=270 resolving=265 declared=0 violations=0, 0
$ just tripwire ; echo $?                                     → census FIRST in the transcript, GREEN, 0
$ sh scripts/mutants.sh --apply-all gates/citation-routing    → 12/12 RED, exit 0
$ go test -tags gate -count=1 -v ./gates/D0/                  → 102 PASS / 2 FAIL  (G0.7, G0.3c — §0)
```

**`gates/D0`, by run:** 61 top-level tests + 43 subtests. **59 top-level PASS, 2 FAIL**; all 43 subtests
pass; 0 skips. The two failures are **one cause** (§0) and both are attributable to `19bf8fa3`, not to this
round: `G0.7`'s red bisects to the builder's landing, and `G0.3c` is red **only** because eight `g07`
mutants are `INCONCLUSIVE` behind it. Every other `gates/D0` mutant in that run reported RED.

---

## 4. THE BUILDER'S `## HOLES` — each resolved or deferred with a reason

**1 — the backlog hatch ships ungated. RESOLVED, and the builder's narrow question answered YES twice.**
*Is "the census defers to the exam's declaration and keeps no list" the right shape?* **Yes**, and the three
refused alternatives are each refused for the tree's own measured reasons: a second list is `24TRIP-P6` in
miniature; no hatch is a permanently-red verdict target, whose cost is measured here (`A04`/`A05` regressed
silently for nine commits behind a standing red); declaring the five at their sites is impossible and would
be false. *Does it want an arm?* **Yes** — the one the builder proposed (a fixture control with a declared
id, plus a non-declared id that is still `UNROUTED`) **and two halves it did not**: the exemption must be
**announced**, and past the control's own **ceiling** the census must refuse rather than guess. `G-CIT-i`,
§1 above, three mutants.

**2 — `MALFORMED` with no id. RESOLVED IN THE BUILDER'S FAVOUR; the contract was wrong and is corrected.**
The frozen text contradicted itself: §3 listed *missing id* as `MALFORMED` while §2's own worked example is
**deliberately not id-shaped**, for the reason §2 itself states. Under the literal reading the census reds
`gates/D0/g09_finding_routing_test.go:276` (the remedy string `G0.9` prints **to teach the citer the form**)
and `gates/citation-routing/CONTRACT.md:81` (my own example) — **the two artefacts in the tree that teach the
form**. **What the deviation costs is a diagnosis, not a detection:** a citer who writes the marker and
forgets the id still gets a red, because the citation it was meant to cover is `UNROUTED` at its own line;
the census simply does not name the marker as the reason. **What it buys is that this mechanism can be
written about inside the tree it governs** — load-bearing for every `REVIEW-*`, `REPORT-*` and mutant that
will ever discuss it, **including all twelve I wrote this round**. `missing id` is struck from §3 with the
argument recorded there. **No arm changed**; none tested it.

**3 — `cited` / `resolving` / `declared` undefined, and two of them pinned by arms. RESOLVED.** The builder
is right that a later reader could reasonably have chosen site counts for all four and then read `G-CIT-d`'s
green as evidence of something else. **The gate decided a definition by accident, which is a gate deciding
something nobody wrote down.** The builder's readings are correct and are now written into §3 as a table.
No arm changed.

**4 — the census step is not observed per round, and cannot be by the existing index. CONFIRMED, DEFERRED,
and the obvious repair is refused for a stated reason.** `G0.10`'s `declaredIndex` is a list of `obs` lines
and the census step is not one, so deleting it from `tripwire` is caught by `G-CIT-h` under `just gates` and
by **nothing** in `just tripwire` itself. The builder is right that this is the `24TRIP-P16`/`P17` camouflage
shape one artefact over. **The obvious repair — an `obs` line running `TestGCITh` — is RECURSIVE:** that arm
shells out to `just tripwire`, so the tripwire would run itself. (It would terminate — `SC_CITATIONS_ROOT`
points the nested run at a violating tree and it aborts in ~0.5s — but a verdict target that re-enters
itself is not a thing to land without deciding it deliberately.) **Deferred to the next reviewer round as a
named item**, not dropped: the question is whether `G0.10`'s index can carry a non-`obs` step at all, and
that is a `gates/D0` harness change with its own contract change log. §0's finding is the same class and is
evidence for it: **`G0.7` was red for four commits and `just tripwire` stayed green over it.**

**5 — `-p 1` is mandatory and ungated, and this unit makes it worse. CONFIRMED, DEFERRED, carried up.**
`gates/citation-routing` is the first gate package that runs `just tripwire`, and a broken seam makes
`G-CIT-h` run the whole ~36s tripwire *inside* `just gates`, with `git clone`s and boots. Under `just gates`
(`-p 1`) it is serialised; under a bare `go test -tags gate ./gates/...` it is the `.git/index.lock`
contention this tree has measured, and the symptom would be a flaky `G-CIT-h`. This is the **eleventh**
consecutive round the `-p 1` request has carried. It is `gates/D0` harness work and it is on the queue in
§8; I did not gate it here because doing so at acceptance, on a unit whose contract has no slot for it,
would be exactly the reach `PROMPT-REVIEW` §4 forbids.

**6 — the census resolves `find`, `awk` and `sh` from the ambient `PATH`. CONFIRMED, DEFERRED, and the
builder is right about the class.** Same shape as `24PROV-P7` (*an appliance owns its interpreter*),
`24SBOX-P3`/`P4`, prover 141/143 — a repeat offender here. **Deferred for the reason the builder gives and
not for convenience:** pinning needs a decision about what the exam may assume about the box, which is an
operator fork, and every prior member of this family was gated only after that decision existed for its
scope. Named on the queue.

**7 — a literal declaration in any tracked file is a REAL declaration. CONFIRMED, and it is now MEASURED
rather than promised.** The builder is right that the discipline (*assemble id-shaped tokens at run time;
never write one as a literal*) is now load-bearing for `scripts/`, `REVIEW-*` and mutant `.sh` files too. **I
followed it in all twelve mutants and in `G-CIT-i`, and the check is mechanical, not a claim:** the census
over the live tree reports **`declared=0`**, so no file in this tree — including everything I wrote this
round — contains a well-formed declaration. Several of my files contain the bare token `PROSPECTIVE:` in
prose, and they are silent precisely because of **HOLE 2's deviation**. *The deviation the builder had to
argue for is what makes this round's own artefacts writable.* That is the strongest evidence for it, and
neither of us saw it at the time.

**8 — no declaration exists in the tree, so the mechanism ships with `declared=0`. CONFIRMED, and the
builder's refusal to manufacture one was the right call.** Coining an id to demonstrate the mechanism is
`24TRIP-P17`'s hypothetical-device trap — and **two of the five ids in the exemption list it just deferred
to (`24GROUND-P11`, `24REC-P20`) are there because someone did exactly that.** The declaration path is
exercised by 16 fixture subtests, by `G-CIT-i`, and by one reverted probe. **Standing observation, not a
hole to close:** the first real declaration will be its first live exercise, and `CENSUS: declared=` is the
observable that will say so.

---

## 5. WHAT THE BUILDER WAS RIGHT ABOUT

**It was right four times, and twice about my own frozen text. That channel is load-bearing and it dies if
it is not honoured.**

1. **THE CONTRACT AS FROZEN WAS UNSATISFIABLE AGAINST THE STANDING CORPUS** — Deviation 1. Implemented
   literally it reds `just tripwire` at HEAD over **134 sites / 5 ids**, and **no builder edit can clear one
   of them**: their sites are in `gates/` and in my own `REVIEW-*` files, and a declaration would be *false*
   at them (two are owed rows by the operator; one is a typo; two are hypothetical devices owed nothing).
   The builder measured this, argued it, refused three alternatives on the tree's own recorded grounds, and
   **declared the deviation instead of taking it silently**. It is right, and the shape it chose — defer to
   the exam's list, keep none of your own — keeps the exemption reviewer-only.
2. **DEVIATION 2, AND IT FOUND THE EVIDENCE INSIDE MY OWN CONTRACT** — §2's placeholder is deliberately not
   id-shaped, which is itself proof that the form was expected to key on the id being id-shaped, one
   paragraph above the §3 clause that says otherwise. I wrote both paragraphs.
3. **THE PROBE DISCIPLINE, AND SPECIFICALLY THE CONTROL ARM.** Six probes, each with `G-CIT-a` run as a
   control so that a red could not be the awk program merely dying. *A probe needs a control arm or its red
   means nothing.* It also **named the one shape it did not probe** rather than letting the table read as
   complete — and that shape is the one that turned out to red a clause of `G-CIT-h` nothing else reaches.
4. **HOLE 3 IS A REAL DEFECT IN THE EXAM, NOT A DOCUMENTATION QUIBBLE.** An arm that pins a count nobody
   defined is a gate deciding something by accident, and its green then means something other than what a
   reader will take it to mean.

---

## 6. MY OWN ERRORS, NAMED

**E1 — I FROZE A WHOLE-TREE CHECK WITHOUT RUNNING IT OVER THE LIVE TREE.** This is the round's biggest
finding about me and it is the same law the tree has already recorded: *run any new whole-tree check over
the live tree before wiring it into the verdict.* The contract wires a census into `tripwire` and mandates
it abort first; the standing corpus makes that unsatisfiable; **I could have measured it at authoring with
one `grep` and did not.** The builder absorbed the cost and had to invent the hatch under acceptance
pressure — which is precisely the position gate-first exists to keep the builder out of.

**E2 — §3 CONTRADICTED §2 IN THE FROZEN TEXT.** `missing id` in the `MALFORMED` list versus a worked example
deliberately not id-shaped. Struck at r134.

**E3 — I FROZE TWO COUNTS IN ARMS AND DEFINED NONE OF THE FOUR.** Corrected at r134.

**E4 — THE FIVE-CLASS VERDICT HAD NO SLOT FOR WHAT THE CORPUS REQUIRED**, which is E1's consequence in the
one place a builder could not route around it.

**E5 — I RAN `--apply-all` WITH UNCOMMITTED GATE EDITS**, and the runner attributed my worktree diff to five
mutants as `SELF-MUTATION` (*"a gate made red by editing itself certifies nothing"*), failing the pass. No
damage — it restored and continued each time — and it is a clean confirmation that `apply_one`'s
self-mutation refusal works on the reviewer as well as on a mutant. **The lesson is procedural and I am
writing it down because I will otherwise repeat it: commit the gate edits BEFORE the pass, or the pass grades
your worktree.** The 12/12 transcript in §2 is the run after the commit.

**E6 — THE `46f1702d` COMMIT MESSAGE SAYS "eleven" MUTANTS. THERE ARE TWELVE** (the third `gcit-i-*`).
Corrected in the contract, not by rewriting the commit.

**Not an error, but recorded so it is not mistaken for evidence later:** `G-CIT-i` was authored **after**
reading the implementation. Eight arms of this unit are blind-authored and one is not, and they are not the
same kind of evidence.

---

## 7. NOT ACTED ON, AND WHY

**`24LEDGER-P2` (prover, round 4, `6608c17b`) — its `Status` cell is EMPTY.** It is not `OPEN`, it carries
no lane, and `OPEN-FINDINGS.md` is the operator's file. **It is not this round's work and I did not gate
it**, notwithstanding that it lands squarely on `scripts/citations.sh:219` and on the `G-CIT` contract's own
five-class table. Its claim — *the ledger assigns one number to two different findings six times, and every
mechanism that reads it is a SET, so a second row filed at a number that already resolves is seen by
nothing* — is not contradicted by anything I measured this round; the census's `resolving=265` is a count of
**distinct ids**, which is exactly the shape the row describes. **It needs a lane from the operator.**

**And the empty-`Status` tally itself does not survive being measured.** `REVIEW-r132` recorded *nine*
empty-`Status` rows and `REVIEW-r133` recorded *ten* — a running count two rounds have carried forward.
Measured mechanically at HEAD (every row whose id-cell starts with a two-digit year, last cell empty after
whitespace stripping): **48**, from `23STORE-F5` through `24LEDGER-P2`, twenty-odd of them the `24SPILL-P*`
family. **I do not know which number is right and I am not going to guess**: either the carried figure counts
something narrower than "the `Status` cell is empty" and nobody wrote down what, or it has been drifting.
Both possibilities are the same defect — *a number quoted round after round that no one re-derives* — and it
is the shape of `24TRIP-P6`. **Recorded as an observation for the operator, not filed and not gated**, since
`OPEN-FINDINGS.md` is the operator's file and the tally is not this unit's subject.

**I did not gate the `-p 1` requirement, the PATH-pinning class, or the per-round observation of the census
step.** Each is named on the queue with its blocker. Gating any of them here would be authoring for a unit
whose contract has no slot for it, at acceptance, having read the implementation — the reach `PROMPT-REVIEW`
§4 forbids and the disease `docs/03` §2 exists to prevent.

---

## 8. QUEUE — for the next round

1. **BUILDER, and it is the head of the queue: clear `G0.7`.** One word in the justfile's census abort text
   (§0). Then `sh scripts/mutants.sh --apply-all gates/D0` so the eight `g07` mutants stop reporting
   `INCONCLUSIVE` and `G0.3c` goes green. **Until this lands, `gates/D0` has an uncertified gate in it.**
2. **REVIEWER: the census step's per-round observation** (builder HOLE 4). Decide whether `G0.10`'s
   `declaredIndex` can carry a step that is not a `go test`, or whether the tripwire may re-enter itself.
   §0 is the evidence that this is not theoretical.
3. **REVIEWER/OPERATOR: `-p 1`, eleventh consecutive request** (builder HOLE 5), now materially worse — a
   gate package shells out to `just tripwire`.
4. **OPERATOR: the empty-`Status` rows** — `24LEDGER-P2` is the newest and the one that bears on the
   mechanism accepted this round, and **the carried tally (nine at r132, ten at r133) does not reproduce:
   a mechanical read says 48.** See §7.
5. **`24GROUND-P17` remains `OPEN — REVIEWER lane (gate first)`** and is untouched by this round.

**`24TRIP-P20` / `G-CIT`: ACCEPTED.** 9 arms, 12 subtests, 12 recorded mutants, 12 RED by run, tree clean.
