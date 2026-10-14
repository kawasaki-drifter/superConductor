# REVIEW-CODE-r61 — gate D-16 / G-CODEap / G-CODEaq (`D-C7`, `24CODE-P46`)

**Tree:** `surface/code`. **Phase:** reviewer, round 61. **Starting point:** `6f7f49ded` (BUILDER b59:
no gated work — named `G-CODEap`/`G-CODEaq` as the reviewer's own next item).

## 1. What this round did

`ops/conductor/DECISIONS-LOG.md`'s `D-C7` (ruled 2026-10-14 12:53, operator's hand) names the next
obligation: the real `ollamaModel.Turn` sends no `tools`/`tool_choice` on any call, forces
`claimsSchema`/`response_format`/`systemGuide` unconditionally, and has no field to receive
`message.tool_calls` — so a real `code` session's `agent.Loop.Run` terminates after exactly one model
turn with the whole registered tool set unreachable. The ruling's own order: "reviewer gates
`G-CODEap`/`G-CODEaq` next round, builder builds, prover falsifies."

Read directly before writing anything: `services/inference/ollama.go` (confirmed no `tools` field, no
`tool_calls` parsing, `ResponseFormat` forced unconditionally), `services/agent/loop.go` (`Step`,
`ToolCall`, `Model`, `Loop.Run` — confirmed `ToolCall{Name, Args}` carries no call-id field and `Run`
appends a synthetic `"tool_call:<name>"` assistant message, never an engine-issued id), `services/agent/
registry.go` (`Tool` carries `Name()`/`Description()` only, no parameters schema — recorded as `H-code-m`,
not gated), `cmd/scd/code.go` (confirmed `e.provider.For(ctx, sess)` is called before the tool registry
is even built, so the Code verb's own wiring will need to reorder once a tools-bound provider exists —
left to the builder, not prescribed here), and `docs/design/L3.9-L5.8-code-surface.md` C11 ("the loop
drives the model through the provider's NATIVE tool-calling, not tools described in prompt text").

**`gates/code/CONTRACT.md`** — added D-16 and the `G-CODEap`/`G-CODEaq` section. Froze one new, additive
entry point: `inference.NewOllamaCodeProvider(endpoint string, tools *agent.ToolRegistry)
(agent.ModelProvider, error)`. `NewOllamaProvider`/`ollamaModel` (the ask/report path) are untouched —
this is a second constructor, not a mode flag on the first, so the existing `response_format`/
`claimsSchema`/`systemGuide` behavior for `/v1/ask`/`/v1/report`/`/v1/compute` cannot regress by
construction. The Go-level mechanism beyond that signature (what concrete type `ollamaCodeModel` is, how
it synthesizes a `tool_call_id` for the round trip) is left to the builder, per the ruling's own
"builder's design" — the CONTRACT does not pin it, and neither gate reads it.

**`gates/code/g_code_ap_aq_test.go`** — new file, same package, same scripted-fake exception D-14/D-15
established (no live model, no jail, no `livegate`):

- **G-CODEap** drives the new provider directly (same roster-entry shape as `akalamTurn`) and asserts
  the request's `tools` array names EXACTLY the registered set (`type:"function"`, `function.name`,
  matching `reg.Names()` with no fewer/no more/no misspelling) and that `response_format` is absent.
- **G-CODEaq** drives a REAL `agent.Loop` (not `code_gate.go`'s scripted fixture — the ruling's own
  words: "the existing `code_gate.go` scripted-fixture gates stay as they are — they gate the loop, this
  gates the provider") over a two-turn fake engine: turn 1 replies `tool_calls` naming the one registered
  tool; turn 2 replies an ordinary `stop`. Asserts the tool is invoked exactly once through the registry
  with its engine-supplied arguments intact, and that the SECOND request's `messages` carries an entry
  with OpenAI role `"tool"` whose content is the tool's own result.

## 2. Verified RED

```
grep -n "NewOllamaCodeProvider" services/inference/*.go
  (no match)

CGO_ENABLED=1 go vet -tags gate ./gates/code/...
  gates/code/g_code_ap_aq_test.go:53:22: undefined: inference.NewOllamaCodeProvider
```

Correct starting RED by this file's own established precedent for a unit whose implementation does not
exist yet (`gates/L3.9`'s r1/r3 CONTRACTs: a signature drift or an absent implementation is a compile
failure, not a passing assertion — not a 404 here since there's no HTTP route involved, but the same
principle `gates/README.md` states for that case). `gofmt -l gates/code/g_code_ap_aq_test.go` clean.

No mutants written this round — nothing built yet to mutate (same reasoning every first-round amendment
in this file uses). Per the tree addendum §0, no `--apply-live`/`--apply-all`/`--verify-applies` sweep is
run by this role over `gates/code` — the operator's hand's next sweep covers it, and the whole package
does not compile yet in any case (this new file's compile failure blocks the other gates in the same
package from running at all, which is expected and not rot: nothing in this file's own change touches
any other gate's source).

## 3. What was deliberately left open, named rather than silently resolved

- **`H-code-m`** (recorded in the CONTRACT, not gated): `agent.Tool` has no `parameters` JSON-schema
  field, so a `tools[].function.parameters` value cannot be derived from the registry today. The
  builder's two honest options (an empty/permissive schema, or extending `agent.Tool`/`NewTool` — which
  would touch `gates/L3`'s frozen signature, a main-tree unit this tree's addendum forbids reworking) are
  named but not decided here; neither gate checks `parameters` either way.
- **Wiring verification is explicitly NOT this round's gate.** Whether `cmd/scd/code_prod.go`/`code.go`
  actually construct and use `NewOllamaCodeProvider` for the live Code verb (versus leaving it a dead,
  gate-only entry point) is acceptance-round work, named in the CONTRACT's own "what these two gates
  cannot see" section — the same split `G-CODEt`/`G-CODEu` already use between shape and wiring.
  `cmd/scd/code.go`'s own call-order (`model, err := e.provider.For(ctx, sess)` happens BEFORE the tool
  registry is built, at line ~1496 vs ~1593) means the builder will need to reorder that call site, not
  just add a new provider function — flagged here so it isn't a surprise at acceptance, not prescribed.
- **The LIVE acceptance** (`D-C7`'s own clause 6: "the hand's one LIVE session... must show at least one
  real tool call from gpt-oss:20b landing a real edit") is explicitly not something any gate can give; it
  stays the operator's hand's, per the ruling.

## 4. Where the builder was right (or would have been, had there been a report this round)

`REPORT-CODE-b59.md` correctly identified that `G-CODEap`/`G-CODEaq` were the reviewer's own next item,
not the builder's, and correctly declined to invent work — exactly the discipline this role exists to
rely on from that lane. Nothing to correct.

## 5. Next actionable work

- **The builder:** land `NewOllamaCodeProvider` in `services/inference` (new, additive file), wire the
  Code verb (`cmd/scd/code_prod.go`/`code.go`) to construct the tool registry before the model and use the
  new provider, implement the `tool_calls`→`ToolCall` and `role:"tool"` round trip per D-16, and record
  which of `H-code-m`'s two options was taken.
- **The reviewer:** acceptance mutant pass for `G-CODEap`/`G-CODEaq` once built (mutants: drop `tools`
  while leaving `response_format` in; treat a `tool_calls` reply as empty content; drop the tool message
  from the follow-up request — the ruling's own named mutants).
- **The prover:** falsify once built.
- **The operator's hand:** the still-pending full `gates/code` sweep (predates this round's new file) and
  `Q-CODE-EVAL` run-2, both unaffected by this round's work and neither mine to start.
