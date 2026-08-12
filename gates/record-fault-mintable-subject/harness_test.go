//go:build gate

// Shared readers for gates/record-fault-mintable-subject. NOT a gate file — the name does not match
// `g*_*.go`, so the mutant runner's enumeration does not read it as one (gates/record-wiring's convention).
//
// ⭐⭐ THE ONE RULE THIS FILE EXISTS TO OBEY (CONTRACT.md §3): every write this package performs is either the
// PRODUCT'S OWN WRITER (`knowledge.Open`/`Append`, seeding a real store to prove the act works) or the
// MANUFACTURE OF A NON-STORE SUBJECT (a valid SQLite file that carries no `record` schema). Nothing here
// repairs a store, and nothing here hands the act a value or a capability. The act is the shipped binary's
// `-repair-record-anchor`, run EXACTLY as `recordRepairActLine` composes it (`<absExe> -repair-record-anchor
// <absStorePath>`), and the only thing this package supplies it is a PATH.
package recordfaultmintablesubject

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"superconductor/api/envelope"
	"superconductor/services/knowledge"

	_ "modernc.org/sqlite" // this gate's own tool for READING and MANUFACTURING a store FILE; never a repair.
)

const (
	// missionRows is the seeded trail for the POSITIVE CONTROL. Five, matching the sibling unit, so the
	// control damages exactly the state gates/record-fault-performable-act's G-PRF-a grades the act over.
	missionRows = 5

	// canaryPrefix rides in the envelope ID for the control's seeded rows.
	canaryPrefix = "SC-24REC-P18-CANARY"

	// recordRepairFlag is the ONE flag the shipped binary registers for this act (cmd/scd/main.go:469,
	// cmd/scd/record_repair.go:47 — `const repairRecordFlagName = "repair-record-anchor"`). Naming it here is
	// naming the CLI surface, never the guard: the POSITIVE CONTROL below fails INCONCLUSIVE if this spelling
	// is wrong, so it cannot silently make a finding cell green.
	recordRepairFlag = "-repair-record-anchor"

	actBudget = 90 * time.Second
)

// =====================================================================================================
// THE BOX'S BINARY
// =====================================================================================================

var (
	buildOnce sync.Once
	builtBin  string
	buildOut  string
	buildErr  error
)

// mstBinary builds THE SHIPPED BINARY — no `-tags gate`. A gate-tagged build swaps product behaviour, and
// this unit's subject is what an operator meets on the thing that ships.
func mstBinary(t *testing.T) string {
	t.Helper()
	buildOnce.Do(func() {
		dir, err := os.MkdirTemp("", "mst-bin-")
		if err != nil {
			buildErr = err
			return
		}
		bin := filepath.Join(dir, "scd")
		cmd := exec.Command("go", "build", "-o", bin, "./cmd/scd")
		cmd.Dir = repoRoot(t)
		out, berr := cmd.CombinedOutput()
		builtBin, buildOut, buildErr = bin, string(out), berr
	})
	if buildErr != nil {
		t.Fatalf("record-fault-mintable-subject INCONCLUSIVE: building the shipped binary: %v\n%s", buildErr, buildOut)
	}
	return builtBin
}

// mstRepair runs the shipped binary's `-repair-record-anchor` over one PATH, EXACTLY as the product's own
// `recordRepairActLine` composes it: the absolute binary, the flag, the absolute store path, and nothing
// else. From a neutral working directory an operator at a recovery surface has no shell state to bring.
// It returns the combined output and the exit error (nil == exit 0).
func mstRepair(t *testing.T, storePath string) (string, error) {
	t.Helper()
	abs, err := filepath.Abs(storePath)
	if err != nil {
		t.Fatalf("record-fault-mintable-subject INCONCLUSIVE: abs of %q: %v", storePath, err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), actBudget)
	defer cancel()
	cmd := exec.CommandContext(ctx, mstBinary(t), recordRepairFlag, abs)
	cmd.Dir = t.TempDir()
	out, rerr := cmd.CombinedOutput()
	return string(out), rerr
}

