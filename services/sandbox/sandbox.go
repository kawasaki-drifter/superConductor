// Package sandbox executes generated analysis code under the macOS OS sandbox and returns the
// answer, contained. It is the single largest attack surface on the platform (docs/01 §8): the
// code/COMPUTE capability generates code and runs it HERE. Containment is by ENFORCEMENT, not by
// absence — network is denied by a Seatbelt profile, writes are confined to a scratch dir, and one
// watchdog enforces the wall-clock and memory bounds (Darwin ignores setrlimit AS/DATA; spike
// Caveat 1, spikes/L1.2-sandbox/FINDINGS.md). It NEVER degrades to running code un-sandboxed: if the
// sandbox cannot be established the run is refused (docs/04 #1, #11).
//
// This package carries exactly one provenance class — the caller assigns it when a Result becomes an
// envelope — and names none of the grounded classes: an ad-hoc code answer must never be dressed as
// cited corpus evidence (docs/02 S.3). That purity is gated (gates/L1.2 G1.2g).
package sandbox

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// Outcome is the closed set of ways a run ends. A run that was CONTAINED (network/write denied) or
// KILLED (timeout/oom) is reported as such, never dressed as a clean result and never as a fabricated
// answer (docs/01 §8).
type Outcome string

const (
	OK      Outcome = "ok"      // the code ran to completion within all bounds
	Denied  Outcome = "denied"  // the sandbox refused an operation (network / out-of-scratch write)
	Timeout Outcome = "timeout" // the wall-clock watchdog killed a runaway
	OOM     Outcome = "oom"     // the RSS watchdog killed an over-budget process
	Errored Outcome = "error"   // the code raised; reported honestly, WITHOUT a raw traceback
)

// Limits are the resource bounds (docs/01 §8). Every field is REQUIRED; Run refuses a zero field — an
// unbounded sandbox is not a sandbox (the shape of NewLoop refusing maxSteps<=0).
type Limits struct {
	Wall      time.Duration // wall-clock timeout; a watchdog SIGKILLs past it
	MaxRSSKB  int64         // resident-set cap in KB; an RSS-polling watchdog SIGKILLs past it
	MaxOutput int           // stdout byte cap; output truncated at the wrapper, never unbounded
}

// Result is a run's outcome. Provenance is assigned by the caller and only ever the one computed
// class (docs/01 §8, S.3): Code is carried alongside the answer (shown collapsed) so a careful
// operator can check the method; it is NEVER turned into a citation and the result is NEVER
// relabelled as grounded evidence.
type Result struct {
	Outcome Outcome // how it ended
	Stdout  string  // captured stdout, TRUNCATED to Limits.MaxOutput
	Code    string  // the exact code that ran, carried for display — not a citation
	Notice  string  // human-legible honest note for a non-OK outcome; NEVER a raw traceback
}

// Runner executes generated code under the OS sandbox. corpusDir is mounted READ-ONLY (analysis may
// read the store, never write it). scratchDir is the ONLY writable path. Network is DENIED BY
// ENFORCEMENT, inherited by child processes (spike 2026-07-23).
type Runner interface {
	Run(ctx context.Context, code, corpusDir, scratchDir string, lim Limits) (Result, error)
}

const interpreter = "/usr/bin/python3"

// pollInterval is how often the watchdog samples the child's RSS. The memory cap is soft/approximate
// (spike Caveat 1): between polls a runaway can overshoot; on the appliance's headroom that is
// immaterial. Small enough that the gate's watchdog bound is met promptly.
const pollInterval = 100 * time.Millisecond

// seatbeltRunner is the macOS Seatbelt runner. It holds no per-run state — every Run builds its own
// profile and script in a private temp dir and tears them down.
type seatbeltRunner struct {
	sandboxExec string // resolved path to sandbox-exec
	interp      string // resolved interpreter path
}

