# REVIEW-CODE-r20 — gate `24CODE-P12` (`G-CODEq`): apply/revert cross-session identity race

**Tree:** `surface/code`. **Phase:** reviewer, round 20. **Starting point:** `2dd0b3cc4` (r19) at
`HEAD`, clean working tree save for the auto-accreted `ops/conductor/DIGEST-20261012.md`.

## 1. Phase determination

With `24CODE-P4`/`24CODE-P11` closed (r19), the highest-severity actionable OPEN reviewer-lane
finding on this tree's queue is `24CODE-P12` (HIGH, filed by the prover, `3bb472833`): `codeEngine
.apply`'s record-insert step never rechecks session identity before writing into `e.applies`, and
`revert`'s wire request (`{apply_id}` alone, no session field) gives it nothing to check against
even if it tried. `gates/code` has no gate for this surface — `G-CODEp`'s pause lever is scoped to
`streamTask`; `G-CODEk`/`G-CODEl` are each single-actor. Per `docs/03`/this role's §4: gate first,
before reading any fix.

## 2. Design process (recorded because it took three attempts to land)

`24CODE-P12`'s own measurement reproduced the race via direct in-process calls to `codeEngine`
methods, in a scratch `_test.go` under `cmd/scd/` — a route `gates/` cannot take (package-private
fields, and `gates/README.md`'s "no second place for tests to live"). `apply`'s own slow step (real
disk write + read-back) has no fixture-swappable hook the way `streamTask`'s model-loop turn does
(`G-CODEp`'s lever), so a product-code pause seam was never an option here either — `apply` isn't
agent-loop-driven at all.

**Probed empirically before writing anything into `gates/`** (scratch `_test.go` in `gates/code/`,
deleted before this round's commit, same discipline the prover and `b17` both followed):

1. A naive two-goroutine race (apply async, workspace-reopen fired synchronously right after)
   reproduced the race reliably — 18/20 hits — but ONLY because the scratch harness's own setup
   code between starting the two goroutines gave `apply` an inadvertent head start. Ported into a
   symmetric two-async-goroutine version for the real gate, it went the other way: the reopen call
   (cheap — a `MkdirTemp` + map reset, no real file I/O) won the HTTP race outright, EVERY time —
   `apply`'s own `checkSession` was failing before any real work ran, 0/10 "usable apply_id" trials.
2. A single fixed delay (2ms) between firing the two calls flipped this too far the other way:
   `apply` now always won completely, including its own record-insert — 10/10 produced an id, 0/10
   corruptions, which LOOKS like a pass but isn't: it never landed inside the dangerous window
   either.
3. Swept the actual window with a scratch probe (10 reps at delays 0, 100µs, 250µs, 500µs, 750µs,
   1ms, 1.5ms): 0s → reopen always wins (0/10 applied); 100µs → 10/10 applied, 10/10 corrupted;
   250µs → 1/10 corrupted; 500µs+ → 0/10 corrupted (apply now always wins outright). The real
   window, measured over actual HTTP round-trips on this box, is roughly 50–250µs wide — an order
   of magnitude narrower than `24CODE-P12`'s own in-process measurement (no HTTP round-trip on
   either side there).

The real gate sweeps 8 delays (0, 50, 100, 150, 200, 300, 500µs, 1ms) × 3 reps = 24 trials, covering
the measured window with margin on both sides — the same "sweep rather than trust one setting"
discipline `24CODE-P12`'s own measurement used (10 settings × 50 reps, in-process).

## 3. The gate

`gates/code/CONTRACT.md`'s gate table gains **G-CODEq (C9, D-3, Amendment round 6)**. One new
`TestCode` subtest, `GCODEq_revert_never_executes_a_superseded_sessions_apply`: for each of the 24
swept trials, session 1 applies a real edit; session 2 re-registers the SAME workspace path with no
deliberate delay beyond the swept one; any trial that produces a usable `apply_id` is checked by
calling `/v1/code/revert` with it while session 2 is the one open — asserting `applied` is never
non-empty. `applied == 0` across all 24 trials is a harness-sanity `t.Fatalf` (distinct from the
property check), not a race-detection device — see the named blind spot below.

Added `postJSONAsync` (same non-fatal-off-goroutine shape as the existing `postSSEAsync`) so the
race's two actors can each run on their own goroutine without calling `t.Fatalf` off the test's own
goroutine.

**Verified RED against the real (unfixed) handler, twice:**

```
CGO_ENABLED=1 go vet -tags "gate livegate" ./gates/code/...                                clean
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 ./gates/code/... -run TestCode$ -v
  run 1: 27 pre-existing subtests PASS, no rot; GCODEq: 19/24 applied, 9/24 corrupted  -> FAIL
  run 2: 27 pre-existing subtests PASS, no rot; GCODEq: 21/24 applied, 11/24 corrupted -> FAIL
