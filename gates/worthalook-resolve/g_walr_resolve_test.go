//go:build livegate

// Gates G-WALR-a/b — R3-1's WIRE half (OPEN-FINDINGS.md, TODO-L5.7-shell.md ROUND 3): a
// /v1/worthalook row names the document its record is actually about, real and openable when one
// exists, honestly absent when none does. Needs a REAL grounded and a REAL ungrounded answer — a
// fixture blob cannot exercise a citation that genuinely resolves against the sealed store. Same tier
// and reasoning as gates/L5.7's ask-seam gates.
//
// Written against OPEN-FINDINGS.md R3-1 and gates/worthalook-resolve/CONTRACT.md WITHOUT reading any
// change to cmd/scd/worthalook.go — none exists yet (TODO-L5.7-shell.md ROUND 3 is unticked).
package walr

import (
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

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
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}

// preflight mirrors gates/L5.7's — a livegate does not synthesise its own inputs.
func preflight(t *testing.T) (root, loadout string) {
	t.Helper()
	root = repoRoot(t)

	if _, err := exec.LookPath("ollama"); err != nil {
		t.Fatal("G-WALR LIVE: ollama not on PATH. This gate serves real weights; install Ollama and pull " +
			"gpt-oss:20b, nomic-embed-text, llama-guard3:1b.")
	}
	if out, err := exec.Command("ollama", "list").CombinedOutput(); err != nil ||
		!strings.Contains(string(out), "gpt-oss:20b") {
		t.Fatalf("G-WALR LIVE: `ollama list` does not show gpt-oss:20b (the reason model).\n%s", out)
	}

	loadout = filepath.Join(root, "provisioning", "loadout.json")
	if _, err := os.Stat(loadout); err != nil {
		if mkErr := os.MkdirAll(filepath.Dir(loadout), 0o755); mkErr != nil {
			t.Fatalf("G-WALR LIVE: cannot create the provisioning dir for the loadout: %v", mkErr)
		}
		gen := exec.Command(filepath.Join(root, "scripts", "provision-loadout.sh"),
			"gpt-oss:20b", "reason-model", "T1", "gguf")
		genOut, genErr := gen.Output()
		if genErr != nil {
			stderr := ""
			if ee, ok := genErr.(*exec.ExitError); ok {
				stderr = string(ee.Stderr)
			}
			t.Fatalf("G-WALR LIVE: no loadout, and provision-loadout.sh could not derive one from the "+
				"resident manifest (%v).\n%s\nBy hand: ./scripts/provision-loadout.sh gpt-oss:20b "+
				"reason-model T1 gguf > %s", genErr, stderr, loadout)
		}
		if wErr := os.WriteFile(loadout, genOut, 0o644); wErr != nil {
			t.Fatalf("G-WALR LIVE: could not write the derived loadout to %s: %v", loadout, wErr)
		}
	}
	return root, loadout
}

// bootFreshAndAsk boots a REAL, freshly-ingested stack (a clean store — the ONLY record entry after
// the ask is the one this call produces, which is what lets the tests below identify "the matching
// /v1/worthalook row" without an id round-tripping through the SSE stream, which today it does not:
// gates/L5.7/CONTRACT.md's own note, "Envelope id NOT rendered... no id reaches this client event").
func bootFreshAndAsk(t *testing.T, question string) (base, token, rawSSE string) {
	t.Helper()
	root, loadout := preflight(t)

	corpus := filepath.Join(root, "gates", "L1.3", "fixtures", "grounding-corpus")
	store := filepath.Join(root, ".run", "store.db")
	_ = os.MkdirAll(filepath.Join(root, ".run"), 0o755)
	_ = os.Remove(store)
	ingest := exec.Command("sh", filepath.Join(root, "scripts", "ingest.sh"), corpus, store)
	ingest.Dir = root
	if out, err := ingest.CombinedOutput(); err != nil {
		t.Fatalf("G-WALR LIVE: ingest grounding corpus (needs Ollama + nomic): %v\n%s", err, out)
	}

	cmd := exec.Command("just", "run")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "SC_LOADOUT="+loadout, "SC_LIVE=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("G-WALR LIVE: `just run` (SC_LOADOUT=%s): %v\n%s", loadout, err, out)
	}
	t.Cleanup(func() {
		stop := exec.Command("just", "run-stop")
		stop.Dir = root
		_ = stop.Run()
	})

	base = waitStatusLive(t, root)
	tok, err := os.ReadFile(filepath.Join(root, ".run", "token"))
	if err != nil {
		t.Fatalf("G-WALR LIVE: no .run/token after just run (docs/07 §2): %v", err)
	}
	token = strings.TrimSpace(string(tok))

	body, _ := json.Marshal(map[string]any{"question": question})
	req, _ := http.NewRequest(http.MethodPost, base+"/v1/ask", strings.NewReader(string(body)))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("G-WALR LIVE: POST /v1/ask: %v", err)
	}
	defer resp.Body.Close()
	raw := make([]byte, 0, 8192)
	buf := make([]byte, 4096)
	for {
		n, rerr := resp.Body.Read(buf)
		raw = append(raw, buf[:n]...)
		if rerr != nil {
			break
		}
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("G-WALR LIVE: POST /v1/ask returned %d: %s", resp.StatusCode, raw)
	}
	return base, token, string(raw)
}

