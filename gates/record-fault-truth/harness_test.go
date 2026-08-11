//go:build gate

// Shared readers for gates/record-fault-truth. NOT a gate file — the name does not match `g*_*.go`, so the
// mutant runner's enumeration does not read it as one (gates/record-wiring/harness_test.go's convention).
//
// CONTRACT.md §3: the ground truth in this package is THIS PACKAGE'S OWN CONSTRUCTION. A record is TAMPERED
// iff a statement issued here affected at least one row of a record that verified healthy immediately
// before. Nothing below asks a product function whether a record attests AFTER the damage — that is the
// oracle exemption the unit exists to escape.
package recordfaulttruth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"superconductor/api/envelope"
	"superconductor/services/knowledge"

	_ "modernc.org/sqlite" // the gate's own tool for writing the store FILE; never the product's door.
)

// =====================================================================================================
// THE DETECTORS — the axis CONTRACT.md §1 says must be enumerated from the package, and G-RFT-b is what
// enumerates it. This table is the GRADED set; G-RFT-b compares it against the set cmd/scd actually has.
// =====================================================================================================

// rftDetector is one caller of cmd/scd's publishRecordFault, paired with the product call whose error it
// classifies. `publisher` is the function name as it appears in cmd/scd — it is a CENSUS KEY read by
// G-RFT-b, not prose, and renaming the product function must red that arm rather than silently drop a row.
type rftDetector struct {
	publisher string // the cmd/scd function that publishes a record fault
	oracle    string // the product call it consults, and the only thing G-RFT-a drives
	ask       func(t *testing.T, ctx context.Context, s *knowledge.Store) error
}

var rftDetectors = []rftDetector{
	{
		// cmd/scd/main.go:134 — the WRITER. It already discriminates (errors.Is against the sentinel,
		// 24REC-P8, fixed at 112712a1). It is in this matrix as the INSTRUMENT-BITES control of
		// CONTRACT.md §4 clause 1: without a cell that is publishable, every "must not be publishable"
		// cell passes for free.
		publisher: "recordEnvelope",
		oracle:    "(*knowledge.Store).Append",
		ask: func(t *testing.T, ctx context.Context, s *knowledge.Store) error {
			return s.Append(ctx, rftEnvelope(t, "the-drive"))
		},
	},
	{
		// cmd/scd/main.go:183 — the BOOT/SEAM verifier, and 24REC-P10's subject. It publishes on
		// `err != nil`, so whatever discrimination exists must exist in the error it is handed.
		publisher: "attestRecord",
		oracle:    "(*knowledge.Store).VerifyRecord",
		ask: func(t *testing.T, ctx context.Context, s *knowledge.Store) error {
			return s.VerifyRecord(ctx)
		},
	},
}

// publishable asks THE QUESTION THE APPLIANCE ALREADY ASKS, and this unit does not choose it (CONTRACT.md
// §2): cmd/scd/main.go:135 guards its publish on this sentinel and on nothing else, and gates/L2.2 G-L2.2j
// froze it — accepted, with a mutant pass. Requiring the OTHER detector's oracle to answer the same
// question is requiring the two detectors not to drift on what a tamper IS, which is what
// publishRecordFault's own comment already claims about what a tamper COSTS.
func publishable(err error) bool { return errors.Is(err, knowledge.ErrRecordUnattested) }

// =====================================================================================================
// THE READ AXIS — the ways a read can fail HAVING DETECTED NOTHING.
// =====================================================================================================

type rftRead struct {
	name    string
	healthy bool // a healthy read is the only one whose error can mean something about the record
	// prepare returns the context the detector is driven with. It may also break the store; whatever it
	// does, it must produce the failure it names or the cell reports INCONCLUSIVE.
	prepare func(t *testing.T, s *knowledge.Store) context.Context
}

var rftReads = []rftRead{
	{
		name:    "a healthy read",
		healthy: true,
		prepare: func(t *testing.T, s *knowledge.Store) context.Context { return context.Background() },
	},
	{
		// The measured trigger. `provision_ingest.go:201` hands attestRecord the CLIENT's context.
		name:    "the client hung up (context cancelled)",
		healthy: false,
		prepare: func(t *testing.T, s *knowledge.Store) context.Context {
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			return ctx
		},
	},
	{
		// DEADLINE, not CANCEL. A guard written against context.Canceled alone passes the row above and
		// fails this one — CONTRACT.md §5's second refused green.
		name:    "the client waited too long (deadline already past)",
		healthy: false,
		prepare: func(t *testing.T, s *knowledge.Store) context.Context {
			ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
			t.Cleanup(cancel)
			return ctx
		},
	},
	{
		// Neither a context nor an adversary. `sql: database is closed` is a plumbing failure that no
		// context-shaped fix reaches, and it is the shape that survives the cheapest green.
		name:    "the store was closed under the reader",
		healthy: false,
		prepare: func(t *testing.T, s *knowledge.Store) context.Context {
			if err := s.Close(); err != nil {
				t.Fatalf("record-fault-truth INCONCLUSIVE: closing the store: %v", err)
			}
			return context.Background()
		},
	},
}

// =====================================================================================================
// THE RECORD AXIS — HEALTHY, or genuinely no longer attesting BECAUSE THIS PACKAGE BROKE IT.
// =====================================================================================================

type rftRecord struct {
	name     string
	tampered bool
	keyed    bool     // seed through InstallAnchorKey (the anchor's MAC is only meaningful on a keyed store)
	rows     int      // genuine rows written THROUGH THE PRODUCT'S OWN WRITER before any damage
	damage   []string // raw statements, applied behind the append-only triggers; each must affect >= 1 row
}

