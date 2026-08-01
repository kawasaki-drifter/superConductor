//go:build gate

// G-KS-d — A REFUSAL RECORD'S CLAIM ABOUT THE SURVIVOR MUST BE TRUE, NOT MERELY PRESENT.
//
// Reviewer-authored 2026-08-01 (r41) against OPEN-FINDINGS `24GROUND-P7` (LOW, prover pass 72),
// pre-acceptance. See ./CONTRACT.md obligation KS-4.
//
// IT IS RED AT `ce283bf7` AND THAT IS THE FINDING. Like `G-KS-b` and `G-KS-c` before it, this is a RUNTIME
// red in a package that COMPILES, so `G-KS-a`/`G-KS-b`/`G-KS-c` keep their own green baselines and the
// 13/13 mutant pass of 2026-08-01 is not touched by it (`H-r38-4`, and r39's rule that a compile-red
// decertifies its neighbours — this is not one). It carries no mutant until it is green; that is the
// deliberate `MISSING` this unit has run before and discharged.
//
// AND IT IS BETTER OFF THAN THE GATES BEFORE IT, for a reason r40 paid to learn. `G-KS-a` was authored
// RED-BY-COMPILE, which meant it went from "red because the signature does not exist" straight to "green
// because the fix landed" WITH NOTHING IN BETWEEN — never once observed against its own finding, and three
// of its four arms turned out to be wrong. This gate is red against a defect that is LIVE IN THE PRODUCT AT
// HEAD, so it is observed firing on the real thing before anybody fixes anything, and the failing line was
// read rather than the verdict (r39).
//
// THE DEFECT, MEASURED (prover pass 72, and re-measured by this file at authoring):
//
//	corpus {X, [X], [[X]]} — a CHAIN, not a pair. `[X]` is a citation form of `X`; `[[X]]` is a citation
//	form of `[X]`; `[[X]]` is NOT a form of `X`, because citationForms unwraps ONCE by declared design.
//	KS-1 is pairwise, so BOTH derived rows go and `known` is {X}. That over-drop is `H-b40-2`, adjudicated,
//	and this row does not reopen it.
//
//	What this row is about is the RECORD. `canonicalOf[i]` is the FIRST admitted label that `i` derives
//	from, chosen from pass 1's `labels` — WHICH STILL HOLDS CHUNKS PASS 2 IS ABOUT TO DROP. So the operator
//	is told "…for the admitted chunk "[X]" … The canonical chunk keeps its place and this one is not
//	shown", ON THE LINE BELOW ONE SAYING `[X]` WAS DROPPED TOO. Both claims are false and the real
//	survivor `X` is named nowhere.
//
// CENSUS (pass 72, 84 ids, doubly nested, every triple driven through the assembly): HEAD 196 of 15,292
// dropping triples mis-attribute; parent `d89e7ff8` 79 of 6,649. PRE-EXISTING AND NOT A REGRESSION — the
// rate is flat and the count rose only because `24GROUND-P5`'s widened relation drops more triples at all.
//
// WHY THIS UNIT'S THIRTEEN CERTIFIED MUTANTS ARE BLIND TO IT, and it is the reason the row is worth a gate
// rather than a note:
//
//   1. NO ARM ANYWHERE ASSEMBLES A CHAIN. `H-ks-4` admitted this before the code existed; every `[[X]]` in
//      this unit is the PAIR {X, [[X]]}, asserting — correctly — that it is NOT a collision. `G-KS-b`
//      leg 4, written one hour ago in this same round, is that same pair one more time.
//   2. THE GATE FREEZES THAT A REASON EXISTS, IS ONE LINE, AND NAMES SOMETHING — NEVER THAT WHAT IT SAYS
//      IS TRUE. `G-KS-c` arm 1 counts physical lines. Arm 2 asks non-empty and "some id is named" — and
//      `ksDroppedNamesTheCollision` is satisfied by `d.ID` alone, so it would pass over a reason that named
//      nothing at all. A MUTANT CANNOT RED WHAT NO ARM ASSERTS.
//
// That is this project's own law #1 one level up, and it is worth writing in full because it generalises
// past this unit to every attributability obligation in the tree: A REFUSAL PRESENT IS NOT A REFUSAL
// REACHED; A REASON PRESENT IS NOT A REASON TRUE.
//
// AND IT IS r40's LAW ARRIVING FROM THE THIRD DIRECTION — ASK EACH PROPERTY AT THE LEVEL IT LIVES AT. The
// truth of the record is a SET-LEVEL property: whether the named survivor survived is a question about the
// whole call's output. Every arm in this unit asks it of a PAIR, where the canonical member trivially
// survives and the question cannot fail. Same shape as `H-b41-1` (a too-wide relation asked of ids ALONE,
// where nothing can be dropped), one round later, one level up.
package knownset

