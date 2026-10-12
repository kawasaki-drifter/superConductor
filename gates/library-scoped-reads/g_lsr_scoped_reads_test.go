//go:build gate

// Gates G-LSR-a/b/c — `gates/library-scoped-reads` (CONTRACT.md). `24LIB-P1`: the bare `GET /v1/library`
// is a `knowledge.MaxLimit`-capped sample, not the corpus; `docs/07-APP-API.md` §8 rev 2 decided two
// additive scoped reads (`?doc_id=`, `?view=documents`) that must stay correct past that cap. Harness
// mirrors `gates/L3.8/harness_l38_test.go`'s `l38SeedCorpus` and
// `gates/worthalook-resolve/g_walr_c_mixed_class_test.go`'s `gcSeedCorpusChunk` exactly (`D-28`'s idiom):
// seed the real `corpus_chunk` table by raw SQL before/alongside `just run` boots a `-tags gate` daemon,
// then drive the real HTTP door — never a hand-built response (`24COND-GATELIVE-1`).
package lsr

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

const maxLimit = 1000 // knowledge.MaxLimit, mirrored (gate package cannot import an internal const across module boundaries differently than any sibling gate already does)

func lsrRepoRoot(t *testing.T) string {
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
			t.Fatal("G-LSR: go.mod not found above the test dir")
		}
		dir = parent
	}
}

// lsrCloneHEAD mirrors gates/L3.8's and gates/worthalook-resolve's proven idiom: an uncommitted file that
// happens to make the surface work is exactly the drift the exam exists to catch (gates/D0).
func lsrCloneHEAD(t *testing.T) string {
	t.Helper()
	root := lsrRepoRoot(t)
	clone := filepath.Join(t.TempDir(), "clone")
	cmd := exec.Command("git", "clone", "--quiet", "--no-hardlinks", root, clone)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("G-LSR: git clone failed: %v\n%s", err, out)
	}
	return clone
}

// lsrSeedRow is one row to insert directly into corpus_chunk.
type lsrSeedRow struct {
	id, docID string
	locStart  int
}

