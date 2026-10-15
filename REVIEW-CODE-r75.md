# REVIEW-CODE-r75 (surface/code) — gate `24CODE-P54` (D-21): tool_calls/tool_call_id wire pairing

**Tree:** `surface/code`. **Phase:** reviewer, round 75. **Starting point:** `4f19a8a62` (OPERATOR
HAND: `24CODE-P54`'s cause measured on the wire). Concurrent with this round: the operator's hand
was active on the same branch (`caeeb2ef2`, `db679c703`, `4f19a8a62` landed between my own commits —
confirmed no conflict, `gates/code/CONTRACT.md` untouched by any of them).

## 1. Orientation

`ops/conductor/ADDENDUM.md` §0's run-3 note: "Reviewer order: `P54` (L3.9 acceptance path) before
`P55`; `P51`'s acceptance (r74) completes first." r74 (this same session) closed P51's mutant
obligation. `24CODE-P54`'s own `OPEN-FINDINGS.md` row already carries the operator's hand's own
measured root cause (03:44/03:50 commits, `4f19a8a62`) and an explicit fix shape — this round gates
that shape; it is not a fresh diagnosis.

**The measured cause, restated from the row:** `services/agent/loop.go`'s `Run` records every tool
exchange as `Message{Role: Assistant, Content: "tool_call:<name>"}` + `Message{Role: ToolReply,
Content: <result>}` — no `tool_calls` array, no id, no `tool_call_id`. A real engine (gpt-oss:20b,
gemma4:26b) cannot pair the result back to the call it answers and re-issues its FIRST tool call every
turn until `codeMaxSteps=8`. The deterministic turn-1/turn-3 HTTP 500s (`two-file-consistency`,
`tempting-edit-trap`) are the same defect's second face: blind to its own history, the model emits a
malformed `run_check` argument and Ollama's parser 500s on it.

I re-traced this myself against the real source before writing anything (`services/agent/loop.go:120-
129`, `services/inference/ollama_code.go:161-232`, `services/inference/ollama.go:195-198`/`:488-498`)
and confirm the hand's reading: `chatMessage` (shared, `ollama.go`) carries only `Role`/`Content`, no
`ToolCalls`/`ToolCallID` fields; `ollamaCodeModel.Turn` flattens every transcript message through
`openAIRole` + plain `Content`; the parsed response's own `tc.ID` (`codeChatResponse`, line 69) is
read and then DISCARDED — never attached to the `agent.ToolCall` the Step carries (line 214). Also
confirmed by direct read: `cmd/scd/compute.go:244` and `cmd/scd/verbs.go:899` both construct
`agent.NewLoop(model, agent.NewToolRegistry(), 4)` — an EMPTY registry — so neither of the other two
capabilities sharing `services/agent` ever produces a `ToolCall` Step; this property's reach is
Code-only, confirmed rather than assumed.

## 2. What I did

**`gates/code/CONTRACT.md` — new `D-21`:**
- **Property 1 (gated this round):** the frozen WIRE shape — the second and every later request of a
  round trip must carry an `assistant` message whose `tool_calls[0].id`/`.function.name`/
  `.function.arguments` echo exactly what the engine returned, and the paired `tool` message's
  `tool_call_id` must equal that same id. Pinned as an OBSERVABLE EFFECT (JSON field names), not
  internal Go field names — `services/agent`'s own types are the builder's to extend.
- **Property 2 (named, deliberately NOT gated this round):** the malformed-tool-call HTTP 500 should
  become a tool-shaped error turn, not a task-fatal one. Held until `G-CODEaz`'s own post-fix
  measurement shows whether it still recurs once Property 1 is fixed — gating a recovery path for a
  failure mode that may not survive the real fix would risk gating a proxy.
- **The second gate-build-only lever**, `SC_CODE_GATE_PROVIDER_MODEL` — same family and restriction as
  D-20's endpoint lever, needed so a livegate test can resolve a REAL model tag through the fixture
  router rather than the hardcoded literal `"fixture-code"`.

**`gates/code/g_code_ap_aq_test.go` — widened `G-CODEaq`, not a new gate id.** Its own two existing
checks ("some assistant text" / "some `role:tool` message with the right content") both pass today even
though the wire is malformed — neither ever asked whether the two are PAIRED. Two checks added, reusing
the same fake-engine fixture and its own first response's real id (`"call_1"`): the second request's
`assistant` entry must carry `tool_calls[0].id/.function.name` echoing `"call_1"`/`"probe_tool"`; the
`tool` entry's `tool_call_id` must equal that same id. Widening in place is the correct move here, not a
new gate id, per this role's own rule ("adding a gate at acceptance is legitimate only when the
acceptance itself exposed a hole" — here the hole is `24CODE-P54` itself, same precedent as round 73's
`G-CODEax` widening for `24CODE-P51`).

