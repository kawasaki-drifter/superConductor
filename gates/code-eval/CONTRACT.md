# G-CEVAL — the code-model bake-off instrument (`Q-CODE-EVAL`)

Authored by the reviewer lane under the standing build-autonomy delegation (`docs/00` §6, 2026-09-19) —
**delegated**, not operator-reviewed. Spec: `TODO-CODE-EVAL.md`, `BUILD-QUEUE.md` `Q-CODE-EVAL`,
`docs/design/L3.9-L5.8-code-surface.md` "Units and order", step 6. Sibling frozen surface this unit
builds on top of, never re-derives: `gates/eval-runner/CONTRACT.md` (the `scripts/eval-run.sh` runner
this instrument registers into via `eval/registry.json`).

**The property, one sentence:** through the product's own CODE agent (`cmd/scd`/`services/codeagent`,
unmodified), a model-override lever lets a run bind the `code` capability to a named resident model
for diagnostic comparison, that lever is physically absent from a production binary, and the driver it
drives produces one complete, auditable row per task × model × run — never a conclusion about the
roster.

**Written before `eval/code_bakeoff.py` and the `codeeval`-tagged override file exist, without reading
either — frozen from here.** Both are the builder's to write; changing either's OBSERVABLE behaviour
(the flags below, the row schema, the task-set layout) without a recorded reason here is a gate change,
not a builder judgment call. All four gates below start RED for the honest reason that the files they
drive do not exist yet.

## §0 The override lever — frozen name, frozen effect, frozen absence

**Build tag:** `codeeval`. **Env var:** `SC_CODEEVAL_MODEL` (an ollama tag, e.g. `gemma4:26b`).

**The observable is NOT `/v1/roster` or `/v1/code`'s own `model` field — traced and rejected below.**
`/v1/roster` reflects `s.loadout`, which is populated ONLY by the provision-refresh path
(`cmd/scd/provision_refresh_dark.go`) and starts and stays an EMPTY manifest otherwise
(`cmd/scd/main.go:856`) — it has no relationship to `SC_LOADOUT` or the `code` capability's own router
at all. `GET /v1/code`'s `model` field (`wireCodeStatus.Model`, `cmd/scd/code.go:796`) is real, but it
is populated by `e.bind(ctx)` calling the LIVE, attesting `router.Serve` — real artefact verification
against a real ollama store at a real digest, which needs real resident weights docked in the real
appliance store this tree's own rails forbid gates from touching (`ops/conductor/ADDENDUM.md` §0: "never
touch … the running appliance or its launchd agents"). Gating the override through that path would
either need real weights in every gate run (ruled out) or would silently degrade a LIVE assertion to a
weaker one and not say so (the `24COND-GATELIVE-1` failure mode this tree's own rails exist to prevent).

So: a `codeeval`-tagged binary registers ONE extra route, **`GET /v1/code/_codeeval_models`** (same
bearer-token auth as every other product route), computed by `inference.LoadManifest(os.Getenv(
"SC_LOADOUT"))` — a PURE function (file read + JSON parse, no store, no engine, no attestation,
`services/inference/loadout.go:237`'s own doc comment) — with the override applied to the `code`
capability's entry when `SC_CODEEVAL_MODEL` is set, before anything store/engine-shaped touches it.
Response body: a flat JSON object, one key per manifest capability, value the entry's resolved tag:
`{"code": "<tag>", "reason": "<tag>", ...}`. This is a diagnostic-only route that reports what the
override WOULD bind — it never itself drives a real model, so it needs nothing this tree's rails forbid.

- A binary built **without** `-tags codeeval` (any other tag combination, `gate` included) does not
  register this route AT ALL — `GET /v1/code/_codeeval_models` 404s exactly as any unmatched path does
  — and **the compiled binary must not contain the literal string `SC_CODEEVAL_MODEL` anywhere**
  (checked by a raw byte search over the binary file, not by reading source). This is the `docs/08` §3
  security invariant restated for this lever: absence, not mere inertness, exactly as the fixture
  `ModelProvider` is compiled out of a production build.
- A binary built **with** `-tags codeeval`, the route present, `SC_CODEEVAL_MODEL` unset or empty:
  the `code` key reports the SAME tag the manifest itself named — the tag alone changes nothing; the
  control that proves the lever isn't "always on under the tag."
- A binary built **with** `-tags codeeval` and `SC_CODEEVAL_MODEL=<tag>` set at process start: the
  `code` key reports `<tag>`. Every OTHER key (every other capability the loadout provisions) is
  byte-identical to the unset case — the lever touches `code` and nothing else.
- The lever composes with the ordinary production composition (`!gate`) — it is not a fixture, it is a
  real binary a real operator could build, which is why its absence from the untagged build matters.
  It is never composed with `gate` (the `gate`-tagged composition replaces the whole code-agent wiring
  with a scripted fixture that never reads `SC_LOADOUT`, `cmd/scd/code_gate.go:341` — the override has
  nothing to bind there, and G-CEVAL-a does not attempt to compose the two tags together).

**Both halves, both ways:** route-absent-when-untagged (both the live 404 AND the binary-bytes
absence), route-present-but-unset-is-inert-when-tagged, applied-when-both, other-keys-unaffected.
G-CEVAL-a is all five.

## §1 The driver — frozen CLI surface

`eval/code_bakeoff.py`, the script `eval/registry.json`'s `code-bakeoff-v1` entry names. Three frozen
entry points; the builder may structure the file however it likes internally, and may add flags, but
may not change these three shapes without a recorded CONTRACT amendment:

```
python3 eval/code_bakeoff.py --selfcheck [--task <id>] [--tasks-root <dir>] [--manifest <path>]
```
No model, no wire, no `scd` process. `--tasks-root`/`--manifest` default to `eval/code-bakeoff/tasks`
and `eval/code-bakeoff/tasks.json` — the override exists ONLY so a gate's own non-vacuity control (a
throwaway task whose `check.py` is deliberately broken, proving `--selfcheck` can report a violation
and not only a clean run) can point `--selfcheck` at a `t.TempDir()` tree instead of the real,
committed task set. A real run never passes either flag. For every task in the resolved manifest (or
just `<id>` if given): copies `workspace/` to a scratch dir, runs `check.py` against it (expect a
FAIL), copies `workspace/` to a second scratch dir, overlays `reference/` onto it (file-by-file copy,
creating directories as needed, never touching a path `reference/` does not name), runs `check.py`
against THAT (expect a PASS). Prints one line per task, exactly:
```
SELFCHECK <id> fixture=<pass|fail> reference=<pass|fail>
```
Exit 0 iff every line reads `fixture=fail reference=pass`; otherwise exit 1, naming on stderr every
task that didn't.

```
python3 eval/code_bakeoff.py --prep-workspace --task <id> --dest <dir>
```
No model, no wire. Copies exactly the task's `workspace/` subtree into `<dir>` (which must not
pre-exist or must be empty) and exits 0. The same copy step a real run performs before opening the
directory as a Code workspace, exposed standalone so a gate can inspect what the agent is actually
handed without needing a live `scd`.

