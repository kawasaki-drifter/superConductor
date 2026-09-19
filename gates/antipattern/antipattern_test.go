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
	"sort"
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
//
// A reference must resolve to THIS symbol's home package, not merely share its bare name. An
// earlier version of this gate keyed uses by bare name in a flat map, so a foreign call whose
// selector spelled the same name credited the local export: `ed25519.Verify` masked core/auth's
// dead `Verify`, `os.Open`/`sql.Open` masked knowledge's dead `Open`, and the `Envelope.Validate()`
// METHOD masked grounding's dead top-level `Validate`. Three genuinely-dead exports read as wired.
// (Found by the builder — REPORT-SPINE-auth.md H1 — handed back because this is a reviewer gate;
// fixed here and recorded in REVIEW-SPINE-accept-s4.md.) So uses are keyed by (home-package-dir,
// name): a bare ident resolves in its own file's package; a selector `q.Name` credits `Name` only
// when `q` is an import that resolves to the home package. A cross-package internal call
// (`capability.NewRegistry`) still counts; a foreign call that merely shares the name does not.
// AMENDMENT (r60, OPEN-FINDINGS `24SPILL-P21`): the census is EXTRACTED from the assertion, unchanged, so
// that a SECOND gate can read the same one list. A03 is COMMITTED RED by design — it is the
// governance-precedes-consumer ledger — and a permanently-red verdict cannot carry a signal: `24SPILL-P21`
// measured a real product mutation whose ONLY effect anywhere in the 65-package exam was this ledger moving
// from 14 entries to 15, inside a failure body a human has to count by hand. `g_a03_ledger_test.go` is the
// readable half. Two lists would be `24TRIP-P6`'s defect, so there is one, and it is this one.
// creditValueRef is the PROPOSED FIX's helper (24TRIP-P27, prepared not applied): credits a bare
// function-value reference the same way a call is credited -- `x := pkg.Func` / `var x = pkg.Func`.
// Mirrors the existing CallExpr SelectorExpr handling exactly, so it inherits the same "only an
// internal import alias counts" discipline that keeps a foreign package from masking a local export.
func creditValueRef(expr ast.Expr, dir string, aliasDir map[string]string, dotDirs []string, called map[string]bool) {
	switch e := expr.(type) {
	case *ast.Ident:
		called[dir+"\x00"+e.Name] = true
		for _, dd := range dotDirs {
			called[dd+"\x00"+e.Name] = true
		}
	case *ast.SelectorExpr:
		if q, ok := e.X.(*ast.Ident); ok {
			if dd, ok := aliasDir[q.Name]; ok {
				called[dd+"\x00"+e.Sel.Name] = true
			}
		}
	}
}

