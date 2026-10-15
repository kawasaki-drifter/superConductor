# REPORT-CODE-b72 (surface/code) — D-21 Property 1: tool_calls/tool_call_id wire pairing (`24CODE-P54`)

**Tree:** `surface/code`. **Phase:** builder. **Starting point:** `REVIEW-CODE-r75.md`'s gate
(`4f19a8a62`'s cause, `gates/code/CONTRACT.md` D-21). Lands exactly what r75's "Next" named: Property 1
(the wire pairing) and both gate-build-only levers. Property 2 and `24CODE-P55` are untouched, per the
hand's own ordering.

## 1. What I built

**`services/agent/loop.go`** — `ToolCall` gains an `ID` field (the engine's own call identifier,
carried through verbatim). `Message` gains `ToolCalls []ToolCall` (non-nil only on an Assistant turn
that IS a tool-call request) and `ToolCallID string` (non-empty only on the matching ToolReply turn).
`Run`'s tool-dispatch loop now appends `Message{Role: Assistant, ToolCalls: []ToolCall{*tc}}` and
`Message{Role: ToolReply, Content: reply, ToolCallID: tc.ID}` — replacing the bare
`Content: fmt.Sprintf("tool_call:%s", tc.Name)` string the finding named.

**`services/inference/ollama.go`** — `chatMessage` (shared with the ask/report path) gains
`ToolCalls []chatToolCallWire` and `ToolCallID string`, both `omitempty`; new `chatToolCallWire` type
is the OpenAI/Ollama wire shape (`id`/`type`/`function.name`/`function.arguments`). `ollamaModel.Turn`
(the ask/report path) is untouched — its registry is always empty (confirmed by direct read,
`compute.go:244`/`verbs.go:899`, same as r75's own confirmation), so it never produces a transcript
with either field set and these stay omitted there, byte-for-byte unchanged.

**`services/inference/ollama_code.go`** — `Turn`'s message-building loop now translates an
`agent.Message`'s `ToolCalls`/`ToolCallID` into the wire's `tool_calls`/`tool_call_id`, echoing the
id/name/arguments verbatim (never re-derived). The tool-call-reply branch now reads the engine's own
`tc.ID` (previously parsed and discarded) onto `agent.ToolCall.ID`, so the NEXT turn can echo it.

**`cmd/scd/code_gate.go`** — new `codeGateProviderModelEnv = "SC_CODE_GATE_PROVIDER_MODEL"` (D-21's
frozen name), gate-build-only, read only in `wireCode`. When the existing `SC_CODE_GATE_PROVIDER_ENDPOINT`
lever is set AND this one is non-empty, the fixture router's one roster entry is named from this value
instead of the literal `"fixture-code"` — every other field unchanged. Absent either lever, `wireCode`
is byte-for-byte what it was before this round.

## 2. Verification

```
CGO_ENABLED=1 go build ./...                                                    # clean
gofmt -l <4 changed files>                                                      # clean
CGO_ENABLED=1 go vet -tags "gate livegate" ./cmd/scd/... ./services/... ./gates/code/...   # clean
CGO_ENABLED=1 go test -tags gate -count=1 -run 'TestGCodeaq_ToolCallsRoundTripThroughTheRealLoop$' -v ./gates/code/...
    --- PASS (both r75 widenings green: tool_calls echoed, tool_call_id paired)
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/code/...                      # ok, no other rot
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L3/...                       # ok (l31-l35, shared agent package)
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCode$' ./gates/code/...        # ok, 58/58, 74.2s
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCodeZeroize$|TestGCodeagZeroize$' ./gates/code/...  # ok, 25.7s
sh scripts/citations.sh --check                                                 # violations=0 (cited=452 resolving=447)
sh scripts/lineage.sh --check                                                    # violations=0 (files=453)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/              # ok
just tripwire                                                                    # deterministic subset GREEN
```

## 3. `G-CODEaz` — measured live, informational (not mine to interpret or chase green)

r75's own "Next" put `G-CODEaz`'s GREEN verification and the Property-2 question to the reviewer, next
round — not this one. I still measured it once, since the real cost of a wrong Property-1 fix is high
and a live signal before handing back is worth having:

```
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestGCodeaz_OneRealTaskConvergesOnTheResidentModel$' -v ./gates/code/...
```

**Result: FAIL (INCONCLUSIVE) at the 45s stream budget** — 6 `tool` events captured (`list`, `read`,
then truncated) with no `result` event in the window.

To see WHETHER Property 1 itself was working (the pairing, not the budget), I wrote a throwaway debug
harness **outside `gates/`** (a scratch `tmpazdebug/` package, deleted before this commit — never
touched `gates/`, per this role's standing rule) that drives the identical boot + task through the real
binary with a 180s client timeout instead of the gate's own 45s. Full transcript, this run:

```
list (ok) -> read greeting.txt (ok) -> edit greeting.txt, op "replace" (ERROR: "unknown op \"replace\"")
  -> search (ok) -> search (ok) -> Turn error: "engine returned no content" (finished:false)
```

**This confirms Property 1's fix is live and working**: the model made FOUR DIFFERENT, PROGRESSING tool
calls after the fix (list → read → edit → search → search), never repeating its first call — the exact
defect `24CODE-P54` measured (gpt-oss:20b/gemma4:26b re-issuing the SAME first call every turn, 69/80
served rows in run-3) is gone on this run. What it hit instead is a DIFFERENT, later failure: the model
guessed an edit op (`"replace"`) outside the tool's own frozen enum (`create`/`modify`/`delete` —
confirmed correct and already schema-enumerated, `services/codeagent/tools.go:91` — this is the model
guessing wrong, not a schema gap), got the tool-shaped error back (correctly, per D-17 — the loop did
NOT die on it), searched twice, then emitted an empty "stop" response, which `ollamaCodeModel.Turn`
correctly refuses to treat as a silent Final (`"engine returned no content"`) — ending the task honestly
incomplete rather than hanging or fabricating.

**This is neither the malformed-tool-call 500 Property 2 names, nor is it Property 1's own defect
recurring.** It's a third, narrower face: a real model that mis-guesses a tool argument, recovers via
the correctly-wired error-is-not-fatal path, but then stalls rather than retrying with a valid op. One
live run is not enough signal to say whether this is characteristic or a single bad sample (temperature
0 + a fixed seed is NOT guaranteed byte-identical across runs on this backend — `ollama.go`'s own
`deterministicSeed` comment names the same caveat). I did not re-run it a second time live — the
addendum's own rule ("never in a sweep or a retry loop") applies as much to a builder chasing a single
gate green as to a reviewer sweep.

## 4. HOLES

- **`G-CODEaz`'s own verdict is the reviewer's to measure and interpret**, per r75's plan — I report the
  one live run above as information, not as a claim the gate is GREEN. It is not, on the run I made.
- **A possible third failure face, named above**: a real model's recovery from a tool-handler error
  (correctly delivered as a non-fatal tool reply, D-17) can still stall on an empty final rather than
  retrying. Not Property 1, not named Property 2 — flagging it rather than silently dropping it, per
  this unit's own "HOLES is the highest-value thing you produce" rule. Whether this is worth a Property 3
  or is out of scope entirely is a reviewer call, not mine.
- **Property 2** (malformed-tool-call 500 → tool-shaped error, not task-fatal) remains unbuilt and
  untested against the real fix — r75's own gate for it is deliberately not yet authored, pending this
  measurement. My one live run did not reproduce a 500 at all, for what that is worth.
- `24CODE-P55` (driver bind-wait gap) is still untouched, next after this unit per the hand's ordering.

## 5. Scope discipline

Touched exactly the four files r75's "Next" named: `services/agent/loop.go`,
`services/inference/ollama_code.go`, `services/inference/ollama.go` (the one shared type `chatMessage`
needed extending), `cmd/scd/code_gate.go`. No file under `gates/` written or edited. The scratch debug
package (`tmpazdebug/`) used for the §3 measurement was deleted before this commit — `git status
--porcelain` below shows nothing left of it.

```
$ git status --porcelain -- gates cmd services api core scripts superConductor
 M cmd/scd/code_gate.go
 M services/agent/loop.go
 M services/inference/ollama.go
 M services/inference/ollama_code.go
```

## Next

- **Reviewer**: verify `G-CODEaq` GREEN against this commit (confirmed above), write its acceptance
  mutants, then make its OWN live `G-CODEaz` measurement(s) and decide Property 2's and the §3 third-face
  question's disposition — my one run is information, not a substitute for that.
- `24CODE-P55` after this unit closes, per the hand's ordering. `run-4` stays the hand's.
