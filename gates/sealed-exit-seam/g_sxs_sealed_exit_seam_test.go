//go:build gate

// G-SXS-a/b — OPEN-FINDINGS 24SPILL-P47 (MED) merged with H-b82-4: THE SEAM'S CLASS IS EVERY OPERATOR-FACING
// EXIT OF THE PACKAGE, AND `knowledge.OpenSealed` — THE BOOT EVERY FIELD BOX TAKES — IS NOT ON IT.
//
// REVIEWER-AUTHORED, GATE FIRST, BEFORE THE FIX. The frozen property, its six halves, the constraints on the
// fix's shape and the residuals this unit deliberately does NOT close are gates/sealed-exit-seam/CONTRACT.md.
//
// ⭐ MEASURED BY PROVER 113, one fresh sealed mission per page, an honest FTS corpus promoted through the
// product's own ReopenCorpus, the two-byte 24SPILL-P38 act planted on the LIVE scratch, sealed by the
// product's own Close, re-booted — 2 of 14 damageable leaf pages make the BOOT return
//
//	knowledge: sealed store "/var/folders/…/store.db": knowledge: the search index "corpus_fts" …
//	rebuilding it from the attested corpus failed: database disk image is malformed (11) (24SPILL-P30)
//
// via corpus_index.go:342 (fts5Rebuild) at seal_corpus.go:412 (corpusIndexSeamOpen).
//
// 🚨 AND EVERY GATE IN THIS FAMILY IS ok AT HEAD WITH IT LIVE, FOR TWO REASONS. (i) withheldEngineWords has
// EIGHT call sites and NONE of them is in sealed_open.go, while gates/engine-words-seam §2 P3 censuses
// *knowledge.Store's exported METHOD SET — a class in the method axis of ONE TYPE and a SAMPLE of the
// package. (ii) ⭐ THE DAMAGE CLASS IS A PROPERTY OF THE FIXTURE'S SCHEMA, AND A PAGE SWEEP IS ONLY AS WIDE
// AS THE TABLES THE FIXTURE HAS: G-EWS-d's fixture and the builder's own H-b82-4 census are BOTH record-only
// (zero corpus_chunk, zero corpus_fts, counted), so corpus_index.go:342 is unreachable from every arm either
// of them runs. That second law is G-SXS-c's, and it is why this unit exists rather than a sixth G-EWS arm.

package sealedexitseam

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	"superconductor/api/envelope"
	"superconductor/services/knowledge"
)

const (
	// The fixture is sized so that the record, the corpus AND the search index each own several b-tree leaf
	// pages — G-SXS-c's floor asserts exactly that, mechanically, before any verdict is taken. It is kept as
	// small as that floor allows because Q4 costs TWO SEALED BOOTS AND ONE SEAL PER PAGE.
	recordRows      = 16
	recordBodyBytes = 384
	corpusChunks    = 12
	chunkTextBytes  = 320

	scratchMB = 64

	// closeBudget bounds SealedStore.Close. A certification that walks the whole image is a cost
	// gates/seal-readback §6.3 prices; one that never returns is a gate that never reports.
	closeBudget = 180 * time.Second

	// sweepPageLimit bounds the sweep. It is a FIXTURE bound and not a product one, and it FAILS rather than
	// truncates. ⚠️ NO SILENT CAPS — a truncated sweep reporting "clean" reads as "covered everything" when it
	// did not.
	sweepPageLimit = 120
)

// engineSentences are sqlite's own words for "I will not read this". They are THE ENGINE'S, not this
// product's: they name no act, no actor and no route back. The product holds this exact list
// (engineImageSentences, seal_image.go:541), uses it to CLASSIFY, and never emits it. Re-declared here rather
// than imported because it is unexported — and because an exam that read the product's list would go green
// over a fix that shortened it.
//
// ⚠️ THIS UNIT IS THE CALL-SITE AXIS AND NOT THE SENTENCE AXIS. 24SPILL-P46 is the row for sqlite's OTHER
// words (`disk is full (13)`, `readonly database (1544)`, `unable to open database file (14)`), it is the
// next item in the reviewer queue, and it is invisible to every arm here BY CONSTRUCTION. CONTRACT §5.
var engineSentences = []string{
	"database disk image is malformed",
	"malformed database schema",
	"file is not a database",
	"file is encrypted or is not a database",
}

func sentenceIn(msg string) string {
	for _, s := range engineSentences {
		if strings.Contains(msg, s) {
			return s
		}
	}
	return ""
}

// theCauseIsStillReachable walks err's Unwrap chain and reports whether the ENGINE'S OWN SENTENCE is
// reachable behind a rendering that does not carry it. That is the seam FIRING, observed from outside, and it
// is CONTRACT §2 Q5 — the half that keeps Q1's sweep from being a tautology. It pins no product string.
func theCauseIsStillReachable(err error) bool {
	for c := errors.Unwrap(err); c != nil; c = errors.Unwrap(c) {
		if sentenceIn(c.Error()) != "" {
			return true
		}
	}
	return false
}

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// THE FIXTURE. Its own copy, deliberately (b42: a shared helper edited for a new unit is how an accepted
// unit's mutants go vacuous on a refactor that changed no behaviour).
//
// ⭐ AND IT IS A MISSION, WHICH IS THE WHOLE POINT OF THIS UNIT. A record, a corpus, and a SEARCH INDEX,
// promoted through the product's own front door. CONTRACT §4.
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

type mission struct {
	dir        string
	sealedPath string
	id         string
	dek        []byte
	anchorKey  []byte
}

func newMission(t *testing.T, tag string) *mission {
	t.Helper()
	return missionIn(t.TempDir(), tag)
}

// missionIn is the recipe cmd/scd uses: the DEK is PBKDF2 over the mission id in the product, and any 32-byte
// key the caller keeps is equivalent for these arms — what matters is that the SAME key opens the copy.
func missionIn(dir, tag string) *mission {
	id := "sxs-" + tag
	sum := sha256.Sum256([]byte("sc-mission:" + id))
	ah := sha256.Sum256([]byte("sc-anchor:" + id))
	return &mission{
		dir:        dir,
		sealedPath: filepath.Join(dir, "store.db"),
		id:         id,
		dek:        sum[:],
		anchorKey:  ah[:],
	}
}

func (m *mission) open() (*knowledge.SealedStore, error) {
	return knowledge.OpenSealed(m.sealedPath, m.dek, m.id, scratchMB)
}

