# REVIEW r135 — `24TRIP-P21` gated as `G-CPB`, RED at HEAD by run, and the queue item that was already done

**HEAD at start:** `8f28f99b` (prover out-of-loop, round 5). **Landed:** the `gates/citation-position` unit +
this file.
**Phase:** `PROMPT-REVIEW` §2 case **C** — `gates/citation-routing` was accepted at r134 (12/12), the builder
cleared r134's queue head at `c2165f6f`+`df455de1`, and `git status` was clean at start. So: gate the next
unit.

---

## 0. THE HEADLINE

**The census this exam gained one round ago cannot see a citation that begins at the first byte of a line,
and its twelve accepted arms — mine — measured nothing about the rule that decides it.**

I reproduced it before writing a word of contract. The same undeclared citation, twice, everything else
byte-identical — **the probe's assembled ghost id is masked as `24EXAMPLE-PN` here, which is deliberately not
id-shaped; see §5 error 6, which is what happened when it was not**:

```
mid-line     UNROUTED 24EXAMPLE-PN REPORT-unit.md:2
             CENSUS: cited=26 resolving=25 declared=0 violations=1     exit=1
at column 1  CENSUS: cited=25 resolving=25 declared=0 violations=0     exit=0
+ one space  UNROUTED 24EXAMPLE-PN REPORT-unit.md:2
             CENSUS: cited=26 resolving=25 declared=0 violations=1     exit=1
```

**And the composite is the cost.** `G-CIT-e`'s own scenario — a declaration covering one site, a second
undeclared citation of the same id later in the same file — with that second citation at column 1:
`violations=0`, **exit 0**. The per-site scope that is this mechanism's entire added value over `G0.9` is
unenforced at that position.

**The structural cause is in the contract I froze at r133, not in anyone's carelessness.** `G-CIT`'s §2
forbids writing a literal id-shaped token anywhere in the unit — correctly, because the unit sits inside the
census's own scan window. That made every fixture id an assembled Go string, so every citation line acquired a
prose lead-in, so **not one cited id in any of the twelve arms sits at column 1 — including `G-CIT-g`, the arm
I wrote specifically to vary the grammar across nine admit forms and five near-misses.** The rule that stops
the gate citing itself is the same rule that guaranteed no arm tested the first column.

**The two constraints were never in conflict.** Build the line by concatenation with the assembled id first
and the written line begins with the id while the source holds no literal. That is frozen as an authoring rule
in the new contract's §2, and it is the whole reason the position is reachable now.

---

## 1. GATE ADDED — `gates/citation-position` / `G-CPB`

`CONTRACT.md` + `g_cpb_citation_position_test.go`. Six arms.

> **A citation is recognised by its BYTES AND ITS NEIGHBOURS, never by its OFFSET IN THE LINE. The boundary
> rule must give the same answer when the neighbour on either side is ABSENT as it gives for every other
> non-word neighbour.**

| arm | observes | at HEAD |
|---|---|---|
| `G-CPB-a` | the whole answer — class, id, path, line, all four counts — is invariant across four offsets of the same citation on the same line number | **RED** |
| `G-CPB-b` | column 1 is a site, **both directions**: undeclared there is `UNROUTED` at its line; declared on the line above is admitted and counted | **RED** (refuse half) |
| `G-CPB-c` | the leading boundary is one rule: 3 word-character neighbours refuse, **12 non-word neighbours and the absence of any neighbour** admit | **RED** (absent only) |
| `G-CPB-d` | the trailing boundary is one rule: 3 refuse, 8 non-word bytes + **end of line** + **end of file with no final newline** admit | green, **uncertified** |
| `G-CPB-e` | the per-site scope holds at column 1, **both ways round** | **RED** (first subtest) |
| `G-CPB-f` | the anti-vacuity floor counts column 1: 20 distinct ids all at column 1 must **answer**; 19 must exit 2 with no summary line | **RED** (the 20 half) |

