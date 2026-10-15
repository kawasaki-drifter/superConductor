# REVIEW-CODE-r35 — `24CODE-P19` mutant-accepted (`G-CODEae`, DONE); `24CODE-P27` gated RED (`G-CODEaf`, D-C2)

**Tree:** `surface/code`. **Phase:** reviewer — §3 ACCEPTANCE for `G-CODEae` (the builder's fix landed
since `r34`), then §4 GATE THE NEXT UNIT (`24CODE-P27`, the next actionable HIGH). **Starting point:**
`f7a100991` (PROVER PASS 9, filing `24CODE-P27`) at `HEAD`.

## 0. Which work this is

The newest commit before this round filed `24CODE-P27` (HIGH): `openWorkspace`/`closeSession` never
consult `e.checkRunning`/`e.taskRunning`, so a check's real sandboxed subprocess outlives the session it
was started on. Between `r34` and this round, `BUILDER b33` (`9eb837147`, landed by the operator's hand)
built `24CODE-P19`'s fix — `handleOperatorZeroize`'s `shredEffect` now calls `codeAgent.closeSession()`
before the shred, and `code_gate.go` gained D-11's pause lever — but its own commit message flagged an
unresolved discrepancy against the ruling's text, which this round's acceptance work had to address
honestly rather than skip past. This round: (1) ran `G-CODEae` against the real fix (first GREEN),
(2) wrote and verified its acceptance mutant, (3) recorded the discrepancy the acceptance itself
surfaced rather than closing over it, (4) gated `24CODE-P27`.

## 1. `G-CODEae` acceptance — `24CODE-P19`/`24CODE-P18` DONE

`CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCodeZeroize$' -v ./gates/code/...` PASSES
(4.51s) against `9eb837147` — the first GREEN this gate has shown. One mutant,
`gates/code/mutants/g-codeae-zeroize-skips-close.sh`: neutralizes `shredEffect`'s
`if s.codeAgent != nil { s.codeAgent.closeSession() }` guard to `if false`, reproducing `24CODE-P19`'s
own exact named defect. Verified individually in the foreground
(`sh scripts/mutants.sh --apply gates/code/mutants/g-codeae-zeroize-skips-close.sh`): **RED, GREEN before
the mutation**; tree confirmed clean after. No rot: `TestCode$` all 42 pre-existing subtests PASS
(36.4s), `go vet -tags "gate livegate" ./gates/code/...` clean. `G-CODEae` is DONE; `24CODE-P19`/
`24CODE-P18` close, pending only the operator's hand's full-unit `gates/code` sweep citation (same
standing bar `24CODE-P17`'s and `24CODE-P24`'s own rows carry, per `ops/conductor/ADDENDUM.md` §0).

**A residual the acceptance itself surfaced — recorded, not papered over.** `9eb837147`'s own commit
message named it: "the fix releases `actMu` after `closeSession` and before the shred; `24CODE-P19` asked
for the lock to be held until the shred is verified." Reading the landed code confirmed it: `shredEffect`
calls `closeSession()` to completion (which itself takes and releases `actMu` internally), then calls
`cryptoshred.Shred(shredHalves...)` OUTSIDE any lock. `24CODE-P19`'s own ruling text says the engine
"keeps `actMu` until the shred and its `Gone` walk are done, so no workspace can be registered into the
root while it is being destroyed" — the landed fix does not do that. A **brand-new**
`POST /v1/code/workspace` call, unrelated to the session just closed, could still acquire the now-free
`actMu` and register a fresh mirror into `codeRoot()` while the shred's own destroy-then-`Gone` walk is
in flight on that same directory. This is NOT the defect `G-CODEae` certifies (that one is the CLOSED
session's own paused task resuming into a still-open `Mirror`) — it is a second, independent actor.

**Not gated this round, and I want to be explicit about why rather than letting it read as closed:** the
fixture mirrors in this harness are small enough that `ShredOwnedRoot`'s destroy-then-observe walk
completes in well under a millisecond, so there is no deterministic window to race against without
inventing a NEW lever — a pause point inside the shred itself (the same D-11 family, but pausing the
DESTROYER rather than the model). That is reviewer-authored product-test seam design, not a quick
addition to squeeze into this acceptance; it is next round's own authoring work. Recorded in full in
`gates/code/CONTRACT.md`'s `G-CODEae` acceptance entry and in `OPEN-FINDINGS.md:414`'s own status cell,
so `24CODE-P19` does not read as more closed than it is.

## 2. `24CODE-P27` gated RED — `G-CODEaf` (D-10, C13), scoped to `checkRunning`

Read `24CODE-P27`'s own finding text and the current, unfixed `cmd/scd/code.go` only: `openWorkspace`
(line 550) and `closeSession` (line 592) each take `actMu`/`e.mu` and proceed unconditionally, never
reading `e.checkRunning`/`e.taskRunning` — unlike `apply`/`revert`/`streamTask`/`runCheck`, each of which
checks at least one of those flags first (D-8, D-10).

**Authored** `gates/code/CONTRACT.md` Amendment (round 16): `G-CODEaf` (C13, D-10), reusing `G-CODEad`'s
own check-pause fixture (`ad_pause_check.py`, `codeADPausedMarker`/`codeADResumeMarker`) verbatim — no
new lever needed. One new `TestCode` subtest,
`GCODEaf_check_in_flight_refuses_workspace_switch_and_close`: while a check sits paused mid-flight,
`POST /v1/code/workspace` (a different folder) and `POST /v1/code/close` must each answer
`409 {error, refusal:"check-running"}` and change nothing; once the check resumes and ends
`outcome:"passed"`, the same workspace switch must then succeed `200` (the flag must clear, not stick).

**Verified RED** against the real, unfixed handler (`CGO_ENABLED=1 go test -tags "gate livegate"
-count=1 -run 'TestCode$' -v ./gates/code/...`, 40.06s): the new subtest FAILS at its first assertion —
the workspace switch while the check sits paused returns `200` (body carries the new, empty-mirror
folder's own listing), not `409`, exactly `24CODE-P27`'s own measured reproduction over this harness's
real wiring. All 43 pre-existing subtests PASS, no rot (the failing subtest's own failure branches write
the resume sentinel and drain the check channel before `t.Fatalf`, so the harness's final cleanup still
runs against a quiesced check). `go vet -tags "gate livegate" ./gates/code/...` clean.

**Scoped deliberately to `checkRunning`, not `taskRunning` — a narrowing I made and am recording, not
hiding.** `24CODE-P27`'s own text names both flags together, but two already-accepted, FROZEN subtests —
`GCODEp_close_while_paused_discards_the_result` and
`GCODEp_new_workspace_while_paused_discards_the_result` (`G-CODEp`, round 5, accepted `r19`) — require
`POST /v1/code/close` and a second `POST /v1/code/workspace` to SUCCEED while a task sits paused
mid-turn, on the understanding that the superseded task's result is discarded safely once
`Mirror.WriteFile`'s `closed` check starts refusing. A task's writes are always Mirror-mediated, so
ending its session mid-task is already safe by construction — unlike a check's real subprocess, which
never goes through `Mirror.WriteFile` at all (`G-L39-C7d`, by design). Gating `taskRunning` into this
exclusion would require un-freezing and rewriting `G-CODEp`'s own accepted assertions, which this role's
§6 does not let me decide alone. Filed `D-C2` in `ops/conductor/DECISIONS-PENDING.md` for a fresh
adjudicator, recommending option 1 (leave `taskRunning` out of scope — `24CODE-P27`'s own measured
evidence exclusively exercises a check, never a task).

**Also amended** `docs/07-APP-API.md`: the `/v1/code/workspace` and `/v1/code/close` route rows, and the
"one writer at a time" paragraph, now name the new `409 check-running` case and explicitly state that a
task supersession is unchanged (still succeeds, discards safely).

## 3. Full integrity set, this round

`CGO_ENABLED=1 go build ./...` clean; `sh scripts/citations.sh --check` violations=0 (cited=423,
resolving=418 — up from 421/416, the two new `24CODE-P27`/`D-C2` citation sites); `sh scripts/lineage.sh
--check` violations=0 (files=420, json-bindings=9); `CGO_ENABLED=1 go test -tags gate -count=1 -run
TestG09 ./gates/D0/` ok; `just tripwire` (foreground, to completion) deterministic subset GREEN.

**One self-caught mistake, named:** my first `sh scripts/citations.sh --check`/`TestG09` pass this round
FAILED — `TestG09` reported two id-shaped strings (from `OPEN-FINDINGS.md`'s own text, unrelated to this
round's work) as unrouted, cited only because they appeared in a scratch backup copy of
`OPEN-FINDINGS.md` I made for `CLAUDE.md`'s own post-edit line-count check and left sitting in the repo
root. Removed it; both checks went clean. A reminder that this role's own scratch files are exactly as
capable of tripping the citation census as product code is — `git status --porcelain`
before every integrity run, not just before `mutants.sh`.

## 4. What the builder (`b33`) got right

The commit that landed `b33`'s fix explicitly flagged its own gap ("the fix releases `actMu` after
`closeSession` and before the shred; `24CODE-P19` asked for the lock to be held until the shred is
verified") rather than letting the acceptance round discover it cold. That is exactly the channel
`CLAUDE.md`/`docs/03`'s own discipline wants — named uncertainty, not a report polished past what was
actually built — and it is why this round's acceptance could record the residual precisely instead of
reconstructing it from scratch.

## 5. Next actionable work

Builder: `cmd/scd/code.go`'s `openWorkspace`/`closeSession` each gain the `checkRunning` check-and-set
(the fifth/sixth `D-10` family members), and `handleCodeClose` gains an error path (`cmd/scd/code.go:
537-544` currently has none) to answer `409 {error, refusal:"check-running"}`. Separately, and lower
priority: the residual named in §1 (a pause-the-destroyer lever for the zeroize shred span) is reviewer
authoring work for a future round, not yet scheduled — recorded so it is not lost, not claimed as this
round's own next step. `24CODE-P20` (MED, rails) stays dual-hand gated per the ADDENDUM, not solo reviewer
work.
