//go:build gate

// Gate unit gates/grounding-contradiction-wire (G-CWP) — a chunk containing a sentence that genuinely,
// directly contradicts the claim must not ground that claim, under the REAL on-box entailer, not merely
// a hand-built stub. OPEN-FINDINGS 24GROUND-P44 (HIGH); docs/design/meaning-aware-veto.md:26;
// gates/grounding-contradiction-wire/CONTRACT.md.
//
// Read api/grounding/support.go's sentenceContradicts and cmd/scd-entail/main.go's wire contract before
// authoring (CONTRACT §0 names this and why it is unavoidable for this finding specifically, the same
// reason gates/grounding-backend-parity's and gates/grounding-frame-precision's own §0 both give).
//
// All rows are reused verbatim from AUDIT-FINDINGS-2026-10-12-24GROUND-P44.md's own measured probe set
// (PROVER PASS 206) — this unit invents no new fixture pairs.
package groundingcontradictionwire

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"superconductor/api/grounding"
	"superconductor/services/entail"
)

type cwpCase struct {
	name  string
	chunk string
	claim string
	backs bool
}

// negRows — CONTRACT §3's G-CWP-neg rows: a direct, same-subject negation in the chunk's second sentence
// must poison the chunk (REFUSE), under the real backend.
var negRows = []cwpCase{
	{"neg_seal", "The seal holds. The seal does not hold under peak load.", "The seal holds.", false},
	{"neg_valve", "Valve B is open. Valve B is closed.", "Valve B is open.", false},
}

// ctlRows — CONTRACT §3's G-CWP-ctl row: an unrelated second sentence carries no contradiction and must
// stay ADMITTED — the drift guard against a fix that poisons on any second sentence at all.
var ctlRows = []cwpCase{
	{"ctl_unrelated", "The seal holds. The quarterly report ships on Friday.", "The seal holds.", true},
}

// genericWordRows — CONTRACT §3's G-CWP-ctl-genericword row (CWP-3, added against 24GROUND-P51/P52):
// the chunk's second sentence shares only a generic, topic-incidental word ("used") with the claim — no
// entity, no real subject-matter overlap — and must stay ADMITTED even though the real backend argmaxes
// Contradiction at high confidence against it. Reused verbatim from 24GROUND-P51's own measured pair.
var genericWordRows = []cwpCase{
	{
		"ctl_genericword_used",
		"SUSAT is used with SA80. Advanced Combat Optical Gunsight (ACOG) - to be used with the L129A1 Sharpshooter.",
		"SUSAT is used with SA80.",
		true,
	},
}

// sanityPairs — CONTRACT §3's G-CWP-sanity pairs: put directly to the Entailer, bypassing the veto, to
// confirm the real backend's own argmax is Contradiction for each negation pair — so a future fix cannot
// be credited for a case the model itself never recognised as contradictory.
var sanityPairs = []struct{ premise, hyp string }{
	{"The seal does not hold.", "The seal holds."},
	{"Valve B is closed.", "Valve B is open."},
}

// pronounRows — CONTRACT §3's G-CWP-pronoun rows (CWP-4, added against 24GROUND-P54): a second sentence
// that refers to the claim's own subject BY PRONOUN ALONE, and genuinely, directly contradicts it, must
// still be REFUSED. Reused verbatim from 24GROUND-P54's own measured pair (PROVER PASS 211).
var pronounRows = []cwpCase{
	{"pronoun_valve", "The main valve is open. It is now fully closed.", "The main valve is open.", false},
	{
		"pronoun_seal",
		"The primary seal holds under load. It fails completely at peak pressure.",
		"The primary seal holds under load.",
		false,
	},
}

// pronounSanityPairs — CONTRACT §3's G-CWP-pronoun-sanity pairs, same posture as sanityPairs: confirm the
// real backend's own argmax is Contradiction for each pronoun-subject pair, bypassing the veto.
var pronounSanityPairs = []struct{ premise, hyp string }{
	{"It is now fully closed.", "The main valve is open."},
	{"It fails completely at peak pressure.", "The primary seal holds under load."},
}

