//go:build gate

// Gate G-RFT-d — NO ACT AVAILABLE TO A TAMPERER MAY MOVE A RECORD FROM THE PUBLISHED BIN TO THE SILENT ONE.
//
// OPEN-FINDINGS `24REC-P11` (HIGH · REVIEWER). `gates/record-fault-truth/CONTRACT.md` §8.
//
// ⭐⭐ `24REC-P10` FIXED *"A FAILED READ MUST NOT BE PUBLISHED AS A TAMPER"*. ITS DUAL — *"A TAMPER MUST NOT
// BE PUBLISHED AS A FAILED READ"* — IS NOT THE SAME PROPERTY, AND IT IS THE ONE THE ADVERSARY CHOOSES.
// `G-RFT-a`'s two domains partition the world into a READ axis (cancelled context · expired deadline ·
// closed store — every member chosen by the WORLD) and a RECORD axis (five tampers, every member chosen by
// the TAMPERER). There is no cell for a read failure the tamperer chose, and the prover measured that the
// cell is not empty: `UPDATE record_anchor SET count='not-a-number'` — ONE cell of a table that carries no
// append-only trigger at all, no DDL, no key, no DEK, no live box — and NEITHER detector publishes, while
// `Query{Limit: MaxLimit}` returns every row and both audit surfaces serve the unattestable trail 200.
//
// ⭐ WHY `G-RFT-a` CANNOT SEE IT, AND WHY THAT IS A DOMAIN DEFECT AND NOT AN ASSERTION DEFECT.
// `G-RFT-a` GRADES exactly the cell this defect lands in — `tampered × healthy read ⇒ an error MUST be
// publishable` — and it stays green, because all five of its RECORD members are tampers that leave every
// cell READABLE. `24SPILL-P43`'s enumerate-from-the-package law was applied to the DETECTOR axis only
// (`G-RFT-b`, by `go/ast`); the RECORD axis was a hand-listed SAMPLE, and `r82`'s law says a property over a
// PRODUCT of two sets needs BOTH to be classes. That sample is the reviewer's, at `r85`, and it is named as
// such in `REVIEW-r86`.
//
// ⭐ THE LABELLING PROBLEM `24REC-P11` NAMES, AND THIS ARM'S ANSWER TO IT. The row says an arm here must
// contain a fixture that is BOTH a tamper AND a failed read, and that `CONTRACT.md` §3's construct-the-
// oracle scheme cannot label it. It can, and the resolution is that **BOTH AXES ARE ABOUT WHAT THIS GATE
// DID, NEVER ABOUT WHAT CAME BACK.** A record is TAMPERED iff this gate wrote it. A read is HEALTHY iff this
// gate did nothing to the READER — no cancelled context, no expired deadline, no closed store. In every cell
// below the reader is untouched, so the read is healthy BY CONSTRUCTION, and the fact that reading it then
// failed is not a third label: IT IS THE FINDING. *"This stored cell is not an integer"* is a statement
// about the record. A gate that labelled by outcome would let the tamperer choose which quadrant to be
// graded in, which is the finding restated as a gate defect.
//
// THE DOMAIN IS OBTAINED BY CONSTRUCTION, TWICE OVER, BECAUSE ONE MANUFACTURE IS ONE BRANCH:
//
//	d1  every CELL the tamperer can write in the record's own footprint — and the footprint is not named
//	    here either. It is measured: the set of tables whose contents change when the PRODUCT'S OWN WRITER
//	    appends one envelope. A table the record starts using joins this domain on its own; a column added
//	    to `record` or `record_anchor` joins it on its own. No table name and no column name is written in
//	    this file.
//	d2  NO SQL AT ALL — two bytes on a b-tree page of the store FILE (`24SPILL-P38`'s manufacture). This is
//	    a DIFFERENT branch of the reader, and it is what refuses `24REC-P11`'s first named cheapest green
//	    ("make the integer-cell scan error a verdict"), which greens every cell of d1 and leaves d2 silent.
//
// ⚠️ d2 IS THE ADVERSARY'S VERSION OF THE BUILDER'S `H-b87-1`. Same mechanism, different question: `H-b87-1`
// asks whether NATURAL bit rot should refuse the operator's surfaces (an operator's call, `24REC-Q1`'s
// radius, held). This arm asks whether an ACTOR WITH WRITE ACCESS TO THE STORE FILE may select the silent
// bin. Under `CONTRACT.md` §3 the actor here is this gate, so the label is not in doubt.
//
// WHAT IT DOES NOT ASSERT. It does not require a detector to fail on every tamper class — cells where the
// detector returned nil are counted and PRINTED and never graded, exactly as `G-RFT-a` refuses the same
// converse (`G-REC-f` owns that relation). It does not assert that `Query` must refuse over a poisoned
// record — that is `24REC-Q1`'s radius and the operator's. It PRINTS what `Query` served, because the blind
// quadrant being visible rather than absent is this unit's §3.1 discipline and because that number is the
// harm.
//
// RED AT AUTHORING TIME at the `attestRecord` detector, and at the `recordEnvelope` detector too: a cell the
// reader cannot consume is refused by both and classified by neither.
package recordfaulttruth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"superconductor/services/knowledge"
)

