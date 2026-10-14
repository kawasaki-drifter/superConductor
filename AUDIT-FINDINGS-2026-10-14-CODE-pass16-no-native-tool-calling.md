# AUDIT-FINDINGS-2026-10-14-CODE-pass16-no-native-tool-calling

**Role:** prover, pass sixteen on `surface/code`. **Falsifies:** the implicit premise of every accepted
`gates/L3.9`/`gates/code` unit — that the agent loop they certify is the loop a real session drives — and
measures `24CODE-P44`'s own named property (C11's native tool-calling requirement) one layer deeper than
the auditor's sixth pass reached.

## Where

`services/inference/ollama.go` (`ollamaModel.Turn`, lines 255-339; `chatRequest`/`chatResponse`, lines
200-249) × `services/agent/loop.go` (`Loop.Run`, lines 78-116) × `api/prompts/prompts.go` (the `code`
prompt, lines 161-169) × `cmd/scd/code_prod.go:59-72` (production wiring: `inference.NewOllamaProvider`,
the SAME provider `verbs_prod.go`/`compute_prod.go` use) × `cmd/scd/code_gate.go` (the ONLY place
`agent.Step{ToolCall: ...}` is ever constructed in this tree) × `docs/design/L3.9-L5.8-code-surface.md`
C11 and "The model slot" section (lines 114-122, 173-186).

## The property claimed

C11: *"The loop drives the model through the provider's NATIVE tool-calling, not tools described in
prompt text... gpt-oss is harness-fragile. Its published coding scores were reproduced only through its
native tool format; through a generic conversion the family scores far lower."* `24CODE-P44` (the sixth
auditor pass, same day) already named half of this gap — no `num_ctx`/`reasoning_effort` field exists on
the Turn path. This pass measures the OTHER half of the same sentence, which `24CODE-P44` quoted but did
not itself test: whether the live model path can drive tool-calling AT ALL, native or otherwise.

## The effect measured

MEASURED via a disposable httptest-based probe (`services/inference/zzz_prover16_toolcall_test.go`,
written, run, then deleted before this commit; `git status --porcelain` confirmed clean before and after):

