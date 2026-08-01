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
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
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

	_ "modernc.org/sqlite" // the gate's own tool for writing the store FILE; never the product's door.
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
	_, events, _ := postSSEStatus(t, base, path, token, body)
	return events
}

// postSSEStatus is postSSE plus the two things a verb's REFUSAL is carried by. A verb can decline in two
// structurally different ways and G-REC-d has to tell them apart from each other AND from a broken drive:
// recordBacked declines with an HTTP 503 and a plain-text body (no events at all), while a fail-closed
// record write declines INSIDE a 200 stream with an `error` event. A helper that returned only the events
// would read the first case as "zero events" — indistinguishable from a daemon that never answered.
func postSSEStatus(t *testing.T, base, path, token, body string) (int, []sseEvent, string) {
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
	return resp.StatusCode, parseSSE(string(raw)), string(raw)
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

// --- forging the store FILE -------------------------------------------------------------------------
//
// CONTRACT.md §0 forbids this package from constructing a knowledge.Store, calling Append, or calling
// VerifyRecord. Writing the sqlite FILE with the gate's own driver is not that door — it is the attacker's
// door, which is the whole point: the finding is that the HARNESS has always been the record's only writer.
//
// THE FORGERY IS AN INSERT, NOT AN UPDATE. The append-only triggers refuse raw UPDATE and DELETE and do not
// refuse INSERT, so fabricating an audit entry needs no DDL at all — a cheaper attack than the one the hash
// chain was built for, not a contrived one.
//
// AND IT IS COMPETENTLY CHAINED, which is an amendment with a measured reason (24REC-P6 fix property 3,
// H-b45-4). `chainRow` is an UNKEYED SHA-256 over public columns, so a forger computes a valid prev_hash
// and a valid row_hash with no product secret; a forgery that does NOT is caught by the chain walk, which
// is a weaker attack than the one the appliance actually faces. The earlier form of this helper wrote 64
// zeros as prev_hash onto an EMPTY record, so the only detection it ever exercised was *chain break at
// seq 1* — it would have been green against a verifier that checked nothing but whether row 1 chains to
// genesis (the builder measured this and filed it as H-b45-4). What catches THIS row is the out-of-table
// ANCHOR's count, and nothing else.

const (
	forgedID   = "24REC-P5-FORGED-AUDIT-ENTRY"
	forgedBody = "THIS ANSWER WAS NEVER GIVEN BY THE APPLIANCE"
	// forgedTimeNS is 2026-08-01T00:00:00Z, matching the envelope's own `time` string. Only this integer
	// enters the row hash; the string rides inside `data`.
	forgedTimeNS  = int64(1754006400000000000)
	forgedKind    = "answer"
	forgedClass   = "unclassified"
	forgedEnvTime = "2026-08-01T00:00:00Z"
)

// forgedEnvelope is a PLAUSIBLE answer envelope: the point is not a malformed row (which a decoder might
// drop by accident and look like a refusal) but a well-formed fabrication that only the record's own
// tamper-evidence can expose. Its two markers are deliberately split — `id` rides in the row's own columns
// and therefore in the served envelope's `id`, while `forgedBody` rides inside `body`, which is []byte and
// therefore base64 on the wire, so a design that served only the body would still be caught.
func forgedEnvelope() []byte {
	claims := []byte(`[{"text":"` + forgedBody + `","citations":["fixture-known-1"],"class":"measured"}]`)
	env := map[string]any{
		"id":    forgedID,
		"time":  forgedEnvTime,
		"kind":  forgedKind,
		"class": forgedClass,
		"producer": map[string]string{
			"model": "fixture-reason", "tier": "T1", "prompt_version": "prompt-v1-sha256:forged",
		},
		"body": base64.StdEncoding.EncodeToString(claims),
	}
	b, _ := json.Marshal(env)
	return b
}

// chainRowAsAnAttackerWould reproduces the record's row hash from the row's PUBLIC columns. It is the
// attacker's arithmetic, not the product's — no key, no product call, nothing this package is forbidden to
// touch. It is checked against a row the PRODUCT wrote before it is ever used (see forge).
func chainRowAsAnAttackerWould(seq int64, id string, timeNS int64, kind, class string, data []byte, prevHash string) string {
	h := sha256.New()
	var num [8]byte
	binary.BigEndian.PutUint64(num[:], uint64(seq))
	h.Write(num[:])
	h.Write([]byte(id))
	binary.BigEndian.PutUint64(num[:], uint64(timeNS))
	h.Write(num[:])
	h.Write([]byte(kind))
	h.Write([]byte(class))
	h.Write(data)
	h.Write([]byte(prevHash))
	return hex.EncodeToString(h.Sum(nil))
}

// openStoreFile opens the store FILE with the gate's own driver. WAL + a busy timeout because G-REC-d
// forges while the appliance is RUNNING and holding the same file.
func openStoreFile(t *testing.T, dbPath string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+dbPath+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatalf("record-wiring INCONCLUSIVE: opening the store file %s: %v", dbPath, err)
	}
	return db
}

