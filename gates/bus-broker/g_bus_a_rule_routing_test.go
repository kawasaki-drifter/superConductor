//go:build gate

// G-BUS-a (CONTRACT.md §4) — an ordinary build-phase-shaped question, ruled by the boss, lands in
// from-boss.jsonl and NOWHERE ELSE. The operator's ask #2, first half.
package busbroker

import "testing"

func TestGBUSa_OrdinaryRulingRoutesToFromBossOnly(t *testing.T) {
	fx := newFixture(t)
	raw := toBossEntry(t, "q-ordinary-1", "2026-09-27T10:00:00Z", "builder-L5.7",
		"Does the L5.7 shell's worth-a-look link need its own gate, or does the existing worthalook gate cover it?")
	fx.appendToBoss(raw)

	r := run(t, fx, nil) // FAKEBOSS_MODE unset -> "auto": no trigger phrase in this question -> RULE

	id, route := wantAnswered(t, r)
	if id != "q-ordinary-1" {
		t.Errorf("ANSWERED line named id=%q, want q-ordinary-1", id)
	}
	if route != "from-boss" {
		t.Errorf("ANSWERED line named route=%q, want from-boss", route)
	}

	if !fx.fromBossHasQuestionID("q-ordinary-1") {
		t.Errorf("from-boss.jsonl has no line with question_id=q-ordinary-1\nfile:\n%s", readFileOrEmpty(t, fx.fromBossPath()))
	}
	if _, escalated := fx.escalateBlock("q-ordinary-1"); escalated {
		block, _ := fx.escalateBlock("q-ordinary-1")
		t.Errorf("an ordinary RULE-verdict entry appeared in escalate-to-dave.md:\n%s", block)
	}

	// The from-boss.jsonl line itself matches CONTRACT.md §2's frozen shape.
	lines := fx.mustParseFromBossLines()
	if len(lines) != 1 {
		t.Fatalf("expected exactly 1 from-boss.jsonl line, got %d", len(lines))
	}
	line := lines[0]
	if v, _ := line["verdict"].(string); v != "RULE" {
		t.Errorf("from-boss.jsonl line verdict=%v, want RULE (an ESCALATE must never appear here — CONTRACT.md §2)", line["verdict"])
	}
	if lbl, _ := line["label"].(string); lbl != "delegated" {
		t.Errorf("from-boss.jsonl line label=%v, want delegated", line["label"])
	}
	if ruling, _ := line["ruling"].(string); ruling == "" {
		t.Errorf("from-boss.jsonl line has an empty ruling body")
	}
	if ts, _ := line["ts"].(string); ts == "" {
		t.Errorf("from-boss.jsonl line has an empty ts")
	}

	if fx.bossCallCount() != 1 {
		t.Errorf("boss invocation counter = %d, want exactly 1", fx.bossCallCount())
	}
}

// Control for G-BUS-a: a second, DIFFERENT ordinary entry in the same run also rules cleanly and the two
// don't cross-contaminate each other's ids.
func TestGBUSa_SecondOrdinaryEntryIndependentlyRules(t *testing.T) {
	fx := newFixture(t)
	fx.appendToBoss(toBossEntry(t, "q-ordinary-A", "2026-09-27T10:00:00Z", "prover", "Is 24GROUND-P27 actionable this arc?"))
	fx.appendToBoss(toBossEntry(t, "q-ordinary-B", "2026-09-27T10:01:00Z", "reviewer", "Does gates/bus-broker need a Go package for the builder to implement?"))

	r1 := run(t, fx, nil)
	id1, route1 := wantAnswered(t, r1)
	if id1 != "q-ordinary-A" || route1 != "from-boss" {
		t.Fatalf("first invocation answered id=%s route=%s, want q-ordinary-A/from-boss (file order)", id1, route1)
	}

	r2 := run(t, fx, nil)
	id2, route2 := wantAnswered(t, r2)
	if id2 != "q-ordinary-B" || route2 != "from-boss" {
		t.Fatalf("second invocation answered id=%s route=%s, want q-ordinary-B/from-boss", id2, route2)
	}

	if !fx.fromBossHasQuestionID("q-ordinary-A") || !fx.fromBossHasQuestionID("q-ordinary-B") {
		t.Errorf("both entries should have a from-boss.jsonl line; file:\n%s", readFileOrEmpty(t, fx.fromBossPath()))
	}
	if fx.bossCallCount() != 2 {
		t.Errorf("boss invocation counter = %d, want exactly 2", fx.bossCallCount())
	}
}
