//go:build gate

// Gate L4.1 — the manifest convention: the tool registry is populated FROM manifests, and no
// name enters it without a handler.  docs/02-DELIVERABLES.md §D-L4.1 · docs/04 #3, #6, #14
//
// Written before the implementation, against ../CONTRACT.md, without reading any L4 code (there is
// none). If this file does not compile, the signature drifted and the gate is RED — that IS the
// signature check (METHOD §4).
//
// The disease L4 invites: a manifest is declarative data, so "populate the registry from a manifest"
// re-creates SeedTools — a catalogue of names shown to the operator with no handlers behind them
// (docs/04 #3, v1's seven phantoms). L3.2 made a handler-less agent.Tool unconstructable one layer
// down; these gates hold that door shut at the pack seam and observe the EFFECT (Invoke runs the
// handler), never the manifest text.
package l41

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"superconductor/services/agent"
	"superconductor/services/plugin"
	"superconductor/services/router"
)

// G-L4.1b — a manifest built from a BARE NAME does not COMPILE.
//
// docs/04 #3. "A door you cannot bypass beats a check you can forget to call." AddTool takes an
// agent.Tool — never a string — so AddTool("run_analysis"), a name with no handler behind it, is a
// build error, not a runtime check someone can skip. This is the SeedTools shape, reborn at the pack
// seam, made unconstructable. Mirrors G-L3.2a one layer up.
func TestGL41b_BareNameToolDoesNotCompile(t *testing.T) {
	root := repoRoot(t)
	src, err := os.ReadFile(filepath.Join(root, "gates/L4/l41/fixtures/name_only_tool.go.fixture"))
	if err != nil {
		t.Fatalf("fixture missing: %v", err)
	}

	dir := filepath.Join(root, "internal_l41_mustnotcompile")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	if err := os.WriteFile(filepath.Join(dir, "name_only_tool.go"), src, 0o644); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("go", "build", "./internal_l41_mustnotcompile/")
	cmd.Dir = root
	out, err := cmd.CombinedOutput()

	if err == nil {
		t.Fatal("G-L4.1b FAILED: a manifest tool built from a bare name string COMPILED. A pack can " +
			"advertise a tool with nothing behind it (docs/04 #3 — SeedTools reborn as a manifest).")
	}

	// It must fail for the RIGHT reason. A missing import or a typo also fails to build and would make
	// this gate pass VACUOUSLY — the exact disease this directory exists to prevent (docs/04 #10). In
	// particular, BEFORE the builder builds services/plugin the fixture fails to build because the
	// package is absent; that message does NOT mention agent.Tool, so this gate reads INCONCLUSIVE =
	// RED until the real type exists. That is the intended "red until built" property.
	msg := string(out)
	if !strings.Contains(msg, "agent.Tool") && !strings.Contains(msg, "as agent.Tool value") {
		t.Fatalf("G-L4.1b INCONCLUSIVE — the fixture failed to build, but NOT because AddTool rejected a "+
			"string in place of an agent.Tool. This gate must never pass on a typo or a missing package.\n"+
			"go build said:\n%s", msg)
	}
}

// G-L4.1a — Load populates the registry with EXACTLY the pack's tools, each INVOKABLE.
//
// Populated-from-manifest means invokable-after-load, measured through Invoke exactly as L3.2's
// G-L3.2d measured Names→Invoke. The defect a field-check cannot see: a manifest that "loads" with
// no error while the registry stays empty, or whose names resolve to nothing. Both halves live here:
// the well-formed manifest LOADS (so the gate is not passed by a Load that refuses everything — the
// companion to the refusals in 1b/1c/1d), and every loaded name runs its own handler.
func TestGL41a_LoadPopulatesRegistryInvokable(t *testing.T) {
	r := agent.NewToolRegistry()
	m := plugin.NewManifest("recon", []router.Capability{router.Reason}, []plugin.DataScope{plugin.CorpusRead})
	m.AddTool(mustTool(t, "alpha", "a real tool"))
	m.AddTool(mustTool(t, "bravo", "another real tool"))

	g, err := plugin.Load(m, r)
	if err != nil {
		t.Fatalf("G-L4.1a FAILED: Load of a well-formed manifest returned an error: %v — a manifest with "+
			"real capabilities, scopes and handler-bound tools must load.", err)
	}
	if g == nil {
		t.Fatal("G-L4.1a FAILED: Load succeeded but returned a nil Grant — L4.2's permission side (the " +
			"Grant) is the other half of a successful Load.")
	}

	got := r.Names()
	sort.Strings(got)
	want := []string{"alpha", "bravo"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("G-L4.1a FAILED: after Load the registry Names()=%v, want %v. The registry must be "+
			"populated FROM the manifest and Names() must derive from the ONE handler map (L3.2) — not "+
			"from the manifest text, and not a superset/subset.", got, want)
	}

	// Every advertised name must resolve to the handler the pack actually shipped — not a stub, not
	// the wrong handler, not a silent no-op (docs/04 #3).
	for _, n := range want {
		out, err := r.Invoke(context.Background(), n, []byte("ping"))
		if err != nil {
			t.Fatalf("G-L4.1a FAILED: %q was loaded from the manifest but cannot be invoked: %v — a "+
				"phantom (a name pointing at nothing).", n, err)
		}
		if string(out) != "ping" {
			t.Fatalf("G-L4.1a FAILED: %q ran but returned %q, not its handler's echo — the manifest bound "+
				"the name to the wrong handler or a stub.", n, out)
		}
	}
}