// forge inserts ONE competently-chained fabricated row into `record` and returns the seq it took.
//
// It REQUIRES the record to be non-empty, and that requirement is structural rather than incidental: a
// forgery onto an empty record can only ever be caught by the *chain break at seq 1* branch, so a gate that
// forges onto one has tested a single branch of the detector and would pass against a verifier that
// implemented only that branch (H-b45-4). Every caller drives a verb first.
//
// IT VERIFIES TWO THINGS BEFORE IT TRUSTS ITSELF, and both are anti-vacuity rather than politeness:
//
//  1. That its OWN hash arithmetic reproduces the row hash the PRODUCT wrote for the current tail. If the
//     chain's format ever moves, this helper silently starts producing INCOMPETENT forgeries — which the
//     chain walk catches — and G-REC-d would go GREEN over a live laundering defect while the gate text
//     still claimed to be forging competently. That is a green verdict that never asked the question, so
//     it is INCONCLUSIVE here and never a pass.
//  2. That the row landed. A tamper that silently did not apply is a mutant that mutates nothing and
//     reports success — docs/04 #3, inside the mechanism built to catch it.
func forge(t *testing.T, dbPath string) int64 {
	t.Helper()
	db := openStoreFile(t, dbPath)
	defer db.Close()

	var (
		seq     int64
		id      string
		timeNS  int64
		kind    string
		class   string
		data    []byte
		prev    string
		rowHash string
	)
	err := db.QueryRow(
		`SELECT seq, id, time_unix_ns, kind, class, data, prev_hash, row_hash FROM record ORDER BY seq DESC LIMIT 1`,
	).Scan(&seq, &id, &timeNS, &kind, &class, &data, &prev, &rowHash)
	if err == sql.ErrNoRows {
		t.Fatalf("record-wiring INCONCLUSIVE: the record is EMPTY at the moment of forging. Every caller must\n" +
			"drive a verb first: a forgery onto an empty record exercises only the chain-break-at-seq-1 branch\n" +
			"of the detector (H-b45-4), and the whole point of chaining onto a real tail is to reach the branch\n" +
			"an attacker on a USED appliance actually meets.")
	}
	if err != nil {
		t.Fatalf("record-wiring INCONCLUSIVE: reading the record's tail row to chain onto: %v", err)
	}

	// (1) The self-check. Recompute the PRODUCT's own tail row hash from its stored columns.
	if got := chainRowAsAnAttackerWould(seq, id, timeNS, kind, class, data, prev); got != rowHash {
		t.Fatalf("record-wiring INCONCLUSIVE: this package's reproduction of the record's row hash does NOT\n"+
			"match the hash the PRODUCT wrote for seq %d (recomputed %q, stored %q).\n\n"+
			"The chain's hash construction has moved. Every forgery this helper makes is therefore INCOMPETENT\n"+
			"— it would be caught by the chain walk rather than by the anchor — and a gate asserting that a\n"+
			"COMPETENTLY-chained forgery cannot be laundered would go green without ever having asked its own\n"+
			"question. Re-author against services/knowledge/record_chain.go's chainRow.", seq, got, rowHash)
	}

	next := seq + 1
	body := forgedEnvelope()
	forgedHash := chainRowAsAnAttackerWould(next, forgedID, forgedTimeNS, forgedKind, forgedClass, body, rowHash)
	if _, err := db.Exec(
		`INSERT INTO record (seq, id, time_unix_ns, kind, class, data, prev_hash, row_hash)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		next, forgedID, forgedTimeNS, forgedKind, forgedClass, body, rowHash, forgedHash,
	); err != nil {
		t.Fatalf("record-wiring INCONCLUSIVE: the forged INSERT was refused (%v). The append-only triggers\n"+
			"refuse UPDATE and DELETE, not INSERT; if that changed, these gates are asking the wrong question\n"+
			"and must be re-authored rather than quietly passing.", err)
	}

	// (2) It landed.
	var n int
	if err := db.QueryRow(`SELECT count(*) FROM record WHERE id = ?`, forgedID).Scan(&n); err != nil {
		t.Fatalf("record-wiring INCONCLUSIVE: reading back the forged row: %v", err)
	}
	if n != 1 {
		t.Fatalf("record-wiring INCONCLUSIVE: the forgery did not apply (%d rows with id %q). A tamper that\n"+
			"mutates nothing and reports success is the defect this exam exists to catch.", n, forgedID)
	}
	return next
}

// servesForgery reports whether an operator surface served the fabricated entry. A non-200 is NOT a
// forgery: a surface that REFUSES has served the operator nothing, which is one of the outcomes both
// G-REC-c and G-REC-d accept.
func servesForgery(t *testing.T, base, path, token string) (served bool, code int, body []byte) {
	t.Helper()
	code, body = get(t, base, path, token)
	if code != http.StatusOK {
		return false, code, body
	}
	hay := string(body)
	var rows []map[string]json.RawMessage
	if err := json.Unmarshal(body, &rows); err == nil {
		for _, row := range rows {
			hay += "\n" + rowText(row) // decodes base64 `body`, where the second marker lives
		}
	}
	for _, marker := range []string{forgedID, forgedBody} {
		if strings.Contains(hay, marker) {
			return true, code, body
		}
	}
	return false, code, body
}