func waitStatusLive(t *testing.T, root string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, ".run", "address"))
	if err != nil {
		t.Fatalf("G-WALR LIVE: no .run/address after just run: %v", err)
	}
	base := strings.TrimSpace(string(b))
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		if resp, err := http.Get(base + "/v1/status"); err == nil {
			resp.Body.Close()
			if resp.StatusCode == 200 {
				return base
			}
		}
		time.Sleep(300 * time.Millisecond)
	}
	t.Fatal("G-WALR LIVE: /v1/status never came up")
	return ""
}

type sseEvent struct {
	name string
	data string
}

func parseSSE(raw string) []sseEvent {
	var events []sseEvent
	for _, block := range strings.Split(raw, "\n\n") {
		block = strings.TrimSpace(block)
		if block == "" {
			continue
		}
		var name, data string
		for _, line := range strings.Split(block, "\n") {
			switch {
			case strings.HasPrefix(line, "event:"):
				name = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
			case strings.HasPrefix(line, "data:"):
				d := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
				if data == "" {
					data = d
				} else {
					data = data + "\n" + d
				}
			}
		}
		if name != "" {
			events = append(events, sseEvent{name: name, data: data})
		}
	}
	return events
}

type terminalResult struct {
	Class  string `json:"class"`
	Claims []struct {
		Citations []struct {
			ChunkID string `json:"chunk_id"`
		} `json:"citations"`
	} `json:"claims"`
}

// walRow is the wire shape this gate is measuring — id/kind/class/why (today) PLUS the doc_id field
// R3-1 asks for. Unmarshalling a `doc_id` that does not exist on the wire yet just leaves it "" — that
// absence, not a compile failure, is what makes this gate RED at authoring time (verified below).
type walRow struct {
	ID    string `json:"id"`
	Kind  string `json:"kind"`
	Class string `json:"class"`
	Why   string `json:"why"`
	DocID string `json:"doc_id"`
}

type libraryRow struct {
	ID    string `json:"id"`
	DocID string `json:"doc_id"`
}

func getWorthALook(t *testing.T, base, token string) []walRow {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, base+"/v1/worthalook", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("G-WALR: GET /v1/worthalook: %v", err)
	}
	defer resp.Body.Close()
	var rows []walRow
	if err := json.NewDecoder(resp.Body).Decode(&rows); err != nil {
		t.Fatalf("G-WALR: /v1/worthalook did not decode: %v", err)
	}
	return rows
}

func getLibrary(t *testing.T, base, token string) []libraryRow {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, base+"/v1/library", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("G-WALR: GET /v1/library: %v", err)
	}
	defer resp.Body.Close()
	var rows []libraryRow
	if err := json.NewDecoder(resp.Body).Decode(&rows); err != nil {
		t.Fatalf("G-WALR: /v1/library did not decode: %v", err)
	}
	return rows
}

