# REPORT-CODE-b75

## Scope

D-23 / `24CODE-P57` (HIGH, `D-C13`). Greened the reviewer's round-r78 gates `G-CODEbc` (transcript
windowing) and `G-CODEbd` (pre-send context bound) without touching anything under `gates/`.

## What changed

### 1. `services/agent/loop.go` — transcript windowing (`G-CODEbc`)

Added `oldToolResultByteBudget = 4096` (frozen per the ruling, named explicitly next to
`maxTurnTokens`'s own precedent), `toolCallArgsReference`, and `windowTranscript`.

`windowTranscript(full []Message) []Message` walks the transcript, finds each tool-call exchange (an
`Assistant` turn carrying `ToolCalls` immediately followed by its answering `ToolReply`), and returns a
**copy** with:

- any exchange that is no longer the single most recent: its `ToolCalls[].Args` replaced with a short
  JSON reference (`{"note":"arguments applied earlier, omitted from this request","tool_call_id":"..."}`)
- any exchange older than the two most recent: its `ToolReply.Content`, if over 4096 bytes, additionally
  capped at 4096 bytes plus an explicit `...[truncated, N bytes dropped]` marker
- the most recent exchange: always carried whole, both args and result

`tool_call_id` pairing (`ToolCall.ID` / `Message.ToolCallID`) is never touched — only `Args`/`Content`
bodies shrink.

`Loop.Run` keeps appending the FULL, unwindowed transcript as before (nothing else needs the trimmed
view), and calls `l.model.Turn(ctx, windowTranscript(transcript))` instead of the raw transcript — so
every send re-derives its windowing fresh from the one full history, rather than compounding an
already-shrunk reference into something shorter still.

### 2. `services/inference/ollama_code.go` — pre-send context bound (`G-CODEbd`)

Added `contextBudgetByteDivisor = 3` (the ruling's frozen derivation — not independently gated),
`contextBudgetTokens = turnContextWindow - maxTurnTokens` (32768 - 16384 = 16384), and
`estimateTranscriptTokens` (sums `Content`/`ToolCalls` name+args byte lengths across the transcript,
divided by the divisor).

`ollamaCodeModel.Turn` now checks this estimate FIRST, before building the wire request or touching the
network: if it exceeds `contextBudgetTokens`, it returns
`fmt.Errorf("inference: request would exceed the context budget (%d est. tokens > %d)", est, contextBudgetTokens)`
— the frozen phrase from the ruling — and the engine never sees the request.

Because `Turn` receives whatever `Loop.Run` passes it (now the windowed view for the real loop), the
budget check and the windowing step compose correctly: an ordinary run stays small because the loop
already shrank it before this check ever runs; a single oversized message (G-CODEbd's own direct-`Turn`
case, no loop involved) is caught by this check with nothing upstream to shrink it.

## Test output

```
$ CGO_ENABLED=1 go test -tags gate -count=1 -run 'TestGCodebc_ToolCallEchoWindowsOldPayloadsNotLinearGrowth|TestGCodebd_OversizedRequestIsRefusedPreSendNeverSentToTheEngine' -v ./gates/code/...
--- PASS: TestGCodebc_ToolCallEchoWindowsOldPayloadsNotLinearGrowth (0.02s)
--- PASS: TestGCodebd_OversizedRequestIsRefusedPreSendNeverSentToTheEngine (0.00s)
PASS
ok  	superconductor/gates/code	0.397s
```

Full package, no regressions:
```
$ CGO_ENABLED=1 go test -tags gate -count=1 ./gates/code/...
ok  	superconductor/gates/code	5.200s
```

`gofmt -l services/agent/loop.go services/inference/ollama_code.go` — clean, no output.
`CGO_ENABLED=1 go vet -tags gate ./gates/code/... ./services/agent/... ./services/inference/...` — clean.
`CGO_ENABLED=1 go build ./...` — clean, no output.

## Required post-commit integrity checks

```
$ sh scripts/citations.sh --check
CENSUS: cited=454 resolving=449 declared=0 violations=0

$ sh scripts/lineage.sh --check
LINEAGE: files=453 json-bindings=9 violations=0

$ CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/
ok  	superconductor/gates/D0	5.690s
```

All three pass.

## Commit

Only `services/agent/loop.go` and `services/inference/ollama_code.go` staged (by name).

## HOLES

- I did not run `sh scripts/mutants.sh --verify-applies gates/code` or write/verify any acceptance
  mutants — the ADDENDUM reserves mutant-sweep verification and mutant authorship to the reviewer lane
  in this tree; my task scope was build-and-gate-test only.
- I did not re-run `G-CODEaz` (Property 3, the live one-task acceptance against resident `gpt-oss:20b`)
  — that is the reviewer's acceptance step, and a LIVE model gate outside a unit's own acceptance step
  is against this tree's "never in a sweep or a retry loop" discipline.
- `toolCallArgsReference`'s reference string is a judgment call on wording — the CONTRACT pins the
  observable effect, not the exact text, so I did not try to make it resemble any particular tool's own
  result shape.
- `windowTranscript` keys an "exchange" on an `Assistant` message carrying `ToolCalls` immediately
  followed by a `ToolReply` — true for everything `Loop.Run` itself constructs today (it always appends
  the pair together), but if a future caller ever interleaves things differently, pairs that do not fit
  this exact adjacency are left unwindowed rather than mis-paired. Flagging as a judgment call the
  reviewer may want to review, not a gap I could exercise with today's only transcript producer
  (`Loop.Run`).
- The pre-send budget check in `ollamaCodeModel.Turn` runs on whatever transcript it is handed, which is
  the ALREADY-windowed view when called through `Loop.Run`. This means a loop-driven task can still
  exceed the budget mid-task before the loop would ever see a growth problem to window away (the
  windowing shrinks OLD exchanges, not an already-oversized single turn) — `G-CODEbd`'s own direct-`Turn`
  test covers exactly that case (one oversized message, no loop), so this composes correctly with the
  gate as written, but a task whose single LATEST exchange alone is oversized still gets a clean refusal
  from this check rather than a crash or a silent truncation, which is the property asked for either way.
