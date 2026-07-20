//go:build gate

// Gate G-VERBS-a — the POST product surface (verbs + provision) FAILS AUTH CLOSED, against the
// REAL binary. BUILD-QUEUE.md Phase 2 (verbs) / Phase 4 (provision); docs/07-APP-API.md §2–§3;
// gates/verbs/CONTRACT.md.
//
// Written against docs/07 WITHOUT reading any verb/provision implementation — none exists
// (cmd/agentd absent, no /v1/ask|report|compute|provision handler, run.sh mints no token). These
// gates boot the real binary from a clean clone and are RED until Phase 1 mints .run/token AND the
// POST handlers exist and enforce the token. That is the correct starting state (gates/README.md).
//
// SCOPE — this is the AUTH FLOOR of the write surface, the POST-side complement to gates/wire's
// read-side floor (G-WIRE-a covers GET /v1/roster). docs/07 §2: "every other app read AND VERB
// requires the token." This gate observes ONLY that: a missing/wrong token is refused 401 (never
// 200 fail-open, never 403 — the v1 drift class), and a correct token is admitted (not rejected by
// auth). It does NOT observe the grounded-envelope / SSE anti-laundering substance of the verbs —
// that is a SEPARATE deferred conformance gate blocked on the fixture-injection hole (CONTRACT.md
// §Holes H-verbs-a). A green here is NOT "the verbs work".
package verbs

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// startToAnswer mirrors G0.1/G-L5/G-WIRE's budget: start -> the app-facing surface answering.
const startToAnswer = 10 * time.Second

// The full POST product surface docs/07 §3 binds, every route token-required by docs/07 §2. The
// auth floor is a uniform transport invariant across the whole write surface (verbs AND provision),
// not a per-phase substance — so gating all of it here couples no phase's substance to another
// (contrast /v1/library's last_refreshed, which gates/wire deferred precisely to avoid such
// coupling). The body is irrelevant: auth is enforced BEFORE the handler parses it.
var postRoutes = []struct {
	path string
	body string
}{
	{"/v1/ask", `{"question":"gate auth probe"}`},
	{"/v1/report", `{"request":"gate auth probe"}`},
	{"/v1/compute", `{"question":"gate auth probe"}`},
	{"/v1/provision/ingest", `{}`},
	{"/v1/provision/refresh", `{}`},
	{"/v1/provision/dark", `{}`},
}

// G-VERBS-a — the POST surface FAILS AUTH CLOSED.
//
// For every verb/provision route: a missing token is 401 (never 200 — a 200 without a token is the
// write surface failing OPEN, the L1.1 `available == nil` disease on the MOST sensitive surface: the
// verbs that invoke the model and mutate state); a wrong token is 401; a correct token is admitted
// (not 401, not 403 — the v1 "surface that 403'd" class). Both halves: without the accept half, a
// handler that 401s EVERYTHING would pass "refuses the anonymous request" while being broken.
func TestGVerbsA_AuthFailsClosed(t *testing.T) {
	base, token := bootRealBinary(t)

	for _, r := range postRoutes {
		// REJECT half — no token: MUST be 401. A 200 is FAIL-OPEN; a 403 is the v1 drift class;
		// anything else (incl. a 404 from an unbuilt route) is not the declared floor -> RED.
		noTok, err := post(base, r.path, "", r.body)
		if err != nil {
			t.Fatalf("G-VERBS-a FAILED: unauthed POST %s errored at the transport level: %v", r.path, err)
		}
		drain(noTok)
		if noTok.StatusCode == http.StatusOK {
			t.Fatalf("G-VERBS-a FAILED: unauthed POST %s returned 200 — the write surface FAILED OPEN.\n"+
				"docs/07 §2 requires the per-run token on every verb; a verb answering without it is\n"+
				"unauthenticated (fail-open, like L1.1's `available == nil`), and it invokes the model\n"+
				"and can mutate state.", r.path)
		}
		if noTok.StatusCode == http.StatusForbidden {
			t.Fatalf("G-VERBS-a FAILED: unauthed POST %s returned 403 — the v1 defect verbatim (docs/07 §2\n"+
				"reserves the honest failure for a missing token as a legible 401, not a 403).", r.path)
		}
		if noTok.StatusCode != http.StatusUnauthorized {
			t.Fatalf("G-VERBS-a FAILED: unauthed POST %s returned %d, want 401 (legible, re-read .run/token).\n"+
				"Until Phase 1 mints the token and the handler enforces it, this is correctly RED.",
				r.path, noTok.StatusCode)
		}

		// REJECT half — wrong token: also 401.
		wrongTok, err := post(base, r.path, "definitely-not-the-token", r.body)
		if err != nil {
			t.Fatalf("G-VERBS-a FAILED: wrong-token POST %s errored at the transport level: %v", r.path, err)
		}
		drain(wrongTok)
		if wrongTok.StatusCode != http.StatusUnauthorized {
			t.Fatalf("G-VERBS-a FAILED: POST %s with a WRONG token returned %d, want 401.", r.path, wrongTok.StatusCode)
		}

		// ACCEPT half — correct token: auth ADMITS the request (not 401, not 403). We assert only
		// that auth let it through; the verb's substance (a grounded SSE envelope) is the DEFERRED
		// conformance gate (CONTRACT.md §Holes H-verbs-a), so a 2xx/4xx/5xx from the not-yet-wired
		// handler all satisfy THIS gate — only an auth rejection fails it. A well-behaved SSE
		// handler flushes status+headers before any model work, so this needs no fixture model.
		authed, err := post(base, r.path, token, r.body)
		if err != nil {
			t.Fatalf("G-VERBS-a FAILED: authed POST %s did not return response headers within %s: %v\n"+
				"A verb must answer an AUTHED request's headers promptly (docs/07 §3 streams; headers\n"+
				"flush before the body), not hang.", r.path, startToAnswer, err)
		}
		drain(authed)
		if authed.StatusCode == http.StatusUnauthorized || authed.StatusCode == http.StatusForbidden {
			t.Fatalf("G-VERBS-a FAILED: authed POST %s returned %d — auth rejected a request bearing the\n"+
				"current .run/token. The token from `just run` must be admitted (docs/07 §2); a blanket\n"+
				"reject makes the missing-token 401 meaningless.", r.path, authed.StatusCode)
		}
	}
}

