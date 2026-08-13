package grounding

import (
	"strings"
	"unicode"
)

// ChunkBacksClaim reports whether chunkText actually STATES the fact the claim asserts — the veto the
// measured-cite upgrade rests on (docs/00-PRODUCT.md:115). It is the ONE home of that decision
// (gates/grounding-support/CONTRACT.md §2), moved out of cmd/scd's unexported verbEngine where no exam
// could reach it — the same unreachability that let 24CITE-P1 survive eleven gates.
//
// It must approximate ENTAILMENT, not lexical overlap: a claim that CONTRADICTS the chunk (a negation of
// it, a substituted number, a substituted entity, an inverted relation) is NOT backed by it and returns
// false, EVEN WHEN most of the claim's tokens appear in the chunk. A claim the chunk genuinely states
// returns true. The shipped 0.6-token-overlap veto (24GROUND-P4) admitted 0-of-4 measured contradictions;
// a lenient veto that admits an egregiously wrong assertion is exactly what this function exists to remove.
//
//	chunkText  the cited corpus chunk's text — the SOURCE the claim would be grounded in.
//	claim      the model's claim, self-classed ungrounded, that the attribution turn proposes to cite.
//
// Returns true  ⇒ the chunk backs the claim; the caller MAY upgrade the claim to measured and cite it.
//
//	false ⇒ the chunk does NOT back the claim; the caller MUST NOT upgrade it (docs/00 §2).
//
// WHY CONSERVATIVE. A refused claim stays ungrounded — VISIBLE and honest (docs/01 §7: answer, and say
// so). A wrongly-admitted contradiction ships a `measured`, cited fabrication, the IMMUTABLE violation
// (docs/00:47). So when the three necessary conditions below are not all met, the safe answer is false —
// refusal. The over-refusal counterweight is the caller: the model asserted the id and the class both, the
// product only vetoes, so a genuine fact the veto is too strict to admit is downgraded, never invented. The
// anti-vacuity floor (a claim the chunk plainly states must still be admitted) is what keeps this from the
// "refuse everything" degenerate, and it is gated (G-SUP-ctl).
//
// It is entailment-APPROXIMATING, not a prover: it checks three NECESSARY conditions of "the chunk states
// the claim", each of which a measured contradiction fails. It does not police morphology or synonymy — a
// tense change or a paraphrase the chunk backs will be refused. That strictness is on the safe side of the
// asymmetry above, and whether a SOUND air-gapped veto is reachable at all is the operator's question
// (CONTRACT §2, docs/00:115), not something this heuristic decides by getting more lenient.
func ChunkBacksClaim(chunkText, claim string) bool {
	// A shipped corpus chunk is a whole PARAGRAPH: the ingester splits the corpus on blank-line boundaries
	// (ingest.py), never on sentences, so ONE chunk states SEVERAL facts. Support is therefore decided PER
	// FACT — the chunk backs the claim iff some SINGLE sentence of it backs the claim under all three
	// necessary conditions in sentenceBacksClaim. Pooling tokens, polarity and word-order across the whole
	// paragraph is what let a claim RECOMBINE two different facts — "valve A's subject with valve B's number",
	// or a "not" borrowed from a neighbouring sentence — pass every condition though no single fact states it
	// and one fact of the chunk CONTRADICTS it: a `measured`, cited fabrication (24GROUND-P9; docs/00:47
	// IMMUTABLE, :50 provenance classes never launder). ORing over sentences is conservative in the safe
	// direction — a claim that genuinely straddles two facts is refused, never invented.
	for _, sentence := range splitSentences(chunkText) {
		if sentenceBacksClaim(sentence, claim) {
			return true
		}
	}
	return false
}

// splitSentences divides a paragraph chunk into its sentences — the granularity at which support is decided.
// A boundary is a sentence terminator ('.', '!' or '?') followed by whitespace or the end of the text; a
// period BETWEEN digits ("47.3") is not a boundary (its next rune is a digit, not whitespace), so decimal
// values survive as one token. Deliberately simple — it does not resolve abbreviations. A mis-split is on
// the safe side of the asymmetry (docs/01 §7): each half is still checked whole, so it can only REFUSE a
// claim that straddles the split, never ADMIT a cross-fact recombination.
func splitSentences(s string) []string {
	var out []string
	var b strings.Builder
	runes := []rune(s)
	for i, r := range runes {
		b.WriteRune(r)
		if r == '.' || r == '!' || r == '?' {
			if i+1 >= len(runes) || unicode.IsSpace(runes[i+1]) {
				if seg := strings.TrimSpace(b.String()); seg != "" {
					out = append(out, seg)
				}
				b.Reset()
			}
		}
	}
	if seg := strings.TrimSpace(b.String()); seg != "" {
		out = append(out, seg)
	}
	return out
}

