//go:build gate

// Gate G0.3m — THE COVERAGE ROUTE CREDITS THE GATES A MUTANT NAMES, NOT THE GATES ITS PATTERN HAPPENS TO
// SELECT.
//
// OPEN-FINDINGS 24MUT-P12 (MED). Reviewer-authored from the finding's stated fix property. Written before
// any fix exists, and the defect was reproduced in a throwaway repo before this file was written (below).
//
// (`G0.3l` is deliberately unused: `g03l` and `g031` differ by one glyph in most terminal fonts, and these
// ids are load-bearing in `mutants/<id>*` globs, in `-run` patterns and in `sed 's/_.*//'`. `G0.3h` is
// already reserved for `H-r17-1`, so a skipped letter is this family's existing practice.)
//
// THE DEFECT, IN ONE SENTENCE. `24MUT-P11`'s fix landed on `apply_one` — the CERTIFICATION route — where it
// now refuses to credit a gate the mutation left green (`apply_one`'s `NOT CERTIFIED` verdict).
// `verify_coverage` — the COVERAGE route, the one that produces the `MISSING` set — was deliberately left
// alone, on the argument recorded in `G0.3j:53-57` that *"once the runner refuses to credit a gate it left
// green, the `.gate` pattern gets narrowed … the two findings compose"*. That composition's first link is
// **the runner refuses**, and `:690` is still `printf '%s\n' "${t}" | grep -Eq "${p%%/*}"` — an unanchored
// ERE. So the two routes reach OPPOSITE VERDICTS on BYTE-IDENTICAL INPUT, which the prover measured on the
// real `gates/L2.3` instance:
//
//	--apply           NOT CERTIFIED — TestG_L23p_ANeverMintedTagIsAbsentWithoutError … the gate is VACUOUS
//	--verify-coverage nine MISSING, RC=0, and that gate is not among them
//
// AND THE LINK IS A RITUAL, NOT A MECHANISM. `justfile:74-86` (`--verify-coverage`, in the `mutants:`
// target) is the ONLY automated invocation of this runner in the repository; **no `just` target runs
// `--apply-all` at all.** `PROMPT-REVIEW.md` mandates `--apply-all` per unit at acceptance, so for a
// deterministic unit the link closes once, by hand — and `--apply-all` DEFERS livegate mutants
// (`apply_one`'s `kind = livegate` + `mode = ci` branch), so for a livegate unit it never closes at all.
// The one surviving multi-gate
// pattern in the tree is a livegate one.
//
// WHY THIS IS A DEFECT AND NOT AN ACCOUNTING PREFERENCE: the prover's ONE-BYTE CONTROL. On the real
// `gates/L2.3`, with nothing else changed, `.gate` = the exact gate name → **10 MISSING, the second gate
// LISTED**; `.gate` = the bare prefix `TestG_L23p_` → **9 MISSING, not listed**. *Deleting characters from a
// `.gate` file moves a gate out of the `MISSING` set* — no mutant written, nothing certified, and the one
// figure this project's standing instruction says to diff between rounds improves. That is a regression
// channel on the instrument, reachable by an edit that looks like tidying.
//
// WHAT THIS GATE REQUIRES, AND WHAT IT REFUSES TO REQUIRE. The property is *the route that decides coverage
// must reach the verdict the certification route reaches*. It is NOT "a `.gate` pattern must match exactly
// one gate": `G0.3j2` — the control arm of the gate one route over — requires that a mutant reddening EVERY
// gate its pattern selects still PASSES, because one mutation really can red two gates and an exam that
// cannot record a true statement gets routed around. Arm 3 below is that same control on this route, and it
// is what makes the fix a NARROWING rather than a new refusal. The discriminator between the two is already
// in the tree and needs no new syntax: `gates/L1.3/mutants/g13c-refuse-all.gate` NAMES both of its gates in
// an explicit alternation, while `g-l23p-present-key-reads-absent.gate` named one and swept up a second by
// prefix. **The declaration is the evidence** — which is the finding's own "explicit declared opt-out",
// discovered in the tree rather than invented here.
//
// THIS GATE DOES NOT RUN `--apply-all` FIRST, AND THAT IS DELIBERATE. A fix that credits coverage from a
// verdict persisted by an earlier `--apply-all` would satisfy an arm written that way and would not move
// the figure `just mutants` prints, because that target runs `--verify-coverage` and nothing else. The
// finding is about what the automated route reports on its own. So each arm invokes exactly what `just
// mutants` invokes.
//
// WHAT THIS DELIBERATELY DOES NOT ASSERT — and it is the one point where two honest fixes disagree, so
// asserting it would pick a winner by accident. In arm 1 the pattern selects two gates and reddens one; the
// gate it DOES redden is `TestG95_ReddenedByTheMutant`. A fix that refuses to attribute an under-declared
// pattern at all will report BOTH gates MISSING (fail-safe, and the reviewer narrows the pattern); a fix
// that attributes from the transcript will report only the second. Both are honest. The false fix this
// omission might otherwise let through — *flag every gate in the file when one of them is uncovered* — is
// already forbidden one gate over by `G0.3i`, which asserts in both of its defect arms that the gate named
// by an applying mutant must NOT appear in the `MISSING` line.
//
// WHAT THIS DOES NOT ASSERT, PART 2: the exit code. `--verify-coverage` returns 1 for a ROT as well as for
// an uncovered gate, so an rc assertion cannot tell this defect from the sweep failing, and a gate satisfied
// by rc alone is satisfied by a broken harness. The observation is the VERDICT LINE, as in G0.3f, G0.3g and
// G0.3i.
//
// MEASURED BEFORE THIS GATE WAS WRITTEN, in a throwaway repo holding a copy of the runner (the numbers are
// re-stated in `CONTRACT.md` with the commands): the arm-1 unit — two gates, one mutant whose `.gate` holds
// the bare prefix, mutating only the first gate's subject — reports `all gates in gates/alpha have a
// recorded mutant that still applies`, RC=0. The second gate is certified by nothing and the coverage route
// says the unit is complete.
//
// THE ROUTE UNDER TEST is the per-GATE route (a gate file whose name carries no id, `g_pair_test.go` → id
// `g`), which is the route the live `gates/L2.3` instance takes and the route 21 of 33 gate directories
// take. The id route is not a second arm here because `24MUT-P10`'s fix already made it fall through to
// this same loop for everything except a livegate PROSE note, so both routes now decide on the one line
// this gate is about — measured, not assumed: `verify_coverage`'s per-gate loop `continue`s only on
// `ie_rc -eq 5`.
//
// NOTHING HERE TOUCHES THIS REPOSITORY. Every arm builds a throwaway git repo holding a COPY of the runner
// under test (the G0.3d harness), and asserts the scratch tree is clean afterwards.
package d0

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	g03mReddened = "TestG95_ReddenedByTheMutant"
	g03mLeftLive = "TestG95_LeftGreenByTheMutant"
	// The bare family prefix — one alternative, and it selects BOTH gates above. This is not a
	// contrivance: `gates/L2.3/mutants/g-l23p-present-key-reads-absent.gate` held exactly this shape
	// (`TestG_L23p_`) and it is what 24MUT-P12 was measured on.
	g03mPrefix = "TestG95_"
)