// NewRunner constructs the macOS Seatbelt runner. It fails closed: it refuses if sandbox-exec or the
// interpreter is absent, naming which. It never returns a runner that would fall back to running code
// un-sandboxed — absence of containment is a refusal to run, not a silent unsandboxed execution
// (docs/04 #1, #11).
func NewRunner() (Runner, error) {
	sb, err := exec.LookPath("sandbox-exec")
	if err != nil {
		return nil, fmt.Errorf("sandbox: sandbox-exec not found — cannot establish OS-enforced containment, refusing to run (docs/04 #1)")
	}
	if _, err := os.Stat(interpreter); err != nil {
		return nil, fmt.Errorf("sandbox: interpreter %s not found — no way to run generated code, refusing (docs/04 #11): %w", interpreter, err)
	}
	return &seatbeltRunner{sandboxExec: sb, interp: interpreter}, nil
}

// Run executes code under the Seatbelt profile. It returns an error only for a refusal or an
// infrastructure failure (bad Limits, cannot write the profile, cannot start); a run that the code or
// the sandbox ends is reported honestly through Result.Outcome, not through the error.
func (r *seatbeltRunner) Run(ctx context.Context, code, corpusDir, scratchDir string, lim Limits) (Result, error) {
	if lim.Wall <= 0 || lim.MaxRSSKB <= 0 || lim.MaxOutput <= 0 {
		return Result{}, fmt.Errorf("sandbox: Limits has a zero/negative field (%+v) — an unbounded sandbox is not a sandbox, refusing", lim)
	}

	work, err := os.MkdirTemp("", "l12run-")
	if err != nil {
		return Result{}, fmt.Errorf("sandbox: cannot create work dir: %w", err)
	}
	defer os.RemoveAll(work)

	profilePath := filepath.Join(work, "profile.sb")
	if err := os.WriteFile(profilePath, []byte(buildProfile(scratchDir)), 0o600); err != nil {
		return Result{}, fmt.Errorf("sandbox: cannot write profile: %w", err)
	}
	scriptPath := filepath.Join(work, "job.py")
	if err := os.WriteFile(scriptPath, []byte(code), 0o600); err != nil {
		return Result{}, fmt.Errorf("sandbox: cannot write script: %w", err)
	}

	cmd := exec.Command(r.sandboxExec, "-f", profilePath, r.interp, scriptPath)
	cmd.Dir = corpusDir // start in the read-only corpus; scratch is addressed absolutely by the job
	stdout := &cappedWriter{max: lim.MaxOutput}
	stderr := &cappedWriter{max: 8 * 1024} // captured for outcome classification; NEVER surfaced
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	// New process group so a shelled-out child (which inherits the sandbox) is killed with the parent.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}

	if err := cmd.Start(); err != nil {
		return Result{}, fmt.Errorf("sandbox: cannot start sandbox-exec: %w", err)
	}
	pid := cmd.Process.Pid

	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()

	// One watchdog: wall-clock deadline + RSS polling. First breach SIGKILLs the whole group.
	wall := time.NewTimer(lim.Wall)
	defer wall.Stop()
	poll := time.NewTicker(pollInterval)
	defer poll.Stop()

	var killed Outcome // "" until the watchdog kills; set = why
	var waitErr error  // process exit error, once reaped
	var ctxErr error   // set if the caller's ctx ended the run

loop:
	for {
		select {
		case <-ctx.Done():
			killGroup(pid)
			ctxErr = ctx.Err()
			<-done
			break loop
		case <-wall.C:
			killed = Timeout
			killGroup(pid)
			<-done
			break loop
		case <-poll.C:
			if rssKB(pid) > lim.MaxRSSKB {
				killed = OOM
				killGroup(pid)
				<-done
				break loop
			}
		case waitErr = <-done:
			break loop
		}
	}

	if ctxErr != nil {
		return Result{}, fmt.Errorf("sandbox: run cancelled: %w", ctxErr)
	}

	res := Result{Stdout: stdout.String(), Code: code}
	switch {
	case killed == Timeout:
		res.Outcome = Timeout
		res.Notice = "the code exceeded its time limit and was stopped"
	case killed == OOM:
		res.Outcome = OOM
		res.Notice = "the code exceeded its memory limit and was stopped"
	case waitErr == nil:
		res.Outcome = OK
	default:
		// Non-zero exit. A denied operation surfaces as an EPERM in the (swallowed) stderr; anything
		// else is an ordinary raise. Either way the raw traceback never reaches Notice — a stack
		// trace is a terminal leaking through "no terminal, ever" (docs/01 §8).
		if deniedSignature(stderr.String()) {
			res.Outcome = Denied
			res.Notice = "the code attempted an operation the sandbox forbids (network or a write outside its scratch space) and was stopped"
		} else {
			res.Outcome = Errored
			res.Notice = "the generated code raised an error and produced no result"
		}
	}
	return res, nil
}