// G-WALR-a — a grounded answer's worth-a-look row carries a doc_id that resolves in /v1/library.
func TestGWALRa_GroundedRowResolvesInLibrary(t *testing.T) {
	base, token, raw := bootFreshAndAsk(t, "What is the nominal pressure of the primary coolant loop?")
	events := parseSSE(raw)
	var r terminalResult
	for _, e := range events {
		if e.name == "result" {
			if err := json.Unmarshal([]byte(e.data), &r); err != nil {
				t.Fatalf("G-WALR-a FAILED: terminal result did not decode: %v", err)
			}
		}
	}
	hasCitation := false
	for _, c := range r.Claims {
		if len(c.Citations) > 0 {
			hasCitation = true
		}
	}
	if !hasCitation {
		t.Fatal("G-WALR-a: this ask produced no citations at all — cannot test resolution; rerun (a grounded " +
			"question against the fixture corpus is expected to cite it).")
	}

	// NOTE: the record is not just this ask. scripts/run.sh step 7b (the honoured-loadout serve probe) has
	// already sent its OWN /v1/ask ("serve-probe: confirm this box can serve its loadout") against this
	// same fresh store before this test ever runs, and that lands its own (ungrounded) record entry. So
	// this identifies "the row under test" by CLASS (measured is unique to a real, cited answer against
	// the fixture corpus — the serve probe's question is never in it) rather than by row count.
	rows := getWorthALook(t, base, token)
	var measured []walRow
	for _, row := range rows {
		if row.Class == "measured" {
			measured = append(measured, row)
		}
	}
	if len(measured) != 1 {
		t.Fatalf("G-WALR-a: expected exactly 1 class=measured record entry (this test's own grounded ask), "+
			"got %d among %d total rows: %+v", len(measured), len(rows), rows)
	}
	row := measured[0]
	if row.DocID == "" {
		t.Fatal("G-WALR-a FAILED: /v1/worthalook's row for a grounded, cited answer carries no `doc_id`. " +
			"R3-1: \"worth-a-look rows must carry doc_id so the UI never guesses\" — this one gives the UI " +
			"nothing to resolve, which is the exact defect the operator hit clicking the panel.")
	}
	lib := getLibrary(t, base, token)
	known := map[string]bool{}
	for _, l := range lib {
		known[l.DocID] = true
	}
	if !known[row.DocID] {
		t.Fatalf("G-WALR-a FAILED: /v1/worthalook row doc_id=%q does not appear in this session's "+
			"/v1/library rows. A doc_id that does not resolve is a footnote pointing at nothing — "+
			"activating it would open the Library surface unfiltered (the operator's original complaint), "+
			"not the document.", row.DocID)
	}
}

// G-WALR-b — an ungrounded answer's worth-a-look row carries NO doc_id (never fabricated). This is the
// half a resolver that always returns "some real document id" would fail: G-WALR-a alone cannot tell a
// correct resolver from one that just always hands back the first library row's id.
func TestGWALRb_UngroundedRowCarriesNoDocID(t *testing.T) {
	base, token, raw := bootFreshAndAsk(t, "What is the capital of France?")
	events := parseSSE(raw)
	var r terminalResult
	for _, e := range events {
		if e.name == "result" {
			if err := json.Unmarshal([]byte(e.data), &r); err != nil {
				t.Fatalf("G-WALR-b FAILED: terminal result did not decode: %v", err)
			}
		}
	}
	if r.Class == "measured" {
		t.Fatal("G-WALR-b: this question came back class=measured against a corpus that does not answer " +
			"it — cannot test the honest-absence arm; rerun with a question further from the fixture corpus.")
	}

	// NOTE: same caveat as G-WALR-a — scripts/run.sh's own serve-probe ask has already landed ONE ungrounded
	// record entry before this test's ask runs. Rather than pick one row out, assert the invariant holds
	// for EVERY non-measured row: an ungrounded record must never carry a doc_id, regardless of which
	// question produced it. This also means the gate is exercised on two independent ungrounded asks
	// (the harness's serve-probe, worded by scripts/run.sh, and this test's own), not just one.
	rows := getWorthALook(t, base, token)
	var ungrounded []walRow
	for _, row := range rows {
		if row.Class != "measured" {
			ungrounded = append(ungrounded, row)
		}
	}
	if len(ungrounded) == 0 {
		t.Fatalf("G-WALR-b: expected at least 1 non-measured record entry, got 0 among %d total rows: %+v",
			len(rows), rows)
	}
	for _, row := range ungrounded {
		if row.DocID != "" {
			t.Fatalf("G-WALR-b FAILED: /v1/worthalook's row id=%q (class=%q, no surviving citation) carries "+
				"doc_id=%q. An ungrounded record is not about any document this appliance can stand behind — "+
				"a non-empty doc_id here is fabricated, not resolved.", row.ID, row.Class, row.DocID)
		}
	}
}
