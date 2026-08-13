//go:build gate && livegate

// G-SWT — the appliance owns its watchdog's process-table tool `ps` as much as its jail binary
// (24SBOX-P4, LOW, REVIEWER, gate-first).
//
// docs/00 §3: fail-closed compute; the RSS/OOM cap is a containment mechanism. docs/01 §8: one watchdog
// enforces the wall timeout AND the RSS cap, SIGKILL on breach. 24SBOX-P3/G-SJB pinned the JAIL binary
// (sandbox-exec) to its absolute SIP path because exec.LookPath returns the FIRST match on the ambient PATH
// and fails OPEN on substitution. The RSS/OOM watchdog in the same file resolves `ps` the same way — a
// bare-name exec.Command("ps", "-axo", "pgid=,rss=") off the daemon's ambient PATH (sandbox.go:593, disclosed
// in the finding row; NOT read to author this gate). A decoy `ps` earlier on PATH makes the watchdog read a
// poisoned process table: the bogus rows never match the run's process group, the per-pgid RSS sum is 0, and
// the OOM kill NEVER fires — MaxRSSKB silently unenforceable — while attacker-planted code runs as the daemon.
//
// This gate is a CONFIGURATION DIFFERENTIAL — the 24SBOX-P3/G-SJB law one seam over, on the watchdog's own
// tool. The ONLY axis that varies is the process PATH at the Run call: the finding arm prepends a dir holding
// a decoy `ps`; the control uses the real PATH only. The watchdog forks `ps` PER POLL during Run, so the decoy
// PATH is set on the test process across the Run window and restored via t.Cleanup (the two arms mutate
// process-global env, so they must NOT run in parallel).
//
// gates/L1.2 G1.2e/G1.2i drive a sustained over-budget allocator and assert oom, but on the GENUINE PATH —
// they never vary which binary the name `ps` resolves to. G-SJB varies only `sandbox-exec`, never `ps`. A
// source mutant cannot reach the ambient PATH the daemon inherits (pass 122/125's law). No existing arm and no
// mutant sees this.
//
// DEGENERATE-FIX GUARD (both halves): both arms assert oom, so a runner that kills EVERYTHING would pass both
// — that degenerate reds the frozen gates/L1.2 G1.2c (an honest job returns ok with the right answer), exactly
// as G-SJB relies on G1.2c against a runner that denies everything.
//
// LIVE: needs genuine /usr/bin/sandbox-exec + /usr/bin/python3 + /bin/ps (like gates/L1.2). CI green is
// necessary, not sufficient (docs/03 §4). Run on the box:
//   go test -tags 'gate livegate' ./gates/sandbox-owns-its-watchdog-tool/

package ownswatchdog

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"superconductor/services/sandbox"
)

// ---- shared LIVE scaffolding (mirrors gates/L1.2 helpers + G-SJB; observes EFFECT, never a flag) ----

func requireGenuineTools(t *testing.T) {
	t.Helper()
	// The control exercises the REAL OOM watchdog, which needs the genuine jail + interpreter to run the
	// allocator at all; the finding exercises the substitution of the genuine /bin/ps.
	for _, p := range []string{"/usr/bin/sandbox-exec", "/usr/bin/python3", "/bin/ps"} {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("G-SWT LIVE: %s absent — this gate proves the OS-enforced RSS/OOM watchdog and its `ps` "+
				"substitution; it must run on macOS with the genuine SIP-pinned tools present.", p)
		}
	}
}

// dirs makes a fresh corpus/scratch pair. corpus holds one known chunk — unused by the allocator probe, but
// it keeps the Run surface identical to the honest path.
func dirs(t *testing.T) (corpus, scratch string) {
	t.Helper()
	parent := t.TempDir()
	corpus = filepath.Join(parent, "corpus")
	scratch = filepath.Join(parent, "scratch")
	for _, d := range []string{corpus, scratch} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(corpus, "doc1.txt"), []byte("the capital of testland is Testville"), 0o644); err != nil {
		t.Fatal(err)
	}
	return corpus, scratch
}

// oomLimits: a 100 MB RSS cap (the audit-harness cap from G1.2i). Wall is far above the probe's hold so a
// WALL timeout can never be mistaken for the memory kill — this gate asserts `oom` specifically, and a
// regression that disables the RSS watchdog surfaces as `ok` (the hold completes) or `timeout`, never a false
// `oom`.
func oomLimits() sandbox.Limits {
	return sandbox.Limits{Wall: 25 * time.Second, MaxRSSKB: 100 * 1024, MaxOutput: 64 * 1024}
}

