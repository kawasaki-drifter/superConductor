//go:build gate

// Gate G-RFR-a — EVERY FUNCTION THAT READS THE RECORD FAULT AND COMPOSES TEXT AROUND IT IS GRADED BY
// `G-RFR-b`.
//
// OPEN-FINDINGS `24REC-P12`, the QUANTIFIER half. `CONTRACT.md` §1, §5, §6.
//
// ⭐⭐ WHY THIS ARM AND NOT ANOTHER PUBLISHER CENSUS. `gates/record-fault-truth` `G-RFT-b` already enumerates
// this package's record-fault sites — and it is keyed, literally, on `const thePublishSite =
// "publishRecordFault"`. `recordBacked` never calls it. It READS `s.recordFault` and composes its own
// sentence around the value, one layer up, and the sentence it composes is the one the operator's client
// actually receives on a box with no terminal. `H-b88-1`'s ruling, `b89`'s two-site reword, `H-b89-3`'s
// proposed vocabulary arm and the reviewer's owed `H-b88-2` are ALL quantified over publishers, and not one
// of them reaches that site. **A CENSUS OVER THE PUBLISHERS OF A STATE CANNOT SEE THE CONSTANTS ITS READERS
// COMPOSE AROUND IT.**
//
// So the axis this arm enumerates is derived FROM THE READERS OF THE STATE. It is the same shape as
// `G-RFT-b` and `G-SXS-b` — a class, obtained from the package, never hand-listed (`24SPILL-P43`'s law: a
// gate that hand-lists a seam commits the defect it grades) — pointed at the side of the seam those arms
// cannot see.
//
// WHY SOURCE AND NOT THE WIRE. `cmd/scd` is `package main`: it cannot be imported, so there is no reflective
// census, and the wire shows what ONE reader composed, not how many readers exist. `go/ast` answers exactly
// the question asked and nothing more: WHICH FUNCTIONS READ THIS STATE. It is a census, not a property — the
// property is `G-RFR-b`'s, and this arm's whole job is to make sure `G-RFR-b`'s table is the package's set
// and not a copy of it made at one instant.
//
// ⚠️ IT PARSES EVERY `.go` FILE IN THE DIRECTORY REGARDLESS OF BUILD TAG, deliberately (`G-RFT-b`'s reason):
// a reader wired only into a tagged build is still a reader, and a census that honoured tags would have a
// hole shaped like the build that hides it.
package recordfaultreaders

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// theState is the atomic the appliance's record verdict lives in (cmd/scd/main.go). It is a NAME because
// that is what a census keys on; if it moves, this arm reports INCONCLUSIVE and the unit is re-authored,
// rather than quietly censusing nothing.
const theState = "recordFault"

// textCarrying are the result types through which a direct reader could hand the fault's TEXT to a caller
// that then composes around it. CONTRACT.md §6: the one-hop closure exists for the refactor that lifts the
// read into a getter, which would otherwise leave the census silent over a live composer.
var textCarrying = map[string]bool{
	"string": true, "*string": true, "error": true, "[]byte": true, "fmt.Stringer": true,
}

type rfrSite struct {
	at     string // file:line of the first mention
	loads  int
	stores int
	other  int
	// results is the function's result-type list, rendered from source. Used only by the one-hop closure.
	results []string
	via     string // "" for a direct reader; otherwise the direct reader it calls
}

