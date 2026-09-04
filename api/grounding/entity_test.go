package grounding

import "testing"

// entityGuard is 24GROUND-P30 Step 4 (W4): chunk-scoped, not per-fragment, per the reviewer's own
// recommendation recorded alongside the first (per-fragment) build's revert. These tests assert on
// entityGuard directly, the same posture numeric_unit_test.go takes toward numericGuard — the full veto
// applies five other necessary conditions unrelated to entities, so asserting through ChunkBacksClaim
// would bake those into a test meant to isolate this one axis.

func TestEntityGuard_AbsentEntityRefuses(t *testing.T) {
	// 24GROUND-P30's own ask-compute control: the chunk is entirely about COMPUTE; the claim names ASK,
	// which appears nowhere in it.
	chunk := "The COMPUTE verb runs generated code in a sandbox and returns the answer, not the code."
	claim := "The ASK verb executes generated code in a sandboxed Python environment."
	if entityGuard(chunk, claim) {
		t.Fatal("claim names an entity absent from the whole chunk — entityGuard must refuse")
	}
}

func TestEntityGuard_EntityPresentElsewhereInChunkPasses(t *testing.T) {
	// THE REGRESSION THIS GUARD MUST NOT REINTRODUCE: a subject named once, in an opening fragment, whose
	// CONTENT is stated in a later fragment that never repeats the name — ordinary prose, not a defect.
	// The reverted per-fragment build refused this; chunk scope is the fix.
	chunk := "The COMPUTE verb is the escape hatch. The model generates code, the code runs in the " +
		"sandbox, and the handler returns the answer, not the code."
	claim := "COMPUTE executes generated code in a sandbox."
	if !entityGuard(chunk, claim) {
		t.Fatal("COMPUTE is present in the chunk (an earlier fragment) — entityGuard must not refuse " +
			"a claim whose content-bearing fragment simply doesn't repeat the name")
	}
}

func TestEntityGuard_BothEntitiesPresentIsNotSufficient(t *testing.T) {
	// 24GROUND-P30's router-provider / docling-whisper shape: BOTH named entities are present somewhere
	// in the chunk, just not correctly paired to what the claim asserts. Presence has no notion of role —
	// entityGuard must pass this (it is not the mechanism that catches it; W4's QA-consistency gate is).
	chunk := "Docling handles PDFs, scans and tables during ingestion. Whisper transcribes corpus audio."
	claim := "Whisper handles PDFs, scans, and tables during ingestion."
	if !entityGuard(chunk, claim) {
		t.Fatal("entityGuard passes on entity PRESENCE alone, by design — role-swap detection is a " +
			"different gate; this test would break if entityGuard silently grew role-awareness")
	}
}

func TestEntityGuard_NoEntitiesInClaimAlwaysPasses(t *testing.T) {
	if !entityGuard("Any chunk text at all.", "the valve closes under pressure") {
		t.Fatal("a claim with no capitalised/entity tokens has nothing for entityGuard to check")
	}
}

func TestEntityGuard_PronounAndSentenceInitialCapitalExtractNothing(t *testing.T) {
	chunk := "The sandbox has no network access."
	claim := "It has no network access." // sentence-initial "It" must not be treated as a required entity
	if !entityGuard(chunk, claim) {
		t.Fatal("a pronoun/sentence-initial capital must extract no entity — entityStopwords exists for this")
	}
}

func TestExtractEntityWords(t *testing.T) {
	cases := []struct {
		claim string
		want  []string
	}{
		{"The ASK verb runs.", []string{"ASK"}},
		{"router.New is refused at construction.", []string{"router.New"}},
		{"It has no network access.", nil},
		{"This is a Title-case sentence.", []string{"Title-case"}},
	}
	for _, c := range cases {
		got := extractEntityWords(c.claim)
		if len(got) != len(c.want) {
			t.Errorf("extractEntityWords(%q) = %v, want %v", c.claim, got, c.want)
			continue
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Errorf("extractEntityWords(%q) = %v, want %v", c.claim, got, c.want)
				break
			}
		}
	}
}

func TestExtractQuestionEntityWords(t *testing.T) {
	// 24RETR-P4 Phase 2: narrower than extractEntityWords on purpose. Real cases from
	// eval/goldset/verifier/cases.json.
	cases := []struct {
		question string
		want     []string
	}{
		// verif-crossentity-01/-02: the real motivating case. "NCSC" is the entity that must be
		// checked; "Annual"/"Review" are the report's own title, Title-cased the same way but with no
		// obligation to appear verbatim in a body-text chunk — must NOT be extracted.
		{"What's NCSC's total staff headcount, per the 2024 Annual Review?", []string{"NCSC"}},
		{"What was MI5's Senior Civil Service (SCS) staff count as of 31 March 2018?", []string{"MI5", "SCS"}},
		// verif-crossentity-06/-07: the question itself carries no acronym at all (only the CLAIM
		// does) — a vacuous result here is correct; the pre-existing claim-side entityGuard covers it.
		{"How many Joint Intelligence Organisation staff were of SCS grade as of 31 March 2017?", []string{"SCS"}},
		{"How many total staff did the National Security Secretariat have as of 31 March 2018?", nil},
	}
	for _, c := range cases {
		got := ExtractQuestionEntityWords(c.question)
		if len(got) != len(c.want) {
			t.Errorf("ExtractQuestionEntityWords(%q) = %v, want %v", c.question, got, c.want)
			continue
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Errorf("ExtractQuestionEntityWords(%q) = %v, want %v", c.question, got, c.want)
				break
			}
		}
	}
}

