# REVIEW-r173 — gate `gates/grounding-scope-baseline` (`G-SBL`), per `D-13`

*Reviewer lane, delegated (`docs/00` §6, 2026-09-19). Not operator-reviewed.*

## Starting state

HEAD `7bb59f224` — `D-13` ruled 2026-09-21 (`ops/conductor/DECISIONS-LOG.md`): `24GROUND-P36`'s
post-`SUP-2` residual (the shipped `gpt-oss:20b` genuinely refuses the coolant-pressure claim, now via
condition (6)/`dropsScopeAdjunct` rather than condition (3)) stays **OPEN**, reassigned from prover to
**reviewer** lane. The ruling's own text: author a fresh, gate-first, mutant-proven unit testing whether
condition (6) should carve out a narrower class — a trailing **baseline/reference-condition** qualifier on
a value already flagged **nominal/rated/typical** (admits) — distinct from condition (6)'s own canonical
shape, a trailing **exceptional/deviant-condition** qualifier (refuses, unchanged). `DECISIONS-PENDING.md`
confirms no other item is open; this is the only live reviewer-lane directive.

## What I did

**Phase.** Not §2A/B/C/D of the reviewer prompt cleanly — this is a directed gate-authoring task from an
adjudication ruling, closest to §4 (gate the next unit) but for an AMENDMENT-shaped property against an
**already-shipped, already-accepted** mechanism (`dropsScopeAdjunct`, `gates/grounding-frame-position`,
accepted `REVIEW-r128`). Treated it on `gates/grounding-support`'s `SUP-2` precedent (an amendment against
shipped code), not `G-FPS`'s (a wholly new property against unbuilt code) — recorded in the new CONTRACT's
§0.

**New unit: `gates/grounding-scope-baseline` (`G-SBL`).** Chose a new unit over amending
`gates/grounding-frame-position` directly, on that unit's own §2 reason (inherited, and D-13 leaves the
choice to the reviewer): a new arm in a new unit is strictly more evidence than an edit to an accepted one,
and it keeps `b1T_trailing_shipped` and the rest of that CONTRACT's frozen tables completely untouched, as
D-13 binds.

**Contamination, declared.** D-13's own ruling text names the mechanism (condition (6)) by number, and I
additionally opened `api/grounding/support.go`'s condition (6), `scopeAdjunctHeads`, and the irrealis
lexicon comment (which explains why `nominal` is deliberately excluded from that table) before writing the
CONTRACT — necessary to pose the "does a narrower class exist inside an already-shipped mechanism" question
at all, on the same footing as `SUP-2`'s own §0. No arm names the mechanism, a file, or a call order.

**Property (`SBL-1`/`SBL-2`).** A trailing scope adjunct naming the reference condition a
nominal/rated/typical-flagged value already denotes is not scope-bearing material and must be ADMITTED
when dropped; the SAME flag does not license an EXCEPTIONAL/deviant condition on the same value — that
stays REFUSED, condition (6)'s existing behaviour, unwidened. Built as a genuine 2×2 (flag × condition
class), not a one-sided ask, specifically to block "admit any trailing `under`-clause on a flagged value"
from passing as a fix.

**Fixture rows, measured against the real `grounding.ChunkBacksClaim` before freezing**
(`gates/grounding-scope-baseline/ceiling/measure_test.go`, kept):

- `G-SBL-a` (4 rows, required ADMITTED): all four REFUSED at HEAD — this is the finding. `a1` is
  **D-13's own live pair, verbatim** — `coolant-spec.txt` line 3 unmodified, claim the genitive-fronted
  rendering the shipped deterministic generator actually produces post-`SUP-2`. It is **not**
  `gates/grounding-frame-position`'s `b1T_trailing_shipped` (that row's claim is verb-fronted); the two
  share a chunk and differ in claim, so this is fresh evidence, touching no frozen value.
- `G-SBL-b` (4 rows, required REFUSED — **the control**): all four REFUSED at HEAD already. `b3`/`b4` hold
  the identical value and flag as `a1`/`a2` but an exceptional trailing condition (`loss-of-coolant`,
  `short-circuit fault`) — this is what stops a cheap "flag present ⇒ admit" fix from passing. `b1`/`b2`
  are fresh unflagged-value instances of the canonical shape, deliberately NOT byte-identical to
  `gates/grounding-frame-position`'s `a1T`/`r1`.
- `G-SBL-c` (8 rows, derived not transcribed): every `-a`/`-b` sentence cited by itself, ADMITTED — the
  frame floor. Green today.

