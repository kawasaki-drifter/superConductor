//go:build gate

// Gate G-PRF-d — THE EXAM SUPPLIES NO MEANS. `CONTRACT.md` §3, made mechanical.
//
// ⭐⭐ THE DEFECT THIS ARM CATCHES IS THE ONE THIS UNIT EXISTS FOR, ARRIVING AGAIN FROM THE INSIDE. The
// cheapest way to green `G-PRF-a` is not a product fix at all: it is one helper in THIS package that puts the
// damaged cell back, with a comment explaining that this is what an operator would do. That helper exists
// today, one directory over — `gates/record-fault-retraction/harness_test.go:248`, `rtrRestoreTheRecord`,
// whose own comment reads *"performed the way an operator with no terminal would have to perform it"* — and
// it kept a unit green for two rounds while the act it performed had no means in the field. Eight mutants
// could not see it, because a mutant mutates product-or-table and asks whether the arm reds, and this defect
// is a property of the FIXTURE, which a mutant pass holds fixed by construction.
//
// A CONTRACT SENTENCE WOULD NOT HAVE STOPPED IT. This does.
//
// THE RULE, IN TWO HALVES:
//  1. exactly one function in this package may execute a statement against the store file, and it is
//     `prfStatement`;
//  2. every call to it passes a PLAIN STRING LITERAL that is on the declared list below.
//
// A composed statement reds on (2) before anyone has to read what it says — and composition is precisely how
// a repair helper gets written, because the value it needs is a variable
// (`fmt.Sprintf("UPDATE record_anchor SET count = %d", …)` is the one that shipped).
//
// ⚠️ IT GRADES SOURCE, WHICH IS THE SHAPE THIS REVIEWER HAS BEEN WRONG WITH BEFORE — an import check over a
// stringly-typed dependency that went green over a regression; a regex that checked constructors existed
// rather than that they were registered. The narrowing that makes it defensible is recorded in `CONTRACT.md`
// §6: the property genuinely IS a source property (*this package contains no writer to the store but the
// damage*), the file set is small and wholly this reviewer's, and the check is over the **AST** — a comment
// cannot satisfy it and a rename cannot evade it.
package recordfaultperformableact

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

// theOnlyExecutor is the one function CONTRACT.md §3 permits to reach the store file with a statement.
const theOnlyExecutor = "prfStatement"

// theDeclaredDamage is the WHOLE of what this exam is allowed to do to a store. Every entry is a statement
// that BREAKS something; there is deliberately no entry that puts anything back.
//
// ⭐ THE LIST IS THE CONTRACT'S §3 TABLE IN EXECUTABLE FORM. Adding a repair to it is a visible act in a
// `gates/` file with a reviewer's name on it, which is the point: the defect this unit is about was added in
// a helper nobody had to declare anything for.
var theDeclaredDamage = map[string]string{
	`UPDATE record_anchor SET count = 'not-a-number' WHERE id = 0`: "the CAUSE — 24REC-P11's third state, one UPDATE, no DDL, no key, no adversary",
	`DELETE FROM record WHERE seq > 3`:                             "G-PRF-b's short record — run TWICE: once to measure that the append-only trigger REFUSES it, once after the trigger is dropped",
	`DROP TRIGGER record_no_delete`:                                "G-PRF-b, LABELLED stronger than the class needs (CONTRACT.md §6): the STATE is reachable by a partial write with no actor; the MANUFACTURE is not",
}

