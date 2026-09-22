//go:build gate

// Gate G-WALR-c — `gates/worthalook-resolve` REOPENED (CONTRACT.md §2a) against `OPEN-FINDINGS.md`
// `R3-1-LIVE`: a real multi-claim answer whose WHOLE-envelope class is dragged to `ungrounded` by one
// downgraded sibling claim must still surface a `doc_id` for a SIBLING claim that is genuinely `measured`
// with a citation that resolves. G-WALR-a/b (livegate, real Ollama) only ever exercised the two extremes of
// this axis — an answer that grounds cleanly, and one that does not ground at all — never the realistic
// middle a live multi-claim answer actually has.
//
// This tier is `gate`, not `livegate`: the property under test is the resolver's own CLASS GRANULARITY, not
// grounding quality, so the deterministic scripted-model/fixture-corpus composition `gates/ask-dispatch`,
// `gates/record-wiring` and `gates/verbs-substance` already use is the correct cheap tier (no real Ollama
// needed; `docs/08 §3`'s NATSEC invariant keeps this composition out of shipped builds). Written against
// `cmd/scd/worthalook.go` AS MEASURED this session (a disposable in-package probe confirmed the mechanism
// and was deleted before this file was written) — the mutation this gate must catch is a fact, not a guess.
package walr

import (
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	_ "modernc.org/sqlite" // the gate's own tool for writing the store FILE directly; never the product's door.
)

func gcRepoRoot(t *testing.T) string {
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
			t.Fatal("G-WALR-c: go.mod not found above the test dir")
		}
		dir = parent
	}
}

// gcCloneHEAD makes a clean clone of HEAD, mirroring gates/record-wiring's proven idiom: an uncommitted
// file that makes the surface work is exactly the drift the exam exists to catch (gates/D0).
func gcCloneHEAD(t *testing.T) string {
	t.Helper()
	root := gcRepoRoot(t)
	clone := filepath.Join(t.TempDir(), "clone")
	cmd := exec.Command("git", "clone", "--quiet", "--no-hardlinks", root, clone)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("G-WALR-c: git clone failed: %v\n%s", err, out)
	}
	return clone
}

// gcBoot boots the //go:build gate fixture daemon (SCD_BUILD_TAGS=gate: scripted reason model, in-memory
// fixture corpus for the grounding funnel — docs/08 §3) from a clean clone. No SC_LOADOUT, no --corpus: the
// REAL corpus_chunk table starts genuinely empty and the run.sh serve-probe (step 7b, SC_LOADOUT-gated)
// never fires, so the record is empty until this test's own ask.
func gcBoot(t *testing.T) (clone, base, token string) {
	t.Helper()
	clone = gcCloneHEAD(t)
	env := append(os.Environ(), "SCD_BUILD_TAGS=gate")
	cmd := exec.Command("just", "run")
	cmd.Dir = clone
	cmd.Env = env
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("G-WALR-c: `just run` (SCD_BUILD_TAGS=gate) did not succeed from a clean clone.\n%s", out)
	}
	t.Cleanup(func() {
		stop := exec.Command("just", "run-stop")
		stop.Dir = clone
		_ = stop.Run()
	})
	addr, err := os.ReadFile(filepath.Join(clone, ".run", "address"))
	if err != nil {
		t.Fatalf("G-WALR-c: no .run/address after boot: %v", err)
	}
	base = strings.TrimSpace(string(addr))
	tok, err := os.ReadFile(filepath.Join(clone, ".run", "token"))
	if err != nil {
		t.Fatalf("G-WALR-c: no .run/token after boot: %v", err)
	}
	token = strings.TrimSpace(string(tok))
	return clone, base, token
}

// gcSeedCorpusChunk inserts ONE real corpus_chunk row directly into the store FILE while the daemon holds
// it — the same "harness writes the FILE, never the product's door" idiom gates/record-wiring's `forge`
// uses for the `record` table (WAL + a busy timeout so it does not collide with the live writer). This is
// the join target `chunkDocIDs`/`resolveWorthALookDocID` (cmd/scd/worthalook.go) reads at /v1/worthalook
// time — a REAL round-trip through that read path, never a hand-built response fixture (24COND-GATELIVE-1).
func gcSeedCorpusChunk(t *testing.T, clone, id, docID, text string) {
	t.Helper()
	dbPath := filepath.Join(clone, ".run", "store.db")
	db, err := sql.Open("sqlite", "file:"+dbPath+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatalf("G-WALR-c: opening store file %s: %v", dbPath, err)
	}
	defer db.Close()
	_, err = db.Exec(
		`INSERT INTO corpus_chunk (id, doc_id, text, retrieval_text, provenance) VALUES (?, ?, ?, ?, ?)`,
		id, docID, text, text, "fixture-corpus")
	if err != nil {
		t.Fatalf("G-WALR-c: seeding corpus_chunk row id=%q: %v", id, err)
	}
}

type gcSSEEvent struct {
	name, data string
}

