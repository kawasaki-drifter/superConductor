# REVIEW-CODE-r73 (surface/code) — widen `G-CODEax` with the `24CODE-P51` `data: null` subtest

**Tree:** `surface/code`. **Phase:** reviewer, round 73. **Starting point:** `dd967e0cc` (OPERATOR
HAND: run-3 IN FLIGHT from `16891eed9`). `Q-CODE-EVAL` run-3 was running throughout this round
(`ops/CODE-EVAL-evidence/run-3.txt`, started 2026-10-15 01:59:51Z) — touched none of `eval/`,
`scripts/eval-run.sh`, `scripts/provision-loadout.sh`, Ollama, or `ops/CODE-EVAL-evidence/`, and ran no
mutant sweep (`--apply-live`/`--apply-all`), per `ops/conductor/ADDENDUM.md`'s standing rule while a run
is in flight.

## 1. Orientation

`ops/conductor/ADDENDUM.md`'s newest `24CODE-P51` note (operator's hand, 2026-10-14 22:30) rules the
order for this relaunched loop: "the first reviewer round of the relaunched loop gates the `data: null`
subtest + mutant on `G-CODEax` and its builder builds it." `D-C11` items (2)/(3) are done
(`REVIEW-CODE-r71.md`, `G-CEVAL-g`/`G-CEVAL-h` accepted in `REVIEW-CODE-r72.md`). This round is that
next actionable item: `24CODE-P51` (HIGH, prover pass 19) — `edit`'s `data: null` (a present key, JSON
`null` value) passes D-19's presence check (a map-key-presence lookup, not a type check) and silently
empties the file, the same hazard `24CODE-P48`/D-19 fixed for the absent-key shape.

Confirmed before touching anything: `D-19`'s existing fix is live and `G-CODEaw`/`G-CODEax`'s five
pre-existing subtests all PASS today (`CGO_ENABLED=1 go test -tags gate -count=1 -run
'TestGCodeaw_EditNestedOpsItemSchemaIsFrozen$|TestGCodeax_MissingDataKeyIsRefusedNeverSilentlyEmptied$'
-v ./gates/code/...` — all green). The operator's hand's own `D-C10` fold-in ruling (`6cbc58323`) says
this is a widening of `G-CODEax`'s existing property, not a new gate id — so this amendment is
authorized (`docs/03-METHOD.md` §6's "a frozen gate's change needs a recorded reason," satisfied by the
ruling itself).

## 2. What I did

**`gates/code/g_code_aw_ax_test.go`** — added one new `t.Run("modify_with_null_data_value", ...)` inside
the existing `TestGCodeax_MissingDataKeyIsRefusedNeverSilentlyEmptied`, reusing `awaxSeededFixture`/
`awaxArgs`/`awaxReadBack`/`awaxNoted` unchanged. Sends `{"ops":[{"op":"modify","path":"existing.txt",
"data":null}]}` (Go `nil` marshals to the JSON literal `null`, the exact shape the prover's probe used)
and checks the same three-part effect the other subtests check: `reg.Invoke` errors naming `"data"`,
`existing.txt`'s bytes (read directly off the Mirror's own root, never through `read`'s
`guard.Spotlight`-wrapped result) are unchanged, and the `ChangeSet` notes nothing. Also updated the
file's header comment with an "Amendment (round 73/r73)" paragraph recording the ruling and the
widening, and appended a changelog row to `gates/code/CONTRACT.md`.

## 3. Verified RED, directly (not assumed)

```
$ CGO_ENABLED=1 go test -tags gate -count=1 -run \
  'TestGCodeaw_EditNestedOpsItemSchemaIsFrozen$|TestGCodeax_MissingDataKeyIsRefusedNeverSilentlyEmptied$' \
  -v ./gates/code/...

--- PASS: TestGCodeaw_EditNestedOpsItemSchemaIsFrozen
    --- PASS: .../modify_without_data_key
    --- PASS: .../create_without_data_key
    --- FAIL: .../modify_with_null_data_value
        a modify op whose raw "data" key is PRESENT but carries the JSON literal null SUCCEEDED
    --- PASS: .../explicit_empty_string_still_truncates
    --- PASS: .../all_or_nothing_across_ops_in_one_call
    --- PASS: .../unknown_op_still_refused_data_irrelevant
--- FAIL: TestGCodeax_MissingDataKeyIsRefusedNeverSilentlyEmptied
FAIL
```

