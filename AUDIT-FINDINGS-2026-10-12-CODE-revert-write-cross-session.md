# AUDIT-FINDINGS-2026-10-12-CODE-revert-write-cross-session — PROVER PASS 5

**Tree:** `surface/code`. **Delta falsified:** `3bb472833` (PASS 4, HEAD at last pass) → `7e0130386`
(`b20`, HEAD this pass), 13 commits. Charter §1: falsify the fix first. The one unit this range
accepted that bears directly on PASS 4's own finding is `24CODE-P12`'s fix (`bc2660119`, built `b18`;
`c52403376`/`110e0dc25` mutants; accepted `r21`, `ecab86797`). `b20`'s `G-CODEr`/`G-CODEs` (code
mirror in the boot sweep/zeroize set) is unrelated in property and not touched by this pass.

## 1. What 24CODE-P12 fixed, and what it did not

`24CODE-P12` (PASS 4) measured `codeEngine.apply`'s record-insert step landing a stale session's
apply record into a NEWLY opened session's `e.applies` map, letting a later `revert` silently
restore the old session's pre-apply bytes into the new session's file. The fix (`bc2660119`):
`codeApplyRecord` gained a `session` field; `apply`'s insert step (`cmd/scd/code.go:654`) now
rechecks `e.session == session` under `e.mu` immediately before the map write, discarding the
record on mismatch. `REVIEW-CODE-r21.md`'s own acceptance mutant (`g-codeq-no-insert-recheck.sh`,
forcing that guard to `true`) confirms the recheck has teeth — reverting it reproduces the original
defect's signature on this box every run.

**That fix closes exactly the path it targets: a stale record can no longer land in a new session's
bookkeeping table.** It does not touch the SIBLING function, `codeEngine.revert`
(`cmd/scd/code.go:680-724`), which has the identical shape — capture state under `e.mu`, release the
lock, do real disk I/O, re-lock only for a narrow bookkeeping step — and no equivalent recheck
anywhere in it. `codeApplyRecord`'s own doc comment names this explicitly and argues it away:

> `session` ... stamped only at the insert step below ... never read back by revert today (revert's
> own lookup is already scoped by e.applies being replaced wholesale at openWorkspace/closeSession)

This argument covers the LOOKUP (`capp, ok := e.applies[applyID]`, line 684): correct, because a
session change before the lookup clears the table and the id is simply absent. It does **not** cover
what happens AFTER a valid lookup: `revert` still does its staleness-check reads and its actual write
(`codeagent.Revert(ws, capp.rec)`, line 715) entirely unlocked, using a `ws` captured before the
lock was released — and then re-locks only to `delete(e.applies, applyID)` (line 720), with no
recheck of session identity at that point either.

## 2. MEASURED — two ways, both run, not read

**a) Natural concurrent race.** Scratch `_test.go` in `cmd/scd/` (deleted before filing, per PASS 4's
own precedent — `gates/` was never touched): open session A on workspace W containing `a.py` =
`"ORIGINAL"`; stage+apply a change via the same calls a real task's tools make
(`Mirror.WriteFile`+`ChangeSet.Note`, then `apply()`), landing `a.py` = `"CHANGED-BY-A"` and a valid
`applyID` in A's own table. Race `e.revert(applyID)` against a concurrent `e.openWorkspace(W)` (the
ordinary "close this project, reopen the same folder" flow — the exact flow `24CODE-P3`/`24CODE-P12`
both name), sweeping the stagger 0–49µs, 500 trials. Verdict measured by the only test that cannot be
fooled by mere ordering: compare session B's OWN mirror snapshot of `a.py` (frozen the instant B's
`NewMirror` copied it, i.e. B's own recorded belief of the real file) against the real file's content
once everything settles. **1/500 trials showed B's belief (`"CHANGED-BY-A"`) disagree with the real
file (`"ORIGINAL"`) — a genuine desync, not an ordering artifact** (log: `trial 229: CORRUPTED -- B
believes a.py="CHANGED-BY-A" ... but the real workspace file now reads "ORIGINAL"`). A naive version
of this check (compare only final file content, ignoring what B itself ever believed) over-reports —
it read 480/500 as "corrupted" purely because `revert`'s single-file write is fast enough that it
usually completes before B's heavier `openWorkspace` (mirror copy + two `DigestTree` walks) finishes,
which is sequencing, not a race; the refined, desync-based check is what the 1/500 number reflects,
and it is reported at that honest (low, on THIS box, for a ONE-file workspace) rate rather than the
inflated naive one. 22/500 trials additionally hit a related, unscored failure mode:
`openWorkspace`'s own `NewMirror` losing a file mid-copy to `revert`'s concurrent temp+rename
(`lstat ... no such file or directory` / `copying workspace: open ... no such file or directory`) —
recorded, not filed as a second finding; it is the same unlocked-write-vs-session-change root cause
manifesting as a `openWorkspace` error instead of a silent write, and a harder failure to miss than
the silent case this finding is about.

