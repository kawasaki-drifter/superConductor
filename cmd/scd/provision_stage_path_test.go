package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// TWO INGESTS MUST NEVER NAME THE SAME FILE, and this is the whole property the 2026-08-22 record fix
// rests on. The staging path was `corpus.db`, fixed, for every ingest — so the second ingest renamed a new
// corpus over the path the store serving the first one still had open, and the two stores shared one set of
// SQLite sidecars. A rename is atomic for ONE file and a SQLite database is THREE: closing the old store
// then checkpointed and deleted a `-wal` that by then belonged to the NEW database, discarding the schema
// and the carried record written into it. The served store came up with no `record` table, unattested, and
// every verb plus /v1/transparency and /v1/worthalook refused until a repair AND a restart. Measured
// deterministically: 1 ingest answered 200, the 2nd/3rd/5th answered 503.
//
// WHAT THIS TEST DOES AND DOES NOT COVER, stated rather than implied. It pins the NAMING — the one thing a
// future edit could quietly revert by reaching for a constant filename again, which is exactly how the
// defect was written. It does NOT exercise the rename, the reopen or the record carry: those need the
// ingestion program, a resident embedder and a model, and live in the LIVE lane. A gate for the end-to-end
// property is owed.
func TestTwoIngestsNeverNameTheSameStagingCorpus(t *testing.T) {
	s := &server{provisionStagingDir: "/tmp/staging"}
	seen := make(map[string]bool)
	for i := 0; i < 256; i++ {
		p := s.newStagePath()
		if seen[p] {
			t.Fatalf("two ingests named the same staging corpus %q — the store serving the previous "+
				"corpus still has that path open, and they would share its -wal/-shm", p)
		}
		seen[p] = true
	}
}

// The name must still land INSIDE the configured staging directory: the boot sweep, the zeroize half and
// the superseded-corpus shred all reach mission plaintext by that root (knowledge.StagingHalf), so a name
// composed anywhere else would be plaintext nothing destroys.
func TestTheStagingCorpusStaysUnderTheConfiguredDirectory(t *testing.T) {
	const dir = "/tmp/staging"
	p := (&server{provisionStagingDir: dir}).newStagePath()
	if filepath.Dir(p) != dir {
		t.Errorf("staging corpus %q is not under the configured staging dir %q — nothing destroys it there", p, dir)
	}
	if !strings.HasSuffix(p, ".db") {
		t.Errorf("staging corpus %q does not end .db; ShredCorpusFile derives its -wal/-shm sidecars from this name", p)
	}
}
