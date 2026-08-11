//go:build gate

// G-SXS-e — CONTRACT §2 Q7. ⭐ THE EXITS ARE A CLASS AND THE RETURN PATHS INSIDE AN EXIT ARE A CLASS TOO.
//
// 🚨 ADDED AT ACCEPTANCE, AND THE REASON IS A MEASUREMENT AND NOT A PREFERENCE (CONTRACT §8 change log 2).
// The builder's owed mutant (REPORT-sealed-exit-seam-builder.md §5) deletes OpenSealed's seam defer and puts
// the seam on the ONE return the damage actually takes — and it was MEASURED, applied to this tree, leaving
// ALL FOUR FROZEN ARMS GREEN in 82.570s. G-SXS-b censuses the package's exported exits by parsing, which is a
// genuine class in the EXIT axis; but every one of the 13 damaged pages leaves OpenSealed through the SAME
// checkSealedMission return (sealed_open.go:536), so the RETURN PATHS INSIDE an exit are a SAMPLE of size
// one, and Q1's whole sweep cannot tell a seam that covers the exit from a seam that covers that one path.
//
// 🚨 AND A REAL PERSON SHIPS IT BECAUSE THIS FILE ALREADY CONTAINS THAT SHAPE TWO SCREENS UP.
// sealed_open.go:488 is `return nil, errors.Join(unopenableSealedMission(sealedPath, err), serr, derr)` — a
// hand-installed per-return seam, put there by 24SPILL-P36 after it measured that ONE return leaking. So the
// per-return diff reviews as "spell it the way the function already spells it", it is smaller, it needs no
// signature change — and before this arm existed the exam said yes. ⭐ THE FUNCTION'S OWN HISTORY IS THE
// DEFECT: per-return seams get installed one finding at a time, one return at a time, and 24SPILL-P47 is the
// bill for the previous three.
//
// ⚠️ WHY THIS ARM PARSES INSTEAD OF DRIVING, SAID PLAINLY RATHER THAN LEFT AS A SHAPE. THE EFFECT HAS NO
// DOMAIN AT THIS HEAD. OpenSealed has SIX returns; the two-byte 24SPILL-P38 act reaches exactly one of them,
// and the other five compose errors that are appliance-worded today (unopenableSealedMission at :488 is
// 24SPILL-P36's own hand-installed replacement; OpenSealedDB's refusals are the certification's). An arm that
// drove them would assert nothing — H-b83-2's law, "an arm grading the seam through a path with no domain
// would have looked exactly as green". The property Q7 states is COVERAGE OF CONTROL FLOW, and a parser is
// the direct observation of control flow, not a proxy for it: this arm does not ask whether a name appears,
// it enumerates every return the function can take and asks which of them the seam is registered across.
//
// ⚠️ AND WHAT IT DOES NOT OBSERVE. That the seam FIRES — G-SXS-a Q5 is that half, and neither is sufficient
// alone: this arm would pass over a seam that is registered everywhere and does nothing, and G-SXS-a passes
// over a seam registered on one path out of six. The pair is the property.

package sealedexitseam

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

// seamFunc is the ONE replacement CONTRACT §3.1 freezes: "withheldEngineWords / speaksForTheEngine /
// engineImageSentences are one list and one replacement", and gates/engine-words-seam §3.1 forbids forking
// it. ⚠️ AND A RENAME MUST NOT MAKE THIS ARM QUIETLY VACUOUS: seamFloor below requires the three exits
// 24SPILL-P47 measured leaking to still be found seaming, so an arm that can no longer see the seam FAILS
// rather than reporting an empty population as a clean one.
const seamFunc = "withheldEngineWords"

