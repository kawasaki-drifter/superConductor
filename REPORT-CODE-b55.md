# REPORT-CODE-b55 — `24CODE-P40`/D-14 items (1)-(3): `maxTurnTokens`, the `finish_reason:"length"` Turn error, the driver's reset-after-timeout

**Tree:** `surface/code`. **Phase:** builder, round 55. **Starting point:** `2bc1fe939` (REVIEWER r56:
`REVIEW-CODE-r56.md`, gates `G-CODEak`/`G-CODEal`/`G-CODEam` (`gates/code`) and `G-CEVAL-f`
(`gates/code-eval`), RED/control-GREEN per D-14) at `HEAD` when this round began.

## 1. Which work this is

Per `ops/conductor/ADDENDUM.md` §0 (amended 2026-10-14 09:23): `24CODE-P40` is the FIRST obligation in
this tree. `REVIEW-CODE-r56.md` §6 named the builder's next actionable work directly: land D-14 items
(1)-(2) in `services/inference/ollama.go`, `docs/07-APP-API.md`'s arithmetic record, item (3) in
`eval/code_bakeoff.py`, and the `TODO-CODE-EVAL.md` amendment. Confirmed directly before starting: all
four gates named in r56 were in the state r56 recorded (`G-CODEak`/`G-CODEal` RED, `G-CODEam` GREEN as a
control, `G-CEVAL-f` RED on `--task-timeout` not parsing).

## 2. What I built

**`services/inference/ollama.go` — D-14 items (1) and (2).**

- `chatRequest` gains `MaxTokens int `json:"max_tokens"``, set from a new frozen constant
  `maxTurnTokens = 2048`, sent on every `Turn` call (item 1). **The arithmetic, measured, not guessed:**
  I added a disposable `cmd/scd/zz_measure_turn_test.go` (deleted before this commit, never a gate) that
  called the real `scriptedModel.Turn` (ask/report) and `codeScriptedModel.Turn` (code) with every
  existing gate question I could find referencing the ask/report scripted corpus's topic keywords
  (`convoy`/`unbacked`/`miscased`/`projection`/`upgrade`/`frameclass`), and printed `len(step.Final)`.
  The single largest output any REAL, already-committed gate test drives is 1,638 bytes
  (`gates/L3.8/g_l38_x10_composed_prose_test.go`'s `l38ComposeQuestion`, which combines three of those
  topics in one real question) — I did not use the larger, 2,388-byte figure from feeding the scripted
  model a contrived question containing all six topics at once, since no committed gate actually asks
  that. 1,638 bytes ≈ 410 tokens at a 4-bytes/token heuristic; ×4 headroom is 1,640, rounded up to 2048.
  Recorded in full at `docs/07-APP-API.md`'s Code section (CONTRACT.md is the reviewer's, not touched).
- `chatResponse`'s choice struct gains `FinishReason string `json:"finish_reason"``. `Turn` now checks
  it immediately after the `cr.Error` check and before the empty-content check: `finish_reason=="length"`
  returns a Turn error naming the bound, never `agent.Step{Final: ...}` — including when the content
  happens to be syntactically complete JSON (item 2).
- Item (3) needed no code change — confirmed again this round that `Turn` already builds its request
  with `http.NewRequestWithContext(ctx, ...)`, exactly as r56 measured; `G-CODEam` is the control proving
  this, unchanged.

**`eval/code_bakeoff.py` — D-14 item (3), `G-CEVAL-f`.**

- `--task-timeout <seconds>` added to the attach-mode argparse CLI (`type=float`, optional), threaded
  into `cmd_run`'s `run_one_task(..., task_timeout_s=args.task_timeout)` call. `run_entrant`'s real-run
  path already passed `task_timeout_s=REAL_RUN_TASK_TIMEOUT_S` and needed no change.
- `run_one_task`'s `timed_out` flag (previously scoped only inside the inner `else` branch) is now
  initialized at the top of the function alongside `terminal`/`reason`/etc., so it is always defined for
  the final row regardless of which branch (refused/error/answered) was taken.
- New `reset_engine_after_timeout(tag)`: runs `ollama stop <tag>` (subprocess, 30s bound, exceptions
  swallowed — the driver cannot make a dead `ollama` binary exist), then polls a new `ollama_ps_tags()`
  helper (reads `GET /api/ps` off `OLLAMA_HOST`, the same host `unload_model` already targets) until
  `tag` is no longer reported loaded, bounded at 30s total. `ollama_ps_tags()` returns `None` (not `[]`)
  when the host cannot be asked at all, which `reset_engine_after_timeout` treats as "nothing more to
  confirm" rather than looping the full 30s against an unreachable host — load-bearing for the gate's own
  scripted fixture, which has no real Ollama daemon behind it.
- Called from `run_one_task` the instant `timed_out` is known true (before `wall_clock_s` is sampled),
  with `model` as the tag — satisfies CONTRACT.md §0a's "before the loop proceeds to the next task or
  run in this SAME invocation" by construction, since `run_one_task` always completes (including the
  reset) before `cmd_run`'s/`run_entrant`'s loop advances to the next id.
