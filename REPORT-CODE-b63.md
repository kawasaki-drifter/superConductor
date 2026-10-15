# REPORT-CODE-b63 — build `D-17` (`D-C9`, `24CODE-P47`, HIGH): real per-tool schemas, tool errors as turns, `confine("")` refused

**Tree:** `surface/code`. **Phase:** builder, round 63. **Starting point:** `1489fd679` (REVIEWER r64:
gate `D-C9` — `G-CODEat`/`G-CODEau`/`G-CODEav`, `gates/code/CONTRACT.md` §D-17).

## 1. What I built

Per `REVIEW-CODE-r64.md` §8 ("Next actionable work — the builder"), landed `D-17`'s three product
changes verbatim against the frozen CONTRACT text, additive wherever the CONTRACT said additive:

1. **Real per-tool schemas** (`services/agent/registry.go`): added `ToolSchema` (`= json.RawMessage`),
   `ToolRegistry.RegisterWithSchema(t Tool, schema ToolSchema) error` (same duplicate-name/nil-handler
   refusals as `Register`, plus a non-empty/well-formed-JSON refusal for `schema`), and
   `ToolRegistry.Schema(name string) (ToolSchema, bool)`. `NewTool`/`Register`/`Names`/`Lookup`/`Invoke`
   (`gates/L3/CONTRACT.md`'s frozen signatures) are untouched — confirmed by a clean
   `go test -tags gate ./gates/L3/...` run, no edits to that directory.
   `services/codeagent/tools.go`'s `RegisterTools` now calls `RegisterWithSchema` for all five tools
   with the exact schema strings the CONTRACT's frozen table names (`toolSchema` map, one literal per
   tool, derived from each handler's own args struct — `readArgs`, `searchArgs`, `editArgs`,
   `runCheckArgs` — not invented).
   `services/inference/ollama_code.go`'s `NewOllamaCodeProvider` now reads `tools.Schema(name)` for
   every registered name and sets `codeToolFunction.Parameters` (now typed `agent.ToolSchema`, sent
   verbatim) to the real schema — and REFUSES CONSTRUCTION if any registered name reports `ok==false`,
   per the CONTRACT's own explicit instruction (§5 below is the cost of this).
2. **Tool errors are turns, not deaths** (`services/agent/loop.go`): `Run`'s tool-dispatch branch no
   longer returns early on a registry `Invoke` error. It marshals `{"error": err.Error()}` and appends
   it as the `ToolReply` message, then continues the step loop exactly as the success path already did.
   `maxSteps` still bounds it (unchanged). This is a shared file (`cmd/scd/compute.go` also drives
   `agent.Loop`); confirmed before and after that no `gates/L3/l31` or `gates/compute` test asserts the
   old fatal behavior (`go test -tags gate ./gates/L3/... ./gates/compute/...` — all green, unchanged).
3. **`confine` refuses empty/whitespace** (`services/codeagent/codeagent.go`): a `strings.TrimSpace(ref)
   == ""` guard at the top of `confine`, returning `"codeagent: path required"`, before the
   `filepath.Join`/`Rel` logic that previously let an empty ref resolve to the root itself. `confine` is
   the one shared helper every caller in the package uses (`tools.go`, `changeset.go`, `check.go`,
   `workspace.go`, `mirror.go`) — checked each call site (§2 of `REVIEW-CODE-r64.md` already confirmed
   none relies on empty-ref-means-root; I re-confirmed by reading all nine call sites before writing
   this guard, listed via `grep -n "confine(" services/codeagent/*.go`).

## 2. Gates, verified

```
CGO_ENABLED=1 go test -tags gate -count=1 -v \
  -run 'TestGCodeat_ToolsCarryRealSchemasMatchingTheFrozenTable$|TestGCodeau_ToolHandlerErrorBecomesATurnNotADeath$|TestGCodeav_EmptyOrWhitespacePathIsRefusedNeverResolvesToRoot$' \
  ./gates/code/...
--- PASS: TestGCodeat_ToolsCarryRealSchemasMatchingTheFrozenTable
--- PASS: TestGCodeau_ToolHandlerErrorBecomesATurnNotADeath
--- PASS: TestGCodeav_EmptyOrWhitespacePathIsRefusedNeverResolvesToRoot (both subtests)
```

`G-CODEat`/`G-CODEau`/`G-CODEav` — GREEN. These three are this round's acceptance target; see §3 for
the rest of the suite.

## 3. A regression I found, named precisely rather than routed around — `G-CODEap`/`G-CODEaq` now FAIL

`go test -tags gate -count=1 -v ./gates/code/...` (the full non-`livegate` suite) shows **8 of 10
pre-existing subtests still PASS, the 3 new ones PASS, and 2 previously-ACCEPTED tests now FAIL**:

```
--- FAIL: TestGCodeap_TurnCarriesNativeToolsAndNoResponseFormat
    NewOllamaCodeProvider: inference: tool "edit" is registered with no schema (via plain
    agent.Register, not RegisterWithSchema) — a Code-bound Turn refuses construction rather than
    silently re-ship a placeholder parameters object (D-17, 24CODE-P47)
--- FAIL: TestGCodeaq_ToolCallsRoundTripThroughTheRealLoop
    NewOllamaCodeProvider: inference: tool "probe_tool" is registered with no schema ...
```

