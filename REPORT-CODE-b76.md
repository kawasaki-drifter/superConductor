# REPORT-CODE-b76

## Unit

D-24 (`24CODE-P58`, HIGH), `gates/code/CONTRACT.md`'s same-named section, items 1+2 of the finding's
three-item fix shape, gated this round (r79) as `G-CODEbe`/`G-CODEbf`.

## What I built

**`services/codeagent/tools.go`:**
- `toolSchema["run_check"]`'s `script` property now carries a `description` ("a mirror-relative PATH
  to the file the check runs against -- not inline source code, not an absolute path", plus a literal
  worked example) and `script` joins `required` alongside `check_id`.
- `RegisterTools`'s `run_check` registration description now names all three check ids
  (`python.syntax`/`python.unittest`/`python.run`), states `script` is a mirror-relative path (not
  source), and carries the same literal `{"check_id": ..., "script": ...}` worked example — this is
  the string `Description()` returns, which `services/inference/ollama_code.go`'s `codeTool` wiring
  renders verbatim into the wire's `function.description` (confirmed by reading that file, not
  assumed).

**`services/codeagent/check.go`:**
- `RunCheck` now `os.Stat()`s the confined `scriptPath` immediately after `confine()` and BEFORE
  `wrapperFor`/`runner.Run` are ever called. A miss returns an error naming the requested `scriptRel`
  value and listing the mirror's current files (via a new `mirrorFiles` helper — the same
  `filepath.WalkDir` relative-path walk `listHandler` in `tools.go` already performs, duplicated here
  rather than shared so this package-internal error path carries no dependency on the agent-facing
  handler layer).

## Gates

```
$ CGO_ENABLED=1 go test -tags gate -count=1 -run 'TestGCodebe_RunCheckDescriptionNamesChecksAndScriptIsAPath|TestGCodebf_MissingScriptRefusedPreJailListsMirrorFiles' -v ./gates/code/...
--- PASS: TestGCodebe_RunCheckDescriptionNamesChecksAndScriptIsAPath
--- PASS: TestGCodebf_MissingScriptRefusedPreJailListsMirrorFiles
PASS
ok  	superconductor/gates/code	0.388s
```

Both gates G-CODEbe/G-CODEbf are GREEN against this build.

```
$ gofmt -l services/codeagent/ gates/code/
$ go vet -tags gate ./gates/code/... ./services/codeagent/...
$ CGO_ENABLED=1 go build ./...
```
All three clean, no output.

## A regression this surfaces — NOT routed around, named precisely

```
$ CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/code/... 2>&1 | grep -E '^(--- FAIL|FAIL|ok)'
--- FAIL: TestGCodeat_ToolsCarryRealSchemasMatchingTheFrozenTable (0.00s)
FAIL
FAIL	superconductor/gates/code	4.995s
```

This is the **only** failure in the full `gates/code` package run (confirmed by grepping the whole
`-v` output for `FAIL`/`PASS` — every other test, including `G-CODEau`/`av`/`aw`/`ax`/`ay`/`az`/`ba`
through `bd`, stays green).

**The cause is a direct, unavoidable conflict between two reviewer-authored gates reading the same
wire field.** `G-CODEat` (r64, `D-C9`/`24CODE-P47`) freezes a table of each tool's exact
`parameters.required` array; for `run_check` it is pinned to **exactly** `[check_id]` — not "at
least", exactly, via a sorted-slice equality check (`g_code_at_au_av_test.go:198-203`). This round's
own `CONTRACT.md` Property 1 text for D-24 (`gates/code/CONTRACT.md:2799-2803`), written in r79,
reads: *"`script` must be in the schema's own `required` array (today: absent from `required`; every
one of the three checks needs it, so there is no case where it is optional)"* — and `G-CODEbe`'s own
test (`g_code_be_bf_test.go:168-179`) checks exactly that, on the same JSON `tools[].function.
parameters.required` array `G-CODEat` reads. Both tests inspect the identical wire field with
mutually exclusive demands (`== [check_id]` vs. `contains "script"`); no `toolSchema["run_check"]`
value can satisfy both at once. I verified this is the sole point of conflict — nothing else in
`G-CODEat`'s frozen table (`properties` keys, or the other three tools' `required` arrays) is touched
by this amendment.

