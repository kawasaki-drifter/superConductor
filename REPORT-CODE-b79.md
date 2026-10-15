# REPORT-CODE-b79

## Unit

`24CODE-P61` (HIGH, prover pass 22, falsifying the already-accepted `G-CODEbg(b)`): `REVIEW-CODE-r82.md`
named this as "the builder's next unit" under HOLES — `wrapperFor`'s `PythonUnittest` branch took
unittest's failure text's literal LAST line as the diagnosis, which for any non-scalar `assertEqual`
(dict/list/multi-line string — the ordinary shape for a test asserting on structured data) is a
`difflib`-rendered diff-marker fragment (a bare `+`/`-`/`?` line), never the exception type or
message. The reviewer widened `G-CODEbg(b)` at r82 with
`TestGCodebg_UnittestNonScalarAssertEqualNamesExceptionNotDiffFragment` (new fixture
`bgDictMismatchSource`), verified RED against the then-current build, and left it ungated with no
mutant (nothing to mutate yet) pending this fix.

`24CODE-P62` (HIGH, landed mid-r82, named as the *next reviewer round's* own first obligation — a
multi-part gate: widened `G-CODEbc`, a new success-path diagnosis gate, a live one-task gate) is
**not this round's work** — it has no gate yet to build against, per this role's own rule 2/4
("never build against an ungated unit").

## What I built

`services/codeagent/check.go`, `wrapperFor`'s `PythonUnittest` case only. Replaced:

```python
last = _sc_one_line(tb_text.rstrip().splitlines()[-1]) if tb_text.strip() else ""
```

with a reverse scan that skips diff-marker/indented continuation lines before taking the first
(i.e., last-in-original-order) real exception-declaration line:

```python
last = ""
if tb_text.strip():
    for _sc_ln in reversed(tb_text.rstrip().splitlines()):
        if _sc_ln.strip() and _sc_ln[0] not in " +-?":
            last = _sc_one_line(_sc_ln)
            break
```

Why this shape: Python's own traceback formatting indents every frame line (`  File "...", line N,
in ...` and the source line below it) with leading whitespace, and `difflib.ndiff`'s diff block
(emitted by `unittest`'s `assertDictEqual`/`assertListEqual`/`assertMultiLineEqual`-style machinery
for any non-scalar `assertEqual`) prefixes every line with `+`, `-`, `?`, or a blank/space line. The
exception declaration line itself (`AssertionError: ...`, or any other exception type for an
`errors`-list entry) is the only non-blank line that starts at column 0 with none of those markers.
Scanning from the end finds that line regardless of how many diff-block lines follow it, while
leaving the bare-scalar case (no diff block — the pre-existing `G-CODEbg(b)` fixture, which has
exactly one candidate line and no filtering to do) unchanged.

This is exactly the fix shape `OPEN-FINDINGS.md` row 456 and `REVIEW-CODE-r82.md` both named
("scan backward for the first line matching `^\w+(Error|Exception): `, or filter diff-marker-prefixed
lines before taking the last one") — I used the filter form since it does not depend on the raised
type's name following the `*Error`/`*Exception` convention (an `errors`-list entry can be any raised
type).

Nothing else in `wrapperFor`, `scPreamble`, `RunCheck`, or the `PythonSyntax`/`PythonRun` cases
changed.

## Gates

```
$ CGO_ENABLED=1 go build ./...                                                 → clean
$ gofmt -l services/codeagent/check.go                                        → (nothing)
$ CGO_ENABLED=1 go vet -tags "gate livegate" ./services/codeagent/... ./gates/code/...  → clean

$ CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run TestGCodebg -v ./gates/code/...
--- PASS: TestGCodebg_SanitizedTypeAndMessageNoFrames (0.05s)
--- PASS: TestGCodebg_UnittestCountsAndFirstFailure (0.10s)
--- PASS: TestGCodebg_UnittestNonScalarAssertEqualNamesExceptionNotDiffFragment (0.10s)
--- PASS: TestGCodebg_LongMessageTruncated (0.04s)
PASS

$ CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run TestGCodebh -v ./gates/code/...
--- PASS: TestGCodebh_UnittestImportsMirrorSibling (0.10s)
--- PASS: TestGCodebh_SyntaxCheckNeverWritesIntoTheMirror (0.04s)
PASS

$ CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCode$' -v ./gates/code/...
--- PASS: TestCode (85.16s)   -- full table, every subtest, including the real-jail-using ones
    (GCODEi_operator_check_runs_in_the_real_jail, GCODEag_*, GCODEah_*, GCODEai_e_* races). No
    regression from this round's change -- none of these subtests exercise python.unittest's
    failure-diagnosis path, only its success/error outcome classification, which is untouched.
```

Confirmed RED before the fix (ran the new r82 subtest against the tree exactly as checked out):

```
G-CODEbg(b)/24CODE-P61 FAILED: reply does not name the exception TYPE ("AssertionError") ...
Reply: "...ran 1, failures 1, errors 0: test_dict_mismatch (codeagent_check.T) ?               ^^\n..."
```

matching `REVIEW-CODE-r82.md`'s own quoted RED run exactly.

## Post-commit checks

```
$ sh scripts/citations.sh --check                        → CENSUS: cited=459 resolving=454 declared=0 violations=0
$ sh scripts/lineage.sh --check                            → LINEAGE: files=453 json-bindings=9 violations=0
$ CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   → ok
$ CGO_ENABLED=1 go build ./...                             → clean
$ just tripwire                                            → deterministic subset GREEN
```

Committed as `a1e85cf35` (`services/codeagent/check.go` only, staged by name).

## Not mine to do this round

- **The mutant for `TestGCodebg_UnittestNonScalarAssertEqualNamesExceptionNotDiffFragment`.**
  `gates/` discipline: a mutant restoring today's `splitlines()[-1]` behavior now has something real
  to flip back to — the reviewer's own next round adds it (one candidate: revert the reverse-scan
  loop to the bare `tb_text.rstrip().splitlines()[-1]`, which should make this subtest RED while
  leaving `TestGCodebg_UnittestCountsAndFirstFailure`'s bare-scalar fixture GREEN, confirming the two
  subtests are independently sensitive). `G-CODEbg(b)`'s own `CONTRACT.md` row and acceptance status
  are also reviewer work.
- **`24CODE-P62`** — ungated, named by `REVIEW-CODE-r82.md` as the next reviewer round's own first
  obligation (widened `G-CODEbc`, a new success-path diagnosis gate, a live one-task gate). Not
  started here; no gate exists to build against.
- **The `--verify-applies gates/code` sweep** — this tree's reviewer runs it, not the builder (addendum
  §0); I did not run it, and did not need to since I touched no file under `gates/`.

## HOLES

- Carried unchanged from `REVIEW-CODE-r82.md`: `python.run` sibling-import parity (untested path, not
  a regression); `python.syntax`'s own raise shape under D-25's sanitizer (not independently
  re-confirmed this round, unchanged from prior notes).
- **New, narrow:** the reverse-scan fix still assumes the exception's own message is itself a single
  logical line at column 0. An exception whose `__str__` embeds a literal newline (so the message
  spans multiple column-0 lines with no diff-marker prefix on the continuation) would have this
  extraction take only the LAST such line, same pre-existing limitation the old code had for the
  single-line case (not a new regression, not exercised by any fixture, not named by `24CODE-P61`'s
  own text — recording it so it isn't mistaken for newly-introduced).
