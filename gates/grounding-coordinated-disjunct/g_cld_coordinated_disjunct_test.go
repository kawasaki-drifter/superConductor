//go:build gate

// Gate unit gates/grounding-coordinated-disjunct (G-CLD) — a claim stating one member of a coordinated
// list of named entities sharing one predicate must not be refused merely for not repeating a different
// member's own lead words. OPEN-FINDINGS 24GROUND-P48 (HIGH), mechanism (b) only (see CONTRACT.md's
// scope note — mechanism (a) is gates/grounding-fronted-redundancy (G-FRA, ACCEPTED); mechanism (c) is
// the sibling unit gates/grounding-frame-clause-boundary (G-FCB)); gates/grounding-coordinated-disjunct/
// CONTRACT.md.
//
// Read api/grounding/support.go's dropsFrontedAdjunct/leadNamesOwnAcronym/adjunctGuard before authoring
// (CONTRACT §0 names this and why it is unavoidable, the same reason every sibling unit in this arc
// gives). No arm below names a function: every row is put to grounding.ChunkBacksClaim, the package's
// one exported entry point, under the real on-box entailer (CONTRACT §3: this unit's split between
// admit and refuse rows is MEASURED to require the real backend, unlike G-FRA).
//
// The premise chunk is copied VERBATIM from ops/24GROUND-P41-LIVE-evidence/p43-candidate-rows.json rows
// 2/4/5's own shared premise_chunks[0] (24COND-GATELIVE-1's "never a hand-built row" discipline). The
// admit row's claim is copied VERBATIM from the same file's row 5. Control claims are reviewer-authored
// against the same verbatim premise, the same discipline G-FRA's ctl_relocated/ctl_dropped/ctl_no_referent
// and G-CWP's ctl_unrelated all already use.
//
// CLD-3 (added this amendment, 24GROUND-P52, PROVER PASS 210): frontedAdjunctRows, below, is a SEPARATE
// fixture — a genuine fronted scope-adjunct followed by an unrelated coordinated acronym-closed pair,
// copied VERBATIM from 24GROUND-P52's own measured pairs. It needs its own premise sentence, not a
// variant of `chunk` above: this arm's `lead` is a fronted adjunct, not a coordinated entity's own name.
package groundingcoordinateddisjunct

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"superconductor/api/grounding"
	"superconductor/services/entail"
)

type cldCase struct {
	name  string
	claim string
	backs bool
}

// chunk — CONTRACT §4's premise, verbatim from p43-candidate-rows.json rows 2/4/5's shared premise_chunks[0].
const chunk = "## Vision systems\n\n- Sight Unit Small Arms, Trilux (SUSAT) or SpecterOS Lightweight Day Sights (LDS) - for use with the SA80. [5]\n- Advanced Combat Optical Gunsight (ACOG) - to be used with the L129A1 Sharpshooter. [6]\n- ARILLS (Assault Rifle In-Line Low Light Sight) - new infrared / thermal imaging sight for the SA80 A3.\n- Laser Light Module (LLM Mk3 ) - used for aiming and illumination with the SA80 A3. [7]\n- Jim Compact Sight - new infared binoculars that can spot targets from more than 5 km away, have both thermal and lowlevel light capabilities and can take HD pictures and video recordings. It also has a laser positioning system. [8]\n- Magnum Universal Night Sight (MUNS) - high-resolution clip-on night vision weapon sight for the L129A1 Sharpshooter. Detects and recognizes man-size targets in excess of 800 meters. [9]\n- FIST Thermal Sight (FTS) - thermal imaging scope designed to be mounted on rifles and light machine guns. Acquired as part of the MoD's Future Integrated Soldier Technology. [10]\n- Common Weapon Sight (CWS) - image-intensification night vision scope for weapons or handheld surveillance. [11]\n- Head mounted Night Vision System (HNVS), based on the American AN/PVS-14. [12]\n- Schmidt &amp; Bender 5-25x56 PM II - 25x magnification day scope for the L115A3 Sniper Rifle. [13][14]\n- Sniper Thermal Imaging Capability (STIC) - thermal imagining sight that is mounted on the L115A3 and AX50. [15]\n- The command launch unit (CLU) of the Javelin anti-tank missile contains a sophisticated thermal imaging sensor that can double as a reconnaissance tool. [16]\n- SMASH X4 sighting system - anti-drone sight mounted on the SA80 A3 that automatically acquires a target from the sight's field-of-view, and then displays a box around the target in the shooter's reflex sight, only allowing the shooter to fire when the sight is aligned to hit the target. [17][18]"

// rows — CONTRACT §4's arms: one admit row (the finding) and five control rows.
var rows = []cldCase{
	{"second", "SpecterOS Lightweight Day Sights are used with SA80.", true},
	{"ctl_first", "SUSAT is used with SA80.", true},
	{"ctl_either", "SUSAT or SpecterOS Lightweight Day Sights are used with the SA80.", true},
	{"ctl_right_target_first", "ACOG is used with the L129A1 Sharpshooter.", true},
	{"ctl_wrong_target_first", "ACOG is used with SA80.", false},
	{"ctl_wrong_target_second", "SpecterOS Lightweight Day Sights are used with the L129A1 Sharpshooter.", false},
}

