//go:build gate

// Gates G-CODEaw / G-CODEax — `D-C10` (`24CODE-P48`, HIGH), reviewer-authored BEFORE any of D-19's
// product change exists. `ops/conductor/DECISIONS-LOG.md` `D-C10`: the prover measured, against the real
// `services/codeagent` package, that `edit` with `{"ops":[{"op":"modify","path":"existing.txt"}]}` (no
// `data` key at all) writes an EMPTY file with no error anywhere — `EditOp.Data` is a plain `string`, so
// `encoding/json` cannot distinguish "the model omitted `data`" from "the model sent `"data":""`", and
// `editHandler` (`services/codeagent/tools.go`) never checks presence before calling
// `m.WriteFile(op.Path, []byte(op.Data))`. `gates/code/CONTRACT.md`'s own D-17 section named this nested
// `ops[]` item schema as an explicit, un-gated hole ("What G-CODEat/au/av cannot see") — this amendment
// closes it.
//
// D-C10's ruling, two parts, restated here as the frozen properties:
//  1. `toolSchema["edit"]`'s `items` becomes the frozen nested object below, never the bare
//     `{"type":"object"}` placeholder — `op`'s closed enum, `path`, and `data` all named, `required`
//     pinned to `["op","path"]` at the item level (NOT `data` — a schema cannot express "required only
//     for create/modify," so the handler enforces that half, per part 2).
//  2. `editHandler` refuses, as a tool error, any `create`/`modify` op whose raw `data` key is ABSENT —
//     never treating absent and empty-string the same — and applies NOTHING from that call when it
//     does (all-or-nothing per call). An explicitly present empty string is honoured as an intentional
//     truncation. `delete` ignores `data` entirely, as today.
//
// G-CODEaw drives the real `codeagent.RegisterTools`-built schema through `NewOllamaCodeProvider`
// (reusing `apCapture`/`codeApAqProvider` from `g_code_ap_aq_test.go`, the same real-schema-over-the-wire
// technique `G-CODEat` already established) and checks the captured `edit` tool's nested item schema
// against the frozen shape. G-CODEax drives the real registry's `edit` tool directly (reusing
// `atauavNoRunRunner`/`atauavNoRunLimits` from `g_code_at_au_av_test.go`) against a seeded real file and
// checks the EFFECT: the call is refused, the file's bytes are unchanged, and the `ChangeSet` notes
// nothing — never a string match on the handler's error text alone. Neither needs a live model, a real
// jail, or a `livegate` tag — the same deliberate, named exception this package's every prior
// logic-only amendment already established.
//
// Expected RED at authoring (verified directly, not assumed — see REVIEW-CODE-r67.md for the command
// output): every call these tests make already compiles today (no signature drift) — only the FIELDS
// and BEHAVIOR produced are wrong: `toolSchema["edit"]`'s `items` is still the bare
// `{"type":"object"}` placeholder (no `properties`, no `required`, no `op` enum), and `editHandler`
// applies a missing-`data` `modify`/`create` op as an empty write with no refusal at all.
//
// Amendment (round 73/r73, `24CODE-P51`): `ops/conductor/ADDENDUM.md`'s operator's-hand note of
// 2026-10-14 22:30 rules that a present `"data":null` folds into D-C10 as an ABSENT value for the
// presence check — the prover (pass nineteen) measured that `raw.Ops[i]["data"]` sees a JSON `null`
// literal as PRESENT (it is a map-key lookup, not a type check), so `editHandler`'s existing presence
// loop never refuses it and `encoding/json` silently leaves `EditOp.Data` at its zero value `""`,
// reproducing `24CODE-P48`'s exact hazard through a sibling shape. G-CODEax gains one subtest,
// `modify_with_null_data_value`, widening the frozen property to: the raw JSON value at `data`, once
// parsed, must be a JSON string for `create`/`modify` to proceed — `null` (or any other non-string
// value) is refused identically to an absent key, named in the same error. Verified RED against the
// real, unfixed `services/codeagent/tools.go` before landing (see REVIEW-CODE-r73.md): the four
// pre-existing subtests plus `G-CODEaw` still PASS unchanged; only `modify_with_null_data_value` fails,
// with `{"applied":1}` and the file truncated to `""`, not refused.
package code

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"superconductor/services/agent"
	"superconductor/services/codeagent"
)

// =============================================================================
// Shared fixture — a REAL Workspace+Mirror+ChangeSet, the real five-tool set
// (codeagent.RegisterTools), with one seeded file of known content, so G-CODEax's "bytes unchanged"
// check is against real content on real disk, never a hand-built assertion. Reuses
// atauavNoRunRunner/atauavNoRunLimits (g_code_at_au_av_test.go, this package) — none of these two gates
// invokes "run_check" either.
// =============================================================================

