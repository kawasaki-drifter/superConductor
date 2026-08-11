//go:build gate

// Gate G-RTR-a — THE ACTS THAT COULD END THIS STATE ARE OBTAINED FROM THE WRITERS THAT CLEAR IT, NOT FROM A
// LIST SOMEBODY MAINTAINS.
//
// OPEN-FINDINGS `24REC-P13`, the QUANTIFIER half. `CONTRACT.md` §1, §5.6, §7.
//
// ⭐⭐ WHY THIS AXIS AND NOT ANOTHER. Every enumeration in the `24REC` arc has been quantified over the
// DETECTORS that publish the fault (`G-RFT-b`, keyed literally on `publishRecordFault`) or, since
// `24REC-P12`, over the READERS that compose sentences around it (`G-RFR-a`). Nothing has ever been
// quantified over **THE WRITERS THAT CLEAR IT** — which is the only axis on which the question *"which act
// ends this?"* can be answered, and the reason a latched state could be shipped with a green exam over it for
// nine rounds. `24SPILL-P43`'s law is why it is derived and not hand-listed: a gate that hand-lists a seam
// commits the defect it grades.
//
// WHAT IT DOES. `go/ast` over `cmd/scd`: find every function containing `recordFault.Store(nil)` — the
// CLEARING WRITERS. Find every call site of each — the CLEARING SEAMS. Each seam must be mapped, by file, to
// an act in `rtrActs`, which is what `G-RTR-b` then DRIVES.
//
// WHY SOURCE AND NOT THE WIRE. `cmd/scd` is `package main` and cannot be imported, so there is no reflective
// census; and the wire shows what one act did, never how many acts exist. `go/ast` answers exactly the
// question asked: WHICH ACTS COULD CLEAR THIS STATE. It is a census, not a property — the property is
// `G-RTR-b`'s.
//
// ⚠️ IT PARSES EVERY `.go` FILE IN THE DIRECTORY REGARDLESS OF BUILD TAG (`G-RFT-b`'s reason): a retraction
// path wired only into a tagged build is still a retraction path, and a census that honoured tags would have
// a hole shaped like the build that hides it.
//
// ⚠️ A LEGITIMATE FIX CAN RED THIS ARM AND THAT IS THE HANDSHAKE, NOT A DEFECT — `CONTRACT.md` §7. A new
// retraction path is a new act, and it must be NAMED AND DRIVEN before it counts. The reviewer adds the row;
// the builder cannot, because the table is `gates/`.
package recordfaultretraction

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

// theState is the atomic the appliance's record verdict lives in (cmd/scd/main.go). It is a NAME because that
// is what a census keys on; if it moves, this arm reports INCONCLUSIVE and the unit is re-authored rather
// than quietly censusing nothing.
const theState = "recordFault"

type rtrSeam struct {
	file string // base name — what rtrActs maps acts to
	in   string // the enclosing function of the call site
	line int
	of   string // the clearing writer it calls
}

