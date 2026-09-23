//go:build gate

// G-EV7 (CONTRACT.md §9) — its own process, not the lane's session. The runner returns promptly (a STARTED
// line, exit 0) before the registered script has necessarily finished, and killing the process
// `scripts/eval-run.sh` itself spawned does not kill the detached eval — exactly "killing the starting
// shell," the failure mode `docs/design/eval-runner.md` names as HOLE-1's likely cause.
package evalrunner

import (
	"bufio"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func slowEntry(fx *fixture) {
	fx.setResident(map[string]string{"gpt-oss:20b": "sha-abc123"})
	fx.registerAndCommit([]registryEntry{{
		ID: "slow", Script: "eval/scripts/sleep8.py", InputSet: "eval/goldset/basic.json",
		Models: []string{"gpt-oss:20b"},
	}})
}

func TestGEV7_ReturnsPromptlyDespiteSlowEval(t *testing.T) {
	fx := newFixture(t)
	slowEntry(fx)
	start := time.Now()
	r := run(t, fx, nil, "--eval", "slow", "--out", "ops/ev7-evidence/a.txt")
	elapsed := time.Since(start)
	wantStarted(t, r)
	if elapsed > 3*time.Second {
		t.Errorf("scripts/eval-run.sh took %s to return for an 8s eval — it is waiting on the eval itself, not detaching it", elapsed)
	}
}

func TestGEV7_SurvivesKillingStartingProcess(t *testing.T) {
	fx := newFixture(t)
	slowEntry(fx)
	cmd := runAsync(t, fx, nil, "--eval", "slow", "--out", "ops/ev7-evidence/b.txt")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	sawStarted := false
	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		if startedRe.MatchString(strings.TrimRight(scanner.Text(), "\r")) {
			sawStarted = true
			break
		}
	}
	if !sawStarted {
		t.Fatalf("no EVAL-RUN: STARTED line seen before the process's stdout closed")
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatalf("could not kill the starting process: %v", err)
	}
	_ = cmd.Wait() // reap; the killed-process error is expected and not the assertion

	evidence, ok := waitForFinished(filepath.Join(fx.root, "ops/ev7-evidence/b.txt"), 20*time.Second)
	if !ok {
		t.Fatalf("the eval did not survive scripts/eval-run.sh itself being killed — evidence never finished")
	}
	if !strings.Contains(evidence, "RESULT slept") {
		t.Errorf("finished evidence is missing the eval's own output:\n%s", evidence)
	}
}

// TestGEV7_SurvivesGroupKill (24EVAL-P3, CONTRACT.md §9(c)) — the axis §9(b) names but does not test: a
// SIGKILL to the WHOLE PROCESS GROUP the starting `scripts/eval-run.sh` heads, the same mechanism this
// codebase's own services/sandbox.killGroup uses for ordinary job teardown, and the shape a real session
// watchdog is plausible to use (docs/design/eval-runner.md's EV7 prose claims survival of "the session
// watchdog", not merely of a single-PID kill of the starting shell). The starting process is put in its
// OWN process group (Setpgid) so this test's kill cannot reach the Go test binary itself.
func TestGEV7_SurvivesGroupKill(t *testing.T) {
	fx := newFixture(t)
	slowEntry(fx)
	cmd := runAsync(t, fx, nil, "--eval", "slow", "--out", "ops/ev7-evidence/d.txt")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	sawStarted := false
	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		if startedRe.MatchString(strings.TrimRight(scanner.Text(), "\r")) {
			sawStarted = true
			break
		}
	}
	if !sawStarted {
		t.Fatalf("no EVAL-RUN: STARTED line seen before the process's stdout closed")
	}
	// Mirrors services/sandbox.killGroup exactly: SIGKILL the negative pid (the whole group), then the pid.
	pid := cmd.Process.Pid
	_ = syscall.Kill(-pid, syscall.SIGKILL)
	_ = syscall.Kill(pid, syscall.SIGKILL)
	_ = cmd.Wait() // reap; the killed-process error is expected and not the assertion

	evidence, ok := waitForFinished(filepath.Join(fx.root, "ops/ev7-evidence/d.txt"), 20*time.Second)
	if !ok {
		t.Fatalf("the eval did not survive a process-group-wide kill of scripts/eval-run.sh — EV7 as built " +
			"detaches from the single starting PID (CONTRACT.md §9(b)'s own narrower, tested scope) but not " +
			"from that PID's process group, which is what a session-watchdog kill is plausible to signal " +
			"(24EVAL-P3)")
		return
	}
	if !strings.Contains(evidence, "RESULT slept") {
		t.Errorf("finished evidence is missing the eval's own output:\n%s", evidence)
	}
}

// Control: the SAME completion is reached with no kill at all — survival isn't a coincidence of a
// differently-shaped run.
func TestGEV7_UnkilledConvergesControl(t *testing.T) {
	fx := newFixture(t)
	slowEntry(fx)
	r := run(t, fx, nil, "--eval", "slow", "--out", "ops/ev7-evidence/c.txt")
	wantStarted(t, r)
	evidence, ok := waitForFinished(filepath.Join(fx.root, "ops/ev7-evidence/c.txt"), 20*time.Second)
	if !ok {
		t.Fatalf("an unkilled run never finished")
	}
	if !strings.Contains(evidence, "RESULT slept") {
		t.Errorf("finished evidence is missing the eval's own output:\n%s", evidence)
	}
}
