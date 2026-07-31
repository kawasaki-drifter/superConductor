//go:build gate

// Gate G0.3p — THE ROUTE THAT DECIDES COVERAGE AND THE PRE-PASS THAT GUARDS IT MUST DECOMPOSE A `-run`
// PATTERN THE WAY `go test -run` RESOLVES IT, AND THE VERDICT MUST NOT DEPEND ON WORD ORDER.
//
// OPEN-FINDINGS 24MUT-P14 (MED), prover pass 56. Reviewer-authored from the finding's stated fix property,
// before any fix exists. `G0.3l` and `G0.3o` are skipped for the reason recorded in `G0.3m`'s header: these
// ids are load-bearing in `mutants/<id>*` globs and in `-run` patterns, and `l`/`1` and `o`/`0` are one
// glyph apart in most terminal fonts.
//
// THE DEFECT, IN ONE SENTENCE. `24MUT-P12`'s fix took care over the ENGINE — *"a pre-pass that decides what
// a pattern matches with a DIFFERENT engine than the line it guards can disagree with it. One engine, one
// answer"* — and unified it (`grep -E` on both sides) while leaving the DECOMPOSITION split: the pre-pass
// splits the top-level alternation FIRST and then takes each alternative's first `/`-segment, while the
// line it guards takes the first `/`-segment of the WHOLE pattern and discards every alternative after it.
// So the two halves of one rule read one `.gate` file differently.
//
// THE ORACLE IS `go test` ITSELF, and the prover executed it — seven discriminating patterns against a
// mutated scratch package:
//
//	A/whole|B -> both run      ZZZNOSUCH/whole|B -> B runs      A/whole|ZZZNOSUCH -> A runs
//	A/who|le|B -> both run     A/nosuchsub -> A runs and PASSES
//
// The rule that fits all seven is *split the top-level alternation first, then take each alternative's
// first `/`-segment* — the pre-pass's decomposition, not the deciding line's. This gate does not assert
// that rule as CODE. It asserts the two things the rule is for, both of which are properties of output.
//
// WHY THE EXISTING GATES MISSED IT, and it is the lesson worth more than the fix: `G0.3m` arm 2 drives the
// `Top/subtest` form and `G0.3m` arm 3 drives a declared alternation, both are green, and **X ∧ Y is not
// proved by an arm for X and an arm for Y**. The input here is arm 3's `|` written on arm 2's `/` — the
// intersection of two green controls. Every gate in this directory that takes two shapes of one input
// should be read against that sentence.
//
// WHAT THIS GATE DELIBERATELY DOES NOT ASSERT — the finding's ARM B, and the omission is recorded rather
// than smuggled. A `.gate` naming a SUBTEST THAT DOES NOT EXIST (`A/renamed`, what a subtest rename leaves
// behind) reads COVERED on both automated routes while `--apply` calls it VACUOUS; 13 `.gate` files in this
// tree carry a `/`-tail and all 13 still resolve, so there is no live instance. It is not gated here
// because the coverage route CANNOT KNOW whether a subtest exists without running the gate, and
// `--verify-coverage` deliberately runs none (`G0.3m`'s header records why: a fix that credits coverage
// from a persisted verdict would not move the figure `just mutants` prints). The honest fixes therefore
// disagree about the shape — run a listing pass, read a transcript, or narrow what a `/`-tail may claim —
// and an arm written now would pick a winner by accident, which is the error `G0.3m` §"what this
// deliberately does not assert" avoided in the round before. **It stays open as the separable half of
// 24MUT-P14, and this comment is the record that it was seen and left.**
//
// FOR WHOEVER TAKES IT LATER, from the finding: a literal-only `t.Run("…")` oracle mis-flags
// `gates/bounded-read/mutants/g-br-a-….gate` -> `the_loadout_manifest`, which is table-driven. A check that
// cannot resolve those cries wolf at a fixture that is fine — the false-ACCUSATION direction this function
// has already shipped twice.
//
// THE FIXTURE IS `G0.3m`'s, UNCHANGED (`g03mScratch`), and the two arms differ from each other by the
// ORDER OF TWO ALTERNATIVES IN ONE `.gate` FILE and by nothing else. Nothing here touches this repository:
// every arm builds a throwaway git repo holding a COPY of the runner under test, and `g03mCoverage`
// asserts the scratch tree is clean afterwards.
package d0

import (
	"strings"
	"testing"
)

// g03pSubtestThenPlain is arm 3's `|` written on arm 2's `/`: one mutant, two alternatives, the first
// naming a subtest of the first gate and the second naming the second gate whole. `go test -run` runs BOTH.
const (
	g03pSubtestThenPlain = g03mReddened + "/whole|" + g03mLeftLive
	g03pPlainThenSubtest = g03mLeftLive + "|" + g03mReddened + "/whole"
)

// g03pOneMutantBothGates is the recorded mutant both arms use: it breaks BOTH subjects, so it really
// reddens both gates, and its `.gate` NAMES both. This is the honest multi-gate mutant `G0.3m` arm 3
// exists to protect and `G0.3j2` protects on the certification route — the shape of
// `gates/L1.3/mutants/g13c-refuse-all.gate`, with one alternative carrying a subtest segment.
func g03pOneMutantBothGates(pattern string) []g03mMutant {
	return []g03mMutant{
		{name: "g95-both", breaks: []string{"alpha.txt", "beta.txt"}, pattern: pattern},
	}
}