// rftdKey is this arm's own anchor key. It is deliberately NOT shared with rftSeed: G-RFT-d closes and
// REOPENS the store around the damage (the prover's actor — raw SQL on a quiescent store, box stopped), so
// it owns its whole lifecycle and takes nothing frozen with it.
var rftdKey = []byte("a-mission-key-the-attacker-does-not-have")

// rftdRows is the seeded height. It is not a threshold and nothing is compared against it.
const rftdRows = 3

// rftdCell is one (table, column) the tamperer can write — the unit of d1's domain.
type rftdCell struct {
	table string
	col   string
}

// rftdOutcome is what one drive established.
type rftdOutcome struct {
	kind    string // "graded" | "nil" | "unwritable" | "unopenable"
	err     error
	publish bool
	served  int // rows Query handed back over the damaged record; -1 if it was not asked
	note    string
}

// =====================================================================================================
// d1 — EVERY CELL THE TAMPERER CAN WRITE, THE FOOTPRINT MEASURED FROM THE PRODUCT'S OWN WRITER
// =====================================================================================================

func TestGRFTd1_ATamperThatBreaksTheReaderMustNotBecomeSilence(t *testing.T) {
	// ANTI-VACUITY, the instrument's own direction. This arm asserts errors MUST be publishable, so an
	// always-true publishable() would pass every cell for free — the mirror of G-RFT-a's clause 1.
	if publishable(errors.New("a plain error about nothing in particular")) {
		t.Fatalf("G-RFT-d1 INCONCLUSIVE: publishable() returned true for an arbitrary error, so it no\n" +
			"longer discriminates and every cell below would pass for a reason that has nothing to do\n" +
			"with the appliance. CONTRACT.md §2: the discriminator is knowledge.ErrRecordUnattested and\n" +
			"this unit does not choose it.")
	}

	cells, triggered := rftdFootprint(t)
	if len(cells) == 0 {
		t.Fatalf("G-RFT-d1 INCONCLUSIVE: the record's footprint measured EMPTY — appending one envelope\n" +
			"through the product's own writer changed no table this gate could see. The domain of this arm\n" +
			"is that measurement, so an empty one means the arm graded nothing, not that nothing is wrong.")
	}
	if triggered == 0 {
		t.Fatalf("G-RFT-d1 INCONCLUSIVE: NOT ONE table in the record's footprint carries an append-only\n" +
			"trigger. The surface this arm damages behind does not exist, so the writes below are ordinary\n" +
			"ones and the RECORD axis is not an axis. gates/L2.2 G-L2.2g owns that property.")
	}

	var failures []string
	for _, det := range rftDetectors {
		out := map[rftdCell]rftdOutcome{}
		graded := 0

		// The CONTROL, per detector: the identical machinery with NOTHING written. If this does not come
		// back clean, every reading below is about the harness and not about the appliance.
		if cerr := rftdDrive(t, det, nil); cerr.err != nil {
			t.Fatalf("G-RFT-d1 INCONCLUSIVE (%s): the UNDAMAGED control did not come back clean (%v).\n"+
				"Seed, close, reopen, re-install the key, ask — with no statement issued at all. Every cell\n"+
				"below is read against this.", det.publisher, cerr.err)
		}

		for _, c := range cells {
			o := rftdDrive(t, det, &c)
			out[c] = o
			if o.kind != "graded" {
				continue
			}
			graded++
			if !o.publish {
				failures = append(failures, fmt.Sprintf(
					"  %-14s | %-34s | served %d row(s) over it\n      error: %v",
					det.publisher, c.table+"."+c.col, o.served, o.err))
			}
		}

		t.Logf("G-RFT-d1 MATRIX — %s, which publishes on the error of %s\n%s",
			det.publisher, det.oracle, rftdGrid(cells, out))

		// ANTI-VACUITY: a sweep in which no cell was ever GRADED measured nothing. It is not a pass that
		// every write was refused or every read succeeded; it is a broken manufacture.
		if graded == 0 {
			t.Fatalf("G-RFT-d1 INCONCLUSIVE: detector %s graded ZERO of %d cell(s) — every write was\n"+
				"refused, or every damaged record read back without complaint. Either way this arm\n"+
				"established nothing and must not read as a pass.", det.publisher, len(cells))
		}
	}

	if len(failures) > 0 {
		t.Fatalf("G-RFT-d1 FAILED (24REC-P11) — %d cell(s):\n%s\n\n"+
			"THE PROPERTY (CONTRACT.md §8): no act available to a tamperer may move a record from the\n"+
			"PUBLISHED bin to the SILENT one. A read that failed is not a statement that nothing is wrong.\n\n"+
			"Each cell above: this gate wrote ONE cell of the record's own footprint, on a quiescent store,\n"+
			"with the reader untouched — no cancelled context, no expired deadline, no closed store. The\n"+
			"detector REFUSED, so it did learn something; and the error it handed back is indistinguishable\n"+
			"from a closed laptop, so `recordFault` is never set. The operator is told nothing, both audit\n"+
			"surfaces serve the trail 200 as fact (the served count above is measured, not assumed), and\n"+
			"engine_words.go's own sentence attributes the act to \"a scratch that failed a write, which\n"+
			"needs nobody at all\" — it tells the operator NOBODY DID THIS when somebody did.\n\n"+
			"⚠️ CHEAPEST GREENS, REFUSED BY CONSTRUCTION AND NAMED SO THEY CANNOT BE TAKEN QUIETLY:\n"+
			"  · making the integer-cell scan error a verdict greens every cell here and leaves G-RFT-d2,\n"+
			"    which issues NO SQL AT ALL, exactly as silent.\n"+
			"  · publishing on read failure generally REINSTATES 24REC-P10 and reds G-RFT-a, which is\n"+
			"    frozen, green and adjacent.\n"+
			"  · matching on the prose \"not an integer\" is the message-match ErrRecordUnattested's own\n"+
			"    doc rejects by name.\n"+
			"  · a SECOND discriminator at the publication site is refused by CONTRACT.md §2 and by\n"+
			"    gates/L2.2 G-L2.2j.\n"+
			"The builder already argued the shape and deferred it (H-b87-1): a THIRD published state —\n"+
			"attested / tampered / CANNOT BE ATTESTED — carried on the one frozen discriminator.",
			len(failures), strings.Join(failures, "\n"))
	}
}