func TestGRTRa_TheActsAreDerivedFromTheWritersThatClearTheState(t *testing.T) {
	dir := filepath.Join(repoRoot(t), "cmd", "scd")
	if _, err := os.Stat(dir); err != nil {
		t.Fatalf("G-RTR-a INCONCLUSIVE: %s is not there to census: %v", dir, err)
	}
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, dir, func(fi os.FileInfo) bool {
		return strings.HasSuffix(fi.Name(), ".go") && !strings.HasSuffix(fi.Name(), "_test.go")
	}, 0)
	if err != nil {
		t.Fatalf("G-RTR-a INCONCLUSIVE: parsing %s: %v", dir, err)
	}
	if len(pkgs) == 0 {
		t.Fatalf("G-RTR-a INCONCLUSIVE: no package parsed out of %s. A census over nothing reports a clean\n"+
			"census, which is the defect docs/04 #3 names.", dir)
	}

	type fnDecl struct {
		decl *ast.FuncDecl
		file string
	}
	var (
		decls    []fnDecl
		clearers = map[string]string{} // function name -> file:line of its clearing store
		setters  = map[string]string{} // function name -> file:line of a non-clearing store
		declared bool
	)
	for _, pkg := range pkgs {
		for path, file := range pkg.Files {
			base := filepath.Base(path)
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
			for _, d := range file.Decls {
				fn, ok := d.(*ast.FuncDecl)
				if !ok || fn.Body == nil {
					continue
				}
				decls = append(decls, fnDecl{decl: fn, file: base})
				ast.Inspect(fn.Body, func(n ast.Node) bool {
					call, ok := n.(*ast.CallExpr)
					if !ok {
						return true
					}
					sel, ok := call.Fun.(*ast.SelectorExpr)
					if !ok || sel.Sel.Name != "Store" || !namesState(sel.X) {
						return true
					}
					at := base + ":" + strconv.Itoa(fset.Position(call.Pos()).Line)
					if len(call.Args) == 1 {
						if id, isIdent := call.Args[0].(*ast.Ident); isIdent && id.Name == "nil" {
							clearers[fn.Name.Name] = at
							return true
						}
					}
					setters[fn.Name.Name] = at
					return true
				})
			}
		}
	}

	if !declared {
		t.Fatalf("G-RTR-a INCONCLUSIVE: no field or variable named %q is declared in %s. This arm keys the\n"+
			"census on that name; if the state was renamed or restructured, everything below is a statement\n"+
			"about an empty set. Re-author against whatever replaced it.", theState, dir)
	}
	if len(clearers) == 0 {
		t.Fatalf("G-RTR-a FAILED (24REC-P13): %q is declared in %s and NOTHING CLEARS IT — %d function(s)\n"+
			"SET it. A published state with no writer that retracts it is a state no act can end, so every\n"+
			"remedy the appliance names is false by construction and the box is a one-way door: refuse until\n"+
			"the process dies. docs/00 §5 — there is no terminal to ask with.", theState, dir, len(setters))
	}

	// THE SEAMS: every call site of every clearing writer. This is the act axis — an act reaches this state's
	// retraction only by reaching one of these.
	var seams []rtrSeam
	for clearer := range clearers {
		for _, d := range decls {
			if d.decl.Name.Name == clearer {
				continue
			}
			ast.Inspect(d.decl.Body, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				switch f := call.Fun.(type) {
				case *ast.Ident:
					if f.Name != clearer {
						return true
					}
				case *ast.SelectorExpr:
					if f.Sel.Name != clearer {
						return true
					}
				default:
					return true
				}
				seams = append(seams, rtrSeam{
					file: d.file,
					in:   d.decl.Name.Name,
					line: fset.Position(call.Pos()).Line,
					of:   clearer,
				})
				return true
			})
		}
	}

	sort.Slice(seams, func(i, j int) bool {
		if seams[i].file != seams[j].file {
			return seams[i].file < seams[j].file
		}
		return seams[i].line < seams[j].line
	})

	mapped := map[string]string{} // file -> the act that claims it
	for _, a := range rtrActs {
		if a.seamFile != "" {
			mapped[a.seamFile] = a.name
		}
	}

	var census strings.Builder
	for name, at := range clearers {
		census.WriteString("  CLEARS the state:  " + name + "  (" + at + ")\n")
	}
	for name, at := range setters {
		census.WriteString("  SETS the state:    " + name + "  (" + at + ")\n")
	}
	for _, s := range seams {
		mark := "NO ACT IN rtrActs REACHES IT"
		if act, ok := mapped[s.file]; ok {
			mark = "reached by the act " + strconv.Quote(act)
		}
		census.WriteString("  SEAM: " + s.file + ":" + strconv.Itoa(s.line) + " in " + s.in +
			" calls " + s.of + "  —  " + mark + "\n")
	}
	for _, a := range rtrActs {
		state := "drivable by G-RTR-b"
		if !a.drivable {
			state = "NOT DRIVEN HERE (CONTRACT.md §8.1)"
		}
		reaches := "reaches NO clearing seam"
		if a.seamFile != "" {
			reaches = "claims the seam in " + a.seamFile
		}
		census.WriteString("  ACT:  " + strconv.Quote(a.name) + "  —  " + reaches + ", " + state + "\n")
	}
	t.Logf("G-RTR-a CENSUS — what cmd/scd does with %q:\n%s", theState, strings.TrimRight(census.String(), "\n"))

	// A clearing writer nobody calls is 24REC-P5's own finding on the retraction hop: the state can be
	// cleared, by nothing that runs.
	for clearer, at := range clearers {
		found := false
		for _, s := range seams {
			if s.of == clearer {
				found = true
			}
		}
		if !found {
			t.Fatalf("G-RTR-a FAILED (24REC-P13): %s clears %q at %s and NOTHING IN THIS PACKAGE CALLS IT.\n"+
				"A retraction path with no caller is worth exactly what a detector with no caller is worth\n"+
				"(24REC-P5, and that is the finding this whole arc started from).", clearer, theState, at)
		}
	}

	var ungraded []string
	for _, s := range seams {
		if _, ok := mapped[s.file]; !ok {
			ungraded = append(ungraded, "  "+s.file+":"+strconv.Itoa(s.line)+" in "+s.in+" calls "+s.of)
		}
	}
	if len(ungraded) > 0 {
		t.Fatalf("G-RTR-a FAILED (24REC-P13, the quantifier): %d seam(s) CLEAR the record fault and no act in\n"+
			"rtrActs reaches them:\n%s\n\n"+
			"⭐ THE ACT AXIS IS DERIVED FROM THE WRITERS THAT CLEAR THE STATE (CONTRACT.md §1). A retraction\n"+
			"path the exam does not know about is an act the appliance can neither name honestly nor be shown\n"+
			"to perform: G-RTR-b would keep grading the old acts and pass, while the operator's remedy is a\n"+
			"path nobody drove.\n\n"+
			"THE FIX IS NOT TO WIDEN THIS ARM. Add the act to rtrActs with the phrases the appliance uses for\n"+
			"it and the file of the seam it reaches, and let G-RTR-b DRIVE it. ⚠️ A seam added to the table and\n"+
			"nowhere else is the census agreeing with the code — the defect this arm exists to catch,\n"+
			"committed by the arm itself.", len(ungraded), strings.Join(ungraded, "\n"))
	}

	var missing []string
	for _, a := range rtrActs {
		if a.seamFile == "" {
			continue
		}
		found := false
		for _, s := range seams {
			if s.file == a.seamFile {
				found = true
			}
		}
		if !found {
			missing = append(missing, "  "+strconv.Quote(a.name)+" claims a clearing seam in "+a.seamFile)
		}
	}
	if len(missing) > 0 {
		t.Fatalf("G-RTR-a INCONCLUSIVE: %d act(s) in rtrActs claim a clearing seam that is NOT THERE:\n%s\n\n"+
			"Either the seam moved, or the call was deleted, or the file was renamed. In each case G-RTR-b is\n"+
			"driving an act whose retraction cannot happen for the reason the table says, and a green from it\n"+
			"would be a green about something else. Re-author both arms together.", len(missing),
			strings.Join(missing, "\n"))
	}
}

// namesState reports whether e is the selector `<something>.recordFault`.
//
// ⚠️ IT DOES NOT DESCEND. `s.recordFault` is a SelectorExpr whose Sel is ITSELF an *ast.Ident named
// `recordFault`, so a walker that recursed here would count one mention twice — measured at r89 in
// G-RFR-a's first draft, where it reported both publishers as ungraded readers.
func namesState(e ast.Expr) bool {
	sel, ok := e.(*ast.SelectorExpr)
	return ok && sel.Sel.Name == theState
}
