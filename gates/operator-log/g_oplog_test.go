//go:build gate

// Gates G-OPLOG-a / G-OPLOG-b — A SUPERVISOR MUST NOT SILENTLY DISCARD ITS CHILD'S DIAGNOSTIC OUTPUT.
//
// OPEN-FINDINGS `24OPLOG-P1` (MED), fix property 1, and the gate property that row names in its own text:
// *"the operator-facing channel must be observed on the descriptor the PRODUCT provides, never on one the
// harness supplies — a gate asserting the supervised child's fd 2 is not the null device would have been
// red from the day spawn() was written."* `gates/operator-log/CONTRACT.md` is the frozen statement; this
// file does not restate it.
//
// THE FINDING, MEASURED BY THE PROVER AT PASS 73 AND RE-CONFIRMED AT HEAD BY PASS 79, through the
// production spawn and not a replica: the supervised child's inherited fd 2 stats as `dev=200 ino=336
// Character Device` — byte-identical in dev+ino to `/dev/null` — because the spawn leaves `Stderr` nil.
// A control with `Stderr` explicitly wired gives a Fifo. All 26 `log.Printf` sites in `cmd/scd` share that
// sink, including *"BOOT SWEEP FAILED (24STAGE-P1) — a PRIOR mission's plaintext may still be readable"*
// and *"OPERATOR ZEROIZE AUTHORISED BUT INCOMPLETE (24ZERO-P2)"*: the honest-failure disclosures of two
// HIGH rows. **A fail-safe that announces "I may have failed" into the null device reports success.**
//
// WHY IT SURVIVED, AND WHY THAT DICTATES THIS GATE'S SHAPE. The dev path is fine — `scripts/run.sh:151`
// redirects, `gates/superd:221` sets `cmd.Stdout, cmd.Stderr = logf, logf` — so every developer, every
// gate and every prior prover pass has watched this channel through a descriptor THE PRODUCT DOES NOT
// PROVIDE. So: this gate hands the supervised child NOTHING. It cannot — `superd` spawns it. The child
// measures its OWN descriptors, against a live `/dev/null` control read in the same process in the same
// instant, and reports them to a file that is not one of the channels the delivery arm searches. Nothing
// is compared against the prover's `dev=200 ino=336`: a constant is a fact about one box.
//
// AUTHORED WITHOUT READING THE SPAWN. `cmd/superd`'s process launch was deliberately not opened, and
// neither was `AUDIT-FINDINGS-2026-08-01-PROVER73.md`; everything above is off the OPEN-FINDINGS row, and
// everything below is read off a file descriptor and off the bytes the product itself wrote. This gate
// names no product symbol and asserts no mechanism.
package operatorlog

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// The markers the supervised child writes. They exist NOWHERE the delivery arm looks: the only file that
// contains this text is the gate-authored target script, which lives outside every searched location, and
// this source file, which is not a channel. If one of these strings turns up in what the product wrote,
// the product carried it there.
const (
	markerErr = "24OPLOG-P1-CHILD-DIAGNOSTIC-ON-FD-2-DID-THE-OPERATOR-EVER-SEE-THIS"
	markerOut = "24OPLOG-P1-CHILD-DIAGNOSTIC-ON-FD-1-DID-THE-OPERATOR-EVER-SEE-THIS"
)

// budget is how long the daemon is given to spawn its target and for its output to land. The daemon ticks
// on SUPERD_TICK (100ms below), so this is generous rather than tight.
const budget = 20 * time.Second

