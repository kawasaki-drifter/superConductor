//go:build gate

// Gate G-RH-a — THE CENSUS: EVERY OUTBOUND-HTTP CLIENT THE PRODUCT SHIPS IS ON THE ROSTER THIS UNIT DRIVES.
//
// OPEN-FINDINGS `24SPILL-P9` (MED) and `24SPILL-P10` (HIGH), prover pass 84, both **OPEN · BUILDER, gate
// first: REVIEWER**; and `24SPILL-P12` (MED, prover pass 85, **OPEN · REVIEWER**), which is this gate's own
// defect and is answered below. `gates/remote-host/CONTRACT.md` is the specification and §0 declares that
// this unit was authored after the implementation existed.
//
// THE FINDING THIS GATE IS, IN ONE SENTENCE. `gates/durable-channel/CONTRACT.md:70` freezes `G-DUR-a` as
// *"imports `superconductor/services/guard` and uses only this"* — which is simultaneously its correctness
// guarantee and its blindness, and pass 84 measured the cost: `24SPILL-P6` was fixed at one client, accepted
// 4/4, and the product's OTHER Ollama client composed 1130 uncapped bytes of the corpus context into an
// error on the same day. No mutant written against `hostFailure` can red anything in `services/inference`.
//
// SO THE PERIMETER HERE IS CHOSEN BY THE LINKER, NOT BY THE REVIEWER. This gate asks the Go toolchain which
// packages the SHIPPED COMMANDS actually link. Its observation does not depend on what this test file
// imports — which is the property `G-DUR-a` could not have — so a client added to a package nobody thought
// of is inside the census on the day it is written.
//
// AND IT FAILS IN BOTH DIRECTIONS. An un-rostered client is a red (the roster has stopped meaning "all of
// them"); a roster entry the product no longer ships is also a red (the behavioural gates have stopped
// measuring the product). A rule that rejects everything passes *"rejects a `gates/` diff"* — the second
// half is what makes the first mean anything.
//
// =====================================================================================================
// 24SPILL-P12 — WHAT THE FIRST VERSION OF THIS GATE GOT WRONG, AND WHY THE RULE IS NOW UP THE OTHER WAY.
// =====================================================================================================
//
// **THE LINKER CHOSE ONLY THE PACKAGE SET. INSIDE EACH PACKAGE THE REVIEWER CHOSE WHAT COUNTS, AND THAT
// SECOND HALF WAS THE PROXY.** The first detector was a hand-rolled matcher over four SYNTACTIC SHAPES: an
// `http.Client`/`http.Transport` composite literal, a call to `http.Get`/`Post`/`PostForm`/`Head`, and a
// reference to `http.DefaultClient`/`DefaultTransport`. Pass 85 measured three plausible ways to write one
// new outbound client, planted one at a time in a linked package:
//
//	client: &http.Client{}                           -> FAIL   (the harness discriminates)
//	client: new(http.Client)                         -> ok     <- walks past
//	var zeroClient http.Client; client: &zeroClient   -> ok     <- walks past
//
// Both survivors are fully functional clients that silently follow a peer-chosen redirect — they ARE the
// `24SPILL-P10` defect. The failure direction was fail-OPEN and silent: an unrecognised construction is
// simply absent from `discovered`, `unrostered` stays empty, and the matrix prints a clean census over a
// product shipping a client nobody drives. **THIS IS `G-DUR-a`'S DEFECT ONE LEVEL UP** — a gate whose
// IMPORT LIST was its perimeter, replaced by a gate whose SYNTAX LIST was its perimeter, in the unit
// authored to close exactly that.
//
// AND THE MUTANT COULD NOT HAVE CAUGHT IT, WHICH IS THE LAW WORTH KEEPING: **A DETECTOR'S MUTANT IS DRAWN
// FROM THE DETECTOR'S OWN VOCABULARY.** `grh-a-a-third-client-nobody-drives.sh` had to plant its client in
// a shape the detector already recognised, because a shape it could not see would not red and could not be
// certified. So it could only ever prove the detector sees what it sees.
//
// TWO CHANGES, AND THE FIRST IS THE ONE THAT SURVIVES A SHAPE NOBODY ANTICIPATED:
//
//  1. **MEMBERSHIP IS TRIGGERED BY THE IMPORT, NOT BY A CONSTRUCTION — the perimeter stated by its SAFE
//     SIDE.** A linked package that imports `net/http` (or `net/http/httputil`) is ON THE ROSTER unless it
//     is DECLARED server-only below. There is no syntax in this rule at all, so no construction — none in
//     Go's grammar, present or future — can walk past it. A package cannot originate an HTTP request
//     without importing a package that speaks HTTP, and if it does so over a raw socket instead, that is
//     `CONTRACT.md` §7's declared non-assertion and not a shape this detector missed. The cost is real and
//     accepted: a package that imports `net/http` for `http.StatusOK` alone must be declared, in writing,
//     before this gate is green. **THAT COST IS THE INVERSION.** `core/opaque` made the same one, and pass
//     83 recommended it once already.
//
//  2. **THE DECLARATION IS RE-DERIVED ON EVERY RUN, AND THE SCAN THAT RE-DERIVES IT IS BLIND TO SYNTAX.**
//     A declared server-only package must reference NOTHING on `net/http`'s client surface. That scan now
//     matches a SELECTOR NAME resolved against the file's own `net/http` import, IN ANY SYNTACTIC POSITION
//     — composite literal, `new(…)`, `var` declaration, struct field type, parameter, result, conversion,
//     slice or map element, embedded field. **The detector's vocabulary is now net/http's exported client
//     API, which is CLOSED, instead of Go's grammar, which is not.** A mutant drawn from the grammar
//     (`new(http.Client)`, a zero-value `var`) is therefore a shape this detector DID NOT AUTHOR, and
//     `grh-a-b` and `grh-a-c` are exactly that.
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

