//go:build gate

package l22

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"superconductor/services/knowledge"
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

func open(t *testing.T) *knowledge.Store {
	t.Helper()
	return openAt(t, filepath.Join(t.TempDir(), "store.db"))
}

func openAt(t *testing.T, path string) *knowledge.Store {
	t.Helper()
	s, err := knowledge.Open(path)
	if err != nil {
		t.Fatalf("knowledge.Open(%q): %v", path, err)
	}
	return s
}

// seeded returns a store whose corpus has content.
//
// FIELD-REAL NOTE: the corpus is written by ingestion/ at provisioning time, not by the
// serving process (that is G2.2b). So this uses the REAL ingestion program against a real
// fixture document — it does not reach around into the store and inject chunks. A gate whose
// input the gate itself manufactured is not a gate (docs/03-METHOD.md).
func seeded(t *testing.T) *knowledge.Store {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "store.db")

	root := repoRoot(t)
	fixture := filepath.Join(root, "gates", "L2.2", "fixtures", "corpus")
	if _, err := os.Stat(fixture); err != nil {
		t.Skipf("G2.2e needs the corpus fixture at %s — reviewer to supply", fixture)
	}

	cmd := exec.Command("uv", "run", "python", "-m", "ingestion", "--source", fixture, "--out", path)
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("the real ingestion program failed — this gate must not fake its input:\n%s", out)
	}
	return openAt(t, path)
}

func unexpectedFiles(t *testing.T, dir, main string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var extra []string
	for _, e := range entries {
		n := e.Name()
		// sqlite's own journal/WAL/shm siblings are the one file, in sqlite's terms.
		if n == main || strings.HasPrefix(n, main+"-") {
			continue
		}
		extra = append(extra, n)
	}
	return extra
}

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
				hits = append(hits, rel+":"+strconv.Itoa(i+1)+"  "+strings.TrimSpace(line))
			}
		}
		return nil
	})
	return hits
}

var lineComment = regexp.MustCompile(`(?m)//.*$`)
var blockComment = regexp.MustCompile(`(?s)/\*.*?\*/`)

func stripComments(b []byte) []byte {
	return lineComment.ReplaceAll(blockComment.ReplaceAll(b, nil), nil)
}