// buildProfile emits the Seatbelt profile: deny-default, then the minimum the job needs, with writes
// confined to scratchDir and network denied by enforcement (spike policy.sb). macOS resolves /tmp and
// /var through /private symlinks, so the scratch subpath is named both as given and as canonicalized.
func buildProfile(scratchDir string) string {
	writes := map[string]bool{}
	add := func(p string) {
		if p = strings.TrimSpace(p); p != "" {
			writes[p] = true
		}
	}
	add(scratchDir)
	if real, err := filepath.EvalSymlinks(scratchDir); err == nil {
		add(real)
	}

	var b strings.Builder
	b.WriteString("(version 1)\n")
	b.WriteString("(deny default)\n")
	// The job must run: exec the interpreter, fork threads, look up services, read sysctl, self-signal.
	b.WriteString("(allow process-exec*)\n")
	b.WriteString("(allow process-fork)\n")
	b.WriteString("(allow mach-lookup)\n")
	b.WriteString("(allow sysctl-read)\n")
	b.WriteString("(allow signal (target self))\n")
	// READ is broadly allowed — corpus/store read plus the system libs the interpreter needs to boot.
	// Read is not the threat model; WRITE and NETWORK are.
	b.WriteString("(allow file-read*)\n")
	// WRITE contained to scratch ONLY; everything else stays denied by (deny default).
	for p := range writes {
		b.WriteString("(allow file-write* (subpath ")
		b.WriteString(sbQuote(p))
		b.WriteString("))\n")
	}
	// The load-bearing clause (redundant under deny-default, stated explicitly).
	b.WriteString("(deny network*)\n")
	return b.String()
}

// sbQuote renders a path as a Seatbelt string literal, escaping backslashes and quotes.
func sbQuote(p string) string {
	r := strings.NewReplacer(`\`, `\\`, `"`, `\"`)
	return `"` + r.Replace(p) + `"`
}

// killGroup SIGKILLs the child's whole process group, so a shelled-out child dies with the parent.
func killGroup(pid int) {
	_ = syscall.Kill(-pid, syscall.SIGKILL)
	_ = syscall.Kill(pid, syscall.SIGKILL)
}

// rssKB returns the resident-set size in KB of the child's process group, summed across it and any
// descendants (a memory bomb in a shelled-out child is caught too). 0 if nothing is measurable —
// the process has already gone.
func rssKB(pgid int) int64 {
	out, err := exec.Command("ps", "-axo", "pgid=,rss=").Output()
	if err != nil {
		return 0
	}
	var total int64
	for _, line := range strings.Split(string(out), "\n") {
		f := strings.Fields(line)
		if len(f) != 2 {
			continue
		}
		g, err1 := strconv.Atoi(f[0])
		rss, err2 := strconv.ParseInt(f[1], 10, 64)
		if err1 != nil || err2 != nil || g != pgid {
			continue
		}
		total += rss // macOS ps reports rss in KB
	}
	return total
}

// deniedSignature reports whether the (swallowed) stderr shows a Seatbelt denial rather than an
// ordinary raise. EPERM/"Operation not permitted" is the enforcement signature; a plain ValueError or
// the like is not. Best-effort: the load-bearing containment is proven by effect (G1.2a/b), not by
// this label.
func deniedSignature(stderr string) bool {
	return strings.Contains(stderr, "Operation not permitted") ||
		strings.Contains(stderr, "PermissionError")
}

// cappedWriter stores at most max bytes and silently discards the rest, always reporting a full
// consume so the child never blocks on a full pipe. Truncation happens here, at the wrapper — output
// is never unbounded.
type cappedWriter struct {
	max int
	buf []byte
}

func (w *cappedWriter) Write(p []byte) (int, error) {
	if room := w.max - len(w.buf); room > 0 {
		if room > len(p) {
			room = len(p)
		}
		w.buf = append(w.buf, p[:room]...)
	}
	return len(p), nil
}

func (w *cappedWriter) String() string { return string(w.buf) }