// outboundCapableImports is the SAFE-SIDE trigger: importing one of these makes a linked package a member
// of the census's subject until something says otherwise. It is not a list of ways to build a client; it is
// the list of standard-library packages through which this product could speak HTTP to a host at all.
var outboundCapableImports = []string{"net/http", "net/http/httputil"}

// httpClientSurface is `net/http`'s CLIENT-SIDE API, and it is used for ONE thing: re-deriving a
// server-only declaration. It is deliberately NOT the membership rule (that is the import, above), so a
// name missing from this list costs a declaration's precision and never the census's completeness.
//
// `Request` and `Response` are absent on purpose: `*http.Request` appears in the signature of every server
// handler the appliance writes, so including them would make the term meaningless on the one package the
// declaration is for.
var httpClientSurface = []string{
	"Client", "Transport", "RoundTripper", "DefaultClient", "DefaultTransport",
	"Get", "Post", "PostForm", "Head",
	"NewRequest", "NewRequestWithContext", "ReadResponse",
	"ProxyFromEnvironment", "ProxyURL",
}

// serverOnlyPackages are linked packages that import an outbound-capable package and are DECLARED not to
// originate an outbound request. Each entry carries the reason, because a declaration whose reason is not
// written is a declaration nobody can re-examine (r45/r46's law).
//
// NOTHING HERE IS TAKEN ON TRUST. Every entry is re-derived on every run, in both directions: the package
// must still be linked and still import an outbound-capable package (or the declaration is STALE and is
// removed), and it must still reference nothing on the client surface (or the declaration is FALSE and
// this gate reds).
func serverOnlyPackages() map[string]string {
	return map[string]string{
		"superconductor/cmd/scd": "the appliance's own HTTP SERVER (docs/07's app API). It imports net/http " +
			"to LISTEN — http.ListenAndServe, http.ResponseWriter, http.Request in handler signatures — " +
			"and references nothing on the client surface. A server that receives is not a client that " +
			"originates, and the difference is re-derived below rather than asserted here.",
	}
}

