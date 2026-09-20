//go:build livegate

package l13

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}

func run(t *testing.T, name string, args ...string) {
	t.Helper()
	if out, err := exec.Command(name, args...).CombinedOutput(); err != nil {
		t.Fatalf("%s %v: %v\n%s", name, args, err, out)
	}
}

// bootRealStack brings the whole stack up with the given loadout and returns the base URL.
//
// BUILDER DEPENDENCY (docs/08 §2, this contract): `just run` must accept the loadout path via
// SC_LOADOUT and wire the production NewOllamaProvider (not the //go:build gate fixture provider).
// Until that exists this livegate is red — which is the correct state, not a defect.
func bootRealStack(t *testing.T, root, loadout string) string {
	t.Helper()
	cmd := exec.Command("just", "run")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "SC_LOADOUT="+loadout, "SC_LIVE=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("just run (SC_LOADOUT=%s): %v\n%s", loadout, err, out)
	}
	t.Cleanup(func() {
		stop := exec.Command("just", "run-stop")
		stop.Dir = root
		_ = stop.Run()
	})

	b, err := os.ReadFile(filepath.Join(root, ".run", "address"))
	if err != nil {
		t.Fatalf("no .run/address after just run: %v", err)
	}
	return strings.TrimSpace(string(b))
}

// postAskRaw POSTs /v1/ask with the per-run bearer token (docs/07 §2) and returns status + body.
func postAskRaw(t *testing.T, base, q string) (int, string) {
	t.Helper()
	root := repoRoot(t)
	tok, err := os.ReadFile(filepath.Join(root, ".run", "token"))
	if err != nil {
		t.Fatalf("no .run/token after just run (docs/07 §2 auth): %v", err)
	}

	body, _ := json.Marshal(map[string]any{"question": q})
	req, _ := http.NewRequest(http.MethodPost, base+"/v1/ask", strings.NewReader(string(body)))
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(string(tok)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("POST /v1/ask: %v", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(raw)
}

// pointLoadoutAtTag rewrites the reason-model entry to resolve to `tag`, keeping the GENUINE
// attested digest. That is the swap setup: attest the reason model's digest, then make the tag
// serve other weights (G1.3b). Returns the path to a temp loadout.
//
// BUILDER DEPENDENCY: the loadout schema's field naming is finalised by provisioning; this reads
// the reason-model entry and sets its ollama tag. If the field name differs, the gate is red and
// the builder hands back the exact schema — the reviewer re-freezes it here.
func pointLoadoutAtTag(t *testing.T, loadout, tag string) string {
	t.Helper()
	b, err := os.ReadFile(loadout)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatalf("loadout is not JSON: %v", err)
	}
	entries, _ := doc["entries"].([]any)
	found := false
	for _, e := range entries {
		m, _ := e.(map[string]any)
		if m["name"] == "reason-model" {
			m["ollama_tag"] = tag // the field the provider opens(); digest stays genuine
			found = true
		}
	}
	if !found {
		t.Fatal("loadout has no reason-model entry to point at the probe tag")
	}
	out, _ := json.Marshal(doc)
	p := filepath.Join(t.TempDir(), "loadout-swapped.json")
	if err := os.WriteFile(p, out, 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}
