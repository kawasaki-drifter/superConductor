//go:build gate

// Gates G-DISP-a/b/c/d/e/f — the H-L57-2 Ask-dispatch seam: `POST /v1/ask` must route a plain-language
// request to the right existing assembler (answer/report/computation) and stamp the chosen `kind`, while
// `/v1/report` and `/v1/compute` stay independently correct as direct doors. CONTRACT.md;
// docs/design/L5.7-unified-shell.md P12; OPEN-FINDINGS.md H-L57-2. G-DISP-f (CONTRACT.md §1a) was added
// post-acceptance against 24DISP-P1, a LIVE-measured hole the CONTRACT's own §2 predicted in advance.
//
// It boots the app daemon from a CLEAN CLONE of HEAD via `just run` with SCD_BUILD_TAGS=gate, exactly as
// gates/verbs-substance and gates/compute do (docs/08 §3): the fixture-tagged build swaps in a
// deterministic scripted reason model (verbs_gate.go) AND a deterministic scripted code model
// (compute_gate.go) at the composition root, so BOTH doors this dispatcher must route between are live and
// fast without needing real Ollama weights. Routing is a WIRING property (which assembler gets called),
// not a grounding-QUALITY property, so the cheap fixture tier is the correct one — gates/L1.3/L5.7's LIVE
// tier exists for the different question of whether real semantic grounding holds, which this unit does
// not re-decide (CONTRACT.md §0).
//
// Written against docs/design/L5.7-unified-shell.md P12 and TODO-L5.7-shell.md Step 1b WITHOUT reading any
// dispatcher implementation — there is none: `cmd/scd/verbs.go`'s handleAsk calls streamAnswer directly and
// nothing in the request path can reach streamReport or the compute pipeline from POST /v1/ask (confirmed
// absent at verbs.go:245-283). This gate is RED until a dispatcher exists. That is the correct starting
// state (gates/README.md): frozen from here; the builder builds to it.
package askdispatch

import (
	"encoding/json"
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
	bootBudget   = 20 * time.Second
	streamBudget = 30 * time.Second
)

// The three unambiguous fixture requests P12 names: a question, a request for a document, a request for a
// calculation. Deliberately plain English with no special token the fixture corpus's keyword-scoped extra
// claims (verbs_gate.go's "convoy"/"unbacked"/"miscased"/"projection"/"upgrade"/"frameclass") key off of —
// this unit does not need or want those extra claims, only the base fixture set every question gets.
const (
	documentShapedRequest    = "Write a report describing what the corpus establishes about the appliance."
	calculationShapedRequest = "Calculate 47 times 12 plus the square root of 144."
	plainQuestionRequest     = "What is stated about how the appliance is provisioned?"
)

