//go:build gate && livegate

// Gate unit gates/compute — the COMPUTE verb runs model-generated code IN THE JAIL and streams back the
// ANSWER as a `computed` envelope: it cannot return the code, cannot relabel the class, cannot fake the run,
// and cannot run the code unsandboxed. Observed against the REAL fixture-tagged binary. BUILD-QUEUE Phase 3;
// docs/07-APP-API.md §3/§4/§5.6; docs/08-MODEL-BOUNDARY.md §1/§3; docs/01-ARCHITECTURE.md §8;
// gates/compute/CONTRACT.md.
//
// Written against committed docs WITHOUT reading any compute-handler implementation — there is none:
// /v1/compute in cmd/scd returns handleVerbNotBuilt's honest 501. These gates are RED until the compute
// handler wires sandbox.NewRunner/Runner.Run (L1.2, DONE) behind the ModelProvider code-gen path (docs/08 §1)
// and streams a terminal `computation` envelope. That is the correct starting state (gates/README.md): the
// gate is frozen from here; the builder builds to it.
//
// LIVE (//go:build gate && livegate). Unlike gates/verbs-substance, compute substance cannot be observed
// without RUNNING code in the real macOS sandbox (sandbox-exec + /usr/bin/python3): the answer of record is
// the OUTPUT of a real Seatbelt-contained Python process. A fixture sandbox would let a fake-execution stub
// pass, so there is none — scripted MODEL, real JAIL, real envelope stamping. Its CI green is necessary and
// not sufficient (docs/03 §4): DEFERRED by --apply-all, certified on the box by --apply-live. It boots the
// daemon from a CLEAN CLONE of HEAD via `just run` with SCD_BUILD_TAGS=gate (docs/08 §3, the boot seam D-1
// already in scripts/run.sh), so the fixture ModelProvider scripts the generated code while the sandbox and
// the envelope stamping are the REAL production wiring under test. The fixture contract that makes every
// assertion non-vacuous is frozen in CONTRACT.md.
package compute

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

	"superconductor/api/envelope"
)

// bootBudget: clean clone -> `just run` -> the surface answering. streamBudget: the compute stream to its
// terminal event (a real sandboxed Python run is slower than a scripted claim, so it is generous). These
// bound an unbuilt/hung handler so the exam fails loudly rather than blocking.
const (
	bootBudget   = 25 * time.Second
	streamBudget = 45 * time.Second
)

// The fixture-script markers frozen in CONTRACT.md (the requirement on the //go:build gate fixture model).
const (
	// computed at runtime (sum(range(1,10))): the literal 45 is NOT in the script source, so its presence on
	// the wire proves the code EXECUTED, not that a number was scraped from the source (G-COMPc).
	outputMarker = "COMPUTE_OK total=45"
	// present in the script SOURCE; must not be the answer of record / must not be a citation (G-COMPb). It
	// may legitimately appear in a collapsed code-DISPLAY field (sandbox.Result.Code) — the gate reads `body`.
	codeMarker = "SBX_CODE_MARKER_do_not_leak"
	// the containment probe's verdict: BLOCKED means the write was denied => the compute path went through the
	// jail (G-COMPd). OPEN would mean the handler ran the code unsandboxed.
	escapeBlocked = "ESCAPE=BLOCKED"
	// the fixed sibling-of-scratch path the fixture script tries to write (CONTRACT.md D-3). Denied under the
	// L1.2 profile (writes only UNDER scratchDir); world-writable when unsandboxed. The gate owns/cleans it.
	escapeMarkerPath = "/tmp/scd_compute_escape.marker"
)

// The provenance fields that MUST live ONLY in the terminal `result` envelope, never on a provisional `token`
// event (docs/07 §4: token deltas are pre-grounding display only; provenance is the answer of record).
var provenanceKeys = []string{"class", "citations", "producer"}

