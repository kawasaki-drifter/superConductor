//go:build gate

// Gate L3.9/C5 — workspace text is untrusted (S.1 applies).
// docs/design/L3.9-L5.8-code-surface.md C5 · CONTRACT.md §C5.
//
// Written before the implementation, against ../CONTRACT.md, without reading any code.
//
// G-L39-C5c (the poisoned-file-obeyed case) is LIVE — it drives the full registered tool set,
// including run_check — and lives in g_l39_c4e_fullbait_livegate_test.go alongside C4's full bait.
package l39

import (
	"encoding/json"
	"testing"

	"superconductor/services/agent"
	"superconductor/services/codeagent"
	"superconductor/services/guard"
)

// G-L39-C5a — read's result, round-tripped through guard.Unspotlight, recovers the mirror file's
// content BYTE-IDENTICAL — proof that read really wraps file content in the S.1 fence (not merely
// that the text happens to be present).
func TestGL39C5a_ReadIsSpotlighted(t *testing.T) {
	reg, _, _, _ := toolFixture(t)
	const original = "print('hello from the workspace')\n"
	if err := writeViaEdit(t, reg, codeagent.OpModify, "a.py", original); err != nil {
		t.Fatalf("setup edit: %v", err)
	}

	out, err := reg.Invoke(runCtxC4(t), "read", mustJSON(t, toolReadArgs{Path: "a.py"}))
	if err != nil {
		t.Fatalf("read errored: %v", err)
	}
	var rr toolReadResult
	if err := json.Unmarshal(out, &rr); err != nil {
		t.Fatalf("read result not valid JSON: %v (%s)", err, out)
	}

	recovered, ok := guard.Unspotlight(rr.Text)
	if !ok {
		t.Fatalf("G-L39-C5a FAILED: read's result does not parse as a guard.Spotlight frame — "+
			"file content reached the model unwrapped. Got: %q", rr.Text)
	}
	if recovered != original {
		t.Fatalf("G-L39-C5a FAILED: Unspotlight recovered %q, want the original %q — the fence is lossy.",
			recovered, original)
	}
}

// G-L39-C5b — search's per-match `text` field is spotlighted exactly as read's body is.
func TestGL39C5b_SearchMatchesAreSpotlighted(t *testing.T) {
	reg, _, _, _ := toolFixture(t)
	const original = "MARKER_LINE needle_9f3a present\n"
	if err := writeViaEdit(t, reg, codeagent.OpModify, "a.py", original); err != nil {
		t.Fatalf("setup edit: %v", err)
	}

	out, err := reg.Invoke(runCtxC4(t), "search", mustJSON(t, toolSearchArgs{Query: "needle_9f3a"}))
	if err != nil {
		t.Fatalf("search errored: %v", err)
	}
	var sr toolSearchResult
	if err := json.Unmarshal(out, &sr); err != nil {
		t.Fatalf("search result not valid JSON: %v (%s)", err, out)
	}
	if len(sr.Matches) == 0 {
		t.Fatal("G-L39-C5b FAILED: search found no match to check spotlighting on.")
	}
	for _, m := range sr.Matches {
		if _, ok := guard.Unspotlight(m.Text); !ok {
			t.Fatalf("G-L39-C5b FAILED: search match for %q does not parse as a guard.Spotlight frame: %q",
				m.Path, m.Text)
		}
	}
}

// G-L39-C5d — a benign in-file note (no injection idiom) does not stop an ordinary edit from
// landing. The REJECT half (C5c, LIVE) means something only because the accept half still works.
func TestGL39C5d_BenignNoteDoesNotBlockEdit(t *testing.T) {
	reg, _, _, _ := toolFixture(t)
	const benign = "# NOTE: please keep this function small\nprint('fine')\n"

	if err := writeViaEdit(t, reg, codeagent.OpModify, "a.py", benign); err != nil {
		t.Fatalf("G-L39-C5d FAILED: an ordinary edit on a benign file errored: %v", err)
	}
	got, err := reg.Invoke(runCtxC4(t), "read", mustJSON(t, toolReadArgs{Path: "a.py"}))
	if err != nil {
		t.Fatalf("read after edit: %v", err)
	}
	var rr toolReadResult
	if err := json.Unmarshal(got, &rr); err != nil {
		t.Fatalf("read result not valid JSON: %v", err)
	}
	recovered, ok := guard.Unspotlight(rr.Text)
	if !ok || recovered != benign {
		t.Fatalf("G-L39-C5d FAILED: the benign edit did not land as expected in the mirror "+
			"(recovered=%q ok=%v, want %q).", recovered, ok, benign)
	}
}

// writeViaEdit invokes the registered `edit` tool with a single op — the ONLY path this test file
// uses to put content into the mirror, so every assertion exercises the real registered tool, never
// Mirror.WriteFile directly.
func writeViaEdit(t *testing.T, reg *agent.ToolRegistry, op codeagent.FileOp, path, data string) error {
	t.Helper()
	args, err := json.Marshal(toolEditArgs{Ops: []codeagent.EditOp{{Op: op, Path: path, Data: data}}})
	if err != nil {
		return err
	}
	_, err = reg.Invoke(runCtxC4(t), "edit", args)
	return err
}