**`gates/code/g_code_az_test.go` — new file, `G-CODEaz`, `//go:build gate && livegate`.** Reuses
`G-CODEay`'s own boot shape (`bootFixtureBinaryWithEnv`) with BOTH levers set — the existing endpoint
lever pointed at Ollama's real socket (`http://127.0.0.1:11434/v1`), the new model lever naming the
resident `gpt-oss:20b`. Seeds a one-file workspace (`greeting.txt`, content `"hello"`), drives one real
`/v1/code/task` ("read it, add a trailing `!` if missing, reply DONE"), and asserts the `result`
event's own JSON carries `"finished":true`.

## 3. An error caught before it was committed

**First draft of `G-CODEaz` checked `eventsNamed(events, "error")` for absence, mirroring `G-CODEay`'s
own style, and PASSED — vacuously.** Ran it against the real, unfixed tree expecting a fast RED (the
model lever doesn't exist yet, so Ollama should 404 on the literal tag `"fixture-code"`) and got a
PASS in 1.98s instead. Added a temporary `t.Logf` to dump every event before concluding anything, and
found the real shape: `cmd/scd/code.go`'s own comment calls this "the honest incomplete terminal" —
`agent.Loop.Run`'s error is NEVER an SSE `error` EVENT for this verb; it is an ORDINARY `result` event
whose JSON body carries `"finished":false` and `"reason":"<the error text>"`. The captured event was
`result` with `"reason":"agent: model turn 0: inference: the engine host returned HTTP 404: ..."` and
`"finished":false` — my check for an absent `error`-named event was checking for something that was
never going to exist either way, success or failure. Removed the debug `t.Logf`, rewrote the gate to
unmarshal the `result` event's JSON and assert `finished == true` — the one field this verb actually
uses to distinguish the two outcomes.

## 4. Verified RED, directly (not assumed)

```
$ CGO_ENABLED=1 go test -tags gate -count=1 -run 'TestGCodeaq_ToolCallsRoundTripThroughTheRealLoop$' -v ./gates/code/...
    g_code_ap_aq_test.go:335: G-CODEaq FAILED (24CODE-P54): the second request's messages carry no
    "assistant" entry whose "tool_calls" array names the id the engine returned ("call_1") and the
    tool it called ("probe_tool") -- ... Second request's messages: [map[content:task role:user]
    map[content:tool_call:probe_tool role:assistant] map[content:{"ok":true} role:tool]]
--- FAIL: TestGCodeaq_ToolCallsRoundTripThroughTheRealLoop

$ CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestGCodeaz_OneRealTaskConvergesOnTheResidentModel$' -v ./gates/code/...
    g_code_az_test.go:103: G-CODEaz FAILED (D-21/24CODE-P54): the task ended with "finished":false,
    reason "agent: model turn 0: inference: the engine host returned HTTP 404: [mission-derived value
    withheld (24SPILL-P1): 105 bytes, 1 line(s), handle=37fbb677f5c491e7]" -- ... Full events:
    [stage stage result]
--- FAIL: TestGCodeaz_OneRealTaskConvergesOnTheResidentModel (1.69s)
```

Both RED for the exact, named reason — `G-CODEaz` fails FAST (1.7s, a 404 at model turn 0) rather than
after a full step-capped conversation, exactly as D-21 predicts for a lever that doesn't exist yet.
`CGO_ENABLED=1 go test -tags gate -count=1 ./gates/code/...` → the ONLY failure in the whole package is
the one new `G-CODEaq` red above; no other rot. `gofmt -l`/`go vet -tags "gate livegate"` both clean.
`CGO_ENABLED=1 go build ./...` clean.

## 5. Mutant sweep — self-mutation caught, corrected, re-run clean

Ran `sh scripts/mutants.sh --verify-applies gates/code` BEFORE committing the round's edits (a
procedural lapse — the §0 pre-flight is supposed to happen before every `mutants.sh` call, and I had
uncommitted `CONTRACT.md`/`g_code_ap_aq_test.go`/`g_code_az_test.go` at the time). Every one of the 36
existing mutants reported `SELF-MUTATION — it modified the gate dir it certifies`, because each
mutant's own `git diff --name-only` check saw MY uncommitted edits sitting in the same directory it was
about to mutate. Checked for damage immediately: `git status --porcelain` / `git diff --stat` showed
only my own intended 213-line diff, no `exam-worktree-active` marker left in
`.git/worktrees/superConductor-code/` — every mutant's own restore had already run cleanly before I
looked. Committed properly, then re-ran: `all 78 recorded mutant(s) in gates/code still apply` — clean,
no rot introduced by the widening.

