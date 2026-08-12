//go:build gate

// Shared readers for gates/record-fault-partial-schema. NOT a gate file — the name does not match `g*_*.go`,
// so the mutant runner's enumeration does not read it as one (gates/record-fault-mintable-subject's
// convention).
//
// ⭐⭐ THE ONE RULE THIS FILE EXISTS TO OBEY (CONTRACT.md §3): every write this package performs is either the
// PRODUCT'S OWN WRITER (`knowledge.Open`/`Append`, seeding a real store to prove the act works) or the
// MANUFACTURE OF A PARTIAL-SCHEMA SUBJECT (a valid SQLite file that carries the `record` table and NONE of the
// rest of the store — no `record_anchor`, no triggers, no corpus tables). Nothing here repairs a store, and
// nothing here hands the act a value or a capability. The act is the shipped binary's `-repair-record-anchor`,
// run EXACTLY as `recordRepairActLine` composes it (`<absExe> -repair-record-anchor <absStorePath>`), and the
// only thing this package supplies it is a PATH.
//
// ⚠️ THE FIXTURE DOES NOT HARDCODE THE PRODUCT SCHEMA. It seeds a real store through `knowledge.Open`, reads
// back the EXACT `record` DDL the product's own `migrate` emitted, and replays only that DDL into a fresh
// file. This reproduces precisely the interrupted-first-provision state the finding names — `record` is the
// first object `migrate` creates (24REC-P19), so a provision cut off after that one CREATE lands here — and it
// cannot rot when the schema of the OTHER tables changes, because it never names them.
package recordfaultpartialschema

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
	// missionRows is the seeded trail for the POSITIVE CONTROL. Five, matching the sibling units, so the
	// control damages exactly the state gates/record-fault-performable-act's G-PRF-a grades the act over.
	missionRows = 5

	// canaryPrefix rides in the envelope ID for the control's seeded rows.
	canaryPrefix = "SC-24REC-P19-CANARY"

	// recordRepairFlag is the ONE flag the shipped binary registers for this act (cmd/scd/main.go,
	// cmd/scd/record_repair.go — `const repairRecordFlagName = "repair-record-anchor"`). Naming it here is
	// naming the CLI surface, never the guard: the POSITIVE CONTROL below fails INCONCLUSIVE if this spelling
	// is wrong, so it cannot silently make the finding cell green.
	recordRepairFlag = "-repair-record-anchor"

	// recordTable and anchorTable are read back from the file, never written by a hardcoded DDL. `record` is
	// the object the partial-schema subject KEEPS; `record_anchor` is the first object the subject LACKS and
	// the tell for *the act minted the store it then adjudicated* (it is created by `migrate` AFTER `record`).
	recordTable = "record"
	anchorTable = "record_anchor"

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

