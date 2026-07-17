//go:build gate

package antipattern

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func itoa(i int) string { return strconv.Itoa(i) }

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

// walkGo visits every production Go file.
//
// gates/ is skipped: a gate may name a forbidden construct in order to forbid it, and a
// previous build's own read-gate tripped on exactly that. eval/, fixtures/ and testdata/ are
// skipped for the same reason — a fixture may BE a violation, deliberately.
func walkGo(t *testing.T, fn func(path string, f *ast.File, fset *token.FileSet)) {
	t.Helper()
	root := repoRoot(t)
	fset := token.NewFileSet()
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", "gates", "vendor", "node_modules", "eval", "fixtures", "testdata":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(p, ".go") {
			return nil
		}
		f, perr := parser.ParseFile(fset, p, nil, parser.ParseComments)
		if perr != nil {
			return nil // unparseable is the compiler's problem, not this gate's
		}
		rel, _ := filepath.Rel(root, p)
		fn(rel, f, fset)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// scan greps production Go source with comments STRIPPED.
//
// Comments are not code — and per docs/04 #5 they are not evidence either. A comment naming a
// forbidden construct must not trip a gate; it must also not be trusted to describe one.
func scan(t *testing.T, pat *regexp.Regexp) []string {
	t.Helper()
	root := repoRoot(t)
	var hits []string
	walkGo(t, func(path string, f *ast.File, fset *token.FileSet) {
		b, err := os.ReadFile(filepath.Join(root, path))
		if err != nil {
			return
		}
		if pat.Match(stripComments(b)) {
			hits = append(hits, path)
		}
	})
	return hits
}

var lineComment = regexp.MustCompile(`(?m)//.*$`)
var blockComment = regexp.MustCompile(`(?s)/\*.*?\*/`)

func stripComments(b []byte) []byte {
	return lineComment.ReplaceAll(blockComment.ReplaceAll(b, nil), nil)
}

func returnsOnlyBool(fn *ast.FuncDecl) bool {
	if fn.Type.Results == nil || len(fn.Type.Results.List) != 1 {
		return false
	}
	id, ok := fn.Type.Results.List[0].Type.(*ast.Ident)
	return ok && id.Name == "bool"
}

// isEntrypoint exempts symbols the toolchain calls rather than the code.
func isEntrypoint(name string) bool {
	switch name {
	case "Main", "New", "String", "Error", "ServeHTTP":
		return true
	}
	return false
}