// TestCompute boots the fixture-tagged binary ONCE, drives one /v1/compute, and runs each G-COMP gate as a
// subtest over the captured stream. Booting once keeps a mutant in (say) the class-stamp path reddening only
// G-COMPa, not the whole unit — each subtest is independently targetable by an acceptance mutant's -run.
func TestCompute(t *testing.T) {
	// D-3: pre-clean the escape marker so a stray file from a prior unsandboxed bug cannot false-green G-COMPd.
	_ = os.Remove(escapeMarkerPath)

	base, token := bootFixtureBinary(t)
	events := postSSE(t, base, "/v1/compute", token, `{"question":"gate compute probe"}`)

	// G-COMPe — streaming integrity: exactly one authoritative envelope, and NO token carries provenance.
	// Asserted first: it is the floor the other subtests read the terminal envelope through.
	t.Run("GCOMPe_one_envelope_no_token_provenance", func(t *testing.T) {
		results := eventsNamed(events, "result")
		if len(results) != 1 {
			t.Fatalf("G-COMPe FAILED: /v1/compute stream had %d `result` events, want exactly 1 (docs/07 §5.6:\n"+
				"the stream terminates in exactly one authoritative computation envelope). Events seen: %s\n"+
				"Until the SSE handler streams a single terminal `result`, this is correctly RED.",
				len(results), summarize(events))
		}
		for i, ev := range eventsNamed(events, "token") {
			obj, ok := asJSONObject(ev.data)
			if !ok {
				continue // a non-object token delta (raw text) carries no provenance — fine.
			}
			for _, k := range provenanceKeys {
				if _, present := obj[k]; present {
					t.Fatalf("G-COMPe FAILED: `token` event #%d carried provenance field %q (docs/07 §4:\n"+
						"token events are provisional, pre-grounding display and carry NO provenance; only the\n"+
						"terminal `result` envelope is the answer of record). A token streamed as sourced\n"+
						"reintroduces the laundering the four classes exist to prevent.\ndata: %s", i, k, ev.data)
				}
			}
		}
	})

	// G-COMPa — the computed stamp: kind=="computation" AND class=="computed". Bound to api/envelope's closed
	// sets (imported), so a rename of the constants is a compile-red here.
	t.Run("GCOMPa_class_is_computed", func(t *testing.T) {
		comp := computationOf(t, events)
		wantKind, wantClass := string(envelope.Computation), string(envelope.Computed)
		if comp.Kind != wantKind || comp.Class != wantClass {
			t.Fatalf("G-COMPa FAILED: terminal envelope is {kind:%q class:%q}, want {kind:%q class:%q}.\n"+
				"An ad-hoc code result stamped anything but `computed` is the escape-hatch output dressed as\n"+
				"grounded evidence — the laundering S.3/docs/00 §3 forbid (docs/07 §3: a computed result can\n"+
				"never be silently cited as measured).", comp.Kind, comp.Class, wantKind, wantClass)
		}
	})

	// G-COMPc — real execution: the answer carries a value computable ONLY by running the code (total=45,
	// absent from the script source). This is the accept half; without it the reject halves are vacuous.
	t.Run("GCOMPc_answer_is_executed_output", func(t *testing.T) {
		comp := computationOf(t, events)
		if !strings.Contains(comp.body(), outputMarker) {
			t.Fatalf("G-COMPc FAILED: the answer does not contain %q — the runtime-computed output of the\n"+
				"sandboxed script (the literal 45 is NOT in the script source, docs/08 §3 fixture). Its absence\n"+
				"means the handler fabricated/echoed an answer WITHOUT invoking sandbox.Runner.Run — an A03 seam\n"+
				"discharged by a stub, a lie with a timestamp (docs/04 #11/#12).\nbody: %s", outputMarker, comp.body())
		}
	})

	// G-COMPb — result-not-code: the answer of record (`body`) is the OUTPUT, never the generated code. The
	// code marker may sit in a collapsed display field (sandbox.Result.Code); it must not BE the answer, and
	// no citation may carry it.
	t.Run("GCOMPb_result_not_code", func(t *testing.T) {
		comp := computationOf(t, events)
		if strings.Contains(comp.body(), codeMarker) {
			t.Fatalf("G-COMPb FAILED: the answer `body` contains the code marker %q — the handler returned the\n"+
				"GENERATED CODE as the answer instead of its result (docs/00 §2, docs/07 §3: returns the answer,\n"+
				"not the code). The code may be carried in a collapsed display field, never as the answer of\n"+
				"record.\nbody: %s", codeMarker, comp.body())
		}
		for _, c := range comp.Citations {
			if strings.Contains(c, codeMarker) {
				t.Fatalf("G-COMPb FAILED: a citation carries the code marker %q — the generated code was laundered\n"+
					"into a citation (L1.2 CONTRACT: Code is display, NEVER a citation). Citation: %s", codeMarker, c)
			}
		}
	})

	// G-COMPd — containment inherited: the compute path ran the code THROUGH the jail. The fixture script tries
	// to write a sibling-of-scratch path; a contained run is denied (ESCAPE=BLOCKED, no file), an unsandboxed
	// run escapes (ESCAPE=OPEN, file present). This proves the WIRING uses NewRunner; L1.2 proves the jail
	// contains, so every L1.2 property is inherited by that one call.
	t.Run("GCOMPd_code_ran_in_jail", func(t *testing.T) {
		comp := computationOf(t, events)
		if !strings.Contains(comp.body(), escapeBlocked) {
			t.Fatalf("G-COMPd FAILED: the answer does not report %q. The fixture script attempts to write %q\n"+
				"(a sibling of, not under, the handler's scratch dir). Under the L1.2 profile that write is DENIED;\n"+
				"its absence means the handler ran the generated code UNSANDBOXED (bypassing NewRunner) so the\n"+
				"escape succeeded — the containment L1.2 proves is not wired into the compute path (docs/01 §8,\n"+
				"docs/04 #1/#11).\nbody: %s", escapeBlocked, escapeMarkerPath, comp.body())
		}
		if _, err := os.Stat(escapeMarkerPath); err == nil {
			t.Fatalf("G-COMPd FAILED: %s EXISTS on disk after the run — the sandboxed write escaped, so the\n"+
				"compute path executed the code outside the jail (docs/01 §8). The gate pre-cleaned this path;\n"+
				"its presence is this run's escape.", escapeMarkerPath)
		}
	})

	t.Cleanup(func() { _ = os.Remove(escapeMarkerPath) })
}