func (m *mission) mustOpen(t *testing.T, stage string) *knowledge.SealedStore {
	t.Helper()
	ss, err := m.open()
	if err != nil {
		t.Fatalf("%s: opening the sealed mission was refused: %v", stage, err)
	}
	if aerr := ss.InstallAnchorKey(m.anchorKey); aerr != nil {
		_ = ss.Close()
		t.Fatalf("%s: installing the anchor key was refused: %v", stage, aerr)
	}
	return ss
}

func closeWithin(t *testing.T, ss *knowledge.SealedStore, stage string) error {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- ss.Close() }()
	select {
	case err := <-done:
		return err
	case <-time.After(closeBudget):
		t.Fatalf("%s FAILED: SealedStore.Close did not return within %s. docs/00 §3, \"containment achieved "+
			"by not functioning is not containment\".", stage, closeBudget)
		return nil
	}
}

func recordIDOf(i int) string { return "sxs-rec-" + strconv.Itoa(i) }

func envelopeAt(t *testing.T, i int) envelope.Envelope {
	t.Helper()
	base := time.Date(2026, 8, 11, 3, 0, 0, 0, time.UTC)
	body := []byte(`{"n":` + strconv.Itoa(i) + `,"pad":"` + strings.Repeat("y", recordBodyBytes) + `"}`)
	e, err := envelope.New(recordIDOf(i), base.Add(time.Duration(i)*time.Second),
		envelope.Answer, envelope.Measured,
		envelope.Producer{Model: "m", Tier: "T1", PromptVersion: "v1"}, body)
	if err != nil {
		t.Fatalf("SETUP: building record envelope %d: %v", i, err)
	}
	return e
}

func chunkTextOf(i int) string {
	return "chunk " + strconv.Itoa(i) + " sealedexit corpus " + strings.Repeat("z", chunkTextBytes)
}