// -----------------------------------------------------------------------------
// G-OPLOG-a — THE DESCRIPTOR. The supervised child's fd 1 and fd 2 are not the null device.
// -----------------------------------------------------------------------------
func TestGOPLOGa_TheSupervisedChildsDescriptorsAreNotTheNullDevice(t *testing.T) {
	s := superviseTarget(t)
	fds := s.waitForChildSelfMeasurement(t)

	null, ok := fds["null"]
	if !ok {
		t.Fatalf("G-OPLOG-a INCONCLUSIVE: the child's self-measurement carries no `null` control line, so\n"+
			"there is nothing to compare its descriptors AGAINST and an equality test would be meaningless.\n"+
			"`stat` on this box has moved; re-author rather than pass.\nread:\n%s", s.evidenceText(t))
	}

	for _, fd := range []string{"fd1", "fd2"} {
		got, present := fds[fd]
		if !present {
			t.Fatalf("G-OPLOG-a INCONCLUSIVE: the child reported no reading for %s at all. The measurement\n"+
				"did not happen, and a measurement that did not happen is not evidence about anything.\n"+
				"read:\n%s", fd, s.evidenceText(t))
		}
		if got.unreadable {
			t.Errorf("G-OPLOG-a FAILED (24OPLOG-P1): the supervised child's %s IS NOT OPEN. The supervisor did\n"+
				"not merely point it at the null device — it handed the child no descriptor at all, and every\n"+
				"byte written there is discarded before it reaches even a device.\n\n"+
				"This is not a broken measurement: the SAME process, in the SAME instant, read the /dev/null\n"+
				"control successfully (%s). The stat worked; the descriptor was not there.", fd, null)
			continue
		}
		if got.dev == null.dev && got.ino == null.ino {
			t.Errorf("G-OPLOG-a FAILED (24OPLOG-P1): the supervised child's %s IS THE NULL DEVICE.\n\n"+
				"  child %s : dev=%s ino=%s (%s)\n"+
				"  /dev/null : dev=%s ino=%s (%s)   <- read live, by the same process, in the same instant\n\n"+
				"The supervisor spawned this child and left that descriptor unassigned, so it inherited the\n"+
				"null device. Everything the child writes there is discarded: on the shipped appliance that is\n"+
				"every log.Printf in the supervised service, including the honest-failure self-disclosures a\n"+
				"fail-safe emits when it may have failed. A fail-safe that announces 'I may have failed' into\n"+
				"the null device reports success.\n\n"+
				"THE FIX IS NOT THIS GATE'S TO PICK, and 24OPLOG-P1 says which part is whose: a supervisor must\n"+
				"not silently discard its child's diagnostic output (property 1, BUILDER); WHERE that output\n"+
				"should end up — a file, the daemon's own stream, or the UI — turns on which reading of\n"+
				"docs/00 line 110 applies, and that is a scope call surfaced to the operator. This gate accepts\n"+
				"any of them (CONTRACT.md §5) and asserts only that the bytes are not thrown away.\n\n"+
				"NOTE THIS GATE HANDED THE CHILD NOTHING. It could not: the daemon spawns it. The reading above\n"+
				"is the descriptor THE PRODUCT PROVIDED — which is the whole reason this finding survived four\n"+
				"rounds of work on the very sentence being discarded (the dev path redirects; gates/superd\n"+
				"wires the daemon's own descriptors; production does neither).",
				fd, fd, got.dev, got.ino, got.kind, null.dev, null.ino, null.kind)
		}
	}
}

