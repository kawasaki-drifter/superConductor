# TODO — 24GROUND-P37 / SUP-2 (builder)

Reviewer authored `gates/grounding-support/CONTRACT.md` §5-§7 (uncommitted at session start, found already
in the working tree) + `G-SUP-i/j/k` in the test fixture. RED at HEAD:
- `G-SUP-i`/`G-SUP-j` (genitive/PP alternation) must ADMIT — condition (3)'s bigram-adjacency check refuses
  them today.
- `G-SUP-k` (disguised two-entity relation inversion) must stay REFUSE — already green, regression floor.

## Plan

1. Add a fallback discriminator to `sentenceBacksClaim`'s condition (3): when the ordinary claim-bigram-vs-
   chunk-bigram check fails, ALSO try "does the claim equal the chunk's own token sequence with exactly ONE
   contiguous block relocated, everything else held byte-identical" (`admitsBlockRelocation`). No vocabulary,
   no hardcoded attribute-noun list (G-SUP-j's closed-over-a-class requirement) — pure token-sequence
   combinatorics, same posture as condition (5)/(6)'s "read off the sentence, not a lexicon" design.
2. Hand-verified against all 13 fixture rows before writing code (see reasoning trail — not re-derived here).
   Confirms: G-SUP-d and G-SUP-k have NO valid block-relocation split (their "remainder" never re-appears as
   a literal contiguous run in the chunk once any candidate block is excised) — the algorithm never flips a
   true relation inversion. G-SUP-i/j both have exactly one: the ENTITY block relocates; the ATTR+VALUE
   remainder is literally contiguous in the chunk both before and after excision.
3. Implement, run `go test -tags gate ./gates/grounding-support/` (scoped, not `./gates/...` — D0 destructive
   reset risk, CLAUDE.md).
4. Regression-check every OTHER unit that also exercises `sentenceBacksClaim`/`ChunkBacksClaim` — this is a
   shared function many gates consult, and the new fallback ADDS admits, so it can only ever turn some other
   unit's REFUSE fixture into an ADMIT if that fixture happens to have the same block-relocation shape. Run
   each `gates/grounding-*` unit and `gates/L1.3` (fixture, not livegate) scoped.
5. Run tripwires (`citations.sh`, `lineage.sh`, `TestG09`).
6. Commit.

## OUTCOME (2026-09-21)

Condition-(3) fix (`admitsBlockRelocation`) built, verified correct in isolation, zero regressions across
every `gates/grounding-*` + `entail-*` + `provenance-class-closure` unit + `gates/D0` TestG09 (see
`REPORT-24GROUND-P37-builder.md` for the full sweep). `G-SUP-i`/`G-SUP-j` remain RED: both fixture chunks
carry a trailing "under standard/full load" clause that condition (6) (`dropsScopeAdjunct`, 24GROUND-P16)
independently refuses when dropped — a mechanism `CONTRACT.md` never names, and one that `G-SUP-i`'s chunk
(the verbatim `coolant-spec.txt` corpus sentence) shares with `gates/grounding-frame-position`'s
already-accepted `b1T_trailing_shipped` row, which freezes the SAME drop to `backs: false`. Filed as
`ops/conductor/DECISIONS-PENDING.md` D-12 rather than resolved unilaterally (touching condition (6) would
risk breaking that other unit's frozen row; CONTRACT.md has no authority over it either way). Stopping here
per PROMPT-BUILD.md §3 ("if a gate is wrong, say so with the argument, and stop").

## HOLES

- The discriminator requires an EXACT (byte/token-identical) literal match of both the relocated block and
  the remainder against the chunk's token sequence. This is a strong constraint and I could not construct a
  false-admit for a genuine relation inversion by hand (tried multiple splits against both G-SUP-d and
  G-SUP-k, see reasoning trail) — but I have not PROVEN no such sentence exists. A sentence whose predicate
  appears twice with genuinely symmetric surrounding tokens (a contrived, not corpus-realistic shape) is the
  named ceiling; flagged, not fixed, per this codebase's "measured ceiling, not proven complete" convention
  used throughout conditions (4)-(6)'s own comments.
- CONTRACT.md §1 (this pass's second finding, folded into P37): the NLI specialist is not activated under the
  self-provisioned loadout, so `activateEntail()`'s silent-no-log branch means every livegate run has been
  exercising the lexical veto, not the "meaning-aware" one CLAUDE.md's Current State section names as owed.
  That wiring gap is NOT this unit's gate and is out of scope for this builder pass (CONTRACT §1 defers it
  explicitly as a second candidate fix axis, reviewer's call).
