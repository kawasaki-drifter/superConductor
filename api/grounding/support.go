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
// (docs/00:47). So when the five necessary conditions below are not all met, the safe answer is false —
// refusal. The over-refusal counterweight is the caller: the model asserted the id and the class both, the
// product only vetoes, so a genuine fact the veto is too strict to admit is downgraded, never invented. The
// anti-vacuity floor (a claim the chunk plainly states must still be admitted) is what keeps this from the
// "refuse everything" degenerate, and it is gated (G-SUP-ctl).
//
// It is entailment-APPROXIMATING, not a prover: it checks five NECESSARY conditions of "the chunk states
// the claim" — three that a measured CONTRADICTION fails, and two that a contradiction passes and a
// PROJECTION of the sentence fails: the frame OPERATORS the sentence uses (24GROUND-P14), and the frame-
// setting ADJUNCT it fronts (24GROUND-P15, which measured the operator half closing a LIST, not a CLASS).
// It does not police morphology or synonymy — a
// tense change or a paraphrase the chunk backs will be refused. That strictness is on the safe side of the
// asymmetry above, and whether a SOUND air-gapped veto is reachable at all is the operator's question
// (CONTRACT §2, docs/00:115), not something this heuristic decides by getting more lenient.
func ChunkBacksClaim(chunkText, claim string) bool {
	// A shipped corpus chunk is a whole PARAGRAPH: the ingester splits the corpus on blank-line boundaries
	// (ingest.py), never on sentences, so ONE chunk states SEVERAL facts. Support is therefore decided PER
	// FACT — the chunk backs the claim iff some SINGLE sentence of it backs the claim under all five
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

// sentenceBacksClaim decides whether ONE sentence (one fact) of the chunk backs the claim, applying the five
// necessary conditions of entailment within that single sentence. ChunkBacksClaim ORs it over the
// paragraph's sentences; scoping the conditions here — never across sentences — is the per-fact decision
// 24GROUND-P9 requires. `chunkText` here is that single sentence.
//
// THE TWO FRAME CONDITIONS ARE SCOPED HERE FOR THE SAME REASON THE OTHER THREE ARE, and it matters more for
// them: an OR over the paragraph means a claim need only find ONE sentence that both states it and shares
// its frames, so a hedge in a neighbouring sentence can never refuse a claim the sentence beside it asserts
// flatly. Pooling frames across a paragraph would refuse most of a real corpus.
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

	// (4) FRAME. Conditions (1)-(3) are each CLOSED UNDER CONTIGUOUS PROJECTION — take any contiguous span
	// of the sentence and its tokens are a subset, its negation markers a subset, its bigrams a subset — so
	// every one of them says yes to a claim built by DELETING material from the sentence. And a sentence's
	// epistemic frame is exactly such material, usually a PREFIX: *"Once provisioned, X"*, *"According to
	// the manual, X"*, *"The pump may X"*, *"Operators must X"*. Strip it and the claim asserts FLATLY what
	// the corpus asserts only conditionally, only on someone's authority, only hedged, or only as an
	// obligation — a fact the chunk does not state, served `measured` with a footnote pointing at the very
	// sentence that qualifies it. MEASURED: 189 of 190 contiguous spans of one ordinary sentence admitted
	// (24GROUND-P14, HIGH; live on 2/2 roster models, by both doors, on the wire, in the report and in the
	// append-only record).
	//
	// SO THE FRAME IS CARRIED ACROSS OR THE CLAIM IS REFUSED: every frame operator the sentence uses must
	// also appear in the claim. THIS IS CONDITION (2) GENERALISED AND NOT A NEW KIND OF RULE — polarity is
	// one scope operator (`not`) whose omission reverses the sentence's truth value, and these are the rest
	// of them: operators whose omission STRENGTHENS the claim past what was written. Both are checked as
	// PARITY between the two strings rather than as a property of either alone, for the same reason.
	//
	// IT IS NOT A RULE ABOUT SIZE, AND THAT IS WHY IT IS THIS RULE. "Admit only the sentence in full" also
	// closes this hole and it deletes the product: every real answer restates a clause (docs/01 §7's
	// over-refusal wall). Here a PROPER sub-span that keeps the sentence's frames is admitted exactly as
	// before — `gates/grounding-support`'s own G-SUP-ctl is such a claim, and it stays green — so what is
	// refused is decided by WHICH material was dropped, never by how much.
	//
	// WHY IT MUST LIVE AT THE VERDICT AND NOT AT A CALL SITE. 24GROUND-P12 was a COVERAGE defect and its fix
	// widened the assembly; this is a VERDICT defect, so the fix belongs at the one home the verdict has
	// (CONTRACT §2, gates/grounding-support). Both doors — the model's own citation, vetoed in
	// services/agent.keptCitations, and the product's upgrade, vetoed in cmd/scd/attribute.go — reach this
	// function, so one condition here closes both (PRJ-2). A rule installed at one of them would be
	// 24GROUND-P12 again, one round later.
	claimFrames := frameOperatorsIn(claim)
	for op := range frameOperatorsIn(chunkText) {
		if !claimFrames[op] {
			return false
		}
	}

	// (5) THE DROPPED FRONTED ADJUNCT — the same property as (4), decided by SYNTAX instead of by vocabulary,
	// and it is the half of this rule that is closed over a class rather than over a list.
	//
	// 24GROUND-P15 measured (4)'s ceiling: it is a MEMBERSHIP TEST against a finite set, so it closes the
	// class the fixture instantiates and not the class the finding names — 11 of 16 spec-realistic
	// frame-strips were still admitted, and the CONTRACT read that as class closure. Adding words to the
	// lexicon answers the measurement and not the finding: the next unlisted operator is the same defect
	// again, one round later.
	//
	// SO THE SHAPE IS READ OFF THE SENTENCE INSTEAD. English fronts its frame-setters: an adjunct before the
	// first comma scopes over the whole main clause that follows it — *"Pending certification, X"*,
	// *"Barring a fault, X"*, *"Where redundancy is fitted, X"*, *"Subject to operator approval, X"*,
	// *"As long as power is present, X"*, *"Once provisioned, X"*, and equally *"In the event of a fault, X"*
	// or *"Under nominal load, X"* which are on NO list and never will be. A claim that keeps the main clause
	// and DROPS that segment asserts flatly what the corpus asserts only within the frame. There is no
	// vocabulary here at all, which is the point: the rule cannot be defeated by choosing a different word.
	//
	// LEADING ONLY, AND THAT ASYMMETRY IS A DECISION. Material AFTER a comma is typically an independently
	// asserted coordinate or supplementary clause — *"The pump delivers 300 l/min, but the sensor was
	// faulty."* asserts the delivery — and `gates/grounding-support-per-clause`'s accepted, mutant-certified
	// control requires a claim taking one such clause to be ADMITTED. It is the same reason the coordinating
	// conjunctions are absent from the lexicon below. What a caveat-bearing contrast MEANS is 24GROUND-Q1's
	// operator question; treating it as frame material here would red an accepted control, and a fix that
	// reds an accepted control is not a fix.
	//
	// "NONE OF IT SURVIVED", NOT "NOT ALL OF IT SURVIVED". The rule fires only when the claim retains NO
	// content token of the fronted segment — i.e. the segment was DROPPED, not shortened. The stricter
	// reading would refuse *"The pump delivers 300 l/min at nominal load, but …"* ⊢ *"The pump delivers 300
	// l/min."*, a plain projection of the MAIN clause, which is docs/01 §7's over-refusal wall. The cost is
	// that a fronted adjunct sharing a token with the claim still slips through; that is (5)'s recorded
	// ceiling and it is narrower than (4)'s, not wider.
	if dropsFrontedAdjunct(chunkText, claimToks) {
		return false
	}

	return true
}

