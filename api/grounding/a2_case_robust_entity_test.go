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
	// TWO real corpus passages mentioning Taiwan by name — this is what seeds "taiwan" into the
	// corpus-vocabulary A2's extractor builds from the admitted pool. Two, not one, because A2-fix-2's
	// corroboration requirement (see ExtractQuestionEntitiesFromCorpus's own doc comment) needs an
	// ordinary Title-Case candidate to appear more than once before it is trusted — and this is not an
	// artificial requirement to make the test pass: the real corpus has 33 chunks / 26 parent sections
	// literally containing "Taiwan" (measured directly against the store this session), so a REAL
	// retrieval pool for a Taiwan-focused question corroborating it from more than one candidate is the
	// expected case, not a contrived one. Verbatim, isc_special-report-china_2023.pdf: "sovereignty –
	// particularly with regard to Taiwan, Hong Kong, Macau and Tibet"; council-on-geostrategy_britains-
	// world-geopolitical-maps_2026.pdf: "Taiwan remains the most acute flashpoint, with the PRC
	// rehearsing...".
	taiwanSeedChunk1 := "The Five Poisons framework covers sovereignty, particularly with regard to Taiwan, Hong Kong, Macau and Tibet."
	taiwanSeedChunk2 := "In the South China Sea, Taiwan remains the most acute flashpoint, with the PRC rehearsing blockade scenarios."

	chunkTexts := []string{historicalChunk, taiwanSeedChunk1, taiwanSeedChunk2}
	docIDs := []string{"isc_special-report-china_2023.pdf", "isc_special-report-china_2023.pdf", "council-on-geostrategy_britains-world-geopolitical-maps_2026.pdf"}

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
	if !ChunkOrDocumentMentionsAllEntities(taiwanSeedChunk1, "isc_special-report-china_2023.pdf", entities) {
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

// A2-fix-2 regression test (2026-09-13): reproduces the exact live failure mechanism measured in
// ops/PHASE-A2-MCNEMAR-2026-09-11.md -- "entities=[EU At Tool Hit Economic] admitted=8
// entity_filtered=1" for chatham-countermeasures-4. The correct chunk was filtered out because
// ordinary sentence-initial/preposition tokens got extracted as required entities from OTHER admitted
// chunks' prose. This test constructs the same shape with real-flavored prose (not the exact corpus
// text, which was not traced to a specific admitted chunk) and confirms extractPassageEntityWords +
// the fixed stopword check no longer pollute the vocabulary the same way.
func TestA2Fix2_SentenceInitialCapitalizationDoesNotPolluteVocabulary(t *testing.T) {
	question := "What EU tool lets the bloc hit back at non-member countries that use economic bullying tactics?"
	correctChunk := "The EU's Anti-Coercion Instrument allows the EU to take countermeasures against third states in response to acts of economic coercion."
	// A DIFFERENT admitted candidate whose own prose happens to start sentences with ordinary,
	// non-proper-noun Title-Case words ("Economic" here, sentence-initial) -- exactly the shape that
	// polluted the live run's vocabulary before this fix.
	unrelatedChunk := "Economic sanctions regimes vary widely across jurisdictions. Tool selection depends on the target's exposure. Hit rates for enforcement actions remain difficult to measure."

	entities := ExtractQuestionEntitiesFromCorpus(question, []string{correctChunk, unrelatedChunk}, []string{"doc-a.pdf", "doc-b.pdf"})
	for _, bad := range []string{"At", "Tool", "Hit", "Economic"} {
		for _, e := range entities {
			if e == bad {
				t.Fatalf("A2-fix-2 regression: %q should not be extracted as a required entity (it is either a "+
					"bare preposition or a sentence-initial ordinary word, not a proper noun) -- entities=%v", bad, entities)
			}
		}
	}
	// EU must still be extracted (it's a genuine acronym) and the correct chunk must still be admitted.
	found := false
	for _, e := range entities {
		if e == "EU" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected 'EU' (a genuine acronym) still extracted, got %v", entities)
	}
	if !ChunkOrDocumentMentionsAllEntities(correctChunk, "doc-a.pdf", entities) {
		t.Fatalf("the correct, unchanged chunk must still be admitted once the vocabulary is no longer polluted; entities=%v", entities)
	}
}

// A2-fix-2 regression test: mid-sentence capitalization is still a real signal and must still be
// trusted -- position-awareness narrows the SENTENCE-INITIAL case only, not every ordinary Title-Case
// word everywhere.
func TestA2Fix2_MidSentenceCapitalizationStillTrusted(t *testing.T) {
	chunk := "The report discusses several bodies. The Security Council meets regularly to review escalations."
	entities := extractPassageEntityWords(chunk).candidate
	foundSecurity, foundCouncil := false, false
	for _, e := range entities {
		if e == "Security" {
			foundSecurity = true
		}
		if e == "Council" {
			foundCouncil = true
		}
	}
	if !foundSecurity || !foundCouncil {
		t.Fatalf("mid-sentence Title-Case words ('Security', 'Council', not sentence-initial) must still be "+
			"extracted as passage entity signal, got %v", entities)
	}
}

// A2-fix-2 corroboration test (2026-09-13): a candidate (ordinary Title-Case, non-sentence-initial)
// word appearing only ONCE across the whole admitted pool must NOT be trusted as a required entity --
// this is the second, independent leak measured live after the position fix alone (see
// extractPassageEntityWords' own doc comment): a one-off cited article title survives position-
// awareness because its words are mid-sentence, not sentence-initial.
func TestA2Fix2_SingleOccurrenceCandidateNotTrusted(t *testing.T) {
	question := "What EU tool lets the bloc hit back at non-member countries that use economic bullying tactics?"
	correctChunk := "The EU's Anti-Coercion Instrument allows the EU to take countermeasures against third states in response to acts of economic coercion."
	// Real-flavored citation-title pollution: "Tool" and "Hit" appear ONCE each, mid-sentence, inside a
	// quoted article title -- exactly the shape measured in the real admitted pool for
	// chatham-countermeasures-4 (ops/PHASE-A2-MCNEMAR-2026-09-11.md's second trace pass).
	citationChunk := "Martin, 'Ransomware Attacks Hit Record Level in UK, According to Neglected Official Data', Wired, June 2023. A New Tool for tracking incidents was also discussed."

	entities := ExtractQuestionEntitiesFromCorpus(question, []string{correctChunk, citationChunk}, []string{"doc-a.pdf", "doc-b.pdf"})
	for _, bad := range []string{"Hit", "Tool"} {
		for _, e := range entities {
			if e == bad {
				t.Fatalf("A2-fix-2 regression: %q appears only once, inside a citation-title fragment -- "+
					"it must not be trusted as a required entity without corroboration. entities=%v", bad, entities)
			}
		}
	}
	if !ChunkOrDocumentMentionsAllEntities(correctChunk, "doc-a.pdf", entities) {
		t.Fatalf("the correct chunk must still be admitted once single-occurrence pollution is filtered; entities=%v", entities)
	}
}

// A2-fix-2 corroboration test: a candidate appearing TWICE (same chunk or across chunks) must still be
// trusted -- corroboration is a real bar, not a de facto ban on ordinary Title-Case words.
func TestA2Fix2_CorroboratedCandidateStillTrusted(t *testing.T) {
	question := "what does the security council do"
	chunkA := "The report discusses several bodies. The Security Council meets regularly to review escalations."
	chunkB := "Membership of the Security Council rotates annually among member states."

	entities := ExtractQuestionEntitiesFromCorpus(question, []string{chunkA, chunkB}, []string{"doc-a.pdf", "doc-b.pdf"})
	found := false
	for _, e := range entities {
		if e == "Security" {
			found = true
		}
	}
	if !found {
		t.Fatalf("'Security' appears twice across the pool (corroborated) and must be trusted, got %v", entities)
	}
}

// A2-fix-3 unit acceptance #2 (ops/DEPLOY-WINDOW-RECORD-2026-09-10.md, "A2 design pause" adjudication;
// directive A2-fix-3): the third pollution source pinned live in the 64-question spot-check
// (ops/PHASE-A2-FIX2-STATUS-2026-09-13.md) -- "Scheme", "Land", "Edition" are ordinary UK
// government/legal register nouns this corpus's own formal writing capitalizes as defined terms
// ("the Scheme"), recurring often enough within ONE topically-narrow document to satisfy the OLD
// corroboration bar (candidateSeen >= 2) without being proper nouns at all. Real-flavored prose (not the
// exact corpus text, which was traced but not quoted verbatim in the status file), constructed to
// reproduce the SAME shape: the capitalized defined-term form recurs (corroborated) AND the identical
// word recurs in ordinary lowercase prose elsewhere in the SAME admitted pool (the lowercase-twin signal
// this fix adds).
func TestA2Fix3_RegisterTermsWithLowercaseTwinsAreNotMintedAsEntities(t *testing.T) {
	question := "what does the scheme require of participants"
	schemeChunk := "The Scheme was established to support veterans transitioning to civilian life. " +
		"Under the Scheme, the Ministry of Defence provides funding directly to approved providers. " +
		"Participants under the scheme must register within six months of leaving service, and the " +
		"scheme's own rules set out the eligibility criteria in full."
	otherChunk := "UK Land forces exercise regularly with allied Land units. Every formation holds Land " +
		"under licence from the Ministry, and the land itself remains crown property throughout the " +
		"licence period; commanders report on land status quarterly. A revised Edition of the handbook " +
		"replaced an earlier Edition issued in 2019; the previous edition is now withdrawn and the " +
		"edition history is recorded in an annex."

	entities := ExtractQuestionEntitiesFromCorpus(question, []string{schemeChunk, otherChunk}, []string{"doc-a.pdf", "doc-b.pdf"})
	for _, bad := range []string{"Scheme", "Land", "Edition"} {
		for _, e := range entities {
			if e == bad {
				t.Fatalf("A2-fix-3: %q is a register term with a lowercase twin in the same admitted pool "+
					"(a formal-register defined term, not a proper noun) -- it must not be minted as a "+
					"required entity. entities=%v", bad, entities)
			}
		}
	}
}

// A2-fix-3 unit acceptance #3 -- VOCABULARY-RETENTION, the guard's own tenure test per the directive:
// "Bolton" (corpus-wide: 0 lowercase twins, 25 mentions confined to one document) is the named example of
// the single-document rare/frequently-cited name this guard exists to protect (ops/A2-DESIGN-PAUSE-
// 2026-09-14.md, candidate (c)'s own P3 discussion). A word that recurs densely within one document but
// NEVER in lowercase form must still survive as entity vocabulary -- density alone must not be mistaken
// for the register-noise signal now that lowercase-twin, not frequency, is the discriminator.
func TestA2Fix3_BoltonVocabularyRetention_SingleDocumentDenseNameSurvives(t *testing.T) {
	question := "what did bolton say about the decision"
	boltonChunk := "Ambassador John Bolton gave evidence to the Committee. Bolton stated that the decision " +
		"was taken without full consultation. Bolton went on to describe the process in detail, and " +
		"Bolton's own account was later corroborated by other witnesses. The Committee noted that " +
		"Bolton had unique visibility into the discussions, and questioned Bolton at length on the " +
		"timeline Bolton described."

	entities := ExtractQuestionEntitiesFromCorpus(question, []string{boltonChunk}, []string{"isc_special-report-iran_2025.pdf"})
	found := false
	for _, e := range entities {
		if e == "Bolton" {
			found = true
		}
	}
	if !found {
		t.Fatalf("A2-fix-3 VOCABULARY-RETENTION: 'Bolton' recurs densely within one document and never in "+
			"lowercase form -- it must survive as entity vocabulary. entities=%v", entities)
	}
}
