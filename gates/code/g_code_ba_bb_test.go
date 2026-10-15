//go:build gate

// Gates G-CODEba / G-CODEbb — D-22 (`24CODE-P56`, HIGH), reviewer-authored BEFORE any of D-22's
// product change exists. `OPEN-FINDINGS.md` `24CODE-P56` (operator's hand, `f5f086afc`, 2026-10-15
// 05:08): a hand-booted re-probe of `24CODE-P54`'s fix (D-21, `a581b7ff7`) confirmed the tool_calls/
// tool_call_id pairing is right — the model reads both files, diagnoses the real bug, then tries to
// edit — but cannot discover the `edit` tool's per-op contract. Ollama's harmony tool-rendering
// carries the JSON-schema's nested `items` object (D-19's own enum/required) to the wire, but NOT to
// the model's own reasoning — the model's own words, quoted in the finding: `'edit = (_: { ops: any[]
// }) => any'`. The ONE channel that does reach the model is the tool's TOP-LEVEL `function.description`
// string (`services/inference/ollama_code.go:124`, `tool.Description()` — today, for `edit`,
// literally `"apply create/modify/delete operations to the mirror"`, `services/codeagent/tools.go`'s
// `RegisterTools`). The model, blind to the per-op contract, guesses an RFC-6902 JSON-Patch shape
// (`op:"replace"`, key `"value"`), is told `unknown op "replace"` (which names none of the three real
// values) and then `requires a "data" key` (which names the missing key but not what it should
// contain), and spends its remaining step budget searching the workspace for the contract instead of
// retrying — never landing the edit, within `codeMaxSteps=8`.
//
// The hand's own fix shape (`24CODE-P56`'s row): "the per-op contract must reach the model through the
// channel that IS rendered — the tool's top-level `description` text... and `editHandler`'s error
// replies must carry that same full shape so one error is enough to self-correct." This amendment
// freezes that as two OBSERVABLE EFFECTS, neither touching D-19's already-frozen JSON-schema shape
// (`G-CODEaw`) or its already-frozen presence check (`G-CODEax`) — this is additive, a second,
// redundant channel for the SAME contract, not a replacement for the first.
//
// Property 1 (G-CODEba) — the WIRE-RENDERED description. The real `/v1/code/task` request's `tools[]`
// entry for `"edit"` must carry, in `function.description` (the string `tool.Description()` returns,
// NOT `function.parameters`'s nested schema — `G-CODEaw` already owns that), text that names all three
// valid `op` values (`create`, `modify`, `delete`) and states that `data` carries the operation's full
// content and is required for `create`/`modify`. Observed over the real wire via the same
// `apCapture`/`codeApAqProvider` technique `G-CODEaw` already established (reusing `atauavRealRegistry`
// unchanged) — a deterministic, no-live-model gate, same as G-CODEaw/G-CODEax.
//
// Property 2 (G-CODEbb) — SELF-CORRECTING ERROR REPLIES. `editHandler`'s two error paths that fire on a
// malformed `op`/`data` must, BY THEMSELVES, restate the same contract, so a single round trip is
// enough for the model to recover without ever needing to search for documentation that isn't there:
//   - an unknown `op` value's error must name all three valid values;
//   - a `create`/`modify` op's missing-`data`-key error must name both the key `data` AND that it must
//     carry the operation's full new content (not merely "requires a data key", today's text, which
//     tells the model WHICH key is missing but not WHAT it should contain).
//
// Driven directly against the real registry (`awaxSeededFixture`, `g_code_aw_ax_test.go`, this same
// package) — the handler's own returned error, never a wire round trip; no live model needed.
//
// Property 3 (the live acceptance, NOT a new gate) — `G-CODEaz` (`g_code_az_test.go`, D-21) is this
// amendment's own live acceptance measure, reused unchanged: its task ("add a trailing `!` if missing")
// requires exactly one `modify` op with the file's full new content, so once Properties 1/2 land,
// `G-CODEaz` reaching `"finished":true` against the resident `gpt-oss:20b` is the end-to-end witness
// that the contract actually reached the model. No second live gate authored for this amendment.
//
// Expected RED at authoring, verified directly (not assumed — see REVIEW-CODE-r76.md for the command
// output): neither test introduces a new Go symbol only this package can resolve (`atauavRealRegistry`,
// `apCapture`, `codeApAqProvider`, `awaxSeededFixture`, `awaxArgs` all already exist, used unchanged),
// so both compile clean today against the current, unfixed `services/codeagent/tools.go`. They fail at
// runtime: `G-CODEba` because today's `"edit"` tool description is the bare one-line string named
// above (no op names, no data-content rule); `G-CODEbb` because today's two error strings are exactly
// the ones quoted above (neither names the three ops; the data error names the key but not its
// content rule).
package code