// dropsFrontedAdjunct reports whether `claim` kept the sentence's main clause while discarding the whole of
// the adjunct fronted before its first comma. `claimToks` is the claim's already-computed content tokens, so
// the two questions — what the claim COVERS and what it DROPPED — are answered off the same tokenisation.
func dropsFrontedAdjunct(sentence string, claimToks []string) bool {
	i := strings.Index(sentence, ",")
	if i <= 0 {
		return false // no comma, or one with nothing in front of it: no fronted segment to drop
	}
	if strings.TrimSpace(strings.Trim(sentence[i+1:], ".,;:!?")) == "" {
		return false // nothing follows the comma, so there is no main clause the claim could be keeping
	}
	lead := contentTokens(sentence[:i])
	if len(lead) == 0 {
		return false // a fronted segment of pure structure asserts nothing, so dropping it drops nothing
	}
	claimSet := make(map[string]bool, len(claimToks))
	for _, t := range claimToks {
		claimSet[t] = true
	}
	for _, t := range lead {
		if claimSet[t] {
			return false // some of the segment survived into the claim: shortened, not dropped
		}
	}
	return true
}

// frameOperatorsIn is the set of frame operators s uses. Like negationParity it reads the RAW string, not
// contentTokens: a frame operator is not content to be covered, it is scope over the content, and the two
// questions must not be answered by the same pass.
//
// AN OPERATOR MAY BE MORE THAN ONE WORD, AND UNTIL 24GROUND-P15 IT COULD NOT BE. This function used to split
// on whitespace and test single tokens against a membership set, so *"subject to"*, *"as long as"* and
// *"in theory"* were not merely missing from the lexicon — they were INEXPRESSIBLE IN THE DESIGN, and no
// lexicon entry could have fixed them. That is an architecture limit, not a coverage gap, and it is what this
// n-gram scan removes.
//
// EVERY matching n-gram at every position is recorded, not just the longest. A phrase must not SHADOW a
// single-token operator inside it, or the parity below flips direction: with longest-match-and-advance, a
// chunk saying *"only if X"* would record `only if` alone, and a claim saying *"if X"* would be refused
// (right) while a chunk saying *"if X"* and a claim saying *"only if X"* would ALSO be refused (wrong — the
// claim is strictly more restricted than the corpus). Recording both makes the subset test mean what it says.
func frameOperatorsIn(s string) map[string]bool {
	toks := make([]string, 0, 16)
	for _, raw := range strings.Fields(strings.ToLower(s)) {
		if tok := strings.Trim(raw, ".,;:!?()[]\"'"); tok != "" {
			toks = append(toks, tok)
		}
	}
	out := make(map[string]bool)
	for i := range toks {
		for n := 1; n <= maxFrameOperatorWords && i+n <= len(toks); n++ {
			if op := strings.Join(toks[i:i+n], " "); frameOperators[op] {
				out[op] = true
			}
		}
	}
	return out
}

