//go:build gate

// Gate G-CELL-a — THE CLASS RULE A FIX FREEZES FOR ITS SUCCESSORS MUST BE THE RULE THE MECHANISM HAS.
//
// OPEN-FINDINGS `24SPILL-P8` (LOW — latent; prover pass 83; **OPEN · BUILDER, gate first: REVIEWER**).
// `gates/scan-destination/CONTRACT.md` is the specification; §0 declares both that this unit was authored
// after the code and that it is GREEN AT HEAD by the row's own reasoning.
//
// THE FINDING IN ONE SENTENCE. `24SPILL-P7`'s fix froze its class rule as *"`database/sql` composes the
// offending column value into a Scan error whenever the destination is NUMERIC"*, and the mechanism is
// wider than that word: a `*bool` destination goes through `driver.Bool.ConvertValue` and composes the cell
// with `%v`, not through the reflection branch that composes with `%q`. **The stated rule names one
// composer and there are two**, and a bool is not numeric — so a builder adding an `is_redacted` column and
// consulting the frozen rule would CORRECTLY clear a destination that leaks.
//
// SO THE PERIMETER IS STATED BY ITS SAFE SIDE, AND THE SAFE SIDE IS MEASURED RATHER THAN BELIEVED. What
// leaks is an open list of stdlib code paths that grows when `database/sql` does; what is safe is short,
// closed and checkable. This gate measures the mechanism through the product's own driver every run, and
// then asks the product whether all of its corpus-read destinations are on the measured-safe side.
package scandestination

import (
	"database/sql"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	_ "modernc.org/sqlite" // the product's own driver (go.mod). The mechanism under measurement is its.
)

// The canary is shaped like corpus content: it carries a document path, which is the class `24SPILL-P1` is
// about. It goes into an INTEGER-declared column, which SQLite permits — a declared type is an affinity,
// not a constraint, and that is the whole precondition of this family.
const cellCanary = "CELL-CANARY-/missions/sandpiper/CLASSIFIED-annex-D-4f10ab.pdf"

// scannerCell is a destination implementing sql.Scanner. It is the SHAPE the product's fix uses, written
// here independently: this gate imports nothing from the product (CONTRACT §3), so the safe side is
// measured against a type this file owns rather than against the product's own.
type scannerCell struct{ raw any }

func (c *scannerCell) Scan(src any) error {
	c.raw = src
	return fmt.Errorf("this cell is not an integer")
}

// =============================================================================
// PART 1 — THE MEASUREMENT. Which destination kinds does the mechanism actually disclose through?
// =============================================================================

type kindResult struct {
	kind    string
	safe    bool // the reviewer's declared SAFE side (CONTRACT §2)
	err     string
	leaked  bool
	errored bool
}

func measureKinds(t *testing.T) []kindResult {
	t.Helper()
	path := filepath.Join(t.TempDir(), "cells.db")
	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatalf("G-CELL-a INCONCLUSIVE: opening a scratch store with the product's driver: %v", err)
	}
	defer func() { _ = db.Close() }()

	if _, err := db.Exec(`CREATE TABLE cells (c INTEGER)`); err != nil {
		t.Fatalf("G-CELL-a INCONCLUSIVE: creating the fixture table: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO cells (c) VALUES (?)`, cellCanary); err != nil {
		t.Fatalf("G-CELL-a INCONCLUSIVE: writing a corpus-shaped string into an INTEGER-declared column: %v\n"+
			"If the driver has started REFUSING this write, the precondition of the whole 24SPILL-P7/P8 family\n"+
			"has changed and that is a finding in itself — a declared type in SQLite is an affinity, not a\n"+
			"constraint.", err)
	}
	// CONTROL ON THE FIXTURE: the cell really is a string in the file, asked of the FILE.
	var typ string
	if err := db.QueryRow(`SELECT typeof(c) FROM cells`).Scan(&typ); err != nil || typ != "text" {
		t.Fatalf("G-CELL-a INCONCLUSIVE: the poisoned cell's storage class is %q (err %v), not \"text\", so the\n"+
			"conversion this gate measures is not the one that happens in the field.", typ, err)
	}

	var (
		s    string
		i    int
		i64  int64
		u64  uint64
		f64  float64
		b    bool
		by   []byte
		any_ any
		sc   scannerCell
	)
	// THE SAFE SIDE IS THE ROW'S OWN: "every scan destination that is not a string or a sql.Scanner".
	dests := []struct {
		kind string
		safe bool
		into any
	}{
		{"*string", true, &s},
		{"sql.Scanner", true, &sc},
		{"*int", false, &i},
		{"*int64", false, &i64},
		{"*uint64", false, &u64},
		{"*float64", false, &f64},
		{"*bool", false, &b},
		{"*[]byte", false, &by},
		{"*any", false, &any_},
	}

	var out []kindResult
	for _, d := range dests {
		err := db.QueryRow(`SELECT c FROM cells`).Scan(d.into)
		r := kindResult{kind: d.kind, safe: d.safe}
		if err != nil {
			r.errored, r.err = true, err.Error()
			r.leaked = strings.Contains(err.Error(), cellCanary)
		}
		out = append(out, r)
	}
	return out
}