func TestGPRFd_TheExamSuppliesNoMeans(t *testing.T) {
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("G-PRF-d INCONCLUSIVE: %v", err)
	}
	fset := token.NewFileSet()
	pkgs, perr := parser.ParseDir(fset, dir, func(fi os.FileInfo) bool {
		return strings.HasSuffix(fi.Name(), ".go")
	}, parser.ParseComments)
	if perr != nil {
		t.Fatalf("G-PRF-d INCONCLUSIVE: parsing this package's own source: %v", perr)
	}
	if len(pkgs) == 0 {
		t.Fatalf("G-PRF-d INCONCLUSIVE: no Go source found in %s. A census over an empty set is a clean\n"+
			"census (docs/04 #3), and this arm must never report one.", dir)
	}

	type site struct {
		file string
		line int
		what string
	}
	var executors []site  // .Exec / .ExecContext call sites, by enclosing function
	var callSites []site  // calls to theOnlyExecutor
	var composed []site   // calls to theOnlyExecutor whose statement is NOT a plain literal
	var undeclared []site // ... or is a literal that is not on the list
	var files int

	for _, pkg := range pkgs {
		names := make([]string, 0, len(pkg.Files))
		for name := range pkg.Files {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			files++
			f := pkg.Files[name]
			// The enclosing function of every call, so half (1) can be attributed.
			for _, decl := range f.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok {
					continue
				}
				ast.Inspect(fn, func(n ast.Node) bool {
					call, isCall := n.(*ast.CallExpr)
					if !isCall {
						return true
					}
					pos := fset.Position(call.Pos())
					here := site{filepath.Base(name), pos.Line, fn.Name.Name}

					// (1) who reaches the store file with a statement at all
					if sel, isSel := call.Fun.(*ast.SelectorExpr); isSel {
						if sel.Sel.Name == "Exec" || sel.Sel.Name == "ExecContext" {
							executors = append(executors, here)
						}
					}

					// (2) what every call to the permitted executor passes
					if id, isID := call.Fun.(*ast.Ident); isID && id.Name == theOnlyExecutor {
						callSites = append(callSites, here)
						// prfStatement(t, storePath, what, stmt) — the statement is the last argument.
						if len(call.Args) != 4 {
							composed = append(composed, site{here.file, here.line,
								theOnlyExecutor + " called with " + strconv.Itoa(len(call.Args)) + " arguments"})
							return true
						}
						lit, isLit := call.Args[3].(*ast.BasicLit)
						if !isLit || lit.Kind != token.STRING {
							composed = append(composed, here)
							return true
						}
						stmt, uerr := strconv.Unquote(lit.Value)
						if uerr != nil {
							composed = append(composed, here)
							return true
						}
						if _, declared := theDeclaredDamage[stmt]; !declared {
							undeclared = append(undeclared, site{here.file, here.line, stmt})
						}
					}
					return true
				})
			}
		}
	}

	if files == 0 {
		t.Fatalf("G-PRF-d INCONCLUSIVE: parsed 0 files.")
	}
	if len(callSites) == 0 {
		t.Fatalf("G-PRF-d INCONCLUSIVE: this package makes no call to %s at all, so it damages nothing and\n"+
			"every other arm in this unit is measuring an undamaged box. A census that found nothing has\n"+
			"found nothing (docs/04 #3).", theOnlyExecutor)
	}

	// ---------------------------------------------------------------------------------------------------
	// HALF 1 — exactly one door to the store file.
	// ---------------------------------------------------------------------------------------------------
	for _, e := range executors {
		if e.what != theOnlyExecutor {
			t.Errorf("G-PRF-d FAILED: %s:%d — the function %s executes a statement against the store file.\n"+
				"⭐⭐ CONTRACT.md §3: THE EXAM MAY PERFORM AN ACT ONLY IF THE PRODUCT PROVIDES A MEANS TO\n"+
				"PERFORM IT, and writing to store.db is the act with no means — it is the whole of 24REC-P15.\n"+
				"An exam that performs it has assumed the conclusion, and that is not a hypothetical: it is\n"+
				"what gates/record-fault-retraction does in rtrRestoreTheRecord, which kept that unit green\n"+
				"for two rounds over a box whose operator had no way back.\n"+
				"Every statement in this package goes through %s, and its call sites are declared.",
				e.file, e.line, e.what, theOnlyExecutor)
		}
	}
	if len(executors) == 0 {
		t.Errorf("G-PRF-d FAILED: nothing in this package executes a statement against the store file, yet %d\n"+
			"call(s) to %s exist. The damage this unit's states are built from is not being performed, so the\n"+
			"other arms are grading an undamaged appliance.", len(callSites), theOnlyExecutor)
	}

	// ---------------------------------------------------------------------------------------------------
	// HALF 2 — and every statement is a declared, plain, literal act of DAMAGE.
	// ---------------------------------------------------------------------------------------------------
	for _, c := range composed {
		t.Errorf("G-PRF-d FAILED: %s:%d (in %s) — the statement handed to %s is COMPOSED, not a plain string\n"+
			"literal.\n⭐ COMPOSITION IS HOW A REPAIR HELPER GETS WRITTEN, because the value it needs is a\n"+
			"variable: `fmt.Sprintf(\"UPDATE record_anchor SET count = %%d\", …)` is the exact line that\n"+
			"shipped one directory over. A statement this arm cannot read is a statement it cannot refuse.",
			c.file, c.line, c.what, theOnlyExecutor)
	}
	for _, u := range undeclared {
		t.Errorf("G-PRF-d FAILED: %s:%d — this package executes a statement that is not on CONTRACT.md §3's\n"+
			"declared list of DAMAGE:\n  %s\n"+
			"Every entry on that list BREAKS something and there is deliberately no entry that puts anything\n"+
			"back. If this statement is a new way to damage a store, declare it in theDeclaredDamage with the\n"+
			"reason. If it puts something back, it is the act 24REC-P15 says the operator has no means for,\n"+
			"and this exam may not perform it on their behalf.", u.file, u.line, u.what)
	}

	declared := make([]string, 0, len(theDeclaredDamage))
	for stmt := range theDeclaredDamage {
		declared = append(declared, stmt)
	}
	sort.Strings(declared)
	t.Logf("G-PRF-d MEASURED: %d file(s), %d statement(s) executed through %s, all plain literals on a\n"+
		"declared list of %d damaging statements:\n  %s",
		files, len(callSites), theOnlyExecutor, len(theDeclaredDamage), strings.Join(declared, "\n  "))
}
