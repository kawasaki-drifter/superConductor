//go:build gate

// G-CST — EVERY CHUNK THAT CAN BECOME A CITATION MUST NAME THE STORE IT CAME FROM.
//
// THE PROPERTY THIS UNIT DEFENDS. The appliance now serves TWO corpora: the operator's mission
// corpus and its own shipped documentation (docs/00 §6, 2026-08-25). They are separate stores
// precisely so that a claim about the appliance and a claim about the mission stay distinguishable
// at the citation — the operator must always be able to tell "the appliance says this about itself"
// from "your corpus says this". That distinction is carried by ONE string, `knowledge.Chunk.Store`.
//
// WHY IT IS FRAGILE. `Chunk.Store` is not set by the store. It is set POST-HOC by the retrieval
// caller (`store.go`: *"populated by the Go RETRIEVAL CALLER (cmd/scd) after Retrieve/Query returns,
// one store at a time, and is empty ("") for any caller that has not opted in"*). The zero value is
// the untagged value. A retrieval path that forgets to tag does not fail, does not warn, and does
// not look different — it produces chunks that ground normally and cite normally, with their origin
// silently absent.
//
// AND THE DOWNSTREAM IS HONEST, WHICH IS WHY IT CANNOT CATCH THIS. `toWireClaims` omits
// `citation_stores` for an id it has no tag for rather than guessing one — correct, and it means an
// untagged chunk yields a citation with NO provenance instead of a wrong one. Nothing errors. The
// operator sees a citation that names no corpus, and a reader who assumes untagged means mission
// gets it wrong in exactly the direction the two-store split exists to prevent.
//
// SO THE PROPERTY IS FIXED UPSTREAM, AT THE RETRIEVAL SEAM: every site in `cmd/scd` that retrieves
// chunks which can reach a citation tags them, and tags them with one of the two named constants.
// This is a SOURCE CENSUS for the same reason `gates/remote-host` uses one — the risk is a site that
// does not exist yet (a third store, a new retrieval path), and no behavioural test can fail for a
// site nobody has written.
//
// WHAT IS NOT FIXED HERE. Not which store any given chunk belongs to, not the budget split, not the
// wire field's name. Only: a chunk that can be cited carries an origin, and that origin is one of
// the two the product recognises.
package citationstore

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

// tagValues are the only values the product recognises for Chunk.Store. Mirrored from
// cmd/scd/self_knowledge.go; G-CST-b fails if that file's constants drift from these.
var tagValues = map[string]bool{"mission": true, "appliance": true}

// scdFiles returns cmd/scd's non-test Go sources, parsed.
func scdFiles(t *testing.T) (*token.FileSet, map[string]*ast.File) {
	t.Helper()
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "cmd", "scd")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("G-CST INCONCLUSIVE: reading %s: %v", dir, err)
	}
	fset := token.NewFileSet()
	files := map[string]*ast.File{}
	for _, e := range entries {
		n := e.Name()
		if e.IsDir() || !strings.HasSuffix(n, ".go") || strings.HasSuffix(n, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(dir, n), nil, parser.ParseComments)
		if err != nil {
			t.Fatalf("G-CST INCONCLUSIVE: parsing %s: %v", n, err)
		}
		files[n] = f
	}
	if len(files) < 5 {
		t.Fatalf("G-CST INCONCLUSIVE: found only %d non-test file(s) in cmd/scd. This gate's entire\n"+
			"finding comes from that set; a short set is a discovery failure, not a clean census.\n"+
			"FAIL-CLOSED, never fail-quiet.", len(files))
	}
	return fset, files
}

// storeAssignment reports the enclosing function and RHS text of every assignment to a `.Store`
// field found in the given files.
type storeAssignment struct {
	file string
	fn   string
	rhs  string
}

