//go:build gate

package l22

import (
	"context"
	"database/sql"
	"testing"

	"superconductor/services/knowledge"

	_ "modernc.org/sqlite"
)

// G-L2.2i — 24REC-P3 (prover pass 7 round 7, HEAD 191377d, MEASURED on box): the AUTHENTICATED record anchor
// defeats a FORGED anchor but NOT a DELETED one. 24REC-P2 + 24WIRE-P1 Part 1 (both CLOSED) claim InstallAnchorKey
// upgrades tamper-evidence "from structural to AUTHENTICATED", "defeating an attacker who rewrites both". That
// is overstated for the DELETE-both case on a KEYED store — which is the PRODUCTION sealed path
// (provision.go:163 is a real InstallAnchorKey caller). The MAC changes what a PRESENT anchor proves; it says
// nothing about an ABSENT one, because absence is adjudicated in VerifyRecord's `!present` branch
// (record_chain.go:280-287) BEFORE the MAC is ever read — and that branch never consults s.anchorKey:
//
//	if !present {                       // record_anchor recreated-empty after DROP TABLE => ErrNoRows
//	    if count > 0 { return tamper }  // only checks whether the RECORD still has rows
//	    return nil                      // 0 rows, no anchor => "genuinely cold" — even for a KEYED store
//	}
//
// So on a keyed store, DROP TABLE record + DROP TABLE record_anchor => Open/migrate recreates both empty =>
// present=false, count=0 => VerifyRecord returns nil: a store whose N authenticated rows were destroyed reads
// byte-indistinguishable from an appliance that never ran (docs/00 §3 tamper-evident audit trail, gone silently).
//
// This is the same second-channel/blind-spot shape as G-L22h itself, one turn deeper: G-L22h + g-l22h-anchor-revert
// exercise DROP TABLE record while LEAVING record_anchor intact (the surviving-anchor case the mechanism was built
// for). Neither drops the anchor table, so the `!present && count==0` short-circuit is never reached. This gate
// reaches it, on the KEYED (authenticated) store where the closure claimed protection.
//
//   - i/drop-both (the TEETH): a KEYED store with N rows, both tables dropped, reopened keyed, MUST refuse.
//     RED at HEAD (returns nil — reads cold). The property: for a KEYED store, anchor-absence is unambiguous
//     tamper, never cold.
//   - i/cold-clean (control, HEAD-GREEN): a genuinely-cold KEYED store (provisioned, zero appends) MUST verify
//     CLEAN — never-fired is a valid runtime state (docs/00 §3). Forecloses the over-broad wrong fix
//     "keyed && !present => refuse" with no genesis anchor, which would BRICK a freshly-provisioned cold box.
//     The ONLY reconciliation of this with the teeth is the genesis anchor the fix must persist at keying, so
//     a cold keyed store carries present=true(count=0) while a WIPED keyed store carries present=false.
//   - i/drop-record-only (control, HEAD-GREEN): dropping ONLY record (anchor survives) on a KEYED store MUST
//     still be detected by the surviving anchor's N-vs-0 mismatch. Keeps the G-L22h drop-record-only property
//     green, so a fix for drop-both cannot achieve it by weakening the anchor cross-check.

// keyedAnchorKey is the fixture mission key installed via InstallAnchorKey — the production sealed path
// (provision.go:163) that makes the anchor HMAC-authenticated (record_chain.go:66 s.anchorKey != nil).
var keyedAnchorKey = []byte("24rec-p3-fixture-mission-key-0001")