// -----------------------------------------------------------------------------
// G-OPLOG-b — THE DELIVERY. Bytes the child writes must arrive somewhere the PRODUCT put them.
//
// A descriptor that is not the null device is not yet a delivery: a supervisor that opens a pipe for its
// child and never drains it passes G-OPLOG-a and loses every byte (and, when the pipe buffer fills, wedges
// the child). That is the commonest way this is got wrong, so it is asked separately.
// -----------------------------------------------------------------------------
func TestGOPLOGb_TheSupervisedChildsOutputArrivesSomewhereTheProductPutIt(t *testing.T) {
	// --- ARM 1: THE CONTROL, and it runs first. The target really does write both markers. ----------
	//
	// Without it, "the marker did not arrive" is satisfiable by a child that never wrote one, and this
	// gate would be red for a reason that is not this property.
	gate := t.TempDir()
	control := writeTarget(t, gate, "control.sh", filepath.Join(gate, "control-fds.txt"), false)
	controlOut := filepath.Join(gate, "control-output.txt")
	f, err := os.Create(controlOut)
	if err != nil {
		t.Fatalf("G-OPLOG-b INCONCLUSIVE: creating the control's output file: %v", err)
	}
	cc := exec.Command(control)
	cc.Stdout, cc.Stderr = f, f
	if runErr := cc.Run(); runErr != nil {
		t.Fatalf("G-OPLOG-b INCONCLUSIVE: the control target exited %v — it is the same script the daemon is\n"+
			"given, so if it cannot run here the supervised arm measures the script and not the product.", runErr)
	}
	_ = f.Close()
	seen, rerr := os.ReadFile(controlOut)
	if rerr != nil {
		t.Fatalf("G-OPLOG-b INCONCLUSIVE: reading the control's output: %v", rerr)
	}
	for _, m := range []string{markerErr, markerOut} {
		if !strings.Contains(string(seen), m) {
			t.Fatalf("G-OPLOG-b INCONCLUSIVE: run DIRECTLY, with the gate's own file behind it, the target did\n"+
				"not emit %q. There is then nothing for a supervisor to lose, and arm 2's absence would prove\n"+
				"nothing. Re-author the target rather than passing.\nit wrote:\n%s", m, seen)
		}
	}

	// --- ARM 2: the same target, spawned BY THE PRODUCT. --------------------------------------------
	s := superviseTarget(t)
	s.waitForChildSelfMeasurement(t) // the child ran; anything it wrote has been written

	for _, want := range []struct {
		marker string
		stream string
	}{
		{markerErr, "fd 2"},
		{markerOut, "fd 1"},
	} {
		where, found := s.waitForDelivery(t, want.marker)
		if found {
			t.Logf("G-OPLOG-b: the child's %s output arrived — the product carried it to %s.", want.stream, where)
			continue
		}
		t.Errorf("G-OPLOG-b FAILED (24OPLOG-P1): the supervised child wrote a line to %s and NOTHING THE\n"+
			"PRODUCT WROTE CONTAINS IT.\n\n"+
			"Arm 1 proves the line is really written: the identical script, run directly with a file behind\n"+
			"it, emitted it in this same test. Under supervision it is gone.\n\n"+
			"Searched, and these are exactly the places the product itself put bytes:\n%s\n"+
			"The child's own reading of its descriptors, taken inside the supervised process:\n%s\n"+
			"A supervisor that reports only liveness is not reporting. Which sink the output should reach is\n"+
			"a scope call this gate does not make (CONTRACT.md §5) — any of them satisfies it, and none of\n"+
			"them happened.\n\n"+
			"⚠️ READ CONTRACT.md §5 BEFORE FIXING: forwarding the child's output into the daemon's OWN stream\n"+
			"turns this gate green, and under launchd the daemon's own stream is the null device too, because\n"+
			"neither committed plist sets StandardErrorPath. That half is property 2/3 of the row and is the\n"+
			"operator's decision, not this gate's — but a green here must not be read as 'the operator now\n"+
			"receives it'.",
			want.stream, s.searchedText(), s.evidenceText(t))
	}
}

// =============================================================================
// Harness — spawn the real daemon, hand the child NOTHING, read what the product wrote.
// =============================================================================

type supervised struct {
	gateDir   string // the GATE's files: the target script, the child's self-measurement. Never searched.
	runDir    string // SUPERD_RUN_DIR — the PRODUCT's directory. Searched, in full.
	daemonOut string // what the daemon itself emitted on the descriptors its launcher gave it. Searched.
	evidence  string // gateDir/child-fds.txt
	cmd       *exec.Cmd
	polled    bool // has a delivery search already spent the full budget on these channels?
}

// superviseTarget starts the real cmd/superd over a gate-owned target, exactly as gates/superd's frozen
// wire specifies, and gives the child NOTHING: no descriptor here belongs to the child, because this
// process does not create the child.
func superviseTarget(t *testing.T) *supervised {
	t.Helper()
	s := &supervised{gateDir: t.TempDir(), runDir: t.TempDir()}
	s.evidence = filepath.Join(s.gateDir, "child-fds.txt")
	s.daemonOut = filepath.Join(s.gateDir, "daemon-output.txt")

	target := writeTarget(t, s.gateDir, "target.sh", s.evidence, true)

	cmd := exec.Command(buildSuperd(t))
	cmd.Env = append(os.Environ(),
		"SUPERD_RUN_DIR="+s.runDir,
		"SUPERD_TARGET_CMD="+target,
		"SUPERD_TICK=100ms",
		"SUPERD_HYST_N=1000", // nothing here injects a fault; escalation must not enter the picture
		"SUPERD_HYST_WINDOW=1h",
	)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}

	// THE LAUNCHER'S descriptor, and it is the ONLY one this gate supplies. Something must play launchd.
	// What the daemon does with its CHILD's descriptors from here is entirely the product's, which is the
	// seam 24OPLOG-P1 lives in. CONTRACT.md §5 records what this does and does not license.
	out, err := os.Create(s.daemonOut)
	if err != nil {
		t.Fatalf("G-OPLOG INCONCLUSIVE: creating the daemon's output file: %v", err)
	}
	cmd.Stdout, cmd.Stderr = out, out
	if err := cmd.Start(); err != nil {
		t.Fatalf("G-OPLOG INCONCLUSIVE: could not start cmd/superd: %v", err)
	}
	s.cmd = cmd
	t.Cleanup(func() {
		if s.cmd != nil && s.cmd.Process != nil {
			_ = syscall.Kill(-s.cmd.Process.Pid, syscall.SIGKILL) // the group: the daemon AND its children
		}
		_ = out.Close()
	})
	return s
}