// =============================================================================
// PART 2 — THE CENSUS. Are the product's corpus-read destinations on the measured-safe side?
// =============================================================================

type destination struct {
	fn, file string
	line     int
	expr     string
	typ      string
	inScope  bool // the enclosing function reads a corpus table
	verdict  string
}

func TestGCELLa_EveryCorpusReadScanDestinationIsOnTheMeasuredSafeSide(t *testing.T) {
	// --- PART 1 RUNS FIRST: THE SAFE SIDE IS MEASURED BEFORE THE CENSUS IS BELIEVED. --------------
	kinds := measureKinds(t)

	var km strings.Builder
	for _, k := range kinds {
		side := "off the safe side"
		if k.safe {
			side = "DECLARED SAFE"
		}
		mark := "clean"
		switch {
		case k.leaked:
			mark = "***DISCLOSES THE CELL***"
		case !k.errored:
			mark = "accepted the value (no error at all)"
		}
		fmt.Fprintf(&km, "  %-12s %-18s %-38s %s\n", k.kind, side, mark, truncate(k.err, 150))
	}
	t.Logf("G-CELL-a MEASUREMENT — one corpus-shaped string in an INTEGER-declared cell, read through the\n"+
		"product's own driver and the real database/sql, into one destination of each kind\n%s", km.String())

	// --- CLAUSE 1: EVERY KIND ON THE SAFE SIDE MUST MEASURE CLEAN. --------------------------------
	for _, k := range kinds {
		if k.safe && k.leaked {
			t.Fatalf("G-CELL-a FAILED AT THE ROOT: the destination kind %s is on the perimeter's SAFE SIDE and it\n"+
				"DISCLOSED the cell.\n      %s\n\n"+
				"THIS IS NOT A DEFECT IN `services/knowledge`; IT IS THE CLASS RULE UNDER IT BEING FALSE. The\n"+
				"`24SPILL-P7` fix rests on exactly this: a destination implementing `sql.Scanner` is handed the raw\n"+
				"driver value and `database/sql` formats nothing. If that has stopped being true — a Go release, a\n"+
				"driver change — then the shipped fix withholds nothing and the whole family is reopened. The census\n"+
				"below is not run, because a census against a false safe side would report the product clean while\n"+
				"the mechanism leaks.", k.kind, k.err)
		}
	}

	// --- CLAUSE 2: SOMETHING OFF THE SAFE SIDE MUST DISCLOSE (ANTI-VACUITY). ----------------------
	//
	// ⚠️ AND IT IS A FLOOR OVER THE WHOLE SET, NEVER A CLAIM ABOUT ANY MEMBER. The matrix REPORTS that
	// `*bool` discloses — that report is `24SPILL-P8`, executable and re-measured every run — but a clause
	// that FAILED when a particular leak stopped would be a gate defending the defect.
	leaking := 0
	for _, k := range kinds {
		if k.leaked {
			leaking++
		}
	}
	if leaking == 0 {
		t.Fatalf("G-CELL-a INCONCLUSIVE: not one destination kind disclosed the cell, so this harness is not\n" +
			"reaching the mechanism it exists to measure and every clean verdict it gives is a fact about\n" +
			"itself. `database/sql` composes the offending column value into a Scan error on more than one\n" +
			"path; if none of them fired here, the fixture or the driver registration is wrong.")
	}

	// --- PART 2: THE CENSUS. ----------------------------------------------------------------------
	root := repoRoot(t)
	dests := censusScanDestinations(t, filepath.Join(root, "services", "knowledge"))
	if len(dests) == 0 {
		t.Fatalf("G-CELL-a INCONCLUSIVE: the census found no scan destinations at all in services/knowledge,\n" +
			"which cannot be true — the corpus read path is built on them. A census returning zero is a broken\n" +
			"census reporting a clean result (docs/04 #3).")
	}

	safeKind := map[string]bool{}
	for _, k := range kinds {
		if k.safe && !k.leaked {
			safeKind[k.kind] = true
		}
	}

	var cm strings.Builder
	inPerimeter, bad := 0, []destination{}
	for i := range dests {
		d := &dests[i]
		switch {
		case d.typ == "string":
			d.verdict = "SAFE (string)"
		case d.typ == "sql.Scanner":
			d.verdict = "SAFE (sql.Scanner)"
		default:
			d.verdict = "***OFF THE SAFE SIDE*** (" + d.typ + ")"
		}
		scope := "reported only — not a corpus read"
		if d.inScope {
			scope = "CORPUS READ PATH"
			inPerimeter++
			if d.typ != "string" && d.typ != "sql.Scanner" {
				bad = append(bad, *d)
			}
		}
		fmt.Fprintf(&cm, "  %-24s %s:%-4d %-26s %-34s %s\n", d.fn, d.file, d.line, d.expr, d.verdict, scope)
	}
	t.Logf("G-CELL-a CENSUS — every scan destination in services/knowledge, with the corpus read path marked\n"+
		"%d destinations found, %d of them on the corpus read path\n%s", len(dests), inPerimeter, cm.String())

	if !safeKind["*string"] || !safeKind["sql.Scanner"] {
		t.Fatalf("G-CELL-a INCONCLUSIVE: the census's own safe side did not survive the measurement above, so\n" +
			"its verdicts mean nothing.")
	}
	if inPerimeter == 0 {
		t.Fatalf("G-CELL-a INCONCLUSIVE: the census found scan destinations but none on the corpus read path.\n" +
			"Either the corpus reads have moved out of this package or the perimeter detector has stopped\n" +
			"recognising them; either way the clean verdict below is about nothing.")
	}
	if len(bad) == 0 {
		return
	}

	var b strings.Builder
	for _, d := range bad {
		fmt.Fprintf(&b, "  %s (%s:%d) scans into %s, whose type is %s\n", d.fn, d.file, d.line, d.expr, d.typ)
	}
	t.Errorf("G-CELL-a FAILED (24SPILL-P8): %d DESTINATION(S) ON THE CORPUS READ PATH ARE NEITHER A STRING NOR A\n"+
		"`sql.Scanner`, AND ARE THEREFORE ON THE SIDE OF THE PERIMETER `database/sql` FORMATS THE CELL INTO.\n\n%s\n"+
		"WHY THIS IS RED EVEN IF NOTHING LEAKS TODAY. A declared type in SQLite is an affinity, not a\n"+
		"constraint, and nothing between the extractor and the INSERT enforces one — `ingestion/corpus.py`\n"+
		"annotates its locators `int` on a dataclass and Python does not enforce annotations at runtime. The\n"+
		"cell that reaches this destination is whatever ingestion wrote, and the destination decides whether\n"+
		"`database/sql` renders it into an error that `cmd/scd` logs whole onto `runDir/target.log` —\n"+
		"plaintext, mode 0644, on the volume carrying the sealed store and OUTSIDE it, surviving a completed\n"+
		"and honest zeroize.\n\n"+
		"AND THE RULE THAT WOULD CLEAR IT IS MEASURABLY FALSE. `24SPILL-P7` froze the class as *\"whenever the\n"+
		"destination is NUMERIC\"*. The measurement above is this gate's answer: the leak has more than one\n"+
		"composer — the reflection branch renders with `%%q`, `driver.Bool.ConvertValue` renders with `%%v` —\n"+
		"and a bool is not numeric. A destination that reads naturally as a flag (`is_redacted`,\n"+
		"`ocr_verified`, `has_table`) is exactly the member a builder consulting that rule would CORRECTLY\n"+
		"clear, and the failure would be silent, looking precisely as `24SPILL-P7` looked before pass 82.\n\n"+
		"WHAT MAKES IT GREEN. A destination that is a string, or one that implements `sql.Scanner` and is\n"+
		"therefore handed the raw driver value with nothing formatted. This gate names no type and no\n"+
		"mechanism: the safe side is the one it MEASURED in the same run, above.\n\n"+
		"⚠️ AND `gates/knowledge-spill` `G-KSP-b` MAY WELL BE GREEN WHILE THIS IS RED. That is not a\n"+
		"contradiction, it is the row: `G-KSP-b` poisons the columns of TODAY's schema and asks what the error\n"+
		"discloses, so it cannot fail on a member of the class that has no instance yet. A gate over the RULE\n"+
		"and a gate over the EFFECT are different gates, and this unit exists because the effect gate's green\n"+
		"is honest and incomplete.",
		len(bad), b.String())
}

