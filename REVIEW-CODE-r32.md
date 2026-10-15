# REVIEW-CODE-r32 — rot repair + G-CODEaa/ab/ac's mutant pass; D-C1 filed and crossed with `24CODE-P24`; `G-CODEad` gated RED

**Tree:** `surface/code`. **Phase:** reviewer — §3 ACCEPTANCE (the owed mutant pass for `24CODE-P17`'s
record lever) and §4 GATE THE NEXT UNIT (`24CODE-P24`'s ruling on `24CODE-P23`). **Starting point:**
`8cdeb0695` (REVIEWER r31, `G-CODEaa`/`G-CODEab`/`G-CODEac` gated RED) at `HEAD`.

## 0. Which work this is

Per `REPORT-CODE-b30.md`'s own "next actionable work," this round's first job was the acceptance mutant
pass for `G-CODEaa`/`G-CODEab`/`G-CODEac` (`24CODE-P17`'s record lever, D-9), individually verified in
the foreground per `ops/conductor/ADDENDUM.md` §0. Before writing any new mutant, I ran the tree-wide
rot check (`sh scripts/mutants.sh --verify-applies gates/code`) — the standing discipline memory records
from `REVIEWER r138` ("run the tree-wide rot check EVERY round") — and it found six, not zero.

Mid-round, the prover's pass eight (`8a235356f`, `24CODE-P23`, HIGH) landed, falsifying `24CODE-P22`'s
own closing premise: `POST /v1/code/check` is a second mirror writer `G-CODEz`'s `taskRunning`/`actMu`
exclusion never names. I filed `D-C1` (the fix-shape question) to `DECISIONS-PENDING.md`, since the two
candidate fixes answer the wire differently and this lane does not rule on its own
(`ops/conductor/ADDENDUM.md` §1). The operator's hand had already ruled the identical question as
`24CODE-P24` eleven minutes before I filed — the two crossed, as `ea8e7d551`'s own commit message says.
Once `24CODE-P24`'s ruling landed, gating it was this round's next actionable `Q-L3.9` work.

## 1. Rot repair (before any new mutant work)

`sh scripts/mutants.sh --verify-applies gates/code` found six mutants ROTTED:
`g-codec-skip-record.sh`, `g-codep-no-supersede-recheck.sh`,
`g-codet-revert-releases-lock-before-write.sh`, `g-codev-apply-releases-lock-before-write.sh`,
`g-codew-apply-skips-record.sh`, `g-codew-revert-skips-record.sh`. All six were genuine consequences of
`b30`'s own D-9 refactor landing (`1db5a3f5a`), none a fresh authoring mistake: `apply`/`revert`/
`recordCodeAct` dropped their `record recordFunc` parameter for the new `e.record` field, `streamTask`'s
supersede-recheck-to-record span moved under `actMu` (D-9, `H-code-k`), and `apply`/`revert`'s
`recordCodeAct` error paths gained undo-on-fail bodies (D-9, `H-code-l`) — every rotted anchor's text
changed shape under one of those three edits. Re-pointed each anchor at the current source, same single
mutation each already certified (confirmed by `python3`'s own regex extraction against the live file
before writing any replacement, not by eyeballing a diff). Re-verified: `--verify-applies gates/code`
clean (34/34), then each of the six individually in the foreground
(`sh scripts/mutants.sh --apply gates/code/mutants/<name>.sh`) — all six RED, GREEN before the mutation.
One transient `INCONCLUSIVE` (`g-codew-apply-skips-record.sh`'s first attempt: `just run` did not boot
within its own 25s bound — `ops/conductor/ADDENDUM.md` §0's "one machine, two loops," the main tree's
own L3.8 build sharing the box) cleared on an immediate retry; not a gate defect.

## 2. Acceptance mutant pass for `G-CODEaa`/`G-CODEab`/`G-CODEac`

Four mutants added, per `CONTRACT.md`'s own "What `G-CODEaa`/`ab`/`ac` cannot see" and the three
named defects (`H-code-k`/`H-code-l`/`H-code-b`):

- `g-codeaa-record-outside-lock.sh` — `streamTask` releases `actMu` right after the supersede recheck,
  before the record append, reopening `H-code-k`'s exact gap.
- `g-codeab-apply-skips-undo.sh` / `g-codeab-revert-skips-undo.sh` — each drops its own undo-on-fail
  body (apply: restore pre-call bytes, drop the orphaned `e.applies` entry; revert: restore the applied
  bytes, re-insert the entry), keeping only the error return — two independent mutants, since apply and
  revert are separate call sites (`H-code-l`'s own reasoning, restated).
- `g-codeac-task-serves-despite-record-fail.sh` — swallows the record error in `streamTask` and serves
  the result anyway — `H-code-b`'s gap, reachable for the first time now that D-9's lever exists to
  actually fail the call.

All four individually verified RED in the foreground (`sh scripts/mutants.sh --apply
gates/code/mutants/<name>.sh`), GREEN before the mutation. `--verify-applies gates/code` clean (38/38)
after. `H-code-k`/`H-code-l`/`H-code-b` updated in `CONTRACT.md` (MUTANT-VERIFIED, DISCHARGED pending
the operator's hand's full sweep).

**The newest `ops/conductor/SWEEP-CODE-*.md` (`SWEEP-CODE-20261013-0113.md`, commit `e8f42b464`) does
NOT cover this work** — it predates both the rot and this round's four new mutants. Per
`ops/conductor/ADDENDUM.md` §0, I did not wait for a fresh sweep: recorded "full sweep pending —
operator's hand" on `24CODE-P17`'s standing and moved to the next actionable work.

## 3. `D-C1` filed, crossed with `24CODE-P24`

`24CODE-P23`'s own §5 names two fix shapes that answer the wire differently (wait-or-refuse a
concurrent check vs. a silent snapshot-write supersession) — gating either before a mechanism is chosen
would presuppose the ruling or assert nothing concrete. Filed `D-C1` to `DECISIONS-PENDING.md`
(recommending option 1: extend the `actMu`/`taskRunning` family rather than reopen `gates/L3.9`'s frozen
`codeagent.Apply`/`ChangeSet` signatures). The operator's hand had already ruled the identical question
eleven minutes earlier, filed as `24CODE-P24` (`44f5dcee8`) and the ruling itself (`ea8e7d551`) — option 1,
"refuse, never wait," matching my own recommendation independently. `ea8e7d551` cleared my `D-C1` from
`DECISIONS-PENDING.md`'s OPEN section so the adjudicator lane does not rule it twice. Cross-referenced
`24CODE-P3` item 1's own Status cell: it had read as closed once `24CODE-P17`'s three rulings
mutant-verified this round, but `24CODE-P23` reopens its own C6 property through the second writer —
noted rather than left silently stale.

## 4. `G-CODEad` gated RED, per `24CODE-P24`'s own spec

`24CODE-P24`'s ruling names the gate's exact shape: a fixture script run through the REAL,
unmodified `codeagent.RunCheck` (the same idiom `gates/L3.9`'s own accepted `G-L39-C7d` uses for
"honest check still runs"), writing its own `paused` marker then polling for `resume` — no gate-only
Go lever, unlike every other D-item in this file. Authored:

- `gates/code/CONTRACT.md` Amendment (round 13): D-10 (the check-running flag, restated from
  `24CODE-P24`'s own ruling text, the same family as D-8's `taskRunning`), `G-CODEad`'s gate table (two
  halves: check-in-flight refuses task/apply/revert/a-second-check; task-in-flight refuses check).
- `gates/code/g_code_test.go`: `codeADPauseScript`/`codeADPauseScriptBody` (the fixture — writes
  `ad-check-paused`, polls for `ad-check-resume`, bounded 8s inside `codeLimits.Wall`'s 10s sandbox
  kill), `codeMirrorDirFor` (globs `<rundir>/.run/code/mirror-*` for the one holding the fixture script
  — no wire field names the mirror's own absolute path, so this is the harness's own lookup, not a new
  product seam), and two new `TestCode` subtests: `GCODEad_check_in_flight_refuses_task_apply_revert_and_a_second_check`
  (reuses `postJSONAsync`/`waitForPauseSentinel` against the real sandboxed pause) and
  `GCODEad_task_in_flight_refuses_check` (reuses `G-CODEp`'s own `codePauseMarker` lever verbatim for
  the reverse direction).

Verified RED against the real, unfixed handler (`CGO_ENABLED=1 go test -tags "gate livegate" -count=1
-run 'TestCode$' -v ./gates/code/...`, two runs, 32.9s/33.1s): `GCODEad_check_in_flight_*` FAILS at its
own first assertion — `POST /v1/code/apply` answers `200` while the check sits paused inside the real
sandbox (confirmed the check's own `ad-check-paused` sentinel was present first, ruling out "the check
never ran"); `GCODEad_task_in_flight_refuses_check` FAILS the same way — `POST /v1/code/check` answers
`200` while the paused task sits mid-turn. All 38 pre-existing subtests PASS both runs, no rot. `go vet
-tags "gate livegate" ./gates/code/...` clean. No mutants this round — nothing built yet to mutate
against D-10 (same reasoning every first-round amendment in this file uses).

Full integrity set, this round: `sh scripts/citations.sh --check` violations=0 (cited=421
resolving=416); `sh scripts/lineage.sh --check` violations=0 (files=420, json-bindings=9);
`CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` ok; `just tripwire` (foreground, to
completion) deterministic subset GREEN.

## 5. The builder's `## HOLES`

`REPORT-CODE-b30.md` recorded none newly ("`gates/code/CONTRACT.md`'s own scope-limit note... is the
reviewer's own scope-limit record, not something this round's implementation could close"); carried
`24CODE-P19`/`24CODE-P20` unchanged (reviewer-first / rails, not builder's).

## 6. What I got right / wrong, named

- **Right:** running `--verify-applies` before any new authoring this round, per the exact discipline
  `REVIEWER r138`'s memory names — it found six rotted mutants I would otherwise have built on top of
  silently.
- **Right, independently confirmed:** `D-C1`'s recommendation (option 1, extend the `actMu` family)
  matched the operator's own ruling on the identical question, reached independently before I saw
  `24CODE-P24` existed.
- **A process note, not a mistake:** `D-C1` and `24CODE-P24` crossed — I filed a decision the operator's
  hand had already ruled eleven minutes earlier. Nothing to repair; `ea8e7d551` cleared it correctly.
  Worth naming because it is the predictable cost of two hands working the same tree's ledger
  concurrently, not a process failure on either side.
- **Expect to be wrong, say so (nothing caught yet):** `G-CODEad`'s mutants are unwritten — this round's
  RED is the only evidence so far that the property is real and the gate observes it, not a mutant pass.

## 7. Next actionable work

Builder: `D-10`'s check-running flag — `runCheck` gains a check-and-set at its own top (refusing `409`
immediately if either `e.taskRunning` or the new flag is set) and a deferred clear at its end;
`apply`/`revert`/`streamTask`'s existing `e.taskRunning` checks each gain a sibling check against the
new flag, in both directions; `handleCodeCheck` gains the `errCodeCheckRunning`→`409
{error,refusal:"check-running"}` mapping `handleCodeApply`/`handleCodeRevert`/`handleCodeTask` already
have for `errCodeTaskRunning`.

Reviewer, once that lands: the acceptance mutant pass for `G-CODEad` (drop the in-flight state from
`runCheck`; drop the check from `apply`'s/`revert`'s/`streamTask`'s refusal, per `24CODE-P24`'s own
named mutant shapes), individually verified in the foreground. `24CODE-P23` closes with it, not before.
Then, per `24CODE-P17`'s own text once its full sweep is cited: `24CODE-P3` item 7 (the full `gates/code`
sweep and the LIVE full-bait mutant), declare L3.9 ready, and start `Q-L5.8`'s wire-half exam.
