//go:build gate

// G-REOPEN-e — BUILD-QUEUE Q2 (online store/loadout reopen), REVIEWER-authored to close OPEN-FINDINGS
// 24PROV-P2 (prover pass 16). A corpus reopen must NOT destroy the append-only record.
//
// docs/00 §3: the append-only record is a first-class store, sealed under the mission key BESIDE the
// corpus ("one workspace, one key, one zeroize"); the §3 tripwire is "the record is append-only — no
// deletion reaches it", and 24REC-P2's out-of-record anchor exists specifically to make a WIPE
// detectable ("0 rows reads as cold" is the case the anchor was built to defeat).
//
// The frozen Q2 gates observe the CORPUS: G-REOPEN-c reads /v1/library, G-REOPEN-d scans the at-rest
// file for CORPUS plaintext. NEITHER reads the RECORD — a different store co-resident in the same sqlite
// file. So a reopen that swaps the whole working DB to a freshly-ingested corpus (which carries only
// corpus tables) silently drops the record + its anchor, then re-arms the anchor key, and the wipe reads
// as a cold appliance — byte-indistinguishable from a box that never ran a mission, no tamper signal.
// `just tripwire` stays GREEN over this deletion path (the L2.2 tripwires test raw-conn UPDATE/DELETE,
// never a whole-DB-file replacement). This gate observes the EFFECT on the RECORD, which is where the
// defect lives and where no other gate looks.
//
// Property: after N authenticated record rows exist, an ingest reopen either PRESERVES them (N rows +
// anchor survive, VerifyRecord still attests) OR REFUSES the reopen (fail-closed). A reopen that resets
// the record to cold reds this gate.
//
// RED until the record's lifetime is decoupled from the corpus file's: today ReopenCorpus
// (services/knowledge/sealed_open.go) os.WriteFile's the corpus over the working DB, Open() recreates the
// record tables EMPTY, and re-arming the anchor key writes no anchor row — so the served record is 0 rows
// and VerifyRecord returns nil (the "genuinely cold" branch).

package reopen

import (
	"context"
	"crypto/rand"
	"path/filepath"
	"testing"
	"time"

	"superconductor/api/envelope"
	"superconductor/services/knowledge"
)

// appendRecordRows writes n authenticated record rows through the REAL append path.
func appendRecordRows(t *testing.T, ss *knowledge.SealedStore, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		body := []byte("record-row-payload-24PROV-P2-" + string(rune('A'+i)))
		e, err := envelope.New("rec-"+string(rune('a'+i)), time.Now(), envelope.Answer, envelope.Measured,
			envelope.Producer{Model: "m", Tier: "T1", PromptVersion: "v1"}, body)
		if err != nil {
			t.Fatalf("G-REOPEN-e: build envelope %d: %v", i, err)
		}
		if err := ss.Append(context.Background(), e); err != nil {
			t.Fatalf("G-REOPEN-e: append record row %d: %v", i, err)
		}
	}
}

// countRecordRows returns the number of rows the SERVED record currently attests to.
func countRecordRows(t *testing.T, ss *knowledge.SealedStore) int {
	t.Helper()
	rows, err := ss.Query(context.Background(), knowledge.Query{Limit: knowledge.MaxLimit})
	if err != nil {
		t.Fatalf("G-REOPEN-e: query record: %v", err)
	}
	return len(rows)
}

// TestGReopenE_RecordSurvivesCorpusReopen — a sealed mission accumulates a real audit record, then an
// online corpus reopen (Q2) must leave that record intact-and-attested, or refuse. A reopen that wipes it
// reds here. This is exactly the wiped==cold case 24REC-P2's anchor exists to defeat, reached through the
// product reopen route instead of a raw DDL edit.
func TestGReopenE_RecordSurvivesCorpusReopen(t *testing.T) {
	const N = 3
	ctx := context.Background()

	base := t.TempDir()
	sealedPath := filepath.Join(base, "corpus.sealed")
	dek := make([]byte, 32)
	if _, err := rand.Read(dek); err != nil {
		t.Fatal(err)
	}
	ss, err := knowledge.OpenSealed(sealedPath, dek, "g-reopen-e", 64)
	if err != nil {
		t.Skipf("G-REOPEN-e: OpenSealed unavailable (%v) — RAM scratch needs macOS hdiutil; deterministic elsewhere", err)
	}
	defer func() { _ = ss.Close() }()

	// Arm the record anchor (24REC-P2) so the record is AUTHENTICATED, then accumulate the mission's audit
	// trail through the real append path.
	anchorKey := make([]byte, 32)
	if _, err := rand.Read(anchorKey); err != nil {
		t.Fatal(err)
	}
	ss.InstallAnchorKey(anchorKey)
	appendRecordRows(t, ss, N)

	// Baseline (non-vacuous): the record has exactly N rows and VerifyRecord attests them.
	if got := countRecordRows(t, ss); got != N {
		t.Fatalf("G-REOPEN-e SETUP: expected %d record rows before reopen, got %d — append path did not land", N, got)
	}
	if verr := ss.VerifyRecord(ctx); verr != nil {
		t.Fatalf("G-REOPEN-e SETUP: record does not verify before reopen: %v", verr)
	}

	// A freshly-ingested corpus file: a VALID sqlite store carrying no record rows (exactly what the
	// provisioning-time ingestion writes — corpus tables only). knowledge.Open creates precisely this.
	freshCorpus := filepath.Join(t.TempDir(), "fresh-corpus.db")
	fc, err := knowledge.Open(freshCorpus)
	if err != nil {
		t.Fatalf("G-REOPEN-e: build fresh corpus: %v", err)
	}
	_ = fc.Close()

	// The online reopen (Q2). Two outcomes are in-contract: PRESERVE the record, or REFUSE the reopen.
	_, rerr := ss.ReopenCorpus(freshCorpus)
	if rerr != nil {
		// Fail-closed: the reopen refused rather than reopen onto a store that would drop the record. The
		// pre-reopen served store must still attest its N rows.
		if got := countRecordRows(t, ss); got != N {
			t.Fatalf("G-REOPEN-e FAILED: reopen refused (%v) but the served record is now %d rows, not %d — "+
				"a refused reopen must leave the record untouched", rerr, got, N)
		}
		t.Logf("G-REOPEN-e PASS: corpus reopen refused fail-closed; the %d-row authenticated record is intact.", N)
		return
	}

	// The reopen was taken. The pre-existing record MUST survive it, still authenticated.
	got := countRecordRows(t, ss)
	if got != N {
		t.Fatalf("G-REOPEN-e FAILED: an online corpus reopen destroyed the append-only record — %d authenticated "+
			"rows before, %d after. docs/00 §3 seals the record BESIDE the corpus; a corpus swap must not erase "+
			"'what the system has done'. The wipe reads as a cold appliance (VerifyRecord=%v), byte-indistinguishable "+
			"from a box that never ran — exactly the wiped==cold case 24REC-P2's anchor was built to defeat, reached "+
			"through the product reopen route (24PROV-P2). Fix: carry the record + anchor across the swap, or refuse "+
			"the reopen when the record is non-empty.", N, got, ss.VerifyRecord(ctx))
	}
	if verr := ss.VerifyRecord(ctx); verr != nil {
		t.Fatalf("G-REOPEN-e FAILED: the record survived the reopen structurally (%d rows) but no longer verifies: "+
			"%v — a reopen must not downgrade the mission's record from AUTHENTICATED.", got, verr)
	}
	t.Logf("G-REOPEN-e PASS: the %d-row authenticated record survived the online corpus reopen, still attested.", N)
}
