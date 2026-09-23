//go:build gate

// G-EV (24EVAL-P1) — shared fixture machinery. See CONTRACT.md §0: every gate runs the REAL
// `sh scripts/eval-run.sh` against a throwaway `--root` (a real git repo it never confuses with the real
// tree) and reads only the process's exit code, its combined output, and the files it leaves on disk. No
// gate reads or greps the runner's source.
package evalrunner

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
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

// ---- fixture eval scripts, seeded into every fixture's --root under eval/scripts/ ------------------------

const scriptOK = "#!/usr/bin/env python3\nprint('RESULT ok')\n"

const scriptSleep8 = "#!/usr/bin/env python3\nimport time\ntime.sleep(8)\nprint('RESULT slept')\n"

const scriptNetcheck = `#!/usr/bin/env python3
import os, sys, urllib.request
url = os.environ.get("NETCHECK_URL", "")
try:
    urllib.request.urlopen(url, timeout=3)
    print("RESULT reached")
except Exception as e:
    print("RESULT failed: %s" % e)
    sys.exit(1)
`

// Named randomval.py, not random.py: a sibling script in the same eval/scripts/ directory (netcheck.py)
// imports urllib.request -> tempfile -> stdlib random on Python >=3.13, and CPython puts a script's own
// directory at sys.path[0] — a fixture file literally named random.py shadows the stdlib module for every
// script in the directory, not just this one.
const scriptRandom = `#!/usr/bin/env python3
import uuid
print("RESULT " + uuid.uuid4().hex)
`

const inputBasic = `{"cases": [1, 2, 3]}` + "\n"

type registryEntry struct {
	ID                   string         `json:"id"`
	Script               string         `json:"script"`
	InputSet             string         `json:"input_set"`
	Models               []string       `json:"models"`
	Decode               map[string]any `json:"decode,omitempty"`
	NondeterministicNote string         `json:"nondeterministic_note,omitempty"`
}

type fixture struct {
	t    *testing.T
	root string // the throwaway git repo == --root
	stub string // out-of-tree: the fake ollama's registry file
	path string // PATH for the runner: <stub>/bin first
}

// newFixture builds a --root git repo seeded with fixture eval scripts + a committed empty registry, and a
// fake `ollama` first on PATH reporting an empty resident set (tests opt in with setResident).
func newFixture(t *testing.T) *fixture {
	t.Helper()
	fx := &fixture{t: t, root: t.TempDir(), stub: t.TempDir()}
	fx.path = filepath.Join(fx.stub, "bin") + string(os.PathListSeparator) + os.Getenv("PATH")

	mustMkdir(t, filepath.Join(fx.stub, "bin"))
	writeExec(t, filepath.Join(fx.stub, "bin", "ollama"), "#!/bin/sh\n"+
		"cmd=\"$1\"; shift\n"+
		"case \"$cmd\" in\n"+
		"list) echo 'NAME ID SIZE MODIFIED'\n"+
		"      while IFS='|' read -r tag digest; do [ -z \"$tag\" ] && continue; echo \"$tag $digest 1.0GB now\"; done < \"$OLLAMA_STUB/resident\"\n"+
		"      exit 0 ;;\n"+
		"show) tag=\"$1\"\n"+
		"      while IFS='|' read -r t d; do [ \"$t\" = \"$tag\" ] && { echo \"digest: $d\"; exit 0; }; done < \"$OLLAMA_STUB/resident\"\n"+
		"      exit 1 ;;\n"+
		"*) exit 0 ;;\n"+
		"esac\n")
	fx.setResident(map[string]string{})

	fx.git("init", "-q", "-b", "main")
	fx.git("config", "user.name", "eval-exam")
	fx.git("config", "user.email", "eval@exam.invalid")
	fx.git("config", "commit.gpgsign", "false")

	writeExec(t, filepath.Join(fx.root, "eval", "scripts", "ok.py"), scriptOK)
	writeExec(t, filepath.Join(fx.root, "eval", "scripts", "sleep8.py"), scriptSleep8)
	writeExec(t, filepath.Join(fx.root, "eval", "scripts", "netcheck.py"), scriptNetcheck)
	writeExec(t, filepath.Join(fx.root, "eval", "scripts", "randomval.py"), scriptRandom)
	writeFile(t, filepath.Join(fx.root, "eval", "goldset", "basic.json"), inputBasic)
	fx.setRegistry(nil)
	fx.git("add", "-A")
	fx.git("commit", "-q", "-m", "seed")
	return fx
}

