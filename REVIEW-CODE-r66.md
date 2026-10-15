# REVIEW-CODE-r66 — gate `D-18`/`G-CODEar`/`G-CODEas` (`24CODE-P41`, MED, `D-C8`)

**Tree:** `surface/code`. **Phase:** reviewer, round 66. **Starting point:** `211a6206f` (REVIEWER r65:
accept `D-17`/`G-CODEat`/`G-CODEau`/`G-CODEav`, `24CODE-P47`/`D-C9` fully discharged) + `672f0d4a9`
(BUILDER b64: no new work, confirmed green, named `D-C8`'s gates as the reviewer's next obligation).

## 1. Orientation

Checked `ops/conductor/DECISIONS-PENDING.md` `## OPEN` — empty. Checked git status against
`gates`/`cmd`/`services`/`api`/`core`/`scripts`/`superConductor` per the addendum's pre-flight — clean
(two untracked `ops/conductor/DIGEST-*.md` files and an `ops/conductor/STOP` file appeared this round;
none are mine to touch — the addendum: `STOP` is read by the driver between arcs, not by me, and does
not cut a pass short). Read `ops/conductor/DECISIONS-LOG.md`'s `D-C8` entry in full, against the
CURRENT, unfixed `cmd/scd/main.go`/`cmd/scd/code.go` before writing anything (same discipline every
amendment in `gates/code/CONTRACT.md` uses): `endSessionForZeroize` hands `actMu` back HELD
(`cmd/scd/code.go:784`, round 23/`D-13`'s own accepted span) and `shredEffect`
(`cmd/scd/main.go:1043`) defers its release past the WHOLE `cryptoshred.Shred(shredHalves...)` call —
every half, not only the code-mirror one `D-13`'s own lever targets.

## 2. The round-24 acceptance's own measurement was scoped too narrowly — corrected, not re-litigated

`D-C8`'s ruling rests on the prover's pass fifteen: round 23's own acceptance (`REVIEW-CODE-r55.md`'s
commit, this file's own Change log) measured `Destroy`+`Gone`'s wall time against `bootSealedCodeFixture`
with an EMPTY sealed store, staging dir and compute root, and reported "no fresh finding filed." But the
widened span it accepted covers FOUR halves, not one — sealed, staging, compute, THEN the code-mirror
half it actually timed — and the prover measured the first three, over real durable-disk corpora, at
~0.6s/GiB. Appended a **Correction (round 32/r66)** row to `gates/code/CONTRACT.md`'s own Change log,
beside the original (not editing it — this file's own round 21/r52 precedent for handling a historical
row later found incomplete). The underlying `G-CODEaj` gate and its mutant pass are untouched and
correct as far as they go; the acceptance PROSE overclaimed "the consideration against does not
materialize" for a span it had not fully measured.

## 3. `D-18` — the narrowed `actMu` span and the `zeroizing` flag

Gated per `D-C8`'s own three-part ruling, restated as frozen properties in `gates/code/CONTRACT.md`'s
new `### D-18` section:

1. `actMu` held ONLY around the code-mirror half's own `Destroy` AND `Gone` — the builder's own internal
   decomposition, not pinned by name.
2. A new `codeEngine.zeroizing bool` (guarded by `actMu`, same family as `checkRunning`/
   `taskCheckRunning`) spans the WHOLE shred (all six halves) independent of where the lock itself is
   held — set before `endSessionForZeroize`'s teardown, cleared (via `defer`, success or failure) after
   `cryptoshred.Shred(...)` fully returns.
3. `openWorkspace` checks it FIRST, before the `checkRunning`/`taskCheckRunning` logic that follows
   today — refuses immediately, `503 {error, refusal:"zeroize-in-progress"}`, new sentinel
   `errCodeZeroizing`. `docs/07-APP-API.md`'s `POST /v1/code/workspace` row amended inline (done this
   round, not deferred).
4. `apply`/`revert`/`close` need nothing new — `endSessionForZeroize` has already ended the session by
   the time any other half runs.
5. `G-CODEaj` (`D-13`) is explicitly named UNCHANGED — its own pause point and lock are untouched;
   narrowing removes the span's coverage of the three halves BEFORE the code-mirror one, nothing about
   the code-mirror half's own treatment.

## 4. `G-CODEar` — a sixth lever, for the staging half only

