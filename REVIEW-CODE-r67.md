# REVIEW-CODE-r67 — gate `D-19`/`G-CODEaw`/`G-CODEax` (`24CODE-P48`, HIGH, `D-C10`)

**Tree:** `surface/code`. **Phase:** reviewer, round 67. **Starting point:** `06e0a7dd3` (OPERATOR HAND:
rule `D-C10`, `24CODE-P48` HIGH, the tree's FIRST obligation, ahead of `D-18`'s own build which is still
unbuilt per `REPORT-CODE-b65.md`).

## 1. Orientation

Checked `ops/conductor/DECISIONS-PENDING.md` `## OPEN` — empty. Checked
`git status --porcelain -- gates cmd services api core scripts superConductor` per the addendum's
pre-flight — clean. Read `ops/conductor/DECISIONS-LOG.md`'s `D-C10` entry and `OPEN-FINDINGS.md`'s
`24CODE-P48` row in full, against the CURRENT, unfixed `services/codeagent/tools.go` before writing
anything (same discipline every amendment in `gates/code/CONTRACT.md` uses):
`toolSchema["edit"]`'s `items` is still the bare `{"type":"object"}` placeholder D-17's own section
(round 30/r64) named as a disclosed-but-unmeasured hole; `EditOp.Data` is a plain `string`, so
`editHandler` calls `m.WriteFile(op.Path, []byte(op.Data))` unconditionally for `create`/`modify` with
no presence check at all.

## 2. `D-19` — the frozen nested `ops[]` item schema, and the `data`-presence check

Gated per `D-C10`'s own two-part ruling, restated as frozen properties in `gates/code/CONTRACT.md`'s new
`### D-19` section (numbered after D-18, the next number actually added to this file):

1. `toolSchema["edit"]`'s `items` becomes the frozen nested object — `op`'s closed enum
   (`create`/`modify`/`delete`), `path`, `data`, `required:["op","path"]` at the ITEM level. `data` is
   deliberately absent from `required`: JSON Schema cannot express "required only for create/modify,"
   so an added `description` on `items` carries that half in prose.
