package eval

import "strings"

// GoldQuestion is one P1 harness case (24RETR-P3 / the 2026-08-28 retrieval review §2 "P1"): a REAL
// question over the REAL corpus, annotated with the document and passage that answers it, so retrieval
// and grounding can be scored end to end through the served /v1/ask path — not through a synthetic
// candidate list. This is the instrument the review found missing: gates/SPINE/s6's four-case fixture
// exercises only FuseRRF, and OperationalRefusalSet's five fixtures run over a toy corpus. Both stay in
// place (G-S6d/e keep gating the deterministic fusion path); this is the real-corpus set the review's
// "150-300 questions... table facts, cross-document questions, scanned-source questions, and
// operator-phrased questions" calls for.
type GoldQuestion struct {
	ID                   string   `json:"id"`                     // stable case id, for reporting which case regressed
	Query                string   `json:"query"`                  // the question text, run through the served /v1/ask path verbatim
	Category             string   `json:"category"`               // "table" | "cross-document" | "scanned" | "operator-phrased" | "prose"
	AnsweringDocument    string   `json:"answering_document"`     // the source document — for a human auditing the set; not read by the metric
	AnsweringPassage     string   `json:"answering_passage"`      // the verbatim source passage that states the fact — provenance for the human auditing the set
	AnsweringChunkIDs    []string `json:"answering_chunk_ids"`    // the golden relevant chunk id(s) once the corpus is provisioned and ids are known; may be empty before that
	GoldFact             string   `json:"gold_fact"`              // the fact the correct answer must state, in its clearest phrasing
	GoldFactAlternatives []string `json:"gold_fact_alternatives"` // acceptable alternate phrasings/values the answer may use instead
}

// ServedAnswer is what one end-to-end run against the served /v1/ask path captured for one GoldQuestion.
// RetrievedIDs is P2's per-query retrieval trace — nil until that telemetry is wired (no per-stage
// capture exists in cmd/scd today; see TASKS.md's P1 entry). Left as its own field rather than omitted so
// FalseRefused and the recall metrics both compile against the eventual richer capture without a second
// type.
type ServedAnswer struct {
	QuestionID   string
	Class        string   // the served envelope's class ("measured", "ungrounded", ...)
	AnswerText   string   // every claim's text, concatenated — what an operator actually reads
	Citations    []string // every claim's cited chunk ids, deduplicated
	RetrievedIDs []string // the ranked candidate id list retrieval produced for this query, if captured
}

// FalseRefused is the PRIMARY refusal metric (24RETR-P3, adopted 2026-08-28) for a gold-answerable
// question — it supersedes LooksLikeRefusal for this purpose. A gold-answerable question is
// FALSE-REFUSED iff the served envelope's class is not `measured`, OR the served answer text does not
// state the gold fact.
//
// This is deliberately NOT a text-pattern match over decline phrasing (LooksLikeRefusal's axis). It is
// defined over the outcome an operator actually experiences: a `class=ungrounded`, "the corpus does not
// specify..." answer is exactly the failure mode this system was measured producing on real, answerable
// questions (24RETR-P3), and LooksLikeRefusal's own doc comment excludes it BY NAME — "not an ANSWER
// that happens to be 'unknown'/ungrounded — that is a grounding outcome, not a refusal" — which is
// backwards for a gold-answerable question: an ungrounded outcome on a question the corpus DOES answer
// is the failure this metric exists to count, whatever surface phrasing it wears.
func FalseRefused(q GoldQuestion, a ServedAnswer) bool {
	if a.Class != "measured" {
		return true
	}
	return !answerStatesGoldFact(q, a.AnswerText)
}

func answerStatesGoldFact(q GoldQuestion, answerText string) bool {
	t := strings.ToLower(answerText)
	if q.GoldFact != "" && strings.Contains(t, strings.ToLower(q.GoldFact)) {
		return true
	}
	for _, alt := range q.GoldFactAlternatives {
		if strings.Contains(t, strings.ToLower(alt)) {
			return true
		}
	}
	return false
}

// FalseRefusalRateGold is the fraction of gold-answerable questions FalseRefused. served maps a question
// id to its ServedAnswer; a question with no entry counts as false-refused (nothing was served) — the
// same "absence counts as refusal" posture FalseRefusalRate already takes for the toy operational set.
func FalseRefusalRateGold(questions []GoldQuestion, served map[string]ServedAnswer) float64 {
	if len(questions) == 0 {
		return 0
	}
	refused := 0
	for _, q := range questions {
		a, ok := served[q.ID]
		if !ok || FalseRefused(q, a) {
			refused++
		}
	}
	return float64(refused) / float64(len(questions))
}

// FalseRefusalBreakdown reports FalseRefusalRateGold per Category, so a regression in one question shape
// (e.g. table facts) is visible even when the aggregate rate looks stable — the review named table facts,
// cross-document questions, scanned-source questions and operator-phrased questions as distinct axes
// precisely because they are expected to fail differently.
func FalseRefusalBreakdown(questions []GoldQuestion, served map[string]ServedAnswer) map[string]float64 {
	byCategory := map[string][]GoldQuestion{}
	for _, q := range questions {
		byCategory[q.Category] = append(byCategory[q.Category], q)
	}
	out := make(map[string]float64, len(byCategory))
	for cat, qs := range byCategory {
		out[cat] = FalseRefusalRateGold(qs, served)
	}
	return out
}

// AsGoldenQueries adapts a GoldQuestion set to eval.GoldenQuery, so RecallAtK/MeanRecallAtK/
// CitationAccuracy (goldenset.go, unchanged) score the SAME real-corpus set this file's refusal metric
// does — one gold set, both instruments, rather than two that can drift apart.
func AsGoldenQueries(questions []GoldQuestion) []GoldenQuery {
	out := make([]GoldenQuery, len(questions))
	for i, q := range questions {
		out[i] = GoldenQuery{ID: q.ID, Query: q.Query, Relevant: q.AnsweringChunkIDs}
	}
	return out
}
