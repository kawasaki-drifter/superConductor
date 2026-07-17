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
| **#11 / #12** | no exported symbol whose only callers are `_test.go` |
| **fake controls** | no `\|\| true`, no silently-passing recipe |
| **zoning** | Python only in `ingestion/` and the sandbox — the core is Python-free, and the self-heal reasoning depends on it |

| Not mechanically enforceable | Caught instead by |
|---|---|
| **#1** the test injects the missing piece | the mutant rule + *field-real* |
| **#9 / #10** vacuous gate · gate measures a proxy | **the mutant rule.** That is what it is for. |
| **#15** the doc says built | `/v1/status` generating its own truth (`gates/D0`) |
| **#5** a comment asserting behaviour the code lacks | **nothing.** |

## The honest gap

**#5 has no check and cannot have one.** A comment can always claim what the code does not do.

That is exactly why `docs/03-METHOD.md` says **comments are not evidence and carry no weight in review**, and
why the status ledger reports **first execution** rather than asking anyone. The gap is written down rather
than left to look covered.