- Every row now carries `reset_after_timeout` (`timed_out`'s value) — present on every ordinary row;
  `boot_failure_row` gains the same key, `False`, for the same "every §2 key anyway" reason its own
  comment already states for its other placeholders.

**`TODO-CODE-EVAL.md`** — appended a dated builder amendment (not a rewrite of the operator's hand's
09:23 amendment above it) naming what landed and restating the arithmetic.

## 3. Measurement

```
CGO_ENABLED=1 go build ./...                                                          clean
gofmt -l services/inference/ollama.go                                                 clean
CGO_ENABLED=1 go vet -tags gate ./gates/code/... ./gates/code-eval/...                 clean
CGO_ENABLED=1 go test ./services/inference/...                                        ok (0.3s)
python3 -c "import ast; ast.parse(open('eval/code_bakeoff.py').read())"                clean (syntax)

CGO_ENABLED=1 go test -tags gate -count=1 -v -run \
  'TestGCodeak_TurnCarriesAnOutputBudget|TestGCodeal_FinishReasonLengthIsATurnError|TestGCodeam_TurnReturnsPromptlyWhenTheCallersContextIsCancelled' \
  ./gates/code/...
  PASS, PASS (both subtests), PASS (3.0s) — all three GREEN against the real fix.

CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestGCevalF_TimedOutTaskResetsBeforeTheNextOne ./gates/code-eval/...
  PASS (12.3s) — row 1 (`ceval-f-timeout`) terminal=="error", reset_after_timeout==true; row 2
  (`ceval-f-followup`) reset_after_timeout==false; the PATH-shimmed `ollama` log is non-empty and names
  "fixture-code".

CGO_ENABLED=1 go test -tags gate -count=1 ./gates/code/...        ok (4.9s) — full package, no rot.
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/code-eval/...   ok (27.5s) — full package, no rot
                                                                   (includes G-CEVAL-a/b/c unaffected).
python3 eval/code_bakeoff.py --selfcheck                          unchanged output, all 8 tasks
                                                                   fixture=fail reference=pass.
```

Tree-wide, this round:

```
CGO_ENABLED=1 go build ./...                                           clean
sh scripts/citations.sh --check                                        violations=0 (cited=438, resolving=433)
sh scripts/lineage.sh --check                                          violations=0 (files=452, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/      ok (5.8s)
just tripwire (foreground, to completion)                               deterministic subset GREEN
```

## 4. What I did NOT do

- Did not touch `gates/` in any way — `git status --porcelain -- gates cmd services api core scripts
  superConductor` shows nothing; the only files changed are `services/inference/ollama.go`,
  `eval/code_bakeoff.py`, `docs/07-APP-API.md`, `TODO-CODE-EVAL.md`, this report.
- Did not run `mutants.sh` in any form — per `ops/conductor/ADDENDUM.md` §0, mutant authoring/
  verification for `gates/code`/`gates/code-eval` is the reviewer's acceptance-round work.
- Did not start any real-model run — `--selfcheck`, the gates above, and the disposable measurement
  harness (deleted) are this round's evidence. No `ollama pull`, no bake-off invocation.
- Noticed, but did not touch: `gates/remote-host`'s `TestGRHg_EverySeamAShippedCommandSpawnsIsInsideTheCensus`
  fails on this tree today — confirmed via `git show HEAD:eval/code_bakeoff.py` that the file's
  pre-existing `urllib.request`/`http.client` usage (lines 157/162/171/292, before any edit this round)
  was already "UNACCOUNTED FOR" in that census, alongside several other `eval/*.py` files
  (`phase2_corpus_pairs.py`, `spotcheck_regrade_p21.py`, `ollama_shim.py`, `wrongvalue_control_p21.py`).
  My two new `urllib.request` call sites (`ollama_ps_tags`, already-existing `unload_model`'s own) land
  on an already-failing file and do not newly break anything. Not this round's finding to file — out of
  `24CODE-P40`'s scope and not named by the addendum as this tree's work.

## 5. Holes

- **`maxTurnTokens`'s real-world adequacy is unmeasured against a live model.** The arithmetic is honest
  about its own basis: the gates' own scripted corpus, not a real model's actual output distribution for
  the eight real `eval/code-bakeoff` tasks. `REVIEW-CODE-r56.md` §6 already names this as the prover's
  next-actionable item; this round could not measure it without a live model, which is explicitly not
  this round's to start.
- **The 30-second bound in `reset_engine_after_timeout` is unexercised against a real Ollama daemon
  under real load.** The gate's PATH-shimmed `ollama` always exits 0 instantly and `/api/ps` against a
  real local daemon (if one happens to be running on this box) resolves in well under a second since
  `fixture-code` is never actually loaded there. Whether 30s is long enough for a REAL `gemma4:26b`
  unload under real memory pressure is a live-run question, not a gate one.
- **`cmd/scd/code_gate.go`'s own existing `codePauseMarker`/`pausedTurn` already return promptly on
  `ctx.Done()`** (confirmed by reading, as `G-CEVAL-f`'s own leading comment says) — this round depended
  on that being true rather than re-verifying it independently; it is the same property `G-CODEam` gates
  for `services/inference` directly.

## 6. Next actionable work

- **Reviewer, next round:** acceptance per `REVIEW-CODE-r56.md` §6 — verify `G-CODEak`/`G-CODEal` GREEN
  against this real fix (done above; the reviewer's own pass is separate), author their mutants (drop
  `max_tokens`; treat `length` as `stop`), verify `G-CEVAL-f` GREEN (done above) and author its "skip the
  reset" mutant (already proven satisfiable against a temporary patch in r56).
- **Prover:** falsify D-14 once accepted — in particular, whether `maxTurnTokens` (2048) is large enough
  for a real task's legitimate claims JSON against the real `eval/code-bakeoff` task set, and whether
  anything besides `ollamaModel.Turn` in the reasoning path still lacks a bound.
- **The operator's hand:** the next `gates/code` full sweep, once the reviewer's acceptance round lands
  mutants for `G-CODEak`/`G-CODEal`/the `G-CEVAL-f` "skip the reset" mutant.
