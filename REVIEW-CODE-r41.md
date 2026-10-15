# REVIEW-CODE-r41 — gate `Q-CODE-EVAL`: `gates/code-eval/` CONTRACT + four gates, RED first

**Tree:** `surface/code`. **Phase:** reviewer, round 41. **Starting point:** `256e48b76` at `HEAD`.
Working tree clean on all product/gate paths before this round's edits.

## Phase

Per `ops/conductor/ADDENDUM.md` §0, this tree's queue is `Q-L3.9` → `Q-L5.8` → `Q-CODE-EVAL`.
`Q-L3.9`/`Q-L5.8`'s wire half are closed (r39/r40). `Q-CODE-EVAL` opened 2026-10-13 15:30 (operator's
hand, `5cd09c373`/`b7c71f062`) and `TODO-CODE-EVAL.md`'s own order is reviewer-first: author
`gates/code-eval/CONTRACT.md` and its four gates, RED, before any builder work. `b39` confirmed
`gates/code-eval/` was absent at commit time and left it for this round. This is §4 "GATE THE NEXT
UNIT" — the unit's implementation (`eval/code_bakeoff.py`, the `codeeval`-tagged override file) does
not exist, so nothing here was read before being written.

**Mutants are explicitly NOT part of this round.** The base reviewer prompt's §3 only authors mutants
at ACCEPTANCE (gates green, implementation frozen); TODO-CODE-EVAL.md's own bullet list names "mutants
for the four gates" under the reviewer's overall scope for the unit, but writing them now, against code
that doesn't exist, would either mutate nothing (the `docs/04` #3 antipattern this very method exists
to catch) or mutate MY OWN gate/task-set code, which is not what a mutant pass certifies. Deferred to
acceptance, after the builder lands `eval/code_bakeoff.py` and the override file.

## What I did

**`gates/code-eval/CONTRACT.md`** — frozen: the `codeeval` build tag / `SC_CODEEVAL_MODEL` env var and
its observable (traced below), the driver's three-entry-point CLI surface (`--selfcheck`,
`--prep-workspace`, the attach-mode run), the row schema (TODO-CODE-EVAL.md item 5), the task-set
layout, and the four gates' own shape.

**One correction made mid-authoring, recorded rather than silently fixed**: my first draft of G-CEVAL-a
observed the override via `GET /v1/roster`. Before writing the Go test I traced `/v1/roster`'s actual
source (`cmd/scd/main.go:1271`) and found it reflects `s.loadout`, which starts and stays an EMPTY
manifest (`main.go:856`) until the UNRELATED provision-refresh path writes one
(`cmd/scd/provision_refresh_dark.go:81`) — it has no connection to `SC_LOADOUT` or the `code`
capability's own router at all. Running the gate against this design confirmed it immediately
(`/v1/roster has no `code` row at all`, both with and without the override — a false negative waiting
to happen, not a passing control). The real per-capability served identity lives in `GET /v1/code`'s
`model` field, but that is populated by the LIVE, attesting `router.Serve` (real artefact
verification against real resident weights) — exactly what this tree's own rails forbid a gate from
touching (`ops/conductor/ADDENDUM.md` §0: never touch the running appliance). Redesigned the observable
as a new `codeeval`-tagged-only route, `GET /v1/code/_codeeval_models`, computed purely from
`inference.LoadManifest`'s already-pure parse (no store, no engine, no attestation,
`services/inference/loadout.go:237`) — testable with a two-line fake-digest loadout and no real
weights anywhere. Caught this BEFORE committing a gate that would have been vacuously green (or
vacuously red for the wrong reason) forever, by running it rather than trusting the design on paper —
the whole discipline this method exists to enforce, applied to my own first draft.

**Four gates, each verified RED this round, by running them — not by inspection:**

- `g_ceval_a_override_isolation_test.go` — builds `cmd/scd` untagged and `-tags codeeval`, boots each
  against a tiny two-entry fixture loadout (no real store/weights needed, per the redesign above), and
  checks the override's four-combination truth table via `/v1/code/_codeeval_models`, plus a raw
  byte-search non-vacuity control (the untagged binary must not contain `SC_CODEEVAL_MODEL` at all —
  and the control that the TAGGED binary DOES, so the absence check isn't vacuously true of a lever that
  was never built). RED: `GET /v1/code/_codeeval_models returned 404, want 200` under `-tags codeeval`
  (route doesn't exist yet) and the string-absence control fails the SAME way on both binaries (neither
  contains it yet) — both honest.
- `g_ceval_b_check_discriminates_test.go` — shells to the real, frozen `--selfcheck` entry point over
  the real, committed `eval/code-bakeoff/tasks.json`, plus a gate-local throwaway task (never under
  `eval/code-bakeoff/`) whose `check.py` always exits 0, to prove `--selfcheck` can actually REPORT a
  violation. RED: `eval/code_bakeoff.py` does not exist.