// frontedAdjunctRows — CONTRACT §4's G-CLD-ctl-fronted-adjunct-then-coord arm (CLD-3, added against
// 24GROUND-P52): a GENUINE fronted scope-adjunct, followed by an unrelated coordinated acronym-closed
// pair, each row needing its OWN premise sentence (not a variant of `chunk` above — this arm's `lead` is
// a fronted adjunct, not a coordinated entity's own name). Reused verbatim from 24GROUND-P52's own
// measured pairs (PROVER PASS 210).
type cldFrontedCase struct {
	name  string
	chunk string
	claim string
	backs bool
}

var frontedAdjunctRows = []cldFrontedCase{
	{
		"ctl_fronted_adjunct_then_coord_1",
		"In early trials, the Thermal Imaging Device (TID) or Night Vision Goggles (NVG) achieved an 85 percent hit rate.",
		"Night Vision Goggles achieved an 85 percent hit rate.",
		false,
	},
	{
		"ctl_fronted_adjunct_then_coord_2",
		"Following extended trials, Thermal Imaging Device (TID) or Night Vision Goggles (NVG) achieved a 90 percent reliability score.",
		"Night Vision Goggles achieved a 90 percent reliability score.",
		false,
	},
}

func TestGroundingCoordinatedDisjunct(t *testing.T) {
	activateRealEntailerOrFail(t)

	var failed []string
	for _, r := range rows {
		got := grounding.ChunkBacksClaim(chunk, r.claim)
		if got != r.backs {
			verb, want := "ADMITTED", "REFUSED"
			if r.backs {
				verb, want = "REFUSED", "ADMITTED"
			}
			failed = append(failed, r.name+": got "+verb+", want "+want)
		}
	}
	for _, r := range frontedAdjunctRows {
		got := grounding.ChunkBacksClaim(r.chunk, r.claim)
		if got != r.backs {
			verb, want := "ADMITTED", "REFUSED"
			if r.backs {
				verb, want = "REFUSED", "ADMITTED"
			}
			failed = append(failed, r.name+": got "+verb+", want "+want)
		}
	}
	if len(failed) > 0 {
		out := failed[0]
		for _, s := range failed[1:] {
			out += "\n  " + s
		}
		t.Fatalf("FAILED on %d/%d row(s):\n  %s\n\n"+
			"CONTRACT §1 CLD-1/CLD-3: a claim stating a fact about one member of a coordinated list of\n"+
			"named entities sharing one predicate must not be refused merely for not repeating a different\n"+
			"member's own lead words, under whichever Entailer backend is installed — and must not be\n"+
			"ADMITTED merely because the sentence continues after a comma into such a list, when that comma\n"+
			"actually bounds a genuine fronted adjunct instead.", len(failed), len(rows)+len(frontedAdjunctRows), out)
	}
}

// --- real-backend activation (D-29's pins, read from the committed, hash-pinned loadout) -------------------
//
// STILL ON THE OLD PIN, DELIBERATELY, as of this round (see CONTRACT §3/§5 item 6's updated note): bind
// 3's repoint was attempted and REVERTED when it broke this unit's own already-ACCEPTED G-CLD-ctl-first/
// G-CLD-ctl-either rows — not a regression in this unit's own fix, but sentenceContradicts' poisoning
// mechanism now firing on unrelated list items under the rebuilt (24GROUND-P44-fixed) binary, a newly-
// filed finding (see CONTRACT §5 item 6). Repoint deferred until that finding is resolved.
type cldArtifactPin struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

type cldEntailLoadoutBlock struct {
	Bin       cldArtifactPin `json:"bin"`
	ORTLib    cldArtifactPin `json:"ort_lib"`
	Model     cldArtifactPin `json:"model"`
	Tokenizer cldArtifactPin `json:"tokenizer"`
}

func activateRealEntailerOrFail(t *testing.T) *entail.Client {
	t.Helper()
	root := cldRepoRoot(t)
	raw, err := os.ReadFile(filepath.Join(root, "ops", "24RETR-P19-evidence", "loadout-entail.json"))
	if err != nil {
		t.Fatalf("G-CLD: reading the pinned entail loadout: %v", err)
	}
	var doc struct {
		Entail cldEntailLoadoutBlock `json:"entail"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("G-CLD: the pinned entail loadout did not decode: %v", err)
	}
	pin := func(p cldArtifactPin) entail.Pinned { return entail.Pinned{Path: p.Path, SHA256: p.SHA256} }
	client, err := entail.NewClient(pin(doc.Entail.Bin), pin(doc.Entail.ORTLib), pin(doc.Entail.Model), pin(doc.Entail.Tokenizer))
	if err != nil {
		t.Fatalf("G-CLD: entail.NewClient against the pinned loadout failed — the real backend was never\n"+
			"installed, so this unit cannot measure anything: %v", err)
	}
	grounding.UseEntailer(client)
	return client
}

func cldRepoRoot(t *testing.T) string {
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
			t.Fatal("gates/grounding-coordinated-disjunct: go.mod not found above the test dir")
		}
		dir = parent
	}
}