// g03mMutant is one recorded mutant of the scratch unit: the subject files its mutation really rewrites
// (which is what decides WHICH gates go red), and the `.gate` line it declares.
type g03mMutant struct {
	name    string
	breaks  []string
	pattern string
}

// g03mScratch builds a throwaway repo: a copy of the runner under test, ONE gate file holding TWO gates
// that are both GREEN at baseline, and the given mutants.
//
// The subjects live OUTSIDE the gate dir because a mutant that edits the gate it certifies is refused as
// SELF-MUTATION, and correctly (F-RET-1). The gate file's name carries no id, so coverage is decided by the
// per-GATE rule — see the header.
func g03mScratch(t *testing.T, muts []g03mMutant) string {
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

	// The subtest is not decoration: 13 `.gate` patterns in this tree are written `Top/subtest`
	// (gates/verbs-substance declares nine), arm 2 declares one, and a fix that compares a pattern to a
	// gate name byte-for-byte would break every one of them.
	write(t, filepath.Join(dir, "gates", "alpha", "g_pair_test.go"), `//go:build gate

package alpha

import (
	"os"
	"strings"
	"testing"
)

func g95subject(t *testing.T, p string) {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("reading the subject %s: %v", p, err)
	}
	if strings.TrimSpace(string(b)) != "SOUND" {
		t.Fatalf("%s is %q, want SOUND", p, strings.TrimSpace(string(b)))
	}
}

func `+g03mReddened+`(t *testing.T) {
	t.Run("whole", func(t *testing.T) { g95subject(t, "../../subject/alpha.txt") })
}

func `+g03mLeftLive+`(t *testing.T) { g95subject(t, "../../subject/beta.txt") }
`)

	for _, m := range muts {
		// Explicit if/then throughout, and it asserts its own landing. `grep && exit 1` under `set -e` is
		// ambiguous across shells (gates/README.md), and a mutant whose guard may not run is a mutant that
		// can report success having done nothing — the class this whole directory is about.
		script := "#!/bin/sh\nset -eu\n"
		for _, b := range m.breaks {
			script += "f=\"subject/" + b + "\"\n" +
				"if [ ! -f \"$f\" ]; then echo \"" + m.name + ": $f is missing\" >&2; exit 1; fi\n" +
				"if ! grep -q 'SOUND' \"$f\"; then echo \"" + m.name + ": anchor absent in $f\" >&2; exit 1; fi\n" +
				"perl -pi -e 's/SOUND/BROKEN/' \"$f\"\n" +
				"if ! grep -q 'BROKEN' \"$f\"; then echo \"" + m.name + ": did not land in $f\" >&2; exit 1; fi\n"
		}
		script += "exit 0\n"
		p := filepath.Join(dir, "gates", "alpha", "mutants", m.name+".sh")
		write(t, p, script)
		if err := os.Chmod(p, 0o755); err != nil {
			t.Fatal(err)
		}
		write(t, filepath.Join(dir, "gates", "alpha", "mutants", m.name+".gate"), m.pattern+"\n")
	}

	run(t, dir, "git", "init", "--quiet")
	run(t, dir, "git", "config", "user.email", "gate@example.invalid")
	run(t, dir, "git", "config", "user.name", "gate")
	run(t, dir, "git", "add", "-A")
	run(t, dir, "git", "commit", "--quiet", "--no-verify", "-m", "scratch coverage-naming harness")
	return dir
}

