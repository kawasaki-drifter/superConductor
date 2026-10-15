# REPORT-CODE-b24 — greens `G-CODEt`/`G-CODEv`/`G-CODEw`/`G-CODEx`/`G-CODEy`, per `24CODE-P16`+item 2

**Tree:** `surface/code`. **Phase:** builder, round 24. **Starting point:** `cebebe3e2` (r26) at
`HEAD`, dirty only with the auto-accreted `ops/conductor/DIGEST-20261012.md`.

## 1. What I built

`REVIEW-CODE-r26.md` gated five properties RED against the real, unfixed handler: tightened `G-CODEt`,
new `G-CODEv` (`24CODE-P16` ruling 1 — D-6, the lock-span), `G-CODEw` (ruling 2 — D-7, the apply/revert
record row), `G-CODEx` (ruling 3 — the task text + tool-call list on that same record row), and
`G-CODEy` (`24CODE-P3` item 2 — the change-set id binds the bytes). This round builds all five.

**D-6 (`cmd/scd/code.go`) — the lock-span.** `codeEngine` gains `actMu sync.Mutex`, acquired BEFORE `mu`
in every one of four functions and never the reverse (so the two never deadlock): `apply` and `revert`
hold it from their session check through their last effect (write, record append, `e.applies`
insert/delete); `openWorkspace` and `closeSession` hold it for their whole body. A workspace or close
call therefore blocks for the entire duration of an in-flight apply or revert — the window `G-CODEt`'s
old (now-superseded) accepted branch exploited no longer exists; `openWorkspace`/`closeSession` simply
wait. The existing post-insert "is `e.session` still `session`" rechecks in `apply`/`revert` are now
unreachable-false by construction (D-6 makes the supersession they guarded against impossible) — left in
place as defensive code rather than deleted, same discipline the unit already uses elsewhere.

**D-7 (`cmd/scd/code.go`) — the apply/revert record row, `H-code-g` discharge.** New helpers:
`readOptionalFile` (existence-aware read, `os.IsNotExist` → `existed=false`, never an error — the one
way to tell "empty file" from "no file" that this round's digest bookkeeping needs and a nil-slice
convention could not give), `codeDigestPtr` (`*string`, `nil` for a non-existent side, per `docs/07`),
`codeRecordFile`/`codeActRecord` (the wire shape `docs/07`'s amendment names:
`{act, session, apply_id, change_set, files[], refused[]}`), and `recordCodeAct` (stamps and appends
the `computation`/`computed` envelope, the same producer-tier convention `runCheck`'s own
operator-direct envelope already uses). `apply` reads each requested path's PRE-apply bytes with plain
`os.ReadFile` (not the D-4 lever — D-4's two documented call sites stay exactly apply's
capture-after-write read and revert's staleness read; this is a third, earlier read I did not extend the
lever to) before calling `codeagent.Apply`, then appends the record — before/after digests on the SAME
`after` map the capture-after-write read already builds. `revert` re-reads the restored bytes with plain
`os.ReadFile` AFTER `codeagent.Revert` succeeds, using the existing `capp.after`/`capp.afterExisted` as
its own before-side (the bytes the revert started from), and appends its own record. `codeApplyRecord`
gained `before`/`beforeExisted`/`afterExisted`/`changeSetID` fields so revert's row can link to the same
change-set id its apply named without re-deriving it. Neither `codeagent.ApplyRecord`'s unexported
`before`/`after` maps nor any other part of the frozen `services/codeagent` package needed to change —
the wiring layer independently re-reads what it needs, the same "own the contract, not just the
assertion" discipline D-5's `refs[]`/`checks[]` already established.