// ARM 1 — THE DEFECT. `A/whole|B`, one mutant reddening both gates. `go test -run` runs both, the mutation
// reddens both, so both are named by evidence that really applies and NEITHER may reach `MISSING`.
//
// RED today: the deciding line takes `${p%%/*}` of the WHOLE pattern, which is `A`, so the second
// alternative is discarded and `B` is reported MISSING — while `--apply` on byte-identical input certifies
// the same mutant RED. That is `24MUT-P12`'s shape (two routes, opposite verdicts, one input) in the other
// direction, and 24MUT-P12's own fix is what introduced it.
//
// THE SECOND ASSERTION IS WHAT FORBIDS RECONCILIATION DOWNWARDS. Every narrowing can be delivered by
// loosening the other side: make `--apply` refuse this mutant too and the two routes agree perfectly, at
// the cost of making a TRUE statement unrecordable (`G0.3j2`'s reasoning, and `G0.3m` arm 3's). So this arm
// asserts BOTH that the coverage route credits both gates AND that the certification route still certifies
// the mutant. A fix may move either route; it may not make them agree by refusing an honest declaration.
func TestG03p_AnAlternationCarryingASubtestSegmentCreditsEveryGateItNames(t *testing.T) {
	dir := g03mScratch(t, g03pOneMutantBothGates(g03pSubtestThenPlain))

	out := g03mCoverage(t, dir)
	if m := g03mMissingLine(out); m != "" {
		t.Errorf("G0.3p FAILED: the coverage route reported a gate MISSING for a unit whose ONE recorded "+
			"mutant NAMES both of its gates in an explicit alternation and REDDENS both of them.\n%s\n\n"+
			"The `.gate` is %q. `go test -run` resolves that by splitting the top-level alternation first "+
			"and then filtering each alternative by its own subtest path — the prover executed seven "+
			"discriminating patterns and this is the only rule that fits all seven, so BOTH gates run and "+
			"BOTH go red. The deciding line instead takes the first `/`-segment of the WHOLE pattern and "+
			"discards every alternative after it, so it sees only %s.\n\n"+
			"This is the false-ACCUSATION direction: the reviewer is sent to write a second mutant for a "+
			"gate that already has one, and the repair a reader would reach for — delete the `/whole` — "+
			"widens the claim rather than narrowing it.\n\n%s",
			m, g03pSubtestThenPlain, g03mReddened, out)
	}
	if !strings.Contains(out, g03CoveredLn) {
		t.Errorf("G0.3p FAILED: no covered verdict was printed for a unit in which every gate is named by "+
			"a recorded mutant that applies and really reddens it.\n\n%s", out)
	}

	// The other route, on byte-identical input. GREEN today, and it must stay green through the fix.
	ap, err := runAllowFail(t, dir, "sh", "scripts/mutants.sh", "--apply-all", "gates/alpha")
	if err != nil || !strings.Contains(ap, "RED") {
		t.Errorf("G0.3p FAILED: the CERTIFICATION route stopped certifying a mutant that makes every gate "+
			"it names go RED (err=%v).\n"+
			"The property 24MUT-P14 asks for is that the two routes decompose one pattern the SAME way — "+
			"not that they both refuse it. One mutation really can red two gates; that is a true statement "+
			"about the product, `G0.3j2` and `G0.3m` arm 3 both exist to keep it recordable, and an exam "+
			"that cannot record a true statement gets routed around.\n\n%s", err, ap)
	}
}

// ARM 2 — THE ORDER CONTROL, and it is the arm that makes the property unfakeable by a special case. The
// SAME two alternatives and the SAME mutant, written in the other order. `go test -run` is indifferent to
// the order; the coverage route must be too.
//
// RED today, and the way it is red is the point: `B|A/whole` has no `/` before its first alternative ends,
// so `${p%%/*}` leaves `B|A` — which matches BOTH gate names — and the unit reads COVERED, while arm 1's
// spelling of the identical claim reports `B` MISSING. **Swapping two words in a `.gate` file currently
// changes the verdict**, and the one figure this project's standing instruction says to diff between rounds
// moves with it.
//
// This arm compares the two runs to EACH OTHER rather than to a constant, which is deliberate: arm 1 pins
// WHICH verdict is correct, and this arm pins that both spellings reach it. A fix that special-cases one
// order satisfies neither, and a runner that flags everything satisfies this arm and fails arm 1.
func TestG03p2_TheSameAlternationInTheOtherOrderReachesTheSameVerdict(t *testing.T) {
	first := g03mCoverage(t, g03mScratch(t, g03pOneMutantBothGates(g03pSubtestThenPlain)))
	second := g03mCoverage(t, g03mScratch(t, g03pOneMutantBothGates(g03pPlainThenSubtest)))

	fm, sm := g03mMissingLine(first), g03mMissingLine(second)
	fc, sc := strings.Contains(first, g03CoveredLn), strings.Contains(second, g03CoveredLn)
	if fm != sm || fc != sc {
		t.Errorf("G0.3p2 FAILED: two `.gate` files holding the SAME two alternatives in the opposite order "+
			"reached DIFFERENT verdicts about the same unit, the same mutant and the same subjects.\n\n"+
			"  %q\n    MISSING: %q\n    covered: %v\n\n"+
			"  %q\n    MISSING: %q\n    covered: %v\n\n"+
			"`go test -run` resolves an alternation left to right and runs the union either way — the "+
			"prover executed both. A coverage verdict that depends on which alternative was typed first is "+
			"not a rule about the mutant, it is an artefact of decomposing the pattern in the wrong order: "+
			"take the first `/`-segment of the WHOLE pattern and the leading alternative decides what the "+
			"trailing ones are allowed to say.\n\n"+
			"--- first run ---\n%s\n--- second run ---\n%s",
			g03pSubtestThenPlain, fm, fc, g03pPlainThenSubtest, sm, sc, first, second)
	}
}
