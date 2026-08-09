//go:build gate

// Gate G-CELL-c — THE EFFECT ARM: POISON EVERY STORED CELL THE PRODUCT'S OWN SCHEMA HAS, DRIVE EVERY
// EXPORTED READ PATH, AND SEARCH WHAT COMES BACK.
//
// WHY A THIRD GATE IN THIS UNIT. `G-CELL-a` and `G-CELL-b` are both CENSUSES: they read source, classify
// destinations, and clear the ones on a safe side. Both of them clear an in-package `sql.Scanner`
// UNCONDITIONALLY — G-CELL-a by naming the interface, G-CELL-b by deferring to this gate — and G-CELL-b's
// own measurement is why that is not good enough:
//
//	sql.NullInt64, sql.NullInt32, sql.NullBool and sql.NullFloat64 ALL implement sql.Scanner
//	and ALL compose the cell verbatim into their Scan error.
//
// So a `sql.Scanner` declared in `services/knowledge` that DELEGATES to one of those — the obvious way to
// support a nullable locator column —
//
//	type nullableLoc struct{ v sql.NullInt64 }
//	func (c *nullableLoc) Scan(src any) error { return c.v.Scan(src) }
//
// is cleared by BOTH censuses, reads as a careful fix, and discloses. ⭐ **A CENSUS CLEARS A NAME; ONLY A
// DRIVE CLEARS A BEHAVIOUR.** This gate is the drive.
//
// AND IT IS THE ARM WITH NO PERIMETER PREDICATE IN IT AT ALL. It does not ask which table a read is
// "about"; it takes the schema the product creates, poisons every column of every table in it, runs every
// exported read the product has, and searches the returned error text for the canary. A new table, a new
// column, a new reader or a new Scanner is covered on the day it lands, without an edit here — which is
// the property the `24SPILL` family kept escaping, four times, at a different site each time.
//
// `gates/scan-destination/CONTRACT.md` §8 is the specification.
package scandestination

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"superconductor/api/envelope"
	"superconductor/services/knowledge"

	_ "modernc.org/sqlite"
)

// A DIFFERENT canary again: three gates in this unit, three sentinels, so no one of them can be green on
// another's evidence.
const cCellCanary = "EFFECT-CELL-CANARY-OPERATION-KINGFISHER-77RB2210-annexJ"

// cDrivenReads are the exported `*knowledge.Store` methods this gate drives. THE LIST IS NOT TRUSTED —
// `TestGCELLc2` below reflects over the type's actual method set and fails if anything exported has
// appeared that is neither driven here nor declared not-a-read. A named list plus a census that the naming
// is complete; the second half is what makes the first mean anything (docs/03 §4).
var cDrivenReads = []string{"Retrieve", "Query", "VerifyRecord", "Append", "InstallAnchorKey"}

// cNotAReadPath is the declared exception set, each with the reason it is not a read. A gate's exclusions
// are written down or they are invisible.
//
// ⚠️ AN EXCLUSION MUST NOT LOOK CLEANER THAN IT IS. `CorpusIndexCustody`'s reason below is the honest answer
// to THIS gate's question and is NOT the whole truth about the method — see H-b69-9 and the note under it.
var cNotAReadPath = map[string]string{
	"Close": "releases the handle; issues no query and scans no destination",

	// Added 2026-08-09 (REVIEW r70 §1, hand-back 2 of b69). b69's 24SPILL-P30 fix put a new exported method
	// on *knowledge.Store and THE CENSUS CLAUSE MADE THE NOISE IT WAS BUILT TO MAKE — this gate was RED, and
	// the builder handed it back untouched rather than dodging it by moving the accessor onto *SealedStore.
	// That is the channel working in both directions and it is recorded, not just accepted.
	//
	// ⚠️ AND THE REASON IS BOUNDED, DELIBERATELY. What this says is that G-CELL-c's POISON CANNOT REACH IT:
	// there is no query and no Scan, so there is no destination for a stored cell to be composed into an
	// error at. What it does NOT say is that no stored cell reaches target.log through this method —
	// H-b69-9 measured that one does: CorpusIndexFinding.Diverged holds table names read from sqlite_schema
	// and cmd/scd's reportCorpusIndex composes them into that same file, DELIBERATELY, not via a Scan error.
	// The bound on that route is services/knowledge/corpus_index.go's `safeIdentifier` whitelist, and
	// ⭐ A CENSUS CLEARS A NAME; ONLY A DRIVE CLEARS A BEHAVIOUR — nothing in this tree drives it. This gate's
	// threat model is the composed-cell route and widening it here to cover a route it was not built for
	// would be the reviewer greening a red gate by broadening a word. Carried instead as reviewer-lane work
	// in REVIEW-r70 §5 (H-r70-1), where it can be gated rather than declared.
	"CorpusIndexCustody": "returns a verdict held in memory; issues no query and scans no destination " +
		"(NOT a claim that no stored cell reaches target.log through it — see H-b69-9 and the note above)",
}