import (
	"context"
	"strings"
	"testing"

	"superconductor/services/agent"
)

// baRequiredOpWords and baDataContentWords are this amendment's own frozen minimum bar for "names the
// contract" — substrings, not exact phrasing, so the builder's own wording is free as long as the
// three op values and the data-content rule are actually present in the text a real engine renders.
var baRequiredOpWords = []string{"create", "modify", "delete"}

func baNamesAllOps(s string) bool {
	lower := strings.ToLower(s)
	for _, w := range baRequiredOpWords {
		if !strings.Contains(lower, w) {
			return false
		}
	}
	return true
}

func baNamesDataContentRule(s string) bool {
	lower := strings.ToLower(s)
	if !strings.Contains(lower, "data") {
		return false
	}
	// "the data key carries the operation's full new content" — accept any of the common ways to
	// say "the whole file", not one exact phrase: this is a content-presence bar, not a wording gate.
	for _, w := range []string{"full", "entire", "whole", "complete"} {
		if strings.Contains(lower, w) {
			return true
		}
	}
	return false
}

// baHasLiteralExampleObject is the WIDENING added this round (`24CODE-P56`'s second measurement,
// operator's hand, 2026-10-15 05:50, against b73's build `717d0d22a`): naming the three op VALUES and
// the data-content RULE is not enough — b73's rendered description does exactly that
// ("apply create/modify/delete operations to the mirror; each create/modify op's \"data\" key must
// carry the file's complete new content") and STILL never speaks the KEY NAME "op" itself, so the
// model emits `{"type":"modify","path":"calc.py","data":"..."}` — right op, right path, right data,
// wrong KEY — three times running, because nothing it was shown ever told it the key is spelled "op".
// The property must be literal, not lexical: the quoted key names "op", "path", "data" must appear
// together, in that order, as they would inside one worked example object
// (`{"op": "modify", "path": "calc.py", "data": "<full new file text>"}`) — not merely scattered,
// unquoted mentions of the same three English words anywhere in the prose.
func baHasLiteralExampleObject(s string) bool {
	opIdx := strings.Index(s, `"op"`)
	if opIdx < 0 {
		return false
	}
	rest := s[opIdx+len(`"op"`):]
	pathIdx := strings.Index(rest, `"path"`)
	if pathIdx < 0 {
		return false
	}
	rest = rest[pathIdx+len(`"path"`):]
	return strings.Contains(rest, `"data"`)
}

// =============================================================================
// G-CODEba — the real wire request's "edit" tool carries the per-op contract in its TOP-LEVEL
// function.description (the one channel `24CODE-P56` measured a real engine actually reads), not
// only in the nested JSON-schema `items` object G-CODEaw already freezes.
// =============================================================================