// seamFloor is the three exits this unit's own RED measured handing the operator the engine's sentence
// (REVIEW-r83 §1: OpenSealed and SealedStore.ReopenCorpus from 24SPILL-P47's row, ReopenUnsealed found by the
// gate itself on 4 of 13 pages and named by neither the row nor the builder's census). They are named here
// because they are the MEASURED members of the class, not because the fixture happens to contain them — and
// a floor is not a cap: every other seaming function in the package is graded by the same rule.
var seamFloor = []string{"OpenSealed", "ReopenUnsealed", "SealedStore.ReopenCorpus"}

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// THE CLASSIFIER. Two shapes cover an exit and one does not.
//
//	(A) REGISTERED — a defer at the function body's top level, registered BEFORE every return the function
//	    can take. "Whatever exit this function takes" is a sentence only a defer can say, and it is the
//	    shape 24COST-P1 already paid for once (a destruction enumerated per-exit is short by whichever exit
//	    is added next).
//	(B) DELEGATED — every return that hands back an error somebody ELSE produced carries the seam itself.
//	    This is what the eight pre-existing call sites are: Store.Append's whole body is one return over
//	    s.appendEnvelope, so every path through the worker comes back through the seam. ⚠️ A GUARD THE
//	    FUNCTION COMPOSED ITSELF is not such a return — Store.Query's two `fmt.Errorf` bounds name a caller's
//	    bad argument, no database was read, and demanding a seam on them would be this arm inventing work.
//
// Anything else is the defect: a function that seams SOME of the returns that carry somebody else's error.
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

type seamCoverage struct {
	key       string // the census key: `Name`, or `Type.Name` for a method — G-SXS-b's spelling
	where     string // file:line of the declaration
	calls     int    // seam call sites anywhere in the function
	deferLine int    // line of the top-level defer that registers the seam, 0 if there is none
	returns   int    // returns THIS function can take (a nested closure's returns are not its own)
	carrying  int    // of those, the ones handing back an error somebody else produced
	uncovered []string
}

func (c seamCoverage) covered() bool { return len(c.uncovered) == 0 }

