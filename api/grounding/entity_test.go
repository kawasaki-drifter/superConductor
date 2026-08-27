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