// G-L4.1c — an EMPTY pack (zero tools) is REFUSED at Load, and the registry is left untouched.
//
// An all-declaration, no-tool pack is a capability surface with nothing behind it — the verify/load
// of an empty set that v1 let pass (docs/04 #6, the empty-manifest-returns-true class, one layer up
// from L1.1's G11b). The positive half (a non-empty pack loads) is G-L4.1a.
func TestGL41c_EmptyPackRefused(t *testing.T) {
	r := agent.NewToolRegistry()
	m := plugin.NewManifest("hollow", []router.Capability{router.Reason}, []plugin.DataScope{plugin.CorpusRead})
	// deliberately no AddTool

	if _, err := plugin.Load(m, r); err == nil {
		t.Fatal("G-L4.1c FAILED: Load of a zero-tool pack SUCCEEDED. A pack that declares capabilities and " +
			"scopes but ships no tool is an empty set reported as loaded — docs/04 #6.")
	}
	if n := r.Names(); len(n) != 0 {
		t.Fatalf("G-L4.1c FAILED: a refused Load still populated the registry: %v — a rejection must leave "+
			"the registry exactly as it was.", n)
	}
}

// G-L4.1d — Load is ATOMIC: a Load that fails partway leaves the registry UNCHANGED.
//
// The manifest's tools are added in order; a duplicate name mid-list (agent.Register refuses
// duplicates) must fail the whole Load, not half-populate and return an error — a partial population
// under a returned error is silent loss (docs/04 #14). validate-then-register, all-or-nothing.
func TestGL41d_LoadIsAtomic(t *testing.T) {
	r := agent.NewToolRegistry()
	// An incumbent already holds the name "alpha".
	if err := r.Register(mustTool(t, "alpha", "incumbent")); err != nil {
		t.Fatalf("setup: Register(alpha): %v", err)
	}

	// The pack adds a NEW tool (bravo) BEFORE the colliding one (alpha). A naive sequential loader
	// registers bravo, then hits the alpha collision and fails — leaking bravo.
	m := plugin.NewManifest("recon", []router.Capability{router.Reason}, nil)
	m.AddTool(mustTool(t, "bravo", "the new tool"))
	m.AddTool(mustTool(t, "alpha", "collides with the incumbent"))

	if _, err := plugin.Load(m, r); err == nil {
		t.Fatal("G-L4.1d FAILED: Load SUCCEEDED despite a tool name colliding with an already-registered " +
			"tool — the manifest boundary must inherit Register's duplicate refusal.")
	}

	after := r.Names()
	for _, n := range after {
		if n == "bravo" {
			t.Fatalf("G-L4.1d FAILED: Load failed on the duplicate but PARTIALLY populated the registry — "+
				"'bravo' leaked in (Names()=%v). A partial population under a returned error is silent loss "+
				"(docs/04 #14); validate the whole manifest, THEN register.", after)
		}
	}
	// Both halves: the incumbent is untouched — the refusal did not also drop what was already there.
	if _, ok := r.Lookup("alpha"); !ok {
		t.Fatal("G-L4.1d FAILED: the failed Load removed the pre-existing 'alpha' — a rollback that " +
			"over-reached into state it did not create.")
	}
}
