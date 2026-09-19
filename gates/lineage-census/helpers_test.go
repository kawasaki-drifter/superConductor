//go:build gate

// G-LIN (24LINEAGE-P2) — shared fixture machinery. See CONTRACT.md §0: every gate runs the REAL
// scripts/lineage.sh against a temp tree and reads only its exit code and its printed lines.
package lineagecensus

import (
	"context"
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

type result struct {
	code int
	out  string
}

var summaryRe = regexp.MustCompile(`(?m)^LINEAGE: files=(\d+) json-bindings=(\d+) violations=(\d+)$`)

// census runs `sh scripts/lineage.sh --check --root <root> <extra...>` with env (nil = inherit).
func census(t *testing.T, root string, env []string, extra ...string) result {
	t.Helper()
	script := filepath.Join(repoRoot(t), "scripts", "lineage.sh")
	if _, err := os.Stat(script); err != nil {
		t.Fatalf("the census under test is missing: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 180*time.Second)
	defer cancel()
	args := append([]string{script, "--check", "--root", root}, extra...)
	cmd := exec.CommandContext(ctx, "sh", args...)
	if env != nil {
		cmd.Env = env
	}
	out, err := cmd.CombinedOutput()
	r := result{out: string(out)}
	if err != nil {
		var ee *exec.ExitError
		if !errors.As(err, &ee) {
			t.Fatalf("could not run the census: %v", err)
		}
		r.code = ee.ExitCode()
	}
	return r
}

func write(t *testing.T, root, rel, body string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// newBase builds a CLEAN fixture that clears both anti-vacuity floors: >=25 walked files and one
// `ollama_tag` line. Nothing in it names an excluded family.
func newBase(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	write(t, root, "provisioning/loadout.json", "{\n  \"models\": [\n    {\n      \"role\": \"reason\",\n      \"ollama_tag\": \"olmo3:7b\"\n    }\n  ]\n}\n")
	for i := 0; i < 20; i++ {
		write(t, root, fmt.Sprintf("svc/s%02d.go", i), fmt.Sprintf("package svc\n\nfunc F%02d(s string) int { return len(s) + %d }\n", i, i))
	}
	for i := 0; i < 6; i++ {
		write(t, root, fmt.Sprintf("scripts/s%02d.sh", i), fmt.Sprintf("#!/bin/sh\necho step %d\n", i))
	}
	for i := 0; i < 6; i++ {
		write(t, root, fmt.Sprintf("tools/t%02d.py", i), fmt.Sprintf("def f%02d():\n    return %d\n", i, i))
	}
	return root
}

func parseSummary(t *testing.T, out string) (files, violations int) {
	t.Helper()
	m := summaryRe.FindStringSubmatch(out)
	if m == nil {
		t.Fatalf("no `LINEAGE: files=… json-bindings=… violations=…` summary line in:\n%s", out)
	}
	files, _ = strconv.Atoi(m[1])
	violations, _ = strconv.Atoi(m[3])
	return
}

// baseClean is the control every gate leans on: the fixture itself answers 0 / violations=0. Without it a RED
// could be the fixture's fault, not the census's.
func baseClean(t *testing.T, root string) {
	t.Helper()
	r := census(t, root, nil)
	if r.code != 0 {
		t.Fatalf("FIXTURE INVALID — the clean base did not answer exit 0 (got %d):\n%s", r.code, r.out)
	}
	files, v := parseSummary(t, r.out)
	if v != 0 || files < 25 {
		t.Fatalf("FIXTURE INVALID — base is files=%d violations=%d, want >=25 / 0:\n%s", files, v, r.out)
	}
}

// probe drops ONE file into the fixture, runs the census, removes the file. The base is shared across cases.
func probe(t *testing.T, root, rel, body string, extra ...string) result {
	t.Helper()
	write(t, root, rel, body)
	defer func() { _ = os.Remove(filepath.Join(root, filepath.FromSlash(rel))) }()
	return census(t, root, nil, extra...)
}

// hasBound reports a `BOUND-<KIND> <rel>:<line>` line naming rel.
func hasBound(out, rel string) bool {
	return regexp.MustCompile(`(?m)^BOUND-[A-Z]+ ` + regexp.QuoteMeta(rel) + `:`).MatchString(out)
}

func noSummary(out string) bool {
	return !strings.Contains(out, "files=") && !strings.Contains(out, "violations=")
}

// wantCaught: exit 1 AND a violation line that names the file — caught, and for the right reason (an exit 2
// "cannot answer" would also be non-zero).
func wantCaught(t *testing.T, r result, rel string) {
	t.Helper()
	if r.code != 1 || !hasBound(r.out, rel) {
		t.Errorf("NOT CAUGHT: %s — want exit 1 and a `BOUND-… %s:<line>` line, got exit %d:\n%s", rel, rel, r.code, r.out)
	}
}

// wantClean: exit 0 and violations=0.
func wantClean(t *testing.T, r result, what string) {
	t.Helper()
	if r.code != 0 {
		t.Errorf("FALSE POSITIVE: %s — want exit 0, got exit %d:\n%s", what, r.code, r.out)
		return
	}
	if _, v := parseSummary(t, r.out); v != 0 {
		t.Errorf("FALSE POSITIVE: %s — exit 0 but violations=%d:\n%s", what, v, r.out)
	}
}

func sane(s string) string {
	return strings.NewReplacer("/", "_", " ", "_", ":", "_", "*", "_").Replace(s)
}