A deterministic proof was the only way to make "the flag, not the lock, is what refuses this call"
mechanically reliable for a half where `actMu` is (correctly) never held — so a new lever,
`zeroizeStagingPause func()`, same ARM/PAUSED/RESUME shape as `D-13`'s own (independent sentinel names:
`code-gate-zeroize-staging-{arm,paused,resume}`), wired at the identical relative placement D-13 uses
(after the staging half's own `Destroy`, before its `Gone`). New boot helper,
`bootSealedCodeFixtureWithStaging` (configures `--provision-staging-dir`, which `bootSealedCodeFixture`
never does) — a deliberately SEPARATE function body, not a refactor of the shared one, so this amendment
carries zero risk to the five already-accepted zeroize gates that call it.

New `Test` function `TestGCodeArZeroize`. Verified RED against the real, unfixed binary: fails at
`waitForZeroizeStagingPauseSentinel`'s own 10s bound — the lever does not exist, the correct "sentinel
never appears" starting state, not a hang.

## 5. `G-CODEas` — timing, not a lever, per the ruling's own second proof technique

`ComputeHalf` is unconditional, so no extra boot flag is needed. A SPARSE file (`os.Truncate`) padded
under the compute root: the shred's own `overwriteInWindows` (`services/knowledge/seal_db.go`) reads the
file's LOGICAL size via `Stat` and overwrites the full length regardless of what was actually allocated,
so creating the fixture costs nothing but the shred still pays the real cost.

**Measured, not assumed, before picking a size.** The ruling names 256 MiB as a floor. Tried it first: a
direct `go test -v -run TestGCodeAsZeroize` against the real, unfixed span answered in **214.7ms** — only
14ms over the 200ms bound this gate asserts, too thin a margin to trust against ordinary disk-speed
variance (the opposite failure this gate must avoid: a false GREEN at the exact state it needs to start
RED against). Reran at 1 GiB: **1.247s** — comfortable margin on both sides, recorded with the real
numbers in `gates/code/CONTRACT.md`'s own G-CODEas section and doc comment, not left at the ruling's
unverified floor.

A fixed 50ms stagger between firing the zeroize request (async) and the workspace request (synchronous,
timed) is named explicitly as NOT a lever — the two requests share no synchronization point of their
own and could otherwise race at the TCP accept layer in either direction; 50ms is negligible next to the
~1.2s the padded half costs.

New `Test` function `TestGCodeAsZeroize`. Verified RED against the real, unfixed binary: fails the
200ms bound exactly as predicted — `POST /v1/code/workspace`, fired ~50ms after zeroize, took
1.247373167s to answer (status 200, no refusal exists yet either).

## 6. Rot check

Reran `TestCodeZeroize$|TestGCodeagZeroize$|TestGCodeajZeroize$` after adding both new tests and the new
boot helper: all PASS, unaffected — confirmed by direct run, not inferred from "additive."
`gofmt -l gates/code/g_code_test.go` clean. `CGO_ENABLED=1 go vet -tags "gate livegate" ./gates/code/...`
clean.

## 7. Full verification this round

```
CGO_ENABLED=1 go build ./...                                                        -> clean
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestGCodeArZeroize$'
  -v ./gates/code/...                                                               -> RED as predicted
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestGCodeAsZeroize$'
  -v ./gates/code/...                                                               -> RED as predicted
CGO_ENABLED=1 go test -tags "gate livegate" -count=1
  -run 'TestCodeZeroize$|TestGCodeagZeroize$|TestGCodeajZeroize$' -v ./gates/code/... -> all PASS, no rot
gofmt -l gates/code/g_code_test.go                                                   -> clean
CGO_ENABLED=1 go vet -tags "gate livegate" ./gates/code/...                          -> clean
sh scripts/citations.sh --check                                                      -> violations=0
sh scripts/lineage.sh --check                                                        -> violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/                   -> ok
just tripwire (foreground, to completion)                                           -> deterministic subset GREEN
```

## 8. No mutants this round

Nothing built yet to mutate — the same reasoning every first-round amendment in this file uses.
Acceptance-round work once the builder's narrowed span, the `zeroizing` flag, and the staging-pause
lever land: the mutant pass, AND this role's own obligation (named in `D-C8`'s ruling) to re-measure
`Destroy`+`Gone`'s wall time against a realistic corpus rather than repeat round 23's narrow-scope
mistake.

## 9. What G-CODEar/G-CODEas cannot see

Named in full in `gates/code/CONTRACT.md`'s own "What G-CODEar/G-CODEas cannot see" section: no
symmetric lever for the sealed-store half specifically; whether `actMu` is correctly held during the
code-mirror half's own `Destroy` (not just the window after it, which is all `G-CODEaj` ever observed);
two simultaneous concurrent callers during the same paused window; the 200ms bound's own sensitivity to
a box with dramatically different disk throughput than this one.

## 10. Per `ops/conductor/ADDENDUM.md` §0

No `--verify-applies`/`--apply-all`/`--apply-live` sweep over `gates/code` is run by this role — the
operator's hand's next sweep covers it. Nothing to verify individually yet either (no mutants this
round).

## 11. Next actionable work

- **The builder:** build `D-18` — the narrowed `actMu` span, the `zeroizing` flag, the staging-half
  pause lever — once this round's commit lands.
- **The reviewer (next round with a green build):** the acceptance mutant pass for `G-CODEar`/`G-CODEas`,
  plus the re-measurement of `Destroy`+`Gone`'s wall time this round's correction names as owed.
- **The prover:** falsify `D-17` (`G-CODEat`/`au`/`av`) — still not run per `REVIEW-CODE-r65.md` §9's own
  note, unchanged this round.
- **The operator's hand:** the full `gates/code` sweep, `Q-CODE-EVAL` run-2, the `D-C7`/`D-C9` LIVE
  sessions — none mine to start; `D-C8`'s own binding order places its own re-sweep after run-2 starts,
  per the ruling's clause (3).
