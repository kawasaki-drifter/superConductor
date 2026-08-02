//go:build gate

// G-REST-e — AN ARM THAT OBSERVES A COMPOSITION MUST NOT COMPOSE IT. CONTRACT.md §9 (AMENDMENT 3).
//
// OPEN-FINDINGS `24SPILL-P21` (MED, REVIEWER lane), primary remedy.
//
// THE FINDING, AND IT IS ABOUT THIS UNIT. `24SPILL-P18`'s fix states, in `cmd/scd/compute.go`'s own comment:
// *"TWO LINES IN TWO PACKAGES ARE WHAT MAKE THE SENTENCE ABOVE TRUE; removing either one restores the
// finding, and only the gate holding a descriptor across this call can tell."* The first half is true and
// `gates/rest-plaintext/mutants/g-rest-d-the-jail-unlinks-under-the-callers-base.sh` is it, MEASURED RED.
// **The second half is false, and the asymmetry is total.**
//
// M2 — the handler's half removed, `sandbox.WithWorkBase(e.runner, runRoot)` → `runner := e.runner` — is a
// mutation that COMPILES. Measured over the full serial sweep: **65 packages, 64 `ok`**, including
// `gates/rest-plaintext ok`, `gates/compute ok`, `gates/zeroize-plaintext ok`. The generated code lands in
// the PROCESS TEMP DIR — `/dev/disk3s5 /System/Volumes/Data`, `inside the appliance's compute root? false` —
// outside every destroyer's reach, unlinked and not overwritten. `CENSUS-TRACKB-SEAL-S1 §4` **and**
// `24SPILL-P18` restored simultaneously, exam green.
//
// WHY `G-REST-d` — the arm whose comment claims it is the one that can tell — IS BLIND. It calls
// `sandbox.NewRunner()` and `sandbox.WithWorkBase(runner, runRoot)` ITSELF. **It composes the rebase**, so
// it observes the JAIL's half and is structurally incapable of observing the HANDLER's.
//
//	⭐ AN ARM THAT OBSERVES A COMPOSITION MUST NOT COMPOSE IT.
//
// WHAT THIS ARM IS, STATED WITHOUT FLATTERY. It is a SOURCE check inside an effect unit — the same trade
// `G-REST-b` makes and for the same reason, and CONTRACT §3 already defends that choice: it is the only
// thing standing between the effect arms' green and a `cmd/scd` whose composition has drifted from them.
// `cmd/scd` is `package main` and cannot be imported, and the one arm here with no fixture in it
// (`G-REST-c`, livegate) plants into a `run-crashed/` tree rather than driving a live compute request, so it
// never reaches `compute.go` either. **The EFFECT observation of this composition is OWED and UNBUILT** —
// CONTRACT §9 records it against the hardware day.
//
// AND IT IS NOT A REGEX OVER SOURCE TEXT, which is the reviewer's own named failure mode (a path rule
// defeated by a directory called `gate/`; an import check that went green over a regression). It parses the
// file and asserts a DATA-FLOW, by AST identity rather than by spelling:
//
//	the runner passed to  .Run(…)                 is the value returned by  sandbox.WithWorkBase(…)
//	whose base argument                            is the same identifier returned by the call that also
//	                                               produced the cleanup func the handler DEFERS
//
// Nothing below matches a literal name like `runRoot` or `runDirs`. Rename every identifier in that function
// and this arm still passes; sever any one of those three links and it fails.

package restplaintext

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"testing"
)

