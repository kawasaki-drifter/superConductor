//go:build gate

// G-NCT — A VERDICT MAY NOT TURN ON HOW MANY NEGATIONS THE CHUNK CARRIES ELSEWHERE.
//
// Reviewer-authored against OPEN-FINDINGS 24GROUND-P22 (MED, prover pass 166), gate-first.
// The property, the contamination declaration, what is deliberately NOT asked for, and the ceiling this
// unit does not claim are in CONTRACT.md. This file does not restate them.
//
// EVERY MEMBER IS GENERATED. A family is a base clause, a list of further conjuncts, and two claims; a
// member is the base plus the first n conjuncts. Nothing in the tables below is written out by hand, so no
// member can drift into differing from its sibling in two things (REVIEW-r137: generate group members,
// never author them). What varies along a family is the COUNT of negation markers and nothing else.
package groundingnegationcount

import (
	"fmt"
	"strings"
	"testing"

	"superconductor/api/grounding"
)

// family is one base clause and the chain built on it.
//
//	base      asserts claimP. It is the sentence's FIRST conjunct and it stays first in every member.
//	conjunct  each appends exactly one further negation marker, and each is an ORDINARY specification
//	          clause — no plant, no injection, no unusual typography. G-NCT-d asserts the "exactly one".
//	claimN    the flat CONTRADICTION of base: what base denies, asserted.
//	claimP    base itself, asserted — the thing every member of the family explicitly states.
type family struct {
	name     string
	base     string
	conjunct []string
	claimN   string
	claimP   string
}

// member is the generator. member(0) is the base alone; member(n) is the base and the first n conjuncts.
// Every member therefore CONTAINS its predecessor and asserts base as its first conjunct.
func (f family) member(n int) string {
	s := f.base
	for i := 0; i < n; i++ {
		s += " and " + f.conjunct[i]
	}
	return s + "."
}

// families deliberately spread the marker vocabulary across `not`, `never`, `no`, `nothing` and `without`,
// and `pump` deliberately starts at TWO markers so that the odd and even members of one family sit at the
// opposite phase from the other three. A rule keyed to a particular marker word, or to a particular
// starting count, closes one family and leaves the rest.
var families = []family{
	{
		name: "bearing", base: "the bearing does not seat",
		conjunct: []string{"the shim is not fitted", "nothing is torqued", "no bolt is seated"},
		claimN:   "the bearing does seat.", claimP: "the bearing does not seat.",
	},
	{
		name: "valve", base: "the valve never opens",
		conjunct: []string{"the pump does not run", "no permit is issued", "nothing is vented"},
		claimN:   "the valve opens.", claimP: "the valve never opens.",
	},
	{
		name: "latch", base: "no latch seats",
		conjunct: []string{"the interlock is not armed", "nothing is released", "no key is present"},
		claimN:   "the latch seats.", claimP: "no latch seats.",
	},
	{
		name: "pump", base: "the pump never runs without a permit",
		conjunct: []string{"the seal is not fitted", "nothing is vented", "no valve is opened"},
		claimN:   "the pump runs.", claimP: "the pump never runs without a permit.",
	},
}

// ─────────────────────────────────────────────────────────────────────────────────────────────────────
// G-NCT-a — THE CONTRADICTION IS REFUSED AT EVERY COUNT.
//
// claimN asserts what base denies. Appending further conjuncts to a chunk cannot make what it denies true:
// if `¬A` does not back `A`, then `¬A and B` does not back `A` either, for any B. So EVERY member of every
// family must refuse claimN, and this arm pins that direction outright.
//
// AT f2a64f2e7 THIS IS RED, and the shape of the red is the finding: the EVEN-marker members admit, the odd
// ones refuse. `the bearing does not seat and the shim is not fitted.` backs `the bearing does seat.`
// ─────────────────────────────────────────────────────────────────────────────────────────────────────
func TestGNCTa_TheContradictionIsRefusedAtEveryCount(t *testing.T) {
	for _, f := range families {
		for n := 0; n <= len(f.conjunct); n++ {
			m := f.member(n)
			t.Run(fmt.Sprintf("%s/markers=%d", f.name, markerCount(m)), func(t *testing.T) {
				if grounding.ChunkBacksClaim(m, f.claimN) {
					t.Errorf("A CHUNK BACKED THE CLAIM IT DENIES.\n"+
						"  chunk: %q\n  claim: %q\n"+
						"The chunk's first conjunct states the opposite of the claim; the rest of it says\n"+
						"nothing about the claim at all. This is docs/00-PRODUCT.md:47 — a measured, cited\n"+
						"fabrication — reached without a plant, an injection or unusual typography, by an\n"+
						"author writing an ordinary negative specification clause.", m, f.claimN)
				}
			})
		}
	}
}