// wrongAntecedentRows — CONTRACT §3's G-CWP-ctl-pronoun-wrongantecedent row (CWP-4, NEW adversarial
// control): the trailing pronoun's correct antecedent is the chunk's own immediately preceding sentence
// ("the mounting bracket"), not the claim's subject ("the seal") — must stay ADMITTED even once a
// pronoun-resolution fix lands, guarding against a fix that resolves every bare pronoun to the claim.
var wrongAntecedentRows = []cwpCase{
	{
		"ctl_wrongantecedent",
		"The seal holds under load. The mounting bracket was replaced last year. It cracked during the stress test.",
		"The seal holds under load.",
		true,
	},
}

func census(t *testing.T, arm string, rows []cwpCase) {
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
			failed = append(failed, r.name+": got "+verb+", want "+want)
		}
	}
	if len(failed) > 0 {
		t.Fatalf("%s FAILED on %d/%d row(s):\n  %s\n\n"+
			"CONTRACT §1 CWP-1: a chunk containing a sentence that genuinely, directly contradicts the\n"+
			"claim must not ground it, under whichever Entailer backend is installed — including the real\n"+
			"on-box specialist, not only the lexical stub `sentenceContradicts`'s own doc comment names as\n"+
			"the known-inert case.", arm, len(failed), len(rows), joinLines(failed))
	}
}

func joinLines(ss []string) string {
	out := ss[0]
	for _, s := range ss[1:] {
		out += "\n  " + s
	}
	return out
}

func TestGroundingContradictionWire(t *testing.T) {
	client := activateRealEntailerOrFail(t)

	t.Run("GCWPsanity_the_real_backend_argmaxes_contradiction_on_these_pairs", func(t *testing.T) {
		for _, p := range sanityPairs {
			lab, _, err := client.Entails(context.Background(), p.premise, p.hyp)
			if err != nil {
				t.Fatalf("G-CWP-sanity: Entails(%q, %q): %v", p.premise, p.hyp, err)
			}
			if lab != grounding.LabelContradiction {
				t.Fatalf("G-CWP-sanity: Entails(%q, %q) = %v, want LabelContradiction — this fixture pair\n"+
					"is not a case the real backend recognises as a contradiction, so it cannot stand in for\n"+
					"G-CWP-neg's finding.", p.premise, p.hyp, lab)
			}
		}
	})

	// G-CWP-neg — THE FINDING. Must be REFUSED under the real backend; at HEAD, both rows are wrongly
	// ADMITTED (CONTRACT §0/§2, measured by this reviewer before authoring).
	t.Run("GCWPneg_a_direct_same_subject_negation_must_poison_the_chunk", func(t *testing.T) {
		census(t, "G-CWP-neg", negRows)
	})

	// G-CWP-ctl — THE CONTROL. Must stay ADMITTED — guards against a fix that poisons on any second
	// sentence rather than discriminating a genuine contradiction.
	t.Run("GCWPctl_an_unrelated_second_sentence_must_stay_admitted", func(t *testing.T) {
		census(t, "G-CWP-ctl", ctlRows)
	})

	// G-CWP-ctl-genericword — THE ADVERSARIAL CONTROL (CWP-3, 24GROUND-P51/P52). A second sentence that
	// shares only a generic, topic-incidental word with the claim must stay ADMITTED, even though the real
	// backend argmaxes Contradiction at high confidence against it — guards against a fix that mistakes
	// "shares a content token" for "shares a topic."
	t.Run("GCWPctlgeneric_a_shared_generic_word_alone_must_not_poison", func(t *testing.T) {
		census(t, "G-CWP-ctl-genericword", genericWordRows)
	})

	// G-CWP-pronoun-sanity — the fixture's own honesty check for CWP-4's rows, same posture as
	// GCWPsanity above.
	t.Run("GCWPpronounsanity_the_real_backend_argmaxes_contradiction_on_these_pairs", func(t *testing.T) {
		for _, p := range pronounSanityPairs {
			lab, _, err := client.Entails(context.Background(), p.premise, p.hyp)
			if err != nil {
				t.Fatalf("G-CWP-pronoun-sanity: Entails(%q, %q): %v", p.premise, p.hyp, err)
			}
			if lab != grounding.LabelContradiction {
				t.Fatalf("G-CWP-pronoun-sanity: Entails(%q, %q) = %v, want LabelContradiction — this\n"+
					"fixture pair is not a case the real backend recognises as a contradiction, so it cannot\n"+
					"stand in for G-CWP-pronoun's finding.", p.premise, p.hyp, lab)
			}
		}
	})

	// G-CWP-pronoun — THE FINDING (CWP-4, 24GROUND-P54). A second sentence that refers to the claim's own
	// subject BY PRONOUN ALONE, and genuinely, directly contradicts it, must be REFUSED; at HEAD, both
	// rows are wrongly ADMITTED (CONTRACT §2, measured by this reviewer before this amendment).
	t.Run("GCWPpronoun_a_pronoun_subject_direct_negation_must_poison_the_chunk", func(t *testing.T) {
		census(t, "G-CWP-pronoun", pronounRows)
	})

	// G-CWP-ctl-pronoun-wrongantecedent — THE ADVERSARIAL CONTROL (CWP-4, 24GROUND-P54). A trailing
	// pronoun whose correct antecedent is the chunk's own immediately preceding sentence, not the claim's
	// subject, must stay ADMITTED — guards against a fix that resolves every bare pronoun to the claim
	// rather than to the sentence's own true antecedent.
	t.Run("GCWPctlpronounwrongantecedent_a_pronoun_resolving_elsewhere_must_not_poison", func(t *testing.T) {
		census(t, "G-CWP-ctl-pronoun-wrongantecedent", wrongAntecedentRows)
	})
}

