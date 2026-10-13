//go:build gate

// Gate unit gates/grounding-frame-precision (G-FPR) — a guard built to catch a frame-stripped overclaim
// must not also refuse a claim that drops nothing but surface vocabulary or a merely-elaborative adjunct.
// OPEN-FINDINGS 24GROUND-P43 (HIGH); docs/00-PRODUCT.md §2-§3; gates/grounding-frame-precision/CONTRACT.md.
//
// Read api/grounding/support.go's frameGuard/adjunctGuard/frameOperatorsIn/dropsScopeAdjunct before
// authoring (CONTRACT §0 names this and why it is unavoidable for this finding specifically, the same
// reason gates/grounding-backend-parity's own §0 gives). No arm below names a function: every row is put
// to grounding.ChunkBacksClaim, the package's one exported entry point.
//
// Admit rows are fresh, minimal pairs (CONTRACT §4) — this unit invents no corpus text, since none of the
// sibling grounding units varies word SENSE or tests a purely-elaborative adjunct. Control rows are reused
// verbatim from gates/grounding-frame-class (c3_target) and gates/grounding-scope-baseline (b1), the same
// drift-guard discipline gates/grounding-backend-parity's G-BKP-lex already establishes, plus one fresh
// attribution-verb control (this unit's own axis, no accepted unit varies word sense).
package groundingframeprecision

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"superconductor/api/grounding"
	"superconductor/services/entail"
)

type fprCase struct {
	name  string
	chunk string
	claim string
	backs bool
	from  string
}

// admitRows — CONTRACT §4's "⊢" rows: the finding. Each claim asserts a strict subset of what its
// sentence asserts; none of them must be refused.
var admitRows = []fprCase{
	{"hom_states", "The affected states agreed to coordinate a response.", "They agreed to coordinate a response.", true, "this unit"},
	{"hom_target", "The missile struck its target after launch.", "The missile struck something after launch.", true, "this unit"},
	{"hom_reports", "Field reports from three regional offices confirmed the delay.", "Three regional offices confirmed the delay.", true, "this unit"},
	{"adj_purpose", "Laser Light Module Mk3 is used for aiming and illumination with the SA80 A3.", "Laser Light Module Mk3 is used with the SA80 A3.", true, "this unit"},
	// Amendment (FPR-3/FPR-4, 2026-10-13), against 24GROUND-P46/24GROUND-P53's own named collision words.
	{"future_admit", "The programme invests to secure the future of the maintenance depot.", "The programme invests to secure the maintenance depot.", true, "this unit"},
	{"provided_admit", "Local policing is provided for by the Police Grant each year.", "Local policing is funded by the Police Grant each year.", true, "this unit"},
}

// controlRows — CONTRACT §4's "⊬" rows: the SAME lexicon words in their genuine epistemic sense, and a
// genuine unflagged scope-restricting adjunct. Two of three are copied byte-for-byte from already-ACCEPTED
// contracts (named in `from`); the third is fresh, this unit's own axis, same role gates/grounding-scope-
// baseline's own b1-b4 play for THEIR unit.
var controlRows = []fprCase{
	{"ctl_target_hedge", "The target throughput is 900 requests per second.", "The throughput is 900 requests per second.", false, "G-FRC-c (gates/grounding-frame-class)"},
	{"ctl_scope_unflagged", "The auxiliary pump discharges 220 litres per minute under sustained thermal load.", "The auxiliary pump discharges 220 litres per minute.", false, "G-SBL-b1 (gates/grounding-scope-baseline)"},
	{"ctl_states_attribution", "The report states that the valve failed.", "The valve failed.", false, "this unit"},
	// Amendment (FPR-3/FPR-4, 2026-10-13) controls: the SAME two words in their genuine epistemic sense.
	{"ctl_future_irrealis", "Future upgrades will integrate the new targeting module.", "Upgrades will integrate the new targeting module.", false, "this unit"},
	{"ctl_provided_condition", "Provided the fault clears within 30 seconds, the device will restart automatically.", "The device will restart automatically.", false, "this unit"},
}

func allRows() []fprCase {
	out := make([]fprCase, 0, len(admitRows)+len(controlRows))
	out = append(out, admitRows...)
	out = append(out, controlRows...)
	return out
}

