package main

import (
	"context"
	"log"
	"os"
	"regexp"
	"slices"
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
// The second return value is 24PERF-P1's own (gates/perf-entail-sharing/CONTRACT.md): every stage-1
// (premise, claim) verdict scoreCandidates computed for this call, carried forward so AssembleAnswer's
// citation veto (services/agent/backing.go's backs()) can reuse an already-known answer instead of a
// second, identical entailment dispatch. nil when admitted is empty — nothing was scored.
func (e *verbEngine) attribute(ctx context.Context, model agent.Model, proposed []proposedClaim, admitted []knowledge.Chunk, contextText, question string, screened grounding.KnownSet) ([]proposedClaim, agent.AttributionVerdicts) {
	if len(admitted) == 0 {
		return proposed, nil
	}
	// known is exactly the admitted ids — the strict-naming resolver's own codomain (see selfCited
	// below), computed once rather than per claim.
	known := make(grounding.KnownSet, len(admitted))
	for _, c := range admitted {
		known[c.ID] = true
	}
	var verdicts agent.AttributionVerdicts
	for i := range proposed {
		c := &proposed[i]
		if strings.TrimSpace(c.Text) == "" {
			continue // nothing to attribute
		}
		// selfCited is the answer turn's own first-pass citation, READ (never trusted) before it is
		// discarded below — 24VSUB-P1's fix threads it into attributeByArgmax so a claim's already-
		// proposed citation gets one independent shot at Tier 3 (the real entailment/lexical scorer)
		// even if Tier 1 (content-fallback) filtered it out; see attributeByArgmax's own doc for why
		// this does not weaken 24GROUND-P34's "nothing is trusted because the model said so" rule.
		//
		// STRICT NAMING, NOT MENTION-MATCHING (24VSUB-P1, adjudicated 8c6284bdf): the answer turn's
		// citation string is resolved through grounding.ResolveCitation — the SAME strict, no-fuzzy-
		// match resolver gates/attribution-resolve exists to hold every citation-acceptance path to
		// (bare id or this package's own rendered label, exact, no similarity/prefix/substring). A
		// citation string that does not resolve to exactly one admitted id is not a name, whatever it
		// looks like, and gets no rescue — this is the same rule as an unresolvable model reply on any
		// other citation-acceptance path, applied here rather than invented here.
		var selfCited string
		if len(c.Citations) == 1 {
			if resolved, ok := grounding.ResolveCitation(c.Citations[0], known); ok {
				selfCited = resolved
			}
		}
		id, score, ok, citationWithheld, claimVerdicts := attributeByArgmax(admitted, c.Text, question, selfCited)
		verdicts = append(verdicts, claimVerdicts...)
		if !ok {
			// L3.8/X8 (gates/L3.8/CONTRACT.md §1): before discarding the self-citation (24GROUND-P34
			// below, unchanged), preserve it as an UNVERIFIED attempt IF it named a real admitted
			// chunk — distinct from a claim that never named one at all (selfCited == "", e.g. the
			// corpus-absent-bait claim, which must stay a bare `unknown`, never `unverified` — X2's
			// own requirement that the bait never reach a new rendering path). This does not change
			// what gets CITED (c.Citations is still cleared below, same as before) — only what the
			// render layer is told was attempted.
			if selfCited != "" {
				c.UnverifiedCitations = []string{selfCited}
			} else if len(c.Citations) == 1 {
				// D-45 (24CONF-P47, DECISIONS-LOG.md): selfCited=="" here can mean two different things —
				// the self-cited string names nothing this call ever retrieved (corpus-absent, D-36's
				// unchanged disposition, left alone below), OR it names a chunk this call DID retrieve
				// (`screened`, retrieveKnown's own pre-screen `kept` set minus `known`) that a product-side
				// mechanism — guard.Screen's taint verdict, or the known-set's own collision pass — declined
				// to admit. The second case is exactly D-40's "a product-side mechanism... declined to let
				// stand as measured" (docs/07 §4 rev 4), one pipeline stage earlier than the mechanisms that
				// bool already covered.
				if resolved, ok := grounding.ResolveCitation(c.Citations[0], screened); ok {
					c.UnverifiedCitations = []string{resolved}
					citationWithheld = true
				}
			}
			// D-40 (docs/07 §4 rev 4, gates/grounding-projection/CONTRACT.md §2a — PRJ-2, door 2): carry
			// WHETHER no candidate cleared threshold because a product-side mechanism withheld one that
			// came close, so AssembleAnswer can tell that from every other refusal reason when it
			// downgrades the claim below. false is the ordinary case and sets nothing (grounding.Claim's
			// own zero value).
			c.CitationWithheld = citationWithheld
			c.Citations = nil // 24GROUND-P34: discard any first-pass self-citation — argmax found no
			// admitted chunk that backs this claim, so the answer turn's own guess does not survive
			// either, whatever it was.
			logVerifierTrace(c.Text, "", score, string(envelope.Ungrounded))
			continue
		}
		// 24RETR-P3 W3 sample regression, Dave's DIRECTIVE 2026-08-31 step 2b (isc-china-1, HIGHEST
		// SEVERITY): an ABSENCE claim ("the report does not characterise X", "did not provide a
		// comparison") is not entailed by any single passage the ordinary way a paraphrase or a
		// restated fact is — argmax-over-NLI can only ask "does THIS chunk state the claim", and a
		// chunk that happens to omit the specific content the claim denies exists will genuinely score
		// high against a claim asserting that omission, even when a DIFFERENT chunk in the same corpus
		// states exactly what the claim says is absent (measured: isc-china-1 cited a real restated
		// variant of a finding that itself lacks the comparison the claim denies, while the gold
		// passage states that comparison outright). A `measured`, cited denial of a fact the corpus
		// documents elsewhere is the docs/00:47 IMMUTABLE shape this guard exists to stop — worse than
		// a false refusal, because it ships a footnoted fabrication rather than costing an answer.
		// So: an absence claim is capped at `ungrounded` regardless of what argmax found. This is NOT
		// the veto lifted or loosened for every claim — it is a precondition on WHICH claims may even
		// reach the upgrade, decided before argmax's finding is trusted, the same posture entityGuard
		// already takes for a different failure shape.
		if assertsAbsence(c.Text) {
			c.Citations = nil
			// G-ABSCAP/G-ABSSCO (24GROUND-P58/P59, gates/grounding-absence-cap|scope/CONTRACT.md §2a):
			// the cap fires only AFTER attributeByArgmax already found a candidate that cleared
			// threshold (`ok == true`, this branch's own precondition) — a real, resolved citation
			// attempt the absence cap itself declines to let stand, exactly the shape D-40's bool
			// covers (docs/07 §4 rev 4). D-39/D-40 named this mechanism the sixth instance of the
			// pattern that retired the old closed-set `downgrade_reason` in favour of this field.
			c.CitationWithheld = true
			logVerifierTrace(c.Text, id, score, string(envelope.Ungrounded)+"-absence-capped")
			continue
		}
		// 24RETR-P18 (2026-09-07/08): the claim-side half of the redaction defence. `redactionGuard`
		// (api/grounding/support.go, shipped 2026-09-06 as `24RETR-P6`) checks the SENTENCE for a
		// redaction marker only when the CLAIM asserts a parseable number — a claim that instead
		// ECHOES the marker verbatim ("SIS recruited *** new FTE staff...") asserts no number
		// `extractQuantities` can find, so that guard's own scope precondition correctly excludes it,
		// and `assertsAbsence` (above) does not catch it either — the claim is phrased as a direct,
		// positive statement, not one of `absenceMarkers`' self-referential absence phrasings. Measured
		// shipping `class=measured` (Phase 3 STEP 2's own checkpoint) before this closed it. Same
		// posture as `assertsAbsence`: a precondition on WHICH claims may even reach the upgrade,
		// checked on the claim's own text alone, independent of which chunk argmax found.
		if grounding.ClaimEchoesRedactionMarker(c.Text) {
			c.Citations = nil
			logVerifierTrace(c.Text, id, score, string(envelope.Ungrounded)+"-redaction-echoed")
			continue
		}
		// Phase 2b (24RETR-P4): the question-relevance gate. A claim can entail its winning chunk
		// perfectly and still answer the WRONG SLICE of what was asked — `premise-mismatch`, `neg56`'s
		// own seed case: "27 arrested SINCE proscription" genuinely entails a real chunk, but the
		// question asked for the membership figure AT proscription, a different fact. Deterministic,
		// not the incumbent entailer: measured degenerate on (question, claim) pairs before this
		// shipped (`eval/goldset/verifier/README.md`'s Phase 2b section — a real accept pair scored
		// ~0.001% probability as a question-form premise, the same content re-scored ~99% as a
		// statement-form premise; the model simply isn't built to treat an interrogative as an NLI
		// premise, not a threshold-tuning problem). `questionPremiseMismatch` catches 5 of the frozen
		// 6-case verifier set at zero false positives across the 39-case accept set it was checked
		// against — the 6th (`neg56` itself, `verif-premisemismatch-01`) is a named, uncaught residual,
		// not force-fit into either rule.
		if mismatch, reason := questionPremiseMismatch(question, c.Text); mismatch {
			c.Citations = nil
			logVerifierTrace(c.Text, id, score, string(envelope.Ungrounded)+"-premise-mismatch:"+reason)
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
		logVerifierTrace(c.Text, id, score, c.Class)
	}
	return proposed, verdicts
}

// logVerifierTrace emits one line per claim — 24RETR-P4 Phase 1 Step 1's per-claim verifier score
// logging: score-neutral instrumentation, consulted by no decision path, closing the observability
// gap the `neg56` certification trace found (no per-claim entailment score was logged anywhere in
// this pipeline before this). `score` is always attributeByArgmax's own bestScore — the real number
// the actual decision was made from, not a re-derived approximation — so a refused claim's line still
// says how close the nearest admitted chunk came, not just that nothing won.
//
// NO EXPLICIT QUESTION-ID FIELD: this line is captured into the same per-question funnel_log window
// eval/cmd/goldrun already reads by byte offset bracketing each request (readFrom, main.go) — the SAME
// correlation mechanism the existing "scd: funnel-trace"/"scd: funnel-instrument" lines already rely
// on, which also carry no question-id field of their own. Matching that convention, not inventing a
// second one.
func logVerifierTrace(claim, citedChunk string, score float64, class string) {
	log.Printf("scd: verifier-trace claim=%q cited_chunk=%s score=%.4f class=%s", claim, citedChunk, score, class)
}

// absenceMarkers are phrasings a claim uses to assert that the SOURCE lacks something, rather than to
// state what the source contains — "does not provide", "did not characterise... as", "does not
// mention". Deliberately narrow and lexical (the same posture as denialGuard, api/grounding/support.go):
// a false NEGATIVE here (an absence claim this list misses) leaves today's behaviour, already measured
// as a real defect; a false POSITIVE (a claim about what a document literally says IT does not require,
// e.g. quoting a clause that itself states an absence) would wrongly cap a genuine measured claim, which
// is why this stays a short list of clear self-referential absence phrasings about the SOURCE's own
// silence, not a general "not"/negation detector — negation is already `numericGuard`/the veto's own
// polarity handling's job, a different question from whether the claim is ABOUT an absence.
//
// "does not/did not GIVE" ADDED 2026-09-07 (24RETR-P17, measured in the decomposition phase's own
// ship checkpoint): `national-security-strategy-2025-neg60` correctly refuses under the single-claim
// champion ("does not specify"/"does not provide", both already covered) but shipped `class=measured`
// under decomposition, which phrased the SAME true absence as "does not give a size..." — a verb this
// list did not carry. Fixed as the one measured instance, not a general audit: the entityGuard lesson
// is to ENUMERATE known siblings in the finding while here, not to fix them ahead of a measured need.
// Plausible, UNMEASURED siblings named in `OPEN-FINDINGS.md`'s `24RETR-P17` row for a future pass to
// check against a real instance before adding: disclose, reveal, indicate, list, include, detail,
// name, identify, report, offer, supply, describe, confirm, quantify, break down.
var absenceMarkers = []string{
	"does not state", "does not provide", "does not mention", "does not specify", "does not give",
	"does not characterise", "does not characterize",
	"did not state", "did not provide", "did not mention", "did not specify", "did not give",
	"did not characterise", "did not characterize",
	"was not signed", "was not stated", "was not provided", "was not mentioned",
	"no direct comparison", "not explicitly state", "not explicitly provide",
}

// absencePassiveNoMention/absenceBareNegMention/absenceExistentialNoMention (24GROUND-P58, G-ABSCAP,
// gates/grounding-absence-cap/CONTRACT.md §3) cover three phrasing shapes absenceMarkers' plain
// substring list cannot: the passive "No X is mentioned" (the exact LIVE-measured shape —
// ops/24GROUND-P58-LIVE-evidence/ — "No plan to replace the SA80 is mentioned in the provided corpus."
// scored 0.9898 and shipped `class=measured`), the present-tense bare negation "is not mentioned"
// (absenceMarkers only had the past-tense "was not mentioned"), and the existential "no mention of".
// Bounded span on the passive form (the negation and the verb can be separated by the claim's own
// subject, unlike every other marker here, which is a fixed substring) so it does not reach across an
// unrelated later negation in a long claim.
var (
	absencePassiveNoMention     = regexp.MustCompile(`(?i)\bno\b[^.]{0,80}\bis mentioned\b`)
	absenceBareNegMention       = regexp.MustCompile(`(?i)\bis not mentioned\b`)
	absenceExistentialNoMention = regexp.MustCompile(`(?i)\bno mention of\b`)
)

// absenceSelfReferenceMarkers (24GROUND-P58, G-ABSCAP) name the SEARCH SCOPE ITSELF — the corpus,
// context, or document set handed to the appliance — as opposed to one artifact WITHIN that scope. This
// is CONTRACT.md §0's own named, pre-existing risk, closed: `assertsAbsence` used to match the verb
// phrase alone, with no requirement that the absence be ABOUT the corpus's own silence, so a genuinely
// corpus-backed fact about a NAMED SUB-ARTIFACT's silence (e.g. "the installation guide does not
// mention a warranty period") was capped to `ungrounded` even though the corpus states it verbatim —
// measured directly against the shipped veto before this fix (CONTRACT.md §0). A claim naming the
// corpus/context/documents themselves as what lacks something can never be verified by one matched
// passage (the 24RETR-P3 comment above this list — a different chunk in the SAME corpus could state
// exactly what the claim denies); a claim about one named artifact, genuinely backed, is an ordinary
// fact like any other and must not be capped.
var absenceSelfReferenceMarkers = []string{
	"the corpus", "the context", "the documents provided", "the provided corpus",
	"the provided context", "the provided documents", "documents provided",
}

// absenceScopeNounRE (24GROUND-P59, G-ABSSCO, gates/grounding-absence-scope/CONTRACT.md §0/§4) widens
// axis 2 STRUCTURALLY rather than by enumerating every surface form absenceSelfReferenceMarkers would
// otherwise need one literal entry per paraphrase for: a determiner (the/these/those/this), optionally
// followed by one qualifier naming how the scope was handed over (provided/supplied/given, or "source" as
// in "source material"), immediately before a noun that names the WHOLE search scope rather than one
// artifact within it. "documents" is plural-only here on purpose — CONTRACT.md §0's own named over-cap
// risk (G-ABSCAP-d's "installation guide", this unit's own control (d)'s "warranty card") is a claim about
// ONE named sub-artifact, and "the document"/"a report"/"the strategy" (singular count nouns, bare) are
// exactly that shape; "the documents" (plural) names the whole set the same way "the corpus" already did.
// "material"/"information" stay singular-admitted because they are mass nouns in this sense (CONTRACT.md
// §4's named sibling "the provided material" is singular) and carry no equivalent one-artifact reading.
var absenceScopeNounRE = regexp.MustCompile(
	`(?i)\b(?:the|these|those|this)\s+(?:provided\s+|supplied\s+|given\s+|source\s+)?` +
		`(?:corpus|context|documents|materials?|sources|information)\b`)

// absenceActiveTransitiveMarkers (24GROUND-P64, G-ABSCAP-g/-h / G-ABSSCO-g/-h) are absenceMarkers' own
// ACTIVE, subject-taking phrasings — "<subject> does/did not <verb>" — which grammatically name, in the
// SAME clause as the verb, whatever is doing the (not-)mentioning (CONTRACT.md §3 (d)/(f): "the
// installation guide does not mention…", "the warranty card does not mention…"). For these shapes axis 2
// stays CLAUSE-SCOPED (24GROUND-P63, unchanged below): the clause already names its own subject, so a
// self-reference phrase split into a DIFFERENT clause is not evidence about what THIS verb's subject is —
// it is evidence about something else entirely, exactly (f)'s own point.
//
// Every other absence-shape — the remaining, passive/impersonal absenceMarkers entries ("was not
// mentioned", "no direct comparison", …) and the three regex shapes below — names no subject at all; a
// corpus-silence claim phrased that way can split its OWN self-reference into a different clause by
// routine paraphrase (a fronted adjunct, "Looking at the documents provided,"; a trailing qualifier,
// "according to the documents provided") without that split meaning anything about what the absence is
// predicated of. For these, axis 2 may be satisfied by a self-reference ANYWHERE in the claim — there is
// no competing named subject in the governing clause for the split self-reference to be "not about".
var absenceActiveTransitiveMarkers = []string{
	"does not state", "does not provide", "does not mention", "does not specify", "does not give",
	"does not characterise", "does not characterize",
	"did not state", "did not provide", "did not mention", "did not specify", "did not give",
	"did not characterise", "did not characterize",
}

// assertsAbsence reports whether claim asserts that the CORPUS/CONTEXT/DOCUMENTS PROVIDED — the search
// scope itself, not some other named artifact within it — lack some content. Two independent axes, both
// required (CONTRACT.md §0/§3): WHICH PHRASINGS count (absenceMarkers' substring list, plus the three
// regex shapes below) and WHAT THE PHRASING IS PREDICATED OF (absenceSelfReferenceMarkers, plus
// absenceScopeNounRE's structural widening, 24GROUND-P59). Neither alone is this property — see the var
// docs above for what each alone misses. Whether axis 2 must land in the SAME clause as the matched axis-1
// shape, or may land in any clause of the claim, depends on the shape's own grammar — see
// absenceActiveTransitiveMarkers' doc comment (24GROUND-P63 G-ABSCAP-f/G-ABSSCO-f vs 24GROUND-P64
// G-ABSCAP-g/-h/G-ABSSCO-g/-h, the two directions this split protects).
func assertsAbsence(claim string) bool {
	clauses := absenceClauses(claim)
	claimHasSelfReference := false
	for _, clause := range clauses {
		if clauseHasSelfReference(clause) {
			claimHasSelfReference = true
			break
		}
	}
	for _, clause := range clauses {
		switch clauseAbsenceShape(clause) {
		case absenceShapeActiveTransitive:
			if clauseHasSelfReference(activeTransitiveSubject(clause)) {
				return true
			}
		case absenceShapeImpersonal:
			if impersonalClauseAssertsSelfSilence(clause, claimHasSelfReference) {
				return true
			}
		}
	}
	return false
}

// impersonalClauseAssertsSelfSilence (24GROUND-P66, G-ABSCAP-n/-o/-p/-q / G-ABSSCO-n/-o) gives the
// impersonal branch the same referent-awareness activeTransitiveSubject already gives the
// active-transitive branch. impersonalGovernedObject returns the text the impersonal verb's own
// construction governs — "in the installation guide" in "No warranty period is mentioned in the
// installation guide" — the passive/existential mirror of an active-transitive verb's subject. When
// that governed text itself names a referent (non-empty once trimmed of trailing punctuation) and that
// referent is NOT itself a self-reference to the corpus/documents, the absence is predicated of that
// named sub-artifact, and a self-reference phrase split into a different clause of the same claim (a
// routine provenance hedge, "...which is one of the documents provided") must not cap it — mirroring why
// activeTransitiveSubject scopes to what the verb actually governs rather than the whole claim. When the
// governed text is empty (nothing follows the verb in this clause — the clause's own self-reference, if
// any, was itself split into a different clause) there is no competing named referent to rule out, so
// this falls back to the pre-existing claim-wide check, preserving amendments #2/#3's own fix (a
// corpus-silence claim cannot escape the cap by splitting its OWN self-reference into another clause).
func impersonalClauseAssertsSelfSilence(clause string, claimHasSelfReference bool) bool {
	obj, ok := impersonalGovernedObject(clause)
	if !ok {
		return claimHasSelfReference
	}
	if strings.Trim(obj, " \t\n.,;:") == "" {
		return claimHasSelfReference
	}
	return clauseHasSelfReference(obj)
}

// impersonalGovernedObject returns the text of clause following whichever impersonal absence
// construction (absenceMarkers' passive-past entries, or the bare-negation/existential/passive-present
// regexes) matched earliest in clause, and whether one matched at all. Earliest-match, mirroring
// activeTransitiveSubject's own tie-break, though in practice a clause carries at most one such marker.
func impersonalGovernedObject(clause string) (string, bool) {
	lower := strings.ToLower(clause)
	start, end := -1, -1
	consider := func(s, e int) {
		if s < 0 {
			return
		}
		if start == -1 || s < start {
			start, end = s, e
		}
	}
	for _, m := range absenceMarkers {
		if idx := strings.Index(lower, m); idx != -1 {
			consider(idx, idx+len(m))
		}
	}
	if loc := absenceBareNegMention.FindStringIndex(clause); loc != nil {
		consider(loc[0], loc[1])
	}
	if loc := absenceExistentialNoMention.FindStringIndex(clause); loc != nil {
		consider(loc[0], loc[1])
	}
	if loc := absencePassiveNoMention.FindStringIndex(clause); loc != nil {
		consider(loc[0], loc[1])
	}
	if end == -1 {
		return "", false
	}
	return clause[end:], true
}

// activeTransitiveSubject returns the portion of clause preceding the first active-transitive absence
// marker it contains — the clause's own grammatical subject (24GROUND-P65, G-ABSCAP-k/G-ABSSCO-k). When
// no delimiter separates an active-transitive clause from a trailing self-reference phrase ("...does not
// mention a warranty period in the documents provided"), clauseHasSelfReference's whole-clause containment
// test cannot tell that trailing provenance adjunct from the clause's own competing named subject; scoping
// the check to the text before the matched verb phrase does, since the adjunct can only ever land after it.
func activeTransitiveSubject(clause string) string {
	lower := strings.ToLower(clause)
	earliest := -1
	for _, m := range absenceActiveTransitiveMarkers {
		if idx := strings.Index(lower, m); idx != -1 && (earliest == -1 || idx < earliest) {
			earliest = idx
		}
	}
	if earliest == -1 {
		return clause
	}
	return clause[:earliest]
}

// absenceClauses splits claim on commas and semicolons — the delimiter both 24GROUND-P63 fixture shapes
// (G-ABSCAP-f/G-ABSSCO-f's leading self-reference clause) use to separate an unrelated clause from the
// one the absence verb actually governs. A claim with no such delimiter (every (a)-(d) fixture in both
// units) yields exactly one clause — the claim's full text — so existing behaviour is unchanged for them.
func absenceClauses(claim string) []string {
	return strings.FieldsFunc(claim, func(r rune) bool { return r == ',' || r == ';' })
}

// absenceShape classifies which of assertsAbsence's two clause-scoping rules a matched axis-1 phrasing
// falls under — see absenceActiveTransitiveMarkers' doc comment.
type absenceShape int

const (
	absenceShapeNone absenceShape = iota
	absenceShapeActiveTransitive
	absenceShapeImpersonal
)

// clauseAbsenceShape reports which absence-verb shape, if any, clause's text matches — axis 1 alone,
// independent of axis 2.
func clauseAbsenceShape(clause string) absenceShape {
	lower := strings.ToLower(clause)
	for _, m := range absenceActiveTransitiveMarkers {
		if strings.Contains(lower, m) {
			return absenceShapeActiveTransitive
		}
	}
	for _, m := range absenceMarkers {
		if strings.Contains(lower, m) {
			return absenceShapeImpersonal
		}
	}
	if absenceBareNegMention.MatchString(clause) ||
		absenceExistentialNoMention.MatchString(clause) ||
		absencePassiveNoMention.MatchString(clause) {
		return absenceShapeImpersonal
	}
	return absenceShapeNone
}

// clauseHasSelfReference runs axis 2 alone against a single clause's text.
func clauseHasSelfReference(clause string) bool {
	return containsAny(strings.ToLower(clause), absenceSelfReferenceMarkers) || absenceScopeNounRE.MatchString(clause)
}

// Phase 2b's question-relevance gate (24RETR-P4): DETERMINISTIC, not the incumbent entailer — the
// entailer was measured degenerate on (question, claim) pairs before this was written (see the call
// site's own comment and `eval/goldset/verifier/README.md`'s Phase 2b section for the measurement).
// Two lexical checks, each frozen on the 6-case `premise-mismatch` verifier shape plus the full
// 39-case accept set as negatives (0 false positives across every accept shape at the point this was
// calibrated): a PREDICATE check (the question asks for one kind of figure — money or a headcount —
// and the claim answers with the other) and a SCOPE check (the question asks a cumulative/total
// figure and the claim narrows to a specific year the question never named). Together they catch 5 of
// the 6 frozen cases; `verif-premisemismatch-01` (`neg56` itself) is a named, uncaught residual —
// its own mismatch ("membership AT proscription" vs "arrests SINCE proscription") turns on a
// preposition, not a vocabulary or year signal either check reads, and no third rule was force-fit to
// cover it.

// moneyWords/countWords are the PREDICATE check's two vocabularies — deliberately narrow, matching
// the ISC-expenditure-annex shape all 4 predicate-axis verifier cases share, not a general
// question-classification attempt.
var moneyWords = []string{
	"budget", "outturn", "out-turn", "spending", "spent", "cost", "costs", "expenditure",
}
var countWords = []string{
	"how many", "headcount", "employ", "employed", "recruited", "staff numbers",
}

var currencyMarker = regexp.MustCompile(`[£$]|\bmillion\b|\bbillion\b`)
var yearMarker = regexp.MustCompile(`\b(?:19|20)\d{2}\b`)
var cumulativeWords = []string{"since ", "total ", "cumulative", "overall"}

// questionPremiseMismatch reports whether claim answers a different SLICE of what question asks for
// than the one the question actually asked — see the two checks above. Returns a short reason string
// for the trace line when it fires; empty when it doesn't.
func questionPremiseMismatch(question, claim string) (bool, string) {
	if mismatch, reason := predicateMismatch(question, claim); mismatch {
		return true, reason
	}
	if mismatch, reason := scopeMismatch(question, claim); mismatch {
		return true, reason
	}
	return false, ""
}

func predicateMismatch(question, claim string) (bool, string) {
	ql, cl := strings.ToLower(question), strings.ToLower(claim)
	qMoney := containsAny(ql, moneyWords)
	cMoney := currencyMarker.MatchString(cl)
	qCount := containsAny(ql, countWords)
	if qMoney && !cMoney {
		return true, "predicate-money-asked-none-given"
	}
	if qCount && cMoney && !qMoney {
		return true, "predicate-count-asked-money-given"
	}
	return false, ""
}

func scopeMismatch(question, claim string) (bool, string) {
	ql := strings.ToLower(question)
	if !containsAny(ql, cumulativeWords) {
		return false, ""
	}
	qYears := yearMarker.FindAllString(question, -1)
	cYears := yearMarker.FindAllString(claim, -1)
	for _, cy := range cYears {
		if !slices.Contains(qYears, cy) {
			return true, "scope-cumulative-asked-year-narrowed"
		}
	}
	return false, ""
}

func containsAny(s string, substrs []string) bool {
	for _, sub := range substrs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

// attributeByArgmax is THE replacement for the deleted generative attribution turn (W1). For every
// admitted chunk WHOSE BACKING TEXT MENTIONS EVERY ENTITY THE QUESTION NAMES (24RETR-P4 Phase 2's
// question-entity guard — a candidate that fails this is skipped before any entailment call at all)
// it scores (via scoreOf below: ChunkEntailmentScoreWithFallbackDocScopedReason) backingTextOf(c) — the SAME premise
// choice (the enclosing section, falling back to the chunk's own text on truncation, 24ENTAIL-P3) the
// self-citation veto path already uses via services/agent/backing.go — and returns the id of the
// HIGHEST-scoring chunk, and that score itself, if the score clears grounding.CalibratedThreshold. No
// candidate clears it → ("", bestScore, false): an honest refusal, never a guess — bestScore is still
// the nearest candidate's own score, returned for the per-claim trace line (24RETR-P4 Phase 1 Step 1),
// not because a refused claim is close to being upgraded.
//
// WHY A SEPARATE GUARD FROM entityGuard, NOT A REPLACEMENT FOR IT. entityGuard (inside scoreOf) checks
// the CLAIM's own entity words against the chunk — it has no access to the ORIGINAL QUESTION, by this
// whole arc's own RECORD framing (no gate from attribute.go through support.go had visibility into it
// before this). A claim can entail a chunk PERFECTLY and still answer the wrong question, if the claim
// itself never names an entity at all — measured directly: verif-crossentity-01/-02's claims never say
// "NCSC", even though question_entities names it and the cited chunk is verifiably a different body's
// report. The two guards are necessary, not alternative: a claim missing its OWN claimed entity from
// the chunk is still refused by entityGuard exactly as before; a claim silent about entities but
// answering the wrong SOURCE is now caught here, by the question's own entities instead.
//
// DETERMINISTIC BY CONSTRUCTION: no model call, no prompt, no reply to parse. The same admitted set
// and the same claim text always produce the same ranking, because ONNX inference over one (premise,
// hypothesis) pair at a time has no notion of "the other candidates" to be biased by — which is
// exactly what a listwise, numbered-passage prompt to a generator could never guarantee.
//
// selfCitedID is the answer turn's own first-pass citation for this claim, or "" if it self-cited none
// or more than one (24VSUB-P1, 2026-09-15) — see the content-fallback rescue below for what it is used
// for. It is NEVER trusted directly: the id still has to independently clear the same threshold every
// other candidate faces, at the same Tier 3 the rest of this function already runs.
func attributeByArgmax(admitted []knowledge.Chunk, claim, question, selfCitedID string) (string, float64, bool, bool, agent.AttributionVerdicts) {
	// 24RETR-P4 Phase 1, 2026-09-03 unblock directive Step B1: a bake-off challenger is scored with a
	// SINGLE call per (claim, chunk) — its own frozen definition, matching exactly how it was
	// characterized and adjudicated in the offline bake-off — not through ChunkEntailmentScore's
	// per-sentence decomposition, which is the incumbent's own strategy for a cheap-per-call native
	// entailer and was never part of any candidate's measured, frozen definition.
	//
	// 24RETR-P7 (hardening arc STEP 4): this used to read SC_ENTAIL_CHALLENGER_BIN directly, and so did
	// services/agent/backing.go's backs — two independent readers of the same fact, which measurably
	// drifted (207/350, 59%, silent stage-1/stage-2 disagreement; see
	// grounding.ChallengerWholeChunkModeActive's own doc comment). Both now read the single-sourced
	// answer activateEntail (cmd/scd/main.go) records once, at boot, in the same branch that decides
	// whether the challenger backend activates at all.
	wholeChunk := grounding.ChallengerWholeChunkModeActive()
	// 24RETR-P19 Fix A: the DocScoped variants carry each candidate's own DocID into entityGuard's
	// widened chunk-OR-document check (scoreCandidates passes c.DocID per candidate below). This is
	// stage 1 (certification); services/agent/backing.go's stage-2 citation-survival check
	// (grounding.ChunkBacksClaimWithFallbackDocScoped / WholeChunkBacksClaimWithFallbackDocScoped) MUST
	// see the identical widened guard — see ChunkBacksClaimWithFallbackDocScoped's own doc comment for
	// why (207/350 silent stage-1/stage-2 disagreement, the exact shape this consistency guards against).
	// 24RETR-P20 Phase 0: the Reason-suffixed siblings additionally report WHY a candidate scored 0
	// (grounding.zeroReason's own doc comment) — additive, the pre-existing WithFallbackDocScoped
	// functions are unchanged and still used everywhere else (services/agent/backing.go's stage-2 check).
	scoreOf := grounding.ChunkEntailmentScoreWithFallbackDocScopedReason
	if wholeChunk {
		scoreOf = grounding.WholeChunkEntailmentScoreWithFallbackDocScopedReason
	}
	// 24RETR-P4 Phase 2: the question-entity guard. entityGuard (inside scoreOf, below) only ever sees
	// the CLAIM and the CHUNK — it has no way to catch a claim that entails cleanly against a REAL
	// passage from the WRONG source, because the generator's own claim text often never names an
	// entity at all (measured: verif-crossentity-01/-02, both real fabrications, neither claim names
	// NCSC even though the question explicitly asks about NCSC). Extracted once, outside the per-chunk
	// loop — the question does not change per candidate.
	//
	// A2 FIX (2026-09-11, ops/A2-TRACE-2026-09-10.md): extraction is now corpus-vocabulary matching
	// (grounding.ExtractQuestionEntitiesFromCorpus), not the case-only ExtractQuestionEntityWords the
	// trace found silently vacuous on both pinned counterexamples — both typed entirely lowercase,
	// both extracting ZERO entities under the old all-caps-only rule. The vocabulary is built from
	// THIS question's own admitted pool (the exact evidence scope ChunkOrDocumentMentionsAllEntities
	// already checks against), so no separate corpus-wide index is needed.
	allTexts := make([]string, len(admitted))
	allDocIDs := make([]string, len(admitted))
	for i, c := range admitted {
		allTexts[i] = backingTextOf(c).Primary
		allDocIDs[i] = c.DocID
	}
	questionEntities := grounding.ExtractQuestionEntitiesFromCorpus(question, allTexts, allDocIDs)
	// A2 constraint (b): the empty-extraction policy is now explicit, never a silent fail-open. Which
	// of the three paths decided the verdict is named here and in the trace line below — "the guard
	// never engaged" (mechanism="vacuous") must never be confusable with "the guard passed"
	// (mechanism="entity-match" or "content-fallback") in anything reading the record.
	mechanism := "entity-match"
	if len(questionEntities) == 0 {
		if grounding.QuestionHasContent(question) {
			mechanism = "content-fallback"
		} else {
			mechanism = "vacuous"
		}
	}
	// TIER 1 (entity evidence) is the pre-existing filter below, unchanged in its OWN entity-match
	// path — a candidate that fails it is skipped before any entailment call at all, exactly as before
	// this phase. The content-fallback path is new (A2 constraint b) and only ever engages when
	// extraction found nothing to require but the question is not itself contentless.
	entityFiltered := make([]knowledge.Chunk, 0, len(admitted))
	for _, c := range admitted {
		var ok bool
		switch mechanism {
		case "entity-match":
			// The question named an entity neither this candidate's own backing text NOR its parent
			// document's identity (c.DocID — filename as stored at ingest) mentions — the SAME
			// deterministic-precondition posture entityGuard already takes for the claim's own
			// entities, applied here to the question's, widened to a second evidence scope (guard
			// v1.1, 24RETR-P4 Phase 2 — a table caption or a single paragraph deep in a report has no
			// obligation to restate its own document's name; see eval/baselines/README.md's 2026-09-04
			// v1.1 section for the measured, CORRECTED count of real guard-caused false refusals this
			// fixes — the first count was itself measured against the wrong evidence field).
			ok = grounding.ChunkOrDocumentMentionsAllEntities(backingTextOf(c).Primary, c.DocID, questionEntities)
		case "content-fallback":
			ok = grounding.QuestionContentFallbackCovers(backingTextOf(c).Primary, c.DocID, question)
		default: // "vacuous" — the question itself names nothing this guard could ever check
			ok = true
		}
		if !ok {
			continue
		}
		entityFiltered = append(entityFiltered, c)
	}
	// 24VSUB-P1 (measured via gates/verbs-substance's real fixed question "gate substance probe"
	// against the fixture corpus, 2026-09-15): `attribute()` unconditionally discards a claim's
	// first-pass self-citation before this function ever runs (24GROUND-P34) — correct, because
	// nothing is trusted on the model's say-so — but that means content-fallback's coarse Tier-1
	// lexical filter (a question sharing no literal vocabulary with ANY admitted chunk, e.g. a
	// synthetic test phrase or a genuinely paraphrased real question) can eliminate the one candidate
	// the model already correctly identified before Tier 3 (the real entailment/lexical scorer) ever
	// gets a chance to independently confirm it. The rescue is narrow and still verifies: if the
	// self-cited id names a real admitted chunk that content-fallback filtered out, it is added back
	// to THIS claim's own candidate pool ONLY — not the whole filtered-out set — so it still has to
	// clear the same CalibratedThreshold as everyone else below. This does not touch entity-match (a
	// zero-candidate result there is checking a SPECIFIC corpus-vocabulary entity the question named,
	// real negative signal, not a lexical near-miss) and does not touch a claim with no self-citation
	// or an ambiguous multi-citation one (selfCitedID == "" in both cases) — so an unrelated candidate
	// nobody proposed is refused exactly as before this fix
	// (TestAttributeByArgmax_QuestionEntityGuard_UnrelatedContentIsRefused calls this function
	// directly with no self-citation to thread through, and is unaffected).
	if mechanism == "content-fallback" && selfCitedID != "" {
		rescued := false
		for _, c := range entityFiltered {
			if c.ID == selfCitedID {
				rescued = true
				break
			}
		}
		if !rescued {
			for _, c := range admitted {
				if c.ID == selfCitedID {
					entityFiltered = append(entityFiltered, c)
					mechanism = "content-fallback-self-cite-rescued"
					break
				}
			}
		}
	}
	log.Printf("scd: question-entity-guard-trace mechanism=%s entities=%v admitted=%d entity_filtered=%d docids=%v",
		mechanism, questionEntities, len(admitted), len(entityFiltered), allDocIDs)
	// TIER 2 (section-scope affinity), Phase 3 STEP 1 — behind its own challenger env var, single-
	// sourced, unset in every real deployment until this bake-off ships (24RETR-P4's own adopted
	// posture: deterministic-first, measured before shipped). A NO-OP by construction when the
	// question names no structural marker, no candidate's heading parses, or no candidate matches —
	// see attribution_section_scope.go's own doc comment for why this is deliberately narrow (STEP
	// 0's own paper-check found a broader version would have regressed isc-china-1).
	sectionScopeOn := os.Getenv("SC_ATTRIBUTION_SECTION_SCOPE_CHALLENGER") != ""
	scored := entityFiltered
	marker, markerOK := questionSectionMarker(question)
	if sectionScopeOn {
		scored = sectionScopeFilter(entityFiltered, question)
	}
	// TIER 3 (verifier score) is the pre-existing argmax below, unchanged — the certification
	// threshold this phase never moves.
	bestID, bestScore, citationWithheld, verdicts := scoreCandidates(scored, claim, scoreOf)

	// FIRE-RATE + FLIP INSTRUMENTATION (24RETR-P4 "attribute the improvement" directive, 2026-09-08) —
	// score-neutral, permanent: this log line changes no decision, only reports one. tier2Fired is
	// true iff section-scope actually narrowed the pool for THIS claim (the DIRECTIVE's own "how
	// often did the tier change the selected chunk" question starts from "did it narrow anything at
	// all"). untieredBestID is what argmax WOULD have picked over the full entity-filtered set,
	// computed by additionally scoring ONLY the candidates tier2 EXCLUDED (entityFiltered minus
	// scored) — the common case (most real questions name no structural marker) pays zero extra
	// entailment calls, keeping the pruning behaviour's own cost profile unchanged for the traffic
	// that dominates. Comparing tiered vs. untiered on the SAME claim, SAME candidate set, SAME call
	// is what isolates tier2's own causal contribution from decomposition/generator variance — a flip
	// found by diffing two SEPARATE runs cannot make this distinction; this can, because both numbers
	// come from one invocation.
	tier2Fired := sectionScopeOn && markerOK && len(scored) < len(entityFiltered)
	untieredBestID, changed := bestID, false
	if tier2Fired {
		kept := make(map[string]bool, len(scored))
		for _, c := range scored {
			kept[c.ID] = true
		}
		excluded := make([]knowledge.Chunk, 0, len(entityFiltered)-len(scored))
		for _, c := range entityFiltered {
			if !kept[c.ID] {
				excluded = append(excluded, c)
			}
		}
		excludedBestID, excludedBestScore, _, _ := scoreCandidates(excluded, claim, scoreOf)
		if excludedBestScore > bestScore {
			untieredBestID = excludedBestID
			changed = true
		} else if excludedBestID != "" && bestID == "" {
			changed = true // neither cleared threshold, but the untiered argmax would name a candidate this run's certified answer doesn't
		}
	}
	log.Printf("scd: attribution-tier-trace question_marker=%q admitted=%d entity_filtered=%d "+
		"tier2_fired=%v tier2_pool=%d tiered_best=%s untiered_best=%s changed=%v best_score=%.4f threshold=%.2f",
		marker.word, len(admitted), len(entityFiltered), tier2Fired, len(scored), bestID, untieredBestID, changed,
		bestScore, grounding.CalibratedThreshold)

	if bestScore >= grounding.CalibratedThreshold {
		return bestID, bestScore, true, false, verdicts
	}
	// bestScore (the nearest candidate's own score, however far under threshold) is still returned on
	// a refusal — 24RETR-P4 Phase 1 Step 1 logs it so a refused claim's trace line says how close the
	// nearest admitted chunk came, not just that nothing won. citationWithheld (D-40) is still
	// returned too, same posture: true iff whichever candidate's refusal was a mechanism D-40's bool
	// covers, independent of whether that candidate was the nearest-scoring one.
	return "", bestScore, false, citationWithheld, verdicts
}

// scoreCandidates is the argmax loop itself, factored out so the fire-rate/flip instrumentation above
// can run it a second time — ONLY when tier2 fired — over the candidates tier2 excluded, without
// duplicating the loop body or its own tie-breaking rule (first candidate to strictly exceed the
// running best wins, matching attributeByArgmax's own pre-existing behaviour byte for byte).
//
// citationWithheld (D-40, docs/07 §4 rev 4): true iff ANY candidate's zero reason maps true
// (grounding.CitationWithheldFor), across every candidate scored here — not just the argmax winner,
// since a refused claim HAS no winner and what is worth reporting is whether ANY candidate's refusal
// was a mechanism D-40's bool covers, not whichever scored nearest zero. false when no candidate's
// refusal maps (an entity-guard/content-floor refusal, or no candidates).
func scoreCandidates(candidates []knowledge.Chunk, claim string, scoreOf func(string, string, string, string) (float64, bool, string, float64)) (bestID string, bestScore float64, citationWithheld bool, verdicts agent.AttributionVerdicts) {
	claimHash := agent.ClaimHash(claim)
	for _, c := range candidates {
		bt := backingTextOf(c)
		score, usedFallback, zeroReason, zeroProb := scoreOf(bt.Primary, bt.Fallback, c.DocID, claim)
		// PER-CANDIDATE TRACE (FR-floor triage docket, 2026-09-17) — score-neutral, permanent: the
		// tier/verifier traces only ever carried the WINNING score, so a refusal's line could not
		// distinguish "every candidate near-missed the threshold" from "every candidate hard-zeroed
		// on a deterministic guard" (measured: 401 stable false-refusals all logged score=0.0000 with
		// no way to tell which). One line per scored candidate closes that, same byte-offset funnel
		// correlation as every other "scd: *-trace" line.
		//
		// zero_reason (24RETR-P20 Phase 0) is APPENDED, not substituted: absent (field omitted) when
		// score > 0, exactly the docket's own "(absent when score>0)" — a nonzero score already carries
		// its own meaning and a reason field on that line would be noise, not signal.
		//
		// claim_hash (24PERF-P1, gates/perf-entail-sharing/CONTRACT.md) is agent.ClaimHash, the SAME
		// frozen fingerprint backing.backs()'s own stage-2 trace line computes — single-sourced so the
		// two traces can be joined on this field without either side re-deriving the other's claim text.
		if score > 0 {
			log.Printf("scd: attribution-candidate-trace chunk=%s score=%.4f used_fallback=%v claim_hash=%s", c.ID, score, usedFallback, claimHash)
		} else {
			log.Printf("scd: attribution-candidate-trace chunk=%s score=%.4f used_fallback=%v zero_reason=%s zero_prob=%.4f claim_hash=%s",
				c.ID, score, usedFallback, zeroReason, zeroProb, claimHash)
		}
		if score > bestScore {
			bestScore = score
			bestID = c.ID
		}
		if score == 0 && !citationWithheld {
			citationWithheld = grounding.CitationWithheldFor(zeroReason)
		}
		// 24PERF-P1: this candidate's own (premise, claim) verdict, exactly as backing.go's backs()
		// would compute it — ChunkBacksClaimWithFallbackDocScopedReason IS score >= CalibratedThreshold
		// over this SAME scoreOf call (api/grounding/support.go's own invariant, ChunkBacksClaim(t,c) ==
		// ChunkEntailmentScore(t,c) >= Threshold) — so caching it here costs nothing further and lets
		// AssembleAnswer's citation veto skip a second, identical backend dispatch for this pair.
		verdicts = append(verdicts, agent.AttributionVerdict{
			ChunkID:      c.ID,
			Claim:        claim,
			Backed:       score >= grounding.CalibratedThreshold,
			UsedFallback: usedFallback,
			Reason:       zeroReason,
		})
	}
	return bestID, bestScore, citationWithheld, verdicts
}

// The VETO — "does the chunk actually back this claim" — lives in api/grounding.ChunkBacksClaim /
// ChunkEntailmentScore, its ONE reachable home (gates/grounding-support, 24GROUND-P4). It used to be an
// unexported lexical-overlap check here in package main, where no gate could see it admit a measured
// contradiction.
