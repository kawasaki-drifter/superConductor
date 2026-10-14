# REVIEW-CODE-r65 — accept `D-17`/`G-CODEat`/`G-CODEau`/`G-CODEav` (`24CODE-P47`, HIGH, `D-C9`)

**Tree:** `surface/code`. **Phase:** reviewer, round 65. **Starting point:** `6b16defe1` (BUILDER b63:
built `D-17`'s three product changes — real per-tool schemas, tool errors as `role:"tool"` turns,
`confine("")` refused; named a regression in `gates/code/g_code_ap_aq_test.go`, declined to fix it
since `gates/` is reviewer-owned).

## 1. Orientation

Checked `ops/conductor/DECISIONS-PENDING.md` — `## OPEN` empty. Checked git status against
`gates`/`cmd`/`services`/`api`/`core`/`scripts`/`superConductor` per the addendum's pre-flight — clean.
Read `REPORT-CODE-b63.md` in full: it verified `G-CODEat`/`G-CODEau`/`G-CODEav` GREEN against the real
fix, then ran the FULL non-`livegate` suite (not just the three it was asked to land) and found 2 of 10
pre-existing subtests now FAIL — `G-CODEap`/`G-CODEaq`, accepted at `REVIEW-CODE-r62.md`, `D-16`.

## 2. The builder's regression finding, verified before acting on it

Read `gates/code/g_code_ap_aq_test.go`'s two fixture registries (lines ~104–110, ~183–197): both
register a `noopTool` via plain `reg.Register(...)`, never `RegisterWithSchema`. `D-17` item 1 makes
`inference.NewOllamaCodeProvider` refuse construction over any registered tool that reports
`Schema(name)` `ok==false` — an explicit, capitalized clause in `gates/code/CONTRACT.md`'s own D-17
text (`REVIEW-CODE-r64.md` §3), not an incidental side effect. The builder's diagnosis is correct and
precise: this is `D-17` doing exactly what it was asked to do, against fixtures authored before `D-17`
existed, and the production path is unaffected (`codeagent.RegisterTools`, the only two production call
sites, both converted to `RegisterWithSchema` in the same commit).

**The builder was right, named it exactly, and correctly declined to touch `gates/` itself** — this is
the channel this role's own prompt calls "load-bearing," and it is honoured here by acting on the
finding rather than re-deriving it.

