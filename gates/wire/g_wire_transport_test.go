//go:build gate

// Gates G-WIRE-a … G-WIRE-d — the app↔agent TRANSPORT FLOOR, against the REAL binary.
// BUILD-QUEUE.md Phase 1; docs/07-APP-API.md §1–§3, §5; gates/wire/CONTRACT.md.
//
// Written against docs/07 WITHOUT reading any Phase-1 implementation — none exists yet
// (cmd/agentd absent, api/wire empty, the read endpoints unbuilt). These gates boot the real
// binary from a clean clone and will be RED until Phase 1 serves the surface. That is the
// correct starting state (gates/README.md), not a bug.
//
// Floor only: auth fails closed, one wire version (no drift), loopback-only, read shapes decode.
// The verbs (/v1/ask, /v1/report, /v1/compute) and the streaming anti-laundering rule are Phase
// 2/3, gated elsewhere. A green here is NOT "the API is done" (CONTRACT.md).
package wire

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// startToAnswer mirrors G0.1/G-L5's budget: start -> the app-facing surface answering.
const startToAnswer = 10 * time.Second

// authedProductRead is a manifest-governed read that requires the token. Any of the Phase-1 read
// surfaces would do; roster is the smallest stable one.
const authedProductRead = "/v1/roster"

// G-WIRE-a — auth is ENFORCED and FAILS CLOSED.
//
// An authed product read is 200; an unauthed one is 401 (never 200 — a 200 without a token is the
// auth surface failing open, the L1.1 `available == nil` disease in a new place); an authed read
// is never 403 (the v1 "surface that 403'd" class).
func TestGWireA_AuthFailsClosed(t *testing.T) {
	base, token := bootRealBinary(t)

	// Poll the AUTHED read until the daemon answers within budget.
	resp := pollUntilAnswer(t, base, authedProductRead, token, "G-WIRE-a")
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusForbidden {
		t.Fatalf("G-WIRE-a FAILED: authed read %s returned 403 — the v1 defect verbatim (a surface the app\n"+
			"cannot get past). A token-bearing read must never 403 (docs/07 §2).", authedProductRead)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("G-WIRE-a FAILED: authed read %s returned %d, want 200.", authedProductRead, resp.StatusCode)
	}

	// No token: must be 401. A 200 here is FAIL-OPEN — the whole point of "auth now".
	unauth, err := do(base, authedProductRead, "")
	if err != nil {
		t.Fatalf("G-WIRE-a FAILED: unauthed read %s errored at the transport level: %v", authedProductRead, err)
	}
	unauth.Body.Close()
	if unauth.StatusCode == http.StatusOK {
		t.Fatalf("G-WIRE-a FAILED: unauthed read %s returned 200 — auth FAILED OPEN. docs/07 §2 requires the\n"+
			"per-run token; a surface answering without it is unauthenticated (fail-open, like L1.1's\n"+
			"`available == nil`).", authedProductRead)
	}
	if unauth.StatusCode != http.StatusUnauthorized {
		t.Fatalf("G-WIRE-a FAILED: unauthed read %s returned %d, want 401 (legible, re-read .run/token).\n"+
			"A missing token is the one honest 401 case (docs/07 §2); anything else is not the declared floor.",
			authedProductRead, unauth.StatusCode)
	}

	// Wrong token: also 401.
	wrong, err := do(base, authedProductRead, "definitely-not-the-token")
	if err != nil {
		t.Fatalf("G-WIRE-a FAILED: wrong-token read errored at the transport level: %v", err)
	}
	wrong.Body.Close()
	if wrong.StatusCode != http.StatusUnauthorized {
		t.Fatalf("G-WIRE-a FAILED: read with a WRONG token returned %d, want 401.", wrong.StatusCode)
	}

	// The liveness carve-out (CONTRACT.md amendment): /v1/status answers 200 WITHOUT a token.
	// G-L5a owns its shape; here we only assert it is NOT put behind auth.
	status, err := do(base, "/v1/status", "")
	if err != nil {
		t.Fatalf("G-WIRE-a FAILED: /v1/status errored at the transport level: %v", err)
	}
	status.Body.Close()
	if status.StatusCode == http.StatusUnauthorized || status.StatusCode == http.StatusForbidden {
		t.Fatalf("G-WIRE-a FAILED: /v1/status returned %d — the liveness surface must stay UNAUTHENTICATED\n"+
			"(CONTRACT.md amendment: the health dot and recovery shell need it before the app reads a token).",
			status.StatusCode)
	}
}