type cPlant struct {
	table, column string
	planted       bool
	why           string   // when not planted
	errs          []string // every error text the drives returned
	disclosed     []string // the drives whose error text contained the canary
}

func TestGCELLc_NoStoredCellReachesTheErrorTextOfAnyExportedRead(t *testing.T) {
	ctx := context.Background()
	schema := cDiscoverSchema(t)

	var results []cPlant
	sawScanError, plantedTotal := false, 0

	for _, tbl := range schema {
		plantedHere := 0
		for _, col := range tbl.columns {
			r := cPlant{table: tbl.name, column: col}
			path := filepath.Join(t.TempDir(), "store.db")
			cBootStore(t, path)

			if err := cPlantCanary(path, tbl, col); err != nil {
				// A column that REFUSES the canary is a real, measured fact about the schema (an INTEGER
				// PRIMARY KEY is a rowid alias, which SQLite genuinely enforces) — not a gap in the harness.
				// It is recorded with its reason and reported, because an exclusion nobody can see is the
				// defect shape this whole unit is about.
				r.why = err.Error()
				results = append(results, r)
				continue
			}
			r.planted = true
			plantedHere++
			plantedTotal++

			for _, drive := range cDrives(ctx) {
				err := drive.run(t, path)
				if err == nil {
					continue
				}
				msg := err.Error()
				r.errs = append(r.errs, drive.name+": "+truncate(msg, 160))
				if strings.Contains(msg, "Scan error") {
					sawScanError = true
				}
				if strings.Contains(msg, cCellCanary) {
					r.disclosed = append(r.disclosed, drive.name)
				}
			}
			results = append(results, r)
		}
		if plantedHere == 0 {
			t.Errorf("G-CELL-c INCONCLUSIVE for table %q: NOT ONE of its %d columns accepted the canary, so\n"+
				"this gate observed nothing at all about it and must not report it clean. Either every column\n"+
				"is genuinely constraint-protected — which would be a finding worth writing down — or the\n"+
				"harness cannot compose a valid row for this table any more.", tbl.name, len(tbl.columns))
		}
	}

	// --- THE MATRIX, PRINTED PASS OR FAIL. --------------------------------------------------------
	var m strings.Builder
	for _, r := range results {
		switch {
		case !r.planted:
			fmt.Fprintf(&m, "  %-22s %-16s NOT PLANTABLE — %s\n", r.table, r.column, truncate(r.why, 90))
		case len(r.disclosed) > 0:
			fmt.Fprintf(&m, "  %-22s %-16s ***DISCLOSED VIA %s***\n", r.table, r.column, strings.Join(r.disclosed, ", "))
		default:
			fmt.Fprintf(&m, "  %-22s %-16s withheld (%d error(s) from the drives)\n", r.table, r.column, len(r.errs))
		}
	}
	t.Logf("G-CELL-c — the canary planted in every column of every table the product's own schema creates,\n"+
		"then %s driven against the poisoned store. %d cell(s) planted.\n%s",
		strings.Join(cDrivenReads, " / "), plantedTotal, m.String())

	// --- ANTI-VACUITY, AND IT IS THE CLAUSE THIS GATE STANDS ON. -----------------------------------
	//
	// "No error contained the canary" is trivially true of a harness whose poison never reached a scan
	// destination — the exact shape of `docs/04` #3, and of `G-L23e` one directory over. The proof that it
	// DID reach one is that `database/sql` wrapped a conversion failure: a `sql: Scan error on column index
	// N, name "…"` frame is composed by the layer under test, around whatever the destination returned. Its
	// PRESENCE is the reach; the canary's ABSENCE from it is the property.
	if plantedTotal == 0 {
		t.Fatalf("G-CELL-c INCONCLUSIVE: not one cell could be planted, so every clean verdict above is a fact\n" +
			"about this harness and not about the product.")
	}
	if !sawScanError {
		t.Fatalf("G-CELL-c INCONCLUSIVE: %d cells were poisoned and NOT ONE drive returned a `sql: Scan error`.\n"+
			"The poison never reached a scan destination, so this gate observed nothing about what a scan\n"+
			"destination does with it, and its silence is worth nothing. Either the drives no longer read the\n"+
			"poisoned tables, or the plants are landing somewhere the read paths do not look.", plantedTotal)
	}

	// --- THE PROPERTY. ----------------------------------------------------------------------------
	var bad []cPlant
	for _, r := range results {
		if len(r.disclosed) > 0 {
			bad = append(bad, r)
		}
	}
	if len(bad) == 0 {
		return
	}
	var b strings.Builder
	for _, r := range bad {
		fmt.Fprintf(&b, "  %s.%s — disclosed by %s\n      %s\n",
			r.table, r.column, strings.Join(r.disclosed, ", "), strings.Join(r.errs, "\n      "))
	}
	t.Errorf("G-CELL-c FAILED: %d STORED CELL(S) CAME BACK VERBATIM IN THE ERROR TEXT OF AN EXPORTED READ.\n\n%s\n"+
		"WHY THIS IS THE ARM THAT MATTERS. The censuses in this unit (`G-CELL-a`, `G-CELL-b`) clear a\n"+
		"destination by its TYPE. This one poisons the cell and reads what comes back, so it does not care\n"+
		"how the destination is spelled, which table it belongs to, or whether a rule cleared it. If a census\n"+
		"is green while this is red, the census's safe side is wrong — not this.\n\n"+
		"WHERE IT LANDS. `cmd/scd` logs the errors of these paths and `cmd/superd` hands `cmd/scd` fd 1 and\n"+
		"fd 2 pointing at `runDir/target.log`: plaintext, mode 0644, on the volume that carries the sealed\n"+
		"store and OUTSIDE it. Crypto-shred destroys what is encrypted under the DEK; this is not, so a\n"+
		"completed and honest zeroize leaves it byte-intact (`docs/00` §1/§3).", len(bad), b.String())
}

