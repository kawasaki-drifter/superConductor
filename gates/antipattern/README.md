# `gates/antipattern` — the executable enforcement of `docs/04`

**The catalogue is `docs/04-ANTIPATTERNS.md` and is not repeated here.** *A spec that disagrees with its own
task list is worse than no list, and two copies of a catalogue is how that starts.*

**`docs/04` owns the knowledge. This owns the checks** — mechanical, tree-wide, every commit, forever. Not
per-deliverable, and they never expire.

## What is mechanically enforceable, and what is not

| Enforced here | |
|---|---|
| **#3 / #4** | no flag meaning *declared but not real* |
| **#8** | no exported production predicate whose body is a constant — *a predicate that cannot say "no" is not a predicate* |
| **#11 / #12** | no exported symbol whose only callers are `_test.go` — **and, since r60, that the standing set of them does not MOVE** (see below) |
| **fake controls** | no `\|\| true`, no silently-passing recipe |
| **zoning** | Python only in `ingestion/` and the sandbox — the core is Python-free, and the self-heal reasoning depends on it |

| Not mechanically enforceable | Caught instead by |
|---|---|
| **#1** the test injects the missing piece | the mutant rule + *field-real* |
| **#9 / #10** vacuous gate · gate measures a proxy | **the mutant rule.** That is what it is for. |
| **#15** the doc says built | `/v1/status` generating its own truth (`gates/D0`) |
| **#5** a comment asserting behaviour the code lacks | **nothing.** |

## A03 is COMMITTED RED, so a second gate carries its signal (r60, `24SPILL-P21`)

`TestA03_NoTestOnlyExports` is red at HEAD and is **meant to be**: it is the
governance-precedes-consumer ledger, its predicate is *at least one production caller*, and it discharges one
entry at a time as things get wired. **A verdict that cannot change cannot report a change.**

`24SPILL-P21` measured what that costs. A one-line product mutation in `cmd/scd` that **compiles** — the
compute handler no longer rebasing the jail onto the tree it destroys — restores two closed HIGH findings,
leaves **64 of 65** exam packages `ok`, and its **only** trace anywhere in the exam is this ledger going from
14 entries to 15, inside a failure body a human would have to count by hand.

So `g_a03_ledger_test.go` asserts the ledger's **membership**, frozen and keyed `<pkg dir>/<Name>`. It is
GREEN when the set is unchanged and RED — naming the entries and the **direction** — when it moves. Both
directions red: an ADDED entry is the regression; a REMOVED entry is good news and still reds, because a
governance ledger that shrinks silently is the same defect facing the other way.

⭐ **A PERMANENTLY-RED LEDGER CANNOT CARRY A SIGNAL — GIVE IT A GREEN NEIGHBOUR THAT CAN.**

One census, not two: `a03DeadSet` was extracted verbatim out of A03 and is shared (`24TRIP-P6`'s defect is
two lists that can drift). A03's own assertion and failure text are unchanged apart from printing its size.

## The honest gap

**#5 has no check and cannot have one.** A comment can always claim what the code does not do.

That is exactly why `docs/03-METHOD.md` says **comments are not evidence and carry no weight in review**, and
why the status ledger reports **first execution** rather than asking anyone. The gap is written down rather
than left to look covered.