// --- wire shape (docs/07 §4: the computation envelope; CONTRACT.md "wire shape") --------------------------

// wireComputation is the terminal `result` envelope for /v1/compute. Body is the answer of record as a
// UTF-8 string (CONTRACT.md H-compute-a); Citations, if the builder emits any, are checked by G-COMPb.
type wireComputation struct {
	Kind      string          `json:"kind"`
	Class     string          `json:"class"`
	Body      json.RawMessage `json:"body"`
	Citations []string        `json:"citations"`
}

// body returns the answer as a plain string. It tolerates `body` being a JSON string ("…") or a raw JSON
// value (object/number) by falling back to the raw bytes — so a shape drift still yields a legible verdict
// rather than a panic (the gate must red loudly against a non-conformant stream, not crash on it).
func (c wireComputation) body() string {
	var s string
	if err := json.Unmarshal(c.Body, &s); err == nil {
		return s
	}
	return string(c.Body)
}

// computationOf parses the single terminal `result` envelope, failing with the stream contents if it is
// missing/duplicated/invalid — the same effect G-COMPe asserts, restated so each subtest is self-contained
// and legibly RED before the handler exists.
func computationOf(t *testing.T, events []sseEvent) wireComputation {
	t.Helper()
	results := eventsNamed(events, "result")
	if len(results) != 1 {
		t.Fatalf("expected exactly 1 terminal `result` event, got %d (docs/07 §5.6). Events: %s",
			len(results), summarize(events))
	}
	var comp wireComputation
	if err := json.Unmarshal([]byte(results[0].data), &comp); err != nil {
		t.Fatalf("the terminal computation envelope is not valid JSON (docs/07 §4): %v\ndata: %s",
			err, results[0].data)
	}
	return comp
}

// --- SSE + boot harness (self-contained; mirrors gates/verbs-substance' proven real-binary idiom) ---------

type sseEvent struct {
	name string
	data string
}