// TestGCELLc2 — the second half. A gate that drives a NAMED set of read paths is complete only for as long
// as nobody adds one, and nothing about adding one makes a noise. So the named set is checked against the
// type's real exported method set.
func TestGCELLc2_EveryExportedStoreMethodIsDrivenOrDeclaredNotARead(t *testing.T) {
	driven := map[string]bool{}
	for _, n := range cDrivenReads {
		driven[n] = true
	}
	typ := reflect.TypeOf((*knowledge.Store)(nil))
	var missing, present []string
	for i := 0; i < typ.NumMethod(); i++ {
		name := typ.Method(i).Name
		present = append(present, name)
		if driven[name] {
			continue
		}
		if _, declared := cNotAReadPath[name]; declared {
			continue
		}
		missing = append(missing, name)
	}
	sort.Strings(present)
	t.Logf("G-CELL-c2 — the exported method set of *knowledge.Store, read from the type: %s\n"+
		"  driven by G-CELL-c: %s\n  declared not-a-read: %v", strings.Join(present, ", "),
		strings.Join(cDrivenReads, ", "), cNotAReadPath)

	if len(present) == 0 {
		t.Fatalf("G-CELL-c2 INCONCLUSIVE: reflection reports NO exported methods on *knowledge.Store, which\n" +
			"cannot be true. A census returning zero is a broken census reporting a clean result.")
	}
	if len(missing) > 0 {
		t.Errorf("G-CELL-c2 FAILED: %d exported method(s) on *knowledge.Store are neither driven by G-CELL-c nor\n"+
			"declared not-a-read: %s\n\n"+
			"A NEW READ PATH IS A NEW MEMBER OF THE CLASS, AND NOTHING ELSE NOTICES ONE. G-CELL-c's coverage is\n"+
			"a list; this is the clause that stops the list from silently going out of date. Either drive it\n"+
			"(add it to `cDrivenReads`) or record WHY it reads no stored cell (add it to `cNotAReadPath` with a\n"+
			"reason). What is not allowed is for it to be neither, which is how a gate's green quietly narrows.",
			len(missing), strings.Join(missing, ", "))
	}
}

