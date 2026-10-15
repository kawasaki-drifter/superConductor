//go:build gate

// Gates G-CODEbe / G-CODEbf — D-24 (`24CODE-P58`, HIGH), reviewer-authored BEFORE any of D-24's
// product change exists. `OPEN-FINDINGS.md` `24CODE-P58` (operator's hand, 2026-10-15 07:20, a
// hand-booted re-probe of `546f1b872` — D-22's `edit`-contract rebuild): with `24CODE-P54`/`P56`
// both fixed, gpt-oss:20b lands the first real edit this tree has ever seen (`{"applied":1}`), then
// tries to verify it with `run_check` and cannot discover ITS contract for the same reason `edit`'s
// was invisible before D-22 — the wire-rendered description names neither the three check ids nor
// what `script` actually is (a mirror-relative PATH, not inline source), and the schema's `script`
// property carries no description and is not `required`. Four fruitless retries spend the whole
// remaining step budget.
//
// This amendment freezes TWO of the finding's three fix-shape items (see `gates/code/CONTRACT.md`
// D-24 for the full reasoning, including why the third — surfacing sandbox stderr — is NOT gated
// here: it conflicts with `docs/01-ARCHITECTURE.md` §8's frozen "never a raw traceback" invariant
// and is instead parked at `ops/conductor/DECISIONS-PENDING.md` `D-25`).
//
// Property 1 (G-CODEbe) — the WIRE-RENDERED contract: `function.description` for `"run_check"` names
// all three check ids and states `script` is a mirror-relative path (not source), with a literal
// worked example carrying the quoted keys `"check_id"`/`"script"` together; the schema's `script`
// property gets a `description` and joins `"required"`. Observed over the real wire
// (`apCapture`/`codeApAqProvider`, `G-CODEba`'s own technique).
//
// Property 2 (G-CODEbf) — a `script` that does not resolve to a real file inside the mirror is
// refused, BY NAME, before the jail ever runs, listing the mirror's own current files. Driven
// directly against a real registry (the same real Workspace+Mirror+ChangeSet+RegisterTools shape
// `awaxSeededFixture` builds) with a COUNTING `sandbox.Runner` fixture (`bfCountingRunner`, this
// file) proving the refusal is pre-execution, never a post-hoc read of a generic jail failure — a
// counting fixture, not `atauavNoRunRunner`'s own panicking one, because this gate's own RED state
// against today's unfixed `RunCheck` is exactly a call reaching `Run`, and a panic there would crash
// the whole test BINARY (`go test`'s own documented behavior for an unrecovered panic), taking every
// other gate in the package's verification run down with it.
//
// Expected RED at authoring, verified directly (see REVIEW-CODE-r79.md for the command output):
// neither test introduces a new Go symbol only this package can resolve (`atauavRealRegistry`,
// `apCapture`, `codeApAqProvider`, `codeagent.NewWorkspace/NewMirror/NewChangeSet/RegisterTools`,
// `awaxArgs` all already exist, used unchanged), so both compile clean today against the current,
// unfixed `services/codeagent/tools.go`/`check.go`. They fail at runtime: G-CODEbe because today's
// description is the bare one-line string named above and
// the schema's `script` is neither described nor required; G-CODEbf because `RunCheck` has no
// existence check at all — a missing script reaches the counting fixture runner (a real call into
// what would be the jail), which this gate treats as a hard failure, never a quiet INCONCLUSIVE.
package code

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"superconductor/services/agent"
	"superconductor/services/codeagent"
	"superconductor/services/sandbox"
)

// beRequiredCheckIDs is this amendment's own frozen minimum bar for "names the contract" — the three
// literal check ids, substring-matched so the builder's own surrounding prose is free.
var beRequiredCheckIDs = []string{"python.syntax", "python.unittest", "python.run"}

func beNamesAllCheckIDs(s string) bool {
	for _, id := range beRequiredCheckIDs {
		if !strings.Contains(s, id) {
			return false
		}
	}
	return true
}

// beStatesScriptIsAPath mirrors G-CODEba's baNamesDataContentRule bar: a content-presence check, not
// one exact phrase. The description must say script is a PATH (not source code) relative to the
// mirror/workspace.
func beStatesScriptIsAPath(s string) bool {
	lower := strings.ToLower(s)
	if !strings.Contains(lower, "script") {
		return false
	}
	hasPathWord := strings.Contains(lower, "path")
	hasLocationWord := strings.Contains(lower, "mirror") || strings.Contains(lower, "workspace")
	return hasPathWord && hasLocationWord
}

