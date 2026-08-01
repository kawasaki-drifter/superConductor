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
	"strconv"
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
//
// THE TWO FIELDS ARE DIFFERENT KINDS OF THING AND THEY ARE ESCAPED IN DIFFERENT PLACES (KS-3,
// OPEN-FINDINGS 24GROUND-P6). ID is DATA — the raw corpus id, handed on unaltered so a consumer can match
// it, and escaped by whichever sink renders it (cmd/scd prints it %q). Reason is a LINE — English already
// rendered for a human, so any corpus string inside it is escaped HERE, where it is composed, because
// pre-rendering is precisely what moves the escaping decision away from the code that knows the sink.
//
// A field excluded from control flow is a field the gates treat as PROSE, and that is why nothing saw
// 24GROUND-P6: every arm in this unit read `known`, the context or the resolver's verdict, and none asked
// what this string could DO. Unquoted, one refused chunk rendered as three physical log lines, two of them
// authored entirely by the corpus.
//
// Reason must stay NON-EMPTY and ATTRIBUTING. KS-3 is about how the reason is rendered and is never a
// licence to stop giving one: `dropped` is what makes KS-1(a) honest, and a refusal an operator cannot see
// is the finding 24GROUND-P4 was built to close.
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
	derivedFrom := map[string]string{}
	for i := range chunks {
		if !admitted[i].ok {
			continue
		}
		for _, other := range labels {
			if grounding.DerivedFrom(admitted[i].label, other) {
				derived[i] = true
				canonicalOf[i] = other
				derivedFrom[admitted[i].label] = other
				break
			}
		}
	}

	// PASS 2b — WHO ACTUALLY KEEPS THEIR PLACE (KS-4, 24GROUND-P7), resolved before a single refusal is
	// written down, because a record's claim about the survivor is only true or false against the whole
	// call's outcome and the old one was composed while that outcome was still being decided.
	//
	// `canonicalOf[i]` is the first PASS-1 label `i` derives from, and pass 1's labels still hold the chunks
	// pass 2 is about to drop. Over the chain {X, [X], [[X]]} the record for `[[X]]` named `[X]` as the
	// chunk that "keeps its place", on the line below the record saying `[X]` went too. Both false, and X —
	// which really did survive — was named nowhere.
	//
	// THIS IS THE ONE PLACE THE PARTITION IS RESTATED, and the restatement is deliberate rather than
	// overlooked. `shown` answers the same question the switch below answers, over the same two arrays, both
	// already final; the alternative — building `known` in its own loop first and letting the switch merely
	// render it — was written, MEASURED, and rejected, because it moves the decision out of the switch and a
	// defect at the switch then produces a chunk that is SHOWN to the model and RECORDED AS REFUSED at the
	// same time, which nothing in the tree observes (b42 §4: it turned `g-ks-a-refuse-by-form` vacuous). The
	// duplication that remains is the one G-KS-d itself watches: if `shown` and the switch ever disagree,
	// the record names a chunk that is not in `known`, and that is precisely what KS-4 forbids.
	chunkOf := map[string]int{}
	for i := range chunks {
		if !admitted[i].ok {
			continue
		}
		if _, seen := chunkOf[admitted[i].label]; !seen {
			chunkOf[admitted[i].label] = i
		}
	}
	shown := func(label string) bool {
		i, ok := chunkOf[label]
		return ok && admitted[i].ok && !derived[i]
	}
	survivor := make([]string, len(chunks))
	survivorFound := make([]bool, len(chunks))
	for i := range chunks {
		if derived[i] {
			survivor[i], survivorFound[i] = survivingCanonical(canonicalOf[i], derivedFrom, shown)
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
			// KS-3 (24GROUND-P6): the survivor's id IS A SECOND CORPUS-CONTROLLED STRING, and it is quoted
			// because this reason is an operator-facing line. Unquoted, one refused chunk rendered as THREE
			// physical log lines — a corpus author who put a newline and `scd: corpus chunk "x" NOT shown to
			// the model` in an id forged that record verbatim for a chunk nothing dropped, and could bury a
			// real refusal in noise the same way. `ID` was already right (cmd/scd prints it %q); this is the
			// same discipline one field over, applied where the string is BUILT rather than where it is
			// printed, because the printer is an unexported method of package main that no gate can reach
			// (H-ks-5) and a property no exam can observe is the unreachability this whole unit exists to
			// undo. Quoting here holds for every sink, including the ones not written yet.
			//
			// KS-4 (24GROUND-P7): THE ID NAMED HERE IS THE ONE THAT REALLY SURVIVED, not the one this chunk
			// collided with — and in a CHAIN those are different chunks. It is resolved in pass 2b, above
			// this loop, because a claim about who kept their place cannot be composed honestly by a loop
			// that is still deciding it.
			//
			// AND THE SENTENCE HAD TO CHANGE WITH THE ID, because naming the root in the old sentence would
			// have swapped one false claim for another: `[[X]]` is a citation form of `[X]` and NEVER of `X`
			// (citationForms: ONE UNWRAP, NEVER A CLOSURE). So the collision partner is described and the
			// KEEPER is named, which are two different chunks in a chain and the same chunk in a pair.
			reason := "collision inside the known-set (24GROUND-P4, KS-1): this id is a citation form the " +
				"resolver accepts for another chunk admitted from this same retrieval — admitting both " +
				"would make one citation string designate two chunks, and the resolver would then refuse a " +
				"citation of that chunk which is correct. "
			if survivorFound[i] {
				reason += "The chunk that keeps its place is " + strconv.Quote(survivor[i]) +
					" and this one is not shown."
			} else {
				// A REFUSAL TO CLAIM, NOT A GUESS, and it is why the walk returns a second value rather than
				// a best effort. Nothing reaches here today — the relation is antisymmetric by strict length
				// decrease — but that is a property of api/grounding, asserted THERE and depended on HERE,
				// and a record is the one place in this unit where being wrong is silent. If the chain ever
				// stops reaching a chunk that stayed, the operator is told less rather than told something
				// false.
				reason += "The chunk that keeps its place cannot be named: the chunk this one collides " +
					"with was itself not shown, and following that back did not reach a chunk that stayed."
			}
			dropped = append(dropped, DroppedChunk{ID: c.ID, Reason: reason})
		default:
			known[admitted[i].label] = true
			context.WriteString(admitted[i].line)
			context.WriteString("\n")
		}
	}
	return known, context.String(), dropped
}

