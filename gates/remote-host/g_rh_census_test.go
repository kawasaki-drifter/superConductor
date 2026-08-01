//go:build gate

// Gate G-RH-a — THE CENSUS: EVERY OUTBOUND-HTTP CLIENT THE PRODUCT SHIPS IS ON THE ROSTER THIS UNIT DRIVES.
//
// OPEN-FINDINGS `24SPILL-P9` (MED) and `24SPILL-P10` (HIGH), prover pass 84, both **OPEN · BUILDER, gate
// first: REVIEWER**. `gates/remote-host/CONTRACT.md` is the specification and §0 declares that this unit was
// authored after the implementation existed.
//
// THE FINDING THIS GATE IS, IN ONE SENTENCE. `gates/durable-channel/CONTRACT.md:70` freezes `G-DUR-a` as
// *"imports `superconductor/services/guard` and uses only this"* — which is simultaneously its correctness
// guarantee and its blindness, and pass 84 measured the cost: `24SPILL-P6` was fixed at one client, accepted
// 4/4, and the product's OTHER Ollama client composed 1130 uncapped bytes of the corpus context into an
// error on the same day. No mutant written against `hostFailure` can red anything in `services/inference`.
//
// SO THE PERIMETER HERE IS CHOSEN BY THE LINKER, NOT BY THE REVIEWER. This gate asks the Go toolchain which
// packages the SHIPPED COMMANDS actually link, parses those packages, and finds every construction of an
// outbound HTTP client. Its observation does not depend on what this test file imports — which is the
// property `G-DUR-a` could not have — so a client added to a package nobody thought of is inside the census
// on the day it is written.
//
// AND IT FAILS IN BOTH DIRECTIONS. An un-rostered client is a red (the roster has stopped meaning "all of
// them"); a roster entry the product no longer ships is also a red (the behavioural gates have stopped
// measuring the product). A rule that rejects everything passes *"rejects a `gates/` diff"* — the second
// half is what makes the first mean anything.
package remotehost

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// clientSite is one construction of a thing that can perform an outbound HTTP request.
type clientSite struct {
	pkg           string // superconductor/… import path
	file          string // repo-relative
	line          int
	what          string // the syntax that made it a site
	checkRedirect bool   // an http.Client literal that sets CheckRedirect. REPORTED, NEVER ASSERTED — the
	// effect is G-RH-c's, and a field being present says nothing about what it returns.
}

