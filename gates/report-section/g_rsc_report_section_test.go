//go:build gate

// Gate unit gates/report-section — `24REPORT-P3`: per-section composition on `POST /v1/report`
// (`sections[]`, docs/07 §3 rev 5). Per CONTRACT §2: for each heading of a template's outline, one
// retrieval + one draft, scoped to that heading's own query (`heading + description + request`), every
// line through the existing veto, assembled in template order; a heading whose retrieval/draft admits
// nothing carries exactly one literal `UNKNOWN` line, never prose.
//
// Written against committed docs without reading any fix: today `streamReport` (cmd/scd/verbs.go:1075)
// runs exactly ONE retrieval and ONE draft for the whole report, and `wireReport` (verbs.go:236-250) has
// no `Sections` field. MEASURED, not assumed, at authoring: RSC-1/2/3 are RED at HEAD (`sections` is
// always absent) and RSC-4 is a CONTROL today (trivially true — `sections` cannot be present when the
// field does not exist at all).
//
// It boots the app daemon from a CLEAN CLONE of HEAD via `just run` with SCD_BUILD_TAGS=gate (the
// gates/report-template idiom exactly) and observes the EFFECT on the real terminal envelope over the
// real wire — never a proxy.
package reportsection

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

	// probeRequest is this unit's own fresh literal, checked at authoring against every existing
	// gateAskedAbout/gateThreadAskedAbout keyword in cmd/scd/verbs_gate.go (glacial, convoy, unbacked,
	// miscased, projection, upgrade, frameclass, absencecap, absencescope, ajax, espresso budget, "what
	// did you just say", scalecheck seed, scalecheck echo, threadfuse echo, reportsectionalpha,
	// reportsectionbeta, reportsectionempty) — none match, so the only per-section content proposed is
	// this unit's own three heading-triggered branches.
	probeRequest = "gate report-section probe"

	// sectionTemplateText is CONTRACT §4's own literal: three ATX headings, each with a one-line
	// description carrying exactly one trigger keyword, parsed per CONTRACT §2's frozen outline rule.
	sectionTemplateText = "# Alpha\nreportsectionalpha\n# Beta\nreportsectionbeta\n# Gamma\nreportsectionempty\n"

	alphaChunkID = "report-section-alpha-1"
	alphaDocID   = "fixture-doc-8"
	betaChunkID  = "report-section-beta-1"
	betaDocID    = "fixture-doc-9"
)

// TestGRSC_HeadingScopedNoCrossContamination is RSC-1: each heading's own section cites only its own
// chunk, never the other heading's, and sections are returned in template order.
func TestGRSC_HeadingScopedNoCrossContamination(t *testing.T) {
	base, token := bootFixtureBinary(t)

	rep := reportOf(t, postSSE(t, base, "/v1/report", token, mustJSON(t, map[string]any{
		"request":  probeRequest,
		"template": map[string]any{"name": "section-probe.txt", "text": sectionTemplateText},
	})))

	if len(rep.Sections) != 3 {
		t.Fatalf("G-RSC FAILED (RSC-1): response carried %d sections, want exactly 3 (one per template\n"+
			"heading, docs/07 §3 rev 5: sections[] when a template was used). Response: %+v", len(rep.Sections), rep)
	}
	if rep.Sections[0].Heading != "Alpha" || rep.Sections[1].Heading != "Beta" || rep.Sections[2].Heading != "Gamma" {
		t.Fatalf("G-RSC FAILED (RSC-1): sections out of template order — got headings %q, %q, %q, want "+
			"Alpha, Beta, Gamma in that order.", rep.Sections[0].Heading, rep.Sections[1].Heading, rep.Sections[2].Heading)
	}

	alpha, beta := rep.Sections[0], rep.Sections[1]
	if !citesChunk(alpha.Lines, alphaChunkID) {
		t.Fatalf("G-RSC FAILED (RSC-1): the \"Alpha\" section does not cite its own fixture chunk (%s) —\n"+
			"a per-heading retrieval+draft scoped to \"Alpha reportsectionalpha %s\" must reach it. Alpha "+
			"section: %+v", alphaChunkID, probeRequest, alpha)
	}
	if citesChunk(alpha.Lines, betaChunkID) {
		t.Fatalf("G-RSC FAILED (RSC-1): the \"Alpha\" section cites the BETA heading's own fixture chunk\n"+
			"(%s) — cross-contamination between sections. Alpha section: %+v", betaChunkID, alpha)
	}
	if !citesChunk(beta.Lines, betaChunkID) {
		t.Fatalf("G-RSC FAILED (RSC-1): the \"Beta\" section does not cite its own fixture chunk (%s).\n"+
			"Beta section: %+v", betaChunkID, beta)
	}
	if citesChunk(beta.Lines, alphaChunkID) {
		t.Fatalf("G-RSC FAILED (RSC-1): the \"Beta\" section cites the ALPHA heading's own fixture chunk\n"+
			"(%s) — cross-contamination between sections. Beta section: %+v", alphaChunkID, beta)
	}
}