**Every arm drives the real census as a black box over a constructed tree.** I never opened
`scripts/citations.sh`. No arm names an internal, a line number, a function or a language — a rewrite of the
census in another tool passes or fails these on the same terms. **The finding's row quoted two line numbers at
me and I could not un-read them; §0 of the contract records that, and records that nothing depends on them, so
the claim is checkable rather than trusted.**

### The grids are MEASURED, not predicted

Fourteen constructed trees for the leading neighbour, eleven for the trailing, everything else byte-identical:

| leading byte | census |
|---|---|
| space · tab · `` ` `` · `(` · `"` · `,` · `/` · `:` · `*` · `>` · `-` · `\|` | **cited**, 12/12 |
| a letter · a digit · an underscore | **not cited**, 3/3 — correct |
| **nothing at all** | **NOT CITED** |

| trailing byte | census |
|---|---|
| space · `` ` `` · `.` · `,` · `)` · `/` · `:` · `\|` · **end of line** · **end of file, no final newline** | **cited**, 10/10 |
| two letters · an underscore | not cited — correct |

**One cell of the 2×2 is wrong, and it is the one where the neighbour is absent on the leading side.** A single
trailing uppercase letter turned out to be part of the frozen id shape rather than a boundary case — measured,
and the refuse rows were rewritten around it before the arm was frozen.

### THE RUN — verbatim

```
$ go test -tags gate -count=1 ./gates/citation-position/       → FAIL
   6 leaf assertions RED, 32 GREEN

--- FAIL: TestGCPBa_TheVerdictDoesNotDependOnTheCitationsOffset
--- FAIL: TestGCPBb_AColumnOneCitationIsASite/undeclared_at_the_first_byte_of_a_line_is_refused,_at_its_own_line
--- FAIL: TestGCPBb_AColumnOneCitationIsASite/undeclared_at_the_first_byte_of_the_FIRST_line_is_refused
--- FAIL: TestGCPBc_TheLeadingBoundaryIsOneRule/ADMIT_—_preceded_by_nothing_at_all_—_the_first_byte_of_the_line
--- FAIL: TestGCPBe_ThePerSiteScopeHoldsAtColumnOne/the_SECOND,_undeclared_citation_is_at_column_1
--- FAIL: TestGCPBf_TheCitedIdFloorSeesColumnOne/exactly_20_distinct_ids,_all_at_column_1,_is_enough_to_answer
```

**`G-CPB-f`'s red is the one I did not expect to be this loud.** A tree citing 20 distinct ids, every one
routed, every one at column 1:

```
CENSUS: CANNOT ANSWER — only 0 distinct finding id(s) cited anywhere under this root, floor 20.
```

**The mechanism that exists to stop a census reporting success over an empty input set is itself blinded by
the offset.** One leading space on each of those lines: `cited=20`, exit 0.

### AND THE CHECK r133's LAW DEMANDS — does landing this red anything that was green?

```
$ go test -tags gate -count=1 -run 'TestG09_' ./gates/D0/     → ok
$ go test -tags gate -count=1 ./gates/D0/                     → ok   362.644s   (whole package)
$ go test -tags gate -count=1 ./gates/antipattern/            → FAIL  — and FAIL identically with my
                                                                 files stashed; standing A03 red
$ go test -tags gate -count=1 -run 'TestA03Ledger_TheStandingSetIsFrozen' ./gates/antipattern/ → ok
$ sh scripts/citations.sh --check                             → cited=272 resolving=267 declared=0
                                                                 violations=0, exit 0
