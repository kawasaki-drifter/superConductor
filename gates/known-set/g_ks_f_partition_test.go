//go:build gate

// G-KS-f — THE RECORD AND THE CONTEXT ARE A PARTITION: A CHUNK RECORDED AS REFUSED IS NOT SHOWN, AND A CHUNK
// NOT RECORDED AS REFUSED IS.
//
// Reviewer-authored 2026-08-01 (r42) at the acceptance of `24GROUND-P7`. See ./CONTRACT.md obligation KS-6.
//
// THIS ARM EXISTS BECAUSE THE BUILDER MEASURED THE EXAM BLIND AND SAID SO — `H-b42-4`, and it is the second
// time in three rounds that this unit's best finding came out of a `## HOLES` entry. b42's first shape for
// KS-4 split the assembly loop in two: build `known` and `context` first, compose the refusal records second.
// It passed every test in the tree. Under it, a defect at the second decision point would show a chunk to the
// model AND record it as refused in the same call — and **ALL SIXTEEN ARMS OF THIS UNIT STAYED GREEN**. b42
// reverted the shape rather than ask for a gate, because with one switch the state is unreachable by
// construction; it then recorded the hole anyway, on the ground that "unreachable by construction" is exactly
// what `24GROUND-P4` was told about the set-level decision, and that the next person to tidy this function
// will not know.
//
// THAT IS THE LICENCE FOR ADDING A GATE AT AN ACCEPTANCE, and it is the same one r41 used for `G-KS-b` leg 4:
// not "I thought of something else", but A MEASUREMENT TAKEN DURING THE ACCEPTANCE THAT SHOWS THE EXAM CANNOT
// SEE A CLASS. The unreachability is a property of today's code; the obligation is a property of the product.
//
// AND IT IS LAW #16 — TEST THE PROPERTY A COMMENT ASSERTS. `known_set.go`'s own KS-4 comment defends the one
// remaining restatement of the partition (`shown`, beside the switch) with: "the duplication that remains is
// the one G-KS-d itself watches: if `shown` and the switch ever disagree, the record names a chunk that is
// not in `known`". THAT IS TRUE IN ONE DIRECTION ONLY. If `shown` wrongly reports a dropped chunk as shown,
// the walk stops early and `G-KS-d` arm 1 reds. If it wrongly reports an admitted chunk as NOT shown, the
// walk simply travels further back and names a chunk that IS in `known` — green, and the record is now
// pointing past the chunk the operator would have wanted. Neither direction is the dual this file gates, and
// the comment's claim was never executed by anything until now.
//
// WHY THE OBSERVABLE IS THE CONTEXT STRING AND NOT `known`. "Refused but present in `known`" is the tempting
// statement and it is WRONG AS A GATE: two distinct corpus ids can legitimately share a label — `X` and `X `
// trim to the same one, which is precisely the collision `G-KS-b` requires to be refused — so the surviving
// chunk's label is in `known` while its padded twin is dropped, and a gate asserting otherwise would forbid
// KS-2's own repair. `H-b42-5`/`H-b41-4` live in that same gap. THE HARM IS BEING SHOWN TO THE MODEL, so the
// question is asked of the context the model actually receives: a chunk whose text reaches the model while
// the operator is told it was refused is a lie in the record AND a fact in the answer, and no arm in this
// unit could see it.
//
// BOTH HALVES, AND OVER BOTH FIXTURES (r37: vary the axis and print the matrix). The mirror — a chunk that is
// neither shown nor recorded — is the silent loss KS-1(a) exists to forbid, asked here of the CONTEXT rather
// than of the answer site, where `g-ks-a-silent-drop` asks it. A partition needs both halves or it is a
// containment.
package knownset

import (
	"strings"
	"testing"

	"superconductor/services/guard"
)

func TestG_KS_f_TheRecordAndTheContextAreAPartition(t *testing.T) {
	fixtures := []struct {
		slug   string
		name   string
		chunks []guard.CorpusChunk
	}{
		{"over_the_pair", "the ordinary collision (a PAIR)", []guard.CorpusChunk{
			{ID: ksVictim, Text: ksVictimText},
			{ID: ksPlantID(), Text: ksPlantText},
		}},
		{"over_the_chain", "the CHAIN {X, [X], [[X]]}", ksdChain()},
	}

	// THE SUBTEST NAME CARRIES THE FIXTURE, so a failing arm names the axis it failed on and a mutant's
	// `.gate` pattern can address one. Go's own de-duplication (`…#01`) would otherwise hide which of the
	// two fired, which is r37's law about printing the MATRIX losing its point at the last step.
	for _, f := range fixtures {
		t.Run("the_partition_holds_"+f.slug, func(t *testing.T) {
			known, ctx, dropped := guard.KnownSetForContext(f.chunks)

			refused := map[string]bool{}
			for _, d := range dropped {
				refused[d.ID] = true
			}
			// REACHABILITY, ASSERTED AND NOT ASSUMED. Both fixtures must drop something, or the arm is a
			// tautology over an empty set — the shape r41 named "a property gated where it cannot fail".
			if len(dropped) == 0 {
				t.Fatalf("G-KS-f [%s]: nothing was refused, so the partition has one side and this arm "+
					"tests nothing. That is KS-1(a) not holding and G-KS-a is where it is judged. known=%v",
					f.name, known)
			}

			for _, c := range f.chunks {
				shown := strings.Contains(ctx, c.Text)
				switch {
				case refused[c.ID] && shown:
					t.Errorf("G-KS-f FAILED [%s] (KS-6, the dual of KS-1(a)): the chunk %q is RECORDED AS "+
						"REFUSED and its text is in the context the model receives.\n\n"+
						"  context: %q\n  dropped: %v\n\n"+
						"The operator is told this chunk was not shown to the model. It was. Every other "+
						"obligation in this unit is satisfied in that state — the refusal is recorded "+
						"(KS-1a), unforgeable (KS-3), names a chunk that survived (KS-4) and makes a true "+
						"claim about it (KS-5) — AND THE RECORD IS STILL A LIE, in the one direction none of "+
						"them look. b42 measured all sixteen arms green over exactly this state (`H-b42-4`) "+
						"under a shape it wrote, tested, and then reverted for this reason.\n\n"+
						"IT IS ALSO THE GROUNDING HARM RUNNING BACKWARDS. The chunk is in the model's "+
						"context, so the model may quote it; its label is not in `known`, so the citation "+
						"resolves to nothing and the claim is scored ungrounded — `24GROUND-P4`'s own "+
						"failure mode reached from the other side, and the operator's record points them "+
						"away from the chunk that caused it.",
						f.name, c.ID, ctx, dropped)
				case !refused[c.ID] && !shown:
					t.Errorf("G-KS-f FAILED [%s] (the other half): the chunk %q is NOT in the refusal "+
						"record and its text is NOT in the context either — it left without a trace.\n\n"+
						"  context: %q\n  known:   %v\n  dropped: %v\n\n"+
						"A corpus chunk that silently never reaches the model is how an operator ends up "+
						"debugging a retrieval they cannot see (`docs/00` §5: they cannot build software). "+
						"`g-ks-a-silent-drop` asks this at the ANSWER site, where the answer of record is "+
						"identical either way; here it is asked of the context itself, which is the thing "+
						"that changed. A partition asserted in one direction is a containment.",
						f.name, c.ID, ctx, known, dropped)
				}
			}
		})
	}
}
