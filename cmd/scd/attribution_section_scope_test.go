//go:build !gate

package main

import (
	"testing"

	"superconductor/services/knowledge"
)

// Phase 3 STEP 1 (24RETR-P4): extractHeadingPrefix tested against the REAL store's own shapes,
// verified during STEP 0's checkpoint via direct sqlite3 queries against the eval instance — not
// synthesized fixtures guessed from reading ingest.py alone.

func TestExtractHeadingPrefix_RealSDRIntroductionChunk(t *testing.T) {
	// eval-scd-run/run/store.db, corpus_chunk id 791a3de8... -- the gold sdr-3 chunk.
	text := "We are delivering our commitment to spend 2.5% of GDP on defence, accelerating it to 2027, and we have set the ambition to reach 3% in the next Parliament, subject to economic and fiscal conditions."
	retrievalText := "## Prime Minister's Introduction\n" + text
	prefix, ok := extractHeadingPrefix(retrievalText, text)
	if !ok {
		t.Fatal("expected a parse, real single-heading shape")
	}
	if prefix != "## Prime Minister's Introduction" {
		t.Fatalf("got prefix %q", prefix)
	}
}

func TestExtractHeadingPrefix_RealSDRWronglyCitedChunk(t *testing.T) {
	// corpus_chunk id 6b67355f... -- the wrongly-cited "A new era of threat" footnote chunk.
	text := "5 Strategic Defence Review 2024-2025: Terms of reference - GOV.UK, 17 July 2024; Prime Minister's Oral Statement to the House of Commons: 25 February 2025. The Prime Minister also announced the intention to recognise the contribution of the UK Intelligence Community (UKIC) to..."
	retrievalText := "## A new era of threat\n" + text
	prefix, ok := extractHeadingPrefix(retrievalText, text)
	if !ok {
		t.Fatal("expected a parse")
	}
	if prefix != "## A new era of threat" {
		t.Fatalf("got prefix %q", prefix)
	}
}

func TestExtractHeadingPrefix_RealISCChinaScaleChunk(t *testing.T) {
	// corpus_chunk id 447df1dd... -- the "Scale" trap chunk STEP 0 caught.
	text := "62. According to UK Intelligence Community evidence, China almost certainly maintains the largest state intelligence apparatus in the world..."
	retrievalText := "## Scale\n" + text
	prefix, ok := extractHeadingPrefix(retrievalText, text)
	if !ok || prefix != "## Scale" {
		t.Fatalf("got prefix %q, ok=%v", prefix, ok)
	}
}

func TestExtractHeadingPrefix_MultiHeadingLevels(t *testing.T) {
	// A nested heading stack, newline-joined -- ingest.py's own multi-level heading_path shape.
	text := "The unit had 12 vehicles."
	retrievalText := "# Force Structure\n## Chapter 3\n### Equipment Holdings\n" + text
	prefix, ok := extractHeadingPrefix(retrievalText, text)
	if !ok {
		t.Fatal("expected a parse")
	}
	if prefix != "# Force Structure\n## Chapter 3\n### Equipment Holdings" {
		t.Fatalf("got prefix %q", prefix)
	}
}

func TestExtractHeadingPrefix_NoHeading(t *testing.T) {
	// ingest.py: retrieval_text == chunk_text exactly when heading_path is empty -- a real, RECOGNIZED
	// absence of a heading, not a parse failure.
	text := "A standalone paragraph with no enclosing heading at all."
	prefix, ok := extractHeadingPrefix(text, text)
	if !ok {
		t.Fatal("expected ok=true (a real, recognized no-heading shape)")
	}
	if prefix != "" {
		t.Fatalf("expected an empty prefix, got %q", prefix)
	}
}

func TestExtractHeadingPrefix_TableRowShape(t *testing.T) {
	// ingest.py's _table_data_rows: retrieval_text = heading_path + "\n" + header_row + "\n" + row_text.
	// The header row is NOT separated from the heading path by this extraction -- both land in the
	// combined prefix, which is fine for a narrow marker match (over-inclusion, not under-inclusion).
	text := "| Go | **1.26.4** |"
	retrievalText := "## Toolchain\n| Language | Version |\n" + text
	prefix, ok := extractHeadingPrefix(retrievalText, text)
	if !ok {
		t.Fatal("expected a parse")
	}
	if prefix != "## Toolchain\n| Language | Version |" {
		t.Fatalf("got prefix %q", prefix)
	}
}

func TestExtractHeadingPrefix_UnknownShape_NoParseFallback(t *testing.T) {
	// Neither "retrievalText == text" nor "retrievalText ends with \n+text" -- an explicit no-parse
	// fallback, per the DIRECTIVE's own instruction: skip the tier, never guess.
	text := "The unit had 12 vehicles."
	retrievalText := "## Some Heading\nA completely different body of text that does not end with the chunk's own text at all."
	_, ok := extractHeadingPrefix(retrievalText, text)
	if ok {
		t.Fatal("expected ok=false for a shape matching neither known construction")
	}
}

// The SDR four-variant redundancy case: the SAME approximate fact under four different real headings
// in ONE document (verified directly against the store during STEP 0). Only "Introduction" matches
// the question's own "the Prime Minister's introduction" phrasing.