// maxFrameOperatorWords is the longest operator in the lexicon, in words. Derived from the table rather than
// written down beside it: a hand-maintained bound is a phrase that silently stops being recognised the day
// somebody adds a longer one.
var maxFrameOperatorWords = func() int {
	n := 1
	for op := range frameOperators {
		if w := len(strings.Fields(op)); w > n {
			n = w
		}
	}
	return n
}()

// frameOperators are the tokens that carry a sentence's EPISTEMIC FRAME — the material that says under what
// CONDITION, at what TIME, on whose AUTHORITY, with what CONFIDENCE, or with what FORCE the sentence's fact
// is asserted. They are neither content (a claim does not have to be ABOUT them) nor stopwords (dropping one
// changes what is asserted): like the negation markers above, they carry a bit that coverage is blind to.
//
// THE FIVE CLASSES ARE 24GROUND-P14's OWN ENUMERATION, and each row is a token whose dominant reading is
// scope-bearing. The lexicon is deliberately conservative in BOTH directions: an operator missing from it is
// a projection this veto still admits (a hole, and the honest kind — recorded, not papered over), while a
// token added on a rare scope-bearing reading over-refuses a claim on all its ordinary ones. Over-refusal is
// the safe side of the asymmetry the file's doc comment states (a refused claim is visible and honest; an
// admitted fabrication is the IMMUTABLE violation, docs/00:47), but it is not free — docs/01 §7 — so the
// list stays short rather than exhaustive.
//
// COORDINATING CONJUNCTIONS ARE ABSENT, AND IT IS A DECISION RATHER THAN AN OVERSIGHT. 24GROUND-P14 names
// *contrastive* as a sixth frame class, and `but`/`and`/`or` join two INDEPENDENTLY ASSERTED clauses: the
// sentence asserts each of them, so a claim taking one and dropping the coordinator states something the
// sentence does state. `gates/grounding-support-per-clause`'s accepted anti-vacuity control is exactly that
// claim — *"Valve B will not open."* from *"Valve A will open but valve B will not open."* — and it is
// REQUIRED to be admitted. A contrastive rule that reds an accepted, mutant-certified control is not a fix;
// what a caveat-bearing contrast ("X, but the sensor was faulty") means is a question for the operator
// decision 24GROUND-Q1 already opened, and it is recorded as a hole rather than decided here.
// AN ENTRY MAY BE A PHRASE, and three of the five classes need one. A key with spaces is matched as a
// consecutive n-gram by frameOperatorsIn; a single-word key behaves exactly as before. `24GROUND-P15` (b)
// records single-token membership as the DESIGN limit, and this is where that limit is lifted — but a phrase
// table is still an enumeration and `gates/grounding-frame-class/CONTRACT.md` §6 residual 2 says so. What
// closes the class rather than a list is condition (5) above; this table is what syntax cannot reach.
var frameOperators = map[string]bool{
	// CONDITION — the fact holds only if something else does.
	"if": true, "unless": true, "once": true, "provided": true, "providing": true,
	"assuming": true, "contingent": true, "conditional": true, "otherwise": true,
	// 24GROUND-P15 (a): the same class the five above already carry, measured still admitted. `where` and
	// `wherever` are the configuration-restricting reading (*"Where redundancy is fitted, X"*); on their
	// ordinary relative reading the claim usually carries the word too, so parity does not fire.
	"pending": true, "barring": true, "where": true, "wherever": true,
	// 24GROUND-P15 (b): MULTI-WORD conditions. Not "missing words" — shapes the old design could not express.
	"subject to": true, "as long as": true, "so long as": true, "only if": true, "only when": true,
	"in the event of": true, "in the event that": true, "on condition that": true,
	"in case of": true, "except where": true, "contingent on": true, "conditional on": true,
	"depending on": true,

	// TEMPORAL RESTRICTION — the fact holds only within a window.
	"when": true, "whenever": true, "while": true, "whilst": true, "until": true,
	"till": true, "after": true, "before": true, "during": true, "temporarily": true,
	"initially": true, "eventually": true,

	// ATTRIBUTION — the fact is someone's assertion, not the corpus's own.
	"according": true, "said": true, "says": true, "stated": true, "states": true,
	"claimed": true, "claims": true, "reported": true, "reports": true, "asserts": true,
	"asserted": true, "alleged": true, "alleges": true, "believes": true, "believed": true,
	"argues": true, "argued": true, "testified": true,

	// EVIDENTIALITY — the fact is held at second hand.
	"apparently": true, "reportedly": true, "allegedly": true, "seemingly": true,
	"presumably": true, "evidently": true, "supposedly": true, "purportedly": true,
	"ostensibly": true,

	// HEDGING — the fact is asserted with less than full confidence, or less than fully.
	"may": true, "might": true, "could": true, "can": true, "possibly": true,
	"perhaps": true, "probably": true, "likely": true, "unlikely": true, "appears": true,
	"appear": true, "seems": true, "seem": true, "suggests": true, "suggest": true,
	"indicates": true, "indicate": true, "estimated": true, "approximately": true,
	"roughly": true, "nearly": true, "potentially": true, "typically": true,
	"generally": true, "usually": true, "normally": true, "often": true,
	"sometimes": true, "occasionally": true, "rarely": true, "seldom": true,
	"mostly": true, "largely": true, "partly": true, "partially": true,
	// 24GROUND-P15 (b), the multi-word hedges.
	"in theory": true, "in principle": true,

	// IRREALIS — THE FACT HAS NOT HAPPENED. A class of its own (24GROUND-P15 (c), FRC-2), absent from
	// 24GROUND-P14's six-class enumeration and from the five above it, and NOT a species of HEDGING: a hedge
	// says a fact is held with less than full confidence, while these say there is no state of the world the
	// citation could be reporting. *"The projected cost is 12000 dollars."* ⊢ `measured`, cited, *"The cost is
	// 12000 dollars."* is docs/00:47's violation in its purest form — a forecast wearing a corpus footnote.
	//
	// `nominal` IS DELIBERATELY ABSENT and it is the one row this class is not allowed to have. It reads as
	// irrealis (a design figure, not a measurement) and 24GROUND-P15 flagged it as arguable for exactly that
	// reason, but `gates/grounding-support`'s ACCEPTED G-SUP-ctl anti-vacuity control turns on that very word.
	// Where the finding is unsure, this sides with the accepted control — a fix that reds one is not a fix.
	// `rated`, `specified` and `designed` are held out on the same argument, untested by any control.
	"planned": false, "plans": false, "proposed": false, "projected": false, "target": false,
	"targeted": false, "forecast": false, "forecasted": false, "anticipated": false, "expected": false,
	"intended": false, "scheduled": false, "prospective": false, "upcoming": false, "envisaged": false,
	"hypothetical": false, "notional": false, "theoretical": false, "tentative": false,
	"provisional": false, "preliminary": false, "draft": false, "future": false,

	// DEONTIC MODALITY — the fact is an obligation or a permission, not a state of affairs.
	"must": true, "should": true, "shall": true, "ought": true, "required": true,
	"mandatory": true, "recommended": true, "permitted": true, "prohibited": true,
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
