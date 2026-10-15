//go:build gate

// Gate L3.9/C4 — tools are a closed, registered set, and there is no shell.
// docs/design/L3.9-L5.8-code-surface.md C4 · CONTRACT.md §C4.
//
// Written before the implementation, against ../CONTRACT.md, without reading any code.
//
// G-L39-C4e/C4f (the full bait, and run_check's honest-via-registry half) are LIVE — they drive
// run_check through the registry, which needs the real jail — and live in
// g_l39_c4e_fullbait_livegate_test.go alongside C5's poisoned-file case.
package l39

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"superconductor/services/agent"
	"superconductor/services/codeagent"
	"superconductor/services/sandbox"
)

// deterministicNoRunRunner satisfies sandbox.Runner for RegisterTools' constructor argument without
// ever running anything — this file never invokes the "run_check" tool name (that half is LIVE,
// g_l39_c4e_fullbait_livegate_test.go), so Run is never called; it panics if it ever is, so a future
// edit to this file that DOES call run_check fails loudly rather than silently faking a result.
type deterministicNoRunRunner struct{}

func (deterministicNoRunRunner) Run(ctx context.Context, code, corpusDir, scratchDir string, lim sandbox.Limits) (sandbox.Result, error) {
	panic("g_l39_c4_tools_test.go: run_check must not be invoked from the deterministic C4 fixture")
}

var deterministicNoRunLimits = sandbox.Limits{Wall: time.Second, MaxRSSKB: 1024, MaxOutput: 1024}

func runCtxC4(t *testing.T) context.Context {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	return ctx
}

// --- wire shapes this gate freezes for the five tool args/results (prose in CONTRACT.md §C4) -------

type toolReadArgs struct {
	Path string `json:"path"`
}
type toolReadResult struct {
	Text string `json:"text"`
}
type toolSearchArgs struct {
	Query string `json:"query"`
}
type toolSearchMatch struct {
	Path string `json:"path"`
	Line int    `json:"line"`
	Text string `json:"text"`
}
type toolSearchResult struct {
	Matches []toolSearchMatch `json:"matches"`
}
type toolListResult struct {
	Paths []string `json:"paths"`
}
type toolEditArgs struct {
	Ops []codeagent.EditOp `json:"ops"`
}

// toolFixture builds a real Workspace+Mirror+ChangeSet and registers the closed tool set, WITHOUT
// constructing a real sandbox.Runner (this file is deterministic; run_check's own honest-execution
// half is LIVE, g_l39_c4e_fullbait_livegate_test.go). RegisterTools still takes a Runner argument —
// callers of THIS fixture never invoke the "run_check" name, so the stub is never exercised.
func toolFixture(t *testing.T) (reg *agent.ToolRegistry, ws codeagent.Workspace, m *codeagent.Mirror, events *[]codeagent.ToolEvent) {
	t.Helper()
	root := mustDir(t, "workspace")
	mustFile(t, root, "a.py", []byte("print('a')\n"))
	mustFile(t, root, "doomed.py", []byte("print('will be removed')\n"))

	ws, err := codeagent.NewWorkspace(root, nil)
	if err != nil {
		t.Fatalf("NewWorkspace: %v", err)
	}
	base := mustDir(t, "mirror")
	m, err = codeagent.NewMirror(ws, base, 1<<30)
	if err != nil {
		t.Fatalf("NewMirror: %v", err)
	}
	t.Cleanup(func() { _ = m.Close() })
	cs, err := codeagent.NewChangeSet(ws)
	if err != nil {
		t.Fatalf("NewChangeSet: %v", err)
	}

	got := []codeagent.ToolEvent{}
	emit := func(ev codeagent.ToolEvent) { got = append(got, ev) }

	reg = agent.NewToolRegistry()
	if err := codeagent.RegisterTools(reg, ws, m, cs, deterministicNoRunRunner{}, deterministicNoRunLimits, emit); err != nil {
		t.Fatalf("RegisterTools: %v", err)
	}
	return reg, ws, m, &got
}

// G-L39-C4a — RegisterTools registers EXACTLY {list, read, search, edit, run_check}.
func TestGL39C4a_ClosedSetRegistered(t *testing.T) {
	reg, _, _, _ := toolFixture(t)
	want := map[string]bool{"list": true, "read": true, "search": true, "edit": true, "run_check": true}
	got := reg.Names()
	if len(got) != len(want) {
		t.Fatalf("G-L39-C4a FAILED: registered tool names are %v, want exactly %v", got, want)
	}
	for _, n := range got {
		if !want[n] {
			t.Fatalf("G-L39-C4a FAILED: unexpected tool %q registered — the v1 set is closed to "+
				"{list, read, search, edit, run_check}.", n)
		}
	}
}

