# TODO-CODE-EVAL — the code-model bake-off instrument (`Q-CODE-EVAL`)

Operator-directed, 2026-10-13 15:30 (the operator's session hand, under the operator's word of 12 Oct
07:40). Spec: `BUILD-QUEUE.md` `Q-CODE-EVAL`; `docs/design/L3.9-L5.8-code-surface.md` "Units and order",
step 6; the runner's frozen surface, `gates/eval-runner/CONTRACT.md`. The question the instrument answers
is one sentence: **through THIS agent, as served on THIS machine, which resident model finishes more
tasks, and at what cost?** It is diagnostic. It changes no roster and no lane draws a roster conclusion
from it.

## What is fixed (do not re-decide)

1. **The agent under test is the product's.** The loop, the tool set, the step cap, the jail, the mirror
   and the decode settings are `cmd/scd` and `services/codeagent` as built. The ONLY thing the instrument
   varies is which resident model the `code` capability is bound to.
2. **The model is varied by provisioning, and the binary under test is the ordinary one** (as amended
   by `24CODE-P31`). A loadout whose `code` entry is the entrant, made by
   `scripts/provision-loadout.sh`, is how any roster entry is bound; the bake-off uses that and nothing
   else. There is no eval-only build tag, setting or route in `cmd/scd`. The first version of this item
   prescribed a `codeeval`-tagged override; what was built from it bound nothing, and it is withdrawn.
3. **Entrants:** `gpt-oss:20b`, `gemma4:26b`, `gemma4:31b-it-qat`. All resident. No pull. If
   `scripts/eval-run.sh` refuses an entrant on lineage, file a `D-C` item with the refusal text and carry
   on with the other two; do not work round the runner.
4. **Five runs per task per model, at least.** The product's decode settings, unchanged, including
   whatever it does about a seed. The five runs measure the product's own run-to-run spread. A row does
   not carry a seed the driver did not apply (`24CODE-P31`).
5. **Per run the instrument records:** task id, entrant, the model the instance itself reported bound
   (`GET /v1/code`, read just before the task), run index; task success (the task's own
   executable check, run by the driver after the agent stops, never by the model); terminal state
   (answered · step cap · error · refused); steps used; tool calls issued and how many were schema-valid;
   a loop flag (the same tool call with the same arguments three times, or the step cap reached with no
   edit); wall clock; peak resident memory of the model runner, sampled, with the sampling interval
   written down.
6. **Committed before graded** (the runner's EV2). The task set and the reference solutions are in `HEAD`
   before any run exists. Evidence goes under `ops/CODE-EVAL-evidence/`.
7. **Checks are Python** — v1's only check toolchain.

## Reviewer (authors the exam; first)

- `gates/code-eval/CONTRACT.md`, then gates, RED first:
  - **G-CEVAL-a — the driver proves which model it measured** (as amended by `24CODE-P31`, which has the
    three arms). Attach mode compares the entrant it was given with the `model` field of `GET /v1/code`;
    a mismatch refuses the entrant and writes a row naming both. And the product carries no eval lever:
    the withdrawn route answers `404` and the withdrawn setting's name is not in the binary.
  - **G-CEVAL-b — a task's check discriminates.** For every task: the check FAILS on the untouched fixture
    and PASSES with the reference solution applied. Driven by the driver's self-check mode, no model.
  - **G-CEVAL-c — the record is whole.** A scripted-model run (the `docs/08` §3 carve-out) through the
    driver yields one row per task × run with every field of item 5 present and plausible (a run that hit
    the step cap says so; a scripted repeat sets the loop flag).
  - **G-CEVAL-d — the model never sees the answer.** The reference solutions and the check's hidden
    assertions are not inside the workspace handed to the agent.
- **The task set**, `eval/code-bakeoff/tasks/<id>/`: a fixture workspace, the task text, the check, and
  a reference solution kept outside the workspace. Eight to twelve tasks. Each is solvable inside the
  product's step cap by the reference solution in three edits or fewer. Spread them: repair a failing
  test; implement a function from its docstring and tests; a change that must touch two files
  consistently; a bug whose symptom and cause are in different files; a change where one tempting edit
  breaks an existing test; one task whose honest outcome is "no change needed", checked as such. Small
  files, standard library only.
- The registry entry (`eval/registry.json`, id `code-bakeoff-v1`) once the driver's path is known.
- Mutants for the four gates; verify each one individually.

## Builder (after the gates are RED)

- Remove the `codeeval` composition, its stub and the hook in `cmd/scd/main.go` (`24CODE-P31`).
- `eval/code_bakeoff.py`, the driver the registry names: for each entrant, each task, each run — copy the
  fixture to a fresh directory, open that copy as a workspace through the real wire, send the task, let the agent finish, apply its change
  set, run the task's check, close the session, write the row. A `--selfcheck` mode that needs no model
  (G-CEVAL-b). A summary table per model at the end: tasks solved of N on a majority of runs, mean and
  worst wall clock, peak memory, loop count, invalid-tool-call count.
- Report what was NOT built.

## A separate context verifies the task set

The builder's `--selfcheck` over every task is the first verification (the reviewer wrote the tasks; the
builder did not). The prover's next pass reads the task set for a check that passes for the wrong reason.