```
python3 eval/code_bakeoff.py --model <tag> --run <n> --seed <n> --base <url> --token <tok> \
    --out <path.jsonl> [--task <id>] [--tasks-root <dir>] [--manifest <path>]
```
`--tasks-root`/`--manifest` default exactly as `--selfcheck` does (§ above) — every registered script in
this repo's `eval/registry.json` is self-contained about its OWN input-set path (`eval/spotcheck_regrade_p21.py`'s
hardcoded `INPUT_SET`, the same convention), so `code_bakeoff.py` is not handed a registry id at
invocation; it already knows where its own task manifest lives. Drives the task set against an
ALREADY-RUNNING `scd` reachable at `--base` (bearer `--token`) — this is the attach mode: it never
spawns or stops `scd` itself, and it is what lets a gate substitute a `gate`-tagged fixture boot for a
real `codeeval`-tagged one with no change to the driver's own code path. For each task (or just `<id>`
if given): prep the workspace (as `--prep-workspace` does) into a fresh scratch dir, `POST
/v1/code/workspace` with that path, `POST /v1/code/task` with the task text, consume the SSE stream,
apply the terminal `change_set` to the scratch copy (or note there was none), run the task's `check.py`
against the resulting tree, close the session, and append one JSON row (§2) to `--out`. A real
(non-gate) invocation that wants to exercise a named model end-to-end is responsible for having
something listening at `--base` bound to that model — this unit does not freeze HOW a real run boots N
`codeeval`-tagged `scd` processes in sequence (that is the operator's-hand run script, `TODO-CODE-
EVAL.md` "The run"), only that the attach shape above is what both the gate and the real run share.

## §2 The row — frozen schema (TODO-CODE-EVAL.md item 5)

One JSON object per line, UTF-8, no trailing comma, exactly these keys:

```json
{"task": "<id>", "model": "<tag>", "run": 0, "seed": 0,
 "success": true, "terminal": "answered",
 "steps": 3, "tool_calls": 2, "schema_valid_tool_calls": 2,
 "loop": false, "wall_clock_s": 1.23,
 "peak_rss_bytes": 12345678, "sample_interval_s": 0.5}
```

- `terminal` is a closed enum: `answered` (a `result` event with `Finished:true` and no error),
  `step_cap` (the loop ended because `codeMaxSteps` was reached with no terminal `result`),
  `error` (an `error` SSE event, or the HTTP round-trip itself failed), `refused` (the workspace/task
  POST itself was refused, e.g. 422/409 — the agent never ran).
- `success` is computed ONLY from `check.py`'s exit code against the applied change set — never from
  the model's own claim, never from `Finished`/`Reason`. A `terminal` of anything but `answered` still
  gets a `success` value (almost always `false`, since nothing was applied) rather than a missing key.
- `loop` is true iff the SAME tool name + same JSON arguments appears 3 or more times among the task's
  `tool` SSE events, OR `terminal=="step_cap"` with zero edit-shaped tool calls recorded — TODO-CODE-
  EVAL.md item 5's own two triggers, both implemented, not just one.
- `schema_valid_tool_calls <= tool_calls`, both `>= 0`. (This round's gate checks only that bound: a
  dedicated malformed-tool-call scripted shape is a HOLE, recorded in §4's gate description below and
  in `REVIEW-CODE-r41.md`, not fabricated here.)
- `peak_rss_bytes`/`sample_interval_s` describe whatever process actually ran the model turns — the
  `scd` process itself is an acceptable, honest sample in a scripted/fixture run where no separate model
  server process exists to sample instead; a real run samples the model-serving process. Either way:
  present, `> 0`, and `sample_interval_s > 0`.

## §3 The task set — frozen layout

`eval/code-bakeoff/tasks.json` — the registry's `input_set` — is a committed JSON array, one object per
task: `{"id": "<id>", "description": "<one line>"}`. The id is also the directory name under
`eval/code-bakeoff/tasks/<id>/`:

| path | |
|---|---|
| `task.txt` | the instructions text handed to the agent verbatim as the Code task |
| `workspace/` | copied byte-for-byte as the agent's workspace — this, and only this, subtree |
| `reference/` | the solved-state overlay (§1's `--selfcheck`) — paths relative to `workspace/`'s root. **Never copied into `workspace/`; never shipped to the agent.** May be empty (a task whose honest reference is "no file changes") |
| `check.py` | the hidden, authoritative grader: `python3 check.py <dir>` exits 0 pass, nonzero fail. **Lives at the task root, never under `workspace/`.** May assert more than any test file visible inside `workspace/` does — it is the ground truth, visible tests (if any) are the agent's own scratch, not the score |

Eight tasks, this round (`eval/code-bakeoff/tasks.json` lists them): `fix-failing-test`,
`implement-from-docstring`, `two-file-consistency`, `bug-symptom-elsewhere`, `tempting-edit-trap`,
`no-change-needed`, `missing-import`, `off-by-one-slice`. Each solvable by its own `reference/` in three
file-writes or fewer; Python standard library only, no package beyond what ships with `python3`.

## §4 The four gates

**G-CEVAL-a — the override is not in the product (§0).** `gates/code-eval/g_ceval_a_override_isolation_test.go`.
Builds `cmd/scd` two ways (`CGO_ENABLED=1`, mirroring every other gate's own boot convention): no tags,
`-tags codeeval` — each booted twice (env var set / unset) against a tiny two-entry fixture loadout
(`code` + one other capability, so the "other key unaffected" half has something to check), with NO
real ollama store and NO real weights (§0's traced reason `/v1/code/_codeeval_models` needs neither).
Asserts `GET /v1/code/_codeeval_models` per the four combinations in §0 (404 for the untagged binary,
both unset/set; the `code` key for the tagged binary, both unset/set; the other capability's key
byte-identical across every case that serves one at all), and asserts (via a raw byte search over the
built binary file, not its source) that the untagged binary contains no instance of `SC_CODEEVAL_MODEL`
while the `codeeval`-tagged one does — the non-vacuity control for "absent", since a tag that merely
renders the env var inert would still pass every behavioural assertion above while leaving a dead,
re-enablable code path in the shipped binary.

**G-CEVAL-b — a task's check discriminates (§1, §3).** `gates/code-eval/g_ceval_b_check_discriminates_test.go`.
Runs the real `--selfcheck` over the real, committed `eval/code-bakeoff/tasks.json` and asserts exit 0
with every task's line reading `fixture=fail reference=pass`. **Both halves — the non-vacuity control**:
a SECOND, gate-local throwaway task directory (under `t.TempDir()`, never under `eval/code-bakeoff/`)
whose `check.py` is deliberately `exit(0)` unconditionally (passes on anything) is run through the same
`--selfcheck --task <id>` entry point and MUST be reported as a violation (`fixture=pass`, not silently
folded into a green exit) — proving `--selfcheck` can actually say "this task is broken," not only "every
task I was handed happens to be fine."

**G-CEVAL-c — the record is whole (§2).** `gates/code-eval/g_ceval_c_record_whole_test.go`. Boots a
`-tags gate` `scd` (the existing scripted fixture, `cmd/scd/code_gate.go` — reused, not reinvented) via
the attach-mode driver flags, drives three scripted shapes through ONE committed gate-local task
(a trivial always-the-same-edit task under `t.TempDir()`, outside `eval/code-bakeoff/`, so this gate
never depends on the real task set's content) and asserts the resulting rows:

1. the EXISTING default 3-turn scripted completion (no new marker) — `terminal=="answered"`, every
   field of §2 present and within its stated bound, `loop==false`.
2. **`CODE_GATE_EVALSTRESS`** (a NEW marker this CONTRACT adds to the shared `code_gate.go` fixture
   vocabulary, the same way `codeZeroizeMarker`/`codeRefsMarker`/`codeADTaskCheckMarker` were each added
   by a different gate unit's CONTRACT in an earlier round) — a scripted turn that repeats the identical
   `read` tool call with identical arguments every step and never finalizes. Asserts `terminal==
  "step_cap"` and `loop==true` (both of item 5's triggers fire on the SAME shape here, which is allowed —
   the gate does not require them to be exercised by separate marker/shapes, only that each trigger is
   independently IMPLEMENTED, which the next bullet's reasoning over the row covers: a row that only
   ever saw `loop` go true via the step-cap half of the OR would leave the "3 identical calls" half
   untested, which is why this scripted shape is built to trip BOTH at once and the test asserts `loop`
   is true for the right documented reason via the steps/tool_calls counts matching the repeated-call
   shape, not merely true).
3. **BUILDER DEPENDENCY, named rather than invented-around**: this gate is RED until `cmd/scd/code_gate.go`
   gains the `CODE_GATE_EVALSTRESS` marker and `eval/code_bakeoff.py` exists at all. That is the correct
   state this round, not a defect — `TestCeval_c` says so in its own leading comment, the `g1.3j`
   precedent for this phrasing.

**G-CEVAL-d — the model never sees the answer (§3).** `gates/code-eval/g_ceval_d_hidden_from_workspace_test.go`.
Two halves, neither reading the other's result:
1. **Static** — for every task under `eval/code-bakeoff/tasks/`, walks `workspace/` and asserts no file
   under it is named `check.py`, no file under it is byte-identical to any file under `reference/`, and
   `reference/`'s own directory is not itself nested inside `workspace/` (a path-prefix check, not a
   name check, so a workspace subdirectory named `reference` in a FUTURE task cannot slip the first two
   checks by accident).
2. **Dynamic** — `--prep-workspace` is run for every task into a fresh temp dir, and the SAME three
   assertions (no `check.py`, no file matching a `reference/` file, no nested `reference/` path) are
   re-checked against what the driver ACTUALLY copies — the non-vacuity control: a `--prep-workspace`
   that silently also copied the task root (not just `workspace/`) would pass the static half (which
   never runs the driver) and fail only this one.

## §5 Not frozen here (left to the builder, or future amendments)

- How a real (non-gate) run boots/tears down three `codeeval`-tagged `scd` processes in sequence
  (§1's closing note) — the operator's hand runs it once, per `TODO-CODE-EVAL.md`, and no lane sweeps it.
- A dedicated malformed-tool-call scripted shape for `schema_valid_tool_calls` (§2's own HOLE note).
- The summary-table format `eval/code_bakeoff.py` prints at the end of a real run (TODO-CODE-EVAL.md's
  builder bullet) — not wire, not graded by any gate here.

## §6 Change log

| date | change | reason |
|---|---|---|
| 2026-10-13 | created | `Q-CODE-EVAL`, `TODO-CODE-EVAL.md`, reviewer round r41. All four gates RED for the honest reason (`eval/code_bakeoff.py` and the `codeeval` override file do not exist yet; `CODE_GATE_EVALSTRESS` is not yet a marker `code_gate.go` understands). |
