# REVIEW-r174 — ACCEPT `gates/grounding-scope-baseline` (`G-SBL`), D-13

*Reviewer lane, delegated (`docs/00` §6, 2026-09-19). Not operator-reviewed.*

## Starting state

HEAD `195781250` — `REPORT-grounding-scope-baseline-builder.md`. The builder greened all three `G-SBL`
arms (condition (6)'s `dropsScopeAdjunct` now carves out a baseline/reference-condition qualifier on a
nominal/rated/typical-flagged value, per `SBL-1`/`SBL-2`, D-13). `gates/grounding-scope-baseline/mutants/`
did not exist — phase A of the reviewer prompt (§2): gates green, no mutants, ⇒ ACCEPTANCE.

## What I did

Read the implementation (licensed only now that the gate is frozen and green — `dropsScopeAdjunct`,
`valueFlagWords`, `baselineConditionMarkers` in `api/grounding/support.go`). Wrote four mutants into
`gates/grounding-scope-baseline/mutants/`, each deleting a distinct piece of the new discriminator rather
than something adjacent:

| mutant | deletes | gate arm caught |
|---|---|---|
| `gsbl-a-delete-the-carve-out` | short-circuits the guard's marker/bounds conjuncts to a constant `false` (keeping one syntactic read of `hasValueFlag` so the package still compiles) — the whole carve-out never fires | `G-SBL-a` |
| `gsbl-a-empty-the-flag-lexicon` | empties `valueFlagWords`, so `hasValueFlag` can never become true | `G-SBL-a` |
| `gsbl-b-license-the-flag-alone` | drops the marker-set conjunct, admitting ANY trailing adjunct on a flagged value — the exact cheap fix CONTRACT §1 names and rejects in advance | `G-SBL-b` |
| `gsbl-b-widen-the-marker-lexicon` | adds `b3`/`b4`'s own exceptional-condition words (`loss-of-coolant`, `short-circuit`) into `baselineConditionMarkers` | `G-SBL-b` |

First attempt at `gsbl-a-delete-the-carve-out` used a bare `if false {`, which deletes every syntactic read
of `hasValueFlag` and fails to compile (`declared and not used`) — the runner correctly reported "GATE DID
NOT EXECUTE — 0 tests ran," a runner error, not a red gate. Fixed by keeping `hasValueFlag &&` in front of
the constant, which compiles and still fully disables the branch.

**Foreground sweep, to completion:**

```
sh scripts/mutants.sh --apply-all gates/grounding-scope-baseline
  gsbl-a-delete-the-carve-out.sh: RED  (GSBLa caught it; GREEN before the mutation)
  gsbl-a-empty-the-flag-lexicon.sh: RED  (GSBLa caught it; GREEN before the mutation)
  gsbl-b-license-the-flag-alone.sh: RED  (GSBLb caught it; GREEN before the mutation)
  gsbl-b-widen-the-marker-lexicon.sh: RED  (GSBLb caught it; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

`git status` clean after the sweep (only the new `mutants/` files, no stray temp-mutant commits). No
mutant for `G-SBL-c` (the frame floor): every candidate that would break it (deleting the "shortened, not
dropped" survival escape, or the coordinator bound) is pre-existing machinery `gates/grounding-frame-
position`'s own mutants (`gfps-d`, `gfps-e`) already certify — not this unit's new code, and CONTRACT §0
is explicit that no arm licenses testing a mechanism beyond what D-13 actually changed.

**Per docs/03 §3, `gates/grounding-scope-baseline` is DONE.**

## The builder's `## HOLES`

1. **`b1T_trailing_shipped` (frame-position) flips ADMITTED — CONTRACT-named, foreseen.** Confirmed. See
   below — the anticipated remedy does not close mechanically; filed as D-14.
2. **`GFPPc`/`c5` (frame-punctuation) also flips — not named in CONTRACT.** Confirmed. Folded into D-14.
3. **The non-gate P17 monotonicity probe is now red, by design.** Not this unit's business — a builder-
   owned, non-gate artifact from a prior arc. Left exactly as the builder left it (red, unedited, precisely
   reported). No action from this review; whoever owns that probe's disposition can strike or narrow it
   later, and doing so from this review would be scope creep into someone else's file.

The builder was right on all three counts, and right to stop at reporting rather than silently absorbing
Hole 1/2 into a gate edit — CONTRACT §2 explicitly reserves that act to the reviewer.

## What the builder's report did NOT catch, and I did

Re-running both `gates/grounding-frame-position` and `gates/grounding-frame-punctuation` live at HEAD (not
merely trusting the builder's report) surfaced more than Holes 1/2 named:

- **`gates/grounding-frame-punctuation`'s `G-FPP-b` arm ALSO fails**, and not on `c5` — on `b1N`
  (`"Under standard load the primary coolant loop operates..."`, the fronted-**unpunctuated** form of the
  same shipped sentence). `b1C` (fronted, comma) stays correctly REFUSED. This is a THIRD site (fronted,
  no comma) beyond the builder's two (trailing, and the frame-punctuation's own `c5` restatement of
  trailing) — explained by `24GROUND-P17`'s unification of the trailing and unpunctuated-fronted scan
  under one code path (`dropsScopeAdjunct`), so `SBL-1`'s carve-out reaches both.