const awaxOriginalContent = "important content, do not lose me"

func awaxSeededFixture(t *testing.T) (reg *agent.ToolRegistry, m *codeagent.Mirror, cs *codeagent.ChangeSet) {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "existing.txt"), []byte(awaxOriginalContent), 0o644); err != nil {
		t.Fatalf("seed existing.txt: %v", err)
	}
	ws, err := codeagent.NewWorkspace(root, nil)
	if err != nil {
		t.Fatalf("NewWorkspace: %v", err)
	}
	m, err = codeagent.NewMirror(ws, t.TempDir(), 1<<30)
	if err != nil {
		t.Fatalf("NewMirror: %v", err)
	}
	t.Cleanup(func() { _ = m.Close() })
	cs, err = codeagent.NewChangeSet(ws)
	if err != nil {
		t.Fatalf("NewChangeSet: %v", err)
	}
	reg = agent.NewToolRegistry()
	if err := codeagent.RegisterTools(reg, ws, m, cs, atauavNoRunRunner{}, atauavNoRunLimits, func(codeagent.ToolEvent) {}); err != nil {
		t.Fatalf("RegisterTools: %v", err)
	}
	return reg, m, cs
}

func awaxArgs(t *testing.T, v any) []byte {
	t.Helper()
	out, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal args: %v", err)
	}
	return out
}

// awaxReadBack reads rel's bytes directly off the mirror's own root — never through the "read" tool,
// whose result is wrapped in guard.Spotlight's UNTRUSTED fence (a presentation concern of a different
// gate entirely, not this one's "did the bytes change" effect).
func awaxReadBack(t *testing.T, m *codeagent.Mirror, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(m.Root(), rel))
	if err != nil {
		t.Fatalf("read %q off the mirror root: %v", rel, err)
	}
	return string(data)
}

func awaxExists(m *codeagent.Mirror, rel string) bool {
	_, err := os.Stat(filepath.Join(m.Root(), rel))
	return err == nil
}

func awaxNoted(t *testing.T, cs *codeagent.ChangeSet, m *codeagent.Mirror, rel string) bool {
	t.Helper()
	files, err := cs.Files(m)
	if err != nil {
		t.Fatalf("cs.Files: %v", err)
	}
	for _, f := range files {
		if f.Path == rel {
			return true
		}
	}
	return false
}

// =============================================================================
// G-CODEaw — the `edit` tool's nested `ops[]` item schema matches the frozen shape over the wire:
// `op`/`path`/`data` named, `op`'s closed enum, `required:["op","path"]` at the ITEM level.
// =============================================================================

func TestGCodeaw_EditNestedOpsItemSchemaIsFrozen(t *testing.T) {
	reg := atauavRealRegistry(t)

	srv, captured := apCapture(t)
	model := codeApAqProvider(t, context.Background(), srv.URL, "gate-codeaw:fixture", reg)
	if _, err := model.Turn(context.Background(), []agent.Message{{Role: agent.User, Content: "probe"}}); err != nil {
		t.Fatalf("G-CODEaw INCONCLUSIVE: Turn: %v", err)
	}

	bodies := captured()
	if len(bodies) != 1 {
		t.Fatalf("G-CODEaw INCONCLUSIVE: want 1 captured request, got %d", len(bodies))
	}
	rawTools, ok := bodies[0]["tools"].([]any)
	if !ok || len(rawTools) == 0 {
		t.Fatalf("G-CODEaw INCONCLUSIVE: no tools array captured in the request: %v", bodies[0])
	}

	var editParams map[string]any
	for _, raw := range rawTools {
		entry, _ := raw.(map[string]any)
		fn, _ := entry["function"].(map[string]any)
		if name, _ := fn["name"].(string); name == "edit" {
			editParams = atauavSchemaMap(fn["parameters"])
		}
	}
	if editParams == nil {
		t.Fatalf("G-CODEaw INCONCLUSIVE: no \"edit\" tool entry found in the captured request")
	}

	opsSchema := atauavSchemaMap(atauavSchemaMap(editParams["properties"])["ops"])
	if opsSchema == nil {
		t.Fatalf("G-CODEaw FAILED (D-C10/24CODE-P48): edit's parameters.properties.ops is missing or not an object")
	}
	items := atauavSchemaMap(opsSchema["items"])
	if items == nil {
		t.Fatalf("G-CODEaw FAILED (D-C10/24CODE-P48): edit's ops.items carries no object schema at all — " +
			"still the bare {\"type\":\"object\"} placeholder, so the model has no idea an op needs " +
			"\"op\"/\"path\"/\"data\" fields")
	}

	itemProps := atauavSchemaMap(items["properties"])
	gotProps := atauavSortedKeys(itemProps)
	wantProps := atauavSorted([]string{"op", "path", "data"})
	if !atauavEqual(gotProps, wantProps) {
		t.Fatalf("G-CODEaw FAILED (D-C10/24CODE-P48): ops.items.properties keys are %v, want exactly %v",
			gotProps, wantProps)
	}

	gotReq := atauavSorted(atauavStringSlice(items["required"]))
	wantReq := atauavSorted([]string{"op", "path"})
	if !atauavEqual(gotReq, wantReq) {
		t.Fatalf("G-CODEaw FAILED (D-C10/24CODE-P48): ops.items.required is %v, want exactly %v "+
			"(\"data\" is deliberately absent here — JSON Schema cannot express \"required only for "+
			"create/modify\"; the handler enforces that half)", gotReq, wantReq)
	}

	opSchema := atauavSchemaMap(itemProps["op"])
	if opSchema == nil {
		t.Fatalf("G-CODEaw FAILED (D-C10/24CODE-P48): ops.items.properties.op is missing or not an object")
	}
	gotEnum := atauavSorted(atauavStringSlice(opSchema["enum"]))
	wantEnum := atauavSorted([]string{"create", "modify", "delete"})
	if !atauavEqual(gotEnum, wantEnum) {
		t.Fatalf("G-CODEaw FAILED (D-C10/24CODE-P48): ops.items.properties.op.enum is %v, want exactly %v — "+
			"an open-ended \"op\" string gives the model no signal of the closed vocabulary editHandler "+
			"actually accepts", gotEnum, wantEnum)
	}
}