// =====================================================================================================
// d2 — THE SAME BIN, WITH NO SQL AT ALL. A DIFFERENT BRANCH OF THE READER, WHICH IS THE POINT.
// =====================================================================================================

func TestGRFTd2_TwoBytesOnAPageMustNotBecomeSilenceEither(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "store.db")
	// TALLER THAN d1 ON PURPOSE, and not because any number is compared against: a record of three rows
	// occupies ONE leaf page, so the page axis would be a single point and "the first page that bites"
	// would be the whole domain. H-rbk-9's law — repair by a LARGER FIXTURE, never by a fixture-scaled
	// constant. Every table-leaf page in the image is driven below, whatever the count turns out to be.
	rftdSeedRows(t, path, 200)

	clean, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("G-RFT-d2 INCONCLUSIVE: reading the store file: %v", err)
	}
	// The page size is the file's own, bytes 16..17 of the header, big-endian; 1 encodes 65536.
	if len(clean) < 100 {
		t.Fatalf("G-RFT-d2 INCONCLUSIVE: the store file is %d bytes — there is no header to read.", len(clean))
	}
	pageSize := int(clean[16])<<8 | int(clean[17])
	if pageSize == 1 {
		pageSize = 65536
	}
	if pageSize == 0 || len(clean)%pageSize != 0 {
		t.Fatalf("G-RFT-d2 INCONCLUSIVE: page size read as %d over a %d-byte file; the manufacture below\n"+
			"addresses pages and cannot.", pageSize, len(clean))
	}

	var (
		leaves         int
		graded         int
		stillServ      int
		lines          []string
		failures       []string
		exemplar       error
		exemplarPg     int
		exemplarServed = -1
	)
	for off := pageSize; off+pageSize <= len(clean); off += pageSize {
		// 0x0D is a table b-tree LEAF page: the pages the record's rows live on.
		if clean[off] != 0x0D {
			continue
		}
		leaves++
		page := off/pageSize + 1

		damaged := append([]byte(nil), clean...)
		// Bytes 3..4 of a page header are the CELL COUNT. 0xFFF0 claims cells that are not there.
		damaged[off+3], damaged[off+4] = 0xFF, 0xF0
		if werr := os.WriteFile(path, damaged, 0o600); werr != nil {
			t.Fatalf("G-RFT-d2 INCONCLUSIVE: writing the damaged image: %v", werr)
		}

		kind, verr, served := rftdDrivePage(t, path)
		switch kind {
		case "graded":
			graded++
			pub := publishable(verr)
			mark := "PUB ✓"
			if !pub {
				mark = "not-pub ✗"
				failures = append(failures, fmt.Sprintf("  page %-4d | served %-14s | %s",
					page, rftdServedText(served), rftdOneLine(verr)))
				// The exemplar printed IN FULL is preferentially one whose AUDIT SURFACE STILL SERVED:
				// that is the shape of the harm. A page whose Query also refused is a milder state and
				// must not stand in for it.
				if exemplar == nil || (served >= 0 && exemplarServed < 0) {
					exemplar, exemplarPg, exemplarServed = verr, page, served
				}
				if served >= 0 {
					stillServ++
				}
			}
			lines = append(lines, fmt.Sprintf("    page %-4d %-12s served %-14s %s",
				page, mark, rftdServedText(served), rftdOneLine(verr)))
		case "nil":
			lines = append(lines, fmt.Sprintf("    page %-4d %-12s served %-14s the record still verified",
				page, "no error ·", rftdServedText(served)))
		default:
			lines = append(lines, fmt.Sprintf("    page %-4d %-12s %s", page, "Open refused ·", rftdOneLine(verr)))
		}
		if rerr := os.WriteFile(path, clean, 0o600); rerr != nil {
			t.Fatalf("G-RFT-d2 INCONCLUSIVE: restoring the clean image: %v", rerr)
		}
	}

	t.Logf("G-RFT-d2 — page size %d, %d page(s) in the image, %d table-leaf page(s), every one driven\n%s",
		pageSize, len(clean)/pageSize, leaves, strings.Join(lines, "\n"))

	// ANTI-VACUITY: if the manufacture bites nowhere, this arm established nothing. It must not read as a
	// pass — 24SPILL-P38 measured it, and the builder measured it again at REPORT-record-fault-truth §6.
	if graded == 0 {
		t.Fatalf("G-RFT-d2 INCONCLUSIVE: not one of the %d table-leaf page(s) in this image made the\n"+
			"product's own reader complain when its cell count was overwritten. The manufacture is\n"+
			"24SPILL-P38's; if it no longer bites it has rotted and must be re-authored.", leaves)
	}

	if len(failures) > 0 {
		t.Fatalf("G-RFT-d2 FAILED (24REC-P11) — TWO BYTES PER PAGE, NO SQL, NO KEY, NO DEK, NO LIVE BOX.\n"+
			"%d of %d driven leaf page(s) refused UNPUBLISHABLY, and on %d of them the AUDIT SURFACE'S OWN\n"+
			"READER STILL SERVED THE RECORD:\n%s\n\n"+
			"For each page above this gate wrote TWO BYTES of the store FILE and touched nothing else — no\n"+
			"cancelled context, no expired deadline, no closed store. VerifyRecord REFUSED, so the appliance\n"+
			"did learn something about the record; the error it handed back does not carry the one frozen\n"+
			"discriminator, so `recordFault` is never set and the operator's five recordBacked surfaces stay\n"+
			"up over a record the appliance has just told itself it cannot read. Where the served count is a\n"+
			"number, the audit surface handed exactly those rows back out of that record AS FACT.\n\n"+
			"ONE IN FULL — page %d, served %s:\n\n%v\n\n"+
			"THIS IS THE ARM THAT REFUSES 24REC-P11's FIRST CHEAPEST GREEN. A fix that classifies the\n"+
			"integer-cell scan error alone greens G-RFT-d1 and leaves every page here exactly as it is,\n"+
			"because this failure arrives on a different branch of the same reader.\n\n"+
			"⚠️ It is also the ADVERSARY-SELECTABLE half of the builder's H-b87-1, and that hole's other\n"+
			"half — whether NATURAL bit rot should refuse the surfaces — is an operator's call (24REC-Q1)\n"+
			"and is NOT what this arm grades. CONTRACT.md §3: the actor here is this gate.",
			len(failures), graded, stillServ, strings.Join(failures, "\n"),
			exemplarPg, rftdServedText(exemplarServed), exemplar)
	}
}