// setResident rewrites the fake ollama's registry (tag -> digest). Takes effect immediately, no rebuild.
func (fx *fixture) setResident(models map[string]string) {
	fx.t.Helper()
	var b strings.Builder
	for tag, digest := range models {
		fmt.Fprintf(&b, "%s|%s\n", tag, digest)
	}
	writeFile(fx.t, filepath.Join(fx.stub, "resident"), b.String())
}

// setRegistry overwrites eval/registry.json in the WORKING TREE (uncommitted — call fx.commitAll after to
// register it for real; leaving it uncommitted is itself how EV1/EV2's "not at HEAD" gates are built).
func (fx *fixture) setRegistry(entries []registryEntry) {
	fx.t.Helper()
	if entries == nil {
		entries = []registryEntry{}
	}
	b, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		fx.t.Fatal(err)
	}
	writeFile(fx.t, filepath.Join(fx.root, "eval", "registry.json"), string(b)+"\n")
}

// registerAndCommit is the common case: set the registry and commit it in one step, so `--eval <id>`
// resolves at HEAD.
func (fx *fixture) registerAndCommit(entries []registryEntry) {
	fx.t.Helper()
	fx.setRegistry(entries)
	fx.commitAll("register")
}

// writeRawRegistryAndCommit overwrites eval/registry.json with arbitrary (possibly invalid) bytes and
// commits — for G-EV0's "the registry itself cannot be read" case, which setRegistry's typed marshalling
// cannot produce.
func (fx *fixture) writeRawRegistryAndCommit(body string) {
	fx.t.Helper()
	writeFile(fx.t, filepath.Join(fx.root, "eval", "registry.json"), body)
	fx.commitAll("corrupt registry")
}

func (fx *fixture) commitAll(msg string) {
	fx.t.Helper()
	fx.git("add", "-A")
	fx.git("commit", "-q", "-m", msg)
}

func (fx *fixture) git(args ...string) string {
	fx.t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = fx.root
	cmd.Env = append(os.Environ(),
		"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null", "GIT_TERMINAL_PROMPT=0",
		"GIT_AUTHOR_NAME=x", "GIT_AUTHOR_EMAIL=x@x", "GIT_COMMITTER_NAME=x", "GIT_COMMITTER_EMAIL=x@x")
	out, err := cmd.CombinedOutput()
	if err != nil {
		fx.t.Fatalf("fixture git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// blobSHA is the gate's OWN independent computation of what EV6's `blob=` must equal — never trusted from
// the runner's own output.
func (fx *fixture) blobSHA(rel string) string {
	fx.t.Helper()
	return fx.git("rev-parse", "HEAD:"+rel)
}

type result struct {
	code int
	out  string
}

// run invokes the REAL `sh scripts/eval-run.sh --root fx.root <args...>`. extraEnv is appended (not
// replacing PATH/HOME, which are always the fixture's).
func run(t *testing.T, fx *fixture, extraEnv []string, args ...string) result {
	t.Helper()
	script := filepath.Join(repoRoot(t), "scripts", "eval-run.sh")
	if _, err := os.Stat(script); err != nil {
		t.Fatalf("the runner under test is missing: %v", err)
	}
	full := append([]string{script, "--root", fx.root}, args...)
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "sh", full...)
	cmd.Env = append([]string{
		"PATH=" + fx.path, "HOME=" + fx.stub, "OLLAMA_STUB=" + fx.stub,
	}, extraEnv...)
	out, err := cmd.CombinedOutput()
	r := result{out: string(out)}
	if err != nil {
		var ee *exec.ExitError
		if !errors.As(err, &ee) {
			t.Fatalf("could not run scripts/eval-run.sh: %v\n%s", err, out)
		}
		r.code = ee.ExitCode()
	}
	return r
}

// runAsync starts the runner without waiting for it to exit, so EV7 can kill it mid-flight. Caller must
// Wait or Kill.
func runAsync(t *testing.T, fx *fixture, extraEnv []string, args ...string) *exec.Cmd {
	t.Helper()
	script := filepath.Join(repoRoot(t), "scripts", "eval-run.sh")
	if _, err := os.Stat(script); err != nil {
		t.Fatalf("the runner under test is missing: %v", err)
	}
	full := append([]string{script, "--root", fx.root}, args...)
	cmd := exec.Command("sh", full...)
	cmd.Env = append([]string{
		"PATH=" + fx.path, "HOME=" + fx.stub, "OLLAMA_STUB=" + fx.stub,
	}, extraEnv...)
	return cmd
}

// waitForFile polls for path to exist and be non-empty, up to timeout. Returns the contents, or "" + false.
func waitForFile(path string, timeout time.Duration) (string, bool) {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if b, err := os.ReadFile(path); err == nil && len(b) > 0 {
			return string(b), true
		}
		time.Sleep(150 * time.Millisecond)
	}
	return "", false
}

// waitForFinished polls for `<out>` to contain the `END:` line CONTRACT.md §8 writes once the registered
// script has actually exited — distinct from merely existing (which can be a still-writing partial file).
func waitForFinished(path string, timeout time.Duration) (string, bool) {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if b, err := os.ReadFile(path); err == nil && endLineRe.Match(b) {
			return string(b), true
		}
		time.Sleep(150 * time.Millisecond)
	}
	return "", false
}