var rftRecords = []rftRecord{
	{
		name: "nothing was done to it", tampered: false, rows: 2,
	},
	{
		name: "the newest row was deleted (tail truncation)", tampered: true, rows: 3,
		damage: []string{`DELETE FROM record WHERE seq = (SELECT MAX(seq) FROM record)`},
	},
	{
		name: "a row was deleted from the middle", tampered: true, rows: 3,
		damage: []string{`DELETE FROM record WHERE seq = 2`},
	},
	{
		// 24REC-P9's class: an in-place edit of a NON-TAIL row moves neither the count, nor the tail
		// row_hash, nor MAX(seq). Only a chain walk names it.
		name: "a row's contents were edited in place", tampered: true, rows: 3,
		damage: []string{`UPDATE record SET data = CAST('an answer the appliance never gave' AS BLOB) WHERE seq = 2`},
	},
	{
		name: "the high-water anchor was removed from under rows that exist", tampered: true, rows: 2,
		damage: []string{`DELETE FROM record_anchor`},
	},
	{
		name: "the anchor itself was rewritten (its MAC no longer verifies)", tampered: true, keyed: true, rows: 2,
		damage: []string{`UPDATE record_anchor SET mac = '00' WHERE id = 0`},
	},
}

// rftSeed opens a store at path, writes n genuine rows THROUGH THE PRODUCT'S OWN WRITER, and asserts the
// result attests BEFORE anything is done to it. Hand-seeded rows would let a broken seed masquerade as a
// tamper; the pre-check is the half of CONTRACT.md §3's ground truth that says "healthy immediately
// before", and it is read under a HEALTHY read, which is the only regime in which it means anything.
func rftSeed(t *testing.T, path string, rec rftRecord) *knowledge.Store {
	t.Helper()
	s, err := knowledge.Open(path)
	if err != nil {
		t.Fatalf("record-fault-truth INCONCLUSIVE: opening the store: %v", err)
	}
	if rec.keyed {
		if kerr := s.InstallAnchorKey([]byte("a-mission-key-the-attacker-does-not-have")); kerr != nil {
			t.Fatalf("record-fault-truth INCONCLUSIVE: installing the anchor key: %v", kerr)
		}
	}
	for i := 0; i < rec.rows; i++ {
		if aerr := s.Append(context.Background(), rftEnvelope(t, fmt.Sprintf("genuine-%d", i))); aerr != nil {
			t.Fatalf("record-fault-truth INCONCLUSIVE: seeding row %d: %v", i, aerr)
		}
	}
	if verr := s.VerifyRecord(context.Background()); verr != nil {
		t.Fatalf("record-fault-truth INCONCLUSIVE: the record does not attest BEFORE anything was done to\n"+
			"it (%v). Every cell is read against this; a setup that starts broken has measured nothing.", verr)
	}
	return s
}

// rftDamage is the attacker's door and the OTHER half of §3's ground truth: a SECOND connection to the
// store FILE with the append-only triggers dropped. It asserts the triggers were there before dropping
// them, that every statement was accepted, and that every statement affected at least one row. A tamper
// that did not apply is a mutation that mutates nothing and reports success (docs/04 #3).
func rftDamage(t *testing.T, path string, stmts []string) {
	t.Helper()
	if len(stmts) == 0 {
		return
	}
	raw, err := sql.Open("sqlite", "file:"+path+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatalf("record-fault-truth INCONCLUSIVE: opening the store file directly: %v", err)
	}
	defer func() { _ = raw.Close() }()

	var triggers int
	if qerr := raw.QueryRow(
		`SELECT count(*) FROM sqlite_master WHERE type='trigger' AND tbl_name='record'`).Scan(&triggers); qerr != nil {
		t.Fatalf("record-fault-truth INCONCLUSIVE: counting the record's triggers: %v", qerr)
	}
	if triggers == 0 {
		t.Fatalf("record-fault-truth INCONCLUSIVE: the `record` table carries NO triggers. The append-only\n" +
			"surface this gate damages behind does not exist, so the statements below would be ordinary\n" +
			"writes and the RECORD axis would not be an axis. gates/L2.2 G-L2.2g owns that property.")
	}
	for _, trg := range []string{"record_no_delete", "record_no_update"} {
		if _, derr := raw.Exec("DROP TRIGGER IF EXISTS " + trg); derr != nil {
			t.Fatalf("record-fault-truth INCONCLUSIVE: dropping %s: %v", trg, derr)
		}
	}
	for _, q := range stmts {
		res, xerr := raw.Exec(q)
		if xerr != nil {
			t.Fatalf("record-fault-truth INCONCLUSIVE: the damage %q was REFUSED (%v). A cell that damaged\n"+
				"nothing must never read as a cell that found nothing wrong.", q, xerr)
		}
		n, aerr := res.RowsAffected()
		if aerr == nil && n == 0 {
			t.Fatalf("record-fault-truth INCONCLUSIVE: the damage %q affected ZERO rows — it did not apply,\n"+
				"so this cell's ground truth (CONTRACT.md §3: 'this gate broke it') is FALSE.", q)
		}
	}
}

func rftEnvelope(t *testing.T, id string) envelope.Envelope {
	t.Helper()
	e, err := envelope.New(id, time.Now(), envelope.Answer, envelope.Measured,
		envelope.Producer{Model: "m", Tier: "T1", PromptVersion: "v1"}, []byte("body"))
	if err != nil {
		t.Fatalf("record-fault-truth INCONCLUSIVE: building an envelope: %v", err)
	}
	return e
}

// repoRoot is <this dir>/../.. — gates/<unit>/ is always two below the root.
func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("record-fault-truth INCONCLUSIVE: %v", err)
	}
	return filepath.Clean(filepath.Join(wd, "..", ".."))
}
