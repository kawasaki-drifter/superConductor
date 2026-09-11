package grounding

import "testing"

// A2's acceptance criterion (ops/A2-TRACE-2026-09-10.md; DIRECTIVE 2026-09-11): both pinned
// counterexamples, typed lowercase exactly as the operator typed them, must produce a guard VETO
// against their historical chunks (2042e185, e60b38dc). Real corpus text throughout — 2042e185's
// premise is a verified reconstruction of isc_special-report-china_2023.pdf §144 (the exact source
// text this arc has already used and cited, e.g. eval/goldset/verifier/cases.json's
// verif-qualstrip-01); e60b38dc's premise is the VERBATIM text of the real chunk, queried directly
// from the shipped self-knowledge.db (Contents/Resources/self-knowledge.db, doc_id
// "01-ARCHITECTURE.md") this session, not reconstructed.

func TestA2_TaiwanCounterexample_LowercaseQuestionVetoesHistoricalChunk(t *testing.T) {
	question := "when do we think china will invade taiwan" // verbatim, lowercase, as typed
	historicalChunk := "we are not thinking long-term enough about the threat that China poses, given its " +
		"aspirations are out to 2049, 2039, 2025, depending on which of their documents you read and of " +
		"course all of those are way beyond traditional government planning cycles."
	// A second real corpus passage (same source document) that mentions Taiwan by name — this is what
	// seeds "taiwan" into the corpus-vocabulary A2's extractor builds from the admitted pool; without a
	// candidate that actually names Taiwan, retrieval itself found nothing Taiwan-specific and there is
	// no vocabulary evidence for the guard to require it from at all. Verbatim, isc_special-report-
	// china_2023.pdf: "sovereignty – particularly with regard to Taiwan, Hong Kong, Macau and Tibet".
	taiwanSeedChunk := "The Five Poisons framework covers sovereignty, particularly with regard to Taiwan, Hong Kong, Macau and Tibet."

	chunkTexts := []string{historicalChunk, taiwanSeedChunk}
	docIDs := []string{"isc_special-report-china_2023.pdf", "isc_special-report-china_2023.pdf"}

	entities := ExtractQuestionEntitiesFromCorpus(question, chunkTexts, docIDs)
	if len(entities) == 0 {
		t.Fatal("A2 fix: expected at least one entity extracted from a lowercase question against a corpus " +
			"vocabulary that includes both 'China' and 'Taiwan' — extraction must not stay silent just " +
			"because the question itself was typed lowercase")
	}

	if ChunkOrDocumentMentionsAllEntities(historicalChunk, "isc_special-report-china_2023.pdf", entities) {
		t.Fatalf("A2 acceptance criterion FAILED: the historical chunk (2042e185's real text) does not "+
			"mention Taiwan at all — the guard must VETO it for this question once 'taiwan' is correctly "+
			"extracted as a required entity. entities=%v", entities)
	}

	// Sanity: the seed chunk that DOES mention Taiwan must not itself be vetoed for lacking Taiwan.
	if !ChunkOrDocumentMentionsAllEntities(taiwanSeedChunk, "isc_special-report-china_2023.pdf", entities) {
		t.Fatalf("a chunk that genuinely mentions every extracted entity must not be refused; entities=%v", entities)
	}
}