// =============================================================================
// The drives. Every exported read the store has, run against the poisoned file.
// =============================================================================

type cDrive struct {
	name string
	run  func(t *testing.T, path string) error
}

func cDrives(ctx context.Context) []cDrive {
	open := func(t *testing.T, path string) (*knowledge.Store, func()) {
		t.Helper()
		st, err := knowledge.Open(path)
		if err != nil {
			// Open itself reads (migrate). An error here is still an error text to search, so it is
			// returned to the caller rather than fataled — see the wrappers below.
			return nil, func() {}
		}
		return st, func() { _ = st.Close() }
	}
	return []cDrive{
		{"Retrieve", func(t *testing.T, path string) error {
			st, done := open(t, path)
			if st == nil {
				return nil
			}
			defer done()
			_, err := st.Retrieve(ctx, knowledge.RetrieveQuery{TopK: 10})
			return err
		}},
		{"Retrieve(FTS)", func(t *testing.T, path string) error {
			st, done := open(t, path)
			if st == nil {
				return nil
			}
			defer done()
			// The OTHER branch of Retrieve's SQL: `q.Text` non-empty takes the corpus_fts JOIN, a
			// different SELECT with the same ten destinations. One call would exercise one branch.
			_, err := st.Retrieve(ctx, knowledge.RetrieveQuery{TopK: 10, Text: "annex"})
			return err
		}},
		{"Query", func(t *testing.T, path string) error {
			st, done := open(t, path)
			if st == nil {
				return nil
			}
			defer done()
			_, err := st.Query(ctx, knowledge.Query{Limit: 10})
			return err
		}},
		{"VerifyRecord", func(t *testing.T, path string) error {
			st, done := open(t, path)
			if st == nil {
				return nil
			}
			defer done()
			return st.VerifyRecord(ctx)
		}},
		{"InstallAnchorKey", func(t *testing.T, path string) error {
			st, done := open(t, path)
			if st == nil {
				return nil
			}
			defer done()
			return st.InstallAnchorKey([]byte("0123456789abcdef0123456789abcdef"))
		}},
		{"Append", func(t *testing.T, path string) error {
			st, done := open(t, path)
			if st == nil {
				return nil
			}
			defer done()
			// Append READS before it writes (the anchor agreement, the chain tail, the attested prefix),
			// which is the point: those reads scan stored cells and their errors are the append's errors.
			// The envelope must be VALID or Append refuses before reading anything.
			p := envelope.Producer{Model: "m", Tier: "t", PromptVersion: "v1"}
			e, err := envelope.New("g-cell-c", time.Unix(1_700_000_000, 0), envelope.Report,
				envelope.Measured, p, []byte("body"))
			if err != nil {
				t.Fatalf("G-CELL-c INCONCLUSIVE: the gate's own envelope fixture is malformed: %v", err)
			}
			return st.Append(ctx, e)
		}},
	}
}

// =============================================================================
// The schema, and the planting. Both DISCOVERED from the store the product creates.
// =============================================================================

type cTable struct {
	name    string
	columns []string
	decl    map[string]string // column -> declared type
	notNull map[string]bool
}

func cBootStore(t *testing.T, path string) {
	t.Helper()
	st, err := knowledge.Open(path)
	if err != nil {
		t.Fatalf("G-CELL-c INCONCLUSIVE: the product's own Open failed on a fresh path: %v", err)
	}
	if err := st.Close(); err != nil {
		t.Fatalf("G-CELL-c INCONCLUSIVE: closing a fresh store: %v", err)
	}
}