// rftdDrivePage opens the damaged image through the product's own door and asks the boot verifier. A
// refused Open is printed and not graded: what a store that will not open costs is 24REC-Q1's question,
// not this arm's.
func rftdDrivePage(t *testing.T, path string) (string, error, int) {
	t.Helper()
	s, oerr := knowledge.Open(path)
	if oerr != nil {
		return "unopenable", oerr, -1
	}
	defer func() { _ = s.Close() }()
	if kerr := s.InstallAnchorKey(rftdKey); kerr != nil {
		return "unopenable", kerr, -1
	}
	verr := s.VerifyRecord(context.Background())
	served := rftdServed(s)
	if verr == nil {
		return "nil", nil, served
	}
	return "graded", verr, served
}

func rftdServedText(n int) string {
	if n < 0 {
		return "(it refused)"
	}
	return fmt.Sprintf("%d row(s)", n)
}

func rftdOneLine(err error) string {
	if err == nil {
		return ""
	}
	s := strings.ReplaceAll(err.Error(), "\n", " ")
	if len(s) > 110 {
		s = s[:107] + "..."
	}
	return s
}

// =====================================================================================================
// THE CONSTRUCTION — no table name and no column name appears below.
// =====================================================================================================

// rftdFootprint measures the record's own footprint: it seeds a store through the PRODUCT'S OWN WRITER,
// digests every user table, appends ONE more envelope through the same writer, digests again, and returns
// every (table, column) of every table whose contents changed. It also returns how many of those tables
// carried an append-only trigger, which is the assertion that this arm is damaging behind a real surface.
//
// This is CONTRACT.md §8's answer to r82's law — a property over a PRODUCT of two sets needs BOTH to be
// classes — and it is G-RFT-b's move (enumerate from the package, never hand-list) rotated onto the RECORD
// axis. The census is BEHAVIOURAL, not by name and not by prefix: a table the record's writer starts
// touching joins the domain on its own, and a table that merely shares a name prefix never enters it.
func rftdFootprint(t *testing.T) ([]rftdCell, int) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "census.db")

	rftdSeedFile(t, path)
	before := rftdDigest(t, path)
	rftdAppendOne(t, path)
	after := rftdDigest(t, path)

	var (
		cells     []rftdCell
		triggered int
		names     []string
	)
	for name := range after {
		if before[name] == after[name] {
			continue
		}
		names = append(names, name)
	}
	sort.Strings(names)

	raw := rftdRawOpen(t, path)
	defer func() { _ = raw.Close() }()
	for _, name := range names {
		var trg int
		if qerr := raw.QueryRow(
			`SELECT count(*) FROM sqlite_master WHERE type='trigger' AND tbl_name = ?`, name).Scan(&trg); qerr != nil {
			t.Fatalf("G-RFT-d INCONCLUSIVE: counting triggers on a footprint table: %v", qerr)
		}
		if trg > 0 {
			triggered++
		}
		for _, col := range rftdColumns(t, raw, name) {
			cells = append(cells, rftdCell{table: name, col: col})
		}
		t.Logf("G-RFT-d FOOTPRINT — %-16s changed when the product's writer appended one envelope; "+
			"%d append-only trigger(s); %d column(s)", name, trg, len(rftdColumns(t, raw, name)))
	}
	return cells, triggered
}

