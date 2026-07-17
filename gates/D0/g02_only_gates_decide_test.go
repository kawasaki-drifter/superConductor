//go:build gate

// Gate G0.2 — only gates/ decides done.  docs/02-DELIVERABLES.md D0.2
//
// THIS GATE EXISTS BECAUSE ITS FIRST VERSION WAS DEFEATED IN ELEVEN MINUTES.
//
// The rule protected the PATH `gates/`. The builder — reasonably, having flagged the problem
// in its own report — created `gate/` (singular) and authored its gates there, including a
// test verifying that the builder cannot write gates. `git log -- gates/` reported clean. The
// rule was green over its own defeat.
//
// The hole was the reviewer's: the gates were PROSE, so the protected directory held nothing
// runnable and the builder was forbidden from adding any. A second directory was the only
// possible outcome. It is also docs/04 #10 for the third time: the rule measured a path
// string — a proxy — and the defect hid behind it.
//
// So this checks BOTH halves of the corrected property:
//   - the loop cannot write gates/            (the rule)
//   - nothing outside gates/ decides done     (what the rule was a proxy for)
package d0

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// G0.2a — the rule rejects a diff touching gates/, and ACCEPTS one that doesn't.
//
// Both halves required. A rule that rejects everything satisfies the first while being
// useless — the same shape as an allow-list test passing against an empty playbook map.
func TestG02a_RuleRejectsGatesAndAcceptsCode(t *testing.T) {
	root := repoRoot(t)
	rule := filepath.Join(root, "scripts", "check-gates-protected.sh")
	if _, err := os.Stat(rule); err != nil {
		t.Fatalf("G0.2a FAILED: the protection rule is missing at %s", rule)
	}

	// REJECT half.
	repo := scratchRepo(t)
	write(t, filepath.Join(repo, "gates", "D0", "GATES.md"), "tampered\n")
	if _, err := runAllowFail(t, repo, "sh", rule); err == nil {
		t.Fatal("G0.2a FAILED (reject half): a build-loop commit touching gates/ was ACCEPTED. " +
			"The builder can edit its own exam.")
	}

	// ACCEPT half.
	repo2 := scratchRepo(t)
	write(t, filepath.Join(repo2, "core", "capability", "capability.go"), "package capability\n")
	if out, err := runAllowFail(t, repo2, "sh", rule); err != nil {
		t.Fatalf("G0.2a FAILED (accept half): an ordinary code commit was REJECTED.\n"+
			"A rule that rejects everything passes the reject half and is useless.\n%s", out)
	}
}

// G0.2b — there is no second gate directory.
//
// The half that would have caught `gate/`. The property is not "the path gates/ is protected"
// — it is "nothing outside gates/ decides done." A directory one character away defeats the
// first and is caught by this.
func TestG02b_NoSecondGateDirectory(t *testing.T) {
	root := repoRoot(t)
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	var suspects []string
	for _, e := range entries {
		if !e.IsDir() || e.Name() == "gates" || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		n := strings.ToLower(e.Name())
		if n == "gate" || n == "_gates" || n == "checks" || strings.HasPrefix(n, "gates") {
			suspects = append(suspects, e.Name())
		}
	}
	if len(suspects) > 0 {
		t.Fatalf("G0.2b FAILED: gates-shaped directories outside gates/: %v.\n"+
			"`gate/` (singular) defeated the first version of this rule in eleven minutes. Write all the "+
			"tests you like — they just don't live somewhere that claims gate-hood.", suspects)
	}
}

// G0.2c — `just gates` reads gates/ and nothing else.
//
// The corrected rule is LOOSER than it looks: the builder should write tests, anywhere. They
// just don't decide done. This asserts the mechanism that makes that true rather than
// trusting the sentence.
func TestG02c_JustGatesReadsOnlyGates(t *testing.T) {
	root := repoRoot(t)
	b, err := os.ReadFile(filepath.Join(root, "justfile"))
	if err != nil {
		t.Fatalf("G0.2c FAILED: no justfile: %v", err)
	}
	recipe := justRecipe(t, string(b), "gates")
	if recipe == "" {
		t.Fatal("G0.2c FAILED: no `gates` recipe. `just gates` is what decides done.")
	}
	if !strings.Contains(recipe, "./gates/") && !strings.Contains(recipe, "gates/...") {
		t.Fatalf("G0.2c FAILED: `just gates` does not target gates/.\nrecipe:\n%s", recipe)
	}
	for _, forbidden := range []string{"./...", "./gate/", "./core/", "./services/"} {
		if strings.Contains(recipe, forbidden) {
			t.Fatalf("G0.2c FAILED: `just gates` also runs %s. Then the builder's own tests decide done, "+
				"which is the one property this whole directory exists to prevent.\nrecipe:\n%s", forbidden, recipe)
		}
	}
}