// lsrSeedChunks batches the INSERT in one transaction (D-28's idiom, scaled: hundreds to low thousands of
// rows). Called BEFORE the daemon is booted, mirroring l38SeedCorpus's ordering exactly, OR while the
// daemon holds the file (WAL + busy timeout), mirroring gcSeedCorpusChunk — both prior gates establish
// either ordering is safe; this harness seeds before boot for simplicity, matching l38SeedCorpus.
func lsrSeedChunks(t *testing.T, clone string, rows []lsrSeedRow) {
	t.Helper()
	runDir := filepath.Join(clone, ".run")
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		t.Fatalf("G-LSR: mkdir %s: %v", runDir, err)
	}
	storePath := filepath.Join(runDir, "store.db")
	db, err := sql.Open("sqlite", "file:"+storePath+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatalf("G-LSR: open %s for seeding: %v", storePath, err)
	}
	defer func() { _ = db.Close() }()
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
	ingest_time    TEXT    NOT NULL DEFAULT ''
);`
	if _, err := db.Exec(createTable); err != nil {
		t.Fatalf("G-LSR: create corpus_chunk for seeding: %v", err)
	}
	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("G-LSR: begin seed tx: %v", err)
	}
	stmt, err := tx.Prepare(
		"INSERT INTO corpus_chunk (id, doc_id, text, retrieval_text, provenance, loc_start, loc_end, ingest_id) " +
			"VALUES (?, ?, ?, ?, ?, ?, ?, ?)")
	if err != nil {
		t.Fatalf("G-LSR: prepare seed insert: %v", err)
	}
	for _, row := range rows {
		text := fmt.Sprintf("fixture chunk %s of document %s", row.id, row.docID)
		if _, err := stmt.Exec(row.id, row.docID, text, text, "fixture-corpus", row.locStart, row.locStart+1, "gates-lsr-seed"); err != nil {
			_ = tx.Rollback()
			t.Fatalf("G-LSR: seed corpus_chunk row %q: %v", row.id, err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("G-LSR: commit seed tx: %v", err)
	}
}

// lsrBoot boots the //go:build gate fixture daemon (SCD_BUILD_TAGS=gate: scripted reason model, no
// --corpus, no SC_LOADOUT) from a clean clone, AFTER seeding — mirrors gates/L3.8's l38Boot ordering.
func lsrBoot(t *testing.T, clone string) (base, token string) {
	t.Helper()
	env := append(os.Environ(), "SCD_BUILD_TAGS=gate")
	cmd := exec.Command("just", "run")
	cmd.Dir = clone
	cmd.Env = env
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("G-LSR: `just run` (SCD_BUILD_TAGS=gate) did not succeed from a clean clone.\n%s", out)
	}
	t.Cleanup(func() {
		stop := exec.Command("just", "run-stop")
		stop.Dir = clone
		_ = stop.Run()
	})
	addr, err := os.ReadFile(filepath.Join(clone, ".run", "address"))
	if err != nil {
		t.Fatalf("G-LSR: no .run/address after boot: %v", err)
	}
	base = strings.TrimSpace(string(addr))
	tok, err := os.ReadFile(filepath.Join(clone, ".run", "token"))
	if err != nil {
		t.Fatalf("G-LSR: no .run/token after boot: %v", err)
	}
	token = strings.TrimSpace(string(tok))
	return base, token
}

type lsrChunkRow struct {
	ID       string `json:"id"`
	DocID    string `json:"doc_id"`
	Store    string `json:"store"`
	LocStart int    `json:"loc_start"`
}

type lsrDocRow struct {
	DocID  string `json:"doc_id"`
	Store  string `json:"store"`
	Chunks int    `json:"chunks"`
}

func lsrGet(t *testing.T, base, token, path string) ([]byte, int) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, strings.TrimRight(base, "/")+path, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("G-LSR: GET %s: %v", path, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 50<<20))
	return raw, resp.StatusCode
}

// TestGLSRa_DocScopedReadSurvivesTheCap is G-LSR-a (CONTRACT.md §4): doc-big's 1200 chunks all sort
// lexically AFTER filler-doc's 1000 chunks, which alone fill the bare route's entire MaxLimit budget.
func TestGLSRa_DocScopedReadSurvivesTheCap(t *testing.T) {
	clone := lsrCloneHEAD(t)

	var rows []lsrSeedRow
	for i := 0; i < maxLimit; i++ {
		rows = append(rows, lsrSeedRow{id: fmt.Sprintf("a-%04d", i), docID: "filler-doc", locStart: i})
	}
	const bigCount = maxLimit + 200
	for i := 0; i < bigCount; i++ {
		rows = append(rows, lsrSeedRow{id: fmt.Sprintf("z-%04d", i), docID: "doc-big", locStart: i})
	}
	lsrSeedChunks(t, clone, rows)
	base, token := lsrBoot(t, clone)

	var (
		all   []lsrChunkRow
		after string
	)
	for page := 0; page < 10; page++ {
		path := "/v1/library?doc_id=doc-big"
		if after != "" {
			path += "&after=" + after
		}
		raw, status := lsrGet(t, base, token, path)
		if status != http.StatusOK {
			t.Fatalf("G-LSR-a: GET %s returned %d: %s", path, status, raw)
		}
		var got []lsrChunkRow
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Fatalf("G-LSR-a: page %d did not decode as a chunk array: %v\nbody: %s", page, err, raw)
		}
		if len(got) == 0 {
			break
		}
		if len(got) > maxLimit {
			t.Fatalf("G-LSR-a: page %d returned %d rows, want at most MaxLimit=%d", page, len(got), maxLimit)
		}
		all = append(all, got...)
		last := got[len(got)-1]
		after = fmt.Sprintf("%d,%s", last.LocStart, last.ID)
		if len(got) < maxLimit {
			break
		}
	}

	if len(all) != bigCount {
		t.Fatalf("G-LSR-a FAILED: doc_id=doc-big returned %d rows across all pages, want %d (its true seeded "+
			"chunk count, exceeding MaxLimit=%d). A scoped read implemented as a post-hoc filter over the bare "+
			"MaxLimit-capped scan would return 0, since every doc-big id sorts lexically after every filler-doc "+
			"id that fills the bare scan's entire budget.", len(all), bigCount, maxLimit)
	}
	for i, row := range all {
		if row.DocID != "doc-big" {
			t.Fatalf("G-LSR-a FAILED: row %d has doc_id=%q, want only doc-big rows ever returned for "+
				"?doc_id=doc-big", i, row.DocID)
		}
	}
	if !sort.SliceIsSorted(all, func(i, j int) bool { return all[i].LocStart < all[j].LocStart }) {
		t.Fatalf("G-LSR-a FAILED: rows are not strictly ascending by loc_start across pages")
	}

	rawMissing, status := lsrGet(t, base, token, "/v1/library?doc_id=does-not-exist")
	if status != http.StatusOK {
		t.Fatalf("G-LSR-a: GET ?doc_id=does-not-exist returned %d: %s", status, rawMissing)
	}
	var missing []lsrChunkRow
	if err := json.Unmarshal(rawMissing, &missing); err != nil {
		t.Fatalf("G-LSR-a: ?doc_id=does-not-exist did not decode as an array: %v\nbody: %s", err, rawMissing)
	}
	if len(missing) != 0 {
		t.Fatalf("G-LSR-a FAILED: ?doc_id=does-not-exist returned %d rows, want 0 (empty array)", len(missing))
	}
}

// TestGLSRb_ViewDocumentsReportsTrueCountsPastTheCap is G-LSR-b (CONTRACT.md §4): doc-big's true chunk
// count (1200) exceeds MaxLimit and must be reported as such, not clipped to 1000.
func TestGLSRb_ViewDocumentsReportsTrueCountsPastTheCap(t *testing.T) {
	clone := lsrCloneHEAD(t)

	var rows []lsrSeedRow
	for i := 0; i < maxLimit; i++ {
		rows = append(rows, lsrSeedRow{id: fmt.Sprintf("a-%04d", i), docID: "filler-doc", locStart: i})
	}
	const bigCount = maxLimit + 200
	for i := 0; i < bigCount; i++ {
		rows = append(rows, lsrSeedRow{id: fmt.Sprintf("z-%04d", i), docID: "doc-big", locStart: i})
	}
	const smallCount = 7
	for i := 0; i < smallCount; i++ {
		rows = append(rows, lsrSeedRow{id: fmt.Sprintf("m-%04d", i), docID: "doc-small", locStart: i})
	}
	lsrSeedChunks(t, clone, rows)
	base, token := lsrBoot(t, clone)

	raw, status := lsrGet(t, base, token, "/v1/library?view=documents")
	if status != http.StatusOK {
		t.Fatalf("G-LSR-b: GET ?view=documents returned %d: %s", status, raw)
	}
	var got []lsrDocRow
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("G-LSR-b: ?view=documents did not decode as a document array: %v\nbody: %s", err, raw)
	}

	byDoc := map[string]lsrDocRow{}
	for _, d := range got {
		byDoc[d.DocID] = d
	}
	want := map[string]int{"filler-doc": maxLimit, "doc-big": bigCount, "doc-small": smallCount}
	for docID, wantChunks := range want {
		d, ok := byDoc[docID]
		if !ok {
			t.Fatalf("G-LSR-b FAILED: ?view=documents has no row for %q (3 documents seeded, %d total rows "+
				"in corpus_chunk, exceeding MaxLimit=%d)", docID, maxLimit+bigCount+smallCount, maxLimit)
		}
		if d.Chunks != wantChunks {
			t.Fatalf("G-LSR-b FAILED: %q reports chunks=%d, want %d (its true seeded count). Reporting "+
				"MaxLimit=%d for doc-big specifically would mean the count came from the capped bare scan, "+
				"not a true aggregate.", docID, d.Chunks, wantChunks, maxLimit)
		}
	}

	if !sort.SliceIsSorted(got, func(i, j int) bool {
		if got[i].Store != got[j].Store {
			return got[i].Store < got[j].Store
		}
		return got[i].DocID < got[j].DocID
	}) {
		t.Fatalf("G-LSR-b FAILED: document rows are not ascending by (store, doc_id)")
	}
}

// TestGLSRc_AfterCursorMechanics is G-LSR-c (CONTRACT.md §4): a cheap fixture exercising the
// &after=<store>,<doc_id> cursor on ?view=documents literally, not at >MaxLimit-document scale (§5
// residual 1).
func TestGLSRc_AfterCursorMechanics(t *testing.T) {
	clone := lsrCloneHEAD(t)
	lsrSeedChunks(t, clone, []lsrSeedRow{
		{id: "c-alpha-0", docID: "doc-alpha", locStart: 0},
		{id: "c-bravo-0", docID: "doc-bravo", locStart: 0},
		{id: "c-charlie-0", docID: "doc-charlie", locStart: 0},
		{id: "c-delta-0", docID: "doc-delta", locStart: 0},
	})
	base, token := lsrBoot(t, clone)

	raw, status := lsrGet(t, base, token, "/v1/library?view=documents")
	if status != http.StatusOK {
		t.Fatalf("G-LSR-c: GET ?view=documents returned %d: %s", status, raw)
	}
	var full []lsrDocRow
	if err := json.Unmarshal(raw, &full); err != nil {
		t.Fatalf("G-LSR-c: ?view=documents did not decode: %v\nbody: %s", err, raw)
	}
	if len(full) != 4 {
		t.Fatalf("G-LSR-c INCONCLUSIVE: expected exactly 4 document rows from 4 seeded documents, got %d: %+v",
			len(full), full)
	}

	cursor := fmt.Sprintf("%s,%s", full[1].Store, full[1].DocID)
	raw2, status2 := lsrGet(t, base, token, "/v1/library?view=documents&after="+cursor)
	if status2 != http.StatusOK {
		t.Fatalf("G-LSR-c: GET ?view=documents&after=%s returned %d: %s", cursor, status2, raw2)
	}
	var rest []lsrDocRow
	if err := json.Unmarshal(raw2, &rest); err != nil {
		t.Fatalf("G-LSR-c: paged ?view=documents did not decode: %v\nbody: %s", err, raw2)
	}
	wantRest := full[2:]
	if len(rest) != len(wantRest) {
		t.Fatalf("G-LSR-c FAILED: after=%s returned %d documents, want %d (strictly after the cursor row)",
			cursor, len(rest), len(wantRest))
	}
	for i := range rest {
		if rest[i].DocID != wantRest[i].DocID {
			t.Fatalf("G-LSR-c FAILED: after=%s page[%d]=%q, want %q", cursor, i, rest[i].DocID, wantRest[i].DocID)
		}
	}
}
