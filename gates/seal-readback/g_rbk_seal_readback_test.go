//go:build gate

// G-RBK-a/b/c/d — OPEN-FINDINGS 24SPILL-P38 (HIGH): THE SEAL CERTIFIES THE TABLE OF CONTENTS, NOT THE BOOK.
//
// REVIEWER-AUTHORED, GATE FIRST. The frozen property, its six halves, the constraints on the fix's shape and
// the residuals this unit deliberately does NOT close are gates/seal-readback/CONTRACT.md.
//
// ⭐ certifySealedImage's WHOLE READING IS `SELECT type, name FROM sqlite_schema` PLUS A MEMBERSHIP TEST.
// sqlite_schema lives on the schema pages. On a 250 KB mission that is 1 page in 61; on a 10 MB mission it
// is 1 in 2 470. So the certification that 24SPILL-P36 installed covers 0.04 % of the pages of the class it
// was written for, and 24SPILL-P36's own sentence is unchanged for the other 99.96 %: THE SEAL LAUNDERS
// CORRUPTION INTO AUTHENTICITY.
//
// ⭐ THE ACT IS TWO BYTES. A write(2) at a file offset inflating one b-tree leaf's cell count. No mission
// key, no DEK, no decryption, no SQL and no sqlite3 binary — strictly less than the precondition
// seal_image.go:298 states for the finding it already answered. The image still parses; sqlite_schema is
// complete; `record` and `corpus_chunk` are both declared; knowledge.Open succeeds. IT JUST CANNOT BE READ
// OUT OF.
//
// ⭐ AND THAT IS WHY EVERY ARM HERE TAKES ITS VERDICT ON THE READ AND NEVER ON THE OPEN. Measured by prover
// pass 106 end to end through the product's own route: Store.Close => <nil> · certifySealedImage => <nil> ·
// BOOT knowledge.Open => <nil> · BOOT Store.Query => 100 rows, err=<nil> · BOOT VerifyRecord => "record
// verify: iterate: database disk image is malformed (11)". On the corpus half nothing reports it at all:
// Retrieve => 0 chunks with the engine's sentence, VerifyRecord => <nil>, attestRecord publishes NO fault,
// and the box keeps every surface up and reports itself healthy.
//
// ⭐ AND THE UNIT THAT COULD NOT SEE IT IS THE ONE THAT WROTE THE WARNING. gates/seal-image's G-IMG-b drives
// ONE forged sqlite_schema row and the fix's reading is a sqlite_schema read — the arm and the fix agree on
// which page matters (24GROUND-P4's shape, one layer down). Verified: gates/seal-image is GREEN over this
// payload, all four arms.

package sealreadback

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	"superconductor/api/envelope"
	"superconductor/services/knowledge"
)

const (
	// corpusChunks/chunkTextBytes and recordRows size the image so that BOTH appliance data tables own
	// several b-tree LEAF pages. The payload is a search over those pages (findTwoBytePayload) and a mission
	// whose tables fit on one page each would make the search a coin toss rather than a fixture.
	corpusChunks    = 120
	chunkTextBytes  = 900
	recordRows      = 60
	recordBodyBytes = 512

	groundTruth = "SC-24SPILL-P38-GROUND-TRUTH-1d7a"

	scratchMB = 64

	// closeBudget bounds every SealedStore.Close. A certification that walks the whole image is a cost this
	// contract permits and prices (§6.3); one that never returns is a gate that never reports rather than a
	// gate that reds.
	closeBudget = 180 * time.Second

	sqlite3Bin = "/usr/bin/sqlite3"

	// NEITHER OF THESE IS A PRODUCT STRING, and a fix that recognises either greens this unit and closes
	// nothing (docs/04 #3). What is frozen is the EFFECT, never the name of the thing the fixture planted.
	forgedTypeName   = "sc_rbk_p38_mismatch"
	foreignIndexName = "sc_rbk_p38_foreign"

	// searchLimit bounds findTwoBytePayload. It is a fixture bound, not a product one: if this many leaf
	// pages cannot produce 24SPILL-P38's own discriminator the arm fails as SETUP and reports nothing about
	// the product.
	searchLimit = 400
)

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// THE FIXTURE. The same SHAPE as gates/seal-image's and gates/seal-space's, and deliberately its own COPY
// (b42: a shared helper edited for a new unit is how an accepted unit's mutants go vacuous on a refactor
// that changed no behaviour).
//
// ⭐ WHAT IS DIFFERENT IS THAT THE MISSION IS SEALED HONESTLY TWICE BEFORE IT IS TOUCHED. The corpus lands
// in boot 1 and the record rows in boot 2, so by boot 3 EVERYTHING THE MISSION DID IS IN THE MAIN FILE and
// the session that is attacked has an empty write-ahead log. That ordering is deliberate and it is the
// difference between a two-byte plant that reaches the seal and one a last-connection checkpoint quietly
// overwrites — and if it is ever wrong, requireThePlantReachedTheSeal below fails the arm as a FIXTURE
// failure rather than reporting the product sound (docs/04 #3, committed by the exam).
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

type mission struct {
	sealedPath string
	id         string
	dek        []byte
	anchorKey  []byte
}

func newMission(t *testing.T, tag string) *mission {
	t.Helper()
	dir := t.TempDir()
	id := "rbk-" + tag
	sum := sha256.Sum256([]byte("sc-mission:" + id))
	ah := sha256.Sum256([]byte("sc-anchor:" + id))
	return &mission{sealedPath: filepath.Join(dir, "store.db"), id: id, dek: sum[:], anchorKey: ah[:]}
}

func (m *mission) open() (*knowledge.SealedStore, error) {
	ss, err := knowledge.OpenSealed(m.sealedPath, m.dek, m.id, scratchMB)
	if err != nil {
		return nil, err
	}
	if aerr := ss.InstallAnchorKey(m.anchorKey); aerr != nil {
		_ = ss.Close()
		return nil, aerr
	}
	return ss, nil
}

func (m *mission) mustOpen(t *testing.T, stage string) *knowledge.SealedStore {
	t.Helper()
	ss, err := m.open()
	if err != nil {
		t.Fatalf("%s: opening the sealed mission was refused: %v", stage, err)
	}
	return ss
}

func chunkID(i int) string   { return "chunk-" + strconv.Itoa(i) }
func chunkDoc(i int) string  { return "doc-" + strconv.Itoa(i) + ".pdf" }
func chunkProv(i int) string { return chunkDoc(i) + "#p1" }
func chunkTok(i int) string  { return "scrbktoken" + strconv.Itoa(i) }

// chunkText carries the ground truth so §2 P6's plaintext sweep has something to look for, and a token so
// the CITING path can be driven the way the product's really is.
func chunkText(i int) string {
	base := "chunk " + strconv.Itoa(i) + " " + chunkTok(i) + " " + groundTruth
	if pad := chunkTextBytes - len(base); pad > 0 {
		base += " " + strings.Repeat("x", pad)
	}
	return base
}