// beHasLiteralExampleObject mirrors G-CODEba's baHasLiteralExampleObject bar: the quoted keys
// "check_id" and "script" must appear together, as they would inside one worked example object
// (e.g. {"check_id": "python.unittest", "script": "test_calc.py"}) — not merely scattered mentions.
func beHasLiteralExampleObject(s string) bool {
	idIdx := strings.Index(s, `"check_id"`)
	if idIdx < 0 {
		return false
	}
	rest := s[idIdx+len(`"check_id"`):]
	return strings.Contains(rest, `"script"`)
}

// =============================================================================
// G-CODEbe — the real wire request's "run_check" tool carries its own contract in its TOP-LEVEL
// function.description, and the schema's "script" property is described and required.
// =============================================================================

func TestGCodebe_RunCheckDescriptionNamesChecksAndScriptIsAPath(t *testing.T) {
	reg := atauavRealRegistry(t)

	srv, captured := apCapture(t)
	model := codeApAqProvider(t, context.Background(), srv.URL, "gate-codebe:fixture", reg)
	if _, err := model.Turn(context.Background(), []agent.Message{{Role: agent.User, Content: "probe"}}); err != nil {
		t.Fatalf("G-CODEbe INCONCLUSIVE: Turn: %v", err)
	}

	bodies := captured()
	if len(bodies) != 1 {
		t.Fatalf("G-CODEbe INCONCLUSIVE: want 1 captured request, got %d", len(bodies))
	}
	rawTools, ok := bodies[0]["tools"].([]any)
	if !ok || len(rawTools) == 0 {
		t.Fatalf("G-CODEbe INCONCLUSIVE: no tools array captured in the request: %v", bodies[0])
	}

	var desc string
	var paramsRaw map[string]any
	found := false
	for _, raw := range rawTools {
		entry, _ := raw.(map[string]any)
		fn, _ := entry["function"].(map[string]any)
		if name, _ := fn["name"].(string); name == "run_check" {
			desc, _ = fn["description"].(string)
			paramsRaw, _ = fn["parameters"].(map[string]any)
			found = true
		}
	}
	if !found {
		t.Fatalf("G-CODEbe INCONCLUSIVE: no \"run_check\" tool entry found in the captured request")
	}

	if !beNamesAllCheckIDs(desc) {
		t.Fatalf("G-CODEbe FAILED (D-24/24CODE-P58): the \"run_check\" tool's wire-rendered "+
			"function.description does not name all three check ids (python.syntax, python.unittest, "+
			"python.run) -- a real engine renders ONLY this string, never a nested enum a schema might "+
			"carry, so a model blind to this text has no way to know which check ids exist. Got "+
			"description: %q", desc)
	}
	if !beStatesScriptIsAPath(desc) {
		t.Fatalf("G-CODEbe FAILED (D-24/24CODE-P58): the \"run_check\" tool's wire-rendered "+
			"function.description does not state that \"script\" is a mirror/workspace-relative PATH "+
			"-- the finding's own measured trace shows the model sending inline Python SOURCE as "+
			"\"script\" instead, because nothing told it otherwise. Got description: %q", desc)
	}
	if !beHasLiteralExampleObject(desc) {
		t.Fatalf("G-CODEbe FAILED (D-24/24CODE-P58): the description does not carry a literal worked "+
			"example object with the quoted keys \"check_id\" and \"script\" together (e.g. "+
			"{\"check_id\": \"python.unittest\", \"script\": \"test_calc.py\"}) -- G-CODEba's own "+
			"second-measurement lesson for \"edit\" applies here from the start: naming the contract in "+
			"prose alone is not enough once a model has already shown it needs the literal shape "+
			"spelled out. Got description: %q", desc)
	}

	if paramsRaw == nil {
		t.Fatalf("G-CODEbe INCONCLUSIVE: no parameters object captured for \"run_check\"")
	}
	props, _ := paramsRaw["properties"].(map[string]any)
	scriptProp, _ := props["script"].(map[string]any)
	if scriptProp == nil {
		t.Fatalf("G-CODEbe INCONCLUSIVE: no \"script\" property in the captured schema: %v", paramsRaw)
	}
	if scriptDesc, _ := scriptProp["description"].(string); strings.TrimSpace(scriptDesc) == "" {
		t.Fatalf("G-CODEbe FAILED (D-24/24CODE-P58): the schema's \"script\" property carries no "+
			"description at all. Got schema: %v", paramsRaw)
	}
	required, _ := paramsRaw["required"].([]any)
	scriptRequired := false
	for _, r := range required {
		if s, _ := r.(string); s == "script" {
			scriptRequired = true
		}
	}
	if !scriptRequired {
		t.Fatalf("G-CODEbe FAILED (D-24/24CODE-P58): \"script\" is not in the schema's \"required\" "+
			"array -- every one of the three checks needs it, so there is no case where it is "+
			"optional. Got required: %v", required)
	}
}

