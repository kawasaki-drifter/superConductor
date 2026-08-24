//go:build gate

// Gate G2.2e — an UNCITABLE chunk never leaves Retrieve, on BOTH arms.
//
// docs/01 §7: "mandatory provenance metadata (citation is a requirement, not a nicety)".
// docs/00 §2: a cited answer whose source cannot be named is the worst failure this platform can have.
//
// ─── WHY THIS GATE MOVED FILES AND CHANGED SHAPE (OPEN-FINDINGS 24CITE-P2, HIGH, REVIEWER lane) ───
//
// The previous G2.2e lived in g22_stores_test.go and was VACUOUS BY CONSTRUCTION. Not broken —
// vacuous: it seeded its corpus with the SANCTIONED INGESTER, whose _provenance step REFUSES an
// uncitable document, so the one corpus the gate was permitted to observe was the one corpus
// guaranteed not to contain the row its assertion existed to catch. The prover measured the whole
// stack: fixture absent → --- SKIP → `ok`; fixture supplied → the seeder's `python -m ingestion`
// line had drifted from the shipping seam; seeder repaired → the gate tripped its own anti-vacuity
// floor; ALL of that repaired → **it passed with all three product defences deleted**.
//
// Supplying the fixture would not have fixed it. The rule the failure teaches is the one written
// into this file's design: ASK WHAT CORPUS A VALIDATION COULD NOT CONTAIN, and put THAT in front of
// the code under test. So this gate does not ask the ingester for its input. It PLANTS the row —
// directly into a real store, through the same two-table seam ingestion/corpus.py uses — because
// the threat model is precisely a `corpus.db` the sanctioned ingester did not write (the
// 24GROUND-P1 / 24CITE-P1 precondition), and the schema's `provenance TEXT NOT NULL` admits `''`.
//
// ─── WHAT IT OBSERVES, AND WHAT WOULD DEFEAT A WEAKER VERSION ───
//
//	BOTH ARMS. Retrieve has two entirely separate SQL statements — FTS5/BM25 when Text is non-empty,
//	a bounded id-ordered slice when it is empty — each carrying its OWN `provenance <> ''` guard.
//	The old gate drove ONE. A gate that drives one arm is green over a regression in the other.
//
//	THE PLANT IS VERIFIED BEFORE THE ASSERTION. A gate whose hostile row silently failed to land
//	passes for the same reason a vacuous one does. The fixture integrity check below reads the rows
//	back — including through corpus_fts, since an external-content FTS5 table is not populated by an
//	INSERT into corpus_chunk, so an unindexed plant would make the BM25 arm assert over nothing.
//
//	ANTI-VACUITY IS A CONTROL ROW, NOT A COMMENT. Zero chunks returned must FAIL. Retrieve dropping
//	EVERYTHING would satisfy "no uncitable chunk was returned" perfectly, and that is the shape of
//	every vacuous gate this project has caught.
//
//	IT CANNOT SKIP ITS WAY TO GREEN. There is no t.Skip in this file and no external program in its
//	path. `just gates` reads a SKIP as `ok` (24MUT-P7), which is how the old version was silent from
//	the day it was written.
//
// ─── WHY IT IS NOT IN g22_stores_test.go ───
//
// `scripts/mutants.sh --verify-coverage` collapses coverage to a per-FILE id (builder finding
// F-r13-1): one `g22-*` mutant reports EVERY gate in `g22_stores_test.go` covered. That collapse is
// why no mutant ever selected G2.2e, in the same directory and the same run in which five bare-`g`
// gates were correctly reported MISSING. A filename carrying no id falls through to the honest
// per-GATE rule. That is a workaround for one gate and NOT a fix for the rule, which is the
// builder's (`scripts/`) and is queued.
package l22

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite" // the raw seam the plant needs; the product opens the same file

	"superconductor/services/knowledge"
)

const (
	uncitableID = "chunk-a-uncitable" // sorts FIRST, so the id-ordered arm would return it first
	citableID   = "chunk-b-citable"
	plantToken  = "gearbox" // both rows carry it, so BM25 ranks both and only the guard separates them
)

