//go:build gate

// Shared harness for gates/record-wiring. Not a gate file (no `g*_*.go` name), so the mutant runner's
// enumeration does not read it as one.
//
// It mirrors gates/verbs-substance' proven clean-clone real-binary idiom rather than importing it: a gate
// unit that depends on another unit's helpers reds when that unit is re-shaped, for a reason that is not a
// defect. Self-contained is the standing choice here (gates/wire and gates/verbs-substance each carry their
// own copy for the same reason).
//
// CONTRACT.md §0 forbids this package from constructing a knowledge.Store, calling Append, or calling
// VerifyRecord. Nothing in this file does; the only product artifacts it touches are the built binary, the
// wire, and the store FILE.
package recordwiring

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	bootBudget   = 30 * time.Second
	streamBudget = 30 * time.Second
)

// cloneHEAD makes a clean clone of HEAD. A clean clone, not the working tree: an uncommitted file that makes
// the surface work is exactly the drift the exam exists to catch (gates/D0/g01_clean_clone_test.go).
func cloneHEAD(t *testing.T) string {
	t.Helper()
	root := repoRoot(t)
	clone := filepath.Join(t.TempDir(), "clone")
	if out, err := runIn(t, root, nil, "git", "clone", "--quiet", "--no-hardlinks", root, clone); err != nil {
		t.Fatalf("record-wiring: git clone failed: %v\n%s", err, out)
	}
	return clone
}

// bootFixtureBinary `just run`s a clone WITH SCD_BUILD_TAGS=gate so run.sh builds the daemon //go:build gate
// (docs/08 §3 fixture provider) and the verbs genuinely answer rather than 503-ing on an unbound model.
// Returns the clone dir, the base URL and the per-run token.
func bootFixtureBinary(t *testing.T) (clone, base, token string) {
	t.Helper()
	clone = cloneHEAD(t)
	env := append(os.Environ(), "SCD_BUILD_TAGS=gate")
	if out, err := runIn(t, clone, env, "just", "run"); err != nil {
		t.Fatalf("record-wiring: `just run` (SCD_BUILD_TAGS=gate) did not succeed from a clean clone.\n%s", out)
	}
	t.Cleanup(func() {
		_, _ = runIn(t, clone, nil, "just", "run-stop")
		killDaemon(t, clone) // belt and braces: a directly-relaunched daemon is not in .run/pids
	})
	base, token = readWire(t, clone)
	return clone, base, token
}

// readWire reads the address+token the daemon publishes (docs/05 §4, docs/07 §2).
func readWire(t *testing.T, clone string) (base, token string) {
	t.Helper()
	base = strings.TrimSpace(readRunFile(t, clone, "address"))
	if base == "" {
		t.Fatal("record-wiring: .run/address is empty after boot (docs/05 §4 requires it).")
	}
	token = strings.TrimSpace(readRunFile(t, clone, "token"))
	if token == "" {
		t.Fatal("record-wiring: .run/token missing/empty after boot (docs/07 §2 requires a per-run token).")
	}
	return base, token
}

func readRunFile(t *testing.T, clone, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(clone, ".run", name))
	if err != nil {
		t.Fatalf("record-wiring: .run/%s missing after boot (%v).", name, err)
	}
	return string(b)
}

// get issues a bearer-authed GET and returns the status and body.
func get(t *testing.T, base, path, token string) (int, []byte) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, strings.TrimRight(base, "/")+path, nil)
	if err != nil {
		t.Fatalf("record-wiring: building GET %s: %v", path, err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req) //nolint:gosec // loopback address from .run/address
	if err != nil {
		t.Fatalf("record-wiring: GET %s errored at the transport level: %v", path, err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<22))
	return resp.StatusCode, body
}