1. **The request.** Built the exact transcript shape `cmd/scd/code.go`'s `streamTask` constructs for a
   real task (`loop.Run(ctx, e.prompt.Text+"\n\nTask: "+task)`, using the real `code` prompt text that
   lists `list, read, search, edit, and run_check` IN PROSE), drove it through the REAL
   `inference.NewOllamaProvider`/`ollamaModel.Turn` (the same provider `code_prod.go:59` wires at the Code
   capability — not the gate's scripted fixture), and decoded the captured request body. **Result: no
   `tools` field, no `tool_choice` field, anywhere in the request.** `response_format` is hardcoded to
   `json_schema`/`claimsSchema` (`{"claims":[{"text":...,"citations":[...],"class":...}]}` — the ASK/REPORT
   verbs' own output shape, nothing about file paths, edits, or tool results) and the system message is
   the literal, hardcoded `systemGuide` string: *"Reply ONLY as a JSON object {claims:[...]}."* — prepended
   ahead of the code-specific prompt on every single call, regardless of verb.
2. **The response.** Answered with the shape a real engine would send if it DID decide to call a tool
   (OpenAI/Ollama-compatible: `finish_reason:"tool_calls"`, empty `message.content`). Result: `Turn`
   returns the error `"inference: engine returned no content"` — `chatResponse` (ollama.go:235-249) has no
   field to receive a `tool_calls` payload at all, so even if the engine offered one, the client discards
   it silently as an empty answer.
3. **Structural confirmation.** `grep -rn "ToolCall:" --include-pattern` across the whole tree: the ONLY
   constructor of `agent.Step{ToolCall: ...}` anywhere in this codebase is `cmd/scd/code_gate.go` — the
   `//go:build gate` deterministic fixture that hand-scripts a fake model for testing. Nowhere in
   `services/inference` (the real provider) does any code path ever build a `ToolCall`. `services/agent/
   loop.go:87` returns immediately the instant `Step.Final != ""`; since `ollamaModel.Turn` can only ever
   return `Final` or an error (never `ToolCall`, by construction, confirmed by reading the whole function),
   **a real session's `agent.Loop.Run` always terminates after exactly ONE model turn.**

**Consequence, composed from (1)-(3), not asserted:** the entire registered tool set
(`codeagent.RegisterTools`: `list`, `read`, `search`, `edit`, `run_check`, wired into `reg` at
`cmd/scd/code.go`'s `streamTask`) is live, correct, and completely unreachable by any real model session —
dead code for every path except the gate's own scripted fixture. A real CODE task against gpt-oss:20b (or
any model through this provider) is answered by a single opaque turn, coerced into the wrong-verb's claims
schema, and returned as `Final` — the workspace is never read, never edited, never checked, regardless of
what the task asked for.

## Why the gate missed it — structural, not an oversight of this unit's own mutants

Every committed gate in `gates/L3.9/CONTRACT.md` and `gates/code/CONTRACT.md` drives
`cmd/scd/code_gate.go`'s scripted `agent.Model` fixture by design (the design doc's own words: *"Gates take
live-shaped input... Deterministic gates drive a scripted model (the `docs/08` §3 carve-out, as COMPUTE's
gate does)"*) — a deliberate, disclosed testing convention, not a hidden shortcut. But that convention means
**no gate in this tree has ever exercised the real `ollamaProvider`/`ollamaModel` seam**, because the
fixture hand-constructs exactly the `ToolCall` steps the real provider structurally cannot produce. The
design doc's own unit ordering (`## Units and order in this tree`, item 5: *"One LIVE session — real
gpt-oss:20b, real jail, a fixture workspace... Once, at acceptance, never in a sweep"*) has NOT happened on
this tree yet (confirmed: no `AUDIT-*`/`REVIEW-*`/`CODE-TREE.md` entry records it; `Q-CODE-EVAL` run-1
aborted before any task completed). So the seam this pass measured has never been exercised by anything —
gate or live run — until this probe.

**This plausibly bears on `24CODE-P40`'s own root cause, named here as a hypothesis, not re-litigated:**
run-1's second entrant generated 250,392 tokens in one turn without emitting EOS. A model handed a prompt
that describes tools in prose and asks it to edit a workspace, while STRUCTURALLY forced (via
`response_format: json_schema`) into an unrelated claims schema with no actual function-calling affordance
and no tool results ever fed back, is a request with no coherent stopping condition — consistent with,
though not proven to be the sole cause of, the measured runaway. `24CODE-P40`'s `maxTurnTokens` fix is
correct and necessary regardless of this hypothesis; it bounds the symptom. It does not address whether the
Code agent can function as an agent at all against a live model.

## Reach

Total, on the only path (`inference.NewOllamaProvider`) this tree wires at the Code capability in
production (`cmd/scd/code_prod.go:59`). No attacker model — this is the ordinary, honest, provisioned
path every real operator session would take. Not masked by anything client-side: the SwiftUI surface
(`CodeView.swift`) renders whatever the wire sends, and the wire would carry a single `result` with
`Finished:true` (or `false` on an honest parse failure) and an empty change-set/checks list, which likely
reads to an operator as "the agent looked at this and decided not to change anything" rather than as "the
agent was never able to act." `Q-CODE-EVAL`'s own bake-off (gpt-oss:20b vs. gemma4:26b vs.
gemma4:31b-it-qat) would score three models on a task they are none of them being given the tools to
perform natively — a confound the design doc's own words ("measuring an unpinned context window or
reasoning level would quietly un-control the comparison," `24CODE-P44`'s framing) already flagged for the
window/level half; this pass measures the same confound is total, not partial, for tool use itself.

## Cleared

`codeagent.RegisterTools`, the mirror, the jail/sandbox runner, and the record-append path are NOT
implicated — each is real and, per the gate fixture, correctly wired; the gap is entirely upstream of them,
in the one seam (`Model.Turn`) that decides whether they are ever invoked by a live session.

## Shape of the fix (property, not code)

The reviewer gates the property C11 already states and `24CODE-P44`/`D-C6` is already extending the Turn
path for (num_ctx, reasoning_effort): that `services/inference`'s Code-bound Turn implementation (or a
sibling implementation the Code capability binds instead of reusing `ollamaModel.Turn` verbatim) sends the
registered tool set to the engine via Ollama's native `tools`/`tool_choice` fields, parses a native
`tool_calls` response into `agent.Step{ToolCall: ...}`, and does NOT force `response_format: json_schema`
with the ask-verb's `claimsSchema` on a Code-bound call. This is additive to `D-C6`'s own in-flight scope
(window/level) and should be raised to the operator/adjudicator as its own item rather than folded into
D-C6 silently, since it is a different sub-clause of the same CONTRACT sentence with a different, larger
blast radius (total loss of real tool use vs. an unpinned-but-present generation). The "one LIVE session"
acceptance step the design doc already schedules (unit 5) is the natural place this would have been
caught; this pass recommends it not be treated as a formality once reached.
