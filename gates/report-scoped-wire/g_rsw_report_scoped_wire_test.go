//go:build gate

// Gate unit gates/report-scoped-wire — the wire half of `24REPORT-P1` (`documents: [doc_id…]` on
// `/v1/ask` and `/v1/report`), the residual `gates/report-scoped-retrieval/CONTRACT.md` §5 item 1
// explicitly deferred to its own round. `services/knowledge`'s scoped-retrieval mechanism (G-RSR) is
// already built and accepted; this unit gates whether the WIRE actually threads a request's `documents`
// field down to it, and refuses an unknown id rather than silently widening the scope (docs/07 §3).
//
// Written against committed docs without reading any fix: today `handleAsk`/`handleReport`
// (cmd/scd/verbs.go) decode no `documents` field at all (confirmed by reading), so this gate is RED by
// construction at HEAD — scoping a request has no effect, and an unknown id is never refused. That is
// the correct starting state (gates/README.md); the gate is frozen from here, the builder builds to it.
//
// It boots the app daemon from a CLEAN CLONE of HEAD via `just run` with SCD_BUILD_TAGS=gate (the
// gates/verbs-substance / gates/verb-injection idiom) and observes the EFFECT on the real terminal
// envelope over the real wire — never a proxy.
package reportscopedwire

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
	streamBudget = 30 * time.Second

	// probeQuestion is this unit's own fresh literal, checked at authoring against every existing
	// `gateAskedAbout(msgs, "...")` keyword in cmd/scd/verbs_gate.go (glacial, convoy, unbacked, miscased,
	// projection, upgrade, frameclass, absencecap, absencescope, ajax, espresso budget, "what did you just
	// say", scalecheck seed, scalecheck echo, threadfuse echo) — none match, so the scripted model proposes
	// only its UNCONDITIONAL base claims (CONTRACT §4), which is exactly what this unit needs and nothing
	// more. Reused verbatim for /v1/report: both verbs share one scripted Turn().
	probeQuestion = "gate scoped-retrieval probe"

	// knownText/knownID — the fixture's own unconditional, always-admitted claim (CONTRACT §4):
	// composeBaseClaimText, citing fixture-known-1 / fixture-doc-1.
	knownText = "Once provisioned, the appliance operates fully air-gapped and serves only over loopback."
	knownID   = "fixture-known-1"
	knownDoc  = "fixture-doc-1"

	// otherDoc is a DIFFERENT, genuinely-existing fixture document (fixture-known-2's own doc id) — the
	// wrong-scope arm's target. Scoping to it must exclude knownID's chunk from the known-set.
	otherDoc = "fixture-doc-5"

	// unknownDoc names no chunk in the fixture corpus at all.
	unknownDoc = "fixture-doc-does-not-exist"
)

// TestGRSW_AskScope exercises RSW-1/RSW-2: /v1/ask scoped to the citing chunk's own document still
// admits it; scoped to a different, real document, it must not.
func TestGRSW_AskScope(t *testing.T) {
	base, token := bootFixtureBinary(t)

	correct := answerOf(t, postSSE(t, base, "/v1/ask", token,
		mustJSON(t, map[string]any{"question": probeQuestion, "documents": []string{knownDoc}})))
	assertMeasuredByText(t, "RSW-1", correct.Claims, knownText, knownID)

	wrong := answerOf(t, postSSE(t, base, "/v1/ask", token,
		mustJSON(t, map[string]any{"question": probeQuestion, "documents": []string{otherDoc}})))
	assertNotMeasuredByText(t, "RSW-2", wrong.Claims, knownText)
}

// TestGRSW_ReportScope is RSW-3/RSW-4: the identical two arms against /v1/report. streamReport must
// thread the scope through the SAME retrieveKnown call streamAnswer does.
func TestGRSW_ReportScope(t *testing.T) {
	base, token := bootFixtureBinary(t)

	correct := reportOf(t, postSSE(t, base, "/v1/report", token,
		mustJSON(t, map[string]any{"request": probeQuestion, "documents": []string{knownDoc}})))
	assertMeasuredByText(t, "RSW-3", correct.Lines, knownText, knownID)

	wrong := reportOf(t, postSSE(t, base, "/v1/report", token,
		mustJSON(t, map[string]any{"request": probeQuestion, "documents": []string{otherDoc}})))
	assertNotMeasuredByText(t, "RSW-4", wrong.Lines, knownText)
}

// TestGRSW_UnknownDocIDRefuses is RSW-5: an unknown id refuses with a 4xx naming it, on BOTH verbs,
// before any SSE stream opens.
func TestGRSW_UnknownDocIDRefuses(t *testing.T) {
	base, token := bootFixtureBinary(t)

	assertRefusesUnknownID(t, "RSW-5 (ask)", base, token, "/v1/ask",
		mustJSON(t, map[string]any{"question": probeQuestion, "documents": []string{unknownDoc}}))
	assertRefusesUnknownID(t, "RSW-5 (report)", base, token, "/v1/report",
		mustJSON(t, map[string]any{"request": probeQuestion, "documents": []string{unknownDoc}}))
}

