//go:build gate

// Gate L2.2 — G2.2g: the record refuses raw DML, by EFFECT not by source text.
//
// WHY THIS EXISTS (reviewer-lane OPEN finding 24REC-P1, prover-appended cf713b8):
// G2.2a is a regex over `services/knowledge` source — it forbids a Go `Update`/`Delete`
// method existing. That is a PROXY. The actual append-only enforcement is two SQLite triggers
// (`record_no_update` / `record_no_delete`, store.go:100-105) that RAISE(ABORT). Nothing
// observed their EFFECT: a builder who dropped those triggers from the schema — "cleaning up",
// or moving enforcement to the app layer — leaves G2.2a green (no Go method was added) while
// the audit trail becomes editable by any raw connection to the file. store.go:99 asserts
// "even raw SQL against the file is refused"; this gate is the mechanical check of that claim.
//
// SCOPE — deliberately the intersection of 24REC-P1's operator fork, NOT either arm.
// The finding offers the operator (a) tamper-EVIDENCE (seq-continuity + chained hash making a
// DROP DETECTABLE) or (b) correct the claim (append-only holds vs the Store API + DML; at-rest
// integrity is the L2.3 seal's job). This gate observes ONLY the DML-refusal property that
// BOTH arms agree holds — it adds no seq-continuity mechanism (that would be arm (a), and would
// foreclose (b)), and it asserts nothing about DROP-detectability (the operator/at-rest half).
// It is safe to freeze before Dave adjudicates because it is true under either decision.
package l22

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

func TestG22g_RecordRefusesRawDML(t *testing.T) {
	path := filepath.Join(t.TempDir(), "store.db")
	s := openAt(t, path)
	if err := s.Append(context.Background(), valid(t)); err != nil {
		t.Fatalf("setup: Append: %v", err)
	}

	// The "attacker with file write" the finding models: a second, raw connection to the same
	// file, holding no reference to the Store's own handle.
	raw, err := sql.Open("sqlite", "file:"+path+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatalf("setup: open raw conn: %v", err)
	}
	defer raw.Close()

	// ANTI-VACUOUS HALF: the raw connection genuinely reaches the record and can READ it. Without
	// this, a gate that passed merely because the second connection was broken (wrong path, locked
	// file, empty table) would look like enforcement. A DELETE/UPDATE against ZERO rows would also
	// not fire a per-row BEFORE trigger — so we prove a row is present and visible first.
	var n int
	if err := raw.QueryRow(`SELECT COUNT(*) FROM record`).Scan(&n); err != nil {
		t.Fatalf("anti-vacuous: raw SELECT on record failed — the connection cannot even read the "+
			"trail, so a refusal below would prove nothing: %v", err)
	}
	if n != 1 {
		t.Fatalf("anti-vacuous: expected exactly the 1 appended row visible to the raw connection, "+
			"got %d — the DML below would target no row and no per-row trigger would fire", n)
	}

	// THE EFFECT: raw UPDATE and raw DELETE against the present row are REFUSED by the triggers.
	if _, err := raw.Exec(`UPDATE record SET class = 'forged'`); err == nil {
		t.Fatal("G2.2g FAILED — a raw UPDATE against the record SUCCEEDED. The append-only guarantee " +
			"is enforced by the record_no_update trigger (store.go), and it is gone. store.go:99 " +
			"claims 'even raw SQL against the file is refused'; it is not. An audit trail you can " +
			"edit is a diary (docs/02 L2.2).")
	}
	if _, err := raw.Exec(`DELETE FROM record`); err == nil {
		t.Fatal("G2.2g FAILED — a raw DELETE against the record SUCCEEDED. The record_no_delete " +
			"trigger is gone; the audit trail is editable by any connection to the file (docs/02 L2.2).")
	}

	// The row must be untouched: the refusals were aborts, not partial edits.
	var class string
	if err := raw.QueryRow(`SELECT class FROM record LIMIT 1`).Scan(&class); err != nil {
		t.Fatalf("post-check: %v", err)
	}
	if class == "forged" {
		t.Fatal("G2.2g FAILED — the UPDATE was refused by error but the row shows 'forged': the abort " +
			"did not roll back. The append-only trail was mutated.")
	}
}