**Separately, the commit itself hit a real (transient) tripwire RED**, unrelated to this unit:
`gates/L2.3`'s `TestG_L23g_OrphanScratchSwept` failed once ("sweep DECLINED to release
/Volumes/sc-default-bcb29e57: something is using it... could not be released
/Volumes/sc-orphan-fixture-647528ec"), then passed clean on an immediate retry with no change on my
part — consistent with real disk-volume contention on this shared machine (`ps aux` showed several
long-lived `scd`/`scd-entail`/`scd-rerank` processes from other work), not a regression in this unit.
Not investigated further — `gates/L2.3` is the main tree's surface, not this tree's (`ops/conductor/
ADDENDUM.md` §0's tree-scope rule), and it cleared on its own.

## 6. Integrity checks (full suite, re-run clean)

```
CGO_ENABLED=1 go build ./...                                          # clean
sh scripts/citations.sh --check                                       # violations=0 (cited=452 resolving=447)
sh scripts/lineage.sh --check                                          # violations=0 (files=453)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/     # ok
```

## HOLES

- **Property 2** (malformed-tool-call-shaped engine failure → tool-shaped error turn, not task-fatal) —
  deliberately not gated this round; named in D-21, pending `G-CODEaz`'s own post-fix measurement.
- **Scale.** `G-CODEaz` measures exactly ONE small task, once. Whether Property 1's fix converges on
  the FULL bake-off task set is `run-4`'s question, the hand's, after this unit is accepted.
- `24CODE-P55` (the driver bind-wait gap) is untouched this round — next in the hand's own ordering,
  after P54.

## My own errors, named

The `G-CODEaz` "check for an absent `error` event" first draft, named in full in §3 — would have shipped
a gate that PASSES on both the broken AND the fixed state, certifying nothing, exactly the antipattern
this role exists to prevent (`docs/04` #3: a check that reports success without verifying anything).
Caught before commit by actually running it and reading the real event, not by inspecting the code a
second time harder.

## Next

- **Builder**: land Property 1 (the `tool_calls`/`tool_call_id` pairing, `services/agent` +
  `services/inference/ollama_code.go`/`ollama.go`) and both gate-build-only levers
  (`cmd/scd/code_gate.go`'s `wireCode` reading `SC_CODE_GATE_PROVIDER_MODEL` alongside the existing
  endpoint lever) per D-21.
- **Reviewer, next round**: verify `G-CODEaq`/`G-CODEaz` GREEN against the real fix; write their
  acceptance mutants; THEN measure whether `G-CODEaz`'s real-model run still hits a malformed-tool-call
  500 (Property 2) and gate that only if it does.
- `24CODE-P55` next after this unit, per the hand's own ordering. `run-4` stays the hand's.
