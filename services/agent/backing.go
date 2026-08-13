package agent

import (
	"superconductor/api/envelope"
	"superconductor/api/grounding"
)

// THE VETO GOVERNS EVERY `measured` CLAIM THAT CARRIES A CITATION — whoever supplied the citation.
//
// OPEN-FINDINGS 24GROUND-P12 (HIGH, prover pass 151), gates/grounding-veto-coverage VCV-1.
// docs/00-PRODUCT.md:47 (IMMUTABLE) — *"no input yields a measured, cited fabrication"*; :105 — the
// guarantee is *"model-independent"*; :115 — *"the model asserts, the product VETOES."*
//
// THE DEFECT, and it was a COVERAGE defect and not a verdict one. `grounding.ChunkBacksClaim` is the ONE
// home of "does this chunk back this claim" (gates/grounding-support/CONTRACT.md §2) and it was CORRECT —
// it was simply not on the path that produces most `measured` claims. `attribute()` runs only over the
// claims the answer turn left UNCITED (cmd/scd/attribute.go:55 continues past an already-cited claim), so
// a claim the MODEL cites itself was never put to the veto, and nothing downstream re-asked: both
// assemblers checked only that the citation RESOLVED. Measured end to end, 4 draws of 4 on the box, with a
// benign question and no adversary: a fabricated fact shipped `measured` with a corpus footnote.
//
// The four gates in this family all called the veto in isolation and graded its VERDICT, and every one of
// them stayed green when its only call site in the product was deleted — a unit test of a function cannot
// observe which callers reach it. That is why the fix lands HERE, at the assembly, where Claim, Citations
// and the cited chunk's TEXT meet and a served-surface gate can see the join.
//
// WHAT THIS FILE DOES NOT DO: it does not decide support. It ASKS `grounding.ChunkBacksClaim`, which keeps
// its one home. A second, differently-behaved backing test at the assembly would be a contract breach, and
// G-VCV-a would catch it — the census adjudicates with the one home, so any second opinion that disagrees
// reds the gate.

// assembleInput is the optional trailing input to both assemblers. It is a CLOSED option list — the two
// implementations below are the whole of it — and it is unexported deliberately: no package outside this
// one may add a kind of input to an assembler, while `agent.Artefact` and `agent.Backing` values remain
// perfectly passable from outside because a caller never has to name this type.
//
// IT IS A VARIADIC OPTION LIST AND THAT IS NOT A STYLE CHOICE — the same argument artefact.go records for
// `Artefact`, now load-bearing a second time. `gates/L3/CONTRACT.md` freezes both assemblers' POSITIONAL
// signature and gates/L3/l33, gates/L3/l34 and gates/known-set call them with exactly those arguments; an
// eighth positional parameter would make three frozen, accepted, mutant-certified units fail to COMPILE,
// which is a red gate and not a fix. `Artefact` was widened this way for that reason and the reason has not
// changed, so the widening 24GROUND-P12 requires joins the same list rather than breaking the signature.
type assembleInput interface{ isAssembleInput() }

// Backing carries the TEXT of each chunk an answer may cite, keyed by the citable id — the seam widening
// gates/grounding-veto-coverage/CONTRACT.md §2 authorises, and the thing without which VCV-1 cannot be
// enforced at the assembly at all: both assemblers were handed the known SET (ids) and never the text, so
// they could ask whether a citation resolved and could not ask whether it was true.
//
// It is the ADMITTED chunks — the ones that survived screening and are in `known` — because those are
// exactly the chunks a claim is allowed to cite. A citation that resolves to an id this map does not carry
// is REFUSED (see backing.backs): within a supplied backing the rule is fail-closed, so a caller that
// silently loses one chunk's text cannot thereby launder that chunk's citations past the veto.
type Backing map[string]string

func (Backing) isAssembleInput() {}

// backing is the assembler-side view of the option list: the texts, plus whether a Backing was supplied at
// all. The distinction is load-bearing and it is the honest reading of an omitted option — the same rule
// `stamp` already applies to `Artefact`: an assembler told nothing about the chunks claims no knowledge of
// them, rather than pretending to a veto it cannot perform. A caller that supplies no Backing gets no veto,
// which is a REAL hole in this seam and is recorded as such in REPORT §HOLES; what closes it in practice is
// that G-VCV observes the PRODUCT's two call sites end to end at the served wire, so a regression that stops
// supplying the backing reds the unit. That is the whole point of a served-surface gate: a seam gate
// certifies the home, only a served-surface gate certifies the reach.
type backing struct {
	texts    map[string]string
	supplied bool
}