func TestGCodeba_EditToolDescriptionNamesThePerOpContract(t *testing.T) {
	reg := atauavRealRegistry(t)

	srv, captured := apCapture(t)
	model := codeApAqProvider(t, context.Background(), srv.URL, "gate-codeba:fixture", reg)
	if _, err := model.Turn(context.Background(), []agent.Message{{Role: agent.User, Content: "probe"}}); err != nil {
		t.Fatalf("G-CODEba INCONCLUSIVE: Turn: %v", err)
	}

	bodies := captured()
	if len(bodies) != 1 {
		t.Fatalf("G-CODEba INCONCLUSIVE: want 1 captured request, got %d", len(bodies))
	}
	rawTools, ok := bodies[0]["tools"].([]any)
	if !ok || len(rawTools) == 0 {
		t.Fatalf("G-CODEba INCONCLUSIVE: no tools array captured in the request: %v", bodies[0])
	}

	var desc string
	found := false
	for _, raw := range rawTools {
		entry, _ := raw.(map[string]any)
		fn, _ := entry["function"].(map[string]any)
		if name, _ := fn["name"].(string); name == "edit" {
			desc, _ = fn["description"].(string)
			found = true
		}
	}
	if !found {
		t.Fatalf("G-CODEba INCONCLUSIVE: no \"edit\" tool entry found in the captured request")
	}

	if !baNamesAllOps(desc) {
		t.Fatalf("G-CODEba FAILED (D-22/24CODE-P56): the \"edit\" tool's wire-rendered "+
			"function.description does not name all three valid ops (create/modify/delete) -- a real "+
			"engine (Ollama's harmony template) renders ONLY this string, never the nested JSON-schema "+
			"items object G-CODEaw already freezes, so a model blind to this text guesses a shape (the "+
			"finding's own measured RFC-6902 \"replace\"/\"value\" guess). Got description: %q", desc)
	}
	if !baNamesDataContentRule(desc) {
		t.Fatalf("G-CODEba FAILED (D-22/24CODE-P56): the \"edit\" tool's wire-rendered "+
			"function.description names the ops but does not state that \"data\" carries the "+
			"operation's FULL new content -- a model that correctly guesses the op name can still fail "+
			"by sending a diff/patch fragment instead of the whole file. Got description: %q", desc)
	}
	if !baHasLiteralExampleObject(desc) {
		t.Fatalf("G-CODEba FAILED (D-22/24CODE-P56, SECOND MEASUREMENT, widened this round): naming "+
			"the op values and the data-content rule in prose is not enough -- the hand's second probe "+
			"against b73's build (717d0d22a) shows that description doing exactly that and the model "+
			"STILL emitting {\"type\":\"modify\",...} instead of {\"op\":\"modify\",...}, because the "+
			"KEY NAME \"op\" itself is never spoken. The description must carry a literal example object "+
			"with the exact quoted key names \"op\", \"path\", \"data\" in that order (e.g. "+
			"{\"op\": \"modify\", \"path\": \"calc.py\", \"data\": \"<full new file text>\"}). "+
			"Got description: %q", desc)
	}
}

// =============================================================================
// G-CODEbb — editHandler's two malformed-call error paths each restate the contract by themselves,
// so a single round trip is enough for the model to self-correct without ever needing to search.
// =============================================================================

