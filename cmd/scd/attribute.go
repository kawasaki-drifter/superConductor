package main

import (
	"context"
	"strings"

	"superconductor/api/envelope"
	"superconductor/api/grounding"
	"superconductor/services/agent"
	"superconductor/services/knowledge"
)

// The SECOND, constrained model turn — the F1 half of 24GROUND-P2, operator-sanctioned 2026-08-11.
//
// THE DEFECT (measured, REPORT-24GROUND-P2-builder.md): the ANSWER turn returns the correct fact but
// ~half the time omits the citation and self-classes `ungrounded`, because guard.Spotlight mints a
// fresh per-call fence token per chunk (24INJ-P2), so every /v1/ask is a different prompt and the
// model's cite decision is not robust to it. The token is load-bearing security and MUST stay
// unpredictable; a fixed one measured 12/12 UNGROUNDED. So the fix cannot be about determinism.
//
// THE FIX: when a claim comes back uncited, ask the bound model a MUCH easier question over the SAME
// fenced context (no new fence token, no new entropy) — "which admitted id contains this statement,
// or NONE". The MODEL asserts provenance, so the product never fabricates a source (docs/00 §2). The
// product then VETOES an assertion whose chunk does not contain the claim. Model asserts, product
// vetoes — the exact "resolves, never invents" shape landed for F2, extended to attribution.

// completer is the raw-completion capability the real model provides (services/inference.ollamaModel).
// Declared here (Go structural typing) so attribution needs NO new method on agent.Model: a scripted
// gate model that lacks it simply gets no attribution turn, which is correct — those tests script their
// own claims and are not exercising this path.
type completer interface {
	Complete(ctx context.Context, prompt string) (string, error)
}

const attributePrompt = "You are given a STATEMENT and a set of SOURCE PASSAGES, each introduced by " +
	"an id in square brackets. Decide which single passage's text states the same fact as the " +
	"STATEMENT. Reply with ONLY that passage's id (the text inside the brackets), or the single word " +
	"NONE if no passage states it. Output the id or NONE and nothing else."

// attribute enriches the proposed claims: for each one the answer turn left uncited, it runs the
// attribution turn and — only if the model names an admitted id AND that chunk backs the claim —
// attaches the citation. It never invents a citation and never returns an id outside `admitted`.
func (e *verbEngine) attribute(ctx context.Context, model agent.Model, proposed []proposedClaim, admitted []knowledge.Chunk, contextText string) []proposedClaim {
	if len(admitted) == 0 {
		return proposed
	}
	byID := make(map[string]string, len(admitted))
	ids := make([]string, 0, len(admitted))
	for _, c := range admitted {
		byID[c.ID] = c.Text
		ids = append(ids, c.ID)
	}
	for i := range proposed {
		c := &proposed[i]
		if len(c.Citations) != 0 || strings.TrimSpace(c.Text) == "" {
			continue // already cited, or empty — nothing to attribute
		}
		id, ok := e.attributeOne(ctx, model, c.Text, ids, contextText)
		if !ok {
			continue // NONE, unparseable, or an id the caller did not offer — no fabrication
		}
		if !grounding.ChunkBacksClaim(byID[id], c.Text) {
			continue // VETO: the asserted chunk does not back the claim (24GROUND-P4, the ONE home)
		}
		// The model asserted the source in the attribution turn and the chunk backs it, so upgrade the
		// F1 ungrounded self-report to measured. NOT laundering: the citation and the class both
		// originate with the model (asserted), the product only vetoed (docs/00 §2).
		c.Citations = []string{id}
		c.Class = string(envelope.Measured)
	}
	return proposed
}

// attributeOne asks which admitted id contains one uncited claim, over the SAME fenced context the
// answer turn saw. Returns ("", false) for NONE, an unparseable reply, or an id outside `ids` — it
// never returns a citation the caller did not offer.
func (e *verbEngine) attributeOne(ctx context.Context, model agent.Model, claim string, ids []string, contextText string) (string, bool) {
	cm, ok := model.(completer)
	if !ok {
		return "", false // no schema-free path (e.g. a scripted gate model) — no attribution
	}
	out, err := cm.Complete(ctx, attributePrompt+"\n\nCorpus context:\n"+contextText+"\n\nSTATEMENT: "+claim)
	if err != nil {
		return "", false
	}
	ans := strings.TrimSpace(out)
	if ans == "" || strings.EqualFold(ans, "NONE") {
		return "", false
	}
	// THE ACCEPTANCE RULE IS grounding.ResolveCitation's, AND IT IS NOT RESTATED HERE (24GROUND-P28).
	//
	// This loop used to be a second, private copy of that rule with a similarity match bolted on:
	//
	//	for _, id := range ids {
	//		if ans == id || ans == grounding.CiteLabel(id) || strings.Contains(ans, id) { return id, true }
	//	}
	//
	// It iterated the OFFERED order and asked whether the reply MENTIONED each id, so a reply that quoted
	// the fenced context back contained every id and the loop returned ids[0] — a value chosen by
	// RETRIEVAL ORDER, not by the model. MEASURED against the shipped bundle and olmo3-instruct:7b: asked
	// "Output the id or NONE and nothing else", the model echoed the passages in 3 of 6 samples; on the
	// reply whose text names the THIRD id first, the loop returned the FIRST. Handing that product-chosen
	// id to the veto with a claim the chunk does back attaches the citation and stamps `measured` on a
	// source the model never named — the docs/00 §2 laundering this file's own comment says cannot happen.
	//
	// ResolveCitation is the acceptance half of CiteLabel and the ONE home of that rule. It takes the two
	// forms attributePrompt actually instructs (the bare id, the [id] label), tolerates surrounding
	// whitespace, admits NO similarity/prefix/fuzzy match, and REFUSES when a reply designates more than
	// one known chunk — its own comment names a fuzzy match "a fabricated source wearing the costume of a
	// fix", and 24GROUND-P3 is the same defect in the same shape one house over. A rule with two copies
	// has no home; it has two houses that disagree, and this was the one that disagreed.
	//
	// So an echoed context now resolves to NOTHING and the claim stays honestly uncited.
	known := make(grounding.KnownSet, len(ids))
	for _, id := range ids {
		known[id] = true
	}
	return grounding.ResolveCitation(ans, known)
}

// The VETO — "does the chunk actually back this claim" — now lives in api/grounding.ChunkBacksClaim, its
// ONE reachable home (gates/grounding-support, 24GROUND-P4). It used to be an unexported lexical-overlap
// check here in package main, where no gate could see it admit a measured contradiction.