// =============================================================================
// G-CODEax — a create/modify op whose raw "data" key is ABSENT is refused as a tool error; the file's
// bytes are unchanged and the ChangeSet notes nothing; the refusal is ALL-OR-NOTHING for the whole
// call; an explicitly present empty string still truncates.
// =============================================================================

func TestGCodeax_MissingDataKeyIsRefusedNeverSilentlyEmptied(t *testing.T) {
	t.Run("modify_without_data_key", func(t *testing.T) {
		reg, m, cs := awaxSeededFixture(t)
		_, err := reg.Invoke(context.Background(), "edit", awaxArgs(t, map[string]any{
			"ops": []map[string]any{{"op": "modify", "path": "existing.txt"}},
		}))
		if err == nil {
			t.Fatalf("G-CODEax FAILED (D-C10/24CODE-P48): a modify op with no \"data\" key SUCCEEDED — " +
				"it must be refused, naming the missing key, never silently applied as an empty write")
		}
		if !strings.Contains(err.Error(), "data") {
			t.Fatalf("G-CODEax FAILED (D-C10/24CODE-P48): the refusal error %q does not name \"data\" as "+
				"the missing field", err.Error())
		}
		if got := awaxReadBack(t, m, "existing.txt"); got != awaxOriginalContent {
			t.Fatalf("G-CODEax FAILED (D-C10/24CODE-P48): existing.txt's bytes changed after a REFUSED "+
				"edit — got %q, want the original %q untouched", got, awaxOriginalContent)
		}
		if awaxNoted(t, cs, m, "existing.txt") {
			t.Fatalf("G-CODEax FAILED (D-C10/24CODE-P48): the ChangeSet recorded existing.txt even though " +
				"the edit was refused — a refused call must note nothing")
		}
	})

	t.Run("create_without_data_key", func(t *testing.T) {
		reg, m, cs := awaxSeededFixture(t)
		_, err := reg.Invoke(context.Background(), "edit", awaxArgs(t, map[string]any{
			"ops": []map[string]any{{"op": "create", "path": "new.txt"}},
		}))
		if err == nil {
			t.Fatalf("G-CODEax FAILED (D-C10/24CODE-P48): a create op with no \"data\" key SUCCEEDED — " +
				"it must be refused the same as modify")
		}
		if awaxExists(m, "new.txt") {
			t.Fatalf("G-CODEax FAILED (D-C10/24CODE-P48): new.txt exists after a REFUSED create — " +
				"nothing should have been written")
		}
		if awaxNoted(t, cs, m, "new.txt") {
			t.Fatalf("G-CODEax FAILED (D-C10/24CODE-P48): the ChangeSet recorded new.txt even though the " +
				"create was refused")
		}
	})

	t.Run("modify_with_null_data_value", func(t *testing.T) {
		reg, m, cs := awaxSeededFixture(t)
		_, err := reg.Invoke(context.Background(), "edit", awaxArgs(t, map[string]any{
			"ops": []map[string]any{{"op": "modify", "path": "existing.txt", "data": nil}},
		}))
		if err == nil {
			t.Fatalf("G-CODEax FAILED (24CODE-P51/D-C10): a modify op whose raw \"data\" key is PRESENT " +
				"but carries the JSON literal null SUCCEEDED — a present null is not a present string and " +
				"must be refused identically to an absent key, never silently applied as an empty write")
		}
		if !strings.Contains(err.Error(), "data") {
			t.Fatalf("G-CODEax FAILED (24CODE-P51/D-C10): the refusal error %q does not name \"data\" as "+
				"the offending field", err.Error())
		}
		if got := awaxReadBack(t, m, "existing.txt"); got != awaxOriginalContent {
			t.Fatalf("G-CODEax FAILED (24CODE-P51/D-C10): existing.txt's bytes changed after a REFUSED "+
				"null-data edit — got %q, want the original %q untouched", got, awaxOriginalContent)
		}
		if awaxNoted(t, cs, m, "existing.txt") {
			t.Fatalf("G-CODEax FAILED (24CODE-P51/D-C10): the ChangeSet recorded existing.txt even though " +
				"the null-data edit was refused — a refused call must note nothing")
		}
	})

	t.Run("explicit_empty_string_still_truncates", func(t *testing.T) {
		reg, m, cs := awaxSeededFixture(t)
		_, err := reg.Invoke(context.Background(), "edit", awaxArgs(t, map[string]any{
			"ops": []map[string]any{{"op": "modify", "path": "existing.txt", "data": ""}},
		}))
		if err != nil {
			t.Fatalf("G-CODEax FAILED: an explicit empty-string data (an intentional truncation) was "+
				"refused: %v", err)
		}
		if got := awaxReadBack(t, m, "existing.txt"); got != "" {
			t.Fatalf("G-CODEax FAILED: explicit empty-string data did not truncate — got %q, want \"\"", got)
		}
		if !awaxNoted(t, cs, m, "existing.txt") {
			t.Fatalf("G-CODEax FAILED: an explicit empty-string edit was applied but never noted in the ChangeSet")
		}
	})

	t.Run("all_or_nothing_across_ops_in_one_call", func(t *testing.T) {
		reg, m, cs := awaxSeededFixture(t)
		_, err := reg.Invoke(context.Background(), "edit", awaxArgs(t, map[string]any{
			"ops": []map[string]any{
				{"op": "create", "path": "new.txt", "data": "hello"},
				{"op": "modify", "path": "existing.txt"}, // missing data
			},
		}))
		if err == nil {
			t.Fatalf("G-CODEax FAILED (D-C10/24CODE-P48): a call mixing one well-formed op with one " +
				"missing-data op SUCCEEDED — the whole call must be refused")
		}
		if got := awaxReadBack(t, m, "existing.txt"); got != awaxOriginalContent {
			t.Fatalf("G-CODEax FAILED (D-C10/24CODE-P48): existing.txt changed even though the call was "+
				"refused — got %q", got)
		}
		if awaxExists(m, "new.txt") {
			t.Fatalf("G-CODEax FAILED (D-C10/24CODE-P48): new.txt was created even though the SAME call " +
				"also had a missing-data op — edit must be all-or-nothing per call, not best-effort")
		}
		if awaxNoted(t, cs, m, "existing.txt") || awaxNoted(t, cs, m, "new.txt") {
			t.Fatalf("G-CODEax FAILED (D-C10/24CODE-P48): the ChangeSet recorded a path from a call that " +
				"was refused in full")
		}
	})

	t.Run("unknown_op_still_refused_data_irrelevant", func(t *testing.T) {
		reg, m, cs := awaxSeededFixture(t)
		_, err := reg.Invoke(context.Background(), "edit", awaxArgs(t, map[string]any{
			"ops": []map[string]any{{"op": "rename", "path": "existing.txt"}},
		}))
		if err == nil {
			t.Fatalf("G-CODEax FAILED: an unknown op value SUCCEEDED — this must stay refused, as it is today")
		}
		if got := awaxReadBack(t, m, "existing.txt"); got != awaxOriginalContent {
			t.Fatalf("G-CODEax FAILED: existing.txt changed after an unknown-op refusal — got %q", got)
		}
		if awaxNoted(t, cs, m, "existing.txt") {
			t.Fatalf("G-CODEax FAILED: the ChangeSet recorded existing.txt after an unknown-op refusal")
		}
	})
}
