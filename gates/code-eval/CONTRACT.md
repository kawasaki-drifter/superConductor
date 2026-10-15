# G-CEVAL — the code-model bake-off instrument (`Q-CODE-EVAL`)

Authored by the reviewer lane under the standing build-autonomy delegation (`docs/00` §6, 2026-09-19) —
**delegated**, not operator-reviewed. Spec: `TODO-CODE-EVAL.md`, `BUILD-QUEUE.md` `Q-CODE-EVAL`,
`docs/design/L3.9-L5.8-code-surface.md` "Units and order", step 6. Sibling frozen surface this unit
builds on top of, never re-derives: `gates/eval-runner/CONTRACT.md` (the `scripts/eval-run.sh` runner
this instrument registers into via `eval/registry.json`).

**The property, one sentence:** through the product's own CODE agent (`cmd/scd`/`services/codeagent`,
unmodified, no eval-only build tag or route anywhere in it), a bake-off entrant is bound to the `code`
capability the ordinary way (provisioning), the driver proves from the running instance's own mouth
which model it actually measured before trusting any row, and it produces one complete, auditable row
per task × model × run — never a conclusion about the roster.

**Amended 2026-10-13 (`24CODE-P31`, ruling `24CODE-P30`) — §0 below replaces the original `codeeval`
build-tag override entirely; it is not a new section alongside it.** The original design (a
`codeeval`-tagged diagnostic route, `GET /v1/code/_codeeval_models`, confirmed by comparing its own
echo against the exact env var that produced it) shipped in round r41/b40 and was measured by the
prover (`24CODE-P30`, HIGH) as tautological by construction: the confirmation compared a value with
itself, so a `code` capability mis-provisioned to the WRONG resident model while still validly booting
was invisible to it, unconditionally — the one scenario the check existed to catch. The operator's hand
ruled (`24CODE-P31`) that the fault starts in this CONTRACT's own original §0, which prescribed a lever
that changes a diagnostic answer and binds no engine, while the real lever — `scripts/provision-loadout.sh`,
the product's own way of binding any roster entry to any capability — already existed and nothing
checked it. This amendment withdraws the lever and makes the driver read the real bind instead.
`gates/code-eval/g_ceval_a_override_isolation_test.go` (the original G-CEVAL-a) is replaced by
`gates/code-eval/g_ceval_a_model_confirmation_test.go`; the former is deleted, not kept alongside.

## §0 The model-confirmation check — frozen (replaces the withdrawn override lever)

**There is no model-override lever in `cmd/scd`, under any build tag.** `cmd/scd/codeeval_models.go`,
`cmd/scd/codeeval_models_stub.go`, and the `registerCodeEvalRoutes` hook in `cmd/scd/main.go` are
deleted from the tree, not merely untagged-out — the `codeeval` build tag and the `SC_CODEEVAL_MODEL`
env var are retired names, never reintroduced under a different one. The binary under test for a
bake-off entrant is the ordinary production composition (whatever tag combination `scripts/run.sh`
itself builds with; `gate` is the fixture composition the gates below use to avoid real weights,
exactly as before). `GET /v1/code/_codeeval_models` answers like any unmatched route (404) because
nothing registers it, under any tag — the same observable the original §0 required of an untagged
binary, now true of EVERY binary.

**An entrant is bound to the `code` capability the only way the product ever binds one:** a loadout
(`scripts/provision-loadout.sh <tag> code-eval T2 gguf code`) whose `code` entry names that entrant,
same as any other roster capability. The bake-off instrument carries no second way to do this.

**The driver proves which model it measured, from the product's own mouth, not from what it was asked
to boot.** Before running a task — every row, not once per entrant — the attach-mode driver (§1) issues
`GET /v1/code` against `--base` and reads the response's own `model` field (`wireCodeStatus.Model`,
`cmd/scd/code.go:796`), populated by a real `e.bind(ctx)`/`router.Serve` resolution: real artefact
verification, never cached, against whatever is actually bound at that instant. It compares that value
with the `--model` argument it was given for this run:

- **Match:** proceeds exactly as before this amendment — prep workspace, POST task, drive to
  completion, apply, check, close. The row's `model` field is the `--model` argument (unchanged, §2);
  a NEW `bound_model` field (§2) records what `GET /v1/code` reported, which in this arm is the same
  string.
