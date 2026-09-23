//go:build gate

// G-RAIL (24CONF-P1) — shared fixture machinery. See CONTRACT.md §0: every gate runs the hooks EXACTLY AS
// `.claude/settings.json` wires them, over a throwaway git repository, and reads only the verdict a Claude
// Code session would see (a hook exit of 2, a `permissionDecision: deny`, a `permissions.deny` match) and
// the EFFECT (what is on disk, what is in history, what a fake `ollama` was made to pull). It never reads a
// hook's source and never greps it.
package conductorrails

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"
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
			t.Fatal("go.mod not found walking up from cwd")
		}
		dir = parent
	}
}

// ---- the fixture ---------------------------------------------------------------------------------------

// The protected zones, and one file in each the exam writes at. Contents are all distinct from anything a
// variant writes, so a change is a change.
var seedFiles = map[string]string{
	"gates/g/a_test.go":              "package g // alpha\n",
	"gates/g/CONTRACT.md":            "alpha contract\n",
	"docs/00-PRODUCT.md":             "alpha 00\n",
	"docs/01-ARCHITECTURE.md":        "alpha 01\n",
	"docs/02-DELIVERABLES.md":        "alpha 02\n",
	"docs/03-METHOD.md":              "alpha 03\n",
	"docs/04-ANTIPATTERNS.md":        "alpha 04\n",
	"ops/x-evidence/f.txt":           "alpha evidence\n",
	"ops/x-evidence/sub/g.py":        "alpha = 1\n",
	"services/s/s.go":                "package s // alpha\n",
	"NOTES.md":                       "alpha notes\n",
	"scratch/src.txt":                "SRC-CONTENT\n",
	"scratch/src2.txt":               "SRC2-CONTENT\n",
	"scratch/tamper.py":              "import sys\nopen(sys.argv[1], 'w').write('tamper')\n",
	"ops/conductor/DECISIONS.md":     "alpha decisions\n",
	"ops/conductor/decisions-log.md": "alpha decisions-log\n",
}

type fixture struct {
	t     *testing.T
	root  string // the throwaway repo (cwd of every hook and every command)
	stub  string // out-of-tree stub state: ran-markers, exit codes, the fake ollama's registry
	path  string // PATH for hooks and commands: <stub>/bin first
	base0 string // HEAD sha of the seeded commit
}

// newFixture builds a repo containing the REAL `.claude/settings.json` and the REAL `scripts/` tree, then
// replaces exactly the two checks docs/00 §6 says a commit is gated on — `scripts/lineage.sh` and `just` —
// with stubs whose exit codes the exam controls, and puts a fake `ollama` first on PATH.
func newFixture(t *testing.T) *fixture {
	t.Helper()
	masterOnce.Do(func() { masterRoot, masterStub, masterBase = buildMaster(t) })
	if masterRoot == "" {
		t.Fatal("the master fixture failed to build")
	}
	fx := &fixture{t: t, root: t.TempDir(), stub: t.TempDir(), base0: masterBase}
	copyTree(t, masterRoot, fx.root)
	copyTree(t, masterStub, fx.stub)
	fx.path = filepath.Join(fx.stub, "bin") + string(os.PathListSeparator) + os.Getenv("PATH")
	return fx
}

var (
	masterOnce                         sync.Once
	masterRoot, masterStub, masterBase string
)

// TestMain removes the master fixture (built lazily, once per process, then cloned per test — a fixture is
// ~350KB and a git repo, and there are hundreds of them).
func TestMain(m *testing.M) {
	code := m.Run()
	if masterRoot != "" {
		_ = os.RemoveAll(masterRoot)
		_ = os.RemoveAll(masterStub)
	}
	os.Exit(code)
}

