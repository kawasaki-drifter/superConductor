# AUDIT-FINDINGS — 2026-10-15 — PROVER PASS 21 (surface/code) — `24CODE-P57`

**Scope.** Units accepted since pass twenty (`69f525f83`): D-21 Property 1 (build `a581b7ff7`,
accepted round r76 `c5f68c96d` — `G-CODEaq` green, four acceptance mutants RED, `--verify-applies
gates/code` clean) — the tool_calls/tool_call_id wire pairing fix for `24CODE-P54`. D-22
(`24CODE-P56`, gated `c5f68c96d`, built `717d0d22a`) is NOT yet reviewer-accepted — and the ledger's
own row already carries the hand's second live measurement (05:50, against `717d0d22a` itself)
finding it still insufficient (the key name `op` itself is still unspoken to the model) — so this
pass does not re-tread that ground; it falsifies the one unit that IS accepted.

## Finding — `24CODE-P57` (HIGH): D-21's own fix makes every tool call's FULL arguments a permanent, unpruned part of every later request — for `edit`, by that tool's own contract, the complete new file content — with nothing anywhere checking the growing request against the pinned `num_ctx`/`turnContextWindow`.

**Where.** `services/agent/loop.go:124-131` (`Run`'s transcript append — unconditional, every round,
never pruned) × `services/inference/ollama_code.go:162-179` (`Turn`'s message-building loop — echoes
`t.ToolCalls`/`t.ToolCallID` verbatim into the wire, full `Arguments` string included) ×
`services/codeagent/tools.go:91,107` (the `edit` tool's own frozen contract: *"each create/modify
op's \"data\" key must carry the file's complete new content, not a diff/patch fragment"*) ×
`services/inference/ollama.go:246,264` (`turnContextWindow = 32768`, `maxTurnTokens = 16384` — both
D-15-pinned, both about the OUTPUT/engine-side number, never checked against the size of what this
layer SENDS) × `gates/code/g_code_ap_aq_test.go:93-96` (the gate's own comment: *"any well-formed
schema satisfies them"* — `G-CODEaq`'s fixture arguments are the literal 9-byte `{"x":1}`).

**The property claimed (D-21/`24CODE-P54`).** Echoing the engine's own prior tool call — id, name,
and arguments, verbatim — as a real `role:"assistant", tool_calls:[...]` entry, paired with the
matching `tool_call_id` on the following `role:"tool"` entry, so the engine can tell which result
answers which call and stops re-issuing its first call every turn. Measured, accepted, and
independently corroborated live (`REVIEW-CODE-r76.md` §2–3; the operator's hand's wire capture,
`24CODE-P56`'s row) — this pass does not dispute that the pairing itself works.

**The effect measured.** What accepting this fix NECESSARILY also does, never asked of any existing
gate: the model's own call arguments, previously discarded (pre-D-21, `Loop.Run` recorded the turn
as the bare 20-ish-byte string `"tool_call:<name>"` and never sent the real arguments again), are now
carried in `agent.ToolCall.Args` into `Message.ToolCalls`, and from there into the wire's
`tool_calls[].function.arguments` on EVERY SUBSEQUENT request for the rest of the session — nothing
in `loop.go` or `ollama_code.go` drops, summarizes, or windows an old turn once a newer one exists.

Measured directly against the real, unmodified `agent.NewLoop`/`inference.NewOllamaCodeProvider`/
`ollamaCodeModel.Turn` chain (disposable test, `services/inference/zz_prover21_probe_test.go`,
written, run, then deleted; `git status --porcelain -- gates cmd services api core scripts
superConductor` confirmed empty before and after). A fake engine (`httptest.Server`, not the gate
fixture) drives a real `agent.Loop` through 5 successive `edit` calls, each carrying one
`modify` op whose `data` is a synthetic-but-ordinary 300-line/23,151-byte Go file (filler lines, no
pathological content) — well inside the range of an everyday real source file, nowhere near a
worst case:

```
request 0 body size: 384 bytes
request 1 body size: 24,040 bytes   (+23,656 — one echoed call's own arguments alone: 23,151 bytes)
request 2 body size: 47,696 bytes   (+23,656)
request 3 body size: 71,352 bytes   (+23,656)
request 4 body size: 95,008 bytes   (+23,656)
request 5 body size: 118,664 bytes  (+23,656)  ≈ 29.7K tokens @ a 4-bytes/token heuristic
```

Growth is exactly linear at ~one full echoed-argument payload per turn — confirming the content is
retained FOREVER once sent, not amortized, summarized, or dropped once superseded. At 5 ordinary
edit turns the request already sits at ~90% of the pinned `turnContextWindow` (32,768 tokens / D-15,
`docs/07-APP-API.md:244`) by the same rough heuristic, and `codeMaxSteps = 8` (`cmd/scd/code.go:1823`)
permits three more turns past that — each of which would push further over, not stop at the edge.

**Confirmed by direct source read, not inferred from the diff:** grepped `services/inference/*.go`
and `services/agent/loop.go` for every token-budget-adjacent name (`context`, `overflow`, `exceed`,
`truncat`, `num_ctx`, `trim`) — the only matches are D-14's OUTPUT-side `maxTurnTokens`/`finish_reason
"length"` handling (`ollama_code.go:233-237`, `ollama.go:374-377`) and D-15's `num_ctx` WIRE PARAMETER
(told to the engine, never measured against what THIS layer is about to send). There is no
request-size estimate, no history-windowing, and no pre-flight check anywhere between `Loop.Run`
appending a turn and `Turn` marshalling the whole transcript into the request body.

**Why the gate missed it — the structural reason.** `G-CODEaq`'s own comment states its intent
precisely: *"Neither G-CODEap nor G-CODEaq inspects a tool's parameters... any well-formed schema
satisfies them."* The gate's property is PRESENCE and PAIRING of `id`/`tool_calls`/`tool_call_id` —
exactly what `24CODE-P54` needed proven — never SIZE, and never GROWTH ACROSS MORE THAN ONE ROUND.
Its fixture drives exactly one tool-call round trip with a 9-byte argument; no gate in this package
drives several rounds with realistic argument size, so the cumulative-retention shape that D-21's
*own design* necessarily creates (full arguments, forever, once echoed — not merely "once per round"
the way the single-round gate measures it) was never exercised. This is the same proxy-vs-effect gap
class this ledger has named before (`24CODE-P48`/`P51`): the gate observes "is the field there and
correctly paired," never "what happens to the SIZE of this correct, accepted mechanism over a real
multi-turn session."

**Reachability — not an attacker scenario, the capability's own ordinary acceptance path.** This
needs no hostile input: it is the plain shape of the Code capability doing exactly what it exists to
do — a model editing real source files across several turns. `24CODE-P56`'s own row (filed the SAME
day, same tree) already shows a live session spending most of its 8-step budget on small-file
`list`/`read`/`edit`-retry turns on files this small; a session that gets past D-22's per-op-contract
gap and performs a FEW real edits on ordinary-sized files sits squarely inside both the step budget
and the byte budget this finding measures — the two HIGHs compound rather than being independent.
The hazard compounds further because `read`'s own tool reply ALSO carries a file's full content as a
`role:"tool"` message (pre-existing, unrelated to D-21, not reopened here) — so an ordinary
read-then-edit-the-same-file turn pair now retains that file's content TWICE, permanently, from one
exchange.

**What is NOT known, named rather than assumed.** This sandboxed session has no live network access
(curl/env and any multi-part shell command touching the host network were blocked by the permission
system this pass), so the real backend's behavior once a request actually exceeds `num_ctx` was not
observed this pass — it may error visibly (safe, if ugly), or it may silently truncate the oldest
messages (llama.cpp-family servers commonly do this by default), which for this transcript shape
means dropping the ORIGINAL TASK MESSAGE first (it is `transcript[0]`, the oldest entry, and the
Code-bound `Turn` sends no system message at all per D-16 — the task text is the only instruction
in the whole transcript). A silent-truncation outcome would mean the model continues reasoning,
confidently, with no error signal, after losing the instruction that started the session — a more
insidious failure than any of this tree's named HIGHs, which at least surface as an error or a step-
cap. **Marked unreachable-by-prover, not cleared** — this is exactly the §3 discipline this role's
own charter names for a tripwire that cannot be executed this pass.

**Shape of the fix (property, not code).** Either (a) the wire layer estimates or bounds the
outgoing request against `turnContextWindow` before sending and raises a visible, Turn-level error
(the same "never a silent anything" discipline D-14's output-side handling already uses) rather than
depending on the backend's own unspecified overflow behavior, or (b) the transcript itself is
windowed — an old tool call's/result's full content replaced by a short reference once superseded by
later turns — while still preserving what the model needs to reason correctly. Which shape to take,
and whether `edit`'s full-file-content contract (D-19) should also change, is a reviewer design call,
not this pass's to prescribe further.

## Cleared / corroborated this pass, not reopened

- **D-21's pairing mechanism itself**: read `loop.go`'s append (unconditional on both the success and
  the tool-handler-error branches) and `ollama_code.go`'s echo/capture code line by line; found no
  aliasing, no stale-pointer, no dropped-field defect distinct from what `G-CODEaq`/the hand's own
  live wire capture already measured. The engine ID round-trips correctly across the 5 synthetic
  rounds in this pass's own probe (sequential `call_0`..`call_4`, each paired to its own `tool_call_id`
  by the real code, confirmed in the probe's own assertions before the growth measurement was taken).
- **Considered and ruled out**: an empty/duplicate engine-supplied tool-call `id` defeating the
  pairing (plausible for some local-model backends). The operator's hand's own wire capture
  (`24CODE-P56`'s row, `/tmp/hand-probe/proxy.log`) already shows `tool_call_id`s pairing correctly
  across 3+ real turns against gpt-oss:20b live — this is live evidence the real engine supplies a
  usable id in this configuration, so this pass did not re-chase that hypothesis further.

## Tripwires (this pass)

`sh scripts/citations.sh --check` → `violations=0` (`cited=453 resolving=448`). `sh scripts/lineage.sh
--check` → `violations=0` (`files=453 json-bindings=9`). `CGO_ENABLED=1 go test -tags gate -count=1
-run TestG09 ./gates/D0/` → `ok`. `just tripwire` → run in the foreground to completion:
**deterministic subset GREEN** — every line printed its own OBSERVED count; the one
`UNREACHABLE-THIS-ROUND` line (`seal-fails-closed EPHEMERAL twins`, screen locked) is the standing,
named condition this ledger has recorded every pass, not a regression. Same standing LIVE/unbuilt
set as every prior pass on this tree (`sandbox-denies-network`, `provenance-never-launders`,
`zeroize-RUNTIME-trigger`, the three `provision-*` tripwires, both `opaccess` tripwires) —
unreachable from this sandboxed session, named not assumed clear.

## Probe classes run this pass

(1) orientation — compared the units accepted since pass twenty (`69f525f83..HEAD`) against
`git log`, confirmed exactly one ACCEPTED unit (D-21 Property 1, r76) with D-22 still open and
already self-flagged insufficient by the hand's own second measurement. (2) read `G-CODEaq`'s own
stated scope ("any well-formed schema satisfies them... neither gate inspects a tool's parameters")
against the property D-21 actually claims, per the charter's "is the observation the effect or a
proxy" framing — found the size/growth axis unexercised before writing any probe. (3) direct
execution of the real, unmodified `agent.Loop` + `inference.NewOllamaCodeProvider` +
`ollamaCodeModel.Turn` chain against a synthetic-but-ordinary realistic-size `edit` argument, over 5
successive rounds (never one round, which is all any existing gate drives), measuring actual wire
body sizes rather than reasoning about them abstractly. (4) read-through of `ollama.go`/
`ollama_code.go`/`loop.go` for any input-side budget check, confirming by grep and direct reading
that none exists (only output-side `maxTurnTokens`/`finish_reason:"length"` handling, D-14). (5)
considered and ruled out, using the hand's own already-committed live wire-capture evidence
(`24CODE-P56`'s row) rather than re-deriving it, the adjacent hypothesis that the engine's own
tool-call `id` might be empty/duplicate and defeat pairing in practice. (6) re-execution of all four
standing integrity tripwires, foregrounded, full output read to completion.

**NOT RUN, gap visible, standing:** did not obtain live-engine access this pass (network tool calls
were blocked by the session's permission system), so the actual backend behavior on a true `num_ctx`
overflow (visible error vs. silent front-truncation) is measured nowhere by this pass — named
unreachable-by-prover, not cleared (see "What is NOT known" above). Did not quantify the SAME growth
shape for `read`'s own pre-existing full-file echo (the other, unrelated-to-D-21 half of the
compounding effect named above) — flagged as compounding, not separately measured this pass; it is
not this unit's own regression. Did not probe whether `codeMaxSteps=8` combined with THIS finding's
growth rate produces a worse outcome specifically on the `eval/code-bakeoff` task set's own file
sizes — those fixtures are small (`greeting.txt`, `calc.py`), so this finding would not reproduce on
them; named as a reach question for whoever sizes `run-4`'s tasks, not measured against that specific
corpus. `gates/L5.7` and `24CODE-P56`'s own still-open per-op-contract gap remain untouched, same
standing gaps this ledger has named across prior passes.
