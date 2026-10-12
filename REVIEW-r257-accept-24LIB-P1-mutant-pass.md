# REVIEW r257 — accept `24LIB-P1` (`gates/library-scoped-reads`, `G-LSR`): the mutant pass

## Orientation

HEAD at round start: `0d22e1c1c` (AUDITOR, twelfth conformance pass). Working tree carried one
pre-existing, unrelated dirty file (`ops/conductor/DIGEST-20261011.md`, the conductor driver's own
round-log append — not reviewer content, left untouched). `REPORT-24LIB-P1-builder.md` and
`REVIEW-r256-gate-24LIB-P1-and-fold-P42-P43-into-P41.md` show the builder greened `gates/library-scoped-
reads` (`G-LSR-a`/`b`/`c`, all `PASS`) and named two predicted mutants in `CONTRACT.md` §6
(`glsr-a-filter-after-cap`, `glsr-b-count-the-sample`) as reviewer-lane work owed at acceptance.

## Phase determination

**Phase A — ACCEPTANCE.** `gates/library-scoped-reads/` had a `CONTRACT.md` and a green test file; no
`mutants/` directory existed. Per `ops/conductor/ADDENDUM.md` §4 ("acceptance... still comes first in a
round"), this outranked gating the next pinned unit.

## What I did

Authored `gates/library-scoped-reads/mutants/`, exactly the two mutants `CONTRACT.md` §6 predicts —
nothing beyond what it names:

- **`glsr-a-filter-after-cap.sh`/`.gate`** — mutates `services/knowledge/library_scoped_reads.go`'s
  `retrieveDoc` (the no-`after` branch only) to drop the SQL `WHERE c.doc_id = ?` scoping, replacing it
  with the bare route's own `ORDER BY c.id LIMIT ?` global scan, and adds a Go-side
  `if c.DocID != q.DocID { continue }` filter after the scan — i.e. "scope by filtering a capped result"
  instead of "scope by SQL directly," `24LIB-P1`'s own root cause reproduced one layer up. Targets
  `TestGLSRa_DocScopedReadSurvivesTheCap`.
- **`glsr-b-count-the-sample.sh`/`.gate`** — mutates `documentSummaries` to replace the true
  `SELECT doc_id, COUNT(*) ... GROUP BY doc_id` aggregate with a capped, globally-`id`-ordered
  `SELECT doc_id ... LIMIT MaxLimit` scan counted into a Go map — "count the sample" instead of a true
  aggregate. Targets `TestGLSRb_ViewDocumentsReportsTrueCountsPastTheCap`.

**A mistake I made and caught before running the real pass.** My first draft of each `.sh`'s own
post-mutation verification `grep` was wrong in a way that would have reported a correct mutation as
"failed to apply": `glsr-a`'s check for the ABSENCE of `"WHERE c.doc_id = ? AND c.provenance <> ''"`
false-positives on the untouched `HasAfter` branch, which legitimately keeps an identical substring; and
`glsr-b`'s check for the ABSENCE of `"GROUP BY doc_id"` false-positives on the function's OWN doc comment
three lines above the SQL, which says "`COUNT(*) ... GROUP BY doc_id`" regardless of whether the SQL
below it was mutated. I caught this by testing each mutation's substitution logic against a disposable
in-package scratch copy (`services/knowledge/_scratch_lsr_test.go`, written and deleted, never committed
— the same diagnostic discipline the `24LIB-P1` builder report recorded for its own first mistake) before
trusting the real `--apply-all` run, saw both mutants fail with messages that were my OWN check firing
wrong rather than the mutation failing to land, and rewrote both checks to be anchored to the specific
mutated text (an exact remaining-count assertion for the shared substring; the full executable query
string instead of a loose keyword for the comment collision). Recorded here rather than silently fixed,
per this prompt's own "say so when you are wrong" rule.

**Run, in the foreground, to completion:**
```
sh scripts/mutants.sh --apply-all gates/library-scoped-reads
  glsr-a-filter-after-cap.sh: RED  (gate TestGLSRa_DocScopedReadSurvivesTheCap caught it, -tags 'gate'; GREEN before the mutation)
  glsr-b-count-the-sample.sh: RED  (gate TestGLSRb_ViewDocumentsReportsTrueCountsPastTheCap caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

Both mutants delete the thing the gate guards (SQL-direct scoping; a true aggregate), not something
adjacent, and both are exactly `CONTRACT.md`'s own named defect shapes — not theatre.

**Closed `24LIB-P1` in `OPEN-FINDINGS.md`**, labelled `delegated` per `ops/conductor/ADDENDUM.md` §3: this
unit's own scope (the two scoped-read wire endpoints) is done and certified. I did NOT reopen or resolve
`CONTRACT.md` §5's four named residuals — the reader-assembly consumer and the SwiftUI switch stay on
`R3-4` (already its own OPEN row, unchanged by this edit); the `>MaxLimit`-documents pagination arm and
the untested appliance-store arm stay named, unmeasured gaps, exactly as the builder and `r256` recorded
them. Verified per `CLAUDE.md`'s own check: `wc -l OPEN-FINDINGS.md` 409 → 409 (one cell's text grew, no
row added or removed).

## Verified before landing

```
CGO_ENABLED=1 go vet -tags gate ./gates/library-scoped-reads/      # clean
CGO_ENABLED=1 go build ./...                                       # clean
sh scripts/citations.sh --check                                    # violations=0 (cited=409 resolving=404)
sh scripts/lineage.sh --check                                       # violations=0 (files=410)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/  # ok
```

## Where prior rounds were right

- `r256`'s choice to gate `24LIB-P1` CONTRACT-first, before the builder's `24GROUND-P41` commit even
  landed, meant the builder had real work queued the moment it committed — exactly what
  `ops/conductor/ADDENDUM.md` §4 ("KEEP THE BUILDER FED") asks for, and it worked: zero idle round between
  `r256`'s gate and the builder's green report.
- The builder's own two predicted mutants (`CONTRACT.md` §6) needed no correction from me — both were
  real, both were the actual implementation choice the builder had to make, and both reproduced
  `24LIB-P1`'s root cause exactly one layer up, which is what made them worth writing rather than
  theatre.

## My own errors, named

The verification-grep mistake above. No other errors found this round; the unit's `CONTRACT.md` and test
file needed no amendment.

## Next

Per `ops/conductor/ADDENDUM.md` §4's pinned order, `24WALR-P3` (worth-a-look resolves cited chunk ids BY
ID) is next, then the `R3-5` server half, then `24ROSTER-P1`, then `/v1/posture` — none of them gated yet
this arc. A future round should pick up `24WALR-P3`'s gate next.
