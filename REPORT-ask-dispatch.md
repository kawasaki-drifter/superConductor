# REPORT — `gates/ask-dispatch` (H-L57-2), builder lane

*Builder lane, delegated (`docs/00` §6, 2026-09-19). Not operator-reviewed.*

Gated by REVIEW-r188 (starting HEAD `950358fde`). Built and committed at `f37a3b7f9`.

## What I built

`cmd/scd/verbs.go`'s `handleAsk` now dispatches instead of calling `streamAnswer` unconditionally
(`verbs.go:245-283` was the confirmed-absent state the reviewer gated against). A new
`classifyAskKind(question string) envelope.Kind` looks at the request text with two `regexp` signals:

- `documentSignal` — an authoring verb (write/draft/prepare/produce/generate/compile) governing
  "report"/"document" within 15 characters → `envelope.Report` → routes to the existing
  `s.verbs.streamReport`.
- `calculationSignal` — an explicit calculate/compute verb, "square root", or a digit-operator-digit
  arithmetic expression → `envelope.Computation` → routes to `s.compute.streamComputation` (falls
  through to the answer default if `s.compute` is unprovisioned — a nil compute engine is not a reason
  to 501 a request that was, in fact, an ask).
- neither signal → `envelope.Answer` (today's only behaviour) → `s.verbs.streamAnswer`, unchanged.

No change to `handleReport`, `handleCompute`, `streamAnswer`, `streamReport`, `streamComputation`, or
any assembler. `CONTRACT.md` §0's ownership boundary held without needing to touch anything downstream
of the routing decision — confirmed by `G-DISP-e` staying green with no edits on my part.

## Gates' state

`go test -tags gate -run TestAskDispatch -v ./gates/ask-dispatch/`, clean-clone of HEAD `f37a3b7f9`, 6.9s:

```
--- PASS: TestAskDispatch/GDISPa_document_shaped_ask_routes_to_report
--- PASS: TestAskDispatch/GDISPb_calculation_shaped_ask_routes_to_computation
--- PASS: TestAskDispatch/GDISPc_plain_question_still_answers
--- PASS: TestAskDispatch/GDISPd_kind_always_stamped_and_closed
--- PASS: TestAskDispatch/GDISPe_direct_doors_unaffected
PASS
```

5/5 green, including the two the reviewer recorded RED at authoring time (`G-DISP-a`/`-b`) and the
three floor/regression properties that were already green (`G-DISP-c`/`-d`/`-e`), all still green.

`gates/ask-dispatch/mutants/` remains empty — correctly, per `CONTRACT.md` §3: a mutant patches an
implementation and cannot precede one; it is the reviewer's to write now that the implementation exists.

## Exact commands run

```
CGO_ENABLED=1 go build ./...
git add cmd/scd/verbs.go
git commit -m "BUILDER H-L57-2: dispatch /v1/ask to the assembler its shape asks for" ...
go test -tags gate -run TestAskDispatch -v ./gates/ask-dispatch/
sh scripts/citations.sh --check        # violations=0
sh scripts/lineage.sh --check          # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   # ok
just tripwire                          # deterministic subset GREEN
```

## HOLES

Restated from `CONTRACT.md` §2 — not new, not mine to close:

- **Mechanism-blind by construction.** The two regexes prove the three named fixtures route correctly;
  they cannot prove the heuristic generalizes to the full range of real operator phrasing. That is a
  LIVE dogfood property, owed on the deployed shell once `H-L57-1`'s header work lands, not something a
  wiring-tier gate can see in advance.
- **Default-to-answer under genuine ambiguity is asserted by construction** (the bar to leave the
  default is a strong signal; the bar to stay on it is none) but not separately gated, for the same
  reason the CONTRACT names: an honestly-ambiguous fixture would be tuned to one implementation's blind
  spot.

## Contract/gate disagreement

None. I read `CONTRACT.md` and the gate file before writing any implementation, per method §1; found no
argument to make against either.

## Next

Reviewer's acceptance mutant pass against `CONTRACT.md` §3's five named mutants (stuck-on-answer,
kind-not-stamped, report-door-touched, compute-door-touched, bait-leaks-through-the-new-door).