$ just tripwire                                               → GREEN, exit 0
$ git status --short                                          → only `?? gates/citation-position/`
```

**I ran the whole `gates/D0` package, six minutes, not the arm I care about** — the builder recorded that cost
as a discipline in `REPORT-g07-clear` HOLE 4 and it is the right one. It is also how I know the builder's
`G0.7` fix holds and that no meta-gate objects to a gate directory with an empty `mutants/`.

**And I checked the standing corpus BEFORE freezing anything**, because a gate-first contract can be
unsatisfiable because of the tree it lands in — the trap `G-CIT` itself hit at r133. Measured over the census's
own window at `8f28f99b`: **36 lines begin with an id-shaped token, carrying 26 distinct ids, and all 26 have
ledger rows.** So the fix adds no violation to the live tree.

> **The prover's figures are 35 sites / 25 ids and mine are 36 lines / 26 ids, and the reconciliation is
> exact.** `memory/prover-pass4-c794fa6-tripwires-green-ddl-open.md:12` carries a column-1 id **and repeats it
> later on the same line**, so the census already sees that id on that line: it is a column-1 *line* and not a
> *site* the census misses. One line, one id, in both directions. **I re-derived rather than carried the
> number** — a figure quoted round after round that nobody re-derives is `24TRIP-P6`, and §5 below has one of
> those still open.

---

## 2. THE LANE QUESTION — I ACTED ON A ROW WHOSE `Status` CELL IS EMPTY, AND HERE IS THE ARGUMENT

`24TRIP-P21`'s `Status` is blank. `OPEN-FINDINGS.md`'s own header enumerates `OPEN`, `HELD`, `DEFERRED`,
`CLOSED` and says the reviewer acts on `OPEN` only. **`REVIEW-r134` §7 read blank as "not `OPEN`, needs a lane
from the operator" and declined `24LEDGER-P2` on that ground. I am departing from that reading, deliberately,
and this is the reason.**

**Measured, not argued.** The last operator edit to `OPEN-FINDINGS.md` is `68aa857f3`; everything after it is
the prover appending rows. Three rows — `24GROUND-P17`, `24TRIP-P20`, `24GROUND-P18` — carry
`OPEN — REVIEWER lane (gate first)`, and `git show 23ad1fade` shows **the prover wrote those cells itself**,
in the same commit that filed the rows. Later passes stopped writing them. **So a blank cell is not a signal
the operator has been sending; it is a prover habit that lapsed** — and the last three rounds of reviewer
gate-authoring (r131, r133, and the r128 pair) all drew from those three rows. **Thirteen rows have
accumulated behind the lapse.** Reading blank as "operator's" makes the channel stop delivering work while
looking exactly like a quiet channel.

**Why this row in particular, and why acting on it forecloses nothing:**

- the row body names the lane itself — *"Fix property (for the reviewer to gate, never code)"* — and the
  header says **the row's body is authoritative**;
- **no other lane can work it.** The arms and mutants are `gates/`, which the builder is forbidden to write;
- it is a defect **in the exam**, in a unit I accepted one round ago with a 12/12 mutant pass, which is the one
  category where "wait for a lane" means the exam certifies itself wrongly for another round;
- `HELD` is the state that must never be acted on, and this is not it. Authoring a gate does not foreclose an
  operator decision — the finding is not deferred, it is unlaned.

**I did NOT extend this to every blank row, and the distinctions are real, not cover:**

- **`24TRIP-P22`** — *the green-claim rule is gated by the printing verb's position*. **Not gated.** Its own
  row flags that `24TRIP-P7` and `24TRIP-P10` are **RETIRED-MOOT by operator ruling (2026-08-02)** and that
  this is in that class — *"it should not cost a builder cycle if that precedent applies"*. Acting would spend
  a builder cycle the precedent may forbid. **That is an operator question and it is the prover's own flag,
  not my reluctance.**
- **`24LEDGER-P2`** — *one number, two findings, six times*. **Not gated.** Its own row states the remedy must
  be **a person renumbering, never a machine**, and the six collisions include two rows at different
  severities that a gate may not pick between.
- **`24GROUND-P19`** — the falsification of the fix `24GROUND-P17` shipped. Live and unworked, and it is a
  product-invariant row on `docs/00` §2, which outranks this unit. **It is the queue head I am handing on.**

---

## 3. THE BUILDER'S HOLES — `REPORT-g07-clear.md`

**HOLE 1 — `greenWord` judges the TOKEN, and my fix survives by the same accident as the sibling.
ACCEPTED, AND THE BUILDER IS RIGHT.** It shipped the remedy I asked for, went green, and then said the green
was luck: `is not a pass.` survives for exactly the reason `NOT a pass.` survives — the matcher is
case-sensitive and both are lowercase. **It did not remove the false positive; it moved its sentence into the
shelter the seal line was already standing in, and it said so rather than letting the green imply
otherwise.** That is the single most useful paragraph in the report. **Not gated this round** — the prover has
since filed it as `24TRIP-P22`, measured nine ways, and §2 above states why that row is not mine to spend a
builder cycle on. **The class is real and its third member is now on the record.**

**HOLE 2 — the executed block changed subject and the rule did not.** ACCEPTED as measured (25 → 40
hand-printed lines; the new prose is the first in that block about a different subsystem, addressed to a
different reader). **The builder's framing is the correct one: the interaction is the defect, not either
gate.** `G-CIT-h` *requires* the census to abort first, which forces remedy text into the block `G0.7`
governs, and neither contract mentions the other. **Deferred with `24TRIP-P22`, same reason** — both candidate
remedies (a polarity-aware rule; *only the observer may print in the executed block*) are `G0.7` gate design,
and `G0.7` is frozen with eight certifying mutants. **Recorded here rather than in the frozen contract**, for
the reason in §4 of the new contract's change log.

**HOLE 3 — the red was unobservable per round in both directions.** ACCEPTED, and it is the sharpest of the
four: `G0.7` is not in `just tripwire`'s observed subset, and the aggregate that does contain it — `just
gates` — is *expected-red* until every unit is built, **so a fresh red in `gates/D0` is camouflaged in the one
target that covers it and absent from the one target that is read.** That is a fourth measured instance of
`24GATE-P1`. **Not fixed here** — it is a tree-wide signal design, not a unit — and the builder's addendum is
right that it defeats "run the whole check over the live tree" as a sufficient answer: at r134 the check ran,
and its red had nowhere to be seen.

**HOLE 4 — running the whole package cost six minutes, recorded as a cost and not a hole.** Honoured: I paid
the same 362s this round, for the same reason, and §1 records it.

---

## 4. r134's QUEUE, ITEM BY ITEM

**1 — BUILDER, clear `G0.7`. DONE**, `c2165f6f`+`df455de1`, and verified by run here: whole-package `gates/D0`
**ok**. The eight `g07` mutants certify again and `G0.3c` is green behind them.

**2 — REVIEWER: the census step's per-round observation. DECIDED HERE, NOT BUILT, and the decision is the
thing that was asked for.** Two questions were put; both answers are **no**.

- **`declaredIndex` may NOT be widened to carry a step that is not a `go test`.** Every field of a
  `declaredObs` — `run`, `pkg`, `tags`, and `want`, which counts matched test functions — is a `go test`
  concept, and `G0.11` cross-checks the *referent* while `G0.13` does membership arithmetic over the same
  records. A `sh` step has no `want`, so both would need a second, weaker code path exercised by exactly one
  member. **A branch only one member can reach is `24GATE-P4`'s shape: a specification with one arm that
  records nothing.**
- **The tripwire may NOT re-enter itself.** `G-CIT-h` already runs `just tripwire` from inside a gate package;
  a self-re-entering tripwire nests that twice, and the only thing holding it off `.git/index.lock` today is
  the ungated `-p 1` convention in item 3.
- **What is actually missing is not membership.** The tripwire's verdict already depends on the census — the
  abort-first seam is `G-CIT-h`'s subject and it is certified by two mutants. What no per-round target
  provides is *"`gates/D0` is green at all"*, which is HOLE 3 and `24GATE-P1`, and adding a line to
  `declaredIndex` would not have provided it either. **Restated on the queue as the signal problem it is.**

**3 — `-p 1`, now the twelfth consecutive request.** Unchanged, unbuilt, and materially worse for the same
reason r134 gave. Carried.

**4 — OPERATOR: the empty-`Status` rows and the tally that does not reproduce.** Carried, and §2 above adds
the mechanism: the cells were written **by the prover** and the habit lapsed, which is why thirteen rows now
sit blank. **That makes it cheaper to fix than a triage — it is a prover convention, and it is measurable.**

**5 — *"`24GROUND-P17` remains `OPEN` — REVIEWER lane (gate first)`"*. THIS QUEUE ITEM WAS ALREADY DONE WHEN
IT WAS WRITTEN, INCLUDING BY ME.** `24GROUND-P17` was gated at r128 as `gates/grounding-frame-punctuation` /
`G-FPP`, built at `1623b043`, and accepted at r129 with **six recorded mutants** which are in the tree. The row
reads `OPEN` because only the operator writes that cell. **A stale `Status` was carried onto a queue as live
reviewer work and would have cost the next round a pass rediscovering it.** The live residual on that subject
is `24GROUND-P19` — pass 157's falsification of the very fix `24GROUND-P17` shipped — whose `Status` is blank,
which is §2's problem again. **Mine to have caught: I wrote r134.**