// TestAskDispatch boots the fixture-tagged binary ONCE and runs each G-DISP gate as a subtest against it —
// same reason gates/verbs-substance does this: a mutant that breaks one branch of the dispatcher should
// only redden the subtest for that branch, not the whole unit.
func TestAskDispatch(t *testing.T) {
	base, token := bootFixtureBinary(t)

	// G-DISP-a — document-shaped /v1/ask routes to the report assembler.
	t.Run("GDISPa_document_shaped_ask_routes_to_report", func(t *testing.T) {
		events := postSSE(t, base, "/v1/ask", token, `{"question":`+jsonStr(documentShapedRequest)+`}`)
		r := terminalOf(t, events)
		if r.Kind != "report" {
			t.Fatalf("G-DISP-a FAILED: an unambiguous document-shaped request through /v1/ask returned "+
				"kind=%q, want %q. P12: a plain-language request for a document must reach AssembleReport "+
				"through the one door, not stay on AssembleAnswer. Events: %s", r.Kind, "report", summarize(events))
		}
		if len(r.Lines) == 0 {
			t.Fatalf("G-DISP-a FAILED: kind=report but Lines is empty — a report with no lines is not an "+
				"honest empty report, it is nothing rendered. Events: %s", summarize(events))
		}
		for _, l := range r.Lines {
			if !isCitedOrUnknown(l) {
				t.Fatalf("G-DISP-a FAILED: a report line is neither cited nor the literal UNKNOWN: %s. "+
					"L3.4's bait-it property (docs/02) must hold through this new door exactly as it holds "+
					"at /v1/report directly (gates/L3).", string(l))
			}
		}
	})

	// G-DISP-b — calculation-shaped /v1/ask routes to the compute pipeline.
	t.Run("GDISPb_calculation_shaped_ask_routes_to_computation", func(t *testing.T) {
		events := postSSE(t, base, "/v1/ask", token, `{"question":`+jsonStr(calculationShapedRequest)+`}`)
		r := terminalOf(t, events)
		if r.Kind != "computation" {
			t.Fatalf("G-DISP-b FAILED: an unambiguous calculation-shaped request through /v1/ask returned "+
				"kind=%q, want %q. P12: a plain-language calculation request must reach the compute pipeline "+
				"through the one door. Events: %s", r.Kind, "computation", summarize(events))
		}
		if r.Class != "computed" {
			t.Fatalf("G-DISP-b FAILED: kind=computation but class=%q, want %q — docs/01 §8: an ad-hoc sandbox "+
				"result is never presented as grounded evidence.", r.Class, "computed")
		}
		if strings.TrimSpace(bodyText(t, r.Body)) == "" {
			t.Fatalf("G-DISP-b FAILED: kind=computation but Body is empty — the fixture code model " +
				"(compute_gate.go) always produces COMPUTE_OK output when the sandbox actually ran; an empty " +
				"body means this branch reached the wire without reaching the real compute pipeline.")
		}
	})

	// G-DISP-c — an unambiguous plain question through /v1/ask still returns kind=="answer" (today's only
	// behaviour, unchanged by the dispatcher's addition).
	t.Run("GDISPc_plain_question_still_answers", func(t *testing.T) {
		events := postSSE(t, base, "/v1/ask", token, `{"question":`+jsonStr(plainQuestionRequest)+`}`)
		r := terminalOf(t, events)
		if r.Kind != "answer" {
			t.Fatalf("G-DISP-c FAILED: an unambiguous plain question through /v1/ask returned kind=%q, "+
				"want %q — the dispatcher must not misroute the case that is today's only behaviour. "+
				"Events: %s", r.Kind, "answer", summarize(events))
		}
	})

	// G-DISP-d — across all three branches, `kind` is present, non-empty, and in the closed set. Distinct
	// from a/b/c: this holds even on the branch(es) that route wrong, so it is a genuine floor, not a
	// restatement of them (docs/03-METHOD.md §4: "both halves, always").
	t.Run("GDISPd_kind_always_stamped_and_closed", func(t *testing.T) {
		for _, req := range []string{documentShapedRequest, calculationShapedRequest, plainQuestionRequest} {
			events := postSSE(t, base, "/v1/ask", token, `{"question":`+jsonStr(req)+`}`)
			r := terminalOf(t, events)
			if r.Kind == "" {
				t.Fatalf("G-DISP-d FAILED: terminal result for %q carries no `kind` at all. Events: %s",
					req, summarize(events))
			}
			if !closedKinds[r.Kind] {
				t.Fatalf("G-DISP-d FAILED: terminal result for %q carries kind=%q, not in the closed set %v.",
					req, r.Kind, closedKindNames())
			}
		}
	})

	// G-DISP-e — /v1/report and /v1/compute remain independently correct: hit directly with equivalent
	// fixtures, they still terminate with the right kind, unaffected by the new /v1/ask dispatcher.
	t.Run("GDISPe_direct_doors_unaffected", func(t *testing.T) {
		events := postSSE(t, base, "/v1/report", token, `{"request":`+jsonStr(documentShapedRequest)+`}`)
		r := terminalOf(t, events)
		if r.Kind != "report" {
			t.Fatalf("G-DISP-e FAILED: /v1/report called directly returned kind=%q, want %q — the dispatcher "+
				"must not alter the direct report door. Events: %s", r.Kind, "report", summarize(events))
		}
		for _, l := range r.Lines {
			if !isCitedOrUnknown(l) {
				t.Fatalf("G-DISP-e FAILED: /v1/report called directly produced an uncited, non-UNKNOWN "+
					"line — that would mean gates/L3's own floor regressed, not this unit, but it is exactly "+
					"the regression this gate exists to catch on this door: %s", string(l))
			}
		}

		events = postSSE(t, base, "/v1/compute", token, `{"question":`+jsonStr(calculationShapedRequest)+`}`)
		r = terminalOf(t, events)
		if r.Kind != "computation" {
			t.Fatalf("G-DISP-e FAILED: /v1/compute called directly returned kind=%q, want %q — the dispatcher "+
				"must not alter the direct compute door. Events: %s", r.Kind, "computation", summarize(events))
		}
	})

	// G-DISP-f — added post-acceptance (24DISP-P1, CONTRACT.md §1a). A census of 15 realistic, non-
	// adversarial plain questions, none a genuine document/calculation request — the ordinary vocabulary of
	// an engineering/provenance corpus (hyphenated part/ticket/revision/sensor IDs, ISO dates, page ranges,
	// passive/intransitive "calculate"/"compute", a question ABOUT a report). Every row must stay on
	// kind=="answer". This is NOT a restatement of G-DISP-c: that pins one hand-picked fixture; this pins a
	// realistic regression set wide enough to constrain a narrowing fix, per the CONTRACT's own §2 hole.
	// Fixture strings are the prover's own census (AUDIT-FINDINGS-2026-09-22-PROVER189.md), reproduced
	// verbatim — not reviewer-invented cases tuned to the known bug.
	t.Run("GDISPf_realistic_plain_questions_stay_on_answer", func(t *testing.T) {
		var misrouted []string
		for _, req := range realisticPlainQuestions {
			events := postSSE(t, base, "/v1/ask", token, `{"question":`+jsonStr(req)+`}`)
			r := terminalOf(t, events)
			if r.Kind != "answer" {
				misrouted = append(misrouted, "got="+r.Kind+" want=answer: "+req)
			}
		}
		if len(misrouted) > 0 {
			t.Fatalf("G-DISP-f FAILED: %d/%d realistic plain questions misrouted off kind==\"answer\":\n%s\n"+
				"24DISP-P1: ordinary appliance-provenance phrasing (hyphenated IDs, dates, passive-voice "+
				"\"calculate\"/\"compute\", questions ABOUT a report) must not be classified as a document or "+
				"calculation request.", len(misrouted), len(realisticPlainQuestions), strings.Join(misrouted, "\n"))
		}
	})
}