// census puts every row to ChunkBacksClaim under whichever backend is currently installed and reports
// every mismatch together, not just the first.
func census(t *testing.T, arm string, rows []fprCase) {
	t.Helper()
	if len(rows) == 0 {
		t.Fatalf("%s INCONCLUSIVE (vacuous): the row set is empty.", arm)
	}
	var failed []string
	for _, r := range rows {
		got := grounding.ChunkBacksClaim(r.chunk, r.claim)
		if got != r.backs {
			verb, want := "ADMITTED", "REFUSED"
			if r.backs {
				verb, want = "REFUSED", "ADMITTED"
			}
			failed = append(failed, r.name+" (from "+r.from+"): got "+verb+", want "+want)
		}
	}
	if len(failed) > 0 {
		t.Fatalf("%s FAILED on %d/%d row(s):\n  %s\n\n"+
			"CONTRACT §1 FPR-1: a claim that asserts nothing the sentence does not also assert must not be\n"+
			"refused solely because it omits a word used in a non-epistemic sense, or a phrase that merely\n"+
			"elaborates rather than restricts. FPR-2: the control rows must keep failing — a fix that widens\n"+
			"the guard wholesale rather than distinguishing sense/restriction has not fixed this property, it\n"+
			"has defeated it.", arm, len(failed), len(rows), joinLines(failed))
	}
}

func joinLines(ss []string) string {
	out := ss[0]
	for _, s := range ss[1:] {
		out += "\n  " + s
	}
	return out
}

func TestGroundingFramePrecision(t *testing.T) {
	// G-FPR-hom / G-FPR-adj / G-FPR-ctl, under whatever defaultVeto starts as (the lexical fallback).
	t.Run("GFPRlex_the_finding_and_its_control_under_the_lexical_backend", func(t *testing.T) {
		census(t, "G-FPR-lex", allRows())
	})

	// Repeat under the real on-box NLI specialist (D-29's pins, the same artifacts gates/grounding-
	// backend-parity's own G-BKP-real activates) — CONTRACT §0's own measurement that this defect is
	// backend-independent (frameGuard/adjunctGuard run as preconditions before either backend is
	// consulted), reproduced here as a committed, re-runnable gate rather than a reviewer's prose claim.
	t.Run("GFPRreal_the_same_rows_get_the_same_verdict_under_the_real_entailer", func(t *testing.T) {
		activateRealEntailerOrFail(t)
		census(t, "G-FPR-real", allRows())
	})
}

// --- real-backend activation (D-31/D-33's repoint, gates/entail-pin/, the reviewer-owned non-frozen pin;
// G-CWP bind 3, this round) ------------------------------------------------------------------------------
// Copied from gates/grounding-backend-parity/g_bkp_backend_independence_test.go — the SAME pinned loadout,
// the SAME reason (a box without these artifacts cannot run this arm at all, and that must be loud).

type entailArtifactPin struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

type entailLoadoutBlock struct {
	Bin       entailArtifactPin `json:"bin"`
	ORTLib    entailArtifactPin `json:"ort_lib"`
	Model     entailArtifactPin `json:"model"`
	Tokenizer entailArtifactPin `json:"tokenizer"`
}

func activateRealEntailerOrFail(t *testing.T) {
	t.Helper()
	root := fprRepoRoot(t)
	raw, err := os.ReadFile(filepath.Join(root, "gates", "entail-pin", "loadout-entail.json"))
	if err != nil {
		t.Fatalf("G-FPR-real: reading the pinned entail loadout: %v", err)
	}
	var doc struct {
		Entail entailLoadoutBlock `json:"entail"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("G-FPR-real: the pinned entail loadout did not decode: %v", err)
	}
	pin := func(p entailArtifactPin) entail.Pinned { return entail.Pinned{Path: p.Path, SHA256: p.SHA256} }
	if err := entail.Activate(pin(doc.Entail.Bin), pin(doc.Entail.ORTLib), pin(doc.Entail.Model), pin(doc.Entail.Tokenizer)); err != nil {
		t.Fatalf("G-FPR-real: entail.Activate against the pinned loadout failed — the real backend was\n"+
			"never installed, so this arm cannot measure anything: %v", err)
	}
}

func fprRepoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("gates/grounding-frame-precision: go.mod not found above the test dir")
		}
		dir = parent
	}
}
