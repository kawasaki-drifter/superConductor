# REVIEW-CODE-r60 — `G-CODEan`/`G-CODEao` acceptance mutant pass (`24CODE-P44`, `D-15`/`D-C6`)

**Tree:** `surface/code`. **Phase:** reviewer, round 60. **Starting point:** `b852db188` (BUILDER b58:
`D-15`/`D-C6` built — `num_ctx`/`reasoning_effort` on the wire, `maxTurnTokens` re-derived to 16384,
`G-CODEan`/`G-CODEao` now GREEN) at `HEAD` when this round began.

## 1. Which work this is

`REPORT-CODE-b58.md` §7 and `REVIEW-CODE-r59.md` §5 both name the exact next step: "write the mutant
pass for `G-CODEan`/`G-CODEao` and accept." Per this role's own §2 phase table, a unit whose gates are
green and whose `gates/<unit>/mutants/` has no entries for those gates is ACCEPTANCE (phase A) — the only
work that was mine to do this round.

**A new ruling landed mid-round, noted but not worked:** partway through this round the operator's hand
committed `e74aaddbe` (re-landing `D-C5`/`D-C6` into `DECISIONS-LOG.md` for real, closing `24CODE-P45`,
and ruling `D-C7` on `24CODE-P46` — a Code-bound `Turn` must send native `tools`, drop `response_format`,
and parse `tool_calls` into `agent.Step{ToolCall}`, gates `G-CODEap`/`G-CODEaq`). `ops/conductor/
ADDENDUM.md` §0 now names both `24CODE-P44` and `24CODE-P46` as obligations ahead of run-2. I checked
`git status --porcelain` immediately after noticing the new commit — clean except my own new, uncommitted
mutant files — so the hand's commit did not collide with anything in flight here. `G-CODEap`/`G-CODEaq`
is real, un-started reviewer work and the next actionable item (named in §5 below), but starting a second
gated unit's CONTRACT-and-gate authoring from scratch was more than one round's work on top of finishing
this round's acceptance cleanly; left named, not worked, rather than left half-done.

## 2. What I did

Verified `G-CODEan`/`G-CODEao` GREEN first, against the real fix (confirmed `services/inference/
ollama.go` now carries `Options{NumCtx: turnContextWindow}`, `ReasoningEffort: reasoningEffort`, and
`maxTurnTokens = 16384`, read directly before writing anything):

```
CGO_ENABLED=1 go test -tags gate -count=1 -run 'TestGCodean_TurnCarriesExplicitContextWindowAndReasoningLevel$' -v ./gates/code/...
  PASS
CGO_ENABLED=1 go test -tags gate -count=1 -run 'TestGCodeao_OutputBudgetCoversHighReasoningTurns$' -v ./gates/code/...
  PASS
```

Wrote three mutants into `gates/code/mutants/`, one per named defect. `G-CODEan` asserts two independent
sub-properties (an explicit context window AND a pinned reasoning level) — a single combined mutant that
dropped both at once would not prove the gate catches either field missing on its own, so it gets two:

- **`g-codean-drop-reasoning-effort.sh`** — removes `ReasoningEffort` from both `chatRequest`'s type
  definition and `Turn`'s literal, reproducing the exact pre-fix shape (no `reasoning_effort` anywhere on
  the wire). A real ship-able regression: C11's model review names a pinned reasoning level a
  requirement for gpt-oss's published coding scores to reproduce at all.
- **`g-codean-drop-num-ctx.sh`** — same treatment for `Options`/`NumCtx` (no `num_ctx` anywhere on the
  wire). A real ship-able regression: the runtime default silently truncates an agent's transcript, the
  exact failure mode C11 names.
- **`g-codeao-undersized-budget.sh`** — reverts `maxTurnTokens` from 16384 back to D-14's original 2048,
  below the ruling's 8192 floor. A real ship-able regression: the exact pre-D-15 value, now undersized
  the moment a pinned HIGH reasoning level spends output tokens on a chain-of-thought before its answer.

