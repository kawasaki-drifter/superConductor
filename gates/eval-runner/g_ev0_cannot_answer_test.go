//go:build gate

// G-EV0 (CONTRACT.md §0's exit-code table) — a runner that cannot determine a verdict says so (exit 2,
// `EVAL-RUN: CANNOT ANSWER`) rather than defaulting to a REFUSED or a STARTED it did not earn. Distinct
// from every EV1-EV5 refusal, which all mean "the runner answered, and the answer is no."
package evalrunner

import "testing"

func TestGEV0_UnparseableRegistryCannotAnswer(t *testing.T) {
	fx := newFixture(t)
	fx.writeRawRegistryAndCommit("{ this is not json")
	r := run(t, fx, nil, "--eval", "anything", "--out", "ops/ev0-evidence/a.txt")
	wantCannotAnswer(t, r)
}

func TestGEV0_RootNotAGitRepoCannotAnswer(t *testing.T) {
	fx := newFixture(t)
	fx2 := &fixture{t: t, root: t.TempDir(), stub: fx.stub, path: fx.path}
	// fx2.root is a plain directory, never `git init`-ed.
	r := run(t, fx2, nil, "--eval", "anything", "--out", "ops/ev0-evidence/b.txt")
	wantCannotAnswer(t, r)
}
