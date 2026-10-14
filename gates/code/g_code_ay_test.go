//go:build gate && livegate

// Gate G-CODEay — `D-C11`/D-20 (`24CODE-P50`, HIGH), reviewer-authored BEFORE either piece of the fix
// exists: the gate-build real-provider lever (D-20) in `cmd/scd/code_gate.go`, and the product fix
// itself (`wrapCodeToolsForCheckID` carrying tool schemas across to the registry it hands `bindCode`).
// `ops/conductor/DECISIONS-LOG.md` `D-C11`: a fresh clone booted exactly as `eval/code_bakeoff.py` boots
// it answers 503 on every live `/v1/code/task` — "building the code-bound provider: inference: tool
// \"edit\" is registered with no schema (via plain agent.Register, not RegisterWithSchema)" — because
// `wrapCodeToolsForCheckID` (`cmd/scd/code.go:1145`) copies every tool from the real, schema-carrying
// registry `codeagent.RegisterTools` builds into a fresh OUTER registry using plain `Register`, dropping
// every schema D-17 attached. `inference.NewOllamaCodeProvider` is refusing exactly as D-17 built it to.
//
// `G-CODEap`/`G-CODEat` (gates/code/CONTRACT.md D-16/D-17) cannot see this: both construct
// `NewOllamaCodeProvider` from a registry built directly in the test (a hand-built fixture registry, or
// `codeagent.RegisterTools` called straight into a fresh registry) — neither ever passes through
// `wrapCodeToolsForCheckID`, the one function that sits between the schema-carrying registry and that
// construction call in the REAL `/v1/code/task` handler. This gate rides the handler path instead: it
// boots a real `-tags gate` binary, opens a real workspace, and drives one real `POST /v1/code/task` —
// the same shape `TestCode`'s own `G-CODEaf`/`G-CODEag` already use — with one addition, D-20's new
// gate-build-only lever (`SC_CODE_GATE_PROVIDER_ENDPOINT`), so that `bindCode` constructs the REAL
// `inference.NewOllamaCodeProvider` against a fake engine this test controls, instead of falling back to
// the scripted, schema-blind fixture model every existing `/v1/code/task` gate in this package leaves it
// falling back to. `//go:build gate && livegate` — the same tag `TestCode`/`TestCodeZeroize` carry,
// because it boots a real compiled binary the same way they do (`repoRoot`/`bootBudget`/`postJSON`/
// `postSSE`/`eventsNamed`/`summarize`, all defined under that tag in `g_code_test.go`, this same
// package) — not because a live model is involved: the fake engine (`apCapture`, `D-16`'s own
// deliberate no-live-model exception) answers every call, and the scripted task text never triggers a
// `run_check` call, so the real OS jail is wired but never exercised by this gate.
//
// Expected RED at authoring, verified directly against the CURRENT, unfixed tree (see
// REVIEW-CODE-r69.md for the command output): this file references no new Go symbol — D-20's env var is
// read as a bare string, not a compile-time dependency — so it compiles clean today. It fails at
// runtime: `cmd/scd/code_gate.go`'s `wireCode` does not read `SC_CODE_GATE_PROVIDER_ENDPOINT` yet, so
// `codeProvider` stays nil, `bindCode` falls back to the scripted fixture model, the scripted 3-turn
// script runs to completion without ever dialing the fake endpoint this test stood up, and the
// assertion "the fake engine received exactly 1 request" fails with "got 0".
package code

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// codeGateProviderEndpointEnv is D-20's own frozen name (gates/code/CONTRACT.md, Amendment round
// 34/r69) — the ONE new env var the builder's gate-build-only lever in cmd/scd/code_gate.go must read.
// Matched purely by string value across the two packages, the same convention this package's own
// sentinel-file constants (codePauseMarker et al.) already use for a gate-build-only seam.
const codeGateProviderEndpointEnv = "SC_CODE_GATE_PROVIDER_ENDPOINT"

// bootFixtureBinaryWithEnv is bootSealedCodeFixture's shape (build -tags gate directly from the repo
// root, exec, poll for .run/address+.run/token) WITHOUT the sealing machinery (mission key, operator
// pubkey) — this gate needs neither, and TestCode's own bootFixtureBinary goes through `just run`'s own
// env plumbing, an indirection this gate does not need since it only has to deliver one extra env var to
// the process it starts directly.
func bootFixtureBinaryWithEnv(t *testing.T, extraEnv ...string) (base, token, runDir string, stop func()) {
	t.Helper()
	root := repoRoot(t)
	dir := t.TempDir()
	runDir = filepath.Join(dir, "run")
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		t.Fatal(err)
	}

	bin := filepath.Join(dir, "scd")
	build := exec.Command("go", "build", "-tags", "gate", "-o", bin, "./cmd/scd")
	build.Dir = root
	build.Env = append(os.Environ(), "CGO_ENABLED=1")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("G-CODEay: build scd -tags gate: %v\n%s", err, out)
	}

	cmd := exec.Command(bin, "--run-dir", runDir)
	cmd.Dir = root
	cmd.Env = append(os.Environ(), extraEnv...)
	logf, logErr := os.Create(filepath.Join(dir, "scd.log"))
	if logErr != nil {
		t.Fatal(logErr)
	}
	cmd.Stdout, cmd.Stderr = logf, logf
	if err := cmd.Start(); err != nil {
		t.Fatalf("G-CODEay: start scd: %v", err)
	}
	stop = func() { _ = cmd.Process.Kill(); _, _ = cmd.Process.Wait() }

	deadline := time.Now().Add(bootBudget)
	for time.Now().Before(deadline) {
		a, e1 := os.ReadFile(filepath.Join(runDir, "address"))
		tk, e2 := os.ReadFile(filepath.Join(runDir, "token"))
		if e1 == nil && e2 == nil && len(a) > 0 && len(tk) > 0 {
			return strings.TrimSpace(string(a)), strings.TrimSpace(string(tk)), runDir, stop
		}
		if cmd.ProcessState != nil && cmd.ProcessState.Exited() {
			b, _ := os.ReadFile(filepath.Join(dir, "scd.log"))
			stop()
			t.Fatalf("G-CODEay: scd exited during boot:\n%s", b)
		}
		time.Sleep(100 * time.Millisecond)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "scd.log"))
	stop()
	t.Fatalf("G-CODEay: scd did not come up within %s.\n%s", bootBudget, b)
	return "", "", "", nil
}