I did not edit `gates/code/g_code_at_au_av_test.go` (gates/ is reviewer-owned, full stop) and did not
weaken `G-CODEbe` to avoid tripping it — Property 1's `required` ask is unambiguous and is exactly
what the finding's own measured trace needed (`script` absent from `required` is how `edit`-style
confusion-without-correction happened for `run_check` in the first place). I built to the newest,
explicit, reviewer-authored contract text. The frozen table this contradicts predates this amendment
by 15 rounds and was never reconciled with it — the same "stale anchor after a later widening" shape
the reviewer has repaired by hand before (r78's `g-codebb` anchor widening after D-22; the CONTRACT
text for D-24 itself cites "`G-CODEba`'s own second-measurement widening established for `edit`" as
precedent for exactly this kind of after-the-fact required-field widening).

**Recommend:** widen `G-CODEat`'s frozen table entry for `run_check` from `required: {"check_id"}` to
`required: {"check_id", "script"}` (the only change — `properties` stays `{"check_id", "script"}`
unchanged) to reconcile it with D-24 Property 1, which this round already froze as the intended
behavior. I am not the one who rules on this; routing it back rather than touching the gate myself.

## Required post-commit checks (run before committing)

```
$ sh scripts/citations.sh --check        → CENSUS: cited=456 resolving=451 declared=0 violations=0
$ sh scripts/lineage.sh --check          → LINEAGE: files=453 json-bindings=9 violations=0
$ CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   → ok
```
All three green. I did not run `sh scripts/mutants.sh --verify-applies gates/code` — per the ADDENDUM
this is reviewer's acceptance-phase work, not builder's, and running it against gates/ with my own
uncommitted edits sitting in `services/` risked nothing (it only touches `gates/`), but it is not my
step to run.

## Commit

Only `services/codeagent/tools.go` and `services/codeagent/check.go` staged (by name).

## HOLES

- **`gates/L3.9/mutants/m-c4-sixth-tool.sh` anchors the OLD `run_check` registration line verbatim**
  (`grep -c` on the exact old description string `"run a closed-enum check (e.g. python.run) inside
  the jail"`). Changing that line's description text for G-CODEbe rots this anchor. The mutant script
  fails LOUDLY and names itself ("it has ROTTED against the source it targets; re-author it") rather
  than silently misapplying or silently passing — I did not touch it (gates/L3.9 is reviewer-owned,
  same as gates/code), but it needs re-anchoring to the new description string the next time anyone
  runs `--apply gates/L3.9/mutants/m-c4-sixth-tool.sh` or a tree-wide `--verify-applies`. I checked
  `gates/L3.9/mutants/m-c5-no-spotlight.sh` and every other `run_check`-referencing mutant under
  `gates/code/mutants/` for the same exact-string-anchor risk — none of the others anchor on
  `toolSchema["run_check"]` or the description text, only on unrelated lines (`Loop.Run` wiring,
  `wrapCodeToolsForCheckID`, etc.), so this is the only one affected. `gates/L3.9`'s and `gates/L5.8`'s
  own `go test -tags gate` suites (the actual acceptance tests, not the mutant scripts) stay green —
  confirmed by running both packages directly.
- **The `G-CODEat` conflict above** — the main item. D-24's items 1+2 cannot both be called fully
  GREEN (in the "every existing gate in the package is green" sense) until this is reconciled, even
  though the two new gates this round targets are themselves both green and the regression is
  isolated to exactly one pre-existing test.
- **Item 2 of the original finding (sandbox stderr surfaced to the model) stays ungated and unbuilt**,
  per r79's own disposition — parked as `D-C14`, not mine to build until ruled.
- `mirrorFiles`'s error message lists files in `filepath.WalkDir`'s own traversal order (lexical per
  directory, depth-first) — not sorted, not filtered for size. For a mirror with very many files this
  could be a long error string; the CONTRACT text asks for "enumerates the mirror's own current file
  paths" with no cap named, so I did not add one. Flagging as a judgment call, not a gap I could
  exercise with today's gate (the fixture seeds exactly one file).
