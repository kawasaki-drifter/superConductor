// Package verifier runs the adjudication harness (cases.json) against the REAL veto production ships —
// the same Veto{Entailer: <real NLI client>, ...} construction services/entail's own on-box tests use,
// applied to this package's own (claim, passage, expected_verdict) schema rather than
// docs/design/veto-eval-set.json's narrower (chunk, claim, backs) one. This did not exist before Phase 0
// of ops/CAMPAIGN-2026-09-10.md — cases.json had grown to 122 cases with no runner that exercised all of
// them together through the production veto; only narrow per-shape slices were driven from
// cmd/scd/attribute_test.go. Filling that gap is itself part of "grow the instrument."
package verifier

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"

	"superconductor/api/grounding"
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

// pinFile mirrors services/entail's own test helper (unexported there, so not reusable across the package
// boundary) — self-consistent pinning against the artifact's own current content, the same posture that
// helper's doc comment gives for its on-box integration tests.
func pinFile(t *testing.T, path string) entail.Pinned {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(data)
	return entail.Pinned{Path: path, SHA256: hex.EncodeToString(sum[:])}
}

// TestVerifierCases_OnBox runs cases.json's full set through the SAME Veto production actually serves
// (real NLI entailer + every deterministic guard in api/grounding, including A1's claimContentFloor),
// reporting accuracy overall AND per-shape — a regression in one shape must not hide inside a set-wide
// average. Skipped unless the provisioned artifacts are set (same posture as services/entail's own on-box
// tests): it needs the native onnxruntime, not just a Go build.
//
// HARD assertions are scoped to the shapes THIS PHASE's mechanism targets (contentless-claim,
// qualifier-stripped-list-claim, plus their required negative controls) — a regression there is what A1
// exists to prevent. Every other shape is reported, not gated here: this file is not a substitute for
// gates/grounding-support's own mutant-certified units, and asserting a hard floor across shapes this
// change does not touch would be an unmeasured claim about mechanisms A1 never modified.
func TestVerifierCases_OnBox(t *testing.T) {
	bin, lib := os.Getenv("SCD_ENTAIL_BIN"), os.Getenv("SCD_ORT_LIB")
	model, tok := os.Getenv("SCD_NLI_MODEL"), os.Getenv("SCD_NLI_TOKENIZER")
	if bin == "" || lib == "" || model == "" || tok == "" {
		t.Skip("set SCD_ENTAIL_BIN/SCD_ORT_LIB/SCD_NLI_MODEL/SCD_NLI_TOKENIZER for the on-box verifier-set eval")
	}
	data, err := os.ReadFile("cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []verifierCase
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}

	client, err := entail.NewClient(pinFile(t, bin), pinFile(t, lib), pinFile(t, model), pinFile(t, tok))
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	veto := grounding.Veto{Entailer: client, Threshold: grounding.CalibratedThreshold}

	ctx := context.Background()
	type tally struct{ correct, total int }
	bySh := make(map[string]*tally)
	var misses []string
	for _, c := range cases {
		got := veto.ChunkBacksClaim(ctx, c.Passage, c.Claim)
		wantAccept := c.ExpectedVerdict == "accept"
		tl := bySh[c.Shape]
		if tl == nil {
			tl = &tally{}
			bySh[c.Shape] = tl
		}
		tl.total++
		if got == wantAccept {
			tl.correct++
		} else {
			misses = append(misses, c.ID+" (shape="+c.Shape+", want="+c.ExpectedVerdict+", got="+verdictOf(got)+")")
		}
	}

	totalCorrect, totalCases := 0, 0
	for shape, tl := range bySh {
		t.Logf("shape=%-28s %d/%d", shape, tl.correct, tl.total)
		totalCorrect += tl.correct
		totalCases += tl.total
	}
	t.Logf("TOTAL: %d/%d (%.1f%%)", totalCorrect, totalCases, 100*float64(totalCorrect)/float64(totalCases))
	if len(misses) > 0 {
		t.Logf("misses: %v", misses)
	}

	// Hard floor, EXCLUDING any case explicitly named as a known, not-yet-fixed residual
	// (known_instrument_gap) — a case authored to document a gap A1 does not close (verif-qualstrip-03:
	// a numeric-range value-selection defect claimContentFloor was never meant to catch) must not fail
	// the gate for the shape's OTHER cases.
	//
	// "contentless-claim" is A1's own target shape: claimContentFloor is the mechanism this phase adds,
	// and it must clear every case here (verif-contentless-08 is the load-bearing one — a MEASURED
	// before/after flip on the real specialist, not a constructed case that happens to pass).
	// "qualifier-stripped-list-claim" is included for regression-tracking only, NOT as evidence of an
	// A1 mechanism: the real NLI entailer already correctly refuses 3 of its 4 cases on its OWN
	// behavior (no guard in this file targets frame/adjunct dropping when the Entailer backend is the
	// real specialist — sentenceBacksClaim's frame conditions are lexical-fallback-only, see
	// api/grounding/support.go). This assertion pins that incumbent behavior so a future change cannot
	// silently regress it, without claiming A1 is why it holds.
	hardTarget := map[string]*tally{"contentless-claim": {}, "qualifier-stripped-list-claim": {}}
	for _, c := range cases {
		tl, ok := hardTarget[c.Shape]
		if !ok || c.KnownInstrumentGap != "" {
			continue
		}
		tl.total++
		if veto.ChunkBacksClaim(ctx, c.Passage, c.Claim) == (c.ExpectedVerdict == "accept") {
			tl.correct++
		}
	}
	for shape, tl := range hardTarget {
		if tl.total == 0 {
			continue
		}
		t.Logf("hard floor shape=%-28s %d/%d (known_instrument_gap cases excluded)", shape, tl.correct, tl.total)
		if tl.correct != tl.total {
			t.Errorf("A1's own target shape %q: %d/%d — this phase's mechanism must clear its own cases", shape, tl.correct, tl.total)
		}
	}
}

func verdictOf(backed bool) string {
	if backed {
		return "accept"
	}
	return "reject"
}
