//go:build gate

package l22

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"superconductor/api/envelope"
	"superconductor/services/knowledge"

	_ "modernc.org/sqlite"
)

// G-L2.2h — 24REC-P1 arm (a): the append-only record must be TAMPER-EVIDENT. DDL (DROP TRIGGER+DELETE,
// DROP TABLE, row deletion, reordering) cannot be PREVENTED at the SQLite layer, but it must be
// DETECTABLE: VerifyRecord walks a per-row hash chain and reports a break. This closes the prover's
// measured hole — a wiped trail must not be indistinguishable from a cold appliance.
func appendN(t *testing.T, s *knowledge.Store, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		e, err := envelope.New("rec-"+string(rune('a'+i)), time.Now(), envelope.Answer, envelope.Measured,
			envelope.Producer{Model: "m", Tier: "T1", PromptVersion: "v1"}, []byte("body"))
		if err != nil {
			t.Fatal(err)
		}
		if aerr := s.Append(context.Background(), e); aerr != nil {
			t.Fatal(aerr)
		}
	}
}

func TestG_L22h_RecordTamperEvident(t *testing.T) {
	path := t.TempDir() + "/rec.db"
	s, err := knowledge.Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	appendN(t, s, 5)

	// Intact chain verifies.
	if verr := s.VerifyRecord(context.Background()); verr != nil {
		t.Fatalf("FAIL: intact record failed verification: %v", verr)
	}

	// TAMPER via a raw second connection (the "attacker with file write" store.go addresses):
	// delete a middle row — DML triggers refuse UPDATE/DELETE, so we simulate the DDL bypass the
	// prover measured: drop the guard trigger, delete, then the chain must still catch it.
	s.Close()
	raw, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	raw.Exec("DROP TRIGGER IF EXISTS record_no_delete")
	if _, derr := raw.Exec("DELETE FROM record WHERE seq = 3"); derr != nil {
		t.Fatalf("setup tamper: %v", derr)
	}
	raw.Close()

	// Reopen and verify: the deleted row breaks hash-chain continuity → MUST be detected.
	s2, err := knowledge.Open(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer s2.Close()
	verr := s2.VerifyRecord(context.Background())
	if verr == nil {
		t.Fatal("FAIL: a row deleted by raw DDL was NOT detected — the record is not tamper-evident (24REC-P1 open)")
	}
	t.Logf("G-L2.2h PASS: raw-DDL row deletion detected by hash-chain verification: %v", verr)
}