func TestGRHa_EveryOutboundHTTPClientTheProductShipsIsOnTheRoster(t *testing.T) {
	root := repoRoot(t)

	// --- THE PERIMETER: WHAT THE SHIPPED COMMANDS LINK. ------------------------------------------------
	//
	// WITHOUT the `gate` tag, deliberately (CONTRACT §2): under `-tags gate` the verb wiring is
	// `verbs_gate.go`, so a gate-tagged dependency set can omit the very client the field build uses. The
	// question is what the FIELD build links.
	pkgs := linkedPackages(t, root)
	if len(pkgs) < 5 {
		t.Fatalf("G-RH-a INCONCLUSIVE: `go list -deps ./cmd/...` reported only %d in-module packages (%v).\n"+
			"This gate's whole perimeter comes from that list; a short list is a toolchain failure that would\n"+
			"otherwise make an empty census look like a clean one. FAIL-CLOSED, never fail-quiet.", len(pkgs), pkgs)
	}

	// --- THE DISCOVERY. -------------------------------------------------------------------------------
	var sites []clientSite
	parsed := 0
	for _, p := range pkgs {
		dir := filepath.Join(root, filepath.FromSlash(strings.TrimPrefix(p, "superconductor/")))
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("G-RH-a INCONCLUSIVE: package %q is linked into a shipped command but its directory %q\n"+
				"could not be read (%v). A census that silently skips a package it cannot open is the\n"+
				"antipattern this unit exists to close.", p, dir, err)
		}
		for _, e := range entries {
			name := e.Name()
			if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
				continue
			}
			rel := filepath.Join(strings.TrimPrefix(p, "superconductor/"), name)
			sites = append(sites, scanFile(t, filepath.Join(dir, name), rel, p)...)
			parsed++
		}
	}
	if parsed < 10 {
		t.Fatalf("G-RH-a INCONCLUSIVE: only %d product source files were parsed across %d packages. The\n"+
			"detector cannot have run. FAIL-CLOSED.", parsed, len(pkgs))
	}

	// --- THE MATRIX, PRINTED PASS OR FAIL (r43). ------------------------------------------------------
	discovered := map[string][]clientSite{}
	for _, s := range sites {
		discovered[s.pkg] = append(discovered[s.pkg], s)
	}
	var m strings.Builder
	fmt.Fprintf(&m, "  %d packages linked into ./cmd/... (production build), %d files parsed, %d client sites:\n",
		len(pkgs), parsed, len(sites))
	for _, s := range sites {
		fmt.Fprintf(&m, "    %-52s %-28s %s   (declares CheckRedirect: %v)\n",
			fmt.Sprintf("%s:%d", s.file, s.line), s.pkg, s.what, s.checkRedirect)
	}
	fmt.Fprintf(&m, "  roster (driven by G-RH-b and G-RH-c): %s\n", strings.Join(rosterPackages(), ", "))
	t.Logf("G-RH-a CENSUS — outbound HTTP in the packages the shipped commands link\n%s", m.String())

	// --- THE PROPERTY, BOTH DIRECTIONS. ---------------------------------------------------------------
	onRoster := map[string]bool{}
	for _, p := range rosterPackages() {
		onRoster[p] = true
	}
	var unrostered []string
	for p := range discovered {
		if !onRoster[p] {
			unrostered = append(unrostered, p)
		}
	}
	sort.Strings(unrostered)

	var vanished []string
	for _, p := range rosterPackages() {
		if len(discovered[p]) == 0 {
			vanished = append(vanished, p)
		}
	}

	if len(unrostered) > 0 {
		t.Errorf("G-RH-a FAILED (24SPILL-P9 / 24SPILL-P10, the completeness half): THE PRODUCT SHIPS AN\n"+
			"OUTBOUND HTTP CLIENT THAT NO GATE IN THIS TREE DRIVES.\n\n%s\n"+
			"UN-ROSTERED: %s\n\n"+
			"THIS IS THE FINDING, NOT A BOOKKEEPING SLIP. `24SPILL-P6` was fixed at one client, accepted 4/4,\n"+
			"and its own source states \"FROM HERE DOWN EVERY BYTE IS THE HOST'S, AND NONE OF THEM IS RENDERED\n"+
			"INTO AN ERROR\" — a sentence that was true of its file and never true of the product. The identical\n"+
			"probe against the second client returned 1130 uncapped bytes of the corpus context, and the reason\n"+
			"no mutant could have caught it is `gates/durable-channel/CONTRACT.md:70`: that gate imports one\n"+
			"package and uses only this.\n\n"+
			"WHAT TO DO ABOUT IT IS NOT THIS GATE'S BUSINESS — either the client goes on the roster and\n"+
			"`G-RH-b`/`G-RH-c` are run against it, or it stops being an outbound HTTP client. What is not\n"+
			"available is a third client nobody drives.\n\n"+
			"NOTE THE `CheckRedirect` COLUMN ABOVE IS REPORTED AND NOT ASSERTED. A field being present says\n"+
			"nothing about what it returns; `G-RH-c` measures the effect.",
			m.String(), strings.Join(unrostered, ", "))
	}
	if len(vanished) > 0 {
		t.Errorf("G-RH-a FAILED (the other direction): A ROSTER ENTRY NAMES A PACKAGE THAT NO LONGER\n"+
			"CONSTRUCTS AN OUTBOUND HTTP CLIENT: %s\n\n%s\n"+
			"`G-RH-b` and `G-RH-c` are still driving it, so they are green about something the product has\n"+
			"stopped doing — and their green is being counted as evidence. Either the census's detector has\n"+
			"rotted against a reshaped client (in which case this gate is the thing that is wrong, and\n"+
			"`docs/03` §4 requires a recorded reason), or the client is gone and the roster entry should go\n"+
			"with it. A rule that rejects everything passes \"rejects a gates/ diff\"; this is the half that\n"+
			"stops that.",
			strings.Join(vanished, ", "), m.String())
	}
}

// =============================================================================
// Discovery. Nothing below imports the product.
// =============================================================================

