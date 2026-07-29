//go:build gate

// Fixture package for G0.7's negative controls — NOT a gate.
//
// It lives under `testdata/` deliberately: the go tool excludes that directory from `./...` patterns,
// so `just gates` never runs it and `just mutants`' coverage walk never sees it. G0.7 runs it by
// explicit path, which still works.
//
// Why a fixture at all: G0.7 has to prove that the tripwire OBSERVER can tell "ran and passed" from
// "matched nothing" from "skipped". Proving the skip branch needs a test that skips, and there is no
// honest one in the tree — every real gate that skips does so for a host reason (no hdiutil, no Secure
// Enclave) which cannot be summoned on demand. Asserting the branch by reading it is what `docs/04` #10
// is about, so the branch gets a real input instead.
package observer

import "testing"

func TestD0ObserverFixturePasses(t *testing.T) {}

func TestD0ObserverFixtureSkips(t *testing.T) {
	t.Skip("fixture: G0.7 asserts that a SKIP is not counted as an observation (docs/06 never-fired vs working)")
}