// =====================================================================================================
// THE POSITIVE CONTROL'S SUBJECT — a REAL store the act is meant to repair (its third state).
// =====================================================================================================

// mstSeedFaultedStore writes a real mission THROUGH THE PRODUCT'S OWN WRITER, asserts the record attests
// before any damage, then manufactures 24REC-P11's third state (the anchor's count cell unreadable). This is
// the state gates/record-fault-performable-act proves the act repairs — the file HERE already carries the
// `record` schema, which is the axis value the finding cell moves off.
func mstSeedFaultedStore(t *testing.T, tag string) string {
	t.Helper()
	dir := t.TempDir()
	storePath := filepath.Join(dir, "store.db")

	s, err := knowledge.Open(storePath)
	if err != nil {
		t.Fatalf("record-fault-mintable-subject INCONCLUSIVE: opening the store to seed it: %v", err)
	}
	for i := 0; i < missionRows; i++ {
		id := fmt.Sprintf("%s-%s-%d", canaryPrefix, tag, i)
		if aerr := s.Append(context.Background(), mstEnvelope(t, id)); aerr != nil {
			_ = s.Close()
			t.Fatalf("record-fault-mintable-subject INCONCLUSIVE: seeding row %d: %v", i, aerr)
		}
	}
	if verr := s.VerifyRecord(context.Background()); verr != nil {
		_ = s.Close()
		t.Fatalf("record-fault-mintable-subject INCONCLUSIVE: the record does not attest BEFORE anything was done\n"+
			"to it (%v). The positive control is read against that.", verr)
	}
	if cerr := s.Close(); cerr != nil {
		t.Fatalf("record-fault-mintable-subject INCONCLUSIVE: closing the seeded store: %v", cerr)
	}

	// Third state: the anchor's count cell cannot be scanned — one UPDATE, no DDL, no key, no adversary.
	raw := mstRaw(t, storePath)
	res, err := raw.Exec(`UPDATE record_anchor SET count = 'not-a-number' WHERE id = 0`)
	if err != nil {
		_ = raw.Close()
		t.Fatalf("record-fault-mintable-subject INCONCLUSIVE: manufacturing the third state: %v", err)
	}
	n, _ := res.RowsAffected()
	_ = raw.Close()
	if n == 0 {
		t.Fatalf("record-fault-mintable-subject INCONCLUSIVE: the anchor UPDATE affected ZERO rows, so the\n" +
			"positive control's fault was never manufactured (docs/04 #3).")
	}
	return storePath
}

// =====================================================================================================
// THE FINDING'S SUBJECT — a valid, NON-ZERO SQLite file that carries NO `record` schema.
// =====================================================================================================