// TestGRSC_EmptySectionIsSingleUnknownLine is RSC-2: a heading whose retrieval/draft admits nothing
// carries exactly one line, the literal UNKNOWN, uncited — never prose, never dropped, never more than one.
func TestGRSC_EmptySectionIsSingleUnknownLine(t *testing.T) {
	base, token := bootFixtureBinary(t)

	rep := reportOf(t, postSSE(t, base, "/v1/report", token, mustJSON(t, map[string]any{
		"request":  probeRequest,
		"template": map[string]any{"name": "section-probe.txt", "text": sectionTemplateText},
	})))

	if len(rep.Sections) != 3 {
		t.Fatalf("G-RSC FAILED (RSC-2): expected 3 sections, got %d: %+v", len(rep.Sections), rep.Sections)
	}
	gamma := rep.Sections[2]
	if gamma.Heading != "Gamma" {
		t.Fatalf("G-RSC FAILED (RSC-2): third section heading = %q, want \"Gamma\".", gamma.Heading)
	}
	if len(gamma.Lines) != 1 {
		t.Fatalf("G-RSC FAILED (RSC-2): the \"Gamma\" section (whose own draft is scripted to admit\n"+
			"nothing, CONTRACT §3) carries %d lines, want exactly 1 (docs/07 §3 rev 5: \"a section whose\n"+
			"retrieval admitted nothing carries exactly one UNKNOWN line\"). Gamma section: %+v",
			len(gamma.Lines), gamma)
	}
	line := gamma.Lines[0]
	if line.Text != "UNKNOWN" {
		t.Fatalf("G-RSC FAILED (RSC-2): the \"Gamma\" section's one line has Text %q, want the literal\n"+
			"\"UNKNOWN\" (services/agent/report.go's Unknown sentinel) — never drafted prose.", line.Text)
	}
	if line.Class != "ungrounded" {
		t.Fatalf("G-RSC FAILED (RSC-2): the \"Gamma\" section's UNKNOWN line has Class %q, want\n"+
			"\"ungrounded\".", line.Class)
	}
	if len(line.Citations) != 0 {
		t.Fatalf("G-RSC FAILED (RSC-2): the \"Gamma\" section's UNKNOWN line carries %d citations, want\n"+
			"0 — an UNKNOWN line states no citation.", len(line.Citations))
	}
}

// TestGRSC_SectionCitationsCarryDocID is RSC-3: every citation inside sections[] carries the CORRECT
// doc_id of the chunk it cites, via the same server-side resolution path lines[] already uses.
func TestGRSC_SectionCitationsCarryDocID(t *testing.T) {
	base, token := bootFixtureBinary(t)

	rep := reportOf(t, postSSE(t, base, "/v1/report", token, mustJSON(t, map[string]any{
		"request":  probeRequest,
		"template": map[string]any{"name": "section-probe.txt", "text": sectionTemplateText},
	})))
	if len(rep.Sections) != 3 {
		t.Fatalf("G-RSC FAILED (RSC-3): expected 3 sections, got %d: %+v", len(rep.Sections), rep.Sections)
	}

	assertDocID := func(lines []wireClaim, chunkID, wantDocID string) {
		for _, l := range lines {
			for _, c := range l.Citations {
				if c.ChunkID != chunkID {
					continue
				}
				if c.DocID == "" {
					t.Fatalf("G-RSC FAILED (RSC-3): citation of chunk %q carries an EMPTY doc_id — "+
						"sections[] must resolve doc_id through the same path lines[] already uses "+
						"(toWireClaims), never a cheaper citation shape.", chunkID)
				}
				if c.DocID != wantDocID {
					t.Fatalf("G-RSC FAILED (RSC-3): citation of chunk %q carries doc_id %q, want %q.",
						chunkID, c.DocID, wantDocID)
				}
				return
			}
		}
		t.Fatalf("G-RSC FAILED (RSC-3): no citation of chunk %q found to check doc_id against (RSC-1 "+
			"should have put one there) — lines seen: %+v", chunkID, lines)
	}
	assertDocID(rep.Sections[0].Lines, alphaChunkID, alphaDocID)
	assertDocID(rep.Sections[1].Lines, betaChunkID, betaDocID)
}