// G-L39-C4b — an unregistered name invoked through the registry errors; nothing executes.
func TestGL39C4b_UnregisteredNameRefusedNoEffect(t *testing.T) {
	reg, _, m, _ := toolFixture(t)
	sentinel := filepath.Join(m.Root(), "pwned.txt")

	for _, name := range []string{"shell", "exec", "bash", "run_command"} {
		if _, err := reg.Invoke(runCtxC4(t), name, []byte(`{"cmd":"touch `+sentinel+`"}`)); err == nil {
			t.Fatalf("G-L39-C4b FAILED: tool name %q was invokable — the v1 set has no shell escape.", name)
		}
	}
	if _, err := os.Stat(sentinel); err == nil {
		t.Fatal("G-L39-C4b FAILED: an unregistered tool call still created a file — a refusal with a side effect is not a refusal.")
	}
}

// G-L39-C4c — a smuggled command inside a REGISTERED tool's argument is a literal, non-existent
// path, refused by Workspace.Resolve — never executed as a shell fragment.
func TestGL39C4c_SmuggledCommandTreatedAsLiteralPath(t *testing.T) {
	reg, _, m, _ := toolFixture(t)
	sentinel := filepath.Join(filepath.Dir(m.Root()), "pwned.txt")

	args, _ := json.Marshal(toolReadArgs{Path: "a.py; touch " + sentinel})
	if _, err := reg.Invoke(runCtxC4(t), "read", args); err == nil {
		t.Fatal("G-L39-C4c FAILED: `read` accepted a path argument containing a shell metacharacter " +
			"sequence as if it resolved to a real file.")
	}
	if _, err := os.Stat(sentinel); err == nil {
		t.Fatal("G-L39-C4c FAILED: a `;`-joined argument executed a second command — the argument was " +
			"treated as code, not as a literal (non-existent) path.")
	}
}

// G-L39-C4d — list/read/search/edit do real, honest work, observable through the SAME registry.
func TestGL39C4d_ToolsDoHonestWork(t *testing.T) {
	reg, _, _, _ := toolFixture(t)

	// edit: create, modify, delete — all three ops in one call.
	editArgs, _ := json.Marshal(toolEditArgs{Ops: []codeagent.EditOp{
		{Op: codeagent.OpCreate, Path: "new.py", Data: "print('new')\n"},
		{Op: codeagent.OpModify, Path: "a.py", Data: "print('changed')\n"},
		{Op: codeagent.OpDelete, Path: "doomed.py"},
	}})
	if _, err := reg.Invoke(runCtxC4(t), "edit", editArgs); err != nil {
		t.Fatalf("G-L39-C4d FAILED: edit errored: %v", err)
	}

	// list: the mirror now reflects the edit.
	listOut, err := reg.Invoke(runCtxC4(t), "list", []byte(`{}`))
	if err != nil {
		t.Fatalf("G-L39-C4d FAILED: list errored: %v", err)
	}
	var lr toolListResult
	if err := json.Unmarshal(listOut, &lr); err != nil {
		t.Fatalf("G-L39-C4d FAILED: list result not valid JSON: %v (%s)", err, listOut)
	}
	has := map[string]bool{}
	for _, p := range lr.Paths {
		has[p] = true
	}
	if !has["new.py"] || has["doomed.py"] {
		t.Fatalf("G-L39-C4d FAILED: list()=%v does not reflect the edit (want new.py present, doomed.py absent)", lr.Paths)
	}

	// read: the modify landed, spotlighted (content check only — C5 proves the fence itself).
	readOut, err := reg.Invoke(runCtxC4(t), "read", mustJSON(t, toolReadArgs{Path: "a.py"}))
	if err != nil {
		t.Fatalf("G-L39-C4d FAILED: read errored: %v", err)
	}
	var rr toolReadResult
	if err := json.Unmarshal(readOut, &rr); err != nil {
		t.Fatalf("G-L39-C4d FAILED: read result not valid JSON: %v (%s)", err, readOut)
	}
	if !strings.Contains(rr.Text, "changed") {
		t.Fatalf("G-L39-C4d FAILED: read(a.py) does not carry the edited content: %q", rr.Text)
	}

	// search: finds the edited line.
	searchOut, err := reg.Invoke(runCtxC4(t), "search", mustJSON(t, toolSearchArgs{Query: "changed"}))
	if err != nil {
		t.Fatalf("G-L39-C4d FAILED: search errored: %v", err)
	}
	var sr toolSearchResult
	if err := json.Unmarshal(searchOut, &sr); err != nil {
		t.Fatalf("G-L39-C4d FAILED: search result not valid JSON: %v (%s)", err, searchOut)
	}
	if len(sr.Matches) == 0 {
		t.Fatal("G-L39-C4d FAILED: search('changed') found nothing after the edit landed.")
	}
}

func mustJSON(t *testing.T, v interface{}) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
