# REVIEW-CODE-r64 — gate `D-C9` (`24CODE-P47`, HIGH): real tool schemas, tool errors as turns, `confine("")` refused

**Tree:** `surface/code`. **Phase:** reviewer, round 64. **Starting point:** `bfc7a54bb` (OPERATOR HAND:
rule `D-C9` (`24CODE-P47`) and `D-C8` (`24CODE-P41`); `D-C9` precedes `D-C8` and run-2).

## 1. Orientation

Per `ops/conductor/ADDENDUM.md` §0's own binding order, re-stated the same day in the operator's hand
commit: `D-C9` (`24CODE-P47`, HIGH) is this tree's FIRST obligation, ahead of `D-C8` and ahead of
everything in `Q-CODE-EVAL` run-2. Checked `ops/conductor/DECISIONS-PENDING.md` — `## OPEN` is empty;
`D-C9` is already ruled (`DECISIONS-LOG.md`), parked there only as a resolved pointer. Checked git
status against `gates`/`cmd`/`services`/`api`/`core`/`scripts`/`superConductor` per the addendum's
pre-flight — clean, so no stale state to worry about before writing gates.

Read `DECISIONS-LOG.md`'s `D-C9` entry in full before writing anything: three parts (real per-tool JSON
schemas; a tool handler error becomes a `role:"tool"` turn instead of ending the loop; `confine(root,
"")` refused outright), gates named `G-CODEat`/`G-CODEau`/`G-CODEav`, order "reviewer gates next round,
builder builds, prover falsifies." This round is that reviewer step.

## 2. What I read before writing the gates (no implementation of D-17 exists yet, so this is not the
   §4 violation it would be for a built unit)

- `services/inference/ollama_code.go` — confirmed `codeToolFunction.Parameters` is the hardcoded
  `map[string]any{"type":"object"}}` literal for every tool, unconditionally.
- `services/agent/loop.go` — confirmed `Run`'s tool-dispatch branch returns the registry's error
  directly (`return "", fmt.Errorf("agent: tool %q: %w", tc.Name, err)`), no continuation.
- `services/codeagent/codeagent.go`'s `confine` — confirmed no guard on an empty or whitespace `ref`;
  traced the exact path by hand (`filepath.Join(root,"")` is `root`; `filepath.Rel` reports `"."`; the
  not-yet-existing-leaf loop never fires since the root already exists) and then by running the new
  gate against it (§4).
- `gates/L3/CONTRACT.md` and `gates/L3/l31/g_l31_loop_test.go` — confirmed the frozen signatures for
  `agent.Tool`/`NewTool`/`ToolRegistry`/`NewLoop`/`Loop.Run` are the ones listed there, and that NO
  existing `gates/L3` test exercises a tool handler that errors (both scripted handlers in `l31`
  unconditionally return `nil`). This is why I could pin an additive `RegisterWithSchema`/`Schema` pair
  rather than touching `NewTool`'s frozen three-arg signature, and why widening `Loop.Run`'s tool-error
  branch does not reopen a frozen gate's own asserted behavior.
- `gates/compute/*.go` — confirmed zero `NewTool(` calls exist in that unit's gate tests at all, so
  there is nothing there to rot either.
- `services/codeagent/tools.go` — read the five tools' own args structs (`readArgs`, `searchArgs`,
  `editArgs`/`EditOp`, `runCheckArgs`) to derive the frozen per-tool schema table verbatim from the real
  argument fields, not invented.
- `gates/L3.9/g_l39_c4_tools_test.go`'s `toolFixture` — reused its exact shape (a real
  `Workspace`+`Mirror`+`ChangeSet`, `codeagent.RegisterTools` with a no-op `sandbox.Runner` stub) for
  this round's own fixture, since `gates/code` needed the real five-tool set too and that file is not
  importable cross-package (different test package, unexported helpers).

## 3. What I wrote

