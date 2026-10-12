//go:build gate

// Gates G-L27-c1-wire / G-L27-c5-mutate — `gates/L2.7/CONTRACT.md` §4/§6.
//
// C1 (docs/02 L2.7): "/v1/library has the field for every document; none empty." C5: "the wire exposes it
// read-only; nothing on the UI or API can re-mark a stored document after ingest." Both run over the same
// seeded corpus for the same reason `gates/L2.7/CONTRACT.md` §4 gives: standing the daemon up twice to
// split one property in two would cost without buying independence.
//
// Harness mirrors `gates/library-scoped-reads/g_lsr_scoped_reads_test.go` exactly (`D-28`'s idiom: raw SQL
// seed into a real `corpus_chunk` BEFORE `just run` boots a `-tags gate` daemon, then the real HTTP door —
// never a hand-built response, `24COND-GATELIVE-1`). The one addition: this harness's own `CREATE TABLE`
// already carries a `classification` column the shipped schema does not yet have (`CONTRACT.md` §1: "the
// gates do not compile until the implementation exists... correct starting state" — this file COMPILES
// today; it is RED by assertion failure instead, exactly as `gates/library-scoped-reads` was before its
// scoped reads existed).
package l27

import (
	"database/sql"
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

	_ "modernc.org/sqlite"
)

func l27RepoRoot(t *testing.T) string {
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
			t.Fatal("G-L27: go.mod not found above the test dir")
		}
		dir = parent
	}
}

func l27CloneHEAD(t *testing.T) string {
	t.Helper()
	root := l27RepoRoot(t)
	clone := filepath.Join(t.TempDir(), "clone")
	cmd := exec.Command("git", "clone", "--quiet", "--no-hardlinks", root, clone)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("G-L27: git clone failed: %v\n%s", err, out)
	}
	return clone
}

type l27SeedRow struct {
	id, docID, classification string
}

// l27SeedCorpus seeds three documents, one chunk each — enough to walk the bare route, the doc-scoped
// route and the documents view once each; this unit tests marking, not scale (gates/library-scoped-reads
// already owns the MaxLimit-scale property and CONTRACT.md §6 says so explicitly).
var l27SeedRows = []l27SeedRow{
	{"chunk-secret-1", "doc-secret", "SECRET"},
	{"chunk-official-1", "doc-official", "OFFICIAL"},
	{"chunk-unmarked-1", "doc-unmarked", "UNMARKED"},
}

func l27SeedCorpus(t *testing.T, clone string) {
	t.Helper()
	runDir := filepath.Join(clone, ".run")
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		t.Fatalf("G-L27: mkdir %s: %v", runDir, err)
	}
	storePath := filepath.Join(runDir, "store.db")
	db, err := sql.Open("sqlite", "file:"+storePath+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatalf("G-L27: open %s for seeding: %v", storePath, err)
	}
	defer func() { _ = db.Close() }()
	// Mirrors services/knowledge/store.go's migrate() corpus_chunk shape, PLUS the classification column
	// this unit's CONTRACT proposes (CONTRACT.md §3: "DEFAULT '' keeps every existing fixture-seeding
	// gate's INSERT list unaffected" — this harness is itself evidence of that: it names the column
	// explicitly and nothing about the other seeded columns changes).
	const createTable = `
CREATE TABLE IF NOT EXISTS corpus_chunk (
	id             TEXT PRIMARY KEY,
	doc_id         TEXT NOT NULL,
	text           TEXT NOT NULL,
	retrieval_text TEXT NOT NULL,
	provenance     TEXT NOT NULL,
	injection_tag  TEXT NOT NULL DEFAULT '',
	loc_start      INTEGER NOT NULL DEFAULT 0,
	loc_end        INTEGER NOT NULL DEFAULT 0,
	loc_page       INTEGER NOT NULL DEFAULT 0,
	parent_id      TEXT    NOT NULL DEFAULT '',
	ingest_id      TEXT    NOT NULL DEFAULT '',
	ingest_time    TEXT    NOT NULL DEFAULT '',
	classification TEXT    NOT NULL DEFAULT ''
);`
	if _, err := db.Exec(createTable); err != nil {
		t.Fatalf("G-L27: create corpus_chunk for seeding: %v", err)
	}
	for _, row := range l27SeedRows {
		text := fmt.Sprintf("fixture chunk %s of document %s", row.id, row.docID)
		_, err := db.Exec(
			"INSERT INTO corpus_chunk (id, doc_id, text, retrieval_text, provenance, ingest_id, classification) "+
				"VALUES (?, ?, ?, ?, ?, ?, ?)",
			row.id, row.docID, text, text, "fixture-corpus", "gates-l27-seed", row.classification)
		if err != nil {
			t.Fatalf("G-L27: seed corpus_chunk row %q: %v", row.id, err)
		}
	}
}