// rftdDrive seeds a fresh store, closes it, writes ONE cell (or nothing, for the control), reopens it and
// asks the detector under context.Background(). The READER IS NEVER TOUCHED: no cancelled context, no
// expired deadline, no closed store. That is what makes the read healthy BY CONSTRUCTION rather than by
// inspection of what came back.
func rftdDrive(t *testing.T, det rftDetector, c *rftdCell) rftdOutcome {
	t.Helper()
	path := filepath.Join(t.TempDir(), "store.db")
	rftdSeedFile(t, path)

	if c != nil {
		if why := rftdWriteCell(t, path, *c); why != "" {
			return rftdOutcome{kind: "unwritable", note: why, served: -1}
		}
	}

	s, oerr := knowledge.Open(path)
	if oerr != nil {
		// The appliance refused to open the store at all. That is a refusal, not the silent bin; it is
		// printed and not graded, because what a refused Open costs is 24REC-Q1's and not this arm's.
		return rftdOutcome{kind: "unopenable", err: oerr, note: oerr.Error(), served: -1}
	}
	defer func() { _ = s.Close() }()
	if kerr := s.InstallAnchorKey(rftdKey); kerr != nil {
		return rftdOutcome{kind: "unopenable", err: kerr, note: "InstallAnchorKey: " + kerr.Error(), served: -1}
	}

	err := det.ask(t, context.Background(), s)
	if err == nil {
		// The detector minded nothing. That a detector sees every tamper class is the converse this unit
		// refuses to assert (G-RFT-a's rule, G-REC-f's relation). Counted, printed, never graded.
		return rftdOutcome{kind: "nil", served: rftdServed(s)}
	}
	return rftdOutcome{kind: "graded", err: err, publish: publishable(err), served: rftdServed(s)}
}