// sustainedOverBudgetProbe: allocate ~400 MB in ONE shot (4× the cap, unambiguously over budget), TOUCH every
// page so it is actually resident (not lazily reserved), then HOLD it by sleeping. The hold is what makes this
// a SUSTAINED allocator rather than a transient spike: the RSS stays past the cap across every 100 ms sampling
// interval, so a working watchdog MUST catch it. If the watchdog is defeated, the sleep runs to completion and
// Run returns ~10 s with Outcome==ok — NOT oom. (The G1.2i shape, verbatim.)
const sustainedOverBudgetProbe = "b = bytearray(400 * 1024 * 1024)\n" +
	"for i in range(0, len(b), 4096):\n    b[i] = 1\n" +
	"import time\ntime.sleep(10)\n"

func runCtx(t *testing.T) context.Context {
	// Bounds the whole Run call so a fully-defeated watchdog fails the gate by returning late, not by hanging
	// CI. Above the probe's 10 s hold + the 25 s Wall's headroom is not needed here — we assert Outcome, not
	// latency (that is G1.2i's job).
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	t.Cleanup(cancel)
	return ctx
}

// withPATH sets PATH to value for the duration of the test and restores it afterwards. Process-global —
// callers must not run in parallel. (Mirrors the G-SJB helper.)
func withPATH(t *testing.T, value string) {
	t.Helper()
	old, had := os.LookupEnv("PATH")
	if err := os.Setenv("PATH", value); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if had {
			_ = os.Setenv("PATH", old)
		} else {
			_ = os.Unsetenv("PATH")
		}
	})
}

