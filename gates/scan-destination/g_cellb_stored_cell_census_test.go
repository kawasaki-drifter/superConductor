//go:build gate

// Gate G-CELL-b — THE PERIMETER IS EVERY STORED CELL, AND THE SAFE SIDE IS THE ONE THIS RUN MEASURED.
//
// WHY THIS GATE EXISTS, IN ONE PARAGRAPH. `G-CELL-a`'s census (this unit, frozen) asks its question only of
// functions whose own SQL names a CORPUS table. `REPORT-TRACKB-SEAL-S1.md` then MEASURED the RECORD read
// path composing a stored cell verbatim into an error that reaches `runDir/target.log` — a destination
// G-CELL-a enumerates and marks *"reported only — not a corpus read"*. ⭐ **A CENSUS WHOSE PREDICATE
// EXCLUDES A MEMBER REPORTS THE CLASS CLEAN.** The product half was fixed by that session (`85ccaf3b`,
// `intCell`); widening the gate's predicate was recorded as OWED TO THE REVIEWER, and this is it.
//
// AND THE WIDENING COULD NOT BE A ONE-WORD CHANGE, WHICH IS THE PART WORTH READING. `24SPILL-P8` states the
// safe side as *"every scan destination that is not a string or a `sql.Scanner`"*, and `CONTRACT.md` §2
// froze that wording. It is FALSE, and this gate measures it false every run: `sql.NullInt64`,
// `sql.NullInt32`, `sql.NullBool` and `sql.NullFloat64` all implement `sql.Scanner` and all compose the
// cell verbatim into their Scan error. G-CELL-a's clause 1 "measures" the interface with ONE well-behaved
// implementation it writes itself, and generalises.
//
//	⭐ A MEASUREMENT OF ONE IMPLEMENTATION IS NOT A MEASUREMENT OF AN INTERFACE.
//
// So this gate does not clear a destination for belonging to an interface, or for being on a list a
// reviewer typed. It clears a destination BY NAME against a matrix it measured in the same process, in the
// same run, through the product's own driver — and a destination type it has NOT measured is INCONCLUSIVE,
// never clean, which is what stops the list from being believed.
//
// `gates/scan-destination/CONTRACT.md` §8 is the specification. This gate is RED at HEAD by design; the
// finding it is red about is named in its failure text.
package scandestination

import (
	"database/sql"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	_ "modernc.org/sqlite" // the product's own driver (go.mod). The mechanism under measurement is its.
)

// The canary is shaped like corpus content for the same reason G-CELL-a's is: the class is mission-derived
// bytes coming to rest on the durable channel. It is a DIFFERENT string from G-CELL-a's on purpose — two
// gates sharing one sentinel is one edit away from one gate proving the other.
const bCellCanary = "STORED-CELL-CANARY-/missions/kingfisher/CLASSIFIED-annex-J-91cc7d.pdf"

// =============================================================================
// PART 1 — THE MEASUREMENT. Keyed by the type's spelling IN GO SOURCE, because that spelling is the join
// to the census in part 2. A destination the census resolves to a name this map does not hold is
// INCONCLUSIVE: the census may only clear what this run measured.
// =============================================================================

type bKindResult struct {
	name      string // as written in Go source: "int64", "[]byte", "sql.NullString"
	isScanner bool   // implements sql.Scanner (a FACT about the type, not a verdict about it)
	errored   bool
	leaked    bool
	err       string
}