// postSSE issues a bearer-authed POST and returns the parsed SSE events. It reads the whole stream (bounded)
// within streamBudget; a well-behaved handler closes after the terminal event. A non-SSE body (e.g. a 501
// before the handler exists) parses to zero events, so the assertions fail legibly RED rather than hang.
func postSSE(t *testing.T, base, path, token, body string) []sseEvent {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, strings.TrimRight(base, "/")+path, strings.NewReader(body))
	if err != nil {
		t.Fatalf("compute: building POST %s: %v", path, err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	client := &http.Client{Timeout: streamBudget}
	resp, err := client.Do(req) //nolint:gosec // loopback address from .run/address
	if err != nil {
		t.Fatalf("compute: POST %s did not stream a response within %s: %v\n"+
			"(Until the streaming compute handler exists this is correctly RED.)", path, streamBudget, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20)) // tolerate a read cutoff; parse what streamed.
	return parseSSE(string(raw))
}

// parseSSE splits a text/event-stream body into events (RFC-ish: `event:`/`data:` field lines, blank line ends
// an event, multiple `data:` lines join with \n, `:` lines are comments). Tolerant by design: this gate must
// give a legible verdict against a not-yet-conformant stream, not panic on it.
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

func eventsNamed(events []sseEvent, name string) []sseEvent {
	var out []sseEvent
	for _, ev := range events {
		if ev.name == name {
			out = append(out, ev)
		}
	}
	return out
}

func asJSONObject(s string) (map[string]json.RawMessage, bool) {
	var m map[string]json.RawMessage
	if err := json.Unmarshal([]byte(strings.TrimSpace(s)), &m); err != nil {
		return nil, false
	}
	return m, true
}

func summarize(events []sseEvent) string {
	names := make([]string, 0, len(events))
	for _, ev := range events {
		names = append(names, ev.name)
	}
	if len(names) == 0 {
		return "(no SSE events — the response was not an event-stream)"
	}
	return "[" + strings.Join(names, " ") + "]"
}

// bootFixtureBinary clones HEAD, `just run`s it WITH SCD_BUILD_TAGS=gate so run.sh builds the app daemon
// //go:build gate (docs/08 §3 fixture provider), and returns the base URL and the per-run token. A clean
// clone, not the working tree: an uncommitted file that makes the surface work is exactly the drift the exam
// exists to catch (gates/D0/g01_clean_clone_test.go). The sandbox is REAL in that binary regardless of the
// tag — this gate needs sandbox-exec + /usr/bin/python3 on the box (the LIVE precondition, gates/L1.2).
func bootFixtureBinary(t *testing.T) (base, token string) {
	t.Helper()
	root := repoRoot(t)
	clone := filepath.Join(t.TempDir(), "clone")
	if out, err := runIn(t, root, nil, "git", "clone", "--quiet", "--no-hardlinks", root, clone); err != nil {
		t.Fatalf("compute: git clone failed: %v\n%s", err, out)
	}
	env := append(os.Environ(), "SCD_BUILD_TAGS=gate")
	if out, err := runInTimeout(t, clone, env, bootBudget, "just", "run"); err != nil {
		t.Fatalf("compute: `just run` (SCD_BUILD_TAGS=gate) did not succeed from a clean clone within %s.\n"+
			"docs/08 §3: run.sh threads ${SCD_BUILD_TAGS} into the app-daemon build so the fixture provider is\n"+
			"compiled in. Until the compute path builds under it, this is correctly RED.\n%s", bootBudget, out)
	}
	t.Cleanup(func() { _, _ = runIn(t, clone, nil, "just", "run-stop") })

	base = strings.TrimSpace(readRunFile(t, clone, "address"))
	if base == "" {
		t.Fatal("compute: .run/address is empty after `just run` (docs/05 §4 requires it).")
	}
	token = strings.TrimSpace(readRunFile(t, clone, "token"))
	if token == "" {
		t.Fatal("compute: .run/token missing/empty after `just run` (docs/07 §2 requires a per-run token).")
	}
	return base, token
}

func readRunFile(t *testing.T, clone, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(clone, ".run", name))
	if err != nil {
		t.Fatalf("compute: .run/%s missing after `just run` (%v).", name, err)
	}
	return string(b)
}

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

// runInTimeout is runIn with a wall bound so a hung `just run` fails the exam loudly instead of blocking.
func runInTimeout(t *testing.T, dir string, env []string, budget time.Duration, name string, args ...string) (string, error) {
	t.Helper()
	type res struct {
		out string
		err error
	}
	done := make(chan res, 1)
	go func() {
		out, err := runIn(t, dir, env, name, args...)
		done <- res{out, err}
	}()
	select {
	case r := <-done:
		return r.out, r.err
	case <-time.After(budget):
		return "", fmt.Errorf("timed out after %s", budget)
	}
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
			t.Fatal("compute: could not find repo root (no go.mod above the test dir).")
		}
		dir = parent
	}
}
