# REVIEW-CODE-r36 — `G-CODEaf` mutant-accepted (`24CODE-P27` DONE); `24CODE-P28` gated RED (`G-CODEag`)

**Tree:** `surface/code`. **Phase:** reviewer — §3 ACCEPTANCE for `G-CODEaf` (the builder's fix landed
since `r35`), then §4 GATE THE NEXT UNIT (`24CODE-P28`, the operator's own ruling on `D-C2`). **Starting
point:** `9a229ae45` (BUILDER b34 — `24CODE-P27` writeup) at `HEAD`.

## 0. Which work this is

`r35` gated `G-CODEaf` RED and filed `D-C2` (should `openWorkspace`/`closeSession` also refuse while a
task is running?). Between `r35` and this round, the operator's hand ruled `D-C2` (no — `G-CODEp` stands)
and filed `24CODE-P28`, the full design for the remaining task/zeroize legs
(`ops/conductor/DECISIONS-LOG.md`'s `D-C2` entry, `OPEN-FINDINGS.md:423`). `BUILDER b34` (`4c34cee43`)
landed the `checkRunning` check-and-set on both `openWorkspace` and `closeSession`. This round: (1) wrote
and verified `G-CODEaf`'s two acceptance mutants, (2) gated `24CODE-P28` (`G-CODEag`) against the
operator's own fully-specified design, (3) corrected `OPEN-FINDINGS.md`'s two status cells.

## 1. `G-CODEaf` acceptance — `24CODE-P27` DONE

Two mutants, one per call site (independent guards, either can regress without the other):
- `gates/code/mutants/g-codeaf-openworkspace-skips-checkrunning.sh`
- `gates/code/mutants/g-codeaf-closesession-skips-checkrunning.sh`

Each neutralizes its own `if e.checkRunning { ... }` guard to `if false`. Committed first
(`0626b609e`), then each verified individually in the foreground per `ops/conductor/ADDENDUM.md` §0
(this tree's reviewer no longer runs the full-unit sweep):

```
sh scripts/mutants.sh --apply gates/code/mutants/g-codeaf-openworkspace-skips-checkrunning.sh
  -> RED (GREEN before the mutation)
sh scripts/mutants.sh --apply gates/code/mutants/g-codeaf-closesession-skips-checkrunning.sh
  -> RED (GREEN before the mutation)
```

Tree confirmed clean after each (`git status --porcelain -- gates cmd services api core scripts
superConductor`). `G-CODEaf` is DONE. `24CODE-P27` closes, pending only the operator's hand's full-unit
`gates/code` sweep citation — the same standing bar `24CODE-P19`'s row already carries.

## 2. `24CODE-P28` gated RED — `G-CODEag` (D-10, completes the exclusion table)

The operator's own ruling (`OPEN-FINDINGS.md:423`) is unusually complete — it names the design, the
lever, the exact subtests and the three mutants to write at acceptance. This round's job was to turn
that into frozen, RED-verified gates without reading any implementation (there is none yet).

**Lever:** `ad_pause_check.py` (the shared `G-CODEad` fixture) gains a heartbeat file, rewritten ~every
200ms while it waits — proof the real subprocess (and the mirror it writes into) is still alive at any
instant during a multi-second wait, not merely that an HTTP call took a while. Two new fixture-only task
markers are *named* for the builder to add to `code_gate.go` (neither exists yet):
`codeADTaskCheckMarker` (a task whose one tool call is `run_check` against `ad_pause_check.py` itself)
and `codeADTaskDoubleCheckMarker` (the same, but resumes into a SECOND, ordinary `run_check` before
finalizing).

**Five new subtests:**
- `TestCode/GCODEag_task_check_in_flight_close_waits_for_the_jail`
- `TestCode/GCODEag_task_check_in_flight_workspace_switch_waits_for_the_jail`
- `TestCode/GCODEag_ending_refuses_a_new_jailed_run_started_after_the_first_exits` — a SEPARATE claim
  from "wait for the one already running"; exercises it via the double-check marker so a defect that
  only implements the wait (but not the "no NEW run" refusal) cannot pass both the first two subtests
  and this one.
- `TestGCodeagZeroize/GCODEag_zeroize_waits_for_an_operator_check_in_flight`
- `TestGCodeagZeroize/GCODEag_zeroize_waits_for_a_task_check_in_flight`

`TestGCodeagZeroize` is a new, separate `Test` function sharing one sealed boot (`bootSealedCodeFixture`),
the same split `TestCodeZeroize` already draws from `TestCode`.

**Verified RED** against the real, unfixed handler:

```
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCode$' -v ./gates/code/...   (65.4s)
  -- all 3 new GCODEag/TestCode subtests FAIL at waitForPauseSentinel's own 10s bound (the task
     markers do not exist in code_gate.go yet, so the task runs the ordinary default script instead
     of pausing on ad_pause_check.py — correctly RED, not a hang)
  -- all 43 pre-existing subtests PASS, no rot

CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCodeZeroize$|TestGCodeagZeroize$' -v ./gates/code/...   (18.3s)
  -- TestCodeZeroize (G-CODEae) still PASSES, no rot
  -- GCODEag_zeroize_waits_for_an_operator_check_in_flight FAILS DIRECTLY (no new lever needed):
     zeroize answers 200 {"zeroized":true} immediately while the check's real subprocess is still
     mid-flight -- 24CODE-P28's own measured reproduction over this harness's real wiring
  -- GCODEag_zeroize_waits_for_a_task_check_in_flight FAILS at the same marker-bound timeout
```

`go vet -tags "gate livegate" ./gates/code/...` clean; `gofmt -l gates/code/g_code_test.go` clean (one
round-trip needed after the first draft — formatting fixed before committing).

**What G-CODEag cannot see, named rather than hidden:** the "ending refuses a new run" subtest only
exercises a TASK's second `run_check` attempt. It does not separately exercise an operator-direct SECOND
check call arriving in the narrow window between the first check's own process exit and `closeSession`'s
own return — that window is both vanishingly small against a correctly-waiting implementation and mostly
already covered by `checkRunning` itself (the same reasoning `G-CODEaf`'s own "what it cannot see" uses
one call earlier). Recorded in `gates/code/CONTRACT.md`'s `G-CODEag` entry.

No mutants written this round — nothing built yet to mutate (the same reasoning every first-round
amendment in this file uses); acceptance-round work once the builder adds the `ending` state, the
non-deadlocking wait, the two `code_gate.go` markers, and wires zeroize through the same mechanism.

Also amended `docs/07-APP-API.md`: the `/v1/code/workspace`, `/v1/code/close` route rows and the "one
writer at a time" paragraph now name the wait semantics (a task's own `run_check` no longer merely "ends
the session unchanged" — it is waited out before the mirror is touched) and zeroize's own "never skips
the wait" rule.

## 3. `OPEN-FINDINGS.md` corrected

`24CODE-P27`'s status cell updated: BUILT (`4c34cee43`), MUTANT-ACCEPTED this round, closes pending the
sweep citation. `24CODE-P28`'s status cell updated: GATED RED this round (`G-CODEag`), builder next. Line
count unchanged (423 — `cp`/`wc -l` check per `CLAUDE.md`), `sh scripts/citations.sh --check`
violations=0 both before and after.

## 4. Full integrity set, this round

`CGO_ENABLED=1 go build ./...` clean (implicit via the `go test`/`go vet` runs above); `sh
scripts/citations.sh --check` violations=0 (cited=425, resolving=420); `sh scripts/lineage.sh --check`
violations=0 (files=420, json-bindings=9); `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09
./gates/D0/` ok; `just tripwire` (foreground, to completion) deterministic subset GREEN.

**One transient hazard, named:** the first `just tripwire`-equivalent pre-commit hook run this round hit
a RED in `gates/L2.3` (`TestG_L23g_OrphanScratchSwept`, `TestG_L23j_SECustodyNeverSilentlyDowngrades`) —
a disk image busy ("another appliance process may be alive and serving off it"). Traced to live,
unrelated `scd` processes on this shared box (`/private/tmp/sc-dev/repo/.run/scd`, the installed
`/Applications/superConductor.app`, and a `.scratch-prover-code/scd-active` test fixture from an earlier
prover pass in this same tree) — none touched by this round's edits (`gates/code`, `docs/07-APP-API.md`
only). Re-ran the two named tests directly a few seconds later: both PASS. Did not kill or touch any
process (the `.scratch-prover-code` one could have been a live, in-progress prover soak test — "may
represent the user's in-progress work," `CLAUDE.md`); simply re-verified and retried the commit, which
then succeeded. Not caused by this round's work; recording it so a future round does not mistake shared-
machine contention for a regression in `gates/L2.3`.

## 5. What the builder (`b34`) got right

`REPORT-CODE-b34.md`'s own methodology note — `TestCode`'s `bootFixtureBinary` clones HEAD via `git
clone`, so an uncommitted fix is invisible to it exactly as an uncommitted gate is invisible to the
builder — is worth repeating for whichever round builds `G-CODEag`'s fix: commit before trusting a
`TestCode$`/`TestGCodeagZeroize$` result, the same discipline this round's own mutant verification used.

## 6. Next actionable work

Builder: `24CODE-P28` (`G-CODEag`) — add `codeADTaskCheckMarker`/`codeADTaskDoubleCheckMarker` to
`cmd/scd/code_gate.go` (gate-build-only, same family as `codePauseMarker`/`codeZeroizeMarker`), add an
`ending` state to `codeEngine`, and change `openWorkspace`/`closeSession`/`handleOperatorZeroize`'s
`shredEffect` to mark ending, wait for any jailed subprocess already running to exit (bounded by the
jail's own wall limit, without holding a lock the finishing jail needs to clear its own in-flight state —
the named hazard), refuse any NEW jailed run once ending has begun, then proceed. Reviewer: once green,
the acceptance mutant pass — the three named mutants ("skip the wait in `closeSession`", "skip it on the
zeroize path", "let a `run_check` start after the session is marked ending") — closes `24CODE-P28`, and
with it, per the ruling's own words, "the exclusion table is then complete."
