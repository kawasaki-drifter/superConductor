//go:build gate

// Gate G0.5 — a capability cannot exist as a name.  docs/02-DELIVERABLES.md D0.5
//
// Written before the implementation, against CONTRACT.md, without reading any code.
// If this file does not compile, the signature drifted and the gate is RED. That IS the
// signature check.
package d0

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"superconductor/core/capability"
)

func ok(_ context.Context, in []byte) ([]byte, error) { return in, nil }

// G0.5a — the compiler is the gate.
//
// docs/04 #3. A previous build's ReconcileToolCatalogue was a STARTUP check; seven phantoms
// shipped and were advertised to the operator anyway. A door you cannot bypass beats a check
// you can forget to call.
func TestG05a_NameOnlyRegistrationDoesNotCompile(t *testing.T) {
	root := repoRoot(t)
	src, err := os.ReadFile(filepath.Join(root, "gates/D0/fixtures/name_only.go.fixture"))
	if err != nil {
		t.Fatalf("fixture missing: %v", err)
	}

	dir := filepath.Join(root, "internal_gate_mustnotcompile")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	if err := os.WriteFile(filepath.Join(dir, "name_only.go"), src, 0o644); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("go", "build", "./internal_gate_mustnotcompile/")
	cmd.Dir = root
	out, err := cmd.CombinedOutput()

	if err == nil {
		t.Fatal("G0.5a FAILED: name-only registration COMPILED.\n" +
			"A capability can be created from a name string with no handler behind it (docs/04 #3).")
	}

	// It must fail for the RIGHT reason. A typo or missing import also fails to build and
	// would make this gate pass VACUOUSLY — the disease this directory exists to prevent.
	msg := string(out)
	if !strings.Contains(msg, "not enough arguments") && !strings.Contains(msg, "too few arguments") {
		t.Fatalf("G0.5a INCONCLUSIVE — the fixture failed to build, but NOT because the handler "+
			"argument is missing. This gate must never pass on a typo.\ngo build said:\n%s", msg)
	}
}

// G0.5b — nil refused at CONSTRUCTION.
//
// Go cannot make a nil func a compile error. This is the honest limit of "unconstructable":
// the door is narrow, not absent. The constructor is the only door and it must check.
func TestG05b_NilHandlerRefusedAtConstruction(t *testing.T) {
	if _, err := capability.New("x", nil); err == nil {
		t.Fatal("G0.5b FAILED: New accepted a nil handler. The constructor is the only door — " +
			"if it does not check, there is no check.")
	}
}

// G0.5c — the zero value must be unregisterable, or G0.5a is decorative.
func TestG05c_ZeroValueCannotRegister(t *testing.T) {
	r := newRegistry(t)
	if err := r.Register(capability.Capability{}); err == nil {
		t.Fatal("G0.5c FAILED: the zero-value Capability registered. Unexported fields are supposed " +
			"to make New the only door; a registerable zero value is a second entrance.")
	}
	if n := r.Names(); len(n) != 0 {
		t.Fatalf("G0.5c FAILED: a refused registration still appeared in Names(): %v", n)
	}
}

// G0.5d — Names() derives from the map, never a second list.
//
// A previous build's second list carried seven names with no handlers: query_corpus,
// list_tracks, bearing_range, get_correlations, run_analysis, snapshot_to_library,
// run_repair_playbook.
func TestG05d_NamesDeriveFromTheMap(t *testing.T) {
	r := newRegistry(t)
	for _, n := range []string{"alpha", "bravo"} {
		mustRegister(t, r, n, ok)
	}

	names := r.Names()
	if len(names) != 2 {
		t.Fatalf("G0.5d FAILED: registered 2, Names() returned %d (%v). Names() must derive from the "+
			"registration map — any divergence is a second catalogue, and a second catalogue drifts.",
			len(names), names)
	}

	// An advertised name that cannot be invoked IS a phantom. That is the definition.
	for _, n := range names {
		if _, err := r.Invoke(context.Background(), n, []byte("ping")); err != nil {
			t.Fatalf("G0.5d FAILED: %q is advertised by Names() but could not be invoked: %v", n, err)
		}
	}
}