// g03mCoverage runs EXACTLY what `just mutants` runs, and nothing else. See the header.
func g03mCoverage(t *testing.T, dir string) string {
	t.Helper()
	out, _ := runAllowFail(t, dir, "sh", filepath.Join(dir, "scripts", "mutants.sh"),
		"--verify-coverage", "gates/alpha")
	if st := gitStatusShort(t, dir); st != "" {
		t.Errorf("G0.3m: the coverage sweep left the scratch tree dirty — a mutant it applied was not "+
			"restored:\n%s", st)
	}
	return out
}

func g03mMissingLine(out string) string {
	for _, l := range strings.Split(out, "\n") {
		if strings.HasPrefix(l, "MISSING mutants for:") {
			return l
		}
	}
	return ""
}

// g03mAssertFullyCovered is the shape both control arms need: every gate in the unit is NAMED by a recorded
// mutant that really reddens it, so the unit must read covered and nothing may reach the MISSING line.
func g03mAssertFullyCovered(t *testing.T, arm, out string) {
	t.Helper()
	if m := g03mMissingLine(out); m != "" {
		t.Errorf("G0.3m FAILED (%s): every gate in the unit is named by a recorded mutant that applies and "+
			"that really reddens it, and the run reported one MISSING anyway.\n%s\n\n"+
			"The fix for 24MUT-P12 is a NARROWING of what counts as naming a gate. A narrowing delivered as "+
			"a refusal of every pattern that is not byte-identical to a gate name breaks 18 recorded "+
			"mutants in this tree — 13 written `Top/subtest`, 5 anchored `Test…$` — and a check that "+
			"reports MISSING no matter what has not been made strict, it has been made useless (G0.2a, "+
			"G0.3a, and this reviewer's own recorded error).\n\n%s", arm, m, out)
	}
	if !strings.Contains(out, g03CoveredLn) {
		t.Errorf("G0.3m FAILED (%s): no covered verdict was printed for a fully covered unit.\n\n%s", arm, out)
	}
}

