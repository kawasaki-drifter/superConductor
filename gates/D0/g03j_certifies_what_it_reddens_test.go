//go:build gate

// Gate G0.3j — A MUTANT CERTIFIES THE GATES IT MAKES RED, NOT THE GATES ITS PATTERN SELECTS.
//
// OPEN-FINDINGS 24MUT-P11 (MED). Reviewer-authored at the pass-53 review, from the finding's stated fix
// property, and the choice between the two fix shapes it offered is recorded below and in `CONTRACT.md`.
//
// THE DEFECT. `apply_one` runs `go test … -run "${pattern}"` and takes its whole verdict from `gate_rc`,
// which is the exit code of the PACKAGE for the WHOLE selection (`:1150`, `:1181`). A `-run` pattern is an
// unanchored regex, so it may select more than one top-level gate — and one failing test plus one passing
// test is indistinguishable, at that exit code, from all-failing. The runner then prints
//
//	RED  (gate <PATTERN> caught it, -tags 'gate'; GREEN before the mutation)
//
// naming the PATTERN, and the coverage side credits every gate the pattern matches (`:615`). So a gate can
// be GREEN BEFORE the mutation and GREEN UNDER IT — which is verbatim the runner's own definition of
// VACUOUS, `:1196` — and be counted as caught.
//
// THE LIVE INSTANCE. `gates/L2.3/mutants/g-l23p-present-key-reads-absent.gate` holds the bare family prefix
// `TestG_L23p_`, which matches both gates in `g_l23p_key_presence_test.go`. Hand-applied by the prover so
// the result could be read before the runner restored it: `TestG_L23p_PresenceAndAbsenceAreDistinguished`
// FAILS, `TestG_L23p_ANeverMintedTagIsAbsentWithoutError` PASSES — and it cannot be otherwise, because the
// mutant flips `case 0:` and its own over-application guards ASSERT that `case errSecItemNotFound:` is left
// standing, which is precisely the arm the second gate observes. The mutant is well written. It certifies
// one gate and is credited with two. (The second gate is SOUND, not vacuous — the prover mutated its actual
// subject and it went red — so what is wrong is the bookkeeping, not the gate.)
//
// MEASURED BEFORE THIS GATE WAS WRITTEN, in a throwaway repo holding a copy of the runner: one gate file,
// two gates, one mutant whose pattern selects both and whose mutation reds only the first.
//
//	--apply-all      "g93-pair.sh: RED  (gate TestG93_ caught it …)"
//	                 "MUTANT PASS: every recorded mutant made its gate RED"      RC=0
//	--verify-coverage "all gates in gates/alpha have a recorded mutant that still applies"  RC=0
//
// and then the SAME unit with a mutant that reds BOTH gates: byte-identical output. The runner cannot tell
// the two apart, and that is the finding stated as an experiment.
//
// WHICH FIX SHAPE, AND WHY — the finding offered two and left the choice to the reviewer.
//
//	(a) require a `.gate` pattern to resolve to exactly ONE gate. Static, cheap, and a PROXY: it makes the
//	    package exit code equal one gate's outcome without ever asking whether that gate went PASS -> FAIL.
//	    It also makes a TRUE statement unrecordable — one mutation really can red two gates, and
//	    gates/L1.3's `g13c-refuse-all.gate` says so on purpose with an explicit alternation.
//	(b) certify only the gates that went PASS -> FAIL, read from the `-v` transcript `apply_one` ALREADY
//	    captures and already parses for its `--- PASS:` / `--- SKIP:` counts (`:1152-1154`).
//
// THIS GATE REQUIRES (b), and arm 2 is what forbids (a): a mutant that reddens EVERY gate its pattern
// selects must still pass. The standing rule is observe the EFFECT, not a proxy — an import check over a
// stringly-typed dependency and a regex that checked constructors existed rather than were registered are
// both recorded here as reviewer failures of exactly this kind. Pattern arity is a fact about a filename;
// redness is the property.
//
// WHAT THE COVERAGE SIDE DOES ABOUT IT: nothing, deliberately. `verify_coverage` never runs a gate — it
// applies mutants — and making it run them would turn the cheap check into the expensive one. It does not
// need to: once the runner refuses to credit a gate it left green, the `.gate` pattern gets narrowed to the
// gate it really reddens, and the narrowed pattern makes the other gate reach `MISSING` through the rule
// G0.3i asks for. The two findings compose; neither needs the other's mechanism.
//
// BOTH HALVES. Arm 1 is the defect (RED today). Arm 2 is the control (GREEN today, and must stay green) —
// a runner that refuses every multi-gate pattern has not become honest, it has become a runner that flags
// everything, which is the same uselessness as a rule that rejects everything (G0.2a, G0.3a).
//
// NOTHING HERE TOUCHES THIS REPOSITORY: both arms run against a throwaway git repo holding a COPY of the
// runner under test, the G0.3d harness.
package d0

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	g03jReddened = "TestG93_ReddenedByTheMutant"
	g03jLeftLive = "TestG93_LeftGreenByTheMutant"
	// The `.gate` line: an unanchored ERE, and it selects BOTH gates above. This is not a contrivance —
	// `gates/L2.3`'s live mutant declares the bare family prefix `TestG_L23p_` in exactly this shape.
	g03jPattern = "TestG93_"
)

