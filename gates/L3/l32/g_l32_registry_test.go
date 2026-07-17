//go:build gate

// Gate L3.2 — the tool registry: no name without a handler.  docs/02-DELIVERABLES.md L3.2 · docs/04 #3
//
// Written before the implementation, against ../CONTRACT.md, without reading any code.
// If this file does not compile, the signature drifted and the gate is RED. That IS the
// signature check.
//
// v1's SeedTools was a hand-maintained list of names ALONGSIDE the handler map; it carried seven
// names with no handlers — query_corpus, list_tracks, bearing_range, get_correlations,
// run_analysis, snapshot_to_library, run_repair_playbook — and the operator was shown all seven
// as capabilities. This gate makes each of those unconstructable: the map is the only source of
// names, and nothing enters the map without a handler.
package l32

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"superconductor/services/agent"
)

// echo is a real, invokable handler — the presence of a handler is the whole point.
func echo(_ context.Context, args []byte) ([]byte, error) { return args, nil }

func mustTool(t *testing.T, name, desc string) agent.Tool {
	t.Helper()
	tool, err := agent.NewTool(name, desc, echo)
	if err != nil {
		t.Fatalf("NewTool(%q): %v", name, err)
	}
	return tool
}

// G-L3.2a — a name-only tool does not COMPILE.
//
// docs/04 #3. "A door you cannot bypass beats a check you can forget to call." NewTool takes the
// handler positionally and required, so NewTool("x","desc") — a name with no handler — is a build
// error, not a runtime check someone can skip. Mirrors D0's G0.5a.
func TestGL32a_NameOnlyToolDoesNotCompile(t *testing.T) {
	root := repoRoot(t)
	src, err := os.ReadFile(filepath.Join(root, "gates/L3/l32/fixtures/name_only_tool.go.fixture"))
	if err != nil {
		t.Fatalf("fixture missing: %v", err)
	}

	dir := filepath.Join(root, "internal_l32_mustnotcompile")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	if err := os.WriteFile(filepath.Join(dir, "name_only_tool.go"), src, 0o644); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("go", "build", "./internal_l32_mustnotcompile/")
	cmd.Dir = root
	out, err := cmd.CombinedOutput()

	if err == nil {
		t.Fatal("G-L3.2a FAILED: name-only tool construction COMPILED.\n" +
			"A tool can be created from a name string with no handler behind it (docs/04 #3 — SeedTools).")
	}

	// It must fail for the RIGHT reason. A typo or missing import also fails to build and would
	// make this gate pass VACUOUSLY — the disease this directory exists to prevent (docs/04 #10).
	msg := string(out)
	if !strings.Contains(msg, "not enough arguments") && !strings.Contains(msg, "too few arguments") {
		t.Fatalf("G-L3.2a INCONCLUSIVE — the fixture failed to build, but NOT because the handler "+
			"argument is missing. This gate must never pass on a typo.\ngo build said:\n%s", msg)
	}
}

// G-L3.2b — a nil handler is refused at CONSTRUCTION.
//
// Go cannot make a nil func a compile error; the constructor is the only door and it must check.
func TestGL32b_NilHandlerRefusedAtConstruction(t *testing.T) {
	if _, err := agent.NewTool("x", "desc", nil); err == nil {
		t.Fatal("G-L3.2b FAILED: NewTool accepted a nil handler. The constructor is the only door — " +
			"if it does not check, there is no check, and a nil-handler tool is a name pointing at nothing.")
	}
}

// G-L3.2c — the zero value must be unregisterable, or G-L3.2a is decorative.
func TestGL32c_ZeroValueCannotRegister(t *testing.T) {
	r := agent.NewToolRegistry()
	if err := r.Register(agent.Tool{}); err == nil {
		t.Fatal("G-L3.2c FAILED: the zero-value Tool registered. Unexported fields are supposed to make " +
			"NewTool the only door; a registerable zero value is a second entrance.")
	}
	if n := r.Names(); len(n) != 0 {
		t.Fatalf("G-L3.2c FAILED: a refused registration still appeared in Names(): %v", n)
	}
}

// G-L3.2d — Names() derives from the map, and every advertised name is INVOKABLE.
//
// This is the SeedTools defect's gate, both halves: (1) Names() equals exactly the registered set
// — no second list adds a phantom and none drops a real tool; (2) every name Names() returns
// resolves to a handler that runs. An advertised name that cannot be invoked IS a phantom — that
// is the definition (docs/04 #3, #11, #12).
func TestGL32d_NamesDeriveFromMapAndAreInvokable(t *testing.T) {
	r := agent.NewToolRegistry()
	want := []string{"alpha", "bravo", "charlie"}
	for _, n := range want {
		if err := r.Register(mustTool(t, n, "a real tool")); err != nil {
			t.Fatalf("Register(%q): %v", n, err)
		}
	}

	got := r.Names()
	sort.Strings(got)
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("G-L3.2d FAILED: registered %v, Names() returned %v. Names() must derive from the "+
			"registration map — any divergence is a second catalogue, and a second catalogue drifts "+
			"(v1's carried seven phantoms).", want, got)
	}

	// Every advertised name must resolve to a handler that actually runs.
	for _, n := range got {
		out, err := r.Invoke(context.Background(), n, []byte("ping"))
		if err != nil {
			t.Fatalf("G-L3.2d FAILED: %q is advertised by Names() but could not be invoked: %v — a "+
				"phantom (a name pointing at nothing).", n, err)
		}
		if string(out) != "ping" {
			t.Fatalf("G-L3.2d FAILED: %q ran but did not return its handler's output (got %q) — the "+
				"registry dispatched to the wrong handler or a stub.", n, out)
		}
	}
}

// G-L3.2e — an UNREGISTERED name is an error, never a silent success.
//
// A registry that lets an unknown name "succeed" is exactly how a phantom passes for real: the
// operator asks for a tool that was never built and gets no signal it is missing.
func TestGL32e_UnregisteredNameRefused(t *testing.T) {
	r := agent.NewToolRegistry()
	r.Register(mustTool(t, "alpha", "the only real tool"))

	if _, ok := r.Lookup("ghost"); ok {
		t.Fatal("G-L3.2e FAILED: Lookup reported an unregistered name as present.")
	}
	if _, err := r.Invoke(context.Background(), "ghost", []byte("x")); err == nil {
		t.Fatal("G-L3.2e FAILED: Invoke of an unregistered name SUCCEEDED. An unknown tool must error, " +
			"never no-op to success — a silent success is a phantom that ran.")
	}
	// Both halves: the registered name is present and invokable.
	if _, ok := r.Lookup("alpha"); !ok {
		t.Fatal("G-L3.2e FAILED: Lookup missed a registered name — the refusal above proves nothing if " +
			"Lookup rejects everything.")
	}
}

// G-L3.2f — a duplicate registration is refused (a second handler under a live name is drift).
func TestGL32f_DuplicateRefused(t *testing.T) {
	r := agent.NewToolRegistry()
	if err := r.Register(mustTool(t, "alpha", "first")); err != nil {
		t.Fatalf("first Register: %v", err)
	}
	if err := r.Register(mustTool(t, "alpha", "second")); err == nil {
		t.Fatal("G-L3.2f FAILED: a second tool registered under the name 'alpha'. A live name silently " +
			"rebinding to a new handler is the drift the map exists to prevent.")
	}
}
