//go:build gate

// Gate L4.2 — capability-scoped permissions: a pack may exercise only what its manifest declared,
// and the Grant fails CLOSED.  docs/02-DELIVERABLES.md §D-L4.2 · docs/04 #13 (fail-open), #8 (a
// predicate that cannot say "no"), #4 (corpus is never writable by the running system).
//
// Written before the implementation, against ../CONTRACT.md, without reading any L4 code.
//
// SCOPE (recorded in CONTRACT §Holes, H2/#3): these gates observe the DECISION — the Grant is closed
// and discriminating. Actually BLOCKING a pack tool's out-of-scope call to the L1 router at execution
// is LIVE (a real router wired into the tool-execution path, which docs/ does not yet specify) and is
// deferred to that wiring — the same Logic-only / LIVE split L3 took. A green here is "the permission
// decision fails closed", NOT "L4.2 is enforced end-to-end".
package l42

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"superconductor/services/agent"
	"superconductor/services/plugin"
	"superconductor/services/router"
)

// Compile-level proof of the POSITIVE half of G-L4.2c: the three real data scopes exist. If any is
// missing the gate package fails to compile — RED — which is correct until the builder builds them.
var _ = []plugin.DataScope{plugin.CorpusRead, plugin.RecordRead, plugin.RecordAppend}

// G-L4.2a — the Grant FAILS CLOSED: declared → allowed, everything else → denied.
//
// Both halves, and both are load-bearing: a Grant that denies a DECLARED capability is uselessly
// closed (it fails the positive), and a Grant that allows an UNDECLARED one is fail-open (docs/04
// #13 — v1's available==nil / -caller-pubkey-file="" both fell open). The empty-declaration pack
// (a tool, but no caps and no scopes) must grant NOTHING — a predicate that cannot say "no" is not a
// predicate (docs/04 #8).
func TestGL42a_GrantFailsClosed(t *testing.T) {
	// A pack scoped to exactly {reason} + {corpus:read}.
	m := plugin.NewManifest("recon", []router.Capability{router.Reason}, []plugin.DataScope{plugin.CorpusRead})
	m.AddTool(mustTool(t, "alpha", "a real tool"))
	g, err := plugin.Load(m, agent.NewToolRegistry())
	if err != nil {
		t.Fatalf("setup: Load(recon): %v", err)
	}

	// Positive half — the grant honours what was declared (it is not merely deny-everything).
	if !g.Allows(router.Reason) {
		t.Fatal("G-L4.2a FAILED: Grant DENIES a declared capability (reason) — a grant that denies its " +
			"own declaration is closed but useless; the deny checks below would then prove nothing.")
	}
	if !g.MayTouch(plugin.CorpusRead) {
		t.Fatal("G-L4.2a FAILED: Grant DENIES a declared scope (corpus:read).")
	}

	// Negative half — an UNDECLARED but otherwise-valid capability/scope is denied (least privilege).
	if g.Allows(router.Code) {
		t.Fatal("G-L4.2a FAILED: Grant ALLOWS an undeclared capability (code). Least privilege: a valid " +
			"vocabulary capability the manifest did not declare must be DENIED (docs/04 #13, fail-open).")
	}
	if g.MayTouch(plugin.RecordAppend) {
		t.Fatal("G-L4.2a FAILED: Grant ALLOWS an undeclared scope (record:append).")
	}

	// The empty-declaration pack grants nothing at all (docs/04 #8 — cannot say no). It still has a
	// tool, so Load does not refuse it on the L4.1c empty-pack rule.
	bare := plugin.NewManifest("bare", nil, nil)
	bare.AddTool(mustTool(t, "solo", "a real tool"))
	bg, err := plugin.Load(bare, agent.NewToolRegistry())
	if err != nil {
		t.Fatalf("setup: Load(bare): %v", err)
	}
	if bg.Allows(router.Reason) {
		t.Fatal("G-L4.2a FAILED: an empty-declaration Grant ALLOWS a capability — a grant that cannot " +
			"say no is not a permission (docs/04 #8).")
	}
	if bg.MayTouch(plugin.CorpusRead) {
		t.Fatal("G-L4.2a FAILED: an empty-declaration Grant ALLOWS a data scope.")
	}
}