// G-WIRE-b — ONE wire version; drift is not representable.
//
// /v1/wire serves the manifest and it declares its own version; every manifest-governed response
// carries X-Wire-Version equal to that version. A disagreement is the v1 client-drift defect made
// observable.
func TestGWireB_OneWireVersion(t *testing.T) {
	base, token := bootRealBinary(t)

	wireResp := pollUntilAnswer(t, base, "/v1/wire", token, "G-WIRE-b")
	manifestBody, err := io.ReadAll(wireResp.Body)
	wireResp.Body.Close()
	if err != nil {
		t.Fatalf("G-WIRE-b FAILED: reading /v1/wire: %v", err)
	}
	if wireResp.StatusCode != http.StatusOK {
		t.Fatalf("G-WIRE-b FAILED: /v1/wire returned %d, want 200.", wireResp.StatusCode)
	}

	var manifest struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(manifestBody, &manifest); err != nil {
		t.Fatalf("G-WIRE-b FAILED: /v1/wire body is not a JSON object with a version field: %v\nbody: %s",
			err, manifestBody)
	}
	if strings.TrimSpace(manifest.Version) == "" {
		t.Fatalf("G-WIRE-b FAILED: the manifest declares an empty version. docs/07 §1: content-derived, never blank.")
	}
	if h := wireResp.Header.Get("X-Wire-Version"); h != manifest.Version {
		t.Fatalf("G-WIRE-b FAILED: /v1/wire's X-Wire-Version header %q disagrees with the manifest's own\n"+
			"version %q — the server's two views of the contract already differ.", h, manifest.Version)
	}

	// Every manifest-governed response agrees with the manifest's version.
	for _, path := range []string{authedProductRead, "/v1/library", "/v1/transparency"} {
		r, err := do(base, path, token)
		if err != nil {
			t.Fatalf("G-WIRE-b FAILED: %s errored at the transport level: %v", path, err)
		}
		h := r.Header.Get("X-Wire-Version")
		r.Body.Close()
		if h != manifest.Version {
			t.Fatalf("G-WIRE-b FAILED: %s advertises X-Wire-Version %q but the served manifest is %q.\n"+
				"docs/07 §1: a single source of truth — the client cannot be allowed to drift, so the server\n"+
				"must not either.", path, h, manifest.Version)
		}
	}
}

// G-WIRE-c — the app-facing surface is bound LOOPBACK-ONLY (docs/05 §4). Same observation as G-L5b.
func TestGWireC_LoopbackOnly(t *testing.T) {
	base, _ := bootRealBinary(t)

	u, err := url.Parse(base)
	if err != nil {
		t.Fatalf("G-WIRE-c FAILED: .run/address is not a parseable URL: %q (%v)", base, err)
	}
	host, port := u.Hostname(), u.Port()
	if port == "" {
		t.Fatalf("G-WIRE-c FAILED: .run/address advertises no port: %q.", base)
	}
	if host != "localhost" {
		ip := net.ParseIP(host)
		if ip == nil {
			t.Fatalf("G-WIRE-c FAILED: advertised host %q is neither a loopback literal nor \"localhost\".", host)
		}
		if !ip.IsLoopback() {
			t.Fatalf("G-WIRE-c FAILED: advertised host %q is not loopback. docs/05 §4: never 0.0.0.0.", host)
		}
	}
	probed := 0
	for _, ip := range routableIPv4s() {
		probed++
		addr := net.JoinHostPort(ip, port)
		if c, derr := net.DialTimeout("tcp", addr, 400*time.Millisecond); derr == nil {
			c.Close()
			t.Fatalf("G-WIRE-c FAILED: the app-facing port answered on %s — an OFF-BOX address (wildcard bind).", addr)
		}
	}
	if probed == 0 {
		t.Logf("G-WIRE-c: no routable non-loopback IPv4 here — the active off-box probe did not run\n" +
			"(CONTRACT.md §Holes H-wire-b). The advertised-host loopback check still held.")
	}
}

