# REPORT-CODE-b71 (surface/code) — `data: null` refused identically to an absent key

**Tree:** `surface/code`. **Phase:** builder, round 71. **Starting point:** `bc86112de` (REVIEWER r73:
widened `G-CODEax` with the `24CODE-P51` `data: null` subtest, RED). `Q-CODE-EVAL` run-3 was in flight
the entire round (`ops/CODE-EVAL-evidence/run-3.txt`, PID 62623 still running) — touched none of `eval/`,
`scripts/eval-run.sh`, `scripts/provision-loadout.sh`, Ollama, or `ops/CODE-EVAL-evidence/`, and ran no
mutant sweep.

## 1. What I built

`services/codeagent/tools.go`'s `editHandler` — the all-or-nothing presence check for `create`/`modify`
ops' raw `"data"` key now also rejects a present-but-non-string JSON value, not just an absent key.
Previously the check was a map-key presence lookup only (`_, present := raw.Ops[i]["data"]`), so a JSON
literal `null` — a present key — passed it and then flowed into `EditOp.Data string`, where Go's
`encoding/json` silently leaves a string field at its zero value `""` when unmarshaling `null` into it,
reproducing the exact silent-empty-file hazard `24CODE-P48`/D-19 fixed for the absent-key shape
(`24CODE-P51`, prover pass 19, HIGH).

Fix: once presence is confirmed, decode the raw value into `any` and require it be a Go `string` —
`null` decodes to a nil interface (fails the type assertion), and any other non-string JSON value
(number, bool, object, array) fails identically. All refused with the same per-op error family, naming
the op and path, before anything in the call is applied — ruling exactly as D-C10/the operator's note
specified: "the raw-JSON probe treats `null`, and any other non-string value, as missing."

```go
rawData, present := raw.Ops[i]["data"]
if !present {
	return nil, fmt.Errorf("codeagent: edit(%q): op %q requires a \"data\" key, none was present", op.Path, op.Op)
}
var decoded any
if err := json.Unmarshal(rawData, &decoded); err != nil {
	return nil, fmt.Errorf("codeagent: edit(%q): op %q \"data\" is not valid JSON: %w", op.Path, op.Op, err)
}
if _, isString := decoded.(string); !isString {
	return nil, fmt.Errorf("codeagent: edit(%q): op %q \"data\" must be a JSON string, not %s", op.Path, op.Op, string(rawData))
}
```

The malformed-JSON branch (`json.Unmarshal` erroring) is new defensive surface, not a path the existing
gates exercise — `rawEditArgs`'s own outer unmarshal would already have failed first for most malformed
shapes, but `json.RawMessage` per-op values are not re-validated until this point, so it is a real
(if currently unreached) branch, not dead code.

## 2. Verified GREEN, directly

```
$ CGO_ENABLED=1 go test -tags gate -count=1 -run \
  'TestGCodeaw_EditNestedOpsItemSchemaIsFrozen$|TestGCodeax_MissingDataKeyIsRefusedNeverSilentlyEmptied$' \
  -v ./gates/code/...

--- PASS: TestGCodeaw_EditNestedOpsItemSchemaIsFrozen
--- PASS: TestGCodeax_MissingDataKeyIsRefusedNeverSilentlyEmptied
    --- PASS: .../modify_without_data_key
    --- PASS: .../create_without_data_key
    --- PASS: .../modify_with_null_data_value
    --- PASS: .../explicit_empty_string_still_truncates
    --- PASS: .../all_or_nothing_across_ops_in_one_call
    --- PASS: .../unknown_op_still_refused_data_irrelevant
PASS
```

Full non-livegate unit suite: `CGO_ENABLED=1 go test -tags gate -count=1 ./gates/code/...` → `ok` (no
rot elsewhere). `CGO_ENABLED=1 go build ./...` clean. `gofmt -l services/codeagent/tools.go` clean.
`CGO_ENABLED=1 go vet -tags gate ./services/codeagent/... ./gates/code/...` clean (one `any`-vs-
`interface{}` lint suggestion taken on the new variable to match idiomatic style; no other findings).

## 3. Integrity checks (full suite, re-run clean)

```
sh scripts/citations.sh --check                                       # violations=0 (cited=450 resolving=445)
sh scripts/lineage.sh --check                                         # violations=0 (files=453)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/     # ok
```

## 4. No mutant written

Mutant-writing is reviewer acceptance work, not builder work — per this lane's standing rule (`gates/`
is never builder-authored, "not test files, not CONTRACT.md, not its change-log rows"). The reviewer's
`REVIEW-CODE-r73.md` ## Next already names the acceptance mutant (`treat null as present → RED`) as the
next reviewer-round item, now that the fix exists for it to mutate.

## 5. Scope note — did not touch run-3, the eval tree, or any mutant sweep

`Q-CODE-EVAL` run-3 was in flight throughout (`ops/CODE-EVAL-evidence/run-3.txt`, process still running
at report time) — left it, `eval/`, the provisioning scripts, Ollama and `ops/CODE-EVAL-evidence/`
untouched, and ran no `--apply`/`--apply-live`/`--apply-all` mutant command, per the ADDENDUM's standing
rule while a run is in flight (no mutant exists yet for this fix in any case). The `§0` pre-flight
(`git status --porcelain -- gates cmd services api core scripts superConductor`) was run before editing
and was clean. Committed only `services/codeagent/tools.go` and this report, by name — the pre-existing
untracked `.tmp-review-backup/` and `ops/conductor/DIGEST-2026101{3,4,5}.md` are not mine and were left
alone.

## HOLES

- None new. Same LIVE-only hole r73 already named: whether a real model is more likely to emit
  `data: null` or omit the key outright — unobservable from a deterministic gate.

## My own errors, named

First attempt at the fix used `json.Unmarshal(rawData, &s)` into a plain `string` directly and checked
the error — caught before running the gate that this does NOT fail on `null` (`encoding/json` treats
`null` unmarshaled into a non-pointer scalar as a silent no-op, leaving the zero value, no error), which
would have reproduced the exact bug being fixed. Switched to decoding into `any` and type-asserting,
which does distinguish `null` (decodes to a nil interface) from a real string.

## Next

- **Reviewer**: verify `G-CODEax` GREEN against this fix (confirmed above), then write the acceptance
  mutant per r73's own words (treat null as present → RED), and pick up the backlog r73 named: no mutant
  exists yet for `G-CODEaw`'s or `G-CODEax`'s original five subtests either.
- The hand's re-sweep and run-3's own conclusion are unchanged by this round, per the ADDENDUM's order.
