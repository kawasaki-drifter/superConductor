# REVIEW-CODE-r56 — `24CODE-P40`/D-14: gates `G-CODEak`/`G-CODEal`/`G-CODEam` (`gates/code`) and `G-CEVAL-f` (`gates/code-eval`)

**Tree:** `surface/code`. **Phase:** reviewer, round 56. **Starting point:** `a7b9c2a0f` (PROVER PASS 15:
`24CODE-P41`) / `11d31c880` (OPERATOR HAND: `Q-CODE-EVAL` run-1 ABORTED, `24CODE-P40` filed) at `HEAD`
when this round began.

## 1. Which work this is

Per `ops/conductor/ADDENDUM.md` §0 (amended 2026-10-14 09:23): `24CODE-P40` is named the FIRST obligation
in this tree, ahead of everything else, including the standing `Q-L3.9` → `Q-L5.8` → `Q-CODE-EVAL` queue
order. The binding order: reviewer gates `G-CODEak`/`G-CODEal`/`G-CODEam` (`gates/code`) and `G-CEVAL-f`
(`gates/code-eval`) — this round — then the builder lands D-14 (`maxTurnTokens`, the `finish_reason:length`
Turn error, the driver's reset-after-timeout, `docs/07` D-14, the `TODO-CODE-EVAL.md` amendment), then the
prover falsifies, then the operator's hand re-sweeps before `Q-CODE-EVAL` run-2.

Confirmed directly before starting: `git status --porcelain -- gates cmd services api core scripts
superConductor` was clean. Read `OPEN-FINDINGS.md`'s `24CODE-P40` row, `TODO-CODE-EVAL.md`'s 2026-10-14
09:23 amendment, and `services/inference/ollama.go` directly (the file D-14 is about) before writing any
gate — confirmed the unfixed state myself rather than trusting the finding's own prose: `chatRequest`
carries no `max_tokens` field at all; `Turn` reads `cr.Choices[0].Message.Content` and never looks at
`finish_reason` (the response struct doesn't even parse it); `Turn`'s outbound request IS already built
with `http.NewRequestWithContext(ctx, ...)` (not a hole — see §3 below, this one surprised me).

## 2. What I did

**`gates/code` — `G-CODEak`/`G-CODEal`/`G-CODEam`** (`g_code_ak_al_am_test.go`, plain `//go:build gate`,
no `livegate`). All three drive `services/inference.ollamaModel.Turn` directly against a fake
`/chat/completions` responder — the same roster-entry shape `gates/remote-host/g_rh_client_test.go`
already uses for this exact package (`inference.NewOllamaProvider` → `.For` → `.Turn`), never the
scripted `//go:build gate` fixture model (`cmd/scd/code_gate.go`), which never calls this package at all.

- **G-CODEak** — across two `Turn` calls, asserts the request body's `max_tokens` is present, numeric,
  positive, and identical both times (a fixed constant, not per-request). RED against the real code
  today: "the chat request carries no max_tokens field at all."
- **G-CODEal** — a reply with `finish_reason:"length"` and a SYNTACTICALLY COMPLETE claims JSON must make
  `Turn` return a non-nil error, never `Step{Final: ...}`. A control subtest (`finish_reason:"stop"`, same
  body otherwise) proves the gate doesn't just flag every reply. RED against the real code today on the
  `length` case; control PASSES.
- **G-CODEam** — a CONTROL, not a RED-first gate: `Turn` already threads the caller's context through
  `NewRequestWithContext`, so cancelling the context after the fake has received the request but before
  it replies must make `Turn` return within 2s. Verified GREEN against the real, unmodified file.

**One real correction to my own first draft of G-CODEam, measured and recorded, not silently fixed.** My
first version had the fake handler block on bare `<-r.Context().Done()` and asserted the FAKE observed
cancellation. It hung — not flaked, hung, confirmed via a disposable scratch repro built outside `gates/`
(`tmp-ctxrepro-test/`, deleted before this commit, never a gate) that isolated the cause: a Go
`net/http` server handler that has not read the request body does not reliably see `r.Context().Done()`
fire when the CLIENT cancels, even though the client's own `Do()` call returns immediately in the same
scenario (reproduced with a bare `httptest.Server` and `http.DefaultClient`, no product code involved).
That is a property of the two ends of a Go HTTP exchange, not of this package — and it is exactly the
shape of "Ollama's non-propagation on its own side" `24CODE-P40`'s own ruling already named as the reason
item (1), the `max_tokens` bound, is the fix that actually holds. I rewrote G-CODEam to assert only the
reliably-observable, actually-relevant property: does `Turn`'s own client call return promptly. Recorded
in `gates/code/CONTRACT.md`'s D-14 section so a future reader does not reintroduce the same hang.

**G-CODEam's mutant was written and verified this round**, unlike G-CODEak/al: nothing new needs to exist
for this property to be testable — `NewRequestWithContext` is already-shipped code, and gating
already-shipped code as a regression control is ordinary practice in this file (D-13's own `G-CODEaj`
gates pre-existing `cryptoshred.Shred`). `gates/code/mutants/g-codeam-context-background.{sh,gate}` swaps
`NewRequestWithContext(ctx, ...)` for a plain `NewRequest(...)` — the exact "almost-fix" shape D-14's own
ruling names. Verified: GREEN before, RED after (`sh scripts/mutants.sh --apply
gates/code/mutants/g-codeam-context-background.sh`), tree clean on restore.

**No mutants for G-CODEak/G-CODEal this round** — nothing built yet to mutate (same reasoning every
first-round amendment in this file already uses, e.g. D-13/`G-CODEaj`'s own round 23).

**`gates/code-eval` — `G-CEVAL-f`** (`g_ceval_f_reset_after_timeout_test.go`, `//go:build gate`). Boots
the same `-tags gate` scripted fixture `G-CEVAL-c` already uses, over a two-task gate-local manifest
driven by ONE attach-mode invocation (no `--task`, so both ids run in order within one process — the
shape a real entrant's per-entrant loop uses). Task 1's text is `cmd/scd/code_gate.go`'s EXISTING
`codePauseMarker` ("CODE_GATE_PAUSE", matched by value — no new product code needed for the hang itself);
task 2 is an ordinary quick probe. A new `--task-timeout 2` flag (well under `code_gate.go`'s own 10s
`codePauseBound`) drives `run_one_task`'s existing `task_timeout_s` parameter through the attach-mode CLI
for the first time. A PATH-shimmed `ollama` executable records every invocation. Asserts: row 1 carries
`terminal=="error"` and `reset_after_timeout==true`; row 2 carries `reset_after_timeout==false` (not
sticky); the `ollama` shim's log is non-empty and names the entrant's tag.

**Verified the gate is actually satisfiable before calling it done — not assumed.** A temporary patch to
`eval/code_bakeoff.py` (never committed) implementing exactly `CONTRACT.md` §0a/§2's new contract (the
`--task-timeout` flag, `reset_after_timeout` on the row, an `ollama stop <tag>` call between tasks) was
built, and the gate went GREEN against it. Then, WITH the flag/field still present but the `ollama stop`
call itself removed (the exact "skip the reset" mutant shape the finding names), the SAME gate correctly
went RED again on the log-emptiness check. The patch was then fully reverted by hand (not `git checkout`,
per this file's own caution about destructive operations) and confirmed byte-identical via `git diff
eval/code_bakeoff.py` (empty) before this commit. Both CONTRACT.md and this report record this.

**RED at authoring, for the correct reason:** `--task-timeout` does not parse (`argparse: unrecognized
arguments`, exit 2, ~1.7s — never a hang; the scripted pause lever is never even reached). No mutant
committed this round — nothing built yet.

**Amended `gates/code/CONTRACT.md`** (D-14 section + `G-CODEak`/`G-CODEal`/`G-CODEam` table, round 25) and
**`gates/code-eval/CONTRACT.md`** (§0a new flag, §2 `reset_after_timeout`, §4 `G-CEVAL-f`) — not frozen-gate
edits (no existing gate's assertion changed), the same ordinary CONTRACT-growth convention this file's own
history already uses for each new finding. Appended a short status note to `OPEN-FINDINGS.md`'s
`24CODE-P40` row (not the Status cell's own disposition — that stays the operator's — recording which
gates now exist and their verified state), confirmed via `wc -l`/`git diff --stat` that only the one line
changed, no line added or removed, and `citations.sh --check` still `violations=0` afterward.

## 3. Something I expected and measured wrong — named plainly

I expected, before reading the code, that D-14's three obligations would all be "nothing built yet" (RED
gates). Item (3)'s cancellation half (what became G-CODEam) is NOT that: `Turn` already calls
`NewRequestWithContext(ctx, ...)`, today, unconditionally — this was already correct before `24CODE-P40`
was ever filed. I nearly wrote a gate asserting the FAR END (the fake engine) observes cancellation, which
would have been both wrong to require (not reliably true of any correct Go client given how `net/http`
servers detect client disconnects) and would have produced a flaky-looking hang indistinguishable from a
real defect. The disposable repro is what caught this before it shipped as a gate — not inspection, not
reasoning about the stdlib from memory.

## 4. Tree-wide checks, this round

```
CGO_ENABLED=1 go build ./...                                           clean
gofmt -l gates/code/g_code_ak_al_am_test.go gates/code-eval/g_ceval_f_reset_after_timeout_test.go   clean
CGO_ENABLED=1 go vet -tags gate ./gates/code/... ./gates/code-eval/...  clean
sh scripts/citations.sh --check                                        violations=0 (cited=437, resolving=432)
sh scripts/lineage.sh --check                                          violations=0 (files=452, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/      ok (5.7s)
just tripwire (foreground, polled to completion)                        deterministic subset GREEN
```

Per `ops/conductor/ADDENDUM.md` §0, no `--verify-applies`/`--apply-all`/`--apply-live` sweep over
`gates/code` or `gates/code-eval` is run by this role — the operator's hand's next sweep covers it. This
round's own mutant work (`g-codeam-context-background`) was verified individually via a single foreground
`--apply`, per the same addendum section.

## 5. The builder's `## HOLES`

None open from the newest `REPORT-CODE-b54.md` that this round's work touches — b54 was "no new work,
confirmed green, `Q-CODE-EVAL` run-1 still in flight," superseded by the operator's hand's abort and
`24CODE-P40` filing before this round began.

## 6. Next actionable work

- **Builder:** D-14 items (1)-(2) in `services/inference/ollama.go` (`maxTurnTokens`, the
  `finish_reason:"length"` Turn error), `docs/07-APP-API.md`'s arithmetic record, and item (3) in
  `eval/code_bakeoff.py` (the `--task-timeout` flag wired into `cmd_run`, `reset_after_timeout` on the
  row, the `ollama stop <tag>` reset call) plus the `TODO-CODE-EVAL.md` amendment the ruling names.
- **Reviewer (next round, after the builder lands D-14):** acceptance — verify `G-CODEak`/`G-CODEal`
  GREEN against the real fix, author their mutants (drop `max_tokens`; treat `length` as `stop`), verify
  `G-CEVAL-f` GREEN and author its "skip the reset" mutant (already proven satisfiable this round against
  the temporary patch, so this should be mechanical).
- **Prover:** falsify D-14 once built — in particular, whether `maxTurnTokens`'s derivation (×4 over the
  gates' own scripted corpus) is actually large enough for a real task's legitimate claims JSON, and
  whether anything besides `ollamaModel.Turn` in the reasoning path still lacks a bound.
- Not this tree's: `24CODE-P41` (MED, prover pass 15 — `D-C5`'s wall-time obligation measured the wrong
  corpus) sits behind `24CODE-P40` per the addendum's own explicit ordering; untouched this round.
