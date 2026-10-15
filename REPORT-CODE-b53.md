# REPORT-CODE-b53 — `24CODE-P37` step (2): widen `actMu`'s span across the code-mirror half's `Destroy`/`Gone`, wire D-13

**Tree:** `surface/code`. **Phase:** builder, round 53. **Starting point:** `956e5575d` (REVIEWER r54:
`REVIEW-CODE-r54.md`, `G-CODEaj`/D-13 gates `24CODE-P37` step (1), RED) at `HEAD` when this round began.

## 1. Which work this is

Per `ops/conductor/ADDENDUM.md` §0/§4 (queue `Q-L3.9` → `Q-L5.8` → `Q-CODE-EVAL`): `REVIEW-CODE-r54.md`
§7 named the one piece of gated `Q-L3.9` work directly — land `24CODE-P37`'s fix (`D-C5`'s ruling on the
prover's `24CODE-P36`): widen `codeEngine.actMu`'s span to cover the code-mirror half's `Destroy` AND
`Gone`, and wire D-13's `zeroizeShredPause` lever (`code_gate.go`, no-op in `code_prod.go`) at the point
`gates/code/CONTRACT.md`'s round-23 amendment names. Confirmed directly before starting: `go test -tags
"gate livegate" -count=1 -run 'TestGCodeajZeroize$' -v ./gates/code/...` failed exactly as r54 recorded
(`waitForZeroizeShredPauseSentinel`'s 10s bound, lever absent).

## 2. What I built

**D-13's lever** (`cmd/scd/code_gate.go`): a FIFTH pause mechanism in this file's own family (model-turn
pause, D-4 read-pause, D-9 record-pause, D-12 check-announce pause) — `codeZeroizeShredArmSentinel`/
`...PausedSentinel`/`...ResumeSentinel` (10s bound), and `codeGateZeroizeShredPause(runDir) func()`,
the same shape as `codeGateCheckAnnouncePause`: a no-op unless armed, else writes PAUSED and waits
(bounded) for RESUME. Wired into the gate-build `codeEngine` construction as `zeroizeShredPause`.
`cmd/scd/code_prod.go`: `zeroizeShredPause: func() {}` — the LIVE no-op.

**The field** (`cmd/scd/code.go`): added `zeroizeShredPause func()` to `codeEngine`, next to
`checkAnnouncePause`.

**The widened span** (`cmd/scd/code.go` + `cmd/scd/main.go`):

- `endSessionForZeroize` now returns `(unlockActMu func())` instead of releasing `actMu` itself —
  everything it did is unchanged (same lock/wait/teardown order; `handedOff` replaces the unconditional
  `defer e.actMu.Unlock()` so a panic mid-body still unlocks, but a normal return hands the unlock to the
  caller instead).
- `main.go`'s `shredEffect` now does `unlockActMu := s.codeAgent.endSessionForZeroize(); defer
  unlockActMu()` — so `actMu` stays held through the ENTIRE `cryptoshred.Shred(shredHalves...)` call,
  including the code-mirror half's own `Destroy` and `Gone`, releasing only once `shredEffect` itself
  returns.
- The code-mirror half's `Gone` is wrapped, at its construction site in `main.go` (not inside
  `services/knowledge/staging_shred.go` — that file's `CodeMirrorHalf` is shared/reused and untouched):
  `mirrorHalf.Gone = func() (bool, error) { if s.codeAgent != nil { s.codeAgent.zeroizeShredPause() };
  return realGone() }`. This fires D-13's lever at exactly the point the CONTRACT names: after `Destroy`
  has already run (`Shred` always calls `Destroy` before `Gone`), before `Gone`'s own walk. The nil-check
  is evaluated INSIDE the closure (call time), not when the closure is built — `s.wireCode()` (which sets
  `s.codeAgent`) runs at `main.go:1087`, after this block (`~line 1009`), so capturing `s.codeAgent` at
  build time would always see `nil`. Found this by running the gate RED a second time after the first
  (correct-looking) wiring attempt and reading why the pause sentinel still never appeared.

**A second gap the gate's own "exactly one top-level entry" assertion caught, not anticipated going
in:** even with the span correctly widened and the lever correctly firing, `TestGCodeajZeroize` still
failed its FINAL check — the code root held 2 entries (the OLD session's now-empty `mirror-NNNN`
directory plus the NEW one), not 1. Read `services/codeagent/mirror.go`'s `Mirror.Close()`: it is
DELIBERATELY documented to empty `Root()`'s contents, never remove `Root()` itself ("a caller holding
the base path can still observe 'the session left nothing behind' without the directory itself
vanishing out from under it") — and `services/knowledge/staging_shred.go`'s `shredTree` only destroys
non-directory entries (confirmed by reading `scanStagingDir`'s own `info.IsDir()` branch, which restores
a mode but classifies nothing for destruction) and `stagingPlaintextGone` only checks for files/links/
litter, never directory-entry count — so an emptied-but-undeleted mirror directory is invisible to both
halves of the existing crypto-shred contract. This is consistent, documented, pre-existing behavior for
the ORDINARY `closeSession`/`openWorkspace` path (where some caller may still hold the base path) — I
did not touch `Mirror.Close()` or `services/knowledge/staging_shred.go`, since changing either would
reach `ComputeHalf`/`StagingHalf` and every other gate that reuses them. Instead, scoped the fix to the
ZEROIZE path only, which this function's own pre-existing doc comment already says has no such caller
("the root is about to be shredded wholesale either way"): `endSessionForZeroize` now captures
`e.session.Mirror().Root()` before closing, then `os.Remove`s it (best-effort) after `sessions.Close`
has emptied it — removing an already-empty directory, nothing more. This is additive to the zeroize-only
call path; it does not change `Mirror.Close()`'s contract for any other caller.

## 3. Measurement

```
CGO_ENABLED=1 go build ./...                                                          clean
gofmt -l cmd/scd/code.go cmd/scd/code_gate.go cmd/scd/code_prod.go cmd/scd/main.go     clean
CGO_ENABLED=1 go vet ./cmd/scd/...                                                     clean
CGO_ENABLED=1 go vet -tags "gate livegate" ./cmd/scd/...                               clean

CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestGCodeajZeroize$' -v ./gates/code/...
  PASS (7.65s) — GCODEaj_openworkspace_cannot_register_mid_shred: the concurrent POST /v1/code/workspace
  does not answer while D-13's lever holds the pause; once resumed, zeroize completes (200
  {"zeroized":true}) and ONLY THEN the pending workspace call answers (200, naming only the new
  folder's content); the code root holds exactly 1 top-level entry afterward.

CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCodeZeroize$|TestGCodeagZeroize$' -v ./gates/code/...
  PASS (27.3s) — both pre-existing zeroize Test functions (G-CODEae, G-CODEag/ah's zeroize halves)
  unaffected, no rot.

CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCode$' -v ./gates/code/...
  PASS (83.0s) — all 58 pre-existing TestCode subtests PASS, no rot.
```

Tree-wide, this round:

```
CGO_ENABLED=1 go build ./...                                           clean
sh scripts/citations.sh --check                                        violations=0 (cited=436, resolving=431)
sh scripts/lineage.sh --check                                          violations=0 (files=452, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/      ok (6.8s)
just tripwire (foreground, to completion)                               deterministic subset GREEN
```

## 4. What I did NOT do

- Did not touch `gates/` in any way — `git status --porcelain -- gates cmd services api core scripts
  superConductor` shows only the four `cmd/scd/*.go` files modified.
- Did not touch `services/knowledge/staging_shred.go` or `services/codeagent/mirror.go` — the directory-
  leftover gap is real in both, but both are shared across `ComputeHalf`/`StagingHalf`/ordinary
  session-close callers, and changing either's documented contract is out of this fix's scope. The fix
  stays inside the zeroize-only call path (`endSessionForZeroize`).
- Did not run `mutants.sh` in any form — per `ops/conductor/ADDENDUM.md` §0, mutant verification for
  `gates/code` is the reviewer's acceptance-round work, not the builder's.
- Left the pre-existing untracked files (`ops/CODE-EVAL-evidence/`, `ops/conductor/DIGEST-*.md`,
  `tmp-*.log`) untouched — conductor-tooling/operator output, not builder-lane artifacts.

## 5. Holes

- **The directory-leftover gap generalizes beyond zeroize.** `Mirror.Close()`'s emptied-but-undeleted
  root, left behind by ANY ordinary `closeSession`/`openWorkspace` supersede (not only zeroize), means
  `codeRoot()` accumulates one empty `mirror-NNNN` directory per session for the life of the process —
  cosmetic today (no existing gate counts directory entries outside zeroize), but worth a fresh finding
  if an unbounded accumulation of empty directories under `codeRoot()` across a long-running appliance's
  session churn is itself undesirable. Not fixed here — scoped deliberately to the zeroize path this
  round's gate actually exercises.
- **The reviewer's own named obligation** (CONTRACT.md's round-23 amendment, "the ruling's own
  consideration-against... measure `Destroy`+`Gone`'s wall time against a realistic corpus") is unmeasured
  by this round — it is reviewer acceptance-round work, not mine, and the fixture corpus here is small
  enough that the question cannot be answered from this harness alone.

## 6. Next actionable work

- **Reviewer, next round:** verify `G-CODEaj` GREEN against this real fix (done above, but the
  reviewer's own acceptance pass is separate per the base prompt), measure `Destroy`+`Gone`'s wall time
  against a realistic corpus, and author the acceptance mutant (shrink the span back to release `actMu`
  right after `Destroy` — the exact regression `24CODE-P36` measured).
- **The operator's hand:** step (3) of `24CODE-P37`'s binding order — the next `gates/code` full sweep,
  now that both the gate and this fix are in.
