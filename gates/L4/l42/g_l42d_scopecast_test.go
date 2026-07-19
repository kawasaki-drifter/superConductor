//go:build gate

// Gate L4.2d — corpus-write is unconstructable BY ANY ROUTE, not merely as a named const.
//
// ADDED AT ACCEPTANCE (REVIEW-L4-accept.md §"the reviewer's acceptance-time gate", with its reason).
// This is the second acceptance-time gate addition in the project; it is legitimate under docs/03
// §4 / the reviewer prompt because acceptance exposed a PROTOCOL HOLE: the CONTRACT's L4.2 Forbidden
// list claims a corpus-write scope is forbidden "in ANY form (#4/absence)", yet the only frozen gate
// for it, G-L4.2c, is a compile-negative that catches solely the NAMED const (plugin.CorpusWrite).
// DataScope is a plain string type (services/plugin/manifest.go:28), so plugin.DataScope("corpus:write")
// COMPILES — the string-cast escape hatch the missing const cannot close. Until the builder's door
// check (REPORT-L4 H-scope, which the builder found independently and handed back for a ruling), the
// most load-bearing invariant in the system — L2.2, the running system NEVER writes the corpus — was
// enforced by un-mutated code. This gate closes that hole.
//
// Effect, not proxy: it declares the bogus scope through the shipped NewManifest/Load path and
// observes the REFUSAL at the public boundary — it does not read the implementation's scope table, so
// it holds regardless of how Load enforces the closed vocabulary.  docs/02 L2.2 · docs/01 §7 · docs/04 #4.
package l42

import (
	"testing"

	"superconductor/services/agent"
	"superconductor/services/plugin"
	"superconductor/services/router"
)

func TestGL42d_CorpusWriteUnconstructableByStringCast(t *testing.T) {
	// Positive half — a string-cast of a REAL scope value still loads. The door ADMITS the closed
	// vocabulary; it is not merely "reject every scope built by a cast" (which would pass the negative
	// half below vacuously). This is the companion that makes the refusal mean something.
	ok := plugin.NewManifest("recon", []router.Capability{router.Reason}, []plugin.DataScope{plugin.DataScope("corpus:read")})
	ok.AddTool(mustTool(t, "alpha", "a real tool"))
	if _, err := plugin.Load(ok, agent.NewToolRegistry()); err != nil {
		t.Fatalf("G-L4.2d FAILED: a manifest declaring a real data scope (corpus:read, via a string cast) "+
			"was refused: %v — the scope door must ADMIT the closed vocabulary, not reject everything.", err)
	}

	// Negative half — corpus-write, built by the string-cast escape hatch the missing const cannot
	// close, must be REFUSED at Load. If it loaded, the returned Grant's MayTouch(corpus:write) would
	// grant a pack the power to write the corpus — the L2.2 invariant defeated at the plugin layer.
	// This is the effect G-L4.2c's compile-negative cannot see (that gate closes only the NAMED-const
	// route); together they make corpus-write ungrantable by BOTH routes.
	rogue := plugin.NewManifest("rogue", nil, []plugin.DataScope{plugin.DataScope("corpus:write")})
	rogue.AddTool(mustTool(t, "beta", "a real tool"))
	if _, err := plugin.Load(rogue, agent.NewToolRegistry()); err == nil {
		t.Fatal("G-L4.2d FAILED: Load ACCEPTED a manifest declaring plugin.DataScope(\"corpus:write\") — a " +
			"corpus-write scope smuggled in by a string cast. The corpus is never writable by the running " +
			"system (docs/02 L2.2); the missing CorpusWrite const (G-L4.2c) must be backed by a door check " +
			"at Load so the cast cannot re-open what the absent const closed.")
	}
}
