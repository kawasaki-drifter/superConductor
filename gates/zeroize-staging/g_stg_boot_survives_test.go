//go:build gate

// G-STG-m — THE APPLIANCE STILL COMES UP. Reviewer-authored 2026-07-30 against OPEN-FINDINGS 24STAGE-P5 (HIGH,
// prover pass 40), BEFORE any fix exists. See CONTRACT.md §9; this file does not restate it.
//
// This is the WORST of the row's two measured outcomes and the only one no importable-layer gate can see.
// MEASURED on the shipped binary (prover pass 40): with an artefact whose apparent size exceeds the allocator in
// the staging dir, `scd` dies at main.go:120 — before the registry, before /v1/status, BEFORE IT BINDS. Run dir
// empty, no `address` file, the artefact untouched. Under `superd`'s launchd KeepAlive that is a PERMANENT CRASH
// LOOP with the mission plaintext still readable, and it is self-sustaining in the exact way that matters: **the
// one artefact that kills the process is the one the process would have had to destroy to stop killing itself.**
//
// It is also precisely the outcome the comment ELEVEN LINES ABOVE that call claims to have avoided:
//
//	"It is deliberately NOT log.Fatalf: a refusal to boot does not destroy the survivor either, and it
//	 converts a leak into an appliance that can never come up — the worse version."
//
// The builder made that decision explicitly (TODO-24STAGE D3 / H-stg-2) and it is the right one. What nothing
// noticed is that a PANIC in the sweep is a log.Fatalf reached by another route, so the property that comment
// asserts was never observed by anything — G-STG-e boots the binary and asks whether the plaintext is GONE,
// which is scale-invariant, and G-STG-i's helper treats a daemon that does not come up as a LOG LINE because a
// configuration refusal is in-contract there. Both are right about their own rows and neither can see this.
//
// SO THE SKIP DISCIPLINE IS THIS GATE'S WHOLE DESIGN PROBLEM, and it is stated out loud because getting it
// wrong would be a false green over the defect itself: "the daemon did not come up" is EXACTLY what the defect
// looks like, and it is also what a host with no hdiutil looks like (the sealed boot needs a RAM scratch). A
// gate that skipped on "not up" would skip on the finding. So the host is certified FIRST, by an identical boot
// over an ORDINARY staging directory: if the control does not come up, the host is unfit and the gate skips
// having asserted nothing. If the control comes up and the subject does not, the difference between the two runs
// is one artefact, and that is a finding rather than a host.
package staging

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// stgBootOutcome is what happened to the daemon, with UP and DIED kept apart — the distinction this gate turns
// on and the one an exit code alone does not make (a daemon that never binds and one that dies both fail to
// write an `address` file).
type stgBootOutcome struct {
	up       bool   // it wrote its address AND token: it is serving
	exited   bool   // the process left before we stopped it
	waitErr  error  // why it left, when it left on its own
	logTxt   string // everything it said
	elapsed  time.Duration
	binPanic bool // its log carries a Go panic
}

// stgBootWithStaging boots the real scd against a staging dir and reports the outcome. It builds the binary
// itself rather than sharing G-STG-e's or G-STG-i's boot: both of those SIGTERM at the first answer and one of
// them fails the test on a build error with its own gate's name, and this gate needs to distinguish a daemon
// that DIED from one that merely has not bound yet — which neither of them returns.
func stgBootWithStaging(t *testing.T, dir, stagingDir, bin string) stgBootOutcome {
	t.Helper()
	root := stgRepoRoot(t)
	runDir := filepath.Join(dir, "run")
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		t.Fatal(err)
	}
	keyPath := filepath.Join(dir, "mission.key")
	key := make([]byte, 48)
	for i := range key {
		key[i] = byte(i*13 + 7)
	}
	if err := os.WriteFile(keyPath, key, 0o600); err != nil {
		t.Fatal(err)
	}

	// The same posture the finding is bound to and G-STG-e uses: the staging flag AND a sealed mission.
	cmd := exec.Command(bin,
		"--run-dir", runDir,
		"--provision-staging-dir", stagingDir,
		"--mission-key-file", keyPath,
		"--mission-id", "g-stg-m")
	cmd.Dir = root
	logPath := filepath.Join(dir, "scd.log")
	logf, _ := os.Create(logPath)
	cmd.Stdout, cmd.Stderr = logf, logf
	if err := cmd.Start(); err != nil {
		t.Fatalf("G-STG-m: start scd: %v", err)
	}

	var out stgBootOutcome
	start := time.Now()
	exited := make(chan error, 1)
	go func() { _, err := cmd.Process.Wait(); exited <- err }()

	deadline := time.After(45 * time.Second)
poll:
	for {
		a, e1 := os.ReadFile(filepath.Join(runDir, "address"))
		tk, e2 := os.ReadFile(filepath.Join(runDir, "token"))
		if e1 == nil && e2 == nil && len(a) > 0 && len(tk) > 0 {
			out.up = true
			break poll
		}
		select {
		case werr := <-exited:
			out.exited, out.waitErr = true, werr
			break poll
		case <-deadline:
			break poll
		case <-time.After(100 * time.Millisecond):
		}
	}
	out.elapsed = time.Since(start)

	if !out.exited {
		_ = cmd.Process.Signal(syscall.SIGTERM)
		select {
		case <-exited:
		case <-time.After(10 * time.Second):
			_ = cmd.Process.Kill()
			<-exited
		}
	}
	b, _ := os.ReadFile(logPath)
	out.logTxt = string(b)
	out.binPanic = strings.Contains(out.logTxt, "panic:") || strings.Contains(out.logTxt, "goroutine 1 [running]")
	return out
}