func TestGSxsE_TheSeamCoversEveryPathOutOfTheExitAndNotOneOfThem(t *testing.T) {
	const arm = "G-SXS-e"

	// ⭐ THE ORACLE IS PROVEN TO BITE BEFORE IT IS TRUSTED, ON A SOURCE WHOSE ANSWER IS KNOWN. Three of the
	// first ten mutants in this repository were the reviewer's and were broken; one MUTATED NOTHING AND
	// REPORTED SUCCESS. A classifier that could not see a per-return seam would report this package clean in
	// exactly the same words as one that looked — and would do it on the day the defect shipped.
	proveTheClassifierBites(t, arm)

	pkgDir := filepath.Join(repoRoot(t), "services", "knowledge")
	all := seamCoverageOf(t, arm, pkgDir)
	if len(all) == 0 {
		t.Fatalf("%s FAILED (CONTRACT §2 Q7, §3.1): NOT ONE FUNCTION IN %s CALLS %s.\n\n"+
			"Either the seam has been renamed or forked — which §3.1 freezes against, and which would make "+
			"this arm report an EMPTY population as a clean one — or every call site is gone, which is "+
			"24SPILL-P47 itself, put back. Resolve it in the product or re-author this arm deliberately; do "+
			"not let a census that found nothing read as a pass (docs/04 #3).", arm, pkgDir, seamFunc)
	}

	// ⚠️ THE FLOOR. The three exits this unit's own RED measured leaking must still be seaming.
	byKey := map[string]seamCoverage{}
	for _, c := range all {
		byKey[c.key] = c
	}
	var lost []string
	for _, want := range seamFloor {
		if _, ok := byKey[want]; !ok {
			lost = append(lost, want)
		}
	}
	if len(lost) > 0 {
		t.Fatalf("%s FAILED (CONTRACT §2 Q7): %d OF THE THREE EXITS THIS UNIT MEASURED LEAKING NO LONGER "+
			"CALLS THE SEAM AT ALL: %v.\n\n"+
			"⚠️ THIS ARM GRADES HOW THE SEAM COVERS AN EXIT'S PATHS, so an exit that stopped seaming would "+
			"leave its population and be graded by nothing here. That is the one way a coverage check goes "+
			"green by SHRINKING, and it is checked rather than assumed. The leak itself is G-SXS-a's verdict "+
			"(24SPILL-P47, docs/00 §5); this is the half that stops the shrink being silent.",
			arm, len(lost), lost)
	}

	var broken []seamCoverage
	for _, c := range all {
		if !c.covered() {
			broken = append(broken, c)
		}
	}

	if len(broken) > 0 {
		detail := ""
		for _, c := range broken {
			detail += "\n\n  " + c.key + " (" + c.where + ")\n" +
				"    seam call site(s):                 " + strconv.Itoa(c.calls) + "\n" +
				"    registered as a defer:             " + deferText(c.deferLine) + "\n" +
				"    returns this function can take:    " + strconv.Itoa(c.returns) + "\n" +
				"    of those, handing back an error\n" +
				"    somebody else produced:            " + strconv.Itoa(c.carrying) + "\n" +
				"    NOT ON THE SEAM:\n      " + strings.Join(c.uncovered, "\n      ")
		}
		t.Fatalf("%s FAILED (CONTRACT §2 Q7, 24SPILL-P47, docs/00 §5): %d SEAMED EXIT(S) SEAM SOME OF THEIR "+
			"RETURNS AND NOT THE OTHERS.%s\n\n"+
			"⭐ THE EXITS ARE A CLASS AND THE PATHS INSIDE AN EXIT ARE A CLASS TOO. G-SXS-b censuses the "+
			"package's exported exits by parsing — a real class in the EXIT axis. But the act this unit is "+
			"quantified over reaches ONE return of OpenSealed, so Q1's whole 13-page sweep cannot tell a seam "+
			"that covers the exit from a seam that covers that one path. MEASURED: with OpenSealed's defer "+
			"deleted and the seam moved onto the checkSealedMission return, all four of this unit's other "+
			"arms are GREEN (REPORT-sealed-exit-seam-builder.md §5, 82.570s).\n\n"+
			"⚠️ RESOLVE IT WITH A REGISTERED DEFER, NOT WITH ONE MORE WRAPPER. Two shapes cover an exit: a "+
			"defer at the function's top level registered before every return (\"whatever exit this function "+
			"takes\" is a sentence only a defer can say), or a delegating return that is the only place any "+
			"error somebody else produced comes back. A function that seams SOME of its error-carrying "+
			"returns is short by whichever return is added next — which is 24COST-P1's own lesson, and it is "+
			"how sealed_open.go got here: 24SPILL-P36 hand-installed a per-return replacement at :488, and "+
			"24SPILL-P47 is the bill for it.\n\n"+
			"⚠️ A GUARD THE FUNCTION COMPOSED ITSELF IS NOT ONE OF THESE. Store.Query's two bound checks name "+
			"a caller's bad argument and read no database; they are excluded by the classifier, not by a "+
			"list, and the classifier is proven to make that distinction on a known source before it is run "+
			"on this one.", arm, len(broken), detail)
	}

	sort.Slice(all, func(i, j int) bool { return all[i].key < all[j].key })
	matrix := ""
	for _, c := range all {
		shape := "DELEGATED (every error-carrying return is on the seam)"
		if c.deferLine > 0 {
			shape = "REGISTERED (defer at line " + strconv.Itoa(c.deferLine) + ", before all " +
				strconv.Itoa(c.returns) + " return(s))"
		}
		matrix += "\n    " + c.key + " — " + shape
	}
	t.Logf("%s PASS: %d function(s) of services/knowledge call the seam, and in every one of them the seam is "+
		"registered across EVERY path the function can leave by.%s", arm, len(all), matrix)
}

func deferText(line int) string {
	if line == 0 {
		return "no"
	}
	return "yes, line " + strconv.Itoa(line)
}

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// THE INSTRUMENT.
//
// ⚠️ A PARSER, NEVER A GREP (r79's law, and G-SXS-b's own note): a grep cannot tell code from prose, and
// this package's comments quote the seam idiom by name in at least six places.
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