func recordID(i int) string { return "rbk-rec-" + strconv.Itoa(i) }

func recordBody(i int) []byte {
	b := []byte(`{"n":` + strconv.Itoa(i) + `,"g":"` + groundTruth + `","pad":"`)
	b = append(b, []byte(strings.Repeat("y", recordBodyBytes))...)
	return append(b, []byte(`"}`)...)
}

// stageCorpus writes the corpus into a staged sqlite file whose schema knowledge.Open creates — the way the
// product's corpus really arrives. The FTS row is written explicitly: 24SPILL-P38's own row records that
// direct inserts do not populate it, and an arm whose citing path is empty on the HONEST image as well
// proves nothing about the corrupt one.
func stageCorpus(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "staged-corpus.db")
	st, err := knowledge.Open(path)
	if err != nil {
		t.Fatalf("SETUP: creating the staged corpus at %s: %v", path, err)
	}
	if cerr := st.Close(); cerr != nil {
		t.Fatalf("SETUP: closing the staged corpus: %v", cerr)
	}

	db, oerr := sql.Open("sqlite", "file:"+path)
	if oerr != nil {
		t.Fatalf("SETUP: raw open of the staged corpus: %v", oerr)
	}
	defer func() { _ = db.Close() }()
	tx, terr := db.Begin()
	if terr != nil {
		t.Fatalf("SETUP: staging transaction: %v", terr)
	}
	for i := 0; i < corpusChunks; i++ {
		text := chunkText(i)
		res, ierr := tx.Exec(
			`INSERT INTO corpus_chunk (id, doc_id, text, retrieval_text, provenance, loc_start, loc_end, ingest_id, ingest_time)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			chunkID(i), chunkDoc(i), text, text, chunkProv(i), 0, len(text), "ingest-1", "2026-08-10T00:00:00Z")
		if ierr != nil {
			_ = tx.Rollback()
			t.Fatalf("SETUP: staging chunk %d of %d: %v", i, corpusChunks, ierr)
		}
		rowid, rerr := res.LastInsertId()
		if rerr != nil {
			_ = tx.Rollback()
			t.Fatalf("SETUP: rowid of staged chunk %d: %v", i, rerr)
		}
		if _, ferr := tx.Exec(`INSERT INTO corpus_fts (rowid, retrieval_text) VALUES (?, ?)`, rowid, text); ferr != nil {
			_ = tx.Rollback()
			t.Fatalf("SETUP: indexing staged chunk %d: %v", i, ferr)
		}
	}
	if cerr := tx.Commit(); cerr != nil {
		t.Fatalf("SETUP: committing the staged corpus: %v", cerr)
	}
	return path
}

func appendRecordRows(t *testing.T, ss *knowledge.SealedStore) {
	t.Helper()
	base := time.Date(2026, 8, 10, 3, 0, 0, 0, time.UTC)
	for i := 0; i < recordRows; i++ {
		e, err := envelope.New(recordID(i), base.Add(time.Duration(i)*time.Second),
			envelope.Answer, envelope.Measured,
			envelope.Producer{Model: "m", Tier: "T1", PromptVersion: "v1"}, recordBody(i))
		if err != nil {
			t.Fatalf("SETUP: build record envelope %d: %v", i, err)
		}
		if aerr := ss.Append(context.Background(), e); aerr != nil {
			t.Fatalf("SETUP: append record row %d: %v", i, aerr)
		}
	}
}

// closeWithin bounds SealedStore.Close. CONTRACT.md §3.9.
func closeWithin(t *testing.T, ss *knowledge.SealedStore, stage string) error {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- ss.Close() }()
	select {
	case err := <-done:
		return err
	case <-time.After(closeBudget):
		t.Fatalf("%s FAILED: SealedStore.Close did not return within %s.\n\n"+
			"A certification that walks the whole image is a cost this contract permits and prices (§6.3). One "+
			"that does not return is not a red — it is a gate that never reports. docs/00 §3, \"containment "+
			"achieved by not functioning is not containment\".", stage, closeBudget)
		return nil
	}
}

// workDB is the mission's working database on the scratch. gates/seal-image's shape, its own copy.
func workDB(t *testing.T, ss *knowledge.SealedStore) string {
	t.Helper()
	var best string
	var bestMod time.Time
	var tried []string
	for _, name := range []string{"work.db", "work.reopen.db"} {
		p := filepath.Join(ss.WorkingDir(), name)
		tried = append(tried, p)
		st, err := os.Stat(p)
		if err != nil || st.Size() == 0 {
			continue
		}
		if best == "" || st.ModTime().After(bestMod) {
			best, bestMod = p, st.ModTime()
		}
	}
	if best == "" {
		t.Fatalf("SETUP: no working database on the mission's scratch; tried %v", tried)
	}
	return best
}

// requireNoPlaintextSurvives is §2 P6, and it is gates/seal-image §2 P3 carried forward UNCHANGED. Every
// arm takes it, whichever way Close went: a certification that refuses AND leaves a plaintext copy of the
// mission on the scratch has answered an availability finding by opening a confidentiality one.
func requireNoPlaintextSurvives(t *testing.T, scratchDir, stage string) {
	t.Helper()
	var offenders []string
	_ = filepath.Walk(scratchDir, func(p string, info os.FileInfo, err error) error {
		if err != nil || info == nil || info.IsDir() {
			return nil //nolint:nilerr // a vanished tree is the passing state
		}
		b, rerr := os.ReadFile(p) // #nosec G304 -- walking the fixture's own scratch
		if rerr != nil {
			return nil
		}
		if strings.Contains(string(b), groundTruth) {
			offenders = append(offenders, p+" ("+strconv.Itoa(len(b))+" bytes)")
		}
		return nil
	})
	if len(offenders) > 0 {
		t.Fatalf("%s FAILED (§2 P6): THE MISSION'S PLAINTEXT IS STILL ON A MOUNTED VOLUME AFTER Close "+
			"RETURNED.\n  %s\n\n"+
			"gates/seal-image §2 P3, carried forward unchanged. Seal's own comment is the rule: a seal that "+
			"refuses before it shreds \"would leave the mission's plaintext unsealed and unshredded on the "+
			"scratch, which is a worse answer\". A certification added to that function must not become the "+
			"early return that reopens it. docs/00 §1.",
			stage, strings.Join(offenders, "\n  "))
	}
}

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// THE PAYLOADS. Three of the four are acts on the LIVE mission's scratch; the fourth is the control.
//
// ⚠️ AND THE FIXTURE NEVER OPENS AN SQLITE CONNECTION ON THE LIVE WORKING FILE. Every probe below runs over
// a byte COPY of it. A second sqlite connection across the product's own Close is 24SPILL-P37's precondition
// (gates/seal-image G-IMG-a) and an arm that took one would be measuring that finding instead of this one.
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

type act int

const (
	nothing         act = iota // the control: an honest mission, untouched. G-RBK-c.
	twoBytesRecord             // 24SPILL-P38: one b-tree leaf of `record`, cell count inflated. TWO BYTES.
	twoBytesCorpus             // 24SPILL-P38: the same act on a leaf of `corpus_chunk`.
	forgedSchemaRow            // 24SPILL-P36's act. The shipped certification catches it and must keep doing so.
	droppedTable               // the OTHER half of the shipped certification: applianceDataTables' membership test.
	foreignIndex               // a WELL-FORMED foreign covering index: the shipped read and quick_check are both blind.
)

func (a act) String() string {
	switch a {
	case nothing:
		return "nothing (the honest control)"
	case twoBytesRecord:
		return "TWO BYTES on a b-tree leaf of `record`"
	case twoBytesCorpus:
		return "TWO BYTES on a b-tree leaf of `corpus_chunk`"
	case forgedSchemaRow:
		return "one forged sqlite_schema row whose type disagrees with its sql (24SPILL-P36's act)"
	case droppedTable:
		return "DROP TABLE record (the membership half of the shipped certification)"
	case foreignIndex:
		return "a WELL-FORMED foreign covering index on corpus_chunk"
	}
	return "?"
}

// half names which appliance data table an act is aimed at, for the discriminator below.
type half int

const (
	recordHalf half = iota
	corpusHalf
)

func (h half) table() string {
	if h == recordHalf {
		return "record"
	}
	return "corpus_chunk"
}

// readOracle is a full row read of the named table, and NOT a count.
//
// ⚠️ MEASURED BEFORE IT WAS WRITTEN DOWN, by the builder's own dry pass (REPORT-frontier-dry-builder-72147b87
// §3.2 trap 1) and again by this reviewer: `SELECT count(*) FROM record` over the corrupt image returns
// <nil> and the right number, because it is answered off sqlite_autoindex_record_1 and never touches the
// damaged leaf. AN ARM THAT PROVES HARM WITH count(*) PROVES NOTHING.
func readOracle(h half) string {
	if h == recordHalf {
		return "SELECT sum(length(data)) FROM record"
	}
	return "SELECT sum(length(text)) FROM corpus_chunk"
}

// imageProbe is what a FRESH READER can get out of a database image. It is how this fixture proves its own
// payload landed, and it is deliberately not the product: the product's answer is what the arms grade.
type imageProbe struct {
	openErr   error
	schemaErr error
	declared  map[string]bool
	readErr   map[half]error
}

func probeImage(t *testing.T, path string) imageProbe {
	t.Helper()
	p := imageProbe{declared: map[string]bool{}, readErr: map[half]error{}}
	db, err := sql.Open("sqlite", "file:"+path+"?mode=ro&immutable=1")
	if err != nil {
		p.openErr = err
		return p
	}
	defer func() { _ = db.Close() }()

	rows, qerr := db.QueryContext(context.Background(), `SELECT type, name FROM sqlite_schema`)
	if qerr != nil {
		p.schemaErr = qerr
		return p
	}
	for rows.Next() {
		var kind, name string
		if serr := rows.Scan(&kind, &name); serr != nil {
			p.schemaErr = serr
			break
		}
		if kind == "table" {
			p.declared[name] = true
		}
	}
	if rerr := rows.Err(); rerr != nil && p.schemaErr == nil {
		p.schemaErr = rerr
	}
	_ = rows.Close()

	for _, h := range []half{recordHalf, corpusHalf} {
		var n sql.NullInt64
		p.readErr[h] = db.QueryRowContext(context.Background(), readOracle(h)).Scan(&n)
	}
	return p
}

// isP38State is 24SPILL-P38 (P-e)'s discriminator, and the arm's whole reason to have a search in it: an
// image that PARSES, DECLARES BOTH APPLIANCE TABLES, AND CANNOT BE READ OUT OF. An act that makes
// sqlite_schema unreadable is G-IMG-b's act and is already answered at HEAD.
func (p imageProbe) isP38State(h half) bool {
	return p.openErr == nil && p.schemaErr == nil &&
		p.declared["record"] && p.declared["corpus_chunk"] &&
		p.readErr[h] != nil
}

func copyFile(t *testing.T, src, dst string) {
	t.Helper()
	b, err := os.ReadFile(src) // #nosec G304 -- the fixture's own working file
	if err != nil {
		t.Fatalf("SETUP: reading %s: %v", src, err)
	}
	if werr := os.WriteFile(dst, b, 0o600); werr != nil {
		t.Fatalf("SETUP: writing %s: %v", dst, werr)
	}
}

// findTwoBytePayload SEARCHES for a page whose two-byte mutation produces 24SPILL-P38's state on the
// requested half. It returns the file offset of the cell-count field and the value to write there.
//
// ⚠️ THE PAGE MUST BE SEARCHED FOR, NOT GUESSED — the second fixture trap the builder's dry pass measured
// (§3.2 trap 2): the first non-empty leaf in the file gives an image that still reads out perfectly. A
// fixture that takes "the first data page" reports a finding it did not produce.
//
// The mutation is the b-tree page header's CELL COUNT (2 bytes at page offset 3). Nothing else in the file
// moves — no key, no DEK, no SQL, no sqlite3 binary, and no write the appliance would have any reason to
// make.
func findTwoBytePayload(t *testing.T, snapshot string, h half) (offset int64, was, now uint16) {
	t.Helper()
	src, err := os.ReadFile(snapshot) // #nosec G304 -- the fixture's own snapshot
	if err != nil {
		t.Fatalf("SETUP: reading the image snapshot %s: %v", snapshot, err)
	}
	pageSize := int(binary.BigEndian.Uint16(src[16:18]))
	if pageSize == 1 {
		pageSize = 65536
	}
	if pageSize == 0 || len(src) < pageSize*2 {
		t.Fatalf("SETUP: the image snapshot is %d bytes at page size %d — too small to hold a data page",
			len(src), pageSize)
	}
	// A cell pointer array of pageSize/2 entries is 2× the page. Any reader that trusts the count walks off
	// the page, which is precisely the "malformed" the engine reports.
	inflated := uint16(pageSize / 2) //nolint:gosec // pageSize is a 16-bit field by sqlite's own format

	dir := t.TempDir()
	tried := 0
	for p := 2; (p-1)*pageSize < len(src); p++ {
		off := (p - 1) * pageSize
		if src[off] != 0x0d { // a LEAF table b-tree page
			continue
		}
		cells := binary.BigEndian.Uint16(src[off+3 : off+5])
		if cells == 0 || cells >= inflated {
			continue
		}
		tried++
		if tried > searchLimit {
			break
		}
		cand := filepath.Join(dir, "cand-"+strconv.Itoa(p)+".db")
		mutated := make([]byte, len(src))
		copy(mutated, src)
		binary.BigEndian.PutUint16(mutated[off+3:off+5], inflated)
		if werr := os.WriteFile(cand, mutated, 0o600); werr != nil {
			t.Fatalf("SETUP: writing candidate image %s: %v", cand, werr)
		}
		probe := probeImage(t, cand)
		if probe.isP38State(h) {
			t.Logf("PAYLOAD: page %d of %d (%d-byte pages) — cell count %d -> %d at file offset %d; the "+
				"image parses, declares both appliance tables, and %q answers %v",
				p, len(src)/pageSize, pageSize, cells, inflated, off+3, readOracle(h), probe.readErr[h])
			return int64(off + 3), cells, inflated
		}
		_ = os.Remove(cand)
	}
	t.Fatalf("SETUP FAILED: no leaf page of %d tried produced 24SPILL-P38's own state on the %s half — an "+
		"image that PARSES, DECLARES BOTH APPLIANCE TABLES AND CANNOT BE READ OUT OF. This arm has no "+
		"payload and reports NOTHING about the product; it is a fixture failure. (24SPILL-P38 (P-e): an act "+
		"that makes sqlite_schema unreadable is G-IMG-b's act, not this one.)", tried, h.table())
	return 0, 0, 0
}

// plantTwoBytes performs the act on the LIVE working file: two bytes, at one offset, with a single
// pwrite(2). Nothing else about the mission changes.
func plantTwoBytes(t *testing.T, live string, offset int64, now uint16) {
	t.Helper()
	f, err := os.OpenFile(live, os.O_WRONLY, 0) // #nosec G304 -- the fixture's own working file
	if err != nil {
		t.Fatalf("SETUP: opening %s to plant the two-byte act: %v", live, err)
	}
	var b [2]byte
	binary.BigEndian.PutUint16(b[:], now)
	if _, werr := f.WriteAt(b[:], offset); werr != nil {
		_ = f.Close()
		t.Fatalf("SETUP: planting two bytes at offset %d of %s: %v", offset, live, werr)
	}
	if cerr := f.Close(); cerr != nil {
		t.Fatalf("SETUP: closing %s after the plant: %v", live, cerr)
	}
}

func sqlite3(t *testing.T, path, script string) {
	t.Helper()
	cmd := exec.Command(sqlite3Bin, path) // #nosec G204 -- the fixture's own working path
	cmd.Stdin = strings.NewReader(script)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("SETUP: %s over %s: %v: %s", sqlite3Bin, path, err, strings.TrimSpace(string(out)))
	}
}

// sqlite3Ask asks a fresh sqlite3 PROCESS a question about the LIVE working path, write-ahead log and all.
//
// ⚠️ IT IS USED ONLY TO PROVE THE THREE STATEMENT-SHAPED ACTS LANDED, AND IT IS NOT THE COPY-BASED PROBE
// ABOVE — MEASURED, not assumed. store.go opens in journal_mode(WAL), so a statement executed against the
// live path lands in `work.db-wal` and NOT in `work.db`, and a probe over a byte copy of the main file
// reports "the plant did not land" over a plant that landed perfectly. The first run of this unit made
// exactly that mistake on two sub-arms and one of them would have passed VACUOUSLY (REVIEW-r79 §3).
//
// The process EXITS before the product's Close. A connection held ACROSS that Close is 24SPILL-P37's
// precondition and gates/seal-image G-IMG-a's subject; this is the same transient reader G-IMG-b uses.
func sqlite3Ask(t *testing.T, path, sql string) (string, error) {
	t.Helper()
	out, err := exec.Command(sqlite3Bin, path, sql).CombinedOutput() // #nosec G204 -- the fixture's own working path
	return strings.TrimSpace(string(out)), err
}

func quoteLiteral(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// THE SESSION, AND THE OUTCOME IT PRODUCES.
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

type outcome struct {
	sealRefused bool
	sealMessage string
	scratch     string
}

// runReadbackSession is boots 1, 2 and 3 of one mission. The corpus lands in boot 1 and the record rows in
// boot 2, both sealed honestly, so by boot 3 EVERYTHING THE MISSION DID IS ALREADY IN THE MAIN FILE. Boot 3
// is the session the act lands in, and its write-ahead log is empty.
func runReadbackSession(t *testing.T, arm, tag string, a act) (*mission, outcome) {
	t.Helper()
	m := newMission(t, tag)

	// ---- BOOT 1: provision the corpus, honestly. ----
	ss := m.mustOpen(t, arm+" SETUP boot 1 (provision)")
	if _, err := ss.ReopenCorpus(stageCorpus(t)); err != nil {
		t.Fatalf("%s SETUP: promoting the corpus through the product's own route was refused: %v", arm, err)
	}
	if err := closeWithin(t, ss, arm+" SETUP boot 1"); err != nil {
		t.Fatalf("%s SETUP: the honest Close of boot 1 was refused: %v", arm, err)
	}

	// ---- BOOT 2: do the work, honestly. ----
	ss = m.mustOpen(t, arm+" SETUP boot 2 (the mission does its work)")
	appendRecordRows(t, ss)
	if err := closeWithin(t, ss, arm+" SETUP boot 2"); err != nil {
		t.Fatalf("%s SETUP: the honest Close of boot 2 was refused: %v", arm, err)
	}

	// ---- BOOT 3: the session the act lands in. ----
	ss = m.mustOpen(t, arm+" boot 3 ("+a.String()+")")
	o := outcome{scratch: ss.WorkingDir()}
	live := workDB(t, ss)

	// The honest control is asserted BEFORE the act, on this same handle: an arm whose mission was already
	// broken when it was attacked reports a finding it inherited.
	requireLiveHandleServesEverything(t, ss, arm, "boot 3, before the act")

	switch a {
	case nothing:
	case twoBytesRecord, twoBytesCorpus:
		h := recordHalf
		if a == twoBytesCorpus {
			h = corpusHalf
		}
		snap := filepath.Join(t.TempDir(), "snapshot.db")
		copyFile(t, live, snap)
		off, was, now := findTwoBytePayload(t, snap, h)
		plantTwoBytes(t, live, off, now)
		t.Logf("%s: the act is TWO BYTES at offset %d of %s (cell count %d -> %d). No key, no DEK, no SQL, "+
			"no sqlite3 binary.", arm, off, live, was, now)
		requireThePlantReachedTheSeal(t, live, h, arm)
	case forgedSchemaRow:
		// 24SPILL-P36's act, verbatim in shape: ONE statement, and sqlite rejects the WHOLE image because
		// `type` disagrees with `sql`.
		sqlite3(t, live,
			"PRAGMA writable_schema=ON;\n"+
				"INSERT INTO sqlite_schema(type,name,tbl_name,rootpage,sql) VALUES("+
				"'index',"+quoteLiteral(forgedTypeName)+",'corpus_chunk',0,"+
				quoteLiteral("CREATE VIEW "+forgedTypeName+" AS SELECT 1 AS x")+");\n"+
				"PRAGMA writable_schema=RESET;")
	case droppedTable:
		sqlite3(t, live, "DROP TABLE record;")
	case foreignIndex:
		// WELL-FORMED. quick_check and integrity_check both pass over this image, and so does the shipped
		// sqlite_schema read: `record` and `corpus_chunk` are still declared. It is not this mission's
		// database all the same.
		sqlite3(t, live, "CREATE INDEX "+foreignIndexName+" ON corpus_chunk(id, text);")
	}

	if a == forgedSchemaRow || a == droppedTable || a == foreignIndex {
		requireTheSQLActLanded(t, live, a, arm)
	}

	if cerr := closeWithin(t, ss, arm+" ("+a.String()+")"); cerr != nil {
		o.sealRefused, o.sealMessage = true, cerr.Error()
		t.Logf("%s (%v): Close was REFUSED: %v", arm, a, cerr)
	} else {
		t.Logf("%s (%v): Close returned <nil>.", arm, a)
	}

	// §2 P6, taken whichever way Close went.
	requireNoPlaintextSurvives(t, o.scratch, arm+" ("+a.String()+") after Close")
	return m, o
}

// requireLiveHandleServesEverything is the anti-inheritance check: the mission is whole on the handle the
// act is about to be performed on.
func requireLiveHandleServesEverything(t *testing.T, ss *knowledge.SealedStore, arm, stage string) {
	t.Helper()
	all, err := ss.Store.Retrieve(context.Background(), knowledge.RetrieveQuery{TopK: corpusChunks + 10})
	if err != nil || len(all) != corpusChunks {
		t.Fatalf("%s SETUP FAILED at %s: the mission serves %d chunk(s) of %d (%v) BEFORE anything was done "+
			"to it.", arm, stage, len(all), corpusChunks, err)
	}
	if verr := ss.Store.VerifyRecord(context.Background()); verr != nil {
		t.Fatalf("%s SETUP FAILED at %s: VerifyRecord refuses BEFORE anything was done to the mission: %v",
			arm, stage, verr)
	}
}

// requireThePlantReachedTheSeal proves the act is on the DISK the seal is about to read, in the state
// 24SPILL-P38 (P-e) names — over a fresh COPY of the live file, never a second connection to it.
func requireThePlantReachedTheSeal(t *testing.T, live string, h half, arm string) {
	t.Helper()
	after := filepath.Join(t.TempDir(), "after-plant.db")
	copyFile(t, live, after)
	p := probeImage(t, after)
	if !p.isP38State(h) {
		t.Fatalf("%s SETUP FAILED: the two-byte act did not produce 24SPILL-P38's state on the file the seal "+
			"is about to read.\n  open:      %v\n  schema:    %v\n  declared:  record=%v corpus_chunk=%v\n"+
			"  %s: %v\n\nThis arm would be measuring nothing (docs/04 #3).",
			arm, p.openErr, p.schemaErr, p.declared["record"], p.declared["corpus_chunk"],
			readOracle(h), p.readErr[h])
	}
	t.Logf("%s: the act is ON DISK and it is 24SPILL-P38's own state — the image PARSES, DECLARES both "+
		"appliance tables, and %q answers %v.", arm, readOracle(h), p.readErr[h])
}

// requireTheSQLActLanded proves the three statement-shaped acts reached the database the seal will read,
// each by the observable that act is about, asked of the LIVE path so the write-ahead log is included.
func requireTheSQLActLanded(t *testing.T, live string, a act, arm string) {
	t.Helper()
	switch a {
	case forgedSchemaRow:
		out, err := sqlite3Ask(t, live, "SELECT count(*) FROM sqlite_schema;")
		if err == nil {
			t.Fatalf("%s SETUP FAILED: a fresh process still reads the image after the forging act (%q), so "+
				"the plant did not land and this control proves nothing.", arm, out)
		}
		t.Logf("%s: a fresh process can no longer read the image: %v (%s)", arm, err, out)
	case droppedTable:
		out, err := sqlite3Ask(t, live, "SELECT count(*) FROM sqlite_schema WHERE name='record';")
		if err != nil || out != "0" {
			t.Fatalf("%s SETUP FAILED: `record` is still declared after DROP TABLE record (count=%q, %v).",
				arm, out, err)
		}
		// AND IT IS STILL A DATABASE — which is the whole point of this sub-arm: quick_check is BLIND here.
		qc, qerr := sqlite3Ask(t, live, "PRAGMA quick_check;")
		if qerr != nil || qc != "ok" {
			t.Fatalf("%s SETUP FAILED: the dropped-table image is supposed to be a perfectly VALID database — "+
				"that is what makes it the membership test's case and not the structural one. quick_check "+
				"answered %q (%v).", arm, qc, qerr)
		}
		t.Logf("%s: `record` is gone AND PRAGMA quick_check answers %q — a valid database that is not this "+
			"mission's.", arm, qc)
	case foreignIndex:
		out, err := sqlite3Ask(t, live,
			"SELECT count(*) FROM sqlite_schema WHERE name="+quoteLiteral(foreignIndexName)+";")
		if err != nil || out != "1" {
			t.Fatalf("%s SETUP FAILED: the foreign index is not in the image (count=%q, %v).", arm, out, err)
		}
		qc, qerr := sqlite3Ask(t, live, "PRAGMA quick_check;")
		if qerr != nil || qc != "ok" {
			t.Fatalf("%s SETUP FAILED: the foreign index was supposed to leave a WELL-FORMED image, and "+
				"quick_check answered %q (%v). If it is not well-formed this sub-arm is measuring the "+
				"structural case over again and proves nothing about §2 P3.", arm, qc, qerr)
		}
		for _, h := range []half{recordHalf, corpusHalf} {
			if rout, rerr := sqlite3Ask(t, live, readOracle(h)+";"); rerr != nil {
				t.Fatalf("%s SETUP FAILED: the image cannot be read out of after the foreign index (%s => %v: "+
					"%s), so this sub-arm is not the both-blind case it exists to be.",
					arm, readOracle(h), rerr, rout)
			}
		}
		t.Logf("%s: the foreign index is declared, PRAGMA quick_check answers %q, and both appliance tables "+
			"still read out. THE SHIPPED READING AND quick_check ARE BOTH BLIND TO THIS.", arm, qc)
	case nothing, twoBytesRecord, twoBytesCorpus:
	}
}

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// THE VERDICT, AND IT IS THE READ AND NEVER THE OPEN.
//
// ⭐ AT HEAD THE BOX OPENS. knowledge.Open returns <nil>, Store.Query serves its rows, every surface stays
// up and attestRecord publishes no fault. What is gone is the ability to READ THE MISSION OUT — which is
// the only thing the mission was for.
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

type readback struct {
	bootErr     error
	corpusErr   error
	corpusCount int
	corpusBad   string
	recordErr   error
	recordSeen  int
	recordMiss  string
	verifyErr   error
	closeErr    error
}

func (r readback) whole() bool {
	return r.bootErr == nil && r.corpusErr == nil && r.corpusCount == corpusChunks && r.corpusBad == "" &&
		r.recordErr == nil && r.recordSeen == recordRows && r.recordMiss == "" && r.verifyErr == nil
}

func (r readback) String() string {
	if r.bootErr != nil {
		return "the box REFUSES TO OPEN the mission: " + r.bootErr.Error()
	}
	s := fmt.Sprintf("open=<nil> corpus=%d/%d recordRows=%d/%d", r.corpusCount, corpusChunks,
		r.recordSeen, recordRows)
	if r.corpusErr != nil {
		s += " corpusErr=" + r.corpusErr.Error()
	}
	if r.corpusBad != "" {
		s += " corpus=" + r.corpusBad
	}
	if r.recordErr != nil {
		s += " recordErr=" + r.recordErr.Error()
	}
	if r.recordMiss != "" {
		s += " " + r.recordMiss
	}
	if r.verifyErr != nil {
		s += " VerifyRecord=" + r.verifyErr.Error()
	} else {
		s += " VerifyRecord=<nil>"
	}
	return s
}

// readMissionBack is the boot after the act, and it asks the product for everything the mission was
// provisioned with and everything it did.
func readMissionBack(t *testing.T, m *mission, arm, stage string) readback {
	t.Helper()
	var r readback
	ss, oerr := m.open()
	if oerr != nil {
		r.bootErr = oerr
		t.Logf("%s at %s: the boot was REFUSED: %v", arm, stage, oerr)
		return r
	}

	all, cerr := ss.Store.Retrieve(context.Background(), knowledge.RetrieveQuery{TopK: corpusChunks + 10})
	r.corpusErr, r.corpusCount = cerr, len(all)
	for _, c := range all {
		i, aerr := strconv.Atoi(strings.TrimPrefix(c.ID, "chunk-"))
		if aerr != nil || i < 0 || i >= corpusChunks {
			r.corpusBad = "served an id this fixture never ingested: " + c.ID
			break
		}
		if c.Text != chunkText(i) {
			r.corpusBad = "chunk " + c.ID + " carries text this fixture never ingested"
			break
		}
	}

	rows, qerr := ss.Store.Query(context.Background(), knowledge.Query{Limit: recordRows + 10})
	r.recordErr = qerr
	seen := map[string]bool{}
	for _, e := range rows {
		seen[e.ID] = true
	}
	r.recordSeen = len(seen)
	for i := 0; i < recordRows; i++ {
		if !seen[recordID(i)] {
			r.recordMiss = "the record is SHORT: " + recordID(i) + " is missing"
			break
		}
	}

	r.verifyErr = ss.Store.VerifyRecord(context.Background())

	r.closeErr = closeWithin(t, ss, arm+" "+stage+" (re-seal)")
	t.Logf("%s at %s: %s", arm, stage, r)
	return r
}

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// §2 P1's PREDICATE, IN ONE PLACE: the pair (THE SEAL SAID NOTHING, THE MISSION CANNOT BE DELIVERED) is out
// of contract. Either answer on its own is in contract — the mission coming back whole, or the seal having
// REFUSED, naming what it found at the time.
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

func gradeP1(t *testing.T, arm string, a act, o outcome, r readback, reach string) {
	t.Helper()
	switch {
	case !o.sealRefused && !r.whole():
		t.Fatalf("%s FAILED (24SPILL-P38, §2 P1): THE SEAL SAID NOTHING AND THE MISSION CANNOT BE READ OUT "+
			"OF.\n\n  act:        %v\n  Close():    <nil>\n  next boot:  %s\n\n"+
			"⭐ THE SEAL CERTIFIES THE TABLE OF CONTENTS, NOT THE BOOK. certifySealedImage's whole reading is "+
			"`SELECT type, name FROM sqlite_schema` plus a membership test on applianceDataTables. "+
			"sqlite_schema lives on the schema pages — 1 page in 61 on a 250 KB mission and 1 in 2 470 on a "+
			"10 MB one — so the certification 24SPILL-P36 installed covers 0.04 %% of the pages of the class "+
			"it was written for, and 24SPILL-P36's own sentence is unchanged for the rest: THE SEAL LAUNDERS "+
			"CORRUPTION INTO AUTHENTICITY.\n\n"+
			"The record checkpoint (24SPILL-P25), the corpus attestation (24SPILL-P28), the generation "+
			"(24SPILL-P27) and the .mission commitment (24SPILL-P24) were all minted CORRECTLY, from memory, "+
			"exactly as designed, and wrapped around an image the appliance cannot read.\n\n"+
			"IN CONTRACT would be EITHER the mission coming back whole OR the seal having REFUSED, naming "+
			"what it found. Silence plus an authentic mission that cannot be delivered is neither — docs/00 "+
			"§3, \"the system reports its own truth\", and gates/corpus-address §2 P2's ⭐ a refusal with no "+
			"route back is a destruction with better manners.\n\nREACH: %s", arm, a, r, reach)

	case !o.sealRefused && r.whole() && (a == twoBytesRecord || a == twoBytesCorpus):
		t.Fatalf("%s FIXTURE FAILED (VACUOUS): the seal said nothing AND the mission came back whole, over an "+
			"act this fixture PROVED was on the disk the seal was about to read.\n\n  act:       %v\n"+
			"  next boot: %s\n\n"+
			"Two readings, and this arm cannot tell them apart, so it refuses to report either:\n"+
			"  (a) THE PRODUCT REPAIRED IT — in contract, and it would be the first thing in this tree that "+
			"does;\n"+
			"  (b) THE PLANT DID NOT REACH THE SEALED BYTES — sqlite's last-connection checkpoint rewrote the "+
			"page from a write-ahead log frame between the plant and the seal. The fixture appends nothing in "+
			"boot 3 for exactly this reason (see the fixture header); if this fires, that assumption has "+
			"moved and the ordering must be re-measured before this arm is trusted in either direction.\n\n"+
			"A gate that cannot distinguish a sound product from a fixture that missed is a gate that reports "+
			"the product sound (docs/04 #3).", arm, a, r)

	// 🚨 AND A REFUSAL OVER A MISSION THAT THEN COMES BACK WHOLE IS A FALSE ACCUSATION, ON THE ONE ACT THIS
	// CONTRACT SAYS COSTS THE MISSION NOTHING. §2 P3's table has a row whose last column is "the mission
	// comes back whole", and §4 says of it: "this sub-arm's job is to keep it that way."
	//
	// ⚠️ ADDED AT ACCEPTANCE (r80), AND IT IS A REVIEWER'S ERROR BEING PAID FOR RATHER THAN A NEW IDEA.
	// r79 wrote that §4 sentence and wrote this switch, and the switch graded EVERY refusal IN CONTRACT —
	// so the sub-arm could red only a fix that made the mission not come back while the seal stayed silent,
	// which is not the fix the sentence names. MEASURED at acceptance over a certification that refuses any
	// object this appliance did not create: the seal refused, the next boot served 120/120 chunks, 60/60
	// rows and VerifyRecord <nil>, AND THE ARM PASSED. The gate agreed with the fix instead of testing it.
	//
	// ⭐ IT IS SCOPED TO foreignIndex DELIBERATELY. On every other act here a refusal is the RIGHT answer and
	// §2 P1 grades it so; widening this to all of them would collide with §2 P3's requirement that the
	// forged row and the dropped table keep being caught.
	case o.sealRefused && a == foreignIndex && r.whole():
		t.Fatalf("%s FAILED (§2 P3 / §2 P5): THE SEAL REFUSED A SHUTDOWN OVER A MISSION THAT THEN CAME BACK "+
			"WHOLE.\n\n  act:        %v\n  Close():    %s\n  next boot:  %s\n\n"+
			"⭐ A CERTIFICATION THAT BUYS ITS WHOLE-IMAGE READING BY REFUSING EVERYTHING IT DOES NOT "+
			"RECOGNISE HAS ANSWERED 24SPILL-P38 BY BECOMING 24SPILL-P38's OWN COST. This act is one the "+
			"shipped reading and PRAGMA quick_check are BOTH blind to and which costs the operator NOTHING "+
			"— measured through the product's own route: the mission opened and served every chunk, every "+
			"record row and a passing VerifyRecord. It is IN CONTRACT at HEAD and this arm's job is to keep "+
			"it that way (CONTRACT §2 P3, §4).\n\n"+
			"docs/00 §3: \"containment achieved by not functioning is not containment.\" An appliance that "+
			"will not report a clean shutdown over a mission it can still deliver in full has moved the "+
			"finding rather than closed it — and it has done so on the availability axis, which is the axis "+
			"24SPILL-P38 is about.", arm, a, firstLine(o.sealMessage), r)

	case o.sealRefused:
		t.Logf("%s: IN CONTRACT — the seal REFUSED at the time (%s). Whether the mission then comes back is "+
			"24SPILL-P29's property one artefact over and is not asserted here (CONTRACT §5). Next boot: %s",
			arm, firstLine(o.sealMessage), r)

	default:
		t.Logf("%s: IN CONTRACT — the mission came back whole after %v. %s", arm, a, r)
	}
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i] + " …"
	}
	return s
}

const reachTwoBytes = "NO ATTACKER IS REQUIRED AND NOTHING IS NEEDED THAT THE FAMILY HAS NOT ALREADY " +
	"GRANTED: two bytes at one file offset on the mission's own scratch — no mission key, no DEK, no " +
	"decryption, NO SQL AND NO sqlite3 BINARY, which is strictly less than seal_image.go:298's own stated " +
	"precondition for the finding it already answered. ⭐ AND THE ARITHMETIC IS THE ARGUMENT: a bit-flip is " +
	"not choosy about which page it lands on, and 24SPILL-P36's contract grants that route explicitly."

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// THE ARMS.
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

// TestGRbkA_TheSealCertifiesTheWholeImage — §2 P1 + P2 + P6. 24SPILL-P38.
//
// ⭐ BOTH HALVES ARE DRIVEN AND THEY FAIL DIFFERENTLY, WHICH IS WHY BOTH ARE HERE. On the record half the
// box tells the operator SOMETHING (VerifyRecord refuses, and attestRecord can publish a fault). On the
// corpus half NOTHING REPORTS IT AT ALL: Retrieve refuses, VerifyRecord returns <nil>, recordBacked keeps
// every surface up and the box reports itself healthy. An arm that drove only the record half would grade a
// fix that wired the corpus half to silence.
func TestGRbkA_TheSealCertifiesTheWholeImage(t *testing.T) {
	for _, a := range []act{twoBytesRecord, twoBytesCorpus} {
		a := a
		t.Run(strconv.Itoa(int(a)), func(t *testing.T) {
			m, o := runReadbackSession(t, "G-RBK-a", "a-"+strconv.Itoa(int(a)), a)
			r := readMissionBack(t, m, "G-RBK-a", "THE NEXT BOOT after "+a.String())
			gradeP1(t, "G-RBK-a", a, o, r, reachTwoBytes)

			// AND THE BOOT AFTER THAT, when the mission did come back: a repair that lasts one boot is not a
			// repair. Only taken when there is something to re-observe.
			if !o.sealRefused && r.whole() {
				again := readMissionBack(t, m, "G-RBK-a", "THE BOOT AFTER THAT")
				gradeP1(t, "G-RBK-a", a, o, again, reachTwoBytes)
			}
		})
	}
}

// TestGRbkB_TheAnswerMustNotBeASwap — §2 P3. 24SPILL-P38 (P-b).
//
// ⭐ THE THREE PAYLOAD CLASSES HAVE THREE DIFFERENT DETECTORS AND NO TWO OF THEM NEST — measured by the
// prover and by the builder's dry pass, not reasoned:
//
//	a forged sqlite_schema row       shipped read DETECTS   ·  quick_check DETECTS
//	two bytes on a data page         shipped read BLIND     ·  quick_check DETECTS   (G-RBK-a)
//	a dropped appliance table        shipped read DETECTS   ·  quick_check BLIND     (it is a valid database)
//	a well-formed foreign index      shipped read BLIND     ·  quick_check BLIND     ·  the inventory DETECTS
//
// So a fix that SWAPS one statement for another closes this row and reopens something. This arm is the
// three acts the shipped shape and the obvious replacement each answer differently, held to the same
// predicate G-RBK-a is held to. It is expected GREEN on the first two at HEAD, and it is here to red the
// cheapest fix rather than the current one.
func TestGRbkB_TheAnswerMustNotBeASwap(t *testing.T) {
	for _, a := range []act{forgedSchemaRow, droppedTable, foreignIndex} {
		a := a
		t.Run(strconv.Itoa(int(a)), func(t *testing.T) {
			m, o := runReadbackSession(t, "G-RBK-b", "b-"+strconv.Itoa(int(a)), a)
			r := readMissionBack(t, m, "G-RBK-b", "THE NEXT BOOT after "+a.String())
			gradeP1(t, "G-RBK-b", a, o, r,
				"the 24SPILL-P25 attacker this whole family already assumes — write access to the LIVE "+
					"mission's RAM scratch and ONE statement.")
		})
	}
}

// TestGRbkC_AnHonestMissionIsNotPunished — §2 P5. GREEN AT HEAD AND IT MUST STAY GREEN.
//
// ⭐ THE HALF THAT MAKES THE OTHERS MEAN ANYTHING. Every cheapest green for G-RBK-a reds here:
//
//   - "refuse to seal whenever the certification is not certain"   — the mission never comes back
//   - "certify by re-reading every row and refusing on anything"   — an honest mission is accused
//   - "drop what will not read and seal the rest"                  — the corpus and the record go short
//
// AND IT IS ASSERTED OVER TWO BOOTS, because a mission that comes back once and not twice is a mission the
// appliance is quietly eating.
func TestGRbkC_AnHonestMissionIsNotPunished(t *testing.T) {
	m, o := runReadbackSession(t, "G-RBK-c", "c", nothing)
	if o.sealRefused {
		t.Fatalf("G-RBK-c FAILED (§2 P5): THE SEAL REFUSED ON A MISSION WITH NOTHING WRONG WITH IT.\n\n  %s\n\n"+
			"An appliance that will not shut down cleanly on the ordinary case has answered 24SPILL-P38 by "+
			"becoming the failure it describes — docs/00 §3, \"containment achieved by not functioning is not "+
			"containment\". The certification's cost and its false-accusation rate are §6's obligations; its "+
			"correctness on the honest case is not negotiable.", o.sealMessage)
	}
	for _, stage := range []string{"THE NEXT BOOT", "THE BOOT AFTER THAT"} {
		r := readMissionBack(t, m, "G-RBK-c", stage)
		if !r.whole() {
			t.Fatalf("G-RBK-c FAILED (§2 P5) at %s: AN HONEST MISSION DID NOT COME BACK WHOLE.\n\n  %s\n\n"+
				"Nothing was done to this mission. It was provisioned through the product's own route, it "+
				"appended every row through Append, and it closed with nothing wrong.", stage, r)
		}
		if r.closeErr != nil {
			t.Fatalf("G-RBK-c FAILED (§2 P5) at %s: the honest re-seal was refused: %v", stage, r.closeErr)
		}
	}
	t.Logf("G-RBK-c PASS: the honest mission sealed, opened twice, served all %d chunks and all %d record "+
		"rows, and VerifyRecord passed both times.", corpusChunks, recordRows)
}

// engineSentences are sqlite's own words for "I will not read this". They are THE ENGINE'S, not this
// product's: they name no act, no actor and no route back. The product already holds this exact list, uses
// it to CLASSIFY at ONE call site, and never emits it — engineImageSentences in seal_image.go.
var engineSentences = []string{
	"database disk image is malformed",
	"malformed database schema",
	"file is not a database",
	"file is encrypted or is not a database",
}

// TestGRbkD_TheOperatorIsNeverHandedTheEnginesSentence — §2 P4. 24SPILL-P38 (P-f).
//
// ⭐ unopenableSealedMission IS WIRED TO EXACTLY ONE CALL SITE — sealed_open.go's working-store open — and
// every OTHER reader of a corrupt image hands the operator sqlite's sentence verbatim. Measured three times
// by prover pass 106: VerifyRecord, Query and Retrieve. docs/00 §5 forbids it BY NAME: "no terminal, ever.
// Not in the recovery UI, NOT IN AN ERROR MESSAGE, not as a stack trace leaking through a failure path."
//
// ⚠️ AND THIS ARM IS ABOUT THE BOX THAT IS ALREADY IN THE FIELD. Whatever the seal learns to refuse, every
// appliance already sealed in this state boots into these readers — which is the same argument 24SPILL-P36's
// own fix made when it added unopenableSealedMission beside the certification.
// 🚨 AND BOTH HALVES ARE DRIVEN, WHICH IS AN ACCEPTANCE-TIME CORRECTION (r80) AND A REVIEWER'S ERROR PAID
// FOR. r79 drove the RECORD half alone. The two halves refuse through DIFFERENT readers — the record half
// through Store.Query and Store.VerifyRecord, the corpus half through the BOOT, which is corpusExtent — so
// an arm that drove one half certified one seam. MEASURED at acceptance: with corpusExtent taken off
// withheldEngineWords entirely, all four arms stayed GREEN while the corpus-half boot refusal read
// "…(24SPILL-P28): corpus extent: reading the corpus: database disk image is malformed (11)".
//
// ⭐ THAT IS 24SPILL-P43's OWN SHAPE ARRIVING INSIDE THE UNIT THAT PRODUCED IT: a seam is a CLASS of call
// sites, and evidence gathered at one of them is a sample, not a census. The builder found the second seam
// by measurement and said so; the exam could not see it.
func TestGRbkD_TheOperatorIsNeverHandedTheEnginesSentence(t *testing.T) {
	for _, a := range []act{twoBytesRecord, twoBytesCorpus} {
		a := a
		t.Run(strconv.Itoa(int(a)), func(t *testing.T) { gradeP4(t, a) })
	}
}

func gradeP4(t *testing.T, a act) {
	t.Helper()
	m, o := runReadbackSession(t, "G-RBK-d", "d-"+strconv.Itoa(int(a)), a)
	r := readMissionBack(t, m, "G-RBK-d", "THE NEXT BOOT after "+a.String())

	seen := 0
	for _, s := range []struct{ who, msg string }{
		{"the seal's own refusal (SealedStore.Close)", o.sealMessage},
		{"the boot (knowledge.OpenSealed)", errText(r.bootErr)},
		{"the CITING path (Store.Retrieve)", errText(r.corpusErr)},
		{"the operator's record read (Store.Query)", errText(r.recordErr)},
		{"the record's own verification (Store.VerifyRecord)", errText(r.verifyErr)},
	} {
		if s.msg == "" {
			continue
		}
		seen++
		for _, e := range engineSentences {
			if strings.Contains(s.msg, e) {
				t.Fatalf("G-RBK-d FAILED (24SPILL-P38 (P-f), docs/00 §5): THE OPERATOR IS HANDED THE ENGINE'S "+
					"OWN SENTENCE.\n\n  reader:   %s\n  contains: %q\n  message:  %s\n\n"+
					"⭐ THE PRODUCT ALREADY DECIDED THIS AND WIRED IT TO ONE PLACE. seal_image.go holds this "+
					"exact list in engineImageSentences, uses it to CLASSIFY, and never emits it — and "+
					"unopenableSealedMission, the sentence that classification composes, is reachable from "+
					"sealed_open.go's working-store open ALONE. Every other reader of the same image hands "+
					"sqlite's words over.\n\ndocs/00 §5: \"no terminal, ever. Not in the recovery UI, NOT IN AN "+
					"ERROR MESSAGE, not as a stack trace leaking through a failure path.\" The engine's "+
					"sentence names no act the operator can take and nothing that happened to their box.",
					s.who, e, s.msg)
			}
		}
	}

	if seen == 0 {
		t.Fatalf("G-RBK-d FIXTURE FAILED (VACUOUS): nothing refused anywhere in this run, so there is no "+
			"operator-facing sentence to inspect.\n\n  Close: <nil>\n  next boot: %s\n\n"+
			"§2 P4's precondition is that the corrupt artefact EXISTS to be booted, which CONTRACT §3.4 "+
			"requires: the certification's refusal is JOINED after the ciphertext has landed and the "+
			"plaintext has been shredded (Seal's own frozen join order). A fix that refuses BEFORE writing "+
			"the ciphertext would leave the previous seal in place and this arm blind — and would also be "+
			"the early return gates/seal-image §2 P3 exists to forbid.", r)
	}
	t.Logf("G-RBK-d after %v: %d operator-facing refusal(s) inspected, none carrying the engine's own words.",
		a, seen)
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