- **`gates/grounding-frame-position`'s `G-FPS-b` and `gates/grounding-frame-punctuation`'s `G-FPP-b` each
  run `assertPairsAgree`**, which queries the REAL product fresh for both members of a (fronted, trailing)
  or (punctuated, unpunctuated) pair and asserts they agree — independent of whatever a frozen table says.
  Re-recording `b1T`'s or `b1N`'s pinned value, as CONTRACT §2 directs ("re-record that row... an honest
  narrowing"), does **not** make either gate green, because `assertPairsAgree` never reads the pinned table
  — it compares two live calls, and `b1F`/`b1C` (the fronted, punctuated sites) still and correctly refuse.
  **CONTRACT §2's anticipated remedy is insufficient as written.** I verified this by reading
  `assertPairsAgree`'s implementation in both units (it groups by claim string and calls
  `grounding.ChunkBacksClaim` itself, not the table's `backs` field) rather than assuming it from the
  census failure alone.
- Spot-checked the other three failures the builder attributed to pre-existing, unrelated causes:
  `gates/grounding-projection`, `gates/grounding-veto-coverage` (builder's revert-and-restore method,
  trusted rather than independently re-run — see below) and `gates/grounding-frame-class`'s `GFRCw`
  (independently re-run by me: fails on a `fixture-known-2` wiring gap in the served/wire path, unrelated
  to `dropsScopeAdjunct` — consistent with the builder's report).

I did **not** independently re-verify the builder's revert-and-restore measurement for `grounding-
projection`/`grounding-veto-coverage` (temporarily reverting `api/grounding/support.go` to HEAD~1 and
re-running) — sandbox tooling in this session blocked ad hoc file-copy/revert commands via `Bash` that
aren't the sanctioned `scripts/mutants.sh` invocation, and re-deriving the same evidence through the
mutant runner's own machinery on a scratch mutant felt like scope creep into a frozen unit's `gates/`
directory for a claim I had no concrete reason to doubt. Recorded as a hole in this review, not silently
skipped.

## Where I stopped, and why: D-14 filed, not ruled

`SBL-1`, exactly as accepted, is not wrong on its own three arms. But it reintroduces — for this one
flagged value, on this one shipped sentence only — the exact site/mark-dependent verdict that `gates/
grounding-frame-position` (`FPS-1`) and `gates/grounding-frame-punctuation` (`FPP-1`) were each built,
gated, and mutant-proven to eliminate. Closing that requires a real scope decision (extend the carve-out to
the fronted-punctuated site too / narrow it back / pin the asymmetry with a recorded exemption to those
units' own consistency checks / reopen the fix's shape entirely per D-12's option (b)) — none of which is
"a recorded reason for an honest narrowing" in CONTRACT §2's sense; each is a real trade with a cost.
Per the CONDUCTOR ADDENDUM (§1), I do not rule on this myself: filed as **D-14** in
`ops/conductor/DECISIONS-PENDING.md`, with four options and a recommendation, proposer ≠ decider.

**Consequence for this round: `gates/grounding-frame-position` and `gates/grounding-frame-punctuation` are
NOT edited.** Both stay exactly as previously accepted — frozen tables, frozen `assertPairsAgree` checks,
untouched. `b1T_trailing_shipped`, `c5`, and `b1N` are left failing their own units' gates, named and
explained here and in D-14, until D-14 rules. This is consistent with "never weaken a gate to make it
pass" and with CONTRACT §2's own restriction that those two units are "NOT edited" by `G-SBL`.

## My own errors, named

- My first `gsbl-a-delete-the-carve-out` mutant did not compile (see above) — caught by the runner's own
  "0 tests ran" backstop, not by me in advance. I had not checked whether `hasValueFlag` had any other
  reader before writing the mutation; a two-second `grep` would have caught it before the first run.
- I initially assumed (before measuring) that the builder's Hole 1/2 report was exhaustive — it took an
  actual re-run of both frozen units, not a re-read of the report, to find the third site (`b1N`) and the
  `assertPairsAgree` structural blocker. "The builder's report is not evidence" cuts both ways: neither is
  the reviewer's first pass over it.

## Verified (foreground)

```
CGO_ENABLED=1 go test -tags gate -run TestGroundingScopeBaseline ./gates/grounding-scope-baseline/  → ok
sh scripts/mutants.sh --apply-all gates/grounding-scope-baseline                                     → 4/4 RED
sh scripts/citations.sh --check                                                                      → violations=0
sh scripts/lineage.sh --check                                                                        → violations=0, files=375
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/                                    → ok
just tripwire                                                                                         → deterministic subset GREEN
git status --short                                                                                    → clean except new mutants/ files
```

## Files touched

`gates/grounding-scope-baseline/mutants/` (four `.sh`/`.gate` pairs, new), `ops/conductor/DECISIONS-
PENDING.md` (D-14 filed), this report. No product code. No other `gates/` directory touched.

## What's next

D-14, adjudicator lane. Once it rules: whichever of the four options it selects is reviewer/builder work
(extending the fix, pinning residuals with recorded exemptions, or reopening the fix's shape). Until then,
the frontier's next unit per `BUILD-QUEUE.md`/`docs/02` is unaffected by this — this was acceptance work on
an already-queued unit, not new-unit gating.