// getRows GETs an array-of-objects surface and returns the decoded rows. A non-200 or a non-array is fatal:
// this package's assertions are about WHAT IS IN the array, and an undecodable body must never read as zero
// rows (an empty input set reports success forever).
func getRows(t *testing.T, base, path, token string) []map[string]json.RawMessage {
	t.Helper()
	code, body := get(t, base, path, token)
	if code != http.StatusOK {
		t.Fatalf("record-wiring: GET %s returned %d, want 200 (docs/07 §3 read surface).\nbody: %s", path, code, body)
	}
	var rows []map[string]json.RawMessage
	if err := json.Unmarshal(body, &rows); err != nil {
		t.Fatalf("record-wiring: GET %s did not decode to a JSON array of objects (docs/07 §3): %v\nbody: %s",
			path, err, body)
	}
	return rows
}

// rowText renders one served row as the text a content correlation is asked against: every field verbatim,
// PLUS the base64 `body` decoded. envelope.Envelope.Body is []byte and therefore base64 on the wire, so a
// substring test over the raw JSON alone would silently never match (H-p75-1's discriminator lives there).
func rowText(row map[string]json.RawMessage) string {
	var b strings.Builder
	raw, _ := json.Marshal(row)
	b.Write(raw)
	if v, ok := row["body"]; ok {
		var decoded []byte
		if err := json.Unmarshal(v, &decoded); err == nil {
			b.WriteString("\n")
			b.Write(decoded)
		}
	}
	return b.String()
}

// --- SSE ---------------------------------------------------------------------------------------

type sseEvent struct {
	name string
	data string
}

