# REPORT-CODE-b47 — D-C3 ruled and measured wrong-scope mid-round; reverted to the measured-safe fix, filed D-C4

**Tree:** `surface/code`. **Phase:** builder, round 47 (continuation of round 46, same session — the
adjudicator ruled `D-C3` while `REPORT-CODE-b46.md` was being written). **Starting point:** `70566e00c`
(`REPORT-CODE-b46.md` committed) at `HEAD` when this round's work began.

## 1. Which work this is

`b46` built `G-CODEai`'s fix tolerant of an absent `supersedes`/`session` (five of six new subtests
green, the sixth named and parked as `D-C3`). Between that commit and this one, the operator's session
hand ruled `D-C3` (`a2f2f93c5`): option 2, total rule — the six frozen subtests the proposer (me, b46)
named get a fixture amendment from the reviewer; the product refuses an absent `supersedes` too. The
ruling's own text asserted "the product already answers `422` for the open-and-absent case per
`d1c61a5b7`'s own report" — that was not correct; my own `b46` report says the opposite, and the gate run
in that same report shows the subtest failing with status `200`. Built the ruling's directive anyway
(the directive — make the rule total — was clear even where its premise about already-shipped behavior
wasn't), then measured the actual cost.

## 2. What I did, in order

1. **Built the total form** (`46901372d`): `openWorkspace`'s identity check refuses an absent/empty
   `supersedes` while a session is open, exactly like a wrong name.
2. **Verified against the real, committed handler** (not assumed — confirmed again this round that the
   livegate harness clones `HEAD` via `git clone` + `just run`, so an uncommitted fix measures nothing):
   `CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCode$' -v ./gates/code/...` —
   **33 of 58 subtests FAIL**, not six. Isolated the first new failure
   (`GCODEm_workspace_accepts_a_fresh_directory`) and found a SEVENTH bare-`{path}`-while-open supersede
   site my own `D-C3` filing had missed: `TestCode`'s own canonical workspace is opened ONCE at the top
   level (`g_code_test.go:76`, outside any `t.Run`), and `GCODEm`'s "accept control" subtest supersedes it
   with a bare `{path}`. That one failure leaves every later subtest's assumed session state wrong in
   this serial, one-shared-server test file, cascading to 33 failures total.
3. **Reverted to the tolerant form** (`2144cc070`) — re-verified: back to 51 pre-existing + 5/6 `G-CODEai`
   subtests green, the same state `b46` left the tree in. Left the sixth (`missing-supersedes`) honestly
   red, as `b46` did.
4. **Filed `D-C4`** (`82a365d93`, `ops/conductor/DECISIONS-PENDING.md`) with the measured count, the
   seventh site, and a corrected recommendation (option 1 — narrow the gate — now backed by "33/58," not
   a guess).
5. **While isolating `GCODEai_e`** to confirm it wasn't a casualty of my own revert (diffed `d1c61a5b7`
   vs `2144cc070` — functionally identical, comments only), ran it alone 3 times: 2 of 3 failed on the
   SAME assertion, a DIFFERENT defect than D-C3/D-C4's own question. `GCODEai_e`'s own "switch wins the
   race" branch (`g_code_test.go:2948-2954`) asserts session B's mirror contains `a.py`, but `folderB`
   (`g_code_test.go:2855`, `t.TempDir()`) never has `a.py` written into it anywhere in the subtest — only
   the "close wins" branch (which never reads `folderB`) can pass. This is a plain fixture omission in
   the gate itself, unrelated to anything I built; named in `D-C4`'s own text (not a separate D-item,
   since there is no decision to make — it is a missing `os.WriteFile` call, the reviewer's to add), not
   fixed here (never this role's file to touch).

## 3. Confirmed green rather than assumed, final state (tolerant form, `2144cc070`)

```
CGO_ENABLED=1 go build ./...                                                    clean
gofmt -l cmd/scd/code.go                                                        clean
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCode$' -v ./gates/code/...
  51/51 pre-existing subtests PASS, no rot
  GCODEai_a/b/c/d                                                         PASS (4/6)
  GCODEai_workspace_switch_refuses_missing_supersedes_while_open          FAIL (D-C4, named, not mine to decide)
  GCODEai_e_concurrent_close_and_workspace_race_by_identity               FAIL (separate fixture bug, named in D-C4, not mine to fix)
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCodeZeroize$|TestGCodeagZeroize$' ./gates/code/...   ok (25.88s), unaffected
sh scripts/citations.sh --check                                                 violations=0 (cited=432, resolving=427)
sh scripts/lineage.sh --check                                                   violations=0 (files=452, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/               ok (5.45s)
just tripwire (foreground, to completion)                                       deterministic subset GREEN
git status --porcelain -- gates cmd services api core scripts superConductor    clean after each commit
```

Net product-code state after this round is byte-identical (modulo comments) to `b46`'s own `d1c61a5b7` —
the total-form detour was built, measured, and reverted within this round, each step committed separately
so the measurement is reproducible from history rather than asserted.

## 4. What I did NOT do

- Did not touch `gates/` — not this role's to write, including the `GCODEai_e` fixture bug found above.
- Did not rule on `D-C3`/`D-C4` myself — filed the corrected measurement as proposer only.
- Did not run `mutants.sh` — nothing new to verify-apply; the product code this round nets to no change
  from `b46`'s own committed state.
- Did not touch `TODO-L5.8.md` — gated work (this correction) still existed this round.
- Left `TODO-L3.9.md`'s pre-existing uncommitted edit, the untracked `tmp-*.log` files, and
  `ops/conductor/DIGEST-20261012.md`/`DIGEST-20261013.md` alone — not mine.

## 5. Next actionable work

- **The adjudicator:** re-rule `D-C3` in light of `D-C4`'s measurement (33/58, not 6; a 7th site found),
  or explicitly reaffirm option 2 with the corrected cost acknowledged.
- **Reviewer, independent of D-C3/D-C4's ruling:** `GCODEai_e`'s switch-wins branch needs
  `os.WriteFile(filepath.Join(folderB, "a.py"), originalContent, 0o644)` before the race fires, mirroring
  `folderA`'s own setup — a plain fixture bug, not a judgment call.
- **The operator's hand, unchanged from `r47`/`r48`:** the full `gates/code` sweep over a commit
  containing `75d53b713` (`24CODE-P32`/`P33`); the `gates/code-eval` sweep and the first real bake-off
  run (`Q-CODE-EVAL`).