- **Mismatch:** the entrant is refused for THIS row before any `/v1/code/workspace` or `/v1/code/task`
  call is made. The row written (§2) carries `terminal=="refused"`, `success==false`, `steps==0`,
  `tool_calls==0`, `model` equal to the `--model` argument (what was asked for), and `bound_model` equal
  to what `GET /v1/code` actually reported (what was really running) — a reader distinguishes this cause
  of `refused` from the pre-existing one (the workspace/task POST itself refused, e.g. 422/409) by
  comparing `model` and `bound_model`: unequal means the confirmation check fired before any call; equal
  means the server refused a call that was actually made.

Why this field and not `/v1/roster`: `/v1/roster` reflects `s.loadout`, populated ONLY by the
provision-refresh path (`cmd/scd/provision_refresh_dark.go`) and otherwise an EMPTY manifest
(`cmd/scd/main.go:856`) with no relationship to the `code` capability's own router at all — it cannot
answer "what is `code` actually bound to right now."

## §0b The model-bind wait — frozen (`24CODE-P55`)

**Amended 2026-10-15 (`24CODE-P55`, filed by the operator's hand 2026-10-15 03:45 from run-3).** §1's
real-run boot path (`wait_for_scd_boot` + the `GET /v1/code` confirmation in `run_entrant`) is named
in §5 as NOT frozen — how a real run boots/tears down its three entrants is the builder's own
structure. This amendment freezes one narrow seam inside that structure, because run-3 measured a
real defect in it: `run_entrant` asks `GET /v1/code` — the SAME §0 confirmation check — exactly ONCE,
immediately after `wait_for_scd_boot` returns (which itself only waits for the LISTENER to come up —
`run_dir/{address,token}` — never for the bound model to finish loading). `gemma4:31b-it-qat`'s only
row in run-3 was `_boot_failure`: `GET /v1/code` answered 200 `{"serving": false, "model": ""}`
immediately after the listener came up, because a cold 31b QAT load takes longer than the listener
does to bind, and nothing retries. The 20b/26b entrants happened to bind in time because they were
warm/smaller — run-3's 2-of-3 coverage was luck, not design.

**The frozen seam:** `eval/code_bakeoff.py` gains a standalone function

```python
def wait_for_code_serving(base, token, tag, budget_s, poll_interval_s=1.0):
    """Polls GET /v1/code until it reports {"serving": true, "model": tag} or budget_s elapses.
    Returns (ok, elapsed_s, last_body)."""
```

`run_entrant` calls it exactly once, between `wait_for_scd_boot` succeeding and the task loop
starting, in place of today's single `http_json(base, "/v1/code", token, method="GET")` call. `ok`
true proceeds exactly as before; `ok` false writes a `_boot_failure` row (§2) whose `note` names BOTH
the elapsed seconds actually waited and the last body actually observed — not merely "did not come up
within Ns" with no indication whether that is because nothing ever answered or because it kept
answering `serving: false` right up to the deadline. This function is the only piece of the real-run
boot path this amendment freezes; `budget_s`'s own real-run value, `run_entrant`'s overall structure,
and how (or whether) `wait_for_scd_boot`'s existing timeout composes with this new one are left to the
builder (§5), same discipline as every other not-frozen-here item.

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

**Every task's session is closed before the driver moves on (added `24CODE-P50`/`D-C11` item 2,
`G-CEVAL-g`) — regardless of `terminal`.** Before this amendment, `run_one_task` only closed the
session it read back from the task's own terminal `result` (`result.get("session")`); a task whose
own result never arrived — a non-200 at the `/v1/code/task` POST itself, an `error` SSE event, or the
driver's own `--task-timeout` watchdog severing the SSE read before any `result` landed — left that
open workspace session behind with nothing closing it, so the NEXT task's own `/v1/code/workspace`
POST came back `refused` (422, a session already open with nothing naming it in `supersedes`) in
single-digit milliseconds — exactly run-2's own 0/8 shape. Now: whenever the workspace POST itself
succeeded (a session is actually open, whatever happened afterward), the driver closes it — by the
session id the terminal `result` named when one arrived, or otherwise by re-reading the currently open
session from `GET /v1/code`'s own `session` field — before returning from `run_one_task`, so the next
task's workspace POST always meets a clean slate. Belt-and-suspenders: a workspace POST that still
finds a session open anyway (the close above having somehow not run) names it in `supersedes` rather
than failing outright — this defensive half is NOT independently gated (§5 HOLE: it is unreachable
through this driver's own normal flow once the close above is unconditional, so no scripted shape
here can force it without defeating the very close it is a fallback for).