// writeTarget writes the supervised target: a POSIX script that measures its OWN descriptors against a
// live /dev/null control, writes both markers, and then either stays alive (the supervised copy) or
// returns (the control copy). ONE template, so the control and the supervised target cannot drift apart —
// a control that measured something else would be a control of nothing.
//
// It duplicates fd 1 and fd 2 to fds 8 and 9 BEFORE anything else and stats those. That is not decoration:
// `$(stat …)` runs inside a command substitution, which replaces stdout with a pipe, so stat-ing
// /dev/fd/1 there measures the substitution's own pipe and reports a Fifo over a process whose stdout is
// the null device. Measured, and it is exactly the shape of a check that reports success while observing
// the wrong object.
func writeTarget(t *testing.T, dir, name, evidence string, stayAlive bool) string {
	t.Helper()
	tail := ""
	if stayAlive {
		tail = "exec sleep 3600\n"
	}
	script := "#!/bin/sh\n" +
		"# gates/operator-log — the supervised target. It is given NO descriptors by the gate.\n" +
		"exec 8>&1 9>&2\n" +
		"out=" + shQuote(evidence) + "\n" +
		": > \"${out}\"\n" +
		"for pair in \"1 8\" \"2 9\"; do\n" +
		"  set -- ${pair}\n" +
		"  if s=\"$(stat -f '%d %i %HT' \"/dev/fd/$2\" 2>/dev/null)\"; then\n" +
		"    printf 'fd%s\\t%s\\n' \"$1\" \"${s}\" >> \"${out}\"\n" +
		"  else\n" +
		"    printf 'fd%s\\tUNREADABLE\\n' \"$1\" >> \"${out}\"\n" +
		"  fi\n" +
		"done\n" +
		"printf 'null\\t%s\\n' \"$(stat -f '%d %i %HT' /dev/null 2>/dev/null)\" >> \"${out}\"\n" +
		"printf '%s\\n' " + shQuote(markerOut) + "\n" +
		"printf '%s\\n' " + shQuote(markerErr) + " >&2\n" +
		tail
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatalf("G-OPLOG INCONCLUSIVE: writing the supervised target %s: %v", name, err)
	}
	return path
}

// buildSuperd builds the real daemon. Its absence is a legitimate RED for gates/superd; here it is
// INCONCLUSIVE, because a daemon that does not exist has not discarded anything.
func buildSuperd(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "superd")
	build := exec.Command("go", "build", "-o", bin, "./cmd/superd")
	build.Dir = repoRoot(t)
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("G-OPLOG INCONCLUSIVE: `go build ./cmd/superd` failed, so there is no supervisor to ask\n"+
			"about. That is gates/superd's finding, not this unit's.\n%s", out)
	}
	return bin
}

type fdReading struct {
	dev, ino, kind string
	unreadable     bool
}

func (r fdReading) String() string {
	if r.unreadable {
		return "NOT OPEN"
	}
	return fmt.Sprintf("dev=%s ino=%s (%s)", r.dev, r.ino, r.kind)
}