func storeAssignments(fset *token.FileSet, files map[string]*ast.File) []storeAssignment {
	var out []storeAssignment
	for name, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			fd, ok := n.(*ast.FuncDecl)
			if !ok {
				return true
			}
			ast.Inspect(fd, func(m ast.Node) bool {
				as, ok := m.(*ast.AssignStmt)
				if !ok {
					return true
				}
				for i, lhs := range as.Lhs {
					sel, ok := lhs.(*ast.SelectorExpr)
					if !ok || sel.Sel == nil || sel.Sel.Name != "Store" {
						continue
					}
					rhs := ""
					if i < len(as.Rhs) {
						if id, ok := as.Rhs[i].(*ast.Ident); ok {
							rhs = id.Name
							// Gates owner, 2026-09-15 (24VSUB-P1 sweep): an ident that is a PARAMETER of the
							// enclosing function is accepted iff EVERY call site of that function passes one
							// of the named constants for it — the invariant "the two values have one home"
							// is closed under a parameter that only ever receives the constants. Checked
							// against the same file set (all of cmd/scd), fail-closed on any other argument.
							if idx := paramIndex(fd, id.Name); idx >= 0 && everyCallPassesConstant(files, fd.Name.Name, idx) {
								rhs = "storeMission" // resolves to the constants by call-site census
							}
						} else if sel, ok := as.Rhs[i].(*ast.SelectorExpr); ok && sel.Sel != nil && sel.Sel.Name == "Store" {
							// Gates owner, 2026-09-15: a COPY from another `.Store` field (Phase B / B2's
							// toWireClaims copies the already-tagged chunk's tag onto the wire citation)
							// cannot introduce a third name — every source field is itself governed by this
							// census. Closed under copies; accepted.
							rhs = "storeMission"
						} else if bl, ok := as.Rhs[i].(*ast.BasicLit); ok {
							rhs = bl.Value
						} else {
							rhs = "<non-ident>"
						}
					}
					out = append(out, storeAssignment{file: name, fn: fd.Name.Name, rhs: rhs})
				}
				return true
			})
			return false
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].fn < out[j].fn })
	return out
}

// paramIndex returns the positional index of the named parameter in fd's signature (counting each name
// in a grouped `a, b string` declaration separately), or -1 if the ident is not a parameter.
func paramIndex(fd *ast.FuncDecl, name string) int {
	if fd.Type == nil || fd.Type.Params == nil {
		return -1
	}
	idx := 0
	for _, field := range fd.Type.Params.List {
		for _, n := range field.Names {
			if n.Name == name {
				return idx
			}
			idx++
		}
		if len(field.Names) == 0 {
			idx++
		}
	}
	return -1
}

// everyCallPassesConstant is the call-site half of the parameter widening: true iff at least one call to
// fn exists in files AND every such call passes storeMission/storeAppliance (as a bare ident) at argIdx.
// Zero call sites is FALSE — a parameter nobody ever passes a constant to has no proven home.
func everyCallPassesConstant(files map[string]*ast.File, fn string, argIdx int) bool {
	calls := 0
	ok := true
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			call, isCall := n.(*ast.CallExpr)
			if !isCall {
				return true
			}
			var callee string
			switch x := call.Fun.(type) {
			case *ast.Ident:
				callee = x.Name
			case *ast.SelectorExpr:
				callee = x.Sel.Name
			}
			if callee != fn {
				return true
			}
			calls++
			if argIdx >= len(call.Args) {
				ok = false
				return true
			}
			id, isIdent := call.Args[argIdx].(*ast.Ident)
			if !isIdent || (id.Name != "storeMission" && id.Name != "storeAppliance") {
				ok = false
			}
			return true
		})
	}
	return calls > 0 && ok
}

