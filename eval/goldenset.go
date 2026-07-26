// Package eval is the S.6 retrieval eval harness (docs/02 L2.5, S.6): a golden set of queries each with
// its known-relevant chunk ids, and metrics — recall@k and citation accuracy — so a chunking, embedding,
// fusion, or rerank change is GATED by its effect on retrieval quality, not merely by unit correctness.
// "prompts are versioned artifacts … a prompt edit passes evals like a model change" (S.6) is the sibling
// obligation already gated by G-S6a/b/c; this is the retrieval-quality half S.6 also mandates.
//
// The harness is retriever-agnostic: it takes, per query, the RANKED chunk-id list a retriever/funnel
// produced, and scores it against the golden relevant set. That keeps the metric deterministic and pure
// (no model in the metric) while letting a LIVE caller feed real dense+BM25+RRF output, and a deterministic
// caller feed a fixed fusion output — the same scoring either way.
package eval

import "sort"

// GoldenQuery is one eval case: a query and the SET of chunk ids that are truly relevant to it.
type GoldenQuery struct {
	ID       string   // stable case id, for reporting which case regressed
	Query    string   // the query text (used by a live retriever; the metric itself needs only Relevant)
	Relevant []string // the ground-truth relevant chunk ids (order irrelevant; membership is what matters)
}

// RecallAtK returns the fraction of a query's relevant chunks that appear in the top-k of `ranked`.
// k<=0 means "the whole ranked list". A query with no relevant ids returns 1.0 (vacuously satisfied) so
// it neither helps nor hurts an aggregate — the harness rejects empty golden sets separately.
func RecallAtK(relevant, ranked []string, k int) float64 {
	if len(relevant) == 0 {
		return 1.0
	}
	top := ranked
	if k > 0 && k < len(ranked) {
		top = ranked[:k]
	}
	inTop := make(map[string]bool, len(top))
	for _, id := range top {
		inTop[id] = true
	}
	found := 0
	for _, r := range relevant {
		if inTop[r] {
			found++
		}
	}
	return float64(found) / float64(len(relevant))
}

// MeanRecallAtK averages RecallAtK over a golden set, given a retrieve func that returns the ranked
// chunk-id list for a query. Deterministic if `retrieve` is.
func MeanRecallAtK(set []GoldenQuery, k int, retrieve func(GoldenQuery) []string) float64 {
	if len(set) == 0 {
		return 0 // an empty golden set is not "perfect recall" — it is no evidence; caller must reject it
	}
	var sum float64
	for _, q := range set {
		sum += RecallAtK(q.Relevant, retrieve(q), k)
	}
	return sum / float64(len(set))
}

// CitationAccuracy scores an answer's citations: the fraction of cited ids that are actually relevant
// (precision of citations). An answer citing ids outside the relevant set is grounding-inaccurate even if
// recall is high. cited with no ids returns 1.0 only when there was nothing relevant to cite; otherwise a
// measured claim that cited nothing relevant scores 0 (docs/00 §2: an uncited answer to an answerable
// question is a failure).
func CitationAccuracy(relevant, cited []string) float64 {
	rel := make(map[string]bool, len(relevant))
	for _, r := range relevant {
		rel[r] = true
	}
	if len(cited) == 0 {
		if len(relevant) == 0 {
			return 1.0
		}
		return 0.0
	}
	good := 0
	for _, c := range cited {
		if rel[c] {
			good++
		}
	}
	return float64(good) / float64(len(cited))
}

// sortedIDs is a small helper for stable reporting.
func sortedIDs(ids []string) []string {
	out := append([]string(nil), ids...)
	sort.Strings(out)
	return out
}