func seamCoverageOf(t *testing.T, arm, dir string) []seamCoverage {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("%s INCONCLUSIVE: reading %s: %v", arm, dir, err)
	}
	fset := token.NewFileSet()
	var out []seamCoverage
	files := 0
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, perr := parser.ParseFile(fset, filepath.Join(dir, name), nil, 0)
		if perr != nil {
			t.Fatalf("%s INCONCLUSIVE: parsing %s: %v", arm, name, perr)
		}
		files++
		out = append(out, seamCoverageIn(fset, f)...)
	}
	if files == 0 {
		t.Fatalf("%s INCONCLUSIVE: no non-test source file in %s. COUNT WHAT YOU SWEPT BEFORE BELIEVING WHAT "+
			"IT SAID (gates/README.md).", arm, dir)
	}
	t.Logf("%s: %d non-test file(s) of %s parsed, %d function(s) call the seam.", arm, files, dir, len(out))
	return out
}

func seamCoverageIn(fset *token.FileSet, f *ast.File) []seamCoverage {
	var out []seamCoverage
	for _, decl := range f.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		calls := countSeamCalls(fn.Body)
		if calls == 0 {
			continue
		}
		out = append(out, classify(fset, fn, calls))
	}
	return out
}

func classify(fset *token.FileSet, fn *ast.FuncDecl, calls int) seamCoverage {
	c := seamCoverage{
		key:   censusKey(fn),
		where: filepath.Base(fset.Position(fn.Pos()).Filename) + ":" + strconv.Itoa(fset.Position(fn.Pos()).Line),
		calls: calls,
	}

	// (A) REGISTERED — a defer at the function body's TOP LEVEL that contains the seam. A defer inside an if
	// or a loop is conditional, and a conditional teardown covers the paths it happened to be reached on.
	seamDefer := token.NoPos
	for _, stmt := range fn.Body.List {
		d, ok := stmt.(*ast.DeferStmt)
		if !ok || countSeamCalls(d) == 0 {
			continue
		}
		if seamDefer == token.NoPos || d.Pos() < seamDefer {
			seamDefer = d.Pos()
		}
	}

	returns := ownReturns(fn)
	c.returns = len(returns)

	for _, r := range returns {
		if !carriesAnotherError(fn, r) {
			continue
		}
		c.carrying++
		// ⚠️ REGISTERED BEFORE THIS RETURN, NOT MERELY PRESENT. A defer registered halfway down a function
		// covers the returns BELOW it and none of the ones above — the same defect one axis over, and it is
		// the shape the classifier's own control proves it can see.
		if seamDefer != token.NoPos && seamDefer < r.Pos() {
			continue
		}
		if seamedReturn(r) {
			continue
		}
		c.uncovered = append(c.uncovered, "line "+strconv.Itoa(fset.Position(r.Pos()).Line)+": "+renderReturn(r))
	}
	if seamDefer != token.NoPos {
		c.deferLine = fset.Position(seamDefer).Line
	}
	return c
}

func censusKey(fn *ast.FuncDecl) string {
	key := fn.Name.Name
	if fn.Recv != nil && len(fn.Recv.List) > 0 {
		if recv := receiverTypeName(fn.Recv.List[0].Type); recv != "" {
			key = recv + "." + fn.Name.Name
		}
	}
	return key
}

func countSeamCalls(n ast.Node) int {
	count := 0
	ast.Inspect(n, func(x ast.Node) bool {
		if call, ok := x.(*ast.CallExpr); ok && qualifiedCallee(call) == seamFunc {
			count++
		}
		return true
	})
	return count
}

// ownReturns are the returns THIS function can leave by. A return inside a nested closure belongs to the
// closure — ReopenCorpus's teardown defer contains two, and counting them as the exit's own would make this
// arm answer about a func literal.
func ownReturns(fn *ast.FuncDecl) []*ast.ReturnStmt {
	var out []*ast.ReturnStmt
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch t := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			out = append(out, t)
			return false
		}
		return true
	})
	return out
}

