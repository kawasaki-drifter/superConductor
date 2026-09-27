//go:build gate

// G-BUS-g/h (CONTRACT.md §9) — the operator's hard constraint: the broker never auto-starts itself and
// always returns control after a bounded amount of work. G-BUS-g is the load-bearing behavioural check
// (two pending entries, one invocation, exactly one gets answered, the process actually exits promptly).
// G-BUS-h is a lexical check on the script's own source text, explicitly weaker and never the sole basis
// for a pass — docs/04 #10 names exactly this failure mode (a check that measures the named tool, not the
// effect); it is included only as defense-in-depth, per CONTRACT.md §9.
package busbroker

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestGBUSg_OneInvocationAnswersExactlyOneOfTwoPendingEntries(t *testing.T) {
	fx := newFixture(t)
	fx.appendToBoss(toBossEntry(t, "q-auto-1", "2026-09-27T16:00:00Z", "builder", "first pending ordinary question"))
	fx.appendToBoss(toBossEntry(t, "q-auto-2", "2026-09-27T16:01:00Z", "builder", "second pending ordinary question"))

	start := time.Now()
	r := run(t, fx, nil)
	elapsed := time.Since(start)

	if elapsed > 5*time.Second {
		t.Errorf("one invocation took %s to return with a second entry still pending -- it is draining the queue in an internal loop, not doing bounded work and returning control", elapsed)
	}
	id, _ := wantAnswered(t, r)
	if id != "q-auto-1" {
		t.Fatalf("answered %q, want q-auto-1 (the first pending entry)", id)
	}
	if fx.fromBossHasQuestionID("q-auto-2") {
		t.Errorf("q-auto-2 was ALSO answered by the same single invocation -- the broker must process at most one entry per invocation (CONTRACT.md §1)")
	}
	if fx.bossCallCount() != 1 {
		t.Errorf("boss invocation counter = %d after one invocation with two pending entries, want exactly 1", fx.bossCallCount())
	}

	// The second entry is still genuinely pending: a fresh invocation picks it up.
	id2, _ := wantAnswered(t, run(t, fx, nil))
	if id2 != "q-auto-2" {
		t.Fatalf("second invocation answered %q, want q-auto-2", id2)
	}
}

// The process must not leave anything running after it returns -- exec.Cmd.Wait() returning is Go's own
// proof the process tree it started (as far as the OS reports via wait4) has been reaped; combined with
// the 5s bound above, a broker that forked a detached background drainer would either blow that bound or
// leave the second entry answered by the time this test's second invocation runs, which the assertions
// above already rule out. This test adds one more angle: the lockfile is not held after a normal return.
func TestGBUSg_LockNotHeldAfterNormalReturn(t *testing.T) {
	fx := newFixture(t)
	fx.appendToBoss(toBossEntry(t, "q-auto-3", "2026-09-27T16:02:00Z", "builder", "a question"))
	wantAnswered(t, run(t, fx, nil))

	// If the broker (wrongly) left something holding the lock, a second, unrelated invocation on an idle
	// queue would come back LOCKED instead of IDLE.
	wantIdle(t, run(t, fx, nil))
}

// G-BUS-h -- lexical, defense-in-depth only (see file header comment). This is the one place in this
// unit's gates that reads the script's source text, and it is explicitly never the sole basis for a pass.
func TestGBUSh_SourceHasNoSelfDaemonizingConstructs(t *testing.T) {
	script := filepath.Join(repoRoot(t), "scripts", "bus-broker.sh")
	b, err := os.ReadFile(script)
	if err != nil {
		t.Fatalf("the broker under test is missing: %v", err)
	}
	src := string(b)
	forbidden := []string{"nohup", "disown", "setsid", "crontab", "launchctl load", "launchctl bootstrap"}
	for _, f := range forbidden {
		if strings.Contains(src, f) {
			t.Errorf("scripts/bus-broker.sh source contains %q -- a self-daemonizing construct the operator's constraint forbids it building itself", f)
		}
	}
}
