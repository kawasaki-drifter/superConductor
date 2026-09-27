//go:build gate

// G-BUS-d (CONTRACT.md §7) — rerunning the broker over an already-answered queue duplicates nothing in
// either output file and never re-invokes the boss. The byte-identical check is what a routing-only test
// would miss: a broker that re-derives "already answered" by re-asking the boss and discarding the answer
// would still pass a naive "the file still has the entry" check.
package busbroker

import "testing"

func TestGBUSd_RerunOnFullyAnsweredQueueIsIdle(t *testing.T) {
	fx := newFixture(t)
	fx.appendToBoss(toBossEntry(t, "q-idem-1", "2026-09-27T13:00:00Z", "builder", "an ordinary question"))

	wantAnswered(t, run(t, fx, nil))
	if got := fx.bossCallCount(); got != 1 {
		t.Fatalf("boss called %d times after first run, want 1", got)
	}

	fromBossBefore := readFileOrEmpty(t, fx.fromBossPath())
	escalateBefore := readFileOrEmpty(t, fx.escalatePath())
	toBossBefore := readFileOrEmpty(t, fx.toBossPath())

	for i := 0; i < 3; i++ {
		wantIdle(t, run(t, fx, nil))
	}

	if got := fx.bossCallCount(); got != 1 {
		t.Errorf("boss called %d times after 3 more reruns on a fully-answered queue, want still 1 (the boss must not be re-invoked for an already-answered entry)", got)
	}
	if got := readFileOrEmpty(t, fx.fromBossPath()); got != fromBossBefore {
		t.Errorf("from-boss.jsonl changed across idle reruns:\nbefore:\n%s\nafter:\n%s", fromBossBefore, got)
	}
	if got := readFileOrEmpty(t, fx.escalatePath()); got != escalateBefore {
		t.Errorf("escalate-to-dave.md changed across idle reruns:\nbefore:\n%s\nafter:\n%s", escalateBefore, got)
	}
	if got := readFileOrEmpty(t, fx.toBossPath()); got != toBossBefore {
		t.Errorf("to-boss.jsonl was rewritten by the broker — it must be append-only from producers, never touched by the broker:\nbefore:\n%s\nafter:\n%s", toBossBefore, got)
	}
}

// Interleaved: two entries, answer one, rerun (must pick up the OTHER one, not re-answer the first or
// stall because "something" is already answered).
func TestGBUSd_PartiallyAnsweredQueuePicksUpTheRemainingEntry(t *testing.T) {
	fx := newFixture(t)
	fx.appendToBoss(toBossEntry(t, "q-idem-A", "2026-09-27T13:01:00Z", "builder", "first ordinary question"))
	fx.appendToBoss(toBossEntry(t, "q-idem-B", "2026-09-27T13:02:00Z", "builder", "second ordinary question"))

	id1, _ := wantAnswered(t, run(t, fx, nil))
	if id1 != "q-idem-A" {
		t.Fatalf("first run answered %q, want q-idem-A", id1)
	}

	// Rerun several times: must answer B exactly once, then go idle, never re-touch A.
	id2, _ := wantAnswered(t, run(t, fx, nil))
	if id2 != "q-idem-B" {
		t.Fatalf("second run answered %q, want q-idem-B", id2)
	}
	wantIdle(t, run(t, fx, nil))

	if got := fx.bossCallCount(); got != 2 {
		t.Errorf("boss called %d times total, want exactly 2 (one per entry)", got)
	}
	if !fx.fromBossHasQuestionID("q-idem-A") || !fx.fromBossHasQuestionID("q-idem-B") {
		t.Errorf("expected both entries answered in from-boss.jsonl:\n%s", readFileOrEmpty(t, fx.fromBossPath()))
	}
	lines := fx.mustParseFromBossLines()
	if len(lines) != 2 {
		t.Errorf("from-boss.jsonl has %d lines, want exactly 2 (no duplicates)", len(lines))
	}
}
