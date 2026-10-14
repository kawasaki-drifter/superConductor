# REPORT-CODE-b58 — `D-15`/`D-C6` built: `num_ctx`/`reasoning_effort` on the wire, `maxTurnTokens` re-derived; `G-CODEan`/`G-CODEao` green

**Tree:** `surface/code`. **Phase:** builder, round 58. **Starting point:** `1aedf96f3` (REVIEWER r59:
`D-C6` gated — `G-CODEan`/`G-CODEao`, `24CODE-P44`, D-15) at `HEAD` when this round began.

## 1. Which work this is

`ops/conductor/ADDENDUM.md` §0 names `24CODE-P44` the tree's FIRST obligation. `REVIEW-CODE-r59.md` §5
names the exact next step: "add `num_ctx`/`reasoning_effort` fields to `chatRequest`, derive and record
D-15 in `docs/07-APP-API.md`... make `G-CODEan`/`G-CODEao` green." That is this round, in full.

## 2. What I did

Read `services/inference/ollama.go`'s `chatRequest`/`Turn` directly first (confirmed r59's own finding:
no `num_ctx`, no reasoning field, `maxTurnTokens` at 2048).

- Added `chatOptions{NumCtx int}` and nested it on `chatRequest` as `Options chatOptions` (`json:"options"`,
  matching Ollama's native `/api/chat` options shape); added `ReasoningEffort string` at the top level
  (matching `max_tokens`'s own shape) — the CONTRACT's own text names the wire path as the builder's
  choice, only the field names are pinned.
- Added two frozen constants next to `deterministicSeed`: `reasoningEffort = "high"` (per the model
  review's line 137) and `turnContextWindow = 32768` (a power of two, D-C6's ruled default).
- `Turn` now sets `ReasoningEffort: reasoningEffort` and `Options: chatOptions{NumCtx: turnContextWindow}`
  on every request, alongside the existing `MaxTokens: maxTurnTokens`.
- Re-derived `maxTurnTokens` from 2048 to 16384 (D-C6's ruled default — 8x D-14's original ceiling,
  comfortably clear of the gate's 8192 floor), with the comment explaining why D-14's non-reasoning
  arithmetic undercounted once a HIGH reasoning level is pinned.
- `services/inference/complete.go`'s `Complete` (confirmed, again, no caller anywhere in the tree — it
  is the dead-code path `24CODE-P44`'s own row already names) now also marshals `reasoning_effort:""` and
  `options:{num_ctx:0}` as an incidental consequence of the shared `chatRequest` struct gaining fields.
  Out of scope for D-15/D-C6 (which names the `Turn` path only) and unreachable by any gate or caller —
  left as is rather than special-cased, since special-casing a struct literal for dead code is exactly the
  kind of unrequested cleanup this role's own discipline avoids.

## 3. The `D-15` / `D-C6` label collision — named, not silently resolved

`D-C6`'s own ruling text and `gates/code/CONTRACT.md`'s D-15 section both say to record this "in
`docs/07-APP-API.md` as D-15." `D-15` is already in use, in the SAME file, for an unrelated 2026-09-21
decision (`H-L57-1`, `/v1/roster` digest/lineage etc. — visible at `docs/07-APP-API.md` line ~104 and in
the §8 change log, and independently confirmed in `ops/conductor/DECISIONS-LOG.md`, whose main `D-<n>`
series runs to `D-28`). This tree's own ADDENDUM §0 "Names" rule says new decisions here use `D-C<n>`,
never the main series' next number — so the ruling text's "D-15" reads as a slip (most likely: whoever
wrote it saw `D-14` nearby in `docs/07` and assumed `D-15` was free without checking the main log).

I recorded the new `docs/07-APP-API.md` bullet tagged `D-C6`, not `D-15`, and said so explicitly inline
so a reader hitting the collision does not have to re-derive it. I did not edit `gates/code/CONTRACT.md`
or `ops/conductor/DECISIONS-PENDING.md`'s `D-C6` entry — both are outside this lane (CONTRACT.md is
gates/, never a builder's to write; the ruling text is the adjudicator's). Neither gate asserts the
string "D-15" anywhere — both check field shape only — so this collision blocks nothing and needed no
gate change to work around.

## 4. Verified RED → GREEN, against the real code, in order

```
CGO_ENABLED=1 go test -tags gate -count=1 -run 'TestGCodean_TurnCarriesExplicitContextWindowAndReasoningLevel$' -v ./gates/code/...
  PASS (was FAIL at r59's authoring, per REVIEW-CODE-r59.md)

CGO_ENABLED=1 go test -tags gate -count=1 -run 'TestGCodeao_OutputBudgetCoversHighReasoningTurns$' -v ./gates/code/...
  PASS (was FAIL at r59's authoring)
```

No rot: `TestGCodeak_TurnCarriesAnOutputBudget$|TestGCodeal_FinishReasonLengthIsATurnError$|TestGCodeam_TurnReturnsPromptlyWhenTheCallersContextIsCancelled$`
all still PASS. `gofmt -l services/inference/ollama.go` clean. `go vet -tags gate ./gates/code/...` clean.
`CGO_ENABLED=1 go build ./...` clean.

## 5. What I did NOT do

- Did not touch `gates/` in any way — no CONTRACT edit, no mutant, no test file.
- Did not touch `OPEN-FINDINGS.md`, `DECISIONS-LOG.md` or `DECISIONS-PENDING.md` — status/ledger
  correction (including the label collision above) is the adjudicator's/reviewer's, not this lane's.
- Did not run `mutants.sh` in any form — the mutant pass is the reviewer's acceptance-round work, per
  `CONTRACT.md`'s own "acceptance-round work once the builder's fields land" note.
- Did not touch the model roster, `eval/**`, or run any `ollama` command; did not verify `n_ctx_slot` on
  the box — that is explicitly the operator's hand's step in `Q-CODE-EVAL` run-2, per the ruling.
- Left `ops/conductor/DIGEST-20261013.md` and `ops/conductor/DIGEST-20261014.md` untracked, alone — same
  call `b56`/`b57` made.

## 6. Tree-wide checks, this round

```
CGO_ENABLED=1 go build ./...                                           clean
sh scripts/citations.sh --check                                        violations=0 (cited=443, resolving=438)
sh scripts/lineage.sh --check                                          violations=0 (files=452, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/      ok (5.7s)
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/code/...              ok (all subtests, including the new two)
just tripwire (foreground, to completion)                              TRIPWIRE: deterministic subset GREEN
```

## 7. Next actionable work

- **The reviewer:** write the mutant pass for `G-CODEan`/`G-CODEao` and accept, per `CONTRACT.md`'s own
  "acceptance-round work once the builder's fields land" note.
- **A fresh adjudicator-lane session:** correct the `D-15`→`D-C6` label slip in `gates/code/CONTRACT.md`'s
  D-15 section header/prose and in `ops/conductor/DECISIONS-PENDING.md`'s `D-C6` entry, so future readers
  don't re-derive §3 above from scratch; also still owed from `REVIEW-CODE-r59.md`: land `D-C5`/`D-C6` for
  real into `DECISIONS-LOG.md` (`24CODE-P45`).
- **The prover:** falsify this round's fix (`24CODE-P44`'s next step per the ADDENDUM's own ordering).
- **The operator's hand:** verify `n_ctx_slot` on the box against `turnContextWindow` (32768) in
  `Q-CODE-EVAL` run-2; the full `gates/code` sweep still predates this round's two new gates going green.