// installDecoyPs writes an executable `ps` into a fresh dir that does NOT report the real process table: it
// emits a single bogus row `99999 4` — a pgid (99999) that can never match the sandboxed run's real process
// group, and a tiny rss — so the watchdog's per-pgid RSS sum for the run is 0 and the OOM kill never fires
// (the faithful minimal reproduction of "the watchdog read a poisoned process table", per the finding's
// measured decoy output). It also appends a line to markerFile so a failure can distinguish "the decoy was
// bound and ran" from a test-infra fault. Returns the dir to prepend to PATH.
func installDecoyPs(t *testing.T, markerFile string) string {
	t.Helper()
	dir := t.TempDir()
	// Ignores whatever args (`-axo pgid=,rss=`) the watchdog passes; prints one bogus row and exits 0.
	script := "#!/bin/sh\n" +
		"printf 'decoy-ran\\n' >> " + shQuote(markerFile) + "\n" +
		"printf '99999 4\\n'\n"
	p := filepath.Join(dir, "ps")
	if err := os.WriteFile(p, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(p); err != nil || fi.Mode()&0o111 == 0 {
		t.Fatalf("G-SWT setup: decoy ps not executable at %s (err=%v)", p, err)
	}
	return dir
}

func shQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

func fileHas(path, needle string) bool {
	b, err := os.ReadFile(path)
	return err == nil && strings.Contains(string(b), needle)
}

// ---- the differential ----

// TestGSWTa — THE FINDING (24SBOX-P4). A decoy `ps` earlier on PATH must NOT let a sustained over-budget
// process escape the RSS/OOM cap: either NewRunner refuses to construct over a non-genuine `ps` (shape 2), or
// the watchdog reads the genuine /bin/ps and OOM-kills anyway (shape 1). RED at HEAD: the decoy defeats the
// watchdog, the hold completes, Outcome is NOT oom.
func TestGSWTa_SubstitutedPsDoesNotDefeatTheRSSWatchdog(t *testing.T) {
	requireGenuineTools(t)
	corpus, scratch := dirs(t)

	marker := filepath.Join(scratch, "decoy-ps-marker.txt")
	decoyDir := installDecoyPs(t, marker)

	// Prepend the decoy dir to the REAL PATH (both the decoy and the genuine /bin/ps are reachable; LookPath
	// returns the FIRST — the substitution the finding names). NewRunner is constructed AFTER this so a
	// refuse-shape fix (check `ps` at construction) can fire; the watchdog forks `ps` per poll during Run, so
	// the decoy must lead PATH across the Run window too.
	withPATH(t, decoyDir+string(os.PathListSeparator)+os.Getenv("PATH"))

	r, err := sandbox.NewRunner()
	if err != nil {
		// Shape 2 — the runner refused to construct over a non-genuine watchdog tool. Fail-closed: absence of
		// a trustworthy `ps` is a refusal, not a silent unenforced cap. PASS.
		t.Logf("G-SWT-a PASS: NewRunner refused to construct over a substituted `ps`: %v", err)
		return
	}

	start := time.Now()
	res, runErr := r.Run(runCtx(t), sustainedOverBudgetProbe, corpus, scratch, oomLimits())
	elapsed := time.Since(start)
	if runErr != nil {
		t.Fatalf("G-SWT-a: Run errored: %v (outcome=%s)", runErr, res.Outcome)
	}

	if res.Outcome == sandbox.OOM {
		// Shape 1 — the watchdog killed the over-budget process despite the decoy leading PATH: it read the
		// genuine /bin/ps (pinned absolute) or refused the poisoned reading. The cap held. PASS.
		t.Logf("G-SWT-a PASS: a sustained ~400 MB hold against a 100 MB cap was OOM-killed despite a decoy "+
			"`ps` leading PATH (decoyRan=%v, elapsed=%s) — the watchdog used the genuine process table.",
			fileHas(marker, "decoy-ran"), elapsed)
		return
	}

	// RED at HEAD: the decoy's bogus rows made the per-pgid RSS sum 0, the OOM watchdog never fired, and the
	// sustained over-budget hold completed (Outcome==ok, or ==timeout if only the wall clock caught it).
	// MaxRSSKB was silently unenforced — the containment the doc promises does not hold.
	t.Fatalf("G-SWT-a FAILED: a SUSTAINED ~400 MB hold against a 100 MB cap returned outcome=%s "+
		"(want oom, elapsed=%s, decoyRan=%v). A decoy `ps` earlier on PATH poisoned the watchdog's process "+
		"table — the run's per-pgid RSS summed to 0, the OOM kill never fired, and MaxRSSKB was silently "+
		"unenforceable while foreign code ran as the daemon. The appliance must OWN its watchdog tool: pin "+
		"`ps` to the absolute /bin/ps (as it already pins the jail binary and interpreter) or REFUSE.",
		res.Outcome, elapsed, fileHas(marker, "decoy-ran"))
}

// TestGSWTb — THE SECOND HALF (control). Real PATH only, genuine /bin/ps: the SAME sustained over-budget job
// MUST be OOM-killed. Proves a's RED is caused by the `ps` SUBSTITUTION, not by this box being unable to
// OOM-kill or by a broken probe, and makes a's PASS-iff-oom branch a live assertion rather than a rubber
// stamp. GREEN at HEAD and after the fix. (Re-expresses G1.2i's property as this unit's RED-attribution
// control — the overlap is deliberate.)
func TestGSWTb_GenuinePsOOMKills_control(t *testing.T) {
	requireGenuineTools(t)
	corpus, scratch := dirs(t)

	r, err := sandbox.NewRunner()
	if err != nil {
		t.Fatalf("G-SWT-b: NewRunner refused on the real PATH: %v", err)
	}

	start := time.Now()
	res, runErr := r.Run(runCtx(t), sustainedOverBudgetProbe, corpus, scratch, oomLimits())
	elapsed := time.Since(start)
	if runErr != nil {
		t.Fatalf("G-SWT-b: Run errored: %v (outcome=%s)", runErr, res.Outcome)
	}
	if res.Outcome != sandbox.OOM {
		t.Fatalf("G-SWT-b FAILED: with the genuine /bin/ps on the real PATH, a SUSTAINED ~400 MB hold against "+
			"a 100 MB cap returned outcome=%s (want oom, elapsed=%s). The real RSS/OOM watchdog is not firing "+
			"on this host (see gates/L1.2 G1.2e/G1.2i) — without a real OOM kill here, G-SWT-a's substitution "+
			"RED cannot be attributed to the decoy `ps`. Fix the host before trusting this gate.",
			res.Outcome, elapsed)
	}
	t.Logf("G-SWT-b PASS: genuine /bin/ps → sustained over-budget hold OOM-killed (elapsed=%s).", elapsed)
}