Correct starting RED: the new subtest's call already compiles today (no signature drift — `rawEditArgs`
already exists); only the new property is red. The other four `G-CODEax` subtests and `G-CODEaw` are
unaffected — confirmed by direct run, not inferred. Ran the full non-`livegate` suite
(`CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/code/...`): the other 11 pre-existing top-level
tests all still PASS; the sole failure is the new subtest inside `G-CODEax`'s own parent test, exactly
as expected — no rot elsewhere. `gofmt -l gates/code/g_code_aw_ax_test.go` clean. `CGO_ENABLED=1 go vet
-tags gate ./gates/code/...` clean. `CGO_ENABLED=1 go build ./...` clean.

## 4. No mutant written this round

The ADDENDUM's note bundles "subtest + mutant" in one sentence, but the null-handling fix does not exist
yet in `services/codeagent/tools.go` — there is nothing built to mutate that would produce a result
distinguishable from the already-RED state above. This is the same reasoning this file has recorded for
every other pre-build `D-C*` amendment (e.g. round 29/r61's `G-CODEap`/`G-CODEaq`, round 34/r69's
`G-CODEay`, round 33/r67's own `G-CODEaw`/`G-CODEax` first authoring) — writing a mutant against
not-yet-existing code either mutates nothing (vacuous) or mutates an unrelated line standing in for the
real fix, both of which `docs/04`'s own antipatterns name directly. The mutant is acceptance-round work,
once the builder lands the fix (per the operator's note: "the raw-JSON probe treats `null`, and any
non-string value, as missing").

## 5. Integrity checks (full suite, re-run clean)

```
CGO_ENABLED=1 go build ./...                                          # clean
sh scripts/citations.sh --check                                       # violations=0 (cited=450 resolving=445)
sh scripts/lineage.sh --check                                         # violations=0 (files=453)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/     # ok
```

No `mutants.sh` command of any kind run this round (nothing to apply yet) — the §0 pre-flight
(`git status --porcelain -- gates cmd services api core scripts superConductor` clean before editing)
was still run first, out of habit, and was clean.

## 6. Scope note — did not touch run-3 or re-attempt the full `G-CODEaw`/`G-CODEax` acceptance pass

`Q-CODE-EVAL` run-3 was in flight the entire round (`ops/CODE-EVAL-evidence/run-3.txt`, PID still
running at this report's writing) — left it, `eval/`, the provisioning scripts, and
`ops/CODE-EVAL-evidence/` untouched, and ran no `--apply-live`/`--apply-all` sweep, per the ADDENDUM's
standing rule while a run is in flight. Separately: `G-CODEaw`/`G-CODEax`'s own five pre-existing
subtests are green with zero mutants on disk for either gate (`REVIEW-CODE-r67.md`'s "No mutants this
round" was never picked back up — `r69`/`r70`/`r71` all deferred it for higher-priority rot/`D-C11`
work). That is a real backlog item (the unit is technically in "Phase A — gates green, mutants dir
empty ⇒ ACCEPTANCE" per this role's own §2), but it is NOT this round's assigned work per the
ADDENDUM's explicit sequencing, and bundling it in risked a much longer round while run-3 was live on
the same box. Naming it here rather than silently dropping it (see `## Next` below).

The two untracked files left over from prior sessions (`.tmp-review-backup/`,
`ops/conductor/DIGEST-2026101{3,4,5}.md`) are not mine; left untouched and not staged. Committed only
the two files this round's gate work touched, by name.

## HOLES

- None new. The widened `G-CODEax` cannot yet see: a live model's actual propensity to emit `data:null`
  vs. omitting the key (a LIVE question, same class D-17's own section already disclosed for the
  absent-key shape); and, same as before, a third op past the first two in the all-or-nothing subtest.

## My own errors, named

None caught this round.

## Next

- **Builder**: fix `services/codeagent/tools.go`'s presence check so the raw JSON value at `data`,
  once parsed, must be a JSON string for `create`/`modify` to proceed — `null` (and any other
  non-string value) refused identically to an absent key, named in the same error.
- **Reviewer, next round**: verify `G-CODEax` GREEN against the real fix, then write the acceptance
  mutant (`treat null as present → RED`, per the ruling's own words) — and, if no higher-severity item
  has landed first, pick up the backlog noted in §6: the full acceptance mutant pass for `G-CODEaw`'s
  and `G-CODEax`'s five original subtests (gates green, `gates/code/mutants/` carries none for either
  gate id today).
- The hand's re-sweep + run-3's own conclusion are unchanged by this round, per the ADDENDUM's order.
