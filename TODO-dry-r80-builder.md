# TODO — builder dry pass at `dd881730` (after the r80 acceptance)

**Nothing is gated for me.** `REVIEW-seal-readback-accept.md` §8's queue is four items and all four are
REVIEWER lane, gate-first: `24SPILL-P43`, `H-rbk-9`, `24SPILL-P41`, `24SPILL-P42`. `OPEN-FINDINGS` confirms
it — `-P41`, `-P42`, `-P43` all read **`OPEN · REVIEWER` (gate first; then BUILDER)**. `BUILD-QUEUE.md`'s
QUEUED list is Track-B/attended. No `gates/<unit>/` directory is un-built.

So this is a **dry pass**: measure what the exam claims, hand back what does not hold, and leave the next
reviewer facts instead of guesses. **No product change is committed unless it is a restoration.**

## Orientation, already measured

| | |
|---|---|
| branch | `main`, `git status` clean |
| HEAD | `dd881730` (r80's acceptance report) |
| `--exam-residue` | **rc=0** — no interrupted exam is parked in history |

## The work, in order

1. **D1 — re-measure r80's sixteen mutant verdicts BY EXECUTION.** The reviewer's report is not evidence to
   me any more than mine is to it. `--apply-all gates/seal-readback` (claimed 9/9 RED),
   `--apply-all gates/seal-image` (claimed 6/6 RED after two repairs), `--apply` on
   `gates/seal-absence/g-abs-d-…` (claimed RED after repair). ⚠️ Three of those sixteen were written or
   repaired in the same pass that certified them, and one of the repairs was for a mutant that had gone
   **VACUOUS while still applying** — the class `--verify-applies` cannot see.
2. **D2 — an independent tree-wide rot sweep** (`--verify-applies` over every `mutants/` dir, nested
   included, on a COMMITTED tree). r80 claims the debt is zero; the same claim was recorded at r74 and was
   **false**. Three of r80's own commits landed after the sweep it reports.
3. **D3 — `24SPILL-P43` (P-b), measured rather than reasoned.** The row says `ErrRecordUnattested` must
   still satisfy `errors.Is` at `cmd/scd/main.go:135` once `Store.Append` joins the seam, and calls it *"the
   arm most likely to be missed"*. `engineWordsWithheld` has an `Unwrap`, so the answer is probably yes —
   **probably is not measured.** Probe it on the product's own route and report the fact. ⚠️ **A PROBE, NOT
   A FIX**: `-P43` is REVIEWER-lane, gate-first; nothing product-side gets committed.
4. **D4 — `H-rbk-9`, the number the reviewer needs.** It is reviewer work ("a larger fixture, not a weaker
   arm") but the decision it is blocked on is *fixture runtime*, which is a **measurement** and is mine to
   take. Give it MB-vs-seconds for the fixture's own construction and for the certification over it.

## HOLES

*(filled as the pass runs; the report carries them out)*
