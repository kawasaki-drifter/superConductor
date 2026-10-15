//go:build gate

// gates/corpus-chunk-parity — the writer's and the reader's `corpus_chunk`/`corpus_parent`/
// `corpus_chunk_source` declarations must agree, observed by actually running both, never by diffing
// source text. OPEN-FINDINGS 24CORPUS-P1 (MED): "the two `CREATE TABLE corpus_chunk` declarations...
// NOTHING ENFORCES THIS." `24EXP-P1` (HIGH) measured the live instance: `ingestion/corpus.py`'s
// `_CORPUS_SCHEMA` was not updated when `services/knowledge/store.go` grew a `classification` column
// (L2.7), so every document the real Python writer ingests is missing it silently — not refused, not
// `Unmarked`, just absent, and `CREATE TABLE IF NOT EXISTS` means no later Go-side migration will ever
// add it to a store this writer created. Both source files carry a comment asserting the two schemas
// "must agree exactly" / "MUST STAY BYTE-IDENTICAL" — nothing mechanical had ever checked that claim.
//
// This gate runs the REAL `ingestion.corpus.write()` (python3, the actual production writer, not a
// parsed copy of its source text) against a throwaway file and reads its `PRAGMA table_info` back;
// separately opens a REAL fresh `knowledge.Store` (the actual production migrate()) and reads the same
// pragma. Comparing the two EFFECTS, not the two source strings, is what makes this immune to a
// cosmetic spelling difference that still produces the same structure (and, going the other way,
// catches a difference that LOOKS the same in a diff of the two literals but a copy/paste slip or a
// macro expansion changed the real thing created).
//
// `corpus_embedding` is deliberately EXCLUDED: ingestion/corpus.py creates it but services/knowledge
// never declares it (dense.go reads it if present, tolerates its absence — "an absent dense arm, not a
// failed one") — asymmetric BY DESIGN, not a shared declaration, so it is not this gate's subject.
package corpuschunkparity

import (
	"database/sql"
	"fmt"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"superconductor/services/knowledge"
)

// sharedTables are the tables BOTH the real ingestion writer and the real serving store declare and
// that the citing path depends on; column drift between them is this gate's whole subject.
var sharedTables = []string{"corpus_parent", "corpus_chunk", "corpus_chunk_source"}

type column struct {
	name, typ, dflt string
	notNull, pk     int
}

func (c column) String() string {
	return fmt.Sprintf("%s %s notnull=%d default=%q pk=%d", c.name, c.typ, c.notNull, c.dflt, c.pk)
}

func columnsEqual(a, b []column) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// pythonSchema runs the REAL ingestion.corpus.write() against a throwaway db and reads back every
// sharedTables column via sqlite's own PRAGMA, through the SAME python sqlite3 module the writer uses
// -- never a parse of _CORPUS_SCHEMA's source text, which would prove only that the string looks right.
func pythonSchema(t *testing.T) map[string][]column {
	t.Helper()
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatalf("G-CCP: could not resolve repo root: %v", err)
	}
	dbPath := filepath.Join(t.TempDir(), "gccp-py.db")
	py := `
import sqlite3
from ingestion import corpus

parents = [corpus.ParentRow(id="p1", text="hello world", loc_start=0, loc_end=11)]
rows = [corpus.ChunkRow(
    id="c1", doc_id="d1", text="hello world", retrieval_text="hello world",
    provenance="d1", injection_tag="", dim=1, embedding=b"\x00",
    loc_start=0, loc_end=11, loc_page=0, parent_id="p1",
    ingest_id="i1", ingest_time="2026-01-01T00:00:00Z",
)]
corpus.write(` + strconv.Quote(dbPath) + `, rows, parents)

conn = sqlite3.connect(` + strconv.Quote(dbPath) + `)
for table in ` + pyTableList() + `:
    print("TABLE", table)
    for cid, name, ctype, notnull, dflt, pk in conn.execute(f"PRAGMA table_info({table})"):
        print(name, ctype, notnull, dflt if dflt is not None else "<NULL>", pk, sep="|")
`
	cmd := exec.Command("python3", "-c", py)
	cmd.Dir = root // so `from ingestion import corpus` resolves
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("G-CCP: the real ingestion.corpus.write() failed: %v\n%s", err, out)
	}
	return parseSchemaOutput(t, string(out))
}

func pyTableList() string {
	quoted := make([]string, len(sharedTables))
	for i, tb := range sharedTables {
		quoted[i] = strconv.Quote(tb)
	}
	return "[" + strings.Join(quoted, ", ") + "]"
}

