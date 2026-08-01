//go:build gate

// Gate G-KSP-b — A PERIMETER DRAWN AROUND A KIND OF VALUE IS BLIND TO THE SAME BYTES IN ANOTHER ROLE.
//
// OPEN-FINDINGS `24SPILL-P7` (LOW on reach — mechanism CERTAIN and measured, trigger UNPROVEN in the
// field; prover pass 82; **OPEN · BUILDER, gate first: REVIEWER**). `gates/knowledge-spill/CONTRACT.md` §6
// is the specification and records why a second gate joins a frozen unit.
//
// THE FINDING IN ONE SENTENCE. Round b51 fixed `24SPILL-P4` by withholding the chunk's IDENTITY from the
// corpus read path's errors, and wrote down its reason for not withholding the CAUSE: *"that half is
// product-fixed text from the driver"*. It is not. `database/sql` composes the OFFENDING COLUMN VALUE into
// a Scan error with `%q` whenever the destination is numeric — so a corpus cell that is not an integer is
// rendered verbatim into an error, on the same channel, in the same line as the withheld identity.
//
// WHY THIS IS A DIFFERENT GATE AND NOT A WIDENING OF `G-KSP-a`. `G-KSP-a` asks *does the error name the
// CHUNK?* — it harvests the identifiers the product returned and searches for those. **A gate that asserts
// "the IDENTITY is absent" is satisfied by a line that discloses a CELL.** The fix's predicate and the
// property's predicate are not the same predicate, and no amount of care inside `G-KSP-a` would have made
// them the same. So the perimeter is redrawn here around **where a byte CAME FROM** rather than around the
// slot it occupies in a message.
//
// AND THE CLASS IS WIDER THAN THE FUNCTION b51 FIXED. `Retrieve`'s OWN main scan fails one frame earlier
// than `chunkSources`, before any withholding type is in scope at all. This gate reaches both by asking
// the same ordinary question of a store whose cells have been poisoned one at a time.
package knowledgespill

import (
	"context"
	"database/sql"
	"encoding/hex"
	"fmt"
	"strings"
	"testing"

	"superconductor/services/knowledge"
)

// cellCanary is shaped like CORPUS CONTENT, because that is what it stands for: a locator column whose
// value came out of the operator's documents rather than out of the product. It carries a document path,
// which is the class `24SPILL-P1` is about.
const cellCanary = "KSP-B-CELL-CANARY-/missions/sandpiper/CLASSIFIED-annex-B-9d41ce07.pdf"

func disclosesCell(s string) (bool, string) {
	if strings.Contains(s, cellCanary) {
		return true, "verbatim"
	}
	h := hex.EncodeToString([]byte(cellCanary))
	if strings.Contains(s, h) {
		return true, "hex"
	}
	if strings.Contains(s, strings.ToUpper(h)) {
		return true, "HEX"
	}
	return false, ""
}

// ⚠️ THIS GATE PLANTS, AND THE SIBLING DELIBERATELY DOES NOT. `G-KSP-a`'s contract §3 makes "the gate does
// not write a corpus row itself" a CLAUSE, because the identifier under test there has to be the one the
// product composes. Here the value under test is a CELL, and there is no exported corpus write path on
// `Store` at all — ingestion writes the file directly. So the gate takes the privilege ingestion has, and
// that is the honest description of the plant rather than a hole in it: `ingestion/corpus.py` annotates
// `loc_start: int` on a dataclass, **Python does not enforce annotations at runtime**, and nothing between
// the extractor and the INSERT checks the type. The prover said the same in the row: the poisoned row was
// written directly, and the field trigger — the paginated/OCR (Docling) locator, which `docs/02` L2.4
// marks LIVE and the suite exercises least — is NOT reproduced. THE ROW IS GRADED LOW ON REACH AND THIS
// GATE DOES NOT INFLATE IT. What it asserts is the mechanism, which is certain.
type poisoned struct {
	table, column string
}