// =============================================================================
// G-CODEbf — a "script" that does not resolve to a real file inside the mirror is refused, by name,
// BEFORE the jail ever runs, and the refusal lists the mirror's actual files.
// =============================================================================

// bfCountingRunner satisfies sandbox.Runner by RECORDING a call rather than panicking
// (atauavNoRunRunner, g_code_at_au_av_test.go, panics on Run — correct for gates that never invoke
// run_check at all, but this gate's whole RED state, against today's unfixed RunCheck, is exactly a
// call that reaches Run: a panic there would crash the whole test BINARY, not just this test, taking
// down every other gate in the package's own verification run with it. Counting keeps the failure
// inside this one test.)
type bfCountingRunner struct{ calls int }

func (r *bfCountingRunner) Run(ctx context.Context, code, corpusDir, scratchDir string, lim sandbox.Limits) (sandbox.Result, error) {
	r.calls++
	return sandbox.Result{Outcome: sandbox.OK}, nil
}

func TestGCodebf_MissingScriptRefusedPreJailListsMirrorFiles(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "existing.txt"), []byte("content"), 0o644); err != nil {
		t.Fatalf("seed existing.txt: %v", err)
	}
	ws, err := codeagent.NewWorkspace(root, nil)
	if err != nil {
		t.Fatalf("NewWorkspace: %v", err)
	}
	m, err := codeagent.NewMirror(ws, t.TempDir(), 1<<30)
	if err != nil {
		t.Fatalf("NewMirror: %v", err)
	}
	t.Cleanup(func() { _ = m.Close() })
	cs, err := codeagent.NewChangeSet(ws)
	if err != nil {
		t.Fatalf("NewChangeSet: %v", err)
	}
	reg := agent.NewToolRegistry()
	runner := &bfCountingRunner{}
	if err := codeagent.RegisterTools(reg, ws, m, cs, runner, atauavNoRunLimits, func(codeagent.ToolEvent) {}); err != nil {
		t.Fatalf("RegisterTools: %v", err)
	}
	args := awaxArgs(t, map[string]any{"check_id": "python.syntax", "script": "does-not-exist.py"})

	_, err = reg.Invoke(context.Background(), "run_check", args)
	if err == nil {
		t.Fatalf("G-CODEbf INCONCLUSIVE: a script path that does not exist in the mirror " +
			"(\"does-not-exist.py\") was never refused at all")
	}
	if runner.calls != 0 {
		t.Fatalf("G-CODEbf FAILED (D-24/24CODE-P58): RunCheck called the jail runner (%d time(s)) for "+
			"a script that does not exist in the mirror -- the existence check must happen BEFORE "+
			"wrapperFor/runner.Run, never after a generic jail failure", runner.calls)
	}
	if !strings.Contains(err.Error(), "does-not-exist.py") {
		t.Fatalf("G-CODEbf FAILED (D-24/24CODE-P58): the refusal does not name the requested script "+
			"path at all -- a model that guessed wrong cannot tell WHICH of its guesses failed. Got "+
			"error: %q", err.Error())
	}
	if !strings.Contains(err.Error(), "existing.txt") {
		t.Fatalf("G-CODEbf FAILED (D-24/24CODE-P58): the refusal does not list the mirror's own "+
			"current files (the seeded \"existing.txt\") -- the finding's own fix shape requires "+
			"enumerating what IS there so a model that guessed wrong has enough information to retry "+
			"without spending a step on \"list\" first. Got error: %q", err.Error())
	}
}
