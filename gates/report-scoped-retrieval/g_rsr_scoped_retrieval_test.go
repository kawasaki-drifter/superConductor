//go:build gate

// Gate G-RSR — `gates/report-scoped-retrieval` (CONTRACT.md). `24REPORT-P1`: a document-scoped ask must
// restrict EACH retrieval arm's own wide candidate set BEFORE the cut, never filter an already-capped
// result — the design doc's own named failure mode ("a post-filter on the top 8 starves the set"),
// generalised here to the wideK cut both arms apply before fusion. Pure services/knowledge-level: no
// daemon, no HTTP, no model (CONTRACT.md §1/§3) — this unit gates the layer underneath the wire, not the
// wire itself.
package reportscopedretrieval

import (
	"context"
	"database/sql"
	"encoding/binary"
	"fmt"
	"math"
	"path/filepath"
	"testing"

	"superconductor/services/knowledge"

	_ "modernc.org/sqlite"
)

const rsrWideK = 75 // mirrors cmd/scd/verbs_prod.go's wideK exactly — the real production cut this unit proves survives scoping.

// rsrOpen opens a fresh knowledge.Store at a temp path — knowledge.Open creates corpus_chunk and ensures
// corpus_fts exists (services/knowledge/corpus_schema.go), confirmed by gates/corpus-live and
// gates/seal-corpus both inserting into corpus_fts directly post-Open with no prior CREATE.
func rsrOpen(t *testing.T) (*knowledge.Store, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "rsr-store.db")
	st, err := knowledge.Open(path)
	if err != nil {
		t.Fatalf("G-RSR: knowledge.Open(%s): %v", path, err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st, path
}

// rsrRawDB opens the SAME file a second, raw connection for seeding — mirrors gates/corpus-live's
// stageCorpus and gates/L3.8's harness idiom (seed via database/sql, read via the real Store).
func rsrRawDB(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatalf("G-RSR: raw open %s: %v", path, err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

// rsrSeedChunk inserts one corpus_chunk row AND its corpus_fts index row (the fts5 content table is
// external, store.go's own Retrieve joins corpus_fts.rowid = corpus_chunk.rowid — an insert into
// corpus_chunk alone is invisible to the BM25 arm, exactly as ingestion/corpus.py does both inserts).
func rsrSeedChunk(t *testing.T, db *sql.DB, id, docID, text string) {
	t.Helper()
	res, err := db.Exec(
		`INSERT INTO corpus_chunk (id, doc_id, text, retrieval_text, provenance, loc_start, loc_end, ingest_id, ingest_time)
		 VALUES (?, ?, ?, ?, ?, 0, ?, 'gates-rsr-seed', '2026-10-15T00:00:00Z')`,
		id, docID, text, text, "fixture-corpus", len(text))
	if err != nil {
		t.Fatalf("G-RSR: seed corpus_chunk %q: %v", id, err)
	}
	rowid, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("G-RSR: rowid of %q: %v", id, err)
	}
	if _, err := db.Exec(`INSERT INTO corpus_fts (rowid, retrieval_text) VALUES (?, ?)`, rowid, text); err != nil {
		t.Fatalf("G-RSR: index %q into corpus_fts: %v", id, err)
	}
}

// rsrCreateEmbeddingTable creates corpus_embedding — ingestion-owned, NOT created by knowledge.Open
// (services/knowledge/dense.go's own comment: "no corpus_embedding at all" is a valid absent-arm state).
// DDL copied verbatim from ingestion/corpus.py, same idiom services/knowledge/corpus_inventory_test.go
// already uses to seed this table directly.
func rsrCreateEmbeddingTable(t *testing.T, db *sql.DB) {
	t.Helper()
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS corpus_embedding (
		chunk_id  TEXT PRIMARY KEY REFERENCES corpus_chunk(id),
		dim       INTEGER NOT NULL,
		embedding BLOB    NOT NULL
	)`); err != nil {
		t.Fatalf("G-RSR: create corpus_embedding: %v", err)
	}
}

// rsrPackFloat32LE mirrors services/knowledge/dense_test.go's packFloat32LE (unexported, same package
// boundary every other gate in this repo respects) — little-endian float32, what unpackFloat32LE reads.
func rsrPackFloat32LE(vec []float32) []byte {
	buf := make([]byte, 4*len(vec))
	for i, v := range vec {
		binary.LittleEndian.PutUint32(buf[i*4:], math.Float32bits(v))
	}
	return buf
}

func rsrSeedEmbedding(t *testing.T, db *sql.DB, chunkID string, vec []float32) {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO corpus_embedding (chunk_id, dim, embedding) VALUES (?, ?, ?)`,
		chunkID, len(vec), rsrPackFloat32LE(vec)); err != nil {
		t.Fatalf("G-RSR: seed corpus_embedding %q: %v", chunkID, err)
	}
}

func rsrIDs(chunks []knowledge.Chunk) []string {
	out := make([]string, len(chunks))
	for i, c := range chunks {
		out[i] = c.ID
	}
	return out
}

func rsrAllDocID(t *testing.T, chunks []knowledge.Chunk, want string) {
	t.Helper()
	for _, c := range chunks {
		if c.DocID != want {
			t.Fatalf("G-RSR FAILED: chunk %q has doc_id=%q, want only %q ever present", c.ID, c.DocID, want)
		}
	}
}

// TestGRSRa_BM25ScopeSurvivesTheWideKCap is RSR-1 (CONTRACT.md §4): filler-doc's 75 "rsrterm"-only rows
// alone fill the funnel's own wideK=75 BM25 cut; doc-b's one chunk carries the term too but padded so
// bm25's length normalisation ranks it last. An unscoped retrieve at TopK=wideK must starve doc-b entirely
// (the premise, measured here rather than assumed); a scope to doc-b must still surface it.
func TestGRSRa_BM25ScopeSurvivesTheWideKCap(t *testing.T) {
	st, path := rsrOpen(t)
	db := rsrRawDB(t, path)

	for i := 0; i < rsrWideK; i++ {
		rsrSeedChunk(t, db, fmt.Sprintf("filler-%03d", i), "filler-doc", "rsrterm")
	}
	rsrSeedChunk(t, db, "doc-b-chunk", "doc-b",
		"rsrterm padded with twenty more unrelated filler words so bm25 length normalisation ranks it below every single word filler doc row here")

	ctx := context.Background()

	unscoped, err := st.Retrieve(ctx, knowledge.RetrieveQuery{Text: "rsrterm", TopK: rsrWideK})
	if err != nil {
		t.Fatalf("G-RSR-a: unscoped retrieve: %v", err)
	}
	if len(unscoped) != rsrWideK {
		t.Fatalf("G-RSR-a SETUP: unscoped retrieve returned %d rows, want exactly %d (the starvation premise)", len(unscoped), rsrWideK)
	}
	rsrAllDocID(t, unscoped, "filler-doc")

	scoped, err := st.Retrieve(ctx, knowledge.RetrieveQuery{Text: "rsrterm", TopK: rsrWideK, DocIDs: []string{"doc-b"}})
	if err != nil {
		t.Fatalf("G-RSR-a: scoped retrieve: %v", err)
	}
	if len(scoped) != 1 {
		t.Fatalf("G-RSR-a FAILED: scoped (doc-b) retrieve returned %d rows, want exactly 1 — doc-b's own chunk "+
			"never survives an UNSCOPED top-%d cut (measured above), so a fix that retrieves unscoped and "+
			"filters afterward returns it empty, not 1. got ids=%v", len(scoped), rsrWideK, rsrIDs(scoped))
	}
	if scoped[0].DocID != "doc-b" || scoped[0].ID != "doc-b-chunk" {
		t.Fatalf("G-RSR-a FAILED: scoped retrieve returned %+v, want doc-b-chunk/doc-b", scoped[0])
	}
}

// TestGRSRb_DenseScopeSurvivesTheWideKCap is RSR-2 (CONTRACT.md §4): the dense arm's own shape of the
// same defect — 75 filler-doc embeddings at cosine 1.0 against the query vector fill an unscoped top-75;
// doc-b's one chunk at cosine 0.6 is real but ranks 76th of 76 and is cut.
func TestGRSRb_DenseScopeSurvivesTheWideKCap(t *testing.T) {
	st, path := rsrOpen(t)
	db := rsrRawDB(t, path)
	rsrCreateEmbeddingTable(t, db)

	queryVec := []float32{1, 0, 0, 0}
	for i := 0; i < rsrWideK; i++ {
		id := fmt.Sprintf("dfiller-%03d", i)
		rsrSeedChunk(t, db, id, "filler-doc", "dense filler chunk")
		rsrSeedEmbedding(t, db, id, []float32{1, 0, 0, 0}) // cosine 1.0
	}
	rsrSeedChunk(t, db, "doc-b-chunk", "doc-b", "dense doc-b chunk")
	rsrSeedEmbedding(t, db, "doc-b-chunk", []float32{0.6, 0.8, 0, 0}) // cosine 0.6 — real, strictly weaker

	ctx := context.Background()

	unscoped, err := st.RetrieveDense(ctx, queryVec, rsrWideK)
	if err != nil {
		t.Fatalf("G-RSR-b: unscoped dense retrieve: %v", err)
	}
	if len(unscoped) != rsrWideK {
		t.Fatalf("G-RSR-b SETUP: unscoped dense retrieve returned %d rows, want exactly %d (the starvation premise)", len(unscoped), rsrWideK)
	}
	rsrAllDocID(t, unscoped, "filler-doc")

	scoped, err := st.RetrieveDenseScoped(ctx, queryVec, rsrWideK, []string{"doc-b"})
	if err != nil {
		t.Fatalf("G-RSR-b: scoped dense retrieve: %v", err)
	}
	if len(scoped) != 1 {
		t.Fatalf("G-RSR-b FAILED: scoped (doc-b) dense retrieve returned %d rows, want exactly 1 — doc-b's "+
			"chunk ranks 76th of 76 unscoped (measured above), so score-sort-then-filter returns it empty. "+
			"got ids=%v", len(scoped), rsrIDs(scoped))
	}
	if scoped[0].DocID != "doc-b" || scoped[0].ID != "doc-b-chunk" {
		t.Fatalf("G-RSR-b FAILED: scoped dense retrieve returned %+v, want doc-b-chunk/doc-b", scoped[0])
	}
}

// TestGRSRc_UnscopedIsByteIdenticalRegardlessOfForm is RSR-3 (CONTRACT.md §4): an absent, nil, or empty
// DocIDs must all retrieve identically — the new field must not change today's unscoped behaviour at all.
func TestGRSRc_UnscopedIsByteIdenticalRegardlessOfForm(t *testing.T) {
	st, path := rsrOpen(t)
	db := rsrRawDB(t, path)

	rsrSeedChunk(t, db, "c1", "doc-x", "rsrcommon alpha")
	rsrSeedChunk(t, db, "c2", "doc-y", "rsrcommon beta")
	rsrSeedChunk(t, db, "c3", "doc-x", "rsrcommon gamma")

	ctx := context.Background()
	baseline, err := st.Retrieve(ctx, knowledge.RetrieveQuery{Text: "rsrcommon", TopK: 5})
	if err != nil {
		t.Fatalf("G-RSR-c: baseline (no DocIDs field set): %v", err)
	}

	withNil, err := st.Retrieve(ctx, knowledge.RetrieveQuery{Text: "rsrcommon", TopK: 5, DocIDs: nil})
	if err != nil {
		t.Fatalf("G-RSR-c: explicit nil DocIDs: %v", err)
	}
	withEmpty, err := st.Retrieve(ctx, knowledge.RetrieveQuery{Text: "rsrcommon", TopK: 5, DocIDs: []string{}})
	if err != nil {
		t.Fatalf("G-RSR-c: explicit empty DocIDs: %v", err)
	}

	if len(baseline) != 3 {
		t.Fatalf("G-RSR-c SETUP: baseline retrieved %d rows, want 3 (all seeded chunks share the term)", len(baseline))
	}
	base := rsrIDs(baseline)
	if got := rsrIDs(withNil); fmt.Sprint(got) != fmt.Sprint(base) {
		t.Fatalf("G-RSR-c FAILED: DocIDs:nil changed the result — got %v, want %v (byte-identical to unscoped)", got, base)
	}
	if got := rsrIDs(withEmpty); fmt.Sprint(got) != fmt.Sprint(base) {
		t.Fatalf("G-RSR-c FAILED: DocIDs:[]string{} changed the result — got %v, want %v (byte-identical to unscoped)", got, base)
	}
}

// TestGRSRd_UnknownDocIDReturnsEmptyNeverWidens is RSR-4 (CONTRACT.md §4): a scope naming no real document
// must retrieve nothing — never silently fall back to the unscoped result.
func TestGRSRd_UnknownDocIDReturnsEmptyNeverWidens(t *testing.T) {
	st, path := rsrOpen(t)
	db := rsrRawDB(t, path)

	for i := 0; i < rsrWideK; i++ {
		rsrSeedChunk(t, db, fmt.Sprintf("filler-%03d", i), "filler-doc", "rsrterm")
	}

	ctx := context.Background()
	got, err := st.Retrieve(ctx, knowledge.RetrieveQuery{Text: "rsrterm", TopK: rsrWideK, DocIDs: []string{"does-not-exist"}})
	if err != nil {
		t.Fatalf("G-RSR-d: scoped-to-unknown retrieve returned an error, want nil error + zero rows: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("G-RSR-d FAILED: DocIDs:[\"does-not-exist\"] returned %d rows (%v), want 0 — a scope matching "+
			"no document must refuse by absence, never silently widen to the unscoped corpus", len(got), rsrIDs(got))
	}
}
