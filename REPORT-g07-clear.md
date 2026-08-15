# REPORT — `G0.7` cleared, the eight `g07` mutants certify again, and the shelter my fix moved into

**HEAD at start:** `d1cb957d` (REVIEW-r134). **Landed:** `c2165f6f` + this file.
**Scope:** `REVIEW-r134` §8 item 1 — the whole of the builder lane this round. No un-built unit is gated
(`BUILD-QUEUE.md` Q1/Q2 are recorded LANDED AND CONVERGED; queue items 2–5 are reviewer/operator), so this
report closes the pass rather than a unit.

---

## 1. WHAT I BUILT

**One line of `justfile`, one comment beside it.** The `24TRIP-P20` landing put this inside the `tripwire`
recipe's **executed block**:

```
echo "  CANNOT ANSWER (exit 2) — the census could not observe; a summary it cannot make is not green."
```

`G0.7` forbids a hand-printed line there that carries a green-word. Reworded to **`is not a pass.`** The
census still runs FIRST, still aborts, and the other eleven lines of the three-remedy help text are
untouched — no design change, exactly the remedy the reviewer recorded in
`gates/citation-routing/CONTRACT.md` §7.

**The comment is the other half and it is not decoration.** The constraint is invisible where it bites: the
next author writing help text in that recipe reaches for the word again, and — per §3 below — nothing that
runs per round would tell them. A `#` line is skipped by both `executedBlockProblems` and `detProblems`, so
the comment may print the word the line may not. That asymmetry is worth stating out loud.

## 2. GATE STATE — BY RUN

```
$ go test -tags gate -count=1 -run 'TestG07_' ./gates/D0/     (before)  → FAIL, the line quoted verbatim
$ go test -tags gate -count=1 -run 'TestG07_' ./gates/D0/     (after)   → ok  3.598s
$ go test -tags gate -count=1 ./gates/D0/                               → ok  363.647s   (whole package)
$ sh scripts/citations.sh --check ; echo $?                             → cited=271 resolving=266
                                                                           declared=0 violations=0, 0
$ just tripwire                                                         → census FIRST, GREEN, exit 0
$ SC_CITATIONS_ROOT=/tmp/g07probe just tripwire                         → census aborts, exit 1, help text
                                                                           renders (see §4)
$ sh scripts/mutants.sh --apply-all gates/D0 ; echo $?                  → 102 RED / 102 recorded, 0
```

**The mutant pass is the point of the exercise, not the gate turning green.** Measured over the committed
tree at `c2165f6f`:

| | |
|---|---|
| recorded mutants in `gates/D0/mutants/` | **102** |
| `RED` | **102** |
| `INCONCLUSIVE` | **0** (was **8** — every `g07-*`) |
| `SELF-MUTATION` / `NORUN` / `DEFERRED` | 0 |
| exit | **0**, `MUTANT PASS: every recorded mutant made its gate RED` |
| `git status` before and after | empty |

All eight `g07-*` mutants report RED against `TestG07_EveryExecutedTripwireIsCounted`, each GREEN before its
mutation. **`G0.7` is a certified gate again and `G0.3c` — red only because it was carrying the eight — is
green in the whole-package run above.**

**I committed the reword BEFORE the pass** (r134 E5: `apply_one` grades an uncommitted worktree as
`SELF-MUTATION`). The tally above is from a second, fully-captured run; the first run's exit code was eaten
by a pipe and I did not want to report a number I had not read.

## 3. THE ABORT PATH, DRIVEN

A help text only renders when it fires, and a rewording verified by the gate alone is verified by a string
scanner. I planted a tree (`OPEN-FINDINGS.md` plus one file citing an id with no row), pointed
`SC_CITATIONS_ROOT` at it, and read the transcript. The census refused (`CANNOT ANSWER`, exit 2), the
tripwire aborted at exit 1, and the reworded line printed — **the branch that fired is the one the sentence
I changed describes.** Probe removed; `git status` clean.

---

## HOLES

**1 — `greenWord` JUDGES THE TOKEN, AND `G0.7`'S OWN COMMENT SAYS IT JUDGES THE CLAIM.** The gate's
comment (`g07_tripwire_observation_test.go:456–462`) records `24TRIP-P7`'s law — the first rule keyed on
the `->` glyph, *"a formatting convention doing the work of a claim"*, so a second rule was written to key
on the **claim**: *"any hand-printed line in the executed block carrying a green-word is asserting an
observation."* **A line carrying a green-word inside a negation is asserting the opposite**, and the
implementation cannot tell the two apart. The de-glyphing fixed one proxy and installed another one level
down.

