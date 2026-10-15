# REPORT-CODE-b44 — `24CODE-P32`/`24CODE-P33`: `runTaskCheck`'s check-and-set made one atomic `actMu` span

**Tree:** `surface/code`. **Phase:** builder, round 44. **Starting point:** `c31913284`
(`REVIEW-CODE-r45`, `G-CODEah` gated RED) at `HEAD`.

## 1. Which work this is

`REVIEW-CODE-r45.md` §7 names the immediate next step: make `runTaskCheck`'s supersede check and its
`taskCheckRunning` announcement one atomic span under `e.actMu`, and wire D-12's `checkAnnouncePause`
hook at the point `gates/code/CONTRACT.md`'s Amendment round 18 names. `24CODE-P33`'s own ruling text
(`OPEN-FINDINGS.md`) gives the exact fix shape and the exact lock order. This is also the tree's
highest-priority actionable item per `ops/conductor/ADDENDUM.md` §0.

## 2. What I built

- **`cmd/scd/code.go`** — `runTaskCheck` now takes `e.actMu.Lock()` first, reads `e.session != session`
  under a nested `e.mu.Lock()`/`Unlock()`, unlocks `actMu` and returns the refusal if superseded, else
  calls `e.checkAnnouncePause()` then sets `taskCheckRunning`/`taskCheckDone` before releasing `actMu` —
  one held span from the check through the announcement, nesting the two mutexes in the same order
  `closeSession`/`openWorkspace`/`endSessionForZeroize` already take them (`actMu` outer, `mu` inner), so
  no new lock ordering is introduced. Added the `checkAnnouncePause func()` field to `codeEngine` (doc
  comment naming D-12).
- **`cmd/scd/code_prod.go`** — `checkAnnouncePause: func() {}` in the LIVE composition: a real build
  never pauses here.
- **`cmd/scd/code_gate.go`** — `codeGateCheckAnnouncePause(runDir string) func()`, the D-12 lever: while
  `code-gate-ah-announce-arm` is present under `runDir`, writes `code-gate-ah-announce-paused` then
  waits (bounded 10s, giving up silently on expiry since the hook returns nothing to fail) for
  `code-gate-ah-announce-resume` before returning; absent the arm sentinel it returns immediately.
  Sentinel names match `gates/code/g_code_test.go`'s own constants by string value only (no shared
  identifier across the `main`/`gates/code` package boundary — the same convention
  `codeADTaskCheckMarker` already uses). Wired into `wireCode()`'s gate composition.

No other call site changed. The hook's own call-site line is textually the same point the CONTRACT
amendment names before and after — only what it now holds (`actMu`) changed, per the amendment's own
framing.

## 3. Verification

Built both compositions clean:

```
CGO_ENABLED=1 go build ./...                              clean
CGO_ENABLED=1 go build -tags "gate livegate" ./cmd/scd/... clean
gofmt -l cmd/scd/code.go cmd/scd/code_prod.go cmd/scd/code_gate.go   clean (after gofmt -w)
go vet -tags "gate livegate" ./cmd/scd/...                clean
```

Committed the three product files first (`c8b619d9b`) — the gate harness's `bootFixtureBinary` does a
`git clone` of the repo root, so an uncommitted fix is invisible to it; re-ran the scoped gate only
after the commit landed:

```
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCode$' -v ./gates/code/...
  62.96s — all 48 subtests PASS, including both new GCODEah subtests (close 7.50s, workspace-switch
  7.45s). No rot in the 46 pre-existing subtests.

CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCodeZeroize$|TestGCodeagZeroize$' -v ./gates/code/...
  25.42s — TestCodeZeroize PASSES; all three TestGCodeagZeroize subtests PASS, including the new
  GCODEah zeroize subtest. No rot in the two pre-existing subtests.
```

Before committing, confirmed the pre-fix gate was still genuinely RED against the OLD committed state
(same shape `REVIEW-CODE-r45.md` already documented) — not re-quoted here since r45 already measured
and recorded it; re-ran after my edits, uncommitted, purely to see the "lever never fires" shape persist
(it did, because the clone still built HEAD), which is what told me the commit step was required before
the gate could observe anything new.

## 4. `OPEN-FINDINGS.md`

Backed up to `tmp-openfindings-b44.bak` (repo root), appended a narrative note to `24CODE-P33`'s own
Status cell recording this round's fix and verification — did not touch the leading `OPEN` word (closure
is the reviewer's/the hand's call, not mine). Line count unchanged (428/428), `sh scripts/citations.sh
--check` violations=0 before and after. Deleted the backup before running `just tripwire`.

## 5. Integrity checks

```
sh scripts/citations.sh --check                                     violations=0 (cited=430, resolving=425)
sh scripts/lineage.sh --check                                        violations=0 (files=452, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   ok
just tripwire (foreground, to completion)                           deterministic subset GREEN
```

## 6. What I did NOT do

- Did not write or amend anything under `gates/` — `G-CODEah`, its three sentinels, and its CONTRACT
  amendment are exactly as `REVIEW-CODE-r45` left them; this round only made the product code the gate
  already named RED against turn green.
- Did not run `mutants.sh` at all. `24CODE-P33`'s own ruling text already names the three mutants
  (split the span back into two locks; announce after the pause instead of before it; make a closer read
  `taskCheckRunning` outside `actMu`) — verifying each individually, in the foreground, is explicitly the
  reviewer's next step per the ADDENDUM's standing order for this tree, not mine.
- Did not touch the leading `OPEN`/`CLOSED` word of `24CODE-P32`/`24CODE-P33`'s own rows, and did not
  run or ask for the `gates/code` full sweep or the bake-off run — both are the operator's hand's per
  the ADDENDUM §0.
- Did not touch `TODO-L5.8.md` or `TODO-CODE-EVAL.md` — this round had gated `L3.9` work, so the ADDENDUM's
  one exception for building the Code surface's SwiftUI without a gate does not apply.
- Noticed `ops/conductor/STOP` is still present — read by the driver between arcs, not by me; finished
  this round exactly as planned.

## 7. Next actionable work

- **Reviewer, immediately:** verify the three mutants `24CODE-P33` already names against this round's
  fix (`c8b619d9b`), individually, in the foreground, per the ADDENDUM's standing order for this tree.
- **The operator's hand, after the mutants verify:** re-sweep `gates/code` in full
  (`--verify-applies`, per `24CODE-P29`'s rule) before `24CODE-P32`/`24CODE-P33` close.
- **The `24CODE-P19` shred-race residual** (`REVIEW-CODE-r44.md` §7) and `24CODE-P9`'s race half /
  `24CODE-P21` remain outstanding, lower priority than `G-CODEah`'s own acceptance, unchanged from r45's
  accounting.