func TestQuestionSectionMarker_SDRIntroductionPhrasing(t *testing.T) {
	question := "According to the Prime Minister's introduction, what defence spending target did the SDR set?"
	m, ok := questionSectionMarker(question)
	if !ok {
		t.Fatal("expected a single, unambiguous marker")
	}
	if m.word != "introduction" || m.num != "" {
		t.Fatalf("got marker %+v", m)
	}
}

func TestHeadingMatchesMarker_SDRFourVariants(t *testing.T) {
	m, ok := questionSectionMarker("According to the introduction, what is the target?")
	if !ok {
		t.Fatal("expected a marker")
	}
	cases := []struct {
		heading string
		want    bool
	}{
		{"## Prime Minister's Introduction", true}, // matches -- the gold chunk
		{"## Invest", false},                       // real sibling, does not match
		{"## Foreword from the Reviewers", false},  // real sibling, does not match ("foreword" != "introduction")
		{"## 1. Introduction and Overview", true},  // real sibling, DOES match ("Introduction" present)
		{"## A new era of threat", false},          // the wrongly-cited chunk -- must not match
	}
	for _, c := range cases {
		got := headingMatchesMarker(c.heading, m)
		if got != c.want {
			t.Errorf("headingMatchesMarker(%q) = %v, want %v", c.heading, got, c.want)
		}
	}
}

func TestHeadingMatchesMarker_ScaleTrapDoesNotMatchIntroduction(t *testing.T) {
	// STEP 0's own caught flaw, pinned so it cannot silently regress: a question about "the scale of
	// China's apparatus" must NOT match the "## Scale" heading under the shipped (narrow) marker set,
	// because "scale" is not one of the enumerated structural markers at all.
	question := "How did the report characterise the scale of China's state intelligence apparatus?"
	_, ok := questionSectionMarker(question)
	if ok {
		t.Fatal("\"scale\" must not be recognised as a structural marker -- it is an ordinary content word, not one of the enumerated markers")
	}
}

func TestQuestionSectionMarker_NumberedMarker(t *testing.T) {
	m, ok := questionSectionMarker("What does table 3 show for 2023?")
	if !ok {
		t.Fatal("expected a marker")
	}
	if m.word != "table" || m.num != "3" {
		t.Fatalf("got marker %+v", m)
	}
	if !headingMatchesMarker("## Annex B\nTable 3\n| ... |", m) {
		t.Fatal("expected \"Table 3\" in the heading prefix to match a \"table 3\" question marker")
	}
	if headingMatchesMarker("## Annex B\nTable 4\n| ... |", m) {
		t.Fatal("expected \"Table 4\" NOT to match a \"table 3\" question marker -- numbers must match exactly")
	}
}

func TestQuestionSectionMarker_AmbiguousOrAbsent_NeverGuesses(t *testing.T) {
	for _, q := range []string{
		"What is the capital of France?",                       // no marker at all
		"Compare the introduction and the conclusion on this.", // two markers -- ambiguous
	} {
		if _, ok := questionSectionMarker(q); ok {
			t.Errorf("questionSectionMarker(%q): expected ok=false (absent or ambiguous)", q)
		}
	}
}

func TestSectionScopeFilter_NarrowsOnMatch(t *testing.T) {
	introText := "We are delivering our commitment to spend 2.5% of GDP."
	otherText := "The Prime Minister also announced the intention to recognise UKIC."
	candidates := []knowledge.Chunk{
		{ID: "intro", Text: introText, RetrievalText: "## Prime Minister's Introduction\n" + introText},
		{ID: "footnote", Text: otherText, RetrievalText: "## A new era of threat\n" + otherText},
	}
	got := sectionScopeFilter(candidates, "According to the Prime Minister's introduction, what is the target?")
	if len(got) != 1 || got[0].ID != "intro" {
		t.Fatalf("expected exactly the intro candidate, got %+v", got)
	}
}

func TestSectionScopeFilter_NoOpWhenNoMarkerInQuestion(t *testing.T) {
	candidates := []knowledge.Chunk{
		{ID: "a", Text: "x", RetrievalText: "## Heading A\nx"},
		{ID: "b", Text: "y", RetrievalText: "## Heading B\ny"},
	}
	got := sectionScopeFilter(candidates, "What is the capital of France?")
	if len(got) != 2 {
		t.Fatalf("expected the full, unnarrowed candidate set, got %d", len(got))
	}
}

func TestSectionScopeFilter_NoOpWhenNoCandidateMatches(t *testing.T) {
	// The marker IS present in the question, but NO candidate's heading matches it -- must fall back
	// to the full set, never over-refuse on a tier that found nothing.
	candidates := []knowledge.Chunk{
		{ID: "a", Text: "x", RetrievalText: "## Scale\nx"},
		{ID: "b", Text: "y", RetrievalText: "## A new era of threat\ny"},
	}
	got := sectionScopeFilter(candidates, "According to the introduction, what is stated?")
	if len(got) != 2 {
		t.Fatalf("expected the full, unnarrowed candidate set when no candidate matches, got %d", len(got))
	}
}

func TestSectionScopeFilter_CrossentityStillRefusable(t *testing.T) {
	// This tier must never RESURRECT a candidate TIER 1 already excluded -- sectionScopeFilter only
	// ever operates on whatever candidate set it is HANDED (the caller's own job to have already
	// applied TIER 1), so an empty input stays empty.
	got := sectionScopeFilter(nil, "According to the introduction, what is stated?")
	if len(got) != 0 {
		t.Fatalf("expected an empty result for an empty input, got %d", len(got))
	}
}