// G-L4.2b — a capability OUTSIDE router's closed vocabulary is refused at Load; the six real ones load.
//
// router.Capability is a string type, so router.Capability("teleport") compiles — the residual
// stringly-typed hole (docs/04 #7/#10: a tag bound to a value off the real set). Load must reject it.
// Both halves: the six real capabilities load, the off-vocabulary one is refused.
func TestGL42b_OffVocabularyCapabilityRefused(t *testing.T) {
	six := []router.Capability{router.Reason, router.Code, router.Embed, router.Rerank, router.Guard, router.ASR}
	full := plugin.NewManifest("full", six, nil)
	full.AddTool(mustTool(t, "alpha", "a real tool"))
	if _, err := plugin.Load(full, agent.NewToolRegistry()); err != nil {
		t.Fatalf("G-L4.2b FAILED: a manifest declaring the six real capabilities was refused: %v — the "+
			"vocabulary check must ADMIT the closed set, not reject everything.", err)
	}

	rogue := plugin.NewManifest("rogue", []router.Capability{router.Capability("teleport")}, nil)
	rogue.AddTool(mustTool(t, "beta", "a real tool"))
	if _, err := plugin.Load(rogue, agent.NewToolRegistry()); err == nil {
		t.Fatal("G-L4.2b FAILED: Load ACCEPTED a capability outside router's closed vocabulary " +
			"('teleport'). A capability bound to a value off the real set is exactly the stringly-typed " +
			"coupling that went green over a regression in v1 (docs/04 #7/#10; docs/01 §4 [MEASURED]).")
	}
}

// G-L4.2c — CorpusWrite is UNCONSTRUCTABLE: there is no such DataScope, so a fixture referencing it
// does not COMPILE.
//
// docs/01 §7 · docs/02 L2.2: the corpus is read-mostly and the running system NEVER writes it. A
// scope that could be granted corpus-write is the L2.2 invariant defeated at the plugin layer, so the
// scope must not EXIST to be granted (docs/04 shape — absence is the only honest representation of
// absence; #4). The positive half (the three real scopes exist) is the package-level var above.
func TestGL42c_CorpusWriteUnconstructable(t *testing.T) {
	root := repoRoot(t)
	src, err := os.ReadFile(filepath.Join(root, "gates/L4/l42/fixtures/corpus_write.go.fixture"))
	if err != nil {
		t.Fatalf("fixture missing: %v", err)
	}

	dir := filepath.Join(root, "internal_l42_mustnotcompile")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	if err := os.WriteFile(filepath.Join(dir, "corpus_write.go"), src, 0o644); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("go", "build", "./internal_l42_mustnotcompile/")
	cmd.Dir = root
	out, err := cmd.CombinedOutput()

	if err == nil {
		t.Fatal("G-L4.2c FAILED: a fixture referencing plugin.CorpusWrite COMPILED — the corpus-write " +
			"data scope EXISTS and can be granted to a pack. The corpus is never writable by the running " +
			"system (docs/02 L2.2); the scope must not exist to be granted.")
	}

	// Right reason only: the const is UNDEFINED. Before the builder builds services/plugin the fixture
	// fails because the package is absent — that message names neither CorpusWrite nor "undefined", so
	// the gate reads INCONCLUSIVE = RED until the real (CorpusWrite-free) type exists. Intended.
	msg := string(out)
	if !strings.Contains(msg, "CorpusWrite") {
		t.Fatalf("G-L4.2c INCONCLUSIVE — the fixture failed to build, but NOT because plugin.CorpusWrite "+
			"is undefined. This gate must never pass on a typo or a missing package.\ngo build said:\n%s", msg)
	}
}