func l27Boot(t *testing.T, clone string) (base, token string) {
	t.Helper()
	env := append(os.Environ(), "SCD_BUILD_TAGS=gate")
	cmd := exec.Command("just", "run")
	cmd.Dir = clone
	cmd.Env = env
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("G-L27: `just run` (SCD_BUILD_TAGS=gate) did not succeed from a clean clone.\n%s", out)
	}
	t.Cleanup(func() {
		stop := exec.Command("just", "run-stop")
		stop.Dir = clone
		_ = stop.Run()
	})
	addr, err := os.ReadFile(filepath.Join(clone, ".run", "address"))
	if err != nil {
		t.Fatalf("G-L27: no .run/address after boot: %v", err)
	}
	base = strings.TrimSpace(string(addr))
	tok, err := os.ReadFile(filepath.Join(clone, ".run", "token"))
	if err != nil {
		t.Fatalf("G-L27: no .run/token after boot: %v", err)
	}
	token = strings.TrimSpace(string(tok))
	return base, token
}

// l27ChunkRow is the frozen wire shape this unit adds to (CONTRACT.md §2's "classification" field, added
// to today's libraryRow — cmd/scd/main.go — alongside its existing id/doc_id/store fields).
type l27ChunkRow struct {
	ID             string `json:"id"`
	DocID          string `json:"doc_id"`
	Classification string `json:"classification"`
}

type l27DocRow struct {
	DocID          string `json:"doc_id"`
	Classification string `json:"classification"`
}

