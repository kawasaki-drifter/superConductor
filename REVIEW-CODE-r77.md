# REVIEW-CODE-r77

## Phase

`24CODE-P56` is OPEN, not re-filed: per `OPEN-FINDINGS.md` row 451 and the ADDENDUM's reviewer order
("P54 accept, then P56 — widen D-22's gate before accepting, then P55"), the operator's hand's SECOND
measurement (2026-10-15 05:50, against b73's build `717d0d22a`) found the first-authored `G-CODEba`/
`G-CODEbb` (round r76) insufficient: they went GREEN against b73, but a live wire re-probe still shows
the model failing, for a narrower reason the properties never stated. This round widens those two
gates — frozen-gate amendment, not a new unit — per this role's §4/§6 ("adding/changing a gate at
acceptance is legitimate only when the acceptance itself exposed a hole in the protocol").

## What the second measurement showed

b73 built exactly what round r76's gates asked: the rendered `"edit"` tool description now names all
three op values (`create`/`modify`/`delete`) and the data-content rule ("must carry the file's
complete new content"). `G-CODEba`/`G-CODEbb` as originally authored are satisfied by that text.

But the hand's live re-probe (raw wire after `MARK4`, `/tmp/hand-probe/proxy.log`) shows gpt-oss:20b
still failing to land an edit: it emits `{"type":"modify","path":"calc.py","data":"..."}` — the right
op, the right path, the right data — under the wrong KEY NAME. Nothing it was shown (not the
description, not the fallback error) ever spells out that the key is literally called `"op"`. The
fallback error for this shape (`EditOp.Op` unmarshals to `""` when the JSON has no `"op"` key at all)
is `unknown op "", valid ops are "create", "modify", "delete"` — it re-lists the three VALUES again,
which the model already (wrongly) believes it is using, and says nothing about the KEY being missing.
Three turns are burned on this, landing 0 edits.

**Lesson, stated plainly because the builder was right and the first-round property was under-specified
by the reviewer, not the builder:** "names the contract" was read, in round r76, as "names the op
values and the data rule." The hand's second measurement shows that reading is not the same property as
what a real engine-rendered description must do — it must name the literal KEY, not just the semantic
values that key can take. b73 is not a failed build against what it was asked; it is a build against an
under-specified ask. The gate, not the builder, is what r76 under-stated.

## What changed (`gates/code/g_code_ba_bb_test.go`, `gates/code/CONTRACT.md`)

Added, additive to the two already-frozen checks on each gate (neither original check removed or
weakened):

- **`baHasLiteralExampleObject(s string) bool`** — requires the quoted key names `"op"`, then `"path"`,
  then `"data"` to appear in that order, as they would inside one worked example object
  (`{"op": "modify", "path": "calc.py", "data": "<full new file text>"}`) — not merely the bare English
  words scattered through prose, which the two original checks already accept.
- **`G-CODEba`** (description): a third assertion, `baHasLiteralExampleObject(desc)`.
- **`G-CODEbb`** (errors): a third subtest, `wrong_key_name_names_the_op_key_itself` — drives the exact
  shape the hand measured (`ops: [{"type": "modify", "path": "existing.txt", "data": "x"}]`, no `"op"`
  key at all) and requires the resulting error to both contain the literal substring `"op"` and carry
  the same worked example.

## Verification — RED against the current, unchanged build

```
$ CGO_ENABLED=1 go test -tags gate -count=1 -run 'TestGCodeba_EditToolDescriptionNamesThePerOpContract|TestGCodebb_EditErrorsRestateTheContractAlone' -v ./gates/code/...
--- FAIL: TestGCodeba_EditToolDescriptionNamesThePerOpContract (0.00s)
    ... Got description: "apply create/modify/delete operations to the mirror; each create/modify
        op's \"data\" key must carry the file's complete new content (not a diff/patch fragment)"
--- FAIL: TestGCodebb_EditErrorsRestateTheContractAlone (0.00s)
    --- PASS: unknown_op_names_all_valid_ops
    --- PASS: missing_data_key_names_the_content_rule
    --- FAIL: wrong_key_name_names_the_op_key_itself
    ... Got error: "codeagent: edit(\"existing.txt\"): codeagent: edit: unknown op \"\", valid ops
        are \"create\", \"modify\", \"delete\""
FAIL
```

Confirms the widening is additive and exactly reproduces the second-measurement defect: the two
original subtests still PASS against b73's build (the values + data-rule text is genuinely there);
only the new, narrower checks go RED.

```
$ CGO_ENABLED=1 go test -tags gate -count=1 ./gates/code/...
FAIL — only the two widened assertions above fail; no other test in the package regressed.
$ gofmt -l gates/code/g_code_ba_bb_test.go   → (clean)
$ CGO_ENABLED=1 go vet -tags gate ./gates/code/...   → (clean)
$ CGO_ENABLED=1 go build ./...   → (clean)
```

Required post-commit checks (this round, before committing):

```
$ sh scripts/citations.sh --check   → CENSUS: cited=453 resolving=448 declared=0 violations=0
$ sh scripts/lineage.sh --check     → LINEAGE: files=453 json-bindings=9 violations=0
$ CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   → ok
```

No mutants written this round — D-22's fix does not exist yet; same precedent as r76 (mutants come
in the acceptance round, once the builder's rebuild goes green against both gates as now widened).

## Disposition

**D-22 is NOT accepted.** `24CODE-P56` stays OPEN. Per the ADDENDUM's reviewer order, next steps are:
builder rebuilds `services/codeagent/tools.go`'s `"edit"` description and `editHandler`'s error paths
to speak the literal key `"op"` (plus a worked example) in both places, reviewer re-verifies
`G-CODEba`/`G-CODEbb` GREEN and writes the mutant pass, then the live one-task re-run of `G-CODEaz`
(Property 3, unchanged). Only after that does `24CODE-P55` (the resident-model boot-wait fix) become
this tree's next unworked HIGH, per the standing order (P54 → P56 → P55).

## `--verify-applies gates/code` (standing tree rule, §0)

Run after committing the gate widening above: two rotted mutants reported —
`g-codeax-absent-data-key-silently-applied` and `g-codeax-unknown-op-silently-applied` — both
anchored against the exact error strings b73 (`717d0d22a`) rewrote while fixing D-22 (the
missing-data-key message now names the content rule; the unknown-op message now lists the three
valid values). Re-anchored each to the current exact string, same mutation intent, verified
individually in the foreground after committing the fix (self-mutation guard fired once, correctly,
before the commit — restored cleanly, no stray edit to product code):

```
$ sh scripts/mutants.sh --apply gates/code/mutants/g-codeax-absent-data-key-silently-applied.sh
  RED (gate ^TestGCodeax_MissingDataKeyIsRefusedNeverSilentlyEmptied$; GREEN before)
$ sh scripts/mutants.sh --apply gates/code/mutants/g-codeax-unknown-op-silently-applied.sh
  RED (gate .../^unknown_op_still_refused_data_irrelevant$; GREEN before)
$ sh scripts/mutants.sh --verify-applies gates/code
  all 82 recorded mutant(s) in gates/code still apply
```

## Builder credit

Nothing to credit or fault this round — b73 built the property as r76 actually stated it, correctly.
The gap was in how narrowly round r76 stated "names the contract," not in the build.

## Errors named

Round r76's own authoring of `G-CODEba`/`G-CODEbb` is the thing that under-stated the property — it
treated "names the op values in prose" as equivalent to "a model can recover the key name," which the
operator's hand's own live re-probe shows is false. Recorded here rather than silently re-scoped.
