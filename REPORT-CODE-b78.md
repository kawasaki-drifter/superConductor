# REPORT-CODE-b78

## Unit

`24CODE-P60` (HIGH, operator's hand 2026-10-15 09:25): with P54/P56/P58-items-1+2 built, `gpt-oss:20b`
does the whole loop right (list → read → read → `edit` applied → `run_check python.unittest
test_calc.py`) and the CHECK ITSELF fails inside the jail for reasons that have nothing to do with
the model — `python.unittest` cannot import the mirror's sibling modules, and `python.syntax` fails
on a file that compiles cleanly outside the jail. `OPEN-FINDINGS.md` row 455 names the order: "after
D-25 (P58 item 3), before P55 and run-4." D-25/G-CODEbg was accepted at r81 (`a3e74ae68`); this round
builds P60.

## The gate: present, uncommitted, and incomplete as a gating round — read this before anything else

At orientation, `git status` showed one untracked file: `gates/code/g_code_bh_test.go` — `G-CODEbh`,
written against `24CODE-P60`, reusing `bgRealRegistry`/`bgSeed`/`bgInvoke` from `g_code_bg_test.go`.
Its own header comment says `See REVIEW-CODE-r81.md for the verbatim run` — that file does not exist.
`gates/code/CONTRACT.md`'s own change log ends at r81's `G-CODEbg` acceptance; it has no `G-CODEbh`
row. No mutants exist for it (expected pre-build — the comment says so itself). In short: a reviewer
round authored this gate, did not write the CONTRACT.md row that every prior gating commit in this
unit's history carries alongside the test file (checked: `ac7cf7510`, `f39373a8b`, `2ff1317ca` all
pair a CONTRACT.md hunk with the `_test.go` file in one commit), did not write `REVIEW-CODE-r81.md`,
and ended its session without committing any of it — exactly the failure mode `ops/CONDUCTOR-
ADDENDUM.md` §0 names ("ending your turn ENDS this session… whatever you had not committed stays
uncommitted").

**I did not commit it.** `gates/` is the reviewer's, in its entirety, including the act of
persisting an already-authored gate into history — a builder commit touching that path would misattribute
provenance even where (as here) I verified the content was genuinely written and RED before I changed
any product code. I read it (gate-first is correct and expected), verified it was RED against the
unfixed tree, built against it, verified it GREEN, and am leaving the commit itself to the reviewer.

**This is a hole for the next reviewer round, not a stall for me:** commit `g_code_bh_test.go`, add
its `CONTRACT.md` row, write `REVIEW-CODE-r81.md` (or fold the acceptance into the next round's
report), and write `G-CODEbh`'s mutants now that a fix exists to mutate.

## What I built

`services/codeagent/check.go` — two independent fixes, matching the finding's own named fix shape:

- **Sibling imports (G-CODEbh(a)).** `scPreamble` was a `const string`; it is now
  `func scPreamble(mirrorRoot string) string`, and its FIRST line (after the `import`) is
  `sys.path.insert(0, <mirrorRoot>)` — shared by all three wrappers, not just `python.unittest`,
  per the finding's own fix-shape wording ("every wrapper starts with…"). `wrapperFor`'s signature
  gained `mirrorRoot string`; `RunCheck` passes `mirror.Root()`. `python.unittest` loads its test
  file by path via `importlib.util.spec_from_file_location`, which — unlike a normal `import` —
  never adds the loaded file's own directory to `sys.path`; a test's `from calc import add` where
  `calc.py` is a real sibling in the mirror previously raised `ModuleNotFoundError` even though the
  sibling genuinely exists. With the mirror root on `sys.path[0]`, the import resolves.
- **No incidental write (G-CODEbh(b)).** `python.syntax` no longer calls `py_compile.compile`. That
  function always computes and writes a bytecode-cache file — `cache_from_source(file)` if `cfile`
  is not given — landing inside the mirror on a host whose `sys.pycache_prefix` is unset, or wherever
  `pycache_prefix` points if it is (this box: `~/Library/Caches/com.apple.python/...`, outside the
  mirror's write-confined jail profile, so the compile raised `PermissionError` on a FILE THAT PARSES
  FINE). Per the finding's own fix shape — "no bytecode write should be attempted at all" — I replaced
  it with: read the file's text, then `compile(src, path, "exec")` (the builtin, not `py_compile`).
  The builtin only parses/compiles in memory; it never touches the filesystem under any
  `sys.pycache_prefix` setting, on any host. It still raises `SyntaxError` on bad source, which
  `_sc_diag` already special-cased.
- Removed the now-unused `py_compile` import and its `PyCompileError` branch in `_sc_diag` — nothing
  constructs a `PyCompileError` anymore (`SyntaxError`'s own structured `.msg`/`.lineno` fields are
  unaffected and still used).

Nothing in `RunCheck`'s path-confinement, allow-list, or missing-script handling changed — this
round's edit is entirely inside `wrapperFor`/`scPreamble`'s generated Python text and the one new
parameter needed to generate it.

## Gates

```
$ CGO_ENABLED=1 go build ./...                                            → clean
$ gofmt -l services/codeagent/check.go                                    → (nothing)

$ CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run TestGCodebh -v ./gates/code/...
--- PASS: TestGCodebh_UnittestImportsMirrorSibling (0.11s)
--- PASS: TestGCodebh_SyntaxCheckNeverWritesIntoTheMirror (0.04s)
PASS

$ CGO_ENABLED=1 go test -tags gate -count=1 ./gates/code/...              → ok (5.31s)

$ CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -v ./gates/code/...
  → PASS, every subtest including TestCode's full table, TestCodeZeroize, TestGCodeagZeroize,
    TestGCodeajZeroize, TestGCodeArZeroize, TestGCodeAsZeroize, TestGCodes_ZeroizeDestroysAnOpenMirror
    (159.2s total). TestGCodeaz (the live one-task model gate, flagged flaky by b77/r80 on an
    unrelated maxSteps issue, 24CODE-P54) also PASSED this round -- not retried, not relied upon,
    named only because its absence-of-failure is worth recording: see below.
```

Confirmed RED before the fix (ran `TestGCodebh` against the tree exactly as checked out, before
touching `check.go`):

```
TestGCodebh_UnittestImportsMirrorSibling: want outcome "ok", got "error" ... ModuleNotFoundError: No module named 'calc'
TestGCodebh_SyntaxCheckNeverWritesIntoTheMirror: want outcome "ok", got "error" ... PermissionError: [Errno 1] Operation not permitted: '/Users/dave/Library/Caches/com.apple.python/...'
```

Both failure shapes match the gate's own comment exactly (it predicts the `PermissionError` shape on
this box, as measured, rather than the operator's own box's landed-write shape — and says either way
the fix is the same).

