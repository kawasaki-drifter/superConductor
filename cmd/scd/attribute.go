package main

import (
	"context"
	"strings"

	"superconductor/api/envelope"
	"superconductor/api/grounding"
	"superconductor/services/agent"
	"superconductor/services/knowledge"
)

// The SECOND turn that upgrades an uncited claim — the F1 half of 24GROUND-P2, operator-sanctioned
// 2026-08-11, REDESIGNED 2026-08-27 (W1, the architecture review docs/00-PRODUCT.md §6 records).
//
// THE ORIGINAL DEFECT (measured, REPORT-24GROUND-P2-builder.md): the ANSWER turn returns the correct
// fact but ~half the time omits the citation and self-classes `ungrounded`, because guard.Spotlight
// mints a fresh per-call fence token per chunk (24INJ-P2), so every /v1/ask is a different prompt and
// the model's cite decision is not robust to it. That half still needs a second look at an uncited
// claim — this file is still where that look happens.
//
// WHAT USED TO HAPPEN HERE AND WHY IT IS GONE. A generative "attribution turn" showed the bound model
// every admitted passage, numbered, and asked which one states the claim, or NONE. The principle it
// rested on — provenance must be the MODEL's OWN assertion, never the product's own choice of a chunk
// the veto liked — was defended twice and was WRONG: the NLI veto is the certificate regardless of who
// nominated the chunk, so asking a generator to nominate one added a SELECTOR with no matching safety
// benefit. And that selector was measurably unsafe on its own terms: listwise index-picking by a small
// model is a documented position- and count-biased, non-deterministic operation (lost-in-the-middle;
// MCQ selection bias) — measured as 24GROUND-P33's direct cause (a bare, low-salience table row lost
// the selection race regardless of what text it carried), and measured again independently as
// docs/00 §6's 2026-08-27 finding: three IDENTICAL requests for the same question returned three
// DIFFERENT claims, one of which flatly denied a fact the corpus states. Class and citation must be
// deterministic (docs/00 §6's invariant: "refusal is a SYSTEM property, never a GENERATOR utterance");
// a generative selector in that path cannot deliver that, no matter how it is prompted.
//
// THE REPLACEMENT: argmax over per-candidate NLI. attributeCandidate below asks the SAME cross-encoder
// the SAME question — does this ONE candidate back this claim — independently for EVERY admitted
// chunk, and the highest-scoring candidate above the calibrated threshold is the citation. No candidate
// ever sees another, so there is no LIST to be positioned within or counted against: per-pair judgment
// eliminates the position/count bias BY CONSTRUCTION, not by prompting around it. ONNX inference plus
// argmax over floats is deterministic — the same inputs produce the same ranking, every time, on this
// process or a fresh one.
//
// THE VETO IS UNCHANGED. api/grounding.ChunkEntailmentScore is the SAME sentence/line decomposition
// and the SAME numericGuard/denialGuard/contradiction conditions ChunkBacksClaim already enforces,
// merely reporting the score each condition would have thresholded rather than a bool — see its own
// doc comment for the exact equivalence. This file does not decide support; it ranks candidates by a
// support test that lives in exactly the one place it always has.
//
// RESIDUAL, RECORDED, NOT SILENTLY ACCEPTED (docs/00 §6, W1's own note): argmax can cite a chunk the
// generator's phrasing did not draw from — the model asserts a claim, and the product independently
// finds which admitted chunk best supports THAT TEXT, which need not be the chunk the model was
// "thinking of". This is not laundering (the veto still runs, on the argmax winner, before any
// citation attaches) but it IS a real change in what "citation" asserts: not "the model named this
// source" but "this source, and no other admitted one, backs this exact claim text". Mitigation is
// provisioning-time conflict detection (W2) for the one case this actually matters — a corpus holding
// CONFLICTING values under one key, where argmax's silence about which the model meant is a real gap —
// not a reintroduced generative selector.
//
// 24GROUND-P34 (filed after W1's own AC1 measurement): attribute() USED TO run only on a claim the
// answer turn left uncited (`len(c.Citations) == 0`) — inherited, unexamined, from the deleted
// generative turn. That precondition put the answer turn's own FIRST-PASS self-citation decision
// inside the trust path: measured, 8 identical requests, byte-identical claim text, 4 `measured` / 4
// `ungrounded` — with retrieval and the entailer BOTH proven deterministic for the exact same input.
// The only stage left that could vary was the answer turn itself deciding, non-deterministically,
// whether to self-cite at all — and when it did, right or wrong, this file deferred to that decision
// instead of ever running argmax. `docs/00 §6`'s own words indict this precisely: *"it cannot
// originate 'the corpus does not provide this'"* — but a generator that silently declines to self-cite
// has vetoed a verified span by omission, and one that self-cites has originated provenance either way.
//
// THE FIX IS A CONDITION CHANGE, NOT A NEW MECHANISM: attribute() now runs argmax on EVERY claim,
// unconditionally, and DISCARDS whatever citation the answer turn self-supplied — the winning
// candidate (if any) is always the product's own, independently-computed finding, never the
// generator's. This is not the veto-fallback `24GROUND-P28` forbids: fallback was the product
// retrofitting a citation onto a claim the model had declined to source, choosing among candidates a
// SEPARATE, competing generative assertion had already picked over. After W1 there IS no competing
// generative assertion — argmax-over-NLI is the ONE attribution mechanism, asked identically whether
// the answer turn self-cited or not, so there is nothing here to "fall back" to instead of.
func (e *verbEngine) attribute(ctx context.Context, model agent.Model, proposed []proposedClaim, admitted []knowledge.Chunk, contextText string) []proposedClaim {
	if len(admitted) == 0 {
		return proposed
	}
	for i := range proposed {
		c := &proposed[i]
		if strings.TrimSpace(c.Text) == "" {
			continue // nothing to attribute
		}
		id, ok := attributeByArgmax(admitted, c.Text)
		if !ok {
			c.Citations = nil // 24GROUND-P34: discard any first-pass self-citation — argmax found no
			// admitted chunk that backs this claim, so the answer turn's own guess does not survive
			// either, whatever it was.
			continue
		}
		// The winning chunk's own entailment score cleared the calibrated threshold, so the citation
		// is the veto's finding, not an assertion the product is taking on faith — and not the
		// generator's either: whatever the answer turn self-proposed here is OVERWRITTEN, per
		// 24GROUND-P34, not merely supplemented. NOT laundering: nothing here picks a chunk BEFORE
		// asking whether it backs the claim (24GROUND-P28's shape) — every candidate was asked,
		// independently, and only the strongest surviving answer is used.
		c.Citations = []string{id}
		c.Class = string(envelope.Measured)
	}
	return proposed
}

