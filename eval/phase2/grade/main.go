// Command grade_entailer is the 24RETR-P21 Phase-E harness: scores ONE entailer artifact set (the
// incumbent's, or a fine-tuned student's) against the frozen 134-case verifier eval set
// (eval/goldset/verifier/cases.json) through the REAL production veto — the exact
// grounding.Veto{Entailer: <entail.Client>}.ChunkBacksClaim call eval/goldset/verifier/run_test.go's
// TestVerifierCases_OnBox already uses, not a re-implementation or a bare NLI call. This is the
// property "identical harness" requires: whichever artifact set is named on the command line, the
// exact same Go code decides accept/reject. cases.json is read-only here — never written, never
// filtered, never re-ordered.
//
// Usage:
//
//	go run ./eval/phase2/grade -label incumbent \
//	    -entail-bin /opt/homebrew/var/sc-entail/scd-entail \
//	    -ort-lib    /opt/homebrew/var/sc-entail/libonnxruntime.1.29.0.dylib \
//	    -model      /opt/homebrew/var/sc-entail/nli.onnx \
//	    -tokenizer  /opt/homebrew/var/sc-entail/tokenizer.json \
//	    -out ~/scd-train/incumbent-grade.json
//
// Run once per artifact set, then feed both JSON outputs to compare_grades.go for the head-to-head.
//
// PER-CASE PERSISTENCE: a summary count alone cannot be re-diagnosed later — which SPECIFIC cases a
// model false-accepted/false-refused is exactly what a follow-up investigation needs, and -out's own
// directory is not guaranteed to survive (a /tmp run is swept). -out ALSO gets a per-case JSONL sibling,
// one line per case (case_id, true_label, prediction, correct) — every case, not just misses, so an
// unexpected drop in overall accuracy is distinguishable from an unexpected FLIP (a case that was
// correct in one run and wrong in another). Defaults to <out> with its extension replaced by
// ".percase.jsonl"; override with -per-case-out for an explicit path. Never write it to /tmp.
//
// THRESHOLD: fixed to grounding.CalibratedThreshold (the same 0.5 constant the real trust-path slot
// uses today) for BOTH artifact sets, not independently re-tuned per model. The student is being
// measured as a drop-in replacement at the SAME threshold the incumbent runs in production — the
// question this answers is "does a same-family model trained on our data beat the incumbent in the
// exact slot it would occupy," not "what is each model's own best-case threshold" (a different,
// legitimate question, but not this one — see the 2026-09-03 bake-off's per-candidate-tuned-threshold
// method for that comparison shape, which this deliberately does NOT repeat, per D-26's "like-for-like"
// framing: same threshold, same veto, same cases, only the ONNX artifact differs).
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"superconductor/api/grounding"
	"superconductor/eval/phase2/gradelib"
	"superconductor/services/entail"
)

type verifierCase struct {
	ID                 string `json:"id"`
	Claim              string `json:"claim"`
	Passage            string `json:"passage"`
	ExpectedVerdict    string `json:"expected_verdict"`
	Shape              string `json:"shape"`
	KnownInstrumentGap string `json:"known_instrument_gap"`
}

type shapeTally struct {
	Correct int `json:"correct"`
	Total   int `json:"total"`
}

// gradeResult is the shipped JSON schema — unchanged by the gradelib extraction. Its Total/Correct/...
// fields are populated by copying gradelib.Result verbatim (same names, same meaning); ONLY the metadata
// fields below (Label..Threshold) are things gradelib.Tally never sees.
type gradeResult struct {
	Label             string                `json:"label"`
	EntailBin         string                `json:"entail_bin"`
	OrtLib            string                `json:"ort_lib"`
	Model             string                `json:"model"`
	Tokenizer         string                `json:"tokenizer"`
	CasesFile         string                `json:"cases_file"`
	CasesSHA256       string                `json:"cases_sha256"`
	Threshold         float64               `json:"threshold"`
	Total             int                   `json:"total"`
	Correct           int                   `json:"correct"`
	ExpectAcceptTotal int                   `json:"expect_accept_total"`
	ExpectRejectTotal int                   `json:"expect_reject_total"`
	FalseRefused      int                   `json:"false_refused"`  // expected accept, got reject
	FalseAccepted     int                   `json:"false_accepted"` // expected reject, got accept
	FalseRefusedRate  float64               `json:"false_refused_rate"`
	FalseAcceptedRate float64               `json:"false_accepted_rate"`
	ByShape           map[string]shapeTally `json:"by_shape"`
	Misses            []string              `json:"misses"`
}

func pin(path string) entail.Pinned {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "grade_entailer: reading", path, "-", err)
		os.Exit(1)
	}
	sum := sha256.Sum256(data)
	return entail.Pinned{Path: path, SHA256: hex.EncodeToString(sum[:])}
}