- **`gates/code/CONTRACT.md`** — new section `### D-17` (the three-part frozen property, restated from
  `D-C9`'s ruling text) and `### G-CODEat / G-CODEau / G-CODEav`, plus a "What these gates cannot see"
  subsection and a Change-log row. Pins two new, additive entry points on `agent.ToolRegistry`
  (`RegisterWithSchema`, `Schema`) — chosen specifically so `NewTool`/`Register`/`Names`/`Lookup`/
  `Invoke` (`gates/L3/CONTRACT.md`'s frozen signatures) stay untouched, per `D-C9`'s own words that "the
  registry carries the schema as data." Named, not silently resolved: `D-C8`'s own ruling text already
  wrote "D-17" for ITS restated docs/07 row, written before this round; since `D-C9` precedes `D-C8` in
  this tree's binding order, this section claims `D-17` as the next number actually landed in this file,
  and `D-C8`'s own section becomes `D-18` when it is gated next — the exact `D-C6`/`D-15` collision
  `docs/07-APP-API.md` already named and declined to treat as blocking.
- **`gates/code/g_code_at_au_av_test.go`** (new file, `//go:build gate`, package `code`, no `livegate`
  — logic-only, the same deliberate exception D-14/D-15/D-16 already established): three tests.
  `TestGCodeat_ToolsCarryRealSchemasMatchingTheFrozenTable` drives `NewOllamaCodeProvider` against a
  fake `/chat/completions` responder (reusing `apCapture`/`codeApAqProvider` from
  `g_code_ap_aq_test.go`) with the REAL five-tool registry, and checks `tools[].function.parameters`
  against the frozen table. `TestGCodeau_ToolHandlerErrorBecomesATurnNotADeath` drives a REAL
  `agent.Loop` over a scripted `agent.Model` that calls the real `read` tool with `{}`, then a real
  path, asserting the first error reaches the model as a `role:"tool"` message and the loop reaches the
  second call. `TestGCodeav_EmptyOrWhitespacePathIsRefusedNeverResolvesToRoot` invokes the real `read`
  tool directly with an empty and a whitespace-only path and asserts the failure names `"path required"`
  rather than a downstream `os.ReadFile` error.

## 4. Verified RED, verified no rot

```
CGO_ENABLED=1 go test -tags gate -count=1 -run \
  'TestGCodeat_ToolsCarryRealSchemasMatchingTheFrozenTable$|TestGCodeau_ToolHandlerErrorBecomesATurnNotADeath$|TestGCodeav_EmptyOrWhitespacePathIsRefusedNeverResolvesToRoot$' \
  -v ./gates/code/...

--- FAIL: TestGCodeat_ToolsCarryRealSchemasMatchingTheFrozenTable
    tool "edit" parameters.properties keys are [], want exactly [ops]
--- FAIL: TestGCodeau_ToolHandlerErrorBecomesATurnNotADeath
    loop.Run returned an error instead of completing: agent: tool "read": codeagent: read: read
    .../002: is a directory
--- FAIL: TestGCodeav_EmptyOrWhitespacePathIsRefusedNeverResolvesToRoot/empty
--- FAIL: TestGCodeav_EmptyOrWhitespacePathIsRefusedNeverResolvesToRoot/whitespace
FAIL
```

All three RED for exactly the reasons `D-C9`'s own ruling names — no compile failure (every call these
tests make already exists today; only the fields/behavior are wrong), the same non-compile-failure
starting-RED shape `G-CODEan`/`G-CODEao` already established.

No rot: `CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/code/...` (the full non-`livegate` suite)
— 8 pre-existing subtests PASS unchanged, exactly the 3 new ones FAIL as above.

```
gofmt -l gates/code/g_code_at_au_av_test.go       -> clean
CGO_ENABLED=1 go vet -tags gate ./gates/code/...  -> clean
CGO_ENABLED=1 go build ./...                       -> clean
sh scripts/citations.sh --check                    -> violations=0
sh scripts/lineage.sh --check                       -> violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/  -> ok
```

No mutants written this round — nothing built yet to mutate (the same reasoning every first-round
amendment in this CONTRACT uses). Acceptance-round work once the builder lands `D-17`'s three product
changes.

## 5. A design call I made, named rather than hidden

`D-C9` item 2 ("tool errors are turns") is a change to `services/agent/loop.go`'s `Run` — a file
`cmd/scd/compute.go` also drives. The ruling's own text says "the loop" generically and names
`maxSteps` as the existing bound, which only makes sense read against `agent.Loop` (the same type
`D-16`'s own `G-CODEaq` already drives for Code) — there is no separate Code-only loop type anywhere in
this codebase, Compute uses the identical `agent.NewLoop`. I confirmed before pinning this as the fix
location that no existing `gates/L3/l31` or `gates/compute` test asserts the OLD fatal behavior (§2
above), so this is a strict widening with nothing to rot. Flagging this explicitly because "D-C9
precedes D-C8" and "D-C9 is Code-specific" could read as implying the fix must live inside this tree's
own additive files only — it does not, by the ruling's own words, and I own that reading rather than
inventing a parallel Code-only loop to avoid touching a shared file.

## 6. The builder's and prior rounds' work — nothing to name here

No HOLES were open from `REPORT-CODE-b62.md` naming the reviewer; r63's `24CODE-P43`/`D-C8` work is
unrelated to this round. Nothing in this round found the builder or a prior round wrong about anything.

## 7. My own errors, named

One caught before commit: the Change-log row I appended first misnamed the test function
(`TestGCodeat_ToolsCarriesRealSchemasMatchingTheFrozenTable` instead of the file's actual
`TestGCodeat_ToolsCarryRealSchemasMatchingTheFrozenTable`) — fixed before this report, verified the
corrected command string actually runs and produces the quoted output (§4), not assumed.

## 8. Next actionable work

- **The builder:** land `D-17`'s three product changes — `agent.ToolRegistry.RegisterWithSchema`/
  `Schema` (additive), `codeagent.RegisterTools` wiring the five real schemas, `inference.
  NewOllamaCodeProvider` reading them back and refusing an unschemed tool; `agent.Loop.Run`'s
  tool-error branch widened to a turn; `confine`'s empty/whitespace-ref refusal. `G-CODEat`/
  `G-CODEau`/`G-CODEav` above are the acceptance target.
- **The reviewer (next round):** the mutant pass for `G-CODEat`/`G-CODEau`/`G-CODEav` once built
  (placeholder-schema and drop-required mutants for `G-CODEat`; handler-error-fatal mutant for
  `G-CODEau`; restore-empty-to-root mutant for `G-CODEav`) — then `D-C8`'s own gates
  (`G-CODEar`/`G-CODEas`), which come after `D-C9` per the ruling.
- **The prover:** falsify once built.
- **The operator's hand:** the full `gates/code` sweep (now including r62's and this round's mutants
  once they exist), `Q-CODE-EVAL` run-2, and the D-C7 clause-6 / D-C9 clause-5 LIVE session — none
  mine to start, and both explicitly wait on this ruling landing first.
