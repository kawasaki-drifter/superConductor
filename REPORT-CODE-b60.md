# REPORT-CODE-b60 — D-16 built: `NewOllamaCodeProvider`, native `tools`, the `tool_calls` round trip

**Tree:** `surface/code`. **Phase:** builder, round 60. **Starting point:** `83170cdc6` (REVIEWER r61:
gate D-16/G-CODEap/G-CODEaq).

## 1. What this round built

`gates/code/CONTRACT.md`'s D-16 (`D-C7`, `24CODE-P46`): the real Code-bound `Turn` now sends native
`tools`/`tool_choice:"auto"`, never `response_format`, and round-trips a `tool_calls` reply through the
real `agent.Loop` and back to the engine as a `role:"tool"` message.

- **`services/inference/ollama_code.go` (new file).** `NewOllamaCodeProvider(endpoint string, tools
  *agent.ToolRegistry) (agent.ModelProvider, error)` — the exact signature the CONTRACT froze. Refuses
  an empty endpoint (same shape as `NewOllamaProvider`) and a nil/empty tool registry (C11: a
  Code-bound Turn with no tools to call is not the Code capability). Builds the wire `tools` array once,
  at construction, from `tools.Names()`/`tools.Lookup()` — never recomputed per Turn. `ollamaCodeModel.
  Turn` sends `codeChatRequest` (no `response_format` field exists on the type at all, so it can never
  be serialized by accident) and reads `message.tool_calls` **before** `finish_reason` — the exact
  ordering D-C7 named as the bug (`content` alongside `tool_calls` must never be misread as a finished
  answer). `"length"` stays D-14's existing truncation error; anything that is neither a tool call nor
  `"stop"`-with-content is a Turn error, never a silent `Final`. `NewOllamaProvider`/`ollamaModel`
  (`ollama.go`) are untouched — verified by re-running `gates/code-eval` (D-14/D-15's own unit) green
  below.
- **`services/inference/ollama.go`** — one line added to `openAIRole`: `ToolReply -> "tool"`. The
  ask/report path registers no tools, so `agent.Loop.Run` never appends a `ToolReply` message to its own
  transcript and this branch stays unreached there (verified: `gates/code-eval` still green, see below);
  the Code-bound path is what exercises it.
- **`cmd/scd/code.go`** — the reorder the reviewer's r61 flagged as owed: D-16 binds the tool set at
  the PROVIDER's construction, so the tool registry must exist before the model is bound, the reverse of
  the pre-D-16 order (bind, then build the registry). New method `bindCode` (Code-bound analogue of
  `bind`, which stays as-is for `status()`'s "is a model servable" probe) constructs the per-task
  Code-bound provider via `e.codeProvider(tools)` when set, else falls back to `e.provider` unchanged
  (the `//go:build gate` composition's path — `code_gate.go`'s `codeScriptedProvider` is already a
  complete, tool-agnostic fixture and needed no change). `streamTask` now builds the tool registry
  first, then calls `bindCode`, then opens the SSE stream — the "a router/provider refusal is a non-200
  refusal-to-serve, never a 200 that then errors mid-stream" property (C11/G-CODEd) is preserved, and
  now additionally covers the (practically unreachable) tool-registry-wiring-failure arms too, which
  previously surfaced as an SSE `error` event after the stream had already opened. `emit`'s SSE calls
  close over the `sw` variable itself (declared before the registry, assigned after `bindCode`
  succeeds) rather than a value — `emit` is only ever invoked once `loop.Run` is running, always after
  `sw` is assigned.
- **`cmd/scd/code_prod.go`** — added `codeProvider`, a closure over `endpoint` that builds
  `inference.NewOllamaCodeProvider(endpoint, tools)` per task. `provider` (the existing
  `NewOllamaProvider`) is left wired unchanged for `status()`'s own `bind()` call, which only needs "can
  a model be resolved and bound," not a live tool set.
- **`H-code-m` (CONTRACT's own named hole, not gated): took the empty/permissive schema option.** Every
  tool's wire `function.parameters` is `{"type":"object"}` — each tool's own handler
  (`codeagent.RegisterTools`) already validates its actual arguments. Did not touch `agent.Tool`/
  `NewTool` (the main tree's frozen `gates/L3` signature, out of scope for this tree per the addendum).

## 2. Gates green

```
CGO_ENABLED=1 go build ./...
  (clean)

CGO_ENABLED=1 go vet -tags gate ./gates/code/...
  (clean — the compile-failure RED r61 recorded is gone)

CGO_ENABLED=1 go test -tags gate -run 'TestGCodeap_TurnCarriesNativeToolsAndNoResponseFormat|TestGCodeaq_ToolCallsRoundTripThroughTheRealLoop' -v ./gates/code/...
  --- PASS: TestGCodeap_TurnCarriesNativeToolsAndNoResponseFormat (0.00s)
  --- PASS: TestGCodeaq_ToolCallsRoundTripThroughTheRealLoop (0.00s)
  ok

CGO_ENABLED=1 go test -tags gate -count=1 ./gates/code/...        -> ok (5.4s, whole unit, no rot)
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L3.9/...        -> ok (shared cmd/scd/code.go wiring)
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/code-eval/...   -> ok (D-14/D-15's own unit, confirms
                                                                        ollama.go's ask/report path and
                                                                        D-14's maxTurnTokens rule are
                                                                        untouched)

gofmt -l services/inference/ollama_code.go services/inference/ollama.go cmd/scd/code.go
  cmd/scd/code_prod.go   -> clean
```

Per the tree addendum §0: no `mutants.sh --apply*`/`--verify-applies` sweep run over `gates/code` by
this role — committing first, as required, and leaving the mutant pass to the reviewer/operator's hand.

## 3. Integrity checks

```
sh scripts/citations.sh --check   -> violations=0
sh scripts/lineage.sh --check     -> violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   -> ok
just tripwire                     -> deterministic subset GREEN (one UNREACHABLE-THIS-ROUND line is the
                                      pre-existing, unrelated SE/screen-locked hardware tripwire)
```

## 4. HOLES

- **Tool-call-id correlation is NOT reconstructed.** `agent.ToolCall{Name, Args}` and
  `agent.Loop.Run`'s own synthetic `"tool_call:<name>"` transcript entry carry no engine-issued
  `tool_calls[].id` (review r61 named this directly: "`ToolCall{Name, Args}` carries no call-id field
  and `Run` appends a synthetic... assistant message, never an engine-issued id"). This Turn maps
  `ToolReply -> role:"tool"` with the tool's own result as content (satisfying G-CODEaq, which checks
  only that a `role:"tool"` entry with the right content exists) but does NOT echo a `tool_calls` array
  on the preceding assistant message or a `tool_call_id` on the follow-up — there is no id anywhere in
  the transcript to echo. A real engine that strictly validates `tool_call_id` continuity (rather than
  just reading the tool message's content in order) could reject or get confused by this shape. Fixing
  it properly needs either a correlation id threaded through `agent.Step`/`agent.Message` (an
  `agent.`-package change, same frozen-signature caution as `H-code-m`) or a Code-package-local cache
  keyed by transcript position — named here, not decided, since neither gate checks it and the CONTRACT
  explicitly left "the Go-level mechanism" to the builder. Flagging for the operator's one LIVE
  acceptance session (D-C7 clause 6): if gpt-oss:20b's tool-calling template demands `tool_call_id`
  continuity, this is the first thing to check if a live round trip fails oddly.
- **`status()` (GET `/v1/code`) keeps probing with `e.provider` (the ask/report-shaped
  `NewOllamaProvider`), not `e.codeProvider`.** It only needs "can a model be resolved and bound," has
  no live tool set on hand (no task is running), and `NewOllamaCodeProvider`'s extra failure modes are
  only "nil/empty tools" — not meaningfully more informative for a servability probe. Named so the
  reviewer can confirm this reading rather than silently assuming it.
- **Tool-registry-wiring-failure's wire shape changed** (SSE `error` event -> pre-stream `http.Error`,
  see §1) as a side effect of the required reorder. No gate names either shape for this specific
  failure (`RegisterTools`/`wrapCodeToolsForCheckID` erroring is practically unreachable — duplicate
  tool names or a `NewTool` construction failure on an already-fixed name set), so this is a quality
  improvement (consistent with C11/G-CODEd's own "never a 200 that then errors mid-stream" argument)
  rather than a scoped requirement either gate drove.

## 5. Next actionable work

- **The reviewer:** acceptance mutant pass for `G-CODEap`/`G-CODEaq` (the ruling's own named mutants:
  drop `tools` while leaving `response_format` in; treat a `tool_calls` reply as empty content; drop
  the tool message from the follow-up request) — committing this report first per the addendum's
  standing rule.
- **The prover:** falsify once accepted.
- **The operator's hand:** the still-pending full `gates/code` sweep and `Q-CODE-EVAL` run-2, both
  unaffected by this round; the one LIVE acceptance session D-C7 clause 6 names (real tool call from
  gpt-oss:20b landing a real edit) — see the tool-call-id hole above if that session hits a strange
  round-trip failure.
