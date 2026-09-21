//go:build livegate

// Gates G-L57-a/b/c/d — the L5.7 shell's Ask-facing seams, against a REAL grounded /v1/ask response.
// docs/design/L5.7-unified-shell.md P3/P5/P6; gates/L5.7/CONTRACT.md.
//
// P3 (the badge), P5 (the stage stream), and P6 (citation resolution + worth-a-look separateness) each
// depend on the shape of a REAL, live-grounded answer — a fixture blob cannot exercise the ordering across
// event TYPES or a citation that genuinely resolves against the sealed store. Same tier and same reasons
// as gates/L1.3's live-serving gates: needs real Ollama, the real gpt-oss:20b weights, and a provisioned
// loadout. Runs under //go:build livegate — CI green here is necessary and NOT sufficient
// (docs/03-METHOD.md §4).
//
// Written against docs/design/L5.7-unified-shell.md and ops/PHASE-B-WIRE-V2-CONTRACT-2026-09-15.md
// WITHOUT reading any L5.7 implementation — none exists.
package l57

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

// preflight mirrors gates/L1.3's — a livegate does not synthesise its own inputs.
func preflight(t *testing.T) (root, loadout string) {
	t.Helper()
	root = repoRootLive(t)

	if _, err := exec.LookPath("ollama"); err != nil {
		t.Fatal("L5.7 LIVE: ollama not on PATH. This gate serves real weights; install Ollama and pull " +
			"gpt-oss:20b, nomic-embed-text, llama-guard3:1b.")
	}
	if out, err := exec.Command("ollama", "list").CombinedOutput(); err != nil ||
		!strings.Contains(string(out), "gpt-oss:20b") {
		t.Fatalf("L5.7 LIVE: `ollama list` does not show gpt-oss:20b (the reason model).\n%s", out)
	}

	loadout = filepath.Join(root, "provisioning", "loadout.json")
	if _, err := os.Stat(loadout); err != nil {
		if mkErr := os.MkdirAll(filepath.Dir(loadout), 0o755); mkErr != nil {
			t.Fatalf("L5.7 LIVE: cannot create the provisioning dir for the loadout: %v", mkErr)
		}
		gen := exec.Command(filepath.Join(root, "scripts", "provision-loadout.sh"),
			"gpt-oss:20b", "reason-model", "T1", "gguf")
		genOut, genErr := gen.Output()
		if genErr != nil {
			stderr := ""
			if ee, ok := genErr.(*exec.ExitError); ok {
				stderr = string(ee.Stderr)
			}
			t.Fatalf("L5.7 LIVE: no loadout, and provision-loadout.sh could not derive one from the resident "+
				"manifest (%v).\n%s\nBy hand: ./scripts/provision-loadout.sh gpt-oss:20b reason-model T1 gguf > %s",
				genErr, stderr, loadout)
		}
		if wErr := os.WriteFile(loadout, genOut, 0o644); wErr != nil {
			t.Fatalf("L5.7 LIVE: could not write the derived loadout to %s: %v", loadout, wErr)
		}
	}
	return root, loadout
}

// bootAndAsk boots the real stack against the grounding fixture corpus (the same committed corpus
// gates/L1.3 uses — coolant-spec.txt etc., docs-neutral and not owned by this unit) and returns the raw
// SSE body for one real question whose answer is IN the corpus, so grounding actually fires.
func bootAndAsk(t *testing.T) (rawSSE string) {
	t.Helper()
	root, loadout := preflight(t)

	corpus := filepath.Join(root, "gates", "L1.3", "fixtures", "grounding-corpus")
	store := filepath.Join(root, ".run", "store.db")
	_ = os.MkdirAll(filepath.Join(root, ".run"), 0o755)
	_ = os.Remove(store)
	ingest := exec.Command("sh", filepath.Join(root, "scripts", "ingest.sh"), corpus, store)
	ingest.Dir = root
	if out, err := ingest.CombinedOutput(); err != nil {
		t.Fatalf("L5.7 LIVE: ingest grounding corpus (needs Ollama + nomic): %v\n%s", err, out)
	}

	cmd := exec.Command("just", "run")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "SC_LOADOUT="+loadout, "SC_LIVE=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("L5.7 LIVE: `just run` (SC_LOADOUT=%s): %v\n%s", loadout, err, out)
	}
	t.Cleanup(func() {
		stop := exec.Command("just", "run-stop")
		stop.Dir = root
		_ = stop.Run()
	})

	base := waitStatusLive(t, root)

	tok, err := os.ReadFile(filepath.Join(root, ".run", "token"))
	if err != nil {
		t.Fatalf("L5.7 LIVE: no .run/token after just run (docs/07 §2): %v", err)
	}
	body, _ := json.Marshal(map[string]any{"question": "What is the nominal pressure of the primary coolant loop?"})
	req, _ := http.NewRequest(http.MethodPost, base+"/v1/ask", strings.NewReader(string(body)))
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(string(tok)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("L5.7 LIVE: POST /v1/ask: %v", err)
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
		t.Fatalf("L5.7 LIVE: POST /v1/ask returned %d: %s", resp.StatusCode, raw)
	}
	return string(raw)
}

