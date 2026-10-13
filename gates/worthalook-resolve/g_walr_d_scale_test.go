//go:build gate

// Gate G-WALR-d — `gates/worthalook-resolve` REOPENED (CONTRACT.md §2b) against `OPEN-FINDINGS.md`
// `24WALR-P3`: `chunkDocIDs`'s join (cmd/scd/worthalook.go) is a bulk scan capped at
// `knowledge.MaxLimit` (1,000) chunks, ordered by id — a citation whose chunk id sorts past that cap is
// invisible to the map regardless of how genuinely it resolves. `24WALR-P1` (CONTRACT.md §3) named this
// as a latent, un-reproduced hole; `24WALR-P3` measures it live on the deployed appliance's real ~43.8k-
// chunk corpus. This gate reproduces it without the operator's own corpus, per `24COND-GATELIVE-1`'s rule
// that a gate must exercise live-shaped input AT LIVE SCALE, never a fixture sized to dodge the cap.
//
// Same tier as `G-WALR-c` for the identical reason: the property under test is the resolver's own SCALE
// behaviour, not grounding quality, so the deterministic scripted-model/fixture-corpus composition needs
// no real Ollama (`docs/08 §3`'s NATSEC invariant keeps this composition out of shipped builds). Reuses
// `g_walr_c_mixed_class_test.go`'s own harness helpers (same package `walr`) rather than duplicating them.
package walr

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

// gdSeedFillerChunks inserts count corpus_chunk rows directly into the store FILE (same idiom as
// gcSeedCorpusChunk, batched into one transaction for 1,000+ rows), each with id "filler-%04d" — every
// such id sorts lexically BEFORE "fixture-known-1": both strings share the prefix "fi", and at the third
// character 'l' (0x6C) < 'x' (0x78), so the ordering holds regardless of the numeric suffix. None of
// these rows carry a doc_id any assertion below checks — they exist only to push fixture-known-1 past
// retrieveCorpus's `ORDER BY c.id LIMIT 1000` boundary.
func gdSeedFillerChunks(t *testing.T, clone string, count int) {
	t.Helper()
	dbPath := filepath.Join(clone, ".run", "store.db")
	db, err := sql.Open("sqlite", "file:"+dbPath+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatalf("G-WALR-d: opening store file %s: %v", dbPath, err)
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("G-WALR-d: beginning filler-seed transaction: %v", err)
	}
	stmt, err := tx.Prepare(
		`INSERT INTO corpus_chunk (id, doc_id, text, retrieval_text, provenance) VALUES (?, ?, ?, ?, ?)`)
	if err != nil {
		t.Fatalf("G-WALR-d: preparing filler-seed statement: %v", err)
	}
	defer stmt.Close()
	for i := 0; i < count; i++ {
		id := fmt.Sprintf("filler-%04d", i)
		if _, err := stmt.Exec(id, "filler-doc", "filler text, never cited.", "filler text, never cited.",
			"fixture-corpus"); err != nil {
			tx.Rollback()
			t.Fatalf("G-WALR-d: seeding filler chunk id=%q: %v", id, err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("G-WALR-d: committing %d filler rows: %v", count, err)
	}
}

// TestGWALRd_DocIDResolvesPastTheCap is G-WALR-d (CONTRACT.md §2b).
func TestGWALRd_DocIDResolvesPastTheCap(t *testing.T) {
	clone, base, token := gcBoot(t)

	// knowledge.MaxLimit filler rows, every one of which sorts before "fixture-known-1" — pushes the
	// corpus to MaxLimit+1 real chunks with the cited chunk strictly past the cap boundary.
	const maxLimit = 1000
	gdSeedFillerChunks(t, clone, maxLimit)
	gcSeedCorpusChunk(t, clone, "fixture-known-1", "fixture-doc-1",
		"Once provisioned, the appliance operates fully air-gapped and serves only over loopback.")

	// Same question G-WALR-c uses: the scripted model's unconditional base claim set cites
	// fixture-known-1 regardless of the real corpus_chunk table's size, since the ask-time grounding
	// funnel grounds against the separate in-memory fixtureCorpus (verbs_gate.go), never the real table.
	class, claims := gcAsk(t, base, token, "Please summarize what the documentation says about the appliance.")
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
		t.Fatalf("G-WALR-d INCONCLUSIVE: no served claim is class=measured citing fixture-known-1 (terminal "+
			"class=%q) — cannot test the scale property with nothing genuinely measured in this answer.", class)
	}

	rows := gcGetWorthALook(t, base, token)
	if len(rows) != 1 {
		t.Fatalf("G-WALR-d INCONCLUSIVE: expected exactly 1 /v1/worthalook row (one record entry), got %d: %+v",
			len(rows), rows)
	}
	row := rows[0]
	if row.DocID != "fixture-doc-1" {
		t.Fatalf("G-WALR-d FAILED: /v1/worthalook's row carries doc_id=%q, want %q, even though the answer "+
			"has a genuinely measured claim citing fixture-known-1, which resolves to fixture-doc-1 in this "+
			"session's real corpus_chunk table. The corpus holds %d+1 real chunks and fixture-known-1 sorts "+
			"strictly after the %d-row cap chunkDocIDs's bulk scan enforces — resolveWorthALookDocID's join "+
			"never sees it. This is 24WALR-P3, reproduced without the operator's own 43.8k-chunk corpus.",
			row.DocID, "fixture-doc-1", maxLimit, maxLimit)
	}
}