// clientSite is one reference to net/http's client-side surface, in any syntactic position.
type clientSite struct {
	pkg           string // superconductor/… import path
	file          string // repo-relative
	line          int
	what          string // the identifier that made it a site
	checkRedirect bool   // an http.Client literal that sets CheckRedirect. REPORTED, NEVER ASSERTED — the
	// effect is G-RH-c's, and a field being present says nothing about what it returns. `grh-c-a` is the
	// measurement of that sentence: it leaves the field, the comment and this census green, and consents.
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
	//
	// Two things per package, and the FIRST is the membership rule: which outbound-capable packages it
	// imports (24SPILL-P12 — the trigger has no syntax in it), and, separately, every reference to the
	// client surface (which re-derives the server-only declarations and fills the matrix).
	imports := map[string][]string{}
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
			im, ss := scanFile(t, filepath.Join(dir, name), rel, p)
			for _, i := range im {
				if !contains(imports[p], i) {
					imports[p] = append(imports[p], i)
				}
			}
			sites = append(sites, ss...)
			parsed++
		}
	}
	if parsed < 10 {
		t.Fatalf("G-RH-a INCONCLUSIVE: only %d product source files were parsed across %d packages. The\n"+
			"detector cannot have run. FAIL-CLOSED.", parsed, len(pkgs))
	}

	// --- THE THREE SETS. ------------------------------------------------------------------------------
	discovered := map[string][]clientSite{}
	for _, s := range sites {
		discovered[s.pkg] = append(discovered[s.pkg], s)
	}
	onRoster := map[string]bool{}
	for _, p := range rosterPackages() {
		onRoster[p] = true
	}
	declared := serverOnlyPackages()

	var members []string // linked packages that import something outbound-capable — the SUBJECT
	for _, p := range pkgs {
		if len(imports[p]) > 0 {
			members = append(members, p)
		}
	}
	sort.Strings(members)

	// --- THE MATRIX, PRINTED PASS OR FAIL (r43). ------------------------------------------------------
	var m strings.Builder
	fmt.Fprintf(&m, "  %d packages linked into ./cmd/... (production build), %d files parsed.\n", len(pkgs), parsed)
	fmt.Fprintf(&m, "  MEMBERSHIP — linked packages importing %v (the trigger; no syntax in it):\n", outboundCapableImports)
	for _, p := range members {
		verdict := "UN-ROSTERED AND UNDECLARED"
		switch {
		case onRoster[p]:
			verdict = "on the roster (driven by G-RH-b and G-RH-c)"
		case declared[p] != "":
			verdict = fmt.Sprintf("declared server-only, re-derived: %d client-surface reference(s)", len(discovered[p]))
		}
		fmt.Fprintf(&m, "    %-40s imports %-28v %s\n", p, imports[p], verdict)
	}
	fmt.Fprintf(&m, "  CLIENT-SURFACE REFERENCES (any syntactic position — 24SPILL-P12), %d found:\n", len(sites))
	for _, s := range sites {
		fmt.Fprintf(&m, "    %-52s %-28s %s   (declares CheckRedirect: %v)\n",
			fmt.Sprintf("%s:%d", s.file, s.line), s.pkg, s.what, s.checkRedirect)
	}
	fmt.Fprintf(&m, "  roster: %s\n", strings.Join(rosterPackages(), ", "))
	t.Logf("G-RH-a CENSUS — outbound HTTP in the packages the shipped commands link\n%s", m.String())

	// --- DIRECTION 1: A MEMBER THAT NOBODY DRIVES AND NOBODY DECLARED. --------------------------------
	var unrostered []string
	for _, p := range members {
		if !onRoster[p] && declared[p] == "" {
			unrostered = append(unrostered, p)
		}
	}
	if len(unrostered) > 0 {
		t.Errorf("G-RH-a FAILED (24SPILL-P9 / 24SPILL-P10, the completeness half): THE PRODUCT LINKS A\n"+
			"PACKAGE THAT CAN ORIGINATE AN OUTBOUND HTTP REQUEST AND NO GATE IN THIS TREE DRIVES IT.\n\n%s\n"+
			"UN-ROSTERED AND UNDECLARED: %s\n\n"+
			"THIS IS THE FINDING, NOT A BOOKKEEPING SLIP. `24SPILL-P6` was fixed at one client, accepted 4/4,\n"+
			"and its own source states \"FROM HERE DOWN EVERY BYTE IS THE HOST'S, AND NONE OF THEM IS RENDERED\n"+
			"INTO AN ERROR\" — a sentence that was true of its file and never true of the product. The identical\n"+
			"probe against the second client returned 1130 uncapped bytes of the corpus context, and the reason\n"+
			"no mutant could have caught it is `gates/durable-channel/CONTRACT.md:70`: that gate imports one\n"+
			"package and uses only this.\n\n"+
			"NOTE THAT THE TRIGGER IS THE IMPORT AND NOT A CONSTRUCTION (24SPILL-P12). This gate does not ask\n"+
			"HOW you built the client, because pass 85 measured that `new(http.Client)` and a package-level\n"+
			"`var c http.Client` both walked past a detector that did. THREE RESOLUTIONS ARE AVAILABLE and\n"+
			"choosing between them is not this gate's business: put the client on the roster and let\n"+
			"`G-RH-b`/`G-RH-c` drive it; stop importing net/http; or DECLARE the package server-only in\n"+
			"`serverOnlyPackages()` WITH ITS REASON — a declaration this gate re-derives on every run and\n"+
			"reds on the day it stops being true. What is not available is a client nobody drives.",
			m.String(), strings.Join(unrostered, ", "))
	}

	// --- DIRECTION 2: A DECLARATION THAT HAS STOPPED BEING TRUE. --------------------------------------
	//
	// The escape hatch in direction 1 is only as good as this. A `serverOnly` entry is a reviewer's
	// sentence, and *a gate's NON-assertion rests on a justification nothing re-examines* (r45/r46) is the
	// exact law that produced `G-DUR-a`. So it is re-examined here, mechanically, every run.
	var falseDeclarations []string
	for p, why := range declared {
		if len(discovered[p]) == 0 {
			continue
		}
		var where []string
		for _, s := range discovered[p] {
			where = append(where, fmt.Sprintf("%s:%d (%s)", s.file, s.line, s.what))
		}
		falseDeclarations = append(falseDeclarations,
			fmt.Sprintf("%s\n      declared: %s\n      but references: %s", p, why, strings.Join(where, ", ")))
	}
	sort.Strings(falseDeclarations)
	if len(falseDeclarations) > 0 {
		t.Errorf("G-RH-a FAILED (24SPILL-P12, the declaration direction): A PACKAGE DECLARED NOT TO ORIGINATE\n"+
			"OUTBOUND REQUESTS REFERENCES `net/http`'S CLIENT SURFACE.\n\n%s\n%s\n\n"+
			"THE DECLARATION IS THE ONLY WAY OFF THIS CENSUS AND THIS IS WHAT KEEPS IT HONEST. The reason\n"+
			"written beside the entry was true when it was written; it is re-derived here because the whole\n"+
			"`24SPILL` arc is the record of what happens when it is not — a sentence that was true of its own\n"+
			"file, never true of the product, and re-read by three sweeps as though it were a measurement.\n\n"+
			"THE SCAN THAT FOUND THIS IS BLIND TO SYNTAX. It matches a selector name resolved against the\n"+
			"file's own `net/http` import, in any position — a composite literal, `new(…)`, a `var`, a struct\n"+
			"field, a parameter, a return type. Pass 85 measured the previous shape-matching detector missing\n"+
			"`new(http.Client)` and a zero-value `var`, both of which silently followed a peer-chosen redirect.",
			strings.Join(falseDeclarations, "\n\n"), m.String())
	}

	// --- DIRECTION 3: A DECLARATION WHOSE SUBJECT IS GONE. --------------------------------------------
	//
	// A stale exemption is how a list becomes furniture. If the package is no longer linked, or no longer
	// imports anything outbound-capable, the entry has outlived what it was about and must go — otherwise
	// the next package to take that import path inherits an exemption nobody wrote for it.
	var stale []string
	linked := map[string]bool{}
	for _, p := range pkgs {
		linked[p] = true
	}
	for p := range declared {
		switch {
		case !linked[p]:
			stale = append(stale, p+" — no longer linked into any shipped command")
		case len(imports[p]) == 0:
			stale = append(stale, p+" — no longer imports anything outbound-capable")
		}
	}
	sort.Strings(stale)
	if len(stale) > 0 {
		t.Errorf("G-RH-a FAILED (24SPILL-P12, the stale-exemption direction): A SERVER-ONLY DECLARATION NAMES\n"+
			"A PACKAGE IT NO LONGER DESCRIBES: %s\n\n%s\n"+
			"An exemption that outlives its subject is inherited by whatever takes the name next, and nothing\n"+
			"would report that. Delete the entry.", strings.Join(stale, "; "), m.String())
	}

	// --- DIRECTION 4: A ROSTER ENTRY THE PRODUCT NO LONGER SHIPS. -------------------------------------
	//
	// Kept keyed on the CLIENT SURFACE and not on the import, deliberately: b54 measured that this arm is
	// what prices the DRY move (moving both clients into one shared home empties two roster packages and
	// reds here twice), and that measurement is worth more than the refactor. See `H-b54-3`.
	var vanished []string
	for _, p := range rosterPackages() {
		if len(discovered[p]) == 0 {
			vanished = append(vanished, p)
		}
	}
	if len(vanished) > 0 {
		t.Errorf("G-RH-a FAILED (the other direction): A ROSTER ENTRY NAMES A PACKAGE THAT NO LONGER\n"+
			"REFERENCES net/http'S CLIENT SURFACE: %s\n\n%s\n"+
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

func contains(ss []string, s string) bool {
	for _, x := range ss {
		if x == s {
			return true
		}
	}
	return false
}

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

// scanFile returns, for one product file, (a) which outbound-capable stdlib packages it imports — the
// MEMBERSHIP trigger, which has no syntax in it — and (b) every reference to `net/http`'s client surface,
// which re-derives a server-only declaration.
//
// 24SPILL-P12 — WHY (b) IS NOW A SELECTOR-NAME MATCH AND NOT A SHAPE MATCH. The previous detector crossed
// four names with three syntactic shapes, and pass 85 measured `new(http.Client)` and a package-level
// `var c http.Client` walking straight past it — both fully functional clients that silently follow a
// peer-chosen redirect. `ast.Inspect` visits TYPE expressions as well as value expressions, so matching the
// SelectorExpr alone catches every position Go has: `&http.Client{}`, `new(http.Client)`,
// `var c http.Client`, `[]*http.Client`, a struct field, a parameter, a result, a conversion, a type
// assertion, an embedded field. **THE DETECTOR'S VOCABULARY IS NOW net/http'S CLIENT API — CLOSED —
// INSTEAD OF GO'S GRAMMAR, WHICH IS NOT.**
//
// The `http` identifier is resolved against the FILE'S OWN IMPORTS, so a local variable called `http`, or a
// different package aliased to it, cannot produce a phantom site — and `net/http` imported under an alias
// is still found.
func scanFile(t *testing.T, path, rel, pkg string) ([]string, []clientSite) {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		t.Fatalf("G-RH-a INCONCLUSIVE: %q is a source file of a linked package and does not parse: %v.\n"+
			"A census that skips what it cannot read reports success over the thing it could not see.", rel, err)
	}

	// --- (a) THE MEMBERSHIP TRIGGER. -------------------------------------------------------------------
	//
	// A BLANK IMPORT COUNTS. `_ "net/http"` links the package for its side effects and is exactly the sort
	// of line whose consequences nobody reads; on the safe side of the perimeter it is a member like any
	// other, and the declaration is where a reason for it gets written down.
	var imported []string
	local := "" // the file's name for net/http, or "" if it does not import it
	for _, im := range f.Imports {
		if im.Path == nil {
			continue
		}
		p := strings.Trim(im.Path.Value, `"`)
		if !contains(outboundCapableImports, p) {
			continue
		}
		if !contains(imported, p) {
			imported = append(imported, p)
		}
		if p == "net/http" {
			local = "http"
			if im.Name != nil {
				local = im.Name.Name
			}
		}
	}
	if local == "" || local == "_" {
		return imported, nil
	}

	// --- (b) THE CLIENT SURFACE, IN ANY SYNTACTIC POSITION. -------------------------------------------
	var found []clientSite
	at := func(p token.Pos) int { return fset.Position(p).Line }
	// CheckRedirect is annotated back onto the site by LINE, because the field belongs to the literal and
	// the site is the type inside it. REPORTED, NEVER ASSERTED.
	crLines := map[int]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		lit, ok := n.(*ast.CompositeLit)
		if !ok {
			return true
		}
		for _, el := range lit.Elts {
			if kv, ok := el.(*ast.KeyValueExpr); ok {
				if k, ok := kv.Key.(*ast.Ident); ok && k.Name == "CheckRedirect" {
					crLines[at(lit.Pos())] = true
				}
			}
		}
		return true
	})
	ast.Inspect(f, func(n ast.Node) bool {
		s, ok := n.(*ast.SelectorExpr)
		if !ok || s.Sel == nil {
			return true
		}
		id, ok := s.X.(*ast.Ident)
		// Obj == nil ⇒ the identifier is not a local declared in this file shadowing the import.
		if !ok || id.Name != local || id.Obj != nil {
			return true
		}
		if !contains(httpClientSurface, s.Sel.Name) {
			return true
		}
		line := at(s.Pos())
		found = append(found, clientSite{pkg, rel, line, local + "." + s.Sel.Name, crLines[line]})
		return true
	})
	return imported, found
}