// pscBinary builds THE SHIPPED BINARY — no `-tags gate`. A gate-tagged build swaps product behaviour, and this
// unit's subject is what an operator meets on the thing that ships.
func pscBinary(t *testing.T) string {
	t.Helper()
	buildOnce.Do(func() {
		dir, err := os.MkdirTemp("", "psc-bin-")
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
		t.Fatalf("record-fault-partial-schema INCONCLUSIVE: building the shipped binary: %v\n%s", buildErr, buildOut)
	}
	return builtBin
}

// pscRepair runs the shipped binary's `-repair-record-anchor` over one PATH, EXACTLY as the product's own
// `recordRepairActLine` composes it: the absolute binary, the flag, the absolute store path, and nothing else.
// From a neutral working directory an operator at a recovery surface has no shell state to bring. It returns
// the combined output and the exit error (nil == exit 0).
func pscRepair(t *testing.T, storePath string) (string, error) {
	t.Helper()
	abs, err := filepath.Abs(storePath)
	if err != nil {
		t.Fatalf("record-fault-partial-schema INCONCLUSIVE: abs of %q: %v", storePath, err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), actBudget)
	defer cancel()
	cmd := exec.CommandContext(ctx, pscBinary(t), recordRepairFlag, abs)
	cmd.Dir = t.TempDir()
	out, rerr := cmd.CombinedOutput()
	return string(out), rerr
}

// =====================================================================================================
// THE POSITIVE CONTROL'S SUBJECT — a REAL store the act is meant to repair (its third state).
// =====================================================================================================

// pscSeedFaultedStore writes a real mission THROUGH THE PRODUCT'S OWN WRITER, asserts the record attests before
// any damage, then manufactures 24REC-P11's third state (the anchor's count cell unreadable). This is the
// state gates/record-fault-performable-act proves the act repairs — the file HERE carries the FULL schema
// (`record` AND `record_anchor` AND the rest), which is exactly what the finding cell's subject lacks.
func pscSeedFaultedStore(t *testing.T, tag string) string {
	t.Helper()
	dir := t.TempDir()
	storePath := filepath.Join(dir, "store.db")

	s, err := knowledge.Open(storePath)
	if err != nil {
		t.Fatalf("record-fault-partial-schema INCONCLUSIVE: opening the store to seed it: %v", err)
	}
	for i := 0; i < missionRows; i++ {
		id := fmt.Sprintf("%s-%s-%d", canaryPrefix, tag, i)
		if aerr := s.Append(context.Background(), pscEnvelope(t, id)); aerr != nil {
			_ = s.Close()
			t.Fatalf("record-fault-partial-schema INCONCLUSIVE: seeding row %d: %v", i, aerr)
		}
	}
	if verr := s.VerifyRecord(context.Background()); verr != nil {
		_ = s.Close()
		t.Fatalf("record-fault-partial-schema INCONCLUSIVE: the record does not attest BEFORE anything was done\n"+
			"to it (%v). The positive control is read against that.", verr)
	}
	if cerr := s.Close(); cerr != nil {
		t.Fatalf("record-fault-partial-schema INCONCLUSIVE: closing the seeded store: %v", cerr)
	}

	// Third state: the anchor's count cell cannot be scanned — one UPDATE, no DDL, no key, no adversary.
	raw := pscRaw(t, storePath)
	res, err := raw.Exec(`UPDATE record_anchor SET count = 'not-a-number' WHERE id = 0`)
	if err != nil {
		_ = raw.Close()
		t.Fatalf("record-fault-partial-schema INCONCLUSIVE: manufacturing the third state: %v", err)
	}
	n, _ := res.RowsAffected()
	_ = raw.Close()
	if n == 0 {
		t.Fatalf("record-fault-partial-schema INCONCLUSIVE: the anchor UPDATE affected ZERO rows, so the\n" +
			"positive control's fault was never manufactured (docs/04 #3).")
	}
	return storePath
}

// =====================================================================================================
// THE FINDING'S SUBJECT — a valid, NON-ZERO SQLite file that carries `record` and NONE OF THE REST.
// =====================================================================================================

// pscMakePartialSchemaStore manufactures 24REC-P19's subject: a file that is a valid, openable SQLite database,
// is NON-ZERO in size, CARRIES the `record` table (so the P18 guard, which checks only that a table named
// `record` exists, waves it through), and carries NONE of the rest of the store schema — no `record_anchor`,
// no append-only triggers, no corpus tables. It is a textbook interrupted / partial init one CREATE past the
// P18 fixture (RULING-H1-SCOPE-2026-08-10 (b)): `record` is the FIRST object `migrate` emits, so a provision
// cut off after that single CREATE lands here.
//
// The fixture never hardcodes the schema. It seeds a real store through the product's own writer, reads back
// the EXACT `record` DDL `migrate` produced, and replays ONLY that DDL into a fresh file. So it carries the
// real, empty `record` table and nothing else — and it cannot rot when the other tables' schemas change.
//
// ⚠️ IT IS NOT A REPAIR AND IT SUPPLIES THE ACT NOTHING (CONTRACT.md §3). It hands the act a subject; whether
// that subject is one the act must adjudicate or one it must MINT is exactly the question 24REC-P19 asks.
func pscMakePartialSchemaStore(t *testing.T) string {
	t.Helper()

	// (1) Get the EXACT `record` DDL the product's own migrate emits, by opening a throwaway real store.
	recordDDL := pscExtractRecordDDL(t)

	// (2) Replay ONLY that DDL into a fresh file. The result has the real, empty `record` table and nothing
	//     else — no `record_anchor`, no triggers, no corpus tables.
	dir := t.TempDir()
	storePath := filepath.Join(dir, "store.db")
	raw := pscRaw(t, storePath)
	if _, err := raw.Exec(recordDDL); err != nil {
		_ = raw.Close()
		t.Fatalf("record-fault-partial-schema INCONCLUSIVE: replaying the product's own `record` DDL into a\n"+
			"fresh file: %v\n  ddl: %s", err, recordDDL)
	}
	if cerr := raw.Close(); cerr != nil {
		t.Fatalf("record-fault-partial-schema INCONCLUSIVE: closing the partial-schema file: %v", cerr)
	}

	// (3) ANTI-VACUITY. The whole of 24REC-P19 is that this state is DISTINCT from both the zero-byte state the
	//     P17 guard refuses AND the fully-tableless state the P18 guard refuses: it is a file that is THERE, is
	//     NON-ZERO, is a valid database, DOES carry `record`, and yet lacks the REST of the store. If any of
	//     that is false, the finding cell below is not this finding.
	fi, err := os.Stat(storePath)
	if err != nil {
		t.Fatalf("record-fault-partial-schema INCONCLUSIVE: the manufactured file is not there (%v).", err)
	}
	if fi.Size() == 0 {
		t.Fatalf("record-fault-partial-schema INCONCLUSIVE: the manufactured file is ZERO bytes, which is a\n" +
			"state the P17 guard already refuses — not 24REC-P19's non-zero partial-schema state.")
	}
	if !pscIsValidSQLite(t, storePath) {
		t.Fatalf("record-fault-partial-schema INCONCLUSIVE: the manufactured file is not an openable SQLite\n" +
			"database, so this would be the garbage/malformed case, not 24REC-P19's valid partial-schema case.")
	}
	if !pscHasTable(t, storePath, recordTable) {
		t.Fatalf("record-fault-partial-schema INCONCLUSIVE: the manufactured file does NOT carry a `%s` table,\n"+
			"so it is the P18 fully-tableless subject, not 24REC-P19's `record`-present-rest-absent subject.",
			recordTable)
	}
	if pscHasTable(t, storePath, anchorTable) {
		t.Fatalf("record-fault-partial-schema INCONCLUSIVE: the manufactured file ALREADY carries `%s`, so\n"+
			"`Open` would not have to MINT the rest of the store and this is not the finding's subject.",
			anchorTable)
	}
	return storePath
}

// pscExtractRecordDDL opens a throwaway real store through the product's own writer and reads back the exact
// `CREATE TABLE record …` statement `migrate` emitted. Reading the runtime schema of a file is black-box —
// this package's readers already do it — and teaches nothing about the guard.
func pscExtractRecordDDL(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	seedPath := filepath.Join(dir, "seed.db")
	s, err := knowledge.Open(seedPath)
	if err != nil {
		t.Fatalf("record-fault-partial-schema INCONCLUSIVE: opening a throwaway store to read its `record` DDL: %v", err)
	}
	if cerr := s.Close(); cerr != nil {
		t.Fatalf("record-fault-partial-schema INCONCLUSIVE: closing the throwaway store: %v", cerr)
	}
	raw := pscRaw(t, seedPath)
	defer func() { _ = raw.Close() }()
	var ddl sql.NullString
	err = raw.QueryRow(
		`SELECT sql FROM sqlite_master WHERE type = 'table' AND name = ?`, recordTable).Scan(&ddl)
	if err != nil {
		t.Fatalf("record-fault-partial-schema INCONCLUSIVE: the product's own `Open` did not create a `%s`\n"+
			"table to read a DDL from (%v). The fixture cannot be built and the finding cannot be measured.",
			recordTable, err)
	}
	if !ddl.Valid || ddl.String == "" {
		t.Fatalf("record-fault-partial-schema INCONCLUSIVE: the `%s` table's DDL is empty in sqlite_master.", recordTable)
	}
	return ddl.String
}

// =====================================================================================================
// READING THE SUBJECT
// =====================================================================================================

func pscRaw(t *testing.T, storePath string) *sql.DB {
	t.Helper()
	raw, err := sql.Open("sqlite", "file:"+storePath+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatalf("record-fault-partial-schema INCONCLUSIVE: opening %q directly: %v", storePath, err)
	}
	return raw
}

// pscIsValidSQLite reports whether the file opens as a database and answers a trivial query — i.e. `Open` would
// SUCCEED on it (by creating the missing schema) rather than fail with a malformed-image error.
func pscIsValidSQLite(t *testing.T, storePath string) bool {
	t.Helper()
	raw := pscRaw(t, storePath)
	defer func() { _ = raw.Close() }()
	var n int
	if err := raw.QueryRow(`SELECT count(*) FROM sqlite_master`).Scan(&n); err != nil {
		return false
	}
	return true
}

// pscHasTable reports whether the file's schema carries a table of the given name. `record` present is the
// subject's precondition; `record_anchor` present AFTER the act is the tell for *the act minted the store it
// then adjudicated* — it is the verdict material for the finding cell.
func pscHasTable(t *testing.T, storePath, table string) bool {
	t.Helper()
	raw := pscRaw(t, storePath)
	defer func() { _ = raw.Close() }()
	var name string
	err := raw.QueryRow(
		`SELECT name FROM sqlite_master WHERE type = 'table' AND name = ?`, table).Scan(&name)
	if err == sql.ErrNoRows {
		return false
	}
	if err != nil {
		t.Fatalf("record-fault-partial-schema INCONCLUSIVE: reading the schema of %q for table %q: %v",
			storePath, table, err)
	}
	return name == table
}

func pscEnvelope(t *testing.T, id string) envelope.Envelope {
	t.Helper()
	e, err := envelope.New(id, time.Now(), envelope.Answer, envelope.Measured,
		envelope.Producer{Model: "m", Tier: "T1", PromptVersion: "v1"}, []byte("body"))
	if err != nil {
		t.Fatalf("record-fault-partial-schema INCONCLUSIVE: building an envelope: %v", err)
	}
	return e
}

// repoRoot is <this dir>/../.. — gates/<unit>/ is always two below the root.
func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("record-fault-partial-schema INCONCLUSIVE: %v", err)
	}
	return filepath.Clean(filepath.Join(wd, "..", ".."))
}