func TestGKSPb_NoErrorFromTheCorpusReadPathEmbedsACorpusCell(t *testing.T) {
	golden := ingestFixture(t)

	// --- CONTROL 1: THE PRODUCT'S OWN CLEAN PATH HOLDS. -------------------------------------------
	base := openStore(t, copyStore(t, golden, "cellbaseline"))
	chunks, err := base.Retrieve(context.Background(), knowledge.RetrieveQuery{Text: probeTerm, TopK: 5})
	_ = base.Close()
	if err != nil {
		t.Fatalf("G-KSP-b INCONCLUSIVE: the ORDINARY ask failed before any cell was poisoned: %v", err)
	}
	if len(chunks) == 0 {
		t.Fatalf("G-KSP-b INCONCLUSIVE: the ordinary ask for %q returned NO chunks, so the poisoned cells\n"+
			"below are not on the path under test.", probeTerm)
	}

	// --- THE TARGETS ARE DISCOVERED, NEVER NAMED (r47). -------------------------------------------
	//
	// Every INTEGER-declared column of every table the PRODUCT created. Naming `loc_start` would make this
	// gate a restatement of today's schema, green the day a column is renamed or a fourth locator field
	// arrives — which is the specific way an after-the-code gate fails.
	targets := integerColumns(t, golden)
	if len(targets) == 0 {
		t.Fatalf("G-KSP-b INCONCLUSIVE: the product's store declares no INTEGER columns, so there is no cell\n" +
			"whose contents could be composed into a conversion error and nothing to inject.")
	}

	type outcome struct {
		target        poisoned
		phase, text   string
		planted, seen bool
		leaked        bool
		how           string
	}
	var outcomes []outcome
	errored, planted := 0, 0

	for _, tgt := range targets {
		path := copyStore(t, golden, tgt.table+"."+tgt.column)
		n, perr := poisonColumn(path, tgt, cellCanary)
		if perr != nil || n == 0 {
			// Not injectable (a shadow table sqlite refuses to update, a table with no rows). Reported,
			// never silently skipped: a cell that could not be poisoned is a cell this gate says nothing
			// about, in either direction.
			why := "no rows"
			if perr != nil {
				why = perr.Error()
			}
			outcomes = append(outcomes, outcome{target: tgt, phase: "not injectable", text: why})
			continue
		}
		planted++

		// --- CONTROL 2, PER CELL: THE POISON IS REALLY IN THE FILE. -------------------------------
		//
		// Asked of the FILE, not of the absence of an error from the UPDATE. Everything below is an
		// absence, and an absence over a store that never held the canary is true and worthless.
		seen := columnHoldsCanary(path, tgt, cellCanary)

		phase, text := "clean", ""
		s, oerr := knowledge.Open(path)
		if oerr != nil {
			phase, text = "Open", oerr.Error()
		} else {
			_, rerr := s.Retrieve(context.Background(), knowledge.RetrieveQuery{Text: probeTerm, TopK: 5})
			if rerr != nil {
				phase, text = "Retrieve", rerr.Error()
			}
			_ = s.Close()
		}
		if phase != "clean" {
			errored++
		}
		leaked, how := disclosesCell(text)
		outcomes = append(outcomes, outcome{tgt, phase, text, true, seen, leaked, how})
	}

	// --- THE MATRIX IS PRINTED, PASS OR FAIL (r37). -----------------------------------------------
	var matrix strings.Builder
	for _, o := range outcomes {
		mark := "clean"
		if o.leaked {
			mark = "***DISCLOSES THE CELL*** (" + o.how + ")"
		}
		fmt.Fprintf(&matrix, "  %-24s %-12s planted=%-5v in-file=%-5v -> %-14s %s\n      %s\n",
			o.target.table, o.target.column, o.planted, o.seen, o.phase, mark, truncate(o.text, 220))
	}
	t.Logf("G-KSP-b MATRIX — one INTEGER cell replaced by a corpus-shaped string per row, same ordinary ask\n"+
		"%d columns discovered, %d poisoned, %d produced an error from the product\n%s",
		len(targets), planted, errored, matrix.String())

	// --- ANTI-VACUITY 1: SOMETHING MUST HAVE BEEN PLANTED, AND IT MUST HAVE REACHED THE FILE. ------
	reached := 0
	for _, o := range outcomes {
		if o.planted && o.seen {
			reached++
		}
	}
	if reached == 0 {
		t.Fatalf("G-KSP-b INCONCLUSIVE: no poisoned cell was readable back out of the store file. Either the\n"+
			"injection did not land or the verification is wrong; either way every clean verdict above is a\n"+
			"fact about this harness and not about the product.\n%s", matrix.String())
	}

	// --- ANTI-VACUITY 2: A FAMILY THAT NEVER FAILED PROVES NOTHING ABOUT FAILURE MESSAGES. ---------
	if errored == 0 {
		t.Fatalf("G-KSP-b INCONCLUSIVE: poisoning every one of the product's %d INTEGER columns produced not one\n"+
			"error from Open or Retrieve. This gate asserts a property of error TEXT; with no errors it\n"+
			"asserted nothing while reporting clean.\n%s", len(targets), matrix.String())
	}

	var leaks []outcome
	for _, o := range outcomes {
		if o.leaked {
			leaks = append(leaks, o)
		}
	}
	if len(leaks) == 0 {
		return
	}

	var b strings.Builder
	for _, l := range leaks {
		fmt.Fprintf(&b, "  poisoning %s.%s -> error from %s disclosed the cell %s:\n      %s\n",
			l.target.table, l.target.column, l.phase, l.how, truncate(l.text, 400))
	}
	t.Errorf("G-KSP-b FAILED (24SPILL-P7): AN ERROR RETURNED BY THE CORPUS READ PATH EMBEDS THE CONTENTS OF A\n"+
		"CORPUS CELL, IN %d OF %d POISONED COLUMNS.\n\n%s\n"+
		"WHERE IT GOES, WHICH IS THE SAME CHANNEL AS EVERY OTHER MEMBER OF THIS FAMILY. `cmd/scd` logs the\n"+
		"errors of this path whole; `cmd/superd` hands `cmd/scd` fd 1 and fd 2 pointing at `runDir/target.log`.\n"+
		"Plaintext, mode 0644, on the volume that carries the sealed store and OUTSIDE it, surviving a\n"+
		"completed and honest zeroize.\n\n"+
		"⚠️ THE FIX b51 SHIPPED IS WORKING PERFECTLY AND STANDING NEXT TO THIS. On the path b51 repaired, the\n"+
		"withheld identity and the disclosed cell appear IN THE SAME LINE: the chunk's id renders as\n"+
		"\"[mission-derived value withheld (24SPILL-P1): … handle=…]\" and the driver's conversion error renders\n"+
		"the offending column value with %%q, three words later. Nothing is broken about the withholding. The\n"+
		"PERIMETER is drawn around the wrong thing.\n\n"+
		"AND THE STATED REASON FOR NOT WITHHOLDING THE CAUSE IS MEASURABLY FALSE. `corpusReadError.Unwrap`'s\n"+
		"comment says the cause is \"product-fixed text from the driver\". `database/sql`'s convertAssign\n"+
		"composes the OFFENDING VALUE into a Scan error with %%q whenever the destination is numeric, and the\n"+
		"corpus's locator columns are INTEGER-declared while SQLite stores whatever was written to them. The\n"+
		"cause is product-fixed text WITH A CORPUS CELL INSIDE IT.\n\n"+
		"THE CLASS IS WIDER THAN THE FUNCTION THAT WAS FIXED. `Retrieve`'s own main scan fails one frame\n"+
		"EARLIER than the per-source read, before any withholding type is in scope, so `corpusReadError`\n"+
		"cannot help it and there is no withholding on that path at all.\n\n"+
		"REACH, STATED HONESTLY AND NOT INFLATED. This needs a non-integer in a locator column. Nothing\n"+
		"between the extractor and the INSERT enforces the type — `ingestion/corpus.py` annotates\n"+
		"`loc_start: int` on a dataclass and Python does not enforce annotations at runtime — and the path\n"+
		"least likely to yield clean integers is the paginated/OCR (Docling) locator, which `docs/02` L2.4\n"+
		"marks LIVE and the suite exercises least. NO INGEST HAS BEEN MEASURED PRODUCING ONE. The row is\n"+
		"graded LOW on reach for exactly that reason and this gate does not argue with the grade; what it\n"+
		"asserts is the mechanism, which is certain and reproduced above.\n\n"+
		"WHY `G-KSP-a` IS GREEN OVER THIS. It drives 16 faults and asks whether the error names the CHUNK,\n"+
		"searching for identifiers harvested from the ordinary ask. A gate that asserts an IDENTITY is absent\n"+
		"is satisfied by a line that discloses a CELL. Two predicates, one channel — which is why this is a\n"+
		"second gate rather than a widening of the first.\n\n"+
		"WHAT THIS GATE DOES NOT DECIDE. It names no mechanism, no table, no column and no error string. An\n"+
		"error reduced to its SHAPE — which column, what type was expected, what class of cause — is green\n"+
		"here, and so is one withheld whole. What is not green is a byte that came out of the operator's\n"+
		"documents arriving on the durable channel in any role at all.\n\n"+
		"⚠️ THE CONTROL MUST STAY GREEN THROUGH THE FIX. The ordinary ask still has to return chunks and\n"+
		"their citations; making errors clean by making the read path silent, or by dropping the cause, reds\n"+
		"this gate's own anti-vacuity clauses rather than greening it.",
		len(leaks), planted, b.String())
}

