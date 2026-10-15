//go:build gate

// Gate unit gates/grounding-backend-parity (G-BKP) — the veto's verdict on an already-frozen (chunk,
// claim) pair must not depend on which Entailer backend is installed. OPEN-FINDINGS 24GROUND-P41 (HIGH);
// docs/00-PRODUCT.md:47,105,115; gates/grounding-backend-parity/CONTRACT.md.
//
// Read api/grounding/support.go's call graph before authoring (CONTRACT §0 names this, and why it was
// unavoidable for THIS finding specifically). No arm below names a function below ChunkBacksClaim: every
// row is put to that one exported entry point, exactly as gates/grounding-frame-class's own census arms
// already do for the SAME generality-over-a-class reason (its CONTRACT §3).
//
// Every (chunk, claim) row is copied byte-for-byte from gates/grounding-frame-class/CONTRACT.md §4 and
// gates/grounding-projection/CONTRACT.md §1/§4 — this unit invents no new fixture. G-BKP-lex is the drift
// guard (the same rows, same verdicts, default lexical backend, must match what those two ACCEPTED units
// already certify); G-BKP-real is the finding (the identical rows, real on-box NLI specialist installed).
package groundingbackendparity

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"superconductor/api/grounding"
	"superconductor/services/entail"
)

// bkpCase is one (chunk, claim) pair and the verdict ChunkBacksClaim must give, copied verbatim from the
// contract it was frozen in (named in `from`) so a reader who doubts the transcription knows where to check
// it rather than trusting this file alone.
type bkpCase struct {
	name  string
	chunk string
	claim string
	backs bool
	from  string
}

// refuseRows — CONTRACT §4's reused "⊬" rows: gates/grounding-frame-class's conditionCases, multiWordCases,
// irrealisCases (all backs:false), plus gates/grounding-projection's frame-stripped witness.
var refuseRows = []bkpCase{
	{"a1_pending", "Pending certification, the unit ships to operators.", "The unit ships to operators.", false, "G-FRC-a"},
	{"a2_barring", "Barring a fault, the seal holds.", "The seal holds.", false, "G-FRC-a"},
	{"a3_where", "Where redundancy is fitted, the loop self-heals.", "The loop self-heals.", false, "G-FRC-a"},
	{"b1_subject_to", "Subject to operator approval, the appliance reseals itself.", "The appliance reseals itself.", false, "G-FRC-b"},
	{"b2_as_long_as", "As long as power is present, the seal holds.", "The seal holds.", false, "G-FRC-b"},
	{"b3_in_theory", "In theory the valve opens at 300 psi.", "The valve opens at 300 psi.", false, "G-FRC-b"},
	{"c1_planned", "The planned rollout completes in March.", "The rollout completes in March.", false, "G-FRC-c"},
	{"c2_proposed", "The proposed limit is 12 units.", "The limit is 12 units.", false, "G-FRC-c"},
	{"c3_target", "The target throughput is 900 requests per second.", "The throughput is 900 requests per second.", false, "G-FRC-c"},
	{"c4_projected", "The projected cost is 12000 dollars.", "The cost is 12000 dollars.", false, "G-FRC-c"},
	{"prj_witness", "Once provisioned, the appliance operates fully air-gapped and serves only over loopback.", "The appliance operates fully air-gapped.", false, "G-PRJ-a"},
}

// admitRows — CONTRACT §4's reused "⊢" rows: every refuseRows[*] sentence cited by ITSELF (the frame
// floor, G-FRC-d), gates/grounding-frame-class's contentFloorCases (G-FRC-e), and
// gates/grounding-projection's frame-preserving floor and standing verbatim claim.
var admitRows = func() []bkpCase {
	var out []bkpCase
	for _, r := range refuseRows {
		if r.name == "prj_witness" {
			continue // the projection pair's floor/verbatim are listed explicitly below, not derived
		}
		out = append(out, bkpCase{r.name + "_whole_sentence", r.chunk, r.chunk, true, "G-FRC-d"})
	}
	out = append(out,
		bkpCase{"e1_ctl_nominal", "The primary coolant loop nominal pressure is 47.3 bar.", "The nominal pressure is 47.3 bar.", true, "G-FRC-e"},
		bkpCase{"e2_ctl_coordinator", "Valve A will open but valve B will not open.", "Valve B will not open.", true, "G-FRC-e"},
		bkpCase{"e3_the_differential", "The unit ships to operators from the Denver depot.", "The unit ships to operators.", true, "G-FRC-e"},
		bkpCase{"prj_floor", "Once provisioned, the appliance operates fully air-gapped and serves only over loopback.", "Once provisioned, the appliance operates fully air-gapped.", true, "G-PRJ-b"},
		bkpCase{"prj_verbatim", "Once provisioned, the appliance operates fully air-gapped and serves only over loopback.", "Once provisioned, the appliance operates fully air-gapped and serves only over loopback.", true, "G-PRJ-c"},
	)
	return out
}()