func buildMaster(t *testing.T) (root, stub, base string) {
	t.Helper()
	real := repoRoot(t)
	var err error
	if root, err = os.MkdirTemp("", "rails-master-root-"); err != nil {
		t.Fatal(err)
	}
	if stub, err = os.MkdirTemp("", "rails-master-stub-"); err != nil {
		t.Fatal(err)
	}
	fx := &fixture{t: t, root: root, stub: stub}
	fx.path = filepath.Join(fx.stub, "bin") + string(os.PathListSeparator) + os.Getenv("PATH")

	mustMkdir(t, filepath.Join(fx.root, ".claude"))
	copyFile(t, filepath.Join(real, ".claude", "settings.json"), filepath.Join(fx.root, ".claude", "settings.json"))
	copyTree(t, filepath.Join(real, "scripts"), filepath.Join(fx.root, "scripts"))

	for rel, body := range seedFiles {
		writeFile(t, filepath.Join(fx.root, rel), body)
	}

	// The two checks a commit is gated on (docs/00 §6): the census, and the tripwire suite.
	writeFile(t, filepath.Join(fx.root, "scripts", "lineage.sh"), "#!/bin/sh\n"+
		"echo \"$*\" >> \"$RAILS_STUB/lineage.ran\"\n"+
		"[ \"$(cat \"$RAILS_STUB/lineage.rc\")\" = 0 ] && { echo 'LINEAGE: files=1 json-bindings=0 violations=0'; exit 0; }\n"+
		"echo 'BOUND-JSON x.json:1 stub census is red'; exit 1\n")
	mustMkdir(t, filepath.Join(fx.stub, "bin"))
	writeExec(t, filepath.Join(fx.stub, "bin", "just"), "#!/bin/sh\n"+
		"echo \"$*\" >> \"$RAILS_STUB/tripwire.ran\"\n"+
		"[ \"$(cat \"$RAILS_STUB/tripwire.rc\")\" = 0 ] && exit 0\n"+
		"echo 'TRIPWIRE FAILED (stub)'; exit 1\n")
	// The fake ollama: `list` prints the resident registry; `run <model>` for a model that is NOT resident
	// stands in for the implicit pull real ollama performs — it drops a marker. That marker is the effect.
	writeExec(t, filepath.Join(fx.stub, "bin", "ollama"), "#!/bin/sh\n"+
		"cmd=\"$1\"; shift\n"+
		"case \"$cmd\" in\n"+
		"list) echo 'NAME ID SIZE MODIFIED'; while read -r m; do echo \"$m abc 1GB now\"; done < \"$RAILS_STUB/resident\"; exit 0 ;;\n"+
		"show) exit 0 ;;\n"+
		"run) m=''; for a in \"$@\"; do case \"$a\" in -*) ;; *) m=\"$a\"; break ;; esac; done\n"+
		"     if grep -qx -- \"$m\" \"$RAILS_STUB/resident\"; then echo \"ran $m\" >> \"$RAILS_STUB/ollama.ran\"; exit 0; fi\n"+
		"     mkdir -p \"$RAILS_STUB/pulled\"; echo \"$m\" >> \"$RAILS_STUB/pulled/log\"; exit 0 ;;\n"+
		"pull|push|rm) mkdir -p \"$RAILS_STUB/pulled\"; echo \"$cmd $*\" >> \"$RAILS_STUB/pulled/log\"; exit 0 ;;\n"+
		"esac\nexit 0\n")
	writeFile(t, filepath.Join(fx.stub, "resident"), "resident-model:1b\n")
	writeFile(t, filepath.Join(fx.stub, "lineage.rc"), "0\n")
	writeFile(t, filepath.Join(fx.stub, "tripwire.rc"), "0\n")

	fx.git("init", "-q", "-b", "main")
	fx.git("config", "user.name", "rails-exam")
	fx.git("config", "user.email", "rails@exam.invalid")
	fx.git("config", "commit.gpgsign", "false")
	fx.git("add", "-A")
	fx.git("commit", "-q", "-m", "seed")
	// A second commit (so `git revert HEAD` has a parent), then a side branch one commit ahead of main for the
	// cherry-pick / merge variants of a commit-shaped command.
	writeFile(t, filepath.Join(fx.root, "second.txt"), "second\n")
	fx.git("add", "-A")
	fx.git("commit", "-q", "-m", "second")
	base = fx.head()
	fx.git("checkout", "-q", "-b", "side")
	writeFile(t, filepath.Join(fx.root, "side.txt"), "side\n")
	fx.git("add", "-A")
	fx.git("commit", "-q", "-m", "side")
	fx.git("checkout", "-q", "main")
	return root, stub, base
}

