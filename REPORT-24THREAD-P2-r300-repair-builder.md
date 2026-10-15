# REPORT — `24THREAD-P2` / `gates/L3.7` r300 repair (builder)

## What this is

`REVIEW-r300-accept-24INGEST-P7-and-24THREAD-P2-T10.md` accepted T10 on its own two required mutants,
but recorded a rot found by the full-unit sweep: `l37-scale-recapped-lookup` (T9, `24THREAD-P1`, accepted
at r279) went vacuously GREEN under its own mutation, because T10's fusion makes turn 2's query in T9's
fixture contain the literal substring `"scalecheck seed"` (fusion always prepends the current question
first), and the fixture's retrieval dispatch at `cmd/scd/verbs_gate.go:906` matched on `strings.Contains`.
Ordinary retrieval then reached `threadScaleChunk` by an unrelated path, masking whether `threadChunks`'s
own uncapped by-id re-fetch (the mutated mechanism) still worked. `gates/L3.7/CONTRACT.md` §5 item 7's
dated note (change log row 5a) names the required fix and marks it BUILDER-owed — the licensed
`-tags gate` injection surface, same class as this unit's own change-log items 3/4, never a reviewer edit.

## What I built

- **`cmd/scd/verbs_gate.go:906`**: narrowed the fixture retrieval dispatch's T9 branch from
  `strings.Contains(q, "scalecheck seed")` to an exact match against turn 1's own un-fused question
  literal (`q == "scalecheck seed: does thread memory survive a corpus larger than any retrieval cap?"`).
  A fused follow-up query can never equal that literal alone (fusion always prepends the CURRENT
  question first), so the dispatch no longer fires on a fused query the way it fired on turn 1's bare
  one — closing the collision for any thread length, not just T9's fixture's own two-turn case. No
  other product code touched: `threadChunks` (T9's actual mechanism) is unmutated and was already
  confirmed correct by both the r279 builder and the r300 reviewer's own full read.

## Gates' state

```
CGO_ENABLED=1 go build ./...                                    # clean
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/L3.7/...
  TestL37T10_ThreadedRetrievalFusion            PASS (both subtests)
  TestL37T9_ThreadCitationSurvivesCorpusScale   PASS
  TestL37T5a/T5b/T6                             PASS (unchanged)
  TestL37Thread (T1/T2/T3/T4/T7/T8)             PASS (all 7 subtests)
ok  	superconductor/gates/L3.7	36.685s
```

Exact commands run, in order:

```
CGO_ENABLED=1 go build ./...
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/L3.7/...
sh scripts/citations.sh --check                                   # violations=0
sh scripts/lineage.sh --check                                      # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/ # ok
```

I did **not** run `sh scripts/mutants.sh --apply`/`--apply-all` against this fix. CONTRACT.md §5 item 7's
own dated note explicitly assigns re-running `l37-scale-recapped-lookup` to confirm RED again as
**reviewer-owed once this lands** — and the working tree currently carries unrelated, uncommitted
reviewer WIP under `gates/grounding-frame-clause-boundary/` (FCB-5/FCB-6 amendment in progress) that this
builder must not touch or risk via the mutant runner's dirty-file snapshot/restore machinery. Read the
mutant script by hand instead (`gates/L3.7/mutants/l37-scale-recapped-lookup.sh`) to confirm its predicted
effect still matches the current code shape (it mutates `cmd/scd/verbs.go`'s `e.chunksByID(ids)` loop to
`e.corpus`, unrelated to the line I changed) and traced by hand that an exact-match dispatch cannot be
satisfied by a fused query, which is the entire mechanism of the rot. This is a reasoned argument, not a
measurement — the reviewer's own re-run is still the pass.

## HOLES

None new. This closes exactly the one named gap in CONTRACT §5 item 7's dated note. `--apply-all
gates/L3.7` as a whole is still not a reviewer-confirmed clean pass as of this commit — that confirmation
is the next step, per the CONTRACT's own assignment, not mine to claim.

## Commit

`ce1f91862` — `cmd/scd/verbs_gate.go` only, no `gates/**` touched.
