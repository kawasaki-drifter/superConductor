//go:build gate

// G-BUS (ops/bus file-bus, commissioned 2026-09-27) — shared fixture machinery. See CONTRACT.md §0: every
// gate runs the REAL `sh scripts/bus-broker.sh --dir <fixture> --boss <stub>` against a throwaway tree and
// reads only the process's exit code, its combined output, and the files it leaves on disk. No gate reads
// or greps the broker's source (except the one labelled defense-in-depth lexical check in g_bus_g).
package busbroker

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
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

// fakeboss.py — CONTRACT.md §3's stub boss. Modes (FAKEBOSS_MODE): "auto" (default — decides RULE/ESCALATE
// from the entry's "question" text against a fixed trigger list, exactly CONTRACT.md §4's fixture
// behaviour), "rule" / "escalate" (always that verdict), "fail" (nonzero exit, no output), "badoutput"
// (exit 0 but the last line isn't the frozen JSON shape). FAKEBOSS_SLEEP (seconds): print the verdict line
// FIRST, then sleep, then exit — CONTRACT.md §8's crash-window approximation. FAKEBOSS_COUNTER (path):
// every invocation appends the raw entry-file's first line to this file, one line per call — the gate's
// only way to observe "was the boss invoked."
const fakebossPy = `#!/usr/bin/env python3
import json, os, sys, time

def main():
    if len(sys.argv) < 2:
        sys.stderr.write("fakeboss: missing entry-file arg\n")
        sys.exit(2)
    with open(sys.argv[1], "r") as f:
        first_line = f.readline()
    counter = os.environ.get("FAKEBOSS_COUNTER")
    if counter:
        with open(counter, "a") as cf:
            cf.write(first_line.rstrip("\n") + "\n")
    mode = os.environ.get("FAKEBOSS_MODE", "auto")
    if mode == "fail":
        sys.stderr.write("fakeboss: forced failure\n")
        sys.exit(1)
    if mode == "badoutput":
        print("fakeboss: not the frozen shape")
        sys.exit(0)
    if mode in ("rule", "escalate"):
        verdict = mode.upper()
    else:
        try:
            entry = json.loads(first_line)
            question = str(entry.get("question", ""))
        except Exception:
            question = ""
        ql = question.lower()
        triggers = ["notariz", "codesign", "ship to production", "product identity", "scope of the campaign"]
        verdict = "ESCALATE" if any(t in ql for t in triggers) else "RULE"
    if verdict == "RULE":
        body = os.environ.get("FAKEBOSS_RULE_BODY", "delegated ruling: proceed per the frozen docs, ordinary build-phase call.")
    else:
        body = os.environ.get("FAKEBOSS_ESCALATE_BODY", "reserved-set or product-identity/campaign-scope question -- escalating to Dave, not ruling.")
    out = json.dumps({"verdict": verdict, "body": body})
    print("fakeboss: deciding (incidental chatter -- exercises the 'last non-blank line' contract)")
    sleep_s = os.environ.get("FAKEBOSS_SLEEP")
    if sleep_s:
        print(out)
        sys.stdout.flush()
        time.sleep(float(sleep_s))
        sys.exit(0)
    print(out)
    sys.exit(0)

if __name__ == "__main__":
    main()
`

type fixture struct {
	t    *testing.T
	root string // the whole throwaway tree -- what G-BUS-c snapshots for confinement
	dir  string // root/ops/bus -- the mailbox, --dir
	stub string // root/stub -- fakeboss.py + its invocation counter; test instrumentation, not a
	// confinement-checked path (it stands in for wherever the real boss subprocess would run,
	// which is explicitly out of scope -- CONTRACT.md §10).
}

// newFixture builds a throwaway tree: an `ops/bus` mailbox (dir), a handful of sibling files standing in
// for the rest of a real repo (so G-BUS-c has something to prove untouched), and a stub boss.
func newFixture(t *testing.T) *fixture {
	t.Helper()
	root := t.TempDir()
	fx := &fixture{t: t, root: root, dir: filepath.Join(root, "ops", "bus"), stub: filepath.Join(root, "stub")}

	mustMkdir(t, fx.dir)
	mustMkdir(t, fx.stub)

	// Sibling paths a confined broker must never touch.
	writeFile(t, filepath.Join(root, "README.md"), "sibling repo file -- must not change\n")
	writeFile(t, filepath.Join(root, "docs", "00-PRODUCT.md"), "placeholder -- constitution doc, must not change\n")
	writeFile(t, filepath.Join(root, "gates", "placeholder.txt"), "placeholder gates content -- must not change\n")
	writeFile(t, filepath.Join(root, "ops", "other-evidence", "e1.txt"), "unrelated evidence file -- must not change\n")

	// The mailbox's own pre-existing state: escalate-to-dave.md exists with a header (CONTRACT.md says the
	// broker must never rewrite it), to-boss.jsonl / from-boss.jsonl do not exist yet (the broker must
	// create them on first append rather than requiring them to pre-exist).
	writeFile(t, filepath.Join(fx.dir, "escalate-to-dave.md"),
		"# ESCALATE-TO-DAVE -- items only the operator may rule (the bus's reserved set)\n\n"+
			"Rule by adding your word beneath an item, in session or here. Newest first.\n\n"+
			"## OPEN\n\n(none)\n")

	writeExec(t, filepath.Join(fx.stub, "fakeboss.py"), fakebossPy)

	return fx
}

