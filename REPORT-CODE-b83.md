# REPORT-CODE-b83

## What this round built

`D-C15`'s two properties, gated red at `REVIEW-CODE-r86.md` (`gates/code/g_code_bj_bk_test.go`,
`G-CODEbj`/D-28 and `G-CODEbk`/D-29). Commit `f856e52a7`.

**G-CODEbj (D-28)** — `services/agent/loop.go`'s `editDataWindowRef` changed from
`"[omitted: data applied earlier, tool_call_id %q op %d]"` to `"<applied: %d bytes to %s>"` — a
positive-fact value naming the byte count and path, nothing else. `windowEditArgs` now reads each
op's own `"path"` and the decoded length of its own `"data"` string (not `tc.ID`/op-index) to build
the reference, since the new text no longer carries an ID or index at all.

**G-CODEbk (D-29)** — `Loop.Run`, once its `for` loop exhausts `maxSteps` without a `Final`, now
makes exactly one more `Turn` call before returning the step-cap error: it appends
`Message{Role: User, Content: stepCapSummaryPrompt, NoTools: true}` to the transcript and windows it
as usual. A real `Final` there returns as the task's answer (nil error); anything else (error, empty
content, a stray tool call) falls through to the unchanged `"reached maxSteps"` error.

Mechanism chosen for "observe the effect, not a proxy" (CONTRACT left this open): a new
`agent.Message.NoTools bool` field, read only by `ollamaCodeModel.Turn`
(`services/inference/ollama_code.go`) — when the transcript's last message carries it, that one
request omits `Tools` (marshals as JSON `null`, the gate's own "no tools key" bar) and sends
`"tool_choice":"none"` instead of `"auto"`. No change to the single-method `agent.Model` interface,
so none of this tree's other fake `Model` implementations (`cmd/scd/*_gate.go`,
`gates/L3/l31/g_l31_loop_test.go`, `gates/code/g_code_at_au_av_test.go`) needed any change — they
never read the new field.

## Gates' state

```
$ CGO_ENABLED=1 go build ./...                                            -> clean
$ CGO_ENABLED=1 go test -tags gate -count=1 -run 'TestGCodebj_|TestGCodebk_' -v ./gates/code/...
    --- PASS: TestGCodebj_WindowedEditReferenceIsAPositiveValueNotANegation
    --- PASS: TestGCodebk_CapTurnOffersNoToolsAndFinishesWhenTheModelAnswers
    --- PASS: TestGCodebk_CapTurnNoContentLeavesTheStepCapTerminalUnchanged
$ CGO_ENABLED=1 go test -tags gate -count=1 ./gates/code/...              -> ok (5.4s, no rot)
$ CGO_ENABLED=1 go test -tags gate -count=1 ./gates/code-eval/...         -> ok (36.2s)
$ CGO_ENABLED=1 go vet -tags gate ./gates/code/... ./gates/code-eval/...  -> clean
$ gofmt -l services/agent/loop.go services/inference/ollama_code.go      -> clean
```

## Post-commit checks

```
$ sh scripts/citations.sh --check                                    -> violations=0
$ sh scripts/lineage.sh --check                                      -> violations=0
$ CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/  -> ok
$ just tripwire                                                      -> deterministic subset GREEN
```

No mutants written — per this role's own rule, `gates/code/mutants/` is the reviewer's to author at
acceptance. No `--verify-applies gates/code` run this round — that too is the reviewer's acceptance
step (round-head ADDENDUM §0), not builder work.

## HOLES

- **`g-codebc`/`g-codebh`-style anchors on `editDataWindowRef`/`windowEditArgs`.** None of the
  existing committed mutants in `gates/code/mutants/` target these two functions by name (the prior
  mutants on this area target `windowTranscript`'s edit-only *scoping*, not the reference text
  itself) — so `--verify-applies gates/code` should stay clean, but the reviewer may want a fresh
  mutant naming D-28's own text shape (e.g. reverting to the old `[omitted: ...]` format) the same
  way `g-codebi-success-print-removed` named D-27's.
- **D-29's extra turn is never counted against `maxSteps` and is made exactly once** — if the cap
  turn's own `Turn` call errors (transport failure, context-budget refusal) rather than returning
  empty content, `Loop.Run` still falls through to the ordinary `"reached maxSteps"` error (never a
  distinct error naming the cap-turn failure itself). Gate only exercises the no-content case, not an
  erroring one; both collapse to the same observable return today, so this reads as in-contract, but
  naming it in case the reviewer wants a third subtest.
- **`NoTools` is a Message field, not a Step/transcript-wide flag** — a future Model implementation
  that windows/reorders messages before inspecting the last one would need to preserve it; today only
  `ollamaCodeModel.Turn` reads it and it never windows away the trailing user turn (confirmed:
  `windowTranscript` only touches Assistant+ToolReply pairs).
- `24CODE-P62` item 3 (the live end-to-end gate) and `24CODE-P65` (G-CODEbg(b) set/short-list
  mismatch) are unchanged, not this round's actionable item, carried forward from `REVIEW-CODE-r86.md`.
