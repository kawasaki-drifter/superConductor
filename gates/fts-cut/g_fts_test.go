//go:build gate && livegate

// G-FTS — THE FUNCTION WORDS OF A QUESTION MUST NOT CROWD ITS CONTENT WORDS OUT OF THE CUT.
//
// THE DEFECT (24INGEST-P5, measured 2026-08-25). `ftsQuery` OR-joins every whitespace term of the
// operator's question into one FTS5 MATCH expression. The join is over ALL terms, so `"the"` is a
// disjunct like any other, and on the 361-chunk `docs/` corpus `"the"` alone matched 345 of them.
// Ninety-five percent of the corpus entered the candidate set, which is then cut by
// `ORDER BY bm25(...) LIMIT` at `knowledge.FinalMax` = 5.
//
// BM25's IDF term scores a function word near zero, which is exactly why this was easy to miss: the
// crowding chunks do not win ON the stopword. They take positions because each ALSO carries some of
// the question's content words, and there are hundreds of them competing for five slots. The measured
// consequence was an appliance that answered "there is no explicit statement in the provided corpus
// context that identifies a specific 'Go version'" while holding `| Go | **1.26.4** |` at RANK 7 —
// retrieved by nothing, cited by nothing, and invisible to every other gate in this suite, because
// every one of them was true: the chunk was ingested, its locator was exact, its digest matched, and
// the veto was correct about what it had been given.
//
// WHY THE FIXTURE IS `docs/` AND NOT A SYNTHETIC CORPUS. A synthetic one was built first and it did
// NOT reproduce the defect: in a small fixture the word "Go" appears only in the answer, so its IDF is
// high and the answer wins at rank 1 unconditionally. Loading the crowd with "Go" to drop that IDF
// over-corrected and pushed the answer to LAST. The defect lives in a ratio — how common the content
// word is across the corpus, against how short the answer chunk is — and hand-tuning a fixture to sit
// in that band produces a gate that tests the tuning, not the product. `docs/` is the corpus the
// finding was measured on, it is already in the tree, and it moves as the product moves.
//
// WHAT IS FIXED IN PLACE. Not "stopwords are filtered" — that is the CURRENT MECHANISM, and a gate that
// pins a mechanism forbids its replacement (r47). The property is the CUT: a question whose content
// words identify a chunk must not lose that chunk to chunks admitted by its function words. An ftsQuery
// that weights by IDF, or requires content terms with AND, or drops the OR entirely, passes on merit.
//
// LIVE: ingestion mandatorily embeds (needs the resident nomic-embed-text), hence `livegate`.
package fts

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"superconductor/services/knowledge"
)

// theQuestion and theAnswer are the measured case from 24INGEST-P5. The answer chunk is one row of
// docs/05-REPO.md's toolchain table, which 24INGEST-P3 made its own chunk.
const (
	theQuestion = "What is the Go version?"
	theAnswer   = "1.26.4"
)