// postSSE issues a bearer-authed POST and returns the parsed SSE events. Tolerant by design: a non-SSE body
// parses to zero events, so an assertion fails legibly RED rather than hanging.
func postSSE(t *testing.T, base, path, token, body string) []sseEvent {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, strings.TrimRight(base, "/")+path, strings.NewReader(body))
	if err != nil {
		t.Fatalf("record-wiring: building POST %s: %v", path, err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	client := &http.Client{Timeout: streamBudget}
	resp, err := client.Do(req) //nolint:gosec // loopback address from .run/address
	if err != nil {
		t.Fatalf("record-wiring: POST %s did not stream a response within %s: %v", path, streamBudget, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return parseSSE(string(raw))
}

func parseSSE(raw string) []sseEvent {
	var events []sseEvent
	var name string
	var data []string
	flush := func() {
		if name == "" && len(data) == 0 {
			return
		}
		events = append(events, sseEvent{name: name, data: strings.Join(data, "\n")})
		name, data = "", nil
	}
	for _, line := range strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n") {
		if line == "" {
			flush()
			continue
		}
		if strings.HasPrefix(line, ":") {
			continue
		}
		field, val, _ := strings.Cut(line, ":")
		val = strings.TrimPrefix(val, " ")
		switch field {
		case "event":
			name = val
		case "data":
			data = append(data, val)
		}
	}
	flush()
	return events
}

// terminalResult returns the single terminal `result` event's data. Exactly one is required: gates/L5 and
// gates/verbs-substance own that property, and here its absence means the DRIVE failed, not that the record
// did — so it is reported as such rather than as a record finding.
func terminalResult(t *testing.T, events []sseEvent, path string) string {
	t.Helper()
	var results []sseEvent
	for _, ev := range events {
		if ev.name == "result" {
			results = append(results, ev)
		}
	}
	if len(results) != 1 {
		names := make([]string, 0, len(events))
		for _, ev := range events {
			names = append(names, ev.name)
		}
		t.Fatalf("record-wiring INCONCLUSIVE: POST %s streamed %d `result` events, want exactly 1. The DRIVE\n"+
			"failed, so nothing here is a statement about the record. Events: [%s]",
			path, len(results), strings.Join(names, " "))
	}
	return results[0].data
}

// --- process control ------------------------------------------------------------------------------

// killDaemon stops the running scd WITHOUT `just run-stop`, which removes .run/ and with it store.db.
// CONTRACT.md §8: a tamper that cannot survive a restart cannot test a boot-time verifier.
func killDaemon(t *testing.T, clone string) {
	t.Helper()
	pids, err := os.ReadFile(filepath.Join(clone, ".run", "pids"))
	if err != nil {
		return
	}
	// SIGTERM, then SIGKILL any straggler — scripts/run-stop.sh's own escalation, because a stop that
	// leaks a process is a fake control (docs/02 §4.1). Liveness is read from `kill -0`'s EXIT STATUS, not
	// from parsing `ps` output: the first draft of this helper scanned `ps -p <pid>` for the pid and hung
	// for its full budget against a daemon that SIGTERM had already stopped in under a second (measured).
	alive := func(p string) bool { _, err := runIn(t, clone, nil, "/bin/kill", "-0", p); return err == nil }
	for _, p := range strings.Fields(string(pids)) {
		_, _ = runIn(t, clone, nil, "/bin/kill", p)
	}
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		any := false
		for _, p := range strings.Fields(string(pids)) {
			if alive(p) {
				any = true
			}
		}
		if !any {
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
	for _, p := range strings.Fields(string(pids)) {
		_, _ = runIn(t, clone, nil, "/bin/kill", "-9", p)
	}
	time.Sleep(500 * time.Millisecond)
	for _, p := range strings.Fields(string(pids)) {
		if alive(p) {
			t.Fatalf("record-wiring: pid %s survived SIGTERM and SIGKILL (pids %q).", p, strings.TrimSpace(string(pids)))
		}
	}
}

// relaunch starts the ALREADY-BUILT product binary against the SAME run dir, which is verbatim what
// scripts/run.sh:151 does (`.run/scd --run-dir .run`, SC_LOADOUT threaded). It returns whether the daemon
// published a wire within the budget; the caller decides what a non-publish means.
//
// It removes address+token first, so "the wire is up" cannot be satisfied by the PREVIOUS boot's files —
// a check-then-use on a stale artifact is docs/04's own shape, and it would turn a fail-closed refusal into
// a green.
func relaunch(t *testing.T, clone string) bool {
	t.Helper()
	run := filepath.Join(clone, ".run")
	for _, f := range []string{"address", "token", "pids"} {
		_ = os.Remove(filepath.Join(run, f))
	}
	cmd := exec.Command(filepath.Join(run, "scd"), "--run-dir", run)
	cmd.Dir = clone
	cmd.Env = append(os.Environ(), "SC_LOADOUT="+filepath.Join(run, "loadout.json"))
	log, err := os.Create(filepath.Join(run, "scd.relaunch.log"))
	if err != nil {
		t.Fatalf("record-wiring: creating the relaunch log: %v", err)
	}
	cmd.Stdout, cmd.Stderr = log, log
	if err := cmd.Start(); err != nil {
		t.Fatalf("record-wiring: relaunching the product binary failed to start: %v", err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill() })
	// REAP IT. A relaunched daemon is a CHILD of the test process (the `just run` one is not — it is
	// orphaned to init and reaped there). An unwaited child that exits becomes a ZOMBIE, and `kill -0`
	// SUCCEEDS on a zombie — so without this, killDaemon reads a stopped daemon as still running and the
	// gate reds on its own harness. Measured: the daemon exited on SIGTERM in 259ms and killDaemon still
	// reported it surviving SIGKILL 10.5s later.
	go func() { _ = cmd.Wait() }()
	_ = os.WriteFile(filepath.Join(run, "pids"), []byte(fmt.Sprintf("%d\n", cmd.Process.Pid)), 0o644)

	deadline := time.Now().Add(bootBudget)
	for time.Now().Before(deadline) {
		a, aerr := os.Stat(filepath.Join(run, "address"))
		k, kerr := os.Stat(filepath.Join(run, "token"))
		if aerr == nil && kerr == nil && a.Size() > 0 && k.Size() > 0 {
			return true
		}
		time.Sleep(200 * time.Millisecond)
	}
	return false
}

func relaunchLog(t *testing.T, clone string) string {
	t.Helper()
	b, _ := os.ReadFile(filepath.Join(clone, ".run", "scd.relaunch.log"))
	return string(b)
}

// --- misc ----------------------------------------------------------------------------------------

func runIn(t *testing.T, dir string, env []string, name string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	if env != nil {
		cmd.Env = env
	}
	out, err := cmd.CombinedOutput()
	return string(out), err
}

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
			t.Fatal("record-wiring: could not find repo root (no go.mod above the test dir).")
		}
		dir = parent
	}
}