func gcParseSSE(raw string) []gcSSEEvent {
	var events []gcSSEEvent
	var name string
	var data []string
	flush := func() {
		if name == "" && len(data) == 0 {
			return
		}
		events = append(events, gcSSEEvent{name: name, data: strings.Join(data, "\n")})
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

func gcAsk(t *testing.T, base, token, question string) (class string, claims []map[string]json.RawMessage) {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"question": question})
	req, _ := http.NewRequest(http.MethodPost, strings.TrimRight(base, "/")+"/v1/ask", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("G-WALR-c: POST /v1/ask: %v", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("G-WALR-c: POST /v1/ask returned %d: %s", resp.StatusCode, raw)
	}
	events := gcParseSSE(string(raw))
	var results []gcSSEEvent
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
		t.Fatalf("G-WALR-c INCONCLUSIVE: /v1/ask streamed %d `result` events, want exactly 1. Events: [%s]",
			len(results), strings.Join(names, " "))
	}
	var r struct {
		Class  string                     `json:"class"`
		Claims []map[string]json.RawMessage `json:"claims"`
	}
	if err := json.Unmarshal([]byte(results[0].data), &r); err != nil {
		t.Fatalf("G-WALR-c: terminal result did not decode: %v", err)
	}
	return r.Class, r.Claims
}

type gcWalRow struct {
	ID    string `json:"id"`
	Kind  string `json:"kind"`
	Class string `json:"class"`
	Why   string `json:"why"`
	DocID string `json:"doc_id"`
}

func gcGetWorthALook(t *testing.T, base, token string) []gcWalRow {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, strings.TrimRight(base, "/")+"/v1/worthalook", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("G-WALR-c: GET /v1/worthalook: %v", err)
	}
	defer resp.Body.Close()
	var rows []gcWalRow
	if err := json.NewDecoder(resp.Body).Decode(&rows); err != nil {
		t.Fatalf("G-WALR-c: /v1/worthalook did not decode: %v", err)
	}
	return rows
}

// TestGWALRc_MixedClassAnswerStillResolvesDocID is G-WALR-c (CONTRACT.md §2a).
func TestGWALRc_MixedClassAnswerStillResolvesDocID(t *testing.T) {
	clone, base, token := gcBoot(t)

	// fixture-known-1 / fixture-doc-1: the SAME ids cmd/scd/verbs_gate.go's fixtureCorpus and scriptedModel
	// use for the in-memory grounding funnel (Text, DocID literal fields there). Seeding the REAL
	// corpus_chunk table with the matching row is what lets this gate observe a genuine join rather than a
	// hand-built response fixture (24COND-GATELIVE-1).
	gcSeedCorpusChunk(t, clone, "fixture-known-1", "fixture-doc-1",
		"Once provisioned, the appliance operates fully air-gapped and serves only over loopback.")

	// A plain question with NONE of verbs_gate.go's topic keywords (convoy/unbacked/miscased/projection/
	// upgrade/frameclass) — the scripted model's UNCONDITIONAL base claim set is already the mixed shape
	// this gate needs: one claim cites fixture-known-1 (clean, resolves); three cite ids that dangle
	// (fixture-absent-1 is not in the known set; fixture-poison-1/-2 are screened out), each downgraded to
	// ungrounded, dragging the WHOLE envelope's derived class down with them.
	class, claims := gcAsk(t, base, token, "Please summarize what the documentation says about the appliance.")
	if class == "measured" {
		t.Fatal("G-WALR-c INCONCLUSIVE: the terminal answer came back class=measured — the scripted model's " +
			"fixture set changed shape; this gate needs the WHOLE envelope downgraded while ONE claim " +
			"survives measured, which is what verbs_gate.go's unconditional base claims are supposed to be.")
	}
	sawMeasuredCitingKnown := false
	for _, c := range claims {
		var cls string
		_ = json.Unmarshal(c["class"], &cls)
		if cls != "measured" {
			continue
		}
		var cites []map[string]json.RawMessage
		_ = json.Unmarshal(c["citations"], &cites)
		for _, cite := range cites {
			var chunkID string
			_ = json.Unmarshal(cite["chunk_id"], &chunkID)
			if chunkID == "fixture-known-1" {
				sawMeasuredCitingKnown = true
			}
		}
	}
	if !sawMeasuredCitingKnown {
		t.Fatal("G-WALR-c INCONCLUSIVE: no served claim is class=measured citing fixture-known-1 — cannot " +
			"test the mixed-class resolution property with nothing genuinely measured in this answer.")
	}

	// The record now holds exactly ONE entry (fresh store, no serve-probe under this boot mode) — the
	// mixed-class answer just served, whose WHOLE-envelope class is `ungrounded` (asserted above) even
	// though one of its claims is genuinely measured and cites a chunk that DOES resolve to a real document.
	rows := gcGetWorthALook(t, base, token)
	if len(rows) != 1 {
		t.Fatalf("G-WALR-c INCONCLUSIVE: expected exactly 1 /v1/worthalook row (one record entry), got %d: %+v",
			len(rows), rows)
	}
	row := rows[0]
	if row.Class != class {
		t.Fatalf("G-WALR-c INCONCLUSIVE: /v1/worthalook row class=%q does not match the terminal answer's "+
			"class=%q for what should be the same record entry.", row.Class, class)
	}
	if row.DocID != "fixture-doc-1" {
		t.Fatalf("G-WALR-c FAILED: /v1/worthalook's row for a MIXED-class answer (whole-envelope class=%q) "+
			"carries doc_id=%q, want %q. The answer has a genuinely measured claim citing fixture-known-1, "+
			"which resolves to fixture-doc-1 in this session's real corpus_chunk table — resolveWorthALookDocID "+
			"gates on the WHOLE ENVELOPE's class instead of inspecting individual claims, so a real multi-claim "+
			"answer with any downgraded sibling claim never gets its doc_id resolved at all. This is R3-1-LIVE, "+
			"reproduced without the operator's own corpus.", row.Class, row.DocID, "fixture-doc-1")
	}
}