func TestG_STG_m_TheBootSweepCannotStopTheApplianceComingUp(t *testing.T) {
	root := stgRepoRoot(t)
	buildDir := t.TempDir()
	bin := filepath.Join(buildDir, "scd")
	build := exec.Command("go", "build", "-tags", "gate", "-o", bin, "./cmd/scd")
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("G-STG-m: build scd: %v\n%s", err, out)
	}

	// ---- THE CONTROL, and it is what makes the subject unskippable: an ORDINARY staging dir ---------------
	controlDir := t.TempDir()
	controlStaging := filepath.Join(controlDir, "staging")
	plantCorpusAt(t, filepath.Join(controlStaging, "corpus.db"))
	control := stgBootWithStaging(t, controlDir, controlStaging, bin)
	if !control.up {
		t.Skipf("G-STG-m: the sealed daemon did not come up over an ORDINARY staging directory either "+
			"(exited=%v err=%v after %s), so this host cannot express the property — it needs macOS hdiutil "+
			"for the RAM scratch. Asserted NOTHING. log:\n%s",
			control.exited, control.waitErr, control.elapsed, control.logTxt)
	}

	// ---- THE SUBJECT: one artefact different, and it is one the destruction cannot process ---------------
	subjectDir := t.TempDir()
	subjectStaging := filepath.Join(subjectDir, "staging")
	stgPlantSparse(t, filepath.Join(subjectStaging, "corpus.db.staging"), stgAbsurdSize)
	ordinary := filepath.Join(subjectStaging, "corpus.db")
	plantCorpusAt(t, ordinary)
	subject := stgBootWithStaging(t, subjectDir, subjectStaging, bin)

	if !subject.up {
		t.Fatalf("G-STG-m FAILED (24STAGE-P5): THE APPLIANCE NEVER CAME UP. An identical boot over an "+
			"ordinary staging directory bound in %s; this one, with ONE artefact added, did not "+
			"(exited=%v err=%v panic-in-log=%v after %s).\n\n"+
			"That artefact is a regular file with one name and mission plaintext in it whose APPARENT size is "+
			"%d bytes and whose real size is a few blocks. seal_db.go:59 allocates fi.Size(), so the boot "+
			"sweep at main.go:120 dies before the registry, before /v1/status and before the daemon binds — no "+
			"address file, run dir empty, and the artefact untouched.\n\n"+
			"UNDER LAUNCHD KEEPALIVE THAT IS A PERMANENT CRASH LOOP with the mission plaintext still readable, "+
			"and it is self-sustaining: the one artefact that kills the process is the one the process would "+
			"have had to destroy to stop killing itself. The sweep is unauthenticated and runs at EVERY boot, "+
			"with no operator in the loop.\n\n"+
			"main.go:113-118 already decided this case and says so: \"It is deliberately NOT log.Fatalf: a "+
			"refusal to boot does not destroy the survivor either, and it converts a leak into an appliance "+
			"that can never come up — the worse version.\" A panic in the sweep is that log.Fatalf reached by "+
			"another route. An artefact the sweep cannot process is a REPORTED failure and a daemon that "+
			"SERVES.\n\nlog:\n%s", control.elapsed, subject.exited, subject.waitErr, subject.binPanic,
			subject.elapsed, stgAbsurdSize, subject.logTxt)
	}

	// A daemon that came up having DIED once and been restarted by nothing is not a thing that can happen
	// here — but a panic recovered somewhere on the way is, and it would leave the sweep's report unassembled
	// exactly as the /v1/operator/zeroize measurement did (a bare EOF, no survivor list). The log is the
	// oracle for that: nothing on this path may end in a Go panic trace.
	if subject.binPanic {
		t.Errorf("G-STG-m FAILED (24STAGE-P5): the daemon came up and its log carries a Go PANIC. The boot "+
			"sweep is the one destruction that runs unauthenticated at every boot, and a panic on it means the "+
			"report the operator would act on was never assembled (measured at the other call site: the "+
			"operator receives a bare `EOF`, no status, no body, no survivor list, with the key already "+
			"destroyed).\n\nlog:\n%s", subject.logTxt)
	}

	// AND THE FAILURE MUST BE SAID. A boot that survives by ignoring the artefact is 24STAGE-P1: the box is
	// serving a new mission over a prior one's readable plaintext, and nothing told the operator. main.go's
	// guard prints only when ShredStagingDir returns non-nil, so this is also the assertion that the refusal
	// travels all the way out of the composition to the one place an operator sees it.
	if !strings.Contains(subject.logTxt, "BOOT SWEEP FAILED") {
		t.Errorf("G-STG-m FAILED: the daemon came up (correct) and said NOTHING about the artefact it could "+
			"not process. main.go:121 prints \"BOOT SWEEP FAILED (24STAGE-P1)\" only when ShredStagingDir "+
			"returns non-nil, so a silent boot means the sweep reported the staging directory CLEAN with "+
			"mission plaintext still in it — and the box is now serving a new mission over the top of it "+
			"(docs/00 §3). A teardown the operator cannot see is not one they can rely on.\n\nlog:\n%s",
			subject.logTxt)
	}

	// ...and the ordinary artefact beside it is still destroyed by that same boot. EVERY artefact is
	// attempted, including the ones after a failure — the rule ShredStagingDir states and a panic makes
	// impossible to keep. This one is the mission's actual corpus.
	if b, err := os.ReadFile(ordinary); err == nil && strings.Contains(string(b), stgCanary) {
		t.Errorf("G-STG-m FAILED: the boot came up and the mission's corpus at %s is STILL READABLE. Whatever "+
			"the sweep does about the artefact it cannot process, the ordinary one beside it must still be "+
			"destroyed — half a shred reported honestly beats no shred reported honestly.\n\nlog:\n%s",
			ordinary, subject.logTxt)
	}
}