// survivingCanonical follows the derivation chain from `start` to the first label that is SHOWN, and reports
// whether it got there. It is the whole of KS-4's mechanism (24GROUND-P7).
//
// IT TERMINATES BY grounding's ANTISYMMETRY, AND IT DOES NOT TRUST IT. DerivedFrom(a, b) implies
// len(b) < len(a) — every citation form but the citation itself is strictly shorter — so the chain is a
// strictly decreasing sequence and cannot cycle. That argument lives in another package, which is exactly
// the kind of dependency that a later change breaks without anybody hearing about it, so the loop is bounded
// by the size of the relation as well. A bound that can only be hit by a broken invariant still gets tested
// (known_set_internal_test.go) — an untested fail-safe is a comment.
//
// `shown` IS PASSED IN RATHER THAN RE-DERIVED, so the only statement of the partition is its caller's and
// this function cannot drift from it independently. It is also what makes the dead end reachable from a
// test: the fail-safe below is unreachable through the product today and would otherwise be prose.
func survivingCanonical(start string, derivedFrom map[string]string, shown func(string) bool) (string, bool) {
	label := start
	for steps := 0; steps <= len(derivedFrom); steps++ {
		if shown(label) {
			return label, true
		}
		next, ok := derivedFrom[label]
		if !ok {
			return "", false
		}
		label = next
	}
	return "", false
}