// sseEvent is one parsed `event: X\ndata: Y` block, in stream order.
type sseEvent struct {
	name string
	data string
}

func parseSSE(t *testing.T, raw string) []sseEvent {
	t.Helper()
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

// terminalResult is the ops/PHASE-B-WIRE-V2-CONTRACT-2026-09-15.md `result` shape.
type terminalResult struct {
	Kind         string `json:"kind"`
	Class        string `json:"class"`
	RefusedCount int    `json:"refused_claims"`
	Refusal      bool   `json:"refusal"`
	Claims       []struct {
		Text      string     `json:"text"`
		Class     string     `json:"class"`
		Citations []citation `json:"citations"`
	} `json:"claims"`
}

type citation struct {
	ChunkID string `json:"chunk_id"`
	DocID   string `json:"doc_id"`
	Section string `json:"section"`
	Store   string `json:"store"`
}

var closedClasses = map[string]bool{"measured": true, "inferred": true, "computed": true, "ungrounded": true}

// G-L57-a — the badge/refusal signal is exactly what the wire actually carries: `class` always present
// and in the closed set; refusal never arrives as an `error` event or a `class="refused"` token (neither
// exists); refusal==true implies an empty claims[] (post-B7 servedOnly filtering), never refused text.
func TestGL57a_BadgeSignalIsWhatTheWireCarries(t *testing.T) {
	raw := bootAndAsk(t)
	events := parseSSE(t, raw)

	var resultData string
	sawError := false
	for _, e := range events {
		if e.name == "error" {
			sawError = true
		}
		if e.name == "result" {
			resultData = e.data
		}
	}
	if sawError {
		t.Fatalf("G-L57-a FAILED: the stream carried an `error` event. A grounded ask against a provisioned\n"+
			"corpus must terminate in `result` (docs/07 §4); an `error` here means P3's badge has nothing to\n"+
			"render from.\nraw:\n%s", raw)
	}
	if resultData == "" {
		t.Fatalf("G-L57-a FAILED: no terminal `result` event in the stream.\nraw:\n%s", raw)
	}

	var r terminalResult
	if err := json.Unmarshal([]byte(resultData), &r); err != nil {
		t.Fatalf("G-L57-a FAILED: terminal result did not decode: %v\ndata: %s", err, resultData)
	}
	if r.Class == "" {
		t.Fatalf("G-L57-a FAILED: terminal `class` is empty. P3: the badge is taken from the result event's\n" +
			"`class`, never inferred client-side — an empty class is nothing to render.")
	}
	if !closedClasses[r.Class] {
		t.Fatalf("G-L57-a FAILED: terminal `class`=%q is not in the closed set %v. If a `\"refused\"` class\n"+
			"token now exists, that is a wire-contract change this CONTRACT must be amended to reflect —\n"+
			"today it does not exist, and a shell keyed on `refusal`+`class` would silently stop matching.",
			r.Class, keys(closedClasses))
	}
	if r.RefusedCount < 0 {
		t.Fatalf("G-L57-a FAILED: `refused_claims`=%d is negative.", r.RefusedCount)
	}
	if r.Refusal && len(r.Claims) != 0 {
		t.Fatalf("G-L57-a FAILED: `refusal`=true but `claims` carries %d entries. Post-B7 (ops/PHASE-B-WIRE-V2-\n"+
			"CONTRACT-2026-09-15.md), claims[] is measured-only — a deliberate refusal must not smuggle drafted\n"+
			"or refused-claim text back onto the wire the shell renders as the answer.", len(r.Claims))
	}
	for _, c := range r.Claims {
		if c.Class != "measured" {
			t.Fatalf("G-L57-a FAILED: claims[] entry has class=%q — post-B7 claims[] is measured-only; any\n"+
				"other value on this array is exactly the laundering the four-class boundary exists to stop.",
				c.Class)
		}
	}
}

// G-L57-b — the six markers occur, in order, across event TYPES in one real stream.
func TestGL57b_SixMarkersInOrder(t *testing.T) {
	raw := bootAndAsk(t)
	events := parseSSE(t, raw)

	idx := map[string]int{}
	stageSeen := map[string]int{}
	for i, e := range events {
		switch e.name {
		case "stage":
			var s struct {
				Stage string `json:"stage"`
			}
			if err := json.Unmarshal([]byte(e.data), &s); err == nil {
				if _, ok := stageSeen[s.Stage]; !ok {
					stageSeen[s.Stage] = i
				}
			}
		case "adjudication":
			if _, ok := idx["adjudication"]; !ok {
				idx["adjudication"] = i
			}
		case "guard":
			idx["guard"] = i
		case "result":
			idx["result"] = i
		}
	}

	for _, want := range []string{"retrieved", "drafted", "attributed"} {
		if _, ok := stageSeen[want]; !ok {
			t.Fatalf("G-L57-b FAILED: no `stage` event carried stage=%q. docs/design/L5.7-unified-shell.md P5\n"+
				"names six markers (retrieved, drafted, attributed, adjudication, guard, result); this one never\n"+
				"arrived, so Ask's live stage rendering has nothing to key off of for it.\nraw:\n%s", want, raw)
		}
	}
	if _, ok := idx["guard"]; !ok {
		t.Fatalf("G-L57-b FAILED: no `guard` event in the stream.\nraw:\n%s", raw)
	}
	if _, ok := idx["result"]; !ok {
		t.Fatalf("G-L57-b FAILED: no terminal `result` event in the stream.\nraw:\n%s", raw)
	}

	order := []struct {
		name string
		pos  int
	}{
		{"retrieved", stageSeen["retrieved"]},
		{"drafted", stageSeen["drafted"]},
		{"attributed", stageSeen["attributed"]},
	}
	if p, ok := idx["adjudication"]; ok {
		order = append(order, struct {
			name string
			pos  int
		}{"adjudication", p})
	}
	order = append(order,
		struct {
			name string
			pos  int
		}{"guard", idx["guard"]},
		struct {
			name string
			pos  int
		}{"result", idx["result"]},
	)
	for i := 1; i < len(order); i++ {
		if order[i-1].pos >= order[i].pos {
			t.Fatalf("G-L57-b FAILED: %q arrived at stream position %d, not strictly before %q at position %d.\n"+
				"A progress lane rendered from arrival order would show them out of sequence.\nraw:\n%s",
				order[i-1].name, order[i-1].pos, order[i].name, order[i].pos, raw)
		}
	}
}

// libraryRow mirrors cmd/scd/main.go's libraryRow (undecoded fields ignored).
type libraryRow struct {
	ID    string `json:"id"`
	Store string `json:"store"`
}

// walRow mirrors cmd/scd/worthalook.go's worth-a-look row.
type walRow struct {
	ID    string `json:"id"`
	Kind  string `json:"kind"`
	Class string `json:"class"`
	Why   string `json:"why"`
}

// G-L57-c — every citation on the answer resolves in /v1/library (the seam P6's "activate a citation,
// open it in Library" rests on).
func TestGL57c_CitationsResolveInLibrary(t *testing.T) {
	root, _ := preflight(t)
	_ = root
	raw := bootAndAsk(t)
	events := parseSSE(t, raw)

	var r terminalResult
	for _, e := range events {
		if e.name == "result" {
			if err := json.Unmarshal([]byte(e.data), &r); err != nil {
				t.Fatalf("G-L57-c FAILED: terminal result did not decode: %v", err)
			}
		}
	}
	var allCitations []citation
	for _, c := range r.Claims {
		allCitations = append(allCitations, c.Citations...)
	}
	if len(allCitations) == 0 {
		t.Skip("G-L57-c: this grounded answer carried no citations to check — not asserted on zero rows " +
			"(same honest limit gates/wire's G-WIRE-d states for empty arrays).")
	}

	base, token := currentRunAddressAndToken(t)
	req, _ := http.NewRequest(http.MethodGet, base+"/v1/library", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("G-L57-c FAILED: GET /v1/library: %v", err)
	}
	defer resp.Body.Close()
	var rows []libraryRow
	if err := json.NewDecoder(resp.Body).Decode(&rows); err != nil {
		t.Fatalf("G-L57-c FAILED: /v1/library did not decode: %v", err)
	}
	known := map[string]bool{}
	for _, row := range rows {
		known[row.Store+"|"+row.ID] = true
	}
	for _, c := range allCitations {
		key := c.Store + "|" + c.ChunkID
		if !known[key] {
			t.Fatalf("G-L57-c FAILED: citation chunk_id=%q store=%q does not appear in /v1/library's rows.\n"+
				"P6: \"every rendered citation carries a chunk id present in the sealed store\" — this one\n"+
				"is not, so activating it in the shell would open nothing.", c.ChunkID, c.Store)
		}
	}
}

// G-L57-d — citation objects and worth-a-look rows are structurally disjoint on the real wire.
func TestGL57d_WorthALookIsNotCitations(t *testing.T) {
	raw := bootAndAsk(t)
	events := parseSSE(t, raw)
	var r terminalResult
	for _, e := range events {
		if e.name == "result" {
			_ = json.Unmarshal([]byte(e.data), &r)
		}
	}
	if len(r.Claims) == 0 {
		t.Skip("G-L57-d: this answer produced no claims to compare against worth-a-look.")
	}

	base, token := currentRunAddressAndToken(t)
	req, _ := http.NewRequest(http.MethodGet, base+"/v1/worthalook", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("G-L57-d FAILED: GET /v1/worthalook: %v", err)
	}
	defer resp.Body.Close()

	var raw2 []map[string]json.RawMessage
	if err := json.NewDecoder(resp.Body).Decode(&raw2); err != nil {
		t.Fatalf("G-L57-d FAILED: /v1/worthalook did not decode as an array of objects: %v", err)
	}
	if len(raw2) == 0 {
		t.Skip("G-L57-d: /v1/worthalook returned no rows yet (the record may not have settled) — not " +
			"asserted on zero rows.")
	}
	for _, row := range raw2 {
		if _, hasChunk := row["chunk_id"]; hasChunk {
			t.Fatalf("G-L57-d FAILED: a /v1/worthalook row carries `chunk_id` — it is indistinguishable from a\n" +
				"citation object on the wire. P6: worth-a-look must be \"structurally distinct from citations,\n" +
				"never merged.\"")
		}
		if _, hasWhy := row["why"]; !hasWhy {
			t.Fatalf("G-L57-d FAILED: a /v1/worthalook row carries no `why` — gates/worthalook's own G-WAL-b\n" +
				"requires it; without it this gate cannot confirm the row is a worth-a-look row and not\n" +
				"something else reusing the endpoint.")
		}
	}
	// The converse: a citation object carries no `why`.
	for _, c := range r.Claims {
		for _, cit := range c.Citations {
			b, _ := json.Marshal(cit)
			var m map[string]json.RawMessage
			_ = json.Unmarshal(b, &m)
			if _, hasWhy := m["why"]; hasWhy {
				t.Fatalf("G-L57-d FAILED: a citation object carries `why` — the two shapes have converged and\n" +
					"a client could no longer tell a citation from a worth-a-look row by field set alone.")
			}
		}
	}
}

func keys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

// --- harness ---------------------------------------------------------------------------------

func currentRunAddressAndToken(t *testing.T) (base, token string) {
	t.Helper()
	root := repoRootLive(t)
	b, err := os.ReadFile(filepath.Join(root, ".run", "address"))
	if err != nil {
		t.Fatalf("no .run/address: %v", err)
	}
	tok, err := os.ReadFile(filepath.Join(root, ".run", "token"))
	if err != nil {
		t.Fatalf("no .run/token: %v", err)
	}
	return strings.TrimSpace(string(b)), strings.TrimSpace(string(tok))
}

func waitStatusLive(t *testing.T, root string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, ".run", "address"))
	if err != nil {
		t.Fatalf("L5.7 LIVE: no .run/address after just run: %v", err)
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
	t.Fatal("L5.7 LIVE: /v1/status never came up")
	return ""
}

func repoRootLive(t *testing.T) string {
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
