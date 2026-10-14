# REPORT-CODE-b68 (surface/code) — D-18 built: `zeroizing` flag + actMu narrowed to the code-mirror half, G-CODEar/G-CODEas GREEN

**Tree:** `surface/code`. **Phase:** builder, round 68. **Starting point:** `8e871b719` (BUILDER b67,
which landed once REVIEWER r69's own stranded commit (`63b15f276`) finally cleared the dual-hand-rail
block b67 reported).

## 1. Orientation

`DECISIONS-LOG.md`'s `D-C11` item (1) (`G-CODEay`) is done (b67/r69). Items (2)/(3) (`G-CEVAL-g`, the
provisioning multi-layer-manifest fixture) have no gate yet — reviewer work, not mine this round. The
next ALREADY-GATED, unbuilt work in this tree is `D-18` (`24CODE-P41`, `D-C8`, MED): `gates/code`'s
`G-CODEar`/`G-CODEas` (authored r66, `314e2e20d`) were committed RED and have sat unbuilt since
`REPORT-CODE-b65.md` — confirmed still RED at this round's start (`TestGCodeArZeroize`/
`TestGCodeAsZeroize` both failing in b67's own full-suite run). `TODO-L3.9.md`/`TODO-L5.8.md` are both
fully checked off (confirmed, no `[ ]` lines in either). This is real, unblocked, already-authored
builder work, so I built it rather than ending the round idle.

## 2. What I built

Per `gates/code/CONTRACT.md`'s Amendment (round 32/r66), `D-18`'s three obligations:

- **`cmd/scd/code.go`**: new `zeroizing bool` field on `codeEngine`. `openWorkspace` now refuses on it
  FIRST, before the existing `checkRunning`/`taskCheckRunning` logic, via a new sentinel
  `errCodeZeroizing` and a new `writeCodeZeroizingRefusal` (503, not 409 — this session is not coming
  back). `endSessionForZeroize` is rewritten: sets `zeroizing = true` as the first thing under `actMu`,
  then releases `actMu` normally at return (no more "hand the lock back held" — that was D-13's shape,
  now replaced). New `clearZeroizing()` clears the flag and unlocks `actMu` in one hold, called once via
  `defer` in `main.go`'s `shredEffect`, only after `cryptoshred.Shred(shredHalves...)` has fully
  returned.
- **`cmd/scd/main.go`**: `actMu` is now acquired by a new wrap on the code-mirror half's own `Destroy`
  (immediately before it runs) rather than by `endSessionForZeroize` handing it back held — narrowing
  the span to exactly the code-mirror half's `Destroy`+`Gone`, obligation 1's own text. The `Gone` wrap
  (already existed, for `zeroizeShredPause`/D-13/G-CODEaj) no longer unlocks `actMu` itself; it stays
  held until `shredEffect`'s own `clearZeroizing` defer, so there is no window where the flag is already
  false but `actMu` is not yet released (or the reverse) — a race I found and designed out before
  writing any code (see §4). The STAGING half (`knowledge.StagingHalf`, only present when
  `--provision-staging-dir` is set) gets the new sixth lever's `Gone` wrap (`zeroizeStagingPause`, no
  lock — obligation 1 keeps `actMu` off this half entirely, deliberately, so `G-CODEar` can prove the
  flag alone is what refuses a concurrent call here).
- **`cmd/scd/code_gate.go`**: `codeGateZeroizeStagingPause`, the sixth lever in this file's family,
  identical ARM/PAUSED/RESUME shape to `codeGateZeroizeShredPause` immediately above it, with the exact
  sentinel names `gates/code/g_code_test.go` already committed (`code-gate-zeroize-staging-arm/-paused/
  -resume`). Wired into `wireCode`'s `zeroizeStagingPause` field.
- **`cmd/scd/code_prod.go`**: `zeroizeStagingPause: func() {}` — the LIVE composition's no-op, same
  discipline every other lever in this family uses.

I did not touch `gates/code/CONTRACT.md`, `g_code_test.go`, or any other file under `gates/` — both
gates (`G-CODEar`/`G-CODEas`), their two helpers (`bootSealedCodeFixtureWithStaging`,
`padWithSparseFile`) and all six sentinel names were already committed by the reviewer (r66,
`314e2e20d`).

## 3. A race I found and designed around, not merely patched

