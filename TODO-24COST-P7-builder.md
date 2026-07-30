# TODO — `24COST-P7` (HIGH, prover pass 47), builder round 14

Gated by `REVIEW-24COST-P7-gate.md` at HEAD `f94345d1`. **Two properties, two units, four gates, three RED.**

## Baseline, measured before any edit (`go test -tags gate -count=1 -p 1 ./gates/loadverify/ ./gates/bounded-read/`)

```
--- FAIL: TestG_BR_h_TheStreamingArtefactReadReachesItsEntryTypeDecision   DID NOT RETURN within 8s
--- FAIL: TestG_BR_i_TheStreamingRefusalIsADecisionAndNotARead             DID NOT RETURN within 8s
--- FAIL: TestG_LVc_AStuckVerifyDoesNotWedgeAnUnrelatedTag                 DID NOT RETURN within 8s
--- PASS: TestG_LVd_ConcurrentColdRequestsVerifyTheArtefactOnce            (green on purpose — the half
                                                                           that forbids paying for LVc)
--- PASS: G-LVa G-LVb  G-BR-a..g                                           the anti-vacuity roster
```

## Gap analysis

### Property (1) — BR-7. The class is every OPEN, not every whole-file READ.

`core/artefact` is BR-3's one home, and what lives there is `ReadWhole` — **open + entry-type + size bound +
LimitReader, fused into one function.** `verifyBlob` (`services/inference/ollama_store.go:191`) cannot call it:
a 21 GB blob must not be buffered. So the precondition and the buffering strategy have to come apart, which is
exactly what BR-7 freezes: *"the entry-type precondition … is separable from what the caller then does with the
descriptor, and there is ONE home for it, which a streaming read uses without inheriting `ReadWhole`'s
allocation."*

**The one home therefore has to be the OPEN, not the READ.** `ReadWhole` becomes a caller of it like everyone
else — otherwise there are two copies of the precondition and BR-3 is re-armed by its own fix.

### Property (2) — LV-3 × LV-4. The lock is not wrong, its EXTENT is.

`verifyOnce` (`services/router/router.go:232-241`) takes `r.mu` — the Router's only mutex — and holds it across
`r.verify`. Serialising per KEY separates LV-3 from LV-4; the contract names that fix in LV-3's own text.
`r.verified map[string]error` cannot express "in flight", so the map's VALUE type has to carry a completion
signal. **The map itself stays under `r.mu` throughout — LV-4's second half is the concurrent-map-write
`fatal error`, and that is a property of the map, not of the hash.**

## Items, in dependency order

1. **`core/artefact` — the one home for the entry-type precondition.** `OpenRegular(path)` /
   `OpenAppend(path, perm)`: `O_NONBLOCK` at the open, `fstat` the DESCRIPTOR, refuse anything that is not a
   regular file, return the open file. No bytes move. Blocks 2, 3, 4.
2. **`ReadWhole` re-pointed at it.** Not optional and not cosmetic: it is what stops item 1 being a second
   copy. Green = `gates/bounded-read` `G-BR-a`..`G-BR-g` + `gates/zeroize-staging` unchanged.
3. **`verifyBlob` → `OpenRegular`.** Reds `G-BR-h` (returns, names the path) and `G-BR-i` (consumes nothing).
4. **The two append sites** — `cmd/superd/main.go:192` (`flight.jsonl`, BOOT) and `cmd/scd/main.go:567`.
   `package main`, so **no gate can see them**; BR-7 puts them in the class and the reviewer MEASURED both
   hanging. Fixing site 2 and leaving these is the round's own law unlearned one file away.
5. **`verifyOnce` — per-key serialisation.** Reds `G-LVc`, must leave `G-LVd` green.
6. Full scoped re-run + `just gates` + the non-gate test suites the four touched packages have.

## Blocking

- 3 is blocked on 1. 2 is blocked on 1. 5 is independent of 1–4 and can land either side.
- Nothing here is blocked on the reviewer.

## State: ALL SIX ITEMS DONE. Four gates green, 9/9 + 4/4.

```
gates/bounded-read  ok 6.572s   9/9    (h, i were RED at f94345d1)
gates/loadverify    ok 0.513s   4/4    (LVc was RED; LVd green before and after)
gates/loadverify -race           ok
gates/...                        only RED = antipattern A03, the committed ledger, 14 symbols
go test ./...                    all ok
skip-sweep (24MUT-P7)            13 PASS, 0 SKIP across the two units
```

## HOLES — the report carries the full text with the argument

- `H-r14-1` — a same-key waiter still blocks forever; `Serve`'s ctx still unused. Deliberate: honouring it
  turns a wait into a refusal for a good artefact, and it is only half a fix anyway.
- `H-r14-2` — `24COST-P5` is inside BR-7 by the amendment's prose and outside it by BR-7's frozen sentence.
  I read the frozen sentence as governing and did not build it.
- `H-r14-3` — `F-r13-1` still unfixed; the `scripts/` rule is blocked behind the reviewer's triage.
- `H-r14-4` — the `!unix` seam is a WIDER hole than the decision that ruled it documentation was priced over.
- `H-r14-5` — `OpenAppend` has no anti-vacuity arm any gate can run. Both sites are `package main`, one is
  the BOOT path, and my probe is deleted. **The weakest evidence in this round.**
- `H-r14-6` — `OpenRegular` returns the `FileInfo` to avoid writing an unreachable second refusal. Choice
  recorded because the alternative reads better and costs a dead branch.

## HANDED BACK TO THE REVIEWER (four; two are defects in the exam)

1. **Three mutants ROTTED** by the refactor — `g-br-d`, `g-br-e`, `g-br-f`. Reported, not repaired.
2. **§9 item-5's mutant prediction is wrong against this build, MEASURED:** `G-BR-h` DOES red when the
   entry-type decision is deleted, on its honesty half.
3. **`G-BR-i` reports the defect it exists to catch as `FIXTURE FAILED`** — `EAGAIN` on an empty pipe is the
   evidence, not a broken fixture. Reds either way, so not vacuous; the diagnosis is inverted.
4. **`gates/superd-resolve` `G-SRES-b` is racy** — synchronises on `.inc` and then reads `.args`, a different
   file written one append per argument. False RED only. Its own failure message contains the proof.
