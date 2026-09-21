//go:build gate

// Gate G-L57-e — the L5.7 System surface's READ-ONLY floor. docs/design/L5.7-unified-shell.md P8;
// gates/L5.7/CONTRACT.md.
//
// P8 says "No control on this surface mutates anything." That is a claim about the SwiftUI client's
// behaviour (a HOLE — gates/L5.7/CONTRACT.md H-L57-0), but a shell that never SENDS a mutating request
// is only half the property: if the routes it reads would also ACCEPT a mutation, the "read-only" claim
// rests entirely on the client never making a mistake, which is exactly the kind of assumption the seam
// mandate (docs/03-METHOD.md §3) says must be gated, not trusted. This gate observes the other half: the
// wire itself refuses to be mutated through System's own reads.
//
// Written against docs/design/L5.7-unified-shell.md WITHOUT reading any L5.7 implementation — none
// exists. Boots the real binary from a clean clone (the gates/wire/gates/L5 idiom) and is expected RED
// at HEAD: cmd/scd/main.go's mux.HandleFunc registrations for /v1/status, /v1/roster, /v1/library, and
// /v1/transparency carry no method restriction today, so a POST is not rejected. That is the correct
// starting state, not a bug in this gate.
package l57

import (
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const startToAnswer = 10 * time.Second

// systemBackingReads is exactly the route set P8's System surface reads (docs/design/L5.7-unified-shell.md
// P8: "Custody / Network / Tripwire / Build cards; the loadout as a table ...; the integrity checks").
// /v1/status is the tokenless liveness carve-out (docs/07 §2) and is included because P8 explicitly lists
// a Custody/Network/Tripwire card sourced from it; the other three are the authenticated product reads
// docs/07 §3 documents for roster/library/transparency.
var systemBackingReads = []string{"/v1/status", "/v1/roster", "/v1/library", "/v1/transparency"}

func TestGL57e_SystemSurfaceReadsRefuseMutation(t *testing.T) {
	base, token := bootRealBinary(t)

	for _, path := range systemBackingReads {
		path := path
		t.Run(path, func(t *testing.T) {
			// Confirm the read itself answers first (a route that 404s cannot meaningfully be asked
			// whether it refuses POST).
			get := pollUntilAnswer(t, base, http.MethodGet, path, token, "G-L57-e")
			get.Body.Close()
			if get.StatusCode == http.StatusNotFound {
				t.Fatalf("G-L57-e FAILED: GET %s returned 404 — not a route this box serves; cannot assert its\n"+
					"method floor.", path)
			}

			post, err := doMethod(base, http.MethodPost, path, token)
			if err != nil {
				t.Fatalf("G-L57-e FAILED: POST %s errored at the transport level: %v", path, err)
			}
			post.Body.Close()
			if post.StatusCode != http.StatusMethodNotAllowed {
				t.Fatalf("G-L57-e FAILED: POST %s returned %d, want 405 (Method Not Allowed).\n"+
					"docs/design/L5.7-unified-shell.md P8: \"No control on this surface mutates anything.\"\n"+
					"A route the System surface reads that also ACCEPTS a mutating verb makes that property\n"+
					"true only because the SwiftUI client happens never to send one — an ungated assumption\n"+
					"(docs/03-METHOD.md §3's seam mandate). The route must refuse the mutation itself.",
					path, post.StatusCode)
			}
		})
	}
}

// --- harness (mirrors gates/wire/g_wire_transport_test.go's bootRealBinary/do/pollUntilAnswer) --------

func bootRealBinary(t *testing.T) (base, token string) {
	t.Helper()
	root := repoRoot(t)
	clone := filepath.Join(t.TempDir(), "clone")
	if out, err := runIn(t, root, "git", "clone", "--quiet", "--no-hardlinks", root, clone); err != nil {
		t.Fatalf("G-L57-e: git clone failed: %v\n%s", err, out)
	}
	if out, err := runIn(t, clone, "just", "run"); err != nil {
		t.Fatalf("G-L57-e: `just run` did not succeed from a clean clone.\n%s", out)
	}
	t.Cleanup(func() { _, _ = runIn(t, clone, "just", "run-stop") })

	base = strings.TrimSpace(readRunFile(t, clone, "address"))
	if base == "" {
		t.Fatal("G-L57-e: .run/address is empty after `just run`.")
	}
	token = strings.TrimSpace(readRunFile(t, clone, "token"))
	if token == "" {
		t.Fatal("G-L57-e: .run/token missing/empty after `just run` (docs/07 §2).")
	}
	return base, token
}

func readRunFile(t *testing.T, clone, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(clone, ".run", name))
	if err != nil {
		t.Fatalf("G-L57-e: .run/%s missing after `just run` (%v).", name, err)
	}
	return string(b)
}

func doMethod(base, method, path, token string) (*http.Response, error) {
	req, err := http.NewRequest(method, strings.TrimRight(base, "/")+path, nil)
	if err != nil {
		return nil, err
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return http.DefaultClient.Do(req) //nolint:gosec // loopback address from .run/address
}

func pollUntilAnswer(t *testing.T, base, method, path, token, gate string) *http.Response {
	t.Helper()
	deadline := time.Now().Add(startToAnswer)
	var lastErr error
	for time.Now().Before(deadline) {
		if r, err := doMethod(base, method, path, token); err == nil {
			return r
		} else {
			lastErr = err
		}
		time.Sleep(200 * time.Millisecond)
	}
	t.Fatalf("%s FAILED: %s %s never answered within %s. last: %v", gate, method, path, startToAnswer, lastErr)
	return nil // unreachable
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
			t.Fatal("go.mod not found walking up from cwd")
		}
		dir = parent
	}
}