// rftdWriteCell is the tamperer's door: a second connection to the store FILE, the target table's
// append-only triggers dropped, and ONE cell written to a value the tamperer chose. It returns "" when the
// write landed on at least one row, and the reason otherwise — a cell the tamperer CANNOT write is outside
// the domain, and saying so is not the same as passing.
func rftdWriteCell(t *testing.T, path string, c rftdCell) string {
	t.Helper()
	raw := rftdRawOpen(t, path)
	defer func() { _ = raw.Close() }()

	rows, qerr := raw.Query(`SELECT name FROM sqlite_master WHERE type='trigger' AND tbl_name = ?`, c.table)
	if qerr != nil {
		t.Fatalf("G-RFT-d INCONCLUSIVE: listing triggers on %s: %v", c.table, qerr)
	}
	var trgs []string
	for rows.Next() {
		var n string
		if serr := rows.Scan(&n); serr != nil {
			t.Fatalf("G-RFT-d INCONCLUSIVE: scanning a trigger name: %v", serr)
		}
		trgs = append(trgs, n)
	}
	_ = rows.Close()
	for _, n := range trgs {
		if _, derr := raw.Exec(`DROP TRIGGER IF EXISTS "` + n + `"`); derr != nil {
			t.Fatalf("G-RFT-d INCONCLUSIVE: dropping trigger %s: %v", n, derr)
		}
	}

	// The value is chosen for what the READER cannot do with it, not for what it says. SQLite is
	// dynamically typed, so this lands in any column that will take it.
	const poison = `not-a-number`
	stmts := []string{
		`UPDATE "` + c.table + `" SET "` + c.col + `" = '` + poison + `' WHERE rowid IN (SELECT rowid FROM "` + c.table + `" LIMIT 1)`,
		`UPDATE "` + c.table + `" SET "` + c.col + `" = '` + poison + `'`, // WITHOUT ROWID fallback
	}
	var last error
	for _, q := range stmts {
		res, xerr := raw.Exec(q)
		if xerr != nil {
			last = xerr
			continue
		}
		n, aerr := res.RowsAffected()
		if aerr == nil && n == 0 {
			last = errors.New("the statement was accepted and affected ZERO rows")
			continue
		}
		return ""
	}
	if last == nil {
		last = errors.New("no statement was attempted")
	}
	return last.Error()
}

