//go:build gate

// G-REOPEN-f — BUILD-QUEUE Q2 (online store/loadout reopen), REVIEWER-authored to close OPEN-FINDINGS
// 24PROV-P3 (prover pass 16). A FAILED sealed reopen must leave the served store INTACT AND SERVING —
// the code's own claim ("Fail-closed: a reopen error leaves the served store unchanged",
// cmd/scd/provision_ingest.go) must be true, not fail-NOT-closed.
//
// SealedStore.ReopenCorpus (services/knowledge/sealed_open.go) runs in the order: read corpus →
// s.Store.Close() (TEARS DOWN the currently-served store) → os.WriteFile(workPath) → Open(workPath). A
// failure at the write/open step returns an error WITHOUT restoring the store closed a step earlier, so
// s.Store still points at a CLOSED sqlite handle: /v1/library, /v1/transparency and the ask/report
// retrieval path all error "sql: database is closed" until a restart. Reachable when os.WriteFile onto
// the RAM scratch fails (ENOSPC: a re-ingested corpus larger than the mission's scratchSizeMB) or the
// staging corpus is corrupt/unopenable — an AVAILABILITY failure on the high-security sealed config,
// contradicting the code's fail-closed claim. The unsealed path never closes the old store, so only the
// SEALED path has this hazard.
//
// The frozen Q2 gates observe only the HAPPY reopen (G-REOPEN-c: library reflects the doc; G-REOPEN-d:
// seal survives). There is a G-REOPEN-b byte-intact assertion for the loadout REFRESH but none for the
// store INGEST failure window. This gate observes the served store AFTER a forced reopen failure.
//
// Property: force a reopen to fail after the old store was live; the served store must still serve the
// prior snapshot (never a closed-handle error).
//
// RED until a failed reopen restores/retains the previously-served store: today the old store is Closed
// before the write, and on failure it is neither reopened nor swapped back.

package reopen

import (
	"context"
	"crypto/rand"
	"os"
	"path/filepath"
	"testing"
	"time"

	"superconductor/api/envelope"
	"superconductor/services/knowledge"
)

// TestGReopenF_FailedReopenLeavesStoreServing — a sealed mission is serving a real snapshot; a corpus
// reopen is forced to fail in its write/open window; the served store must still answer, serving the
// prior snapshot. A closed-handle error reds this gate (fail-NOT-closed, 24PROV-P3).
func TestGReopenF_FailedReopenLeavesStoreServing(t *testing.T) {
	ctx := context.Background()

	base := t.TempDir()
	sealedPath := filepath.Join(base, "corpus.sealed")
	dek := make([]byte, 32)
	if _, err := rand.Read(dek); err != nil {
		t.Fatal(err)
	}
	ss, err := knowledge.OpenSealed(sealedPath, dek, "g-reopen-f", 64)
	if err != nil {
		t.Skipf("G-REOPEN-f: OpenSealed unavailable (%v) — RAM scratch needs macOS hdiutil; deterministic elsewhere", err)
	}
	defer func() { _ = ss.Close() }()

	// Put a real prior snapshot into the served store so "serves the prior snapshot" is observable and the
	// post-failure read is non-vacuous.
	e, err := envelope.New("prior-snapshot", time.Now(), envelope.Answer, envelope.Measured,
		envelope.Producer{Model: "m", Tier: "T1", PromptVersion: "v1"}, []byte("prior-snapshot-24PROV-P3"))
	if err != nil {
		t.Fatal(err)
	}
	if err := ss.Append(ctx, e); err != nil {
		t.Fatalf("G-REOPEN-f: seed prior snapshot: %v", err)
	}
	if rows, qerr := ss.Query(ctx, knowledge.Query{Limit: 10}); qerr != nil || len(rows) != 1 {
		t.Fatalf("G-REOPEN-f SETUP: served store not serving the prior snapshot before reopen (rows=%d, err=%v)", len(rows), qerr)
	}

	// A corrupt staging corpus: non-empty (passes the read + emptiness checks) but NOT a valid sqlite DB,
	// so the reopen fails at the Open()/migrate() step — AFTER the current store was closed. This stands
	// in for the real trigger (ENOSPC on WriteFile / any I/O fault in the write-open window); both leave
	// the reopen erroring with the old store already torn down.
	corruptCorpus := filepath.Join(t.TempDir(), "corrupt-corpus.db")
	if err := os.WriteFile(corruptCorpus, []byte("this is NOT a sqlite database but it is non-empty\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	_, rerr := ss.ReopenCorpus(corruptCorpus)
	if rerr == nil {
		t.Fatalf("G-REOPEN-f SETUP: expected the corrupt-corpus reopen to fail, but it succeeded — cannot exercise " +
			"the failed-reopen window")
	}

	// THE PROPERTY: the reopen failed, so the served store must be UNCHANGED and still serving the prior
	// snapshot — never a closed-handle error.
	rows, qerr := ss.Query(ctx, knowledge.Query{Limit: 10})
	if qerr != nil {
		t.Fatalf("G-REOPEN-f FAILED: after a failed reopen (%v), the served store errors on read: %v. The reopen "+
			"claims 'fail-closed: the served store is left unchanged', but ReopenCorpus closes the current store "+
			"BEFORE writing the new corpus and does not restore it on failure — the served store is BROKEN, not "+
			"unchanged (24PROV-P3). /v1/library, /v1/transparency and ask/report retrieval are all down until "+
			"restart. Fix: open the new corpus on a fresh handle FIRST and only Close+swap the old once the new "+
			"opens successfully.", rerr, qerr)
	}
	if len(rows) != 1 {
		t.Fatalf("G-REOPEN-f FAILED: after a failed reopen the served store answers but no longer carries the prior "+
			"snapshot (%d rows, want 1) — the failed reopen half-swapped the served state.", len(rows))
	}
	t.Logf("G-REOPEN-f PASS: a failed reopen left the served store intact and serving the prior snapshot.")
}
