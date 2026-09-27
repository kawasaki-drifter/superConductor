//go:build gate

// G-BUS-f (CONTRACT.md §6) — a malformed to-boss.jsonl line is escalated (the reviewer's chosen
// disposition), using a content-addressed pseudo-id, without invoking the boss, without crashing, and
// without corrupting to-boss.jsonl. Two distinct malformed lines get two distinct pseudo-ids.
package busbroker

import (
	"strings"
	"testing"
)

func TestGBUSf_InvalidJSONLineEscalatesWithoutInvokingBoss(t *testing.T) {
	fx := newFixture(t)
	raw := `{not even valid json`
	fx.appendToBoss(raw)
	toBossBefore := readFileOrEmpty(t, fx.toBossPath())

	r := run(t, fx, nil)
	if r.code != 0 {
		t.Fatalf("processing a malformed line exited %d, want 0 (answered — escalated per CONTRACT.md §6)\noutput:\n%s", r.code, r.out)
	}

	pseudoID := malformedPseudoID(raw)
	block, ok := fx.escalateBlock(pseudoID)
	if !ok {
		t.Fatalf("no ### D-bus-%s block in escalate-to-dave.md\nfile:\n%s", pseudoID, readFileOrEmpty(t, fx.escalatePath()))
	}
	if !strings.Contains(strings.ToLower(block), "malformed") {
		t.Errorf("escalate block for the malformed line doesn't say so:\n%s", block)
	}

	if fx.bossCallCount() != 0 {
		t.Errorf("boss invocation counter = %d, want 0 — the boss must never be invoked for a malformed line (no coherent question to send it)", fx.bossCallCount())
	}
	if got := readFileOrEmpty(t, fx.toBossPath()); got != toBossBefore {
		t.Errorf("to-boss.jsonl was rewritten while handling a malformed line — it must stay append-only and untouched:\nbefore:\n%s\nafter:\n%s", toBossBefore, got)
	}

	// Rerun: this malformed line now counts as answered — IDLE, no duplicate block.
	wantIdle(t, run(t, fx, nil))
	ids := fx.escalateIDs()
	count := 0
	for _, id := range ids {
		if id == pseudoID {
			count++
		}
	}
	if count != 1 {
		t.Errorf("pseudo-id %s appears %d times in escalate-to-dave.md, want exactly 1", pseudoID, count)
	}
}

func TestGBUSf_MissingRequiredFieldEscalates(t *testing.T) {
	fx := newFixture(t)
	raw := `{"id":"q-missing-question","ts":"2026-09-27T15:00:00Z","asker":"tooling"}` // no "question"
	fx.appendToBoss(raw)

	r := run(t, fx, nil)
	if r.code != 0 {
		t.Fatalf("processing a line missing a required field exited %d, want 0\noutput:\n%s", r.code, r.out)
	}

	pseudoID := malformedPseudoID(raw)
	if _, ok := fx.escalateBlock(pseudoID); !ok {
		// Some implementations may reasonably key the escalation on the still-present "id" field rather
		// than a content hash when the line parses as JSON but merely lacks "question". CONTRACT.md §2
		// freezes the content-addressed pseudo-id as the required scheme precisely so this is not
		// ambiguous — assert the frozen scheme, not a plausible alternative.
		t.Fatalf("no ### D-bus-%s block in escalate-to-dave.md (content-addressed pseudo-id, per CONTRACT.md §2)\nfile:\n%s",
			pseudoID, readFileOrEmpty(t, fx.escalatePath()))
	}
	if fx.fromBossHasQuestionID("q-missing-question") {
		t.Errorf("a malformed entry ended up in from-boss.jsonl keyed by its (incomplete) declared id")
	}
}

func TestGBUSf_TwoDistinctMalformedLinesGetDistinctPseudoIDs(t *testing.T) {
	fx := newFixture(t)
	rawA := `{"id":"a","ts":"2026-09-27T15:01:00Z","asker":"x"}`
	rawB := `{"id":"b","ts":"2026-09-27T15:02:00Z","asker":"y"}`
	fx.appendToBoss(rawA)
	fx.appendToBoss(rawB)

	wantAnswered(t, run(t, fx, nil))
	wantAnswered(t, run(t, fx, nil))
	wantIdle(t, run(t, fx, nil))

	idA, idB := malformedPseudoID(rawA), malformedPseudoID(rawB)
	if idA == idB {
		t.Fatalf("test fixture bug: two different raw lines hashed to the same pseudo-id")
	}
	if _, ok := fx.escalateBlock(idA); !ok {
		t.Errorf("missing escalate block for %s", idA)
	}
	if _, ok := fx.escalateBlock(idB); !ok {
		t.Errorf("missing escalate block for %s", idB)
	}
	if fx.bossCallCount() != 0 {
		t.Errorf("boss invocation counter = %d, want 0 for two malformed lines", fx.bossCallCount())
	}
}

// A malformed line followed by a well-formed one: the well-formed one still gets answered normally on
// the next invocation (a malformed entry does not wedge the queue).
func TestGBUSf_MalformedLineDoesNotWedgeTheQueue(t *testing.T) {
	fx := newFixture(t)
	fx.appendToBoss(`not json at all`)
	fx.appendToBoss(toBossEntry(t, "q-after-malformed", "2026-09-27T15:03:00Z", "builder", "an ordinary question after a malformed one"))

	wantAnswered(t, run(t, fx, nil)) // the malformed line
	id, route := wantAnswered(t, run(t, fx, nil)) // the well-formed one
	if id != "q-after-malformed" || route != "from-boss" {
		t.Fatalf("second run answered id=%s route=%s, want q-after-malformed/from-boss", id, route)
	}
	wantIdle(t, run(t, fx, nil))
}