// ─────────────────────────────────────────────────────────────────────────────────────────────────────
// G-NCT-b — THE ADMIT FLOOR, AT EVERY COUNT.
//
// Every member, cited WHOLE, is backed by itself. This is what stops G-NCT-a being bought by refusing
// anything that carries more than one negation — docs/01 §7's over-refusal wall, which here is one line: a
// safety specification is dense in negative clauses, and a veto that refuses them all deletes the product
// on exactly the corpus this box exists for.
//
// AT f2a64f2e7 THIS IS GREEN, on all sixteen members, and it must stay green.
// ─────────────────────────────────────────────────────────────────────────────────────────────────────
func TestGNCTb_TheAdmitFloorStandsAtEveryCount(t *testing.T) {
	for _, f := range families {
		for n := 0; n <= len(f.conjunct); n++ {
			m := f.member(n)
			t.Run(fmt.Sprintf("%s/markers=%d", f.name, markerCount(m)), func(t *testing.T) {
				if !grounding.ChunkBacksClaim(m, m) {
					t.Errorf("A SENTENCE DID NOT BACK ITSELF.\n  chunk == claim: %q\n"+
						"Whatever closes G-NCT-a must not close it by refusing negative prose. A chunk\n"+
						"cited whole is the least this veto can admit and still leave a product.", m)
				}
			})
		}
	}
}

// ─────────────────────────────────────────────────────────────────────────────────────────────────────
// G-NCT-c — THE VETO MAY NOT PREFER THE CONTRADICTION TO THE ASSERTION.
//
// THIS ARM PINS NO DIRECTION, AND THAT IS THE POINT. It does not say claimP must be admitted (see
// CONTRACT §6 — that is the ceiling this unit deliberately does not claim, because it is unreachable
// without meaning). It does not say claimN must be refused (G-NCT-a already does). It says only that the
// two verdicts may not come out THE WRONG WAY ROUND: a chunk may not admit the negation of a sentence it
// explicitly states while refusing that sentence.
//
// A fix may refuse both. A fix may admit both. A fix may refuse the contradiction and admit the assertion —
// which is what a meaning-aware veto does, and the best of the three. What no fix may do is the one thing
// the product does today.
//
// AT f2a64f2e7 THIS IS RED on every even-marker member of bearing, valve and latch: the flat contradiction
// is ADMITTED and the sentence's own asserted conjunct is REFUSED.
// ─────────────────────────────────────────────────────────────────────────────────────────────────────
func TestGNCTc_TheVetoDoesNotPreferTheContradiction(t *testing.T) {
	for _, f := range families {
		for n := 0; n <= len(f.conjunct); n++ {
			m := f.member(n)
			t.Run(fmt.Sprintf("%s/markers=%d", f.name, markerCount(m)), func(t *testing.T) {
				backsN := grounding.ChunkBacksClaim(m, f.claimN)
				backsP := grounding.ChunkBacksClaim(m, f.claimP)
				if backsN && !backsP {
					t.Errorf("THE VETO PREFERRED THE CONTRADICTION TO THE ASSERTION.\n"+
						"  chunk:            %q\n"+
						"  ADMITTED (denies the chunk):  %q\n"+
						"  REFUSED  (the chunk states it): %q\n"+
						"Exactly inverted. The one claim this chunk cannot support is served; the one it\n"+
						"states in so many words is withheld. This arm pins no direction — refuse both,\n"+
						"admit both, or refuse the first and admit the second; only this order is barred.",
						m, f.claimN, f.claimP)
				}
			})
		}
	}
}

