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
		if !supportsClaim(byID[id], c.Text) {
			continue // VETO: the asserted chunk does not contain the claim's content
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
	for _, id := range ids {
		if ans == id || ans == grounding.CiteLabel(id) || strings.Contains(ans, id) {
			return id, true // resolve a bare id or the [id] label the context rendered
		}
	}
	return "", false
}

// supportsClaim is the VETO, not the source: the model asserted the id; this removes the assertion
// only if the chunk plainly does not contain the claim's content. Overlap over the claim's significant
// (non-stopword, length>=3) tokens. A citation always originates with the model, so a lenient veto is
// safe: it catches an egregiously wrong assertion, it does not manufacture a right one.
func supportsClaim(chunkText, claim string) bool {
	haystack := strings.ToLower(chunkText)
	var sig, hit int
	for _, tok := range strings.Fields(strings.ToLower(claim)) {
		tok = strings.Trim(tok, ".,;:!?()[]\"'")
		if len(tok) < 3 || attributeStopwords[tok] {
			continue
		}
		sig++
		if strings.Contains(haystack, tok) {
			hit++
		}
	}
	return sig > 0 && float64(hit)/float64(sig) >= 0.6
}

var attributeStopwords = map[string]bool{
	"the": true, "and": true, "for": true, "are": true, "was": true, "were": true, "has": true,
	"have": true, "had": true, "that": true, "this": true, "with": true, "from": true, "its": true,
	"their": true, "which": true, "under": true, "into": true, "than": true, "then": true, "them": true,
	"a": true, "an": true, "of": true, "in": true, "on": true, "to": true, "is": true, "it": true,
}