**G-CODEx (`cmd/scd/code.go`, `services/codeagent/envelope.go`) — task text + tool calls.**
`codeagent.Result` gains `Task string` and `ToolCalls []ToolCallSummary` (`{name, path, digest,
outcome}`); both ride the SAME `json.Marshal(r)` call `NewEnvelope` already makes, so they land in the
RECORDED row without touching the served SSE `result` event (`wireCodeResult` lists its fields
explicitly and I did not add to that list — C9 is a record requirement, not a new terminal-event
field, exactly as `REVIEW-CODE-r26.md` §4's own reasoning against routing through `envelope.Domain`
already argued). `streamTask`'s `emit` closure now re-reads the mirror-confined bytes a completed tool
call actually touched (via the existing `readMirrorFile` helper) to stamp a digest, the same convention
`readRefFromMirror` already uses for `refs[]` — not a hash of the call's JSON arguments. `result.Task =
task` is the operator's own raw request string, never the prompt-prefixed text the model sees.

**G-CODEy (`cmd/scd/code.go`) — the change-set id binds the bytes.** `apply` now takes `changeSetID
string` and recomputes `changes.ID(mirror)` fresh (never cached, matching the package's own stated
contract) before doing anything else. **Found and fixed my own regression before committing the first
cut**: a literal reading of "refused outright" (a whole-call `422`) broke the ALREADY-ACCEPTED
`GCODEk_stale_apply_refused_and_untouched` — that subtest deliberately tampers the WORKSPACE copy of
`a.py` to trigger `codeagent.Apply`'s own per-file staleness refusal, but `ChangeSet.Files`' `Diff`
rendering reads the WORKSPACE live for its "before" side (`workspaceBaseBytes`), so the same tamper
that makes `GCODEk`'s per-file check fire ALSO changes the session's freshly-recomputed change-set id
out from under `GCODEk`'s own captured (pre-tamper) value. A hard `422` on that mismatch would have
refused the very call `GCODEk` expects to answer `200`. Fixed by folding a changeset mismatch into the
SAME `{path, reason:"stale"}` refusal shape `codeagent.Apply` already uses for a per-file stale digest,
answered as an ordinary `200` with nothing applied — `"stale"` is the closed vocabulary's own best fit
(the operator's named change-set is stale relative to the session's live one), and it is one of the two
branches `G-CODEy`'s own gate text explicitly accepts ("refused outright OR answers 200 with a.py absent
from applied[]"). Caught by running the full `TestCode$` suite, not by reasoning about it in advance.

## 2. Verified (foreground, to completion)

```
CGO_ENABLED=1 go build ./...                                                               clean
gofmt -l cmd/scd/code.go services/codeagent/envelope.go                                    clean
CGO_ENABLED=1 go vet -tags "gate livegate" ./cmd/scd/... ./services/codeagent/... ./gates/code/...   clean
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCode$' -v ./gates/code/...
  32/32 subtests PASS, including all five new/tightened gates (GCODEt/GCODEv/GCODEw/GCODEx/GCODEy),
  no rot in the 27 pre-existing subtests
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L3.9/...                                 ok
CGO_ENABLED=1 go test -tags gate -run TestGCoder -v ./gates/code/                           ok (boot-sweep orphan mirror)
CGO_ENABLED=1 go test -tags "gate livegate" -run TestGCodes -v ./gates/code/                ok (zeroize destroys an open mirror)
sh scripts/citations.sh --check                                                            violations=0 (cited=414 resolving=409)
sh scripts/lineage.sh --check                                                               violations=0 (files=420, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/                          ok
just tripwire (foreground, to completion)                                                  deterministic subset GREEN
```

`just tripwire` and a `git commit` both hit the known hardware-contention class this unit's own prior
rounds (`r20`/`r21`/PASS 4/5) already recorded for RAM-scratch disk-image teardown on this box — once an
`hdiutil detach` failure on an orphaned `/dev/disk5`-class device (unrelated unit, `gates/L2.3`), once a
transient citations-census miss (`cited=414 resolving=408` → `violations=1`, immediately `violations=0`
on the very next direct run with no code change in between — consistent with a read racing the other
tree's own concurrent commit on this shared box, per this tree's addendum §0, not a defect in this
round's work). Both cleared on an immediate retry with no code change; the commit this round's work
landed under did not need `--no-verify`.

## 3. Operator ruling landed mid-round

`8b607b2a9` (`24CODE-P17`, filed after this round's gate-green verification) rules a NEW gate-build
record lever (pause/fail by sentinel, same shape D-4's read lever already uses) that turns `H-code-k`
(`streamTask`'s re-check-to-append window), `H-code-l` (the undo-on-failed-append path) and `H-code-b`
(the task route's own fault-injection half) into gates. **Reviewer-first, not gated yet — not builder
work this round.** Noted here so the next builder round does not have to re-discover it from the ledger.

## 4. `24CODE-P16`'s own two named holes — unchanged, correctly still open

- **`H-code-k`** stays open exactly as `r26` recorded it — `streamTask`'s own window is a DIFFERENT
  critical section from the one D-6 closes (ruling 1 explicitly excludes `streamTask` from D-6: a task
  runs for minutes and supersession must not wait for it, `G-CODEp` stands unchanged). `24CODE-P17`
  above is the ruled path to closing it; not attempted this round.
- **`H-code-l`** stays open exactly as `r26` recorded it — D-7's record append has no fault-injection
  mechanism this harness can trigger, so only the always-achievable half (the row exists, linked, after
  a successful call) is gated and built. `24CODE-P17` above is the ruled path to closing it too.

## 5. `TODO-L5.8.md`

Unchanged — every line, including the `xcodebuild` Release line, was already ticked before this round
(`REPORT-CODE-b23.md`). Not touched; this round had gated `L3.9` work, which this tree's addendum §0
puts first regardless.

## 6. Not mine to do this round

- `24CODE-P17`'s three gates (`H-code-b`/`H-code-k`/`H-code-l`) — reviewer-first, fully ungated.
- The acceptance mutant pass for `G-CODEt`/`G-CODEv`/`G-CODEw`/`G-CODEx`/`G-CODEy` — reviewer instrument.
  `g-codet`'s existing mutant (`g-codet-revert-never-rechecks.sh`) needs re-authoring against the
  tightened property; it currently targets the OLD recheck-then-unlock shape D-6 removed entirely (the
  recheck it would flip is now unreachable-false, per §1 above), so it will not reproduce `G-CODEt`'s
  new failure mode as written.

## HOLES

None newly found this round beyond the two named in §4, both already recorded by `r26` and unchanged by
this round's work.