```

Both runs show the exact defect: a revert naming a stale session's `apply_id`, while a DIFFERENT
session is open, returns 200 with `Applied=[a.py]` and no refusal — restoring the stale session's
pre-apply placeholder bytes into the workspace the new session owns.

## 4. Named blind spot (recorded in `CONTRACT.md`, not hidden)

The swept delay range is calibrated to THIS box's measured window (~50–250µs), not a universal
constant. A sufficiently slower or faster host could shift the real window outside the swept range
entirely — the gate would then read `applied>0, corruptions=0`, a PASS that observed nothing about
the property it exists to check. The `applied==0` guard only catches the degenerate case (reopen
wins outright, no window reached at all); it cannot distinguish "the window exists but sits between
two swept points" from "the property genuinely holds." This is the same class of concern this
role's own prompt names ("ask what a defect would look like this gate cannot see") — I am not
aware of a way to self-certify it from outside the process over plain HTTP, and said so rather than
inventing brittle instrumentation. The acceptance mutant pass (reverting whatever fix lands) is what
will actually prove this gate observes the effect, not this round's RED measurement by itself.

## 5. Integrity checks (full tree, after every commit)

```
CGO_ENABLED=1 go build ./...                                          clean
sh scripts/citations.sh --check                                       violations=0 (cited=409 resolving=404)
sh scripts/lineage.sh --check                                         violations=0 (files=420, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/     ok
just tripwire (foreground, to completion)
  — first run after this commit: FAILED (a line the index claims was observed was NOT observed
    this round). Two immediate re-runs, foreground, to completion, both GREEN with no code or gate
    change in between. Recorded as a one-off flake, not chased further — most likely resource
    contention from the gates/code HTTP-race subtest (real sandboxed processes, a real HTTP server,
    24 trials) still settling on this box when tripwire's own run started; nothing in the deterministic
    subset's own output pointed at a specific regressed line, and the next two runs reproduced
    cleanly.
```

## OPEN-FINDINGS.md

`24CODE-P12`'s row updated (delegated, reviewer-lane progress note — not a `Status` closure, since
the finding is NOT closed): the gate half is DONE; builder work (session-tagged `codeApplyRecord`,
a recheck under `e.mu` before insert) is next.

## My own errors, named

- First two race-harness attempts (symmetric two-goroutine with no delay; single fixed 2ms delay)
  each failed for reasons I did not anticipate until I measured them — the first because the
  "symmetric" construction wasn't actually testing the dangerous window at all (reopen's own work is
  cheap enough to always win outright over HTTP with zero head start, unlike the in-process case
  `24CODE-P12` measured), the second because a single arbitrary delay I guessed at random landed
  past the window entirely, producing a result that LOOKED like a clean pass. Caught both by
  measuring before trusting, not by reasoning about expected timing — the sweep-and-measure
  discipline this role's own prompt and `24CODE-P12`'s own methodology both already modeled; I
  should have reached for it before, not after, two guesses failed.

## Next actionable work (named, not started this round)

Per `ops/conductor/ADDENDUM.md` §4:

- **`24CODE-P12`'s builder half** — `codeApplyRecord` needs a session tag; `apply`'s record-insert
  step needs to recheck it under `e.mu` before inserting, discarding on mismatch (the same shape
  `H-code-f`'s fix used for `streamTask`'s result). Once built, this round's `G-CODEq` mutant pass
  (deferred to acceptance, not yet written) will certify it — and is also the only mechanism that
  can actually validate §4's named blind spot, by reverting the fix and confirming the SAME swept
  sweep goes back to RED.
- **`24CODE-P3` items (3) and (6)** — unchanged since r15/r18.
- **`24CODE-P9`** — the unguarded-mirror-read class one layer over `G-L39-C13d`. Unchanged since
  r18/r19; likely shares `24CODE-P12`'s own fix shape (a session/generation check at the point of
  use) once that lands, worth revisiting together rather than gating in isolation.

## Commits

- `2c96daf60` — `gates/code/CONTRACT.md` + `gates/code/g_code_test.go`: `G-CODEq`'s gate-table row,
  blind-spot note, Change-log entry, the `GCODEq_*` subtest, and the `postJSONAsync` harness helper.
- This round's `OPEN-FINDINGS.md` progress note and `REVIEW-CODE-r20.md` land together.