// repoRoot walks up from the package directory to the module root and PROVES it got there.
func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := filepath.Abs(".")
	if err != nil {
		t.Fatalf("G-RH-a INCONCLUSIVE: %v", err)
	}
	for i := 0; i < 8; i++ {
		if b, err := os.ReadFile(filepath.Join(dir, "go.mod")); err == nil {
			if !strings.Contains(string(b), "module superconductor") {
				t.Fatalf("G-RH-a INCONCLUSIVE: found a go.mod at %q that is not this module", dir)
			}
			return dir
		}
		dir = filepath.Dir(dir)
	}
	t.Fatalf("G-RH-a INCONCLUSIVE: no module root above %q", dir)
	return ""
}

// linkedPackages asks the toolchain which in-module packages the shipped commands link. THE LINKER IS THE
// ORACLE FOR WHAT THE PRODUCT SHIPS — the rule this repository earned in the 24SEAL rounds — and it is why
// `spikes/ground-probe` (which posts through `http.DefaultClient`) is outside this census by measurement
// rather than by the reviewer's say-so.
func linkedPackages(t *testing.T, root string) []string {
	t.Helper()
	cmd := exec.Command("go", "list", "-deps", "./cmd/...")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("G-RH-a INCONCLUSIVE: `go list -deps ./cmd/...` failed in %q: %v\n%s", root, err, out)
	}
	var pkgs []string
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "superconductor/") {
			pkgs = append(pkgs, line)
		}
	}
	sort.Strings(pkgs)
	return pkgs
}

// scanFile finds every syntactic construction of an outbound HTTP client in one product file.
//
// WHAT COUNTS, AND WHY EACH: an `http.Client` composite literal (the thing that performs a request and
// decides redirect policy); `http.DefaultClient`/`http.DefaultTransport` (the same, with the standard
// library's policy — which FOLLOWS redirects); the package-level helpers `http.Get`/`Post`/`PostForm`/`Head`
// (which are `http.DefaultClient` under another name); and an `http.Transport` literal (which cannot follow
// a redirect but can still compose the host's bytes into an error).
//
// The `http` identifier is resolved against the FILE'S OWN IMPORTS, so a local variable called `http`, or a
// different package aliased to it, cannot produce a phantom site — and `net/http` imported under an alias is
// still found.
func scanFile(t *testing.T, path, rel, pkg string) []clientSite {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		t.Fatalf("G-RH-a INCONCLUSIVE: %q is a source file of a linked package and does not parse: %v.\n"+
			"A census that skips what it cannot read reports success over the thing it could not see.", rel, err)
	}
	local := ""
	for _, im := range f.Imports {
		if im.Path == nil || im.Path.Value != `"net/http"` {
			continue
		}
		local = "http"
		if im.Name != nil {
			local = im.Name.Name
		}
	}
	if local == "" || local == "_" {
		return nil
	}

	isHTTP := func(e ast.Expr, sel string) bool {
		s, ok := e.(*ast.SelectorExpr)
		if !ok || s.Sel == nil || s.Sel.Name != sel {
			return false
		}
		id, ok := s.X.(*ast.Ident)
		return ok && id.Name == local && id.Obj == nil // Obj == nil ⇒ not a local shadowing the import
	}

	var found []clientSite
	at := func(p token.Pos) int { return fset.Position(p).Line }
	ast.Inspect(f, func(n ast.Node) bool {
		switch v := n.(type) {
		case *ast.CompositeLit:
			for _, kind := range []string{"Client", "Transport"} {
				if !isHTTP(v.Type, kind) {
					continue
				}
				cr := false
				for _, el := range v.Elts {
					if kv, ok := el.(*ast.KeyValueExpr); ok {
						if k, ok := kv.Key.(*ast.Ident); ok && k.Name == "CheckRedirect" {
							cr = true
						}
					}
				}
				found = append(found, clientSite{pkg, rel, at(v.Pos()), local + "." + kind + "{…}", cr})
			}
		case *ast.CallExpr:
			for _, fn := range []string{"Get", "Post", "PostForm", "Head"} {
				if isHTTP(v.Fun, fn) {
					found = append(found, clientSite{pkg, rel, at(v.Pos()), local + "." + fn + "() [DefaultClient]", false})
				}
			}
		case *ast.SelectorExpr:
			for _, id := range []string{"DefaultClient", "DefaultTransport"} {
				if isHTTP(v, id) {
					found = append(found, clientSite{pkg, rel, at(v.Pos()), local + "." + id, false})
				}
			}
		}
		return true
	})
	return found
}
