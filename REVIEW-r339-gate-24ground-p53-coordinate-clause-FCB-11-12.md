# REVIEW r339 — gate `gates/grounding-frame-clause-boundary` `FCB-11`/`FCB-12` (`24GROUND-P53` group A, closes §5 residual 8's "so" half)

## Phase

Arc slot 2 (`ops/conductor/ADDENDUM.md` §2, "the reviewer session that runs immediately before the
builder"). Read state fresh (§1).

**Step 1, acceptance debt:** `gates/grounding-fronted-lead` was accepted last round (r338, mutant
written and run, `mutants/` non-empty). No other unit's gate was green with an empty `mutants/` this
round — no debt.

**Step 2, keep the builder fed:** exactly ONE unit was RED-and-waiting for the builder going into this
round (`gates/grounding-scope-purpose-noun`, gated r337, confirmed still RED by direct run below).
Fewer than two, so this round authors another, per the slot's own rule.

```
$ CGO_ENABLED=1 go test -tags gate -count=1 ./gates/grounding-scope-purpose-noun/...
--- FAIL: TestGroundingScopePurposeNoun (0.00s)
    --- FAIL: TestGroundingScopePurposeNoun/admit (0.00s)
        admit-01/-13/-15: want ADMITTED, got REFUSED
```

## What I did

Continued `24GROUND-P53` (HIGH for dogfood, the v1-bar-blocking over-refusal arc). The two most recent
rounds (r336/r337) each gated a fresh group (D: fronted-lead; C: scope-purpose-noun). Rather than slice a
THIRD fresh group this round, I went looking for a mechanism the arc had already *named but left open* —
per arc-slot-2's own guidance ("gate the mechanism... rather than one word or one row per round").

`gates/grounding-frame-clause-boundary/CONTRACT.md` §5 residual 8 (written at `FCB-5`/`FCB-6`'s own
authoring, 2026-10-14) names exactly this: *"`24GROUND-P53-ROWS` groups several rows... under the SAME
'operator governs a different clause or phrase' heading, but those sentences carry NO comma at all...
That is a coordinate-clause boundary question... and this CONTRACT does not gate it."* It names two
examples — "the NCSC 'may' sentence" and "the logs 'can' sentence" — and leaves both OPEN for "a future
unit." This round is that unit, for the "so" half only.

**Measurement, before writing anything (CONTRACT §0f — full trail in the CONTRACT itself):**

1. Probed all 16 of `24GROUND-P53` group A/B's rows directly against `grounding.ChunkBacksClaim` at
   current HEAD, reading the chunk/claim text programmatically from
   `ops/24GROUND-P41-LIVE-evidence/p53-candidate-rows.json` (never hand-transcribed, so a copy error
   can't silently change what's measured). Two rows (admit-07/12) are **already fixed** — stale evidence,
   same pattern `G-SPN/CONTRACT.md` already found for `admit-44`. Most of the rest route through
   `non-entailment` (need the real on-box entailer this sandbox doesn't have) or `adjunct-guard` (a
   sibling unit's territory). `admit-42`/`admit-60` stood out: both report `reason=numeric-guard`, but
   direct instrumentation of `numericGuard`/`frameGuard` against the ACTUAL matching sentence showed
   `numericGuard` passes and `frameGuard` is the real, sole blocker — the reported reason is an
   iteration-order artifact of two different trivial guard-fails tying at `prob=0` (full mechanism in
   CONTRACT §0f; this is a diagnostic-only gap, not gated, and does not affect the admit/refuse verdict).
2. Isolated the cause: `frameClauseSplit` cuts only on comma; `"It can be months before incidents are
   detected SO NCSC recommends storing your most important logs for at least 6 months."` has no comma at
   all, so `lead` is the whole sentence and `frameOperatorsIn(lead)` requires "can"/"before" of a claim
   about EITHER side of "so" — the exact shape residual 8 named.
3. Measured one candidate fix and found it **insufficient** before freezing anything: reusing `FCB-5`/
   `FCB-6`'s own overlap discriminator (`frameClauseOverlapsClaim`) for a "so" split does NOT flip the
   row, because both sides of this sentence coincidentally share the token "months" — a false-positive
   overlap, not evidence the claim is about the hedged side. Recorded as a dead end (CONTRACT §0f/§5 item
   19) so the builder doesn't re-derive it.
4. Measured a second candidate and found it **sufficient, under the default lexical backend, no real
   entailer needed** — unlike every amendment to this unit since `FCB-5`: treat a comma-less "so" split
   the same way `frameOperators`' own doc comment already treats "and"/"but" (two independently-asserted
   clauses, neither side's operators required unconditionally). Both admit rows flip to `true`; the
   control (`refuse-c03-on-42`, verbatim from the same JSON file) stays `false`, refused via `adjunctGuard`
   — a mechanism independent of this fix, confirmed directly, not assumed.
5. Ran the FULL `grounding-*` gate suite with the candidate patched into `support.go` to check for
   regressions before reverting: `grounding-frame-clause-boundary`, `-frame-class`, `-frame-position`,
   `-frame-precision`, `-frame-punctuation`, `-coordinated-disjunct`, and eighteen more `grounding-*`
   units — all green except `grounding-scope-purpose-noun`, which fails identically with and without the
   patch (it's unbuilt, not a regression I caused). `go vet`/`gofmt` clean.
6. **Reverted the patch completely before writing the gate** — `git diff api/grounding/support.go` empty,
   confirmed. The gate below is authored against the UNCHANGED tree; `FCB-11`/`FCB-12`'s own fix is the
   builder's to write, not mine (CONTRACT §0f records the measurement, not a prescription — same
   discipline every prior `G-FCB` amendment already holds to).

**What I wrote**, as an amendment to the already-accepted `gates/grounding-frame-clause-boundary` unit
(not a new unit — same mechanism family, `FCB-1`: "a frame operator scopes its own clause, not the whole
clause-unit," one level up from where `FCB-5`-`FCB-10` already went one level down into `rest`):

- `CONTRACT.md` §0f (contamination/measurement, including the two dead-end/working candidates and the
  diagnostic-reason finding), §1 `FCB-11`/`FCB-12` (the property and its corollary), §2 (disposition),
  §3 (new table rows + verbatim authoring run), §4 (fixture, verbatim from the JSON evidence file), §5
  (three new residuals: the "and" sub-case stays open, item 18; the overlap-discriminator dead end, item
  19; the unconditional-exemption fix's safety is measured on one premise only, item 20), §6 (two new
  owed mutants — one explicitly NOT certifiable by this unit's own fixture, since no row here exercises
  "and"), change log row 7.
- `g_fcb_frame_clause_boundary_test.go`: `coordinateClauseChunk`/`coordinateClauseRows` (two admit rows,
  one control, all verbatim from `p53-candidate-rows.json`), a new `TestGroundingFrameClauseBoundary
  CoordinateClause` function (kept separate from the existing two, same reason `FCB-5`/`FCB-6` got their
  own), and an updated header doc-comment.

## Verified, foreground, to completion

```
CGO_ENABLED=1 go build ./...                                                              clean
CGO_ENABLED=1 go vet ./api/grounding/...                                                  clean
gofmt -l api/grounding/support.go                                                          clean (no output)
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/grounding-frame-clause-boundary/...
    --- PASS: TestGroundingFrameClauseBoundary
    --- PASS: TestGroundingFrameClauseBoundaryRestSubclause
    --- FAIL: TestGroundingFrameClauseBoundaryCoordinateClause
          coordinate_clause_months: got REFUSED, want ADMITTED
          coordinate_clause_months_the_variant: got REFUSED, want ADMITTED
          (ctl_coordinate_clause_months not listed — correctly refused)
sh scripts/citations.sh --check                                                            violations=0
sh scripts/lineage.sh --check                                                               violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/                         ok
just tripwire                                                                               TRIPWIRE: deterministic subset GREEN
```

Pre-existing `FCB-1`-`FCB-10` rows are untouched and still green — the amendment's own new test function
does not perturb them. `grounding-scope-purpose-noun`'s own pre-existing RED (r337, unbuilt) is confirmed
unrelated — same failure, same two rows, with or without this round's change.

## Where the builder was right (nothing to add this round)

No builder round ran between r338 and this one on this unit — nothing to weigh here.

## My own errors, named

My FIRST candidate fix (reusing `FCB-5`/`FCB-6`'s own sub-clause overlap discriminator for the "so" split)
was wrong, and I almost didn't catch it — the "months" token-collision false positive only showed up
because I ran the full pipeline end-to-end rather than trusting that the discriminator generalizes just
because it worked one level up inside `rest`. Recorded as CONTRACT §5 item 19 rather than quietly
discarding the failed attempt, since whoever reads this later (builder, prover, or a future amendment)
would otherwise plausibly reach for the same discriminator and waste a round re-discovering why it
doesn't work here.

## Housekeeping, not acted on

`scratch_tripwire.txt` (untracked, root) and `ops/conductor/DIGEST-20261015.md` (harness-owned, modified)
are unrelated to this unit's gate — left alone, same as r338's own note.
