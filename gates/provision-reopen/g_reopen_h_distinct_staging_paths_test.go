//go:build gate

// G-REOPEN-h — TWO SEQUENTIAL REOPENS AT DISTINCT STAGING PATHS PRESERVE THE SCHEMA.
//
// What this gates. The second-provision/ingest fix rests on `newStagePath()` returning a unique filename
// per ingest (`cmd/scd/provision_ingest.go`). `cmd/scd/provision_stage_path_test.go` pins that naming
// invariant, but it cannot exercise the full cycle — two renames, two reopens, WAL accounting. This gate
// exercises that cycle with `knowledge.Open` and `knowledge.ReopenUnsealed` directly, proving that two
// reopens at DISTINCT paths leave the final served store with a readable schema and a carried record.
//
// The scenario models the EXACT sequence that bricked the appliance: a new corpus file is written at a
// temp path, promoted by `os.Rename` to the "served" path, and the store is reopened onto it. Twice. The
// key variable is whether the two promotions use DISTINCT target paths (correct) or the SAME target path
// (the old bug) — a rename over the file a live store still has open orphans that store's WAL onto a
// different database, and the schema is destroyed.
//
// The mutant (`mutants/g-reopen-h-fixed-staging-path.sh`) reverts the staging filename to a constant and
// shows the schema is destroyed.

package reopen

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"superconductor/api/envelope"
	"superconductor/services/knowledge"
)

// distinctPaths returns the three SERVED paths this gate promotes its corpora to. They are DISTINCT —
// which is exactly what `(*server).newStagePath()` guarantees per ingest. The mutant rewrites these
// literals so all three name the same file, reproducing the old bug.
func distinctPaths(dir string) (string, string, string) {
	return filepath.Join(dir, "corpus-aaa.db"),
		filepath.Join(dir, "corpus-bbb.db"),
		filepath.Join(dir, "corpus-ccc.db")
}

// gReopenHAppend writes n record rows onto st, tagged so a later count is unambiguous.
func gReopenHAppend(ctx context.Context, t *testing.T, st *knowledge.Store, tag string, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		body := []byte("g-reopen-h-" + tag + "-row-" + string(rune('A'+i)))
		e, nerr := envelope.New(tag+"-"+string(rune('a'+i)), time.Now(), envelope.Answer, envelope.Measured,
			envelope.Producer{Model: "m", Tier: "T1", PromptVersion: "v1"}, body)
		if nerr != nil {
			t.Fatalf("G-REOPEN-h SETUP: build envelope %s/%d: %v", tag, i, nerr)
		}
		if aerr := st.Append(ctx, e); aerr != nil {
			t.Fatalf("G-REOPEN-h SETUP: append %s row %d: %v", tag, i, aerr)
		}
	}
}

// gReopenHFreshCorpus builds a freshly-ingested corpus file at a STAGING path and promotes it by rename to
// the SERVED path — the exact two-step the ingest handler performs.
func gReopenHFreshCorpus(t *testing.T, stagingPath, servedPath string) {
	t.Helper()
	fc, err := knowledge.Open(stagingPath)
	if err != nil {
		t.Fatalf("G-REOPEN-h SETUP: build staging corpus %s: %v", stagingPath, err)
	}
	if cerr := fc.Close(); cerr != nil {
		t.Fatalf("G-REOPEN-h SETUP: close staging corpus %s: %v", stagingPath, cerr)
	}
	if rerr := os.Rename(stagingPath, servedPath); rerr != nil {
		t.Fatalf("G-REOPEN-h SETUP: promote %s -> %s: %v", stagingPath, servedPath, rerr)
	}
}

func TestGReopenH_TwoIngestsAtDistinctPathsPreserveSchema(t *testing.T) {
	const N = 3 // rows written before the first reopen
	const M = 2 // rows written between the two reopens
	ctx := context.Background()
	dir := t.TempDir()
	served1, served2, served3 := distinctPaths(dir)

	// (1) The currently-served store, with a real record on it.
	storeOld, err := knowledge.Open(served1)
	if err != nil {
		t.Fatalf("G-REOPEN-h: open served store 1 (%s): %v", served1, err)
	}
	gReopenHAppend(ctx, t, storeOld, "old", N)

	// (2)(3) FIRST INGEST: build corpus_2 at a staging path, promote it to THIS ingest's served path.
	gReopenHFreshCorpus(t, filepath.Join(dir, "staging-2.db"), served2)

	// (4) FIRST REOPEN. ReopenUnsealed carries the record across and closes the store it replaces (P50).
	storeMid, err := knowledge.ReopenUnsealed(served2, storeOld)
	if err != nil {
		t.Fatalf("G-REOPEN-h FAILED: the FIRST unsealed reopen onto %s failed: %v", served2, err)
	}

	// (5) The mission keeps working: more record rows land on the newly-served store.
	gReopenHAppend(ctx, t, storeMid, "mid", M)

	// (6)(7) SECOND INGEST: a distinct third served path.
	gReopenHFreshCorpus(t, filepath.Join(dir, "staging-3.db"), served3)

	// (8) SECOND REOPEN — the one that bricked the appliance when the served path was reused.
	storeNew, err := knowledge.ReopenUnsealed(served3, storeMid)
	if err != nil {
		t.Fatalf("G-REOPEN-h FAILED: the SECOND unsealed reopen onto %s failed: %v — a second "+
			"provision/ingest must not destroy the served store", served3, err)
	}
	defer func() { _ = storeNew.Close() }()

	// (9) THE PROPERTY. The final served store has a READABLE SCHEMA and the WHOLE record.
	rows, qerr := storeNew.Query(ctx, knowledge.Query{Limit: knowledge.MaxLimit})
	if qerr != nil {
		t.Fatalf("G-REOPEN-h FAILED: after two sequential reopens the served store cannot be read: %v — "+
			"a `no such table: record` here means the second promotion landed on a database whose schema "+
			"was destroyed by the first store's orphaned WAL (the second-provision/ingest defect).", qerr)
	}
	if len(rows) != N+M {
		t.Fatalf("G-REOPEN-h FAILED: the served record is %d row(s) after two reopens, want %d (N=%d "+
			"written before the first reopen, M=%d between them) — the record did not survive the cycle.",
			len(rows), N+M, N, M)
	}
	t.Logf("G-REOPEN-h PASS: two sequential reopens at DISTINCT served paths (%s, %s, %s) left a readable "+
		"schema and all %d record row(s).", filepath.Base(served1), filepath.Base(served2),
		filepath.Base(served3), N+M)
}
