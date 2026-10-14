# AUDIT-FINDINGS — 2026-10-14 — `surface/code` — PROVER PASS 17

**Unit falsified:** D-16 (`D-C7`, `24CODE-P46`) — `services/inference/ollama_code.go`'s
`NewOllamaCodeProvider`/`ollamaCodeModel.Turn`, accepted at `3c528efc2`/`9c898b03a` (reviewer round 62,
G-CODEap/G-CODEaq, four mutants RED). Also implicates `services/codeagent/tools.go` (`RegisterTools`)
and `services/agent/loop.go` (`Loop.Run`), neither of which this tree's addendum permits editing without
a D-item (the first is additive-only product code outside this pass's remit to fix; the second is the
main tree's frozen `gates/L3` package).

## 0. What D-16 claims and what its own report already flagged

`gates/code/CONTRACT.md`'s D-16 (built in `66aba4c7a`, report `REPORT-CODE-b60.md`) freezes
`NewOllamaCodeProvider(endpoint, tools)`, which builds the wire `tools[]` array once at construction
from the registry. Each tool's `function.parameters` is hardcoded to `map[string]any{"type": "object"}`
— `H-code-m`, the CONTRACT's own named, explicitly **not gated** hole — on the stated theory that "each
tool's own handler (`codeagent.RegisterTools`) already validates its actual arguments," so an empty
schema is a safe simplification.

The builder's own report (`REPORT-CODE-b60.md` §4) separately flagged a narrower risk under the same
hole: "a real engine that strictly validates `tool_call_id` continuity... could reject or get confused by
this shape," and asked the operator's one planned LIVE acceptance session to check that first if a round
trip "fails oddly." Section 5 names the prover's job explicitly: "falsify once accepted."

This pass measured both the named risk and the actual risk, against the real, resident, pinned model for
this tree (`gpt-oss:20b`), using the product's own exact wire shapes — not the scripted fixture
G-CODEap/G-CODEaq drives.

## 1. Probe 1 — the named risk (tool_call_id continuity): CLEARED

Built the real `codeChatRequest`/follow-up shape by hand (temperature 0, seed 42, `reasoning_effort:
"high"`, `num_ctx: 32768`, `max_tokens: 16384` — the product's own frozen D-14/D-15 constants) against
`http://localhost:11434/v1/chat/completions`, `gpt-oss:20b`. Turn 1: a single-tool task, real `tool_calls`
reply received. Turn 2: built the follow-up EXACTLY as `agent.Loop.Run` + `ollamaCodeModel.Turn` actually
produce it — `{role:"assistant", content:"tool_call:<name>"}` then `{role:"tool", content:"<result>"}`,
no `tool_calls` array on the assistant turn, no `id` anywhere, no `tool_call_id` on the tool turn. The
model answered correctly and immediately (`finish_reason:"stop"`, correct content). Repeated with TWO
sequential, different tool calls (`list_files` then `read_file`) in the same session-shaped transcript —
both calls, both results, correctly attributed and the final answer correct. **Cleared**: for `gpt-oss:20b`
specifically, the missing `tool_call_id`/`tool_calls`-echo does not by itself break a simple round trip.
Named as cleared, not assumed — a different served model could differ, and this is not re-tested here.

## 2. Probe 2/3/4 — the actual risk: schema ambiguity burns the whole output budget before any tool call

Probe 2 (two-arg-needing scenario: "Read file a.txt using read_file, then read file b.txt... clearly
labelled which is which", tool description written generously — "Takes a path argument" — still more than
the real product gives it): the model's own `reasoning` field (captured in full) shows it correctly
inferring that a parameter must exist, debating what to name it ("The function signature is `read_file =
() => any`... but we need to pass a path... Possibly the function signature is wrong... guess the argument
name is `path`"), and visibly looping on the same restated plan multiple times before the response was
cut off. **Measured result, reproduced twice at temperature 0 / seed 42 (deterministic settings,
re-run confirmed identical `finish_reason`): `finish_reason: "length"`, `message.content: ""`, NO
`tool_calls` entry at all** — the entire 16384-token `maxTurnTokens` budget (D-14/D-15's own frozen
constant) was spent on the engine's internal deliberation about the undocumented parameter name, before
a single tool call was ever emitted.

Probe 4 repeated this with the REAL, VERBATIM tool descriptions from `services/codeagent/tools.go`
(`"read a file's contents, spotlighted as untrusted data"`, `"apply create/modify/delete operations to
the mirror"` — neither names a parameter key at all, unlike probe 2's synthetic, more generous wording)
and a single-call task ("Read the file src/main.py, then fix the obvious bug..."). This time the model did
NOT burn its budget deliberating — it reasoned for only 66 characters ("We need to read the file
src/main.py. Let's use the read function.") and emitted a **syntactically valid tool call with EMPTY
arguments**: `{"name":"read","arguments":"{}"}`, `finish_reason:"tool_calls"`. This is a *different*,
equally real failure mode of the same root cause: with the REAL (less informative) schema the model does
not even attempt to guess a parameter name — it omits the argument entirely.

## 3. Tracing probe 4's `arguments:"{}"` through the real, unmodified handler chain

Traced by reading (not reasoning past) the real code, confirmed structurally:

- `services/codeagent/tools.go:134` `readHandler`: `json.Unmarshal([]byte("{}"), &a)` → `a.Path == ""`
  (Go zero value, no unmarshal error — `{}` is valid JSON for an all-optional struct).
- `services/codeagent/codeagent.go:31` `confine(m.root, "")`: `filepath.Join(root, "") == root`;
  `filepath.Rel(root, root) == "."` — not `".."` — passes the escape check; `os.Lstat(root)` succeeds
  (the mirror root always exists) — **returns `(root, nil)`, no error.** An empty path resolves to the
  mirror root directory itself, silently, not to a "missing path" refusal.
- `os.ReadFile(root)` on a directory: documented stdlib behavior — the underlying read syscall returns
  `EISDIR` on Unix, surfaced as a non-nil `*PathError`. `readHandler` returns that error.
- `services/agent/loop.go:102-105` `Loop.Run`: `result, err := l.registry.Invoke(...); if err != nil {
  return "", fmt.Errorf("agent: tool %q: %w", tc.Name, err) }` — **any tool handler error is immediately
  fatal to the whole `Run` call.** There is no path in this loop that feeds a tool error back into the
  transcript as a `ToolReply` so the model can see what went wrong and retry with a corrected argument —
  the only two outcomes `Run` has are `Final` or a terminal Go `error`.

So the full, measured chain for probe 4's case: ambiguous/absent-parameter-name schema → real model emits
`read({})` → handler resolves `""` to the mirror root, not a refusal → `os.ReadFile` on a directory errors
→ `Loop.Run` aborts the entire Code session on the first step, for a request ("read this file, fix the
bug") that is exactly the ordinary, intended shape of Code's own use case.

## 4. Reach

`RegisterTools` (`services/codeagent/tools.go:80-91`) registers five tools: `list` (no arguments needed),
`read` (path), `search` (query), `edit` (an array of structured ops), `run_check` (check_id, script).
**Four of the five real Code tools require at least one argument whose name is unrecoverable from the
wire schema this pass measured**, and `ollamaCodeModel.Turn`/`services/agent/loop.go:79` send NO system
preamble at all for the Code-bound path (`msgs := make(...)`; the task is the sole opening `User`
message) — unlike the ask/report path's `systemGuide`, there is no prose anywhere in the Code-bound
request that could compensate for the schema's silence. This is not a narrow edge case: it is the
ordinary operation of the capability, for the majority of its own tool set, against the one model this
tree is pinned to for its LIVE gates and dev loadout (`gpt-oss:20b`).

## 5. Why G-CODEap/G-CODEaq and every CONTRACT text up to now missed this

G-CODEap/G-CODEaq (`gates/code/g_code_ap_aq_test.go`, r61) drive a fully scripted fake `agent.Model` per
the design doc's own disclosed fixture convention — it hands back pre-authored `Step`s, so no real token
budget is ever spent, no real engine ever has to interpret the schema, and the handler chain in §3 is
never exercised by any tool-calling gate in either `gates/L3.9` or `gates/code`. `H-code-m` was recorded
as a hole and explicitly left ungated; the builder's own report named a DIFFERENT risk from the same hole
(id continuity) as the thing to check first — which this pass measured and cleared — while the schema-
ambiguity failure measured here was not hypothesized by any prior round and sits entirely outside what a
scripted-fixture gate convention can see by construction, the same structural reason named for
`24CODE-P46` itself one layer up.

## 6. Probe classes run this pass

(1) orientation — diffed `85840d182` (prover pass 16) against HEAD to find the one newly-accepted unit
(D-16) with no completed prover pass. (2) direct, real-model execution against the resident, pinned
`gpt-oss:20b` via the exact `/v1/chat/completions` wire shape `ollama_code.go` builds (model, temperature,
seed, `reasoning_effort`, `num_ctx`, `max_tokens`, `tools`, `tool_choice` all matched to the real
constants), for the specific risk the builder's own report flagged (tool_call_id continuity) — cleared,
not assumed. (3) the same real-model execution for a property no prior round had named, varying the tool
description's informativeness (synthetic-generous vs. real-verbatim) and the number of required
arguments, to find the actual failure mode. (4) static trace of the real, unmodified handler chain
(`readHandler` → `confine` → `os.ReadFile` → `Loop.Run`) to confirm the measured engine behavior is not
merely a lab curiosity but propagates to a session-ending error in the real product, reading each
function at its real line rather than assuming its contract. (5) reproducibility check — re-ran probe 2's
exact scenario a second time at the same deterministic settings and got the identical `finish_reason`
and near-identical reasoning trace, before trusting it as a measured effect rather than a one-off sampling
artifact. All scratch files (`zzprover_toolcall_probe{,2,3,4}.py`) were written inside the repo (this
sandbox cannot write to `/tmp`), executed, and deleted before this commit; `git status --porcelain`
confirmed clean before and after.

## 7. Tripwires this pass

`sh scripts/citations.sh --check` → `violations=0` (`cited=443 resolving=438`). `sh scripts/lineage.sh
--check` → `violations=0` (`files=453 json-bindings=9`). `CGO_ENABLED=1 go test -tags gate -count=1 -run
TestG09 ./gates/D0/` → `ok`. `just tripwire` → foreground, to completion, deterministic subset fully
GREEN, every line EXECUTED or correctly named UNREACHABLE-PER-ROUND/LIVE per the standing set (seal-
fails-closed EPHEMERAL twins signed and green; the seal-persistent POSITIVE round-trip and
`seal-profile-expiry` lines unreachable as every prior pass, named not assumed).

## 8. Shape of a fix (property, for the reviewer — not code)

The wire `parameters` schema sent for each registered tool should name its actual argument keys (and
reasonably their types/required-ness) rather than the universal `{"type":"object"}` placeholder — i.e.
`H-code-m`'s "downstream validation makes an empty schema safe" premise is false precisely in the case
measured here, because the downstream validation never runs: the model either never successfully emits a
parseable call (probe 2/3, budget exhausted) or emits one with the argument silently omitted/defaulted to
an unintended value (probe 4, `read({})` silently resolves to the mirror root instead of refusing).
Recommend gating on: a representative multi-argument tool (`edit` or `run_check`) driven through a real-
or faithfully-engine-shaped round trip produces a syntactically valid call carrying its required
argument(s), without exhausting the output budget — and separately, that a tool handler receiving a
plainly-absent required argument (e.g. `read` with no `path` key at all) REFUSES rather than silently
resolving to a path the caller never named (`confine`'s empty-ref-resolves-to-root behaviour is itself
worth the reviewer's own look, independent of the schema question: `services/codeagent/codeagent.go:31`
treats `ref == ""` as a request for the workspace root, not as a malformed/missing argument). Recommend
the operator's planned D-C7 clause 6 LIVE acceptance session specifically exercise a tool that needs an
argument (`read`/`search`/`edit`/`run_check`), not only `list` — probe 1/2's single-no-arg-tool shape is
exactly the one case in the whole registered set this finding does not touch.