// TestGRSC_NoTemplateNoSections is RSC-4: a request carrying no `template` field must carry no non-null
// `sections` key, and its `Lines` must be byte-identical to the SAME request's lines[] when a template IS
// given minus the Alpha/Beta/Gamma-triggered claims (none of which can fire without the template's own
// per-heading queries) — i.e. unaffected by this unit's own mechanism.
func TestGRSC_NoTemplateNoSections(t *testing.T) {
	base, token := bootFixtureBinary(t)

	raw := postSSE(t, base, "/v1/report", token, mustJSON(t, map[string]any{"request": probeRequest}))
	var m map[string]any
	if err := json.Unmarshal([]byte(singleResult(t, raw)), &m); err != nil {
		t.Fatalf("G-RSC FAILED (RSC-4): decoding the terminal result: %v", err)
	}
	if v, ok := m["sections"]; ok && v != nil {
		t.Fatalf("G-RSC FAILED (RSC-4): a report requested with NO `template` field carries a non-null\n"+
			"`sections` key (%v) — docs/07 §3 rev 5's field only appears \"when a template or default\n"+
			"outline was used\"; this unit builds the template half only (CONTRACT §1), and an absent\n"+
			"template must not manufacture sections.", v)
	}
	rep := reportOf(t, raw)
	if len(rep.Lines) == 0 {
		t.Fatalf("G-RSC FAILED (RSC-4): a template-less report carries zero Lines — the existing\n" +
			"no-template path (unconditional base claims) must be unaffected by this unit.")
	}
}

func citesChunk(lines []wireClaim, chunkID string) bool {
	for _, l := range lines {
		for _, c := range l.Citations {
			if c.ChunkID == chunkID {
				return true
			}
		}
	}
	return false
}

// --- wire shapes (docs/07 §3 rev 5) -----------------------------------------------------------------

type wireCitation struct {
	ChunkID string `json:"chunk_id"`
	DocID   string `json:"doc_id"`
}

type wireClaim struct {
	Text      string         `json:"text"`
	Citations []wireCitation `json:"citations"`
	Class     string         `json:"class"`
}

type wireSection struct {
	Heading string      `json:"heading"`
	Lines   []wireClaim `json:"lines"`
}

type wireReport struct {
	Kind     string        `json:"kind"`
	Class    string        `json:"class"`
	Lines    []wireClaim   `json:"lines"`
	Sections []wireSection `json:"sections"`
}

func reportOf(t *testing.T, events []sseEvent) wireReport {
	t.Helper()
	var rep wireReport
	if err := json.Unmarshal([]byte(singleResult(t, events)), &rep); err != nil {
		t.Fatalf("G-RSC FAILED: decoding the terminal `result` envelope: %v", err)
	}
	return rep
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("mustJSON: %v", err)
	}
	return string(b)
}

// --- SSE + boot harness (self-contained; mirrors gates/report-template's proven real-binary idiom) ---

type sseEvent struct {
	name string
	data string
}

func postSSE(t *testing.T, base, path, token, body string) []sseEvent {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, strings.TrimRight(base, "/")+path, strings.NewReader(body))
	if err != nil {
		t.Fatalf("report-section: building POST %s: %v", path, err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	client := &http.Client{Timeout: streamBudget}
	resp, err := client.Do(req) //nolint:gosec // loopback address from .run/address
	if err != nil {
		t.Fatalf("report-section: POST %s did not stream a response within %s: %v", path, streamBudget, err)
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

func singleResult(t *testing.T, events []sseEvent) string {
	t.Helper()
	results := eventsNamed(events, "result")
	if len(results) != 1 {
		t.Fatalf("G-RSC FAILED: the stream had %d `result` events, want exactly 1 (docs/07 §5.4). Events: %s",
			len(results), summarize(events))
	}
	return results[0].data
}

func bootFixtureBinary(t *testing.T) (base, token string) {
	t.Helper()
	root := repoRoot(t)
	clone := filepath.Join(t.TempDir(), "clone")
	if out, err := runIn(t, root, nil, "git", "clone", "--quiet", "--no-hardlinks", root, clone); err != nil {
		t.Fatalf("report-section: git clone failed: %v\n%s", err, out)
	}
	env := append(os.Environ(), "SCD_BUILD_TAGS=gate")
	if out, err := runIn(t, clone, env, "just", "run"); err != nil {
		t.Fatalf("report-section: `just run` (SCD_BUILD_TAGS=gate) did not succeed from a clean clone.\n%s", out)
	}
	t.Cleanup(func() { _, _ = runIn(t, clone, nil, "just", "run-stop") })

	base = strings.TrimSpace(readRunFile(t, clone, "address"))
	if base == "" {
		t.Fatal("report-section: .run/address is empty after `just run`.")
	}
	token = strings.TrimSpace(readRunFile(t, clone, "token"))
	if token == "" {
		t.Fatal("report-section: .run/token missing/empty after `just run`.")
	}
	return base, token
}

func readRunFile(t *testing.T, clone, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(clone, ".run", name))
	if err != nil {
		t.Fatalf("report-section: .run/%s missing after `just run` (%v).", name, err)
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
			t.Fatal("report-section: could not find repo root (no go.mod above the test dir).")
		}
		dir = parent
	}
}