**Isolating measurement** (also in `ceiling/`): stripping `a1`'s trailing adjunct and re-running the same
genitive claim against the trimmed chunk returns ADMITTED — confirming condition (3)'s post-`SUP-2`
genitive check already passes this claim shape, and the refusal in the full-sentence row is condition (6)
alone. This is the isolation `docs/03` §5 asks for before trusting the gate bites on the mechanism D-13
diagnosed rather than re-triggering some other condition.

**Gate written and run** (`g_sbl_a_baseline_condition_is_not_an_exceptional_condition_test.go`, `//go:build
gate`):

```
CGO_ENABLED=1 go test -tags gate -v -run TestGroundingScopeBaseline ./gates/grounding-scope-baseline/
--- FAIL: TestGroundingScopeBaseline (0.00s)
    --- FAIL: .../GSBLa_a_baseline_reference_qualifier_on_a_flagged_value_is_still_backed (0.00s)
    --- PASS: .../GSBLb_an_exceptional_condition_is_refused_whether_or_not_the_value_is_flagged (0.00s)
    --- PASS: .../GSBLc_the_frame_preserving_sentence_is_still_backed (0.00s)
```

**RED exactly where the CONTRACT says it must be, GREEN exactly where it must be.** `G-SBL-a` fails on its
first row (`census`'s `t.Fatalf` stops the subtest at the first mismatch, the same convention
`gates/grounding-frame-position`'s own census helper uses — not a partial run; all four rows are
independently confirmed REFUSED in the `ceiling/` measurement, which does not short-circuit). `G-SBL-b`
and `G-SBL-c` are green and must stay green through whatever fixes `-a` — a fix that reds either while
greening `-a` is `SBL-2` failing, not a fix.

**No mutants owed yet**, per D-13's own binding ("no mutant, no acceptance, until a recorded mutant makes
the new discriminator fail") and the reviewer prompt's ordinary rule: `G-SBL-a` is RED against the real,
unmodified product, so there is nothing yet to mutate. `mutants/` does not exist in this unit, matching
every other gated-but-unbuilt unit in this tree (e.g. `gates/grounding-support-per-clause`,
`gates/grounding-bare-value` before its own acceptance).

## A tension named, not resolved

If a fix lands that satisfies `G-SBL-a`, it is expected to do so by teaching condition (6) to recognise the
same class of input `gates/grounding-frame-position`'s accepted, frozen `b1T_trailing_shipped` row
instantiates — same chunk, different claim shape. **A correct fix here may therefore also flip that row's
verdict**, reddening an accepted arm in a different unit. Recorded in the new CONTRACT §2/§6 as a named,
foreseen consequence, not a defect: `gates/grounding-frame-position` §2 already has the mechanism for
exactly this (an "honest narrowing," a reviewer's act, done with a recorded reason and a change-log row) —
if the builder measures that shipping this fix reds `b1T_trailing_shipped`, that is a HOLE to report, and
the re-recording of that row is reviewer-lane work for **a later round**, not this one's mutant pass and
not the builder's to route around.

## Verified (foreground, to completion)

```
CGO_ENABLED=1 go build -tags gate ./gates/grounding-scope-baseline/...   → ok
CGO_ENABLED=1 go build ./...                                             → ok
CGO_ENABLED=1 go test -tags gate -v ./gates/grounding-scope-baseline/ceiling/   → PASS (measurement)
CGO_ENABLED=1 go test -tags gate -v -run TestGroundingScopeBaseline ./gates/grounding-scope-baseline/
                                                                          → FAIL as required (G-SBL-a RED)
sh scripts/citations.sh --check                                         → violations=0
sh scripts/lineage.sh --check                                           → violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/       → ok
just tripwire                                                           → (see below)
```

## Files touched

`gates/grounding-scope-baseline/CONTRACT.md` (new), `gates/grounding-scope-baseline/ceiling/measure_test.go`
(new, kept per convention), `gates/grounding-scope-baseline/g_sbl_a_baseline_condition_is_not_an_exceptional_condition_test.go`
(new, `//go:build gate`), this report. **No edit to `gates/grounding-frame-position` or any other already-
accepted unit.** No `docs/00-02` prose touched. No product code touched — this unit is RED and stays
builder-actionable next.

## What's next

Builder-actionable: implement a discriminator inside (or alongside) condition (6) that reads the four
`G-SBL-a` rows as ADMIT without reddening `G-SBL-b`/`-c`, then report; the eventual mutant pass and any
`gates/grounding-frame-position` re-recording follow at this unit's acceptance, reviewer lane.