// realisticPlainQuestions is 24DISP-P1's own 15-row census (AUDIT-FINDINGS-2026-09-22-PROVER189.md) PLUS
// 24DISP-P2's own 6-row extension (AUDIT-FINDINGS-2026-09-22-PROVER190.md), both reproduced verbatim:
// ordinary factual questions an operator asks a provenance appliance, none of them a document-authoring or
// calculation request, each independently defensible as realistic regardless of what classifyAskKind
// currently does with it. The 24DISP-P2 rows are disjoint from the original 15 by construction (a fresh,
// independently drawn sample) — CONTRACT.md §1a records why widening this SAME census, rather than
// authoring a parallel gate, is this unit's own recommended fix shape for exactly this finding.
var realisticPlainQuestions = []string{
	"What is stated about how sensor 3-1 was provisioned?",
	"Does the corpus mention part number 220-14?",
	"What happened during the maintenance window on 2026-03-11?",
	"Who signed off on revision 4-2 of the enclosure spec?",
	"Was the report filed by the vendor ever reviewed?",
	"Did anyone calculate the tolerance stack-up for this batch?",
	"How was the offset originally computed, according to the log?",
	"What does page 12-13 of the manual say about torque limits?",
	"Is there a draft report anywhere in the corpus about the recall?",
	"What's referenced by ticket 88-4 in the change log?",
	"Who prepared the document referenced on line 7-9?",
	"What time did the compute node reboot?",
	"Does the appliance say anything about batch 100-200?",
	"What's the difference in firmware between build 12 and build 13?",
	"Was the incident on 09-21 ever escalated?",
	// 24DISP-P2 (prover pass 190) — the spaced-hyphen-range and compute-node-as-hardware-ID residuals.
	"What's the difference between pages 12 - 13 of the manual?",
	"Compare revision 4 - 2 against the current build.",
	"What changed between build 12 - 13?",
	"Compute node 7 rebooted at what time?",
	"Is compute node 3 still provisioned?",
	"Node 7's compute usage looked high last night, right?",
}

// --- wire shapes ---------------------------------------------------------------------------------------

// terminalResult is wide enough to decode /v1/ask's, /v1/report's, and /v1/compute's terminal `result`
// shapes at once (ops/PHASE-B-WIRE-V2-CONTRACT-2026-09-15.md + cmd/scd/compute.go's wireComputation) —
// unused fields per kind simply decode to the zero value.
//
// Body is json.RawMessage, not string: the wire key `body` is NOT one shape across kinds.
// cmd/scd/compute.go's wireComputation stamps it as a plain JSON string (the sandbox's text output);
// cmd/scd/verbs.go's wireAnswer/wireReport (L3.8, 8e8a5951d) stamp the SAME key `body` as a []wireSpan
// array (24CONF-P40). A `Body string` field failed json.Unmarshal outright on report/answer envelopes —
// not a semantic check, a decode error before any assertion ran. This gate only ever reads Body's text
// for the computation branch (G-DISP-b); see bodyText below.
type terminalResult struct {
	Kind  string            `json:"kind"`
	Class string            `json:"class"`
	Body  json.RawMessage   `json:"body"`
	Lines []json.RawMessage `json:"lines"`
}

// bodyText decodes Body as the computation kind's own shape (a plain JSON string). Only G-DISP-b calls
// this, and only after confirming Kind == "computation" — report/answer's []wireSpan Body is out of
// scope for this dispatch-routing unit (CONTRACT.md §0: a grounding-quality property, not a wiring one).
func bodyText(t *testing.T, raw json.RawMessage) string {
	t.Helper()
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		t.Fatalf("computation Body is not a JSON string: %v\nraw: %s", err, raw)
	}
	return s
}

