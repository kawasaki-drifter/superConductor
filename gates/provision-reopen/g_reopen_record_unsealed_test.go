//go:build gate

// G-REOPEN-g — the UNSEALED online reopen (knowledge.ReopenUnsealed) carries the append-only record too.
// Added at acceptance (see CONTRACT change-log 2026-07-28 #2). Two things exposed this hole:
//
//   1. The BUILDER's own HOLE #1 (REPORT-Q2-24PROV-P2-P3): "The unsealed record carry (ReopenUnsealed) has
//      NO in-package gate ... a mutant that drops the carryRecord call there would go unseen by any
//      deterministic gate." G-REOPEN-e/f exercise only the SEALED SealedStore.ReopenCorpus; G-REOPEN-c is a
//      livegate happy-path that reads /v1/library (the CORPUS), never the record. So the unsealed twin of
//      the exact defect prover pass 16 caught on the sealed path (24PROV-P2) had no deterministic observer.
//   2. OPEN-FINDINGS 24TRIP-P3: G-REOPEN-e needs macOS hdiutil for its sealed RAM scratch and SKIPS on a
//      non-hdiutil host, so the record-carry tripwire had no teeth off-box.
//
// This gate closes both: it is HOST-INDEPENDENT — plain knowledge.Open plaintext stores, no sealed store,
// no hdiutil — so it runs and reds on EVERY host, and it observes the EFFECT on the RECORD (the reopened
// store's rows), the seam no other gate looked at for the unsealed path. An unsealed mission has NO anchor
// key (the anchor is a sealed-mission MAC — services/knowledge/store.go:54 "nil = structural-only"), so the
// property here is the structural hash-chain record an unsealed box actually accumulates.
//
// Property: after N record rows exist on the served (unsealed) store, an online reopen onto a
// freshly-ingested corpus either PRESERVES them (carried into the new store) OR REFUSES (fail-closed, the
// old store still serves). A reopen that opens the corpus file alone — dropping "what the system has done"
// (docs/00 §3) — reds this gate.

package reopen

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"superconductor/api/envelope"
	"superconductor/services/knowledge"
)

func TestGReopenG_UnsealedReopenCarriesRecord(t *testing.T) {
	const N = 3
	ctx := context.Background()

	// The currently-served UNSEALED store with a real audit record (N structural-chain rows).
	oldPath := filepath.Join(t.TempDir(), "old-corpus.db")
	old, err := knowledge.Open(oldPath)
	if err != nil {
		t.Fatalf("G-REOPEN-g: open old store: %v", err)
	}
	for i := 0; i < N; i++ {
		body := []byte("unsealed-record-row-24PROV-P2-" + string(rune('A'+i)))
		e, nerr := envelope.New("urec-"+string(rune('a'+i)), time.Now(), envelope.Answer, envelope.Measured,
			envelope.Producer{Model: "m", Tier: "T1", PromptVersion: "v1"}, body)
		if nerr != nil {
			t.Fatalf("G-REOPEN-g: build envelope %d: %v", i, nerr)
		}
		if aerr := old.Append(ctx, e); aerr != nil {
			t.Fatalf("G-REOPEN-g: append old row %d: %v", i, aerr)
		}
	}
	// Non-vacuous baseline: the served store has exactly N record rows before the reopen.
	if rows, qerr := old.Query(ctx, knowledge.Query{Limit: knowledge.MaxLimit}); qerr != nil || len(rows) != N {
		t.Fatalf("G-REOPEN-g SETUP: old store has %d rows (err=%v), want %d — the append path did not land", len(rows), qerr, N)
	}

	// A freshly-ingested corpus file: a valid store carrying only corpus tables (empty record) — exactly
	// what the separate ingestion program writes. knowledge.Open creates precisely this.
	freshPath := filepath.Join(t.TempDir(), "fresh-corpus.db")
	fc, err := knowledge.Open(freshPath)
	if err != nil {
		t.Fatalf("G-REOPEN-g: build fresh corpus: %v", err)
	}
	_ = fc.Close()

	// The unsealed online reopen (Q2). In-contract outcomes: carry the record, or refuse fail-closed.
	newStore, rerr := knowledge.ReopenUnsealed(freshPath, old)
	if rerr != nil {
		// Fail-closed: the old served store must still attest its N rows.
		if rows, qerr := old.Query(ctx, knowledge.Query{Limit: knowledge.MaxLimit}); qerr != nil || len(rows) != N {
			t.Fatalf("G-REOPEN-g FAILED: unsealed reopen refused (%v) but the old served store is now %d rows "+
				"(err=%v), not %d — a refused reopen must leave the record untouched", rerr, len(rows), qerr, N)
		}
		t.Logf("G-REOPEN-g PASS: unsealed reopen refused fail-closed; the %d-row record is intact on the old store.", N)
		return
	}
	defer func() { _ = newStore.Close() }()

	// The reopen was taken: the pre-existing record MUST have been carried into the fresh corpus store.
	rows, qerr := newStore.Query(ctx, knowledge.Query{Limit: knowledge.MaxLimit})
	if qerr != nil {
		t.Fatalf("G-REOPEN-g: query reopened store: %v", qerr)
	}
	if len(rows) != N {
		t.Fatalf("G-REOPEN-g FAILED: an UNSEALED online reopen dropped the append-only record — %d rows before, "+
			"%d after. knowledge.ReopenUnsealed must carry the record from the served store into the freshly-"+
			"ingested corpus (24PROV-P2); the corpus file holds only corpus tables, so without the carry the "+
			"mission's record reads as a cold appliance. This is the unsealed twin of the sealed defect prover "+
			"pass 16 caught, and the blind spot the builder flagged (REPORT-Q2-24PROV-P2-P3 HOLE #1).", N, len(rows))
	}
	t.Logf("G-REOPEN-g PASS: the %d-row record survived the unsealed online reopen (host-independent).", N)
}