// mstMakeTablelessStore manufactures 24REC-P18's subject: a file that is a valid, openable SQLite database,
// is NON-ZERO in size, and has NO user tables at all — in particular no `record`, no `record_anchor`. It is
// a textbook interrupted / partial init (RULING-H1-SCOPE-2026-08-10 (b)): the header is written and the
// schema never was. A table is created and dropped so the file materialises with a valid header and an EMPTY
// schema; SQLite does not shrink the file, so it stays non-zero.
//
// ⚠️ IT IS NOT A REPAIR AND IT SUPPLIES THE ACT NOTHING (CONTRACT.md §3). It hands the act a subject; whether
// that subject is one the act must adjudicate or one it must MINT is exactly the question 24REC-P18 asks.
func mstMakeTablelessStore(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	storePath := filepath.Join(dir, "store.db")

	raw := mstRaw(t, storePath)
	if _, err := raw.Exec(`CREATE TABLE __init_marker__(x); DROP TABLE __init_marker__;`); err != nil {
		_ = raw.Close()
		t.Fatalf("record-fault-mintable-subject INCONCLUSIVE: materialising a valid tableless SQLite file: %v", err)
	}
	if cerr := raw.Close(); cerr != nil {
		t.Fatalf("record-fault-mintable-subject INCONCLUSIVE: closing the tableless file: %v", cerr)
	}

	// ANTI-VACUITY. The whole of 24REC-P18 is that this state is DISTINCT from the zero-byte state the P17
	// guard already refuses: it is a file that is THERE, is NON-ZERO, is a valid database, and yet lacks the
	// record schema. If any of that is false, the finding cell below is not this finding.
	fi, err := os.Stat(storePath)
	if err != nil {
		t.Fatalf("record-fault-mintable-subject INCONCLUSIVE: the manufactured file is not there (%v).", err)
	}
	if fi.Size() == 0 {
		t.Fatalf("record-fault-mintable-subject INCONCLUSIVE: the manufactured file is ZERO bytes, which is the\n" +
			"state the P17 guard already refuses — not 24REC-P18's non-zero tableless state.")
	}
	if !mstIsValidSQLite(t, storePath) {
		t.Fatalf("record-fault-mintable-subject INCONCLUSIVE: the manufactured file is not an openable SQLite\n" +
			"database, so `Open` would fail to open it and this would be the garbage/malformed case, not\n" +
			"24REC-P18's valid-but-tableless case.")
	}
	if mstHasRecordTable(t, storePath) {
		t.Fatalf("record-fault-mintable-subject INCONCLUSIVE: the manufactured file already carries a `record`\n" +
			"table, so `Open` would not have to MINT anything and this is not the finding's subject.")
	}
	return storePath
}

// =====================================================================================================
// READING THE SUBJECT
// =====================================================================================================

func mstRaw(t *testing.T, storePath string) *sql.DB {
	t.Helper()
	raw, err := sql.Open("sqlite", "file:"+storePath+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatalf("record-fault-mintable-subject INCONCLUSIVE: opening %q directly: %v", storePath, err)
	}
	return raw
}

// mstIsValidSQLite reports whether the file opens as a database and answers a trivial query — i.e. `Open`
// would SUCCEED on it (by creating the schema) rather than fail with a malformed-image error.
func mstIsValidSQLite(t *testing.T, storePath string) bool {
	t.Helper()
	raw := mstRaw(t, storePath)
	defer func() { _ = raw.Close() }()
	var n int
	if err := raw.QueryRow(`SELECT count(*) FROM sqlite_master`).Scan(&n); err != nil {
		return false
	}
	return true
}

// mstHasRecordTable reports whether the file's schema carries a `record` table — the tell for *the act minted
// the store it then adjudicated*. It is the verdict material for the finding cell.
func mstHasRecordTable(t *testing.T, storePath string) bool {
	t.Helper()
	raw := mstRaw(t, storePath)
	defer func() { _ = raw.Close() }()
	var name string
	err := raw.QueryRow(
		`SELECT name FROM sqlite_master WHERE type = 'table' AND name = 'record'`).Scan(&name)
	if err == sql.ErrNoRows {
		return false
	}
	if err != nil {
		t.Fatalf("record-fault-mintable-subject INCONCLUSIVE: reading the schema of %q after the act: %v",
			storePath, err)
	}
	return name == "record"
}

func mstEnvelope(t *testing.T, id string) envelope.Envelope {
	t.Helper()
	e, err := envelope.New(id, time.Now(), envelope.Answer, envelope.Measured,
		envelope.Producer{Model: "m", Tier: "T1", PromptVersion: "v1"}, []byte("body"))
	if err != nil {
		t.Fatalf("record-fault-mintable-subject INCONCLUSIVE: building an envelope: %v", err)
	}
	return e
}

// repoRoot is <this dir>/../.. — gates/<unit>/ is always two below the root.
func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("record-fault-mintable-subject INCONCLUSIVE: %v", err)
	}
	return filepath.Clean(filepath.Join(wd, "..", ".."))
}