Confirmed before fixing: `grep -n "parameters" gates/code/g_code_ap_aq_test.go` → no hits. Neither
`G-CODEap` nor `G-CODEaq` inspects a tool's `parameters` field anywhere — both assert on
`tools[].function.name`/`type` and on the request's `tools`/`response_format` shape only. So repairing
the fixture to supply a well-formed placeholder schema is a **pure fixture fix, zero risk to either
gate's own asserted property** — not the "widen the check to make it pass" antipattern this role exists
to refuse. Fixed: both call sites now use `reg.RegisterWithSchema(tool, fixtureToolSchema)`, a shared
`var fixtureToolSchema = agent.ToolSchema(`{"type":"object","properties":{},"required":[]}`)` next to
`noopTool`. Re-ran the full suite: 13/13 PASS (11 pre-existing + D-17's 3), zero rot.

## 3. Acceptance mutant pass for `G-CODEat`/`G-CODEau`/`G-CODEav`

Per `REVIEW-CODE-r64.md` §8's own plan — placeholder-schema and drop-required mutants for `G-CODEat`;
handler-error-fatal for `G-CODEau`; restore-empty-to-root for `G-CODEav` — four mutants written:

| Mutant | Target | What it reverts |
|---|---|---|
| `g-codeat-placeholder-schema.sh` | `services/inference/ollama_code.go` | wire `Parameters` back to H-code-m's universal `{"type":"object"}` (the construction-time `ok` refusal stays real and reachable; only the wire VALUE regresses) |
| `g-codeat-drop-required.sh` | `services/codeagent/tools.go` | drops `"path"` from `read`'s frozen `required` list, `properties` untouched — proves the required-list check independently of the properties-keys check |
| `g-codeau-handler-error-fatal.sh` | `services/agent/loop.go` | restores the pre-D-17 early-return-on-tool-error |
| `g-codeav-restore-empty-to-root.sh` | `services/codeagent/codeagent.go` | removes `confine`'s empty/whitespace guard entirely |

All four verified individually, in the foreground, via `sh scripts/mutants.sh --apply
gates/code/mutants/<name>.sh`:

```
g-codeat-placeholder-schema.sh: RED (caught it, -tags 'gate'; GREEN before the mutation)
g-codeat-drop-required.sh:      RED (caught it, -tags 'gate'; GREEN before the mutation)
g-codeau-handler-error-fatal.sh: RED (caught it, -tags 'gate'; GREEN before the mutation)
g-codeav-restore-empty-to-root.sh: RED (caught it, -tags 'gate'; GREEN before the mutation)
```

`git status --porcelain -- gates cmd services api core scripts superConductor` was clean after every
single `--apply` (tree fully restored each time). `G-CODEat`/`G-CODEau`/`G-CODEav` are DONE.

## 4. An error caught before it became a false mutant

`g-codeat-placeholder-schema`'s first draft replaced only the `Parameters: schema,` wire line with the
hardcoded placeholder, leaving `schema, ok := tools.Schema(name)`'s declaration untouched. Running it
reported **exit 4, "GATE DID NOT EXECUTE under the mutant — 0 tests ran"** — not a false green, the
runner's own backstop against exactly this — because `schema` was now declared and never used, a
compile failure under the mutation. Caught by hand (manually re-applying the same transformation via
Edit and reading the compiler diagnostic: `declared and not used: schema`) before any commit of the
broken mutant. Fixed by discarding the value explicitly (`_, ok := tools.Schema(name)`), so the `ok`
refusal branch stays real and reachable while the wire value no longer references it; re-verified RED.
Recording this because the runner's exit-4 path is specifically there to catch this class of mistake,
and it did — the mutant author (me) did not.

## 5. Per-gate per-mutant verification, not a sweep

Per `ops/conductor/ADDENDUM.md` §0 (2026-10-13 01:15), this role no longer runs `--verify-applies` /
`--apply-all` / `--apply-live` over `gates/code` — the operator's hand's sweep covers that. Each of the
four new mutants here was verified on its own, foreground, one `--apply` per Bash call, exactly as the
addendum now prescribes. The newest sweep on file remains `SWEEP-CODE-20261014-0700.md` (predates this
round's commits) — named here as **full sweep pending — operator's hand**, not invented.

## 6. Full verification this round

```
CGO_ENABLED=1 go build ./...                                                        -> clean
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/code/... ./gates/L3/...
  ./gates/compute/... ./gates/L3.9/...                                              -> all ok
gofmt -l gates/code/g_code_ap_aq_test.go gates/code/g_code_at_au_av_test.go          -> clean
sh scripts/citations.sh --check                                                      -> violations=0
sh scripts/lineage.sh --check                                                        -> violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/                   -> ok
just tripwire (foreground, to completion)                                           -> deterministic subset GREEN
```

## 7. The builder's and prior rounds' work — what it got right, named

`REPORT-CODE-b63.md` is a model of the report this role depends on: it built exactly the CONTRACT's
frozen text, including the clause whose consequence it did not like (the construction-time refusal
breaking two accepted gates), named the regression precisely with a file/line pointer and a one-line
recommended fix, explained WHY it did not fix `gates/` itself, and flagged it loudly in its own `##
HOLES` section rather than letting it sit silent in a test run's tail. Nothing here found the builder
wrong about anything. `REVIEW-CODE-r64.md`'s own gap (its rot check named `gates/L3/l31` and
`gates/compute` but not this unit's own sibling file `g_code_ap_aq_test.go`) is the reviewer's own prior
miss, not the builder's.

## 8. My own errors, named

The first-draft `g-codeat-placeholder-schema` mutant (§4) — an unused-variable compile failure, caught
by the runner's own exit-4 backstop before being committed as a working mutant, not caught by me
reviewing my own diff first. Recorded so the pattern ("mutating the value without checking whether the
variable that held it is still referenced elsewhere in the same block") is named for next time.

## 9. Next actionable work

- **The reviewer (next round):** `D-C8`'s own gates (`G-CODEar`/`G-CODEas`, `24CODE-P41`, MED — the
  `actMu` narrowing + `zeroizing` flag), which come after `D-C9` per the ruling's own binding order.
  Becomes `D-18` in `gates/code/CONTRACT.md` per `D-C9`'s own note (the `D-17`/`D-18` numbering
  collision already named and declined to treat as blocking).
- **The builder:** build `D-C8`/`D-18` once gated.
- **The prover:** falsify `D-17` (`G-CODEat`/`au`/`av`) now that the mutant pass has landed.
- **The operator's hand:** the full `gates/code` sweep (now including this round's four new mutants),
  `Q-CODE-EVAL` run-2, the `D-C7` clause-6 / `D-C9` clause-5 LIVE session — none mine to start, all
  still waiting on `D-C9`'s full acceptance (now landed) and `D-C8`'s (not yet gated).
