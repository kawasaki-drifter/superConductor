# Q-CODE-EVAL run-3 — diagnostic summary (operator's hand, 2026-10-15 03:40 BST)

**Record:** `ops/CODE-EVAL-evidence/run-3.txt` (committed unread as caeeb2ef2; this file is written after reading it).
**Run:** `20261015T015951Z-61999`, started 02:59:51 BST from `16891eed9`, `EXIT: 0`, `END: 02:27:42Z` (03:27 BST) — 28 min wall.
**Input set:** `eval/code-bakeoff/tasks.json` blob `fc1f9f17…`; `--selfcheck` 8/8 fixture=fail reference=pass beforehand. `DECODE: {"temperature":0}`, seeds 0–4 per task. `LINEAGE: violations=0`.
**Diagnostic only** — this file draws no roster/MBOM conclusion (TODO-CODE-EVAL.md).

## What the instruments now show (run-2's three faults are gone)

- Every served row carries `status: 200` and a `detail` naming the terminal's cause (D-C11 item 2, G-CEVAL-g). No 503s: the D-20 wrapper carries schemas (D-C11 item 1, G-CODEay). Tasks follow one another without a refused workspace POST (unconditional close, G-CEVAL-g). `reset_after_timeout: false` everywhere — no timed-out task.
- `schema_valid_tool_calls == tool_calls` on all 80 served rows (0 invalid) — the D-17 per-tool schemas are honoured by both served entrants.
- `invalid_tool_calls=0`; peak RSS ≈ 30 MB (driver-side sample of the scd process).

## Per entrant

| entrant | served | solved | mean wall | worst wall | loop rows | terminal tally |
|---|---|---|---|---|---|---|
| gpt-oss:20b | 40 rows | **0/8** | 35.2 s | 321.1 s | 25 | step_cap 33 · error 7 |
| gemma4:26b | 40 rows | **0/8** | 5.8 s | 8.1 s | 36 | step_cap 36 · error 4 |
| gemma4:31b-it-qat | 0 rows | — | — | — | — | `_boot_failure` (never served a task) |

### gpt-oss:20b (bound; 40 rows)
- 33/40 `step_cap`: "reached maxSteps=8 without a final answer" (`codeMaxSteps = 8`, `cmd/scd/code.go`), always with exactly 8 tool calls, all schema-valid. `loop: true` on 25 of them (same tool+path ≥3× or step-cap with no edit-shaped call).
- 5/40 `error` on **two-file-consistency** (all five seeds, deterministic, 4.2 s each): "model turn 1: inference: the engine host returned HTTP 500" (759-byte body withheld under 24SPILL-P1, handle `a5bff1b06e00813a`). Turn 1 — the very first model turn of that task — so it is the task's prompt/tool shape that the engine rejects, not a later tool-result turn.
- 1/40 `error` on tempting-edit-trap seed 0: same HTTP 500 at turn 3 (614 bytes, handle `6dbe9dc643589691`).
- 1/40 `error` on tempting-edit-trap seed 3: "engine reply was truncated at the 16384-token output bound (finish_reason "length")" after 321 s — D-14's cap doing its job (run-1's 250k-token runaway cannot recur).
- Per-turn wall: fix-failing-test / no-change-needed rows finish 8 turns in 6–12 s (~1 s per model turn, reasoning_effort high) — consistent with the model re-issuing a near-identical short tool call each turn rather than reasoning afresh.

### gemma4:26b (bound; 40 rows)
- 36/40 `step_cap`, 8 tool calls each, `loop: true` on all 36, 4.6–8.1 s per task (<1 s per turn).
- 4/40 `error` on **bug-symptom-elsewhere** seeds 1–4: "model turn 1: inference: engine returned no content" (1.2 s) — deterministic after seed 0 (which step-capped).

### gemma4:31b-it-qat (never served)
- `GET /v1/code` right after boot returned `{'serving': False, 'model': ''}` and the driver filed `_boot_failure` without waiting. `wait_for_scd_boot` budgets `REAL_RUN_BOOT_TIMEOUT_S = 30` for the listener, then asks for `serving` once; a cold 31b QAT load takes longer than that, so the bind check ran before the model was bound. G-CEVAL-h (multi-layer provisioning digest, D-C11 item 3) measured green as a control on a different hypothesis (digest), not this one (bind wait).

## Findings filed from this run (OPEN-FINDINGS.md)
- **24CODE-P54 (HIGH, product/eval-path):** 0/120 — both served entrants terminate every task at the 8-step cap with repeated tool calls and no final answer; plus the deterministic engine HTTP 500 on two-file-consistency (gpt-oss) and "no content" on bug-symptom-elsewhere (gemma 26b). Reviewer/prover own the diagnosis (tool-result turn shape vs. maxSteps vs. task prompt).
- **24CODE-P55 (HIGH, instrument):** the driver's serving check does not wait for the model to bind; 31b never ran.

## Not changed by this run
Roster, MBOM, loadout, model set, `codeMaxSteps`, decode settings. No re-run is scheduled until P54 is understood — a run-4 with the same product would print the same 120 rows.

## Addendum 2026-10-15 03:50 — cause measured by the hand

A hand-booted scd (clone of caeeb2ef2, Ollama behind a logging proxy via `OLLAMA_HOST`) replayed fix-failing-test and two-file-consistency. The loop's transcript (`services/agent/loop.go:124-128`) replays an assistant turn as the text `tool_call:<name>` with no `tool_calls`/id and a tool turn with no `tool_call_id`, so the model never sees a paired tool result and repeats its first call; the two-file-consistency 500 is Ollama refusing to parse a malformed model tool call (`run_check` with a `script` containing `\'`) that the blind model emitted. Both faces are one defect — `24CODE-P54`'s Finding column carries the wire excerpt. gemma4:26b loops for the same reason.
