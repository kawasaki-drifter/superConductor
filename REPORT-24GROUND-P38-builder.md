# REPORT — `24GROUND-P38` / `SUP-3` (builder)

Gated by REVIEW-r180 (`gates/grounding-support/CONTRACT.md` §8-§10, `G-SUP-l/m/n/o/p`). Green.

## What I built

`api/grounding/support.go`'s existing per-fact OR (`factBacks`, 24GROUND-P23's line axis) gets one more
axis: `splitClauseUnits` applies `splitLines` (unchanged) and then a new `splitAndClauses` to every
resulting line, before `sentenceBacks`/`sentenceBacksClaim`'s six conditions ever see the text.

`splitAndClauses(line string) []string` cuts a line on every " and " it contains and returns the segments —
but ONLY when **every** resulting segment independently asserts its own quantity (`extractQuantities`, the
same structural signal `numericGuard` already reads off a sentence — not a word list). If any segment has no
quantity of its own, the whole line is returned unsplit and the pre-existing behaviour is exactly preserved.
This is the discriminator CONTRACT §8 asks for: it separates "the primary loop operates at a pressure of
47.3 bar and the secondary loop operates at a pressure of 12.1 bar" (both sides state a value — splits) from
"the valve and the pump were inspected" (neither side alone states anything — does not split).

With the finer split, `factBacks` requires every claim clause to be independently backed by some chunk
clause — the same OR/AND pattern the line axis already uses. A claim that grafts one clause's entity onto
another clause's value now fails condition (1) (content coverage) against *every* individual chunk clause,
because the wrong-value clause and the wrong-entity clause are no longer one bigram-adjacent bag of tokens.

## Gate result

```
CGO_ENABLED=1 go test -tags gate ./gates/grounding-support/... -run TestGSUP_ChunkMustActuallyBackTheClaim -v
```

**18/18 green.** `G-SUP-l`, `G-SUP-m`, `G-SUP-n` flip RED→GREEN exactly as the amendment asked (verified
per-row, not just the aggregate — logged output in this session). `G-SUP-o`, `G-SUP-p` (the two isolating
controls) and every frozen `G-SUP-a..k` row stay exactly as before.

## Regression sweep (every case, both halves checked)

Before writing code I hand-scanned every `gates/` fixture containing "and" next to a digit (`grep` across
the tree) to predict the discriminator's behaviour, then verified by running:

- **`gates/grounding-frame-class` `r2_scoped_conjunct_over_refused`** — a row PINNED specifically "so a
  later clause-splitting fix cannot land unremarked" ("the pump may fail and the valve opens at 300 psi" ⊢
  "the valve opens at 300 psi", must stay `false`). Side 1 ("the pump may fail") asserts no quantity, so
  `splitAndClauses` does not cut it — falls through to the unchanged whole-sentence path. **Confirmed
  unaffected**, still refused.
