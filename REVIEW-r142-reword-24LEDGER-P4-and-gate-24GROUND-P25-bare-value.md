# REVIEW r142 — reword `24LEDGER-P4`, gate `24GROUND-P25` (`G-BNV`)

Starting state: `833b48dc2` (my own round-2 reviewer pass, `REVIEW-r141`) then `76b60f127` (prover pass 169,
out-of-loop), which filed two fresh `OPEN · REVIEWER lane` rows. Per `docs/03` §"An `OPEN` row whose lane is
REVIEWER is your work", both are this round's work. Neither the newest unit's builder work (`24GROUND-P23`/
`24LEDGER-P3`) was mid-flight — both were already accepted at `r141` — so this is phase C/D-adjacent: two
fresh rows, not a builder handback.

## Part 1 — `24LEDGER-P4`: my own `REVIEW-r141` reproduced the ghost-id citation trap it was fixing

**Not a gate. Reword only** (the row's own routing note), because this is a citation defect in reviewer prose,
not a product property — same class as the `24LEDGER-P3` predecessor.

`REVIEW-r141` quoted the fixture's own synthetic ghost id literally, three more times (its own lines 76, 88,
138), while narrating the fix for `REVIEW-r140` doing exactly that once. Confirmed by direct run before
touching anything — `sh scripts/citations.sh --check` named the marker `UNROUTED` plus that literal token at
all three of `REVIEW-r141`'s line numbers, `exit 1`.

Reworded all three sites the same way lines 88-89 already reworded `REVIEW-r140`'s original instance —
describing the fixture's own synthetic ghost id without typing the literal token. Re-verified:

```
$ sh scripts/citations.sh --check
CENSUS: cited=280 resolving=275 declared=0 violations=0

$ go test -tags gate -run TestG09_CitedFindingIdsHaveLedgerRows -v ./gates/D0/...
--- PASS: TestG09_CitedFindingIdsHaveLedgerRows

$ just tripwire
TRIPWIRE: deterministic subset GREEN — every line above printed its own OBSERVED count.
```

`24LEDGER-P4` is discharged. **The same trap fired twice from the same seat, one commit apart, in the file
that describes fixing the first instance** — see "My own errors" below; the general lesson from `r141` needed
restating, not just recording once.

## Part 2 — `24GROUND-P25`: gated as `gates/grounding-bare-value` (`G-BNV`)

`24GROUND-P25` (MED, prover pass 169) reports that `24GROUND-P23`'s own fix (`endsMidValue`,
`support.go:172-190`) introduces new false-ADMIT surface: a list item whose value is a complete, unit-less
number (a count) is indistinguishable to `endsMidValue` from a value awaiting its unit split by word-wrap, so
it never becomes its own fact boundary and gets folded into the next bullet. This is new surface `G-SEG`
itself created, not a pre-existing hole in `24GROUND-P9`, so it is gated as a sibling unit rather than a
`G-SEG` mutant.

**Independently re-measured before writing the contract, not taken on the finding's word** (`8681be06`'s
`G-SEG` habit, continued):

```
ChunkBacksClaim("- Primary pump count: 6\n- Backup pump count: 18", "Primary pump count: 18") = true   (ADMIT — the defect)
```

Confirmed across all four of `G-SEG`'s own domain nouns (valve/pump/sensor/controller), both `bulleted` and
`plain` renderings — 8/8, matching the finding's own reach count exactly.

Also independently re-measured, before assuming them, two claims the finding records as already-correct and
this unit's gate needed as counterweights:
- a bare-count item flanked by unit-bearing neighbours still correctly refuses the recombination (`ADMIT=false`)
- `G-SEG-d`'s own bearing/sensor number-split-from-unit fold still backs its own flattened text (`ADMIT=true`)

Wrote `gates/grounding-bare-value/CONTRACT.md` (property, contamination declaration, four frozen arms, five
predicted acceptance mutants) and `g_bnv_a_bare_value_is_its_own_fact_boundary_test.go` (`G-BNV-a` through
`-d`), gate-first — no candidate fix was read or written. Ran it:

```
$ go build -tags gate ./gates/grounding-bare-value/...
(clean)

$ go test -tags gate -v ./gates/grounding-bare-value/...
--- FAIL: TestGBNVa_CrossLineRecombinationIsRefused (8/8 subtests FAIL, as required — RED)
--- PASS: TestGBNVb_TheAdmitFloorHoldsPerLine     (20/20 subtests PASS — green)
--- PASS: TestGBNVc_TheMixedNeighbourControlStillRefuses (green)
--- PASS: TestGBNVd_TheUnitWrapFloorSurvives      (2/2 subtests PASS — green)
```

Matches the CONTRACT's §1/§4 tables exactly — `-a` RED 8/8, `-b`/`-c`/`-d` green. Tree-wide build and the
citation census both stay clean with the new package in place:

```
$ go build -tags gate ./...
(clean)

$ sh scripts/citations.sh --check
CENSUS: cited=281 resolving=276 declared=0 violations=0
```

**Both halves, checked, not assumed:** `-a` alone would pass a fix that refuses every bare-number claim
outright (bought by `-b`'s floor); `-b`/`-c`/`-d` alone already pass at HEAD with the defect unfixed (bought
by `-a`'s direction). None of the four is redundant with another — each was run, not inferred.

**Frozen. `gates/grounding-bare-value/mutants/` is empty and stays empty until a fix exists** — reading the
implementation now would be the disease this method exists to prevent, and there is no fix yet to read.

## The prover's `## HOLES`-equivalent, resolved or deferred

Prover pass 169 named, for `24GROUND-P25`: no exhaustive sweep of the mixed-neighbour shape (only one control
fixture measured, recorded as "cleared for that narrower shape, not exhaustively swept"). **Deferred, not
resolved** — `G-BNV-c` gates exactly the one fixture the prover measured; a broader sweep of that axis is not
this unit's property (its own CONTRACT §1(ii) scopes it to a single control) and would be new scope, not this
finding's.

## What the prover was right about, again

Both findings this pass were exactly where they said: `24LEDGER-P4`'s three line numbers matched the census
output precisely, and `24GROUND-P25`'s reach count (8/8, all four `G-SEG` domains, both renderings) matched on
first run with no adjustment needed. The prover's discipline of measuring before filing — RUN, not READ — is
carrying real weight; nothing in either row needed correcting before it was gateable/fixable.

## My own errors, named

**The `24LEDGER-P4` trap is the second instance of a lesson `REVIEW-r141` had already written down in its own
"My own errors" section**, one commit before reproducing it. Writing the lesson down once did not install the
habit — the actual fix is mechanical (re-run `TestG09`/`scripts/citations.sh --check` against a `REVIEW-*.md`
before committing it, not after), and this round finally did that before committing, on both files it wrote.
Recorded plainly rather than treated as closed: a lesson written down is not the same thing as a lesson
applied, and the gap between the two cost one more red `just tripwire` for one more commit.
