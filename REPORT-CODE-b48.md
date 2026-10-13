# REPORT-CODE-b48 — `D-C4` bind 4: `openWorkspace` flipped to the total supersedes form

**Tree:** `surface/code`. **Phase:** builder, round 48. **Starting point:** `72f4238c4` (REVIEWER r49,
`D-C4` binds (1)-(3) committed) at `HEAD` when this round's work began.

## 1. Which work this is

`REVIEW-CODE-r49.md` §6 named the one actionable item: "flip `openWorkspace` to the total form
(`46901372d`'s change, this time safe — every bare-`{"path"}`-while-open site in the test file now
either names `supersedes` or is confirmed closed at call time) now that (1)-(3) are committed together
in this round, per `D-C4`'s bind 4. Expect 58/58 green." That is this round's entire scope.

## 2. What I did

1. Re-read `cmd/scd/code.go:599-658` (`openWorkspace`'s identity check) and the exact diff `46901372d`
   made before it was reverted at `2144cc070` — confirmed the needed change is unchanged from that
   attempt: `(sessionIsOpen && supersedes != "" && supersedes != openSessionID)` →
   `(sessionIsOpen && supersedes != openSessionID)`. Applied it, with the doc comment corrected to
   name `D-C4` (not `D-C3` alone) and the now-closed loop (census → fixture fix → this flip).
2. `CGO_ENABLED=1 go build ./...` — clean.
3. Ran `TestCode$` BEFORE committing — it reported the previously-intentional-red subtest still
   failing with `200` (not `422`), i.e. still measuring the OLD tolerant code. Confirmed why: the
   livegate harness `git clone`s `HEAD` to boot its fixture binary (r49 made the same observation),
   so an uncommitted product edit is invisible to it. This is not a new finding, just a re-confirmation
   before trusting the number.
4. Ran `sh scripts/citations.sh --check` (violations=0, cited=432 resolving=427),
   `sh scripts/lineage.sh --check` (violations=0, files=452), `gofmt -l cmd/scd/code.go` (clean) —
   all against the working tree, which is legitimate since none of these touch product behavior via a
   cloned binary.
5. Committed the flip alone (`4c5ce6726`) — nothing else in the working tree (`TODO-L3.9.md`'s own
   staleness-refresh diff, two `ops/conductor/DIGEST-*` files, five `tmp-*.log` files) is this change;
   left untouched per the addendum's "stage only your own lane's paths" rule.
6. Re-ran `TestCode$` against the now-committed `HEAD`:

```
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCode$' -v ./gates/code/...
--- PASS: TestCode (69.41s)
  58/58 subtests PASS, including GCODEai_workspace_switch_refuses_missing_supersedes_while_open
```

Exactly the 58/58 r49 predicted.

7. `CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCodeZeroize$|TestGCodeagZeroize$' ./gates/code/...`
   — ok, 25.86s, unaffected by this change (neither path touches `openWorkspace`'s identity check).
8. `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` — ok, 5.80s.
9. `just tripwire` — deterministic subset GREEN in full (every line printed its own observed count);
   LIVE/unbuilt lines unchanged from every prior round on this tree (seal/SEP screen-lock note, bundle-
   signing notes — none of them touch `cmd/scd/code.go`).

## 3. What changed

`cmd/scd/code.go` only — the doc comment above `openWorkspace` and the one-line identity-check
condition. No test file, no gate, no mutant touched this round (r49 already did all of that work; this
round is purely the product flip it was waiting on).

## 4. What I did NOT do

- Did not touch `gates/code/g_code_test.go` or any other file under `gates/` — not this role's to
  write.
- Did not run `mutants.sh` in any form — the addendum reserves the full `gates/code` sweep to the
  operator's hand on this tree, and nothing in this round added a new mutant needing individual
  verification (the flip reuses a condition already named/argued in `46901372d`'s own commit message
  and in r49's report; no new `.gate`/mutant file exists for it).
- Did not touch `TODO-L5.8.md`, `TODO-CODE-EVAL.md`, or any other queue item — `Q-L3.9` had gated,
  actionable work this round, which per the addendum's tree-scope queue comes first.
- Did not stage or commit `ops/conductor/DIGEST-20261012.md`, `ops/conductor/DIGEST-20261013.md`, or
  the five `tmp-*.log` files sitting in the working tree — none are this round's work and none are
  named in this round's commit.

## 5. HOLES

None new. Carried forward unchanged (see `TODO-L3.9.md`):

- `applianceAppRoot`'s run-dir collision check is a string comparison, not an identity check.
- `code_gate.go`'s `applianceStoreRoot()` failure path is non-fatal, not proven safe on a
  `$HOME`-less box.
- The `.app`-ancestor leg of the app-root rule has no lever inside a `just run` boot.
- A genuinely concurrent SECOND ending call (two closes racing) is not specially handled beyond
  `actMu`'s ordinary serialization (named since `b35`).
- `24CODE-P9` (unguarded mirror read in `ChangeSet.Files`/`Apply`) stays parked per `gates/L3.9/
  CONTRACT.md` §Holes item 6.

## 6. Next actionable work

- **The operator's hand:** the standing full `gates/code --verify-applies` sweep (addendum §0),
  now owed over a commit containing BOTH `D-C4`'s census/fixture-fix (`72f4238c4`) AND this round's
  flip (`4c5ce6726`) — the newest sweep on file (`SWEEP-CODE-20261013-1401.md`) predates both.
- Otherwise, `Q-L3.9` has no further gated work I can see this round — `24CODE-P3` is closed (r39),
  `24CODE-P32`/`P33`'s fix is built and mutant-verified (only the sweep citation is owed), `24CODE-P9`
  is parked by contract. If the next round finds no new `REVIEW-CODE-r*.md` gating fresh work, the
  addendum's exception applies: build `TODO-L5.8.md`'s SwiftUI work instead of ending "no new work."
