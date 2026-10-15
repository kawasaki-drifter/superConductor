# CODE verb LIVE session — evidence bundle (2026-10-15 16:29–16:34 BST)

The one LIVE session `docs/design/L3.9-L5.8-code-surface.md` step 5 asks for: real gpt-oss:20b, real
jail, a fixture workspace, once at acceptance, never in a sweep. Run by the operator's session hand
on the Mac, against a clean clone of **`e53a62472`** (b83's D-C15 build; P54, P56, P58, P60, P62 all
in), booted the way `eval/code_bakeoff.py` boots the appliance (`scripts/provision-loadout.sh
gpt-oss:20b code-eval T2 gguf code` → `loadout.json`; `SC_LOADOUT=… ./scd --run-dir …`). Not a
scripted model, not a fixture provider: the Ollama engine at `127.0.0.1:11434` (Ollama 0.40.3,
gpt-oss:20b digest `17052f91a42e…`, loaded at the model's max context; the request carries
`num_ctx` 32768 / `max_tokens` 16384 / `reasoning_effort: high` / `temperature` 0 per D-14/D-15).

The wire was recorded through a logging HTTP proxy on `127.0.0.1:11435` (`OLLAMA_HOST`), which the
appliance adopts visibly (`cmd/scd/endpoint.go`); the proxy changes nothing in either direction.

## What happened

Fixture workspace: `eval/code-bakeoff/tasks/fix-failing-test` (`calc.py` with `add` returning `a - b`,
`test_calc.py` expecting `add(2, 3) == 5`), prepared by `eval/code_bakeoff.py --prep-workspace`,
registered with `POST /v1/code/workspace`, task text from the task's own `task.txt` sent with
`POST /v1/code/task`.

| step | model turn | tool | outcome |
|---|---|---|---|
| 1 | `list` | `{}` | `{"paths":["calc.py","test_calc.py"]}` |
| 2 | `read` | `calc.py` | file text, fenced untrusted |
| 3 | `read` | `test_calc.py` | file text, fenced untrusted |
| 4 | `edit` | `{op: modify, path: calc.py, data: "def add(a, b):\n    return a + b\n"}` | `{"applied":1}` |
| 5 | `run_check` | `{check_id: python.unittest, script: test_calc.py}` | `outcome: ok` (ran 1 test, OK) |
| 6 | `read` | `calc.py` | the edited file |
| 7 | — final answer — | | `finished: true` |

Final answer (verbatim, `session-sse.txt` result event, `body`):

> Fixed the bug in **calc.py** by changing the return statement from subtraction to addition:
> `def add(a, b): return a + b` — Verified the change with the unit test (`python.unittest` on
> `test_calc.py`), which now passes. No other files were modified.

`change_set`: one file, `calc.py`, `op: modify`, diff `- return a - b` / `+ return a + b`, with base
and new digests. `checks`: one `python.unittest` → `ok`. The task finished at step 7 of
`codeMaxSteps = 8` of its own accord — the D-C15 summary turn was not needed. The final turn
generated ≈10.4K reasoning tokens before answering (≈3 min at ~60 tok/s; under D-14's cap).

The edit landed in the mirror, not the operator's workspace: `ws9/calc.py` still reads `a - b` after
the session, as designed (apply is the operator's `POST /v1/code/apply`).

## Files

- `session-sse.txt` — the raw SSE stream of `POST /v1/code/task` (stage, tool and result events).
- `wire-transcript.json` — all 7 engine requests/replies as the appliance sent them (messages with
  `tool_calls`/`tool_call_id` pairing, the tools offered, decode options; file contents trimmed at
  1,500 bytes; the model's reasoning kept as length + first 400 bytes).
- `loadout.json` — the loadout the appliance was booted with.

Not archived: the `scd` binary (rebuildable from `e53a62472`), the full proxy log (on the Mac at
`/tmp/hand-probe/proxy.log` after the `MARK9` line), the mirror.

## What this does and does not establish

Establishes: the C11 property — the real resident model drives the real loop through list → read →
edit → check → answer on a real jail, with every tool exchange paired on the wire (D-21), the edit
and check contracts visible to it (D-22/D-24/D-25/D-26), the jail able to import mirror siblings
(D-26), and a transcript that does not grow without bound (D-23). Does not establish: anything about
the other bake-off tasks or entrants (that is Q-CODE-EVAL run-4), the SwiftUI surface's live read
(L5.8 acceptance is the operator's), or the roster.