// attributeByArgmax is THE replacement for the deleted generative attribution turn (W1). For every
// admitted chunk it scores grounding.ChunkEntailmentScoreWithFallback(backingTextOf(c), claim) — the
// SAME premise choice (the enclosing section, falling back to the chunk's own text on truncation,
// 24ENTAIL-P3) the self-citation veto path already uses via services/agent/backing.go — and returns
// the id of the HIGHEST-scoring chunk, if that score clears grounding.CalibratedThreshold. No
// candidate clears it → ("", false): an honest refusal, never a guess.
//
// DETERMINISTIC BY CONSTRUCTION: no model call, no prompt, no reply to parse. The same admitted set
// and the same claim text always produce the same ranking, because ONNX inference over one (premise,
// hypothesis) pair at a time has no notion of "the other candidates" to be biased by — which is
// exactly what a listwise, numbered-passage prompt to a generator could never guarantee.
func attributeByArgmax(admitted []knowledge.Chunk, claim string) (string, bool) {
	bestID := ""
	bestScore := 0.0
	for _, c := range admitted {
		bt := backingTextOf(c)
		score, _ := grounding.ChunkEntailmentScoreWithFallback(bt.Primary, bt.Fallback, claim)
		if score > bestScore {
			bestScore = score
			bestID = c.ID
		}
	}
	if bestScore >= grounding.CalibratedThreshold {
		return bestID, true
	}
	return "", false
}

// The VETO — "does the chunk actually back this claim" — lives in api/grounding.ChunkBacksClaim /
// ChunkEntailmentScore, its ONE reachable home (gates/grounding-support, 24GROUND-P4). It used to be an
// unexported lexical-overlap check here in package main, where no gate could see it admit a measured
// contradiction.
