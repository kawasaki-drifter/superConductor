// Command scd-entail is the meaning-aware veto's entailment specialist, run OUT-OF-PROCESS so the native
// onnxruntime library (loaded via purego, no cgo) is the only thing in this binary — the main app and scd
// never link it. It reads newline-delimited JSON requests {"premise","hypothesis"} on stdin and writes
// {"label","prob"} on stdout. "prob" is the entailment probability; the product owns the threshold and the
// veto decision (docs/design/meaning-aware-veto.md). Deterministic: a classifier, no sampling.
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
	Premise    string `json:"premise"`
	Hypothesis string `json:"hypothesis"`
}

type response struct {
	Label string  `json:"label"`
	Prob  float64 `json:"prob"`
	Err   string  `json:"err,omitempty"`
}

var labels = [3]string{"contradiction", "entailment", "neutral"}

func main() {
	ortLib := flag.String("ort-lib", "", "path to the libonnxruntime dynamic library")
	modelPath := flag.String("model", "", "path to the NLI onnx model")
	tokPath := flag.String("tokenizer", "", "path to tokenizer.json")
	flag.Parse()

	tk, err := pretrained.FromFile(*tokPath)
	must(err, "tokenizer")
	rt, err := ort.NewRuntime(*ortLib, 23)
	must(err, "runtime")
	env, err := rt.NewEnv("scd-entail", ort.LoggingLevelWarning)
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
		lab, prob, err := classify(rt, sess, tk, req.Premise, req.Hypothesis)
		resp := response{Label: lab, Prob: prob}
		if err != nil {
			resp.Err = err.Error()
		}
		out.Encode(resp)
	}
}

func classify(rt *ort.Runtime, sess *ort.Session, tk *tokenizer.Tokenizer, premise, hyp string) (string, float64, error) {
	enc, err := tk.EncodePair(premise, hyp, true)
	if err != nil {
		return "", 0, err
	}
	ids := toInt64(enc.Ids)
	mask := toInt64(enc.AttentionMask)
	n := int64(len(ids))
	idsV, err := ort.NewTensorValue(rt, ids, []int64{1, n})
	if err != nil {
		return "", 0, err
	}
	maskV, err := ort.NewTensorValue(rt, mask, []int64{1, n})
	if err != nil {
		return "", 0, err
	}
	res, err := sess.Run(context.Background(), map[string]*ort.Value{"ids": idsV, "mask": maskV})
	if err != nil {
		return "", 0, err
	}
	logits, _, err := ort.GetTensorData[float32](res["logits"])
	if err != nil {
		return "", 0, err
	}
	probs := softmax(logits)
	best := 0
	for i := range probs {
		if probs[i] > probs[best] {
			best = i
		}
	}
	return labels[best], probs[1], nil
}

func softmax(x []float32) []float64 {
	mx := x[0]
	for _, v := range x {
		if v > mx {
			mx = v
		}
	}
	sum := 0.0
	out := make([]float64, len(x))
	for i, v := range x {
		out[i] = math.Exp(float64(v - mx))
		sum += out[i]
	}
	for i := range out {
		out[i] /= sum
	}
	return out
}

func toInt64(x []int) []int64 {
	o := make([]int64, len(x))
	for i, v := range x {
		o[i] = int64(v)
	}
	return o
}

func must(err error, what string) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "scd-entail:", what, err)
		os.Exit(1)
	}
}