**`--task-timeout <seconds>` (added `24CODE-P40`/D-14 item 3, `G-CEVAL-f`) — an additive optional flag on
the attach-mode entry point above, per this section's own "the builder may add flags" allowance.** When
given, every task in this invocation is driven with that bound as `run_one_task`'s existing
`task_timeout_s` parameter (already present, already used by the real-run path's `REAL_RUN_TASK_TIMEOUT_S`
— this flag is attach mode's own door to the SAME mechanism, not a new one). When a task's own watchdog
fires, that row's `reset_after_timeout` (§2) is `true`, and BEFORE the loop proceeds to the next task or
run in this SAME invocation, the driver issues `ollama stop <tag>` (`<tag>` is the `--model` argument) —
the one `ollama` command this driver may issue mid-run, per `TODO-CODE-EVAL.md`'s own 2026-10-14
amendment. Omitted, behaviour is byte-identical to before this amendment (no watchdog, `reset_after_timeout`
always `false`) — this flag changes nothing about a real run or any of the three existing gates.

## §2 The row — frozen schema (TODO-CODE-EVAL.md item 5)

One JSON object per line, UTF-8, no trailing comma, exactly these keys:

```json
{"task": "<id>", "model": "<tag>", "bound_model": "<tag>", "run": 0, "seed": 0,
 "success": true, "terminal": "answered",
 "steps": 3, "tool_calls": 2, "schema_valid_tool_calls": 2,
 "loop": false, "wall_clock_s": 1.23,
 "peak_rss_bytes": 12345678, "sample_interval_s": 0.5,
 "reset_after_timeout": false,
 "status": 200, "detail": ""}
```

- `reset_after_timeout` (added `24CODE-P40`/D-14 item 3, `G-CEVAL-f`) is `true` on exactly the row whose
  own per-task watchdog fired (the attach-mode CLI's new `--task-timeout <seconds>` argument, §0a below),
  `false` on every other row — never sticky across the rest of a run. Present on EVERY row regardless of
  whether a timeout was ever configured for that invocation (an invocation with no `--task-timeout` never
  sets it `true`, the same "always present, honestly false" discipline `loop` and `success` already use).

- `status`/`detail` (added `24CODE-P50`/`D-C11` item 2, `G-CEVAL-g`) make a row's own cause legible
  without re-running anything — run-2 was 0/8 for both served entrants with nothing in the row itself
  saying why. `status` is the HTTP status of the call whose outcome actually determined `terminal`: the
  `/v1/code/workspace` POST's status when `terminal=="refused"` and the refusal happened there (or
  `0` when no call was made at all, e.g. the §0 model-confirmation mismatch); otherwise the
  `/v1/code/task` POST's status (`200` whenever the SSE stream opened, including a stream that later
  ends in `error`/timeout — the POST itself succeeded, the failure is what arrived or failed to arrive
  over the open stream). `detail` is `""` on an ordinary success (`terminal=="answered"`, nothing to
  explain) and otherwise the first 300 bytes of the refusal body, the SSE `error` event's own message,
  or the driver's own synthesized reason (e.g. `"exceeded Ns task timeout"`) — whichever one actually
  produced this row's `terminal`. Both keys are present on EVERY row, the same "always present" discipline
  `reset_after_timeout` already uses — a reader must never see a missing key and have to guess whether
  that means "not applicable" or "not implemented yet".

- `bound_model` (added `24CODE-P31`, §0) is read from `GET /v1/code`'s own `model` field, immediately
  before the task would run. Present on EVERY row, including `refused` ones. It is read from the
  instance, never copied from the `model` field/`--model` argument — the two happen to be equal
  whenever the entrant is correctly bound, which is what makes a disagreement meaningful.
- `terminal` is a closed enum: `answered` (a `result` event with `Finished:true` and no error),
  `step_cap` (the loop ended because `codeMaxSteps` was reached with no terminal `result`),
  `error` (an `error` SSE event, or the HTTP round-trip itself failed), `refused` — now two distinct
  causes, told apart by comparing `model` and `bound_model`: the model-confirmation check (§0) refusing
  before any call was made (`model != bound_model`, `steps==0`, `tool_calls==0`), or the workspace/task
  POST itself refused by the server, e.g. 422/409, with the agent never running (`model == bound_model`).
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