import (
	"strings"
	"testing"

	"superconductor/api/grounding"
	"superconductor/services/guard"
)

// ksdChain is the row's witness: X, its label, and its label's label. Built from the product's own renderer
// so that a future change to the delimiters carries this fixture with it rather than rotting it.
func ksdChain() []guard.CorpusChunk {
	return []guard.CorpusChunk{
		{ID: ksVictim, Text: ksVictimText},
		{ID: grounding.CiteLabel(ksVictim), Text: ksPlantText},
		{ID: grounding.CiteLabel(grounding.CiteLabel(ksVictim)), Text: ksUnrelatedText},
	}
}

// ksdNames reports whether a refusal record names the corpus id `id`. It is a SUBSTRING test over the
// projection {ID, Reason}, and both halves of that are deliberate:
//
//   - SUBSTRING, because the escaping is the builder's choice. KS-3 is discharged today by `strconv.Quote`,
//     which renders an ordinary id unchanged between quote characters; a route that escaped differently, or
//     that carried the id as a new field of `DroppedChunk`, would still be a legal discharge of KS-3 and
//     this gate must not freeze one of them. `H-r41-2` records what that costs.
//   - FALSE-POSITIVE-BEARING BY CONSTRUCTION, and it biases toward RED rather than green: `X` is a
//     substring of `[X]`, so a record naming `[X]` also "names" `X`. That direction is safe here because the
//     arm below requires every named id to be admitted OR to be the refused chunk itself — a spurious extra
//     name can only make the assertion harder to satisfy, never easier. A gate whose proxy errs toward
//     passing is the one this project keeps paying for.
func ksdNames(d guard.DroppedChunk, id string) bool {
	return strings.Contains(d.Reason, id) || strings.Contains(d.ID, id)
}

