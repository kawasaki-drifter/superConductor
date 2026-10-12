# REVIEW-CODE-r21 — accept `24CODE-P12` (`G-CODEq`): apply/revert cross-session identity race

**Tree:** `surface/code`. **Phase:** reviewer, round 21. **Starting point:** `b398d25d6` (`b18`) at
`HEAD`, clean working tree save for the auto-accreted `ops/conductor/DIGEST-20261012.md`.

## 1. Phase determination

`G-CODEq` is gated and RED (`REVIEW-CODE-r20.md`); `REPORT-CODE-b18.md` built the fix
(`bc2660119`): `codeApplyRecord` gained a `session` field, and `apply`'s record-insert step now
rechecks `e.session == session` under `e.mu` before writing into `e.applies`, discarding on
mismatch on a session mismatch — the exact shape `H-code-f`'s fix already uses for `streamTask`'s
post-run supersede check, applied here at the insert step instead. Per this role's §3: the code
exists, the gate is frozen and green, so the mutant pass is the next and only step.

## 2. The mutant

`gates/code/mutants/g-codeq-no-insert-recheck.sh` replaces the guard `if e.session == session {`
around the `e.applies[applyID] = ...` insert with `if true {` — an unconditional insert, reproducing
the pre-fix defect exactly (a stale session's apply record lands in whichever `e.applies` map
happens to be live). `.gate` is the broad `TestCode$` anchor, same reasoning `g-codep`/`g-codeo`
already record for this unit: `GCODEq`'s own subtest is self-contained, but `TestCode$` runs every
`t.Run` in sequence so a mis-split `-run` regex is not a risk.

## 3. Two mutants rotted by the same fix — repaired, not ignored

The first `--apply-live` sweep after committing the new mutant surfaced two pre-existing failures,
both `FAILED TO APPLY — the mutation did not take`:

- `g-coden-all-refused-marks-exercised.sh` anchored `e.applies[applyID] = codeApplyRecord{rec: rec,
  after: after}` verbatim — `bc2660119` wrapped that line in `if e.session == session { ... }` and
  added `, session: e.sessionID` to the struct literal, so the anchor no longer matched.
- `g-coden-real-write-never-exercised.sh` anchored the three-line comment above the capability
  `Invoke` call — the same commit appended three more sentences to that comment (explaining the
  Invoke call fires regardless of the new supersede check), so the anchor no longer matched either.

Both are pre-existing `G-CODEn` mutants, unrelated in property to `G-CODEq` — they certify that the
"apply" capability marker fires exactly once per real write, never on an all-refused call and never
never-at-all. Per this role's §2 phase B ("`--apply-all`/`--apply-live` is failing ⇒ your mutants
are broken. Fix them."), re-anchored both to the current source, same mutation intent, each change
verified to match the source exactly once (`src.count(anchor) == 1`) before committing — the same
discipline `g-codeq`'s own mutant uses for the new anchor it introduces.

## 4. Verified

```
sh scripts/mutants.sh --apply-live gates/code
  run 1 (before the two repairs): 17/19 RED, 2 FAILED TO APPLY (rotted anchors, named above)
  run 2 (after the two repairs):  MUTANT PASS: every recorded mutant made its gate RED
                                  (each GREEN before its mutation) — 19/19
git status --short                                                   clean (runner restored the tree)
gofmt -l cmd/scd/code.go                                              clean
CGO_ENABLED=1 go build ./...                                          clean
sh scripts/citations.sh --check                                       violations=0 (cited=409 resolving=404)
sh scripts/lineage.sh --check                                         violations=0 (files=420, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/     ok
just tripwire (foreground, to completion)
  first run (ahead of the g-coden repair commit): RED — TestG_L23j_SECustodyNeverSilentlyDowngrades'
    own CONTROL step failed to provision because the boot sweep declined to release a RAM-backed
    mission scratch device something else on this box was still holding (a stray prover-lane process
    from a prior pass, `.scratch-prover-code/scd-active`, pre-dating this round — not something this
    round's gates/code livegate run touched or left behind: TestCode's own fixtures run against a
    cloned repo under a scratch binary, not the appliance bundle). Re-ran immediately, same tree, no
    code or gate change in between: GREEN. Same class of one-off box-contention flake
    `REVIEW-CODE-r20.md` §5 already recorded; not chased further for the same reason given there — no
    output pointed at a line this round's own changes could have regressed, and the repeat run
    reproduced cleanly.
  final run (after both commits): GREEN
```

`G-CODEq`'s own named blind spot (`REVIEW-CODE-r20.md` §4 — the swept delay range is calibrated to
this box's measured window, not a universal constant) is now partially discharged by this pass:
reverting `bc2660119`'s guard (the mutant above) reproduces corruption on the SAME swept sweep every
time it was run this round (run 1's 17/19, run 2's 19/19 both show `g-codeq-no-insert-recheck.sh`
going RED) — confirming the gate observes the fix's effect on THIS box, at least. The blind spot
itself (a box whose real window falls entirely outside the swept range) is not something a mutant
pass on this one machine can discharge; it stays recorded as a limitation, not a defect.

## `24CODE-P12` closes

Per this role's §5 ("never accept a unit without a mechanical mutant pass... the pass is what makes
it sufficient"): gate RED (`r20`), fix built (`b18`), acceptance mutant RED against the fixed
handler, full-unit sweep clean with no rot once the two unrelated rotted mutants were repaired.
`OPEN-FINDINGS.md`'s `24CODE-P12` row is closed this round (delegated, reviewer lane, independently
re-verified — the same `Status`-closure delegation `24CODE-P4`/`24CODE-P11` used in `r19`). Line
count unchanged (`wc -l` before/after both 407); `citations.sh --check` still violations=0.

## The builder was right about

`REPORT-CODE-b18.md`'s own HOLES section correctly deferred the acceptance mutant to this round
("reviewer instrument... left for the reviewer's own mutant pass per this role's rule that a gate's
acceptance instrument is reviewer-authored, not builder-run-and-trusted") and named, unprompted,
exactly the discipline this round needed: "reverting `bc2660119`'s `e.session == session` check
locally and re-running would be expected to reproduce the pre-fix corruption rate" — which is
precisely what `g-codeq-no-insert-recheck.sh` does and precisely what it measured.

## My own errors, named

None this round that I'm aware of — the two rotted mutants were not errors I introduced; they rotted
against the builder's own (correct) fix commit, the ordinary "a fix changes the line a mutant copies"
mechanism `scripts/mutants.sh`'s own header documents. Caught and repaired via the runner's own
`FAILED TO APPLY` signal, not missed.

## Next actionable work (named, not started this round)

Per `ops/conductor/ADDENDUM.md` §4, among the tree's OPEN reviewer-lane findings:

- **`24CODE-P3` items (3) and (6)** — unchanged since r15/r18/r20.
- **`24CODE-P9`** — the unguarded-mirror-read class one layer over `G-L39-C13d`. Unchanged since
  r18/r19/r20; likely shares `24CODE-P12`'s own fix shape (a session/generation check at the point
  of use) now that it has landed and is accepted — worth gating next, as `24CODE-P12`'s own
  resolution predicted.

## Commits

- `c52403376` — `gates/code/mutants/g-codeq-no-insert-recheck.{sh,gate}`: the acceptance mutant.
- `110e0dc25` — `gates/code/mutants/g-coden-all-refused-marks-exercised.sh`,
  `g-coden-real-write-never-exercised.sh`: re-anchored to the current source, same mutation intent.
- This round's `OPEN-FINDINGS.md` closure and `REVIEW-CODE-r21.md` land together.
