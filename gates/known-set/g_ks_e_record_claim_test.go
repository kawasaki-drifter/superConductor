//go:build gate

// G-KS-e — A REFUSAL RECORD'S CLAIM MUST BE TRUE OF THE RESOLVER, NOT MERELY OF THE ID IT NAMES.
//
// Reviewer-authored 2026-08-01 (r42) against OPEN-FINDINGS `24GROUND-P8` (LOW, prover pass 73), at the
// acceptance of `24GROUND-P7` and before the fix exists. See ./CONTRACT.md obligation KS-5.
//
// IT IS RED AT `6a309916` AND THAT IS THE FINDING. Like `G-KS-b`, `G-KS-c` and `G-KS-d` before it, this is a
// RUNTIME red in a package that COMPILES, so the fifteen mutants certified at this same acceptance keep
// their baselines and `H-r38-4` is not touched. It carries no mutant until it is green — a mutant cannot be
// written against a red gate — and that is the deliberate `MISSING` this unit has run three times now.
//
// WHY THERE IS A FIFTH OBLIGATION ON ONE SENTENCE, and it is the whole shape of this arc:
//
//	KS-1(a)  the refusal must be RECORDED.                        A refusal present is not a refusal reached.
//	KS-3     the record must not be corpus-WRITABLE.              A reason forgeable is a reason worthless.
//	KS-4     the id it names as the keeper must have SURVIVED.    A reason present is not a reason true.
//	KS-5     the CLAIM it makes about that id must be true too.   A reason whose NOUN is true is not a
//	                                                              reason whose CLAIM is true.
//
// KS-4 landed one commit ago and it worked: the named id is now the chunk that really kept its place, census
// C1 = 0 over 3,428,425 triples (prover pass 73, 275 ids, 75x the builder's space). WHAT SURVIVES IS ONE
// CLAUSE OVER, in the same sentence.
//
// THE DEFECT, MEASURED (prover pass 73, through the real assembly and `verbs.go`'s own emitter):
//
//	corpus {X, [X], [[X]]} — the same CHAIN. The record for `[[X]]` reads "this id is a citation form the
//	resolver accepts for another chunk admitted from this same retrieval … The chunk that keeps its place
//	is "X"". Three things are true at once and they cannot all be:
//
//	  DerivedFrom("[[X]]", "X")          = false   — the product's OWN collision relation says these two
//	                                                 never collided. `[[X]]` is a form of `[X]` and never
//	                                                 of `X`: citationForms unwraps ONCE, by declared design.
//	  ResolveCitation("[[X]]", known)    = ("", false) — a citation of the refused id reaches NOTHING.
//	  the record                          names X as the chunk that keeps its place.
//
//	CENSUS: C3 = 329 records where citing the refused id does not reach the named keeper; C2 = 337 where the
//	partner the sentence calls "admitted from this same retrieval" was itself not shown.
//
// THE HARM IS THE ONE `verbs.go:353` CITES `docs/00` §5 TO PREVENT. An operator debugging "why is my valve
// document never cited?" is told the reservoir chunk kept its place. The natural reading is: they collided,
// the content is still reachable through the other one, stop looking. All three parts of that are false, and
// this is exactly the "retrieval they end up debugging blind" the whole unit exists to undo — reached, this
// time, by a record that is present, unforgeable, one line, and names a chunk that really did survive.
//
// WHY `G-KS-d` — GREEN, AND CERTIFIED BY TWO MUTANTS AT THIS SAME ACCEPTANCE — CANNOT SEE IT:
//
//  1. IT ASSERTS THE TRUTH OF THE NAMED ID AND NOTHING ABOUT THE SENTENCE AROUND IT. Arm 1 asks that every
//     named id be in `known`; `X` is in `known`. MEASURED by prover pass 73 in the sharpest possible form:
//     arm 1 is GREEN ON THE VERY FIXTURE WHERE C3 FIRES. The gate accepted one commit ago passes over its
//     own witness.
//  2. ARM 2's FIXTURE IS THE PAIR, where C3 = 0/490 — the refused id IS a citation form of the keeper, so
//     the claim is true there and its failure mode cannot occur. r41's law, third time in this unit: a
//     property gated at a level where it cannot fail is not gated.
//  3. A MUTANT CANNOT RED WHAT NO ARM ASSERTS. Fifteen of them at this acceptance, and none.
//
// THE PROPERTY THIS FILE FREEZES IS DERIVED FROM THE RESOLVER, NOT RESTATED BESIDE IT. That is `24GROUND-P5`'s
// own law arriving at the record: the sentence's claim is "citing this id reaches that chunk", so the gate
// asks the code that resolves citations, in the state the same call returned. A gate that re-implemented the
// relation in the test would agree with a wrong implementation — pass 70's "the gate and the attack agree",
// which is how `24GROUND-P4` survived its exam.
//
// THE FIXTURE IS SHARED WITH `G-KS-d` ON PURPOSE — `ksdChain()` and `ksdNames()` are the unit's single
// definition of the chain and of "the record names this id". Two copies would be free to drift, and the
// drift would be invisible in exactly the way `24TRIP-P6`'s two lists were. `ksdNames` is sound for this use
// as of r42 (its `d.ID` term is gone; see that file's header for why it was never evidence about naming).
package knownset