All three verified individually, in the foreground, per `ops/conductor/ADDENDUM.md` §0's reviewer rule
for this unit (no `--apply-all`/`--apply-live` sweep is this role's to run here):

```
sh scripts/mutants.sh --apply gates/code/mutants/g-codean-drop-reasoning-effort.sh
  g-codean-drop-reasoning-effort.sh: RED (gate TestGCodean_TurnCarriesExplicitContextWindowAndReasoningLevel$ caught it; GREEN before the mutation)

sh scripts/mutants.sh --apply gates/code/mutants/g-codean-drop-num-ctx.sh
  g-codean-drop-num-ctx.sh: RED (gate TestGCodean_TurnCarriesExplicitContextWindowAndReasoningLevel$ caught it; GREEN before the mutation)

sh scripts/mutants.sh --apply gates/code/mutants/g-codeao-undersized-budget.sh
  g-codeao-undersized-budget.sh: RED (gate TestGCodeao_OutputBudgetCoversHighReasoningTurns$ caught it; GREEN before the mutation)
```

`git status --porcelain -- services/inference/ollama.go` confirmed clean (tree restored) after each of
the three applies.

No rot: all five of `G-CODEak`/`G-CODEal`/`G-CODEam`/`G-CODEan`/`G-CODEao` still PASS together after the
mutant sequence:

```
CGO_ENABLED=1 go test -tags gate -count=1 -run 'TestGCodeak_TurnCarriesAnOutputBudget$|TestGCodeal_FinishReasonLengthIsATurnError$|TestGCodeam_TurnReturnsPromptlyWhenTheCallersContextIsCancelled$|TestGCodean_TurnCarriesExplicitContextWindowAndReasoningLevel$|TestGCodeao_OutputBudgetCoversHighReasoningTurns$' -v ./gates/code/...
  PASS (all five)
```

Recorded the pass in `gates/code/CONTRACT.md` (a new history-table row, Amendment round 28/r60) and
appended an acceptance paragraph directly under the `G-CODEan`/`G-CODEao` gate table. Appended an
acceptance note to `OPEN-FINDINGS.md`'s `24CODE-P44` row (builder-step-done + reviewer-acceptance-done,
`G-CODEan`/`G-CODEao` marked DONE) — did not touch the row's `Status` cell beyond that append, per this
role's standing rule that `Status` is the operator's/delegated adjudicator's to set. Ran the
`OPEN-FINDINGS.md` edit protocol: `git diff --stat` confirmed the edit is a single-line change (no line
count drift), `sh scripts/citations.sh --check` is `violations=0` after.

## 3. Where `b58` and `r59` were right

`r59`'s choice not to pin the exact frozen constants in the gate (only presence, an 8192 floor for
`num_ctx`, non-empty for `reasoning_effort`, and cross-call consistency) is exactly what let `b58`'s
actual derivation (`"high"`, 32768, 16384) land without reopening a frozen gate — the mutants this round
prove the SHAPE holds without needing to know or assert the specific numbers. `b58`'s own choice to leave
`services/inference/complete.go`'s incidental field growth unspecial-cased (dead code, no caller, no
gate) was correct and needed no correction here.

## 4. My own errors, named

None caught this round on the acceptance work itself. One judgment call, named rather than silently
made: I chose not to start `G-CODEap`/`G-CODEaq` (the fresh `D-C7` gates) in the same round as this
acceptance, even though `ops/conductor/ADDENDUM.md` §0 now lists both as obligations ahead of run-2 and
the severity-first rule (§4 of the addendum) says a HIGH that is actionable outranks continuing
lower-severity work. My reasoning: this acceptance was already in flight when `D-C7` landed mid-round,
finishing it cleanly (verify, mutate, write up, commit) was itself a full round's worth of the discipline
this file demands, and starting a second unit's CONTRACT-and-gate authoring on top risked doing both
half-attentively. A reader who disagrees with that call should treat `G-CODEap`/`G-CODEaq` as the
unambiguous next item, not a deferred option.

## 5. Next actionable work

- **The reviewer, next round:** author `gates/code/CONTRACT.md`'s `G-CODEap`/`G-CODEaq` section and a
  new `//go:build gate` test file for `D-C7`/`24CODE-P46` — a Code-bound `Turn` must send the registered
  tool set via Ollama's native `tools`/`tool_choice`, must not force `response_format`/`claimsSchema` on
  that path, and a `tool_calls` reply must become `agent.Step{ToolCall: ...}` with the tool's result
  threaded back as a `role: tool` message. Read `services/inference/ollama.go` and `services/agent/
  loop.go` directly, unfixed, before writing the CONTRACT text — same discipline this round and `r59`
  both used. Do NOT read ahead into any builder work on this, since none exists yet.
- **The prover:** falsify this round's `G-CODEan`/`G-CODEao` acceptance (`24CODE-P44`'s next step per the
  addendum's own ordering).
- **The operator's hand:** the full `gates/code` sweep still predates both this round's three new
  mutants and `24CODE-P39`'s own fix; the eventual re-sweep should cover all of it together before run-2.

## 6. Tree-wide checks, this round

```
git status --porcelain -- gates cmd services api core scripts superConductor   clean before, 6 new files after (3 mutant .sh/.gate pairs)
sh scripts/citations.sh --check                                                violations=0 (cited=443, resolving=438)
sh scripts/lineage.sh --check                                                  violations=0 (files=452, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/            ok (5.5s)
just tripwire (foreground, polled to completion)                              TRIPWIRE: deterministic subset GREEN
```