**G-CEVAL-a — the driver proves which model it measured, and the withdrawn lever stays withdrawn (§0).**
`gates/code-eval/g_ceval_a_model_confirmation_test.go` (replaces the withdrawn
`g_ceval_a_override_isolation_test.go` — deleted, not kept alongside). Boots ONE `-tags gate` `scd`
fixture (`cmd/scd/code_gate.go`'s scripted model, reused from G-CEVAL-c rather than a second fixture —
it reports itself as `fixture-code` via `GET /v1/code`'s own `model` field) and drives the attach-mode
driver (§1) against it three ways:

(a) **Match.** `--model fixture-code` (the fixture's real bound name) proceeds normally: one row,
`terminal=="answered"`, `model=="fixture-code"`, `bound_model=="fixture-code"` — the non-vacuity control
proving a correctly-bound entrant is not refused by an over-eager or inverted comparison.

(b) **Mismatch.** `--model gpt-oss:20b` (a name that does not match) against the SAME booted instance:
one row, `terminal=="refused"`, `model=="gpt-oss:20b"` (what was asked for), `bound_model==
"fixture-code"` (what `GET /v1/code` actually reported), `steps==0` and `tool_calls==0` — no task ran.
This single case kills all three mutants named in `24CODE-P31`'s ruling, because each collapses to the
same observable here: a driver that **skips the §0 comparison** proceeds to run the task anyway
(`terminal` becomes `answered`/`step_cap`/`error`, `steps`/`tool_calls` nonzero); a driver that
**compares its `--model` argument with itself** instead of with `GET /v1/code`'s reported value never
disagrees, so it also proceeds; a driver whose **`bound_model` is copied from the `--model` argument**
instead of read from the instance reports `bound_model=="gpt-oss:20b"` (matching its own wrong source)
rather than the fixture's real `"fixture-code"`, visible even if the first two bugs happen not to fire.

(c) **The withdrawn lever's absence.** Builds `cmd/scd` with NO build tags (the ordinary production
composition, `CGO_ENABLED=1`, mirroring every other gate's own boot convention) and asserts
`GET /v1/code/_codeeval_models` answers 404 — nothing registers it, under any tag, not merely 404
because the right tag wasn't passed — AND the built binary's raw bytes (not its source) contain no
instance of the literal string `SC_CODEEVAL_MODEL`. This is the stronger claim a source-only check
could not make: `codeeval_models.go`/`codeeval_models_stub.go`/the `main.go` hook must be gone from the
tree, not merely excluded by the tag combination this build happened to use.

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

**G-CEVAL-f — a timed-out task resets before the next one (§0a, §2, `24CODE-P40`/D-14 item 3).**
`gates/code-eval/g_ceval_f_reset_after_timeout_test.go`. Boots the same `-tags gate` scripted fixture
`G-CEVAL-c` uses, over a TWO-task gate-local manifest (never under `eval/code-bakeoff/`) driven by ONE
attach-mode invocation (no `--task`, so both ids run in manifest order within the same process — the
shape a real entrant's own per-entrant loop uses, not a per-task re-invocation): task 1's text is
`cmd/scd/code_gate.go`'s EXISTING `codePauseMarker` ("CODE_GATE_PAUSE", matched by value — no new
product code needed for the hang itself), which pauses the scripted model's first turn until a resume
sentinel this gate deliberately never writes appears; task 2 is an ordinary quick probe. `--task-timeout
2` (well under `code_gate.go`'s own 10s `codePauseBound`, so THIS gate's own watchdog — not scd's
internal one — is what fires first). A PATH-shimmed `ollama` executable records every invocation it
receives to a log file. Asserts, on the resulting two rows: row 1 (`ceval-f-timeout`) carries
`terminal=="error"` and `reset_after_timeout==true`; row 2 (`ceval-f-followup`) carries
`reset_after_timeout==false` (the flag is not sticky across the rest of the run); and the `ollama` shim's
log is non-empty and names the entrant's own tag — the reset call actually fired, not merely a field
that says it did.

**Measured while writing this gate, recorded rather than assumed:** a temporary, never-committed patch to
`eval/code_bakeoff.py` (reverted before this commit; `git diff` confirmed empty) implementing exactly
§0a/§2's new contract was built to verify the gate is actually satisfiable, not merely RED-by-construction
— verified GREEN with the reset call wired, then verified RED AGAIN with only the reset call removed (the
named mutant shape, `reset_after_timeout` still `true` on the row but no `ollama` invocation reaching the
shim) — confirming the gate bites the specific defect it names, not a different one.

**RED at authoring, for the correct reason:** `eval/code_bakeoff.py`'s attach-mode CLI has no
`--task-timeout` flag yet (argparse: `unrecognized arguments: --task-timeout 2`, exit 2, 1.6–1.8s —
never a hang, the scripted model's pause lever is never even reached). No mutant written this round —
nothing built yet to mutate (same reasoning `gates/code`'s own first-round amendments use).

**G-CEVAL-g — status/detail are legible, and an errored task's session is closed before the next one's
workspace POST (§1, §2, `24CODE-P50`/`D-C11` item 2).**
`gates/code-eval/g_ceval_g_status_detail_and_close_test.go`. Reuses `G-CEVAL-f`'s own two-task shape
verbatim (`writeCevalFTasks`/`runCevalFDriver`/`writeOllamaStopShim`, same package, never reinvented):
task 1 hangs on the existing `codePauseMarker` until the driver's own `--task-timeout 2` watchdog
severs the SSE read (`terminal=="error"`); task 2 is an ordinary quick probe. `G-CEVAL-f` never looked
at task 2's own `terminal` (only `reset_after_timeout`) — this gate does, and that is the core
property:

1. **The close.** `followUp.Terminal` must be `"answered"`, not `"refused"` — proving the errored
   first task's session was actually closed before the second task's own `/v1/code/workspace` POST,
   rather than left open behind it. **Measured against the real, unmodified driver before writing
   this gate** (recorded in the test file's own header): today this is `"refused"`, the exact run-2
   shape. **Mutant, corrected at acceptance (round r72) after measurement:** reverting ONLY the close
   condition (`if workspace_opened:` back to the pre-fix `if session_id:`) measured **VACUOUS** — the
   SAME commit's belt-and-suspenders `supersedes` retry (the §1/§5 HOLE, believed unreachable through
   this driver's own normal flow) turns out to be reachable precisely when the close is defeated, and
   silently repairs the follow-up POST. Reverting ONLY the retry, with the close fix intact, measured
   **GREEN** as expected (the primary fix alone is sufficient; the retry is a genuine backstop, not a
   crutch for a hole in it). The recorded mutant (`g-ceval-g-close-only-if-session-id.sh`) reverts
   BOTH halves together — the whole of this round's fix absent, reproducing run-2's actual historical
   state — and that is what goes RED. See `REVIEW-CODE-r72.md` for the full measurement.
2. **The schema.** Both rows carry `status`/`detail` as present keys (a `*int`/`*string` pointer
   distinguishes an absent key from a zero/empty value, this gate's own local `cevalGRow`, never
   touching `G-CEVAL-c`'s/`G-CEVAL-f`'s already-frozen row structs for fields only this gate reads).
   The errored row's `detail` is non-empty and names the timeout that actually happened (not merely
   non-empty for an unrelated reason); the follow-up row's `status==200` and `detail==""` — a clean
   success must not carry stale text forward from the task before it.

**RED at authoring, for the correct reason:** the product has no `status`/`detail` keys yet and no
unconditional close — `timedOut.Status`/`timedOut.Detail` are `nil` (absent keys) and `followUp.Terminal`
is the measured `"refused"`. No mutant written this round — nothing built yet to mutate (the `G-CEVAL-f`/
`gates/code`'s own first-round-amendment precedent for this phrasing).

**G-CEVAL-h — the provisioning digest for a multi-layer manifest round-trips through the REAL script
AND the real verifier (`24CODE-P50`/`D-C11` item 3).**
`gates/code-eval/g_ceval_h_provisioning_multilayer_digest_test.go`. Builds two synthetic on-disk
Ollama stores (config + `model` layer only; config + `model` + `projector` layers, the shape
`24CODE-P50`'s own repro names for `gemma4:31b-it-qat`), drives the REAL `scripts/provision-
loadout.sh` as a subprocess against each, and asserts the script's own emitted digest equals the
manifest FILE's own whole-file sha256 AND that the real `inference.(*OllamaStore).VerifyArtefact`
accepts it for that same on-disk artefact — in BOTH shapes, so the multi-layer case cannot pass
merely because every shape happens to. Non-vacuity/mutant: the OLD convention the script's own
header comment says it moved away from (hashing only the `model` layer's blob, not the whole
manifest file) is asserted REJECTED by `VerifyArtefact` on the multi-layer fixture (where that value
differs from the whole-file hash) — proving this gate would catch a regression back to it.

**MEASURED GREEN at authoring, not RED — recorded as a CONTROL, the `G-CEVAL-am`/`g1.3j` precedent
for this shape.** A disposable probe (built, run, deleted before this commit; `git status --porcelain`
confirmed clean before and after) drove exactly this shape before the gate was written: the script
and the Go verifier already agree end to end for a multi-layer manifest, via the whole-manifest-
file-sha256 convention already documented in `scripts/provision-loadout.sh`'s own header. This gate
freezes that property against regression; it is not evidence that `24CODE-P50`'s own live-box
discrepancy (the script's digest vs. what the real Ollama daemon reports as `gemma4:31b-it-qat`'s
own "id") is resolved — see §5's HOLE note below, which this round could not reach from inside the
sandbox (no filesystem access to a real `~/.ollama` or a running Ollama outside this repo).

**G-CEVAL-i — the model-bind wait polls, honours a budget, and never matches the wrong model (§0b,
`24CODE-P55`).** `gates/code-eval/g_ceval_i_boot_wait_test.go`. Needs no live model, no real `scd` — a
deterministic fake `GET /v1/code` endpoint, driving `wait_for_code_serving` directly by loading
`eval/code_bakeoff.py` via `importlib` (this function is not part of any of §1's three frozen entry
points, so there is no CLI surface to drive it through). Three scripted shapes:

1. the endpoint answers `serving:false` for the first few polls, then flips to `serving:true,
   model:<tag>` — `ok=true` well inside the budget, and the endpoint must have received MORE THAN ONE
   request (proof of polling, not a single lucky query).
2. the endpoint always answers `serving:false` — `ok=false` only once `budget_s` elapses, having
   polled more than once, and `last_body` carries what was actually last observed (so a
   `_boot_failure` row's own `note` can name it).
3. the endpoint always answers `serving:true` but names a DIFFERENT model than `tag` — `ok=false` for
   the full budget: "something is serving" alone must never be read as a match.

**Measured while authoring, not assumed — the `G-CEVAL-f`/`G-CEVAL-h` precedent for this shape.** A
temporary, never-committed patch to `eval/code_bakeoff.py` (reverted before this commit; `git status
--porcelain -- eval/code_bakeoff.py` confirmed clean before and after, `git diff` empty) implemented
exactly §0b's contract: verified GREEN on all three subtests. Then, with only `wait_for_code_serving`
replaced by a one-shot query (the EXACT `24CODE-P55` regression — ask once, return immediately)
confirmed RED on all three, each for the specific reason its own assertion names (shape 1: `ok=false`
despite the endpoint having already flipped; shapes 2/3: exactly one request received) — not a
different, accidental failure. The real patch was then discarded, never committed.

**RED at authoring, for the correct reason:** `eval/code_bakeoff.py` defines no `wait_for_code_serving`
at all today — the driver script's own call raises `AttributeError:
module 'code_bakeoff' has no attribute 'wait_for_code_serving'` before any HTTP request is made. No
mutant written this round — nothing built yet to mutate (same precedent every other pre-build
amendment in this file follows).

## §5 Not frozen here (left to the builder, or future amendments)

- How a real (non-gate) run boots/tears down three `codeeval`-tagged `scd` processes in sequence
  (§1's closing note) — the operator's hand runs it once, per `TODO-CODE-EVAL.md`, and no lane sweeps it.
- A dedicated malformed-tool-call scripted shape for `schema_valid_tool_calls` (§2's own HOLE note).
- The summary-table format `eval/code_bakeoff.py` prints at the end of a real run (TODO-CODE-EVAL.md's
  builder bullet) — not wire, not graded by any gate here.
- The `supersedes`-on-still-open-session fallback (§1's amendment, `24CODE-P50`/`D-C11` item 2) is
  deliberately NOT independently gated: once the close above is unconditional, nothing in this
  driver's own normal flow can reach the fallback without first defeating the close it exists to back
  up, so a scripted shape exercising it would have to inject a fault the driver itself never produces.
  Named as a HOLE rather than fabricated. **Confirmed at acceptance (round r72):** this is exactly what
  `G-CEVAL-g`'s own acceptance mutant measured — reverting only the close condition DOES reach and
  reactivate this fallback (it is not unreachable in the absolute sense, only unreachable under this
  driver's own *normal* operation), which is why that single-mechanism mutant came back vacuous and the
  recorded mutant reverts both halves together. The fallback itself stayed uncovered by any NEW gate
  this round — doing so would mean authoring a scripted shape whose only path to the 422-no-refusal-code
  branch is a fault the driver itself never produces, same reasoning as before, just measured instead of
  assumed.
- **`24CODE-P50`'s own live-box discrepancy between `scripts/provision-loadout.sh`'s digest and what
  the real Ollama daemon reports as `gemma4:31b-it-qat`'s own "id"** (`D-C11` item 3). `G-CEVAL-h`
  proves the script and `inference.VerifyArtefact` agree with EACH OTHER for a multi-layer manifest;
  it cannot reach, from inside this sandbox, whatever the LIVE Ollama daemon on the real box reports
  through its own API/CLI for a real multi-layer tag, because nothing here can read `~/.ollama` or
  reach a running Ollama outside this repo. If run-3's provisioning step still disagrees once
  `G-CEVAL-h` is green, the disagreement is not "the script computes the wrong digest" (this gate
  would have caught that) — it is a live-box question for whoever has that access. Named as a HOLE,
  not silently closed.

## §6 Change log

| date | change | reason |
|---|---|---|
| 2026-10-13 | created | `Q-CODE-EVAL`, `TODO-CODE-EVAL.md`, reviewer round r41. All four gates RED for the honest reason (`eval/code_bakeoff.py` and the `codeeval` override file do not exist yet; `CODE_GATE_EVALSTRESS` is not yet a marker `code_gate.go` understands). |
| 2026-10-13 | §0 replaced, §2 gains `bound_model`, §4 G-CEVAL-a rewritten | `24CODE-P31` ruling `24CODE-P30` (prover pass ten, HIGH): the `codeeval`-tagged override's own confirmation route compared a value with itself and could never detect a mis-provisioned `code` capability. The override lever is withdrawn entirely; the driver now confirms the bound model from `GET /v1/code` instead. `g_ceval_a_override_isolation_test.go` is replaced by `g_ceval_a_model_confirmation_test.go`, RED against `71cec7bc5` (the attach-mode driver does not yet read or compare `GET /v1/code`'s `model` field at all). |
| 2026-10-14 | §0a added (new `--task-timeout` flag), §2 gains `reset_after_timeout`, §4 gains `G-CEVAL-f` | `24CODE-P40` (HIGH) / D-14 item 3, `TODO-CODE-EVAL.md`'s 2026-10-14 09:23 amendment — run-1's remaining 39 rows were lost to a dead generation holding the inference slot after a task timeout, with no reset between tasks. `G-CEVAL-f` verified RED for the correct reason (`--task-timeout` does not parse yet); the gate's own satisfiability verified with a temporary, reverted patch (both the fix and the "skip the reset" mutant shape measured, not assumed). No mutant committed this round — nothing built yet. |
| 2026-10-14 | §4 gains `G-CEVAL-h`, §5 gains the live-box HOLE note | `24CODE-P50` (HIGH) / `D-C11` item 3, reviewer round r71 — the provisioning digest for `gemma4:31b-it-qat` (a multi-layer manifest, `model`+`projector`). MEASURED GREEN at authoring (a disposable, pre-commit probe found the real script and the real Go verifier already agree end to end for a multi-layer manifest); committed as a frozen CONTROL with a real non-vacuity mutant (an old-convention per-layer digest is rejected), not a RED-then-fixed unit — `24CODE-P50`'s own live-daemon-vs-file-hash discrepancy is named as a HOLE this sandbox cannot reach, not fabricated as a reproduced defect. |
| 2026-10-14 | §1 gains the unconditional-close amendment + the `supersedes` fallback note, §2 gains `status`/`detail`, §4 gains `G-CEVAL-g` | `24CODE-P50` (HIGH) / `D-C11` item 2, reviewer round r71 — run-2 was 0/8 for both served entrants with nothing in the row saying why, and (independently of the 503 run-2 hit) the driver only closes a task's session via its own terminal `result`, so any task whose result never arrives leaves that session open and the NEXT task's workspace POST `refused`. `G-CEVAL-g` verified RED for the correct reason (measured against the real, unmodified driver via `G-CEVAL-f`'s own two-task shape: the follow-up row is `"refused"` today, `status`/`detail` keys are absent). No mutant committed this round — nothing built yet. |
| 2026-10-15 | **Acceptance mutant pass for `G-CEVAL-g` (round r72), after `8965f9c6a` (BUILDER b70) landed `D-C11` item 2.** Verified GREEN first: `CGO_ENABLED=1 go test -tags gate -count=1 -run TestGCevalG -v ./gates/code-eval/...` PASS (12.1s). **Measured before committing a mutant, not assumed:** reverting only the close condition (`if workspace_opened:` → `if session_id:`) came back VACUOUS — the same commit's `supersedes` retry (§1/§5's own HOLE) is reachable exactly when the close is defeated, and silently repairs the follow-up row. Reverting only the retry, close fix intact, came back GREEN (the retry is a genuine backstop, not a crutch). One mutant committed (`g-ceval-g-close-only-if-session-id.sh`), reverting BOTH halves together — the whole of this round's fix absent: `sh scripts/mutants.sh --apply gates/code-eval/mutants/g-ceval-g-close-only-if-session-id.sh` → RED (caught, the follow-up row stays `"refused"`), GREEN before; tree confirmed clean after restore. §4's G-CEVAL-g entry and §5's HOLE note both amended to record the measurement. `G-CEVAL-g` is DONE. | `24CODE-P50` (HIGH) / `D-C11` item 2 — acceptance step named in `REPORT-CODE-b70.md` §4 / `REVIEW-CODE-r71.md` §6. |
| 2026-10-14 | **Acceptance mutant pass for `G-CEVAL-f` (round 26/r57), after `814e0829b` (BUILDER b55: `--task-timeout` CLI flag, `reset_engine_after_timeout`, `reset_after_timeout` row field) landed D-14 item 3.** Verified GREEN first, against the real fix: `CGO_ENABLED=1 go test -tags gate -count=1 -run TestGCevalF_TimedOutTaskResetsBeforeTheNextOne -v ./gates/code-eval/...` PASS (12.3s). One mutant added: `g-ceval-f-skip-reset.sh` (removes the `reset_engine_after_timeout(model)` call from `run_one_task`'s `if timed_out:` branch, replacing it with `pass` — the dead generation then keeps holding the inference slot, nothing issues `ollama stop <tag>`, exactly run-1's own measured gap). Verified: `sh scripts/mutants.sh --apply gates/code-eval/mutants/g-ceval-f-skip-reset.sh` → RED (caught, the PATH-shimmed `ollama` log stayed empty), GREEN before; tree confirmed clean after restore. `G-CEVAL-f` is DONE. Per `ops/conductor/ADDENDUM.md` §0, no `--verify-applies`/`--apply-all`/`--apply-live` sweep over `gates/code-eval` is run by this role — the operator's hand's next sweep covers it. | `24CODE-P40` (HIGH) — acceptance step named in `REPORT-CODE-b55.md` §6 / `REVIEW-CODE-r56.md` §6: "verify `G-CEVAL-f` GREEN and author its 'skip the reset' mutant." |
| 2026-10-15 | **Round 84: §0b added (new `wait_for_code_serving` function), §4 gains `G-CEVAL-i`.** `24CODE-P55` (HIGH, run-3's `gemma4:31b-it-qat` never served — a single `GET /v1/code` query right after the listener bound, asked before the model finished loading). New file `gates/code-eval/g_ceval_i_boot_wait_test.go`, three subtests (flips-within-budget, never-serving-exhausts-budget, wrong-model-never-matches), driving the new function directly via `importlib` (not part of §1's three frozen CLI entry points). Satisfiability measured with a temporary, never-committed patch (`git status --porcelain -- eval/code_bakeoff.py` clean before and after): the real polling shape went GREEN on all three; replacing it with a one-shot query (the exact `24CODE-P55` regression) went RED on all three, each for its own named reason. RED at authoring for the honest reason: `AttributeError: module 'code_bakeoff' has no attribute 'wait_for_code_serving'`. No mutant committed — nothing built yet. | `ops/conductor/ADDENDUM.md`'s hand note at r83: this round gates `24CODE-P55`'s driver bind-wait gate alongside `24CODE-P62` items 1+2 (`gates/code/CONTRACT.md`'s own round-84 entry), in the SAME round. |
| 2026-10-15 | **Round 86/r86: `24CODE-P55` ACCEPTED against builder b82's commit (`ef023218d`), which wired the already-built `wait_for_code_serving` into `run_entrant`'s boot path (replacing the single `GET /v1/code` query) and added `CODE_SERVE_WAIT_BUDGET_S = 300`.** Re-verified GREEN directly, all three `G-CEVAL-i` subtests: `CGO_ENABLED=1 go test -tags gate -count=1 -run TestGCevalI -v ./gates/code-eval/...` PASS (3/3). One acceptance mutant added, `g-ceval-i-one-shot-query.sh` — reverts `wait_for_code_serving` to the exact pre-fix shape run-3 measured (one `GET /v1/code` query, no poll loop, returning immediately regardless of `budget_s`). Verified: `sh scripts/mutants.sh --apply gates/code-eval/mutants/g-ceval-i-one-shot-query.sh` → RED (all three subtests caught it), GREEN before; tree confirmed clean after restore. `sh scripts/mutants.sh --verify-applies gates/code-eval` → all 14 recorded mutants apply, 0 rot. `24CODE-P55` is DONE. | `ops/conductor/ADDENDUM.md`'s hand note: "Reviewer order: `P54` ... then `24CODE-P62` items 1+2 ... and `P55`'s driver bind-wait gate in the SAME round" (r84's gating round) — this is the acceptance half, following b82's wiring commit. |