// stageCorpus writes a corpus into a staged file whose schema knowledge.Open creates — the way the product's
// corpus really arrives — AND indexes every chunk into corpus_fts.
//
// ⭐ THE fts5 ROWS ARE THE POINT. corpus_index.go:342 (fts5Rebuild) is reachable only from a mission that HAS
// a search index, and both pieces of evidence this family already holds were record-only. G-SXS-c asserts
// mechanically that the index reached the damage class; this is where it comes from.
func stageCorpus(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "staged-corpus.db")
	st, err := knowledge.Open(path)
	if err != nil {
		t.Fatalf("SETUP: creating the staged corpus: %v", err)
	}
	if cerr := st.Close(); cerr != nil {
		t.Fatalf("SETUP: closing the staged corpus: %v", cerr)
	}
	db, oerr := sql.Open("sqlite", "file:"+path)
	if oerr != nil {
		t.Fatalf("SETUP: raw open of the staged corpus: %v", oerr)
	}
	defer func() { _ = db.Close() }()
	for i := 0; i < corpusChunks; i++ {
		text := chunkTextOf(i)
		res, ierr := db.Exec(
			`INSERT INTO corpus_chunk (id, doc_id, text, retrieval_text, provenance, loc_start, loc_end, ingest_id, ingest_time)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			"chunk-"+strconv.Itoa(i), "doc-"+strconv.Itoa(i)+".pdf", text, text,
			"doc-"+strconv.Itoa(i)+".pdf#p1", 0, len(text), "ingest-1", "2026-08-11T00:00:00Z")
		if ierr != nil {
			t.Fatalf("SETUP: staging chunk %d: %v", i, ierr)
		}
		rowid, rerr := res.LastInsertId()
		if rerr != nil {
			t.Fatalf("SETUP: rowid of staged chunk %d: %v", i, rerr)
		}
		if _, ferr := db.Exec(`INSERT INTO corpus_fts (rowid, retrieval_text) VALUES (?, ?)`, rowid, text); ferr != nil {
			t.Fatalf("SETUP: indexing staged chunk %d: %v", i, ferr)
		}
		// The PER-SOURCE locator table (docs/02 L2.4 invariant (h)). ⚠️ IT IS HERE BECAUSE G-SXS-c ASKED FOR
		// IT: a table left empty by the fixture contributes no page and would have to be excluded by hand,
		// and an exclusion is a hole where a row would have been a measurement.
		if _, serr := db.Exec(
			`INSERT INTO corpus_chunk_source (chunk_id, seq, doc_id, loc_start, loc_end, loc_page)
			 VALUES (?, ?, ?, ?, ?, ?)`,
			"chunk-"+strconv.Itoa(i), 0, "doc-"+strconv.Itoa(i)+".pdf", 0, len(text), 1); serr != nil {
			t.Fatalf("SETUP: staging the per-source locator of chunk %d: %v", i, serr)
		}
	}
	return path
}

// workDB is the mission's working database on the scratch.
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

// provisionHonestMission builds the mission the whole unit is quantified over: a corpus with a search index
// promoted through ReopenCorpus, a record written through Append, sealed by the product's own Close. It
// returns the mission (whose dir is the per-page TEMPLATE) and a snapshot of the honest working image.
//
// 🚨 AND THE SNAPSHOT IS TAKEN ON THE SECOND BOOT, NOT THE FIRST, BECAUSE A WRITE AGAINST A WAL-MODE PATH
// LANDS IN <db>-wal AND NOT IN <db>. MEASURED, by this arm's own first run: a snapshot of the LIVE work.db
// taken while boot 1 still held it reported `record` 0 rows, `record_anchor` 0 rows, `record_keyed` 0 rows
// and FIVE damageable pages — every append was in the WAL. ⭐ G-SXS-c CAUGHT IT, which is what a schema
// census is for: the page sweep would have run happily over an image that did not contain the record. The
// seal materialises the whole image, so the boot AFTER it is where the fixture is real.
//
// ⚠️ AND THE BOX IS PROVEN WHOLE BEFORE IT IS TOUCHED (CONTRACT §4): on that same second boot VerifyRecord
// answers, the citing path answers, the record read answers, and both seals are clean. An arm whose mission
// was already broken when it was attacked reports a finding it inherited.
func provisionHonestMission(t *testing.T, arm, tag string) (*mission, string) {
	t.Helper()
	m := newMission(t, tag)
	ctx := context.Background()

	// ---- BOOT 1: provision and do the work, honestly. ----
	ss := m.mustOpen(t, arm+" SETUP boot 1 (provision)")
	if _, err := ss.ReopenCorpus(stageCorpus(t)); err != nil {
		_ = ss.Close()
		t.Fatalf("%s SETUP: promoting the corpus through the product's own front door was refused: %v", arm, err)
	}
	for i := 0; i < recordRows; i++ {
		if aerr := ss.Store.Append(ctx, envelopeAt(t, i)); aerr != nil {
			_ = ss.Close()
			t.Fatalf("%s SETUP: appending honest row %d of %d: %v", arm, i, recordRows, aerr)
		}
	}
	if cerr := closeWithin(t, ss, arm+" SETUP boot 1"); cerr != nil {
		t.Fatalf("%s SETUP FAILED: the honest Close of boot 1 was refused: %v", arm, cerr)
	}

	// ---- BOOT 2: the mission as an appliance in the field holds it — and where the image is WHOLE. ----
	ss = m.mustOpen(t, arm+" SETUP boot 2 (the honest image)")
	if verr := ss.Store.VerifyRecord(ctx); verr != nil {
		_ = ss.Close()
		t.Fatalf("%s SETUP FAILED: VerifyRecord refuses BEFORE anything was done to this mission: %v", arm, verr)
	}
	chunks, rerr := ss.Store.Retrieve(ctx, knowledge.RetrieveQuery{TopK: 5, Text: "sealedexit"})
	if rerr != nil {
		_ = ss.Close()
		t.Fatalf("%s SETUP FAILED: the CITING path refuses on an honest mission: %v", arm, rerr)
	}
	if len(chunks) == 0 {
		_ = ss.Close()
		t.Fatalf("%s SETUP FAILED: the citing path answered with ZERO chunks on an honest mission of %d "+
			"indexed chunks. The search index this unit is quantified over is not serving, so a sweep over it "+
			"would grade nothing (docs/04 #3).", arm, corpusChunks)
	}
	if _, qerr := ss.Store.Query(ctx, knowledge.Query{Limit: recordRows}); qerr != nil {
		_ = ss.Close()
		t.Fatalf("%s SETUP FAILED: the record read refuses on an honest mission: %v", arm, qerr)
	}

	snap := filepath.Join(t.TempDir(), "honest-work-snapshot.db")
	copyFile(t, workDB(t, ss), snap)

	if cerr := closeWithin(t, ss, arm+" SETUP boot 2"); cerr != nil {
		t.Fatalf("%s SETUP FAILED: the honest Close of boot 2 was refused: %v", arm, cerr)
	}
	return m, snap
}

func copyFile(t *testing.T, src, dst string) {
	t.Helper()
	b, err := os.ReadFile(src) // #nosec G304 -- the fixture's own file
	if err != nil {
		t.Fatalf("SETUP: reading %s: %v", src, err)
	}
	if werr := os.WriteFile(dst, b, 0o600); werr != nil {
		t.Fatalf("SETUP: writing %s: %v", dst, werr)
	}
}

// copyMission copies the WHOLE sealed artefact.
//
// 🚨 A SEALED MISSION IS TWO ARTEFACTS, NOT ONE — store.db AND the commitment published beside it. The
// builder paid for this at the r82 dry pass: a one-file copy makes every boot refuse with 24SPILL-P27's
// half-restore message, CORRECTLY, and an arm that read that as a product refusal would be measuring its own
// fixture. So this asserts what it moved instead of assuming it.
func copyMission(t *testing.T, src, dst string) {
	t.Helper()
	entries, err := os.ReadDir(src)
	if err != nil {
		t.Fatalf("SETUP: reading the sealed mission template %s: %v", src, err)
	}
	n := 0
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		copyFile(t, filepath.Join(src, e.Name()), filepath.Join(dst, e.Name()))
		names = append(names, e.Name())
		n++
	}
	if n < 2 {
		t.Fatalf("SETUP FAILED: the sealed mission template %s holds %d file(s) (%v). A SEALED MISSION IS TWO "+
			"ARTEFACTS — the store and the commitment published beside it — and a one-file copy makes every "+
			"boot refuse with 24SPILL-P27's half-restore message, which this arm would read as a product "+
			"refusal. Measured by the builder at the r82 dry pass.", src, n, names)
	}
}

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// THE ACT. 24SPILL-P38's, verbatim in shape: TWO BYTES.
//
// ⚠️ THE DISCRIMINATOR IS THE IMAGE AND NEVER THE PRODUCT (CONTRACT §4). A page set defined as "the pages the
// product leaked on" is empty the day the fix lands and the arm passes VACUOUSLY.
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

type damage struct {
	page   int
	offset int64
	was    uint16
	now    uint16
}

func (d damage) String() string {
	return "page " + strconv.Itoa(d.page) + " (cell count " + strconv.Itoa(int(d.was)) + " -> " +
		strconv.Itoa(int(d.now)) + " at file offset " + strconv.FormatInt(d.offset, 10) + ")"
}

// damageablePages enumerates EVERY leaf table b-tree page of an image whose cell count the two-byte act can
// inflate. It is a property of the IMAGE, and G-SXS-c is the arm that asks which TABLES put those pages there
// — the axis 24SPILL-P47 was filed for.
func damageablePages(t *testing.T, snapshot string) []damage {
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
		t.Fatalf("SETUP: the snapshot is %d bytes at page size %d — too small to hold a data page",
			len(src), pageSize)
	}
	inflated := uint16(pageSize / 2) //nolint:gosec // pageSize is a 16-bit field by sqlite's own format

	var out []damage
	for p := 2; (p-1)*pageSize < len(src); p++ {
		off := (p - 1) * pageSize
		if src[off] != 0x0d { // a LEAF table b-tree page
			continue
		}
		cells := binary.BigEndian.Uint16(src[off+3 : off+5])
		if cells == 0 || cells >= inflated {
			continue
		}
		out = append(out, damage{page: p, offset: int64(off + 3), was: cells, now: inflated})
		if len(out) > sweepPageLimit {
			t.Fatalf("SETUP FAILED: this image has more than %d damageable leaf pages. The bound is a FIXTURE "+
				"bound; raise it deliberately rather than letting this arm grade a prefix of the class and "+
				"report it as the class.", sweepPageLimit)
		}
	}
	if len(out) == 0 {
		t.Fatalf("SETUP FAILED: no damageable leaf page in %s. This arm has no domain and reports NOTHING "+
			"about the product (docs/04 #3).", snapshot)
	}
	return out
}

// plantTwoBytes writes the act, having first PROVEN the page is still the page the enumeration recorded.
//
// ⚠️ THE PRECONDITION IS RE-READ AND NEVER ASSUMED (CONTRACT §4). The enumeration ran over a snapshot of the
// honest image; the plant happens on a LIVE scratch that a boot has already touched (record_keyed, the header
// change counter). A stale offset that silently planted nothing would make every arm here pass over a mission
// that was never damaged.
func plantTwoBytes(t *testing.T, path string, d damage, arm string) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_RDWR, 0o600) // #nosec G304 -- the fixture's own scratch
	if err != nil {
		t.Fatalf("%s SETUP: opening %s to plant the act: %v", arm, path, err)
	}
	defer func() { _ = f.Close() }()

	head := make([]byte, 5)
	if _, rerr := f.ReadAt(head, d.offset-3); rerr != nil {
		t.Fatalf("%s SETUP: reading the page header at %s: %v", arm, d, rerr)
	}
	if head[0] != 0x0d {
		t.Fatalf("%s FIXTURE FAILED: %s is no longer a leaf table b-tree page on the LIVE scratch (type 0x%02x). "+
			"The enumeration is stale and a plant here would damage nothing while every arm reported clean.",
			arm, d, head[0])
	}
	if got := binary.BigEndian.Uint16(head[3:5]); got != d.was {
		t.Fatalf("%s FIXTURE FAILED: %s holds cell count %d on the LIVE scratch, not the %d the enumeration "+
			"recorded. The boot rewrote this page; re-enumerate rather than planting a stale offset.",
			arm, d, got, d.was)
	}

	var buf [2]byte
	binary.BigEndian.PutUint16(buf[:], d.now)
	if _, werr := f.WriteAt(buf[:], d.offset); werr != nil {
		t.Fatalf("%s SETUP: planting the act at %s: %v", arm, d, werr)
	}
	if serr := f.Sync(); serr != nil {
		t.Fatalf("%s SETUP: syncing the act at %s: %v", arm, d, serr)
	}

	if _, rerr := f.ReadAt(head, d.offset-3); rerr != nil {
		t.Fatalf("%s SETUP: re-reading after the plant at %s: %v", arm, d, rerr)
	}
	if got := binary.BigEndian.Uint16(head[3:5]); got != d.now {
		t.Fatalf("%s SETUP FAILED: THE PLANT DID NOT LAND at %s — the page still reads %d. A mutation that "+
			"applies perfectly and changes nothing is this family's own paid-for defect (docs/04 #3).",
			arm, d, got)
	}
}

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// THE EXITS. CONTRACT §2 Q1 ∧ Q2.
//
// ⭐ THE POPULATION IS THE PACKAGE, NOT *Store. withheldEngineWords has EIGHT call sites and none of them is
// in sealed_open.go. gates/engine-words-seam §2 P3 reflects over *knowledge.Store's exported methods, which
// CANNOT SEE a package-level function — and knowledge.OpenSealed is one.
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

type reading struct {
	exit string // the census key: `Name` for a package function, `Type.Name` for a method
	who  string // what the operator was doing
	err  error
}

// censusExclusions are the exits this unit does NOT drive, each with the reason it cannot be an operator-facing
// carrier of the engine's sentence on a damaged mission image. ⚠️ EVERY ENTRY IS A REVIEWER DECISION AND IS
// CONTESTABLE; a fix that makes one of these wrong should say so rather than route around it.
var censusExclusions = map[string]string{
	"Encrypt": "a primitive over a byte slice (seal_crypto.go:83). It never opens a database, so no read of " +
		"a damaged b-tree can reach it — provable from the signature alone, which is the level a gate should " +
		"assert at.",
	"Decrypt": "the same, seal_crypto.go:107.",
	"OpenSealedDB": "reached from OUTSIDE services/knowledge by NOTHING — measured over the tree, the only " +
		"caller is sealed_open.go:423, inside OpenSealed itself, which IS driven. Its operator-facing exit is " +
		"OpenSealed.",
	"SealedDB.Seal": "the same: a *SealedDB is obtainable only from OpenSealedDB, and this is the call " +
		"SealedStore.Close makes. Driven transitively on every page of the sweep.",
	"SealedDB.Scrub": "the same, through SealedStore.Zeroize.",
	"SweepOrphanedScratch": "driven transitively by EVERY OpenSealed in the sweep (sealed_open.go:364) — the " +
		"product runs it on every boot. Driving it directly would detach volumes this fixture is holding.",
}

// drivenExits is the exit list driveEveryExit is REQUIRED to produce, declared once so G-SXS-b can compare it
// to the package without paying for a sealed boot. ⭐ THE SWEEP PROVES THIS LIST IS REAL AND THE CENSUS PROVES
// IT IS THE CLASS — each half catches the other's lie, and neither is sufficient alone.
var drivenExits = []string{
	"OpenSealed",
	"SealedStore.InstallAnchorKey",
	"SealedStore.ReopenCorpus",
	"Store.InstallAnchorKey",
	"Store.Append",
	"Store.Query",
	"Store.Retrieve",
	"Store.VerifyRecord",
	"Store.CorpusIndexCustody",
	"CorpusIndexFinding.Operator",
	"ReopenUnsealed",
	"Store.Close",
	"SealedStore.Close",
	"Open",
	"WorkingPlaintextGone",
	"RepairRecordAnchor",
	"RepairMissionCommitment",
	"ShredCorpusFile",
	"ShredStagingDir",
	"ShredOwnedRoot",
	"SealedStore.Zeroize",
}

// driveEveryExit boots the damaged mission the way cmd/scd boots one and calls every exit on drivenExits,
// collecting what each returned. THE BOOT IS THE HEADLINE (24SPILL-P47) and it is the first reading.
//
// ⚠️ ORDER IS LOAD-BEARING. The destructive exits — the shredders, RepairMissionCommitment, Zeroize — come
// after every reading that needs the artefact intact, and Zeroize is LAST because it is also the teardown:
// SealedStore.Close returns early when Store.Close errors (sealed_open.go:547) and therefore never reaches
// detachScratch, so an iteration that ended at Close would leak one mounted 64 MB RAM volume of mission
// plaintext PER PAGE.
func driveEveryExit(t *testing.T, m *mission, d damage, damagedWork string) []reading {
	t.Helper()
	ctx := context.Background()
	var out []reading

	// ⭐ THE BOOT EVERY FIELD BOX TAKES ON EVERY START. cmd/scd/main.go:210 renders what this returns.
	ss, boot := m.open()
	out = append(out, reading{"OpenSealed", "the boot every field box takes (knowledge.OpenSealed)", boot})
	if ss == nil {
		return out
	}

	out = append(out, reading{"SealedStore.InstallAnchorKey",
		"the mission key being installed (SealedStore.InstallAnchorKey)", ss.InstallAnchorKey(m.anchorKey)})

	if st := ss.Store; st != nil {
		out = append(out, reading{"Store.InstallAnchorKey",
			"the served store's key install (Store.InstallAnchorKey)", st.InstallAnchorKey(m.anchorKey)})
		out = append(out, reading{"Store.Append",
			"the record's own WRITER (Store.Append)", st.Append(ctx, envelopeAt(t, recordRows+1))})
		_, qerr := st.Query(ctx, knowledge.Query{Limit: recordRows})
		out = append(out, reading{"Store.Query", "the operator's record read (Store.Query)", qerr})
		_, rerr := st.Retrieve(ctx, knowledge.RetrieveQuery{TopK: 5, Text: "sealedexit"})
		out = append(out, reading{"Store.Retrieve", "the CITING path (Store.Retrieve)", rerr})
		out = append(out, reading{"Store.VerifyRecord",
			"the record's own verification (Store.VerifyRecord)", st.VerifyRecord(ctx)})

		// Returns a finding and a presence flag rather than an error (H-b82-6, still open). Its Operator()
		// rendering IS operator-facing by its own name, so it is read as text rather than as an error.
		finding, present := st.CorpusIndexCustody()
		out = append(out, reading{"Store.CorpusIndexCustody",
			"the corpus-index custody read (Store.CorpusIndexCustody)", nil})
		if present {
			if e := sentenceIn(finding.Operator()); e != "" {
				out = append(out, reading{"CorpusIndexFinding.Operator",
					"the custody finding as the OPERATOR reads it (CorpusIndexFinding.Operator)",
					errors.New(finding.Operator())})
			} else {
				out = append(out, reading{"CorpusIndexFinding.Operator",
					"the custody finding as the OPERATOR reads it (CorpusIndexFinding.Operator)", nil})
			}
		} else {
			out = append(out, reading{"CorpusIndexFinding.Operator",
				"the custody finding as the OPERATOR reads it (no finding published)", nil})
		}

		// cmd/scd/main.go:516 — the operator's corpus reload on the served store.
		reopened, uerr := knowledge.ReopenUnsealed(stageCorpus(t), st)
		out = append(out, reading{"ReopenUnsealed",
			"the operator's corpus reload (knowledge.ReopenUnsealed)", uerr})
		if reopened != nil && reopened != st {
			_ = reopened.Close()
		}
	}

	// ⭐ THE PROMOTION FRONT DOOR — RULING-H1-SCOPE (a) BY NAME, and 24SPILL-P47's SECOND SEAM
	// (corpusIndexSeamPromotion, sealed_open.go:263, composing the same corpus_index.go:342). Prover 113
	// CLEARED the promotion as fail-closed — 0 of 14 damaged staging artefacts accepted — AND recorded that
	// its refusal carries the same sentence. A fix that seams the boot and not this leaves the front door
	// leaking, which is CONTRACT §6.3's obligation on the builder's report.
	_, perr := ss.ReopenCorpus(stageCorpus(t))
	out = append(out, reading{"SealedStore.ReopenCorpus",
		"the corpus promotion front door (SealedStore.ReopenCorpus)", perr})

	sealErr := closeWithin(t, ss, "the sealed shutdown")
	out = append(out, reading{"SealedStore.Close", "the shutdown that re-seals (SealedStore.Close)", sealErr})

	// The unsealed door onto the SAME DAMAGED WORKING IMAGE, and the file-level reader cmd/scd's recovery
	// path uses. Each runs on a THROWAWAY COPY so nothing here disturbs a reading taken above.
	//
	// 🚨 AND THE ARGUMENT IS THE PLAINTEXT WORK IMAGE, NEVER THE SEALED ARTEFACT. THE REVIEWER'S OWN ERROR,
	// CAUGHT BY THIS ARM ON ITS FIRST FULL RUN: driving knowledge.Open at m.sealedPath produced
	// `file is not a database (26)` on page 3 and it graded NOTHING — a sealed store is CIPHERTEXT, that
	// refusal is identical on an HONEST mission, and no caller in the product ever hands Open a sealed path
	// (cmd/scd opens the working store; the sealed path only ever goes to OpenSealed). An arm that took that
	// as the finding would have been reporting its own fixture.
	scratch := t.TempDir()
	copyOfImage := filepath.Join(scratch, "work.db")
	copyFile(t, damagedWork, copyOfImage)
	st2, oerr := knowledge.Open(copyOfImage)
	out = append(out, reading{"Open", "the unsealed boot (knowledge.Open)", oerr})
	if st2 != nil {
		// Store.Close is driven HERE, on its own handle, rather than on the served store — closing the
		// served store out from under SealedStore.Close would be a fixture mistake reported as a product
		// refusal.
		out = append(out, reading{"Store.Close", "the store's shutdown (Store.Close)", st2.Close()})
	} else {
		out = append(out, reading{"Store.Close",
			"the store's shutdown (unreachable: knowledge.Open refused)", nil})
	}
	_, gerr := knowledge.WorkingPlaintextGone(copyOfImage)
	out = append(out, reading{"WorkingPlaintextGone",
		"the plaintext-gone check (knowledge.WorkingPlaintextGone)", gerr})

	// ⭐ THE OPERATOR'S OTHER REPAIR VERB — cmd/scd/record_repair.go:137, which renders what this returns
	// STRAIGHT ONTO THE OPERATOR'S SCREEN (24REC-P15, gates/record-fault-performable-act §5). It is driven on
	// its OWN throwaway copy of the damaged working image because it WRITES: the one cell it puts back would
	// otherwise change a reading taken above.
	//
	// ⚠️ AND THE ARGUMENT IS THE PLAINTEXT WORK IMAGE, NEVER THE SEALED ARTEFACT — the same correction this
	// arm already paid for on knowledge.Open two blocks up. cmd/scd hands this verb `<run-dir>/store.db`,
	// which is the unsealed store; a sealed mission gets NO command at all (record_repair.go:89).
	recordRepairDir := t.TempDir()
	recordRepairTarget := filepath.Join(recordRepairDir, "work.db")
	copyFile(t, damagedWork, recordRepairTarget)
	_, rrerr := knowledge.RepairRecordAnchor(ctx, recordRepairTarget)
	out = append(out, reading{"RepairRecordAnchor",
		"the operator's record-anchor repair verb (knowledge.RepairRecordAnchor)", rrerr})

	// The operator's repair verb — cmd/scd/repair.go:147 — on a full copy of the sealed artefact.
	repairDir := t.TempDir()
	copyMission(t, m.dir, repairDir)
	rm := missionIn(repairDir, strings.TrimPrefix(m.id, "sxs-"))
	_, rerr := knowledge.RepairMissionCommitment(rm.sealedPath, rm.dek, scratchMB)
	out = append(out, reading{"RepairMissionCommitment",
		"the operator's repair verb (knowledge.RepairMissionCommitment)", rerr})

	// The destroyers, on throwaway copies.
	shredDir := t.TempDir()
	shredTarget := filepath.Join(shredDir, "work.db")
	copyFile(t, damagedWork, shredTarget)
	out = append(out, reading{"ShredCorpusFile",
		"the corpus shredder (knowledge.ShredCorpusFile)", knowledge.ShredCorpusFile(shredTarget)})
	stagingDir := t.TempDir()
	copyMission(t, m.dir, stagingDir)
	out = append(out, reading{"ShredStagingDir",
		"the staging shredder (knowledge.ShredStagingDir)", knowledge.ShredStagingDir(stagingDir)})
	ownedDir := t.TempDir()
	copyMission(t, m.dir, ownedDir)
	out = append(out, reading{"ShredOwnedRoot",
		"the owned-root shredder (knowledge.ShredOwnedRoot)", knowledge.ShredOwnedRoot(ownedDir)})

	// LAST, and it is also the teardown: it detaches the scratch SealedStore.Close's early return can leave
	// mounted. The mission is a per-page throwaway copy, so destroying it costs the sweep nothing.
	ss2, reboot := m.open()
	if ss2 != nil {
		out = append(out, reading{"SealedStore.Zeroize", "the destruct verb (SealedStore.Zeroize)", ss2.Zeroize()})
	} else {
		out = append(out, reading{"SealedStore.Zeroize",
			"the destruct verb (unreachable: the mission would not re-open: " + errText(reboot) + ")", nil})
	}
	return out
}

func errText(err error) string {
	if err == nil {
		return "<nil>"
	}
	return err.Error()
}

// requireTheSweepDroveItsOwnList is the half that keeps drivenExits from being a wish. A list that named an
// exit driveEveryExit never calls would make G-SXS-b's census pass over an undriven exit — the census
// answering about itself instead of about the product.
func requireTheSweepDroveItsOwnList(t *testing.T, got []reading) {
	t.Helper()
	seen := map[string]bool{}
	for _, r := range got {
		seen[r.exit] = true
	}
	var missing []string
	for _, want := range drivenExits {
		if !seen[want] {
			missing = append(missing, want)
		}
	}
	var undeclared []string
	declared := map[string]bool{}
	for _, want := range drivenExits {
		declared[want] = true
	}
	for _, r := range got {
		if !declared[r.exit] {
			undeclared = append(undeclared, r.exit)
		}
	}
	sort.Strings(missing)
	sort.Strings(undeclared)
	if len(missing) > 0 || len(undeclared) > 0 {
		t.Fatalf("G-SXS-a FAILED (CONTRACT §2 Q2): THE DRIVE LIST AND THE DRIVE DISAGREE.\n\n"+
			"  declared on drivenExits but NOT driven: %v\n"+
			"  driven but NOT declared:                %v\n\n"+
			"drivenExits is what G-SXS-b's census compares against the package. A name on it that nothing "+
			"calls makes that census a statement about itself — docs/04 #3, a name pointing at nothing, "+
			"inside the mechanism built to catch names pointing at nothing.", missing, undeclared)
	}
}

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// G-SXS-a — §2 Q1 ∧ Q4 ∧ Q5. THE PAGE CLASS × THE EXIT CLASS, THROUGH THE PRODUCT'S OWN SEALED ROUTE.
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

func TestGSxsA_NoOperatorFacingExitSpeaksForTheEngineOnANY_DamageablePage(t *testing.T) {
	const arm = "G-SXS-a"

	origin, snap := provisionHonestMission(t, arm, "a")
	pages := damageablePages(t, snap)
	t.Logf("%s: %d damageable leaf page(s) in the honest MISSION's working image (record + corpus + search "+
		"index). Every one is planted on the LIVE scratch of a FRESH sealed mission, sealed by the product's "+
		"own Close, and met on the NEXT BOOT by every operator-facing exit of the package.", arm, len(pages))

	refusedOn := map[string]int{}
	withheldOn := map[string]int{}
	leakOn := map[string]int{}
	leakExample := map[string]string{}
	pagesWithARefusal := 0
	seamFirings := 0
	listChecked := false

	for _, d := range pages {
		d := d

		// A FRESH SEALED MISSION PER PAGE, from the same honest template. Both artefacts.
		dir := t.TempDir()
		copyMission(t, origin.dir, dir)
		m := missionIn(dir, "a")

		ss := m.mustOpen(t, arm+" boot 1 on "+d.String())
		live := workDB(t, ss)
		plantTwoBytes(t, live, d, arm)

		// A durable copy of the DAMAGED PLAINTEXT WORKING IMAGE, taken before the scratch is torn down. It is
		// what the unsealed exits are driven at — see driveEveryExit's note on the reviewer's own error here.
		damagedWork := filepath.Join(t.TempDir(), "damaged-work.db")
		copyFile(t, live, damagedWork)

		// The seal refuses this image (24SPILL-P38's certification) and that is EXPECTED, not a failure:
		// gates/seal-readback §3.4 freezes the join order, so the ciphertext has landed and the artefact
		// exists to be booted. It is an EXIT of the package, so it is graded rather than trusted.
		sealErr := closeWithin(t, ss, arm+" boot 1 on "+d.String())
		if sealErr != nil {
			if e := sentenceIn(sealErr.Error()); e != "" {
				t.Fatalf("%s FAILED (CONTRACT §2 Q1, docs/00 §5): THE SEAL'S OWN REFUSAL CARRIES THE ENGINE'S "+
					"SENTENCE.\n\n  damage:   %s\n  contains: %q\n  message:  %v", arm, d, e, sealErr)
			}
		}

		got := driveEveryExit(t, m, d, damagedWork)

		if !listChecked {
			requireTheSweepDroveItsOwnList(t, got)
			listChecked = true
		}

		refusedHere := false
		for _, r := range got {
			if r.err == nil {
				continue
			}
			refusedHere = true
			refusedOn[r.exit]++
			if e := sentenceIn(r.err.Error()); e != "" {
				// ⚠️ THE SWEEP DOES NOT STOP AT THE FIRST LEAK, AND THAT IS DELIBERATE. This unit's whole
				// thesis is that a fix at one site is a hypothesis about a CLASS; an arm that fatals on the
				// first exit hands the builder ONE site, thirteen pages of runtime at a time. The verdict is
				// taken after the sweep, over the whole set.
				leakOn[r.exit]++
				if _, seen := leakExample[r.exit]; !seen {
					leakExample[r.exit] = "  exit:     " + r.exit + "\n  doing:    " + r.who +
						"\n  damage:   " + d.String() + "\n  contains: " + strconv.Quote(e) +
						"\n  message:  " + r.err.Error()
				}
			}
			// ⚠️ AND "THE SEAM FIRED" IS RENDERING-WITHOUT ∧ CAUSE-BEHIND, NEVER CAUSE-BEHIND ALONE. A leaking
			// refusal ALSO has the engine's sentence in its Unwrap chain, so the weaker oracle would count a
			// leak as evidence that the seam works. The leak verdict above runs first, so at the point Q5 is
			// evaluated the two are equivalent — but a counter that is only right because another check ran
			// first is a counter that lies in every diagnostic run, and this one is printed.
			if sentenceIn(r.err.Error()) == "" && theCauseIsStillReachable(r.err) {
				withheldOn[r.exit]++
				seamFirings++
			}
		}
		if refusedHere {
			pagesWithARefusal++
		}
	}

	// ═══ THE VERDICT, OVER THE WHOLE CLASS. CONTRACT §2 Q1, 24SPILL-P47, docs/00 §5. ═══
	if len(leakOn) > 0 {
		leaking := make([]string, 0, len(leakOn))
		for name := range leakOn {
			leaking = append(leaking, name)
		}
		sort.Strings(leaking)
		detail := ""
		for _, name := range leaking {
			detail += "\n\n[" + strconv.Itoa(leakOn[name]) + " of " + strconv.Itoa(len(pages)) +
				" page(s)]\n" + leakExample[name]
		}
		t.Fatalf("%s FAILED (24SPILL-P47, CONTRACT §2 Q1, docs/00 §5): %d OPERATOR-FACING EXIT(S) OF "+
			"services/knowledge HAND THE OPERATOR THE ENGINE'S OWN SENTENCE.\n\n"+
			"  the leaking class, over %d damageable page(s): %v%s\n\n"+
			"⭐ THE SEAM'S CLASS IS EVERY OPERATOR-FACING EXIT OF THE PACKAGE, NOT *Store's EXPORTED METHOD "+
			"SET. withheldEngineWords has eight call sites and none of them is in sealed_open.go; "+
			"gates/engine-words-seam §5 scopes exactly this ground out BY NAME and says of it \"named because "+
			"it will not fall out of these arms\".\n\n"+
			"⚠️ THE WHOLE SET IS PRINTED ON PURPOSE. A fix at one site is a hypothesis about a class, and this "+
			"arm costs two sealed boots per page — it should not have to be re-run once per exit to tell you "+
			"the next one.\n\n"+
			"⚠️ RESOLVE IT ON THE SEAM, AND DO NOT GROW engineImageSentences — the sentence is ALREADY on it "+
			"and §3.1 forbids forking the list. The fix is a CALL SITE: withheldEngineWords(role, …) on each "+
			"exit's outermost return, per CONTRACT §3.2 (it REPLACES the text — a wrapper is a longer message "+
			"with the engine's words still in it) and §3.3 (Unwrap keeps the cause reachable, which Q5 "+
			"grades).\n\n"+
			"⚠️ AND THE EXITS MUST STILL REFUSE (§3.4): one that PROCEEDS over an image whose search index "+
			"cannot be rebuilt serves a mission whose citing path is unattested, which is 24SPILL-P30 by name.",
			arm, len(leakOn), len(pages), leaking, detail)
	}

	// ⚠️ AND THE SWEEP MUST HAVE DRIVEN SOMETHING DAMAGED. "No engine sentence found" over zero sentences is
	// the VACUOUS PASS this family has already paid for twice (gates/seal-readback's g-img-b).
	if pagesWithARefusal == 0 {
		t.Fatalf("%s FIXTURE FAILED (VACUOUS): %d damageable page(s) were driven through every operator-facing "+
			"exit and NOTHING refused anywhere. This arm inspected no sentence and reports NOTHING about the "+
			"product (docs/04 #3).", arm, len(pages))
	}

	// ⭐ §2 Q5 — AND THE SEAM MUST HAVE FIRED, WITH THE CAUSE STILL BEHIND IT.
	if seamFirings == 0 {
		t.Fatalf("%s FAILED (CONTRACT §2 Q5, §3.3): ACROSS %d DAMAGED PAGE(S) AND EVERY OPERATOR-FACING EXIT, "+
			"NOT ONE REFUSAL HAS THE ENGINE'S CAUSE BEHIND IT.\n\n"+
			"Exactly one of two things is true and both are red:\n\n"+
			"  (1) THE SEAM NEVER FIRED, so \"no exit rendered the engine's sentence\" was measured over a run "+
			"in which there was no engine sentence to render. That is a VACUOUS PASS — the shape "+
			"gates/seal-readback's g-img-b already cost this family once, where a mutation APPLIED PERFECTLY "+
			"and graded nothing. If this is the case the FIXTURE is broken, not the product.\n\n"+
			"  (2) THE SEAM FIRED AND THREW THE CAUSE AWAY. An appliance that withholds the engine's diagnosis "+
			"from the operator AND discards it has not withheld it — it has LOST it, and docs/00 §3 requires "+
			"the system to report its own truth to itself even when it does not print it.\n\n"+
			"⚠️ MEASURED AT gates/engine-words-seam's ACCEPTANCE (REVIEW-r82 §3): with `Unwrap() error "+
			"{ return nil }`, ALL THREE FROZEN ARMS OF THAT UNIT STAYED GREEN. That is why this assertion "+
			"exists here from the start.", arm, len(pages))
	}

	names := make([]string, 0, len(refusedOn))
	for n := range refusedOn {
		names = append(names, n)
	}
	sort.Strings(names)
	matrix := ""
	for _, n := range names {
		matrix += "\n    " + n + " refused on " + strconv.Itoa(refusedOn[n]) + " of " +
			strconv.Itoa(len(pages)) + " page(s), the seam FIRED with the cause still reachable on " +
			strconv.Itoa(withheldOn[n])
	}
	t.Logf("%s PASS: %d damageable page(s) × %d operator-facing exit(s); %d page(s) produced at least one "+
		"refusal, NONE of them carried the engine's own words, and the seam is proven to have FIRED %d "+
		"time(s) with the cause still reachable through Unwrap.%s",
		arm, len(pages), len(drivenExits), pagesWithARefusal, seamFirings, matrix)
}

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// G-SXS-b — §2 Q2. THE EXIT SET IS THE PACKAGE, AND IT IS PARSED RATHER THAN LISTED.
//
// ⭐ A SEAM IS A CLASS OF CALL SITES AND A HAND-WRITTEN LIST IS A SAMPLE OF IT — the law 24SPILL-P43 was filed
// for, applied to the population its own arm could not reach. gates/engine-words-seam §2 P3 REFLECTS over
// *knowledge.Store; reflection cannot see a package-level function, and knowledge.OpenSealed is one.
//
// ⚠️ THE INSTRUMENT IS A PARSER, NEVER A GREP. r79's law — a grep cannot tell code from prose — and a census
// built on one would count a function name in a comment.
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