func main() {
	label := flag.String("label", "", "a name for this run, e.g. 'incumbent' or 'student' (required)")
	entailBin := flag.String("entail-bin", "", "path to the scd-entail binary (required)")
	ortLib := flag.String("ort-lib", "", "path to libonnxruntime (required)")
	model := flag.String("model", "", "path to the NLI onnx model (required)")
	tokenizer := flag.String("tokenizer", "", "path to tokenizer.json (required)")
	casesPath := flag.String("cases", "eval/goldset/verifier/cases.json", "path to the frozen verifier eval set")
	out := flag.String("out", "", "path to write the JSON result (required)")
	perCaseOut := flag.String("per-case-out", "", "path to write the per-case JSONL (default: <out> with "+
		".percase.jsonl in place of its extension)")
	flag.Parse()

	if *label == "" || *entailBin == "" || *ortLib == "" || *model == "" || *tokenizer == "" || *out == "" {
		flag.Usage()
		os.Exit(2)
	}
	if *perCaseOut == "" {
		ext := filepath.Ext(*out)
		*perCaseOut = strings.TrimSuffix(*out, ext) + ".percase.jsonl"
	}
	if strings.HasPrefix(*perCaseOut, "/tmp/") || strings.HasPrefix(*out, "/tmp/") {
		fmt.Fprintln(os.Stderr, "grade_entailer: refusing to write into /tmp -- it gets swept and per-case "+
			"detail is exactly what a later diagnosis needs; use a path under the repo or ~/scd-train/")
		os.Exit(2)
	}

	data, err := os.ReadFile(*casesPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "grade_entailer:", err)
		os.Exit(1)
	}
	sum := sha256.Sum256(data)
	var cases []verifierCase
	if err := json.Unmarshal(data, &cases); err != nil {
		fmt.Fprintln(os.Stderr, "grade_entailer: parsing", *casesPath, "-", err)
		os.Exit(1)
	}

	client, err := entail.NewClient(pin(*entailBin), pin(*ortLib), pin(*model), pin(*tokenizer))
	if err != nil {
		fmt.Fprintln(os.Stderr, "grade_entailer: spawning entailer -", err)
		os.Exit(1)
	}
	defer client.Close()
	veto := grounding.Veto{Entailer: client, Threshold: grounding.CalibratedThreshold}

	ctx := context.Background()
	libCases := make([]gradelib.Case, len(cases))
	for i, c := range cases {
		libCases[i] = gradelib.Case{
			ID: c.ID, Claim: c.Claim, Passage: c.Passage,
			ExpectedVerdict: c.ExpectedVerdict, Shape: c.Shape, KnownInstrumentGap: c.KnownInstrumentGap,
		}
	}
	tallied := gradelib.Tally(libCases, func(passage, claim string) bool {
		return veto.ChunkBacksClaim(ctx, passage, claim)
	})

	byShape := make(map[string]shapeTally, len(tallied.ByShape))
	for shape, st := range tallied.ByShape {
		byShape[shape] = shapeTally{Correct: st.Correct, Total: st.Total}
	}

	r := gradeResult{
		Label:             *label,
		EntailBin:         *entailBin,
		OrtLib:            *ortLib,
		Model:             *model,
		Tokenizer:         *tokenizer,
		CasesFile:         *casesPath,
		CasesSHA256:       hex.EncodeToString(sum[:]),
		Threshold:         grounding.CalibratedThreshold,
		Total:             tallied.Total,
		Correct:           tallied.Correct,
		ExpectAcceptTotal: tallied.ExpectAcceptTotal,
		ExpectRejectTotal: tallied.ExpectRejectTotal,
		FalseRefused:      tallied.FalseRefused,
		FalseAccepted:     tallied.FalseAccepted,
		FalseRefusedRate:  tallied.FalseRefusedRate,
		FalseAcceptedRate: tallied.FalseAcceptedRate,
		ByShape:           byShape,
		Misses:            tallied.Misses,
	}

	outData, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, "grade_entailer: marshalling result -", err)
		os.Exit(1)
	}
	if err := os.WriteFile(*out, outData, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "grade_entailer: writing", *out, "-", err)
		os.Exit(1)
	}

	var perCase bytes.Buffer
	for _, cr := range tallied.PerCase {
		line, err := json.Marshal(cr)
		if err != nil {
			fmt.Fprintln(os.Stderr, "grade_entailer: marshalling a per-case record -", err)
			os.Exit(1)
		}
		perCase.Write(line)
		perCase.WriteByte('\n')
	}
	if err := os.WriteFile(*perCaseOut, perCase.Bytes(), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "grade_entailer: writing", *perCaseOut, "-", err)
		os.Exit(1)
	}

	fmt.Printf("%s: %d/%d (%.1f%%) -- false_refused=%d/%d (%.1f%%) false_accepted=%d/%d (%.1f%%)\n",
		r.Label, r.Correct, r.Total, 100*float64(r.Correct)/float64(r.Total),
		r.FalseRefused, r.ExpectAcceptTotal, 100*r.FalseRefusedRate,
		r.FalseAccepted, r.ExpectRejectTotal, 100*r.FalseAcceptedRate)
	fmt.Println("wrote", *out)
	fmt.Println("wrote", *perCaseOut, fmt.Sprintf("(%d rows)", len(tallied.PerCase)))
}