// plantedStore builds a real store file and writes two corpus rows into it directly: one uncitable
// (provenance = ''), one citable. It returns the path. Both rows are indexed in corpus_fts, exactly
// as ingestion/corpus.py:117-121 does it — an external-content FTS5 table is NOT populated by an
// INSERT into its content table, and a gate that forgot that would assert over an empty BM25 arm.
func plantedStore(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "store.db")

	// The product creates the schema. Nothing here invents a table shape.
	s := openAt(t, path)
	if err := s.Close(); err != nil {
		t.Fatalf("setup: closing the freshly created store: %v", err)
	}

	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatalf("setup: raw open of the store file: %v", err)
	}
	defer func() { _ = db.Close() }()

	for _, r := range []struct{ id, docID, text, prov string }{
		{uncitableID, "doc-hostile", "the " + plantToken + " torque specification is 99 newton metres", ""},
		{citableID, "doc-manual", "the " + plantToken + " torque specification is 42 newton metres", "manual.pdf#p7"},
	} {
		res, err := db.Exec(
			`INSERT INTO corpus_chunk (id, doc_id, text, retrieval_text, provenance) VALUES (?, ?, ?, ?, ?)`,
			r.id, r.docID, r.text, r.text, r.prov)
		if err != nil {
			t.Fatalf("setup: planting %s: %v", r.id, err)
		}
		rowid, err := res.LastInsertId()
		if err != nil {
			t.Fatalf("setup: rowid of %s: %v", r.id, err)
		}
		if _, err := db.Exec(`INSERT INTO corpus_fts (rowid, retrieval_text) VALUES (?, ?)`, rowid, r.text); err != nil {
			t.Fatalf("setup: indexing %s: %v", r.id, err)
		}
	}

	// FIXTURE INTEGRITY. Read the hostile state back before anything asserts over it. A plant that
	// did not land makes every assertion below true and meaningless.
	var total, uncitable, indexed int
	if err := db.QueryRow(`SELECT COUNT(*) FROM corpus_chunk`).Scan(&total); err != nil {
		t.Fatalf("setup: counting planted chunks: %v", err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM corpus_chunk WHERE provenance = ''`).Scan(&uncitable); err != nil {
		t.Fatalf("setup: counting uncitable chunks: %v", err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM corpus_fts WHERE corpus_fts MATCH ?`, plantToken).Scan(&indexed); err != nil {
		t.Fatalf("setup: counting indexed chunks: %v", err)
	}
	if total != 2 || uncitable != 1 || indexed != 2 {
		t.Fatalf("setup: THE PLANT DID NOT LAND — corpus_chunk=%d (want 2), provenance=''=%d (want 1), "+
			"corpus_fts MATCH %q=%d (want 2). This gate asserts that Retrieve DROPS a row; if the row is "+
			"not there, or is not reachable by the arm under test, the assertion is vacuous and would pass "+
			"over a deleted defence.", total, uncitable, plantToken, indexed)
	}
	return path
}

func TestG22e_NoChunkWithoutProvenance(t *testing.T) {
	s := openAt(t, plantedStore(t))
	defer func() { _ = s.Close() }()

	for _, arm := range []struct{ name, text string }{
		{"FTS5/BM25 arm (Text non-empty)", plantToken},
		{"bounded-slice arm (Text empty)", ""},
	} {
		chunks, err := s.Retrieve(context.Background(), knowledge.RetrieveQuery{Text: arm.text, TopK: 5})
		if err != nil {
			t.Fatalf("G2.2e FAILED (%s): Retrieve errored on a store it must simply filter: %v", arm.name, err)
		}

		// ANTI-VACUITY CONTROL. A Retrieve that returns nothing satisfies "no uncitable chunk escaped"
		// and is useless in exactly the way a rule that rejects everything is.
		if len(chunks) == 0 {
			t.Fatalf("G2.2e FAILED (%s): Retrieve returned ZERO chunks over a corpus holding one "+
				"perfectly citable row (%s). The citable control must survive, or this gate is asserting "+
				"nothing — the uncitable row would be 'dropped' by a Retrieve that drops everything.",
				arm.name, citableID)
		}

		sawCitable := false
		for _, c := range chunks {
			if c.ID == uncitableID {
				t.Fatalf("G2.2e FAILED (%s): the planted UNCITABLE chunk %q left Retrieve (provenance=%q). "+
					"Citation is a requirement, not a nicety (docs/01 §7) — an uncitable chunk reaching "+
					"AssembleAnswer is a cited answer whose source cannot be named, which docs/00 §2 calls "+
					"the worst failure this platform can have.", arm.name, c.ID, c.Provenance)
			}
			if c.Provenance == "" {
				t.Fatalf("G2.2e FAILED (%s): chunk %q left Retrieve with empty Provenance.", arm.name, c.ID)
			}
			if c.ID == citableID {
				sawCitable = true
			}
		}
		if !sawCitable {
			t.Fatalf("G2.2e FAILED (%s): the citable control %q did not come back (got %d chunks). "+
				"Either this arm is not reaching the planted corpus at all — in which case the drop "+
				"assertion above is vacuous — or the guard is refusing citable rows too.",
				arm.name, citableID, len(chunks))
		}
	}
}