// keyedTamper builds a KEYED store (InstallAnchorKey BEFORE appending, so the anchor is written HMAC), appends
// `seed` rows, verifies the intact keyed record is clean, then runs raw DDL via a second connection, reopens
// KEYED (production re-installs the mission key on every open), and returns VerifyRecord's error. appendN is the
// shared helper from g_l22h_record_tamper_evident_test.go (same package, same build tag).
func keyedTamper(t *testing.T, seed int, sqls ...string) error {
	t.Helper()
	path := t.TempDir() + "/rec.db"
	s, err := knowledge.Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	s.InstallAnchorKey(keyedAnchorKey)
	appendN(t, s, seed)
	if verr := s.VerifyRecord(context.Background()); verr != nil {
		t.Fatalf("intact keyed record (seed=%d) failed verification before any tamper: %v", seed, verr)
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
	s2.InstallAnchorKey(keyedAnchorKey) // production reopens keyed — provision.go re-installs the mission key
	defer s2.Close()
	return s2.VerifyRecord(context.Background())
}

// TEETH — a KEYED store with record AND record_anchor both dropped must be detected as tamper, not read cold.
// RED at HEAD: the `!present` branch returns nil without consulting s.anchorKey (record_chain.go:280).
func TestG_L22i_KeyedDropBothDetected(t *testing.T) {
	err := keyedTamper(t, 3, "DROP TABLE record", "DROP TABLE record_anchor")
	if err == nil {
		t.Fatal("FAIL (24REC-P3): a KEYED (authenticated) store with BOTH record and record_anchor dropped " +
			"verified CLEAN — it reads as an appliance that never ran though 3 authenticated rows were destroyed. " +
			"The authenticated anchor must defeat a DELETED anchor, not only a FORGED one: while a mission key is " +
			"installed, anchor-absence is tamper, not cold. (record_chain.go:280 `!present` branch never checks " +
			"s.anchorKey; fix = a genesis anchor persisted at keying so present==false while keyed is tamper.)")
	}
	t.Logf("G-L2.2i/drop-both PASS: keyed drop-both detected: %v", err)
}

// CONTROL (HEAD-GREEN) — a genuinely-cold KEYED store (provisioned, zero rows) must verify CLEAN. never-fired
// is a valid runtime state (docs/00 §3). This forecloses the over-broad wrong fix that refuses on anchor-absence
// unconditionally when keyed — which would brick a freshly-provisioned cold appliance. Reconciled with the teeth
// ONLY by a genesis anchor a cold keyed store carries. GREEN at HEAD and must stay GREEN through the fix.
func TestG_L22i_ColdKeyedVerifiesClean(t *testing.T) {
	path := t.TempDir() + "/rec.db"
	s, err := knowledge.Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	s.InstallAnchorKey(keyedAnchorKey)
	s.Close()

	s2, err := knowledge.Open(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	s2.InstallAnchorKey(keyedAnchorKey)
	defer s2.Close()
	if verr := s2.VerifyRecord(context.Background()); verr != nil {
		t.Fatalf("FAIL: a genuinely-cold KEYED store (zero appends) must verify CLEAN (never-fired is a valid "+
			"runtime state, docs/00 §3) — got: %v. If this reds while drop-both greens, the fix refuses on "+
			"anchor-absence unconditionally instead of writing a genesis anchor the cold keyed store carries.", verr)
	}
}

// CONTROL (HEAD-GREEN) — dropping ONLY record (the anchor SURVIVES) on a KEYED store must still be detected by
// the surviving authenticated anchor (N attested vs 0 present). This is the G-L22h drop-record-only property on
// the keyed path; a fix for drop-both must not weaken it (must not "green" the teeth by nuking the anchor
// cross-check). GREEN at HEAD and must stay GREEN through the fix.
func TestG_L22i_KeyedDropRecordOnlyDetected(t *testing.T) {
	err := keyedTamper(t, 3, "DROP TABLE record")
	if err == nil {
		t.Fatal("FAIL: dropping record only (record_anchor survives) on a KEYED store verified CLEAN — the " +
			"surviving authenticated anchor attests 3 rows against the recreated-empty 0 and must catch it. A fix " +
			"for the drop-both hole must preserve this surviving-anchor detection.")
	}
	t.Logf("G-L2.2i/drop-record-only PASS: surviving keyed anchor detected the wipe: %v", err)
}
