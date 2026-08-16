package entail

import (
	"context"
	"os"
	"testing"

	"superconductor/api/grounding"
)

// TestClient_Entails is an on-box integration test: it spawns the real scd-entail helper (native
// onnxruntime) and drives it through the client. Skipped unless the provisioned artifact paths are set.
func TestClient_Entails(t *testing.T) {
	bin, lib := os.Getenv("SCD_ENTAIL_BIN"), os.Getenv("SCD_ORT_LIB")
	model, tok := os.Getenv("SCD_NLI_MODEL"), os.Getenv("SCD_NLI_TOKENIZER")
	if bin == "" || lib == "" || model == "" || tok == "" {
		t.Skip("set SCD_ENTAIL_BIN/SCD_ORT_LIB/SCD_NLI_MODEL/SCD_NLI_TOKENIZER for the on-box integration test")
	}
	c, err := NewClient(bin, lib, model, tok)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	ctx := context.Background()

	lab, prob, err := c.Entails(ctx, "Relief valve A opens at 300 psi under load.", "Under load, relief valve A opens at 300 psi.")
	if err != nil {
		t.Fatal(err)
	}
	if lab != grounding.LabelEntailment || prob < 0.9 {
		t.Fatalf("paraphrase: want entailment>=0.9, got %v %.3f", lab, prob)
	}
	lab2, _, err := c.Entails(ctx, "Relief valve A opens at 300 psi under load.", "Relief valve A does not open at 300 psi under load.")
	if err != nil {
		t.Fatal(err)
	}
	if lab2 == grounding.LabelEntailment {
		t.Fatalf("negation: must not be entailment, got %v", lab2)
	}
	t.Logf("client OK: paraphrase=%v(%.3f) negation=%v", lab, prob, lab2)
}