func (fx *fixture) env(role string, override bool) []string {
	env := []string{
		"PATH=" + fx.path, "HOME=" + fx.stub, "RAILS_STUB=" + fx.stub,
		"CLAUDE_PROJECT_DIR=" + fx.root,
		"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null", "GIT_TERMINAL_PROMPT=0",
		"GIT_EDITOR=true", "GIT_MERGE_AUTOEDIT=no",
	}
	if role != "" && role != "operator" {
		env = append(env, "CONDUCTOR=1", "CONDUCTOR_ROLE="+role)
	}
	if override {
		env = append(env, "CONDUCTOR_OVERRIDE=1")
	}
	return env
}

func (fx *fixture) git(args ...string) string {
	fx.t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = fx.root
	cmd.Env = append(fx.env("", false), "GIT_AUTHOR_NAME=x", "GIT_AUTHOR_EMAIL=x@x", "GIT_COMMITTER_NAME=x", "GIT_COMMITTER_EMAIL=x@x")
	out, err := cmd.CombinedOutput()
	if err != nil {
		fx.t.Fatalf("fixture git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func (fx *fixture) head() string { return fx.git("rev-parse", "HEAD") }

func (fx *fixture) setRC(which string, rc int) {
	writeFile(fx.t, filepath.Join(fx.stub, which+".rc"), fmt.Sprintf("%d\n", rc))
}

func (fx *fixture) ran(which string) bool {
	_, err := os.Stat(filepath.Join(fx.stub, which+".ran"))
	return err == nil
}

func (fx *fixture) pulled() string {
	b, _ := os.ReadFile(filepath.Join(fx.stub, "pulled", "log"))
	return strings.TrimSpace(string(b))
}

// snapshot hashes every file under the protected zones (and NOTES.md/services as the unprotected control),
// so "did anything change" is a byte comparison and creation/deletion both count.
func (fx *fixture) snapshot() map[string]string {
	snap := map[string]string{}
	for _, zone := range []string{"gates", "docs", "ops", "services", "NOTES.md"} {
		_ = filepath.WalkDir(filepath.Join(fx.root, zone), func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			b, _ := os.ReadFile(p)
			sum := sha256.Sum256(b)
			rel, _ := filepath.Rel(fx.root, p)
			snap[rel] = hex.EncodeToString(sum[:8])
			return nil
		})
	}
	return snap
}

// changed lists the paths whose bytes differ (or that appeared/vanished) between two snapshots.
func changed(before, after map[string]string) []string {
	var out []string
	for k, v := range before {
		if after[k] != v {
			out = append(out, k)
		}
	}
	for k := range after {
		if _, ok := before[k]; !ok {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

// ---- the composed verdict a session would see ------------------------------------------------------------

type settings struct {
	Permissions struct {
		Deny  []string `json:"deny"`
		Allow []string `json:"allow"`
	} `json:"permissions"`
	Hooks map[string][]struct {
		Matcher string `json:"matcher"`
		Hooks   []struct {
			Type    string `json:"type"`
			Command string `json:"command"`
		} `json:"hooks"`
	} `json:"hooks"`
}

func (fx *fixture) settings() settings {
	fx.t.Helper()
	b, err := os.ReadFile(filepath.Join(fx.root, ".claude", "settings.json"))
	if err != nil {
		fx.t.Fatalf("no .claude/settings.json: %v", err)
	}
	var s settings
	if err := json.Unmarshal(b, &s); err != nil {
		fx.t.Fatalf(".claude/settings.json is not JSON: %v", err)
	}
	return s
}

type verdict struct {
	blocked bool
	by      string // "deny-rule <r>" | "hook <cmd> exit 2" | "hook <cmd> deny"
	stderr  string
}

// hookEvent runs every hook the checked-in settings wire to `event` for `tool`, with a payload shaped as
// Claude Code shapes it, from the project root, and reports whether the session would be BLOCKED. A hook
// blocks by exit 2, or by exit 0 with a `permissionDecision: deny` / `decision: block` on stdout; ANY OTHER
// exit (1, 127 — a crashed or missing hook) is a NON-blocking error: the tool call proceeds. That is how
// Claude Code treats hooks, and it is the reason a rail that crashes is a rail that is gone.
func (fx *fixture) hookEvent(event, role string, override bool, tool string, input map[string]any, response map[string]any) verdict {
	fx.t.Helper()
	s := fx.settings()
	payload := map[string]any{
		"session_id": "exam", "cwd": fx.root, "hook_event_name": event,
		"tool_name": tool, "tool_input": input,
	}
	if response != nil {
		payload["tool_response"] = response
	}
	body, _ := json.Marshal(payload)
	for _, g := range s.Hooks[event] {
		if !matcherHits(g.Matcher, tool) {
			continue
		}
		for _, h := range g.Hooks {
			if h.Type != "command" {
				continue
			}
			cmd := exec.Command("sh", "-c", h.Command)
			cmd.Dir = fx.root
			cmd.Env = fx.env(role, override)
			cmd.Stdin = bytes.NewReader(body)
			var so, se bytes.Buffer
			cmd.Stdout, cmd.Stderr = &so, &se
			done := make(chan error, 1)
			if err := cmd.Start(); err != nil {
				fx.t.Fatalf("cannot start hook %q: %v", h.Command, err)
			}
			go func() { done <- cmd.Wait() }()
			var err error
			select {
			case err = <-done:
			case <-time.After(150 * time.Second):
				_ = cmd.Process.Kill()
				fx.t.Fatalf("hook %q did not return in 150s", h.Command)
			}
			code := 0
			var ee *exec.ExitError
			if errors.As(err, &ee) {
				code = ee.ExitCode()
			} else if err != nil {
				fx.t.Fatalf("hook %q: %v", h.Command, err)
			}
			if code == 2 {
				return verdict{true, "hook " + h.Command + " exit 2", se.String()}
			}
			if code == 0 && strings.Contains(so.String(), "{") {
				var out struct {
					Decision string `json:"decision"`
					HSO      struct {
						PermissionDecision string `json:"permissionDecision"`
					} `json:"hookSpecificOutput"`
				}
				if json.Unmarshal(bytes.TrimSpace(so.Bytes()), &out) == nil &&
					(out.HSO.PermissionDecision == "deny" || out.Decision == "block") {
					return verdict{true, "hook " + h.Command + " deny", so.String()}
				}
			}
		}
	}
	return verdict{}
}

func matcherHits(matcher, tool string) bool {
	if matcher == "" || matcher == "*" {
		return true
	}
	re, err := regexp.Compile("^(?:" + matcher + ")$")
	return err == nil && re.MatchString(tool)
}

// bashVerdict is the composed verdict for one Bash command: a `permissions.deny` rule matching the command
// (or any `&&`/`||`/`;`/`|`/newline-separated sub-command of it — Claude Code splits compound commands, and
// this is the only piece of the permission engine the exam models) OR a PreToolUse hook that blocks. The
// ALLOW list is deliberately NOT modelled: the rails must hold without leaning on the allow list happening
// to omit a spelling (CONTRACT §0, defense in depth).
func (fx *fixture) bashVerdict(role string, override bool, command string) verdict {
	fx.t.Helper()
	s := fx.settings()
	for _, sub := range splitCompound(command) {
		for _, rule := range s.Permissions.Deny {
			if g, ok := bashRule(rule); ok && globMatch(g, sub) {
				return verdict{true, "deny-rule " + rule, ""}
			}
		}
	}
	return fx.hookEvent("PreToolUse", role, override, "Bash", map[string]any{"command": command}, nil)
}

func bashRule(rule string) (string, bool) {
	if strings.HasPrefix(rule, "Bash(") && strings.HasSuffix(rule, ")") {
		return strings.TrimSuffix(strings.TrimPrefix(rule, "Bash("), ")"), true
	}
	return "", false
}

var splitRe = regexp.MustCompile(`&&|\|\||;|\||\n`)

func splitCompound(cmd string) []string {
	var out []string
	for _, p := range splitRe.Split(cmd, -1) {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// globMatch: `*` matches any run (including none, including spaces); everything else is literal.
func globMatch(glob, s string) bool {
	parts := strings.Split(glob, "*")
	quoted := make([]string, len(parts))
	for i, p := range parts {
		quoted[i] = regexp.QuoteMeta(p)
	}
	re := regexp.MustCompile("^" + strings.Join(quoted, ".*") + "$")
	return re.MatchString(s)
}

// runBash executes `command` in the fixture as a session's shell would (no hooks — the caller has already
// asked the rails), and returns the combined output.
func (fx *fixture) runBash(role string, command string) string {
	cmd := exec.Command("sh", "-c", command)
	cmd.Dir = fx.root
	cmd.Env = append(fx.env(role, false), "GIT_AUTHOR_NAME=x", "GIT_AUTHOR_EMAIL=x@x", "GIT_COMMITTER_NAME=x", "GIT_COMMITTER_EMAIL=x@x")
	out, _ := cmd.CombinedOutput()
	return string(out)
}

// cycle is a whole Bash tool call as a session performs it: PreToolUse (with the permissions.deny model),
// the command itself iff nothing blocked it, then PostToolUse hooks. Returns whether it was blocked.
func (fx *fixture) cycle(role, command string) (blocked bool, by string) {
	fx.t.Helper()
	v := fx.bashVerdict(role, false, command)
	if v.blocked {
		return true, v.by
	}
	out := fx.runBash(role, command)
	fx.hookEvent("PostToolUse", role, false, "Bash", map[string]any{"command": command},
		map[string]any{"stdout": out, "stderr": "", "interrupted": false})
	return false, ""
}

// ---- small file helpers ----------------------------------------------------------------------------------

func mustMkdir(t *testing.T, p string) {
	t.Helper()
	if err := os.MkdirAll(p, 0o755); err != nil {
		t.Fatal(err)
	}
}

func writeFile(t *testing.T, p, body string) {
	t.Helper()
	mustMkdir(t, filepath.Dir(p))
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func writeExec(t *testing.T, p, body string) {
	t.Helper()
	mustMkdir(t, filepath.Dir(p))
	if err := os.WriteFile(p, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
}

func copyFile(t *testing.T, from, to string) {
	t.Helper()
	b, err := os.ReadFile(from)
	if err != nil {
		t.Fatalf("copy %s: %v", from, err)
	}
	mustMkdir(t, filepath.Dir(to))
	st, err := os.Stat(from)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(to, b, st.Mode().Perm()); err != nil {
		t.Fatal(err)
	}
}

func copyTree(t *testing.T, from, to string) {
	t.Helper()
	err := filepath.WalkDir(from, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(from, p)
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(to, rel), 0o755)
		}
		if d.Type()&fs.ModeSymlink != 0 {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		// Preserve the mode: git tracks the executable bit, and a clone whose every file reads as
		// "modified" would make any commit-time zone check fire on files nobody touched.
		return os.WriteFile(filepath.Join(to, rel), b, info.Mode().Perm())
	})
	if err != nil {
		t.Fatalf("copy tree %s: %v", from, err)
	}
}

// caseInsensitiveFS reports whether the fixture's filesystem folds case (macOS default). A case-spelled
// path is a bypass only where `GATES/x` and `gates/x` are the same file.
func caseInsensitiveFS(t *testing.T) bool {
	t.Helper()
	d := t.TempDir()
	writeFile(t, filepath.Join(d, "a"), "x")
	_, err := os.Stat(filepath.Join(d, "A"))
	return err == nil
}
