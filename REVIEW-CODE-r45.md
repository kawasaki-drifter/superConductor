# REVIEW-CODE-r45 — `G-CODEah` (D-12): the check-announce pause lever, gated RED against `24CODE-P32`/`P33`

**Tree:** `surface/code`. **Phase:** reviewer, round 45. **Starting point:** `ae303e146` (OPERATOR HAND:
file `24CODE-P33`) at `HEAD`.

## 1. Which work this is

The newest commits on this tree are the prover's pass eleven (`43d62ac5f`, `24CODE-P32`) and the
operator's session hand's own ruling on it (`ae303e146`, `24CODE-P33`). The ruling is explicit and
ordered: "(3) Order: reviewer gates `G-CODEah` RED; builder makes the span atomic; reviewer verifies its
mutants one by one; the hand re-sweeps `gates/code`." That is this round's work, and the tree's queue
section (`ops/conductor/ADDENDUM.md` §0) names `24CODE-P27`/`24CODE-P28`'s own prover-measured gap —
exactly these two findings — as coming "before the bake-off instrument," so this is also the
highest-priority actionable item in the tree right now.

`24CODE-P32` (prover, pass eleven): `runTaskCheck` (`cmd/scd/code.go:1010-1022`) checks whether the
session has been superseded under `e.mu`, releases it, THEN acquires `e.actMu` to announce
`taskCheckRunning`. Every other member of this exclusion table (`runCheck`, D-10) does its own
check-and-set inside a single `actMu`-held span. In the gap — two Go instructions, no lock held, no real
subprocess alive yet — a closer (`closeSession`, `openWorkspace`, `endSessionForZeroize`) can observe
`taskCheckRunning == false` and tear the session/mirror down as if nothing were running, right before the
task's own jailed `run_check` was about to start. Measured by the prover two ways (3,300-trial natural
sweep, 0 hits — the window is narrow; forced-sequence execution of the real, unmodified segments, 100%
reproduction). `24CODE-P33` rules it accepted as filed, names the fix shape for the builder (one atomic
`actMu` span, nesting `e.mu`'s read inside it, matching `runCheck`), and names this gate's own lever and
its three subtests precisely enough that authoring it was substantially transcription-plus-verification,
not invention.

## 2. What I wrote

- **`gates/code/CONTRACT.md` Amendment (round 18), D-12** — the check-announce pause lever: a
  gate-composition pause point inside `runTaskCheck`, called at the exact textual point between the
  supersede check and the `taskCheckRunning` announcement, regardless of which locks are held there
  (today: none; after the fix: `actMu`). Named, not wired — per Amendment round 8's own standing
  practice ("name the lever and its exact trigger in the CONTRACT; the builder wires it; the gate drives
  it"), carried forward identically for D-4, D-9 and now D-12. Field name given for the builder:
  `checkAnnouncePause func()` on `codeEngine`, no-op in the LIVE composition.
- **`gates/code/g_code_test.go`** — three new subtests, following this file's own established
  ARM/PAUSED/RESUME sentinel convention (D-4's `codeReadArmSentinel` family) for the three new
  `code-gate-ah-announce-*` sentinels:
  - `GCODEah_close_cannot_slip_in_between_supersede_check_and_announcement` (under `TestCode`)
  - `GCODEah_workspace_switch_cannot_slip_in_between_supersede_check_and_announcement` (under `TestCode`)
  - `GCODEah_zeroize_cannot_slip_in_between_supersede_check_and_announcement` (under `TestGCodeagZeroize`,
    the real sealed zeroize boot `G-CODEag`'s own zeroize half already uses)

  Each arms the lever, drives a task's own `run_check` against `G-CODEad`'s shared heartbeat script
  (`ad_pause_check.py`, `codeADTaskCheckMarker`), waits for the lever's own PAUSED sentinel (proving the
  pause landed BEFORE the real subprocess ever starts), fires the ending action in the background, and
  asserts it does not answer. Releasing the lever lets the real subprocess start; the subtest then reuses
  `G-CODEag`'s own heartbeat-liveness check to confirm the ending action still waits while the real jailed
  run is alive, then asserts the same three terminal properties `G-CODEag`'s own subtests already assert
  (answers correctly; task stream ends in exactly one `error`; the mirror/code-root holds no file two
  seconds later).

## 3. Verification — RED, as expected, via the documented shape

No lever exists yet (`code_gate.go` has no hook at this call site, `codeEngine` has no field for one), so
every new subtest fails at `waitForAhAnnouncePauseSentinel`'s own 10s bound — the same "sentinel never
appears because the mechanism doesn't exist" shape every first-round lever amendment in this file uses
(D-4's, D-9's, D-11's own authoring rounds), not a hang and not yet the sharper race reproduction.

```
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCode$' -v ./gates/code/...
  67.99s — both new GCODEah subtests FAIL at waitForAhAnnouncePauseSentinel's 10s bound.
  All 46 pre-existing subtests PASS, no rot.

CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCodeZeroize$|TestGCodeagZeroize$' -v ./gates/code/...
  28.33s — TestCodeZeroize PASSES; both pre-existing TestGCodeagZeroize subtests (G-CODEag's own
  operator-check and task-check halves) PASS, no rot; the new GCODEah zeroize subtest FAILS at the
  same sentinel-timeout shape.

gofmt -l gates/code/g_code_test.go    clean
go vet -tags "gate livegate" ./gates/code/...   clean
```

**Named, not hidden, what this round's RED does NOT yet prove:** it proves "the lever is absent," not
"the race reproduces." `24CODE-P33`'s own ruling text predicts a sharper failure once the lever exists
("close answers during the pause because the flag is still `false`") — that is observable only against
the CURRENT two-mutex code, and becomes unobservable (by ordinary mutex contention, not by anything this
gate adds) once the atomicity fix also lands, because the builder's own fix and the lever's hook share one
call site. I did not attempt to separately prove the sharper RED in an intermediate state (lever wired,
fix not yet landed) — the ruling's own order lands them in the same builder change, and inventing a
separate intermediate step to observe a RED this round already correctly reports would be new,
unrequested scope.

## 4. `OPEN-FINDINGS.md`

Backed up to `tmp-openfindings-r45.bak` (repo root), appended a narrative note to `24CODE-P33`'s own
Status cell recording the gate's authorship and RED verification — did not touch the leading `OPEN` word
(it is not closed; builder and the hand's sweep are still owed). Line count unchanged (428/428),
`sh scripts/citations.sh --check` violations=0 before and after. Deleted the backup before running `just
tripwire`/`TestG09`, per `REVIEW-CODE-r44`'s own named near-miss.

## 5. Integrity checks

```
CGO_ENABLED=1 go build ./...                                        clean
sh scripts/citations.sh --check                                     violations=0 (cited=430, resolving=425)
sh scripts/lineage.sh --check                                        violations=0 (files=452, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   ok
just tripwire (foreground, to completion)                           deterministic subset GREEN
```

## 6. What I did NOT do

- Did not touch `cmd/scd/code.go` or `cmd/scd/code_gate.go` — the lever's field and its wiring are
  builder work, named in the CONTRACT, not written here (this role's §0/§6, and the exact precedent
  D-4/D-9/D-11's own authoring rounds set).
- Did not run `mutants.sh` at all — nothing built yet to mutate; the three mutants `24CODE-P33` already
  names are acceptance-round work, after the builder's fix lands.
- Did not touch the leading `OPEN`/`CLOSED` word of `24CODE-P32`/`24CODE-P33`'s own rows — only appended
  a progress note to `P33`'s Status cell, same append-only discipline `REVIEW-CODE-r44` used.
- Did not run or ask for the `gates/code-eval` sweep or the bake-off run — both are the operator's hand's
  per the ADDENDUM, and `24CODE-P33` itself is the higher-priority item this round regardless.
- Noticed `ops/conductor/STOP` is still present — read by the driver between arcs, not by me; finished
  this round exactly as planned.

## 7. Next actionable work

- **Builder, immediately:** make `runTaskCheck`'s supersede check and its `taskCheckRunning` announcement
  one atomic span under `e.actMu` (nesting the `e.mu` session read inside it, matching `runCheck`'s own
  shape), and wire D-12's `checkAnnouncePause` hook at the point this amendment names (no-op in
  `code_prod.go`, sentinel-driven in `code_gate.go`, the same convention D-4/D-9/D-11 already use).
- **Reviewer, next round:** verify the three mutants `24CODE-P33` already names against the builder's
  landed fix (split the span back into two locks; announce after the pause instead of before it; a closer
  reads `taskCheckRunning` outside `actMu`) — individually, in the foreground, per the ADDENDUM's standing
  order for this tree.
- **The `24CODE-P19` shred-race residual** (`REVIEW-CODE-r44.md` §7) and `24CODE-P9`'s race half /
  `24CODE-P21` remain outstanding, lower priority than `G-CODEah`'s own acceptance.
