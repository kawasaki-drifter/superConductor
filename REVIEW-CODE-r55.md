# REVIEW-CODE-r55 — `24CODE-P37` acceptance: `G-CODEaj` GREEN, wall-time measured, acceptance mutant RED

**Tree:** `surface/code`. **Phase:** reviewer, round 55. **Starting point:** `586b74499` (BUILDER b53:
`REPORT-CODE-b53.md`, widened `actMu` span across the code-mirror half's `Destroy`/`Gone`, D-13's
`zeroizeShredPause` lever wired, `G-CODEaj` reported GREEN) at `HEAD` when this round began.

## 1. Which work this is

Per `ops/conductor/ADDENDUM.md` §0/§4 (queue `Q-L3.9` → `Q-L5.8` → `Q-CODE-EVAL`): `REVIEW-CODE-r54.md`
§7 named this round's own work directly — "verify `G-CODEaj` goes GREEN against the real fix, measure
`Destroy`+`Gone`'s wall time against a realistic corpus (the ruling's own named obligation), and author
the acceptance mutant (shrink the span back to release `actMu` right after `Destroy` — the exact
regression `24CODE-P36` measured)." This is `24CODE-P37`'s binding order (`D-C5`,
`ops/conductor/D-C5-RULING-STAGED.md`) step (1)'s own acceptance-round tail — step (1) was the gate
(round 23/r54), step (2) was the builder's fix (b53); this round closes out everything the ruling asked
of the reviewer lane before step (3) (the operator's hand's sweep).

Confirmed directly before starting, not trusted from `REPORT-CODE-b53.md` alone: `git status --porcelain
-- gates cmd services api core scripts superConductor` was clean, and `CGO_ENABLED=1 go test -tags "gate
livegate" -count=1 -run 'TestGCodeajZeroize$' -v ./gates/code/...` was run fresh against the real tree
before reading anything else — PASS (7.1s), not assumed from the builder's own report.

## 2. What I did

**Verified `G-CODEaj` GREEN against the real fix.** `TestGCodeajZeroize$` PASS. Builder b53's fix shape
read and confirmed directly: `cmd/scd/main.go`'s `shredEffect` now holds `codeEngine.actMu` from
`endSessionForZeroize()`'s return through the whole `cryptoshred.Shred(shredHalves...)` call via a
deferred `unlockActMu()`, and D-13's lever fires from inside the code-mirror half's wrapped `Gone` closure
(`main.go`, between its real `Destroy` and `Gone`) exactly where `CONTRACT.md`'s round-23 amendment named.