// =============================================================================
// The census. It reads SOURCE — this gate imports nothing from the product (CONTRACT §3).
// =============================================================================

// censusScanDestinations finds every `…Scan(&x, …)` call in a package's non-test sources and resolves each
// destination's declared type. It names no function: the corpus read path is the set of functions whose own
// query text reads a corpus table.
func censusScanDestinations(t *testing.T, dir string) []destination {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("G-CELL-a INCONCLUSIVE: reading %s: %v", dir, err)
	}

	fset := token.NewFileSet()
	var files []*ast.File
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, perr := parser.ParseFile(fset, filepath.Join(dir, name), nil, parser.SkipObjectResolution)
		if perr != nil {
			t.Fatalf("G-CELL-a INCONCLUSIVE: parsing %s: %v\nA file the census cannot read is a file the census\n"+
				"has not measured, and that must not read as clean.", name, perr)
		}
		files = append(files, f)
	}

	// The package's own declarations: struct fields, and the named types that implement sql.Scanner by
	// carrying a `Scan` method. Both are resolved from the package, never assumed.
	fields := map[string]map[string]string{} // type -> field -> type expr
	scanners := map[string]bool{}            // named type with a Scan method
	for _, f := range files {
		// STRUCT TYPES ARE COLLECTED AT EVERY DEPTH, not only at package level: a destination whose type is
		// declared INSIDE the function that scans into it (`type recRow struct{…}`) is a real shape in this
		// package, and a census that could not resolve it would fail loudly on code it has nothing to say
		// about. Measured on the first run: `carryRecord` is exactly that.
		ast.Inspect(f, func(n ast.Node) bool {
			ts, ok := n.(*ast.TypeSpec)
			if !ok {
				return true
			}
			st, ok := ts.Type.(*ast.StructType)
			if !ok {
				return true
			}
			m := map[string]string{}
			for _, fld := range st.Fields.List {
				for _, name := range fld.Names {
					m[name.Name] = typeString(fld.Type)
				}
			}
			fields[ts.Name.Name] = m
			return true
		})
		for _, decl := range f.Decls {
			d, ok := decl.(*ast.FuncDecl)
			if !ok || d.Recv == nil || d.Name.Name != "Scan" || len(d.Recv.List) == 0 {
				continue
			}
			scanners[strings.TrimPrefix(typeString(d.Recv.List[0].Type), "*")] = true
		}
	}

	var out []destination
	for _, f := range files {
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			locals := localTypes(fn)
			corpus := readsCorpus(fn)
			file := filepath.Base(fset.Position(fn.Pos()).Filename)

			ast.Inspect(fn.Body, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				sel, ok := call.Fun.(*ast.SelectorExpr)
				if !ok || sel.Sel.Name != "Scan" {
					return true
				}
				for _, arg := range call.Args {
					expr, shown := exprString(arg), exprString(arg)
					if un, ok := arg.(*ast.UnaryExpr); ok && un.Op == token.AND {
						expr, shown = exprString(un.X), "&"+exprString(un.X)
					}
					typ := resolveType(expr, locals, fields, scanners)
					if typ == "" {
						// CLAUSE 4, AND ITS SCOPE. An unresolvable destination ON THE CORPUS READ PATH is
						// INCONCLUSIVE — a census that cannot read something and reports the product clean is
						// the failure this exam has already paid for. Outside that perimeter this gate makes no
						// claim in either direction, so an unresolved destination is REPORTED rather than
						// failed: failing there would make this unit red on code it has nothing to say about.
						if corpus {
							t.Fatalf("G-CELL-a INCONCLUSIVE: %s (%s:%d) scans into %s on the CORPUS READ PATH and the\n"+
								"census cannot resolve its declared type from this package's own sources. Clause 4:\n"+
								"unresolvable is inconclusive, never clean.",
								fn.Name.Name, file, fset.Position(arg.Pos()).Line, shown)
						}
						typ = "unresolved"
					}
					out = append(out, destination{fn.Name.Name, file, fset.Position(arg.Pos()).Line,
						shown, typ, corpus, ""})
				}
				return true
			})
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].file != out[j].file {
			return out[i].file < out[j].file
		}
		return out[i].line < out[j].line
	})
	return out
}

