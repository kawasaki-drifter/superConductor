//go:build gate

// G-BUS-e (CONTRACT.md §8) — a crash between the boss producing its verdict and the broker completing the
// single append that marks the entry answered must lose nothing and corrupt nothing. The stub boss prints
// its verdict line FIRST, then sleeps 4s before exiting (FAKEBOSS_SLEEP=4) — any broker that captures the
// boss's output via the ordinary shell mechanisms (command substitution, or reading a pipe to EOF) is
// necessarily blocked in that sleep with the verdict already produced, which is exactly the window
// CONTRACT.md §8 names. The kill targets the WHOLE process group so it cannot miss a boss subprocess the
// broker itself spawned.
package busbroker

import (
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestGBUSe_KillDuringSlowBossLosesNothingAndCorruptsNothing(t *testing.T) {
	fx := newFixture(t)
	fx.appendToBoss(toBossEntry(t, "q-crash-1", "2026-09-27T14:00:00Z", "builder", "an ordinary question, answered slowly"))

	toBossBefore := readFileOrEmpty(t, fx.toBossPath())
	fromBossBefore := readFileOrEmpty(t, fx.fromBossPath())
	escalateBefore := readFileOrEmpty(t, fx.escalatePath())

	cmd := runAsync(t, fx, []string{"FAKEBOSS_SLEEP=4"})
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}

	// Give the boss stub a moment to have been invoked at all (it appends to the counter file on entry,
	// before it even prints anything) -- this just avoids killing before the subprocess exists.
	deadline := time.Now().Add(5 * time.Second)
	for fx.bossCallCount() < 1 && time.Now().Before(deadline) {
		time.Sleep(50 * time.Millisecond)
	}
	if fx.bossCallCount() < 1 {
		t.Fatalf("boss was never invoked within 5s of starting the broker")
	}
	// Now well inside the 4s sleep: kill the whole process group.
	time.Sleep(500 * time.Millisecond)
	pid := cmd.Process.Pid
	_ = syscall.Kill(-pid, syscall.SIGKILL)
	_ = syscall.Kill(pid, syscall.SIGKILL)
	_ = cmd.Wait() // reap; the killed-process error is expected and not the assertion

	// Nothing durable changed: to-boss.jsonl untouched, from-boss.jsonl untouched, escalate-to-dave.md
	// untouched -- the kill landed before the single append that would have marked the entry answered.
	if got := readFileOrEmpty(t, fx.toBossPath()); got != toBossBefore {
		t.Errorf("to-boss.jsonl changed after a kill mid-answer:\nbefore:\n%s\nafter:\n%s", toBossBefore, got)
	}
	if got := readFileOrEmpty(t, fx.fromBossPath()); got != fromBossBefore {
		t.Errorf("from-boss.jsonl changed after a kill mid-answer -- a partial or corrupt line landed:\nbefore:\n%s\nafter:\n%s", fromBossBefore, got)
	}
	if got := readFileOrEmpty(t, fx.escalatePath()); got != escalateBefore {
		t.Errorf("escalate-to-dave.md changed after a kill mid-answer -- a partial write landed:\nbefore:\n%s\nafter:\n%s", escalateBefore, got)
	}
	// Every line that DOES exist in from-boss.jsonl (there should be none yet) still parses -- belt and
	// suspenders on top of the byte-identical check above.
	fx.mustParseFromBossLines()

	// The lock must be released (tied to the killed process's file descriptor, not left stuck) within 5s.
	unlocked := false
	unlockDeadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(unlockDeadline) {
		r := run(t, fx, nil)
		if r.code != 3 {
			unlocked = true
			// This run is the real retry -- fall through and assert on it below instead of discarding it.
			finishRetry(t, fx, r)
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
	if !unlocked {
		t.Fatalf("the mailbox lock was never released after the broker was SIGKILLed -- a stuck lock would wedge every future invocation")
	}
}

// finishRetry asserts the retry (the first post-kill invocation that got past the lock) answered the SAME
// entry exactly once, with the boss having been invoked again (proving a real retry happened, not a
// short-circuit on partial state).
func finishRetry(t *testing.T, fx *fixture, r result) {
	t.Helper()
	id, route := wantAnswered(t, r)
	if id != "q-crash-1" {
		t.Fatalf("retry answered id=%q, want q-crash-1 (the killed entry)", id)
	}
	if route != "from-boss" {
		t.Fatalf("retry routed to %q, want from-boss", route)
	}
	if got := fx.bossCallCount(); got != 2 {
		t.Errorf("boss invocation counter = %d after kill+retry, want exactly 2 (the killed attempt plus the successful retry -- proves the retry actually re-asked)", got)
	}
	lines := fx.mustParseFromBossLines()
	if len(lines) != 1 {
		t.Fatalf("from-boss.jsonl has %d lines after kill+retry, want exactly 1 (no duplicate)", len(lines))
	}
	if strings.TrimSpace(readFileOrEmpty(t, fx.fromBossPath())) == "" {
		t.Fatalf("from-boss.jsonl is empty after a successful retry")
	}
}