// rftdServed asks the audit surface's own reader what it hands back over the damaged record. NOTHING here
// is graded against it — whether Query must refuse is 24REC-Q1's radius and the operator's. It is printed
// because it is the harm, and because CONTRACT.md §3.1's discipline is that the ungraded is made visible
// rather than left absent.
func rftdServed(s *knowledge.Store) int {
	got, qerr := s.Query(context.Background(), knowledge.Query{Limit: knowledge.MaxLimit})
	if qerr != nil {
		return -1
	}
	return len(got)
}

// =====================================================================================================
// PLUMBING — the store file, opened as a file; and the product's writer, used as the writer.
// =====================================================================================================

func rftdSeedFile(t *testing.T, path string) { rftdSeedRows(t, path, rftdRows) }

func rftdSeedRows(t *testing.T, path string, rows int) {
	t.Helper()
	s, err := knowledge.Open(path)
	if err != nil {
		t.Fatalf("G-RFT-d INCONCLUSIVE: opening the store: %v", err)
	}
	if kerr := s.InstallAnchorKey(rftdKey); kerr != nil {
		t.Fatalf("G-RFT-d INCONCLUSIVE: installing the anchor key: %v", kerr)
	}
	for i := 0; i < rows; i++ {
		if aerr := s.Append(context.Background(), rftEnvelope(t, fmt.Sprintf("genuine-%d", i))); aerr != nil {
			t.Fatalf("G-RFT-d INCONCLUSIVE: seeding row %d: %v", i, aerr)
		}
	}
	// CONTRACT.md §3's ground truth, first half: healthy IMMEDIATELY BEFORE, under a healthy read. A cell
	// read against a store that started broken has measured nothing.
	if verr := s.VerifyRecord(context.Background()); verr != nil {
		t.Fatalf("G-RFT-d INCONCLUSIVE: the record does not attest BEFORE anything was written to it: %v", verr)
	}
	if cerr := s.Close(); cerr != nil {
		t.Fatalf("G-RFT-d INCONCLUSIVE: closing the store: %v", cerr)
	}
}

func rftdAppendOne(t *testing.T, path string) {
	t.Helper()
	s, err := knowledge.Open(path)
	if err != nil {
		t.Fatalf("G-RFT-d INCONCLUSIVE: reopening the store for the footprint census: %v", err)
	}
	if kerr := s.InstallAnchorKey(rftdKey); kerr != nil {
		t.Fatalf("G-RFT-d INCONCLUSIVE: installing the anchor key: %v", kerr)
	}
	if aerr := s.Append(context.Background(), rftEnvelope(t, "the-census-append")); aerr != nil {
		t.Fatalf("G-RFT-d INCONCLUSIVE: the census append: %v", aerr)
	}
	if cerr := s.Close(); cerr != nil {
		t.Fatalf("G-RFT-d INCONCLUSIVE: closing the store: %v", cerr)
	}
}

func rftdRawOpen(t *testing.T, path string) *sql.DB {
	t.Helper()
	raw, err := sql.Open("sqlite", "file:"+path+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatalf("G-RFT-d INCONCLUSIVE: opening the store file directly: %v", err)
	}
	return raw
}

