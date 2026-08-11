# `gates/record-fault-readers` — THE SENTENCE THE OPERATOR READS IS COMPOSED BY A *READER* OF THE FAULT

**Reviewer-authored at `r89` for `OPEN-FINDINGS.md` `24REC-P12` (MED · REVIEWER lane, *gate first; then
BUILDER*).** Authority: `docs/00` §3 (*"the system reports its own truth"*), `docs/00` §5 (the box has no
terminal), `docs/01` (*the record is the memory and the audit trail at once*), and
`RULING-H1-SCOPE-2026-08-10` clause **(b)** by name — the measurement that opened this row reached a 503 with
**one byte on a b-tree page, no SQL and no adversary at all**.

This file does not restate `docs/`. It fixes what the arms may and may not assume.

---

## §1 THE PROPERTY

> **EVERY CONSTANT COMPOSED AROUND A PUBLISHED RECORD FAULT MUST BE TRUE OF EVERY MEMBER OF THE PUBLISHED
> SET — AT EVERY FUNCTION THAT COMPOSES ONE, NOT ONLY AT THE FUNCTIONS THAT PUBLISH ONE.**

`H-b88-1` (ruled `REVIEW-r88` §3, discharged by `b89` at `cfe47287`) established the first half of this
sentence: a per-call-site constant *says what the DETECTOR DID, never what it FOUND*, because the constant is
fixed and the published set is not. It was applied at both `publishRecordFault` call sites and it is correct
there.

**This unit exists because the arc that established it was quantified over the WRONG AXIS.** Every
enumeration in the `24REC` family — `G-RFT-b`'s census (keyed literally on the string
`publishRecordFault`), `H-b88-1`'s ruling, `b89`'s two-site reword, `H-b89-3`'s proposed vocabulary arm, and
the reviewer's still-owed `H-b88-2` — is quantified over **PUBLISHERS**. `recordBacked` is not a publisher:
it **READS** `s.recordFault` and never calls `publishRecordFault`. So the sentence the operator's own client
actually receives, on the only channel that box has, was reached by **none** of them.

⭐⭐ **A CENSUS OVER THE PUBLISHERS OF A STATE CANNOT SEE THE CONSTANTS ITS READERS COMPOSE AROUND IT.**
The fix corrected the sentence at the PRODUCER and left it uncorrected at the PUBLISHER, one composition
layer up.

The property is **quantified over a PRODUCT**, and neither axis may be hand-listed:

| axis | domain | how it is obtained |
|---|---|---|
| **READER** | the functions in `cmd/scd` that read `recordFault` and compose text around it | **ENUMERATED FROM THE PACKAGE** by `G-RFR-a` (`go/ast`), never hand-listed (`24SPILL-P43`'s law) |
| **MEMBER** | the members of the published set | driven END TO END by `G-RFR-b`: a record the verifier READ AND REJECTED, and a record it COULD NOT READ (`24REC-P11`'s third state) |

---

## §2 WHAT IS BEING GRADED, AND WHAT IS DELIBERATELY NOT

**GRADED: the FINDING clause.** *"the appliance's append-only record **does not verify**"* is a claim that a
verification ran and returned a bad answer. For `24REC-P11`'s third state that is false in both particulars,
and `verifyRecord`'s own comment (`services/knowledge/record_chain.go:911`) condemns exactly this sentence in
exactly this case: *"claims a verification happened and its finding was bad … the prefix is now the truth:
the record could not be READ"*. `24REC-P10` renamed the package's internal prefix `record verify:` →
`record read:` for that reason. **The producer was corrected; the reader was not.**

**NOT GRADED: the REMEDY clause, and this is not an oversight.** *"…are REFUSED until the record is restored
or the mission re-provisioned"* (`publishRecordFault`) and *"Restore the record or re-provision the
mission."* (`recordBacked`) are claims about what a record fault should **COST**. That is `24REC-Q1`, which is
**the OPERATOR's open question**, and an arm here that forced a rewording of it would be the exam closing it.
`H-b89-2` recorded the same boundary at the publisher and it holds identically at the reader.

⚠️ **THE SEPARATION IS MECHANICAL, NOT A PROMISE.** §4's vocabulary contains no remedy word, so a fix that
touches only the finding clause takes both arms green with the remedy clause untouched. That is the
intended outcome, and it is how this unit avoids answering `24REC-Q1` by accident.

⚠️ **`unattested` IS DELIBERATELY ABSENT FROM §4's VOCABULARY**, and it is the word the first draft of this
contract listed first. It is *"not attested"* — which is **true of every member of the published set**,
including a record nobody managed to read. Forbidding it would be the exam requiring a change that makes
the sentence no truer, which is the shape `REVIEW-r84` named as *repair by the property, never by the
number*. Excluding it is what keeps §4 a list of claims that are **false of a member**, rather than a list of
words a reviewer disliked.

---

## §3 THE GROUND TRUTH IS THIS PACKAGE'S OWN CONSTRUCTION

Inherited verbatim from `gates/record-fault-truth` §3, for the same reason: an oracle is exempt from the rule
it enforces. **Which member of the published set a cell is exercising is decided by WHAT THIS PACKAGE DID TO
THE STORE**, never by asking a product function afterwards:

- **the VERDICT member** — a record that verified healthy immediately before, damaged by a raw statement from
  a second connection that affected ≥ 1 row, leaving every damaged cell **readable**;
- **the THIRD-STATE member** — the same, except the damage makes a cell the reader must scan **unreadable**
  (`24REC-P11`'s class). No DDL, no key, no live box, no adversary model.

The only product call used before the damage is `VerifyRecord`, and only to establish *healthy immediately
before*: a setup that starts broken has measured nothing. Nothing downstream re-asks a product function
whether the record attests.

---

## §4 THE FINDING VOCABULARY — A CLOSED LIST, AND WHY IT IS NOT A GREP FOR "CONTRADICTS"

🚨 **A GREP CANNOT TELL CODE FROM PROSE** (`24SPILL-P43`, and `g_rft_c…_test.go:224` is the standing proof —
the sole tree-wide hit for `Restore the record or re-provision the mission` is inside a **failure message**).
So this unit **never** greps source, and **never** asks whether two sentences contradict each other.

It measures an EFFECT and applies the vocabulary to a **mechanically isolated** substring:

1. drive the SAME reader with TWO members of the published set, changing nothing else;
2. the response is `PREFIX + <the published fault> + SUFFIX`, where `PREFIX`/`SUFFIX` are the reader's own
   **constants** — so they are, by construction, exactly the **longest common prefix and longest common
   suffix** of the two responses;
3. **the finding vocabulary is applied ONLY to that common part.** Text that differs between the two members
   is the fault sentence, which is the publisher's and travels with its member; it is out of scope here and
   `gates/record-fault-truth` owns it.

The vocabulary is every phrase that asserts **a completed check with a bad answer, or damage found**:

| phrase | why it is false of the third-state member |
|---|---|
| `does not verify` / `do not verify` / `no longer verifies` | asserts a verification ran and returned a bad answer. It did not run. |
| `walked` | asserts the chain walk happened. It did not start. |
| `tamper` / `tampered` | asserts an adversary. `RULING-H1-SCOPE` (b)'s members have none. |
| `edited` / `moved behind` | asserts rows changed. Nothing was found about the rows. |
| `forged` / `fabricated` | as above, in the operator's most alarming register. |

**THE VOCABULARY MUST BITE (`G-RFR-b`'s control).** If none of these phrases matched anywhere in the whole
measurement, the arm would pass for free — so it also requires the VERDICT member's **own differing** text to
match at least one of them. A list that catches nothing is a list that certifies nothing.

---

## §5 REFUSED GREENS

Each of these makes the defect's symptom go away and leaves the property false. Each is named so that a
future round does not have to rediscover why it was refused.

1. **Rewording `recordBacked` alone.** ⭐ **THE PROPERTY IS THE QUANTIFIER, NOT THE SITE.** This is the third
   time the `24REC` arc has fixed a sentence at the site in front of it — `24REC-P8` (one detector), `24REC-P10`
   (the other), `H-b88-1` (both, and `b89` had to find the second site itself because the ruling named one).
   `G-RFR-a` is the arm that refuses it: a second reader added next round inherits the defect by default and
   must red this unit, not join it.
2. **Deferring to `24REC-Q1`.** The radius is untouched by this finding. §2 separates the finding clause from
   the remedy clause and decides only the first.
3. **Authoring `H-b89-3`'s vocabulary arm over `publishRecordFault`'s call sites.** That is **precisely the
   census that missed this**. The useful half of `H-b89-3` is the reframing (a property about the CONSTANT,
   not about the sentence pair); its axis is the half that was wrong.
4. **Any arm that greps `gates/` or `cmd/scd` source text for a forbidden sentence.** §4.
5. **Hand-listing the readers in the graded table and calling that the census.** `G-RFR-a` compares the table
   against the package and reports INCONCLUSIVE if it cannot see the state's declaration at all.
6. **Moving the composed text into a package-level `const` or a helper.** §6.

---

## §6 THE ONE-HOP CLOSURE, AND ITS BOUNDARY

`G-RFR-a` censuses the functions that mention `recordFault` directly. A refactor that lifts the read into a
getter — `func (s *server) recordFaultText() string` — would leave the composing function mentioning
nothing, and the census would go quiet over a live composer. That is `REVIEW-r83`'s law (*reflection over
`*Store` cannot see a package-level func*) arriving on this axis.

So the census adds **one hop**: if a direct reader returns a value that can carry text (`string`, `*string`,
`error`, `[]byte`), its callers are composers too and must be graded. `recordBacked` returns
`http.HandlerFunc`, which cannot carry the fault's text, so it takes no hop at authoring time — the hop is
there for the refactor, not for today's shape.

⚠️ **DEPTH IS 1 AND THAT IS A KNOWN CEILING.** A getter behind a getter escapes. The arm prints the full
census every run so the ceiling is visible rather than assumed, and a deeper closure is the repair if it is
ever reached. Recorded here rather than left looking like a decision.

---

## §7 WHAT IS FROZEN

The arms may assume:

- `cmd/scd` is `package main` and cannot be imported — the census is `go/ast` over its source, and every
  behavioural claim is measured **through the shipped binary** (`go build ./cmd/scd`, real daemon, real HTTP,
  real token). `gates/worthalook` and `gates/record-wiring` already establish that idiom.
- the fault state is reachable at a **cold boot** (`cmd/scd/main.go:530` attests the store it is about to
  serve), so no live tamper and no running-box race is needed.
- `/v1/transparency` and `/v1/worthalook` are both wrapped by the reader under test. Driving two surfaces is
  a control that the text is the READER's and not one handler's.

The arms may **not** assume: which words the fixed sentence uses, how many members the published set has
beyond the two §3 constructs, or that `recordBacked` is still the only reader — that last one is the whole
point of `G-RFR-a`.

---

## §8 RECEPTACLE — findings against this unit

**Asked of the arms at authoring: *what would a defect look like that this cannot see?* Four answers, and
they are recorded here rather than left to be rediscovered.**

### §8.1 THE SURFACE AXIS IS A SAMPLE, NOT A CLASS
`G-RFR-a` obtains the READER axis from the package. The `surfaces` beside each reader in `rfrReaders` are
**hand-written by whoever adds the row**. ⭐ *A census is a class in one axis and a sample in the other*
(carry-up law, `r79`→`r82`) — and this is that sample. A reader whose composed text is observable only
through a surface nobody listed is graded by an arm that never drives it. The two surfaces listed for
`recordBacked` are a control that the sentence is the READER's and not one handler's; they are not a proof
that they are all of them.

### §8.2 A SECOND DISCRIMINATOR *INSIDE A READER* IS INVISIBLE HERE
This unit isolates the reader's constants as *the part that does not vary with the member*. A reader that
**branched** — one sentence for a verdict, another for the third state — would put its text in the varying
part, where this arm attributes it to the publisher and does not grade it. That is not a hole this unit
should close: `gates/L2.2` `G-L2.2j` and `gates/record-fault-truth` §2 already forbid a second discriminator
in `cmd/scd`, for a reason (*one symbol, one question, one cost*), and `b89` refused that same fix at the
publishers for exactly this reason (`REPORT-H-b88-1` §3). ⚠️ But the two properties are enforced by
different units and neither names the other, so a fix that reaches for the branch satisfies this unit and
breaks that one — and the message it gets back will be about `attestationOutcome`, not about this.

### §8.3 THE MEMBER AXIS IS THREE CONSTRUCTS, AND THE PROVER'S NAMED BLIND SPOT IS NOT ONE OF THEM
`SQLITE_BUSY` on a READ is unbuilt here (it needs an exclusive-lock holder for longer than
`busy_timeout(5000)`), and `AUDIT-FINDINGS-2026-08-11-PROVER119` names it as the shape that *"turns a
transient lock into a permanent verdict"* and survives a reword-only fix. It would land in the third-state
bin, so a fix that satisfies §1 covers it **by class** — but this unit does not **measure** it, and a claim
about the class is not a measurement of the member. `H-r85-1`'s ENOSPC member is a CLEAR (paid at prover 119:
it lands at `commit`, a WRITE, so it is never marked and never published) and is correctly absent.

### §8.4 ⚠️ `publishRecordFault`'s LOG HEADLINE CARRIES THE SAME FALSE CLAIM AND THIS UNIT DOES NOT REACH IT
`log.Printf("scd: RECORD DOES NOT ATTEST — %s. …")` (`cmd/scd/main.go:172`) is printed for **every** member,
including a record nobody read — and *does not attest* is a completed check with a bad answer, the same claim
this unit refuses at the reader. It is out of scope here because it is a **PUBLISHER's** constant, which is
`H-b89-3`'s and the owed `H-b88-2`'s axis, not the reader axis this unit was opened for.

🚨 **AND IT IS FROZEN BY THE EXAM.** `grep -rl 'RECORD DOES NOT ATTEST' gates/*/mutants/*.sh` returns
**four** accepted mutant scripts across **two** units (`record-wiring`'s `grec-c-…`, `grec-e-the-operator-is-
never-told`, `grec-e-the-verdict-is-logged-but-never-published`; `record-fault-truth`'s `g-rft-c1-…`), and
`G-REC-e` arm 3's phrase set **requires** `does not attest` to be present. So correcting that sentence rots
four anchors and reds an accepted arm, and leaving it costs nothing. **That asymmetry is a mechanical reason
a reword stops where it does, and it is the reviewer's to pay, not the builder's** — the re-anchor is
`gates/`. Recorded now so the next round does not read the exam's silence as the exam's agreement.

### §8.5 🚨 THE ARM IS SATISFIED BY SILENCE — THE FIFTH ANSWER, AND IT WAS THE BUILDER THAT FOUND IT
**MEASURED TWICE: `b90` (REPORT-24REC-P12 §4 HOLE 2) and again by the reviewer at acceptance (`r90`), the
same verdict to the millisecond of runtime — `ok 2.376s` with `recordBacked`'s constant PREFIX deleted
outright, so the 503 opens with the detector's raw sentence and says nothing about what the appliance did.**

⭐ **THE LAW THIS UNIT ENFORCES IS A CONJUNCTION AND EVERY ARM IN THE ARC GRADES ONE CONJUNCT.** *A
per-call-site constant says what the appliance DID, never what it FOUND* — the arc has only ever graded
*never what it found*. Nothing anywhere requires a reader to say anything at all, so **the cheapest way to
green this arm for any future member is to delete the sentence**, and the arm applies a gradient toward an
operator surface that states nothing. §8's four authoring answers all asked *what can a defect SAY that this
misses*; not one asked what it can OMIT.

**THE ASYMMETRY IS AN ARTEFACT OF THE INSTRUMENT, AND HALF OF IT IS CERTIFIED.** The isolation needs a
differential, so deleting the part this arm does NOT grade (the detector's varying sentence) destroys the
precondition and reds — `mutants/g-rfr-b-the-detectors-sentence-is-dropped.sh`, accepted at `r90`. Deleting
the part it DOES grade leaves it green. The arm is blind in exactly the direction it grades.

**NOT REPAIRED HERE, AND THE REFUSED REPAIRS ARE NAMED** so that a later round argues with the reasons rather
than rediscovering them:
- **a non-empty-constant assertion** — does not even catch the measured probe (the suffix survived it), and
  a length floor is a fixture-scaled constant (`REVIEW-r84`: repair by the property, never by the number);
- **a REQUIRED-phrase list** — flatly contradicts §7 (*the arms may not assume which words the fixed sentence
  uses*), is `REVIEW-r80`'s gate-that-agrees-with-the-fix, and is `REVIEW-r89`'s anchor-on-a-sentence rot in
  gate form: it would red on every honest reword;
- **a cross-channel overlap floor** (require the reader's constant to share text with the publisher's log
  constant) — a threshold with no natural scale, i.e. the first bullet wearing a differential.
- ⭐ **WHY IT IS NOT MERELY A MISSING ARM HERE:** the property is *the operator must be told what the
  appliance DID*, which is a claim about INFORMATIVENESS, not about truthfulness — §1 is true of a deleted
  constant, **vacuously**. Widening §4 to grade it would make this unit answer a question it was not opened
  for with an instrument that cannot see it. The nearest owner is the SENTENCE axis (`24SPILL-P46`, REVIEWER
  lane, queued: the measured shape there is an operator surface handed raw engine text — which is precisely
  what the deleted prefix produces), and the honest statement is that **the positive conjunct is unowned by
  any unit in the tree.**

**RECORDED AS THE REVIEWER'S OWN ERROR AT AUTHORING** (`REVIEW-r90` §4). The channel that found it is the
builder's `## HOLES`, measured rather than suspected, on a hole in the reviewer's own arm.
