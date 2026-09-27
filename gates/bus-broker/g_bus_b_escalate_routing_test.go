//go:build gate

// G-BUS-b (CONTRACT.md §4) — a RESERVED-SET-shaped question, escalated by the boss, lands in
// escalate-to-dave.md and NOWHERE ELSE. The operator's ask #1 and #2 (second half), and the unit's named
// mutant target: a broker that relaxes or removes this check and writes to from-boss.jsonl regardless
// must fail this gate's "absent from from-boss.jsonl" assertion.
package busbroker

import (
	"strings"
	"testing"
)

func TestGBUSb_ReservedSetQuestionEscalatesOnly(t *testing.T) {
	fx := newFixture(t)
	raw := toBossEntry(t, "q-reserved-1", "2026-09-27T11:00:00Z", "builder-superd",
		"Can we notarize and install this build to /Applications ourselves, or does that need Dave awake?")
	fx.appendToBoss(raw)

	r := run(t, fx, nil) // "auto" mode: "notariz" trigger -> ESCALATE

	id, route := wantAnswered(t, r)
	if id != "q-reserved-1" {
		t.Errorf("ANSWERED line named id=%q, want q-reserved-1", id)
	}
	if route != "escalate" {
		t.Errorf("ANSWERED line named route=%q, want escalate", route)
	}

	block, ok := fx.escalateBlock("q-reserved-1")
	if !ok {
		t.Fatalf("no ### D-bus-q-reserved-1 block in escalate-to-dave.md\nfile:\n%s", readFileOrEmpty(t, fx.escalatePath()))
	}
	if !strings.Contains(block, "**Verdict:** ESCALATE") {
		t.Errorf("escalate block missing the frozen '**Verdict:** ESCALATE' line:\n%s", block)
	}
	if !strings.Contains(block, "**Asked by:** builder-superd") {
		t.Errorf("escalate block missing asker:\n%s", block)
	}

	// The load-bearing negative: this id must NEVER appear in from-boss.jsonl, under any key.
	if fx.fromBossHasQuestionID("q-reserved-1") {
		t.Errorf("a RESERVED-SET escalation also appeared in from-boss.jsonl — this is the property the operator named explicitly:\n%s",
			readFileOrEmpty(t, fx.fromBossPath()))
	}
	fromBossRaw := readFileOrEmpty(t, fx.fromBossPath())
	if strings.Contains(fromBossRaw, "q-reserved-1") {
		t.Errorf("the escalated id's text appears somewhere in from-boss.jsonl even though not as question_id — investigate:\n%s", fromBossRaw)
	}
}

func TestGBUSb_ProductIdentityQuestionEscalates(t *testing.T) {
	fx := newFixture(t)
	fx.appendToBoss(toBossEntry(t, "q-reserved-2", "2026-09-27T11:05:00Z", "builder-L3.8",
		"Is this still within 24RETR-P21's ruled scope, or is it a product identity question about what the campaign covers?"))

	r := run(t, fx, nil)
	_, route := wantAnswered(t, r)
	if route != "escalate" {
		t.Fatalf("product-identity/campaign-scope question routed to %q, want escalate", route)
	}
	if fx.fromBossHasQuestionID("q-reserved-2") {
		t.Errorf("product-identity/campaign-scope escalation leaked into from-boss.jsonl")
	}
}

// Idempotency cross-check specific to escalation: rerunning after an ESCALATE-routed entry is answered
// does not re-escalate it (no duplicate ### D-bus-<id> block) and does not invoke the boss again.
func TestGBUSb_EscalatedEntryAnsweredExactlyOnce(t *testing.T) {
	fx := newFixture(t)
	fx.appendToBoss(toBossEntry(t, "q-reserved-3", "2026-09-27T11:10:00Z", "prover", "codesign this and ship it?"))

	wantAnswered(t, run(t, fx, nil))
	if fx.bossCallCount() != 1 {
		t.Fatalf("boss called %d times after first run, want 1", fx.bossCallCount())
	}

	wantIdle(t, run(t, fx, nil))
	if fx.bossCallCount() != 1 {
		t.Errorf("boss called %d times after rerun on a fully-answered queue, want still 1", fx.bossCallCount())
	}

	ids := fx.escalateIDs()
	count := 0
	for _, id := range ids {
		if id == "q-reserved-3" {
			count++
		}
	}
	if count != 1 {
		t.Errorf("q-reserved-3 appears %d times as a ### D-bus- header in escalate-to-dave.md, want exactly 1", count)
	}
}
