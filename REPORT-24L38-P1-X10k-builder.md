# REPORT — builder, gates/L3.8 X10k (`24L38-P1`/`24L38-P2` lineage), arc 5

## What I built

`REVIEW-r333` (`6d53d4c07`) gated X10k — the cross-passage merge attempt must correctly fall back —
confirmed RED at authoring because `cmd/scd/verbs_gate.go`'s scripted composer canary had no reply for
`CONTRACT.md` §2a case 3's `"crossmerge"` trigger. Before touching anything, I read
`services/agent/compose.go`'s `composedSentenceVerified` to check whether the product's own ALL-cites
conjunction was already correct (it is — a plain loop that returns `false` the moment any cited passage
doesn't back the text, built for X10f/g/h, untouched by this round). So this unit was a pure fixture
addition, not a product-logic change.

Added Case 3 to `composeReply` (`cmd/scd/verbs_gate.go`), between the existing `"composerfail"` trigger
(Case 2) and the clean-case match (renumbered Case 4, since it reads the same Statements list and would
otherwise also match this question): reads back the projection-floor and convoy-restatement claims' own
Statement numbers from the prompt the real grouping assigned, and replies with `CONTRACT.md` §2a case 3's
frozen text, tagging the projection-floor sentence to both passages even though only one backs it.

Committed the fixture change (`6e4889a6a`) before running the gate — `gates/L3.8/harness_l38_test.go`'s
`l38CloneHEAD` clones from `HEAD`, so a working-tree-only edit is invisible to it (the same discipline
`REVIEW-r334` named for its own X10l mutant verification).

## Gates' state

```
CGO_ENABLED=1 go build ./...                                                   clean
CGO_ENABLED=1 go test -tags gate -count=1 -run 'TestGL38X10k_' -v ./gates/L3.8/...   PASS
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L3.8/...                    ok, 167.5s (all 20 gates)
sh scripts/citations.sh --check                                                violations=0
sh scripts/lineage.sh --check                                                  violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/             ok
just tripwire                                                                  deterministic subset GREEN
```

No regression on X1-X10j or X10l — the full package run is 20/20 PASS.

## HOLES

None new. `CONTRACT.md` §5 already recorded X10k's own mutant as a SHAPE (weaken
`composedSentenceVerified`'s conjunction from ALL to ANY) rather than a runnable file, deferred because
the gate was still red on the unmutated tree going into this round. Now that it is green, that mutant can
be written and run for real — reviewer work, not mine; not done here, consistent with
`gates/README.md`'s discipline that a mutant precedes acceptance, not authoring.

## Nothing I think is wrong in GATES.md/CONTRACT.md

X10k's CONTRACT text, fixture, and test were all correct as frozen — the gate was red for exactly the
reason `REVIEW-r333` named (a missing fixture case, not a broken property), and nothing needed correcting
to make it pass.

## Next

No unit in `gates/L3.8/CONTRACT.md` is RED-and-waiting for the builder as of `6e4889a6a`. The reviewer's
next move is X10k's acceptance mutant (now runnable) and/or the full `gates/L3.8` mutant-pass sweep per
`REVIEW-r332`'s own "Next" note (18/18 → 20/20 once both X10k's and X10l's mutants are folded in as real
files rather than shapes/one-off runs).
