# TODO-24GROUND-P61-builder.md

Unit: `gates/grounding-frame-clause-boundary` amendment `FCB-9`/`FCB-10` (24GROUND-P61), gated RED at
`eeb7cbba0` (r312). CONTRACT §0e, rows `G-FCB-rest-subclause-npiece-last`,
`-npiece-middle`, `-ctl-...-sibling`, `-ctl-...-overclaim`.

## DONE

`frameOperatorsScoped` (api/grounding/support.go, inside `TestGroundingFrameClauseBoundaryRestSubclause`'s
target function) generalized per `FCB-9`:

- was: `if i == 1 && len(subs) == 2` against `prevOps := frameOperatorsIn(subs[i-1])` — only covered a
  two-piece `rest` where the bare piece is immediately second.
- now: `if i > 0` against `firstOps := frameOperatorsIn(subs[0])` — any non-first bare "with"-prefixed
  piece inherits from the FIRST piece's operator (not the previous piece's), covering N-piece `rest`
  (last, middle, or any count ≥ 2), per CONTRACT's own discriminator statement (§0e: "the FIRST piece's
  own operator ... not this piece's index or `rest`'s total piece count").

Gate green:
```
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/grounding-frame-clause-boundary/... -v
=== RUN   TestGroundingFrameClauseBoundary               --- PASS
=== RUN   TestGroundingFrameClauseBoundaryRestSubclause  --- PASS (real entailer backend, 0.70s)
```

Post-change integrity re-run, all clean:
- `sh scripts/citations.sh --check` → `violations=0`
- `sh scripts/lineage.sh --check` → `violations=0`
- `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → `ok`
- `just tripwire` → deterministic subset GREEN
- `CGO_ENABLED=1 go build ./...` → clean

## HOLES (carried from CONTRACT §5, unresolved by this amendment — not mine to close)

- Item 14: four-or-more-piece `rest` beyond what's fixtured, the hedge sitting in `lead` rather than a
  `rest` piece, and a mixed-coordinator chain all remain unmeasured.
- Item 15: the coordinator-word sub-axis ("and" for "with") is measured-safe (entailer's own judgment
  refuses it independently) but not measured-fixed — no discriminator in the guard itself covers it.
- Item 16: fix shape still not prescribed by CONTRACT; this generalization is one valid shape, not the
  only one — reviewer's mutant pass is the actual acceptance.

No implementation work left open on this unit. Mutant pass is reviewer's next step (gates/mutants/ for
this unit still only holds pre-existing FCB-5..8 mutants — none yet for FCB-9/FCB-10, which is expected:
mutants follow acceptance).