func TestGRFRa_EveryReaderOfTheFaultIsGraded(t *testing.T) {
	dir := filepath.Join(repoRoot(t), "cmd", "scd")
	if _, err := os.Stat(dir); err != nil {
		t.Fatalf("G-RFR-a INCONCLUSIVE: %s is not there to census: %v", dir, err)
	}

	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, dir, func(fi os.FileInfo) bool {
		return strings.HasSuffix(fi.Name(), ".go") && !strings.HasSuffix(fi.Name(), "_test.go")
	}, 0)
	if err != nil {
		t.Fatalf("G-RFR-a INCONCLUSIVE: parsing %s: %v", dir, err)
	}
	if len(pkgs) == 0 {
		t.Fatalf("G-RFR-a INCONCLUSIVE: no package parsed out of %s. A census over nothing reports a clean\n"+
			"census, which is the defect docs/04 #3 names.", dir)
	}

	var (
		declared bool
		sites    = map[string]*rfrSite{} // function name -> what it does with the state
		funcs    = map[string]*ast.FuncDecl{}
	)
	for _, pkg := range pkgs {
		for path, file := range pkg.Files {
			// THE INSTRUMENT MUST BITE. The state's own declaration is what this census is keyed on; if it
			// is not there, every "no ungraded reader" below is a statement about an empty set.
			ast.Inspect(file, func(n ast.Node) bool {
				switch v := n.(type) {
				case *ast.Field:
					for _, nm := range v.Names {
						if nm.Name == theState {
							declared = true
						}
					}
				case *ast.ValueSpec:
					for _, nm := range v.Names {
						if nm.Name == theState {
							declared = true
						}
					}
				}
				return true
			})

			for _, decl := range file.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok || fn.Body == nil {
					continue
				}
				funcs[fn.Name.Name] = fn
				site := &rfrSite{results: resultTypes(fn)}
				ast.Inspect(fn.Body, func(n ast.Node) bool {
					// A call whose receiver chain ends in `.recordFault` — `s.recordFault.Load()`,
					// `s.recordFault.Store(x)`.
					if call, ok := n.(*ast.CallExpr); ok {
						if sel, ok := call.Fun.(*ast.SelectorExpr); ok && namesState(sel.X) {
							switch sel.Sel.Name {
							case "Load":
								site.loads++
							case "Store":
								site.stores++
							default:
								// Swap, CompareAndSwap, or anything else: it reads.
								site.loads++
							}
							if site.at == "" {
								site.at = filepath.Base(path) + ":" + strconv.Itoa(fset.Position(sel.Pos()).Line)
							}
							return true
						}
					}
					// A bare mention that is not consumed by one of those calls — passing the atomic on,
					// aliasing it, ranging over a struct that holds it. Conservatively a READ.
					//
					// ⚠️ A SELECTOR MENTION STOPS THE WALK (`return false`). `s.recordFault` is a
					// SelectorExpr whose Sel is itself an *ast.Ident named `recordFault`, so descending
					// counts ONE mention TWICE — which is not a rounding error: the first draft of this arm
					// counted `s.recordFault.Store(nil)` as one store AND one leftover read, and reported
					// BOTH publishers as ungraded readers. Measured, then fixed here.
					switch v := n.(type) {
					case *ast.SelectorExpr:
						if v.Sel.Name == theState {
							site.other++
							if site.at == "" {
								site.at = filepath.Base(path) + ":" + strconv.Itoa(fset.Position(n.Pos()).Line)
							}
							return false
						}
					case *ast.Ident:
						if v.Name == theState {
							site.other++
							if site.at == "" {
								site.at = filepath.Base(path) + ":" + strconv.Itoa(fset.Position(n.Pos()).Line)
							}
						}
					}
					return true
				})
				// Each Load/Store call also contributes its receiver selector to `other`; subtract those
				// back out so `other` is the mentions that are NOT one of those two calls.
				site.other -= site.loads + site.stores
				if site.other < 0 {
					site.other = 0
				}
				if site.loads > 0 || site.other > 0 || site.stores > 0 {
					sites[fn.Name.Name] = site
				}
			}
		}
	}

	if !declared {
		t.Fatalf("G-RFR-a INCONCLUSIVE: no field or variable named %q is declared in %s. This arm keys the\n"+
			"reader census on that name; if the state was renamed or restructured, the census below is over an\n"+
			"empty set and means nothing. Re-author against whatever replaced it.", theState, dir)
	}

	// READERS are the functions that consume the state. A function that only WRITES it is a publisher and is
	// gates/record-fault-truth's subject, not this unit's.
	readers := map[string]*rfrSite{}
	for fn, s := range sites {
		if s.loads > 0 || s.other > 0 {
			readers[fn] = s
		}
	}

	// THE ONE-HOP CLOSURE (CONTRACT.md §6). A getter that hands the fault's TEXT onward makes ITS CALLERS the
	// composers; without this, `func (s *server) recordFaultText() string` empties the census while the
	// composed sentence lives on untouched one frame up. Depth is 1 and that ceiling is stated, not assumed.
	for fn, s := range readers {
		if !carriesText(s.results) {
			continue
		}
		for caller, decl := range funcs {
			if caller == fn {
				continue
			}
			if _, already := readers[caller]; already {
				continue
			}
			if calls(decl, fn) {
				readers[caller] = &rfrSite{
					at:  filepath.Base(fset.Position(decl.Pos()).Filename) + ":" + strconv.Itoa(fset.Position(decl.Pos()).Line),
					via: fn,
				}
			}
		}
	}

	if len(readers) == 0 {
		t.Fatalf("G-RFR-a FAILED: %q is declared in %s and NOTHING READS IT. A published record fault that no\n"+
			"reader consults refuses nothing and tells nobody — 24REC-P5's own finding (a detector with no\n"+
			"production caller) moved to the consumption hop.", theState, dir)
	}

	graded := map[string]bool{}
	for _, r := range rfrReaders {
		graded[r.fn] = true
	}

	var ungraded, missing []string
	for fn, s := range readers {
		if !graded[fn] {
			ungraded = append(ungraded, "  "+fn+"  (reads the fault at "+s.at+describeVia(s)+")")
		}
	}
	for fn := range graded {
		if _, ok := readers[fn]; !ok {
			missing = append(missing, "  "+fn)
		}
	}
	sort.Strings(ungraded)
	sort.Strings(missing)

	t.Logf("G-RFR-a CENSUS — what cmd/scd does with %q:\n%s", theState, rfrCensus(sites, readers, graded))

	// A reader G-RFR-b drives that no longer reads the state: the arm is driving a surface that cannot show
	// the sentence, and the real composer is somewhere this census has not looked.
	if len(missing) > 0 {
		t.Fatalf("G-RFR-a INCONCLUSIVE: G-RFR-b grades %d function(s) that DO NOT read %q:\n%s\n\n"+
			"Either the reader was renamed, or the read moved, or it was deleted. In each case G-RFR-b is\n"+
			"measuring text that nothing composes from the fault, and its green says nothing about what the\n"+
			"operator receives. Re-author both arms together.", len(missing), theState, strings.Join(missing, "\n"))
	}

	if len(ungraded) > 0 {
		t.Fatalf("G-RFR-a FAILED (24REC-P12, the quantifier): %d function(s) READ the record fault and compose\n"+
			"around it, and NO ARM GRADES THE SENTENCE THEY COMPOSE:\n%s\n\n"+
			"⭐ THE PROPERTY IS THE QUANTIFIER, NOT THE SITE (CONTRACT.md §1, §5.1). This is how it stops\n"+
			"being true: a reader composes a per-call-site CONSTANT around a value whose published set is\n"+
			"NOT constant, the constant is written against whichever member was in front of its author, and\n"+
			"it goes false the day the set grows — which is exactly what 24REC-P11 did to it, at BOTH\n"+
			"publishers (H-b88-1) and then, unnoticed for a round, here.\n\n"+
			"THE FIX IS NOT TO WIDEN THIS ARM. Add the function to rfrReaders with the surfaces its composed\n"+
			"text is observable through, and let G-RFR-b drive it against every member of the published set.\n"+
			"A name added there and nowhere else is the census agreeing with the code — the defect this arm\n"+
			"exists to catch, committed by the arm itself.", len(ungraded), strings.Join(ungraded, "\n"))
	}
}