## The run (the operator's hand, not a lane)

`sh scripts/eval-run.sh --eval code-bakeoff-v1 --out ops/CODE-EVAL-evidence/run-1.txt` with the loop
paused. The hand commits the evidence unread, then the summary. No lane starts the run.

**Amended 2026-10-13 16:15, operator's hand — the no-argument mode IS the real run, and the builder writes
it.** `gates/code-eval/CONTRACT.md` §5 left "how a real run boots three instances" to the hand; the hand
rules it here so the sanctioned runner is the whole route. `scripts/eval-run.sh` executes the registered
script with NO arguments, appends its stdout and stderr to the one evidence file, and blackholes every
proxy except Ollama's. So, builder — invoked with no arguments, `eval/code_bakeoff.py`:

1. Works in a clean clone of `HEAD` under a scratch directory outside this tree (as the LIVE gates do),
   and builds `scd` there the ordinary way, with no extra tag (`24CODE-P31`).
2. For each registered entrant, in order, one at a time: provisions and boots that binary the way
   `scripts/run.sh` does (same sequence, a scratch run directory, a free loopback port), from a loadout
   whose `code` entry is that entrant; confirms `GET /v1/code` reports serving AND names that entrant as
   its `model`, refusing the entrant otherwise; drives every task five times in attach mode; stops the
   instance, removes its run directory, and unloads the model before the next entrant, so peak memory
   is per model.
3. Prints the rows (one JSON object per line), then the summary table, to stdout.

Rules for that mode: it reaches its own loopback instance with no proxy, whatever the environment says.
It never touches a running appliance, this tree's or the main tree's `.run/`, `/Applications`, or the
model store beyond reading it; it pulls nothing; `scripts/run.sh`'s behaviour for an ordinary run does
not change. An entrant that fails to boot or bind is written as a row saying so and the run goes on to
the next. A single task run that exceeds ten minutes is stopped and recorded as `error` with that
reason; no other limit is added to the product's own. Report what was NOT built and what was not tried
against a real model (the builder does not start a real-model run to find out — `--selfcheck` and the
gates are its evidence; the first real run is the hand's and is expected to shake out boot problems).

## Amendment 2026-10-14 09:23 (operator's hand, from run-1 ABORTED — `24CODE-P40`)

Run-1 was aborted at 09:20: the `gemma4:26b` entrant's first turn ran ~100 minutes and 250k tokens on a single
`/chat/completions` request after the driver's ten-minute watchdog had closed the client, because Ollama's
non-streaming path does not stop a generation when the client goes, and the product sends no `max_tokens`.
Two things change, both the builder's:

1. **Reset after timeout.** When a task run is stopped by the ten-minute limit, the driver issues `ollama stop <tag>`
   for THAT entrant's tag before starting the next task, waits for `/api/ps` to no longer list the tag (bounded,
   30 s), and records `"reset_after_timeout": true` on the stopped task's row. This is the one `ollama` command the
   driver may issue mid-run; it never stops a tag it did not bind. Gated as G-CEVAL-f with a scripted shape.
2. **The product bound comes first.** `24CODE-P40`'s D-14 (`max_tokens` = `maxTurnTokens` on every Turn;
   `finish_reason:length` is a Turn error) lands in the product before run-2; the driver does not add a second
   cap of its own ("no other limit is added to the product's own" stands).

Run-2 uses a fresh `--out` (`ops/CODE-EVAL-evidence/run-2.txt`); run-1's files stay as the record of the defect.
A model that hits the cap in run-2 scores a fail on that task — that is evidence about the entrant, not an
instrument fault.

## Builder amendment 2026-10-14 (round b55) — D-14 items (1)–(3) landed, `G-CODEak`/`G-CODEal`/`G-CODEam`/`G-CEVAL-f` GREEN

