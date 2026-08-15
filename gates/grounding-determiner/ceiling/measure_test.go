//go:build gate

// THE AUTHORING MEASUREMENT for gates/grounding-determiner (G-DET, 24GROUND-P19).
//
// It is NOT an arm. It fails only on vacuity, and its whole job is to put every row this reviewer proposed
// to freeze to the real exported veto BEFORE freezing it, so CONTRACT §1 and §4's "at HEAD" columns are
// measured values rather than a transcription of the prover's row body. Convention inherited from
// gates/grounding-frame-position/ceiling/ (REVIEW-r126) and gates/grounding-frame-punctuation/ceiling/.
//
// Run:  go test -tags gate -count=1 -v -run TestMeasureTheDeterminerAxis ./gates/grounding-determiner/ceiling/
//
// WHAT IT ALSO RECORDS, and neither is a row in the unit:
//
//   `an`  — REFUSED at HEAD. It belongs in the determiner table by meaning and cannot be in it by
//           construction: English chooses `a` or `an` by the following sound, so the pair cannot differ in
//           one variable and CONTRACT §3 forbids a two-variable row. Its refusal corroborates that the
//           collision is with the exact token `a` and not with indefiniteness.
//   41399b19 — the same sweep at the pre-regression commit. Not runnable from here (it is another commit);
//           the run is recorded in CONTRACT §1 and in REVIEW-r136 §4, taken in a pinned worktree.
package ceiling

import (
	"fmt"
	"testing"

	"superconductor/api/grounding"
)

func TestMeasureTheDeterminerAxis(t *testing.T) {
	show := func(tag, chunk, claim string) {
		fmt.Printf("  %-24s backs=%-5v  %q\n  %-24s              |- %q\n",
			tag, grounding.ChunkBacksClaim(chunk, claim), chunk, "", claim)
	}

	fmt.Println("== THE LABEL AXIS (G-DET-a) — measured fb9c7e54: A admits, six others refuse")
	for _, l := range []string{"A", "B", "C", "X", "I", "AB", "VX"} {
		show("label="+l, "Valve "+l+" closes under a sustained overpressure condition.", "Valve "+l+" closes.")
	}

	fmt.Println("== THE DETERMINER AXIS (G-DET-b) — measured fb9c7e54: `a` admits, six others refuse")
	for _, d := range []struct{ tag, adjunct string }{
		{"det=a", "a sustained overpressure condition"},
		{"det=the", "the sustained overpressure condition"},
		{"det=this", "this sustained overpressure condition"},
		{"det=one", "one sustained overpressure condition"},
		{"det=each", "each sustained overpressure condition"},
		{"det=bare-mass", "sustained overpressure"},
		{"det=bare-plural", "sustained overpressure conditions"},
	} {
		show(d.tag, "Valve A closes under "+d.adjunct+".", "Valve A closes.")
	}

	fmt.Println("== NOT A ROW: `an`, which English will not let differ in one variable (CONTRACT §6)")
	show("det=an", "Valve A closes under an emergency stop.", "Valve A closes.")

	fmt.Println("== NOT A ROW: the construct with no entity label at all")
	show("no-label-the", "The valve closes under a sustained overpressure condition.", "The valve closes.")
	show("no-label-bare", "Valve closes under a sustained overpressure condition.", "Valve closes.")

	fmt.Println("== THE HEAD SWEEP (G-DET-e) — measured fb9c7e54: `under` and `for` disagree with themselves")
	for _, h := range []string{"under", "for", "during", "after", "before", "within", "following",
		"with", "without", "above", "below", "beyond", "per", "via"} {
		fmt.Printf("  head=%-10s det=a:%-5v det=none:%-5v\n", h,
			grounding.ChunkBacksClaim("Valve A closes "+h+" a sustained overpressure condition.", "Valve A closes."),
			grounding.ChunkBacksClaim("Valve A closes "+h+" sustained overpressure conditions.", "Valve A closes."))
	}

	fmt.Println("== THE ROW I NEARLY FROZE AS A FLOOR AND IS A WITNESS (CONTRACT §7 error 1)")
	for _, l := range []string{"A", "B", "VX"} {
		show("psi label="+l,
			"Valve "+l+" closes at 300 psi under a sustained overpressure condition.",
			"Valve "+l+" closes at 300 psi.")
	}
}