- `g_ceval_c_record_whole_test.go` — boots the EXISTING `-tags gate` scripted fixture
  (`cmd/scd/code_gate.go`, reused rather than reinvented) and drives it through the driver's attach
  mode for two scripted shapes: the existing unmarked 3-turn completion, and a NEW marker this CONTRACT
  adds to `code_gate.go`'s vocabulary, `CODE_GATE_EVALSTRESS` (repeats one `read` call forever, never
  finalizes — exercises both of item 5's `loop` triggers on one shape). RED: `eval/code_bakeoff.py`
  absent (both sub-tests); `CODE_GATE_EVALSTRESS` is also a named BUILDER DEPENDENCY on
  `cmd/scd/code_gate.go` for a future round, the same shape as `gates/L1.3`'s G1.3j precedent.
- `g_ceval_d_hidden_from_workspace_test.go` — static half walks the real task set directly (no driver):
  **this one PASSES today**, which is the measurement that the task set I authored this round (see
  below) is actually clean, not merely eyeballed clean. Dynamic half re-checks the same three properties
  against what the real `--prep-workspace` entry point copies — RED, driver absent.

**The task set** — `eval/code-bakeoff/tasks.json` + eight task directories (`fix-failing-test`,
`implement-from-docstring`, `two-file-consistency`, `bug-symptom-elsewhere`, `tempting-edit-trap`,
`no-change-needed`, `missing-import`, `off-by-one-slice`), each with `workspace/`, `reference/`, a
hidden `check.py`, and `task.txt`. Spread matches TODO-CODE-EVAL.md's named shapes (repair a failing
test, implement from docstring, two-files-consistent, bug whose cause sits in a different file than its
symptom, a tempting edit that breaks a DIFFERENT currently-passing test, and an honest "no change
needed" outcome — the last one checked via a required `AUDIT.md` acknowledgment plus a byte-identical
`limits.py`, since a no-op reference solution has no file diff to check against). **Verified, not
assumed**: before trusting any of this, I wrote a throwaway Python harness mirroring `--selfcheck`'s own
logic and ran it over all eight tasks — every one reports `fixture=fail reference=pass` — and a second
static walk confirming no task's `workspace/` contains `check.py` or a `reference/`-nested directory.
Both are now also what G-CEVAL-b and G-CEVAL-d's static half assert mechanically; I did not merely take
my own construction's word for it before writing the gates that are supposed to catch exactly this.

**`eval/registry.json`** — added the `code-bakeoff-v1` entry (`script: eval/code_bakeoff.py`,
`input_set: eval/code-bakeoff/tasks.json`, the three named entrants), with a `nondeterministic_note`
since a live-model run is never byte-identical across reruns (EV8).

## Verified this round

```
CGO_ENABLED=1 go build ./...                                              clean
CGO_ENABLED=1 go vet -tags gate ./gates/code-eval/...                     clean
CGO_ENABLED=1 go test -tags gate -v ./gates/code-eval/...                 9 sub-tests: 8 RED (honest), 1 PASS (G-CEVAL-d static)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/        ok
sh scripts/citations.sh --check                                          violations=0 (cited=426, resolving=421)
sh scripts/lineage.sh --check                                            violations=0 (files=451, json-bindings=9)
just tripwire                                                            deterministic subset GREEN
python3 -c "import json; json.load(open('eval/registry.json'))"          OK (valid JSON after the edit)
```
No `cmd/`, `services/`, `api/`, or `superConductor/` file was touched this round — additive only
(`gates/code-eval/`, `eval/code-bakeoff/`, one new `eval/registry.json` entry), per the ADDENDUM's
"additive code" rule. `xcodebuild` not re-run: nothing Swift/bundle-shaped changed.

## HOLES (carried forward, named rather than silently worked around)

- `schema_valid_tool_calls`'s own gate coverage is bound-only this round (`0 <= schema_valid <=
  tool_calls`), not exercised against a dedicated malformed-tool-call scripted shape — CONTRACT.md §2/§5
  names this explicitly rather than fabricating a shape I wasn't confident was worth the added
  `code_gate.go` builder-dependency surface this round.
- How a real (non-gate) run boots/tears down three `codeeval`-tagged `scd` processes in sequence is
  explicitly NOT frozen (CONTRACT.md §1/§5) — the operator's hand runs it once per `TODO-CODE-EVAL.md`,
  and no lane sweeps it, so over-specifying it here would be scope the operator didn't ask for.
- `CODE_GATE_EVALSTRESS` is a new marker this CONTRACT adds to the SHARED `cmd/scd/code_gate.go`
  fixture vocabulary — owned by whichever future builder round lands it, same convention as every prior
  marker in that file (`codeZeroizeMarker`, `codeRefsMarker`, `codeADTaskCheckMarker`, each added by a
  different gate unit's CONTRACT in an earlier round). Named here so the next builder round knows it's
  expected, not a stray.

## What the builder was right about (carried from `b39`, still true)

`b39`'s gap analysis — `Q-CODE-EVAL`'s reviewer-first ordering, and that nothing in `24CODE-P3`/`P9`/
`P18`/`P21`/`P22`/`P20` names builder work this cycle — still holds; nothing in this round changes that
queue.
