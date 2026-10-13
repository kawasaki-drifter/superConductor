# REVIEW-CODE-r38 — repair `24CODE-P29`'s nineteen (really twenty-one) uncertified mutants

**Tree:** `surface/code`. **Phase:** reviewer — repair of the exam itself, per `ops/conductor/ADDENDUM.md`
§0's standing instruction and `24CODE-P29`'s own filed order. **Starting point:** `fd9954a5b` (OPERATOR
HAND's `24CODE-P29` filing) at `HEAD`.

## 0. Which work this is

The operator's session hand ran the full `gates/code` sweep at `832a324ed` (`ops/conductor/SWEEP-CODE-
20261013-1211.md`) and it FAILED: 32 RED, 12 NOT CERTIFIED, 7 FAILED TO APPLY. It filed `24CODE-P29`
naming exactly which nineteen mutants and why, and routed the repair to this lane with an explicit
order: repair all, commit, verify each individually in the foreground, then wait for the operator's
hand to re-run the full sweep — never run the sweep myself (three were lost that way on 12–13 Oct).

## 1. The repair — two distinct defects, not one

**(1) Twelve NOT CERTIFIED — the `.gate` pattern, not the gate.** Each held an unanchored slash pattern
(`TestCode/GCODE…$`). Go's `-run` matches each slash-separated element unanchored, so the bare `TestCode`
element also selects the newly-added top-level `TestCodeZeroize` (added after the 01:13 sweep, before
the 12:11 one) — a function with no such subtest, which runs nothing and stays GREEN, so the tool
rightly refused to count the mutant (`24MUT-P11`). Fixed by anchoring the first element in every `.gate`
file under `gates/code/mutants/` whose pattern has a slash — not only the twelve the finding named, but
all fifteen such files, per the finding's own instruction (1) to include the ones that happened to pass
anyway (`g-codee-silent-exhaustion`, `g-codeg-canned-tools`) plus one more with the same shape I found
by grepping for the slash myself (`g-codei-wiring-swallows-refusal`, which also needed the source-anchor
repair below). `TestCode/GCODE…$` → `^TestCode$/GCODE…$` throughout.

**(2) Seven FAILED TO APPLY — the source anchor rotted.** Each `.sh`'s Python anchor was an exact-text
match against `cmd/scd/code.go`/`cmd/scd/main.go` as they stood when written; the `24CODE-P19`,
`24CODE-P27` and `24CODE-P28` fixes rewrote the code around each one:

- `g-codead-flag-never-clears` / `g-codead-runcheck-never-sets-flag` / `g-codead-runcheck-wrong-mutex` —
  `runCheck`'s check-and-set and deferred clear gained `checkDone`/`e.checkDone = done` bookkeeping
  (G-CODEag, `24CODE-P28`) between the lines the original anchors matched. Re-anchored to the current
  five/four-line blocks, same mutation intent (flag never cleared; flag never set; wrong mutex).
- `g-codeae-zeroize-skips-close` — the zeroize `shredEffect` closure called `s.codeAgent.closeSession()`
  when written; `G-CODEag` (`24CODE-P28`) replaced that call with `endSessionForZeroize()`. Re-anchored
  to the new call name, same mutation (the guard never runs).
- `g-codei-wiring-swallows-refusal` — `handleCodeCheck`'s error handling was a single
  `if err != nil { http.Error(...) }` when written; it now branches on `errCodeTaskRunning`/
  `errCodeCheckRunning` first (G-CODEad/G-CODEag's refusal wiring). Re-anchored to the full current
  block; the mutation (swallow the error, always serve 200) is unchanged.
- `g-codez-task-skips-inflight-check` / `g-codez-task-wrong-mutex` — `streamTask`'s check-and-set gained
  a second `if e.checkRunning` leg (D-10, `24CODE-P24`) after these were written. Re-anchored to the full
  three-branch block; `-skips-inflight-check` still defeats only the `taskRunning` leg (leaving the
  `checkRunning` leg intact, since that is a different, already-covered property), `-wrong-mutex` still
  swaps the whole span to `e.mu`.

No mutant's intended defect changed — only the exact-text anchor each depends on, brought current.

## 2. Commit discipline (`ops/conductor/ADDENDUM.md` §0)

Checked `git status --porcelain -- gates cmd services api core scripts superConductor` was empty before
starting (it was) and again before running any `mutants.sh` (it was dirty from this round's own edits,
so committed first, per the standing rule, rather than risk the self-mutation marker):

```
CGO_ENABLED=1 go build ./...          -> clean
sh scripts/citations.sh --check       -> violations=0 (cited=426, resolving=421)
sh scripts/lineage.sh --check         -> violations=0 (files=420, json-bindings=9)
```

Committed as `8c2f620ec` (22 files: 15 `.gate` + 7 `.sh`, one file — `g-codei-wiring-swallows-refusal` —
touched on both sides since it carried both defects).

## 3. Verification — every repaired mutant, individually, in the foreground

Per `24CODE-P29` item (3) and `ADDENDUM.md` §0 (this tree's reviewer no longer runs the full-unit sweep).
All 21 (19 named + the 2 additional anchor-only fixes) verified RED, one `sh scripts/mutants.sh --apply
gates/code/mutants/<name>.sh` call each, tree confirmed clean after every one:

```
g-codea-token-leak.sh:                          RED (^TestCode$/GCODEa_no_token_exactly_one_terminal$)
g-codeb-stage-free-text.sh:                     RED (^TestCode$/GCODEb_stage_tool_events_are_system_shaped$)
g-codec-skip-record.sh:                         RED (^TestCode$/GCODEc_result_is_recorded$)
g-codee-silent-exhaustion.sh:                   RED (^TestCode$/GCODEe_honest_script_finishes$)
g-codeg-canned-tools.sh:                        RED (^TestCode$/GCODEg_tools_actually_ran$)
g-codeh-session-leaked-before-registration.sh:  RED (^TestCode$/GCODEh_no_workspace_before_registration$)
g-codei-wiring-swallows-refusal.sh:             RED (^TestCode$/GCODEi_off_enum_check_id_refused$)
g-codem-app-root-not-forbidden.sh:              RED (^TestCode$/GCODEm_workspace_refuses_the_app_root$)
g-codem-refusal-code-dropped.sh:                RED (^TestCode$/GCODEm_workspace_refuses_the_model_store_root$)
g-codem-store-root-not-forbidden.sh:            RED (^TestCode$/GCODEm_workspace_refuses_the_model_store_root$)
g-coden-apply-never-registered.sh:              RED (^TestCode$/GCODEn_apply_capability_registered_and_never_fired_before_use$)
g-codeu-empty-check-id.sh:                      RED (^TestCode$/GCODEu_refs_and_check_id_carry_real_values$)
g-codeu-wrong-digest.sh:                        RED (^TestCode$/GCODEu_refs_and_check_id_carry_real_values$)
g-codex-task-dropped.sh:                        RED (^TestCode$/GCODEx_task_text_and_tool_calls_are_recorded$)
g-codex-tool-calls-dropped.sh:                  RED (^TestCode$/GCODEx_task_text_and_tool_calls_are_recorded$)
g-codead-flag-never-clears.sh:                  RED (TestCode$)
g-codead-runcheck-never-sets-flag.sh:            RED (TestCode$)
g-codead-runcheck-wrong-mutex.sh:                RED (TestCode$)
g-codeae-zeroize-skips-close.sh:                 RED (TestCodeZeroize$)
g-codez-task-skips-inflight-check.sh:            RED (TestCode$)
g-codez-task-wrong-mutex.sh:                     RED (TestCode$)
```

All GREEN before their own mutation, RED after. `git status --porcelain -- gates cmd services api core
scripts superConductor` empty after the full run.

## 4. `OPEN-FINDINGS.md` corrected

`24CODE-P29`'s status cell updated: the reviewer-lane repair and one-by-one verification is DONE at
`8c2f620ec`; only the operator's hand's re-sweep citation remains, and that sweep — not this file — is
what `24CODE-P28` and the unit cite, per the row's own item (3). Line count unchanged (424 —
`wc -l` before/after), `sh scripts/citations.sh --check` violations=0 before and after.

## 5. What the operator's hand got right

Filing this as its own row rather than silently re-patching the mutants mid-sweep, and routing the
repair through the normal reviewer-commits-first discipline, is exactly what caught both defect
classes cleanly: the NOT CERTIFIED twelve are a generic anchoring bug that would have kept recurring
every time a future unit adds its own top-level `Test…` function, and the row's own item (4) already
converts that into a standing per-round check (`--verify-applies`) rather than a one-time fix. The
FAILED TO APPLY seven are the expected, healthy cost of three real builder fixes landing between when
those mutants were written and when they were last run — rot, not rot *hidden*.

## 6. My own count, named

The finding named nineteen mutants; I repaired twenty-one, because the finding's own item (1) explicitly
named two more (`g-codee-silent-exhaustion`, `g-codeg-canned-tools`) that passed this sweep but carry the
identical latent defect, and grep found a third the finding's prose doesn't call out as a *fifteenth*
slash-pattern file (`g-codei-wiring-swallows-refusal`, which the finding does name, but only under the
FAILED-TO-APPLY heading — it actually carried both defects at once and needed both repairs). Recording
this so the count in `OPEN-FINDINGS.md`'s corrected row and this file agree with each other, not with the
original "nineteen" in the row's own prose, which undercounts by two.

## 7. Next actionable work

- **This row (`24CODE-P29`) and `24CODE-P3` item 7 both wait on the operator's hand's re-sweep** over a
  commit containing `8c2f620ec` — per `ADDENDUM.md` §0, never run that sweep from this lane; cite it when
  it lands.
- **Checked `OPEN-FINDINGS.md`'s `24CODE-P3` row directly (not `TODO-L3.9.md`, which is stale on this
  point since round ~17):** items 1–6 are each already closed by their own citing rows; item 7 (the full
  sweep + LIVE full-bait mutant) is the only open sub-item, and it is the SAME sweep `24CODE-P29` is
  waiting on. So once that sweep lands clean, `24CODE-P3` and `24CODE-P29` close together and `Q-L3.9` is
  done.
- **That also means `Q-L5.8`'s wire-half gate is unblocked at the spec level** — `BUILD-QUEUE.md`'s own
  "waits for `24CODE-P3` (1) to (5)" condition is satisfied (those sub-items are closed). Authoring
  `gates/L5.8/` (CONTRACT + S1–S8 from `docs/design/L3.9-L5.8-code-surface.md`) is the next substantial
  reviewer task, but it is fresh, unstarted work (`gates/L5.8/` does not exist yet) and belongs to its own
  round rather than being started at the tail of this one.
- `24CODE-P9`'s race half stays OPEN and not reviewer-actionable this cycle — it needs an
  operator-ratified extension of `gates/L3.9`'s touchable scope that this tree's `BUILD-QUEUE.md` does
  not currently grant (recorded already in that row, re-confirmed by reading it this round, not
  re-litigated).