func TestGCodebb_EditErrorsRestateTheContractAlone(t *testing.T) {
	t.Run("unknown_op_names_all_valid_ops", func(t *testing.T) {
		reg, _, _ := awaxSeededFixture(t)
		args := awaxArgs(t, map[string]any{
			"ops": []map[string]any{{"op": "replace", "path": "existing.txt", "data": "x"}},
		})
		_, err := reg.Invoke(context.Background(), "edit", args)
		if err == nil {
			t.Fatalf("G-CODEbb INCONCLUSIVE: an unknown op %q was never refused at all", "replace")
		}
		if !baNamesAllOps(err.Error()) {
			t.Fatalf("G-CODEbb FAILED (D-22/24CODE-P56): the unknown-op error does not, by itself, name "+
				"all three valid ops (create/modify/delete) -- the finding's own measured trace shows "+
				"the model receiving exactly this error (\"unknown op \\\"replace\\\"\") and then "+
				"guessing a SECOND wrong shape rather than being told the valid set in the same message. "+
				"Got error: %q", err.Error())
		}
	})

	t.Run("missing_data_key_names_the_content_rule", func(t *testing.T) {
		reg, _, _ := awaxSeededFixture(t)
		args := awaxArgs(t, map[string]any{
			"ops": []map[string]any{{"op": "modify", "path": "existing.txt"}},
		})
		_, err := reg.Invoke(context.Background(), "edit", args)
		if err == nil {
			t.Fatalf("G-CODEbb INCONCLUSIVE: a modify op with no \"data\" key was never refused at all")
		}
		if !strings.Contains(strings.ToLower(err.Error()), "data") {
			t.Fatalf("G-CODEbb INCONCLUSIVE: the error does not even name \"data\" -- "+
				"g-codeax's own already-accepted property regressed. Got error: %q", err.Error())
		}
		if !baNamesDataContentRule(err.Error()) {
			t.Fatalf("G-CODEbb FAILED (D-22/24CODE-P56): the missing-\"data\"-key error names the "+
				"missing key but not what it must contain (the operation's FULL new content) -- the "+
				"finding's own measured trace shows the model receiving exactly this error "+
				"(\"requires a \\\"data\\\" key\") and then abandoning the edit for three turns of "+
				"fruitless search rather than retrying with the full content in the same key. "+
				"Got error: %q", err.Error())
		}
	})

	// wrong_key_name is the WIDENING added this round (`24CODE-P56`'s second measurement, operator's
	// hand, 2026-10-15 05:50, against b73's build `717d0d22a`): the op object the model actually sent
	// was NOT an unknown op VALUE (the subtest above) -- it was the right op, right path, right data,
	// under the wrong KEY ({"type":"modify",...} instead of {"op":"modify",...}), which today's
	// EditOp/json.Unmarshal silently reads as Op=="" (the key is simply absent, not malformed), and
	// which falls through the data-presence check (op.Op is neither OpCreate nor OpModify) straight to
	// the generic "unknown op \"\", valid ops are ..." error -- a message that re-states the three
	// VALUES again but never says the word "op" is itself the expected KEY NAME, so the model (whose
	// own reasoning at turn 7 was "each op must have type 'create', 'modify', or 'delete'") has no way
	// to learn its key name was wrong at all.
	t.Run("wrong_key_name_names_the_op_key_itself", func(t *testing.T) {
		reg, _, _ := awaxSeededFixture(t)
		args := awaxArgs(t, map[string]any{
			"ops": []map[string]any{{"type": "modify", "path": "existing.txt", "data": "x"}},
		})
		_, err := reg.Invoke(context.Background(), "edit", args)
		if err == nil {
			t.Fatalf("G-CODEbb INCONCLUSIVE: an op object with no \"op\" key at all (key \"type\" " +
				"instead, the finding's own second-measurement trace) was never refused at all")
		}
		if !strings.Contains(err.Error(), `"op"`) {
			t.Fatalf("G-CODEbb FAILED (D-22/24CODE-P56, SECOND MEASUREMENT): an op object sent under "+
				"the wrong key name (\"type\" instead of \"op\") produces an error that never names the "+
				"KEY \"op\" itself -- it only re-lists the three valid VALUES, which a model that already "+
				"believes it IS using one of those values (just under a different key) cannot act on. "+
				"The error must say the \"op\" key is missing. Got error: %q", err.Error())
		}
		if !baHasLiteralExampleObject(err.Error()) {
			t.Fatalf("G-CODEbb FAILED (D-22/24CODE-P56, SECOND MEASUREMENT): the wrong-key-name error "+
				"names \"op\" but does not carry a literal example object with the exact quoted key "+
				"names \"op\", \"path\", \"data\" in that order, so the model has no worked example to "+
				"copy on its very next try. Got error: %q", err.Error())
		}
	})
}
