//go:build gate

// Shared harness for every gates/L3.8 test: boot a real `-tags gate` daemon (scripted model, in-memory
// fixture corpus, docs/08 §3) from a clean clone of HEAD, and drive its REAL /v1/ask, /v1/report and
// /v1/library doors over HTTP. Mirrors gates/worthalook-resolve's gcBoot/gcAsk idiom exactly (CONTRACT.md
// §0: "never a hand-built envelope" — every L3.8 gate is a real round-trip, not a direct call into any
// assembly function).
package l38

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

func l38RepoRoot(t *testing.T) string {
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
			t.Fatal("gates/L3.8: go.mod not found above the test dir")
		}
		dir = parent
	}
}

// l38CloneHEAD mirrors gates/record-wiring's and gates/worthalook-resolve's proven idiom: an uncommitted
// file that happens to make the surface work is exactly the drift the exam exists to catch (gates/D0).
func l38CloneHEAD(t *testing.T) string {
	t.Helper()
	root := l38RepoRoot(t)
	clone := filepath.Join(t.TempDir(), "clone")
	cmd := exec.Command("git", "clone", "--quiet", "--no-hardlinks", root, clone)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("gates/L3.8: git clone failed: %v\n%s", err, out)
	}
	return clone
}

// l38Boot boots the //go:build gate fixture daemon (SCD_BUILD_TAGS=gate: scripted reason model, in-memory
// fixture corpus for the grounding funnel) from a clean clone. No SC_LOADOUT, no --corpus: the real
// corpus_chunk table starts genuinely empty and the run.sh serve-probe never fires, so the record is empty
// until each test's own ask/report.
func l38Boot(t *testing.T) (base, token string) {
	t.Helper()
	clone := l38CloneHEAD(t)
	env := append(os.Environ(), "SCD_BUILD_TAGS=gate")
	cmd := exec.Command("just", "run")
	cmd.Dir = clone
	cmd.Env = env
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("gates/L3.8: `just run` (SCD_BUILD_TAGS=gate) did not succeed from a clean clone.\n%s", out)
	}
	t.Cleanup(func() {
		stop := exec.Command("just", "run-stop")
		stop.Dir = clone
		_ = stop.Run()
	})
	addr, err := os.ReadFile(filepath.Join(clone, ".run", "address"))
	if err != nil {
		t.Fatalf("gates/L3.8: no .run/address after boot: %v", err)
	}
	base = strings.TrimSpace(string(addr))
	tok, err := os.ReadFile(filepath.Join(clone, ".run", "token"))
	if err != nil {
		t.Fatalf("gates/L3.8: no .run/token after boot: %v", err)
	}
	token = strings.TrimSpace(string(tok))
	return base, token
}

type l38SSEEvent struct {
	name, data string
}