var closedKinds = map[string]bool{"answer": true, "report": true, "computation": true}

func closedKindNames() []string {
	out := make([]string, 0, len(closedKinds))
	for k := range closedKinds {
		out = append(out, k)
	}
	return out
}

// isCitedOrUnknown tolerates both report-line representations docs/07 §3 admits — a bare string "UNKNOWN"
// or a cited-line object whose text carries it — mirroring gates/verbs-substance's hasUnknownLine, plus a
// non-empty citations[] on the object form.
func isCitedOrUnknown(raw json.RawMessage) bool {
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return s == "UNKNOWN"
	}
	var obj struct {
		Text      string        `json:"text"`
		Citations []interface{} `json:"citations"`
	}
	if err := json.Unmarshal(raw, &obj); err == nil {
		return strings.Contains(obj.Text, "UNKNOWN") || len(obj.Citations) > 0
	}
	return false
}

func terminalOf(t *testing.T, events []sseEvent) terminalResult {
	t.Helper()
	results := eventsNamed(events, "result")
	if len(results) != 1 {
		t.Fatalf("expected exactly 1 terminal `result` event, got %d. Events: %s", len(results), summarize(events))
	}
	var r terminalResult
	if err := json.Unmarshal([]byte(results[0].data), &r); err != nil {
		t.Fatalf("the terminal envelope is not valid JSON: %v\ndata: %s", err, results[0].data)
	}
	return r
}

func jsonStr(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

// --- SSE + boot harness (mirrors gates/verbs-substance's proven fixture-binary idiom) ------------------

type sseEvent struct {
	name string
	data string
}

func postSSE(t *testing.T, base, path, token, body string) []sseEvent {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, strings.TrimRight(base, "/")+path, strings.NewReader(body))
	if err != nil {
		t.Fatalf("ask-dispatch: building POST %s: %v", path, err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	client := &http.Client{Timeout: streamBudget}
	resp, err := client.Do(req) //nolint:gosec // loopback address from .run/address
	if err != nil {
		t.Fatalf("ask-dispatch: POST %s did not stream a response within %s: %v\n"+
			"(Until the streaming handler exists this is correctly RED.)", path, streamBudget, err)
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

func eventsNamed(events []sseEvent, name string) []sseEvent {
	var out []sseEvent
	for _, ev := range events {
		if ev.name == name {
			out = append(out, ev)
		}
	}
	return out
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
// //go:build gate (docs/08 §3 fixture provider — both the reason model AND the code model), and returns
// the base URL and the per-run token. A clean clone, not the working tree — same reason
// gates/verbs-substance uses one: an uncommitted file that makes the surface work is exactly the drift the
// exam exists to catch (gates/D0/g01_clean_clone_test.go).
func bootFixtureBinary(t *testing.T) (base, token string) {
	t.Helper()
	root := repoRoot(t)
	clone := filepath.Join(t.TempDir(), "clone")
	if out, err := runIn(t, root, nil, "git", "clone", "--quiet", "--no-hardlinks", root, clone); err != nil {
		t.Fatalf("ask-dispatch: git clone failed: %v\n%s", err, out)
	}
	env := append(os.Environ(), "SCD_BUILD_TAGS=gate")
	if out, err := runIn(t, clone, env, "just", "run"); err != nil {
		t.Fatalf("ask-dispatch: `just run` (SCD_BUILD_TAGS=gate) did not succeed from a clean clone.\n"+
			"docs/08 §3: run.sh must thread ${SCD_BUILD_TAGS} into the app-daemon build so the fixture "+
			"provider is compiled in. Until it does, this is correctly RED.\n%s", out)
	}
	t.Cleanup(func() { _, _ = runIn(t, clone, nil, "just", "run-stop") })

	base = strings.TrimSpace(readRunFile(t, clone, "address"))
	if base == "" {
		t.Fatal("ask-dispatch: .run/address is empty after `just run` (docs/05 §4 requires it).")
	}
	token = strings.TrimSpace(readRunFile(t, clone, "token"))
	if token == "" {
		t.Fatal("ask-dispatch: .run/token missing/empty after `just run` (docs/07 §2 requires a per-run token).")
	}
	return base, token
}

func readRunFile(t *testing.T, clone, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(clone, ".run", name))
	if err != nil {
		t.Fatalf("ask-dispatch: .run/%s missing after `just run` (%v).", name, err)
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
			t.Fatal("ask-dispatch: could not find repo root (no go.mod above the test dir).")
		}
		dir = parent
	}
}
