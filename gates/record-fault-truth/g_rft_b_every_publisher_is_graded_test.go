//go:build gate

// Gate G-RFT-b — EVERY FUNCTION THAT CAN PUBLISH A RECORD FAULT IS GRADED BY `G-RFT-a`.
//
// OPEN-FINDINGS `24REC-P10`, the QUANTIFIER half. `CONTRACT.md` §1, §4.
//
// WHY THIS EXISTS AT ALL. `G-RFT-a` drives a table of detectors, and a table is a copy of the
// implementation made at one instant. `24SPILL-P43`'s law, earned twice: **A GATE THAT HAND-LISTS A SEAM
// COMMITS THE DEFECT IT GRADES.** A third detector wired to `publishRecordFault` next round — a per-read
// verify, an operator-verb path, a checkpoint seam, all three of which `24REC-P5` names as considered
// design forks — would satisfy `G-RFT-a` by not being in its table, and would inherit exactly the defect
// this unit was opened for. So the DETECTOR AXIS IS ENUMERATED FROM THE PACKAGE and compared.
//
// This is `gates/sealed-exit-seam` `G-SXS-b`'s shape (*a new exit joins the package unseamed*) moved to the
// publish site.
//
// WHY SOURCE AND NOT THE WIRE OR THE LINKER. `cmd/scd` is `package main`: it cannot be imported, so there
// is no reflective census, and `24REC-P5`'s own law — the verdict→publication hop is where no gate reaches —
// is why `attestRecord` appears in **0** gate files at HEAD (counted by the prover at pass 117). The linker
// oracle `G-REC-b` uses answers "is this symbol alive", not "who calls this one". `go/ast` answers exactly
// the question asked and nothing more: WHICH FUNCTIONS CONTAIN A CALL TO THIS NAME. It is a census, not a
// property — the properties are `G-RFT-a`'s and `G-RFT-c`'s.
//
// ⚠️ IT PARSES EVERY `.go` FILE IN THE DIRECTORY REGARDLESS OF BUILD TAG, DELIBERATELY. A detector wired
// only into a tagged build is still a detector, and a census that honoured tags would have a hole shaped
// like the build that hides it.
//
// GREEN AT AUTHORING TIME (two publishers, both graded). It is the arm that keeps `G-RFT-a` honest as the
// package grows, and it reports INCONCLUSIVE — never a pass — if it cannot see what it must see.
package recordfaulttruth

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// thePublishSite is the one place a tamper verdict becomes the appliance's published state
// (cmd/scd/main.go:157). It is a NAME because that is what a census keys on; if it moves, this arm reports
// INCONCLUSIVE and the unit is re-authored, rather than quietly censusing nothing.
const thePublishSite = "publishRecordFault"