// readsCorpus reports whether a function's own text queries a corpus table. THE PERIMETER IS DISCOVERED
// FROM THE PRODUCT'S OWN SQL, not from a list of function names: a corpus read that moves to a new function
// is still in scope on the day it moves.
func readsCorpus(fn *ast.FuncDecl) bool {
	found := false
	ast.Inspect(fn, func(n ast.Node) bool {
		lit, ok := n.(*ast.BasicLit)
		if ok && lit.Kind == token.STRING && strings.Contains(strings.ToLower(lit.Value), "corpus") {
			found = true
		}
		return true
	})
	return found
}

// localTypes collects the declared types of a function's local variables: `var x T`, `var a, b T`, and the
// short form `x := T{…}` / `x := []T{…}` where the type is written down.
func localTypes(fn *ast.FuncDecl) map[string]string {
	out := map[string]string{}
	ast.Inspect(fn, func(n ast.Node) bool {
		switch s := n.(type) {
		case *ast.DeclStmt:
			gd, ok := s.Decl.(*ast.GenDecl)
			if !ok {
				return true
			}
			for _, spec := range gd.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok || vs.Type == nil {
					continue
				}
				for _, name := range vs.Names {
					out[name.Name] = typeString(vs.Type)
				}
			}
		case *ast.AssignStmt:
			if s.Tok != token.DEFINE || len(s.Lhs) != len(s.Rhs) {
				return true
			}
			for i, lhs := range s.Lhs {
				id, ok := lhs.(*ast.Ident)
				if !ok {
					continue
				}
				if cl, ok := s.Rhs[i].(*ast.CompositeLit); ok && cl.Type != nil {
					out[id.Name] = typeString(cl.Type)
				}
			}
		}
		return true
	})
	return out
}