**And the near-miss was already in the file, already carved out — for its instance, not for its class.**
`justfile:416` prints `NOT a pass.` in the screen-locked seal message, and `greenWord`'s own comment names
it: the matcher is case-**sensitive** precisely so that *"the sentence that exists to say a skip is not a
pass"* is not flagged. So the author met a negation carrying a green-word, and solved it by choosing a
lexical property that happened to spare that one sentence.

**Which means my fix is the same accident, and I am saying so rather than letting the green imply
otherwise.** `is not a pass.` survives for exactly the reason `NOT a pass.` survives — it is lowercase, and
the matcher's uppercase tokens miss it. **I did not remove the false positive; I moved my sentence into the
shelter the seal line was already standing in.** The next author who writes a negation with the word
`green`, or one with `EXECUTED`, gets the same red and no hint why. *Not fixed here: `gates/` is not mine,
and this is an argument for the reviewer, not a patch.* If it is worth closing, the shape is a rule that
reads the sentence's polarity, or an explicit carve-out for the help-text block — and both are gate design.

**2 — THE EXECUTED BLOCK CHANGED MEANING AND THE RULE DID NOT, AND THIS IS MEASURED, NOT ASSERTED.**
Hand-printed lines in `tripwire`'s executed block, counted mechanically:

| | `d70e73d3` (before the landing) | now |
|---|---|---|
| hand-printed lines | 25 | 40 |
| of those, not index lines | ~21 | ~36 |

**Prose was already there — so "the block only held index lines" would have been a false claim, and I
checked before making it.** What is new is its *subject*. Every non-index line before the landing was about
tripwires and observations: the `UNREACHABLE` annotations, the seal's hand-certification procedure, the
revival conditions. The fifteen new lines are the first prose in that block about **a different subsystem**,
addressed to **a different reader** — remedy instructions for whoever wrote a citation. `G0.7`'s rule was
authored over a block where every hand-printed line was a claim about an observation, and that premise is
what makes *"carrying a green-word = asserting an observation"* sound. **The premise stopped holding at
`19bf8fa3` and the rule did not notice.** This is the same shape one artefact over: `G-CIT-h` **requires**
the census to abort first, so it forces this text into the executed block, and `G0.7` governs what text may
live there. Neither contract mentions the other. **The interaction is the defect, not either gate.**

**3 — THE RED WAS UNOBSERVABLE PER ROUND IN BOTH DIRECTIONS.** The reviewer deferred this as queue item 2
and I have one thing to add to it. `G0.7` is not in `just tripwire`'s observed subset, so the per-round
green signal was green over it for four commits. The aggregate that *does* contain `G0.7` is `just gates` —
and `just gates` is **expected-red** and stays red until every unit is built (`PROMPT-BUILD` §4). So a fresh
red in `gates/D0` is camouflaged in the one target that covers it and absent from the one target that is
read. **That is `24GATE-P1`'s finding — the only tree-wide "every gate is green" signal is 0 true / 3 false
/ 3 intended — with a fourth instance now measured**, and it is why "run the whole check over the live tree"
(r134 E1) is not sufficient on its own: the check ran, and its red had nowhere to be seen.

**4 — I RAN THE WHOLE PACKAGE, NOT THE ARM I TOUCHED, AND IT COST SIX MINUTES.** `gates/D0` takes ~364s.
Recording it because the temptation to run `-run 'TestG07_'` alone and call it done is exactly r134's E1 at
builder scale, and the only reason I know `G0.10` (which reads the same executed block for MEMBERSHIP) is
undisturbed is that I paid it. **No new hole; a cost worth having on the record** if anyone later proposes
narrowing the builder's obligation to the arm named in the queue item.

---

## WHAT I THINK IS WRONG IN A FROZEN FILE

**Nothing that blocks, and one thing recorded above.** HOLE 1 is an argued defect in `G0.7`'s
`greenWord`, and I did not touch it. `gates/` is not mine — including, per `PROMPT-BUILD` §3, its comments.
The reviewer's framing (*"a false positive of `G0.7`; it is red all the same, and `G0.7` is frozen"*) is
correct and I implemented the remedy it named. My addition is that **the false positive has a class, the
class has a second member already in the file, and my own fix is a third** — which is the part a green gate
will not say.

**`gates/citation-routing/CONTRACT.md` §7 is now discharged** and says so only in this report: the row is
the reviewer's to close.