func parseSchemaOutput(t *testing.T, out string) map[string][]column {
	t.Helper()
	result := make(map[string][]column)
	var current string
	for _, line := range strings.Split(strings.TrimRight(out, "\n"), "\n") {
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "TABLE ") {
			current = strings.TrimPrefix(line, "TABLE ")
			result[current] = nil
			continue
		}
		fields := strings.Split(line, "|")
		if len(fields) != 5 {
			t.Fatalf("G-CCP: unparseable schema line %q (want name|type|notnull|default|pk)", line)
		}
		notnull, err := strconv.Atoi(fields[2])
		if err != nil {
			t.Fatalf("G-CCP: unparseable notnull in %q: %v", line, err)
		}
		pk, err := strconv.Atoi(fields[4])
		if err != nil {
			t.Fatalf("G-CCP: unparseable pk in %q: %v", line, err)
		}
		result[current] = append(result[current], column{
			name: fields[0], typ: fields[1], notNull: notnull, dflt: fields[3], pk: pk,
		})
	}
	return result
}

// goSchema opens a REAL fresh knowledge.Store (the actual production migrate()) and reads back every
// sharedTables column via the identical PRAGMA, through a second connection opened with the same
// "sqlite" driver knowledge.go registers (imported above) -- the real serving structure, not a parse of
// store.go's embedded DDL string.
func goSchema(t *testing.T) map[string][]column {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "gccp-go.db")
	st, err := knowledge.Open(dbPath)
	if err != nil {
		t.Fatalf("G-CCP: knowledge.Open failed: %v", err)
	}
	if err := st.Close(); err != nil {
		t.Fatalf("G-CCP: closing the store failed: %v", err)
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("G-CCP: sql.Open failed: %v", err)
	}
	defer db.Close()
	result := make(map[string][]column)
	for _, table := range sharedTables {
		rows, err := db.Query("PRAGMA table_info(" + table + ")")
		if err != nil {
			t.Fatalf("G-CCP: pragma table_info(%s) failed: %v", table, err)
		}
		var cols []column
		for rows.Next() {
			var cid int
			var name, typ string
			var notnull, pk int
			var dflt sql.NullString
			if err := rows.Scan(&cid, &name, &typ, &notnull, &dflt, &pk); err != nil {
				rows.Close()
				t.Fatalf("G-CCP: scanning pragma row for %s failed: %v", table, err)
			}
			d := "<NULL>"
			if dflt.Valid {
				d = dflt.String
			}
			cols = append(cols, column{name: name, typ: typ, notNull: notnull, dflt: d, pk: pk})
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			t.Fatalf("G-CCP: iterating pragma rows for %s failed: %v", table, err)
		}
		result[table] = cols
	}
	return result
}

func assertParity(t *testing.T, gateID, table string, py, goCols map[string][]column) {
	t.Helper()
	pyCols, goColsForTable := py[table], goCols[table]
	if len(pyCols) == 0 || len(goColsForTable) == 0 {
		t.Fatalf("%s FAILED: no columns read back for %q from one side (python=%d go=%d) -- a probe"+
			" failure, not a parity measurement", gateID, table, len(pyCols), len(goColsForTable))
	}
	if !columnsEqual(pyCols, goColsForTable) {
		var b strings.Builder
		fmt.Fprintf(&b, "%s FAILED: ingestion/corpus.py and services/knowledge/store.go declare"+
			" DIFFERENT columns for %q.\n  ingestion/corpus.py (the REAL writer, executed):\n", gateID, table)
		for _, c := range pyCols {
			fmt.Fprintf(&b, "    %s\n", c)
		}
		fmt.Fprintf(&b, "  services/knowledge/store.go (the REAL store, opened fresh):\n")
		for _, c := range goColsForTable {
			fmt.Fprintf(&b, "    %s\n", c)
		}
		fmt.Fprintf(&b, "Both source files assert these must agree exactly (24CORPUS-P1); a store this"+
			" writer creates is missing whatever column diverges here, silently, forever (CREATE TABLE IF"+
			" NOT EXISTS never retrofits it).")
		t.Fatal(b.String())
	}
}

// TestCorpusChunkParity boots both real writers ONCE and runs the per-table assertions as subtests, so
// a mutant in (say) the comparison itself only reddens the table it actually affects.
func TestCorpusChunkParity(t *testing.T) {
	py := pythonSchema(t)
	goCols := goSchema(t)

	// G-CCP-a -- the defect: corpus_chunk is the table 24EXP-P1 measured diverging (the Python writer
	// never gained the `classification` column L2.7 added to the Go store). RED at HEAD by construction.
	t.Run("GCCPa_corpus_chunk_parity", func(t *testing.T) {
		assertParity(t, "G-CCP-a", "corpus_chunk", py, goCols)
	})

	// G-CCP-b / G-CCP-c -- anti-vacuous controls: corpus_parent and corpus_chunk_source are NOT known to
	// diverge (measured: both writers declare them identically today). If these failed too, G-CCP-a's
	// failure would mean nothing more specific than "the probe is broken" -- these are what make G-CCP-a
	// mean "corpus_chunk specifically drifted," not "the comparison always reds."
	t.Run("GCCPb_corpus_parent_control", func(t *testing.T) {
		assertParity(t, "G-CCP-b", "corpus_parent", py, goCols)
	})
	t.Run("GCCPc_corpus_chunk_source_control", func(t *testing.T) {
		assertParity(t, "G-CCP-c", "corpus_chunk_source", py, goCols)
	})
}
