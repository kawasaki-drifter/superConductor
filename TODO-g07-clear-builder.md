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

## HOLES

*(filled during the pass; see `REPORT-*.md`)*

- **H1 — `greenWord` judges the TOKEN, not the CLAIM, and `G0.7`'s own comment says the opposite.** Filed
  in the report as an argued observation about a frozen gate. Not fixed here: `gates/` is not mine.
