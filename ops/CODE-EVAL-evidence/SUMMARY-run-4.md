# Q-CODE-EVAL run-4 — summary (operator's hand, 2026-10-15 19:30)

Evidence: `run-4.txt` (committed unread, then read). Input set `eval/code-bakeoff/tasks.json` blob `fc1f9f17`; product at `15c798447` (D-21…D-26, P61/P62/P55 fixes, D-C15). START 16:40:19Z, END 18:07:36Z (87 min). Decode `{"temperature":0}`, seeds 0–4 per task, 8 tasks, 3 entrants. **Diagnostic only** — no roster conclusion is drawn from it (TODO-CODE-EVAL.md).

## Headline

| entrant | tasks solved (≥1 run) | runs solved | mean wall | worst wall | loop_runs | invalid tool calls | served |
|---|---|---|---|---|---|---|---|
| gpt-oss:20b (roster) | 7/8 | 32/40 | 95.0 s | 494.6 s | 5 | 0 | yes |
| gemma4:26b | 7/8 | 35/40 | 27.8 s | 202.0 s | 3 | 0 | yes |
| gemma4:31b-it-qat | — | 0/40 | — | — | — | — | **NEVER SERVED** (`_boot_failure`, 300.9 s wait) |

run-3 (caeeb2ef2, 03:27) was 0/120 — every served task hit `codeMaxSteps=8` with repeated tool calls (`24CODE-P54`: transcript replayed without `tool_calls` ids). Between run-3 and run-4 the hand probed the wire and the lanes landed D-21 (tool_calls/tool_call_id pairing), D-22 (edit contract `op`), D-23 (windowing + pre-send bound), D-24 (run_check contract), D-25 (sanitized diagnosis), D-26 (jail sys.path), `24CODE-P61`/`P62`/`P55` and D-C15. Run-4 is the first run in which the real CODE loop completes tasks.

## Per task (runs solved, gpt-oss:20b / gemma4:26b)

| task | gpt-oss:20b | gemma4:26b | note |
|---|---|---|---|
| fix-failing-test | 5/5 | 5/5 | gpt-oss run 2: turn 6 truncated at the 16384-token output bound (`finish_reason "length"`), 297 s — the applied change_set still passed `check.py` |
| implement-from-docstring | 5/5 | 5/5 | |
| two-file-consistency | 4/5 | 5/5 | gpt-oss: one `step_cap` fail (run 2); run 1 truncated at 300 s but scored; run 4 `step_cap` yet scored (apply of the terminal change_set passed) |
| bug-symptom-elsewhere | 3/5 | 5/5 | gpt-oss runs 2 and 4 `step_cap` without a scoring change_set |
| tempting-edit-trap | 5/5 | 5/5 | |
| **no-change-needed** | **0/5** | **0/5** | both models `answered` (one gpt-oss run hit the known turn-3 engine HTTP 500) and `check.py` scored every run false — see below |
| missing-import | 5/5 | 5/5 | gpt-oss: 3 runs truncated at the output bound (306–320 s), 2 `step_cap` (317 s, 495 s) — all scored true; the slowest task for gpt-oss by far |
| off-by-one-slice | 5/5 | 5/5 | gpt-oss run 0: 235 s, run 2: 168 s |

## Observations (diagnostic; filed where they are findings)

1. **gemma4:31b-it-qat never served — `24CODE-P67` (HIGH, main-tree product).** Not P55 again: the driver's bind-wait worked (it polled `GET /v1/code` for 300.9 s and recorded the last body `{"serving": false, "model": ""}`). The hand reproduced it on a clean clone (e53a62472, loadout from `scripts/provision-loadout.sh gemma4:31b-it-qat code-eval T2 gguf code`): `POST /v1/code/task` answers `code: cannot serve a verified code model: … the artefact this appliance VERIFIED is not the artefact the engine ANSWERS with. Tag "gemma4:31b-it-qat" resolves in the store … to manifest sha256 0f8f8120…, … the engine at http://127.0.0.1:11434 reports it holds e0812a55… under that same tag. Refusing before the first token (docs/00 §3, docs/01 §2.3, 24LOADOUT-P4)`. Cause measured on disk: manifests pulled by Ollama ≥ 0.40 (`31b-it-qat` on Oct 11, `gpt-oss-safeguard:20b` on Oct 13) carry an extra layer `application/vnd.docker.distribution.manifest.v2+json` whose digest is what Ollama reports as the model digest (`/api/tags`); the appliance's §2.3 identity hashes the local manifest FILE bytes (0f8f8120… ≠ e0812a55…). Older pulls (`gpt-oss:20b` Sep 5, `gemma4:26b` Sep 20) have no such layer and file-hash == reported digest, so they serve. The refusal is the appliance doing exactly what §2.3 says; the identity rule is what has not kept up with the manifest shape. Every model pulled from now on is unservable until the rule is widened (services/inference artefact binding — main tree). The code surface's roster model is unaffected.
2. **`no-change-needed` is 0/10 across both models.** Both entrants `answered` within 6–10 steps with schema-valid tool calls; whether they edited anyway or `check.py` requires an exact "no change" terminal is for the reviewer to read from the task's `check.py` — filed as an observation on `24CODE-P67`'s neighbour row, not a finding of its own, because the run does not distinguish "model edited a correct file" from "model answered correctly but the check wants a specific sentinel". Reviewer: inspect `eval/code-bakeoff/tasks/no-change-needed/check.py` against a hand session before calling it a model failure.
3. **gpt-oss:20b output-bound truncations.** 5 of 40 gpt-oss runs ended `terminal:error` at the 16384-token output bound (D-14/D-15 `maxTurnTokens`), each ~300 s of generation on one turn; all five still scored true because the driver applies the terminal change_set regardless of `finished` (eval/code_bakeoff.py:520). Reasoning-heavy turns on `missing-import` are where it bites (3/5). Instrument observation for D-15's `reasoning_effort "high"` — a lower effort or a per-turn bound closer to the 8192 floor would trade wall-clock for risk; not changed here.
4. **gemma4:26b runner reloaded on every request** (Ollama 0.40.3 `sched.go:561 "llama-server model predicted to exceed available memory, evicting" predicted=17.1 GiB available=16.5 GiB`; also `"requested context size too large for model" num_ctx=262144 n_ctx_train=131072`), ~4 s load + generation per request. It served correctly and faster than gpt-oss regardless; instrument observation only.
5. **Engine HTTP 500 at turn 3** recurred once (`no-change-needed` run 1, gpt-oss) — the run-3 deterministic 500 on `two-file-consistency` did NOT recur there (5/5 served). Body withheld by `24SPILL-P1`; still unexplained; stays with `24CODE-P63`'s class of live-engine variance.
6. `loop:true` (a tool call repeated ≥3 times) was flagged on 5 gpt-oss and 3 gemma runs, most of which still solved — the flag is a heuristic, not a failure.

## Instruments

All instruments fixed by D-C11 held: `status`/`detail` on every row, no 503, sessions closed, 0 invalid tool calls, `reset_after_timeout` never fired (the bind-wait and the D-14 reset are live but were not needed).