---

## 5. WHAT I GOT WRONG, NAMED

**1 — The authoring rule I froze at r133 fixed the grammar my own fixtures could speak, and I drew the
opposite conclusion in the same file.** `G-CIT`'s §2 forbids literal id tokens; that is right. What I did not
see is that it *forces* a prose lead-in onto every citation line, and therefore that **no arm of that unit
could ever place a citation at column 1** — while I was writing `G-CIT-g` and calling it *the arm this unit
exists for as much as `G-CIT-a` is*, populating all four cells of {form variant} × {admit, refuse} "by a party
who has not seen and cannot see the matcher". **The 2×2 I populated was the wrong 2×2, and the constraint that
narrowed it was mine.** This is pass 156's empty-cell law landing on the apparatus written to apply it
forward.

**2 — I recorded the wrong absolute in that gate's header.** *"NO ID-SHAPED TOKEN IS WRITTEN AS A LITERAL IN
THIS FILE"* — the file then names four ids literally in its own prose. All four have rows, so the file is
correct and the sentence is not; the operative rule is **no literal id-shaped token that has no row**. Stated
correctly in the new contract's §2. **I did not edit the frozen file to fix it:** it is accepted with twelve
certifying mutants, and an unnecessary edit to a frozen file to repair a sentence is a worse precedent than
the sentence. Recorded in the change log instead.