func a03DeadSet(t *testing.T) map[string]string {
	t.Helper()
	const modPrefix = "superconductor/"
	// The module ROOT package (`package superconductor`, repo root) is imported by the BARE path
	// "superconductor" with no trailing slash, so the `modPrefix` match below drops it. Recognised
	// separately and mapped to dir "." — its home dir. (OPEN-FINDINGS `24TRIP-P16`: the slash-only
	// prefix left every cross-package caller of a root-package export uncredited, so a live export read
	// dead and `TestA03Ledger_TheStandingSetIsFrozen` carried a false positive 33 commits. The map is
	// NARROW — the bare import resolves to dir "." and nothing else; the no-caller flag is untouched, so
	// a genuinely-uncalled root export is still reported dead.)
	const modRoot = "superconductor"

	type fileInfo struct {
		dir    string
		isTest bool
		f      *ast.File
	}
	var files []fileInfo
	pkgNameByDir := map[string]string{} // production package dir -> declared package name
	declPos := map[string]string{}      // "dir\x00Name" -> position of an exported top-level func

	walkGo(t, func(path string, f *ast.File, fset *token.FileSet) {
		// `ops/` holds frozen evidence harnesses (`ops/*-evidence/`, `package main` probes that import
		// the product to MEASURE it) and prepared diffs. They are history, not production: crediting an
		// evidence probe as a caller is a FALSE DISCHARGE — `ChunkMentionsAllEntities` and
		// `ExtractEntityWords` read as "wired" the day `24RETR-P19`/`24RETR-P20` landed probes that call
		// them, while their production callers stayed at zero (REVIEW-r152). Excluding `ops/` on BOTH
		// sides (no reference credits a symbol; no `ops/` declaration becomes a dead-export candidate)
		// keeps the walk consistent with `walkGo`'s own skips of `gates/` and `eval/`.
		if strings.HasPrefix(path, "ops/") {
			return
		}
		dir := filepath.Dir(path)
		isTest := strings.HasSuffix(path, "_test.go")
		if !isTest {
			pkgNameByDir[dir] = f.Name.Name // one production package per dir
			for _, d := range f.Decls {
				fn, ok := d.(*ast.FuncDecl)
				if ok && fn.Name.IsExported() && fn.Recv == nil {
					declPos[dir+"\x00"+fn.Name.Name] = fset.Position(fn.Pos()).String()
				}
			}
		}
		files = append(files, fileInfo{dir, isTest, f})
	})

	// Collect production references keyed by the home package they resolve to. Test files never
	// count (#11/#12: test-only callers are exactly what this catches).
	called := map[string]bool{} // "dir\x00Name"
	for _, fi := range files {
		if fi.isTest {
			continue
		}
		// This file's INTERNAL imports: local alias -> home package dir. Foreign imports can never
		// reference a repo export, so they are dropped here — which is what un-masks ed25519.Verify.
		aliasDir := map[string]string{}
		var dotDirs []string
		for _, imp := range fi.f.Imports {
			p := strings.Trim(imp.Path.Value, `"`)
			var targetDir string
			switch {
			case p == modRoot:
				targetDir = "." // the module root package's home dir
			case strings.HasPrefix(p, modPrefix):
				targetDir = strings.TrimPrefix(p, modPrefix)
			default:
				continue // foreign imports can never reference a repo export
			}
			switch {
			case imp.Name == nil:
				name, ok := pkgNameByDir[targetDir]
				if !ok {
					name = targetDir[strings.LastIndex(targetDir, "/")+1:]
				}
				aliasDir[name] = targetDir
			case imp.Name.Name == ".":
				dotDirs = append(dotDirs, targetDir) // exports enter scope unqualified
			case imp.Name.Name == "_":
				// blank import: side-effects only, no names in scope
			default:
				aliasDir[imp.Name.Name] = targetDir
			}
		}
		// Count CALLS only (as the original gate did): a call's Fun is never a declaration/field
		// name, so a func's own `func Foo` decl cannot self-credit. The one change from the
		// original is per-package keying of the call target.
		ast.Inspect(fi.f, func(n ast.Node) bool {
			switch node := n.(type) {
			case *ast.CallExpr:
				switch fn := node.Fun.(type) {
				case *ast.Ident:
					// A bare call resolves in the file's own package, or in a dot-imported one.
					called[fi.dir+"\x00"+fn.Name] = true
					for _, dd := range dotDirs {
						called[dd+"\x00"+fn.Name] = true
					}
				case *ast.SelectorExpr:
					// q.Foo(): credit Foo to q's home package ONLY when q is an internal import
					// alias. `ed25519.Verify` (foreign) and `e.Validate()` (a value receiver) both
					// fail this and no longer mask a local export.
					if q, ok := fn.X.(*ast.Ident); ok {
						if dd, ok := aliasDir[q.Name]; ok {
							called[dd+"\x00"+fn.Sel.Name] = true
						}
					}
				}
			case *ast.AssignStmt:
				// PROPOSED FIX (24TRIP-P27): credit a bare function-VALUE reference, not only a
				// call -- `scoreOf := grounding.ChunkEntailmentScoreWithFallback`, invoked later
				// via the variable, never via a direct `grounding.Foo(...)` CallExpr this census
				// could otherwise see. MEASURED: this is how 4 of the 9 symbols flagged
				// "ADDED" (ChunkBacksClaimWithFallback, ChunkEntailmentScoreWithFallback,
				// WholeChunkBacksClaimWithFallback, WholeChunkEntailmentScoreWithFallback) are
				// actually wired in production (cmd/scd/attribute.go, services/agent/backing.go)
				// -- a real caller, invisible to a census that only recognizes CallExpr.
				for _, rhs := range node.Rhs {
					creditValueRef(rhs, fi.dir, aliasDir, dotDirs, called)
				}
			case *ast.ValueSpec:
				// The same idiom via `var x = pkg.Func` instead of `:=` / `=`.
				for _, rhs := range node.Values {
					creditValueRef(rhs, fi.dir, aliasDir, dotDirs, called)
				}
			}
			return true
		})
	}

	// Keyed WITHOUT the position, because a file:line moves on every unrelated edit and the ledger's
	// membership does not. The value keeps the position for the human-facing failure body.
	dead := map[string]string{} // "<pkg dir>/<Name>" -> "<file:line:col> <Name>"
	for key, pos := range declPos {
		name := key[strings.LastIndex(key, "\x00")+1:]
		if !called[key] && !isEntrypoint(name) {
			dead[strings.Replace(key, "\x00", "/", 1)] = pos + " " + name
		}
	}
	return dead
}

func TestA03_NoTestOnlyExports(t *testing.T) {
	dead := make([]string, 0, 16)
	for _, pos := range a03DeadSet(t) {
		dead = append(dead, pos)
	}
	sort.Strings(dead)
	if len(dead) > 0 {
		// THE COUNT IS PRINTED, and that is `24SPILL-P21`'s own secondary remedy applied at the cheapest
		// site: this body is the only place the ledger's size was ever visible, and it was visible only to a
		// reader willing to count lines.
		t.Fatalf("A03 FAILED — %d exported symbol(s) with no production caller:\n  %s\n"+
			"docs/04 #11/#12. Wire it or delete it. A stub is a lie with a timestamp.\n"+
			"A03 LEDGER SIZE: %d. If this number moved, `TestA03Ledger_TheStandingSetIsFrozen` says WHICH "+
			"entries moved and in which direction — read that failure, not this one.",
			len(dead), strings.Join(dead, "\n  "), len(dead))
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
			// EXACT top-level names, not prefixes (REVIEW r153 hole 1; a05SkippedTopDir): `evaluator/`,
			// `ingestion-old/`, `sandboxes/` and `.github/` are not forgiven Python by looking like these.
			case a05SkippedTopDir(rel), d.Name() == "__pycache__":
				return filepath.SkipDir
			// D-3 (delegated, ops/conductor/DECISIONS-LOG.md): archived probe/harness Python under
			// `ops/<name>-evidence/` is outside the product tree this rule zones. EXACT segments —
			// see a05EvidenceDir; the exemption's premise (nothing shipped reads ops/) is observed by
			// TestA05_ProductTreeNamesNoOpsPath, not asserted here.
			case a05EvidenceDir(rel):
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