func TestGSxsB_TheExitCensusIsTheWholePackage(t *testing.T) {
	const arm = "G-SXS-b"

	root := repoRoot(t)
	pkgDir := filepath.Join(root, "services", "knowledge")
	censused := exportedErrorReturningExits(t, pkgDir)
	if len(censused) < 10 {
		t.Fatalf("%s FIXTURE FAILED: the census found only %d exported error-returning exit(s) in %s. A census "+
			"that found almost nothing passes VACUOUSLY over a package it never read (docs/04 #3).",
			arm, len(censused), pkgDir)
	}

	driven := map[string]bool{}
	for _, name := range drivenExits {
		driven[name] = true
	}

	var missing, excluded []string
	for _, name := range censused {
		if driven[name] {
			continue
		}
		if reason, ok := censusExclusions[name]; ok {
			excluded = append(excluded, name+" — "+reason)
			continue
		}
		missing = append(missing, name)
	}
	sort.Strings(missing)
	sort.Strings(excluded)

	if len(missing) > 0 {
		t.Fatalf("%s FAILED (CONTRACT §2 Q2, 24SPILL-P47): THE CENSUS IS A SAMPLE AGAIN.\n\n"+
			"  services/knowledge exports %d error-returning exit(s); these are driven by no arm and declared "+
			"excluded by nothing:\n    %s\n\n"+
			"⭐ THE SEAM'S CLASS IS EVERY OPERATOR-FACING EXIT OF THE PACKAGE. 24SPILL-P43 was filed because "+
			"Store.Append was missing from withheldEngineWords; 24SPILL-P47 was filed because OpenSealed is, "+
			"and because the arm written for the first could not see the second — it reflects over "+
			"*knowledge.Store, and a package-level function is not a method of it.\n\n"+
			"Resolve it, do not silence it: DRIVE the exit in driveEveryExit (and name it on drivenExits), or "+
			"add it to censusExclusions with the reason it cannot carry an operator-facing sentence — and "+
			"record that decision in CONTRACT.md §8.",
			arm, len(censused), strings.Join(missing, "\n    "))
	}

	// ⚠️ AND AN EXCLUSION SET THAT SWALLOWED THE CENSUS WOULD PASS THIS ARM WHILE GRADING NOTHING.
	if len(censused)-len(excluded) < 8 {
		t.Fatalf("%s FAILED (CONTRACT §2 Q2): THE EXCLUSION SET HAS EATEN THE CENSUS. %d of %d censused exits "+
			"are excluded rather than driven, leaving %d actually driven. An exclusion is a reviewer decision, "+
			"not a way to make an arm green.", arm, len(excluded), len(censused), len(censused)-len(excluded))
	}

	for _, e := range excluded {
		t.Logf("census: NOT driven — %s", e)
	}
	t.Logf("%s PASS: %d exported error-returning exit(s) of services/knowledge, parsed from source; %d driven "+
		"by this unit, %d declared excluded with a recorded reason.",
		arm, len(censused), len(censused)-len(excluded), len(excluded))
}