## On `G-CODEaz` passing this round

r80/b77 flagged `G-CODEaz` (the live one-task gate against resident `gpt-oss:20b`) as having failed
with `maxSteps=8` reached (`24CODE-P54`'s shape). This round's full `gate livegate` sweep shows it
PASS. I did not touch anything on `G-CODEaz`'s path (`wrapperFor`/`RunCheck`, this round's only
product change, is never reached by `G-CODEaz`'s task per its own CONTRACT — same reasoning b77 gave
and the same reason b77's change couldn't have caused the prior failure). I'm not claiming `24CODE-P54`
is resolved from one green run on a box running two lanes' Ollama traffic — per `ops/CONDUCTOR-
ADDENDUM.md` §0 a live-model gate runs once, never in a retry loop, so I'm not re-running it to
confirm either way. Recording the data point for the next round/prover, same as b77 did for the FAIL.

## Post-commit checks

```
$ sh scripts/citations.sh --check        → CENSUS: cited=457 resolving=452 declared=0 violations=0
$ sh scripts/lineage.sh --check          → LINEAGE: files=453 json-bindings=9 violations=0
$ CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   → ok
$ CGO_ENABLED=1 go build ./...           → clean
$ just tripwire                          → deterministic subset GREEN
```

## HOLES

- **The gating gap above is the main one.** `G-CODEbh` needs: its commit, its `CONTRACT.md` row, a
  written (even if brief) `REVIEW-CODE-r81.md`, and mutants now that `wrapperFor`/`scPreamble` exist
  to mutate — e.g. dropping the `sys.path.insert` line, or reverting `python.syntax` to
  `py_compile.compile`, should each independently flip both subtests back to failing.
- **`python.run`** also gained the mirror-root-on-`sys.path` fix (the finding's fix shape says "every
  wrapper", and `scPreamble` is shared, so it was free), but `G-CODEbh` only exercises
  `python.unittest`'s sibling-import case. No fixture exercises a `python.run`'d script importing a
  mirror sibling. Not a regression — `python.run` could already `exec` arbitrary top-level code before
  this round — just an untested path the reviewer may want a subtest for, parity with (a).
- **24CODE-P58 item 3** (agent-prompt task framing naming the available checks) stays unranked/ungated
  per the finding's own text — not this round's business, named again only so it isn't lost.
- Per `OPEN-FINDINGS.md` row 455's own stated order, `24CODE-P55` (gemma4 bind-check) is next after
  this unit closes, ahead of run-4.
