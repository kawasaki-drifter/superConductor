# TODO — `24GROUND-P38` / `SUP-3` (builder)

Gated by REVIEW-r180 (`gates/grounding-support/CONTRACT.md` §8-§10, `G-SUP-l/m/n/o/p`). RED at HEAD:
`splitSentences` draws no fact boundary at a coordinating "and" joining two independent finite clauses
within one sentence, so a claim can graft one clause's entity onto a different clause's value and still be
admitted (condition (3)'s bigram-SET check, and separately `SUP-2`'s `admitsBlockRelocation` fallback).

## Read

- `gates/grounding-support/CONTRACT.md` §8-§10 (the amendment, not `support.go` first — reviewer's
  measurement stands on its own).
- `api/grounding/support.go`: `ChunkBacksClaim` → `factBacks` → `splitLines` (the existing per-fact OR
  axis, 24GROUND-P23) → `v.sentenceBacks` → `Entailer.Entails` → (lexical) `sentenceBacksClaim`
  (six conditions, condition (3) is where the bug and `SUP-2`'s fallback both live).
- `gates/grounding-frame-class` `r2_scoped_conjunct_over_refused` — a PINNED regression floor placed
  explicitly so "a later clause-splitting fix cannot land unremarked": chunk "The pump may fail and the
  valve opens at 300 psi." / claim "The valve opens at 300 psi." MUST STAY REFUSED. A naive split-on-"and"
  would flip this (the hedge "may" scopes only the first conjunct; parity is sentence-wide, so refusing it
  is fail-safe over-refusal, deliberately out of scope per that gate's own row).
- `gates/grounding-frame-position`/`grounding-frame-punctuation` `e1` ("The pump delivers 300 litres per
  minute and weighs 40 kilograms." ⊢ "The pump delivers 300 litres per minute.", `backs: true`, ACCEPTED
  content floor) — a compound PREDICATE sharing one subject, joined by "and". Must stay admitted.
- `gates/grounding-support-within-sentence` (G-SWS) — same defect class, `t.Skip`'d, DEFERRED/BLOCKED
  pending the meaning-aware veto per CONTRACT §5. Not gated, not run — but its four fixture rows are the
  same shape SUP-3 measures; check by hand whether this fix would also satisfy them (informational only,
  not my gate to green).

## The fix shape

Add ONE more axis to the existing per-fact OR pattern (`factBacks` already does this for the newline axis
via `splitLines`, 24GROUND-P23): after `splitLines`, further split each line on a coordinating "and" INTO
independent-clause candidates, but ONLY when doing so is safe — i.e. never for a compound subject/predicate
sharing one clause's verb or hedge.

**Discriminator: every resulting segment must independently assert its own quantity** (`extractQuantities`
— the same structural, vocabulary-free signal `numericGuard` already reads off a sentence, not a lexicon).
Reasoning, checked against every "and"+digit chunk found across `gates/`:
- `G-SUP-l/m/n` (the finding's own repro): both/all sides state their own number. Splits.
- `G-FRC` `r2` ("the pump may fail and the valve opens at 300 psi"): side 1 has NO number. Does not split
  — falls through to the existing whole-sentence path, `r2`'s pinned verdict unchanged.
- `G-FPS`/`G-FPP` `e1` ("...delivers 300... and weighs 40 kilograms"): BOTH sides do have a number, so this
  DOES split — but the claim under test is byte-identical to segment 1, so the per-fact OR still admits it
  (segment 1 alone backs it) regardless of whether the split "correctly" models the shared-subject grammar.
  No fixture tests the SECOND segment alone against this chunk (checked — grep across both gate dirs), so no
  regression is measurable even though the split is linguistically approximate here.
- `G-SUP-o` (period control): already sentence-split before this axis runs, untouched.
- `G-SUP-p` (two-block full swap): both sides have numbers, splits; OR-per-clause still refuses it (neither
  clause matches the claim's clause on both entity AND value).

## Plan

1. [x] Trace the call chain, read CONTRACT §8-§10 + the five new fixture rows.
2. [x] Regression-scan every `gates/` fixture containing "and" + a digit (by hand) — see above.
3. [x] Implement `splitAndClauses` (near `splitLines`) + wire it into `factBacks`. Updated `factBacks`'s own
   doc comment for the new axis.
4. [x] `TestGSUP_ChunkMustActuallyBackTheClaim` — 18/18 green (`G-SUP-l/m/n` RED→GREEN, `G-SUP-o/p` and all
   frozen `a..k` unchanged).
5. [x] Full regression sweep — all green except three PRE-EXISTING "served wire" failures
   (`grounding-frame-class` GFRCw, `grounding-veto-coverage` GVCVw/c, `provenance-class-closure` GPCCd),
   each confirmed unrelated by re-running against the unmodified `HEAD` copy of `support.go`.
6. [x] `go build ./...` clean; `go test ./api/grounding/... ./cmd/scd/...` green except the already-filed,
   pre-existing `TestP17Cost` (`24CONF-P16`), also confirmed identical on unmodified `HEAD`.
7. [x] Tripwires: citations violations=0, lineage violations=0, `just tripwire` deterministic subset GREEN.
8. [x] Commit; `REPORT-24GROUND-P38-builder.md` written with HOLES.

## HOLES (see REPORT-24GROUND-P38-builder.md for the full writeup)

- G-SWS (deferred, `t.Skip`'d) would already pass all four rows under this fix, by hand-check — not run,
  not mine to unskip.
- Split discriminator is approximate for a compound predicate carrying a number on both conjuncts (costs
  nothing measured).
- Only "and" is split, not "but"/"or"/"nor"/"yet" — deliberately narrow, three ACCEPTED units require the
  opposite behaviour for "but".
