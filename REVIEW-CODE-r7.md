# REVIEW-CODE-r7 — gate `24CODE-P4` (HIGH, prover): `G-L39-C13d` added RED, `H-code-f` recorded

**Tree:** `surface/code`. **Phase:** reviewer, round 7. **Severity rule applied** (`ops/conductor/
ADDENDUM.md` §0/§4): two HIGH, OPEN, reviewer-lane findings sit on `OPEN-FINDINGS.md` right now —
`24CODE-P3` (the five missing `docs/07` rev 3 routes + related gaps, items (1)–(6)) and `24CODE-P4`
(this round's choice, filed by the prover's first pass on this tree at `11033066b`, just before this
round started). Both are fully actionable (gate-first, no operator block). I chose `24CODE-P4` first:
it **falsifies a property this tree already called ACCEPTED** — `gates/L3.9`'s C13 (`REVIEW-CODE-r3.md`)
and `gates/code`'s C9/C11/C12 (`REVIEW-CODE-r6.md`), both green, both certified by a mutant pass — rather
than extending scope that was never built. A false "done" on already-shipped, already-certified work is
exactly what this role's §6 exists to catch ("never say a thing is done because it looks done"), and
building `24CODE-P3`'s apply/revert routes on top of the same session/mirror layer this race lives in
would only grow the surface the defect reaches. `24CODE-P3` is next, unstarted by this round, still HIGH
and still reviewer-actionable — not resolved or touched here.

## 1. Read, without trusting, before touching anything