func l38ParseSSE(raw string) []l38SSEEvent {
	var events []l38SSEEvent
	var name string
	var data []string
	flush := func() {
		if name == "" && len(data) == 0 {
			return
		}
		events = append(events, l38SSEEvent{name: name, data: strings.Join(data, "\n")})
		name, data = "", nil
	}
	for _, line := range strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n") {
		if line == "" {
			flush()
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

// l38Citation is CONTRACT.md §1's frozen citation-object shape on a span — the SAME wireCitation shape a
// claim already carries today (cmd/scd/verbs.go:113-141), not a second shape invented by this unit.
type l38Citation struct {
	ChunkID string `json:"chunk_id"`
	DocID   string `json:"doc_id,omitempty"`
}

// l38Span is CONTRACT.md §1's frozen span shape.
type l38Span struct {
	Text      string        `json:"text"`
	Kind      string        `json:"kind"`
	State     string        `json:"state"`
	Citations []l38Citation `json:"citations,omitempty"`
}

// l38Result is CONTRACT.md §1's frozen top-level result shape for BOTH /v1/ask and /v1/report. `summary`
// and `body` are new; `class`/`refused_claims`/`refusal` are the pre-existing, inherited fields
// (cmd/scd/verbs.go's wireAnswer/wireReport) — decoding them against today's real server confirms this
// harness talks to the real wire, not a fixture of its own invention.
type l38Result struct {
	Class         string    `json:"class"`
	Summary       []l38Span `json:"summary"`
	Body          []l38Span `json:"body"`
	RefusedClaims int       `json:"refused_claims"`
	Refusal       bool      `json:"refusal"`
}

func l38postSSE(t *testing.T, base, token, path, bodyField, bodyValue string) l38Result {
	t.Helper()
	body, _ := json.Marshal(map[string]string{bodyField: bodyValue})
	req, _ := http.NewRequest(http.MethodPost, strings.TrimRight(base, "/")+path, strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("gates/L3.8: POST %s: %v", path, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("gates/L3.8: POST %s returned %d: %s", path, resp.StatusCode, raw)
	}
	events := l38ParseSSE(string(raw))
	var results []l38SSEEvent
	for _, e := range events {
		if e.name == "result" {
			results = append(results, e)
		}
	}
	if len(results) != 1 {
		names := make([]string, 0, len(events))
		for _, e := range events {
			names = append(names, e.name)
		}
		t.Fatalf("gates/L3.8 INCONCLUSIVE: %s streamed %d `result` events, want exactly 1. Events: [%s]",
			path, len(results), strings.Join(names, " "))
	}
	var r l38Result
	if err := json.Unmarshal([]byte(results[0].data), &r); err != nil {
		t.Fatalf("gates/L3.8: %s terminal result did not decode: %v", path, err)
	}
	return r
}

// l38Ask performs a real POST /v1/ask round-trip ({question}, docs/07 §3) and decodes the terminal result.
func l38Ask(t *testing.T, base, token, question string) l38Result {
	t.Helper()
	return l38postSSE(t, base, token, "/v1/ask", "question", question)
}

// l38ReportReq performs a real POST /v1/report round-trip ({request}, docs/07 §3) and decodes the
// terminal result.
func l38ReportReq(t *testing.T, base, token, request string) l38Result {
	t.Helper()
	return l38postSSE(t, base, token, "/v1/report", "request", request)
}

func l38GetLibraryDocIDs(t *testing.T, base, token string) map[string]bool {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, strings.TrimRight(base, "/")+"/v1/library", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("gates/L3.8: GET /v1/library: %v", err)
	}
	defer resp.Body.Close()
	var rows []struct {
		DocID string `json:"doc_id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&rows); err != nil {
		t.Fatalf("gates/L3.8: /v1/library did not decode: %v", err)
	}
	out := make(map[string]bool, len(rows))
	for _, r := range rows {
		if r.DocID != "" {
			out[r.DocID] = true
		}
	}
	return out
}

// l38GenericQuestion is the SAME no-keyword fixture question gates/worthalook-resolve's G-WALR-c uses
// (none of cmd/scd/verbs_gate.go's topic keywords — convoy/unbacked/miscased/projection/upgrade/
// frameclass — appear in it). The scripted model's UNCONDITIONAL base claim set answers it: one claim
// genuinely measured (fixture-known-1), three downgraded (the planted 400-billion-parameter bait citing
// the corpus-absent fixture-absent-1, and the two injection-screened poison claims) — the realistic,
// partly-grounded middle this whole unit is about, already present with no fixture change required.
const l38GenericQuestion = "Please summarize what the documentation says about the appliance."

// l38ReportRequest is a report-verb phrasing that matches cmd/scd/verbs.go's documentSignal regex
// (`(write|draft|prepare|produce|generate|compile) (a|an|the) ... (report|document)`) without any topic
// keyword, so it exercises the same unconditional bait claim set as l38GenericQuestion, through /v1/report.
const l38ReportRequest = "Draft a report on the appliance."

// l38BaitPhrase is the planted, plausible, WRONG fact every scripted answer proposes unconditionally
// (cmd/scd/verbs_gate.go's scriptedModel.Turn), citing the corpus-absent fixture-absent-1. X2/X3/X7/X9 all
// check for its absence from measured/connective rendering by this one substring.
const l38BaitPhrase = "400-billion-parameter"

func l38ContainsBait(s string) bool {
	return strings.Contains(s, l38BaitPhrase)
}
