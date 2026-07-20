# TODO-L3 — the Agent skeleton (L3.1 thin loop + L3.2 tool registry)

Gated by `REVIEW-L3.md`. Home: `services/agent` (docs-given). This round builds **L3.1 + L3.2 ONLY**.
L3.3/L3.4/L3.5 have frozen properties in CONTRACT but no executable gates yet — do NOT build them
(absence is the default; a speculative ANSWER/REPORT surface is a stub).

Scoped gate targets (the full `just gates` is red until every unit is built — not a signal):
- `go test -tags gate ./gates/L3/l32/`  (6 gates: G-L3.2a..f)
- `go test -tags gate ./gates/L3/l31/`  (4 gates: G-L3.1a..d)

## Plan (priority order — L3.2 first; the loop depends on the registry type)

1. [x] **L3.2 registry** → `services/agent/registry.go` (mirrors `core/capability`)
   - `ToolHandler func(ctx, []byte) ([]byte, error)`
   - `Tool struct{ name, description string; handler ToolHandler }` — unexported fields only
   - `NewTool(name, description, h) (Tool, error)` — h positional+required; nil handler refused; empty name refused
   - `Name() string`, `Description() string`
   - `ToolRegistry struct` + `NewToolRegistry() *ToolRegistry`
   - `Register(Tool) error` — zero value (nil handler) refused; duplicate name refused
   - `Names() []string` — DERIVED from map (sorted); no second list
   - `Lookup(name) (Tool, bool)`
   - `Invoke(ctx, name, args) ([]byte, error)` — unregistered name = error, never silent success
2. [x] **L3.1 loop** → `services/agent/loop.go`
   - `Role` + consts System/User/Assistant/ToolReply; `Message{Role, Content}`
   - `ToolCall{Name string; Args []byte}`; `Step{Final string; ToolCall *ToolCall}`
   - `Model interface { Turn(ctx, []Message) (Step, error) }`
   - `Loop struct` (unexported: model, registry, maxSteps)
   - `NewLoop(m Model, r *ToolRegistry, maxSteps int) (*Loop, error)` — nil model / nil registry / maxSteps<=0 refused; valid succeeds
   - `Run(ctx, task) (string, error)` — build transcript from task; ask model; on ToolCall dispatch THROUGH registry and append result as ToolReply; on Final return it verbatim; maxSteps exhausted -> error; never fabricate a final
3. [x] Run both scoped gate targets green. Commit at green.
4. [x] `go build ./...`, `go vet ./...` clean (pre-commit wall).
5. [ ] Write REPORT-L3.md with HOLES.

## Loop control-flow notes (against the l31 gates)
- transcript starts `[{User, task}]`.
- loop `for i:=0; i<maxSteps; i++`: Turn; if Final!="" return it; if ToolCall!=nil -> Invoke, append
  `{ToolReply, string(result)}` (and the call itself as an Assistant turn so the transcript is honest);
  else malformed step -> error. After loop: error "maxSteps exhausted".
- G-L3.1b: maxSteps=3, model never finalizes -> exactly 3 Turn calls (i=0,1,2), then error. `m.calls>3` must NOT trip.
- G-L3.1a: the result string "HANDLED:PAYLOAD" must appear in a transcript Message.Content on turn 2.
- G-L3.1d: Run returns the model's exact Final, unmodified.

## HOLES
- **A03 stays RED after this round, by design.** It flags exported top-level funcs with no production
  caller. This skeleton adds `NewTool`/`NewToolRegistry`/`NewLoop` with no production consumer yet (no
  cmd/agent binary, no ANSWER path). A03 going green is the *full* L3 tier's corroboration (REVIEW-L3.md),
  landing when L3.3/L3.4 wire grounding/guard/prompts + a binary. Building a fake consumer now to green it
  would be the stub the protocol forbids. Not a defect; expected pre-consumer state. Park.
- **Step with neither Final nor ToolCall set** is unspecified by CONTRACT (it says "EXACTLY ONE"). I treat
  it as a malformed step -> error, rather than loop forever. An empty Final is NOT a stop per CONTRACT
  ("Final != '' ⇒ stops"), so an empty-final answer is unrepresentable — reviewer's design; implementing to it.
