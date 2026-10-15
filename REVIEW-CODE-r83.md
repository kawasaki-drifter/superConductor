# REVIEW-CODE-r83

## What this round found at orientation

`git status` clean. `REPORT-CODE-b79.md` (builder, `a1e85cf35`/`e6dd935fa`) fixed `24CODE-P61`
(prover pass 22, HIGH): `wrapperFor`'s `PythonUnittest` branch took the literal last line of
unittest's failure text as the diagnosis, which for any non-scalar `assertEqual` is a `difflib`
diff-marker fragment, never the exception. `REVIEW-CODE-r82.md` left this as the named next unit
("the builder's next unit: fix `wrapperFor`'s `PythonUnittest` diagnosis extraction, then this
round's new subtest gets its mutant") — this round does that mutant and acceptance.

`24CODE-P62` (landed mid-r82, named "the clear top priority for the next reviewer round") is a
separate, larger, multi-part gate (widened `G-CODEbc`, a new success-path diagnosis gate, a live
one-task gate) — see below for why it is not this round's work either.

## Work done

### `24CODE-P61` closes — `G-CODEbg(b)` widening accepted

Re-verified `b79`'s fix (`services/codeagent/check.go`: a reverse scan over the failure text's
lines, skipping diff-marker/continuation lines, taking the first real exception-declaration line)
directly: `CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run TestGCodebg -v
./gates/code/...` — all four subtests PASS, including
`TestGCodebg_UnittestNonScalarAssertEqualNamesExceptionNotDiffFragment`.

Added `gates/code/CONTRACT.md`'s acceptance section and one mutant,
`g-codebg-unittest-last-line-not-scanned.sh`: reverts the reverse scan back to the bare
`tb_text.rstrip().splitlines()[-1]` it replaced — exactly the regression `24CODE-P61` measured (a
future "simplification" back to the one-liner, on the same wrong assumption the original code made).
Committed first (`c4d960be0`, per the addendum's "commit gate edits before any `mutants.sh --apply*`"
rule), then verified:

```
$ sh scripts/mutants.sh --apply gates/code/mutants/g-codebg-unittest-last-line-not-scanned.sh
  g-codebg-unittest-last-line-not-scanned.sh: RED  (gate ^TestGCodebg_UnittestNonScalarAssertEqualNamesExceptionNotDiffFragment$ caught it, GREEN before)
```

Tree clean after. `sh scripts/mutants.sh --verify-applies gates/code` → **all 93 recorded mutants
apply, 0 rot.** `OPEN-FINDINGS.md`'s `24CODE-P61` row marked CLOSED (`delegated`), line count
unchanged (457, single-row edit), `citations.sh --check` violations=0.

`G-CODEbg` is now DONE in full, including the widening added at r82.

## Post-commit checks

```
$ sh scripts/mutants.sh --verify-applies gates/code   → all 93 recorded mutants apply, 0 rot
$ sh scripts/citations.sh --check                     → CENSUS: cited=459 resolving=454 declared=0 violations=0
$ sh scripts/lineage.sh --check                        → LINEAGE: files=453 json-bindings=9 violations=0
$ CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   → ok
$ CGO_ENABLED=1 go build ./...                          → clean
$ just tripwire                                         → deterministic subset GREEN
```

## The builder's own report, confirmed right

`REPORT-CODE-b79.md`'s fix shape matched exactly what it described and what `24CODE-P61`'s own
filing recommended (the filter form over the regex form, "since it does not depend on the raised
type's name following the `*Error`/`*Exception` convention"). Its decision to leave both the mutant
and `24CODE-P62` out of scope was correct on both counts — the mutant per `gates/` discipline, `P62`
per this role's own rule 2/4 ("never build against an ungated unit"; no gate for `P62` exists yet).
Its new HOLE (a multi-line exception message with no diff-marker prefix on the continuation lines
would still only extract the last such line) is real, narrow, pre-existing in spirit (the old code
had the equivalent single-line limitation), and correctly not conflated with a regression.

## `24CODE-P62` — not started this round, with reasons

`REVIEW-CODE-r82.md` named this the next round's first obligation. It is not done this round because
it is genuinely three separable gates, not one:

1. widen `G-CODEbc` (D-23's transcript windowing) to assert non-`edit` tool arguments, and `edit`'s
   own `op`/`path`, survive windowing byte-for-byte — the placeholder is scoped to `edit`'s `data`
   only, per `D-C13` item 1, not every tool's arguments;
2. a new success-path diagnosis gate on `check.go`'s wrapper (mirroring D-25/D-26's failure-path
   shape) — today a passing `python.unittest`/`python.syntax`/`python.run` carries no success text
   at all (the interpreter's "OK" goes to stderr, never surfaced);
3. a live one-task gate asserting `finished: true` end-to-end (read → edit → check → final answer).

Each of these touches a different file/property and deserves its own authored CONTRACT row and its
own RED measurement rather than being rushed together. This round's remaining effort went to closing
`24CODE-P61` cleanly (CONTRACT + mutant + ledger) instead. `24CODE-P62` is the next round's own first
obligation, unchanged from r82's own holes section.

## HOLES carried forward

- **`24CODE-P62`** — ungated, three-part, this role's own next obligation (see above).
- **`python.run` sibling-import parity** (named in `G-CODEbh`'s "What it cannot see," carried since
  b78) — untested path, not a regression.
- **`python.syntax`'s own raise shape under D-25's sanitizer** — unchanged note, not independently
  re-confirmed.
- **New, narrow, from `b79`:** the reverse-scan fix still takes only the LAST column-0,
  non-diff-marker line; an exception message that itself spans multiple such lines (embedded literal
  newline in `__str__`) would lose everything but the last line — pre-existing limitation shape, not
  a new regression, not exercised by any fixture.