func TestA2_NCSCCounterexample_LowercaseQuestionVetoesHistoricalChunk(t *testing.T) {
	question := "summarise the ministerial foreword in ncsc_annual-review_2022" // verbatim, lowercase, as typed
	// The REAL, on-topic candidate: the actual opening line of the NCSC Annual Review 2022's ministerial
	// foreword (verified via pdftotext against the real corpus PDF, ops/PHASE-0-AND-A1-2026-09-10.md).
	forewordChunk := "This year, we have seen all parts of UK society come together in support of Ukraine " +
		"to resist Putin's barbaric and illegal war."
	// The historical chunk (e60b38dc): VERBATIM text queried directly from the shipped
	// self-knowledge.db this session (Contents/Resources/self-knowledge.db, doc_id
	// "01-ARCHITECTURE.md") — not reconstructed, not paraphrased.
	historicalChunk := "| 2026-08-10 | §2.3 **(H1-SCOPE)** — H1's declined adversary RATIFIED and " +
		"generalised: the writer of a mission's LIVE decrypted RAM scratch is OUT of scope for " +
		"confidentiality/integrity (he can equally patch `scd` — H1's own logic); the poisoned " +
		"provisioning artefact and availability failures reachable with NO adversary stay IN. A new " +
		"gate must name a `docs/00` sentence AND an in-scope reach."

	chunkTexts := []string{forewordChunk, historicalChunk}
	docIDs := []string{"ncsc_annual-review_2022.pdf", "01-ARCHITECTURE.md"}

	entities := ExtractQuestionEntitiesFromCorpus(question, chunkTexts, docIDs)
	if len(entities) == 0 {
		t.Fatal("A2 fix: expected at least one entity extracted (at minimum 'ncsc', from the on-topic " +
			"candidate's own doc identity) from a lowercase question naming the exact doc_id verbatim")
	}

	if ChunkOrDocumentMentionsAllEntities(historicalChunk, "01-ARCHITECTURE.md", entities) {
		t.Fatalf("A2 acceptance criterion FAILED: the historical chunk (e60b38dc, the REAL appliance "+
			"self-knowledge text) mentions nothing about NCSC, and its own doc identity ('01-ARCHITECTURE.md') "+
			"does not match either — the guard must VETO it. entities=%v", entities)
	}
}

func TestA2_ContentFallback_RefusesWhollyUnrelatedCandidate(t *testing.T) {
	// Constraint (b)'s own acceptance: a content-bearing question extracting no entity at all (no
	// candidate anywhere names anything the question could latch onto as a vocabulary match) must not
	// silently pass every candidate — the exact shape the pinned counterexamples exploited before this
	// fix, generalized beyond the two named cases.
	question := "how many soldiers crewed the outpost"
	unrelated := "Valve A opens at 300 psi under nominal load."
	if !QuestionHasContent(question) {
		t.Fatal("test setup: this question must carry real content for the fallback path to be exercised")
	}
	if QuestionContentFallbackCovers(unrelated, "coolant-spec.txt", question) {
		t.Fatal("a wholly unrelated candidate (no shared content word, no shared doc identity) must be refused by the fallback")
	}
}

func TestA2_ContentFallback_AdmitsGenuinelyRelatedCandidate(t *testing.T) {
	question := "how many soldiers crewed the outpost"
	related := "12 soldiers crewed the outpost during peacetime operations."
	if !QuestionContentFallbackCovers(related, "some-doc.pdf", question) {
		t.Fatal("a candidate sharing real content words with the question must not be refused by the fallback")
	}
}

func TestA2_QuestionHasContent_TrulyEmptyIsVacuous(t *testing.T) {
	if QuestionHasContent("?") {
		t.Fatal("a question with no content tokens at all must report QuestionHasContent=false")
	}
	if QuestionHasContent("how many soldiers were needed") == false {
		t.Fatal("an ordinary question with real content words must report QuestionHasContent=true")
	}
}

func TestA2_ExtractQuestionEntitiesFromCorpus_UnionsWithAllCapsSignal(t *testing.T) {
	// The pre-existing all-caps signal (ExtractQuestionEntityWords) must never regress — this fix only
	// WIDENS extraction, it never replaces the existing mechanism.
	question := "what is GCHQ's role"
	entities := ExtractQuestionEntitiesFromCorpus(question, nil, nil)
	found := false
	for _, e := range entities {
		if e == "GCHQ" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected the all-caps signal 'GCHQ' preserved even with no corpus candidates at all, got %v", entities)
	}
}