// carriesAnotherError reports whether this return hands the caller an error somebody ELSE produced — the only
// kind that can carry the database engine's own sentence.
//
// ⚠️ AND A SENTENCE THE FUNCTION COMPOSED ITSELF IS NOT ONE. `fmt.Errorf("Limit %d exceeds %d", …)` over two
// integers names a caller's bad argument; no read happened, there is nothing to withhold, and an arm that
// demanded a seam there would be inventing work for the builder out of its own instrument's coarseness.
func carriesAnotherError(fn *ast.FuncDecl, r *ast.ReturnStmt) bool {
	if len(r.Results) == 0 {
		// A naked return hands back whatever the named error result holds at that moment.
		return namedErrorResult(fn)
	}
	switch e := r.Results[len(r.Results)-1].(type) {
	case *ast.Ident:
		return e.Name != "nil"
	case *ast.SelectorExpr:
		return true
	case *ast.CallExpr:
		switch qualifiedCallee(e) {
		case seamFunc:
			return true
		case "errors.Join":
			return true
		case "fmt.Errorf":
			if len(e.Args) > 0 {
				if lit, ok := e.Args[0].(*ast.BasicLit); ok && strings.Contains(lit.Value, "%w") {
					return true
				}
			}
			return false
		}
		return false
	}
	return false
}

func seamedReturn(r *ast.ReturnStmt) bool {
	if len(r.Results) == 0 {
		return false
	}
	return countSeamCalls(r.Results[len(r.Results)-1]) > 0
}

func namedErrorResult(fn *ast.FuncDecl) bool {
	if fn.Type.Results == nil {
		return false
	}
	for _, f := range fn.Type.Results.List {
		id, ok := f.Type.(*ast.Ident)
		if !ok || id.Name != "error" || len(f.Names) == 0 {
			continue
		}
		return true
	}
	return false
}

func qualifiedCallee(c *ast.CallExpr) string {
	switch f := c.Fun.(type) {
	case *ast.Ident:
		return f.Name
	case *ast.SelectorExpr:
		if pkg, ok := f.X.(*ast.Ident); ok {
			return pkg.Name + "." + f.Sel.Name
		}
		return f.Sel.Name
	}
	return ""
}

func renderReturn(r *ast.ReturnStmt) string {
	if len(r.Results) == 0 {
		return "return (naked, over the named error result)"
	}
	var parts []string
	for _, res := range r.Results {
		parts = append(parts, exprSketch(res))
	}
	return "return " + strings.Join(parts, ", ")
}

func exprSketch(e ast.Expr) string {
	switch t := e.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.SelectorExpr:
		return exprSketch(t.X) + "." + t.Sel.Name
	case *ast.CallExpr:
		return qualifiedCallee(t) + "(…)"
	case *ast.BasicLit:
		return t.Value
	case *ast.CompositeLit:
		return exprSketch(t.Type) + "{…}"
	case *ast.UnaryExpr:
		return "&" + exprSketch(t.X)
	}
	return "…"
}

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// THE CONTROL. ⭐ PROVE THE ORACLE FIRES BEFORE TRUSTING WHAT IT DOES NOT SAY (prover 113's law, in its own
// hand), AND PROVE IT STAYS SILENT ON THE TWO SHAPES THAT ARE CORRECT.
//
// A classifier that never detected a per-return seam would report services/knowledge clean in exactly the
// words a working one uses. This is the reviewer's own paid-for defect — docs/04 #3, a name pointing at
// nothing, inside the mechanism built to catch names pointing at nothing — and a synthetic source whose
// answer is known is the only thing that separates the two.
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

