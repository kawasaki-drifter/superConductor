# REPORT-CODE-b3 — committed the staged agent half + CODE verb wiring unchanged, fixed 24CODE-P1
(`NewMirror`'s construction-time symlink dereference), `gates/code` LIVE harness green for the first
time

**Tree:** `surface/code`. **Phase:** builder, round 3.

## What I did, in order

1. **Committed `REPORT-CODE-b2.md`'s staged work unchanged** (`c5db1bf5d`) — `REVIEW-CODE-r4.md`
   verified `just tripwire` green against exactly that staged state and explicitly unblocked it
   (`gates/antipattern`'s `a03Ledger` rows + the one-token `gates/L3.9/g_l39_c4_tools_test.go:156`
   compile fix). I did not touch the diff; `git status --short` matched the report's own listing
   before I staged the commit.

2. **Fixed `24CODE-P1`** (`223e91c7f`) — `services/codeagent/mirror.go`'s `treeSize` and `copyTree`
   both now skip a `fs.ModeSymlink` entry outright rather than reading through it:
   - `treeSize` no longer calls `d.Info().Size()` on a symlink entry (was the `Lstat`-sized leak that
     let a 10,000-byte outside target pass a 100-byte cap — `G-L39-C2g`).
   - `copyTree` no longer `os.ReadFile`s a symlink path (was materializing the outside target's exact
     bytes inside the mirror as a plain file — `G-L39-C2f`).

   This is "skip the symlink" — one of CONTRACT §C2's two named allowed shapes (the other, "refuse
   construction outright," would have made every workspace containing any symlink anywhere un-mirrorable,
   which seemed like the wrong default and isn't required by either gate as written).

   Both gates, measured RED by `REVIEW-CODE-r4.md` against the accepted `353ac8344` code, are now green,
   and nothing else in C2 (a–e) regressed.

## Verification

```
CGO_ENABLED=1 go build ./...                                          clean
CGO_ENABLED=1 go build -tags gate ./...                                clean
gofmt -l services/codeagent/mirror.go                                 clean
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L3.9/...             ok (incl. new G-L39-C2f/C2g)
CGO_ENABLED=1 go test -tags 'gate livegate' -count=1 ./gates/L3.9/...  ok
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L2.1/...             ok
sh scripts/citations.sh --check                                       violations=0
sh scripts/lineage.sh --check                                         violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/     ok
just tripwire                                                          deterministic subset GREEN
```

**`just tripwire` flaked twice before going green**, both times on `gates/L2.3`'s RAM-disk/`hdiutil`
fixtures (`TestG_L23g_OrphanScratchSwept` detach failure, then `TestG_L23j_...` finding a live
`/Volumes/sc-default-*` scratch device "something is using it") — consistent with the addendum's "one
machine, two loops" note (the main tree's own concurrent gate run contending for the same `hdiutil`-backed
RAM disks), not anything in this tree's diff. `go vet`/`gofmt`/the deterministic `gates/L3.9`/`L2.1`
runs never flaked; only the `L2.3` seal fixtures, which my change does not touch, did. Went green on
retry both times before I committed.

3. **Ran `gates/code`'s LIVE harness for the first time** (verification only, no gate authored — reviewer
   owns that file) — blocked until now because, per the test file's own header, `/v1/code*` was not
   mounted in any committed `cmd/scd` binary. Against the two commits above:

   ```
   CGO_ENABLED=1 go test -tags 'gate livegate' -count=1 -v ./gates/code/...
   --- PASS: TestCode (6.58s)
       --- PASS: TestCode/GCODEa_no_token_exactly_one_terminal
       --- PASS: TestCode/GCODEb_stage_tool_events_are_system_shaped
       --- PASS: TestCode/GCODEg_tools_actually_ran
       --- PASS: TestCode/GCODEe_honest_script_finishes
       --- PASS: TestCode/GCODEc_result_is_recorded
       --- PASS: TestCode/GCODEf_status_transitions_on_honest_completion
   ```

   All six pass, including `GCODEc_result_is_recorded` — the one `REVIEW-CODE-r4.md` §3 fixed
   (`wireRecordRow.Body` `json.RawMessage` → `[]byte`, so the base64-encoded `/v1/transparency` wire
   form decodes to the plaintext the check is actually about). This is the first real-binary,
   real-HTTP/SSE confirmation that the CODE verb wiring (`cmd/scd/code.go`/`code_gate.go`) and the
   agent-half package (`services/codeagent`) compose correctly end to end — not just the scratch-test
   coverage `REPORT-CODE-b2.md` described.

## HOLES — unchanged from `REPORT-CODE-b2.md`/`REVIEW-CODE-r4.md`, not mine to resolve this round

1. C2's boot-sweep/zeroize reach for the session mirror root (`e.codeRoot()`) — still unwired into the
   boot sweep / zeroize's shred set. Carried forward again; still correctly `cmd/scd` wiring (Q-L5.8).
2. `applianceForbiddenPaths`'s provisional first cut (run dir, loadout path, `~/.superconductor`) — store
   path and app bundle path still not reachable from this wiring seam.
3. `ChangeSetView.ID` is `genID()` rather than a digest derived from the files — `docs/07`'s own words
   call for a digest-derived id; not gated by any accepted CONTRACT clause today.
4. `Result.Refs` always empty — `agent.Model`'s `Step` has no field to populate it from; absence
   correctly represented as absence.
5. `CheckSummary.CheckID` stamped `""` in `streamTask`'s accumulation — a real gap (should extract the
   id from the tool call's own args), not gated by any C8/C9–C12 clause today.
6. `H-code-c` (`/v1/code/apply`'s own handler and `/v1/status` capability) — still deferred, still not
   this round's; `Apply`/`Revert` still have zero `ToolHandler` callers by construction (C6).

None of these are new; I did not find anything this round that `REPORT-CODE-b2.md`/`REVIEW-CODE-r4.md`
had not already named.

## Where this leaves the queue

`TODO-L3.9.md`'s plan items 1–6 are now built and green, including the regression `24CODE-P1` introduced
against item 1/2's own frozen C2. Item 7 ("Verify `gates/code`") is now also green, for the first time,
against a real committed binary — reported above rather than claimed. What remains is reviewer work, not
mine: the acceptance mutant pass for C4/C5/C6/C8/C13 (first-time acceptance) and for the newly-green
`G-L39-C2f`/`G-L39-C2g` (`24CODE-P1`'s fix), per `REVIEW-CODE-r4.md`'s own stated next-round order items
(3)–(4). I am stopping here rather than inventing mutants myself — that is the reviewer's exam to write,
not the builder's.