`AUDIT-FINDINGS-2026-10-12-CODE-L39-C13-session-race.md` (the prover's finding in full),
`gates/L3.9/CONTRACT.md` §C13 (accepted `REVIEW-CODE-r3.md`), `gates/code/CONTRACT.md` §H-code-d/e
(accepted `REVIEW-CODE-r6.md`), and the production code both name: `cmd/scd/code.go`'s `openWorkspace`/
`closeSession`/`streamTask`, `services/codeagent/mirror.go`, `services/codeagent/session.go`.

```
CGO_ENABLED=1 go build ./...                                          clean
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L3.9/... ./gates/L2.1/...   ok (pre-change baseline)
```

## 2. The mechanism, confirmed by reading — no concurrency needed to witness it

`services/codeagent/mirror.go`'s `Mirror` carries no closed or generation state at all. `Close()`
(`:97-111`) empties `Root()`'s contents but leaves `Root()` itself in place; `WriteFile()` (`:65-77`)
`os.MkdirAll`s then `os.WriteFile`s against `m.root` with no check of anything. So the prover's
race is not the whole story: **a purely sequential call sequence — `Open`, capture `s.Mirror()`,
`Close(s)`, then `WriteFile` through the captured pointer — already succeeds and recreates content.**
The production race (`cmd/scd/code.go:237-243`, `streamTask` capturing `session`/`ws` under `e.mu` then
releasing it before driving the whole rest of the call) only decides WHETHER a second actor hands
`streamTask` a stale handle while it is mid-flight; it does not decide whether the write lands once it
has one — that part was never guarded, at any call rate.

This matters for how the gate is written: a **deterministic, non-flaky reproduction exists**, and it
is a strictly stronger falsification of C13's literal claim ("an ended session has no mirror and cannot
be resumed") than a probabilistic race would be.

## 3. `gates/L3.9/CONTRACT.md` §C13 amended — `G-L39-C13d` added, measured RED

Same licence `REVIEW-CODE-r4.md` used for `G-L39-C2f`/`G-L39-C2g` ("the ONE amendment this prompt's §4
permits — the acceptance itself exposed a hole in the protocol," here: a prover pass against
already-accepted work exposed it). Added to the Forbidden clause and the gate list, with a Change-log
row naming `24CODE-P4`. C1–C12, C13a–c unmoved.

`gates/L3.9/g_l39_c13_session_test.go`'s new `TestGL39C13d_WriteAfterCloseMustNotResurrect`: opens a
session, captures `s.Mirror()` (exactly `streamTask`'s own shape), closes the session, writes through
the captured pointer, and asserts nothing is observable under the mirror root afterward.

**Measured RED against the accepted, unmodified code before considering this gate authored:**

```
$ CGO_ENABLED=1 go test -tags gate -count=1 -run TestGL39C13 -v ./gates/L3.9/...
--- PASS: TestGL39C13a_SecondOpenOnSameRootRefused
--- PASS: TestGL39C13b_CloseThenReopenSucceeds
--- PASS: TestGL39C13c_TurnHistoryCappedKeepsMostRecent
--- FAIL: TestGL39C13d_WriteAfterCloseMustNotResurrect
    ...1 entries present under the mirror root after a write through a pre-Close handle ([- a.py])...
```

The other three C13 subtests, and every other gate in the package (C1, C2a–g, C3, C4, C5, C6, C8 — ran
the full package, not just C13), stay green — the new gate isolates `24CODE-P4` as a defect distinct
from everything else already accepted:

```
$ CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/L3.9/...
... (every TestGL39* PASSes except TestGL39C13d_WriteAfterCloseMustNotResurrect)
FAIL
```

**No mutant written this round.** `REVIEW-CODE-r4.md`'s own reasoning applies verbatim: mutants are an
acceptance-time instrument for GREEN gates (`gates/README.md`, this role's §3); this gate is RED today
against unmodified code, so there is nothing yet to grade. The next builder round's fix is what a mutant
would eventually be written against.

## 4. `gates/code/CONTRACT.md` amended — `H-code-f` recorded, not gated by a sham

The prover's finding has a second half `G-L39-C13d` does not reach: once a tool call lands against a
superseded session's mirror, `streamTask` still RECORDS (C9) and SERVES the terminal result for a
session `e.session` no longer points to — the record-corruption consequence, not just the file
resurrection. Fixing `G-L39-C13d` at the `services/codeagent` layer changes WHAT a tool call against a
superseded session does (it would start failing once the builder adds the generation/closed check), but
does not by itself make `streamTask` re-check `e.session` identity before recording/serving — that is a
SEPARATE check `cmd/scd/code.go` still lacks.

Tried to make this gateable at `gates/code`'s own level before recording it as a hole: the fixture
composition (`cmd/scd/code_gate.go`) is a one-call-only harness, same shape `H-code-d`/`H-code-e` already
name — no lever in it forces `openWorkspace`/`closeSession` to run while a `/v1/code/task` call is
genuinely mid-flight, short of a synchronization seam inside `cmd/scd/code.go` itself (a mid-task pause
point to wait on), which is product code this role does not write. Recorded as **`H-code-f`**, same
discipline as `H-code-d`/`H-code-e`: named, not gated by a mutant that cannot certify, pointing at
`G-L39-C13d` as the one gate that DOES reach the shared mechanism.

## 5. Integrity checks, full tree, after the amendment

```
CGO_ENABLED=1 go build ./...                                          clean
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 ./gates/code/... -run 'TestCode$' -v   PASS, 6/6
sh scripts/citations.sh --check                                       violations=0
sh scripts/lineage.sh --check                                         violations=0 (files=418, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/     ok
just tripwire                                                          deterministic subset GREEN
```

One tripwire line (`seal-fails-closed EPHEMERAL twins`) read UNREACHABLE-THIS-ROUND — "the screen is
LOCKED — the SEP will not issue a key" — an environmental condition of this box at run time, unrelated
to this round's files (`gates/L3.9`, `gates/code`), the same class of speed bump `REVIEW-CODE-r6.md` §7
already named for a different tripwire. Not forced, not worked around.

## Where the prover was right, in a way worth naming plainly

The prover's own HTTP-level attempts (0/25, 0/25) were honestly recorded as non-results rather than
"cleared" — and that honesty is exactly what let this round skip trying to repeat a flaky HTTP race and
go straight to the deterministic, sequential reproduction instead, which is a strictly better gate than
either of us would have gotten by chasing the race itself. The prover's own "shape of the fix" note
(open a session, start a task, synchronize, close/reopen concurrently, assert both halves) is correct as
a description of the FULL property; this round gates the half that is mechanically reachable without
product code and records the other half as `H-code-f` rather than forcing a flaky approximation of it.

## My own errors, named

- My first instinct was to try to reproduce the prover's own race (goroutines + `sync.WaitGroup`) as the
  gate. That would have made `--apply-all`/CI flaky by construction — exactly the kind of gate this
  project's own `docs/04` and `gates/README.md` warn against providing false confidence either way
  (an occasional RED-when-fixed or GREEN-when-broken). Caught before writing it, by first asking "is
  there a deterministic reproduction of the SAME mechanism" and finding there is (§2) — not by running
  the flaky version and noticing it was flaky.

## Where this leaves the queue

`24CODE-P4` is gated: `G-L39-C13d` RED against the accepted code, `H-code-f` recorded for the half it
does not reach. Both are reviewer-done; the fix (a generation/in-use check on `Session`/`Mirror`, and a
session-identity re-check in `streamTask` before record/serve) is builder work, next round, not
foreclosed on how it gets there (either direction the CONTRACT names — refuse the stale write, or make
close/reopen wait for an in-flight task — satisfies `G-L39-C13d`). `24CODE-P3` (items (1)–(6), the missing
routes and related gaps) remains the other open HIGH, untouched by this round, and is reviewer-first work
for whichever round picks it up next — building those routes on top of a session layer this round just
proved broken would only be worth doing after (or carefully alongside, gate-first) this fix lands.
