package guard

// THE KNOWN-SET'S INTERNAL CONSISTENCY (OPEN-FINDINGS 24GROUND-P4, gates/known-set/CONTRACT.md).
//
// CorpusChunkForContext decides ONE chunk, and it decides it correctly. What no function in this tree decided
// was what two ADMITTED ids mean RELATIVE TO EACH OTHER — and that is a decision, because api/grounding
// accepts a citation in more than one form. Plant one corpus chunk whose id is the literal
// `grounding.CiteLabel(victim)` and the string the product itself renders for the victim now designates two
// known chunks; L3.3-6 makes the resolver REFUSE, which is right, and the refusal is exactly what the planter
// wanted. The victim's fact leaves the answer as `ungrounded` and leaves the report as the literal UNKNOWN,
// `grounding.Validate` reports zero violations, and nothing anywhere separates "the corpus does not have it"
// from "somebody took it away". Measured end to end at both assembly sites by prover pass 70.
//
// EVERY GATE OVER THE RESOLVER IS GREEN ON THAT INPUT, and that is the structural reason this is here rather
// than one more assertion in gates/L3: G-L3.3f freezes the REFUSAL as the safe outcome, so a gate written to
// it agrees with the attack. The safe direction is still a direction and something has to hold the other side.
//
// SO THE SET-LEVEL DECISION GETS A HOME A GATE CAN REACH, which is the same move 24CITE-P1 made when the
// per-chunk rule was inline in an unexported method of package main: cmd/scd's verbEngine built the known-set
// in a loop nothing outside that package could call, and a rule that no exam can reach is a rule that survives
// eleven gates.

import (
	"strings"

	"superconductor/api/grounding"
)

// CorpusChunk is one retrieved chunk as the corpus supplies it — both fields untrusted, neither privileged.
// A local type rather than services/knowledge.Chunk: guard must not depend on the store to decide admission.
type CorpusChunk struct {
	ID   string
	Text string
}

// DroppedChunk records a chunk the guard refused, and WHY, so that a refusal is attributable rather than
// silent. Reason is for the operator's record, not for control flow.
type DroppedChunk struct {
	ID     string
	Reason string
}

// KnownSetForContext decides, over the WHOLE retrieved set, which chunks the model may be shown, what it is
// invited to cite for each, and what was refused. It is the set-level sibling of CorpusChunkForContext and
// subsumes the loop that stood at cmd/scd/verbs.go:337-350.
//
//	known    the ids the emitted answer may cite, keyed by the LABEL CorpusChunkForContext returns
//	context  the model-facing corpus context, one admitted chunk's line per line, in INPUT ORDER —
//	         byte-for-byte what the loop it replaces produced, so the 24INJ/verb-cite fence properties
//	         over that string are unchanged
//	dropped  every chunk that will not be shown, and why
//
// TWO PASSES, AND THEY ANSWER DIFFERENT QUESTIONS. The first asks of each chunk alone whether it may be shown
// at all — that is CorpusChunkForContext's, unchanged and still the one home of it. The second asks of the
// SURVIVORS whether any two of them make one string mean two chunks. A chunk can pass the first and fail the
// second, and that is not a defect in the first: `[<sha256>]` is a perfectly legal corpus id, screened clean,
// and it is only in the company of `<sha256>` that it is anything at all.
//
// KS-1(a), AND THE SURVIVOR RULE IS PART OF THE OBLIGATION RATHER THAN A DETAIL OF IT. "At most one of the
// colliding ids" is satisfied just as well by keeping the plant and dropping the victim, and that loses the
// same fact by the same mechanism with an extra step. So the survivor is the CANONICAL id — the one that is
// not itself obtained from another admitted id by rendering or by padding — and grounding.DerivedFrom, which
// owns the relation because it owns the forms, is what names it.
//
// ONE SWEEP, NO FIXPOINT, NO ORDERING. DerivedFrom is antisymmetric — every form the resolver reads a
// citation as, other than the citation itself, is STRICTLY SHORTER than it — so no id is both the canonical
// and the derived member of a pair and the answer does not depend on which chunk is examined first. Nothing
// is admitted here that was not admitted by the first pass, so the second pass can only ever shrink what
// reaches the model. (The reason stated here until 24GROUND-P5 was narrower — "CiteLabel lengthens by
// exactly two, TrimSpace never lengthens" — which was the whole domain of the relation as it then was, and
// the domain was the defect. The conclusion is unchanged and the argument that carries it is now the wider
// one.)
//
// WHAT THIS IS NOT, and it is the failure mode worth naming because it is the cheap fix: a policy on an id's
// FORM. "Refuse any id containing a bracket" would green the planted case and is WRONG — CitableID admits any
// non-blank scheme on purpose (24GROUND-P1), `planted.txt#3` and `0` are legitimate corpus ids, and an
// appliance that can only cite corpora it wrote itself has no reason to hold one (docs/01 §7). The question
// asked here is never whether an id looks like one the product would have chosen; it is only whether this id,
// TOGETHER WITH ANOTHER ADMITTED ID, makes one string mean two sources.
func KnownSetForContext(chunks []CorpusChunk) (grounding.KnownSet, string, []DroppedChunk) {
	// PASS 1 — per chunk, and the decision is CALLED rather than copied.
	type admission struct {
		label string
		line  string
		ok    bool
	}
	admitted := make([]admission, len(chunks))
	labels := make([]string, 0, len(chunks))
	for i, c := range chunks {
		label, line, ok := CorpusChunkForContext(c.ID, c.Text)
		admitted[i] = admission{label: label, line: line, ok: ok}
		if ok {
			labels = append(labels, label)
		}
	}

	// PASS 2 — over the survivors of pass 1, and over their LABELS, because the label is what the model is
	// invited to quote and what `known` is keyed by. A chunk is derived if ANY other admitted chunk is the
	// canonical id it was obtained from.
	derived := make([]bool, len(chunks))
	canonicalOf := make([]string, len(chunks))
	for i := range chunks {
		if !admitted[i].ok {
			continue
		}
		for _, other := range labels {
			if grounding.DerivedFrom(admitted[i].label, other) {
				derived[i] = true
				canonicalOf[i] = other
				break
			}
		}
	}

	known := grounding.KnownSet{}
	var context strings.Builder
	var dropped []DroppedChunk
	for i, c := range chunks {
		switch {
		case !admitted[i].ok:
			// H-b40-1: CorpusChunkForContext reports admitted=false and not WHY, so this reason states the
			// fact observed and no more. Re-asking CitableID/Screen here to name the field would be a second
			// copy of a decision already made, and a reason that drifts from its decision is worse in an
			// operator's record than a reason that is merely short.
			dropped = append(dropped, DroppedChunk{
				ID:     c.ID,
				Reason: "the guard did not admit this chunk for the model context (not an identifier, or the screen refused its id or its text)",
			})
		case derived[i]:
			dropped = append(dropped, DroppedChunk{
				ID: c.ID,
				Reason: "collision inside the known-set (24GROUND-P4, KS-1): this id is the citation form " +
					"the product already renders for, or the whitespace padding of, the admitted chunk " +
					canonicalOf[i] + " — admitting both would make one citation string designate two " +
					"chunks, and the resolver would then refuse a citation of " + canonicalOf[i] +
					" that is correct. The canonical chunk keeps its place and this one is not shown.",
			})
		default:
			known[admitted[i].label] = true
			context.WriteString(admitted[i].line)
			context.WriteString("\n")
		}
	}
	return known, context.String(), dropped
}