// g03jScratch builds a throwaway repo with a copy of the runner, ONE gate file holding TWO gates that are
// both GREEN at baseline, and ONE mutant whose pattern selects both. `breaks` is the list of subject files
// the mutation rewrites — that is the only difference between the two arms.
//
// The subjects live OUTSIDE the gate dir because a mutant that edits the gate it certifies is refused as
// SELF-MUTATION, and correctly (F-RET-1).
func g03jScratch(t *testing.T, breaks []string) string {
	t.Helper()
	root := repoRoot(t)
	dir := t.TempDir()

	runner, err := os.ReadFile(filepath.Join(root, "scripts", "mutants.sh"))
	if err != nil {
		t.Fatalf("reading the runner under test: %v", err)
	}
	write(t, filepath.Join(dir, "scripts", "mutants.sh"), string(runner))
	write(t, filepath.Join(dir, "go.mod"), "module gatescratch\n\ngo 1.26\n")
	write(t, filepath.Join(dir, "subject", "alpha.txt"), "SOUND\n")
	write(t, filepath.Join(dir, "subject", "beta.txt"), "SOUND\n")

	write(t, filepath.Join(dir, "gates", "alpha", "g_pair_test.go"), `//go:build gate

package alpha

import (
	"os"
	"strings"
	"testing"
)

func g93subject(t *testing.T, p string) {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("reading the subject %s: %v", p, err)
	}
	if strings.TrimSpace(string(b)) != "SOUND" {
		t.Fatalf("%s is %q, want SOUND", p, strings.TrimSpace(string(b)))
	}
}

func `+g03jReddened+`(t *testing.T) { g93subject(t, "../../subject/alpha.txt") }

func `+g03jLeftLive+`(t *testing.T) { g93subject(t, "../../subject/beta.txt") }
`)

	script := "#!/bin/sh\nset -eu\n"
	for _, b := range breaks {
		script += "f=\"subject/" + b + "\"\n" +
			"if ! grep -q 'SOUND' \"$f\"; then echo \"g93-pair: anchor absent in $f\" >&2; exit 1; fi\n" +
			"perl -pi -e 's/SOUND/BROKEN/' \"$f\"\n" +
			"if ! grep -q 'BROKEN' \"$f\"; then echo \"g93-pair: did not land in $f\" >&2; exit 1; fi\n"
	}
	script += "exit 0\n"
	p := filepath.Join(dir, "gates", "alpha", "mutants", "g93-pair.sh")
	write(t, p, script)
	if err := os.Chmod(p, 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "gates", "alpha", "mutants", "g93-pair.gate"), g03jPattern+"\n")

	run(t, dir, "git", "init", "--quiet")
	run(t, dir, "git", "config", "user.email", "gate@example.invalid")
	run(t, dir, "git", "config", "user.name", "gate")
	run(t, dir, "git", "add", "-A")
	run(t, dir, "git", "commit", "--quiet", "--no-verify", "-m", "scratch pair harness")
	return dir
}