func TestGRFTb_EveryDetectorThatCanPublishIsGraded(t *testing.T) {
	dir := filepath.Join(repoRoot(t), "cmd", "scd")
	if _, err := os.Stat(dir); err != nil {
		t.Fatalf("G-RFT-b INCONCLUSIVE: %s is not there to census: %v", dir, err)
	}

	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, dir, func(fi os.FileInfo) bool {
		return strings.HasSuffix(fi.Name(), ".go") && !strings.HasSuffix(fi.Name(), "_test.go")
	}, 0)
	if err != nil {
		t.Fatalf("G-RFT-b INCONCLUSIVE: parsing %s: %v", dir, err)
	}
	if len(pkgs) == 0 {
		t.Fatalf("G-RFT-b INCONCLUSIVE: no package parsed out of %s. A census over nothing reports a clean\n"+
			"census, which is the defect docs/04 #3 names.", dir)
	}

	var (
		declared bool
		callers  = map[string]string{} // function name -> file:line of its call
	)
	for _, pkg := range pkgs {
		for path, file := range pkg.Files {
			for _, decl := range file.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok || fn.Body == nil {
					continue
				}
				if fn.Name.Name == thePublishSite {
					declared = true
					continue // its own body is the publish, not a call to it
				}
				ast.Inspect(fn.Body, func(n ast.Node) bool {
					call, ok := n.(*ast.CallExpr)
					if !ok {
						return true
					}
					if name(call.Fun) != thePublishSite {
						return true
					}
					pos := fset.Position(call.Pos())
					callers[fn.Name.Name] = filepath.Base(path) + ":" + itoa(pos.Line)
					return true
				})
			}
		}
	}

	// THE INSTRUMENT MUST BITE. A census whose subject is not there censuses nothing and reports clean.
	if !declared {
		t.Fatalf("G-RFT-b INCONCLUSIVE: no function named %q is declared in %s. This arm keys the detector\n"+
			"census on that name; if the publish site was renamed or removed, the census below is over an\n"+
			"empty set and means nothing. Re-author against whatever replaced it — and if a record fault is\n"+
			"now published from more than one place, that is the drift publishRecordFault's own comment\n"+
			"exists to prevent (24REC-P8).", thePublishSite, dir)
	}
	if len(callers) == 0 {
		t.Fatalf("G-RFT-b FAILED: %q is declared in %s and NOTHING CALLS IT. A publish site with no caller\n"+
			"is a verdict that reaches nobody — 24REC-P5's own finding (a detector with no production\n"+
			"caller) at the publication hop rather than the detection one.", thePublishSite, dir)
	}

	graded := map[string]string{}
	for _, d := range rftDetectors {
		graded[d.publisher] = d.oracle
	}

	var ungraded, missing []string
	for fn, at := range callers {
		if _, ok := graded[fn]; !ok {
			ungraded = append(ungraded, "  "+fn+"  (publishes at "+at+")")
		}
	}
	for fn := range graded {
		if _, ok := callers[fn]; !ok {
			missing = append(missing, "  "+fn)
		}
	}
	sort.Strings(ungraded)
	sort.Strings(missing)

	t.Logf("G-RFT-b CENSUS — %d function(s) in cmd/scd publish a record fault:\n%s",
		len(callers), census(callers, graded))

	// A detector G-RFT-a grades that no longer publishes: the matrix is grading something that cannot cost
	// the operator anything, and the real publisher is somewhere this arm has not looked.
	if len(missing) > 0 {
		t.Fatalf("G-RFT-b INCONCLUSIVE: G-RFT-a grades the oracle of %d function(s) that DO NOT call %q:\n%s\n\n"+
			"Either the detector was renamed, or the publication moved, or it was deleted. In each case\n"+
			"G-RFT-a is now grading an error nobody publishes, and its green says nothing about the\n"+
			"operator's surfaces. Re-author both arms together.", len(missing), thePublishSite, strings.Join(missing, "\n"))
	}

	if len(ungraded) > 0 {
		t.Fatalf("G-RFT-b FAILED (24REC-P10, the quantifier): %d function(s) can publish a record fault and\n"+
			"NO ARM GRADES THE ERROR THEY PUBLISH ON:\n%s\n\n"+
			"THE PROPERTY IS QUANTIFIED OVER THE DETECTORS (CONTRACT.md §1) and this is how it stops being\n"+
			"true: `recordFault` refuses five operator surfaces — both audit surfaces and all three verbs —\n"+
			"until reboot, so a detector that publishes on a failure to READ takes the whole appliance down\n"+
			"over a closed laptop, exactly as attestRecord does at HEAD. A new one inherits that by default,\n"+
			"because publishing on `err != nil` is the shorter code.\n\n"+
			"THE FIX IS NOT TO WIDEN THIS ARM. Add the function to G-RFT-a's rftDetectors with the product\n"+
			"call whose error it classifies, and let the matrix drive it against every record shape and every\n"+
			"broken read. A name added here and nowhere else is the census agreeing with the code — which is\n"+
			"the defect this arm exists to catch, committed by the arm itself.", len(ungraded), strings.Join(ungraded, "\n"))
	}
}

// name returns the identifier a call expression ultimately names — `f(…)`, `x.f(…)`, `x.y.f(…)`.
func name(e ast.Expr) string {
	switch v := e.(type) {
	case *ast.Ident:
		return v.Name
	case *ast.SelectorExpr:
		return v.Sel.Name
	case *ast.IndexExpr: // a generic instantiation, f[T](…)
		return name(v.X)
	case *ast.ParenExpr:
		return name(v.X)
	}
	return ""
}

func census(callers, graded map[string]string) string {
	keys := make([]string, 0, len(callers))
	for k := range callers {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, k := range keys {
		mark, oracle := "UNGRADED", "—"
		if o, ok := graded[k]; ok {
			mark, oracle = "graded by G-RFT-a", o
		}
		b.WriteString("  " + pad(k, 22) + pad(callers[k], 22) + pad(mark, 20) + oracle + "\n")
	}
	return strings.TrimRight(b.String(), "\n")
}

func pad(s string, n int) string {
	for len(s) < n {
		s += " "
	}
	return s + " "
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var d []byte
	for n > 0 {
		d = append([]byte{byte('0' + n%10)}, d...)
		n /= 10
	}
	return string(d)
}