**Measured `Destroy`+`Gone`'s wall time against a realistic corpus — `D-C5`'s own named obligation,
unmeasured since round 23/r54 and not this round's to defer again.** No existing benchmark or fixture
generator for a realistic code-mirror corpus existed in this unit, so I wrote one: a disposable scratch
test (`gates/code/zzscratch_measure_test.go`, never committed, deleted immediately after the readings
below, tree confirmed clean before and after with `git status --porcelain -- gates cmd services api core
scripts superConductor`) that drives a REAL `/v1/code/workspace` + `/v1/operator/zeroize` round-trip
through `bootSealedCodeFixture` — the same harness `TestGCodeajZeroize` itself uses — and reuses D-13's
own ARM/PAUSED/RESUME sentinels as a timing instrument: resume is written the instant the PAUSED sentinel
appears, so the measured `Destroy` interval is the walk's own wall time, not time spent waiting on a
human. Two corpus sizes, both real files written to disk and round-tripped through the real mirror copy,
not synthetic metadata: **5,000 files / ~78MiB — Destroy=360ms, Gone=2.6ms, total=363ms**; **20,000
files / ~195MiB (near `codeMaxMirrorBytes`'s own 256MiB cap, `cmd/scd/code.go:1715`) —
Destroy=724ms, Gone=42ms, total=767ms**. Sub-second at a scale close to the hard cap the product itself
enforces, and the scaling from the first point to the second (4× files, 2.5× bytes → ~2× time) is
sub-linear, not a warning sign. This CONFIRMS `D-C5`'s own weighing ("zeroize is a rare, deliberate,
destructive operator act, not a hot path a normal session loop calls") rather than falsifying it — I am
not filing a fresh finding, per the ruling's own instruction to file one only if the measurement "comes
back large."

**Authored the acceptance mutant.** `gates/code/mutants/g-codeaj-shrink-span-to-destroy.{sh,gate}` — the
exact shape named in r54's own forward pointer: `shredEffect`'s returned `unlockActMu` is called
immediately instead of deferred past `cryptoshred.Shred`, reverting the span back to release `actMu`
right after `Destroy`. This is both the literal pre-fix shape `24CODE-P36` measured (91-93%/1800 real
concurrent trials) and the cheapest-looking almost-fix `D-C5`'s own ruling text named and rejected
("released right after `Destroy`"). `.gate: TestGCodeajZeroize$` — the only gate in this unit built to
see this shape; the broader `TestCode$`/`TestCodeZeroize$` siblings never raced a concurrent
`openWorkspace` against an in-flight zeroize shred before `G-CODEaj` existed.

**Amended `gates/code/CONTRACT.md`** (round 24) and **`OPEN-FINDINGS.md`**'s `24CODE-P37` row with this
round's full text — not a frozen-gate edit (no existing gate's assertion changed; this is the acceptance
round's own obligatory record, the same shape every prior `G-CODEa*` acceptance round in this file uses).

## 3. Measurement — verified GREEN, mutant verified RED, no rot

```
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestGCodeajZeroize$' -v ./gates/code/...
  PASS (7.1s) — verified fresh against the real fix, before reading the builder's report.

sh scripts/mutants.sh --apply gates/code/mutants/g-codeaj-shrink-span-to-destroy.sh
  g-codeaj-shrink-span-to-destroy.sh: RED (gate TestGCodeajZeroize$ caught it, -tags 'gate livegate'; GREEN before the mutation)
  git status --porcelain -- gates cmd services api core scripts superConductor -> clean after restore.

CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCodeZeroize$|TestGCodeagZeroize$|TestGCodeajZeroize$' -v ./gates/code/...
  PASS (32.6s) — all three zeroize Test functions, no rot.
```

Tree-wide, this round:

```
CGO_ENABLED=1 go build ./...                                           clean
sh scripts/citations.sh --check                                        violations=0 (cited=436, resolving=431)
sh scripts/lineage.sh --check                                          violations=0 (files=452, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/      ok (6.1s)
just tripwire (foreground, polled to completion)                        deterministic subset GREEN
```

Per `ops/conductor/ADDENDUM.md` §0, no `--verify-applies`/`--apply-all`/`--apply-live` sweep over
`gates/code` is run by this role — the operator's hand's next sweep covers it (step (3) of `24CODE-P37`'s
binding order). This round's own obligation was the one new mutant's individual `--apply`, done above.

## 4. The builder's `## HOLES`

`REPORT-CODE-b53.md` named two:

- **"The reviewer's own named obligation... is unmeasured by this round."** Resolved above — measured,
  not deferred.
- **"The directory-leftover gap generalizes beyond zeroize"** (`Mirror.Close()`'s emptied-but-undeleted
  root accumulates one empty `mirror-NNNN` directory per ordinary session churn, not only on the zeroize
  path the builder scoped its own fix to). Explicitly deferred, not silently dropped: I read
  `services/codeagent/mirror.go`'s `Close()` doc comment and `services/knowledge/staging_shred.go`'s
  `shredTree`/`stagingPlaintextGone` myself rather than taking the builder's characterization on faith,
  and agree it is real and correctly out of this fix's scope — both functions are shared with
  `ComputeHalf`/`StagingHalf` and every other ordinary `closeSession` caller, and widening either's
  documented contract to fix a cosmetic accumulation is a different unit's work. No existing gate in this
  tree counts directory entries outside the zeroize path (`G-CODEaj`'s own "code root holds exactly one
  top-level entry" check is zeroize-only), so there is no rot risk in leaving it unfixed. Worth a fresh
  finding if unbounded empty-directory accumulation under `codeRoot()` across a long-running appliance's
  session churn is itself judged undesirable — not filed this round, since that judgment is a product
  question (`docs/00`/`docs/02`) this role is not positioned to make unilaterally, and the builder's own
  framing ("cosmetic today") is not contradicted by anything I found.

## 5. Anything the builder was right about

The fix shape itself. R54's own gate was written to discriminate a widened-but-truncated span (released
right after `Destroy`, the cheapest-looking almost-fix) from the ruling's own full span — b53's fix is the
full span, correctly, and `main.go`'s own comment block (`cmd/scd/main.go:1036-1042`) states the exact
reasoning r54's CONTRACT amendment predicted the builder would need, including the nil-check-inside-the-
closure subtlety (`s.codeAgent` is still `nil` at the point `shredHalves` is built, since `wireCode()` runs
later in `main()`'s boot order) that b53's own report names finding "by running the gate RED a second time"
— a real trap this unit's own gate exists to catch, caught correctly.

## 6. My own errors — one, caught before it mattered

My first scratch-measurement attempt used `postJSONAsync` (the package's own existing helper) to fire the
zeroize request, which hardcodes a 10-second `http.Client` timeout. That is fine for every existing test
in this file (small fixture content, sub-second races) but wrong for a wall-time MEASUREMENT whose whole
point is that the duration is unknown going in — a client timeout shorter than the thing being measured
would corrupt the result (a timed-out request reads as an error, not as "took longer than 10s", and
nothing establishes the client gave up before the server-side handler actually finished). Caught this
before running anything expensive: wrote a local 180-second-timeout client inline in the scratch test
instead of reusing the package helper. Also hit one real environment collision unrelated to this fix — the
first measurement attempt failed outright on a boot-time mission-scratch-device conflict
(`BOOT SWEEP left a RAM-backed mission scratch device attached... another appliance process may be alive`)
caused by this machine's concurrent `Q-CODE-EVAL` run-1 (`ops/CODE-EVAL-evidence/run-1.txt`, still IN
FLIGHT this round) and other live appliance processes sharing the box — transient, not a defect in this
unit; the retry succeeded cleanly. Did not touch, inspect, or attempt to stop any of those other processes
— `ops/conductor/ADDENDUM.md` §0 forbids that, and the contention resolved itself.

## 7. Next actionable work

- **The operator's hand:** `24CODE-P37` step (3) — the next `gates/code` full sweep, now that `G-CODEaj`
  is accepted (gate GREEN, wall time measured, acceptance mutant RED). The newest sweep on file
  (`SWEEP-CODE-20261014-0700.md`, commit `5f7adb7c1`) predates this round and round 22/23's own work;
  cite the sweep that supersedes it when it lands, per this file's own standing convention.
- If the next round finds no new gated `Q-L3.9` work and no new `TODO-L5.8.md` round, that is this tree's
  own "no new work" state, named rather than invented — `Q-CODE-EVAL`'s own gated reviewer work
  (`TODO-CODE-EVAL.md`) is the next queue item behind it if `Q-L3.9` has genuinely nothing left.