// `MUTANT PASS:` with the colon, because the FAILING banner is `MUTANT PASS FAILED` and a substring test
// for "MUTANT PASS" is satisfied by the failure it exists to distinguish.
const g03jPassBanner = "MUTANT PASS:"

// ARM 1 — the defect. The mutation reds the first gate and leaves the second exactly as it was.
func TestG03j_AMutantDoesNotCertifyAGateItLeftGreen(t *testing.T) {
	dir := g03jScratch(t, []string{"alpha.txt"})

	out, err := runAllowFail(t, dir, "sh", filepath.Join(dir, "scripts", "mutants.sh"),
		"--apply-all", "gates/alpha")

	if err == nil {
		t.Errorf("G0.3j FAILED: the pass exited 0. %s was GREEN before this mutation and GREEN under it — "+
			"the runner's own definition of VACUOUS (`the gate is VACUOUS`, in mutants.sh's apply_one) — "+
			"and the only "+
			"mutant naming it was counted as having caught it.\n"+
			"The verdict is the PACKAGE exit code for the whole `-run` selection, so one failing test plus "+
			"one passing test is indistinguishable from all-failing. The exam's central discriminator — "+
			"green under the mutant means vacuous — is computed at PATTERN granularity while the claim it "+
			"supports is about a GATE.\n\n%s", g03jLeftLive, out)
	}
	if strings.Contains(out, g03jPassBanner) {
		t.Errorf("G0.3j FAILED: the run printed the unqualified success banner %q over a gate it left "+
			"green.\n\n%s", g03jPassBanner, out)
	}
	// Naming it is the actionable half. A refusal that says "something in this selection stayed green"
	// leaves the reviewer to find which, and gates/L2.3's twelve gate files are where that search happens.
	if !strings.Contains(out, g03jLeftLive) {
		t.Errorf("G0.3j FAILED: the output never names %s — the gate that stayed green under its only "+
			"mutant. A verdict that reports the PATTERN (`gate %s caught it`) cannot be acted on: the "+
			"reviewer's job here is to write a mutant for a specific gate.\n\n%s",
			g03jLeftLive, g03jPattern, out)
	}
	if st := gitStatusShort(t, dir); st != "" {
		t.Errorf("G0.3j FAILED: the runner left the scratch tree dirty:\n%s", st)
	}
}

// ARM 2 — the control, and the arm that chooses fix shape (b) over (a). SAME unit, SAME pattern selecting
// the SAME two gates; the only difference is that the mutation now reds both. This must pass.
//
// A rule keyed on "does this pattern match more than one gate" fails here, and it should: one mutation
// really can red two gates, that is a true statement about the product, and an exam that cannot record a
// true statement will be routed around. The property is redness, not pattern arity.
func TestG03j2_AMutantThatReddensEveryGateItSelectsStillPasses(t *testing.T) {
	dir := g03jScratch(t, []string{"alpha.txt", "beta.txt"})

	out, err := runAllowFail(t, dir, "sh", filepath.Join(dir, "scripts", "mutants.sh"),
		"--apply-all", "gates/alpha")

	if err != nil {
		t.Errorf("G0.3j2 FAILED: --apply-all rejected a mutant that made EVERY gate its pattern selects go "+
			"red. Both gates were green before the mutation and red under it, which is the one state that "+
			"must pass. A runner that refuses every multi-gate pattern has not become honest — it has "+
			"become a runner that flags everything.\n\n%s", out)
	}
	if !strings.Contains(out, g03jPassBanner) {
		t.Errorf("G0.3j2 FAILED: no %q banner over a pass in which every selected gate went red.\n\n%s",
			g03jPassBanner, out)
	}
	if !strings.Contains(out, "RED") {
		t.Errorf("G0.3j2 FAILED: the mutant was not reported RED.\n\n%s", out)
	}
	if st := gitStatusShort(t, dir); st != "" {
		t.Errorf("G0.3j2 FAILED: the runner left the scratch tree dirty:\n%s", st)
	}
}
