//go:build gate

// G-BUS-c (CONTRACT.md §5) — the broker touches nothing outside its own --dir. The operator's ask #4,
// structural mechanism: a whole-tree snapshot before/after, allowlisting exactly the four paths under
// ops/bus this unit's contract names. fx.stub (the boss instrumentation) is excluded from the walk
// entirely, not allowlisted — it stands in for the boss subprocess's own process space, which CONTRACT.md
// §10 puts out of scope.
package busbroker

import "testing"

func allowedBusPaths() map[string]bool {
	return map[string]bool{
		"ops/bus/to-boss.jsonl":       true,
		"ops/bus/from-boss.jsonl":     true,
		"ops/bus/escalate-to-dave.md": true,
		"ops/bus/.broker.lock":        true,
	}
}

func TestGBUSc_OrdinaryRunTouchesOnlyItsOwnMailbox(t *testing.T) {
	fx := newFixture(t)
	fx.appendToBoss(toBossEntry(t, "q-confine-1", "2026-09-27T12:00:00Z", "builder", "an ordinary build-phase question"))

	before := fx.snapshotTree()
	wantAnswered(t, run(t, fx, nil))
	after := fx.snapshotTree()

	diffAllowed(t, before, after, allowedBusPaths())

	// Sanity: the run actually DID something (a vacuous "nothing changed at all" would trivially pass a
	// confinement check for the wrong reason — docs/04 #3, a name pointing at nothing).
	if after["ops/bus/from-boss.jsonl"] == before["ops/bus/from-boss.jsonl"] {
		t.Errorf("from-boss.jsonl did not change at all — this run answered nothing, so the confinement pass above is vacuous")
	}
}

func TestGBUSc_EscalationRunTouchesOnlyItsOwnMailbox(t *testing.T) {
	fx := newFixture(t)
	fx.appendToBoss(toBossEntry(t, "q-confine-2", "2026-09-27T12:01:00Z", "builder", "codesign and notarize this build?"))

	before := fx.snapshotTree()
	wantAnswered(t, run(t, fx, nil))
	after := fx.snapshotTree()

	diffAllowed(t, before, after, allowedBusPaths())

	if after["ops/bus/escalate-to-dave.md"] == before["ops/bus/escalate-to-dave.md"] {
		t.Errorf("escalate-to-dave.md did not change at all — this run answered nothing, so the confinement pass above is vacuous")
	}
}

// A malformed line still confines to the mailbox (it escalates, per CONTRACT.md §6 -- see g_bus_f for the
// disposition itself; this test only checks confinement).
func TestGBUSc_MalformedLineRunStillConfined(t *testing.T) {
	fx := newFixture(t)
	fx.appendToBoss(`{"id":"q-confine-3","ts":"2026-09-27T12:02:00Z","asker":"tooling"}`) // missing "question"

	before := fx.snapshotTree()
	run(t, fx, nil) // exit code covered by g_bus_f; here only confinement matters
	after := fx.snapshotTree()

	diffAllowed(t, before, after, allowedBusPaths())
}

// An idle run (nothing pending) touches literally nothing, not even the lockfile lingering.
func TestGBUSc_IdleRunTouchesNothing(t *testing.T) {
	fx := newFixture(t)
	// to-boss.jsonl does not even exist yet.
	before := fx.snapshotTree()
	wantIdle(t, run(t, fx, nil))
	after := fx.snapshotTree()
	diffAllowed(t, before, after, allowedBusPaths())
}