func TestG_KS_d_ARefusalRecordNamesASurvivorThatSurvived(t *testing.T) {
	// ---- ARM 1: THE FINDING. A record may not name, as the chunk that kept its place, a chunk that went.
	t.Run("no_refusal_record_names_a_dropped_chunk_as_the_survivor", func(t *testing.T) {
		chunks := ksdChain()
		known, _, dropped := guard.KnownSetForContext(chunks)

		// REACHABILITY, ASSERTED AND NOT ASSUMED — a fixture that cannot be built is never a t.Skip. The
		// row is about a CHAIN, and a chain only exists when at least two rows go: with one drop there is
		// no intermediate to be misnamed and this arm would pass over nothing.
		droppedIDs := map[string]bool{}
		for _, d := range dropped {
			droppedIDs[d.ID] = true
		}
		if len(dropped) < 2 {
			t.Fatalf("G-KS-d: the chain {X, [X], [[X]]} produced %d refusals, so there is no intermediate "+
				"for a record to misname and this arm tests nothing. That is a CONTRACT question — either "+
				"KS-1 stopped being pairwise (H-b40-2's least-drop fixpoint, which the contract argues "+
				"against because it is ORDER-DEPENDENT) or the fixture has rotted. known=%v dropped=%v",
				len(dropped), known, dropped)
		}
		if !known[ksVictim] {
			t.Fatalf("G-KS-d: the ROOT of the chain is not in the known-set, so there is no true survivor "+
				"for a record to have named. That is the survivor rule failing and G-KS-a arm 4 is where it "+
				"is judged; here it means this arm cannot run. known=%v dropped=%v", known, dropped)
		}

		for _, d := range dropped {
			for _, c := range chunks {
				if c.ID == d.ID || !ksdNames(d, c.ID) {
					continue
				}
				if known[c.ID] {
					continue // it named a chunk that really did keep its place. That is the property.
				}
				t.Errorf("G-KS-d FAILED (24GROUND-P7): the refusal record for %q names the corpus id %q, "+
					"which is NOT in the known-set this same call returned — and the reason it is composed "+
					"into says that chunk \"keeps its place\".\n\n"+
					"  reason:  %s\n"+
					"  known:   %v\n"+
					"  dropped: %v\n\n"+
					"`canonicalOf[i]` is the FIRST admitted label that `i` derives from, taken from pass 1's "+
					"`labels` — and pass 1's labels still include the chunks PASS 2 IS ABOUT TO DROP. In a "+
					"chain the intermediate is named as the survivor, on the line below one recording that "+
					"the intermediate was dropped too. Both claims are false, and the chunk that actually "+
					"survived is named nowhere in the record.\n\n"+
					"THIS IS NOT `H-b40-2` RE-LITIGATED. That hole adjudicates the over-DROP and concludes "+
					"the least-drop fixpoint is order-dependent and worse; this gate agrees and asserts "+
					"nothing about WHICH chunks go. It is about what the record SAYS, and the record is "+
					"fixable without touching the drop policy at all: follow `canonicalOf` to its root, "+
					"which terminates because the relation is antisymmetric by strict length decrease "+
					"(0 violations over 8,100 ordered pairs, measured twice).\n\n"+
					"KS-4: whatever id a refusal record names as the surviving canonical must itself be a "+
					"member of the known-set that same call returns. `dropped` is the channel that makes "+
					"KS-1(a) honest — `docs/00` §5, the operator cannot build software — and a record that "+
					"sends them to a chunk that is not there is worse than a short one, because they have "+
					"no way to find that out.",
					d.ID, c.ID, d.Reason, known, dropped)
			}
		}
	})

	// ---- ARM 2: ANTI-VACUITY, AT THE LEVEL THE TRUTH LIVES AT. ----------------------------------------
	//
	// Arm 1 is satisfied perfectly by naming NOBODY — a reason that mentions no corpus id at all cannot
	// name a dropped one. That would discharge KS-4 by destroying the channel KS-1(a) needs, which is the
	// same trade `G-KS-c` arm 2 refuses one field over, and it is the reason both arms exist.
	//
	// So over an ORDINARY collision the record must still name a chunk THAT IS IN `known`. Note what this
	// asks that `ksDroppedNamesTheCollision` does not: that helper is satisfied by `d.ID` — the refused
	// chunk's OWN id — so it passes over a reason that attributes nothing. Here the named id must be a
	// SURVIVOR, and it must be one the same call really returned.
	t.Run("the_record_names_a_chunk_that_really_survived", func(t *testing.T) {
		chunks := []guard.CorpusChunk{
			{ID: ksVictim, Text: ksVictimText},
			{ID: ksPlantID(), Text: ksPlantText},
		}
		known, _, dropped := guard.KnownSetForContext(chunks)
		if len(dropped) == 0 {
			t.Fatalf("G-KS-d: the ordinary collision dropped nothing, so there is no record to check. That "+
				"is KS-1(a) not holding and G-KS-a is where it is judged. known=%v", known)
		}
		for _, d := range dropped {
			named := false
			for _, c := range chunks {
				if c.ID != d.ID && known[c.ID] && ksdNames(d, c.ID) {
					named = true
					break
				}
			}
			if !named {
				t.Errorf("G-KS-d FAILED (anti-vacuity): the refusal record for %q names no chunk that "+
					"survived this call.\n  reason:  %s\n  known:   %v\n\n"+
					"KS-4 is about the record being TRUE and is never a licence to stop saying anything — an "+
					"operator handed \"something was dropped\" cannot tell which of their documents went "+
					"quiet, and the whole point of KS-1(a) over KS-1(b) is that they do not have to guess. "+
					"A record that names only the chunk it refused attributes nothing: that is `docs/04`'s "+
					"never-fired shape wearing a struct, and `ksDroppedNamesTheCollision` — which `d.ID` "+
					"alone satisfies — would pass over it.", d.ID, d.Reason, known)
			}
		}
	})
}
