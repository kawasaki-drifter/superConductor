package entail

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"testing"

	"superconductor/api/grounding"
)

// pinFile hashes path's current content and returns a Pinned that matches it — self-consistent, since these
// on-box tests exercise the RPC over a real provisioned artifact and have no independent digest to pin
// against (unlike G-ERR's gate, which pins deliberately against tampered content).
func pinFile(t *testing.T, path string) Pinned {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(data)
	return Pinned{Path: path, SHA256: hex.EncodeToString(sum[:])}
}

// TestClient_Entails is an on-box integration test: it spawns the real scd-entail helper (native
// onnxruntime) and drives it through the client. Skipped unless the provisioned artifact paths are set.
func TestClient_Entails(t *testing.T) {
	bin, lib := os.Getenv("SCD_ENTAIL_BIN"), os.Getenv("SCD_ORT_LIB")
	model, tok := os.Getenv("SCD_NLI_MODEL"), os.Getenv("SCD_NLI_TOKENIZER")
	if bin == "" || lib == "" || model == "" || tok == "" {
		t.Skip("set SCD_ENTAIL_BIN/SCD_ORT_LIB/SCD_NLI_MODEL/SCD_NLI_TOKENIZER for the on-box integration test")
	}
	c, err := NewClient(pinFile(t, bin), pinFile(t, lib), pinFile(t, model), pinFile(t, tok))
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

// TestClient_SelfHeal verifies the client respawns a dead helper on the next call and stays fail-closed
// through the gap. On-box only (same artifact gate as the integration test).
func TestClient_SelfHeal(t *testing.T) {
	bin, lib := os.Getenv("SCD_ENTAIL_BIN"), os.Getenv("SCD_ORT_LIB")
	model, tok := os.Getenv("SCD_NLI_MODEL"), os.Getenv("SCD_NLI_TOKENIZER")
	if bin == "" || lib == "" || model == "" || tok == "" {
		t.Skip("set the SCD_* artifact vars for the on-box self-heal test")
	}
	c, err := NewClient(pinFile(t, bin), pinFile(t, lib), pinFile(t, model), pinFile(t, tok))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	ctx := context.Background()
	prem, hyp := "Relief valve A opens at 300 psi under load.", "Under load, relief valve A opens at 300 psi."

	if lab, _, err := c.Entails(ctx, prem, hyp); err != nil || lab != grounding.LabelEntailment {
		t.Fatalf("pre-crash: want entailment, got %v %v", lab, err)
	}
	// Simulate a crash: kill the helper and flag it dead.
	c.mu.Lock()
	c.markDeadLocked()
	c.mu.Unlock()
	// The next call must respawn and succeed.
	lab, prob, err := c.Entails(ctx, prem, hyp)
	if err != nil {
		t.Fatalf("self-heal: respawn failed: %v", err)
	}
	if lab != grounding.LabelEntailment || prob < 0.9 {
		t.Fatalf("self-heal: want entailment>=0.9 after respawn, got %v %.3f", lab, prob)
	}
	t.Logf("self-heal OK: recovered to entailment(%.3f) after a simulated crash", prob)
}