**b) Forced-sequence, deterministic, 100% reproducible.** The natural race above is real but rare at
this box's timing for a single small file, which understates reachability — a client only has to
retry or double-click near a revert for the window to matter, not hit a microsecond target. To
measure the MECHANISM itself rather than this box's scheduler, a second test replicates `revert`'s
own two steps verbatim — same unexported fields (`e.mu`, `e.ws`, `e.applies`), same exported
`codeagent.Revert` call, in the same order — but runs session B's `openWorkspace` to full completion
in the gap between them (exactly where `e.mu` is already released in production). This is not a
synthetic shortcut: it is `revert`'s own code, with the window production already has widened to
certainty instead of left to scheduling luck.

```
B sessionID=d5a34f93cc1afa0945bd52c87a666584, B's own belief of a.py="CHANGED-BY-A",
real file after A's stale revert write="ORIGINAL"
CONFIRMED cross-session corruption: B's workspace file silently changed under it from
"CHANGED-BY-A" (B's own recorded belief, taken at B's own open) to "ORIGINAL" (A's stale
revert write, using a ws/session captured before B existed) -- no error returned to anyone,
no entry in B's apply table, nothing in B's own request/response cycle names this
B's own e.applies carries A's stale apply_id? false (expected false -- the delete step
production code runs next would silently no-op, same as it does here)
```

The staleness-check loop (`code.go:698-710`, the one backstop `revert` has) does NOT refuse this
case — confirmed by the test reaching the write at all: B's workspace genuinely starts out
byte-identical to what A's apply wrote, because it is the SAME real directory, so the
`bytes.Equal(cur, capp.after[path])` check passes. This is the identical blind spot `24CODE-P12`
itself named for the insert-side bug ("catches the general two-different-folders case but not the
reopen-same-folder one") — unsurprising, since it is the same backstop, now shown to not cover the
sibling function either.

The final log line is deliberate: it shows the bookkeeping-level fix (`delete(e.applies, applyID)`
silently no-op'ing when the id isn't B's) is not a safety net for this bug — it just means nothing
ever surfaces that the write happened. `24CODE-P12`'s fix made the stale record "permanently
unrevertable," which is correct reasoning for the BOOKKEEPING half of the original bug; it says
nothing about — and does not touch — a *legitimate* apply's own, equally legitimate-at-lookup-time
revert racing a session change during its own unlocked write.

## 3. A related, adjacent observation — not filed as its own finding

The same question asked of `apply`'s own write (not just its already-fixed insert step): does an
in-flight `apply()` (session A, valid at `checkSession`) write into B's freshly-opened workspace the
same way? Attempted the identical forced-sequence harness. It does not cleanly demonstrate a new
corruption mode, because `apply`'s write reads its payload from session A's own MIRROR
(`codeagent.Apply` → `os.ReadFile(mirrorPath)`), and `openWorkspace`'s FIRST action (before it does
anything else) is to close any existing session, which deletes that mirror
(`Sessions.Close`→`Mirror.Close`, "removed, not resumable"). Forcing B's open to complete before A's
write runs therefore forces A's own mirror read to fail first — landing squarely in the **already
open `24CODE-P9`** finding's own named class ("a noted path's own mirror entry is unreadable" →
refused `stale`, all-or-nothing), not a new path. Whether A's write can still WIN that inner race
(read the mirror successfully before B's close deletes it) in a true concurrent scheduling is an open
question `24CODE-P9`'s own reach already covers in spirit; recording here only so the reviewer fixing
either `24CODE-P9` or this finding sees that `apply`'s write-side and `revert`'s write-side are the
same root shape and a fix to one is worth checking against the other, not filing it as a second
HIGH without a clean, independent measurement to back it.

## 4. Why the gate and the fix both missed it

`gates/code`'s `GCODEk`/`GCODEl` (apply/revert's own accepted gates) are each single-actor — no
concurrent second request, the same "no contended second actor" gap `24CODE-P4` named against this
whole unit before `G-CODEp`'s fixture-pause lever existed, and that lever (built for `streamTask`
only, `REPORT-CODE-b17.md`) was never extended to `apply`/`revert`. `G-CODEq`'s acceptance mutant
(`g-codeq-no-insert-recheck.sh`) exercises exactly one line — `apply`'s insert guard — and nothing
else; it cannot, by its own scope, have teeth against `revert`, which the fix never touched. The
reviewer's own `REVIEW-CODE-r21.md` "Next actionable work" section named `24CODE-P9` as "likely
shares `24CODE-P12`'s own fix shape ... worth gating next" — a correct instinct one function too
narrow: the shape recurs in `revert` itself, not only in the mirror-read path `24CODE-P9` already
names.

## 5. Reachability and blast radius

