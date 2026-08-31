// Command scd-rerank is the retrieval funnel's interim cross-encoder reranker (24RETR-P3 review §3/P4),
// run OUT-OF-PROCESS exactly as cmd/scd-entail is — the same reasons apply unchanged: the native
// onnxruntime library (loaded via purego, no cgo) stays out of the main app and scd, and this is a
// SEPARATE model (tomaarsen/reranker-msmarco-v1.1-ModernBERT-base-bce) from the entailer's
// (cross-encoder/nli-deberta-v3-small) doing a DIFFERENT job — reranking the fused shortlist by relevance,
// not verifying whether a chunk backs a claim. It reads newline-delimited JSON requests
// {"query","passage"} on stdin and writes {"score"} on stdout — a single relevance score (sigmoid of the
// model's one-logit head), higher is more relevant. Deterministic: a classifier, no sampling.
//
// docs/design/reranker-serving.md's finding, RE-VERIFIED for this model rather than assumed: ModernBERT
// has no token_type_ids at all (Wrap.forward takes only ids+mask — see
// ingestion/export_reranker_onnx.py), the same input shape the entailer already uses, so this runner is
// scd-entail's architecture with the 3-class softmax/argmax replaced by a single sigmoid and no truncation
// guard needed at the SAME granularity 24ENTAIL-P3 required — see the Truncated field's own comment for
// why it is kept anyway.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"

	ort "github.com/shota3506/onnxruntime-purego/onnxruntime"
	"github.com/sugarme/tokenizer"
	"github.com/sugarme/tokenizer/pretrained"
)

type request struct {
	Query   string `json:"query"`
	Passage string `json:"passage"`
}

type response struct {
	Score float64 `json:"score"`
	// Truncated is true when the tokenizer would have had to discard part of (query, passage) to fit its
	// configured window (8192 tokens — ModernBERT's long-context window, far past anything a corpus chunk
	// or query reaches in practice) — the same 24ENTAIL-P3 posture: refuse to score over a candidate the
	// reranker did not see in full, rather than return a confident-looking number computed over a cut
	// passage. Score is the zero value in that case; the model was never run.
	Truncated bool   `json:"truncated,omitempty"`
	Err       string `json:"err,omitempty"`
}

func main() {
	ortLib := flag.String("ort-lib", "", "path to the libonnxruntime dynamic library")
	modelPath := flag.String("model", "", "path to the reranker onnx model")
	tokPath := flag.String("tokenizer", "", "path to tokenizer.json")
	flag.Parse()

	tk, err := pretrained.FromFile(*tokPath)
	must(err, "tokenizer")
	rt, err := ort.NewRuntime(*ortLib, 23)
	must(err, "runtime")
	env, err := rt.NewEnv("scd-rerank", ort.LoggingLevelWarning)
	must(err, "env")
	sess, err := rt.NewSession(env, *modelPath, nil)
	must(err, "session")

	dec := json.NewDecoder(bufio.NewReader(os.Stdin))
	out := json.NewEncoder(os.Stdout)
	for {
		var req request
		if err := dec.Decode(&req); err != nil {
			return // EOF or bad input closes the service
		}
		score, truncated, err := relevance(rt, sess, tk, req.Query, req.Passage)
		resp := response{Score: score, Truncated: truncated}
		if err != nil {
			resp.Err = err.Error()
		}
		out.Encode(resp)
	}
}

// relevance returns (score, truncated, err). truncated is checked BEFORE anything is asked of the model —
// same discipline as scd-entail's classify, and the same authority: Overflowing is the tokenizer's own
// report of what it actually had to discard, not an estimate from a character count.
func relevance(rt *ort.Runtime, sess *ort.Session, tk *tokenizer.Tokenizer, query, passage string) (float64, bool, error) {
	enc, err := tk.EncodePair(query, passage, true)
	if err != nil {
		return 0, false, err
	}
	if len(enc.Overflowing) > 0 {
		return 0, true, nil
	}
	ids := toInt64(enc.Ids)
	mask := toInt64(enc.AttentionMask)
	n := int64(len(ids))
	idsV, err := ort.NewTensorValue(rt, ids, []int64{1, n})
	if err != nil {
		return 0, false, err
	}
	maskV, err := ort.NewTensorValue(rt, mask, []int64{1, n})
	if err != nil {
		return 0, false, err
	}
	res, err := sess.Run(context.Background(), map[string]*ort.Value{"ids": idsV, "mask": maskV})
	if err != nil {
		return 0, false, err
	}
	logits, _, err := ort.GetTensorData[float32](res["logits"])
	if err != nil {
		return 0, false, err
	}
	if len(logits) != 1 {
		return 0, false, fmt.Errorf("scd-rerank: expected a single-logit relevance head, got %d output(s)", len(logits))
	}
	return sigmoid(float64(logits[0])), false, nil
}

func sigmoid(x float64) float64 { return 1 / (1 + math.Exp(-x)) }

func toInt64(x []int) []int64 {
	o := make([]int64, len(x))
	for i, v := range x {
		o[i] = int64(v)
	}
	return o
}

func must(err error, what string) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "scd-rerank:", what, err)
		os.Exit(1)
	}
}