func bMeasureKinds(t *testing.T) map[string]bKindResult {
	t.Helper()
	path := filepath.Join(t.TempDir(), "cells.db")
	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatalf("G-CELL-b INCONCLUSIVE: opening a scratch store with the product's driver: %v", err)
	}
	defer func() { _ = db.Close() }()

	if _, err := db.Exec(`CREATE TABLE cells (c INTEGER)`); err != nil {
		t.Fatalf("G-CELL-b INCONCLUSIVE: creating the fixture table: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO cells (c) VALUES (?)`, bCellCanary); err != nil {
		t.Fatalf("G-CELL-b INCONCLUSIVE: writing a corpus-shaped string into an INTEGER-declared column: %v\n"+
			"A declared type in SQLite is an affinity, not a constraint, and that is the precondition of this\n"+
			"whole family. If the driver has started REFUSING this write, that is a finding in itself.", err)
	}
	// CONTROL ON THE FIXTURE, asked of the FILE: the cell really is text where an integer was declared.
	var typ string
	if err := db.QueryRow(`SELECT typeof(c) FROM cells`).Scan(&typ); err != nil || typ != "text" {
		t.Fatalf("G-CELL-b INCONCLUSIVE: the poisoned cell's storage class is %q (err %v), not \"text\", so the\n"+
			"conversion this gate measures is not the one that happens in the field.", typ, err)
	}

	var (
		s     string
		by    []byte
		i     int
		i64   int64
		i32   int32
		u64   uint64
		f64   float64
		b     bool
		any_  any
		tm    time.Time
		nStr  sql.NullString
		nI64  sql.NullInt64
		nI32  sql.NullInt32
		nBool sql.NullBool
		nF64  sql.NullFloat64
		nTime sql.NullTime
		raw   sql.RawBytes
	)
	// THE SET IS NOT "the types the product uses today" — it is that set PLUS the destinations a builder
	// would reach for next. A perimeter that only measures what is already written cannot clear the fix
	// somebody is about to make, and an unmeasured type is a hard stop below (clause 4).
	dests := []struct {
		name      string
		isScanner bool
		into      any
	}{
		{"string", false, &s},
		{"[]byte", false, &by},
		{"int", false, &i},
		{"int64", false, &i64},
		{"int32", false, &i32},
		{"uint64", false, &u64},
		{"float64", false, &f64},
		{"bool", false, &b},
		{"any", false, &any_},
		{"time.Time", false, &tm},
		{"sql.NullString", true, &nStr},
		{"sql.NullInt64", true, &nI64},
		{"sql.NullInt32", true, &nI32},
		{"sql.NullBool", true, &nBool},
		{"sql.NullFloat64", true, &nF64},
		{"sql.NullTime", true, &nTime},
		{"sql.RawBytes", true, &raw},
	}

	out := map[string]bKindResult{}
	for _, d := range dests {
		// THROUGH `Query`/`rows.Scan`, NOT `QueryRow` — `sql.RawBytes` is REFUSED outright by Row.Scan, so a
		// QueryRow harness would record it "errored, did not disclose" on an error raised before the
		// conversion ever ran, and clear it. A fixture that never reaches the mechanism reports safety it
		// did not observe; the product reads rows, so this measures rows.
		r := bKindResult{name: d.name, isScanner: d.isScanner}
		rows, qerr := db.Query(`SELECT c FROM cells`)
		if qerr != nil {
			t.Fatalf("G-CELL-b INCONCLUSIVE: querying the fixture for %s: %v", d.name, qerr)
		}
		if !rows.Next() {
			_ = rows.Close()
			t.Fatalf("G-CELL-b INCONCLUSIVE: the fixture returned no row for %s", d.name)
		}
		if serr := rows.Scan(d.into); serr != nil {
			r.errored, r.err = true, serr.Error()
			r.leaked = strings.Contains(serr.Error(), bCellCanary)
		}
		_ = rows.Close()
		out[d.name] = r
	}
	return out
}

// =============================================================================
// PART 2 — THE CENSUS. Every scan destination in services/knowledge that RECEIVES A STORED CELL, whatever
// table it came from. The perimeter is the mechanism's, not a table's: `database/sql` composes the CELL,
// and only a bare column reference in a SELECT list is a cell. COUNT(*), MAX(seq), a literal and a PRAGMA
// are computed by SQLite and no stored byte reaches them.
// =============================================================================

type bDestination struct {
	fn, file string
	line     int
	expr     string // the Go destination, as written: "&c.ID"
	sel      string // the SELECT-list expression it receives: "id"
	stored   bool   // that expression is a bare column reference
	typ      string // the resolved Go type of the destination
	verdict  string
}