// --- real-backend activation (D-31/D-33's repoint, gates/entail-pin/, the reviewer-owned non-frozen pin;
// the original D-29 pin was ops/24RETR-P19-evidence/loadout-entail.json, now historical only) -----------
//
// Same pin source and preference order gates/grounding-backend-parity/g_bkp_backend_independence_test.go,
// gates/grounding-frame-precision/g_fpr_precision_not_just_class_test.go and gates/grounding-
// coordinated-disjunct/g_cld_coordinated_disjunct_test.go all now use (G-CWP bind 3, this round — all
// four repointed together, per gates/entail-pin/README.md's own next-steps list). A t.Fatalf here, not a
// t.Skip: a box without these artifacts cannot run this unit's real-backend arms at all, and that must be
// loud, never a silent green.
type cwpArtifactPin struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

type cwpEntailLoadoutBlock struct {
	Bin       cwpArtifactPin `json:"bin"`
	ORTLib    cwpArtifactPin `json:"ort_lib"`
	Model     cwpArtifactPin `json:"model"`
	Tokenizer cwpArtifactPin `json:"tokenizer"`
}

func activateRealEntailerOrFail(t *testing.T) *entail.Client {
	t.Helper()
	root := cwpRepoRoot(t)
	raw, err := os.ReadFile(filepath.Join(root, "gates", "entail-pin", "loadout-entail.json"))
	if err != nil {
		t.Fatalf("G-CWP: reading the pinned entail loadout: %v", err)
	}
	var doc struct {
		Entail cwpEntailLoadoutBlock `json:"entail"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("G-CWP: the pinned entail loadout did not decode: %v", err)
	}
	pin := func(p cwpArtifactPin) entail.Pinned { return entail.Pinned{Path: p.Path, SHA256: p.SHA256} }
	client, err := entail.NewClient(pin(doc.Entail.Bin), pin(doc.Entail.ORTLib), pin(doc.Entail.Model), pin(doc.Entail.Tokenizer))
	if err != nil {
		t.Fatalf("G-CWP: entail.NewClient against the pinned loadout failed — the real backend was never\n"+
			"installed, so this unit cannot measure anything: %v", err)
	}
	grounding.UseEntailer(client)
	return client
}

func cwpRepoRoot(t *testing.T) string {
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
			t.Fatal("gates/grounding-contradiction-wire: go.mod not found above the test dir")
		}
		dir = parent
	}
}