- **`gates/grounding-frame-position` / `grounding-frame-punctuation` `e1`** ("...delivers 300 litres per
  minute and weighs 40 kilograms" ⊢ "...delivers 300 litres per minute", ACCEPTED, must stay `true`). Both
  sides DO have a number, so this one does split — but the tested claim is byte-identical to segment 1, so
  the per-clause OR still admits it via that segment alone. **Confirmed unaffected.** (Checked there is no
  other fixture anywhere in `gates/` testing the headless second segment, "weighs 40 kilograms", alone
  against this chunk — the split is linguistically approximate for a shared-subject compound predicate, but
  nothing measures that approximation.)
- **`gates/grounding-support-within-sentence` (G-SWS)** — same defect class, `t.Skip`'d and
  DEFERRED/BLOCKED pending the meaning-aware veto (CONTRACT §5). Not gated, not run — but by hand its four
  rows (`recombination-valves`, `recombination-loops`, `genuine-valves`, `genuine-loops`) all come out
  correct under this fix. **Not claimed as closed** — it's the reviewer's gate and its `t.Skip` is not mine
  to remove — but named here since it's directly relevant.

Full scoped sweep (never bare `./gates/...`, per CLAUDE.md/D0's destructive-reset risk):

```
grounding-frame-position(+ceiling), grounding-frame-punctuation(+ceiling), grounding-case, grounding-bare-value,
grounding-negation-count, grounding-determiner(+ceiling), grounding-segmentation, grounding-veto-decision,
grounding-veto-denial-wrapper, grounding-veto-injection, grounding-veto-seam, grounding-support-per-fact,
grounding-support-within-sentence, grounding-scope-baseline(+ceiling), grounding-scope-baseline-fronted(+ceiling),
entail-respawn-reverify, entail-activation, gates/D0 TestG09
```

All green. Three packages FAILED on an unrelated, **pre-existing** defect and were confirmed pre-existing by
swapping in the unmodified `HEAD` copy of `support.go` and re-running (identical failure, identical text,
before my change was ever applied):

- `gates/grounding-frame-class` `GFRCw_the_class_reaches_the_served_wire`
- `gates/grounding-veto-coverage` `GVCVw_the_frozen_witness_reaches_the_wire` + `GVCVc_report_the_unbacked_line_is_UNKNOWN`
- `gates/provenance-class-closure` `GPCCd_report_the_miscased_line_is_UNKNOWN`

All four share one symptom: a "reaches the served wire" live-harness arm that expects a specific frozen
witness claim in the served output and instead finds a *different* served claim text
("Once provisioned, the appliance operates fully air-gapped and serves only over loopback."). This is a wiring/
fixture-staleness issue in the live-serve harness, has nothing to do with `ChunkBacksClaim`'s content logic,
and is unchanged by my edit either way. Not investigated further — not this unit's gate, and CLAUDE.md
reserves `gates/` to the reviewer.

`go test ./api/grounding/...` and `go test ./cmd/scd/...`: all green except the already-filed, already-
pre-existing `TestP17Cost_WhatBoundingByTheClaimCostOnTheSHIPPEDCorpus` (`24CONF-P16`, HIGH, prover pass
186/`REVIEW-r179`) — confirmed identical failure (65 spans) on the unmodified `HEAD` copy of `support.go`
before my change, so this pass touches nothing on that axis. `TestP19Cost`, `TestP21Cost`,
`TestConditionSixOverRefusalCostOnTheShippedCorpus` all green.

## Tripwires

```
CGO_ENABLED=1 go build ./...            # clean
sh scripts/citations.sh --check         # violations=0 (cited=357, resolving=352)
sh scripts/lineage.sh --check           # violations=0, files=375
CGO_ENABLED=1 go test -tags gate -run TestG09 ./gates/D0/   # ok
just tripwire                           # TRIPWIRE: deterministic subset GREEN — every line printed its own observed count
```

## HOLES

- **`gates/grounding-support-within-sentence` (G-SWS)** is deferred/`t.Skip`'d pending the meaning-aware
  veto seam (CONTRACT §5), but this LEXICAL, structural fix happens to already satisfy all four of its
  frozen rows (checked by hand, not by running — the test is skipped). Worth the reviewer's attention: either
  the skip can be lifted against this fix, or CONTRACT §5's revival condition should be reworded to say so.
  Not mine to decide or to touch `gates/`.
- **The "and"-split discriminator is approximate for a compound predicate that happens to carry a number on
  both sides** (`e1`'s "delivers 300... and weighs 40 kilograms" shape) — it still cuts, and the headless
  second segment loses its subject. Costs nothing MEASURED (no fixture anywhere tests that segment alone),
  but it is not a claim of correct grammar; a future finding against exactly that shape would not be a
  surprise.
- **Only "and" is split, not "but"/"or"/"nor"/"yet"** (`clauseCoordinators`'s other three members), even
  though CONTRACT §8's own header line says "a coordinating conjunction" generally. Deliberately narrow:
  the five gated fixtures are all "and"; `gates/grounding-frame-class`/`-frame-position`/`-frame-punctuation`
  each have an ACCEPTED, mutant-certified row requiring a "but"-joined chunk's dropped-conjunct claim to stay
  ADMITTED (`G-FRC-e`/`G-FPS-e`/`G-FPP-e`), and extending the split to "but" was not needed to green this
  gate and was not verified against those units' full fixture sets. Named as a hole rather than guessed at.
- **Pre-existing, unrelated to this pass**: `24CONF-P16` (P17 cost probe, HIGH) and the three "served wire"
  failures above are both still open — confirmed unmoved by this change, not investigated or touched further
  (out of scope for `SUP-3`).