// TestGRSW_AbsentVsEmptyByteIdentical is RSW-6: an absent `documents` field and a present-but-empty one
// must serve byte-identical terminal envelopes for the same question.
func TestGRSW_AbsentVsEmptyByteIdentical(t *testing.T) {
	base, token := bootFixtureBinary(t)

	absent := rawResult(t, postSSE(t, base, "/v1/ask", token,
		mustJSON(t, map[string]any{"question": probeQuestion})))
	empty := rawResult(t, postSSE(t, base, "/v1/ask", token,
		mustJSON(t, map[string]any{"question": probeQuestion, "documents": []string{}})))

	absentNorm := normalizeResult(t, absent)
	emptyNorm := normalizeResult(t, empty)
	if absentNorm != emptyNorm {
		t.Fatalf("G-RSW FAILED (RSW-6, regression): an absent `documents` field and a present-but-empty\n"+
			"one served DIFFERENT terminal `result` envelopes (modulo `thread`, which is a fresh random id\n"+
			"on every request carrying no `thread` field, L3.7 — not this unit's own concern) for the\n"+
			"identical question. docs/07 §3: absent or empty must mean the whole corpus, unchanged — the two\n"+
			"must be indistinguishable on the wire.\nabsent:  %s\nempty:   %s", absentNorm, emptyNorm)
	}
}

// normalizeResult strips the one field this unit does not own (the per-request thread id, L3.7 —
// resolveThreadContext mints a fresh random one whenever a request carries no `thread` field, so it
// legitimately differs across two otherwise-identical requests) and re-marshals, so the comparison is of
// everything RSW-6 actually claims: the `documents` field changes nothing else on the wire.
// encoding/json sorts object keys when marshaling a map, so this is a deterministic byte comparison.
func normalizeResult(t *testing.T, raw string) string {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		t.Fatalf("normalizeResult: %v\nraw: %s", err, raw)
	}
	delete(m, "thread")
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("normalizeResult: re-marshal: %v", err)
	}
	return string(b)
}

func assertRefusesUnknownID(t *testing.T, label, base, token, path, body string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, strings.TrimRight(base, "/")+path, strings.NewReader(body))
	if err != nil {
		t.Fatalf("%s: building POST %s: %v", label, path, err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	client := &http.Client{Timeout: streamBudget}
	resp, err := client.Do(req) //nolint:gosec // loopback address from .run/address
	if err != nil {
		t.Fatalf("%s: POST %s: %v", label, path, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))

	if resp.StatusCode < 400 || resp.StatusCode >= 500 {
		t.Fatalf("G-RSW FAILED (%s): POST %s with an unknown `documents` id returned status %d, want a\n"+
			"4xx (docs/07 §3: \"an unknown id is a 4xx naming it; the scope is never silently widened\").\n"+
			"Until the handler validates `documents` against the known document-id set before streaming,\n"+
			"this is correctly RED. Body: %s", label, path, resp.StatusCode, string(raw))
	}
	if ct := resp.Header.Get("Content-Type"); strings.Contains(ct, "text/event-stream") {
		t.Fatalf("G-RSW FAILED (%s): POST %s with an unknown `documents` id opened an SSE stream\n"+
			"(Content-Type: %s) instead of refusing before streaming. Body: %s", label, path, ct, string(raw))
	}
	if !strings.Contains(string(raw), unknownDoc) {
		t.Fatalf("G-RSW FAILED (%s): the refusal body for an unknown `documents` id %q does not NAME it.\n"+
			"docs/07 §3 requires the 4xx to name the unknown id — a caller cannot act on a generic refusal.\n"+
			"Body: %s", label, unknownDoc, string(raw))
	}
}

func assertMeasuredByText(t *testing.T, label string, claims []wireClaim, text, id string) {
	t.Helper()
	matches := claimsWithText(claims, text)
	if len(matches) == 0 {
		t.Fatalf("G-RSW FAILED (%s, fixture probe missing): no served claim carries the frozen known-chunk\n"+
			"text %q. docs/08 §3's fixture corpus must carry %q unconditionally. Claims seen: %s",
			label, text, id, claimsSummary(claims))
	}
	for _, c := range matches {
		if c.Class != "measured" {
			t.Fatalf("G-RSW FAILED (%s): scoping `documents` to the chunk's OWN document (%q) must still\n"+
				"admit it as `class:\"measured\"` — scoping to the right document must not cost the admission\n"+
				"a wholly-unscoped request would have had. Offending claim: {class:%q text:%q}",
				label, knownDoc, c.Class, c.Text)
		}
	}
}

func assertNotMeasuredByText(t *testing.T, label string, claims []wireClaim, text string) {
	t.Helper()
	for _, c := range claimsWithText(claims, text) {
		if c.Class == "measured" {
			t.Fatalf("G-RSW FAILED (%s): scoping `documents` to a DIFFERENT, genuinely-existing document\n"+
				"(%q, not the chunk's own %q) still served the claim as `class:\"measured\"`. docs/07 §3:\n"+
				"restricting the candidate set BEFORE fusion means a chunk outside the scope must not reach\n"+
				"the known-set at all, so its citation must dangle exactly as an injected/absent one does.\n"+
				"Until the wire actually threads `documents` into retrieval, this is correctly RED.\n"+
				"Offending claim: {class:%q text:%q}", label, otherDoc, knownDoc, c.Class, c.Text)
		}
	}
}

// --- wire shapes (docs/07 §3/§4) ------------------------------------------------------------------------

type wireCitation struct {
	ChunkID string `json:"chunk_id"`
	DocID   string `json:"doc_id"`
}

type wireClaim struct {
	Text      string         `json:"text"`
	Citations []wireCitation `json:"citations"`
	Class     string         `json:"class"`
}

type wireAnswer struct {
	Kind   string      `json:"kind"`
	Class  string      `json:"class"`
	Claims []wireClaim `json:"claims"`
}

type wireReport struct {
	Kind  string      `json:"kind"`
	Class string      `json:"class"`
	Lines []wireClaim `json:"lines"`
}

func answerOf(t *testing.T, events []sseEvent) wireAnswer {
	t.Helper()
	var ans wireAnswer
	json.Unmarshal([]byte(singleResult(t, events)), &ans)
	return ans
}

func reportOf(t *testing.T, events []sseEvent) wireReport {
	t.Helper()
	var rep wireReport
	json.Unmarshal([]byte(singleResult(t, events)), &rep)
	return rep
}

func rawResult(t *testing.T, events []sseEvent) string {
	t.Helper()
	return singleResult(t, events)
}

func singleResult(t *testing.T, events []sseEvent) string {
	t.Helper()
	results := eventsNamed(events, "result")
	if len(results) != 1 {
		t.Fatalf("G-RSW FAILED: the stream had %d `result` events, want exactly 1 (docs/07 §5.4). Events: %s",
			len(results), summarize(events))
	}
	return results[0].data
}

func claimsWithText(cs []wireClaim, text string) []wireClaim {
	var out []wireClaim
	for _, c := range cs {
		if c.Text == text {
			out = append(out, c)
		}
	}
	return out
}

func claimsSummary(cs []wireClaim) string {
	if len(cs) == 0 {
		return "(none)"
	}
	parts := make([]string, 0, len(cs))
	for _, c := range cs {
		parts = append(parts, "{class:"+c.Class+" text:"+c.Text+"}")
	}
	return strings.Join(parts, " ")
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("mustJSON: %v", err)
	}
	return string(b)
}

