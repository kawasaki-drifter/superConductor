# AUDIT-FINDINGS-2026-10-14-CODE-pass15-zeroize-shred-lockspan-cost

**Role:** prover (out-of-loop falsifier), pass 15 on `surface/code`.
**HEAD measured against:** `1e1356361` (unchanged from pass 14's `5f7adb7c1` + the intervening
`24CODE-P37` gate/build/accept commits `e083d949d`/`956e5575d`/`586b74499`/`2993ea0ff`; `9990e9dd2`
and `8cfaad932`/`8838a4077`/`922c54e66`/`684cd52fb` touch only `gates/code/mutants`, `CONTRACT.md`
and reports, not product code).
**Unit falsified:** `24CODE-P37` / `D-C5` / `G-CODEaj` — the widened `actMu` span across the zeroize
shred (`gates/code/CONTRACT.md` Amendment rounds 23–24, accepted at `2993ea0ff`).

## Where

`cmd/scd/main.go:1006-1045` (`shredHalves` construction and `shredEffect`) × `cmd/scd/code.go:764-840`
(`endSessionForZeroize`, now returns `actMu` held) × `core/cryptoshred/cryptoshred.go:175-230`
(`Shred`, sequential over every half, never short-circuits) × `services/knowledge/sealed_open.go:680`
(`SealedStore.ShredHalf`) × `services/knowledge/staging_shred.go:978-1099` (`shredTree`/
`overwriteInWindows`, the mechanism `ComputeHalf`/`StagingHalf`/`CodeMirrorHalf` all share) ×
`gates/code/CONTRACT.md` Amendment round 24 (the acceptance's own wall-time measurement).

## The property claimed

`D-C5`'s ruling on `24CODE-P36` named the obligation explicitly, in its own "consideration against":
*"if `Destroy`/`Gone`'s wall time turns out large or corpus-size-dependent (unmeasured this pass),
serializing concurrent `/v1/code/workspace` callers behind it could itself become a fresh finding —
the reviewer lane measures that wall time against a realistic corpus as part of landing the fix and
files fresh rather than silently widening scope if it comes back large."* Round 24's acceptance
(`2993ea0ff`, `gates/code/CONTRACT.md` 2026-10-14 row) closed that obligation: *"Sub-second at
near-cap scale... no fresh finding filed; the consideration against does not materialize."*

## The effect measured

**The acceptance's own wall-time measurement is scoped to the wrong corpus.** `D-C5`'s words are "the
full shred walk" and the shipped fix's lock span matches that: `main.go`'s `shredEffect` now holds
`codeEngine.actMu` (via `defer unlockActMu()`) across the ENTIRE `cryptoshred.Shred(shredHalves...)`
call, not around the code-mirror half alone. `Shred` (confirmed by reading `core/cryptoshred/
cryptoshred.go:175-200`) runs every half's `Destroy` then `Gone` **in the order `shredHalves` was
built, and never short-circuits on an earlier half's result** — so the actual order held under the
widened lock, per `main.go:1006-1045`, is: key halves → `sealed.ShredHalf()` (the mission's own
working-plaintext scrub, RAM-backed scratch) → `knowledge.StagingHalf(*provisionStagingDir)` *if
configured* (the ingested document corpus, **durable** storage, unconditional-when-configured) →
`knowledge.ComputeHalf(computeRoot(*runDir))` (the compute working root, **durable**, UNCONDITIONAL
every zeroize per the code's own comment) → **only then** `knowledge.CodeMirrorHalf(codeRoot(...))`,
the half the round-24 measurement actually timed.

Round 24's own disposable instrument (`gates/code/zzscratch_measure_test.go`, per the CONTRACT entry)
measured ONLY the code-mirror half's own `Destroy`/`Gone`, via `bootSealedCodeFixture` — a gate
fixture whose sealed store, staging dir and compute root are all empty/trivial by construction, so
every half that runs BEFORE the code-mirror half in the real ordering above cost ~0 in that
instrument. The measurement is honest about what it timed ("the measured interval is `Destroy`'s own
wall time" — singular, the mirror half's) but the acceptance text generalizes it to "the widened lock
span" and "the full shred walk" obligation `D-C5` actually named, which is a different, larger
quantity on any box with real data.

**Measured this pass, against the real, unmodified, shipped production code** (`knowledge.ComputeHalf`
— the exact half `main.go` appends unconditionally on every zeroize, same `shredTree`/
`overwriteInWindows` mechanism `StagingHalf` and `CodeMirrorHalf` all share), over synthetic durable-
disk corpora sized like a realistic compute/staging root (the code's own comment on
`overwriteInfeasible`, `services/knowledge/seal_db.go:608-618`, states plainly: *"A 10 GB corpus is
therefore never refused... A 10 GB corpus is therefore never refused, which is the anti-vacuity half
that matters"*):

| corpus | `Destroy` | `Gone` | total |
|---|---|---|---|
| 100 MiB (50×2 MiB) | 297ms | 290µs | 297ms |
| 1 GiB (50×20 MiB) | 774ms | 72µs | 774ms |
| 2 GiB (50×40 MiB) | 1.348s | 111µs | 1.348s |
| 6 GiB (60×100 MiB) | 3.710s | 89µs | 3.710s |

Linear in bytes, ~0.6s/GiB on this box (disposable test, `services/knowledge/
zzz_prover15_shredscale_test.go`, deleted before this commit — `git status --porcelain` confirmed
clean before and after; tool used was the exported `knowledge.ComputeHalf(dir)`, calling its real
`Destroy()`/`Gone()`, no mock). Extrapolated to the code's own named "never refused" 10 GiB case: ~6s
for ONE such half. The staging corpus and the compute root are each independently capable of holding
that much (neither has a `codeMaxMirrorBytes`-style cap; the code-mirror half is the ONLY one of the
three with a documented, enforced size ceiling, per `cmd/scd/code.go:1715`'s own `C2`), and `Shred`
runs them SEQUENTIALLY, so a box with real provisioned content in both pays the sum, not the max.

## Why the gate and its mutant both missed it

`TestGCodeajZeroize` (`gates/code/g_code_test.go:4417`) boots via `bootSealedCodeFixture`, whose
sealed store, staging dir and compute root are all trivial — the same fixture the round-24 timing
instrument reused. The gate's own correctness assertions (exactly-one-wins, no stale leftover, exactly
one top-level entry) are sound and this pass did not find a counterexample to them — this finding is
not a correctness regression in `G-CODEaj`'s own claim. What the gate (and the round-24 acceptance
instrument built on the same fixture) structurally cannot see is the cost of the halves that run
BEFORE the one it drives, because a fixture with no provisioned corpus and no compute history has
nothing there to be slow. The obligation `D-C5` wrote ("measure... against a realistic corpus") was
correctly executed for the code-mirror half and never extended to the other two halves the SAME
widened lock now also covers — a scoping gap in the acceptance's own reasoning, not in the test
harness's honesty about what it measured.

## Reachability / blast radius

Not a confidentiality or data-integrity breach — `oldContentSurvived` and the exactly-one-wins
property are untouched by this finding, and this pass did not re-probe them. This is an **availability
regression on the Code surface, real but bounded to zeroize's own window**: before `24CODE-P37`,
`codeEngine.actMu` was held only for the duration of `endSessionForZeroize`'s own small, bounded body
(closing a session, milliseconds); after `24CODE-P37`, it is held for the wall time of the WHOLE
`cryptoshred.Shred(shredHalves...)` call. On a cold/empty box (the gate's own fixture shape) that
difference is invisible — sub-second either way, which is exactly why the acceptance's own instrument
could not see it. On an appliance that has actually ingested a corpus and/or run COMPUTE jobs — the
ordinary, intended, dogfooded use this product exists for — every `/v1/code/apply`, `/v1/code/revert`,
`/v1/code/workspace` and `/v1/code/close` call (and any task mid-turn waiting per `G-CODEag`'s own
wait-then-reacquire logic) blocks for however long the sealed-store scrub, the staging-corpus shred
and the compute-root shred take, IN ADDITION to the code-mirror's own now-sub-second cost — measured
here at ~0.6s/GiB per durable-storage half, stacking serially across however many of the three are
non-trivial. `/v1/operator/zeroize` itself was already serial over every half before this fix (its own
total wall time is unchanged); what changed is that the Code surface is now coupled to that same total
duration where it previously was not.

**Cleared, not left open:** this pass did not find a path where the widened span causes a deadlock,
an unbounded (non-returning) block, or any new correctness miss on the exactly-one-wins race
`G-CODEaj` itself gates — only that the COST of the span the acceptance called "free" was measured
against the one half with a size ceiling, not against the two that have none.

## Shape of the fix (property, not code)

For the reviewer to weigh, not to decide here: either (a) re-run `D-C5`'s own wall-time obligation
against a realistic STAGING and COMPUTE corpus (not only the code-mirror half), and if the result is
materially non-"free," decide — per `D-C5`'s own framing — whether that cost is accepted as the rare
cost of a destructive operator act (and say so in `docs/07`, where the consideration against is
currently recorded as "does not materialize," which this pass's measurement contradicts for any box
with real content) or narrowed (e.g., releasing `codeEngine.actMu` once the code-mirror half's own
`Gone` resolves rather than deferring past the WHOLE `Shred` call, since `24CODE-P36`'s actual race was
scoped to the code-mirror root specifically, not to the other halves); or (b) measure and record that
the sealed-store half's RAM-backed `Scrub()` and the durable-storage halves' costs are each
individually acceptable at the appliance's real provisioning ceiling (if one is docs/00-named) rather
than at this pass's synthetic 6 GiB point.

## Probe classes run this pass

(1) Orientation — diffed `AUDIT-LOG.md`'s/prior pass's last HEAD against current HEAD on `cmd/`,
`services/`, `api/`, `core/`, `gates/code` to find the one accepted unit since pass 14 (`24CODE-P37`).
(2) Read-through of the unit's own CONTRACT amendment rounds 23-24 (not trusted from their summary
alone) to find the property claimed vs. the mechanism observed. (3) Traced the REAL shred-half
ordering and lock scope directly from `main.go`'s shipped source (not from the CONTRACT's prose
description of it) to find what the widened span actually covers. (4) Read `core/cryptoshred.Shred`
to confirm sequential, non-short-circuiting execution over every half — the structural reason the
other halves' cost stacks with the measured one rather than being bounded by it. (5) Direct execution
of the real, unmodified, shipped `knowledge.ComputeHalf` (not a mock, not a fixture-scoped wrapper)
against synthetic corpora at four sizes spanning two orders of magnitude, to turn "the other halves
could be slow" from an argument into a measured, linear-scaling number on this box. (6) Checked the
product's own documented expectation of corpus scale (`overwriteInfeasible`'s "10 GB... never
refused" comment) to extrapolate the measurement to a scale the code itself names as ordinary, rather
than an arbitrary pick.

**Not run, gap named:** did not measure the sealed store's own RAM-backed `Scrub()` at scale (it may
be materially faster than the durable-storage measurement above, since fsync on a RAM-backed scratch
volume is likely near-free — named as an open question, not assumed either way). Did not build the
full end-to-end HTTP harness (real `/v1/code/workspace` concurrent with real `/v1/operator/zeroize`
against a REAL non-trivial staging/compute root) the way round 24's own instrument did for the mirror
half alone — the `ComputeHalf`-direct measurement is a faithful proxy for the SAME code path (it is
the literal half `main.go` appends) but a full round-trip confirmation is more decisive and is named
here as the natural next step, not performed.

## Tripwires (§3)

`sh scripts/citations.sh --check` → `violations=0`. `sh scripts/lineage.sh --check` → `violations=0`.
`CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → `ok`. `just tripwire` run
foreground to completion → GREEN (deterministic subset; standing LIVE/unbuilt set named
unreachable-by-prover as every prior pass on this tree). `git status --porcelain -- cmd/scd
services/codeagent services/knowledge core/cryptoshred superConductor gates` confirmed clean before
and after this pass's one disposable test file (`services/knowledge/zzz_prover15_shredscale_test.go`,
written, run, deleted).