No attacker model needed. A client retry, a double-click on "revert," or an operator reverting one
apply while a second tab/process re-registers the same project folder — all ordinary, unprivileged
flows already named by `24CODE-P3`/`24CODE-P12` as the standing shape this tree's apply/revert
surface must handle. Blast radius: silent destructive data loss — a brand-new session's file is
rewritten to a PRIOR session's pre-apply bytes with a `200`-shaped success response to the party that
asked for the revert, no error to anyone, nothing in the new session's own change-set or apply table
naming what happened to it. Not a containment breach (writes stay confined to `ws.Resolve`'s own
root, same as `24CODE-P12`) — a cross-session correctness/data-loss defect, same class and grade as
`24CODE-P12` itself.

## 6. Cleared this pass

- `24CODE-P12`'s own fix: sound for the property it targets (insert-step bookkeeping), confirmed by
  hand-running its acceptance mutant's intent (forcing the pre-fix unconditional insert back in,
  inline in this pass's own scratch harness) and separately by its own `r21` mutant pass.
- `b20`'s `G-CODEr`/`G-CODEs` (code mirror root in the boot sweep/zeroize set): read the diff
  (`cmd/scd/code.go`'s `codeRoot` free function, `services/knowledge/staging_shred.go`'s
  `CodeMirrorHalf`, `main.go`'s two wiring points) against `ComputeHalf`'s own precedent — same
  owner class (`ShredOwnedRoot`/`applianceOwned`), same two call sites, no scope creep. Not
  independently re-run under `livegate` this pass (b20's own `TestGCodes_ZeroizeDestroysAnOpenMirror`
  already measures the zeroize path by execution); no reason found to distrust it.

## 7. Tripwires (§3)

`sh scripts/citations.sh --check` → `violations=0`. `sh scripts/lineage.sh --check` → `violations=0`.
`CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → `ok`. `just tripwire`
(foreground, to completion): **first invocation FAILED** — `TestG12j_ReadContainedByEnforcement`
could not provision its RAM-backed mission-scratch fixture (`hdiutil detach -force` on an orphaned
device from an unrelated prior process failed, `exit status 1`); immediately re-ran, same tree, no
code change in between: **GREEN**, every deterministic line printing its own OBSERVED count. Recorded
per `REVIEW-CODE-r20.md`/`r21.md`'s own precedent for this exact failure shape (one-off box
contention from a stray scratch device, not reproduced on retry, no line in the output pointing at a
regression this pass's own (zero) code changes could have caused) — not chased further, consistent
with prior passes' treatment of the same class. Standing LIVE/unbuilt set (SE ephemeral twins and
anything needing real hardware this sandboxed session cannot reach) unreachable-by-prover, same as
every prior pass in this tree.

## 8. Probe classes run this pass

1. Orientation — diffed `3bb472833`→`HEAD` to confirm which accepted unit this pass owes falsification
   to (`24CODE-P12`'s own fix, per charter §1 "falsify the fix first"), reading `REVIEW-CODE-r21.md`
   and the real diff rather than trusting the commit message's summary.
2. Falsify the fix's SIBLING function — `apply` and `revert` share the exact
   snapshot-under-lock/unlocked-disk-work/re-lock-for-bookkeeping shape; a fix to one that cites the
   other's "wholesale replacement" as sufficient cover is exactly the kind of un-reread argument this
   role exists to re-measure rather than accept on the strength of its own prose.
3. Natural-race measurement with a non-naive verdict — rejected the first (simpler) corruption check
   after noticing it over-reported from pure sequencing, and rebuilt the check around session B's OWN
   recorded belief so the reported rate (1/500) is honest rather than inflated.
4. Forced-sequence replication of the product's own unexported steps to turn a probabilistic,
   box-timing-dependent result into a 100%-reproducible one — the same discipline prior passes in
   this project's history (PASS 91/96) used to convert a race into a decisive measurement, applied
   here for the first time in this tree.
5. Adjacent-route check (apply's own write, not just its already-fixed insert) — run far enough to
   discover it collapses into the ALREADY-OPEN `24CODE-P9` finding's own class rather than being a
   clean second finding, and reported honestly as inconclusive-but-related rather than stretched into
   a second HIGH.
6. Full tripwire re-execution, including diagnosing (not silently retrying past) the one-off `just
   tripwire` FAIL before accepting the GREEN retry.

## 9. Teardown

`cmd/scd/zzz_prover_p5_scratch_test.go` (the scratch harness used for §2a/§2b/§3) deleted before this
file was committed — never touched `gates/`, never committed. No process, temp dir, or fixture from
this pass outlived it (`t.TempDir()` throughout; Go's test runner tears those down on its own). No
`/tmp` scratch tree was needed this pass — the probe ran entirely as an in-tree `_test.go`, the same
precedent PASS 1/3/4 record.
