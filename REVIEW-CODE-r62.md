# REVIEW-CODE-r62 — accept D-16 / G-CODEap / G-CODEaq (`D-C7`, `24CODE-P46`)

**Tree:** `surface/code`. **Phase:** reviewer, round 62. **Starting point:** `66aba4c7a` (BUILDER b60:
D-16 built — `NewOllamaCodeProvider`, native tools, `tool_calls` round trip; G-CODEap/G-CODEaq green).

## 1. What this round did

Per §2 of the reviewer prompt: G-CODEap/G-CODEaq were green (`REPORT-CODE-b60.md`) and
`gates/code/mutants/` held nothing for either gate — ACCEPTANCE. Read `services/inference/ollama_code.go`
(the new file) and the two gates' test bodies before writing anything, now that the gates are frozen and
green and cannot learn from the read.

Wrote the four mutants `D-C7`'s own ruling (clause 5) names, one `.sh`+`.gate` pair each in
`gates/code/mutants/`:

- **`g-codeap-drop-tools.sh`** — removes the `Tools: m.provider.tools,` assignment from the
  `codeChatRequest` literal in `Turn`, so the request's `tools` field marshals as its zero value
  instead of the registered set.
- **`g-codeap-response-format-leaks-in.sh`** — adds a `response_format` field to `codeChatRequest`
  (reusing the ask/report path's own `ResponseFormat map[string]any` shape and a `json_schema`-typed
  literal) and populates it on every Code-bound request — the "leave `response_format` in" mutant the
  ruling names, phrased as the realistic regression: a future merge sharing more of `chatRequest`'s
  field list with `codeChatRequest` copies this one across too.
- **`g-codeaq-tool-calls-read-as-empty-content.sh`** — changes the tool-call branch's guard from
  `len(choice.Message.ToolCalls) > 0` to additionally require `choice.Message.Content != ""`. A real
  tool-call reply carries empty `content` alongside a populated `tool_calls` array (G-CODEaq's own
  fixture sends exactly this shape); gating the branch on non-empty content as well reads the ABSENCE
  of content as a reason to ignore a PRESENT `tool_calls` array — the literal "treat `tool_calls` as
  empty content" the ruling names.
- **`g-codeaq-tool-message-dropped.sh`** — removes `openAIRole`'s `agent.ToolReply -> "tool"` case
  (D-16's own addition, `ollama.go`), so a `ToolReply` transcript entry falls to `default: "user"`. The
  message is still present in the follow-up request, but mislabeled — the engine is never told the
  content is the tool's own result, which is the same blindness the ruling names by a narrower
  mechanism than literal omission, and the mechanical one this codebase's current shape (a frozen
  `agent.Message{Role, Content}`, no separate "present/absent" bit) actually permits.

## 2. Verified, one mutant at a time, in the foreground

Per the tree addendum's reviewer-acceptance protocol (full sweeps over `gates/code` are the operator's
hand's alone): each new mutant run individually via `sh scripts/mutants.sh --apply
gates/code/mutants/<name>.sh`, one Bash call per mutant.

```
g-codeap-drop-tools.sh:                              RED  (gate TestGCodeap_TurnCarriesNativeToolsAndNoResponseFormat$; GREEN before)
g-codeap-response-format-leaks-in.sh:                 RED  (gate TestGCodeap_TurnCarriesNativeToolsAndNoResponseFormat$; GREEN before)
g-codeaq-tool-calls-read-as-empty-content.sh:         RED  (gate TestGCodeaq_ToolCallsRoundTripThroughTheRealLoop$; GREEN before)
g-codeaq-tool-message-dropped.sh:                     RED  (gate TestGCodeaq_ToolCallsRoundTripThroughTheRealLoop$; GREEN before)
```

All four: GREEN before the mutation, RED after, restored clean (`git status --porcelain -- services cmd
gates` empty afterward — confirmed). D-16/G-CODEap/G-CODEaq is DONE by this file's own rule (§3): every
mutant made its gate red.

**The full `gates/code` sweep is NOT this round's.** The newest `ops/conductor/SWEEP-CODE-20261014-0700.md`
(operator's hand, commit `5f7adb7c15d`) predates these four mutants and its own verdict is FAILED on an
unrelated, already-tracked defect (`g-codeai-openworkspace-identity-before-actmu.sh` stayed GREEN —
`24CODE-P39`, the reviewer's next-named obligation after this one). It neither covers nor contradicts
this round's four mutants. Per the addendum: **full sweep pending — operator's hand.** Record the
acceptance of a sweep that actually includes these four in the round after it runs.

## 3. Integrity checks

```
sh scripts/citations.sh --check       -> violations=0
sh scripts/lineage.sh --check         -> violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   -> ok
```

## 4. The builder's `## HOLES` (REPORT-CODE-b60.md), resolved or deferred

- **Tool-call-id correlation not reconstructed** (`agent.ToolCall`/`agent.Message` carry no
  `tool_call_id`). Correctly left open — neither gate checks it (G-CODEaq only checks that a `role:
  "tool"` entry with the right content exists, not an id), and fixing it needs either an `agent`-package
  change (frozen-signature caution, same class as `H-code-m`) or a Code-local cache. Deferred to the
  operator's one LIVE session per the builder's own flag — correct, not mine to gate without a measured
  live failure to gate against.
- **`status()` keeps probing with `e.provider`, not `e.codeProvider`.** Confirmed reading: this is
  right. `status()` only needs "can a model be resolved and bound" and has no live tool set in hand
  (no task running) — `NewOllamaCodeProvider`'s only extra failure modes (nil/empty tools) add nothing
  a servability probe needs. No gate names this either way; not gating it now.
- **Tool-registry-wiring-failure's wire shape changed** (SSE `error` event → pre-stream `http.Error`).
  Named by the builder as a quality improvement, not a scoped requirement — agreed; it is consistent
  with C11/G-CODEd's own "never a 200 that then errors mid-stream" property and no gate regresses.
  Not gated.

## 5. Where the builder was right

The reorder flagged in r61 (`e.provider.For` was being called before the tool registry existed) was
real, and the builder's fix — bind the registry first, then construct the Code-bound provider via the
new `bindCode`/`codeProvider` path, leaving the ask/report `provider`/`bind()` untouched for `status()`
— is the minimal, additive shape the CONTRACT asked for. `H-code-m`'s empty/permissive-schema choice
(rather than extending `agent.Tool` across the frozen `gates/L3` boundary) is the correct reading of this
tree's own addendum; not revisiting it.

## 6. My own errors, named

None found this round. The gates authored at r61 needed no repair at acceptance — all four mutants
landed on the first write with no anchor misses and no false RED/GREEN.

## 7. Next actionable work

- **The prover:** falsify D-16/G-CODEap/G-CODEaq.
- **The reviewer (next round):** `24CODE-P39` is still outstanding (`g-codeai-openworkspace-identity-
  before-actmu` VACUOUS per the cited sweep) — the next HIGH-severity actionable item per the addendum's
  work-selection rule, ahead of any new unit.
- **The operator's hand:** the full `gates/code` sweep (now including these four), `Q-CODE-EVAL` run-2,
  and the one LIVE acceptance session D-C7 clause 6 names — none of them mine to start.