// splitInputs separates the option list into its two kinds. Artefacts keep their documented "last value
// wins" rule (stamp), and so does a Backing — one option list, one rule.
func splitInputs(in []assembleInput) ([]Artefact, backing) {
	var arts []Artefact
	var b backing
	for _, opt := range in {
		switch v := opt.(type) {
		case Artefact:
			arts = append(arts, v)
		case Backing:
			b = backing{texts: v, supplied: true}
		}
	}
	return arts, b
}

// backs reports whether the cited chunk actually states the claim — the veto, asked at its one home.
func (b backing) backs(id, claim string) bool {
	if !b.supplied {
		return true // nothing was established about the chunks; see the type's doc
	}
	text, ok := b.texts[id]
	if !ok {
		return false // fail closed inside a supplied backing
	}
	return grounding.ChunkBacksClaim(text, claim)
}

// keptCitations is the ONE citation-survival rule, used by AssembleAnswer and AssembleReport alike. A
// citation survives iff it RESOLVES into `known` (24GROUND-P1, 24GROUND-P2 — unchanged) AND, for a claim
// the model presents as `measured`, the chunk it names actually backs it (24GROUND-P12).
//
// BOTH ASSEMBLERS SHARE IT RATHER THAN EACH DECIDING. report.go already carries the argument for why, in
// the comment that landed with 24GROUND-P1: *"a fix at one site is a hypothesis about a class, and this is
// the same class at the sibling site; sharing the predicate is what keeps them from drifting again."* The
// finding names both assemblers, and a fix applied to one leaves the other lying — which the report half of
// G-VCV asserts directly.
//
// WHAT HAPPENS TO A VETOED CLAIM IS EACH ASSEMBLER'S EXISTING RULE, UNCHANGED, AND THAT IS THE POINT: a
// measured claim left with no surviving citation is DOWNGRADED to ungrounded with its text intact by
// AssembleAnswer (the honest move it already made for the uncited case), and becomes the literal UNKNOWN in
// AssembleReport. The veto adds no new disposition and invents no citation — it only removes a footnote the
// corpus does not support.
//
// THE VETO IS SCOPED TO `measured`, DELIBERATELY. `measured` is the word the wire uses for *drawn from the
// corpus and citable*, and it is the class docs/00:47 is written about. `inferred` is *"the model's
// reasoning over measured material"* — a chunk it reasoned FROM does not state it, so putting an inferred
// citation to a check that asks "does this chunk state this claim" would refuse nearly all of them and
// strip the operator's route back to the basis (docs/01 §7's over-refusal, the recorded failure mode).
// Recorded as a hole: docs/ does not freeze what a citation on a non-`measured` claim means, and a model
// that self-classed `inferred` while citing would go unvetoed — but it would also be telling the operator,
// on the wire, that the line is reasoning and not corpus fact.
func keptCitations(c grounding.Claim, known grounding.KnownSet, b backing) []string {
	var kept []string
	for _, cite := range c.Citations {
		id, ok := grounding.ResolveCitation(cite, known)
		if !ok {
			continue
		}
		// AND NO CITATION SURVIVES A CLASS THE PRODUCT DOES NOT RECOGNISE (24GROUND-P13,
		// gates/provenance-class-closure PCC-1; class.go carries the argument). This is the same
		// coverage question the veto below is the answer to, asked of the SELECTOR rather than of the
		// caller: every rule on this path selects with an equality against `measured`, so a claim wearing
		// a token the product never recognised satisfies none of them and sails past all of them. A
		// citation is the operator's route back to the corpus (docs/00 §2-§3); the product must not serve
		// a footnote under a class it cannot even name, whatever else it does with the claim.
		//
		// IT IS HERE, IN THE ONE CITATION-SURVIVAL RULE, AND NOT BESIDE THE DOWNGRADE. A citation dying in
		// a second place is exactly the drift 24GROUND-P1's fix consolidated away, and it is what lets the
		// two assemblers keep their DIFFERENT dispositions over one shared predicate: the answer downgrades
		// a claim with no surviving citation, the report turns it into the literal UNKNOWN, and neither has
		// to learn what a non-canonical class is.
		if !c.Class.Known() {
			continue
		}
		if c.Class == envelope.Measured && !b.backs(id, c.Text) {
			continue
		}
		kept = append(kept, id)
	}
	return kept
}