func TestChunkOrDocumentMentionsAllEntities(t *testing.T) {
	// 24RETR-P4 Phase 2, guard v1.1. The 9 real guard-caused false refusals measured against v1
	// (eval/baselines/README.md's 2026-09-04 section), each reproduced with its real chunk text,
	// real chunk.DocID, and the real entity v1 found missing. 6 resolve via the widened doc-identity
	// check; 3 are named residuals (Step 0's own paper check, TASKS.md) — v1.1 does not fix them,
	// and this test says so explicitly rather than silently passing all 9.
	cases := []struct {
		name     string
		chunk    string
		docID    string
		entities []string
		want     bool
	}{
		{"contest-x6, resolves", "18. The remainder of the UK domestic terrorist threat is driven " +
			"almost exclusively by Extreme Right-Wing Terrorism (ERWT), which amounts to " +
			"approximately 22% of attacks", "home-office_contest-counter-terrorism-strategy_2023.pdf",
			[]string{"UK", "CONTEST"}, true},
		{"jdp200-4, RESIDUAL: doc identity names the doctrine, not the country", "Joint Doctrine " +
			"Publication 2-00 (JDP 2-00) (4th Edition), dated August 2023, is promulgated as directed " +
			"by the Chiefs of Staff", "mod-dcdc_jdp-2-00-intelligence-counter-intelligence-security_ed4-2023.pdf",
			[]string{"UK"}, false},
		{"ncsc-design-x2, RESIDUAL: filename never spells out OT", "The Purdue model may act as a " +
			"helpful reference model for this part of the design process.", "ncsc_secure-design-principles.md",
			[]string{"OT"}, false},
		{"isc-russia-1, resolves", "73. If we consider the Russian threat to have been clearly " +
			"indicated in 2006 with the murder of Alexander Litvinenko...", "isc_special-report-russia_2020.pdf",
			[]string{"ISC"}, true},
		{"jdp001-3, RESIDUAL: the winning chunk is from the WRONG document entirely (NATO's AJP-01, " +
			"not JDP 0-01 — a pre-existing misattribution v1.1's widening correctly does not paper over)",
			"Figure 1.4 - The continuum of competition", "nato_ajp-01-allied-joint-doctrine_edf-2025.pdf",
			[]string{"JDP"}, false},
		{"ncsc-design-3, resolves", "Meet 'Admin Corp'. Let's imagine we're following a fictional " +
			"organisation...", "ncsc_secure-design-principles.md", []string{"NCSC"}, true},
		{"jccn125-2, resolves", "Coalition partners devolve a defined level of their authority and " +
			"autonomy to a single authority", "mod-dcdc_jccn-1-25-command-and-control_2025.pdf",
			[]string{"JCCN"}, true},
		{"jdp020-x1, resolves (JDP via doc identity, 3A.1 already in chunk text)",
			"Table 3A.1 - Land force formations, units and sub-units",
			"mod-dcdc_jdp-0-20-uk-land-power_ed6-2023.pdf", []string{"JDP", "3A.1"}, true},
		{"jdp04-x3, resolves", "Table 2.1 - Comparison of thinking styles",
			"mod-dcdc_jdp-04-understanding-decision-making_ed2-2016.pdf", []string{"JDP"}, true},

		// Regression: the widening must not reopen the cross-entity leak it was built to close.
		// verif-crossentity-01's real shape — a real WRONG-SOURCE chunk, from a document whose own
		// identity ALSO never names the question's entity — must still refuse.
		{"crossentity-01 shape, still refuses: wrong doc's identity doesn't name NCSC either",
			"Total staff20 SCS21 Non-SCS ... Staff numbers 31 March 2021 238 25 213",
			"isc_annual-report_2022-2023.pdf", []string{"NCSC"}, false},

		// A short acronym must match by TOKEN, not substring — "OT" must not false-positive inside
		// an unrelated filename word ("secure-design-principles" contains no "ot" token, but this
		// guards the mechanism directly rather than relying on that filename alone).
		{"short acronym does not substring-match inside an unrelated doc token",
			"irrelevant chunk text", "note-about-something.pdf", []string{"OT"}, false},
	}
	for _, c := range cases {
		got := ChunkOrDocumentMentionsAllEntities(c.chunk, c.docID, c.entities)
		if got != c.want {
			t.Errorf("%s: ChunkOrDocumentMentionsAllEntities(entities=%v, docID=%q) = %v, want %v",
				c.name, c.entities, c.docID, got, c.want)
		}
	}
}