const classifierControl = `package p

import (
	"errors"
	"fmt"
)

// COVERED (A): a defer at the top level, before every return.
func coveredByDefer(x int) (out int, err error) {
	defer func() { err = withheldEngineWords("role", err) }()
	if x == 0 {
		return 0, fmt.Errorf("boom: %w", errSome)
	}
	if x == 1 {
		return 0, errors.Join(errSome, errOther)
	}
	return x, nil
}

// COVERED (B): a delegating wrapper — one return, and the only error anyone else produced is on the seam.
// Its guard composes its OWN sentence out of an integer and must NOT be demanded of the seam.
func coveredByDelegation(x int) error {
	if x < 0 {
		return fmt.Errorf("x %d is out of range — the bound is enforced", x)
	}
	return withheldEngineWords("role", work(x))
}

// UNCOVERED: the seam is on the ONE return the fixture happens to reach. THE BUILDER'S OWED MUTANT, in
// miniature — two other returns hand back somebody else's error with nothing between it and the operator.
func seamedOnOneReturnOnly(x int) (out int, err error) {
	if x == 0 {
		return 0, fmt.Errorf("boom: %w", errSome)
	}
	if x == 1 {
		return 0, errors.Join(errSome, errOther)
	}
	return x, withheldEngineWords("role", work(x))
}

// UNCOVERED: registered, but registered LATE — the return above it is not covered by a defer that does not
// exist yet.
func lateDefer(x int) (out int, err error) {
	if x == 0 {
		return 0, fmt.Errorf("boom: %w", errSome)
	}
	defer func() { err = withheldEngineWords("role", err) }()
	return x, work(x)
}

// UNCOVERED: conditional — a defer inside an if covers the paths it was reached on.
func conditionalDefer(x int) (out int, err error) {
	if x > 0 {
		defer func() { err = withheldEngineWords("role", err) }()
	}
	if x == 0 {
		return 0, fmt.Errorf("boom: %w", errSome)
	}
	return x, nil
}

// COVERED (A) even though its own defer contains returns: they belong to the CLOSURE, not to this function.
func deferWithItsOwnReturns(x int) (out int, err error) {
	defer func() {
		if err != nil {
			err = withheldEngineWords("role", err)
			return
		}
		return
	}()
	if x == 0 {
		return 0, fmt.Errorf("boom: %w", errSome)
	}
	return x, nil
}
`

func proveTheClassifierBites(t *testing.T, arm string) {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "control.go", classifierControl, 0)
	if err != nil {
		t.Fatalf("%s INCONCLUSIVE: the classifier's own control source does not parse: %v", arm, err)
	}
	got := map[string]seamCoverage{}
	for _, c := range seamCoverageIn(fset, f) {
		got[c.key] = c
	}

	want := map[string]bool{ // key -> covered?
		"coveredByDefer":         true,
		"coveredByDelegation":    true,
		"deferWithItsOwnReturns": true,
		"seamedOnOneReturnOnly":  false,
		"lateDefer":              false,
		"conditionalDefer":       false,
	}
	if len(got) != len(want) {
		names := make([]string, 0, len(got))
		for k := range got {
			names = append(names, k)
		}
		sort.Strings(names)
		t.Fatalf("%s FIXTURE FAILED: the control source declares %d seaming function(s) and the classifier "+
			"found %d (%v). An instrument that cannot even enumerate a source whose answer is written down "+
			"cannot be trusted on services/knowledge.", arm, len(want), len(got), names)
	}
	for name, shouldBeCovered := range want {
		c, ok := got[name]
		if !ok {
			t.Fatalf("%s FIXTURE FAILED: the classifier did not find %q in its own control source.", arm, name)
		}
		if c.covered() == shouldBeCovered {
			continue
		}
		if shouldBeCovered {
			t.Fatalf("%s FIXTURE FAILED (FALSE RED): the classifier calls the control's %q UNCOVERED, and it "+
				"is one of the two shapes that DO cover an exit (%v). An arm that reds on a correct fix is an "+
				"arm the next builder routes around.", arm, name, c.uncovered)
		}
		t.Fatalf("%s FIXTURE FAILED (BLIND — THIS IS THE ONE THAT MATTERS): the classifier calls the "+
			"control's %q COVERED. That function seams SOME of its error-carrying returns and not the "+
			"others, which is the exact defect this arm exists to catch and the exact mutant the builder "+
			"measured all four of this unit's other arms passing over. ⭐ A CHECK THAT CANNOT SEE THE "+
			"DEFECT REPORTS THE PACKAGE CLEAN IN THE SAME WORDS A WORKING ONE USES (docs/04 #3).", arm, name)
	}
	t.Logf("%s control: the classifier is proven on a source whose answer is known — 3 covered shapes "+
		"(top-level defer, delegating wrapper, defer whose own closure returns) called covered, 3 defective "+
		"shapes (per-return seam, late defer, conditional defer) called uncovered.", arm)
}