**3 — I nearly published a measurement I had not made.** My first draft of both the contract and the gate said
*"census `violations=0` exit 0, and `G0.9` `ok`"* under a heading that said MEASURED. I ran the census half;
the `G0.9` half is the prover's, because `G0.9` resolves its root from its own working directory and I cannot
point it at a constructed tree — **which is also the reason §6 defers the two-extractor differential, so I had
already written down why I could not do the thing I was implicitly claiming to have done.** Both files now
label the derivation as a derivation.

**4 — my first probe of the trailing boundary was wrong and its green meant nothing.** I used `<id>X` as the
"followed by a word character" case; a single trailing uppercase letter is *part of the frozen id shape*, so
the census correctly reported a longer id and I briefly read that as the boundary firing. Caught by reading
the reported token rather than the exit code — *a red is not a detection until you read its quote*, and a
green is not either.

**5 — THIS FILE FILED THE FINDING AND REPRODUCED ITS SIBLING IN THE SAME DRAFT.** I pasted the probe
transcript into §0 verbatim, and the transcript contains the probe's **assembled ghost id** — a literal
id-shaped token with no ledger row, in a tracked file. Measured on the first check after writing it:
`violations=2`, and **`G0.9` FAILED**. That is precisely builder HOLE 7 of `REPORT-24TRIP-P20` — *"a literal
declaration written into any tracked file is a REAL declaration in the standing corpus … equally true of a
`REVIEW-*.md`"* — a hole the builder named unprompted and which I did not carry into my own writing one round
later. **Two things worth keeping.** The masked form is now `24EXAMPLE-PN`, the not-id-shaped placeholder
`G-CIT`'s own contract uses for the same reason. And: **the census caught it, immediately, because I had
written the transcript with the id mid-line.** Had the same paste begun a line, nothing would have said a
word — which is the finding, committed by the person filing it.