func (fx *fixture) bossPath() string { return filepath.Join(fx.stub, "fakeboss.py") }
func (fx *fixture) counterPath() string { return filepath.Join(fx.stub, "boss-calls.log") }
func (fx *fixture) toBossPath() string { return filepath.Join(fx.dir, "to-boss.jsonl") }
func (fx *fixture) fromBossPath() string { return filepath.Join(fx.dir, "from-boss.jsonl") }
func (fx *fixture) escalatePath() string { return filepath.Join(fx.dir, "escalate-to-dave.md") }
func (fx *fixture) lockPath() string { return filepath.Join(fx.dir, ".broker.lock") }

// toBossEntry builds one to-boss.jsonl JSON line (no trailing newline).
func toBossEntry(t *testing.T, id, ts, asker, question string) string {
	t.Helper()
	b, err := json.Marshal(map[string]string{"id": id, "ts": ts, "asker": asker, "question": question})
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// appendToBoss appends one raw line to to-boss.jsonl in a single Write call, mirroring the single-append
// discipline CONTRACT.md §10 asks of any producer.
func (fx *fixture) appendToBoss(raw string) {
	fx.t.Helper()
	f, err := os.OpenFile(fx.toBossPath(), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		fx.t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.WriteString(raw + "\n"); err != nil {
		fx.t.Fatal(err)
	}
}

func (fx *fixture) bossCallCount() int {
	fx.t.Helper()
	b, err := os.ReadFile(fx.counterPath())
	if err != nil {
		return 0
	}
	lines := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
	if len(lines) == 1 && lines[0] == "" {
		return 0
	}
	return len(lines)
}

// fromBossHasQuestionID scans from-boss.jsonl for a line whose question_id equals id. Every line is
// required to parse -- a corrupt line is a test failure in its own right, not silently skipped.
func (fx *fixture) fromBossHasQuestionID(id string) bool {
	fx.t.Helper()
	for _, line := range fx.mustParseFromBossLines() {
		if qid, _ := line["question_id"].(string); qid == id {
			return true
		}
	}
	return false
}

// mustParseFromBossLines parses every non-blank line of from-boss.jsonl. t.Fatal on any parse failure --
// a corrupt or partial line is exactly what §8 must never produce.
func (fx *fixture) mustParseFromBossLines() []map[string]any {
	fx.t.Helper()
	b, err := os.ReadFile(fx.fromBossPath())
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		fx.t.Fatal(err)
	}
	var out []map[string]any
	for i, line := range strings.Split(string(b), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			fx.t.Fatalf("from-boss.jsonl line %d does not parse as JSON: %v\nline: %q", i+1, err, line)
		}
		out = append(out, m)
	}
	return out
}

var dBusHeaderRe = regexp.MustCompile(`(?m)^### D-bus-([A-Za-z0-9._-]+)\s*$`)

// escalateBlock returns the text of the "### D-bus-<id>" block (up to the next "### " header or EOF), and
// whether it exists at all.
func (fx *fixture) escalateBlock(id string) (string, bool) {
	fx.t.Helper()
	b, err := os.ReadFile(fx.escalatePath())
	if err != nil {
		fx.t.Fatal(err)
	}
	content := string(b)
	needle := "### D-bus-" + id
	idx := strings.Index(content, needle)
	if idx < 0 {
		return "", false
	}
	rest := content[idx:]
	if next := strings.Index(rest[len(needle):], "\n### "); next >= 0 {
		return rest[:len(needle)+next], true
	}
	return rest, true
}

// escalateIDs returns every id named by a "### D-bus-<id>" header in escalate-to-dave.md.
func (fx *fixture) escalateIDs() []string {
	fx.t.Helper()
	b, err := os.ReadFile(fx.escalatePath())
	if err != nil {
		fx.t.Fatal(err)
	}
	var ids []string
	for _, m := range dBusHeaderRe.FindAllStringSubmatch(string(b), -1) {
		ids = append(ids, m[1])
	}
	return ids
}

func malformedPseudoID(rawLine string) string {
	sum := sha256.Sum256([]byte(rawLine))
	return "malformed-" + hex.EncodeToString(sum[:])[:16]
}

type result struct {
	code int
	out  string
}

var (
	answeredRe = regexp.MustCompile(`(?m)^BUS-BROKER: ANSWERED id=(\S+) route=(from-boss|escalate)\s*$`)
	idleRe     = regexp.MustCompile(`(?m)^BUS-BROKER: IDLE\s*$`)
	lockedRe   = regexp.MustCompile(`(?m)^BUS-BROKER: LOCKED\s*$`)
)

