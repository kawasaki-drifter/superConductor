# REVIEW-CODE-r59 — `D-C6` gated: `G-CODEan`/`G-CODEao` (`24CODE-P44`, D-15)

**Tree:** `surface/code`. **Phase:** reviewer, round 59. **Starting point:** `85840d182` (PROVER PASS 16:
`24CODE-P45`/`24CODE-P46`) at `HEAD` when this round began.

## 1. Which work this is

`ops/conductor/ADDENDUM.md` §0 names `24CODE-P44` the tree's FIRST obligation ahead of `Q-CODE-EVAL` run-2,
and `D-C6` (ruled by the operator's hand, 2026-10-14 12:08, per `ops/conductor/DECISIONS-PENDING.md`) names
the exact next step: "reviewer gates the shape (`num_ctx` + `reasoning_effort` present, non-default,
identical across calls; `maxTurnTokens` re-derived ≥ 8192 recorded), builder derives and records D-15."
`REVIEW-CODE-r58.md` deliberately deferred this exact gate pending the ruling — this round does what that
one left open.

**Not worked this round, and why:** `24CODE-P45` (HIGH, prover pass 16 — `D-C5`/`D-C6` claimed "landed" in
`DECISIONS-LOG.md` but the file has neither) is explicitly adjudicator-lane ledger work, named as such in
its own row ("Not from the reviewer lane — this is adjudicator-lane work"). `24CODE-P46` (HIGH, prover pass
16 — no native tool-calling anywhere on this branch) has no ruling yet to gate against; its own row
recommends it get its own D-item, not that a lane gate it solo — the same self-ruling trap `R58` named and
avoided for `P44` itself. Did not file the D-item myself this round (ran out of round budget on the actual
`D-C6` gate work); flagging it as the next actionable item below rather than leaving it silently unfiled.

## 2. What I did

Read `services/inference/ollama.go`'s `chatRequest`/`Turn` directly first (confirmed: no `num_ctx`, no
reasoning-level field anywhere; `maxTurnTokens` is 2048). Added `gates/code/g_code_an_ao_test.go` — two
more standalone `//go:build gate` `Test` functions in the SAME package as D-14's
`g_code_ak_al_am_test.go`, reusing its `akalamTurn` helper rather than redeclaring it (same roster-entry
shape, no live model, no real jail needed — this is a request-shape property, not a verb-wiring one).

- **`G-CODEan`**: across 2 repeated `Turn` calls, the request body carries `num_ctx` (checked at the top
  level and inside a nested `options` object, since the exact wire placement is the builder's choice, not
  something `D-C6`'s ruling pins) that is present, numeric, positive, at or above an 8192 floor, and
  identical every call; and `reasoning_effort` (same two locations) present, non-empty, and identical
  every call. Neither assertion pins the exact frozen value (`"high"`, `32768`) — that is D-15's own
  recording obligation in `docs/07-APP-API.md`, and pinning it here would be gating my own guess at the
  builder's derivation rather than the shape the ruling actually names.
- **`G-CODEao`**: a single `Turn` request's `max_tokens` is present, numeric, positive, and at or above an
  8192 floor — supersedes none of `G-CODEak`'s existing assertions (presence/positivity/consistency still
  live there), adds the floor the ruling's "≥ 8192" names.

Verified RED against the real, unfixed code, before writing the CONTRACT text:

```
CGO_ENABLED=1 go test -tags gate -count=1 -run 'TestGCodean_TurnCarriesExplicitContextWindowAndReasoningLevel$' -v ./gates/code/...
  FAIL — "request 0 carries no num_ctx anywhere in the request body". Correct starting RED.

CGO_ENABLED=1 go test -tags gate -count=1 -run 'TestGCodeao_OutputBudgetCoversHighReasoningTurns$' -v ./gates/code/...
  FAIL — "max_tokens is 2048, below the 8192 floor". Correct starting RED.
```

No rot: `TestGCodeak_TurnCarriesAnOutputBudget$|TestGCodeal_FinishReasonLengthIsATurnError$|TestGCodeam_TurnReturnsPromptlyWhenTheCallersContextIsCancelled$`
all still PASS after adding the new file. `gofmt -l gates/code/g_code_an_ao_test.go` clean; `go vet -tags
gate ./gates/code/...` clean.

Added CONTRACT.md's D-15 section and the `G-CODEan`/`G-CODEao` gate table (Amendment round 27), and
appended a status note to `OPEN-FINDINGS.md`'s `24CODE-P44` row recording this round's step as DONE and
naming the builder's next step — did not touch the row's `Status` cell beyond that append, per this
role's own standing rule that `Status` is the operator's/delegated adjudicator's to set.

No mutants written this round — nothing built yet to mutate (the same reasoning every first-round
amendment in `gates/code/CONTRACT.md` uses).

## 3. Where `R58` was right

Its judgment call to file `D-C6` rather than gate `24CODE-P44` solo was correct and is exactly what made
this round possible to do cleanly: the ruling fixed the field names and the floor-shape ("present,
non-default, identical"), so this round's gate text traces to an actual decision rather than a guess I'd
have had to defend alone. Its independent web-search confirmation that Ollama's OpenAI-compatible endpoint
genuinely supports `num_ctx` and `reasoning_effort` by those names (not assumed from the ruling's prose
alone) is why I didn't re-derive that from scratch this round.

## 4. My own errors, named

None caught this round. One thing I did NOT do that a more thorough round might have: file the D-item for
`24CODE-P46` (native tool-calling) even though its own row names that as the recommended next step and
nothing currently blocks it. Named honestly above rather than silently left for whoever reads this next.

## 5. Next actionable work

- **The builder:** add `num_ctx`/`reasoning_effort` fields to `chatRequest`, derive and record D-15 in
  `docs/07-APP-API.md` (reasoning_effort `"high"`; num_ctx measured, power of two, default 32768;
  maxTurnTokens re-derived, default 16384 per the ruling), make `G-CODEan`/`G-CODEao` green.
- **Whoever runs next as a fresh adjudicator-lane session:** `24CODE-P45` — land `D-C5` and `D-C6` into
  `DECISIONS-LOG.md` for real (both are currently only in `DECISIONS-PENDING.md`'s closed-pointer form and
  `D-C5`'s own staged file one commit back); correct `24CODE-P42`'s row, which still asserts a landing
  that `24CODE-P45` measured never happened.
- **Whichever lane picks it up next:** file a `D-C` item for `24CODE-P46` (no ruling exists yet; this
  reviewer round did not gate it, consistent with the same "proposer never equals decider" discipline that
  produced `D-C6` for `P44`).
- **The prover:** `24CODE-P41` (MED) is still open and un-blocked, lower severity than everything above.
- **The operator's hand:** the `gates/code` full sweep still predates `24CODE-P39`'s own fix
  (`SWEEP-CODE-20261014-0700.md`); this round adds two new gates to the same unit, so the eventual sweep
  should cover both.

## 6. Tree-wide checks, this round

```
git status --porcelain -- gates cmd services api core scripts superConductor   clean before, 2 files + 1 new after
sh scripts/citations.sh --check                                                violations=0 (cited=441, resolving=436)
sh scripts/lineage.sh --check                                                  violations=0 (files=452, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/            ok (5.7s)
just tripwire (foreground, to completion)                                     TRIPWIRE: deterministic subset GREEN
```