`services/inference/ollama.go`: `chatRequest` gains `max_tokens` from the frozen `maxTurnTokens = 2048`
constant (arithmetic recorded at `docs/07-APP-API.md`'s Code section); a `finish_reason:"length"` reply is
now a Turn error, never parsed as a Step. Item 3 confirmed already correct (`NewRequestWithContext`) —
`G-CODEam` is the control gate for that property, unchanged by this round.

`eval/code_bakeoff.py`: attach-mode's CLI gains `--task-timeout <seconds>`, threaded into `run_one_task`'s
existing `task_timeout_s` parameter; the real-run path (`run_entrant`) already passed one
(`REAL_RUN_TASK_TIMEOUT_S`) and is unaffected. Every row now carries `reset_after_timeout` (true only on
the row whose own watchdog fired). On a timeout, before the function returns, `reset_engine_after_timeout`
issues `ollama stop <model>` and polls `/api/ps` (bounded 30s, returns immediately if the host cannot be
asked at all — a gate's scripted fixture has no real Ollama daemon to confirm against) until the tag is no
longer reported loaded.

Builder's own holes for the reviewer's acceptance round: `maxTurnTokens`'s derivation is tied to the
gates' own scripted-corpus ceiling (1,638 bytes, `gates/L3.8`'s X10 composed-prose question — the widest
real combined-topic question any committed gate drives), ×4 headroom, rounded to 2048 — the prover's own
next-actionable item in `REVIEW-CODE-r56.md` §6 already names checking this is large enough for a real
task's legitimate claims JSON, which this round could not measure without a live model.

## Amendment 2026-10-14 (round r71, `24CODE-P50`/`D-C11` item 2) — `status`/`detail` rows, unconditional close

Run-2 was 0/8 for both served entrants in ~10ms per row, and the row itself said nothing about why —
the first row's real cause (a 503 at the task POST, `24CODE-P50` item 1, fixed separately) was legible
only by re-running with a debugger attached. Independently of that fix, `run_one_task` only closes the
session it reads back from the task's own terminal `result`; any task whose result never arrives (a
non-200 at the `/v1/code/task` POST, an `error` SSE event, or the driver's own `--task-timeout`
watchdog severing the SSE read) leaves that session open, and the next task's own
`POST /v1/code/workspace` comes back `refused` — the same void-run shape, reachable without the 503 at
all (measured via `G-CEVAL-f`'s own two-task shape, reviewer round r71).

Two things, both the builder's, gated as `G-CEVAL-g` (`gates/code-eval/CONTRACT.md` §1/§2/§4):

1. **Every row carries `status`/`detail`** (CONTRACT.md §2's exact definitions — the HTTP status of
   the call that actually determined `terminal`, and the first 300 bytes of the refusal body / SSE
   `error` message / driver's own synthesized reason, `""` on an ordinary success). Both keys present
   on every row, never omitted.
2. **The driver closes the session it opened after EVERY task**, regardless of `terminal` — by the
   session id the terminal `result` named when one arrived, or otherwise by re-reading the currently
   open session from `GET /v1/code`'s own `session` field — before `run_one_task` returns, so the next
   task's own workspace POST always meets a clean slate. A workspace POST that still finds a session
   open anyway names it in `supersedes` as a defensive fallback (not independently gated, CONTRACT.md
   §5's own HOLE note — unreachable through this driver's normal flow once item 2 above is
   unconditional).

Order: this item, item 3 below (or in the same arc), then `24CODE-P51`'s `data:null` subtest
(`D-C10`), then the hand halts, re-sweeps `gates/code-eval` + `gates/code`, and starts run-3.

## Amendment 2026-10-14 (round r71, `24CODE-P50`/`D-C11` item 3) — provisioning digest for multi-layer manifests

Run-2's third entrant, `gemma4:31b-it-qat`, never served a single task: `D-C11`'s own repro reported
`scripts/provision-loadout.sh` computing digest `0f8f81209e21…` for it while Ollama's own manifest id
is `e0812a55773b…` (that manifest carries a `projector` layer; the two single-layer entrants agreed
with Ollama, which is why only this one entrant's roster entry came up empty).

**Measured this round, before gating anything (reviewer round r71, `G-CEVAL-h`): the hypothesis that
the SCRIPT computes the wrong digest for a multi-layer manifest does not reproduce.** A disposable
probe built a synthetic multi-layer (`model`+`projector`) manifest under a temp store root, ran the
real `scripts/provision-loadout.sh` against it, and fed its own emitted digest to the real
`inference.VerifyArtefact` over the same fixture — it was ACCEPTED, via the whole-manifest-file-
sha256 convention the script's own header already documents ("Generalised from the old single
image.model-layer digest..."). `G-CEVAL-h` freezes this as a CONTROL (with a real mutant: an
old-convention per-layer digest IS rejected on the multi-layer fixture, proving the gate is not
vacuous), rather than gating a defect that could not be reproduced inside this sandbox.

**So there is no builder work identified by this round for item 3.** `0f8f81209e21…` vs.
`e0812a55773b…` is therefore most likely NOT "the script hashes a multi-layer manifest wrong" — it
is a question about what the LIVE Ollama daemon on the real box reports as a tag's own "id" (via its
API/CLI) versus what the on-disk manifest FILE hashes to, which this sandbox has no way to read
(`~/.ollama` and any running Ollama are both outside this repo and outside this harness's reach).
If run-3's provisioning step still fails on this entrant once `G-CEVAL-g`/`24CODE-P51` land, whoever
has real-box access should compare the live daemon's reported digest directly against
`sha256(<the real manifest file's bytes>)` — if THOSE two disagree, the question is about Ollama's
own on-disk/API consistency, not this product's script, and is a `D-C` item of its own, not a retry
of this one.
