//go:build gate

// Gate G0.3n — AN EMPTY `.gate` BESIDE A RUNNABLE `.sh` CERTIFIES NOTHING.
//
// PROVENANCE, AND IT IS NOT A FINDING. The builder's `H-r21-1` (`REPORT-r21-runner-builder.md`): while
// building `24MUT-P12`'s fix it closed a second hole nobody had asked it to close — `grep -Eq ""` is true
// of every gate name, so before r21 an empty `.gate` beside a runnable `.sh` was credited to EVERY gate in
// the unit. The pre-pass now refuses a pattern that splits to zero alternatives. The builder recorded it
// rather than letting it ride, said so in one paragraph, and wrote: *"if the reviewer wants it gated, the
// arm is one empty file long."*
//
// WHY IT IS GATED RATHER THAN ACCEPTED ON THE REPORT, and the reason is a MEASUREMENT taken at this
// acceptance rather than an opinion about process. In a throwaway clone at `a8202ccb`, with the
// zero-alternative refusal deleted (`[ "$#" -gt 0 ] || return 1` -> a comment) and nothing else changed:
//
//	baseline           go test -tags gate -count=1 ./gates/D0/   ok  201.100s
//	refusal deleted    go test -tags gate -count=1 ./gates/D0/   ok  209.647s
//
// **The whole D0 exam is green over the deletion.** The property shipped, it is one line long, it is
// deletable by a reader who reasonably asks what a zero-length list is doing in a loop guard, and no gate
// in this repository would say a word. `24MUT-P6` reached a third round for exactly that reason — two
// fixes to this scanner landed ungated — and the builder's own refusal to take ungated work this round
// (`REPORT-r21` §4) is the same argument pointing at the reviewer.
//
// THE CONTAMINATION RISK, STATED PLAINLY, BECAUSE THIS GATE IS AUTHORED AFTER THE CODE IT OBSERVES.
// `docs/03` §3 and `PROMPT-REVIEW.md` §4 both say the gate precedes the implementation and is written by
// a party that has not seen it; this one is not, and pretending otherwise would be worse than the risk.
// Three things bound it, and none of them is willpower:
//
//  1. **The property was stated in PROSE by the builder before the reviewer read the implementation** —
//     `H-r21-1` names the defect ("an empty `.gate` … certifies the WHOLE UNIT"), the direction of the
//     fix, and the fact that nothing in the tree is in that state. This gate asserts that sentence.
//  2. **The oracle is the printed verdict, not the code.** No arm mentions `alternatives_resolve_to_one`,
//     a return code, an anchor, or a line. Both arms run exactly what `just mutants` runs and read the
//     `MISSING` line and the covered line — the same two observations `G0.3f`, `G0.3g`, `G0.3i` and
//     `G0.3m` make, for the same recorded reason (an rc assertion is satisfied by a broken harness).
//  3. **The fixture is `G0.3m`'s, unchanged.** `g03mScratch` was authored before any of this code
//     existed; arm 1 differs from `G0.3m` arm 1 by the CONTENTS OF ONE `.gate` FILE and by nothing else.
//
// WHAT A DEFECT WOULD LOOK LIKE THAT THIS CANNOT SEE, asked as `PROMPT-REVIEW.md` §4 requires. A `.gate`
// holding only BLANKS, or a `\n`-only file that `head -1` renders as a single space, is a different input
// from an empty one and is not observed here; nor is a `.gate` that is absent entirely (that case is
// already decided one line earlier by the `.sh`-sibling filter, and `G0.3i` observes it). Recorded rather
// than quietly narrowed: this gate says *empty*, and it says nothing about *blank*.
//
// NOTHING HERE TOUCHES THIS REPOSITORY. Every arm builds a throwaway git repo holding a COPY of the runner
// under test and asserts the scratch tree is clean afterwards — `g03mCoverage` does both.
package d0

import (
	"strings"
	"testing"
)

// ARM 1 — THE DEFECT. One recorded mutant, a runnable `.sh` that really reddens the first gate, and an
// EMPTY `.gate` beside it. An empty `-run` pattern selects every gate in the unit and NAMES none of them,
// so it must be credited to none: neither gate has covering evidence and both must reach `MISSING`.
//
// GREEN as landed at `a8202ccb`; RED with the zero-alternative refusal deleted, where the empty pattern
// resolves to "declared" by falling out of a loop that never ran and is then matched against every gate
// name by `grep -Eq ""`. That is the whole hole, restored in one line.
func TestG03n_AnEmptyGateFileCertifiesNothing(t *testing.T) {
	dir := g03mScratch(t, []g03mMutant{
		{name: "g95-empty", breaks: []string{"alpha.txt"}, pattern: ""},
	})
	out := g03mCoverage(t, dir)

	if strings.Contains(out, g03CoveredLn) {
		t.Errorf("G0.3n FAILED: the coverage route reported this unit COVERED off a mutant whose `.gate` "+
			"file is EMPTY.\n"+
			"An empty `-run` pattern is not a narrow claim, it is the absence of one: `grep -Eq \"\"` is "+
			"true of every gate name in the unit, so one empty file certifies every gate in it — including "+
			"gates the mutation cannot touch. Both gates here would be credited, and %s is GREEN before "+
			"the mutation and GREEN under it, which is the runner's own definition of VACUOUS.\n\n"+
			"This is `24MUT-P12`'s defect with the pattern shortened to zero bytes: deleting characters "+
			"from a `.gate` file must not move a gate out of the one set this project's standing "+
			"instruction says to diff between rounds.\n\n%s", g03mLeftLive, out)
	}

	missing := g03mMissingLine(out)
	for _, want := range []string{g03mReddened, g03mLeftLive} {
		if !strings.Contains(missing, want) {
			t.Errorf("G0.3n FAILED: %s never reached the MISSING line.\n"+
				"The only recorded mutant in this unit names NO gate — its `.gate` file is empty — so no "+
				"gate in the unit has covering evidence and every one of them is owed a mutant. A gate "+
				"that cannot reach the MISSING line is a gate nobody is ever asked to write a mutant "+
				"for.\n\n%s", want, out)
		}
	}
}

// ARM 2 — THE CONTROL, and it is not optional. Arm 1 is satisfied by a runner that reports MISSING no
// matter what, which is the same uselessness as a rule that rejects everything (G0.2a, G0.3a, and this
// reviewer's own recorded error). Same fixture, same two gates, same two subjects: only the `.gate` files
// carry a real name each. This must read covered.
func TestG03n2_ANamedGateInTheSameFixtureStillReadsCovered(t *testing.T) {
	dir := g03mScratch(t, []g03mMutant{
		{name: "g95-alpha", breaks: []string{"alpha.txt"}, pattern: g03mReddened},
		{name: "g95-beta", breaks: []string{"beta.txt"}, pattern: g03mLeftLive},
	})
	g03mAssertFullyCovered(t, "one bare gate name per mutant", g03mCoverage(t, dir))
}
