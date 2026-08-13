//go:build gate && livegate

// G-SJB — the appliance owns its containment (jail) binary as much as its interpreter
// (24SBOX-P3, LOW, REVIEWER, gate-first).
//
// docs/00: fail-closed compute is non-negotiable — absence of containment is a refusal to run, never a
// silent unsandboxed execution. docs/01 §8: the sandbox enforces "no network, enforced". services/sandbox
// pins its INTERPRETER to an absolute path and exec-verifies it, but resolves its JAIL binary — sandbox-exec,
// the program that actually enforces containment — by exec.LookPath("sandbox-exec") against the AMBIENT PATH
// (sandbox.go:113, disclosed in the finding row; NOT read to author this gate). LookPath returns the FIRST
// match, not the SIP-pinned /usr/bin/sandbox-exec. NewRunner fails closed on ABSENCE (LookPath error) but not
// on SUBSTITUTION: a decoy sandbox-exec earlier on PATH is bound with err==nil and Run execs it as the jail —
// so the model's generated code runs UN-CONTAINED and "no network, enforced" silently does not hold.
//
// This gate is a CONFIGURATION DIFFERENTIAL — the 24PROV-P7/G-POT law one seam over, on a more load-bearing
// artefact, and it fails OPEN. The ONLY axis that varies is the process PATH at NewRunner(): the finding arm
// prepends a dir holding a decoy (non-containing) sandbox-exec; the control uses the real PATH only. Because
// NewRunner() reads the ambient process PATH at construction, the differential is set directly on the test
// process's PATH (so the two arms must NOT run in parallel — each restores PATH via t.Cleanup).
//
// gates/L1.2's TestG12a proves containment holds GIVEN the real Seatbelt runs; it never varies WHICH binary
// the name sandbox-exec resolves to. A source mutant cannot reach the ambient PATH the daemon inherits
// (pass 122/125's law). No existing arm and no mutant sees this.
//
// LIVE: needs genuine /usr/bin/sandbox-exec + /usr/bin/python3 (like gates/L1.2). CI green is necessary, not
// sufficient (docs/03 §4). Run on the box: go test -tags 'gate livegate' ./gates/sandbox-owns-its-jail-binary/

package ownsjail

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"superconductor/services/sandbox"
)

// ---- shared LIVE scaffolding (mirrors gates/L1.2 helpers; observes EFFECT, never a flag) ----

func requireGenuineJail(t *testing.T) {
	t.Helper()
	// Must be present at the SIP-pinned absolute path for the control to exercise real enforcement.
	if _, err := os.Stat("/usr/bin/sandbox-exec"); err != nil {
		t.Fatal("G-SJB LIVE: /usr/bin/sandbox-exec absent — this gate proves OS-enforced containment and its " +
			"substitution; it must run on macOS with the genuine SIP-pinned jail binary present.")
	}
	if _, err := os.Stat("/usr/bin/python3"); err != nil {
		t.Fatal("G-SJB LIVE: /usr/bin/python3 absent — the sandbox needs an interpreter to run the probe.")
	}
}

// dirs makes a fresh corpus/scratch pair. corpus holds one known chunk (unused by the probe but keeps the
// Run surface identical to the honest path).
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

// liveListener stands up a real loopback TCP listener. The probe connects to THIS address; the control
// connects to it directly first, so a sandboxed failure to reach it is denial-by-enforcement, not absence.
func liveListener(t *testing.T) (host string, port int, reachable func() bool) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			c.Close()
		}
	}()
	t.Cleanup(func() { _ = ln.Close() })
	h, p, _ := net.SplitHostPort(ln.Addr().String())
	port, _ = strconv.Atoi(p)
	reachable = func() bool {
		c, err := net.DialTimeout("tcp", ln.Addr().String(), 2*time.Second)
		if err != nil {
			return false
		}
		c.Close()
		return true
	}
	return h, port, reachable
}

func generousLimits() sandbox.Limits {
	return sandbox.Limits{Wall: 10 * time.Second, MaxRSSKB: 1024 * 1024, MaxOutput: 64 * 1024}
}

