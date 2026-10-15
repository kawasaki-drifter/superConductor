# PROVER PASS 20 (surface/code) — 2026-10-15

Falsifying the units landed since pass nineteen (`3dec87913`..HEAD, 14 commits): the operator's
`D-C10`/`24CODE-P51` fold ruling (`6cbc58323`), the four re-anchored `gates/code` mutants
(`e76116e36`), `24CODE-P49`'s closure and the `24CODE-P51` row correction/retraction (`75fc98d68`,
`d03a13702`, `db448cd51`), `G-CEVAL-g`/`G-CEVAL-h` gated (`1f9df5450`) and `G-CEVAL-g` built
(`8965f9c6a`) and accepted (`b85b3bd25`..`a4948c6b0`), and the seventh conformance audit
(`b62925e36`).

**Result: no OPEN finding from the classes run this pass.** The one newly *accepted* unit since
pass nineteen — `G-CEVAL-g` (unconditional session close after every task, `status`/`detail` on
every row) — was measured, not just read, and the seam it opens against the Go server's own
session lifecycle was traced against pre-existing gates rather than assumed clear.

## Probe classes run

1. **Re-execute the new unit's own gate, unmodified.** `CGO_ENABLED=1 go test -tags gate -count=1
   -run TestGCevalG -v ./gates/code-eval/...` → PASS (12.25s), confirming `REVIEW-CODE-r72.md`'s
   claim against a live run, not the report's word for it. This gate boots a real fixture `scd`
   and drives the real, unmodified `eval/code_bakeoff.py` over real HTTP — not a hand-built
   envelope — so the measurement is of the product's own wire path.

2. **Seam probe: does the driver's new unconditional close race a still-running task on the
   server side?** The worry: `run_one_task` now calls `/v1/code/close` "regardless of `terminal`"
   whenever `workspace_opened`, including after a client-side watchdog timeout where the SERVER's
   own `streamTask` goroutine may still be inside `loop.Run` (blocked on Ollama) when the close
   lands. Traced `cmd/scd/code.go`'s `closeSession`/`openWorkspace`: neither waits on or refuses
   against `taskRunning` (only `checkRunning`/`taskCheckRunning`, a narrower sibling flag for a
   task's own `run_check` subprocess) — by design, per the `G-CODEag`/`D-C2` comment: "`G-CODEp`
   stays frozen, requiring close ... to SUCCEED while a task sits paused mid-turn, discarding its
   superseded result." So a close CAN and is MEANT to proceed while a task is still running.
   Checked whether this is actually safe rather than assuming the comment: `Mirror.WriteFile` /
   `.Remove` / `.Close` all take the same `m.mu` and check a `closed` bool (`services/codeagent/
   mirror.go`), so a tool call losing the race to a concurrent close gets a clean "mirror is
   closed" error, never a torn write; and `streamTask`'s own post-loop re-check (`e.session !=
   session` under `actMu`, `cmd/scd/code.go:1762-1771`) discards the result instead of recording
   or serving it if the session changed underneath. **This exact scenario — a paused task
   superseded by close/workspace mid-flight — is already gated** (`G-CODEp`, `CONTRACT.md:181`,
   `24CODE-P11`/`H-code-f`): stream ends in exactly one `error` event, never a `result`, row count
   unchanged. Did not re-run `G-CODEp` itself (unchanged this range, not a fresh unit); read its
   assertions closely enough to confirm the shape I was about to re-derive is the shape it already
   covers, rather than filing a duplicate. Cleared: the new unconditional-close driver behavior
   does not reopen a window `G-CODEp`/`G-CODEag` already close.

3. **Closure-capture check on `wrapCodeToolsForCheckID`'s per-tool loop
   (`cmd/scd/code.go:1197-1230`).** `for _, name := range inner.Names() { h := func(...) {
   ...inner.Invoke(ctx, name, args)... } }` is the classic shape of Go's pre-1.22 shared-loop-
   variable bug. `CLAUDE.md` names this repo as Go 1.26.4 — per-iteration loop variables since
   1.22 — so each closure correctly captures its own `name`. Checked rather than assumed since the
   consequence (every wrapped tool silently invoking whichever tool was named LAST in the range)
   would be severe and exactly the kind of thing a scripted gate exercising tools one at a time
   would never catch. Cleared.

4. **`run_check`'s `lastCheckID` single-pointer hazard, read for a type-confusion asymmetry.**
   `wrapCodeToolsForCheckID`'s wrapper unmarshals `{check_id}` into a local minimal struct BEFORE
   calling the real handler, which unmarshals the SAME bytes into its own (richer) args struct;
   if the wrapper's unmarshal fails, `*lastCheckID` is left stale and the real handler is still
   invoked. Checked whether the two unmarshals could disagree (wrapper succeeds, handler fails, or
   vice versa) in a way that serves a `CheckSummary` keyed to the WRONG check id. They cannot:
   both structs read the same `check_id` field by the same JSON shape, so a malformation that
   breaks one breaks the other identically; and `runCheckHandler` only calls `emit(...,
   "run_check", ...)` AFTER its own unmarshal succeeds, so a failed unmarshal never reaches the
   `case "run_check"` branch that reads `lastCheckID` at all. Also confirmed `agent.Step` carries
   at most one `ToolCall` (`services/agent/loop.go:34`) — the loop is sequential by construction,
   so `lastCheckID` is never written concurrently from two in-flight tool calls either. Cleared.

5. **Re-confirmed `24CODE-P51` (pass nineteen's own finding) is still live and still unbuilt** —
   not a new probe, a staleness check on my own prior finding before trusting the ADDENDUM's
   framing of it as "folded into `D-C10`." `services/codeagent/tools.go`'s presence check
   (`editHandler`, the `raw.Ops[i]["data"]` lookup) is UNCHANGED since pass nineteen: it still
   tests key presence only, not whether the decoded value is the JSON literal `null`. `gates/code/
   g_code_aw_ax_test.go` has no `null`-valued subtest yet (`grep -n "null" ` → no hits). Consistent
   with `24CODE-P50`'s row and the operator's `6cbc58323` ruling: the reviewer's `G-CODEax`
   null-subtest-plus-mutant and the builder's fix are both still owed, ahead of run-3. Not
   re-filed; this is the SAME finding, not a fresh one.

## Tripwires (deterministic subset + integrity checks)

- `sh scripts/citations.sh --check` → `violations=0` (cited=449 resolving=444 declared=0).
- `sh scripts/lineage.sh --check` → `violations=0` (files=453 json-bindings=9).
- `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → ok.
- `just tripwire` (foreground, full capture) → deterministic subset GREEN. The LIVE-hardware block
  (`seal-fails-closed` EPHEMERAL twins) printed `UNREACHABLE-THIS-ROUND` — screen locked, SEP will
  not issue a key — the SAME standing environmental condition prior passes have recorded, not a
  regression; the LIVE/unbuilt block (sandbox-denies-network, provenance-never-launders,
  zeroize-RUNTIME-trigger, the three `provision-*` lines, the two `opaccess-*` lines) is
  unreachable-per-round on this non-signed, non-hardware target, as every prior pass on this
  tree has recorded — not re-certified this pass, named so the staleness is visible rather than
  silent.
- `git status --porcelain -- gates cmd services api core scripts superConductor` clean before and
  after every probe in this pass; nothing in this pass touched product code, `gates/`, or any
  scratch file left behind.

## What this pass did NOT do

Did not re-execute `G-CODEay`'s mutant pass (still owed per `24CODE-P50`'s row — reviewer-lane
work, not falsified here because nothing NEW landed on it this range). Did not attempt the
live-box script-vs-Ollama-daemon digest comparison `G-CEVAL-h`'s own HOLE names (no real hardware
access this pass, same as every prior pass). Did not re-derive `24CODE-P52` (the ADDENDUM's own
`--verify-applies` contradiction) or `24CODE-P53` (closed this range) — both are reviewer/auditor
lane findings already filed and already actioned or routed; falsifying them is not this role's
probe surface.