**This is not a bug in my implementation — it is `D-17` clause 1 doing EXACTLY what
`gates/code/CONTRACT.md` names in capitals**: *"`inference.NewOllamaCodeProvider` ... REFUSES
CONSTRUCTION if any registered tool reports `ok==false`"*. `G-CODEap`/`G-CODEaq` (`D-16`, accepted at
`REVIEW-CODE-r62.md`, mutants recorded, DONE) build their own fixture registries with
`noopTool()` + plain `reg.Register(...)` (`gates/code/g_code_ap_aq_test.go` lines ~103–108 and
~190–193) — no schema recorded for either tool, so `Schema(name)` now correctly reports `ok==false` for
them, and construction refuses exactly as specified.

Checked this is NOT a production-path problem: `grep -rln "NewOllamaCodeProvider\|RegisterTools("
cmd services` shows the only two production call sites (`cmd/scd/code.go:1013`, `:1625`) both go through
`codeagent.RegisterTools`, which this round's edit (§1.1) already converted to `RegisterWithSchema`
throughout — a real Code session never hits this refusal. The refusal is UNREACHABLE from production and
reachable only from a gate fixture that predates `D-17` and was never updated for it.

Checked whether `REVIEW-CODE-r64.md` already accounted for this: §2 of that report lists the rot checks
it ran — `gates/L3/l31`, `gates/compute` — but **does not mention `gates/code`'s own sibling file
`g_code_ap_aq_test.go`**, which is in the SAME package and the only other caller of
`NewOllamaCodeProvider` in the tree. That is the gap this regression came through.

**I implemented the CONTRACT's literal, capitalized instruction rather than quietly weakening it to a
fallback** (e.g. "use the placeholder schema when none is recorded"), because: (a) the refusal is an
explicitly named, reasoned design decision in frozen prose ("the same 'narrow, not absent' door the
nil/empty-registry refusals already use"), not an incidental phrasing I'm free to read around; (b) no
gate in this round's three (`G-CODEat`/`au`/`av`) tests the refusal either way, so I could not verify a
softer reading against anything frozen; (c) this file's own established practice (`REVIEW-CODE-r64.md`
§5, and `D-14`/`D-15`/`D-16` before it) is to name a design tension explicitly rather than resolve it
unilaterally in either direction. Per the builder's own rule ("Never fix a reviewer bug yourself —
diagnose it precisely and hand it back"), I did not edit `gates/code/g_code_ap_aq_test.go` myself
(`gates/` is reviewer-owned in its entirety) to add a schema to its fixtures, even though the fix is
mechanical and narrow.

**Recommended fix, for the reviewer:** in `gates/code/g_code_ap_aq_test.go`, change the two
`reg.Register(noopTool(t, name, ...))` / `reg.Register(tool)` call sites to
`reg.RegisterWithSchema(noopTool(...), agent.ToolSchema(`{"type":"object","properties":{},"required":[]}`))`
(or any well-formed placeholder) — neither `G-CODEap` nor `G-CODEaq` inspects the `parameters` field at
all, so this is a pure fixture fix with zero risk to either gate's own asserted property.

## 4. Full verification this round

```
CGO_ENABLED=1 go build ./...                                                   -> clean
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/code/...                  -> 11 PASS, 2 FAIL (§3)
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L3/... ./gates/compute/... \
  ./gates/L3.9/...                                                             -> all ok, unchanged (no rot)
gofmt -l services/agent/registry.go services/agent/loop.go \
  services/codeagent/codeagent.go services/codeagent/tools.go \
  services/inference/ollama_code.go                                           -> clean
CGO_ENABLED=1 go vet -tags gate ./...                                          -> clean
sh scripts/citations.sh --check                                                -> violations=0
sh scripts/lineage.sh --check                                                  -> violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/             -> ok
just tripwire (foreground, to completion)                                     -> deterministic subset GREEN
  (seal-fails-closed EPHEMERAL twins: UNREACHABLE-THIS-ROUND, screen locked — documented, expected,
  not a regression, same as every prior round's note)
```

No mutants written or touched this round — `gates/code/mutants/` is reviewer-only, and the three new
gates' mutant pass is the reviewer's next step per `REVIEW-CODE-r64.md` §8.

## 5. HOLES

- **`G-CODEap`/`G-CODEaq` are RED, not from rot in my product code but from `D-17`'s own refusal clause
  meeting their pre-`D-17` fixtures.** §3 above is the full argument and the one-line fix. This needs
  reviewer action before `gates/code` as a whole reads GREEN again — flagging it loudly rather than
  leaving it implicit in a test run's tail, since the methodology treats an unexplained red subtest as
  the most expensive kind of silence.
- Nothing else new. No HOLES were open from `REVIEW-CODE-r64.md` naming the builder beyond the three
  product changes above.

## 6. Next actionable work

- **The reviewer:** (1) fix `gates/code/g_code_ap_aq_test.go`'s two fixtures per §3's recommendation,
  re-verify `G-CODEap`/`G-CODEaq` green; (2) the mutant pass for `G-CODEat`/`G-CODEau`/`G-CODEav`
  (placeholder-schema and drop-required mutants for `G-CODEat`; handler-error-fatal mutant for
  `G-CODEau`; restore-empty-to-root mutant for `G-CODEav`), per `REVIEW-CODE-r64.md` §8; (3) `D-C8`'s own
  gates (`G-CODEar`/`G-CODEas`), which come after `D-C9` per the ruling.
- **The prover:** falsify `D-17` once the reviewer's mutant pass lands.
- **The operator's hand:** the full `gates/code` sweep, `Q-CODE-EVAL` run-2, the D-C7 clause-6 / D-C9
  clause-5 LIVE session — unchanged, still waiting on this ruling's full acceptance.