import (
	"testing"

	"superconductor/api/grounding"
	"superconductor/services/guard"
)

// ksCitingReaches asks the PRODUCT what a citation of `id` designates against the known-set this same call
// returned. It is one line and it exists to be named in the failure messages: the whole point of KS-5 is
// that the record's claim is checked against the resolver rather than against a second copy of the relation.
func ksCitingReaches(id string, known grounding.KnownSet) (string, bool) {
	return grounding.ResolveCitation(id, known)
}

func TestG_KS_e_ARefusalRecordsClaimIsTrueOfTheResolver(t *testing.T) {
	// ---- ARM 1: THE FINDING. Both directions, over the CHAIN, where they can come apart. --------------
	//
	// (a) If the record names an admitted chunk as the keeper, citing the refused id MUST reach that chunk.
	// (b) If citing the refused id DOES reach an admitted chunk, the record MUST name it.
	//
	// (b) is here rather than in arm 2 because it is what keeps (a) from being discharged by silence, AND
	// BECAUSE IT MUST NOT FORBID THE HONEST RECORD. Where the claim cannot be made truthfully — `[[X]]`
	// reaches nothing at all — KS-5 permits naming nobody, and this arm asserts nothing there. But the
	// MIDDLE record of the same chain (`[X]`, which really is a citation form of the surviving `X`) can make
	// the claim and must, so the arm keeps a live obligation over this fixture under every legal fix. That
	// is deliberate: an arm that a legal fix makes vacuous is an arm that stops existing at the moment the
	// round it was written for closes.
	t.Run("a_named_keeper_is_the_chunk_a_citation_of_the_refused_id_reaches", func(t *testing.T) {
		chunks := ksdChain()
		known, _, dropped := guard.KnownSetForContext(chunks)

		// REACHABILITY, ASSERTED AND NOT ASSUMED — never a t.Skip. The row is about a CHAIN, and a chain
		// exists only when at least two rows go. What is NOT asserted here is that any record names
		// anybody: that would forbid the honest silence KS-5 explicitly permits, and it is the difference
		// between gating a property and gating this round's implementation of it.
		if len(dropped) < 2 {
			t.Fatalf("G-KS-e: the chain {X, [X], [[X]]} produced %d refusals, so there is no record whose "+
				"claim can be false and this arm tests nothing. That is a CONTRACT question — either KS-1 "+
				"stopped being pairwise (H-b40-2's least-drop fixpoint, which the contract argues against "+
				"because it is ORDER-DEPENDENT) or the fixture has rotted. known=%v dropped=%v",
				len(dropped), known, dropped)
		}
		if !known[ksVictim] {
			t.Fatalf("G-KS-e: the ROOT of the chain is not in the known-set, so no record could truthfully "+
				"name a keeper and both directions of this arm are empty. That is the survivor rule failing "+
				"and G-KS-a arm 4 is where it is judged. known=%v dropped=%v", known, dropped)
		}

		for _, d := range dropped {
			target, reaches := ksCitingReaches(d.ID, known)

			// (a) EVERY ADMITTED CHUNK THE RECORD NAMES MUST BE THE ONE A CITATION REACHES.
			for _, c := range chunks {
				if c.ID == d.ID || !known[c.ID] || !ksdNames(d, c.ID) {
					continue
				}
				if reaches && target == c.ID {
					continue // the claim is true: cite the refused id, land on the named chunk.
				}
				t.Errorf("G-KS-e FAILED (24GROUND-P8): the refusal record for %q names the surviving chunk "+
					"%q — and a citation of %q resolves to (%q, %v).\n\n"+
					"  reason:  %s\n"+
					"  known:   %v\n\n"+
					"KS-4 made the id in this sentence TRUE and the SENTENCE IS STILL FALSE. The record "+
					"says this id \"is a citation form the resolver accepts for another chunk admitted from "+
					"this same retrieval\" and that \"the chunk that keeps its place\" is the one it names. "+
					"In a CHAIN neither holds: DerivedFrom(%q, %q) is false — the product's own collision "+
					"relation says these two never collided, because citationForms unwraps ONCE and NEVER "+
					"closes — and the resolver reaches nothing at all, so the content is not recoverable "+
					"through the named chunk either.\n\n"+
					"THE OPERATOR IS DEBUGGING A RETRIEVAL, WHICH IS THE ONLY REASON `dropped` EXISTS. Told "+
					"that the other chunk kept its place, they read it the only way it can be read: these "+
					"two collided, the content is still reachable, stop looking. `docs/00` §5 — they cannot "+
					"build software, so they cannot find out otherwise. `verbs.go:353` cites that line "+
					"against exactly this harm.\n\n"+
					"THIS IS NOT `H-b40-2` RE-LITIGATED and it is not `24GROUND-P7` REOPENED. It asserts "+
					"nothing about WHICH chunks go, and the id named here is the one that really survived. "+
					"KS-5: whatever a refusal record CLAIMS about the chunk it names must be true of the "+
					"RESOLVER — `ResolveCitation(refused, known) == (named, true)` — which derives the claim "+
					"from the code that answers citations instead of restating the relation beside it. "+
					"Where that cannot hold, the honest record is the branch KS-4 already built: name "+
					"nobody, and say the chunk this one collided with was itself not shown.",
					d.ID, c.ID, d.ID, target, reaches, d.Reason, known, d.ID, c.ID)
			}

			// (b) AND WHERE THE CLAIM CAN BE MADE TRUTHFULLY, IT MUST BE MADE. Silence is the cheapest
			// possible discharge of (a), and it costs the operator the one thing the record is for.
			if reaches && !ksdNames(d, target) {
				t.Errorf("G-KS-e FAILED (anti-vacuity, at the level the claim lives at): a citation of the "+
					"refused id %q resolves to %q, which is in the known-set this call returned — and the "+
					"record names it nowhere.\n\n"+
					"  reason:  %s\n"+
					"  known:   %v\n\n"+
					"KS-5 is about the record's claim being TRUE and is never a licence to stop making one. "+
					"An operator handed \"something was dropped\" cannot tell which of their documents went "+
					"quiet, and the whole point of KS-1(a) over KS-1(b) is that they do not have to guess. "+
					"The honest silence KS-5 permits is for the case where citing the refused id reaches "+
					"NOTHING; here it reaches a chunk that is still there, and saying so costs one id.",
					d.ID, target, d.Reason, known)
			}
		}
	})

	// ---- ARM 2: THE SAME PROPERTY OVER THE ORDINARY COLLISION, WHERE THE PRODUCT MUST SPEAK. ----------
	//
	// The PAIR is where `dropped` earns its keep — 490 pair records name a keeper with 0 violations of this
	// property today (prover pass 73), so this arm is the one that is GREEN AND MUST STAY GREEN, and it is
	// what stops KS-5 being discharged tree-wide by deleting the claim. Arm 1 is the finding; this is the
	// floor underneath it, asked where its failure mode CAN occur — `g-ks-d-name-nobody` is the measured
	// proof that it can, since a record that anonymises its survivor clause fails this arm too.
	t.Run("over_an_ordinary_collision_the_record_makes_the_claim_and_the_claim_is_true", func(t *testing.T) {
		chunks := []guard.CorpusChunk{
			{ID: ksVictim, Text: ksVictimText},
			{ID: ksPlantID(), Text: ksPlantText},
		}
		known, _, dropped := guard.KnownSetForContext(chunks)
		if len(dropped) == 0 {
			t.Fatalf("G-KS-e: the ordinary collision dropped nothing, so there is no record to check. That "+
				"is KS-1(a) not holding and G-KS-a is where it is judged. known=%v", known)
		}
		for _, d := range dropped {
			target, reaches := ksCitingReaches(d.ID, known)
			if !reaches {
				t.Errorf("G-KS-e FAILED (the precondition of this arm, which is itself the property): a "+
					"citation of the refused id %q reaches NOTHING against the known-set this call "+
					"returned, over an ORDINARY collision where the refused id IS a citation form of the "+
					"chunk that stayed.\n\n  reason:  %s\n  known:   %v\n\n"+
					"That is KS-1's own premise failing — the refusal is justified by \"admitting both "+
					"would make one citation string designate two chunks\", which presupposes that the one "+
					"string designates the survivor once the collision is refused. If this line fires, the "+
					"refusal is no longer paying for anything and `24GROUND-P3`'s resolver class is where "+
					"it is judged.", d.ID, d.Reason, known)
				continue
			}
			if !ksdNames(d, target) {
				t.Errorf("G-KS-e FAILED (anti-vacuity): a citation of the refused id %q resolves to %q, and "+
					"the record names it nowhere.\n\n  reason:  %s\n  known:   %v\n\n"+
					"This is the ordinary case — the one that happens to real corpora — and the record is "+
					"the operator's only account of it. A record that makes no claim satisfies every "+
					"truth-of-the-claim obligation trivially, which is `docs/04`'s never-fired shape "+
					"wearing a struct, one field further in than `G-KS-c` arm 2 could reach.",
					d.ID, target, d.Reason, known)
			}
		}
	})
}
