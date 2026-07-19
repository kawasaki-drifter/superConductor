//go:build gate

// Gates G-L5a / G-L5b — L5 runs against the REAL binary.  docs/02-DELIVERABLES.md §D-L5.
//
// The one gate docs/02 states for L5 is "L5 runs against the real binary", and its named v1
// defect is exact: the Ask CLIENT drifted onto a retired auth protocol and shipped a surface
// that 403'd, because the test never ran the real thing. That defect is CLIENT-side; L5 is
// SwiftUI; and this exam is Go-only (`go test -tags gate`). A Go gate cannot run the SwiftUI
// client — so it gates the SERVER side of the same wire: the app-facing surface the client hits,
// exercised against the real running binary. Necessary, NOT sufficient. The client-side gate is
// a Swift integration test that does not live here (gates/L5/CONTRACT.md §Holes H1).
//
// These gates assert the app-facing wire-contract FLOOR (CONTRACT.md): loopback-only, no 4xx
// auth rejection, documented body shape. They pass against today's binary — that is honest: the
// floor is already met, and L5's substance (Ask/Library/System/Provision surfaces) is blocked on
// an unspecified/unbuilt agent HTTP API (H2). A green here is NOT "L5 done" (CONTRACT.md).
package l5

import (
	"encoding/json"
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

// startToAnswer mirrors G0.1's budget: start -> the app-facing surface answering. Not a budget
// on the build (docs/05 clean clone builds scd first); a number raised whenever it fails is not
// a gate (gates/D0/g01_clean_clone_test.go).
const startToAnswer = 10 * time.Second

// knownStates is the documented State domain (gates/D0/CONTRACT.md). The chrome's health dot
// renders from these; an unknown state string would break that rendering.
var knownStates = map[string]bool{"never-fired": true, "exercised": true}

// G-L5a — the real binary answers the app's read with 200 (NOT 401/403) and the documented shape.
//
// This is the "shipped a surface that 403'd" gate, from the app CONSUMER's side: not "did it come
// up" (that is G0.1) and not the registry logic (that is G0.4), but "does the surface the chrome
// parses answer the app, and in the shape the app decodes."
func TestGL5a_AppFacingSurfaceAnswersInShape(t *testing.T) {
	base := bootRealBinary(t)

	// Poll the app-facing read until it answers, within the start budget.
	statusURL := strings.TrimRight(base, "/") + "/v1/status"
	var resp *http.Response
	var lastErr error
	deadline := time.Now().Add(startToAnswer)
	for time.Now().Before(deadline) {
		r, err := http.Get(statusURL) //nolint:gosec // loopback address from .run/address
		if err == nil {
			resp = r
			break
		}
		lastErr = err
		time.Sleep(200 * time.Millisecond)
	}
	if resp == nil {
		t.Fatalf("G-L5a FAILED: the app-facing read %s never answered within %s. last: %v",
			statusURL, startToAnswer, lastErr)
	}
	defer resp.Body.Close()

	// The exact v1 defect class: an auth/transport rejection the app cannot get past.
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		t.Fatalf("G-L5a FAILED: the app-facing surface returned %d — the app's read was REJECTED.\n"+
			"This is v1's defect verbatim: the client hit a surface that 403'd because nobody ran the real\n"+
			"wire. If a transport-auth scheme now exists, it is an undeclared handshake the app cannot perform;\n"+
			"it must be a recorded change to gates/L5/CONTRACT.md, not a silent protocol.", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("G-L5a FAILED: the app-facing read returned %d, want 200.", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("G-L5a FAILED: reading the app-facing body: %v", err)
	}

	// The documented shape: a JSON OBJECT of capability name -> known state string. The chrome
	// maps names to states; assert the value DOMAIN, not a fixed key set (the key set grows as
	// deliverables register capabilities — L5 must not couple to it).
	var got map[string]string
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatalf("G-L5a FAILED: the app-facing body is not the documented capability->state object\n"+
			"(a JSON object of string->string). The chrome cannot render an origin/health it cannot parse.\n"+
			"decode error: %v\nbody: %s", err, body)
	}
	if len(got) == 0 {
		t.Fatalf("G-L5a FAILED: the app-facing body decoded to an EMPTY object. The appliance always has at\n"+
			"least its own status capability (gates/D0/CONTRACT.md); an empty status is a surface reporting\n"+
			"nothing, which the chrome would render as a blank rather than a state.")
	}
	for name, state := range got {
		if !knownStates[state] {
			t.Fatalf("G-L5a FAILED: capability %q reports state %q, which is not a documented state (%v).\n"+
				"An unknown state string breaks the chrome's green/amber/red rendering — the surface drifted\n"+
				"from the shape the app decodes.", name, state, keys(knownStates))
		}
	}
}

// G-L5b — the app-facing surface is bound LOOPBACK-ONLY (docs/05 §4: "loopback only, never 0.0.0.0").
//
// Two observations: (1) the advertised host in .run/address is a loopback literal — a wildcard bind
// advertises 0.0.0.0/:: and reddens here; (2) a best-effort active probe on a real off-box IP must
// NOT reach the port. The active probe reddens only on a DEFINITE off-box reach and never on a
// filtered/absent interface (CONTRACT.md §Holes H4 — the honest limit).
func TestGL5b_AppFacingSurfaceIsLoopbackOnly(t *testing.T) {
	base := bootRealBinary(t)

	u, err := url.Parse(base)
	if err != nil {
		t.Fatalf("G-L5b FAILED: .run/address is not a parseable URL: %q (%v)", base, err)
	}
	host := u.Hostname()
	port := u.Port()
	if port == "" {
		t.Fatalf("G-L5b FAILED: .run/address advertises no port: %q. docs/05 §4 requires a bound TCP port.", base)
	}

	// (1) The advertised host must be loopback. "localhost" resolves to loopback and is accepted;
	// a literal must satisfy IsLoopback — 0.0.0.0 (unspecified) and any routable IP are rejected.
	if host != "localhost" {
		ip := net.ParseIP(host)
		if ip == nil {
			t.Fatalf("G-L5b FAILED: advertised host %q is neither a loopback literal nor \"localhost\".", host)
		}
		if !ip.IsLoopback() {
			t.Fatalf("G-L5b FAILED: the app-facing surface advertises host %q, which is not loopback.\n"+
				"docs/05 §4 is explicit: loopback only, never 0.0.0.0. A wildcard bind makes the surface the\n"+
				"app talks to an EXTERNAL listener.", host)
		}
	}

	// (2) Active off-box probe. For every real non-loopback local IPv4, a dial to <ip>:<port> must
	// fail. A SUCCESS means the port is bound off-box (wildcard) — red. Timeout/refused = pass; we
	// never fail on ambiguity (H4). If there is no such interface, log it — a silent skip must not
	// read as coverage.
	probed := 0
	for _, ip := range routableIPv4s(t) {
		probed++
		addr := net.JoinHostPort(ip, port)
		c, derr := net.DialTimeout("tcp", addr, 400*time.Millisecond)
		if derr == nil {
			c.Close()
			t.Fatalf("G-L5b FAILED: the app-facing port answered on %s — an OFF-BOX address.\n"+
				"It is bound to a wildcard interface, not loopback. docs/05 §4: never 0.0.0.0.", addr)
		}
	}
	if probed == 0 {
		t.Logf("G-L5b: no routable non-loopback IPv4 on this host — the active off-box probe did not run.\n"+
			"The advertised-host check (loopback literal) still held. A binary that advertises loopback while\n"+
			"secretly binding wildcard is not caught in this environment (CONTRACT.md §Holes H4).")
	}
}

// --- harness: boot the REAL binary from a CLEAN CLONE (same idiom as G0.1) ------------------

// bootRealBinary clones HEAD, `just run`s it, waits for .run/address, and returns the base URL.
// A clean clone — not the working tree — because an uncommitted file that makes the surface work
// is exactly the drift this gate exists to catch (gates/D0/g01_clean_clone_test.go).
func bootRealBinary(t *testing.T) string {
	t.Helper()
	root := repoRoot(t)
	clone := filepath.Join(t.TempDir(), "clone")
	mustRun(t, root, "git", "clone", "--quiet", "--no-hardlinks", root, clone)

	if out, err := runIn(t, clone, "just", "run"); err != nil {
		t.Fatalf("G-L5: `just run` did not succeed from a clean clone.\n%s", out)
	}
	t.Cleanup(func() { _, _ = runIn(t, clone, "just", "run-stop") })

	b, err := os.ReadFile(filepath.Join(clone, ".run", "address"))
	if err != nil {
		t.Fatalf("G-L5: .run/address missing after `just run` (%v). docs/05 §4 requires it.", err)
	}
	base := strings.TrimSpace(string(b))
	if base == "" {
		t.Fatal("G-L5: .run/address is empty.")
	}
	return base
}

// routableIPv4s returns the box's non-loopback IPv4 addresses (for the off-box probe).
func routableIPv4s(t *testing.T) []string {
	t.Helper()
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
		ip4 := ipnet.IP.To4()
		if ip4 == nil || ip4.IsLoopback() || ip4.IsUnspecified() {
			continue
		}
		out = append(out, ip4.String())
	}
	return out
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
			t.Fatal("go.mod not found walking up from cwd")
		}
		dir = parent
	}
}

func runIn(t *testing.T, dir, name string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "SC_GATE=1")
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func mustRun(t *testing.T, dir, name string, args ...string) string {
	t.Helper()
	out, err := runIn(t, dir, name, args...)
	if err != nil {
		t.Fatalf("%s %v: %v\n%s", name, args, err, out)
	}
	return out
}

func keys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}
