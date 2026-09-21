# TODO — `gates/ask-dispatch` (H-L57-2), builder lane

Gated by REVIEW-r188 (HEAD `950358fde`). Contract: `gates/ask-dispatch/CONTRACT.md`. Gate:
`gates/ask-dispatch/g_dispatch_seam_test.go`, `G-DISP-a..e`.

## Status: GATES GREEN, done for the builder — awaiting reviewer's mutant pass

## What I built

`cmd/scd/verbs.go` `handleAsk` (commit `f37a3b7f9`): after decoding/validating the request, a new
`classifyAskKind` call dispatches:

- `envelope.Report` → `s.verbs.streamReport` (unchanged report assembler)
- `envelope.Computation` → `s.compute.streamComputation` if `s.compute != nil`, else falls through to
  answer (default-conservative — an unprovisioned compute engine is not a reason to 501 a request that
  WAS an ask)
- everything else (including the unprovisioned-compute fallthrough) → `s.verbs.streamAnswer`, today's
  only behaviour, unchanged

`classifyAskKind` is a plain lexical heuristic (two `regexp` patterns: `calculationSignal`,
`documentSignal`), deliberately unsophisticated per CONTRACT.md §0 ("mechanism is the builder's" — only
the three observable outcomes and the conservative default are frozen). Asymmetric on purpose: the bar
to leave the answer default is a strong, unambiguous surface signal (an authoring verb governing
"report"/"document", or an explicit calculate/compute/arithmetic-expression signal); the bar to stay on
it is nothing. Reasoning is in the function's own doc comment, matching P12's asymmetric-cost argument.

Did NOT touch `handleReport`, `handleCompute`, `streamAnswer`, `streamReport`, `streamComputation`, or
any assembler — CONTRACT.md §0's "does not own" list, confirmed by G-DISP-e staying green.

## Gate run (HEAD `f37a3b7f9`, `go test -tags gate -run TestAskDispatch -v ./gates/ask-dispatch/`, 6.9s)

```
--- PASS: TestAskDispatch/GDISPa_document_shaped_ask_routes_to_report
--- PASS: TestAskDispatch/GDISPb_calculation_shaped_ask_routes_to_computation
--- PASS: TestAskDispatch/GDISPc_plain_question_still_answers
--- PASS: TestAskDispatch/GDISPd_kind_always_stamped_and_closed
--- PASS: TestAskDispatch/GDISPe_direct_doors_unaffected
PASS
```

## Integrity sweep, all green (post-commit `f37a3b7f9`)

- `sh scripts/citations.sh --check` → `violations=0` (cited=361 resolving=356)
- `sh scripts/lineage.sh --check` → `violations=0` (files=386)
- `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → `ok`
- `CGO_ENABLED=1 go build ./...` → clean
- `just tripwire` → deterministic subset GREEN, no new tripwire changed

## HOLES (carried, not mine to close — restated from CONTRACT.md §2, not new)

- Mechanism-blind: these fixtures cannot prove the heuristic generalizes to real operator phrasing
  outside `documentSignal`/`calculationSignal`'s patterns. LIVE dogfood property.
- Genuinely-ambiguous-input default-to-answer is asserted by construction (asymmetric bar above) but not
  separately gated — same reasoning CONTRACT.md §2 already gives.

## Next

Reviewer's acceptance mutant pass against `gates/ask-dispatch/CONTRACT.md` §3's five named mutants
(stuck-on-answer, kind-not-stamped, report/compute-door-touched, bait-leaks-through). I did not write
`mutants/` — not mine to write.
