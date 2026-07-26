//go:build gate

package s6

import (
	"testing"

	"superconductor/eval"
	"superconductor/services/knowledge"
)

// G-S6d — S.6 retrieval golden set (docs/02 L2.5, S.6): recall@k over a golden set gates chunking /
// embedding / fusion changes, not just model swaps. Deterministic: the golden set feeds fixed per-retriever
// candidate lists through the REAL FuseRRF fusion, so a regression in the fusion (the stage most likely to
// silently reorder results) drops measured recall below the floor. A live caller can feed real dense+BM25
// output through the same scoring; this deterministic gate pins the fusion's contribution.
//
// The floor is a REGRESSION gate, not an absolute quality claim: it asserts the fusion does not LOSE
// relevant chunks that both retrievers surfaced. A real quality bar over a real corpus is the LIVE eval
// (needs the embedder); this is the deterministic guard that fusion changes can't silently degrade recall.

// goldenSet: three queries, each with the chunk ids that are truly relevant, plus the per-retriever ranked
// lists a correct dense+BM25 pass would produce. Consensus chunks (in both lists) must survive fusion.
type goldenCase struct {
	q         eval.GoldenQuery
	dense     []knowledge.Candidate
	bm25      []knowledge.Candidate
}

func goldenSet() []goldenCase {
	return []goldenCase{
		{
			q:     eval.GoldenQuery{ID: "q1-coolant", Query: "coolant pressure spec", Relevant: []string{"c_spec", "c_table"}},
			dense: []knowledge.Candidate{{ChunkID: "c_spec"}, {ChunkID: "c_intro"}, {ChunkID: "c_table"}},
			bm25:  []knowledge.Candidate{{ChunkID: "c_table"}, {ChunkID: "c_spec"}, {ChunkID: "c_misc"}},
		},
		{
			q:     eval.GoldenQuery{ID: "q2-partno", Query: "part number QX-1187", Relevant: []string{"c_part"}},
			dense: []knowledge.Candidate{{ChunkID: "c_part"}, {ChunkID: "c_intro"}},
			bm25:  []knowledge.Candidate{{ChunkID: "c_part"}, {ChunkID: "c_spec"}},
		},
		{
			q:     eval.GoldenQuery{ID: "q3-proc", Query: "shutdown procedure step 3", Relevant: []string{"c_proc3", "c_proc4"}},
			dense: []knowledge.Candidate{{ChunkID: "c_proc3"}, {ChunkID: "c_proc4"}, {ChunkID: "c_intro"}},
			bm25:  []knowledge.Candidate{{ChunkID: "c_proc4"}, {ChunkID: "c_proc3"}},
		},
		{
			// The load-bearing case for teeth: an exact-token chunk (a part code) that DENSE misses entirely
			// and only BM25 surfaces. Fusion MUST carry it into top-k; a fusion that ignores BM25 LOSES it,
			// and a k too small to include a single-retriever hit also loses it. This is why recall gates the
			// funnel, not just the model — it catches a retriever/fusion change that unit tests pass.
			q:     eval.GoldenQuery{ID: "q4-exacttoken", Query: "torque value 12.7 Nm bolt B-449", Relevant: []string{"c_bm25only"}},
			dense: []knowledge.Candidate{{ChunkID: "c_near1"}, {ChunkID: "c_near2"}, {ChunkID: "c_near3"}, {ChunkID: "c_near4"}, {ChunkID: "c_near5"}},
			bm25:  []knowledge.Candidate{{ChunkID: "c_bm25only"}, {ChunkID: "c_near1"}},
		},
	}
}

func TestGS6d_RetrievalGoldenRecall(t *testing.T) {
	set := goldenSet()
	if len(set) == 0 {
		t.Fatal("G-S6d FAILED: empty golden set is no evidence, not perfect recall")
	}
	// Build the eval golden set + a retrieve func that runs the REAL fusion over each case's lists.
	golden := make([]eval.GoldenQuery, len(set))
	byID := map[string]goldenCase{}
	for i, c := range set {
		golden[i] = c.q
		byID[c.q.ID] = c
	}
	retrieve := func(q eval.GoldenQuery) []string {
		c := byID[q.ID]
		return knowledge.FuseRRF(c.dense, c.bm25) // the real L2.5 fusion
	}

	const k = 5
	const floor = 1.0 // every relevant chunk both retrievers surfaced must survive fusion into top-5
	mean := eval.MeanRecallAtK(golden, k, retrieve)
	if mean < floor {
		// report which cases lost recall
		for _, q := range golden {
			r := eval.RecallAtK(q.Relevant, retrieve(q), k)
			if r < 1.0 {
				t.Logf("  case %s: recall@%d = %.2f (relevant=%v got=%v)", q.ID, k, r, q.Relevant, retrieve(q))
			}
		}
		t.Fatalf("G-S6d FAILED: mean recall@%d = %.3f < floor %.2f — a fusion/retrieval change LOST relevant chunks", k, mean, floor)
	}
	t.Logf("G-S6d PASS: mean recall@%d = %.3f over %d golden queries (fusion preserves relevant chunks)", k, mean, len(golden))
}

// G-S6e — S.6 citation accuracy: an answer's cited chunk ids must be relevant. A high-recall retrieval
// that then cites the WRONG chunk is still a grounding failure (docs/00 §2). This scores the citation set
// against the golden relevant set, deterministically.
func TestGS6e_CitationAccuracy(t *testing.T) {
	// A perfectly-cited answer: cites exactly the relevant chunk.
	if acc := eval.CitationAccuracy([]string{"c_spec", "c_table"}, []string{"c_spec"}); acc < 1.0 {
		t.Fatalf("G-S6e FAILED: a citation to a relevant chunk scored %.2f < 1.0", acc)
	}
	// A mis-cited answer: cites a chunk NOT in the relevant set → accuracy drops below 1.0.
	if acc := eval.CitationAccuracy([]string{"c_spec"}, []string{"c_spec", "c_irrelevant"}); acc >= 1.0 {
		t.Fatalf("G-S6e FAILED: citing an irrelevant chunk did NOT reduce accuracy (got %.2f) — the metric is blind to mis-citation", acc)
	}
	// A measured claim that cites nothing relevant scores 0 (an uncited answerable question is a failure).
	if acc := eval.CitationAccuracy([]string{"c_spec"}, []string{"c_wrong"}); acc != 0.0 {
		t.Fatalf("G-S6e FAILED: citing only a wrong chunk scored %.2f, expected 0.0", acc)
	}
	t.Log("G-S6e PASS: citation accuracy rewards relevant citations, penalises mis-citation, zeroes all-wrong")
}