// ayFrozenRequired is D-17's own frozen per-tool `required` list (gates/code/CONTRACT.md D-17 /
// G-CODEat's table) — this gate checks only `required`, not the full `properties` set G-CODEat already
// owns: G-CODEay's own job is proving the schema reaches the wire AT ALL through the real wrapped
// handler path, not re-litigating the shape G-CODEat already gates from a hand-built registry.
var ayFrozenRequired = map[string][]string{
	"list":      {},
	"read":      {"path"},
	"search":    {"query"},
	"edit":      {"ops"},
	"run_check": {"check_id"},
}

func TestGCodeay_RealProviderConstructionCarriesToolSchemasThroughTheWrapper(t *testing.T) {
	srv, captured := apCapture(t)

	base, token, _, stop := bootFixtureBinaryWithEnv(t, codeGateProviderEndpointEnv+"="+srv.URL)
	t.Cleanup(stop)

	workspaceRoot := t.TempDir()
	if err := os.WriteFile(filepath.Join(workspaceRoot, "a.py"), []byte("print('a')\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	regOut := postJSON(t, base, "/v1/code/workspace", token, fmt.Sprintf(`{"path":%q}`, workspaceRoot))
	if regOut.status != 200 {
		t.Fatalf("G-CODEay setup: POST /v1/code/workspace returned %d (body: %s).", regOut.status, regOut.body)
	}

	events := postSSE(t, base, "/v1/code/task", token, `{"task":"gate codeay probe"}`)

	if errs := eventsNamed(events, "error"); len(errs) != 0 {
		t.Fatalf("G-CODEay FAILED (D-C11/24CODE-P50): the task ended in an `error` terminal — %s — the "+
			"exact shape POST /v1/code/task produces when wrapCodeToolsForCheckID drops tool schemas and "+
			"the real provider (inference.NewOllamaCodeProvider) refuses construction. Events: %s",
			summarize(events), summarize(events))
	}

	bodies := captured()
	if len(bodies) != 1 {
		t.Fatalf("G-CODEay FAILED (D-C11/24CODE-P50): want exactly 1 request reaching the fake engine "+
			"endpoint, got %d. The real Code-bound provider, constructed from the registry "+
			"wrapCodeToolsForCheckID actually hands bindCode, never reached the wire at all — either "+
			"D-20's gate-build lever (SC_CODE_GATE_PROVIDER_ENDPOINT) does not exist yet, or it exists and "+
			"NewOllamaCodeProvider refused construction over a schema-less tool before ever dialing out. "+
			"Stream events: %s", len(bodies), summarize(events))
	}

	rawTools, ok := bodies[0]["tools"].([]any)
	if !ok || len(rawTools) == 0 {
		t.Fatalf("G-CODEay FAILED (D-C11/24CODE-P50): the one captured request carries no non-empty "+
			"\"tools\" array: %v", bodies[0])
	}

	seen := map[string]bool{}
	for _, raw := range rawTools {
		entry, _ := raw.(map[string]any)
		fn, _ := entry["function"].(map[string]any)
		name, _ := fn["name"].(string)
		want, ok := ayFrozenRequired[name]
		if !ok {
			t.Fatalf("G-CODEay FAILED: tool %q is not one of the five registered tools this gate knows "+
				"about at all", name)
		}
		seen[name] = true

		params, _ := fn["parameters"].(map[string]any)
		if params == nil {
			t.Fatalf("G-CODEay FAILED (D-C11/24CODE-P50): tool %q reached the wire with no \"parameters\" "+
				"object at all — wrapCodeToolsForCheckID dropped its schema on the way from the real, "+
				"schema-carrying registry into the one bindCode actually uses", name)
		}
		gotReqRaw, _ := params["required"].([]any)
		got := map[string]bool{}
		for _, r := range gotReqRaw {
			if s, ok := r.(string); ok {
				got[s] = true
			}
		}
		for _, field := range want {
			if !got[field] {
				t.Fatalf("G-CODEay FAILED (D-C11/24CODE-P50): tool %q reached the wire with required=%v, "+
					"missing %q from D-17's own frozen table — a dropped/placeholder schema reached the "+
					"real provider construction instead of the real one", name, gotReqRaw, field)
			}
		}
	}
	for name := range ayFrozenRequired {
		if !seen[name] {
			t.Fatalf("G-CODEay FAILED: the registered tool %q never appeared in the captured request's "+
				"tools array at all", name)
		}
	}
}
