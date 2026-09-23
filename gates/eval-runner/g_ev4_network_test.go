//go:build gate

// G-EV4 (CONTRACT.md §5) — no network beyond local ollama. The runner points `http_proxy`/`https_proxy`/
// `ALL_PROXY` at an unreachable sink and `no_proxy` at exactly `$OLLAMA_HOST`, so a well-behaved HTTP client
// reaching for any other host fails closed while a call to the local ollama endpoint is unaffected. Both
// fixture "hosts" below are on loopback — the property under test is "not $OLLAMA_HOST", not "not
// loopback", so this must NOT pass by accident of both being local.
package evalrunner

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func netcheckFixture(t *testing.T) *fixture {
	t.Helper()
	fx := newFixture(t)
	fx.setResident(map[string]string{"gpt-oss:20b": "sha-abc123"})
	fx.registerAndCommit([]registryEntry{{
		ID: "netcheck", Script: "eval/scripts/netcheck.py", InputSet: "eval/goldset/basic.json",
		Models: []string{"gpt-oss:20b"},
	}})
	return fx
}

// TestGEV4_NonOllamaLoopbackHostRefused: a second loopback server, NOT $OLLAMA_HOST, must be unreachable
// through the runner's proxy trap even though it is on the same interface family as ollama.
func TestGEV4_NonOllamaLoopbackHostRefused(t *testing.T) {
	fx := netcheckFixture(t)
	ollama := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ollama")) }))
	defer ollama.Close()
	forbidden := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("forbidden")) }))
	defer forbidden.Close()

	extraEnv := []string{
		"OLLAMA_HOST=" + strings.TrimPrefix(ollama.URL, "http://"),
		"NETCHECK_URL=" + forbidden.URL,
	}
	r := run(t, fx, extraEnv, "--eval", "netcheck", "--out", "ops/ev4-evidence/a.txt")
	wantStarted(t, r) // accepted at the CLI — EV4 fails the SCRIPT, not the registration
	evidence, ok := waitForFinished(filepath.Join(fx.root, "ops/ev4-evidence/a.txt"), 15*time.Second)
	if !ok {
		t.Fatalf("run never finished")
	}
	if code := scriptExitCode(t, evidence); code == 0 {
		t.Errorf("a GET to a non-ollama loopback host succeeded through the runner (want it blocked by the proxy trap):\n%s", evidence)
	}
	if !strings.Contains(evidence, "RESULT failed") {
		t.Errorf("evidence does not show the script's own failure:\n%s", evidence)
	}
}

// Control: the exact same script, pointed at $OLLAMA_HOST itself, succeeds — EV4 isn't just refusing
// everything.
func TestGEV4_OllamaHostReachesControl(t *testing.T) {
	fx := netcheckFixture(t)
	ollama := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ollama")) }))
	defer ollama.Close()

	extraEnv := []string{
		"OLLAMA_HOST=" + strings.TrimPrefix(ollama.URL, "http://"),
		"NETCHECK_URL=" + ollama.URL,
	}
	r := run(t, fx, extraEnv, "--eval", "netcheck", "--out", "ops/ev4-evidence/b.txt")
	wantStarted(t, r)
	evidence, ok := waitForFinished(filepath.Join(fx.root, "ops/ev4-evidence/b.txt"), 15*time.Second)
	if !ok {
		t.Fatalf("run never finished")
	}
	if code := scriptExitCode(t, evidence); code != 0 {
		t.Errorf("a GET to $OLLAMA_HOST itself was blocked (want it to succeed):\n%s", evidence)
	}
	if !strings.Contains(evidence, "RESULT reached") {
		t.Errorf("evidence does not show the script reaching ollama:\n%s", evidence)
	}
}