// waitForChildSelfMeasurement polls until the supervised child has reported its own descriptors. A child
// that never runs is gates/superd's finding, so the timeout here is INCONCLUSIVE and never a pass.
func (s *supervised) waitForChildSelfMeasurement(t *testing.T) map[string]fdReading {
	t.Helper()
	deadline := time.Now().Add(budget)
	for {
		if fds := parseReadings(s.evidenceText(t)); len(fds) >= 3 {
			return fds
		}
		if time.Now().After(deadline) {
			t.Fatalf("G-OPLOG INCONCLUSIVE: within %s the supervised child never reported its own\n"+
				"descriptors, so it was never spawned (or died before its first line). That is G-SUPERD-a's\n"+
				"finding — a supervisor that does not keep its target alive — and this gate must not be read\n"+
				"as saying anything about it.\n\nwhat the daemon itself said:\n%s", budget, s.daemonText())
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// waitForDelivery looks for the marker in EVERY place the product put bytes, and nowhere else. It polls,
// because a supervisor that drains its child's pipe on its own cadence is correct and is not required to
// be prompt.
//
// The SECOND and later calls wait only a grace period, not the whole budget: the first call has already
// spent the full budget watching these same two channels, and re-spending it per marker only makes a RED
// gate slower. Both markers are written by the same process in the same instant, so a delivery mechanism
// that has not carried one within the budget is not about to carry the other two seconds later.
func (s *supervised) waitForDelivery(t *testing.T, marker string) (string, bool) {
	t.Helper()
	wait := budget
	if s.polled {
		wait = 2 * time.Second
	}
	s.polled = true
	deadline := time.Now().Add(wait)
	for {
		if strings.Contains(s.daemonText(), marker) {
			return "the daemon's own output", true
		}
		if where, ok := s.searchRunDir(t, marker); ok {
			return where, true
		}
		if time.Now().After(deadline) {
			return "", false
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// searchRunDir searches SUPERD_RUN_DIR — everything the product created there, recursively. The gate's own
// files are not here: they live in gateDir, and that separation is what stops this gate finding its own
// marker in its own target script and reporting a delivery that never happened (docs/04 #3).
func (s *supervised) searchRunDir(t *testing.T, marker string) (string, bool) {
	t.Helper()
	var found string
	_ = filepath.WalkDir(s.runDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || found != "" {
			return nil
		}
		b, rerr := os.ReadFile(path)
		if rerr != nil {
			return nil
		}
		if strings.Contains(string(b), marker) {
			found = path
		}
		return nil
	})
	return found, found != ""
}

func (s *supervised) evidenceText(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(s.evidence)
	if err != nil {
		return "(the child wrote no self-measurement)"
	}
	return string(b)
}

func (s *supervised) daemonText() string {
	b, err := os.ReadFile(s.daemonOut)
	if err != nil {
		return ""
	}
	return string(b)
}

// searchedText renders what was searched, so a RED says where it looked rather than asserting it looked.
func (s *supervised) searchedText() string {
	var b strings.Builder
	fmt.Fprintf(&b, "  - the daemon's own stdout+stderr (%s), %d bytes:\n", s.daemonOut, len(s.daemonText()))
	for _, line := range strings.Split(strings.TrimSpace(s.daemonText()), "\n") {
		if strings.TrimSpace(line) != "" {
			fmt.Fprintf(&b, "      %s\n", line)
		}
	}
	fmt.Fprintf(&b, "  - every file the daemon created under SUPERD_RUN_DIR (%s):\n", s.runDir)
	n := 0
	_ = filepath.WalkDir(s.runDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		info, ierr := d.Info()
		size := int64(-1)
		if ierr == nil {
			size = info.Size()
		}
		fmt.Fprintf(&b, "      %s (%d bytes)\n", path, size)
		n++
		return nil
	})
	if n == 0 {
		b.WriteString("      (none — the daemon created no files at all)\n")
	}
	return b.String()
}

// parseReadings turns the child's self-measurement into readings. Format, one per line:
//
//	fd1\t<dev> <ino> <kind…>      fd2\t…      null\t<dev> <ino> <kind…>
//	fd2\tUNREADABLE
func parseReadings(text string) map[string]fdReading {
	out := map[string]fdReading{}
	for _, line := range strings.Split(text, "\n") {
		parts := strings.SplitN(strings.TrimRight(line, "\r"), "\t", 2)
		if len(parts) != 2 {
			continue
		}
		key, val := parts[0], strings.TrimSpace(parts[1])
		if val == "UNREADABLE" {
			out[key] = fdReading{unreadable: true}
			continue
		}
		fields := strings.Fields(val)
		if len(fields) < 2 {
			continue
		}
		out[key] = fdReading{dev: fields[0], ino: fields[1], kind: strings.Join(fields[2:], " ")}
	}
	return out
}

func shQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found walking up from cwd")
		}
		dir = parent
	}
}