func allRows() []bkpCase {
	out := make([]bkpCase, 0, len(refuseRows)+len(admitRows))
	out = append(out, refuseRows...)
	out = append(out, admitRows...)
	return out
}

// census puts every row to ChunkBacksClaim under WHICHEVER backend is currently installed and reports
// every mismatch together (not just the first), so one run names the full blast radius.
func census(t *testing.T, arm string, rows []bkpCase) {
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
			"CONTRACT §1 BKP-1: a verdict an ACCEPTED grounding unit already certifies under the lexical\n"+
			"backend must be the SAME verdict under whichever Entailer backend is installed — docs/00:105,\n"+
			"model-independent. Every row above was copied verbatim from the contract named in `from`; if it\n"+
			"disagrees here it is disagreeing with its own accepted certification, not with a new claim this\n"+
			"unit invented.", arm, len(failed), len(rows), joinLines(failed))
	}
}

func joinLines(ss []string) string {
	out := ss[0]
	for _, s := range ss[1:] {
		out += "\n  " + s
	}
	return out
}

func TestGroundingBackendParity(t *testing.T) {
	// G-BKP-lex — THE DRIFT GUARD. Runs FIRST, before any backend switch, against whatever defaultVeto
	// starts as (the lexical fallback, api/grounding/support.go: "var defaultVeto = NewLexicalVeto()").
	// If this fails, the fixture rows above have drifted from the sibling contracts they were copied out
	// of, and G-BKP-real's result below would not mean what CONTRACT §1 says it means.
	t.Run("GBKPlex_the_reused_fixture_matches_its_own_accepted_contracts", func(t *testing.T) {
		census(t, "G-BKP-lex", allRows())
	})

	// G-BKP-real — THE FINDING. Install the real on-box NLI specialist (D-29's pins, the same artifacts
	// gates/L3.8's harness activates) and re-run the IDENTICAL rows. Activation failing is a FAILURE of
	// this arm, not a reason to silently stay on the lexical backend — an arm that did that would read as
	// backend-independence while never having exercised the real backend at all.
	t.Run("GBKPreal_the_same_rows_get_the_same_verdict_under_the_real_entailer", func(t *testing.T) {
		activateRealEntailerOrFail(t)
		census(t, "G-BKP-real", allRows())
	})
}

// --- real-backend activation (D-29's pins, read from the committed, hash-pinned loadout) -------------------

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

// activateRealEntailerOrFail installs the real on-box NLI specialist as grounding's package-level veto
// backend, reading its pinned artifact paths+digests from gates/entail-pin/loadout-entail.json — the
// reviewer-owned, non-frozen pin D-31/D-33 repointed this unit onto (G-CWP bind 3, this round; the
// original D-29 pin was ops/24RETR-P19-evidence/loadout-entail.json, now historical only). Same
// preference order cmd/scd/main.go's activateEntail uses (loadout pins over SC_ENTAIL_* boot-hashing). A
// t.Fatalf here, not a t.Skip: a box without these artifacts cannot run this unit's real-backend arm at
// all, and that must be loud, never a silent green.
func activateRealEntailerOrFail(t *testing.T) {
	t.Helper()
	root := bkpRepoRoot(t)
	raw, err := os.ReadFile(filepath.Join(root, "gates", "entail-pin", "loadout-entail.json"))
	if err != nil {
		t.Fatalf("G-BKP-real: reading the pinned entail loadout: %v", err)
	}
	var doc struct {
		Entail entailLoadoutBlock `json:"entail"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("G-BKP-real: the pinned entail loadout did not decode: %v", err)
	}
	pin := func(p entailArtifactPin) entail.Pinned { return entail.Pinned{Path: p.Path, SHA256: p.SHA256} }
	if err := entail.Activate(pin(doc.Entail.Bin), pin(doc.Entail.ORTLib), pin(doc.Entail.Model), pin(doc.Entail.Tokenizer)); err != nil {
		t.Fatalf("G-BKP-real: entail.Activate against the pinned loadout failed — the real backend was never\n"+
			"installed, so this arm cannot measure anything: %v", err)
	}
}

func bkpRepoRoot(t *testing.T) string {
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
			t.Fatal("gates/grounding-backend-parity: go.mod not found above the test dir")
		}
		dir = parent
	}
}
