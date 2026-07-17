//go:build gate

// Executable enforcement of docs/04-ANTIPATTERNS.md.
//
// TREE-WIDE, EVERY COMMIT, FOREVER. Not per-deliverable. Each is a real defect that shipped,
// passed its tests, and was reported green.
package antipattern

import (
	"go/ast"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// A01 — #3/#4: no flag meaning "declared but not real".
//
// A previous build's `Built` was filtered on one field only and NEVER READ, with a doc
// comment three lines above claiming otherwise. A flag for "this isn't real" is a lie with a
// schema. ABSENCE IS THE ONLY HONEST REPRESENTATION OF ABSENCE.
func TestA01_NoDeclaredButNotRealFlag(t *testing.T) {
	pat := regexp.MustCompile(`(?m)^\s*(Built|Implemented|Stub|Placeholder|NotYet\w*)\s+bool`)
	if hits := scan(t, pat); len(hits) > 0 {
		t.Fatalf("A01 FAILED — a 'declared but not real' flag exists at %v.\n"+
			"docs/04 #4. If it is not real, it is not in the tree.", hits)
	}
}

// A02 — #8: no exported production predicate whose body is a constant.
//
// A previous build's NonExtractable() was `return true` with NO PRODUCTION CALLER, while the
// box logged "Secure Enclave (non-extractable wrapping key)" over a key that could be
// exported. A predicate that cannot say "no" is not a predicate.
func TestA02_NoConstantPredicate(t *testing.T) {
	var hits []string
	walkGo(t, func(path string, f *ast.File, fset *token.FileSet) {
		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Body == nil || !fn.Name.IsExported() {
				continue
			}
			if !returnsOnlyBool(fn) || len(fn.Body.List) != 1 {
				continue
			}
			ret, ok := fn.Body.List[0].(*ast.ReturnStmt)
			if !ok || len(ret.Results) != 1 {
				continue
			}
			if id, ok := ret.Results[0].(*ast.Ident); ok && (id.Name == "true" || id.Name == "false") {
				hits = append(hits, fset.Position(fn.Pos()).String()+" "+fn.Name.Name)
			}
		}
	})
	if len(hits) > 0 {
		t.Fatalf("A02 FAILED — exported predicate(s) whose entire body is a constant:\n  %s\n"+
			"docs/04 #8.", strings.Join(hits, "\n  "))
	}
}

// A03 — #11/#12: no exported symbol whose only callers are tests.
//
// A previous build carried a ring-buffer backfill absent from the running connector, a
// Loadout, a KeyStore, a DiskGovernor, a LongTermMemory, a "Show on map" that set a selection
// nothing consumed, and a ProvisioningService with no caller in the app at all.
func TestA03_NoTestOnlyExports(t *testing.T) {
	called := map[string]bool{}
	decl := map[string]string{}

	walkGo(t, func(path string, f *ast.File, fset *token.FileSet) {
		isTest := strings.HasSuffix(path, "_test.go")
		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if ok && fn.Name.IsExported() && !isTest && fn.Recv == nil {
				decl[fn.Name.Name] = fset.Position(fn.Pos()).String()
			}
		}
		if isTest {
			return
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok {
				switch fn := call.Fun.(type) {
				case *ast.Ident:
					called[fn.Name] = true
				case *ast.SelectorExpr:
					called[fn.Sel.Name] = true
				}
			}
			return true
		})
	})

	var dead []string
	for name, pos := range decl {
		if !called[name] && !isEntrypoint(name) {
			dead = append(dead, pos+" "+name)
		}
	}
	if len(dead) > 0 {
		t.Fatalf("A03 FAILED — exported symbol(s) with no production caller:\n  %s\n"+
			"docs/04 #11/#12. Wire it or delete it. A stub is a lie with a timestamp.",
			strings.Join(dead, "\n  "))
	}
}

// A04 — no fake controls.
//
// A recipe or script that silently succeeds is a control that does nothing while reporting
// that it did. A previous build's thermal actuator SWALLOWED EVERY ERROR while the log said
// "thermal shed actuator active".
func TestA04_NoFakeControls(t *testing.T) {
	root := repoRoot(t)
	var hits []string

	check := func(rel string, b []byte) {
		for i, line := range strings.Split(string(b), "\n") {
			if strings.Contains(line, "|| true") || strings.Contains(line, "|| exit 0") {
				hits = append(hits, rel+":"+itoa(i+1))
			}
		}
	}
	for _, f := range []string{"justfile", ".pre-commit-config.yaml"} {
		if b, err := os.ReadFile(filepath.Join(root, f)); err == nil {
			check(f, b)
		}
	}
	_ = filepath.WalkDir(filepath.Join(root, "scripts"), func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if b, rerr := os.ReadFile(p); rerr == nil {
			rel, _ := filepath.Rel(root, p)
			check(rel, b)
		}
		return nil
	})

	if len(hits) > 0 {
		t.Fatalf("A04 FAILED — fake control(s) at %v.\n"+
			"docs/03-METHOD.md: no fake controls, no `|| true`. A red gate is a hard stop.", hits)
	}
}

// A05 — Python lives in exactly two places.
//
// docs/05-REPO.md §2: ingestion/ (provisioning-time, online, outside the self-heal path) and
// inside the sandbox (where it is the point). THE CORE IS PYTHON-FREE and docs/01 §5.3
// depends on it — a recovery path that needs a Python environment is a recovery path that
// fails when the environment is what broke.
func TestA05_PythonZoning(t *testing.T) {
	root := repoRoot(t)
	var hits []string
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		if d.IsDir() {
			switch {
			case strings.HasPrefix(rel, ".git"), strings.HasPrefix(rel, ".venv"),
				strings.HasPrefix(rel, "ingestion"), strings.HasPrefix(rel, "sandbox"),
				strings.HasPrefix(rel, "eval"), d.Name() == "__pycache__":
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(p, ".py") {
			hits = append(hits, rel)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) > 0 {
		t.Fatalf("A05 FAILED — Python outside ingestion/ and the sandbox:\n  %s\n"+
			"docs/05-REPO.md §2. The core is Python-free; the self-heal reasoning depends on it.",
			strings.Join(hits, "\n  "))
	}
}