// bColumnRef is a bare column reference, optionally table-qualified: `id`, `c.loc_start`. Anything with a
// call, an operator, a literal or a `*` in it fails this and is COMPUTED.
var bColumnRef = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*(\.[A-Za-z_][A-Za-z0-9_]*)?$`)

// bRowType is the set of `database/sql` receivers a real row scan is called on. It is used ONLY to rule a
// receiver OUT of the census when its type is resolvable and is not one of these — never to rule one in, so
// a receiver this census cannot type still takes the loud path.
var bRowType = map[string]bool{
	"*sql.Rows": true, "sql.Rows": true, "*sql.Row": true, "sql.Row": true,
}

func TestGCELLb_EveryStoredCellDestinationIsOnTheMeasuredSafeSide(t *testing.T) {
	kinds := bMeasureKinds(t)

	// --- THE MATRIX, PRINTED PASS OR FAIL (r37). ---------------------------------------------------
	var names []string
	for n := range kinds {
		names = append(names, n)
	}
	sort.Strings(names)
	var km strings.Builder
	scannerLeaks := 0
	for _, n := range names {
		k := kinds[n]
		mark := "clean"
		switch {
		case k.leaked:
			mark = "***DISCLOSES THE CELL***"
		case !k.errored:
			// NOT THE SAME KIND OF CLEAN AS `string`, and the matrix must not let them read alike
			// (builder's `H-S2-4`, adopted r59). `string` is clean because the conversion SUCCEEDS and
			// composes nothing; `any` is clean because a scan into it CANNOT FAIL, so there is no error
			// text for the cell to be composed into — the cell lands in the destination and whatever the
			// caller does with it two frames up is outside this census entirely. Cleared, and cleared for
			// a reason that does not generalise past the composition. `G-CELL-c` is what covers it.
			mark = "accepted it — CLEAN BY NOT FAILING (⚠️)"
		}
		iface := ""
		if k.isScanner {
			iface = "sql.Scanner"
			if k.leaked {
				scannerLeaks++
			}
		}
		fmt.Fprintf(&km, "  %-16s %-12s %-38s %s\n", k.name, iface, mark, truncate(k.err, 130))
	}
	t.Logf("G-CELL-b MEASUREMENT — one corpus-shaped string in an INTEGER-declared cell, read through the\n"+
		"product's own driver and the real database/sql via rows.Scan, into one destination of each kind\n%s\n"+
		"  %d of the measured sql.Scanner implementations DISCLOSE the cell.\n\n"+
		"  ⚠️  THAT COUNT IS REPORTED AND NOT ASSERTED, DELIBERATELY, AND IT IS THE POINT OF THIS GATE.\n"+
		"      `24SPILL-P8` and CONTRACT §2 state the safe side as \"a string or a sql.Scanner\". Every\n"+
		"      sql.Null* type above implements sql.Scanner. A gate that FAILED when one of them stopped\n"+
		"      leaking would be a gate defending the defect (CONTRACT §4's own rule), so the failure below\n"+
		"      is not about this count — it is that NOTHING is cleared for belonging to that interface.\n"+
		"      The census clears a type only if THIS RUN measured THAT TYPE clean.\n\n"+
		"  ⚠️  AND `CLEAN BY NOT FAILING` IS NOT THE SAME CLEARANCE AS `clean`. A destination marked so —\n"+
		"      `any` — is cleared because the conversion cannot error, so nothing is composed HERE. The cell\n"+
		"      still arrives, and this census stops at the composition. It is `G-CELL-c`, which drives every\n"+
		"      exported read by effect, that covers what a later frame does with it.",
		km.String(), scannerLeaks)

	// --- CLAUSE 1 — ANTI-VACUITY ON THE MEASUREMENT. ----------------------------------------------
	leaking := 0
	for _, k := range kinds {
		if k.leaked {
			leaking++
		}
	}
	if leaking == 0 {
		t.Fatalf("G-CELL-b INCONCLUSIVE: not one destination kind disclosed the cell, so this harness is not\n" +
			"reaching the mechanism it exists to measure and every clean verdict it gives is a fact about\n" +
			"itself (docs/04 #3). `database/sql` composes the offending column value into a Scan error on\n" +
			"more than one path; if none of them fired here, the fixture or the driver registration is wrong.")
	}

	// --- PART 2 — THE CENSUS. ---------------------------------------------------------------------
	dests, skipped := bCensus(t, filepath.Join(repoRoot(t), "services", "knowledge"), kinds)

	stored, computed, bad := 0, 0, []bDestination{}
	var cm strings.Builder
	for _, d := range dests {
		scope := "computed by SQLite — no stored byte reaches it"
		if d.stored {
			scope = "STORED CELL"
			stored++
			if strings.HasPrefix(d.verdict, "***") {
				bad = append(bad, d)
			}
		} else {
			computed++
		}
		fmt.Fprintf(&cm, "  %-24s %s:%-4d %-22s <- %-26s %-40s %s\n",
			d.fn, d.file, d.line, d.expr, truncate(d.sel, 24), d.verdict, scope)
	}
	t.Logf("G-CELL-b CENSUS — every scan destination in services/knowledge, joined to the SELECT-list\n"+
		"expression it receives. %d destinations, %d of them STORED CELLS, %d computed.\n%s\n"+
		"  NOT A SQL SCAN, excluded by signature (zero destinations) and listed so the exclusion is visible:\n  %s",
		len(dests), stored, computed, cm.String(), strings.Join(skipped, "\n  "))

	// --- CLAUSE 2 — ANTI-VACUITY ON THE CENSUS. ---------------------------------------------------
	//
	// BOTH HALVES. A classifier that calls everything computed clears the product by saying nothing, and a
	// classifier that calls everything stored has stopped classifying. Each is a way for this gate to be
	// green (or loud) about nothing, so each is a hard stop.
	if len(dests) == 0 {
		t.Fatalf("G-CELL-b INCONCLUSIVE: the census found no scan destinations at all in services/knowledge,\n" +
			"which cannot be true — the read paths are built on them. A census returning zero is a broken\n" +
			"census reporting a clean result (docs/04 #3).")
	}
	if stored == 0 {
		t.Fatalf("G-CELL-b INCONCLUSIVE: the census classified NO destination as a stored cell. The perimeter\n" +
			"is empty, so the verdict below is about nothing.")
	}
	if computed == 0 {
		t.Fatalf("G-CELL-b INCONCLUSIVE: the census classified EVERY destination as a stored cell. The product\n" +
			"scans COUNT(*), MAX(seq), a literal and a PRAGMA; a classifier that does not separate them is not\n" +
			"reading the SQL, and its stored-cell verdicts are unearned.")
	}

	if len(bad) == 0 {
		return
	}

	var b strings.Builder
	for _, d := range bad {
		k := kinds[d.typ]
		fmt.Fprintf(&b, "  %s (%s:%d)\n      scans the stored column %q into %s, whose Go type is %s\n"+
			"      MEASURED THIS RUN: %s\n", d.fn, d.file, d.line, d.sel, d.expr, d.typ, truncate(k.err, 200))
	}
	t.Errorf("G-CELL-b FAILED: %d SCAN DESTINATION(S) RECEIVE A STORED CELL AND ARE NOT ON THE SIDE OF THE\n"+
		"PERIMETER THIS RUN MEASURED CLEAN.\n\n%s\n"+
		"WHAT THIS IS RED ABOUT, PLAINLY. `85ccaf3b` (TRACKB-SEAL Session 1) routed the RECORD read path's\n"+
		"stored cells through `intCell` at `walkChainFrom`, `carryRecord` and both anchor reads, and its own\n"+
		"commit message states the doctrine it was applying: *\"seq goes through it although INTEGER PRIMARY\n"+
		"KEY is genuinely enforced by SQLite today: the rule is stated by its SAFE SIDE exactly so a\n"+
		"destination need not be individually proven exploitable to be made safe — a fix at one site is a\n"+
		"hypothesis about a CLASS.\"* The class has a member that fix did not reach, in a different file.\n\n"+
		"THE DELIVERY. DO NOT BOUND THIS FROM A CALLER COUNT — THIS GATE ONCE DID, AND THE COUNT WAS WRONG.\n"+
		"The superseded sentence read: *`cmd/scd/worthalook.go:36` is the ONLY production caller of\n"+
		"`Store.Query`, and it DROPS the error, so this reaches no channel today.* MEASURED FALSE (builder\n"+
		"`H-S2-1`, httptest against a real store): `cmd/scd/main.go:719` (handleTransparency) is a SECOND\n"+
		"caller and does `http.Error(w, err.Error(), 500)` — the composed text, verbatim, into an HTTP body.\n"+
		"⭐ A DELIVERY PROBE IS A CENSUS, AND A CENSUS OF ONE IS THE SHAPE THIS UNIT EXISTS TO CATCH.\n"+
		"What bounds a destination here is a SCHEMA fact if it is anything (`record.seq` is a rowid alias, and\n"+
		"SQLite refuses text in it outright: `datatype mismatch (20)`) — one ALTER TABLE from ending, which is\n"+
		"exactly the argument the frozen rule exists to refuse: `Store.Query` is EXPORTED, its next caller is\n"+
		"the class's next member, and `24SPILL-P4`, `24SPILL-P7` and the record path itself each became live\n"+
		"between one round and the next.\n\n"+
		"WHAT MAKES A DESTINATION GREEN HERE. Its Go type was MEASURED CLEAN in this same process, this same\n"+
		"run, against this same driver (the matrix above) — or it is a `sql.Scanner` DECLARED IN\n"+
		"`services/knowledge`, whose behaviour is not asserted here but driven by effect in `G-CELL-c`.\n"+
		"Belonging to `sql.Scanner` clears NOTHING on its own: the matrix above measures four standard-library\n"+
		"implementations of that interface disclosing the cell.", len(bad), b.String())
}

// =============================================================================
// The census. It reads SOURCE and it reads the product's own SQL; it links nothing (CONTRACT §3).
// =============================================================================

func bCensus(t *testing.T, dir string, kinds map[string]bKindResult) ([]bDestination, []string) {
	t.Helper()
	var skipped []string
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("G-CELL-b INCONCLUSIVE: reading %s: %v", dir, err)
	}
	fset := token.NewFileSet()
	var files []*ast.File
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, perr := parser.ParseFile(fset, filepath.Join(dir, name), nil, parser.SkipObjectResolution)
		if perr != nil {
			t.Fatalf("G-CELL-b INCONCLUSIVE: parsing %s: %v\nA file the census cannot read is a file the census\n"+
				"has not measured, and that must not read as clean.", name, perr)
		}
		files = append(files, f)
	}

	// The package's own declarations. Struct types at EVERY depth (a `type recRow struct{…}` declared
	// inside the function that scans into it is a real shape here), and the named types that carry a `Scan`
	// method — those are the in-package `sql.Scanner`s, cleared by G-CELL-c rather than by this census.
	fields := map[string]map[string]string{}
	inPkgScanner := map[string]bool{}
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			ts, ok := n.(*ast.TypeSpec)
			if !ok {
				return true
			}
			st, ok := ts.Type.(*ast.StructType)
			if !ok {
				return true
			}
			m := map[string]string{}
			for _, fld := range st.Fields.List {
				for _, name := range fld.Names {
					m[name.Name] = typeString(fld.Type)
				}
			}
			fields[ts.Name.Name] = m
			return true
		})
		for _, decl := range f.Decls {
			d, ok := decl.(*ast.FuncDecl)
			if !ok || d.Recv == nil || d.Name.Name != "Scan" || len(d.Recv.List) == 0 {
				continue
			}
			inPkgScanner[strings.TrimPrefix(typeString(d.Recv.List[0].Type), "*")] = true
		}
	}

	var out []bDestination
	for _, f := range files {
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			file := filepath.Base(fset.Position(fn.Pos()).Filename)
			locals := bLocalTypes(fn)
			queries := bQueryLiterals(fn)

			ast.Inspect(fn.Body, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				sel, ok := call.Fun.(*ast.SelectorExpr)
				if !ok || sel.Sel.Name != "Scan" {
					return true
				}
				// NOT EVERY `.Scan(` IS A SQL SCAN, and the discriminator is the SIGNATURE rather than a
				// name the census guesses at. `database/sql`'s `Rows.Scan(dest ...any)` and
				// `Row.Scan(dest ...any)` are always called with at least one destination — a SQL scan into
				// nothing scans nothing — while `bufio.Scanner.Scan()` takes none and cannot take any.
				// MEASURED: `ramBackedDevices` (scratch_sweep_darwin.go) is exactly that, and a census that
				// hard-stopped on it would be inconclusive about a line reading hdiutil output.
				//
				// The exclusion is COUNTED and printed (below), never silent: an exclusion nobody can see is
				// the shape of the defect this whole unit exists about.
				if len(call.Args) == 0 {
					skipped = append(skipped, fmt.Sprintf("%s (%s:%d) — `%s.Scan()` takes no destination",
						fn.Name.Name, file, fset.Position(call.Lparen).Line, exprString(sel.X)))
					return true
				}
				// AND THE OTHER ONE, WHICH THIS ROUND'S OWN MUTANT FOUND. A `sql.Scanner` implementation
				// forwarding to another Scanner — `n64.Scan(src)` — is a `.Scan(` WITH an argument and no
				// query anywhere near it, so the zero-arg rule above does not catch it and the join below
				// hard-stops on correct code. MEASURED: applying
				// `gcell-c-a-scanner-that-delegates-to-database-sql` turned this gate INCONCLUSIVE on
				// `intCell.Scan` instead of leaving it red on what it was already red about.
				//
				// THE DISCRIMINATOR IS THE RECEIVER, AND ONLY WHEN IT RESOLVES. A bare identifier whose
				// type this package DECLARES, and which is not one of `database/sql`'s row types, is not a
				// row scan. Everything else — a receiver from `rows, err := …Query(…)` (which resolves to
				// nothing here), a chained `…QueryRowContext(…).Scan(…)`, anything not a plain identifier —
				// still goes through the join and its hard stop. The loud direction is kept exactly where it
				// was: this narrows only the case where the census can PROVE the receiver is not a row.
				if id, ok := sel.X.(*ast.Ident); ok {
					if rt, resolved := locals[id.Name]; resolved && !bRowType[rt] {
						skipped = append(skipped, fmt.Sprintf("%s (%s:%d) — `%s.Scan(…)` receiver is a %s, not a sql row",
							fn.Name.Name, file, fset.Position(call.Lparen).Line, id.Name, rt))
						return true
					}
				}
				// THE ASSOCIATION, AND ITS SELF-CHECK. A Scan is joined to the nearest SQL literal that
				// begins BEFORE it — anchored on the call's Lparen, not its Pos, because in the chained
				// form `q.QueryRowContext(ctx, `SELECT …`).Scan(&x)` the call's Pos is the `q` that starts
				// the whole expression, i.e. BEFORE the literal it is trying to find. The join is then
				// checked by ARITY against the SELECT list, which is what turns a heuristic into a
				// measurement: a mis-association almost always disagrees on the column count, and a
				// disagreement is a hard stop rather than a verdict.
				q := bNearestQuery(queries, call.Lparen)
				if q.text == "" {
					t.Fatalf("G-CELL-b INCONCLUSIVE: %s (%s:%d) calls Scan and the census can find no SQL literal\n"+
						"before it in this function, so it cannot tell which of these destinations receive stored\n"+
						"cells. Unresolvable is inconclusive, never clean.",
						fn.Name.Name, file, fset.Position(call.Lparen).Line)
				}
				exprs := bSelectList(t, fn.Name.Name, file, fset.Position(call.Lparen).Line, q.text)
				if len(exprs) != len(call.Args) {
					t.Fatalf("G-CELL-b INCONCLUSIVE: %s (%s:%d) scans %d destination(s) but the SQL this census\n"+
						"joined to it selects %d expression(s):\n  %s\n\n"+
						"The join is nearest-literal-before-the-call and the arity check is its self-check. This\n"+
						"disagreement means the join is wrong, or a query is built in a shape the census cannot\n"+
						"read. Either way it must not produce a verdict.",
						fn.Name.Name, file, fset.Position(call.Lparen).Line, len(call.Args), len(exprs),
						truncate(q.text, 300))
				}

				for i, arg := range call.Args {
					shown := exprString(arg)
					target := shown
					if un, ok := arg.(*ast.UnaryExpr); ok && un.Op == token.AND {
						target = exprString(un.X)
						shown = "&" + target
					}
					d := bDestination{
						fn: fn.Name.Name, file: file, line: fset.Position(arg.Pos()).Line,
						expr: shown, sel: exprs[i],
						stored: bColumnRef.MatchString(exprs[i]),
					}
					if !d.stored {
						// Outside the perimeter: this gate makes no claim about it in either direction, so
						// it is REPORTED. Failing here would make the unit red about code it has nothing to
						// say about, which is how a gate stops being read.
						d.typ, d.verdict = "—", "not judged"
						out = append(out, d)
						continue
					}
					d.typ = bResolveType(target, locals, fields)
					switch {
					case d.typ == "":
						t.Fatalf("G-CELL-b INCONCLUSIVE: %s (%s:%d) scans the stored column %q into %s and the\n"+
							"census cannot resolve that destination's declared type from this package's own\n"+
							"sources. Unresolvable is inconclusive, never clean.",
							fn.Name.Name, file, d.line, d.sel, shown)
					case inPkgScanner[strings.TrimPrefix(d.typ, "*")]:
						d.verdict = "SAFE (in-package sql.Scanner — behaviour driven by G-CELL-c)"
					default:
						k, measured := kinds[d.typ]
						if !measured {
							t.Fatalf("G-CELL-b INCONCLUSIVE: %s (%s:%d) scans the stored column %q into a %s, and\n"+
								"this run did not MEASURE that destination type.\n\n"+
								"THIS IS THE HARD STOP THAT KEEPS THE SAFE SIDE FROM BECOMING A LIST SOMEBODY\n"+
								"TYPED. The measurement in part 1 above is the only thing that clears a type here,\n"+
								"and `sql.Scanner` membership clears nothing (four standard-library implementations\n"+
								"of it disclose). Add %s to the measured set and let the matrix rule on it.",
								fn.Name.Name, file, d.line, d.sel, d.typ, d.typ)
						}
						if k.leaked {
							d.verdict = "***OFF THE MEASURED-SAFE SIDE*** (" + d.typ + " discloses)"
						} else {
							d.verdict = "SAFE (" + d.typ + ", measured clean this run)"
						}
					}
					out = append(out, d)
				}
				return true
			})
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].file != out[j].file {
			return out[i].file < out[j].file
		}
		return out[i].line < out[j].line
	})
	return out, skipped
}

type bQuery struct {
	pos  token.Pos
	text string
}

// bQueryLiterals collects every string literal in a function that is an SQL statement this census can
// reason about — a SELECT or a PRAGMA. A query assembled from a base literal plus appended clauses (the
// shape `Store.Query` uses) is found by its base, which is where the SELECT list lives.
func bQueryLiterals(fn *ast.FuncDecl) []bQuery {
	var out []bQuery
	ast.Inspect(fn, func(n ast.Node) bool {
		lit, ok := n.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return true
		}
		s, err := strconv.Unquote(lit.Value)
		if err != nil {
			return true
		}
		u := strings.ToUpper(strings.TrimSpace(s))
		if strings.HasPrefix(u, "SELECT") || strings.HasPrefix(u, "PRAGMA") {
			out = append(out, bQuery{lit.Pos(), strings.TrimSpace(s)})
		}
		return true
	})
	sort.Slice(out, func(i, j int) bool { return out[i].pos < out[j].pos })
	return out
}

func bNearestQuery(qs []bQuery, before token.Pos) bQuery {
	var best bQuery
	for _, q := range qs {
		if q.pos < before {
			best = q
		}
	}
	return best
}

// bPragmaArity is HOW MANY COLUMNS A PRAGMA ACTUALLY RETURNS, MEASURED THROUGH THE PRODUCT'S OWN DRIVER.
//
// ⚠️ THIS BRANCH USED TO ASSUME ONE, AND ITS OWN COMMENT SAID SO — *"a PRAGMA yields a single computed
// expression."* THAT IS FALSE. `PRAGMA wal_checkpoint` returns THREE (`busy`, `log`, `checkpointed`), and
// the assumption was true BY ACCIDENT for as long as the tree's only scanned pragma was
// `record_chain.go`'s `PRAGMA data_version`, which returns one. `24SPILL-P37`'s fix introduced this
// repository's first multi-column pragma scan and this census went INCONCLUSIVE over CORRECT code
// (`REPORT-24SPILL-P35-P36-P37-builder.md` §5(6)). ⭐ THE BUILDER FOUND IT, DIAGNOSED IT AS A GATE BUG,
// AND REFUSED TO RESHAPE THE PRODUCT TO SATISFY THE HEURISTIC — which was right twice over, because
// routing the status through `pragma_wal_checkpoint(…)` as a table-valued function would have made this
// census classify computed pragma output as STORED CELLS.
//
// ⭐ AND THE REPAIR IS A MEASUREMENT, NOT A WIDER ASSUMPTION — this gate's own rule about itself, one part
// up: it clears nothing for belonging to a category, only for what THIS RUN measured through the product's
// own driver. The arity self-check stays fully live: a pragma whose real column count disagrees with the
// destinations is a hard stop exactly as before, and this replaces a WRONG number with the RIGHT one
// rather than exempting pragmas from the check. A pragma the driver will not run at all is INCONCLUSIVE.
func bPragmaArity(t *testing.T, fn, file string, line int, stmt string) int {
	t.Helper()
	// The product's own DSN shape: journal_mode(WAL) is store.go:116's, and `PRAGMA wal_checkpoint`'s
	// result shape is a property of a WAL database.
	path := filepath.Join(t.TempDir(), "pragma-arity.db")
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=journal_mode(WAL)")
	if err != nil {
		t.Fatalf("G-CELL-b INCONCLUSIVE: %s (%s:%d) — opening a scratch store to measure %q's column count: %v",
			fn, file, line, stmt, err)
	}
	defer func() { _ = db.Close() }()
	// A schema, so a pragma that reports on one has something to report on.
	if _, err := db.Exec(`CREATE TABLE arity (a INTEGER)`); err != nil {
		t.Fatalf("G-CELL-b INCONCLUSIVE: %s (%s:%d) — seeding the scratch store: %v", fn, file, line, err)
	}
	rows, qerr := db.Query(stmt) // #nosec G202 -- a string literal read out of this repository's own source
	if qerr != nil {
		t.Fatalf("G-CELL-b INCONCLUSIVE: %s (%s:%d) — the census cannot measure how many columns %q returns,\n"+
			"because the product's own driver refuses it here: %v\nUnmeasurable is inconclusive, never clean.",
			fn, file, line, stmt, qerr)
	}
	defer func() { _ = rows.Close() }()
	cols, cerr := rows.Columns()
	if cerr != nil {
		t.Fatalf("G-CELL-b INCONCLUSIVE: %s (%s:%d) — reading %q's column list: %v", fn, file, line, stmt, cerr)
	}
	return len(cols)
}

// bSelectList splits a statement's SELECT list into its expressions, depth-aware so `COALESCE(MAX(seq),0)`
// is one expression and not two. A PRAGMA yields as many computed expressions as it has columns, and that
// number is MEASURED — see bPragmaArity.
func bSelectList(t *testing.T, fn, file string, line int, stmt string) []string {
	t.Helper()
	u := strings.ToUpper(stmt)
	if strings.HasPrefix(u, "PRAGMA") {
		// Each one is `<pragma>`, which bColumnRef does not match, so every destination of a pragma is
		// COMPUTED and outside this gate's perimeter — as PART 2's header says of a pragma in a SELECT list.
		// What changes here is only HOW MANY of them there are, which is the join's self-check and not the
		// verdict.
		out := make([]string, bPragmaArity(t, fn, file, line, stmt))
		for i := range out {
			out[i] = "<pragma>"
		}
		return out
	}
	body := strings.TrimSpace(stmt[len("SELECT"):])
	if strings.HasPrefix(strings.ToUpper(body), "DISTINCT ") {
		body = strings.TrimSpace(body[len("DISTINCT"):])
	}
	// The top-level FROM ends the select list. Depth-aware: a FROM inside a sub-select is not this one.
	depth, end := 0, -1
	ub := strings.ToUpper(body)
	for i := 0; i < len(body); i++ {
		switch body[i] {
		case '(':
			depth++
		case ')':
			depth--
		}
		if depth == 0 && i+4 <= len(ub) && ub[i:i+4] == "FROM" &&
			(i == 0 || !bIdentByte(ub[i-1])) && (i+4 == len(ub) || !bIdentByte(ub[i+4])) {
			end = i
			break
		}
	}
	if end < 0 {
		t.Fatalf("G-CELL-b INCONCLUSIVE: %s (%s:%d) — the census cannot find a top-level FROM in the SQL it\n"+
			"joined to this Scan, so it cannot delimit the select list:\n  %s", fn, file, line, truncate(stmt, 300))
	}
	list := body[:end]

	var out []string
	depth, start := 0, 0
	for i := 0; i < len(list); i++ {
		switch list[i] {
		case '(':
			depth++
		case ')':
			depth--
		case ',':
			if depth == 0 {
				out = append(out, bCleanSelectExpr(list[start:i]))
				start = i + 1
			}
		}
	}
	out = append(out, bCleanSelectExpr(list[start:]))
	return out
}

func bIdentByte(c byte) bool {
	return c == '_' || (c >= '0' && c <= '9') || (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z')
}

// bCleanSelectExpr normalises one select-list entry: whitespace collapsed (the product's SQL is
// multi-line), and an `AS alias` suffix removed so the EXPRESSION is what gets classified.
func bCleanSelectExpr(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if idx := strings.Index(strings.ToUpper(s), " AS "); idx >= 0 {
		s = strings.TrimSpace(s[:idx])
	}
	return strings.TrimSpace(s)
}

// bLocalTypes collects the declared types of everything a Scan destination can name inside a function:
// local `var` declarations, the short form where the type is written down, AND the function's named
// PARAMETERS and named RESULTS.
//
// The last two are not decoration. `readAnchorFrom(…) (count int64, tailHash string, …)` scans straight
// into its own named results; a resolver that only knows about `var` reports that destination unresolvable
// — and CLAUSE 4 would then hard-stop on `tailHash`, which is a `string`, i.e. the safest destination there
// is. A gate loud about the correct code is a gate that gets switched off.
func bLocalTypes(fn *ast.FuncDecl) map[string]string {
	out := map[string]string{}
	addFields := func(fl *ast.FieldList) {
		if fl == nil {
			return
		}
		for _, f := range fl.List {
			for _, name := range f.Names {
				out[name.Name] = typeString(f.Type)
			}
		}
	}
	addFields(fn.Recv)
	addFields(fn.Type.Params)
	addFields(fn.Type.Results)

	ast.Inspect(fn, func(n ast.Node) bool {
		switch s := n.(type) {
		case *ast.DeclStmt:
			gd, ok := s.Decl.(*ast.GenDecl)
			if !ok {
				return true
			}
			for _, spec := range gd.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok || vs.Type == nil {
					continue
				}
				for _, name := range vs.Names {
					out[name.Name] = typeString(vs.Type)
				}
			}
		case *ast.AssignStmt:
			if s.Tok != token.DEFINE || len(s.Lhs) != len(s.Rhs) {
				return true
			}
			for i, lhs := range s.Lhs {
				id, ok := lhs.(*ast.Ident)
				if !ok {
					continue
				}
				if cl, ok := s.Rhs[i].(*ast.CompositeLit); ok && cl.Type != nil {
					out[id.Name] = typeString(cl.Type)
				}
			}
		}
		return true
	})
	return out
}

// bResolveType resolves `start`, `c.ID`, `r.seq`, `c.Locator.Start` to a type name, or "" when it cannot.
func bResolveType(expr string, locals map[string]string, fields map[string]map[string]string) string {
	parts := strings.Split(expr, ".")
	typ, ok := locals[parts[0]]
	if !ok {
		return ""
	}
	for _, field := range parts[1:] {
		base := strings.TrimPrefix(strings.TrimPrefix(typ, "*"), "[]")
		m, ok := fields[base]
		if !ok {
			return ""
		}
		typ, ok = m[field]
		if !ok {
			return ""
		}
	}
	return typ
}
