//go:build gate

package l21

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func join(s []string) string { return strings.Join(s, "\n  ") }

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

// coreDirs are L0–L3 — the reusable NATSEC core (docs/01 §4).
//
// api/envelope is EXCLUDED from the Domain-read scan: it is the mechanism's own home, where
// Domain is declared and marshalled. Excluding the declaration site is not widening the check
// — the check is about who READS INSIDE the map, and the type that defines it must be able to
// carry it.
var coreDirs = []string{"core", "services", "api"}

// scanCore greps L0–L3 production source for a pattern. Comments stripped: comments are not
// code, and per docs/04 #5 they are not evidence either.
func scanCore(t *testing.T, pattern string) []string {
	t.Helper()
	re := regexp.MustCompile(pattern)
	root := repoRoot(t)
	var hits []string

	for _, d := range coreDirs {
		_ = filepath.WalkDir(filepath.Join(root, d), func(p string, e os.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if e.IsDir() {
				if e.Name() == "testdata" || e.Name() == "fixtures" {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
				return nil
			}
			rel, _ := filepath.Rel(root, p)
			// The mechanism's own home. See coreDirs.
			if strings.HasPrefix(rel, filepath.Join("api", "envelope")) {
				return nil
			}
			b, rerr := os.ReadFile(p)
			if rerr != nil {
				return nil
			}
			for i, line := range strings.Split(string(stripComments(b)), "\n") {
				if re.MatchString(line) {
					hits = append(hits, rel+":"+itoa(i+1)+"  "+strings.TrimSpace(line))
				}
			}
			return nil
		})
	}
	return hits
}

// scanPkg greps one package's production source.
func scanPkg(t *testing.T, pkg, pattern string) []string {
	t.Helper()
	re := regexp.MustCompile(pattern)
	root := repoRoot(t)
	var hits []string

	_ = filepath.WalkDir(filepath.Join(root, pkg), func(p string, e os.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return nil
		}
		if !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return nil
		}
		b, rerr := os.ReadFile(p)
		if rerr != nil {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		for i, line := range strings.Split(string(stripComments(b)), "\n") {
			if re.MatchString(line) {
				hits = append(hits, rel+":"+itoa(i+1)+"  "+strings.TrimSpace(line))
			}
		}
		return nil
	})
	return hits
}

func jsonEqual(t *testing.T, a, b []byte) bool {
	t.Helper()
	var x, y any
	if err := json.Unmarshal(a, &x); err != nil {
		return false
	}
	if err := json.Unmarshal(b, &y); err != nil {
		return false
	}
	ax, _ := json.Marshal(x)
	by, _ := json.Marshal(y)
	return string(ax) == string(by)
}

var lineComment = regexp.MustCompile(`(?m)//.*$`)
var blockComment = regexp.MustCompile(`(?s)/\*.*?\*/`)

func stripComments(b []byte) []byte {
	return lineComment.ReplaceAll(blockComment.ReplaceAll(b, nil), nil)
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var out []byte
	for i > 0 {
		out = append([]byte{byte('0' + i%10)}, out...)
		i /= 10
	}
	return string(out)
}
