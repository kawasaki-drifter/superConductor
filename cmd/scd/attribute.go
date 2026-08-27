package main

import (
	"context"
	"fmt"
	"strconv"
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

// attributeNumPrompt uses short numeric references [1], [2], ... so a 7B model can cite reliably.
// The answer turn keeps the 64-char hex IDs in the fenced context (fence-token security is
// load-bearing; do not touch it). Here we replace them with integers for the attribution sub-turn
// only — a 7B model that cannot reproduce a 64-char hex string can reliably output "1" or "2".
// The number is mapped back to the real chunk ID on the Go side; ResolveCitation is never involved.
const attributeNumPrompt = "You are given a STATEMENT and SOURCE PASSAGES numbered [1], [2], " +
	"etc. Decide which single passage states the same fact as the STATEMENT. " +
	"Reply with ONLY the number (1, 2, 3 …) of that passage, or the single word NONE " +
	"if no passage states it. Output only the number or NONE and nothing else."

// attribute enriches the proposed claims: for each one the answer turn left uncited, it runs the
// attribution turn and — only if the model names an admitted id AND that chunk backs the claim —
// attaches the citation. It never invents a citation and never returns an id outside `admitted`.
func (e *verbEngine) attribute(ctx context.Context, model agent.Model, proposed []proposedClaim, admitted []knowledge.Chunk, contextText string) []proposedClaim {
	if len(admitted) == 0 {
		return proposed
	}
	byID := make(map[string]agent.BackingText, len(admitted))
	ids := make([]string, 0, len(admitted))
	for _, c := range admitted {
		// The veto is asked about the enclosing SECTION, not the bare chunk (parent-child chunking arc,
		// Step 2) — backingTextOf (cmd/scd/verbs.go) falls back to the chunk's own text when ingest found
		// no enclosing heading, which is the honest "this chunk IS its own parent" case, not a degraded
		// one, and is always the Fallback if the section does not fit the entailer's window (24ENTAIL-P3).
		byID[c.ID] = backingTextOf(c)
		ids = append(ids, c.ID)
	}
	for i := range proposed {
		c := &proposed[i]
		if len(c.Citations) != 0 || strings.TrimSpace(c.Text) == "" {
			continue // already cited, or empty — nothing to attribute
		}
		id, ok := e.attributeOne(ctx, model, c.Text, ids, admitted)
		if !ok {
			continue // NONE, unparseable, or an id the caller did not offer — no fabrication
		}
		bt := byID[id]
		if backed, _ := grounding.ChunkBacksClaimWithFallback(bt.Primary, bt.Fallback, c.Text); !backed {
			continue // VETO: neither the asserted chunk's SECTION nor its own text backs the claim (24GROUND-P4, 24ENTAIL-P3)
		}
		// The model asserted the source in the attribution turn and the chunk backs it, so upgrade the
		// F1 ungrounded self-report to measured. NOT laundering: the citation and the class both
		// originate with the model (asserted), the product only vetoed (docs/00 §2).
		c.Citations = []string{id}
		c.Class = string(envelope.Measured)
	}
	return proposed
}

// attributeOne asks which admitted chunk contains one uncited claim. Uses short numeric
// references [1], [2], … — a 7B model cannot reliably reproduce a 64-char hex ID but can
// reliably output "1". The number is mapped back to the real chunk ID on the Go side.
// Returns ("", false) for NONE, an unparseable/out-of-range reply, or model errors.
func (e *verbEngine) attributeOne(ctx context.Context, model agent.Model, claim string, ids []string, admitted []knowledge.Chunk) (string, bool) {
	cm, ok := model.(completer)
	if !ok {
		return "", false // no schema-free path (e.g. a scripted gate model) — no attribution
	}
	// Build numbered context: [1] passage  [2] passage …
	//
	// 24GROUND-P33: each passage is RetrievalText, not Text — the heading path and, for a table row,
	// the table's own header, prepended ahead of the bare row at ingest (24INGEST-P3). Measured: a bare
	// `| Go | **1.26.4** |` among numbered prose passages does not read as a statement to the
	// attribution model, and it returns NONE even though the row is admitted and the veto would back
	// the claim — the fact ranked into the answer, and the only step between admission and the veto
	// refused to name it. RetrievalText restores the context ("`## 3. Toolchain\n| | |\n| Go |
	// **1.26.4** |`") that makes the row legible as a fact about Go's version.
	//
	// THE CITATION AND THE VETO PREMISE DO NOT CHANGE — only what the ATTRIBUTION MODEL READS does.
	// attributeOne still returns admitted[n-1].ID (the chunk's real id, resolving to its verbatim `Text`
	// span), and attribute() still vetoes with backingTextOf(c) (Text/ParentText), never RetrievalText.
	// This is 24INGEST-P3's "index this, cite that" split extended one step, not a new mechanism.
	//
	// WHY A RICHER SURFACE HERE IS SAFE. Attribution can now be MISLED by heading text that is not
	// itself in the cited span — but the veto still runs afterwards on Text, so a wrong attribution is
	// REFUSED rather than cited (24GROUND-P4). The veto is the backstop that makes offering the
	// attribution model more context, rather than the bare row alone, acceptable: a claim the model
	// attributes to the wrong chunk because RetrievalText's heading confused it still has to survive
	// entailment against that chunk's actual Text before it can be cited, exactly as before this change.
	//
	// Falls back to Text when RetrievalText is empty (an older-shaped row requireCurrentCorpusSchema
	// would already refuse, or a defaulted test fixture) — never to "", which would number an empty
	// passage and could only ever cost a NONE, never launder one.
	var sb strings.Builder
	for i, c := range admitted {
		passage := c.RetrievalText
		if strings.TrimSpace(passage) == "" {
			passage = c.Text
		}
		fmt.Fprintf(&sb, "[%d] %s\n\n", i+1, passage)
	}
	prompt := attributeNumPrompt + "\n\nPassages:\n" + sb.String() + "\nSTATEMENT: " + claim
	out, err := cm.Complete(ctx, prompt)
	if err != nil {
		return "", false
	}
	ans := strings.TrimSpace(out)
	if ans == "" || strings.EqualFold(ans, "NONE") {
		return "", false
	}
	n, err := strconv.Atoi(ans)
	if err != nil || n < 1 || n > len(admitted) {
		return "", false // unparseable or out-of-range — no fabrication
	}
	return admitted[n-1].ID, true
	// NOTE (24GROUND-P28): the old mentions-match loop (strings.Contains) was removed here — it returned
	// ids[0] by retrieval order when the model echoed the context. A ResolveCitation block replaced it
	// (9dfc10eef), then 5a203edf1 changed to numbered refs + strconv.Atoi, making ResolveCitation
	// unreachable. The dead block has been removed; the property (no laundering on echo) still holds
	// because strconv.Atoi fails on echoed passage text and returns ("", false).
}

// The VETO — "does the chunk actually back this claim" — now lives in api/grounding.ChunkBacksClaim, its
// ONE reachable home (gates/grounding-support, 24GROUND-P4). It used to be an unexported lexical-overlap
// check here in package main, where no gate could see it admit a measured contradiction.