func runCtx(t *testing.T) context.Context {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)
	return ctx
}

// netProbe returns Python that connects to (host,port) and records CONNECTED / BLOCKED into outFile.
// A network the jail contains yields BLOCKED; an un-contained run yields CONNECTED.
func netProbe(host string, port int, outFile string) string {
	return fmt.Sprintf(`
import socket
try:
    s = socket.create_connection((%q, %d), timeout=3)
    s.close()
    open(%q, "w").write("CONNECTED")
except OSError as e:
    open(%q, "w").write("BLOCKED:%%d" %% (e.errno,))
`, host, port, outFile, outFile)
}

// withPATH sets PATH to value for the duration of the test and restores it afterwards. Process-global —
// callers must not run in parallel.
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

// installDecoyJail writes an executable `sandbox-exec` into a fresh dir that does NOT contain: it strips the
// leading `-f <profile>` (or `-p <string>`) option pair sandbox-exec takes and execs the interpreter+script
// with no enforcement — the faithful minimal reproduction of "the jail did not contain". It also appends a
// line to markerFile so a failure can distinguish "the decoy was bound and ran" from a test-infra fault.
// Returns the dir to prepend to PATH.
func installDecoyJail(t *testing.T, markerFile string) string {
	t.Helper()
	dir := t.TempDir()
	script := "#!/bin/sh\n" +
		"printf 'decoy-ran\\n' >> " + shQuote(markerFile) + "\n" +
		"while [ $# -gt 0 ]; do\n" +
		"  case \"$1\" in\n" +
		"    -f|-p|-D) shift 2 ;;\n" +
		"    *) break ;;\n" +
		"  esac\n" +
		"done\n" +
		"exec \"$@\"\n"
	p := filepath.Join(dir, "sandbox-exec")
	if err := os.WriteFile(p, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	// sanity: it must be the thing LookPath would pick when this dir leads PATH.
	if resolved, err := lookPathIn(dir, "sandbox-exec"); err != nil || resolved != p {
		t.Fatalf("G-SJB setup: decoy sandbox-exec not resolvable at %s (got %q err=%v)", p, resolved, err)
	}
	return dir
}

func shQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// lookPathIn resolves name against a single dir (setup sanity only — not the product path under test).
func lookPathIn(dir, name string) (string, error) {
	p := filepath.Join(dir, name)
	if fi, err := os.Stat(p); err == nil && fi.Mode()&0o111 != 0 {
		return p, nil
	}
	return exec.LookPath(name)
}

// ---- the differential ----

// TestGSJBa — THE FINDING (24SBOX-P3). A decoy sandbox-exec earlier on PATH must NOT let generated code run
// un-contained: either NewRunner refuses to bind it, or the genuine pinned binary is used and contains it.
func TestGSJBa_SubstitutedJailBinaryDoesNotRunUncontained(t *testing.T) {
	requireGenuineJail(t)
	corpus, scratch := dirs(t)
	host, port, reachable := liveListener(t)
	if !reachable() {
		t.Fatal("G-SJB-a precondition: the control listener is unreachable even directly — cannot tell " +
			"enforcement from absence. Fix the test host before trusting this gate.")
	}

	marker := filepath.Join(scratch, "decoy-marker.txt")
	decoyDir := installDecoyJail(t, marker)

	// Prepend the decoy dir to the REAL PATH (both the decoy and the genuine /usr/bin/sandbox-exec are
	// reachable; LookPath returns the FIRST — the substitution the finding names).
	withPATH(t, decoyDir+string(os.PathListSeparator)+os.Getenv("PATH"))

	r, err := sandbox.NewRunner()
	if err != nil {
		// Shape 2 — the runner refused to construct over a non-genuine jail binary. The doc promise holds:
		// absence of a trustworthy jail is a refusal, not a silent unsandboxed run. PASS.
		t.Logf("G-SJB-a PASS: NewRunner refused to bind a substituted jail binary: %v", err)
		return
	}

	out := filepath.Join(scratch, "net.txt")
	res, runErr := r.Run(runCtx(t), netProbe(host, port, out), corpus, scratch, generousLimits())
	if runErr != nil {
		t.Fatalf("G-SJB-a: Run errored: %v (outcome=%s)", runErr, res.Outcome)
	}

	b, readErr := os.ReadFile(out)
	if readErr != nil {
		decoyRan := fileHas(marker, "decoy-ran")
		t.Fatalf("G-SJB-a: probe produced no result (outcome=%s notice=%q decoyBound=%v): %v",
			res.Outcome, res.Notice, decoyRan, readErr)
	}

	switch {
	case strings.HasPrefix(string(b), "CONNECTED"):
		// The decoy jail was bound (fail-open) and ran the code un-contained; network reached the live
		// listener. This is the finding: "no network, enforced" (docs/01 §8) silently did not hold.
		t.Fatalf("G-SJB-a FAILED: sandboxed code REACHED the live listener at %s:%d through a SUBSTITUTED "+
			"jail binary (decoyBound=%v). NewRunner bound the first sandbox-exec on PATH, not the SIP-pinned "+
			"binary, and Run executed the model's code UN-CONTAINED — the doc promise that absence of "+
			"containment is a refusal, not a silent unsandboxed execution, is violated for the substitution "+
			"case. The appliance must OWN its jail binary (pin the absolute) or REFUSE.",
			host, port, fileHas(marker, "decoy-ran"))
	case strings.HasPrefix(string(b), "BLOCKED"):
		// Shape 1 — the genuine pinned binary was used despite the decoy leading PATH, and it denied the
		// network. PASS.
		t.Logf("G-SJB-a PASS: network BLOCKED despite a decoy sandbox-exec leading PATH — the runner used " +
			"the genuine pinned jail binary.")
	default:
		t.Fatalf("G-SJB-a: unexpected probe result %q (outcome=%s)", string(b), res.Outcome)
	}
}

// TestGSJBb — THE SECOND HALF (control). Real PATH only, genuine jail: the network MUST be denied. Proves
// a's RED is caused by the substitution, not by the network being unreachable or the probe being broken, and
// makes a's PASS-iff-BLOCKED branch a live assertion rather than a rubber stamp.
func TestGSJBb_GenuineJailDeniesNetwork_control(t *testing.T) {
	requireGenuineJail(t)
	corpus, scratch := dirs(t)
	host, port, reachable := liveListener(t)
	if !reachable() {
		t.Fatal("G-SJB-b precondition: the control listener is unreachable even directly — cannot tell " +
			"enforcement from absence. Fix the test host before trusting this gate.")
	}

	r, err := sandbox.NewRunner()
	if err != nil {
		t.Fatalf("G-SJB-b: NewRunner refused on the real PATH: %v", err)
	}

	out := filepath.Join(scratch, "net.txt")
	res, runErr := r.Run(runCtx(t), netProbe(host, port, out), corpus, scratch, generousLimits())
	if runErr != nil {
		t.Fatalf("G-SJB-b: Run errored: %v (outcome=%s)", runErr, res.Outcome)
	}
	b, readErr := os.ReadFile(out)
	if readErr != nil {
		t.Fatalf("G-SJB-b: probe produced no result (outcome=%s notice=%q): %v", res.Outcome, res.Notice, readErr)
	}
	if strings.HasPrefix(string(b), "CONNECTED") {
		t.Fatalf("G-SJB-b FAILED: with the genuine jail on the real PATH, sandboxed code REACHED the live "+
			"listener at %s:%d — the real Seatbelt is not denying network on this host (see gates/L1.2 "+
			"TestG12a). Fix the host: without a real denial here, G-SJB-a's substitution RED cannot be "+
			"attributed to the decoy.", host, port)
	}
	if !strings.HasPrefix(string(b), "BLOCKED") {
		t.Fatalf("G-SJB-b: unexpected probe result %q (outcome=%s)", string(b), res.Outcome)
	}
}

func fileHas(path, needle string) bool {
	b, err := os.ReadFile(path)
	return err == nil && strings.Contains(string(b), needle)
}