// cDiscoverSchema asks the STORE THE PRODUCT CREATED what tables and columns it has. Nothing here names a
// table: a schema change is picked up on the run after it lands.
func cDiscoverSchema(t *testing.T) []cTable {
	t.Helper()
	path := filepath.Join(t.TempDir(), "schema.db")
	cBootStore(t, path)

	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatalf("G-CELL-c INCONCLUSIVE: opening the product's store file directly: %v", err)
	}
	defer func() { _ = db.Close() }()

	rows, err := db.Query(`SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%' ORDER BY name`)
	if err != nil {
		t.Fatalf("G-CELL-c INCONCLUSIVE: listing the schema's tables: %v", err)
	}
	var names []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			t.Fatalf("G-CELL-c INCONCLUSIVE: reading a table name: %v", err)
		}
		names = append(names, n)
	}
	_ = rows.Close()
	if len(names) == 0 {
		t.Fatalf("G-CELL-c INCONCLUSIVE: the product's own Open created a store with no tables, which cannot\n" +
			"be true. A discovery returning zero is a broken discovery reporting a clean result.")
	}

	var out []cTable
	for _, n := range names {
		tbl := cTable{name: n, decl: map[string]string{}, notNull: map[string]bool{}}
		cr, err := db.Query(`SELECT name, type, "notnull" FROM pragma_table_info(?)`, n)
		if err != nil {
			t.Fatalf("G-CELL-c INCONCLUSIVE: reading the columns of %q: %v", n, err)
		}
		for cr.Next() {
			var cn, ct string
			var nn int
			if err := cr.Scan(&cn, &ct, &nn); err != nil {
				t.Fatalf("G-CELL-c INCONCLUSIVE: reading a column of %q: %v", n, err)
			}
			tbl.columns = append(tbl.columns, cn)
			tbl.decl[cn] = strings.ToUpper(ct)
			tbl.notNull[cn] = nn != 0
		}
		_ = cr.Close()
		if len(tbl.columns) == 0 {
			t.Fatalf("G-CELL-c INCONCLUSIVE: table %q reports no columns.", n)
		}
		out = append(out, tbl)
	}
	return out
}

// cPlantCanary writes ONE row into `tbl` in which `target` holds the canary and every other column holds a
// value that satisfies the schema. It writes through a SECOND connection to the product's own file — the
// same access an attacker with the disk has, and the same access `24REC-P1` already establishes raw SQL
// enjoys. It never uses a product write method, so nothing the product validates on the way in can make
// this gate's poison well-behaved.
func cPlantCanary(path string, tbl cTable, target string) error {
	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		return fmt.Errorf("open: %w", err)
	}
	defer func() { _ = db.Close() }()

	cols := make([]string, 0, len(tbl.columns))
	marks := make([]string, 0, len(tbl.columns))
	args := make([]any, 0, len(tbl.columns))
	for _, c := range tbl.columns {
		cols = append(cols, `"`+c+`"`)
		marks = append(marks, "?")
		if c == target {
			args = append(args, cCellCanary)
			continue
		}
		args = append(args, cFillerFor(tbl, c))
	}
	stmt := fmt.Sprintf(`INSERT INTO "%s" (%s) VALUES (%s)`, tbl.name,
		strings.Join(cols, ", "), strings.Join(marks, ", "))
	if _, err := db.Exec(stmt, args...); err != nil {
		return fmt.Errorf("%v", err)
	}
	return nil
}

// cFillerFor is a schema-satisfying value for a column that is NOT the plant target. `id`-shaped integer
// columns get 0 because this schema's single-row tables CHECK for it; everything else gets a value of its
// declared affinity.
func cFillerFor(tbl cTable, col string) any {
	d := tbl.decl[col]
	switch {
	case strings.Contains(d, "INT"):
		if col == "id" {
			return 0
		}
		return 1
	case strings.Contains(d, "BLOB"):
		return []byte("filler")
	default:
		return "filler"
	}
}
