# REPORT-CODE-b86 — 24CODE-P65 fixed: unittest extraction names the exception

**Tree:** `surface/code`. **Phase:** builder, round 86. **Starting point:** `cbe8b3ce8`
(REVIEWER r87/r88, "REVIEW-CODE-r87.md/r88.md -- round reports") at `HEAD`.

## 1. Gap analysis against the newest review

`REVIEW-CODE-r88.md` closed `24CODE-P62` and `24CODE-P66` and left one HOLE that is builder work,
already gated RED and waiting:

> **`24CODE-P65`** — builder fix for `check.go`'s unittest extraction (scan for
> `^\w+(Error|Exception):` from the end, per the finding's own shape-of-the-fix). Gate already RED
> and waiting.

`24CODE-P63` (gate-reliability characterization) and `24CODE-P67` (main-tree-scoped, reviewer work
after P65/P63) are not builder-lane items this round.

## 2. What I built

`services/codeagent/check.go`, `wrapperFor`'s `PythonUnittest` case. The old extraction took
unittest's failure text, scanned it in reverse, and skipped any line whose first character was one
of `" +-?"` (a `difflib` diff-marker skip-set) — correct only when every line *after* the real
`AssertionError:` line happens to be diff-marker-prefixed (true for a dict `assertEqual`'s
`difflib.ndiff` block, per `24CODE-P61`'s own fix). `24CODE-P65` measured three further ordinary
shapes that defeat it: a set `assertEqual` (no diff block at all — bare mismatched elements
trailing) and a short plain list `assertEqual` (bare "First differing element N:" values trailing
*before* the diff block the scan correctly skips, so it stops on the bare value instead of walking
past it to the exception line).

Fix: stop recognizing noise by a closed set of leading characters and scan backward for the actual
signal — the exception header line itself (`^\w+(Error|Exception):`), falling back to the first
line of the failure text only if no such header line exists at all (`24CODE-P65`'s own named shape
of the fix, verbatim). Added `re` to the wrapper's own import line; no other file touched.

## 3. Gates run

```
$ CGO_ENABLED=1 go build ./...
  clean

$ CGO_ENABLED=1 go test -tags 'gate livegate' -count=1 \
    -run '^TestGCodebg_UnittestSetMismatchNamesExceptionNotBareValue$|^TestGCodebg_UnittestShortListMismatchNamesExceptionNotBareValue$|^TestGCodebg_UnittestNonScalarAssertEqualNamesExceptionNotDiffFragment$|^TestGCodebg_UnittestCountsAndFirstFailure$|^TestGCodebg_SanitizedTypeAndMessageNoFrames$|^TestGCodebg_LongMessageTruncated$' \
    -v ./gates/code/...
  PASS x6 -- the two newly-fixed subtests, plus the dict (24CODE-P61), scalar, sanitize, and
  truncation subtests on the same branch -- no regression.

$ CGO_ENABLED=1 go test -tags gate -count=1 ./gates/code/...
  ok (6.7s)

$ CGO_ENABLED=1 go test -tags 'gate livegate' -count=1 -run '^TestCode$' -v ./gates/code/...
  ok (68.6s) -- every subtest PASS, no boot timeout anywhere.
```

Integrity checks:

```
$ sh scripts/citations.sh --check                                    -> violations=0
$ sh scripts/lineage.sh --check                                      -> violations=0
$ CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/  -> ok
$ just tripwire                                                      -> deterministic subset GREEN
```

No `--apply*`/`--verify-applies` mutant command run — that is reviewer-lane verification work
(`24CODE-P29`). `24CODE-P65`'s own mutant (restoring today's skip-set extraction) is the reviewer's
to author at acceptance, same precedent as every other fix in this file's history.

## 4. Commits

- `156d9e62a` — the fix itself.
- `2e48171a2` — committing `REPORT-CODE-b85.md`, a prior builder round's report that was written but
  never committed before that session ended (found during orientation; unedited, staged by name in
  its own commit per the ADDENDUM's rule against mixing lanes' half-finished state).

## HOLES / next work (reviewer-lane, not this round)

- **`24CODE-P65`** — gate-authoring and now the fix are both done. Remaining: the reviewer verifies
  the two new subtests individually (`--apply` is reviewer-only per `24CODE-P29`), and authors the
  acceptance mutant (restore the old skip-set extraction → the two new subtests must go RED).
- **`24CODE-P63`** — still needs a verifiably idle box to characterize `G-CODEaz`'s GPU-contention
  question. Not attempted this round; no live-model gate was run beyond `TestCode`'s own non-GPU
  subtests (the full `TestCode` run above does not include `-run TestGCodeaz`, so it does not touch
  this question either way).
- **`24CODE-P67`** — main-tree scoped; this tree's reviewer may only gate the `GET /v1/code`
  diagnosability half, and only after P65/P63 per r88's ordering. Not builder-lane work.

Nothing in `gates/code`, `gates/L3.9`, or `TODO-L5.8.md` names further unblocked builder work this
round beyond what is recorded above.
