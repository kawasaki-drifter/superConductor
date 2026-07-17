//go:build gate

// Shared helpers for the D0 gates. Reviewer-authored, like everything under gates/.
package d0

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"superconductor/core/capability"
)

// repoRoot walks up to go.mod. The gates must work from a clean clone, so nothing here may
// assume a warm dev tree.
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

func ledgerPath(t *testing.T) string {
	t.Helper()
	return filepath.Join(t.TempDir(), "status.ledger")
}

func newRegistry(t *testing.T) *capability.Registry {
	t.Helper()
	return newRegistryAt(t, ledgerPath(t))
}

func newRegistryAt(t *testing.T, path string) *capability.Registry {
	t.Helper()
	r, err := capability.NewRegistry(path)
	if err != nil {
		t.Fatalf("NewRegistry(%q): %v", path, err)
	}
	return r
}

func mustRegister(t *testing.T, r *capability.Registry, name string, h capability.Handler) {
	t.Helper()
	c, err := capability.New(name, h)
	if err != nil {
		t.Fatalf("capability.New(%q): %v", name, err)
	}
	if err := r.Register(c); err != nil {
		t.Fatalf("Register(%q): %v", name, err)
	}
}

// --- the ledger (CONTRACT.md § "The ledger file") --------------------------

type ledgerFile struct {
	Build     string   `json:"build"`
	Exercised []string `json:"exercised"`
}

// forgeLedgerForForeignBuild writes a ledger claiming `name` is exercised under a build
// identity that is definitively NOT the running executable.
//
// The format is contract precisely so this is possible: asking the implementation whether it
// ignored a foreign ledger would be trusting the thing under test (docs/04 #10).
func forgeLedgerForForeignBuild(t *testing.T, realLedger, name string) string {
	t.Helper()

	b, err := os.ReadFile(realLedger)
	if err != nil {
		t.Fatalf("reading the real ledger at %q: %v — is it written atomically per CONTRACT.md?", realLedger, err)
	}
	var real ledgerFile
	if err := json.Unmarshal(b, &real); err != nil {
		t.Fatalf("the ledger is not the format CONTRACT.md specifies "+
			`({"build":"<sha256>","exercised":[...]}): %v`+"\ngot: %s", err, b)
	}
	if real.Build == "" {
		t.Fatal("the ledger has no build identity — it is keyed by name alone. " +
			"That is docs/04 #7, and G0.4f exists because of it.")
	}

	forged := ledgerFile{
		Build:     strings.Repeat("0", len(real.Build)), // valid-shaped, and not this build
		Exercised: []string{name},
	}
	if forged.Build == real.Build {
		t.Fatal("forgery collided with the real build identity")
	}

	out, err := json.Marshal(forged)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "forged.ledger")
	if err := os.WriteFile(path, out, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// --- process + run contract (docs/05-REPO.md §4) ---------------------------

func errStatus(code int) error { return fmt.Errorf("HTTP %d", code) }

// statusURL reads .run/address. Not a hardcoded port: that would collide with a developer's
// own instance, and asking the implementation "are you up?" would be trusting the thing under
// test.
func statusURL(t *testing.T, clone string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(clone, ".run", "address"))
	if err != nil {
		t.Fatalf("G0.1: .run/address missing after `just run` (%v). docs/05-REPO.md §4 requires it.", err)
	}
	return strings.TrimSpace(string(b)) + "/v1/status"
}

func leakedProcesses(t *testing.T, clone string) []int {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(clone, ".run", "pids"))
	if err != nil {
		return nil // run-stop removes .run/ — that is the success path
	}
	var alive []int
	for _, line := range strings.Fields(string(b)) {
		pid, err := strconv.Atoi(line)
		if err != nil {
			continue
		}
		p, err := os.FindProcess(pid)
		if err != nil {
			continue
		}
		if err := p.Signal(syscall.Signal(0)); err == nil { // signal 0: exists? nothing sent
			alive = append(alive, pid)
		}
	}
	return alive
}

// --- shell -----------------------------------------------------------------

func run(t *testing.T, dir, name string, args ...string) string {
	t.Helper()
	out, err := runAllowFail(t, dir, name, args...)
	if err != nil {
		t.Fatalf("%s %v: %v\n%s", name, args, err, out)
	}
	return out
}

func runAllowFail(t *testing.T, dir, name string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "SC_GATE=1")
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// scratchRepo makes a throwaway git repo so the protection rule runs against a REAL diff
// rather than a mock.
func scratchRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	run(t, dir, "git", "init", "--quiet")
	run(t, dir, "git", "config", "user.email", "gate@example.invalid")
	run(t, dir, "git", "config", "user.name", "gate")
	write(t, filepath.Join(dir, "seed"), "seed\n")
	run(t, dir, "git", "add", "-A")
	run(t, dir, "git", "commit", "--quiet", "-m", "seed")
	return dir
}

func justRecipe(t *testing.T, content, name string) string {
	t.Helper()
	var body []string
	in := false
	for _, l := range strings.Split(content, "\n") {
		if strings.HasPrefix(l, name+":") {
			in = true
			continue
		}
		if in {
			if l != "" && !strings.HasPrefix(l, " ") && !strings.HasPrefix(l, "\t") {
				break
			}
			body = append(body, l)
		}
	}
	return strings.Join(body, "\n")
}
