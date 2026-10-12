# REPORT-CODE-b18 — `24CODE-P12` builder half: session-tagged `codeApplyRecord`, recheck before insert

**Tree:** `surface/code`. **Phase:** builder, round 18. **Starting point:** `d6e491205` (r20) at
`HEAD`, clean working tree save for the auto-accreted `ops/conductor/DIGEST-20261012.md`.

## What this round did

`REVIEW-CODE-r20.md` gated `G-CODEq` RED and named the exact fix: `codeEngine.apply`'s
record-insert step (`cmd/scd/code.go`) never rechecked that the session it ran under was still the
one open before writing into `e.applies` — so a stale session's apply record could land in
whichever `e.applies` map happened to be live when the insert's lock was finally acquired, and
`revert` (whose wire request carries no session field to check against) would restore that stale
session's pre-apply bytes into the workspace a DIFFERENT, currently-open session owns.

Fixed in `cmd/scd/code.go` (`bc2660119`):

1. `codeApplyRecord` gains a `session string` field — the sessionID the apply ran under, stamped
   only once the recheck below has already passed.
2. `apply`'s record-insert step, under `e.mu`, now re-confirms `e.session == session` (the pointer
   `checkSession` returned at the top of the call, before any of the real — unlocked — work:
   `codeagent.Apply`'s disk write, reading the written bytes back) before writing into `e.applies`.
   On mismatch, the insert is skipped entirely: the files are already written for real (that part
   of `apply` was never raced — `codeagent.Apply`'s own staleness check is unaffected), but the
   resulting `apply_id` is never stored anywhere, so it can never be found by a later `revert`
   regardless of which session's map is current. This is the exact shape `H-code-f`'s fix already
   uses for `streamTask`'s post-run supersede check (`e.session != session` → discard), applied here
   at the insert step instead of the post-run step.
3. The capability marker (`e.reg.Invoke("apply", ...)`) still fires whenever `len(rec.Applied) > 0`,
   independent of the recheck — the write to disk happened for real, under the session that was open
   at the time; whether the resulting `apply_id` is later revertable is a separate question docs/04
   #14 doesn't bind to each other.

## Why the first attempt measured a false FAIL

The first pass at this fix was correct in isolation but was verified against an uncommitted working
tree — `gates/code/g_code_test.go`'s `bootFixtureBinary` clones `repoRoot` via `git clone`, which
only sees committed history, not the working tree. Running the gate before committing exercised the
OLD (unfixed) binary and reproduced the exact pre-fix corruption rate (16/24). Committed the fix,
re-ran: 0/19 and separately 0/20 corruptions across two independent full sweeps. Recorded here so a
future round doesn't repeat the same false signal — `gates/D0/g01_clean_clone_test.go`'s "clean
clone, not the working tree" idiom is the same shape, just not one I'd internalized for this gate
specifically until measuring it.

## Measured

```
CGO_ENABLED=1 go build ./...                                                               clean
gofmt -l cmd/scd/code.go                                                                    clean
CGO_ENABLED=1 go vet -tags "gate livegate" ./cmd/scd/... ./services/codeagent/... ./gates/code/...   clean
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 ./gates/code/... -run 'TestCode$' -v
  run 1 (pre-commit, OLD binary): 27 pre-existing subtests PASS, no rot; GCODEq 22/24 applied, 16 corrupted -> FAIL
  run 2 (post-commit, NEW binary): 28 subtests PASS; GCODEq 19/24 applied, 0 corrupted -> PASS
  run 3 (independent re-run, GCODEq only): 20/24 applied, 0 corrupted -> PASS
sh scripts/citations.sh --check                                                            violations=0 (cited=409 resolving=404)
sh scripts/lineage.sh --check                                                              violations=0 (files=420, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/                         ok
just tripwire (foreground, to completion)                                                  deterministic subset GREEN
```

## HOLES

None newly discovered this round. The gate's own named blind spot (`REVIEW-CODE-r20.md` §4 — the
swept delay range is calibrated to this box's measured window, not a universal constant) is
reviewer-owned and unchanged by this fix; this round's 0/19 and 0/20 results are exactly the
acceptance-mutant-pass precondition that section names ("the acceptance mutant pass is what will
actually prove this gate observes the effect... by reverting the fix and confirming the SAME swept
sweep goes back to RED") — reverting `bc2660119`'s `e.session == session` check locally and
re-running would be expected to reproduce the pre-fix corruption rate; left for the reviewer's own
mutant pass per this role's rule that a gate's acceptance instrument is reviewer-authored, not
builder-run-and-trusted.

## Not mine to do this round

- **`G-CODEq`'s acceptance mutant pass** — reviewer instrument (`REVIEW-CODE-r20.md`'s own stated
  order: "Once built, this round's G-CODEq mutant pass... will certify it").
- **`24CODE-P3` items (3) and (6)** — unchanged since r15/r18/r20.
- **`24CODE-P9`** — the unguarded-mirror-read class, unchanged since r18/r19/r20; likely shares this
  round's fix shape once visited.

## Commits

- `bc2660119` — `cmd/scd/code.go`: `codeApplyRecord.session` field; `apply`'s record-insert step
  rechecks `e.session == session` under `e.mu` before writing into `e.applies`, discarding on
  mismatch.
- This report lands alongside it.