The contract names two separate clearing events that both touch `actMu`/`zeroizing`: `endSessionForZeroize`
releases `actMu` at its own return (now, unlike D-13's shape); the code-mirror half's `Destroy`
re-acquires it later, inside `cryptoshred.Shred`. My first draft had the `Gone` wrap release `actMu`
itself (mirroring the old pattern) and a *separate* `defer` in `shredEffect` clear `zeroizing` after
`Shred` returns. Tracing it against `TestGCodeajZeroize` (unchanged, frozen, G-CODEaj): that gate reads
`wsRes` off its channel as soon as it arrives, not synchronized to happen after the zeroize response —
so a woken `openWorkspace` goroutine could win the race to re-acquire `actMu` *before* the separate
`clearZeroizing` defer ran, see `zeroizing` still `true`, and answer a transient 503 where the test wants
200. Fix: the `Gone` wrap no longer unlocks at all; `clearZeroizing` does both the flag clear and the
unlock, in the same hold, so there is no window between them. Verified directly against `TestGCodeajZeroize`
(§5) rather than assumed correct from the design alone.

## 4. Verified, directly

```
$ CGO_ENABLED=1 go build ./...                                                     # clean
$ gofmt -l cmd/scd/code.go cmd/scd/code_gate.go cmd/scd/code_prod.go cmd/scd/main.go  # clean
$ CGO_ENABLED=1 go vet -tags "gate livegate" ./gates/code/... ./cmd/scd/...         # clean

$ CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestGCodeArZeroize$' -v ./gates/code/...
--- PASS: TestGCodeArZeroize (4.16s)
    --- PASS: TestGCodeArZeroize/GCODEar_openworkspace_refused_mid_staging_shred_by_flag_not_lock (0.32s)

$ CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestGCodeAsZeroize$' -v ./gates/code/...
--- PASS: TestGCodeAsZeroize (4.78s)
```

Both D-18 gates GREEN against the real fix.

**No rot** — every zeroize-family gate re-run individually:

```
$ CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestGCodeajZeroize$|TestGCodeagZeroize$' -v ./gates/code/...
--- PASS: TestGCodeagZeroize (21.27s)      (both GCODEag subtests + GCODEah)
--- PASS: TestGCodeajZeroize (6.81s)       (GCODEaj_openworkspace_cannot_register_mid_shred)

$ CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCode$' ./gates/code/...        # ok, 76.6s
$ CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCodeZeroize$' ./gates/code/...  # ok, 4.3s
$ CGO_ENABLED=1 go test -tags "gate livegate" -count=1 ./gates/code-eval/...                     # ok, 21.8s
```

Full `gates/code` suite: one run hit an environmental flake unrelated to this change
(`TestCodeZeroize`'s `G-CODEae` subtest: boot sweep declined a RAM-backed mission scratch device because
something else on this box still held `/Volumes/sc-default-bcb29e57` — a known sharp edge, not a product
defect introduced here); re-ran clean immediately after:

```
$ CGO_ENABLED=1 go test -tags "gate livegate" -count=1 ./gates/code/...
ok  	superconductor/gates/code	132.001s
```

Every test in the package passes, including `TestGCodeArZeroize`/`TestGCodeAsZeroize` — the two reds
`REPORT-CODE-b67.md` §2 named as pre-existing and out of scope are now green and in scope.

Integrity checks and tripwire, all green:

```
$ sh scripts/citations.sh --check                                            # violations=0
$ sh scripts/lineage.sh --check                                              # violations=0
$ CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/          # ok
$ just tripwire                                                              # "deterministic subset GREEN"
```

## 5. What's next (not this round)

- Reviewer's acceptance round for `G-CODEar`/`G-CODEas`: verify GREEN against the real fix (done above,
  but the reviewer's own mutant pass is separate and is not builder work) and write the mutants per this
  file's own discipline ("no mutants written this round — nothing built yet to mutate" from r66's
  amendment; now there is).
- `D-C11` items (2)/(3): `G-CEVAL-g` (`eval/code_bakeoff.py` status/detail+close) and the provisioning
  multi-layer-manifest fixture — reviewer gates these first, per `D-C11`'s own order; no gate exists yet,
  so there is nothing for this lane to build.
- `24CODE-P49`'s `--verify-applies gates/code` sweep — reviewer's instrument, not run this round.

## HOLES

- None new. `gates/code/CONTRACT.md`'s own "What G-CODEar/G-CODEas cannot see" section (a symmetric lever
  for the sealed half, whether `Destroy` itself — not just `Gone` — is under the lock, a second
  concurrent caller in the same paused window, the 200ms bound's own margin under load) is the
  reviewer's own named scope limit, not something this round's build needed to close.
