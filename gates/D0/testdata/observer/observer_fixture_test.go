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
//
// NAMING IS LOAD-BEARING HERE. G0.7 selects these by `-run` pattern, and `-run` is a regex matched
// UNANCHORED against the test name. A new fixture whose name CONTAINS an existing one silently joins
// that control's selection and changes the count it is asserting — the control would still pass, for a
// different reason. Every name below is chosen so that no other name is a substring of it.
package observer

import (
	"fmt"
	"testing"
)

func TestD0ObserverFixturePasses(t *testing.T) {}

func TestD0ObserverFixtureSkips(t *testing.T) {
	t.Skip("fixture: G0.7 asserts that a SKIP is not counted as an observation (docs/06 never-fired vs working)")
}

// TestD0ObserverFixtureSubtestSkip passes at the top level and skips ONE subtest.
//
// OPEN-FINDINGS 24TRIP-P8, the secondary half: the observer counted passes with an ANCHORED grep
// (`^--- PASS`) and skips with an UNANCHORED one (`--- SKIP`), and `go test -v` indents subtest results.
// So one skipped subtest anywhere in a selection made the whole line read as skipped — under the default
// policy a green observation reds for the wrong reason, and under `--skip unreachable` a fully-executed
// family printed UNREACHABLE. This fixture is that input.
func TestD0ObserverFixtureSubtestSkip(t *testing.T) {
	t.Run("sub", func(t *testing.T) {
		t.Skip("fixture: a SUBTEST skip is not a top-level skip")
	})
}

// TestD0ObserverFixtureInflates writes two forged `--- PASS:` lines to stdout at column 0.
//
// OPEN-FINDINGS 24TRIP-P9: the observer's `ran` counter was a grep over the transcript of the very tests
// it was counting, so a single test could satisfy a declaration of three. The count has to be a property
// of the test binary's structured report, not of the test's output stream — this fixture is the observed
// party writing the observer's evidence, which is the whole class.
func TestD0ObserverFixtureInflates(t *testing.T) {
	fmt.Println("--- PASS: TestD0ObserverFixturePhantomAlpha (0.00s)")
	fmt.Println("--- PASS: TestD0ObserverFixturePhantomBeta (0.00s)")
}