// --- harness (self-contained; mirrors gates/wire's proven real-binary idiom) ------------------

// bootRealBinary clones HEAD, `just run`s it, and returns the base URL AND the per-run token. A
// clean clone, not the working tree: an uncommitted file that makes the surface work is exactly the
// drift this exam exists to catch (gates/D0/g01_clean_clone_test.go).
func bootRealBinary(t *testing.T) (base, token string) {
	t.Helper()
	root := repoRoot(t)
	clone := filepath.Join(t.TempDir(), "clone")
	if out, err := runIn(t, root, "git", "clone", "--quiet", "--no-hardlinks", root, clone); err != nil {
		t.Fatalf("G-VERBS: git clone failed: %v\n%s", err, out)
	}
	if out, err := runIn(t, clone, "just", "run"); err != nil {
		t.Fatalf("G-VERBS: `just run` did not succeed from a clean clone.\n%s", out)
	}
	t.Cleanup(func() { _, _ = runIn(t, clone, "just", "run-stop") })

	base = strings.TrimSpace(readRunFile(t, clone, "address"))
	if base == "" {
		t.Fatal("G-VERBS: .run/address is empty after `just run` (docs/05 §4 requires it).")
	}
	// docs/07 §2: `just run` mints .run/token. Its absence is a legitimate RED before Phase 1.
	token = strings.TrimSpace(readRunFile(t, clone, "token"))
	if token == "" {
		t.Fatal("G-VERBS: .run/token missing/empty after `just run`. docs/07 §2 requires a per-run token —\n" +
			"until Phase 1 mints it, this gate is correctly RED.")
	}
	return base, token
}

func readRunFile(t *testing.T, clone, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(clone, ".run", name))
	if err != nil {
		t.Fatalf("G-VERBS: .run/%s missing after `just run` (%v).", name, err)
	}
	return string(b)
}

// httpClient bounds every request so an unbuilt/hung handler fails loudly rather than blocking the
// exam. Headers (hence the status code) return before the SSE body streams, so this reads status
// without waiting for a terminal event.
var httpClient = &http.Client{Timeout: startToAnswer}

// post issues a POST with an optional bearer token. Empty token => no Authorization header.
func post(base, path, token, body string) (*http.Response, error) {
	req, err := http.NewRequest(http.MethodPost, strings.TrimRight(base, "/")+path, strings.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return httpClient.Do(req) //nolint:gosec // loopback address from .run/address
}

// drain closes the body after discarding it, so a keep-alive connection is reusable and nothing hangs.
func drain(r *http.Response) {
	if r == nil {
		return
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(r.Body, 1<<16))
	r.Body.Close()
}

func runIn(t *testing.T, dir string, name string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	return string(out), err
}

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
			t.Fatal(fmt.Errorf("go.mod not found walking up from cwd"))
		}
		dir = parent
	}
}