2. The handler refuses, as a tool error naming the field, any `create`/`modify` op whose raw `data` key
   is ABSENT — never conflating absent with an explicit empty string — and applies NOTHING from the
   whole call when it does (all-or-nothing per call, the exact mutant the ruling itself names: "apply
   the other ops in the same call"). An explicit `"data":""` still truncates, unchanged. `delete` and
   the unknown-op refusal are both untouched.

## 3. `G-CODEaw` / `G-CODEax`

New file `gates/code/g_code_aw_ax_test.go`, same package, `//go:build gate` (no `livegate` — logic-only,
the same exception this package's every prior shape/behavior amendment already established).

**G-CODEaw** reuses `apCapture`/`codeApAqProvider` (`g_code_ap_aq_test.go`) — the same real-schema-over-
the-wire technique `G-CODEat` established — narrowed to the `edit` tool's nested `ops.items` shape
`G-CODEat` explicitly left unpinned (its own "What G-CODEat/au/av cannot see" section named this exact
gap). Checks `properties` keys, the item-level `required` list, and `op`'s `enum` against the frozen
table.

**G-CODEax** reuses `atauavNoRunRunner`/`atauavNoRunLimits` (`g_code_at_au_av_test.go`) against a fresh
real `Workspace`+`Mirror`+`ChangeSet` seeded with one known file (`existing.txt`, content "important
content, do not lose me" — the same string the prover's own pass eighteen probe used). Five subtests:

- `modify_without_data_key` / `create_without_data_key` — the call fails, naming `"data"`; the file's
  bytes (read via `os.ReadFile` on `Mirror.Root()`, never through the `read` TOOL — its result is
  wrapped in `guard.Spotlight`'s `UNTRUSTED` fence, a presentation concern irrelevant to this gate's
  effect) are unchanged; the `ChangeSet` notes nothing.
- `explicit_empty_string_still_truncates` — unchanged behavior, asserted so a future regression that
  breaks the LEGITIMATE truncation path in the course of "fixing" the missing-data path goes red too.
- `all_or_nothing_across_ops_in_one_call` — one well-formed `create` plus one missing-data `modify` in
  the SAME `ops[]` array: the call fails in full, and neither op's effect lands (the ruling's own named
  mutant: "apply the other ops in the same call").
- `unknown_op_still_refused_data_irrelevant` — untouched existing behavior, asserted for the same
  not-accidentally-green reason as the empty-string subtest.

## 4. Verified RED against the real, unfixed state

```
CGO_ENABLED=1 go test -tags gate -count=1 -run \
  'TestGCodeaw_EditNestedOpsItemSchemaIsFrozen$|TestGCodeax_MissingDataKeyIsRefusedNeverSilentlyEmptied$' \
  -v ./gates/code/...

--- FAIL: TestGCodeaw_EditNestedOpsItemSchemaIsFrozen
    ops.items.properties keys are [], want exactly [data op path]
--- FAIL: TestGCodeax_MissingDataKeyIsRefusedNeverSilentlyEmptied
    --- FAIL: .../modify_without_data_key          (SUCCEEDED today)
    --- FAIL: .../create_without_data_key          (SUCCEEDED today)
    --- PASS: .../explicit_empty_string_still_truncates
    --- FAIL: .../all_or_nothing_across_ops_in_one_call  (SUCCEEDED today)
    --- PASS: .../unknown_op_still_refused_data_irrelevant
FAIL
```

The correct starting RED: every call in the new file already compiles today (no signature drift) — only
the FIELDS and BEHAVIOR produced are wrong. The two subtests asserting already-correct, unchanged
behavior already PASS, confirming they are not accidentally green for the wrong reason — the same
discipline D-17's own non-compile-failure starting RED established.

## 5. Rot check

```
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/code/...
```
11 pre-existing subtests (`G-CODEak`/`al`/`am`/`an`/`ao`/`ap`/`aq`/`at`/`au`/`av`, the boot-sweep gate)
all PASS unchanged; exactly the two new tests fail as shown above. `gofmt -l
gates/code/g_code_aw_ax_test.go` clean. `CGO_ENABLED=1 go vet -tags gate ./gates/code/...` clean.
`CGO_ENABLED=1 go build ./...` clean.

## 6. Full verification this round

```
CGO_ENABLED=1 go build ./...                                             -> clean
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/code/...            -> 11 PASS, 2 FAIL as predicted
gofmt -l gates/code/g_code_aw_ax_test.go                                  -> clean
CGO_ENABLED=1 go vet -tags gate ./gates/code/...                         -> clean
sh scripts/citations.sh --check                                          -> violations=0
sh scripts/lineage.sh --check                                            -> violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/        -> ok
just tripwire (foreground, to completion)                                -> see §9
```

## 7. No mutants this round

Nothing built yet to mutate — the same reasoning every first-round amendment in this file uses.
Acceptance-round work once the builder's frozen schema and presence check land.

## 8. What G-CODEaw/ax cannot see

Named in full in `gates/code/CONTRACT.md`'s own "What G-CODEaw/ax cannot see" section: a live model's
actual compliance with the new description text (LIVE, not this gate's); `run_check`'s own
requiredness (untouched, still D-17's disclosed gap); a THIRD op in the same call past the first two
(only two tested); whether this closes `24CODE-P48`'s own reach statement about `run_check`'s similar
shape (it does not — the finding scoped that out explicitly).

## 9. Per `ops/conductor/ADDENDUM.md` §0

No `--verify-applies`/`--apply-all`/`--apply-live` sweep over `gates/code` is run by this role — the
operator's hand's next sweep covers it. Nothing to verify individually yet either (no mutants this
round). `just tripwire` was started in the foreground and run to completion before this report was
written; its verdict is recorded in the commit this report accompanies.

## 10. Next actionable work

- **The builder:** build `D-19` — the frozen nested schema, the presence check, the all-or-nothing
  per-call refusal — once this round's commit lands. `D-18` (`24CODE-P41`, MED, `G-CODEar`/`G-CODEas`)
  is still gated-RED and unbuilt (`REPORT-CODE-b65.md` produced nothing); `D-C10`'s own ruling places
  `D-19` ahead of it.
- **The reviewer (next round with a green build):** the acceptance mutant pass for `G-CODEaw`/`G-CODEax`
  — at minimum, restore the placeholder `items` / drop the item-level `required` (G-CODEaw); treat
  absent `data` as empty-string / apply the other ops in the same call (G-CODEax, both named explicitly
  by the ruling).
- **The prover:** falsify `D-17` (`G-CODEat`/`au`/`av`) — still not run per `REVIEW-CODE-r65.md` §9's
  own note, unchanged this round.
- **The operator's hand:** the re-sweep and run-2 start, per `D-C10`'s own "one arc, then re-sweep and
  run-2."
