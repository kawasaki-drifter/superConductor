# REVIEW-CODE-r85

## What this round found at orientation

HEAD moved twice while this round was reading state — first to `37ae70e4c` (operator's hand ADDENDUM:
"b81's P62/P55 build is uncommitted in the worktree; b82 finishes and commits it; nobody discards it"),
then to `7de9805f0` (operator's hand rules `D-C15`: two more loop properties measured on b81's
uncommitted build — the windowing reference text reads as "not done" to the model, and the loop has no
tool-less summary turn at the step cap). Both are read below.

**b81's uncommitted build is still exactly as the hand found it** — `services/agent/loop.go`,
`services/codeagent/check.go`, `eval/code_bakeoff.py` are modified-but-uncommitted in this worktree,
with originals backed up at `.wip-parked/b81-backup/`. Per the hand's explicit instruction to this role
("Reviewer r85: do not restore or stash those three files; review what is at HEAD and name b81's
uncommitted state in your report"), **this round did not touch, stash, restore, or inspect-for-editing
any of those three files.** Builder b82 commits that work; this round reviewed HEAD only. Confirmed by
inspection that b81's diff (read, not touched) only adds success-path `print` statements to
`wrapperFor`'s three branches in `check.go` and widens `windowTranscript`/adds `windowEditArgs` in
`loop.go` — neither touches the failure-extraction branch this round's own gate work drives, so testing
against this dirty tree does not contaminate the measurement below (confirmed by running the new
subtests and seeing the exact pre-fix symptom, not something altered by the uncommitted WIP).

## Work selection

Per `ops/conductor/ADDENDUM.md` §4 (highest-severity actionable OPEN finding): `24CODE-P65` (HIGH,
prover pass 23, filed against code that is fully committed at HEAD — `a1e85cf35`'s accepted `G-CODEbg(b)`
fix from r83) is actionable independent of b81/b82's uncommitted state. `D-C15`'s two new gates are
explicitly sequenced by the hand's own note as "right after accepting b82's commit" — b82 has not run
yet, so that work is named below as next-round's, not pulled forward ahead of its own ordering.

## Work done — `24CODE-P65`: `G-CODEbg(b)` WIDENED AGAIN (not re-authored)

The finding: r83's accepted fix (reverse-scan skipping lines starting `" +-?"`) only recovers the
`AssertionError:` line when every trailing line after it is diff-marker-prefixed — true for the dict
fixture r82 added, false for a **set mismatch** (`assertSetEqual` emits no diff block at all, just bare
mismatched elements on their own trailing lines) and a **plain short list mismatch**
(`assertSequenceEqual`'s "First differing element N:" report puts bare values on trailing lines BEFORE
its own, correctly-skipped diff block).

Added two subtests to `gates/code/g_code_bg_test.go`, same helpers (`bgSeed`/`bgRealRegistry`/
`bgInvoke`/`bgNoRawFrames`), no new lever:

- `TestGCodebg_UnittestSetMismatchNamesExceptionNotBareValue` (`bgSetMismatchSource`:
  `self.assertEqual({1, 2, 3}, {1, 2, 4})`)
- `TestGCodebg_UnittestShortListMismatchNamesExceptionNotBareValue` (`bgShortListMismatchSource`:
  `self.assertEqual([1,2,3,4,5,6,7,8], [1,2,3,4,5,6,7,9])`)

**Measured, not assumed:** reproduced the mechanism first in plain CPython 3 via a disposable scratch
repro outside `gates/**` (`.review-scratch/`, deleted before this commit — `git status --porcelain --
gates cmd services api core scripts superConductor` confirmed clean before and after, modulo the
pre-existing untracked b81 WIP), confirming the reverse-scan extracts the bare digits `4` (set) and `9`
(list) — exactly `24CODE-P65`'s own measured examples. Then verified through the REAL jail:

```
$ CGO_ENABLED=1 go test -tags "gate livegate" -count=1 \
    -run 'TestGCodebg_UnittestSetMismatchNamesExceptionNotBareValue$|TestGCodebg_UnittestShortListMismatchNamesExceptionNotBareValue$' \
    -v ./gates/code/...
--- FAIL: TestGCodebg_UnittestSetMismatchNamesExceptionNotBareValue
    reply: "...ran 1, failures 1, errors 0: test_set_mismatch (codeagent_check.T) 4\n..."
--- FAIL: TestGCodebg_UnittestShortListMismatchNamesExceptionNotBareValue
    reply: "...ran 1, failures 1, errors 0: test_list_mismatch (codeagent_check.T) 9\n..."
```

All four pre-existing `G-CODEbg` subtests re-verified still PASS — the widening is additive, no rot:

```
$ CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestGCodebg_' -v ./gates/code/...
--- PASS: TestGCodebg_SanitizedTypeAndMessageNoFrames
--- PASS: TestGCodebg_UnittestCountsAndFirstFailure
--- PASS: TestGCodebg_UnittestNonScalarAssertEqualNamesExceptionNotDiffFragment
--- FAIL: TestGCodebg_UnittestSetMismatchNamesExceptionNotBareValue        (new, correctly RED)
--- FAIL: TestGCodebg_UnittestShortListMismatchNamesExceptionNotBareValue  (new, correctly RED)
--- PASS: TestGCodebg_LongMessageTruncated
```

No mutant added — the underlying defect is still unfixed, same precedent as every other pre-fix
widening in this file. `CONTRACT.md` gained one new changelog row (round 85/r85) recording this.

## Post-commit checks

```
$ CGO_ENABLED=1 go build ./...                                       → clean
$ CGO_ENABLED=1 go vet -tags "gate livegate" ./gates/code/...         → clean
$ gofmt -l gates/code/g_code_bg_test.go                               → clean
$ CGO_ENABLED=1 go test -tags gate -count=1 ./gates/code/...          → only the pre-existing,
      already-known RED (TestGCodebc_NonEditArgumentsAndEditOpPathSurviveWindowingByteForByte, r84's
      own widening, still unbuilt at HEAD — unrelated to this round, not a regression this round caused)
$ sh scripts/citations.sh --check                                    → violations=0
$ sh scripts/lineage.sh --check                                      → violations=0
$ CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/  → ok
$ just tripwire                                                      → deterministic subset GREEN
```

Per `ops/conductor/ADDENDUM.md` §0's `24CODE-P29` rule, `sh scripts/mutants.sh --verify-applies
gates/code` is owed after a commit touching `gates/code`'s `.go` files — not run this round because no
mutant was added or edited (two new TEST functions only, same precedent r84's own report recorded for
the identical situation). Recorded rather than silently skipped.

## What this round did NOT do

- **`D-C15`'s two new gates** (edit-reference-text shape; one tool-less summary turn at the step cap) —
  the hand's own ordering puts these "right after accepting b82's commit," and b82 has not run yet in
  this tree. Next round's (or the round after b82's) obligation.
- **`24CODE-P62` item 3** (the live one-task gate) and **run-4** — both wait on b82 landing items 1+2.
- **Touching, restoring, or stashing b81's uncommitted files** — explicitly not this round's job; named
  above, left exactly as found.
- **No mutants for the P65 widening** — nothing built yet to mutate.

## HOLES carried forward (unchanged from `REVIEW-CODE-r84.md`, untouched this round)

- **`python.run` sibling-import parity**, **`python.syntax`'s own raise shape under D-25's sanitizer**,
  and **b79's multi-line-exception-message limitation**.
- **`G-CEVAL-i`'s own scope** — freezes and gates only `wait_for_code_serving` itself.
- **b81's uncommitted P62/P55 build** — items 1+2 built, never committed; `b82` finishes and commits it
  (operator's hand, `37ae70e4c`). Do not discard.
- **`D-C15`** — two new properties ruled on b81's build, not yet gated: the windowing reference must
  read `"<applied: N bytes to <path>>"` (no "omitted"/negatable wording), and the loop must make one
  tool-less (`tool_choice:"none"`) summary turn when `maxSteps` is reached, finishing the task if the
  model answers. Reviewer gates both next, with the fake engine, right after b82's commit lands.