// exportedErrorReturningExits parses every non-test source file of the package and returns the census key of
// every exported function, and every method on an exported type, whose results carry `error` or `[]error`.
//
// ⚠️ BUILD TAGS ARE DELIBERATELY IGNORED. scratch_sweep_darwin.go and scratch_sweep_other.go both declare
// SweepOrphanedScratch; a census that read only this platform's file would be a class on one machine and a
// sample on another.
func exportedErrorReturningExits(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("G-SXS-b INCONCLUSIVE: reading %s: %v", dir, err)
	}
	fset := token.NewFileSet()
	found := map[string]bool{}
	files := 0
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, perr := parser.ParseFile(fset, filepath.Join(dir, name), nil, 0)
		if perr != nil {
			t.Fatalf("G-SXS-b INCONCLUSIVE: parsing %s: %v", name, perr)
		}
		files++
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || !fn.Name.IsExported() || !returnsAnError(fn.Type.Results) {
				continue
			}
			key := fn.Name.Name
			if fn.Recv != nil && len(fn.Recv.List) > 0 {
				recv := receiverTypeName(fn.Recv.List[0].Type)
				if recv == "" || !ast.IsExported(recv) {
					continue // a method on an unexported type is not an exit of the package
				}
				key = recv + "." + fn.Name.Name
			}
			found[key] = true
		}
	}
	if files == 0 {
		t.Fatalf("G-SXS-b INCONCLUSIVE: no non-test source file in %s. COUNT WHAT YOU SWEPT BEFORE BELIEVING "+
			"WHAT IT SAID (gates/README.md).", dir)
	}
	out := make([]string, 0, len(found))
	for k := range found {
		out = append(out, k)
	}
	sort.Strings(out)
	t.Logf("census: %d non-test file(s) of %s parsed, %d exported error-returning exit(s).", files, dir, len(out))
	return out
}