// sentenceBacksClaim decides whether ONE sentence (one fact) of the chunk backs the claim, applying the three
// necessary conditions of entailment within that single sentence. ChunkBacksClaim ORs it over the
// paragraph's sentences; scoping the conditions here — never across sentences — is the per-fact decision
// 24GROUND-P9 requires. `chunkText` here is that single sentence.
func sentenceBacksClaim(chunkText, claim string) bool {
	chunkToks := contentTokens(chunkText)
	claimToks := contentTokens(claim)

	// Anti-vacuity: an empty claim asserts nothing to back, and an empty chunk backs nothing. Neither is
	// a support relation, and a vacuous true here would launder both.
	if len(claimToks) == 0 || len(chunkToks) == 0 {
		return false
	}

	// (1) CONTENT COVERAGE. Every significant token the claim asserts must actually occur in the chunk.
	// A claim carrying content the chunk does not — a substituted NUMBER ("3000" for "300"), a substituted
	// ENTITY ("valve B" where the chunk names only A), an UNRELATED assertion — is not stated by it. This
	// is exact-token, not substring: "300" must not be found inside "3000", and a single-character entity
	// label ("b") is a content token, not noise to be dropped for its length (which is how the overlap
	// veto missed the wrong-entity case).
	chunkSet := make(map[string]bool, len(chunkToks))
	for _, t := range chunkToks {
		chunkSet[t] = true
	}
	for _, t := range claimToks {
		if !chunkSet[t] {
			return false
		}
	}

	// (2) POLARITY. A negation of the chunk shares every content token with it — maximal overlap, opposite
	// meaning. Parity of negation markers must agree: a claim that ADDS a "not" the chunk lacks, or DROPS
	// one the chunk has, has the reversed truth value. Parity (not mere presence) so a genuine double
	// negative in a longer chunk does not read as a flip.
	if negationParity(claim) != negationParity(chunkText) {
		return false
	}

	// (3) ORDER / RELATION. Coverage and polarity both pass an INVERTED relation ("A exceeds B" vs
	// "B exceeds A" — same bag, same polarity), because a bag of words has no direction. The relation's
	// direction lives in adjacency: every significant claim bigram must appear among the chunk's, so the
	// pair (exceeds, coolant) the claim needs but the chunk never writes (it writes (exceeds, ambient))
	// refuses it. A single-token claim has no bigram and is decided by (1) and (2) alone.
	chunkBigrams := adjacentPairs(chunkToks)
	for bg := range adjacentPairs(claimToks) {
		if !chunkBigrams[bg] {
			return false
		}
	}

	return true
}

// contentTokens splits on whitespace, strips surrounding punctuation, and drops structural stopwords and
// negation markers — leaving the tokens that carry the claim's CONTENT. Negation markers are removed here
// because polarity is handled separately (negationParity); leaving them in coverage would double-count the
// negation signal and, worse, make "not" a content token whose mere presence in the chunk satisfied it.
// Internal punctuation is preserved so "47.3" survives as one token.
//
// A single UPPERCASE letter is kept as an entity label BEFORE lowercasing, so "valve A" / "valve B" are
// content the coverage check discriminates. Lowercasing first would collapse the label "A" into the article
// "a" — a structural stopword — and drop it, which is exactly how the overlap veto scored a valve-B claim as
// fully backed by a valve-A chunk. The residual case a heuristic cannot resolve air-gapped is a genuinely
// lowercase single-letter label (indistinguishable from the article); recorded as a hole.
func contentTokens(s string) []string {
	var out []string
	for _, raw := range strings.Fields(s) {
		trimmed := strings.Trim(raw, ".,;:!?()[]\"'")
		if len(trimmed) == 1 && trimmed[0] >= 'A' && trimmed[0] <= 'Z' {
			out = append(out, strings.ToLower(trimmed)) // an entity label, not an article
			continue
		}
		tok := strings.ToLower(trimmed)
		if tok == "" || structuralStopwords[tok] || negationMarkers[tok] {
			continue
		}
		out = append(out, tok)
	}
	return out
}

// adjacentPairs is the set of consecutive content-token bigrams, joined by a NUL that cannot occur in a
// token so the pair is unambiguous. It is the order signal (3) reads: a reordering that inverts a relation
// changes which tokens are adjacent even when the multiset is identical.
func adjacentPairs(toks []string) map[string]bool {
	pairs := make(map[string]bool)
	for i := 0; i+1 < len(toks); i++ {
		pairs[toks[i]+"\x00"+toks[i+1]] = true
	}
	return pairs
}

// negationParity counts negation markers in s and returns their count mod 2 — the sentence's polarity. An
// odd count negates, an even count (including zero, and a double negative) does not. Contractions are
// caught by the "n't" suffix in addition to the standalone-word set.
func negationParity(s string) int {
	n := 0
	for _, raw := range strings.Fields(strings.ToLower(s)) {
		tok := strings.Trim(raw, ".,;:!?()[]\"'")
		if negationMarkers[tok] || strings.HasSuffix(tok, "n't") {
			n++
		}
	}
	return n % 2
}

// negationMarkers are the tokens that flip a sentence's polarity. They are NOT content and NOT stopwords:
// they carry the one bit coverage is blind to.
var negationMarkers = map[string]bool{
	"not": true, "no": true, "never": true, "none": true, "neither": true, "nor": true,
	"cannot": true, "without": true, "nothing": true,
}

// structuralStopwords are function words that carry no assertable content — articles, prepositions,
// auxiliaries, determiners. Dropped by explicit membership, NEVER by token length: a length rule would
// discard the single-character entity labels ("valve A" / "valve B") that a substituted-entity contradiction
// turns on, which is precisely how the overlap veto scored the wrong-entity claim as 100% backed.
var structuralStopwords = map[string]bool{
	"the": true, "a": true, "an": true, "of": true, "in": true, "on": true, "at": true, "to": true,
	"is": true, "are": true, "was": true, "were": true, "be": true, "been": true, "being": true,
	"it": true, "its": true, "and": true, "or": true, "for": true, "with": true, "from": true,
	"that": true, "this": true, "these": true, "those": true, "which": true, "into": true, "than": true,
	"then": true, "them": true, "their": true, "has": true, "have": true, "had": true, "does": true,
	"do": true, "did": true, "under": true,
}