// namesState reports whether e is the selector `<something>.recordFault`.
func namesState(e ast.Expr) bool {
	sel, ok := e.(*ast.SelectorExpr)
	return ok && sel.Sel.Name == theState
}

func resultTypes(fn *ast.FuncDecl) []string {
	if fn.Type.Results == nil {
		return nil
	}
	var out []string
	for _, f := range fn.Type.Results.List {
		n := 1
		if len(f.Names) > 0 {
			n = len(f.Names)
		}
		for i := 0; i < n; i++ {
			out = append(out, exprString(f.Type))
		}
	}
	return out
}

func carriesText(results []string) bool {
	for _, r := range results {
		if textCarrying[r] {
			return true
		}
	}
	return false
}

// exprString renders a type expression the shapes textCarrying needs and nothing more. An unrecognised
// shape renders as "" and simply takes no hop — the ceiling CONTRACT.md §6 states.
func exprString(e ast.Expr) string {
	switch v := e.(type) {
	case *ast.Ident:
		return v.Name
	case *ast.StarExpr:
		return "*" + exprString(v.X)
	case *ast.ArrayType:
		if v.Len == nil {
			return "[]" + exprString(v.Elt)
		}
	case *ast.SelectorExpr:
		return exprString(v.X) + "." + v.Sel.Name
	}
	return ""
}

func calls(fn *ast.FuncDecl, target string) bool {
	found := false
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		switch f := call.Fun.(type) {
		case *ast.Ident:
			if f.Name == target {
				found = true
			}
		case *ast.SelectorExpr:
			if f.Sel.Name == target {
				found = true
			}
		}
		return true
	})
	return found
}

func describeVia(s *rfrSite) string {
	if s.via == "" {
		return ""
	}
	return ", one hop: it calls " + s.via + ", which hands the fault's text on"
}

func rfrCensus(sites, readers map[string]*rfrSite, graded map[string]bool) string {
	keys := make([]string, 0, len(sites))
	for k := range sites {
		keys = append(keys, k)
	}
	for k := range readers {
		if _, ok := sites[k]; !ok {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, k := range keys {
		s := sites[k]
		if s == nil {
			s = readers[k]
		}
		role := "writes it (a PUBLISHER — gates/record-fault-truth's subject)"
		if _, ok := readers[k]; ok {
			role = "READS it"
			if s.via != "" {
				role = "READS it via " + s.via
			}
		}
		mark := "UNGRADED"
		if graded[k] {
			mark = "graded by G-RFR-b"
		}
		if _, ok := readers[k]; !ok {
			mark = "—"
		}
		b.WriteString("  " + pad(k, 24) + pad(s.at, 18) + pad(role, 58) + mark + "\n")
	}
	return strings.TrimRight(b.String(), "\n")
}

func pad(s string, n int) string {
	for len(s) < n {
		s += " "
	}
	return s + " "
}