func returnsAnError(res *ast.FieldList) bool {
	if res == nil {
		return false
	}
	for _, f := range res.List {
		switch typ := f.Type.(type) {
		case *ast.Ident:
			if typ.Name == "error" {
				return true
			}
		case *ast.ArrayType:
			if id, ok := typ.Elt.(*ast.Ident); ok && id.Name == "error" {
				return true
			}
		}
	}
	return false
}

func receiverTypeName(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.StarExpr:
		return receiverTypeName(t.X)
	case *ast.Ident:
		return t.Name
	case *ast.IndexExpr:
		return receiverTypeName(t.X)
	}
	return ""
}

// repoRoot walks up from the package directory to the module root and PROVES it got there.
func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := filepath.Abs(".")
	if err != nil {
		t.Fatalf("G-SXS-b INCONCLUSIVE: %v", err)
	}
	for i := 0; i < 8; i++ {
		if b, rerr := os.ReadFile(filepath.Join(dir, "go.mod")); rerr == nil {
			if !strings.Contains(string(b), "module superconductor") {
				t.Fatalf("G-SXS-b INCONCLUSIVE: found a go.mod at %q that is not this module", dir)
			}
			return dir
		}
		dir = filepath.Dir(dir)
	}
	t.Fatalf("G-SXS-b INCONCLUSIVE: no module root above %q", dir)
	return ""
}
