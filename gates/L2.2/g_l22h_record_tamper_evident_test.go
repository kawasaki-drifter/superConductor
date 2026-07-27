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

// G-L2.2h — 24REC-P1 arm (a) + 24REC-P2: the append-only record must be TAMPER-EVIDENT against ALL the
// DDL-bypass cases, not just the one that breaks hash-chain continuity. DDL (DROP TRIGGER+DELETE, DROP
// TABLE) cannot be PREVENTED at the SQLite layer, but every case must be DETECTABLE. The in-record hash
// chain alone catches only MIDDLE-row deletion; the out-of-record ANCHOR (24REC-P2) is what makes the two
// cases the chain cannot see — a FULL WIPE (0 rows reads as cold) and TAIL-TRUNCATION (deleting the newest
// rows keeps count==lastSeq) — detectable. This gate exercises all three, because the earlier version
// tested only middle deletion and its CLOSED claim overstated what was delivered (audit F1, 2026-07-27).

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

// tamper runs a raw-DDL mutation via a second connection (the "attacker with file write" store.go names):
// drop the delete-guard trigger, then run sql. Reopen a fresh Store and return VerifyRecord's error.
func tamper(t *testing.T, seed int, sqls ...string) error {
	t.Helper()
	path := t.TempDir() + "/rec.db"
	s, err := knowledge.Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	appendN(t, s, seed)
	if verr := s.VerifyRecord(context.Background()); verr != nil {
		t.Fatalf("intact record failed verification: %v", verr)
	}
	s.Close()

	raw, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	raw.Exec("DROP TRIGGER IF EXISTS record_no_delete")
	raw.Exec("DROP TRIGGER IF EXISTS record_no_update")
	for _, q := range sqls {
		if _, derr := raw.Exec(q); derr != nil {
			t.Fatalf("setup tamper %q: %v", q, derr)
		}
	}
	raw.Close()

	s2, err := knowledge.Open(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer s2.Close()
	return s2.VerifyRecord(context.Background())
}

// Case 1 — MIDDLE-row deletion: breaks hash-chain continuity (the case the chain alone catches).
func TestG_L22h_MiddleDeletionDetected(t *testing.T) {
	if err := tamper(t, 5, "DELETE FROM record WHERE seq = 3"); err == nil {
		t.Fatal("FAIL: a middle-row deletion was NOT detected")
	} else {
		t.Logf("G-L2.2h/mid PASS: middle deletion detected: %v", err)
	}
}

// Case 2 — TAIL-TRUNCATION: delete the NEWEST rows. count==lastSeq stays true, so the chain arithmetic
// alone MISSES this; only the anchor (which attests the original count + tail hash) catches it. This is
// the case the earlier gate did not test and the earlier close silently passed (audit F1).
func TestG_L22h_TailTruncationDetected(t *testing.T) {
	if err := tamper(t, 5, "DELETE FROM record WHERE seq > 3"); err == nil {
		t.Fatal("FAIL: TAIL-TRUNCATION (newest rows erased) was NOT detected — the exact hole audit F1 named")
	} else {
		t.Logf("G-L2.2h/tail PASS: tail-truncation detected by the anchor: %v", err)
	}
}

// Case 3 — FULL WIPE: delete every row. 0 rows reads as a cold appliance to the chain; only the anchor
// (attesting N>0 rows once existed) distinguishes a wiped trail from a genuinely cold one. This is THE
// "wiped==cold" case record_chain.go's own header names as the problem to solve.
func TestG_L22h_FullWipeDetected(t *testing.T) {
	if err := tamper(t, 5, "DELETE FROM record"); err == nil {
		t.Fatal("FAIL: a FULL WIPE verified clean — wiped==cold, the exact hole the fix claims to close")
	} else {
		t.Logf("G-L2.2h/wipe PASS: full wipe detected by the anchor: %v", err)
	}
}

// Case 4 — DROP TABLE record → reopen recreates it empty. Same wiped==cold shape via DDL, plus the anchor
// row survives (separate table), so the anchor's N>0 vs the recreated 0 rows is the tell.
func TestG_L22h_DropTableDetected(t *testing.T) {
	if err := tamper(t, 5, "DROP TABLE record"); err == nil {
		t.Fatal("FAIL: DROP TABLE record + reopen-empty verified clean — wiped==cold via DDL")
	} else {
		t.Logf("G-L2.2h/drop PASS: DROP TABLE detected by the surviving anchor: %v", err)
	}
}

// Case 5 — ANCHOR ALSO DROPPED: an attacker who knows about the anchor drops BOTH record and record_anchor.
// Without a MAC key (unsealed store today) this is the HONEST LIMIT: with the anchor gone and no external
// key, an empty store is indistinguishable from cold. The gate asserts the STRUCTURAL guarantee that holds
// today — dropping only record (not the anchor) is caught — and documents that full protection needs the
// sealed mission key (24WIRE-P1). We assert the anchor-survives case is caught (cases 2-4); the both-dropped
// case is the residual the contract must state, not a silent pass.
func TestG_L22h_AnchorDroppedIsHonestLimit(t *testing.T) {
	// Drop BOTH: with no MAC key, this returns to the cold-shaped state — genuinely undetectable without an
	// external key. This test PINS that we know it (so a future reader sees the boundary), and that the fix
	// for it is the sealed key, not more in-DB machinery.
	err := tamper(t, 5, "DELETE FROM record", "DELETE FROM record_anchor")
	if err == nil {
		t.Logf("G-L2.2h/limit: with BOTH record and anchor wiped and NO MAC key, the store reads cold — this is the documented residual (24REC-P2), closed only by the sealed mission key (24WIRE-P1). Structural detection (cases 2-4) holds; authenticated detection needs the key.")
	} else {
		// If it IS caught (e.g. a key was present), even better.
		t.Logf("G-L2.2h/limit: both-dropped was caught: %v", err)
	}
}
