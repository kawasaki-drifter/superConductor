# REPORT-L3 — the Agent skeleton (L3.1 thin loop + L3.2 tool registry) · 2026-07-17

Built to `gates/L3/CONTRACT.md` and `REVIEW-L3.md`, which gated **the skeleton only** — L3.1 + L3.2.
I did **not** build L3.3 (ANSWER), L3.4 (REPORT), or L3.5 (proactivity): their executable gates are
deferred by the reviewer to the next round, and building an ANSWER/REPORT type-surface now — with no gate
and no consumer — is exactly the stub the protocol forbids (`docs/02`: absence is the default). Their
frozen properties are on record in the CONTRACT; they land when their gates do.

## What I built

**`services/agent/registry.go` (L3.2)** — the tool registry, D0.5's registration primitive one layer up
(a `Tool` carries a typed schema `capability.Capability` does not, so it is its own type; the invariant is
D0.5's):
- `ToolHandler`, `Tool` (unexported `name`/`description`/`handler` only), `NewTool` (the only door — handler
  positional+required, nil handler and empty name refused **at construction**), `Name()`, `Description()`.
- `ToolRegistry`, `NewToolRegistry`, `Register` (zero-value/nil-handler refused; duplicate name refused),
  `Names()` (**derived from the one map**, sorted — no second list to carry v1's seven phantoms), `Lookup`,
  `Invoke` (unregistered name → error, never a silent success).

**`services/agent/loop.go` (L3.1)** — the thin agent loop, no framework, stdlib only:
- `Role` + `System`/`User`/`Assistant`/`ToolReply`, `Message`, `ToolCall`, `Step`, and the `Model` interface
  — the **only** thing the loop talks to (`docs/01` §4). Tool-call *parsing* lives behind `Model` (the
  reviewer's seam); the loop receives already-parsed `Step`s.
- `Loop` (deps unexported), `NewLoop` (nil model / nil registry / `maxSteps <= 0` all refused; a valid
  construction succeeds), `Run` — asks the model, dispatches a `ToolCall` **through the registry**, appends
  the result to the transcript as a `ToolReply` so the next turn sees it, returns the model's **exact**
  `Final`, and errors at `maxSteps` without fabricating an answer.

## Gate state — green, none skipped

```
$ go build ./services/agent/ && go vet ./services/agent/          # OK
$ gofmt -l services/agent/                                        # (empty — clean)

$ go test -tags gate -v ./gates/L3/l32/                           # L3.2
--- PASS: TestGL32a_NameOnlyToolDoesNotCompile   (name-only tool fails build w/ "not enough arguments")
--- PASS: TestGL32b_NilHandlerRefusedAtConstruction
--- PASS: TestGL32c_ZeroValueCannotRegister
--- PASS: TestGL32d_NamesDeriveFromMapAndAreInvokable
--- PASS: TestGL32e_UnregisteredNameRefused
--- PASS: TestGL32f_DuplicateRefused
ok  superconductor/gates/L3/l32

$ go test -tags gate -v ./gates/L3/l31/                           # L3.1
--- PASS: TestGL31a_ToolCallDispatchedAndResultFedBack
--- PASS: TestGL31b_LoopIsBounded
--- PASS: TestGL31c_DependenciesRequired
--- PASS: TestGL31d_AnswerComesFromModel
ok  superconductor/gates/L3/l31
```

10/10 scoped gates fire and pass; no `SKIP`. `gates/L3/l31|l32/mutants/` is empty — correct; a mutant patches
an implementation and lands at the reviewer's acceptance pass, not before (`docs/03` §3).

**I cannot declare this done.** Green is necessary, not sufficient: the recorded-red mutant per gate, the
`/v1/status` `exercised` signal, and the reviewer's mutant pass remain (`docs/03` §3). Two of those are
blocked pre-consumer — see HOLES.

## The seam the reviewer invited an argument on — I am NOT contesting it

`REVIEW-L3.md` and the CONTRACT flagged the `Model`/`Step` shape as the reviewer's, and invited the builder
to move tool-call *parsing* into the loop if warranted. **I accept the seam as frozen.** Parsing behind
`Model` keeps the loop thin and model-agnostic and matches "talks only to the L1 capability API"; I found no
reason to reshape it. The seam is settled from the builder's side — the reviewer need not hold it open.

## HOLES — the highest-value output

- **`/v1/status` cannot report the agent capability `exercised` this round, and A03 stays RED — both by
  design, both awaiting the consumer.** The skeleton adds `NewTool`/`NewToolRegistry`/`NewLoop` as exported
  top-level funcs with **no production caller**: there is no `cmd/agent` binary, and nothing registers an
  `agent` capability in the `core/capability` ledger. So (a) `A03_NoTestOnlyExports` will flag these three
  alongside the 11 pre-existing dead exports, and (b) the `exercised` done-criterion is unobservable — there
  is no running system to exercise the loop through. **This is the identical pre-consumer posture SPINE
  S.1–S.6 were accepted in** (`REVIEW-SPINE-accept-s6.md` ledger): the mechanism precedes its consumer.
  Greening A03 and lighting `exercised` both land when L3.3/L3.4 wire the loop to a real router + the SPINE
  surface (`guard`/`grounding`/`prompts`) behind an agent process (topology `docs/05` §4). **I did not
  fabricate a binary or a capability registration to green them now** — that is the stub the protocol names.
  The reviewer's acceptance should treat `l31`/`l32` green + the mutant pass as this round's exam, and carry
  `exercised`/A03 forward as L3.3/L3.4 acceptance obligations.

- **`Step` with neither `Final` nor `ToolCall` set is unspecified — I chose `error`, not spin.** The CONTRACT
  says "EXACTLY ONE of a final answer or a tool call" but does not name the loop's behaviour when a malformed
  `Model` returns neither. I return an error (`turn N returned neither a final answer nor a tool call`) rather
  than loop, so the bound stays honest and the loop never invents a next move. If the reviewer wants a
  different disposition (e.g. treat empty-both as an implicit stop), that is a CONTRACT clarification — flag
  it and the loop follows.

- **An empty-string answer is unrepresentable.** `Final != ""` is the CONTRACT's stop condition, so a model
  that legitimately wants to answer with the empty string cannot signal a stop — the loop would treat it as
  non-final and run to `maxSteps`. This is the reviewer's design (I implemented to it) and almost certainly
  harmless in practice (real answers, and the L3.3 `Ungrounded` fallback marker, are non-empty). Flagged only
  so it is a decision on record, not a latent surprise: if L3.3 ever needs an empty final, the stop signal
  must move off "`Final` is non-empty" onto an explicit `done` flag.

- **The transcript I build carries the tool's *result* but not the call *args*.** On a `ToolCall` I append
  `{Assistant, "tool_call:<name>"}` + `{ToolReply, <result>}`. The `l31` fake only needs the result to appear,
  and it does. But a real router-backed `Model` may need the call's *arguments* serialized into the transcript
  to keep its own context coherent across turns. That is real message-formatting, which belongs with the real
  `Model` adapter at L1.1/L1.3 (LIVE), not in the skeleton's logic gate — recorded so the Operational round
  knows the transcript shape is provisional at exactly this seam.

## Anything in GATES.md / CONTRACT.md I think is wrong

Nothing. The `l31`/`l32` gates observe effects (a compile failure, a transformed byte-string reaching the
next turn, a step-count bound, the model's exact final), not proxies, and each maps to a named `docs/04`
defect. I found no gate that passes vacuously and none that measures the wrong thing. The two open questions
above (malformed-`Step` disposition, empty-final) are **under-specifications to clarify**, not defects to
contest — the frozen signatures are sound as written.