func TestGRestE_TheProductRebasesTheJailOntoTheTreeItDestroys(t *testing.T) {
	src := filepath.Join(repoRoot(t), "cmd", "scd", "compute.go")
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, src, nil, parser.ParseComments)
	if err != nil {
		t.Fatalf("G-REST-e INCONCLUSIVE: cannot parse %s: %v. The compute handler is the subject of this arm; "+
			"if it has moved, this arm must be re-derived against where it went — an unparseable subject is "+
			"never a pass.", src, err)
	}

	// --- LINK 1: the handler rebases the jail at all. ---------------------------------------------
	//
	// This is M2's whole mutation: delete the call, keep the runner. It compiles.
	fn, rebase := eFindRebase(f)
	if fn == nil {
		t.Fatalf("G-REST-e FAILED: NOTHING IN %s CALLS `sandbox.WithWorkBase`.\n\n"+
			"The jail writes the model-generated code to `<workBase>/l12run-*/job.py`, and with no base that\n"+
			"is `os.MkdirTemp(\"\")` — THE PROCESS TEMP DIR, which is on the durable volume and inside no\n"+
			"destroyer's reach. Measured under exactly this mutation: `l12run-* dirs remaining after Run: 0`,\n"+
			"`inside the appliance's compute root? false`, `/dev/disk3s5 /System/Volumes/Data` — the generated\n"+
			"code UNLINKED rather than overwritten, outside the per-run shred, the boot sweep and the fifth\n"+
			"zeroize half alike.\n\n"+
			"This restores TWO closed findings at once: `CENSUS-TRACKB-SEAL-S1 §4` (the location) and\n"+
			"`24SPILL-P18` (the destruction). The whole exam stays green over it — 64 of 65 packages `ok` —\n"+
			"because every arm that grades the jail's destruction reach COMPOSES THE REBASE ITSELF.\n\n"+
			"⭐ AN ARM THAT OBSERVES A COMPOSITION MUST NOT COMPOSE IT.", src)
	}

	// --- LINK 2: the rebased runner is the one that RUNS. -----------------------------------------
	//
	// A call to WithWorkBase whose result is discarded, or shadowed before Run, is a rebase in name only —
	// `docs/04` #3, a name pointing at nothing, which is the defect class this whole regime exists for.
	runnerID := eAssignedName(rebase.assign, 0)
	if runnerID == "" {
		t.Fatalf("G-REST-e FAILED: `sandbox.WithWorkBase`'s result at %s is not assigned to a named variable, "+
			"so nothing in this function can be shown to run THROUGH the rebased jail. A rebase whose result "+
			"is discarded is `docs/04` #3: a name pointing at nothing.", fset.Position(rebase.call.Pos()))
	}
	if !eCallsRunOn(fn, runnerID) {
		t.Fatalf("G-REST-e FAILED: THE REBASED RUNNER IS NOT THE ONE THAT RUNS.\n\n"+
			"  %s calls `sandbox.WithWorkBase` and assigns it to %q,\n"+
			"  and then never calls %s.Run(…).\n\n"+
			"So the generated code is written by some other runner, whose work base is whatever it was\n"+
			"constructed with — the process temp dir, unless something else says otherwise. The rebase is\n"+
			"present and unreached, which is the shape `gates/` calls a refusal present but not REACHED.",
			fn.Name.Name, runnerID, runnerID)
	}

	// --- LINK 3: the base it is rebased ONTO is the tree the handler DESTROYS. ---------------------
	//
	// The load-bearing one, and the only one a spelling-based check could not make. `WithWorkBase(runner,
	// someDir)` is worthless if `someDir` is not the directory whose destruction the handler defers. The
	// link is asserted by AST identity: the base identifier must come from the SAME assignment that
	// produced the func value the handler defers.
	baseID := eIdentArg(rebase.call, 1)
	if baseID == "" {
		t.Fatalf("G-REST-e FAILED: `sandbox.WithWorkBase`'s base argument at %s is not a plain identifier, so "+
			"this arm cannot show it is the tree the handler destroys. If the handler now computes the base "+
			"inline, this arm must be re-derived — an unresolvable link is never a pass.",
			fset.Position(rebase.call.Pos()))
	}
	deferred := eDeferredIdents(fn)
	if len(deferred) == 0 {
		t.Fatalf("G-REST-e FAILED: %s DEFERS NO DESTRUCTION AT ALL.\n\n"+
			"The whole of `24SPILL-P18`'s arrangement is that the jail leaves the work dir at a path and the\n"+
			"caller's destroyer is the last writer. A handler that supplies a base and does not destroy the\n"+
			"tree leaves the model-generated code on the durable volume — the one failure mode this design\n"+
			"can still have, and the reason `sandbox.WithWorkBase`'s own doc says so at the other end.",
			fn.Name.Name)
	}
	if !eSameAssignment(fn, baseID, deferred) {
		t.Fatalf("G-REST-e FAILED: THE JAIL IS REBASED ONTO A TREE THAT IS NOT THE ONE THIS HANDLER DESTROYS.\n\n"+
			"  rebased onto      %q\n"+
			"  deferred cleanups %v\n\n"+
			"No single statement in %s produces both %q and a func value this handler defers, so the\n"+
			"generated code's directory and the destroyed directory are not provably the same tree.\n\n"+
			"That is the ORIGINAL wiring defect, recorded in `compute.go`'s own comment: wiring alone put the\n"+
			"runner's base at the COMPUTE ROOT, which makes `l12run-*` a SIBLING of the destroyed tree and not\n"+
			"a child — so the destruction missed the one artefact that IS the mission-derived code, while the\n"+
			"comment claimed otherwise. It was caught by DRIVING the fix, not by reading it, and nothing in\n"+
			"the exam has been able to see it since.",
			baseID, deferred, fn.Name.Name, baseID)
	}

	t.Logf("G-REST-e PASS: %s rebases the jail onto %q, runs THROUGH the rebased runner (%q), and defers the "+
		"destruction produced by the same statement that produced %q. The three links `24SPILL-P18` rests on "+
		"are present in the PRODUCT, not merely in the arm that grades it.",
		fn.Name.Name, baseID, runnerID, baseID)
}