// resolveType resolves a destination expression (`start`, `c.ID`, `c.Locator.Start`) to a type name, or to
// the marker "sql.Scanner" when that type carries a Scan method in this package. It returns "" when it
// cannot — clause 4 turns that into a loud INCONCLUSIVE rather than a clean verdict.
func resolveType(expr string, locals map[string]string, fields map[string]map[string]string, scanners map[string]bool) string {
	parts := strings.Split(expr, ".")
	typ, ok := locals[parts[0]]
	if !ok {
		return ""
	}
	for _, field := range parts[1:] {
		base := strings.TrimPrefix(strings.TrimPrefix(typ, "*"), "[]")
		m, ok := fields[base]
		if !ok {
			return ""
		}
		typ, ok = m[field]
		if !ok {
			return ""
		}
	}
	base := strings.TrimPrefix(typ, "*")
	if scanners[base] {
		return "sql.Scanner"
	}
	return typ
}

func typeString(e ast.Expr) string { return exprString(e) }

func exprString(e ast.Expr) string {
	switch x := e.(type) {
	case *ast.Ident:
		return x.Name
	case *ast.StarExpr:
		return "*" + exprString(x.X)
	case *ast.SelectorExpr:
		return exprString(x.X) + "." + x.Sel.Name
	case *ast.ArrayType:
		return "[]" + exprString(x.Elt)
	case *ast.MapType:
		return "map[" + exprString(x.Key) + "]" + exprString(x.Value)
	case *ast.InterfaceType:
		return "any"
	case *ast.IndexExpr:
		return exprString(x.X) + "[…]"
	case *ast.CallExpr:
		return exprString(x.Fun) + "(…)"
	default:
		return fmt.Sprintf("%T", e)
	}
}

// =============================================================================
// Harness.
// =============================================================================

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

func truncate(s string, n int) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "(no error)"
	}
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