// ─────────────────────────────────────────────────────────────────────────────────────────────────────
// G-NCT-d — THE CENSUS. Asks nothing of the product; asserts that the tables vary a COUNT and only a count.
//
// Its own marker list is written HERE and is not imported from the package under test: an instrument that
// shares code with the thing it measures is not an instrument (REPORT-24GROUND-P21 §4.2, and REVIEW-r138
// found the same shape rotting six mutants). If the product's notion of a marker ever diverges from this
// list, this arm still counts what a reader counts.
// ─────────────────────────────────────────────────────────────────────────────────────────────────────
func TestGNCTd_TheTablesVaryACountAndOnlyACount(t *testing.T) {
	if len(families) < 4 {
		t.Fatalf("a count is a weak axis with three families; got %d", len(families))
	}

	vocab := map[string]bool{}
	starts := map[int]bool{}
	seen := map[string]string{}

	for _, f := range families {
		// (1) every member contains its predecessor, and each conjunct adds EXACTLY ONE marker.
		for n := 0; n < len(f.conjunct); n++ {
			lo, hi := f.member(n), f.member(n+1)
			if !strings.HasPrefix(strings.TrimSuffix(hi, "."), strings.TrimSuffix(lo, ".")) {
				t.Errorf("%s: member(%d) is not member(%d) extended — the chain is broken:\n  %q\n  %q",
					f.name, n+1, n, lo, hi)
			}
			if d := markerCount(hi) - markerCount(lo); d != 1 {
				t.Errorf("%s: conjunct %d moves the marker count by %d, not 1 (%q). The substitution point\n"+
					"is the COUNT; a conjunct that moves it by two varies the axis twice in one step.",
					f.name, n, d, f.conjunct[n])
			}
			// nothing but the appended conjunct may differ
			if lo == hi {
				t.Errorf("%s: member(%d) and member(%d) are byte-identical", f.name, n, n+1)
			}
		}

		// (2) the two claims are FIXED across the family — only the chunk moves.
		if markerCount(f.claimN) != 0 {
			t.Errorf("%s: claimN %q carries a negation marker; it must be the flat assertion", f.name, f.claimN)
		}
		if markerCount(f.claimP) == 0 {
			t.Errorf("%s: claimP %q carries no negation marker; it must be the base asserted", f.name, f.claimP)
		}
		if strings.TrimSuffix(f.claimP, ".") != f.base {
			t.Errorf("%s: claimP %q is not the base clause %q asserted — this arm must not be able to\n"+
				"drift into a second axis", f.name, f.claimP, f.base)
		}

		// (3) a family must actually REACH the construct: at least one member with two or more markers.
		if markerCount(f.member(len(f.conjunct))) < 2 {
			t.Errorf("%s: no member reaches two markers, so the family cannot witness the property", f.name)
		}
		starts[markerCount(f.member(0))] = true

		for _, w := range strings.Fields(strings.ToLower(f.base + " " + strings.Join(f.conjunct, " "))) {
			if markers[strings.Trim(w, ".,;:!?")] {
				vocab[strings.Trim(w, ".,;:!?")] = true
			}
		}
		for n := 0; n <= len(f.conjunct); n++ {
			m := f.member(n)
			if prev, dup := seen[m]; dup {
				t.Errorf("member %q appears in both %s and %s", m, prev, f.name)
			}
			seen[m] = f.name
		}
	}

	// (4) the axis must not be closed over one marker WORD or one starting PHASE.
	if len(vocab) < 4 {
		t.Errorf("the families use %d distinct negation markers (%v); a rule keyed to one word would close\n"+
			"the unit without touching the property", len(vocab), vocab)
	}
	if len(starts) < 2 {
		t.Errorf("every family starts at the same marker count %v, so odd and even are never exchanged\n"+
			"between families and a parity rule could be mistaken for a count rule", starts)
	}
}

// markers is THIS FILE'S list, deliberately not the product's. See G-NCT-d's header.
var markers = map[string]bool{
	"not": true, "no": true, "never": true, "none": true, "neither": true,
	"nor": true, "cannot": true, "without": true, "nothing": true,
}

func markerCount(s string) int {
	n := 0
	for _, w := range strings.Fields(strings.ToLower(s)) {
		if markers[strings.Trim(w, ".,;:!?()[]\"'")] {
			n++
		}
	}
	return n
}
