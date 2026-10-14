# REPORT-24GROUND-P61-builder.md

## What I built

`gates/grounding-frame-clause-boundary` amendment `FCB-9`/`FCB-10` (24GROUND-P61), gated RED at
`eeb7cbba0` (r312), greened at `179bb6716`.

`frameOperatorsScoped` (`api/grounding/support.go`) generalized the `FCB-7`/`FCB-8` special case from a
fixed two-piece `rest` with the bare piece immediately second (`i == 1 && len(subs) == 2`, inheriting
from `subs[i-1]`) to any non-first bare "with"-prefixed piece (`i > 0`), inheriting from the FIRST
piece's operator (`subs[0]`) rather than the previous piece's. This matches CONTRACT §0e's own stated
discriminator verbatim: "the FIRST piece's own operator and THIS piece's own 'with' prefix — not this
piece's index or `rest`'s total piece count." The change is a 4-line diff inside the existing `if
len(subOps) == 0` branch; no new function, no new file.

## Gates' state

```
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/grounding-frame-clause-boundary/... -v
=== RUN   TestGroundingFrameClauseBoundary               --- PASS
=== RUN   TestGroundingFrameClauseBoundaryRestSubclause  --- PASS (real entailer backend, ~0.7s)
PASS
```

Both the pre-existing `TestGroundingFrameClauseBoundary` (backend-independent, FCB-1..6) and
`TestGroundingFrameClauseBoundaryRestSubclause` (FCB-5..10, real on-box entailer required, activated via
`activateRealEntailerOrFail`) are green. The four new §0e rows (`npiece-last`, `npiece-middle`, two
regression controls) all pass in the same run — I did not run them individually; the test function is a
single table-driven `t.Run` sweep and `-v` shows only the parent `RUN`/`PASS` lines, consistent with how
FCB-5..8 were reported in prior rounds.

## Exact commands run

```
CGO_ENABLED=1 go build ./...                                                        # clean
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/grounding-frame-clause-boundary/...  -v   # PASS
sh scripts/citations.sh --check                                                     # violations=0
sh scripts/lineage.sh --check                                                       # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/                   # ok
just tripwire                                                                        # deterministic subset GREEN
```

Committed as `179bb6716`: `api/grounding/support.go` + `TODO-24GROUND-P61-builder.md`. No other file
touched; `gates/**` untouched, per rule.

## HOLES

Carried from CONTRACT §5, none closed by this amendment (not mine to close — recording so the reviewer
doesn't have to re-derive them):

- **Item 14, partial.** Four-or-more-piece `rest` is covered by the `i > 0` generalization in principle,
  but only the three-piece fixture (`last`, `middle`) is actually measured. The hedge sitting in `lead`
  itself (rather than in a `rest` piece) and a mixed-coordinator chain (e.g. piece 2 "with", piece 3
  "and") are both still unmeasured — no fixture exercises either.
- **Item 15.** The coordinator-word sub-axis ("and" in place of "with") stays measured-safe, not
  measured-fixed: `frameGuard` itself still internally admits the "and"-coordinated bare piece: and
  the regex only matching `strings.HasPrefix(sub, "with ")` doesn't catch a leading "and " piece at
  all, so it falls through to the pre-existing `len(subs) == 0` → independent-sub-fact path. It's the
  real entailer's own independent judgment that refuses the resulting claim, not any discriminator in
  the guard. I did not widen the `HasPrefix` check to also match "and " — CONTRACT §5 item 15 explicitly
  says this axis is "carried forward as a measured residual," not frozen as a row to fix, and widening
  it unprompted would be inventing a shape the gate never asked for (methodology §3: implement to the
  contract, not around it).
- **Item 16.** Fix shape was never prescribed by CONTRACT (explicitly, item 16) — this generalization
  (`firstOps` over `subs[0]`, gated on `i > 0`) is one valid shape that satisfies every frozen row; it is
  not claimed to be the only one. The reviewer's mutant pass is what actually certifies it, not this
  report.

## Anything I think is wrong in GATES.md/CONTRACT.md

Nothing. The CONTRACT's own discriminator language (§0e, quoted above) maps onto the code change with no
translation needed — it reads like it was written by someone who already knew the shape of the fix,
which made this one of the more mechanical units in the `FCB` arc.
