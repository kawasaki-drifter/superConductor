# REPORT-CODE-b74

## Scope

D-22 / `24CODE-P56` (HIGH), third measurement. Greened the reviewer's round-r77 widened gates
`G-CODEba` / `G-CODEbb` in `gates/code/g_code_ba_bb_test.go` without touching anything under `gates/`.

## What changed — `services/codeagent/tools.go`

### 1. The `"edit"` tool's top-level description (`RegisterTools`, around line 107)

Before (b73, `717d0d22a`):
```
apply create/modify/delete operations to the mirror; each create/modify op's "data" key must carry
the file's complete new content (not a diff/patch fragment)
```

After (this round):
```
apply create/modify/delete operations to the mirror; each op is an object with the exact keys "op",
"path", "data" -- op is one of "create", "modify", "delete"; each create/modify op's "data" key must
carry the file's complete new content (not a diff/patch fragment). Worked example: {"op": "modify",
"path": "calc.py", "data": "<full new file text>"}
```

Kept the existing op-values and data-content-rule prose unchanged (the gate still checks for it) and
added a literal worked example object with the quoted keys `"op"`, `"path"`, `"data"` in that order,
satisfying `baHasLiteralExampleObject`.

### 2. `editHandler`'s unknown-op fallback (around line 260 onward)

Changed the loop to `for i, op := range a.Ops` so the raw per-op JSON (`raw.Ops[i]`, the same
`rawEditArgs` map already used for the `"data"`-presence check) can be probed for the `"op"` key's
presence, mirroring the D-19/`D-C10`/`24CODE-P48` technique used for `"data"`.

Before, both a genuinely-unknown op value (e.g. `"replace"`) and a wrong-key-name op object (e.g.
`{"type": "modify", ...}`, which unmarshals `EditOp.Op` to `""`) fell into the same branch:
```go
effectErr = fmt.Errorf("codeagent: edit: unknown op %q, valid ops are \"create\", \"modify\", \"delete\"", op.Op)
```

After, the branch first checks whether `raw.Ops[i]["op"]` exists at all:

- **`"op"` key absent entirely** (wrong-key-name case):
  ```
  codeagent: edit: op object has no "op" key at all -- the key must be literally named "op" (not
  e.g. "type"), with a value of "create", "modify", or "delete". Worked example: {"op": "modify",
  "path": "existing.txt", "data": "<full new file text>"}
  ```
  (the `%q` path substitution uses the op's own `Path` value, so the example is concrete to the call)

- **`"op"` key present but holds an unrecognized value** (e.g. `"replace"`) — unchanged:
  ```
  codeagent: edit: unknown op "replace", valid ops are "create", "modify", "delete"
  ```

This keeps the already-passing genuinely-unknown-value behavior intact while giving the wrong-key-name
case an error that (a) contains the literal substring `"op"` stating the key itself is missing, and
(b) carries the full worked example object with keys in order `"op"`, `"path"`, `"data"`.

## Test output — both gates green

```
$ CGO_ENABLED=1 go test -tags gate -count=1 -run 'TestGCodeba_EditToolDescriptionNamesThePerOpContract|TestGCodebb_EditErrorsRestateTheContractAlone' -v ./gates/code/...
=== RUN   TestGCodeba_EditToolDescriptionNamesThePerOpContract
--- PASS: TestGCodeba_EditToolDescriptionNamesThePerOpContract (0.00s)
=== RUN   TestGCodebb_EditErrorsRestateTheContractAlone
=== RUN   TestGCodebb_EditErrorsRestateTheContractAlone/unknown_op_names_all_valid_ops
=== RUN   TestGCodebb_EditErrorsRestateTheContractAlone/missing_data_key_names_the_content_rule
=== RUN   TestGCodebb_EditErrorsRestateTheContractAlone/wrong_key_name_names_the_op_key_itself
--- PASS: TestGCodebb_EditErrorsRestateTheContractAlone (0.00s)
    --- PASS: TestGCodebb_EditErrorsRestateTheContractAlone/unknown_op_names_all_valid_ops (0.00s)
    --- PASS: TestGCodebb_EditErrorsRestateTheContractAlone/missing_data_key_names_the_content_rule (0.00s)
    --- PASS: TestGCodebb_EditErrorsRestateTheContractAlone/wrong_key_name_names_the_op_key_itself (0.00s)
PASS
ok  	superconductor/gates/code	0.322s
```

Full `gates/code` package, no regressions:
```
$ CGO_ENABLED=1 go test -tags gate -count=1 ./gates/code/...
ok  	superconductor/gates/code	5.333s
```

`CGO_ENABLED=1 go build ./...` — clean, no output.

## Required post-commit integrity checks

```
$ sh scripts/citations.sh --check
CENSUS: cited=453 resolving=448 declared=0 violations=0

$ sh scripts/lineage.sh --check
LINEAGE: files=453 json-bindings=9 violations=0

$ CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/
ok  	superconductor/gates/D0	5.609s
```

All three pass.

## Commit

`546f1b872` — `BUILDER b74 (surface/code): D-22 rebuild -- edit tool speaks the literal "op" key
(24CODE-P56 third measurement)`. Only `services/codeagent/tools.go` staged (by name). Pre-commit
hooks ran clean (tripwire + lineage gated on commit per the ADDENDUM).

## HOLES

- I did not run `sh scripts/mutants.sh --verify-applies gates/code` — the ADDENDUM reserves the
  mutant-sweep verification (and writing/repairing mutants) to the reviewer lane in this tree; my
  task scope was explicitly build-and-gate-test only, with mutants.sh "the reviewer's job next
  round." Flagging so the reviewer knows no mutant-side verification has been attempted by this
  builder pass.
- The worked example's `path` field in the wrong-key-name error uses the actual `op.Path` the model
  sent (via `%q`), not a fixed literal like `"calc.py"`. This still satisfies `baHasLiteralExampleObject`
  (which only requires the three keys in order, not fixed values) and arguably helps the model more
  (a concrete path it just used, not an unrelated example filename) — but it means the error's example
  `path` value will literally be empty string (`""`) if the model sent an op with an empty/absent path
  too. I judged this acceptable since the gate does not require a particular `path` value and an empty
  path round-tripped back is still informative (it shows the model what key goes where), but flagging
  it as a judgment call the reviewer may want to review.
- I did not re-run `G-CODEaz` (Property 3, the live one-task acceptance against resident `gpt-oss:20b`)
  — the review (`REVIEW-CODE-r77.md`) names that as the reviewer's acceptance step after this rebuild
  goes green, not a builder-phase task, and running a LIVE model gate outside of a unit's own
  acceptance step is against the tree's "never in a sweep or a retry loop" discipline (ADDENDUM §0).
- No other pre-existing `gates/code` failures observed during the full-package run — the package was
  fully green (`ok`) before and after this change, so there is nothing unrelated to note.