// ARM 1 — THE DEFECT. One mutant, one alternative in its `.gate`, and it selects two gates while reddening
// one. RED today: the coverage route credits both.
func TestG03m_AGateSweptUpByAPrefixIsNotCovered(t *testing.T) {
	dir := g03mScratch(t, []g03mMutant{
		{name: "g95-prefix", breaks: []string{"alpha.txt"}, pattern: g03mPrefix},
	})
	out := g03mCoverage(t, dir)

	if strings.Contains(out, g03CoveredLn) {
		t.Errorf("G0.3m FAILED: the coverage route reported this unit COVERED. Its second gate %s is named "+
			"by no recorded mutant — the only mutant in the unit declares the bare prefix %q, which selects "+
			"%s by accident and mutates a subject that gate does not read — so under the ONLY mutant that "+
			"can be said to name it, that gate is GREEN before the mutation and GREEN under it. That is the "+
			"runner's own definition of VACUOUS (apply_one's GREEN verdict), and `--apply` says so in these "+
			"words: "+
			"`NOT CERTIFIED`. The two routes disagree on byte-identical input.\n\n"+
			"`--verify-coverage` is the route `just mutants` runs, and it is the only automated caller of "+
			"this runner in the repository; the `MISSING` set it prints is the one figure this project's "+
			"standing instruction says to diff between rounds. Deleting characters from a `.gate` file "+
			"currently moves a gate OUT of that set (24MUT-P12, measured one byte at a time on "+
			"gates/L2.3).\n\n%s", g03mLeftLive, g03mPrefix, g03mLeftLive, out)
	}

	missing := g03mMissingLine(out)
	if !strings.Contains(missing, g03mLeftLive) {
		t.Errorf("G0.3m FAILED: %s never reached the MISSING line.\n"+
			"A gate that cannot reach it is a gate nobody is ever asked to write a mutant for — and here it "+
			"is kept out of it by a pattern that is SHORTER than the gate's name, which is why this is a "+
			"regression channel and not an accounting preference.\n\n%s", g03mLeftLive, out)
	}
}

// ARM 2 — THE CONTROL, and the half that stops the fix being delivered as a byte-equality rule. Two mutants,
// each naming ONE gate and each reddening the gate it names — but neither `.gate` line is byte-identical to
// a gate name: one is the `Top/subtest` form (13 of these in the tree) and one is anchored with `$` (5).
// GREEN today, and it must stay green.
func TestG03m2_PerGatePatternsThatAreNotBareNamesStillReadCovered(t *testing.T) {
	dir := g03mScratch(t, []g03mMutant{
		{name: "g95-alpha", breaks: []string{"alpha.txt"}, pattern: g03mReddened + "/whole"},
		{name: "g95-beta", breaks: []string{"beta.txt"}, pattern: g03mLeftLive + "$"},
	})
	g03mAssertFullyCovered(t, "per-gate patterns, not bare names", g03mCoverage(t, dir))
}

// ARM 3 — THE CONTROL THAT CHOOSES THE FIX SHAPE, and it is the same choice `G0.3j2` makes one route over.
// ONE mutant, reddening BOTH gates, whose `.gate` NAMES both in an explicit alternation — verbatim the shape
// of `gates/L1.3/mutants/g13c-refuse-all.gate`, the tree's one genuine multi-gate mutant and the only
// covering evidence its two gates have.
//
// This must read covered. "A `.gate` must select exactly one gate" would fail here, and it should: one
// mutation really can red two gates, that is a true statement about the product, and an exam that cannot
// record a true statement will be routed around — `G0.3j`'s contract row records that reasoning and its
// arm 2 enforces it on the certification route. So the property is *the gates the pattern NAMES*, not the
// number of gates it matches, and the declaration is the evidence.
//
// GREEN today (today everything is covered here, for the wrong reason). Its job is to stay green through
// the fix, which is exactly the job the arm-2 control does in G0.3i and G0.3j.
func TestG03m3_ADeclaredMultiGateMutantCoversEveryGateItNames(t *testing.T) {
	dir := g03mScratch(t, []g03mMutant{
		{name: "g95-both", breaks: []string{"alpha.txt", "beta.txt"},
			pattern: g03mReddened + "|" + g03mLeftLive},
	})
	g03mAssertFullyCovered(t, "declared alternation", g03mCoverage(t, dir))
}