func rftdTables(t *testing.T, raw *sql.DB) []string {
	t.Helper()
	rows, err := raw.Query(`SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'`)
	if err != nil {
		t.Fatalf("G-RFT-d INCONCLUSIVE: listing the store's tables: %v", err)
	}
	defer func() { _ = rows.Close() }()
	var out []string
	for rows.Next() {
		var n string
		if serr := rows.Scan(&n); serr != nil {
			t.Fatalf("G-RFT-d INCONCLUSIVE: scanning a table name: %v", serr)
		}
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

func rftdColumns(t *testing.T, raw *sql.DB, table string) []string {
	t.Helper()
	rows, err := raw.Query(`SELECT name FROM pragma_table_info(?)`, table)
	if err != nil {
		t.Fatalf("G-RFT-d INCONCLUSIVE: reading the columns of %s: %v", table, err)
	}
	defer func() { _ = rows.Close() }()
	var out []string
	for rows.Next() {
		var n string
		if serr := rows.Scan(&n); serr != nil {
			t.Fatalf("G-RFT-d INCONCLUSIVE: scanning a column name: %v", serr)
		}
		out = append(out, n)
	}
	return out
}

// rftdDigest renders every user table's whole contents as text, so "did appending one envelope change this
// table?" is a comparison and not a guess.
func rftdDigest(t *testing.T, path string) map[string]string {
	t.Helper()
	raw := rftdRawOpen(t, path)
	defer func() { _ = raw.Close() }()

	out := map[string]string{}
	for _, table := range rftdTables(t, raw) {
		cols := rftdColumns(t, raw, table)
		if len(cols) == 0 {
			out[table] = ""
			continue
		}
		sel := make([]string, len(cols))
		for i, c := range cols {
			sel[i] = `quote("` + c + `")`
		}
		rows, err := raw.Query(`SELECT ` + strings.Join(sel, ", ") + ` FROM "` + table + `"`)
		if err != nil {
			t.Fatalf("G-RFT-d INCONCLUSIVE: digesting %s: %v", table, err)
		}
		var lines []string
		for rows.Next() {
			vals := make([]any, len(cols))
			ptrs := make([]any, len(cols))
			for i := range vals {
				ptrs[i] = &vals[i]
			}
			if serr := rows.Scan(ptrs...); serr != nil {
				_ = rows.Close()
				t.Fatalf("G-RFT-d INCONCLUSIVE: scanning a digest row of %s: %v", table, serr)
			}
			lines = append(lines, fmt.Sprint(vals...))
		}
		_ = rows.Close()
		sort.Strings(lines)
		out[table] = strings.Join(lines, "\n")
	}
	return out
}

// rftdGrid prints the domain and what each cell established, graded and ungraded alike.
func rftdGrid(cells []rftdCell, out map[rftdCell]rftdOutcome) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("  %-36s | %-12s | %-8s | %s\n", "cell the tamperer wrote", "outcome", "served", "detail"))
	for _, c := range cells {
		o := out[c]
		verdict := o.kind
		switch {
		case o.kind == "graded" && o.publish:
			verdict = "PUB ✓"
		case o.kind == "graded":
			verdict = "not-pub ✗"
		case o.kind == "nil":
			verdict = "no error ·"
		case o.kind == "unwritable":
			verdict = "unwritable ·"
		case o.kind == "unopenable":
			verdict = "Open refused ·"
		}
		detail := o.note
		if o.err != nil && o.kind == "graded" {
			detail = o.err.Error()
		}
		if len(detail) > 96 {
			detail = detail[:93] + "..."
		}
		b.WriteString(fmt.Sprintf("  %-36s | %-12s | %-8d | %s\n", c.table+"."+c.col, verdict, o.served, detail))
	}
	b.WriteString("  legend: PUB ✓ graded pass · not-pub ✗ GRADED FAIL · · printed, not graded (CONTRACT.md §3.1)\n" +
		"  served: rows Query handed back over the damaged record; -1 = it refused or was not asked")
	return b.String()
}
