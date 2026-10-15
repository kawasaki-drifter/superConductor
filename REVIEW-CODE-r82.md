# REVIEW-CODE-r82

## What this round found at orientation

`git status` showed one untracked file, `gates/code/g_code_bh_test.go` (`G-CODEbh`, `24CODE-P60`).
`REPORT-CODE-b78.md` explains why: at r81 a reviewer session authored this gate, verified it RED
against the then-unfixed tree, but ended without committing it, without a `CONTRACT.md` row, and
without writing `REVIEW-CODE-r81.md` — exactly the failure mode `ops/CONDUCTOR-ADDENDUM.md` §0 warns
about ("ending your turn ENDS this session… whatever you had not committed stays uncommitted").
`b78` then built the fix, verified the gate GREEN, and correctly declined to commit `gates/` itself
(reviewer-owned), naming the gap as "a hole for the next reviewer round, not a stall for me." This
round is that next round. No `REVIEW-CODE-r81.md` is written retroactively — the work it would have
described is captured in this report and in the commit history (`581886806`, `a3e74ae68`,
`b32123956` for r81's actual landed work; the uncommitted `G-CODEbh` authoring is closed out here).

## Work done

### 1. `G-CODEbh` (D-26, `24CODE-P60`) — committed and accepted

Re-verified the gate directly against `b78`'s build (`553922b5e`, `services/codeagent/check.go`):
`TestGCodebh_UnittestImportsMirrorSibling` / `TestGCodebh_SyntaxCheckNeverWritesIntoTheMirror` both
PASS (`-tags "gate livegate"`). Added the missing `CONTRACT.md` row (`### D-26` — the property
statement, the RED measurement already on record, the acceptance against `b78`'s fix) and two
mutants, each isolating one of the gate's two properties:

- `g-codebh-no-syspath-insert.sh` — disables `scPreamble`'s `sys.path.insert(0, mirrorRoot)` line
  (replaced with a no-op `pass` that still consumes the same `%s` verb, so the mutation stays valid
  Python), reproducing the pre-fix `ModuleNotFoundError` on a sibling import.
- `g-codebh-syntax-reverts-to-py-compile.sh` — reverts `python.syntax`'s in-memory `compile()` call
  back to `py_compile.compile(path, doraise=True)`, reproducing the pre-fix incidental-write defect.

```
$ sh scripts/mutants.sh --apply gates/code/mutants/g-codebh-no-syspath-insert.sh
  g-codebh-no-syspath-insert.sh: RED  (gate ^TestGCodebh_UnittestImportsMirrorSibling$ caught it, GREEN before)

$ sh scripts/mutants.sh --apply gates/code/mutants/g-codebh-syntax-reverts-to-py-compile.sh
  g-codebh-syntax-reverts-to-py-compile.sh: RED  (gate ^TestGCodebh_SyntaxCheckNeverWritesIntoTheMirror$ caught it, GREEN before)
```

Both verified individually in the foreground, tree clean after each. `sh scripts/mutants.sh
--verify-applies gates/code` → **all 92 recorded mutants apply, 0 rot.** Committed as `da9abf700`
(gate file + `CONTRACT.md` row + both mutants, staged by name per the addendum's rule). `24CODE-P60`
is closed on this acceptance — see `OPEN-FINDINGS.md`.

### 2. `G-CODEbg(b)` widened — `24CODE-P61` (prover pass 22, HIGH)

The prover falsified the already-accepted (r81) `G-CODEbg(b)`: `wrapperFor`'s `PythonUnittest`
branch takes unittest's failure text's literal LAST line (`tb_text.rstrip().splitlines()[-1]`),
which for any dict/list/multi-line-string `assertEqual` — the ordinary shape for a test asserting on
structured data, not a contrived one — is a `difflib`-rendered diff-marker fragment, never the
exception. `bgUnittestSource`'s own fixture exercises a bare-scalar comparison only, the one shape
with no diff block, so the original RED-to-GREEN measurement at r80/r81 never drove this path.

Per this role's own §4/§6 and the same tree's own r77 precedent (widen a frozen gate, with a
recorded reason, when a later measurement exposes a fixture shape the property statement never
excluded), I widened rather than re-authored: added
`TestGCodebg_UnittestNonScalarAssertEqualNamesExceptionNotDiffFragment` to `g_code_bg_test.go` (new
fixture `bgDictMismatchSource`, same helpers — `bgRealRegistry`/`bgSeed`/`bgInvoke`/`bgNoRawFrames`
— no new lever), asserting the reply names the exception type (`"AssertionError"`) and the failing
test's name for a dict-vs-dict comparison.

Verified RED against the real, already-accepted build:

```
G-CODEbg(b)/24CODE-P61 FAILED: reply does not name the exception TYPE ("AssertionError") ...
Reply: "...ran 1, failures 1, errors 0: test_dict_mismatch (codeagent_check.T) ?               ^^\n..."
```

This is the exact shape the prover's finding measured (its own quoted example was a caret-marker
line with no exception name). All three pre-existing `G-CODEbg` subtests still PASS — the widening
is additive, no rot. `go test -tags gate ./gates/code/...` stays clean (the new subtest needs
`livegate`, same as its siblings, so it is invisible to the deterministic run — correct, not a gap).
`gofmt -l` / `go vet -tags "gate livegate"` / `go build ./...` all clean.

No mutant added for this subtest — the defect it exposes is still unfixed, so a mutant restoring
today's `splitlines()[-1]` would be indistinguishable from the code as it stands, same precedent
every other pre-fix amendment in this file follows. `G-CODEbg` is **not** re-accepted; the builder's
next step is fixing the unittest extraction (locate the actual `{ExceptionType}: {message}` line
rather than assuming it is always literally last — e.g. scan backward for the first line matching
`^\w+(Error|Exception): `, or filter diff-marker-prefixed lines before taking the last one), then
this subtest gets its own mutant. Committed as `ae97695f3`.

## Post-commit checks (run after both commits)

```
$ sh scripts/mutants.sh --verify-applies gates/code   → all 92 recorded mutants apply, 0 rot
$ sh scripts/citations.sh --check                     → CENSUS: cited=459 resolving=454 declared=0 violations=0
$ sh scripts/lineage.sh --check                        → LINEAGE: files=453 json-bindings=9 violations=0
$ CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   → ok
$ CGO_ENABLED=1 go build ./...                          → clean
$ just tripwire                                         → deterministic subset GREEN
```

## The builder's own report, confirmed right

`REPORT-CODE-b78.md`'s self-assessment was correct on every count checked this round: it genuinely
left the gate RED-then-GREEN-verified but uncommitted (confirmed — `git status` showed exactly the
one untracked file it named, nothing else), it correctly declined to commit `gates/` itself as a
builder (the content was unchanged from what it inherited), and its "Confirmed RED before the fix"
block matched this round's own independent re-derivation of the two failure shapes. Also correct:
its note that `python.run` got the `sys.path` fix for free but has no dedicated fixture — recorded
as a named hole in `G-CODEbh`'s own "What it cannot see" section rather than silently assumed clean.

## HOLES carried forward

- **`24CODE-P61`'s fix is still owed.** The builder's next unit: fix `wrapperFor`'s `PythonUnittest`
  diagnosis extraction, then this round's new subtest gets its mutant.
- **`python.run` sibling-import parity** (named in `G-CODEbh`'s own "What it cannot see," carried
  from `b78`'s report) — not a regression, just an untested path.
- **`python.syntax`'s own raise shape under D-25's sanitizer** — not independently re-confirmed this
  round; named in `G-CODEbh`'s "What it cannot see" section, unchanged from D-25's own equivalent
  note.
- Per `OPEN-FINDINGS.md`'s own ordering, `24CODE-P55` (gemma4 bind-check) is next in the named queue
  after `24CODE-P60`; `24CODE-P61`'s fix does not block it, per the finding's own row, but should
  land before or alongside whoever next touches `check.go`'s diagnosis path — this round chose to
  gate it now rather than defer, since both are HIGH and actionable and the file was already open.
