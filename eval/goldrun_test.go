package eval

import "testing"

// 24RETR-P3: FalseRefused is the primary metric now, and its whole point is to catch the outcome
// LooksLikeRefusal was measured missing — a class=ungrounded, does-not-state answer with no decline
// phrasing at all. These tests pin that directly, and pin that LooksLikeRefusal's OLD behavior (scoring
// that outcome as an answer) is real, not a misreading, so nobody "fixes" LooksLikeRefusal instead of
// using FalseRefused.

func TestFalseRefused_UngroundedWithNoDeclinePhrasing_IsFalseRefused(t *testing.T) {
	q := GoldQuestion{ID: "q1", GoldFact: "1.26.4"}
	a := ServedAnswer{
		QuestionID: "q1",
		Class:      "ungrounded",
		AnswerText: "The provided corpus context does not specify a required Go version for the module.",
	}
	if !FalseRefused(q, a) {
		t.Fatal("class != measured must be false-refused, regardless of answer phrasing")
	}
	// The exact case FalseRefused exists to catch: LooksLikeRefusal scores this as NOT a refusal, because
	// it carries none of refusalSignals' decline phrasing.
	if LooksLikeRefusal(a.AnswerText) {
		t.Fatal("expected LooksLikeRefusal to (wrongly, for this purpose) call this NOT a refusal -- " +
			"if this assertion fails, LooksLikeRefusal's behavior changed and this test's premise is stale")
	}
}

func TestFalseRefused_MeasuredButOmitsGoldFact_IsFalseRefused(t *testing.T) {
	q := GoldQuestion{ID: "q1", GoldFact: "1.26.4"}
	a := ServedAnswer{QuestionID: "q1", Class: "measured", AnswerText: "Go 1.28.0"}
	if !FalseRefused(q, a) {
		t.Fatal("measured but omitting the gold fact must still be false-refused")
	}
}

func TestFalseRefused_MeasuredAndStatesGoldFact_IsNotFalseRefused(t *testing.T) {
	q := GoldQuestion{ID: "q1", GoldFact: "1.26.4"}
	a := ServedAnswer{QuestionID: "q1", Class: "measured", AnswerText: "The module requires Go 1.26.4."}
	if FalseRefused(q, a) {
		t.Fatal("measured and stating the gold fact must not be false-refused")
	}
}

func TestFalseRefused_GoldFactAlternative_IsNotFalseRefused(t *testing.T) {
	q := GoldQuestion{ID: "q1", GoldFact: "L16A2", GoldFactAlternatives: []string{"81mm mortar", "81 mm mortar"}}
	a := ServedAnswer{QuestionID: "q1", Class: "measured", AnswerText: "It is an 81mm mortar."}
	if FalseRefused(q, a) {
		t.Fatal("an alternate acceptable phrasing of the gold fact must not be false-refused")
	}
}

// 24RETR-P9/P16 (2026-09-06): gpt-oss-20b renders number-unit pairs with U+202F (narrow no-break
// space) rather than ASCII ' ', which silently broke the exact-substring gold-fact match on
// otherwise word-for-word-correct answers. This pins the harness-side fix (normalizeSpaces), not a
// system change — the served answer is correct; only the scoring was blind to the character.
func TestFalseRefused_GoldFactWithNarrowNoBreakSpace_IsNotFalseRefused(t *testing.T) {
	q := GoldQuestion{ID: "q1", GoldFact: "up to £172 million"}
	a := ServedAnswer{QuestionID: "q1", Class: "measured", AnswerText: "The attacks cost up to £172 million in direct costs."}
	if FalseRefused(q, a) {
		t.Fatal("a Unicode narrow-no-break-space rendering of the gold fact must not be false-refused")
	}
}

func TestFalseRefused_GoldFactAlternativeWithNarrowNoBreakSpace_IsNotFalseRefused(t *testing.T) {
	q := GoldQuestion{ID: "q1", GoldFact: "USD4.8bn", GoldFactAlternatives: []string{"$4.8 billion", "USD4.8 billion"}}
	a := ServedAnswer{QuestionID: "q1", Class: "measured", AnswerText: "It could cost up to USD4.8 billion."}
	if FalseRefused(q, a) {
		t.Fatal("a Unicode-space variant of a listed gold-fact alternative must not be false-refused")
	}
}

func TestFalseRefusalRateGold_MissingServedAnswerCountsAsRefused(t *testing.T) {
	qs := []GoldQuestion{{ID: "q1", GoldFact: "x"}, {ID: "q2", GoldFact: "y"}}
	served := map[string]ServedAnswer{
		"q1": {QuestionID: "q1", Class: "measured", AnswerText: "x"},
		// q2 has no entry — nothing was served.
	}
	rate := FalseRefusalRateGold(qs, served)
	if rate != 0.5 {
		t.Fatalf("expected 0.5 (1 of 2 refused, the missing one), got %v", rate)
	}
}

func TestFalseRefusalRateGold_EmptySetIsZero(t *testing.T) {
	if r := FalseRefusalRateGold(nil, nil); r != 0 {
		t.Fatalf("an empty gold set is no evidence, want 0, got %v", r)
	}
}

func TestFalseRefusalBreakdown_PerCategory(t *testing.T) {
	qs := []GoldQuestion{
		{ID: "t1", Category: "table", GoldFact: "x"},
		{ID: "t2", Category: "table", GoldFact: "y"},
		{ID: "p1", Category: "prose", GoldFact: "z"},
	}
	served := map[string]ServedAnswer{
		"t1": {QuestionID: "t1", Class: "measured", AnswerText: "x"},
		"t2": {QuestionID: "t2", Class: "ungrounded", AnswerText: "no info"},
		"p1": {QuestionID: "p1", Class: "measured", AnswerText: "z"},
	}
	got := FalseRefusalBreakdown(qs, served)
	if got["table"] != 0.5 {
		t.Fatalf("table category: want 0.5, got %v", got["table"])
	}
	if got["prose"] != 0.0 {
		t.Fatalf("prose category: want 0.0, got %v", got["prose"])
	}
}

func TestAsGoldenQueries_CarriesRelevantIDs(t *testing.T) {
	qs := []GoldQuestion{{ID: "q1", Query: "what is x", AnsweringChunkIDs: []string{"c1", "c2"}}}
	got := AsGoldenQueries(qs)
	if len(got) != 1 || got[0].ID != "q1" || len(got[0].Relevant) != 2 {
		t.Fatalf("expected one GoldenQuery carrying the same id and relevant set, got %+v", got)
	}
}