// =============================================================================
// Harness. (ingestFixture, openStore, copyStore, repoRoot and truncate are shared with G-KSP-a.)
// =============================================================================

// integerColumns asks the store file which columns the PRODUCT declared INTEGER. Nothing here names a
// table or a column.
func integerColumns(t *testing.T, path string) []poisoned {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatalf("G-KSP-b INCONCLUSIVE: raw open of the store file: %v", err)
	}
	defer func() { _ = db.Close() }()

	rows, err := db.Query(
		`SELECT m.name, i.name, i.type FROM sqlite_master m JOIN pragma_table_info(m.name) i
		  WHERE m.type = 'table' AND m.name NOT LIKE 'sqlite_%' ORDER BY m.name, i.cid`)
	if err != nil {
		t.Fatalf("G-KSP-b INCONCLUSIVE: enumerating the store's columns: %v", err)
	}
	defer func() { _ = rows.Close() }()

	var out []poisoned
	for rows.Next() {
		var table, column, decl string
		if err := rows.Scan(&table, &column, &decl); err != nil {
			t.Fatalf("G-KSP-b INCONCLUSIVE: scanning pragma_table_info: %v", err)
		}
		if strings.Contains(strings.ToUpper(decl), "INT") {
			out = append(out, poisoned{table, column})
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("G-KSP-b INCONCLUSIVE: reading the store's columns: %v", err)
	}
	return out
}

// poisonColumn writes a corpus-shaped string into every row of one INTEGER-declared column, and reports
// how many rows it changed. SQLite stores what it is given; the declared type is an affinity, not a
// constraint, which is the whole mechanism under test.
func poisonColumn(path string, tgt poisoned, value string) (int64, error) {
	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		return 0, err
	}
	defer func() { _ = db.Close() }()
	res, err := db.Exec(`UPDATE "`+tgt.table+`" SET "`+tgt.column+`" = ?`, value)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// columnHoldsCanary asks the FILE whether the poison is really there, rather than trusting that the UPDATE
// reported success. A check-then-use must ask the same OBJECT, not the same NAME.
func columnHoldsCanary(path string, tgt poisoned, value string) bool {
	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		return false
	}
	defer func() { _ = db.Close() }()
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM "`+tgt.table+`" WHERE "`+tgt.column+`" = ?`, value).Scan(&n); err != nil {
		return false
	}
	return n > 0
}