// --- the AST helpers. Deliberately small and deliberately name-independent. ------------------------

type eRebase struct {
	call   *ast.CallExpr
	assign *ast.AssignStmt
}

// eFindRebase returns the function declaration containing the sandbox.WithWorkBase call, and the call.
func eFindRebase(f *ast.File) (*ast.FuncDecl, eRebase) {
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		var found eRebase
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			as, ok := n.(*ast.AssignStmt)
			if !ok || len(as.Rhs) != 1 {
				return true
			}
			call, ok := as.Rhs[0].(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "WithWorkBase" {
				return true
			}
			// The qualifier must be the sandbox package, not a value of some other type that happens to
			// carry a method of the same name — a bare-name match is how three genuinely-dead exports once
			// read as wired (A03's own history).
			if pkg, ok := sel.X.(*ast.Ident); !ok || pkg.Name != "sandbox" {
				return true
			}
			found = eRebase{call: call, assign: as}
			return false
		})
		if found.call != nil {
			return fn, found
		}
	}
	return nil, eRebase{}
}

func eAssignedName(as *ast.AssignStmt, i int) string {
	if as == nil || i >= len(as.Lhs) {
		return ""
	}
	id, ok := as.Lhs[i].(*ast.Ident)
	if !ok || id.Name == "_" {
		return ""
	}
	return id.Name
}

func eIdentArg(call *ast.CallExpr, i int) string {
	if i >= len(call.Args) {
		return ""
	}
	id, ok := call.Args[i].(*ast.Ident)
	if !ok {
		return ""
	}
	return id.Name
}

// eCallsRunOn reports whether the function calls `<name>.Run(…)`.
func eCallsRunOn(fn *ast.FuncDecl, name string) bool {
	found := false
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Run" {
			return true
		}
		if id, ok := sel.X.(*ast.Ident); ok && id.Name == name {
			found = true
			return false
		}
		return true
	})
	return found
}

// eDeferredIdents returns the names of the identifiers this function defers as `defer <ident>()`. That is
// the shape of the per-run destruction: a closure handed back by the call that made the tree.
func eDeferredIdents(fn *ast.FuncDecl) []string {
	var out []string
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		d, ok := n.(*ast.DeferStmt)
		if !ok {
			return true
		}
		if id, ok := d.Call.Fun.(*ast.Ident); ok {
			out = append(out, id.Name)
		}
		return true
	})
	return out
}

// eSameAssignment reports whether ONE statement in this function assigns both `base` and one of the deferred
// names. That is the link: the directory the jail is rebased onto and the destruction the handler defers
// came out of the same call, so they are the same tree by construction rather than by matching spelling.
func eSameAssignment(fn *ast.FuncDecl, base string, deferred []string) bool {
	isDeferred := map[string]bool{}
	for _, d := range deferred {
		isDeferred[d] = true
	}
	found := false
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		as, ok := n.(*ast.AssignStmt)
		if !ok {
			return true
		}
		var hasBase, hasCleanup bool
		for _, lhs := range as.Lhs {
			id, ok := lhs.(*ast.Ident)
			if !ok {
				continue
			}
			if id.Name == base {
				hasBase = true
			}
			if isDeferred[id.Name] {
				hasCleanup = true
			}
		}
		if hasBase && hasCleanup {
			found = true
			return false
		}
		return true
	})
	return found
}
