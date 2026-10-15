# REPORT-CODE-b22 — greens `G-CODEt`/`G-CODEu` (`24CODE-P14`, `24CODE-P3` item 6), per `24CODE-P15`

**Tree:** `surface/code`. **Phase:** builder, round 22. **Starting point:** `6bb25c061` (r24) at
`HEAD`, dirty only with the auto-accreted `ops/conductor/DIGEST-20261012.md`.

## 1. What I built

`REVIEW-CODE-r24.md` froze `D-4` (the `readWorkspaceFile` seam + its gate-build read-pause lever) and
`D-5` (`refs[]`/`checks[].check_id` carrying real values) and gated both RED. Both required product
code; this round builds both, per `24CODE-P15`'s own "builder builds both" framing.

**`D-4` / `G-CODEt`** (`cmd/scd/code.go`, `code_prod.go`, `code_gate.go`):

- `codeEngine` gains `readWorkspaceFile func(string) ([]byte, error)`. `apply`'s capture-after-write
  read and `revert`'s staleness read now call `e.readWorkspaceFile` instead of `os.ReadFile` directly
  (`readFile`'s own `GET /v1/code/file` workspace-side read is untouched, per the CONTRACT's own
  carve-out). `code_prod.go` sets the field to plain `os.ReadFile` — behavior-identical to before.
  `code_gate.go` adds `codeGateReadWorkspaceFile(runDir)`: while `<run-dir>/code-gate-read-arm` exists,
  a call writes `code-gate-read-paused`, waits (bounded 10s) for `code-gate-read-resume`, then reads;
  with no arm sentinel, plain `os.ReadFile`.
- `revert` re-checks `e.session == session` (the snapshot it captured at entry) immediately after the
  staleness-check loop — the same read that may have paused — and refuses (no write, an error/422)
  if the session was superseded while it waited. This is the simpler of `G-CODEt`'s two named-acceptable
  fix shapes (branch (a): the superseding `openWorkspace` is never blocked, so it always wins the race
  within the gate's 3s bound; branch (b), making a supersession WAIT for the in-flight revert, was not
  needed to pass and was not built — the CONTRACT states either is correct).

**`D-5` / `G-CODEu`** (`cmd/scd/code.go`, `code_gate.go`):

- `ToolEvent` (`services/codeagent/tools.go`) is frozen by `gates/L3.9` C4 at `{tool,path,outcome}` —
  no content, no check_id. Rather than add a field to a frozen, already-accepted package type, I added
  two pieces of composition entirely inside `cmd/scd/code.go` (code touches neither
  `services/agent` nor `services/codeagent`):
  - `readRefFromMirror` — on a completed `read` ToolEvent (`outcome:"ok"`), independently re-reads the
    SAME mirror-confined bytes through the existing `readMirrorFile` helper (already used by the file
    pane) and computes `{path, line_start:1, line_end:<lines>, digest:<sha256>}`. `appendCodeRef`
    applies D-5's dedup-on-`(path,line_start,line_end)` + 64-cap rule (not exercised by `G-CODEu`'s
    one-read fixture, built anyway per "own the contract, not just the assertion").
  - `wrapCodeToolsForCheckID` — builds an OUTER `*agent.ToolRegistry` whose `run_check` entry parses
    `{check_id}` from the model's own args and stashes it into a `lastCheckID` variable BEFORE
    delegating to the real (inner) handler; every other tool passes straight through. `streamTask`'s
    `emit` reads `lastCheckID` when it sees the `run_check` ToolEvent, so `checks[].check_id` carries
    the id actually requested instead of the hardcoded `""`.
- `code_gate.go`'s fixture model gains the `CODE_GATE_REFS` script (D-5, matched on `transcript[0]`'s
  trailing text, same convention as `codePauseMarker`): turn 1 `read a.py`, turn 2
  `run_check python.syntax a.py`, turn 3 Final `CODE_GATE_REFS_DONE`.

## 2. Verified green

```
CGO_ENABLED=1 go build ./...                                                clean
CGO_ENABLED=1 go vet -tags "gate livegate" ./gates/code/...                 clean
CGO_ENABLED=1 go test -tags "gate livegate" -run 'TestCode$' -v ./gates/code/...
  31/31 subtests PASS, including the two new ones:
    GCODEt_revert_never_writes_after_its_session_is_superseded   PASS (0.22s)
    GCODEu_refs_and_check_id_carry_real_values                   PASS (0.07s)
  (G-CODEq's own sweep this run: 21/24 trials usable, 0 corruptions — unaffected, no rot)
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L3.9/...                  ok
sh scripts/citations.sh --check                                            violations=0 (cited=412 resolving=407)
sh scripts/lineage.sh --check                                               violations=0 (files=420, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/          ok
just tripwire (foreground, to completion)                                  deterministic subset GREEN
```

Note on the test harness: `bootFixtureBinary` clones `HEAD` via `git clone` into `/tmp` and boots
from there — the first run against an uncommitted tree correctly reproduced r24's own RED (the clone
couldn't see my working-tree changes). I committed (`6dd5f6fee`) before re-running, per this tree's own
standing rule about committing before any sweep that relies on a clean clone.

## 3. Commits

- `6dd5f6fee` — `cmd/scd/code.go`, `code_gate.go`, `code_prod.go`. No `gates/` file touched.
- This report, plus the auto-accreted `ops/conductor/DIGEST-20261012.md`.

## Next actionable work (named, not started this round)

- **Reviewer, next round**: the acceptance mutant pass for `G-CODEt`/`G-CODEu`, per `24CODE-P15`'s own
  named mutant shapes — revert the session recheck in `revert` (`G-CODEt` reds); stamp a wrong digest
  or emit an empty `check_id` (`G-CODEu` reds). Once accepted, `24CODE-P14` and `24CODE-P3` item 6 both
  close.

## HOLES

None newly found this round. D-4/D-5's own named blind spots (the 3s branch-selection bound is
measured not derived; `G-CODEu`'s dedup/cap is unexercised by the gate though implemented) are already
recorded in `gates/code/CONTRACT.md`'s "What G-CODEt/G-CODEu CANNOT see" — carried, not repeated here.