// G-WIRE-d — the read surfaces DECODE to their documented required-key shapes (docs/07 §3).
// Required keys, not a closed set: extra fields are allowed so the surface can grow.
func TestGWireD_ReadShapesDecode(t *testing.T) {
	base, token := bootRealBinary(t)
	// Ensure the daemon is answering before the shape assertions.
	pollUntilAnswer(t, base, authedProductRead, token, "G-WIRE-d").Body.Close()

	// Required keys, not a closed set. Each key below is sourceable from CURRENT built data:
	//   roster       <- router.Entry (Name/Capability/Tier/Origin/Resident all exist, router.go)
	//   transparency <- envelope.Envelope json tags (id/time/kind/class/producer all exist)
	//   library      <- corpus provenance is the ONLY key the store exposes today (corpus_chunk).
	//                   The fuller Library shape docs/02 §D-L5 mandates (source, last_refreshed) is
	//                   completed by PROVISIONING (BUILD-QUEUE Phase 4 stamps last_refreshed at
	//                   ingest); gating it here would couple Phase 1 to Phase 4. So Phase 1 gates
	//                   only the certainly-sourceable floor: every onboard row carries provenance.
	cases := []struct {
		path     string
		required []string
	}{
		{"/v1/roster", []string{"name", "capability", "tier", "origin", "resident"}},
		{"/v1/library", []string{"provenance"}},
		{"/v1/transparency", []string{"id", "time", "kind", "class", "producer"}},
	}
	for _, c := range cases {
		r, err := do(base, c.path, token)
		if err != nil {
			t.Fatalf("G-WIRE-d FAILED: %s errored at the transport level: %v", c.path, err)
		}
		body, _ := io.ReadAll(r.Body)
		r.Body.Close()
		if r.StatusCode != http.StatusOK {
			t.Fatalf("G-WIRE-d FAILED: %s returned %d, want 200.", c.path, r.StatusCode)
		}
		var arr []map[string]json.RawMessage
		if err := json.Unmarshal(body, &arr); err != nil {
			t.Fatalf("G-WIRE-d FAILED: %s did not decode to a JSON array of objects (docs/07 §3): %v\nbody: %s",
				c.path, err, body)
		}
		if len(arr) == 0 {
			// An empty array is a legitimate state (empty library, empty log). Shape cannot be
			// asserted on zero rows; log rather than fail (a silent skip must not read as coverage).
			t.Logf("G-WIRE-d: %s returned an empty array — shape not asserted on zero rows.", c.path)
			continue
		}
		for _, key := range c.required {
			if _, ok := arr[0][key]; !ok {
				t.Fatalf("G-WIRE-d FAILED: %s objects are missing required key %q (docs/07 §3). The chrome\n"+
					"cannot render a shape it cannot parse.", c.path, key)
			}
		}
	}
}

// --- harness ---------------------------------------------------------------------------------

// bootRealBinary clones HEAD, `just run`s it, and returns the base URL AND the per-run token.
// A clean clone, not the working tree: an uncommitted file that makes the surface work is exactly
// the drift this exam exists to catch (gates/D0/g01_clean_clone_test.go).
func bootRealBinary(t *testing.T) (base, token string) {
	t.Helper()
	root := repoRoot(t)
	clone := filepath.Join(t.TempDir(), "clone")
	if out, err := runIn(t, root, "git", "clone", "--quiet", "--no-hardlinks", root, clone); err != nil {
		t.Fatalf("G-WIRE: git clone failed: %v\n%s", err, out)
	}
	if out, err := runIn(t, clone, "just", "run"); err != nil {
		t.Fatalf("G-WIRE: `just run` did not succeed from a clean clone.\n%s", out)
	}
	t.Cleanup(func() { _, _ = runIn(t, clone, "just", "run-stop") })

	base = strings.TrimSpace(readRunFile(t, clone, "address"))
	if base == "" {
		t.Fatal("G-WIRE: .run/address is empty after `just run` (docs/05 §4 requires it).")
	}
	// docs/07 §2: `just run` mints .run/token. Its absence is a legitimate RED before Phase 1.
	token = strings.TrimSpace(readRunFile(t, clone, "token"))
	if token == "" {
		t.Fatal("G-WIRE: .run/token missing/empty after `just run`. docs/07 §2 requires a per-run token —\n" +
			"until Phase 1 mints it, this gate is correctly RED.")
	}
	return base, token
}

func readRunFile(t *testing.T, clone, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(clone, ".run", name))
	if err != nil {
		t.Fatalf("G-WIRE: .run/%s missing after `just run` (%v).", name, err)
	}
	return string(b)
}

// do issues a GET with an optional bearer token. Empty token => no Authorization header.
func do(base, path, token string) (*http.Response, error) {
	req, err := http.NewRequest(http.MethodGet, strings.TrimRight(base, "/")+path, nil)
	if err != nil {
		return nil, err
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return http.DefaultClient.Do(req) //nolint:gosec // loopback address from .run/address
}

// pollUntilAnswer retries an authed GET until the daemon returns any HTTP response within budget.
func pollUntilAnswer(t *testing.T, base, path, token, gate string) *http.Response {
	t.Helper()
	deadline := time.Now().Add(startToAnswer)
	var lastErr error
	for time.Now().Before(deadline) {
		if r, err := do(base, path, token); err == nil {
			return r
		} else {
			lastErr = err
		}
		time.Sleep(200 * time.Millisecond)
	}
	t.Fatalf("%s FAILED: %s never answered within %s. last: %v", gate, path, startToAnswer, lastErr)
	return nil // unreachable
}

func routableIPv4s() []string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return nil
	}
	var out []string
	for _, a := range addrs {
		ipnet, ok := a.(*net.IPNet)
		if !ok {
			continue
		}
		if ip4 := ipnet.IP.To4(); ip4 != nil && !ip4.IsLoopback() && !ip4.IsUnspecified() {
			out = append(out, ip4.String())
		}
	}
	return out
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