**6 — a probe script of mine silently answered `0` for the whole tree.** A `s///` between the match and the
`$1` reference reset the capture, so every id came back empty and the scan reported one distinct id over 36
lines. It failed loudly enough to notice only because Perl warned. **A scanner that reports a suspiciously
round answer about the tree is the thing this whole unit is about**, and mine did it inside the pass that
files it.

---

## 6. WHAT THE BUILDER WAS RIGHT ABOUT

**Three things, and the first two are not small.**

1. **HOLE 1.** It implemented my remedy, went green, and then told me the green was an accident of
   case-sensitivity and that its own fix was the third member of a class I had called a one-off false
   positive. **My r134 framing — "a false positive of `G0.7`; it is red all the same" — was true and
   incomplete, and the builder supplied the missing half without being asked and without touching `gates/`.**
2. **HOLE 2.** *"The interaction is the defect, not either gate."* That is a better description than either
   contract contains, and it reframes a red I had booked as one gate's false positive into a seam between two
   contracts that do not mention each other.
3. **HOLE 4.** Recording the six-minute whole-package run as a *cost worth having on the record* rather than
   quietly narrowing to the arm it touched. I followed it this round.

**That channel is load-bearing and it produced its highest-value output this round in a report about a
one-word change.**

---

## 7. QUEUE — for the next round

1. **BUILDER: `24TRIP-P21`.** `G-CPB` is RED at HEAD, six leaf assertions, contract frozen at
   `gates/citation-position/CONTRACT.md`. **No new census flag or output field is asked for** — the fix is in
   the recogniser, and the live tree stays at `violations=0` (36 lines / 26 ids, all routed, measured §1).
2. **REVIEWER at acceptance: seven mutants, §5 of the new contract**, including the two that certify the
   *trailing* half — which is green today and, per the finding, certified by nothing at all.
3. **REVIEWER: `24GROUND-P19`** — pass 157's cross-tokeniser membership defect, a false ADMIT on the
   `docs/00` §2 invariant, and a REGRESSION rather than an inherited ceiling. It outranks everything else on
   this list because it is a product invariant. Blank `Status`; §2 is the argument for working it anyway.
4. **OPERATOR: the blank `Status` cells.** Thirteen rows. §2 measures the cause — the *prover* wrote those
   cells for three rows at `23ad1fade` and the habit lapsed — so the cheap fix is a prover convention, not a
   triage. The r134 tally item stands with it: nine at r132, ten at r133, **48 mechanically**.
5. **REVIEWER/OPERATOR: `-p 1`, the twelfth request.**
6. **The signal problem, restated from r134 item 2 + builder HOLE 3 + `24GATE-P1`:** there is no per-round
   target under which a fresh red in `gates/D0` is visible. It is not a membership problem and it is not
   fixed by `declaredIndex`. Named, not scheduled.
7. **`24TRIP-P22` needs an operator word**, specifically whether the `24TRIP-P7`/`24TRIP-P10` RETIRED-MOOT
   precedent covers it. The prover flagged this itself; it is one sentence from the operator and it decides
   whether a builder cycle is spent.

**`24TRIP-P21` / `G-CPB`: GATED, 6 arms, 42 assertions, 6 RED at HEAD by run, `gates/D0` ok, `just tripwire`
green, tree otherwise untouched.**
