# TODO — clear `G0.7` (r134 queue item 1, BUILDER lane)

**Unit:** none new. This is the head of `REVIEW-r134` §8: the `24TRIP-P20` landing (`19bf8fa3`) left
`gates/D0` `G0.7` RED, and `G0.3c` red carrying it. No un-built unit is gated; `BUILD-QUEUE.md` Q1 (L0.5
slot-swap) has no `gates/` contract authored, so it is not startable. This pass is the named remediation.

## THE STATE, MEASURED AT HEAD `d1cb957d`

```
$ go test -tags gate -count=1 -run 'TestG07_' ./gates/D0/
--- FAIL: TestG07_EveryExecutedTripwireIsCounted (3.60s)
  a hand-printed line in the executed block claims `green` — a green claim not made by the observer is a
  forged observation, glyph or no glyph: echo "  CANNOT ANSWER (exit 2) — the census could not observe; a
  summary it cannot make is not green."
```

**One problem reported, not two.** `executedBlockProblems` accumulates every problem it finds into one
slice and the gate prints all of them, so this is the ONLY offending line in the executed block — the
other eleven `echo` lines of the census abort carry no green-word (`green`, `EXECUTED`, `--- PASS`,
`PASSED`, all case-sensitive per `greenWord`).

## THE ITEMS, IN ORDER

1. **[BLOCKING] Reword `justfile:172`** so the census abort's `CANNOT ANSWER` line does not carry the
   token `green`. Meaning must survive: exit 2 is a refusal to observe, and a refusal is not a pass.
   Verify by run: `go test -tags gate -count=1 -run 'TestG07_' ./gates/D0/`.
2. **Leave a comment at the site naming the constraint.** The rule is invisible where it bites — the next
   author writing help text in `tripwire` will reach for the word again, and `just tripwire` is green over
   the red (r134 §0). A `#` comment is skipped by both `executedBlockProblems` and `detProblems`, so the
   comment may say the word the line may not.
3. **Whole-package run** `go test -tags gate -count=1 ./gates/D0/` — the reword must not disturb `G0.10`
   (same executed block, read for MEMBERSHIP) or any other D0 arm. *This is r134's own E1 law applied to
   myself: run the whole check over the live tree, do not reason about the one arm I touched.*
4. **COMMIT before `--apply-all`.** r134 E5: `apply_one` grades an uncommitted worktree as SELF-MUTATION
   and the pass certifies nothing.
5. **`sh scripts/mutants.sh --apply-all gates/D0`** — the eight `g07-*` mutants must stop reporting
   `INCONCLUSIVE` and report RED. Until they do, `G0.7` is an uncertified gate.
6. **`G0.3c` green by run**, which is the meta-gate that was red carrying the eight.
7. **`just tripwire`** — must stay green AND the census must still abort first with its help text intact.
8. **`sh scripts/citations.sh --check`** — the reworded line still lives in a file the census walks.

## STATE — ALL EIGHT ITEMS DONE at `c2165f6f`

1–2 ✅ reworded to `is not a pass.` + comment at the site · 3 ✅ `./gates/D0/` ok 363.647s · 4 ✅ committed
first · 5 ✅ `--apply-all` **102 RED / 102 recorded, 0 INCONCLUSIVE** (was 8), exit 0 · 6 ✅ `G0.3c` green in
the package run · 7 ✅ `just tripwire` green, census first · 8 ✅ `violations=0`.

## HOLES — all four argued in `REPORT-g07-clear.md`

- **H1 — `greenWord` judges the TOKEN, not the CLAIM, and `G0.7`'s own comment says the opposite.** The
  near-miss was already in the file (`justfile:416` `NOT a pass.`) and was carved out for its instance by
  choosing case-sensitivity. **My fix survives by the same lexical accident, not by being a different kind
  of sentence.** Not fixed here: `gates/` is not mine.
- **H2 — the executed block changed SUBJECT at `19bf8fa3`** (25→40 hand-printed lines; the new ones are the
  first prose there about another subsystem), and `G0.7`'s premise — every hand-printed line is a claim
  about an observation — stopped holding. `G-CIT-h` forces the text into that block; `G0.7` governs it;
  neither contract mentions the other.
- **H3 — the red was unobservable in both directions:** absent from `just tripwire`, camouflaged in
  `just gates` (expected-red until every unit is built). A fourth measured instance of `24GATE-P1`.
- **H4 — running the whole package cost ~364s** and is the only reason `G0.10` is known undisturbed.
  Recorded against any future proposal to narrow the builder to the arm named in the queue item.
