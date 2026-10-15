# REVIEW r345 — ACCEPTANCE: `gates/report-scoped-retrieval` (`G-RSR`, `24REPORT-P1` retrieval layer)

## Phase determination

`git log` showed the newest commit (`5c36177de`) as a builder WIP note claiming "gate G-RSR not yet
run." Measured directly rather than trusting the commit message: `CGO_ENABLED=1 go test -tags gate
-count=1 -v ./gates/report-scoped-retrieval/...` was already GREEN (all four of `RSR-1..4`), and
`gates/report-scoped-retrieval/mutants/` was empty. That is Phase A — ACCEPTANCE — regardless of what
the WIP commit message said; the commit message is stale, not the gate.

## What I did

1. Read `CONTRACT.md` and the implementation (`services/knowledge/store.go`, `services/knowledge/
   dense.go`) — confirmed the builder's `DocIDs`/`RetrieveDenseScoped` additions match §2 exactly: the
   SQL `WHERE ... doc_id IN (...)` clause is built via a shared `docIDsInClause` helper and applied
   BEFORE `ORDER BY/LIMIT` on both arms, never a Go-side post-filter.
2. Authored the three mutants CONTRACT §6 already predicted — `grsr-a-filter-after-cap` (BM25 arm:
   scope moved to a Go-side filter applied after the unscoped cut), `grsr-b-filter-after-cap` (same
   shape, dense arm — had to scope the python rewrite to `retrieveDenseScoped`'s own function body
   specifically, since `RetrieveDense`'s unscoped sibling has a byte-identical cut/out-build block and
   a whole-file replace landed on both), and `grsr-d-widen-on-miss` (an unresolvable scope silently
   widens to unscoped instead of returning zero rows).
3. Ran the pass in the foreground to completion: `sh scripts/mutants.sh --apply-all
   gates/report-scoped-retrieval` →
   ```
   grsr-a-filter-after-cap.sh: RED  (gate TestGRSRa_BM25ScopeSurvivesTheWideKCap caught it; GREEN before)
   grsr-b-filter-after-cap.sh: RED  (gate TestGRSRb_DenseScopeSurvivesTheWideKCap caught it; GREEN before)
   grsr-d-widen-on-miss.sh: RED  (gate TestGRSRd_UnknownDocIDReturnsEmptyNeverWidens caught it; GREEN before)
   MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
   ```
   `git status` clean afterward (the runner restores the tree between mutants and at the end).

## A regression this unit's own new code caused, found and fixed

The builder's own TODO (`TODO-report-scoped-retrieval-builder.md` step 5) called for running the full
`services/knowledge` + `gates/engine-words-seam` regression before calling the unit done, and never got
there (left mid-session). I ran it during acceptance: `CGO_ENABLED=1 go test -tags gate -count=1
./gates/engine-words-seam/...` was RED — the new exported method `*Store.RetrieveDenseScoped` tripped
`G-EWS-a`'s own reflect-over-the-class census (CONTRACT.md change-log #1: "a new exported method reds
the arm — the cost is accepted deliberately"). This is the gate working exactly as designed, not a gate
defect.

Fixed in `gates/engine-words-seam/g_ews_engine_words_seam_test.go` (gates/-owned, mine to touch):
drove `RetrieveDenseScoped` through `driveEveryEntryPoint`, identical custody-check/error-wrapping call
shape to its sibling `RetrieveDense`. Recorded in `CONTRACT.md` §8 change-log #3. Re-verified: the
method no longer appears in `G-EWS-a`'s missing-methods list.

**What I did NOT fix, and why:** after driving `RetrieveDenseScoped`, `G-EWS-a` is STILL red — five
OTHER exported `*Store` methods (`ChunksByID`, `DistinctDocIDs`, `DocIDsForChunks`, `DocumentSummaries`,
`RetrieveDoc`) are also undriven and unexcluded, added by earlier, unrelated units (`24WALR-P3`,
`24LIB-P1`, `24THREAD-P1`) that each extended OTHER standing censuses but never this one. Checked this
is not already covered by the existing `24CENSUS-P1` (OPEN, MED) — that row's evidence and fix target a
different pair of files (`services/knowledge`'s own `zz_p43_sealed_class_probe_test.go`/
`zz_p48_destroyed_message_probe_test.go`), not `gates/engine-words-seam`. Filed as a new finding,
**`24EWS-P1`** (OPEN-FINDINGS.md), rather than silently absorbing five unrelated units' worth of
census debt into this round's scope. Also noticed and recorded in the same CONTRACT change-log entry:
`RetrieveDense`'s own driving (an earlier reviewer's fix) was never recorded in `CONTRACT.md` §8 despite
the gate's own instruction to do so — change-log #3 is the first record of it, retroactively.

## Integrity checks

- `CGO_ENABLED=1 go build ./...` — clean.
- `sh scripts/citations.sh --check` — `violations=0` (475 cited, 469 resolving, 11 declared).
- `sh scripts/lineage.sh --check` — `violations=0` (428 files, 12 json-bindings).
- `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` — `ok`.
- `CGO_ENABLED=1 go test -tags gate -count=1 ./gates/report-scoped-retrieval/...` — `ok` at final HEAD.

## The builder's HOLES

`TODO-report-scoped-retrieval-builder.md`'s own `## HOLES` section was empty ("none yet"). The one real
gap — the un-run regression sweep (its own step 5) — is addressed above, by the reviewer, during
acceptance, rather than by the builder. Not a criticism: the session ended mid-task per the commit
message, and the gate itself was genuinely green; the regression gap was real but orthogonal to whether
`G-RSR` itself passed.

## Verdict

`gates/report-scoped-retrieval` (`G-RSR`) is ACCEPTED — CONTRACT §2's four properties are green and
mutant-certified. `24REPORT-P1`'s OPEN-FINDINGS row is annotated, not closed: CONTRACT §1 scopes this
unit to the retrieval layer only; `24REPORT-P2`/`P3` and the wire integration (§5 residual 1) remain
untouched and the row stays OPEN for them. `24EWS-P1` filed as a new, separate finding for the
pre-existing `gates/engine-words-seam` census gap this acceptance surfaced but did not cause in full.