// run invokes the REAL `sh scripts/bus-broker.sh --dir fx.dir --boss fx.bossPath() <extraArgs...>`,
// waiting up to 30s (generous -- the only intentionally slow path, §8's kill scenario, uses runAsync
// instead so it is never subject to this timeout).
func run(t *testing.T, fx *fixture, extraEnv []string, extraArgs ...string) result {
	t.Helper()
	script := filepath.Join(repoRoot(t), "scripts", "bus-broker.sh")
	if _, err := os.Stat(script); err != nil {
		t.Fatalf("the broker under test is missing: %v", err)
	}
	args := append([]string{script, "--dir", fx.dir, "--boss", fx.bossPath()}, extraArgs...)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "sh", args...)
	cmd.Env = fx.baseEnv(extraEnv)
	out, err := cmd.CombinedOutput()
	r := result{out: string(out)}
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			t.Fatalf("scripts/bus-broker.sh did not return within 30s -- output so far:\n%s", out)
		}
		ee, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatalf("could not run scripts/bus-broker.sh: %v\n%s", err, out)
		}
		r.code = ee.ExitCode()
	}
	return r
}

// runAsync starts the broker without waiting for it to exit, in its own process group (so a test can
// SIGKILL exactly that group without touching the Go test binary) -- §8 and §9 use this to catch it
// mid-flight.
func runAsync(t *testing.T, fx *fixture, extraEnv []string, extraArgs ...string) *exec.Cmd {
	t.Helper()
	script := filepath.Join(repoRoot(t), "scripts", "bus-broker.sh")
	if _, err := os.Stat(script); err != nil {
		t.Fatalf("the broker under test is missing: %v", err)
	}
	args := append([]string{script, "--dir", fx.dir, "--boss", fx.bossPath()}, extraArgs...)
	cmd := exec.Command("sh", args...)
	cmd.Env = fx.baseEnv(extraEnv)
	return cmd
}

func (fx *fixture) baseEnv(extraEnv []string) []string {
	env := []string{
		"PATH=" + os.Getenv("PATH"),
		"HOME=" + fx.stub,
		"FAKEBOSS_COUNTER=" + fx.counterPath(),
	}
	return append(env, extraEnv...)
}

func wantAnswered(t *testing.T, r result) (id, route string) {
	t.Helper()
	if r.code != 0 {
		t.Fatalf("expected exit 0 (answered), got %d\noutput:\n%s", r.code, r.out)
	}
	m := answeredRe.FindStringSubmatch(r.out)
	if m == nil {
		t.Fatalf("exit 0 but no BUS-BROKER: ANSWERED line in output:\n%s", r.out)
	}
	return m[1], m[2]
}

func wantIdle(t *testing.T, r result) {
	t.Helper()
	if r.code != 2 {
		t.Fatalf("expected exit 2 (idle), got %d\noutput:\n%s", r.code, r.out)
	}
	if !idleRe.MatchString(r.out) {
		t.Fatalf("exit 2 but no BUS-BROKER: IDLE line in output:\n%s", r.out)
	}
}

func wantLocked(t *testing.T, r result) {
	t.Helper()
	if r.code != 3 {
		t.Fatalf("expected exit 3 (locked), got %d\noutput:\n%s", r.code, r.out)
	}
	if !lockedRe.MatchString(r.out) {
		t.Fatalf("exit 3 but no BUS-BROKER: LOCKED line in output:\n%s", r.out)
	}
}

// ---- whole-tree snapshot, for G-BUS-c's confinement proof --------------------------------------------

type snapshot map[string]string // relative path -> sha256 hex

// snapshotTree hashes every regular file under root except fx.stub (test instrumentation standing in for
// the boss subprocess's own process, explicitly out of scope -- CONTRACT.md §10).
func (fx *fixture) snapshotTree() snapshot {
	fx.t.Helper()
	snap := snapshot{}
	err := filepath.Walk(fx.root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			if path == fx.stub {
				return filepath.SkipDir
			}
			return nil
		}
		rel, err := filepath.Rel(fx.root, path)
		if err != nil {
			return err
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(b)
		snap[rel] = hex.EncodeToString(sum[:])
		return nil
	})
	if err != nil {
		fx.t.Fatal(err)
	}
	return snap
}

// diffAllowed asserts every path that changed between before/after is in allowed (relative to
// filepath.Join("ops","bus")-rooted names, matched exactly).
func diffAllowed(t *testing.T, before, after snapshot, allowed map[string]bool) {
	t.Helper()
	for path, afterHash := range after {
		beforeHash, existed := before[path]
		if !existed {
			if !allowed[path] {
				t.Errorf("confinement breach: new file appeared outside the allowed set: %s", path)
			}
			continue
		}
		if beforeHash != afterHash && !allowed[path] {
			t.Errorf("confinement breach: file changed outside the allowed set: %s", path)
		}
	}
	for path := range before {
		if _, still := after[path]; !still && !allowed[path] {
			t.Errorf("confinement breach: file disappeared outside the allowed set: %s", path)
		}
	}
}

// ---- small file helpers ------------------------------------------------------------------------------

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

func readFileOrEmpty(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return ""
		}
		t.Fatal(err)
	}
	return string(b)
}