func l27Do(t *testing.T, base, token, method, path, body string) ([]byte, int) {
	t.Helper()
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req, _ := http.NewRequest(method, strings.TrimRight(base, "/")+path, reader)
	req.Header.Set("Authorization", "Bearer "+token)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("G-L27: %s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 50<<20))
	return raw, resp.StatusCode
}

// TestG27c1_WireExposesClassificationOnEveryRoute is G-L27-c1-wire: every one of the three /v1/library
// shapes (bare, ?doc_id=, ?view=documents) carries the seeded classification, never empty.
func TestG27c1_WireExposesClassificationOnEveryRoute(t *testing.T) {
	clone := l27CloneHEAD(t)
	l27SeedCorpus(t, clone)
	base, token := l27Boot(t, clone)

	want := map[string]string{"doc-secret": "SECRET", "doc-official": "OFFICIAL", "doc-unmarked": "UNMARKED"}

	raw, status := l27Do(t, base, token, http.MethodGet, "/v1/library", "")
	if status != http.StatusOK {
		t.Fatalf("G-L27-c1 FAILED: GET /v1/library returned %d: %s", status, raw)
	}
	var bare []l27ChunkRow
	if err := json.Unmarshal(raw, &bare); err != nil {
		t.Fatalf("G-L27-c1 FAILED: bare route did not decode with a classification field: %v\nbody: %s", err, raw)
	}
	seen := map[string]bool{}
	for _, row := range bare {
		wantMark, known := want[row.DocID]
		if !known {
			continue // the appliance's own self-knowledge corpus may also be present; not this unit's concern
		}
		if row.Classification == "" {
			t.Fatalf("G-L27-c1 FAILED: bare route row doc_id=%s has an EMPTY classification — a silent absence", row.DocID)
		}
		if row.Classification != wantMark {
			t.Fatalf("G-L27-c1 FAILED: bare route row doc_id=%s classification=%q, want %q", row.DocID, row.Classification, wantMark)
		}
		seen[row.DocID] = true
	}
	for docID := range want {
		if !seen[docID] {
			t.Fatalf("G-L27-c1 FAILED: bare route never returned doc_id=%s at all", docID)
		}
	}

	for docID, wantMark := range want {
		raw, status := l27Do(t, base, token, http.MethodGet, "/v1/library?doc_id="+docID, "")
		if status != http.StatusOK {
			t.Fatalf("G-L27-c1 FAILED: GET /v1/library?doc_id=%s returned %d: %s", docID, status, raw)
		}
		var scoped []l27ChunkRow
		if err := json.Unmarshal(raw, &scoped); err != nil {
			t.Fatalf("G-L27-c1 FAILED: doc-scoped route did not decode: %v\nbody: %s", err, raw)
		}
		if len(scoped) == 0 {
			t.Fatalf("G-L27-c1 FAILED: ?doc_id=%s returned no rows", docID)
		}
		for _, row := range scoped {
			if row.Classification != wantMark {
				t.Fatalf("G-L27-c1 FAILED: ?doc_id=%s row classification=%q, want %q", docID, row.Classification, wantMark)
			}
		}
	}

	rawDocs, status := l27Do(t, base, token, http.MethodGet, "/v1/library?view=documents", "")
	if status != http.StatusOK {
		t.Fatalf("G-L27-c1 FAILED: GET /v1/library?view=documents returned %d: %s", status, rawDocs)
	}
	var docs []l27DocRow
	if err := json.Unmarshal(rawDocs, &docs); err != nil {
		t.Fatalf("G-L27-c1 FAILED: documents view did not decode with a classification field: %v\nbody: %s", err, rawDocs)
	}
	seenDoc := map[string]bool{}
	for _, d := range docs {
		wantMark, known := want[d.DocID]
		if !known {
			continue
		}
		if d.Classification != wantMark {
			t.Fatalf("G-L27-c1 FAILED: documents view doc_id=%s classification=%q, want %q", d.DocID, d.Classification, wantMark)
		}
		seenDoc[d.DocID] = true
	}
	for docID := range want {
		if !seenDoc[docID] {
			t.Fatalf("G-L27-c1 FAILED: documents view never returned doc_id=%s", docID)
		}
	}
	t.Log("G-L27-c1-wire PASS: classification is present, correct and non-empty on all three /v1/library shapes")
}

// TestG27c5_NoVerbMutatesClassification is G-L27-c5-mutate: every non-GET attempt against /v1/library is
// refused, and a document's classification is unchanged by having been attempted against.
func TestG27c5_NoVerbMutatesClassification(t *testing.T) {
	clone := l27CloneHEAD(t)
	l27SeedCorpus(t, clone)
	base, token := l27Boot(t, clone)

	attempt := `{"doc_id":"doc-secret","classification":"OFFICIAL"}`
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		raw, status := l27Do(t, base, token, method, "/v1/library?doc_id=doc-secret", attempt)
		if status >= 200 && status < 300 {
			t.Fatalf("G-L27-c5 FAILED: %s /v1/library?doc_id=doc-secret succeeded (%d): %s — a re-marking path must not exist", method, status, raw)
		}
	}

	raw, status := l27Do(t, base, token, http.MethodGet, "/v1/library?doc_id=doc-secret", "")
	if status != http.StatusOK {
		t.Fatalf("G-L27-c5: GET after mutation attempts returned %d: %s", status, raw)
	}
	var rows []l27ChunkRow
	if err := json.Unmarshal(raw, &rows); err != nil || len(rows) == 0 {
		t.Fatalf("G-L27-c5: could not re-read doc-secret after mutation attempts: %v\nbody: %s", err, raw)
	}
	for _, row := range rows {
		if row.Classification != "SECRET" {
			t.Fatalf("G-L27-c5 FAILED: doc-secret's classification changed to %q after a non-GET attempt — it must stay %q", row.Classification, "SECRET")
		}
	}

	// A plausible dedicated re-mark path must not exist either (the census half, alongside the
	// behavioural half above — docs/04's own rule that a path check alone is not enough is why this is
	// the SECOND assertion, not the only one).
	for _, path := range []string{"/v1/library/doc-secret/classification", "/v1/classification", "/v1/library/mark"} {
		raw, status := l27Do(t, base, token, http.MethodPost, path, attempt)
		if status >= 200 && status < 300 {
			t.Fatalf("G-L27-c5 FAILED: a re-marking route exists at %s (%d): %s", path, status, raw)
		}
	}
	t.Log("G-L27-c5-mutate PASS: no verb and no route re-marks a stored document")
}