func ingestDocs(t *testing.T) *knowledge.Store {
	t.Helper()
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	store := filepath.Join(t.TempDir(), "docs.db")

	// Through the FROZEN seam — the same path production provisioning uses. Building the store with
	// direct SQL would duplicate the schema, which is the trap 24CORPUS-P1 records.
	cmd := exec.Command("sh", filepath.Join(root, "scripts", "ingest.sh"),
		filepath.Join(root, "docs"), store)
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("G-FTS SETUP: ingesting docs/ failed (needs Ollama + nomic-embed-text): %v\n%s", err, out)
	}
	s, err := knowledge.Open(store)
	if err != nil {
		t.Fatalf("G-FTS SETUP: open: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

// -----------------------------------------------------------------------------------------------
// G-FTS-a — THE ANSWER SURVIVES THE CUT.
// -----------------------------------------------------------------------------------------------
func TestGFTSa_ContentWordsWinTheCutAgainstFunctionWordCrowding(t *testing.T) {
	s := ingestDocs(t)
	ctx := context.Background()

	// CONTROL 1: THE CORPUS MUST HOLD THE ANSWER. If docs/ no longer states a Go version, this gate's
	// premise is gone and it must say so — an assertion about a fact the corpus lacks is vacuous, and
	// reporting that as a product failure would be a lie about where the fault is.
	all, err := s.Retrieve(ctx, knowledge.RetrieveQuery{Text: theAnswer, TopK: knowledge.MaxLimit})
	if err != nil {
		t.Fatalf("G-FTS-a: retrieve: %v", err)
	}
	holds := false
	for _, c := range all {
		if strings.Contains(c.Text, theAnswer) {
			holds = true
			break
		}
	}
	if !holds {
		t.Skipf("G-FTS-a INCONCLUSIVE: docs/ no longer contains %q, so this gate's premise is gone.\n"+
			"THIS IS NOT A PRODUCT FAILURE — the fixture moved. Re-point the constant at a fact docs/ "+
			"states in ONE short chunk, or retire the gate.", theAnswer)
	}

	// CONTROL 2: THE QUESTION MUST ADMIT A CROWD. The defect is crowding; if the question admits only a
	// handful of chunks there is nothing to crowd with, and a pass would prove nothing.
	admitted, err := s.Retrieve(ctx, knowledge.RetrieveQuery{Text: theQuestion, TopK: knowledge.MaxLimit})
	if err != nil {
		t.Fatalf("G-FTS-a: retrieve: %v", err)
	}
	if len(admitted) <= knowledge.FinalMax {
		t.Skipf("G-FTS-a INCONCLUSIVE: %q admitted only %d chunk(s), at or under the cut of %d. There is\n"+
			"no crowd, so this gate is not observing the defect it names.", theQuestion, len(admitted), knowledge.FinalMax)
	}

	// THE PROPERTY.
	rank := 0
	for i, c := range admitted {
		if strings.Contains(c.Text, theAnswer) {
			rank = i + 1
			break
		}
	}
	if rank == 0 {
		t.Fatalf("G-FTS-a FAILED (24INGEST-P5): docs/ holds %q, and %q retrieved it NOWHERE among %d\n"+
			"admitted chunk(s).", theAnswer, theQuestion, len(admitted))
	}
	if rank > knowledge.FinalMax {
		t.Fatalf("G-FTS-a FAILED (24INGEST-P5): the chunk holding %q ranked %d for %q, and the funnel cuts\n"+
			"at FinalMax = %d — so a corpus that HOLDS the fact answers as though it does not. %d chunk(s)\n"+
			"were admitted; the question's function words are crowding its content words out of the cut.\n"+
			"THE PROPERTY IS THE CUT, NOT THE MECHANISM: any ftsQuery that keeps the answer inside the cut\n"+
			"passes — IDF weighting, requiring content terms with AND, or a stopword filter all qualify.",
			theAnswer, rank, theQuestion, knowledge.FinalMax, len(admitted))
	}
	t.Logf("G-FTS-a: answer at rank %d of %d admitted; cut at %d.", rank, len(admitted), knowledge.FinalMax)
}

// -----------------------------------------------------------------------------------------------
// G-FTS-b — A QUESTION MADE ENTIRELY OF FUNCTION WORDS STILL RETRIEVES.
// -----------------------------------------------------------------------------------------------
//
// The obvious fix for G-FTS-a is to drop function words, and the obvious way to get that wrong is to
// drop ALL of them and emit an empty MATCH. A poor question must give a poor answer, NEVER no answer
// and never an error: an operator cannot tell a broken index from a badly-phrased question.
func TestGFTSb_AnAllFunctionWordQuestionStillRetrieves(t *testing.T) {
	s := ingestDocs(t)
	got, err := s.Retrieve(context.Background(), knowledge.RetrieveQuery{
		Text: "what is it", TopK: knowledge.FinalMax,
	})
	if err != nil {
		t.Fatalf("G-FTS-b FAILED: an all-function-word question ERRORED: %v\nA poor question must give a\n"+
			"poor answer, not a broken one.", err)
	}
	if len(got) == 0 {
		t.Fatal("G-FTS-b FAILED: an all-function-word question retrieved NOTHING. The term filter emptied\n" +
			"the MATCH expression instead of falling back to the unfiltered terms.")
	}
	t.Logf("G-FTS-b: %q retrieved %d chunk(s).", "what is it", len(got))
}

// -----------------------------------------------------------------------------------------------
// G-FTS-c — THE FILTER MUST NOT EAT A CONTENT WORD.
// -----------------------------------------------------------------------------------------------
//
// The cost of a wrong entry in a term filter is a question that can never be asked, and it fails
// SILENTLY: the chunk is present, the query is well-formed, and the answer simply never appears. A
// mission corpus is not English prose — "will", "does" and "when" are ordinary function words AND
// plausible domain terms. This gate does not forbid a list; it forbids one that has eaten the only
// distinguishing word of a question.
func TestGFTSc_AContentWordIsNeverFilteredAway(t *testing.T) {
	s := ingestDocs(t)
	ctx := context.Background()

	// Each probe asks about a docs/ term that is ALSO an English function word. If the filter has
	// eaten it, the question retrieves nothing at all — which is the silent failure this gate names.
	for _, ask := range []string{"what is Dark", "how does the record work", "when is the seal opened"} {
		got, err := s.Retrieve(ctx, knowledge.RetrieveQuery{Text: ask, TopK: knowledge.FinalMax})
		if err != nil {
			t.Fatalf("G-FTS-c: retrieve %q: %v", ask, err)
		}
		if len(got) == 0 {
			t.Fatalf("G-FTS-c FAILED (24INGEST-P5): %q retrieved NOTHING from a corpus that discusses it.\n"+
				"Every content word of the question has been filtered away, and this failure is silent:\n"+
				"the chunks are present and the query is well-formed. A word on the filter's list must be a\n"+
				"function word IN THIS CORPUS too.", ask)
		}
	}
	t.Log("G-FTS-c: every probe kept at least one content term.")
}