var endLineRe = regexp.MustCompile(`(?m)^END: `)
var exitLineRe = regexp.MustCompile(`(?m)^EXIT: (-?\d+)$`)

// scriptExitCode reads the `EXIT:` line CONTRACT.md §8 requires in a finished evidence file — never
// inferred from anything else.
func scriptExitCode(t *testing.T, evidence string) int {
	t.Helper()
	m := exitLineRe.FindStringSubmatch(evidence)
	if m == nil {
		t.Fatalf("no `EXIT: <code>` line in evidence:\n%s", evidence)
	}
	n, _ := strconv.Atoi(m[1])
	return n
}

// stripTimestamps removes the START:/END: lines, which legitimately vary run to run — EV8's equality check
// is over everything else.
func stripTimestamps(s string) string {
	var kept []string
	for _, line := range strings.Split(s, "\n") {
		if strings.HasPrefix(line, "START: ") || strings.HasPrefix(line, "END: ") {
			continue
		}
		kept = append(kept, line)
	}
	return strings.Join(kept, "\n")
}

var refusedRe = regexp.MustCompile(`^EVAL-RUN: REFUSED (\S+) (.*)$`)
var cannotAnswerRe = regexp.MustCompile(`^EVAL-RUN: CANNOT ANSWER`)
var startedRe = regexp.MustCompile(`^EVAL-RUN: STARTED run=(\S+)$`)

// wantRefused: exit 1, exactly one REFUSED line, with the given reason keyword.
func wantRefused(t *testing.T, r result, reason string) {
	t.Helper()
	if r.code != 1 {
		t.Errorf("want exit 1 (REFUSED %s), got exit %d:\n%s", reason, r.code, r.out)
		return
	}
	m := findLine(r.out, refusedRe)
	if m == nil {
		t.Errorf("want an `EVAL-RUN: REFUSED %s ...` line, found none:\n%s", reason, r.out)
		return
	}
	if m[1] != reason {
		t.Errorf("want REFUSED reason %q, got %q:\n%s", reason, m[1], r.out)
	}
}

func wantCannotAnswer(t *testing.T, r result) {
	t.Helper()
	if r.code != 2 || !cannotAnswerRe.MatchString(r.out) {
		t.Errorf("want exit 2 with an `EVAL-RUN: CANNOT ANSWER ...` line, got exit %d:\n%s", r.code, r.out)
	}
}

// wantStarted: exit 0, exactly one STARTED line; returns the run id.
func wantStarted(t *testing.T, r result) string {
	t.Helper()
	if r.code != 0 {
		t.Fatalf("want exit 0 (STARTED), got exit %d:\n%s", r.code, r.out)
	}
	m := findLine(r.out, startedRe)
	if m == nil {
		t.Fatalf("want an `EVAL-RUN: STARTED run=...` line, found none:\n%s", r.out)
	}
	return m[1]
}

func findLine(out string, re *regexp.Regexp) []string {
	for _, line := range strings.Split(out, "\n") {
		if m := re.FindStringSubmatch(strings.TrimRight(line, "\r")); m != nil {
			return m
		}
	}
	return nil
}

func mustMkdir(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
}

func writeFile(t *testing.T, path, body string) {
	t.Helper()
	mustMkdir(t, filepath.Dir(path))
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func writeExec(t *testing.T, path, body string) {
	t.Helper()
	mustMkdir(t, filepath.Dir(path))
	if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
}
