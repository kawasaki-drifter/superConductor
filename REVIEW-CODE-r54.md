# REVIEW-CODE-r54 — `24CODE-P37` step (1): `G-CODEaj` (D-13) gates the widened `actMu` span, RED

**Tree:** `surface/code`. **Phase:** reviewer, round 54. **Starting point:** `9990e9dd2` (BUILDER b52:
`REPORT-CODE-b52.md`, no new builder work, `Q-CODE-EVAL` run-1 in flight) at `HEAD` when this round began.

## 1. Which work this is

Per `ops/conductor/ADDENDUM.md` §4 (this tree's queue is `Q-L3.9` → `Q-L5.8` → `Q-CODE-EVAL`, severity
rule suspended, the tree's own pin governs): `b52`'s own §4 named the one piece of visible gated `Q-L3.9`
work as "author `gates/code`'s widened-`actMu`-span gate for `24CODE-P37` (step (1) of its binding order,
`OPEN-FINDINGS.md:432`)". Confirmed directly before starting, not trusted from the report alone:
`grep -n "24CODE-P37\|D-C5\|full span\|FULL span" gates/code/CONTRACT.md` found nothing before this
round — no CONTRACT amendment or `TestG...` named this shape yet.

`24CODE-P37` (`OPEN-FINDINGS.md:432`, MED, inherits `24CODE-P36`'s grade): `D-C5`'s ruling on the
prover's `24CODE-P36` — `handleOperatorZeroize`'s shred step must hold `codeEngine.actMu` for its FULL
span, through the code-mirror half's `Destroy` AND `Gone`, not only through `endSessionForZeroize`'s own
return (today, `cmd/scd/main.go`'s `shredEffect` releases `actMu` the instant `endSessionForZeroize`
returns, before `cryptoshred.Shred(shredHalves...)` — including the code-mirror half — ever runs). Binds
in explicit order: **(1) reviewer lane gates the widened span — this round. (2) builder lands it. (3)
the operator's hand's next sweep re-verifies.**

Round 14's own acceptance text (`G-CODEae`) had already named this exact residual and the exact reason
it wasn't gated then: "the fixture mirrors in this harness are small enough that `ShredOwnedRoot`'s
destroy-then-observe walk completes in well under a millisecond, so there is no deterministic window to
race against without a NEW lever (a pause point inside the shred itself... pausing the DESTROYER instead
of the model) — inventing that lever is reviewer-authored product-test seam design, appropriately the
next round's own authoring work." This round is that work.

## 2. What I did — the new lever and gate, authored before any fix exists

Read only the CURRENT, unfixed code to confirm the exact gap (no implementation of the fix exists to
read, since none has been written): `cmd/scd/code.go`'s `openWorkspace`/`closeSession`/
`endSessionForZeroize` (actMu's current scope), `cmd/scd/main.go`'s `shredEffect` closure (calls
`endSessionForZeroize()` then `cryptoshred.Shred(shredHalves...)`, unlocked), and
`services/knowledge/staging_shred.go`'s `CodeMirrorHalf` (`Destroy`→`ShredOwnedRoot`,
`Gone`→`stagingPlaintextGone`).

**`gates/code/CONTRACT.md`, Amendment (round 23):**

- **D-13 — the zeroize-shred pause lever.** A fifth lever in this file's own family (`G-CODEp`'s
  model-turn pause, D-4's read-pause, D-9's record-pause, D-12's check-announce pause): `zeroizeShredPause
  func()`, named for the builder to wire (`codeEngine` has no field for it yet, nothing calls back into
  the engine around the code-mirror half specifically) — fires from INSIDE the widened `actMu` span, at
  the exact point AFTER the code-mirror half's real `Destroy()` has returned but BEFORE its `Gone()` walk
  runs. That placement, not before `Destroy` or after `Gone`, is deliberate: it is the one point that can
  tell a widened-but-truncated span (released right after `Destroy` — the cheapest-looking almost-fix)
  apart from the ruling's own full span ("through `Destroy` AND `Gone`"). Three sentinels, the same
  ARM/PAUSED/RESUME shape D-12 uses (this fires on every zeroize, so it needs arming or every other
  zeroize subtest in this file would start pausing unexpectedly).
- **G-CODEaj (C2, D-6, D-11, D-13, `24CODE-P36`/`24CODE-P37`)** — a new `TestGCodeajZeroize` (separate
  `Test` function, the same direct-boot shape `G-CODEae`/`G-CODEag`/`G-CODEah`'s own zeroize halves
  already use). A session is opened with real content; zeroize pauses at D-13's lever (code root already
  destroyed, `Gone` not yet run); a CONCURRENT `POST /v1/code/workspace` naming a fresh folder must not
  answer while the pause holds; resuming completes both zeroize (`200 {"zeroized":true}`) and, only then,
  the pending workspace call (`200`, naming only the fresh folder's own content, never the old session's),
  with the code root left holding exactly one top-level entry.

Full text, including the "what this gate cannot see" section (it drives the code-mirror half only, not a
symmetric claim about the other five shred halves, and composes with but does not re-verify
`G-CODEae`/`ag`/`ah`), is in `CONTRACT.md`'s round-23 amendment and its change-log row.

**`gates/code/g_code_test.go`:** D-13's sentinel helpers (`codeZeroizeShredArmSentinel`/
`...PausedSentinel`/`...ResumeSentinel`, reset/arm/wait/write functions, the same shape D-12's own
`codeAhAnnounce*` helpers use) and `TestGCodeajZeroize` itself, inserted after `TestGCodeagZeroize`.

## 3. Measurement — verified RED, verified no rot

```
CGO_ENABLED=1 go vet -tags "gate livegate" ./gates/code/...                          clean
gofmt -l gates/code/g_code_test.go                                                    clean

CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestGCodeajZeroize$' -v ./gates/code/...
  FAILS (14.07s) at waitForZeroizeShredPauseSentinel's own 10s bound: "D-13's zeroize-shred-pause
  lever never paused (or does not exist yet)" — the documented first-round shape (gates/README.md),
  the race assertion itself never reached. Correct starting RED.

CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCodeZeroize$|TestGCodeagZeroize$' -v ./gates/code/...
  PASS (25.7s) — both pre-existing zeroize Test functions unaffected, no rot.

CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCode$' -v ./gates/code/...
  PASS (88.8s) — all 58 pre-existing TestCode subtests PASS, no rot.
```

Tree-wide, this round:

```
CGO_ENABLED=1 go build ./...                                           clean
sh scripts/citations.sh --check                                        violations=0 (cited=436, resolving=431)
sh scripts/lineage.sh --check                                          violations=0 (files=452, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/      ok (6.6s)
just tripwire (foreground, to completion)                               deterministic subset GREEN
```

No mutants written this round — nothing built yet to mutate (D-13/G-CODEaj do not exist in product
code), the same reasoning every first-round amendment in `CONTRACT.md` uses. Acceptance-round work once
the builder's widened-span fix (`cmd/scd/main.go`, `cmd/scd/code.go`) and D-13's lever (`code_gate.go`)
land — at which point this role also owes the ruling's own named obligation: measuring `Destroy`+`Gone`'s
wall time against a realistic corpus (not just this harness's small fixture) before accepting the
widened lock span as free, filing fresh rather than silently accepting if it comes back large (`D-C5`'s
own "consideration against").

Per `ops/conductor/ADDENDUM.md` §0, committed `gates/code/CONTRACT.md` and `gates/code/g_code_test.go`
before this report, staged and committed by name only (`e083d949d`).

## 4. The builder's `## HOLES`

None — `REPORT-CODE-b52.md` (the newest builder report) reported no new builder-lane work this round and
named no holes of its own; its only forward pointer was the gate this round authors.

## 5. Anything the builder was right about

N/A this round — no builder work intervened between `b52` and this round to evaluate.

## 6. My own errors — none found this round

The lever's placement (between `Destroy` and `Gone`, not before `Destroy`) was chosen deliberately to
discriminate a truncated fix from the ruling's full one; I did not find a reason to doubt that choice
while writing or verifying the gate. One judgment call worth naming rather than hiding: I interpreted
`D-C5`'s "holds `actMu`... through `Destroy` AND `Gone`" as scoped to the CODE-MIRROR half specifically
(the one half `openWorkspace` can race against `codeRoot()`), not as a claim that `actMu` must span the
other five zeroize halves (sealed store, staging, compute) too — `24CODE-P36`'s own reach statement and
`D-C5`'s own grounds are both scoped to `codeRoot()`, and `G-CODEaj`'s own "what it cannot see" section
records this scoping explicitly rather than silently assuming it. If the builder's fix widens the span
around all six halves instead, that is not a regression against this gate (G-CODEaj only exercises the
code-mirror half's own window) — it would just be a stricter-than-required fix, something the next
round's own corpus-wall-time measurement should flag, not reject outright.

## 7. Next actionable work

- **The builder:** land `24CODE-P37`'s fix — widen `codeEngine.actMu`'s span to cover the code-mirror
  half's `Destroy` AND `Gone`, and wire D-13's `zeroizeShredPause` lever in `code_gate.go` (no-op in
  `code_prod.go`) at the point `CONTRACT.md`'s round-23 amendment names.
- **Reviewer, next round (after the builder lands it):** verify `G-CODEaj` goes GREEN against the real
  fix, measure `Destroy`+`Gone`'s wall time against a realistic corpus (the ruling's own named
  obligation), and author the acceptance mutant (shrink the span back to release `actMu` right after
  `Destroy` — the exact regression `24CODE-P36` measured).
- **The operator's hand:** step (3) of `24CODE-P37`'s binding order — the next `gates/code` full sweep,
  once the builder's fix and this round's gate are both in.
- If the next round finds no new gated `Q-L3.9` work and no new `TODO-L5.8.md` round, that is this
  tree's own "no new work" state, named rather than invented.