// -----------------------------------------------------------------------------------------------
// G-CST-a — EVERY `.Store` ASSIGNMENT USES A NAMED CONSTANT, NEVER A BARE STRING.
// -----------------------------------------------------------------------------------------------
//
// A literal `"mission"` typed at a new site is how the two values drift apart: one caller writes
// "appliance", another "self", a third "self-knowledge", and the wire grows three names for two
// corpora with nothing failing. Requiring the named constants keeps the closed set closed at its one
// home, the same argument `envelope.Class.Known` records for provenance classes (24GROUND-P13).
func TestGCSTa_StoreIsTaggedFromTheNamedConstants(t *testing.T) {
	fset, files := scdFiles(t)
	assigns := storeAssignments(fset, files)

	// CONTROL: THE CENSUS MUST FIND THE SITES WE KNOW EXIST. queryAwareRetrieve tags both halves and
	// the /v1/library handler tags both — if the walk finds none, it is broken and its silence would
	// read as a clean census.
	if len(assigns) < 2 {
		t.Fatalf("G-CST-a INCONCLUSIVE: found only %d assignment(s) to a .Store field in cmd/scd.\n"+
			"queryAwareRetrieve alone has two. The AST walk is not finding what it is meant to census.", len(assigns))
	}

	var bad []string
	for _, a := range assigns {
		switch a.rhs {
		case "storeMission", "storeAppliance":
			// The named constants. Their VALUES are checked by G-CST-b.
		default:
			bad = append(bad, a.file+":"+a.fn+" assigns .Store = "+a.rhs)
		}
	}
	if len(bad) > 0 {
		t.Fatalf("G-CST-a FAILED: a .Store tag is set from something other than the named constants:\n\n    %s\n\n"+
			"THE TWO VALUES MUST HAVE ONE HOME. A bare literal at a new site is how they drift: one caller\n"+
			"writes \"appliance\", the next \"self\", a third \"self-knowledge\", and the wire grows three names\n"+
			"for two corpora with nothing failing. Use storeMission/storeAppliance (cmd/scd/self_knowledge.go).\n\n"+
			"Census found %d assignment(s) total.", strings.Join(bad, "\n    "), len(assigns))
	}
	t.Logf("G-CST-a: %d .Store assignment(s), all from the named constants.", len(assigns))
}

// -----------------------------------------------------------------------------------------------
// G-CST-b — THE TWO CONSTANTS ARE DISTINCT, NON-EMPTY, AND ARE THE VALUES THE WIRE PROMISES.
// -----------------------------------------------------------------------------------------------
//
// `Chunk.Store`'s ZERO VALUE IS THE UNTAGGED VALUE. If either constant were ever "" the distinction
// would collapse silently for that whole corpus: chunks would tag "successfully", ground normally,
// and reach `toWireClaims`, which omits an empty-keyed tag exactly as it omits a missing one. Nothing
// would error and every citation from that store would simply stop naming its origin.
func TestGCSTb_TheTagValuesAreDistinctAndNonEmpty(t *testing.T) {
	_, files := scdFiles(t)

	found := map[string]string{}
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			vs, ok := n.(*ast.ValueSpec)
			if !ok {
				return true
			}
			for i, name := range vs.Names {
				if name.Name != "storeMission" && name.Name != "storeAppliance" {
					continue
				}
				if i < len(vs.Values) {
					if bl, ok := vs.Values[i].(*ast.BasicLit); ok {
						found[name.Name] = strings.Trim(bl.Value, `"`)
					}
				}
			}
			return true
		})
	}

	if len(found) != 2 {
		t.Fatalf("G-CST-b INCONCLUSIVE: found %d of the 2 tag constants (%v). They are declared in\n"+
			"cmd/scd/self_knowledge.go; if they moved or changed shape this gate cannot read them.", len(found), found)
	}
	for name, val := range found {
		if val == "" {
			t.Fatalf("G-CST-b FAILED: %s is the EMPTY STRING, which is Chunk.Store's UNTAGGED value.\n"+
				"Every chunk from that store would tag 'successfully', ground normally, and reach the wire,\n"+
				"where toWireClaims omits an empty tag exactly as it omits a missing one. Nothing errors and\n"+
				"every citation from that corpus silently stops naming its origin.", name)
		}
		if !tagValues[val] {
			t.Fatalf("G-CST-b FAILED: %s = %q, which is not one of the values this unit and the wire\n"+
				"contract promise (%v). If the vocabulary is changing deliberately, change it HERE too —\n"+
				"and check docs/07's citation_stores description with it.", name, val, tagValues)
		}
	}
	if found["storeMission"] == found["storeAppliance"] {
		t.Fatalf("G-CST-b FAILED: both constants are %q. The two corpora are indistinguishable at every\n"+
			"citation, which is the ONE thing the two-store split (docs/00 §6, 2026-08-25) exists to give.",
			found["storeMission"])
	}
	t.Logf("G-CST-b: storeMission=%q storeAppliance=%q — distinct and non-empty.",
		found["storeMission"], found["storeAppliance"])
}