// --- SSE + boot harness (self-contained; mirrors gates/verb-injection's proven real-binary idiom) -------

type sseEvent struct {
	name string
	data string
}

func postSSE(t *testing.T, base, path, token, body string) []sseEvent {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, strings.TrimRight(base, "/")+path, strings.NewReader(body))
	if err != nil {
		t.Fatalf("report-scoped-wire: building POST %s: %v", path, err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	client := &http.Client{Timeout: streamBudget}
	resp, err := client.Do(req) //nolint:gosec // loopback address from .run/address
	if err != nil {
		t.Fatalf("report-scoped-wire: POST %s did not stream a response within %s: %v", path, streamBudget, err)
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

func bootFixtureBinary(t *testing.T) (base, token string) {
	t.Helper()
	root := repoRoot(t)
	clone := filepath.Join(t.TempDir(), "clone")
	if out, err := runIn(t, root, nil, "git", "clone", "--quiet", "--no-hardlinks", root, clone); err != nil {
		t.Fatalf("report-scoped-wire: git clone failed: %v\n%s", err, out)
	}
	env := append(os.Environ(), "SCD_BUILD_TAGS=gate")
	if out, err := runIn(t, clone, env, "just", "run"); err != nil {
		t.Fatalf("report-scoped-wire: `just run` (SCD_BUILD_TAGS=gate) did not succeed from a clean clone.\n%s", out)
	}
	t.Cleanup(func() { _, _ = runIn(t, clone, nil, "just", "run-stop") })

	base = strings.TrimSpace(readRunFile(t, clone, "address"))
	if base == "" {
		t.Fatal("report-scoped-wire: .run/address is empty after `just run`.")
	}
	token = strings.TrimSpace(readRunFile(t, clone, "token"))
	if token == "" {
		t.Fatal("report-scoped-wire: .run/token missing/empty after `just run`.")
	}
	return base, token
}

func readRunFile(t *testing.T, clone, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(clone, ".run", name))
	if err != nil {
		t.Fatalf("report-scoped-wire: .run/%s missing after `just run` (%v).", name, err)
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
			t.Fatal("report-scoped-wire: could not find repo root (no go.mod above the test dir).")
		}
		dir = parent
	}
}
