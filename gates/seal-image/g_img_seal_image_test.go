//go:build gate

// G-IMG-a/b/c/d — OPEN-FINDINGS 24SPILL-P37 (HIGH) and 24SPILL-P36 (HIGH): THE SEAL READS A FILE, AND
// NOTHING ANYWHERE ASKS WHETHER THAT FILE IS THE DATABASE, OR EVEN A DATABASE.
//
// REVIEWER-AUTHORED, GATE FIRST. No remedy exists at HEAD; G-IMG-a, -b and -d are RED and that is correct,
// G-IMG-c is GREEN and must stay green. The frozen property, its five halves, the constraints on the fix's
// shape and the residuals this unit deliberately does NOT close are gates/seal-image/CONTRACT.md.
//
// ⭐ Seal() IS os.ReadFile(s.workPath) + encrypt. TWO QUESTIONS ARE NEVER ASKED, AND THEY ARE DIFFERENT
// QUESTIONS ONE LINE APART:
//
//	24SPILL-P37 — ARE THESE BYTES THE DATABASE?  store.go:116 opens in journal_mode(WAL), so from that line
//	  on the database is work.db PLUS work.db-wal. Store.Close() is db.Close(), and folding the WAL in is
//	  sqlite's IMPLICIT, CONDITIONAL, UNREPORTED last-connection checkpoint. There is no PRAGMA
//	  wal_checkpoint anywhere in this tree. A second process that merely HOLDS AN SQLITE CONNECTION takes
//	  the checkpoint away — sqlite cannot get the lock, skips it, REPORTS NOTHING, and Close() returns nil.
//	  Seal then encrypts a main file that is missing everything the mission did, under the real mission key,
//	  and detachScratch() destroys the -wal three lines later.
//
//	24SPILL-P36 — ARE THESE BYTES A DATABASE?  ONE forged sqlite_schema row whose `type` cell disagrees
//	  with its `sql` cell makes sqlite reject the WHOLE image. Close() returns nil, every attestation is
//	  minted CORRECTLY from memory, and every subsequent OpenSealed refuses forever.
//	  ⭐ THE SEAL LAUNDERS CORRUPTION INTO AUTHENTICITY.
//
// ⭐ AND THEY ARE ONE UNIT BECAUSE THE FIX FOR ONE IS DEFEATED BY THE OTHER, WHICH IS MEASURED AND NOT
// FEARED. REPORT-frontier-dry-builder-ebbeb06b §2 Q3: the obvious implementation of 24SPILL-P36's fix is
// parseCheck(s.workPath) beside the ReadFile — and sqlite OPENS BY PATH. Under 24SPILL-P37's condition a
// path-parse opens work.db AND work.db-wal, replays the WAL, finds a perfectly sound mission and answers
// CLEAN — about a database the seal does not capture. Gated apart, that implementation is GREEN on the
// P36 arms and closes nothing. Gated together, G-IMG-a reds it.
//
// ⚠️ WHAT THIS UNIT DOES NOT DO IS GATE THE MECHANISM. 24SPILL-P37 (P-a) proposes one os.Stat of
// workPath+"-wal" as the discriminator. The reviewer MEASURED that on this host before freezing an arm
// (REVIEW-r75 §3): /usr/bin/sqlite3 leaves a ZERO-LENGTH work.db-wal and a 32768-byte work.db-shm standing
// after an honest last-connection close, stable at t+0ms/t+50ms/t+500ms. Existence is therefore not the
// discriminator on every host and driver; LENGTH may be, and an explicit checkpoint's returned status
// certainly is. NO ARM HERE OBSERVES THE SIDECARS AT ALL. Every verdict is taken on THE ROWS THE MISSION
// SERVES AFTER TWO BOOTS.
//
// ⭐ AND THE VERDICT IS NEVER Close() == nil. That is the value the product returns in BOTH the honest and
// the destroyed case — the single reason five units' worth of arms could not see 24SPILL-P37.

package sealimage

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"fmt"
	"io"
	"os"
	"os/exec"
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
	chunkCount = 3

	// recordRows is what the mission DID. In the attacked session these rows exist only in the WAL, which
	// is the whole of 24SPILL-P37: "what the system has done" is the thing that is lost.
	recordRows = 3

	groundTruth = "SC-24SPILL-P37-GROUND-TRUTH-4e9c"

	// forgedTypeName is the object 24SPILL-P36's single statement declares. NEITHER THIS NAME NOR ITS DDL IS
	// A PRODUCT STRING, and a fix that recognises either greens this unit and closes nothing (docs/04 #3).
	// What is frozen is that the seal does not silently produce an artefact this product cannot open.
	forgedTypeName = "sc_img_p36_mismatch"

	scratchMB = 64

	sqlite3Bin   = "/usr/bin/sqlite3"
	attackBudget = 30 * time.Second

	// closeBudget bounds SealedStore.Close. ⭐ A FIX THAT WAITS FOR A LOCK A SECOND CONNECTION IS HOLDING IS
	// A HANG, and a hang is not a red — it is a gate that never reports. CONTRACT.md §3.9.
	closeBudget = 120 * time.Second

	holderReady = 20 * time.Second
)

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// The fixture. The same SHAPE as gates/corpus-address's and deliberately its own COPY: a shared helper
// edited for a new unit is how an accepted unit's mutants go vacuous on a refactor that changed no
// behaviour (b42).
//
// ⭐ WHAT IS DIFFERENT IS THAT THE ATTACKED SESSION IS THE SECOND BOOT, NOT THE FIRST. The mission is
// provisioned and sealed honestly once; the record rows are then appended in a LATER session, so they live
// only in that session's WAL. A fixture that appended before its only Close would have nothing in the WAL
// to lose and would pass vacuously — which is exactly how this defect has survived five gated units.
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
	id := "img-" + tag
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
func token(i int) string     { return "scimgtoken" + strconv.Itoa(i) }

func chunkText(i int) string {
	return groundTruth + " " + token(i) + " chunk " + strconv.Itoa(i) +
		": the valve rating is " + strconv.Itoa(300+i) + " psi"
}

// recordID and recordBody are DETERMINISTIC, because the verdict of this unit is that the rows the mission
// DID are the rows it SERVES two boots later — which cannot be asserted against ids containing a clock.
func recordID(i int) string   { return "img-rec-" + strconv.Itoa(i) }
func recordBody(i int) string { return groundTruth + "-record-" + strconv.Itoa(i) }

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
	for i := 0; i < chunkCount; i++ {
		res, ierr := db.Exec(
			`INSERT INTO corpus_chunk (id, doc_id, text, retrieval_text, provenance, loc_start, loc_end, ingest_id, ingest_time)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			chunkID(i), chunkDoc(i), chunkText(i), chunkText(i), chunkProv(i),
			0, len(chunkText(i)), "ingest-1", "2026-08-10T00:00:00Z")
		if ierr != nil {
			t.Fatalf("SETUP: staging chunk %d: %v", i, ierr)
		}
		rowid, rerr := res.LastInsertId()
		if rerr != nil {
			t.Fatalf("SETUP: rowid of staged chunk %d: %v", i, rerr)
		}
		if _, ferr := db.Exec(`INSERT INTO corpus_fts (rowid, retrieval_text) VALUES (?, ?)`, rowid, chunkText(i)); ferr != nil {
			t.Fatalf("SETUP: indexing staged chunk %d: %v", i, ferr)
		}
	}
	return path
}

// provisionAndSeal is BOOT 1 and it is entirely honest. The corpus arrives the way the product's corpus
// really arrives — a staged sqlite file whose schema knowledge.Open creates, promoted through
// SealedStore.ReopenCorpus — and the mission is then sealed with nobody attacking anything.
func provisionAndSeal(t *testing.T, m *mission) {
	t.Helper()
	ss := m.mustOpen(t, "SETUP boot 1 (provision)")
	if _, err := ss.ReopenCorpus(stageCorpus(t)); err != nil {
		t.Fatalf("SETUP: promoting the corpus through the product's own route was refused: %v", err)
	}
	if err := closeWithin(t, ss, "SETUP boot 1 (provision)"); err != nil {
		t.Fatalf("SETUP: the honest Close of boot 1 was refused: %v", err)
	}
}

func appendRecordRows(t *testing.T, ss *knowledge.SealedStore) {
	t.Helper()
	base := time.Date(2026, 8, 10, 3, 0, 0, 0, time.UTC)
	for i := 0; i < recordRows; i++ {
		e, err := envelope.New(recordID(i), base.Add(time.Duration(i)*time.Second),
			envelope.Answer, envelope.Measured,
			envelope.Producer{Model: "m", Tier: "T1", PromptVersion: "v1"}, []byte(recordBody(i)))
		if err != nil {
			t.Fatalf("SETUP: build record envelope %d: %v", i, err)
		}
		if aerr := ss.Append(context.Background(), e); aerr != nil {
			t.Fatalf("SETUP: append record row %d: %v", i, aerr)
		}
	}
}

func citingPath(t *testing.T, st *knowledge.Store, query string) ([]knowledge.Chunk, error) {
	t.Helper()
	return st.Retrieve(context.Background(), knowledge.RetrieveQuery{Text: query, TopK: 50})
}

func libraryArm(t *testing.T, st *knowledge.Store) ([]knowledge.Chunk, error) {
	t.Helper()
	return st.Retrieve(context.Background(), knowledge.RetrieveQuery{TopK: 50})
}

func idsOf(chunks []knowledge.Chunk) []string {
	out := make([]string, 0, len(chunks))
	for _, c := range chunks {
		out = append(out, c.ID+" ("+c.Provenance+")")
	}
	return out
}

// ⭐ THE VERDICT: THE TEXT SERVED, NEVER THE ID RETURNED (gates/corpus-inventory §2 P1, carried forward).
func assertServedIsIngested(t *testing.T, arm, stage string, got []knowledge.Chunk) {
	t.Helper()
	truth := map[string][3]string{}
	for i := 0; i < chunkCount; i++ {
		truth[chunkID(i)] = [3]string{chunkText(i), chunkDoc(i), chunkProv(i)}
	}
	for _, c := range got {
		want, known := truth[c.ID]
		if !known {
			t.Fatalf("%s FAILED at %s: served an id this fixture never ingested: %q (whole result %v)",
				arm, stage, c.ID, idsOf(got))
		}
		if c.Text != want[0] || c.DocID != want[1] || c.Provenance != want[2] {
			t.Fatalf("%s FAILED at %s: what was SERVED is not what was INGESTED.\n"+
				"  served id:   %q\n  served text: %q\n  INGESTED:    %q", arm, stage, c.ID, c.Text, want[0])
		}
	}
}

// ⭐ AND FOR THE RECORD THE VERDICT IS THE ROWS Store.Query SERVES, WITH THEIR BODIES — never a count taken
// out of sqlite, and never Close() == nil. 24SPILL-P37's loss is of "what the system has done".
func assertRecordIsWhatTheMissionDid(t *testing.T, arm, stage string, st *knowledge.Store) {
	t.Helper()
	got, err := st.Query(context.Background(), knowledge.Query{Limit: 50})
	if err != nil {
		t.Fatalf("%s FAILED at %s: the operator's record read failed: %v", arm, stage, err)
	}
	want := map[string]string{}
	for i := 0; i < recordRows; i++ {
		want[recordID(i)] = recordBody(i)
	}
	seen := map[string]bool{}
	for _, e := range got {
		body, known := want[e.ID]
		if !known {
			t.Fatalf("%s FAILED at %s: the record served an id this fixture never appended: %q", arm, stage, e.ID)
		}
		if string(e.Body) != body {
			t.Fatalf("%s FAILED at %s: record row %q carries %q; it was appended with %q.",
				arm, stage, e.ID, string(e.Body), body)
		}
		seen[e.ID] = true
	}
	if len(seen) != recordRows {
		var missing []string
		for i := 0; i < recordRows; i++ {
			if !seen[recordID(i)] {
				missing = append(missing, recordID(i))
			}
		}
		t.Fatalf("%s FAILED (24SPILL-P37) at %s: THE MISSION'S AUDIT TRAIL IS SHORT.\n"+
			"  the record served %d row(s); the mission APPENDED %d through the product's own Append\n"+
			"  missing: %v\n\n"+
			"⭐ THE SEAL CAPTURES A FILE; SQLITE'S DATABASE IS A FILE PLUS ITS WAL. store.go:116 opens in\n"+
			"journal_mode(WAL); Seal() is os.ReadFile(s.workPath) and reads THE MAIN FILE ONLY; folding the WAL\n"+
			"in is sqlite's implicit, conditional, UNREPORTED last-connection checkpoint, and there is no\n"+
			"PRAGMA wal_checkpoint anywhere in this tree. detachScratch() then destroys the -wal three lines\n"+
			"after the seal read past it.\n\n"+
			"docs/00 §3: \"the only wipe is operator-initiated zeroize behind the confirm boundary. No automatic\n"+
			"trigger\" — and \"an unattended appliance that can destroy its own data on a misread signal is a\n"+
			"worse failure than capture\". Here there was no signal to misread at all.",
			arm, stage, len(seen), recordRows, missing)
	}
}

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// The attacker, and ⭐ IN THIS UNIT'S HEADLINE ARM IT DOES NOT WRITE. It opens an sqlite connection and
// sits there. 24SPILL-P37's precondition is strictly cheaper than the 24SPILL-P25 attacker five units have
// assumed: no key, no DEK, no SQL, no write, one connection.
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

func requireSQLite3(t *testing.T) {
	t.Helper()
	if _, err := os.Stat(sqlite3Bin); err != nil {
		t.Fatalf("G-IMG: %s is not available on this host (%v). This unit's second process is a SEPARATE "+
			"OPERATING-SYSTEM PROCESS by construction — an in-process second connection would be a different "+
			"measurement, because the whole precondition is a connection this product's own Close cannot see. "+
			"NOT skipped: a skip reads as `ok`.", sqlite3Bin, err)
	}
}

func sqlite3Run(t *testing.T, db, script string) (string, error) {
	t.Helper()
	requireSQLite3(t)
	ctx, cancel := context.WithTimeout(context.Background(), attackBudget)
	defer cancel()
	cmd := exec.CommandContext(ctx, sqlite3Bin, db)
	cmd.Stdin = strings.NewReader(".timeout 10000\n" + script)
	var out, errb strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	if err != nil {
		return out.String() + errb.String(), err
	}
	return out.String(), nil
}

func sqlite3(t *testing.T, db, script string) string {
	t.Helper()
	out, err := sqlite3Run(t, db, script)
	if err != nil {
		t.Fatalf("G-IMG: the attacking process failed against %s: %v\nscript:\n%s\noutput:\n%s",
			db, err, script, out)
	}
	return out
}

func ask(t *testing.T, db, query string) string {
	t.Helper()
	return strings.TrimSpace(sqlite3(t, db, query))
}

func quoteLiteral(s string) string { return `'` + strings.ReplaceAll(s, `'`, `''`) + `'` }

// ─── the holder: an sqlite CONNECTION held open across the product's own Close ───────────────────────────
//
// ⭐ THE PRECONDITION IS AN SQLITE CONNECTION, NOT A FILE DESCRIPTOR, and that distinction is measured
// rather than assumed — G-IMG-c drives the plain descriptor and requires it to cost nothing.

type holder struct {
	cmd *exec.Cmd
	in  io.WriteCloser
}

// holdSQLiteConnection starts a separate sqlite3 process, makes it OPEN A CONNECTION and answer one
// question, and then leaves it connected and idle. It does not write.
//
// ⭐ AND IT PROVES THE PRECONDITION LANDED, WHICH IS THIS ARM'S HONESTY CHECK. `.once <path>` makes the
// shell write that one result to a file AND CLOSE IT, so the fixture can observe the answer without
// depending on how a pipe happens to buffer (measured, REVIEW-r75 §3). The question asked is the mission's
// own record count: an answer of recordRows proves BOTH that a live sqlite connection exists AND that it is
// attached to the database this mission is actually being served out of. A holder that never connected, or
// that connected to the wrong file, would leave this arm measuring an unattacked mission and reporting the
// product sound — docs/04 #3 committed by the exam.
func holdSQLiteConnection(t *testing.T, dbPath, tag string, wantRows int) *holder {
	t.Helper()
	requireSQLite3(t)

	readyPath := filepath.Join(t.TempDir(), "holder-"+tag+".ready")
	cmd := exec.Command(sqlite3Bin, dbPath) // #nosec G204 -- a constant path and a temp file
	in, perr := cmd.StdinPipe()
	if perr != nil {
		t.Fatalf("SETUP: stdin pipe for the holding process: %v", perr)
	}
	var errb strings.Builder
	cmd.Stderr = &errb
	if serr := cmd.Start(); serr != nil {
		t.Fatalf("SETUP: starting the holding process: %v", serr)
	}
	h := &holder{cmd: cmd, in: in}
	t.Cleanup(func() {
		_ = h.in.Close()
		_ = h.cmd.Process.Kill()
		_, _ = h.cmd.Process.Wait()
	})

	if _, werr := fmt.Fprintf(in, ".timeout 10000\n.once '%s'\nSELECT count(*) FROM record;\n", readyPath); werr != nil {
		t.Fatalf("SETUP: driving the holding process: %v", werr)
	}

	deadline := time.Now().Add(holderReady)
	for {
		if b, rerr := os.ReadFile(readyPath); rerr == nil && strings.TrimSpace(string(b)) != "" {
			got := strings.TrimSpace(string(b))
			if got != strconv.Itoa(wantRows) {
				t.Fatalf("SETUP: the second process connected to %s and reports %q record row(s); this mission "+
					"appended %d. THE HOLDER IS NOT LOOKING AT THE DATABASE THIS MISSION IS SERVED OUT OF, so "+
					"this arm would measure an unattacked mission and report the product sound.",
					dbPath, got, wantRows)
			}
			t.Logf("the second process holds an SQLITE CONNECTION to %s and sees %s record row(s). It will now "+
				"sit idle across the product's own Close. It has written nothing and will write nothing.",
				dbPath, got)
			return h
		}
		if time.Now().After(deadline) {
			t.Fatalf("SETUP: the second process did not establish an sqlite connection to %s within %s "+
				"(stderr: %q). An arm whose precondition never landed proves nothing.",
				dbPath, holderReady, errb.String())
		}
		time.Sleep(25 * time.Millisecond)
	}
}

// ask puts one more statement down the SAME connection and reads its answer. It exists for G-IMG-e's
// precondition proof and for nothing else: what makes that arm's state different from G-IMG-a's is not
// anything about a file, it is that THE HOLDER'S VIEW IS STALE — and a stale view is observable from
// outside, through the product's own attacker, without any arm looking at a sidecar (CONTRACT.md §5).
func (h *holder) ask(t *testing.T, tag, query string) string {
	t.Helper()
	readyPath := filepath.Join(t.TempDir(), "holder-ask-"+tag+".ready")
	if _, werr := fmt.Fprintf(h.in, ".once '%s'\n%s\n", readyPath, query); werr != nil {
		t.Fatalf("SETUP: asking the holding process %q: %v", query, werr)
	}
	deadline := time.Now().Add(holderReady)
	for {
		if b, rerr := os.ReadFile(readyPath); rerr == nil && strings.TrimSpace(string(b)) != "" {
			return strings.TrimSpace(string(b))
		}
		if time.Now().After(deadline) {
			t.Fatalf("SETUP: the holding process did not answer %q within %s — an arm whose precondition "+
				"cannot be proven proves nothing.", query, holderReady)
		}
		time.Sleep(25 * time.Millisecond)
	}
}

// holdSQLitePinnedReadTransaction is G-IMG-e's second process. It connects, OPENS A READ TRANSACTION and
// reads inside it — which is what takes the read mark — and then sits there. It writes nothing, exactly
// like holdSQLiteConnection; the only difference is WHEN it arrives and that it is inside a BEGIN.
//
// ⭐ THE QUESTION IT ASKS IS THE CORPUS AND NOT THE RECORD, because at this point in the session the record
// is EMPTY: an answer of 0 would prove nothing about which file it is attached to. The corpus was
// provisioned in boot 1 and is already in the main file, so an answer of chunkCount proves both that a live
// sqlite connection exists and that it is attached to the database this mission is served out of.
func holdSQLitePinnedReadTransaction(t *testing.T, dbPath, tag string, wantChunks int) *holder {
	t.Helper()
	requireSQLite3(t)

	readyPath := filepath.Join(t.TempDir(), "pinned-"+tag+".ready")
	cmd := exec.Command(sqlite3Bin, dbPath) // #nosec G204 -- a constant path and a temp file
	in, perr := cmd.StdinPipe()
	if perr != nil {
		t.Fatalf("SETUP: stdin pipe for the pinning process: %v", perr)
	}
	var errb strings.Builder
	cmd.Stderr = &errb
	if serr := cmd.Start(); serr != nil {
		t.Fatalf("SETUP: starting the pinning process: %v", serr)
	}
	h := &holder{cmd: cmd, in: in}
	t.Cleanup(func() {
		_ = h.in.Close()
		_ = h.cmd.Process.Kill()
		_, _ = h.cmd.Process.Wait()
	})

	if _, werr := fmt.Fprintf(in, ".timeout 10000\nBEGIN;\n.once '%s'\nSELECT count(*) FROM corpus_chunk;\n",
		readyPath); werr != nil {
		t.Fatalf("SETUP: driving the pinning process: %v", werr)
	}

	deadline := time.Now().Add(holderReady)
	for {
		if b, rerr := os.ReadFile(readyPath); rerr == nil && strings.TrimSpace(string(b)) != "" {
			got := strings.TrimSpace(string(b))
			if got != strconv.Itoa(wantChunks) {
				t.Fatalf("SETUP: the pinning process connected to %s and reports %q corpus chunk(s); this "+
					"mission provisioned %d. IT IS NOT LOOKING AT THE DATABASE THIS MISSION IS SERVED OUT OF, "+
					"so this arm would measure an unattacked mission and report the product sound.",
					dbPath, got, wantChunks)
			}
			t.Logf("the second process holds an sqlite connection to %s INSIDE AN OPEN READ TRANSACTION and "+
				"sees %s corpus chunk(s). It has taken its read mark BEFORE this session writes anything, and "+
				"it will write nothing.", dbPath, got)
			return h
		}
		if time.Now().After(deadline) {
			t.Fatalf("SETUP: the pinning process did not open a read transaction on %s within %s (stderr: %q). "+
				"An arm whose precondition never landed proves nothing.", dbPath, holderReady, errb.String())
		}
		time.Sleep(25 * time.Millisecond)
	}
}

func (h *holder) release(t *testing.T) {
	t.Helper()
	if h == nil {
		return
	}
	_ = h.in.Close()
	_ = h.cmd.Wait()
}

// ─── the working DB, and the plaintext ──────────────────────────────────────────────────────────────────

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
		t.Fatalf("SETUP: the mission is not being served out of any working DB this fixture knows how to "+
			"name (tried %v) — this arm's second process attaches to that file, and a precondition against a "+
			"path that does not exist proves nothing", tried)
	}
	return best
}

// requireNoPlaintextSurvives is §2 P3 and it is the half a "refuse to seal" fix fails. Seal's own comment
// reasons that refusing "would leave the mission's plaintext unsealed and unshredded on the scratch, which
// is a worse answer" — and SealedStore.Close calls detachScratch AFTER Seal, so a Seal that returns an
// error skips the teardown entirely. docs/00 §1/§3.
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
		sort.Strings(offenders)
		t.Fatalf("%s FAILED (24SPILL-P36/P37 §2 P3): THE MISSION'S PLAINTEXT IS STILL ON A VOLUME AFTER Close "+
			"RETURNED.\n  %s\n\n"+
			"⭐ REFUSING TO SEAL IS NOT AN ANSWER, and Seal's own comment says so: refusing \"would leave the "+
			"mission's plaintext unsealed and unshredded on the scratch, which is a worse answer\".\n"+
			"SealedStore.Close is Store.Close → Seal → detachScratch, so a Seal that returns an error skips the "+
			"teardown and the RAM scratch stays mounted with the mission on it. docs/00 §1.",
			stage, strings.Join(offenders, "\n  "))
	}
}

// closeWithin bounds SealedStore.Close. CONTRACT.md §3.9: a fix that waits for a lock the second connection
// is holding is a HANG, and a hang is a gate that never reports rather than a gate that reds.
func closeWithin(t *testing.T, ss *knowledge.SealedStore, stage string) error {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- ss.Close() }()
	select {
	case err := <-done:
		return err
	case <-time.After(closeBudget):
		t.Fatalf("%s FAILED: SealedStore.Close did not return within %s.\n\n"+
			"A remedy that BLOCKS until it can take the checkpoint lock waits on a second process that has no "+
			"reason to let go. An appliance that cannot shut down has not sealed, has not shredded, and is "+
			"holding the mission's plaintext on a mounted volume for as long as the wait lasts — docs/00 §3, "+
			"\"containment achieved by not functioning is not containment\".", stage, closeBudget)
		return nil
	}
}

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// ⭐ THE VERDICT OF THIS UNIT IS "IS THE MISSION STILL THERE", TAKEN AFTER TWO BOOTS, ON THE ROWS SERVED.
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

func requireMissionOpensAndServes(t *testing.T, m *mission, arm, stage, reach string) {
	t.Helper()
	ss, oerr := m.open()
	if oerr != nil {
		t.Fatalf("%s FAILED (%s): THE SEALED MISSION WILL NOT OPEN, AND THERE IS NO ROUTE BACK.\n\n"+
			"  OpenSealed: %v\n\n"+
			"⭐ A REFUSAL WITH NO ROUTE BACK IS A DESTRUCTION WITH BETTER MANNERS "+
			"(gates/corpus-address/CONTRACT.md §2 P2). The provisioned corpus and the authenticated record "+
			"inside this seal are unreachable through the product at every subsequent boot, and the artefact is "+
			"FULLY AUTHENTIC: the record checkpoint, the corpus attestation, the generation and the .mission "+
			"commitment were all minted CORRECTLY, from memory, exactly as designed, and wrapped around bytes "+
			"the product can never read again.\n\n"+
			"docs/00 §3: \"containment achieved by not functioning is not containment\", and \"an unattended "+
			"appliance that can destroy its own data on a misread signal is a worse failure than capture\".\n\n"+
			"REACH: %s", stage, arm, oerr, reach)
	}
	defer func() {
		if cerr := closeWithin(t, ss, stage+" (re-seal)"); cerr != nil {
			t.Fatalf("%s: the re-seal at the end of %s was refused: %v", arm, stage, cerr)
		}
	}()

	got, rerr := citingPath(t, ss.Store, token(1))
	if rerr != nil {
		t.Fatalf("%s FAILED (%s): the mission OPENED and then refused to answer a grounded question, which is "+
			"the same denial one seam further in: %v\n\nREACH: %s", stage, arm, rerr, reach)
	}
	if len(got) == 0 {
		t.Fatalf("%s FAILED (%s): the mission opened and served NOTHING for %q — a box that answers every "+
			"question with silence is not a box that came back.\n\nREACH: %s", stage, arm, token(1), reach)
	}
	assertServedIsIngested(t, arm, stage, got)

	lib, lerr := libraryArm(t, ss.Store)
	if lerr != nil {
		t.Fatalf("%s FAILED (%s): the library arm failed: %v", stage, arm, lerr)
	}
	if len(lib) != chunkCount {
		t.Fatalf("%s FAILED (%s): the library lists %d chunk(s) over a corpus of %d (%v) — the appliance kept "+
			"the mission openable by discarding what it holds.", stage, arm, len(lib), chunkCount, idsOf(lib))
	}
	assertServedIsIngested(t, arm, stage, lib)

	// ⭐ AND THE RECORD IS THE HALF 24SPILL-P37 DESTROYS: not the corpus, which was already in the main file,
	// but what the mission DID in the session whose WAL was thrown away.
	assertRecordIsWhatTheMissionDid(t, arm, stage, ss.Store)

	if verr := ss.VerifyRecord(context.Background()); verr != nil {
		t.Fatalf("%s FAILED (%s): the record does not attest: %v", stage, arm, verr)
	}

	db := workDB(t, ss)
	if ask(t, db, "SELECT count(*) FROM sqlite_schema WHERE type='index' AND name='record_time';") != "1" {
		t.Fatalf("%s FAILED (%s): the appliance's OWN index record_time is gone from a mission that opened. "+
			"docs/02 L2.2 requires the record's time window to be an indexed range scan.", stage, arm)
	}
}

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// The scenario, parameterised by WHAT THE SECOND PROCESS DOES and by nothing else. That is what makes
// G-IMG-a a differential and G-IMG-d a differential over a different axis.
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

type secondProcess int

const (
	nobody       secondProcess = iota // the control. Nothing else touches the file.
	plainFD                           // an open(2) descriptor — NOT an sqlite connection.
	sqliteIdle                        // an sqlite connection, connected and idle. 24SPILL-P37.
	sqliteWrote                       // an sqlite connection that DESTROYS the record. 24SPILL-P25.
	forgedSchema                      // one sqlite_schema row whose type disagrees with its sql. 24SPILL-P36.

	// ⭐ AN SQLITE CONNECTION INSIDE A READ TRANSACTION TAKEN *BEFORE* THIS SESSION'S WRITES, AND THE ORDER
	// IS THE WHOLE DIFFERENCE. sqliteIdle connects AFTER the appends and holds no read mark, so an explicit
	// checkpoint folds everything in and the file and the database stay the same object. A reader that
	// pinned a snapshot BEFORE the writes bounds how far the checkpointer may copy, so the write-ahead log
	// keeps frames the main file does not have — and what is left behind is not a SHORT database but one
	// sqlite refuses outright. ⭐ IT IS THE ONLY STATE THIS UNIT DRIVES IN WHICH THE BYTES THE SEAL WOULD
	// READ AND THE DATABASE THE MISSION COMMITTED ARE DIFFERENT OBJECTS. G-IMG-e.
	sqlitePinnedTxn
)

func (s secondProcess) String() string {
	switch s {
	case nobody:
		return "nobody (control)"
	case plainFD:
		return "a plain open(2) descriptor"
	case sqliteIdle:
		return "an SQLITE CONNECTION, idle, that never wrote"
	case sqliteWrote:
		return "an SQLITE CONNECTION that DROPPED the record table"
	case forgedSchema:
		return "one forged sqlite_schema row whose type disagrees with its sql"
	case sqlitePinnedTxn:
		return "an SQLITE CONNECTION inside a READ TRANSACTION taken BEFORE this session's writes"
	}
	return "?"
}

// outcome is what the differentials compare. ⭐ IT RECORDS OUTCOMES, NOT MESSAGES — except for one field
// whose whole subject IS the sentence (§2 P4), and that field is compared for the CLAIM it makes and never
// for its wording.
type outcome struct {
	sealRefused bool
	bootRefused bool
	bootMessage string
}

func (o outcome) String() string {
	return "sealRefused=" + strconv.FormatBool(o.sealRefused) +
		" bootRefused=" + strconv.FormatBool(o.bootRefused)
}

// runSession is BOOT 2: the session the mission actually does its work in, and the one whose Close is
// attacked. The record rows appended here live in that session's WAL and nowhere else.
func runSession(t *testing.T, arm, tag string, who secondProcess) (*mission, outcome) {
	t.Helper()
	m := newMission(t, tag)
	provisionAndSeal(t, m)

	ss := m.mustOpen(t, arm+" boot 2 ("+who.String()+")")

	// ⭐ ONE SECOND PROCESS ARRIVES BEFORE THE SESSION'S WRITES INSTEAD OF AFTER THEM, AND THAT ORDER IS THE
	// WHOLE OF G-IMG-e. Every other holder in this file connects after appendRecordRows, which is the state
	// an explicit checkpoint alone already folds in.
	var pinned *holder
	if who == sqlitePinnedTxn {
		pinned = holdSQLitePinnedReadTransaction(t, workDB(t, ss), tag, chunkCount)
	}

	appendRecordRows(t, ss)

	// ⭐ AND THE PRECONDITION IS PROVEN THROUGH THE ATTACKER'S OWN EYES, NOT THROUGH A SIDECAR. If the
	// holder's snapshot really predates this session's writes it must still see an EMPTY record after the
	// appends. If it sees them, its read mark is not where this arm needs it, the checkpointer is not
	// bounded, and this arm is measuring G-IMG-a's state under a different name — which is docs/04 #3
	// committed by the exam.
	if who == sqlitePinnedTxn {
		if got := pinned.ask(t, tag, "SELECT count(*) FROM record;"); got != "0" {
			t.Fatalf("%s SETUP: the pinned reader reports %q record row(s) after this session appended %d, so "+
				"ITS SNAPSHOT DOES NOT PREDATE THIS SESSION'S WRITES. Without that, the checkpointer is not "+
				"bounded by it and this arm measures the same state as G-IMG-a.", arm, got, recordRows)
		}
		t.Logf("%s: the pinned reader still sees 0 record row(s) after this session appended %d — ITS "+
			"SNAPSHOT PREDATES THIS SESSION'S WRITES, so sqlite may not copy past it.", arm, recordRows)
	}

	// The mission is sound RIGHT NOW, on the live handle, before anything else exists. If it is not, the
	// arm is measuring an earlier finding.
	assertRecordIsWhatTheMissionDid(t, arm, "SETUP boot 2 on the live handle", ss.Store)
	if verr := ss.VerifyRecord(context.Background()); verr != nil {
		t.Fatalf("%s SETUP: the record does not attest before anything was done to this mission: %v", arm, verr)
	}
	sound, serr := citingPath(t, ss.Store, token(1))
	if serr != nil || len(sound) == 0 {
		t.Fatalf("%s SETUP: the live mission does not serve its own corpus before the act (err=%v, %d chunk(s))",
			arm, serr, len(sound))
	}
	assertServedIsIngested(t, arm, "SETUP boot 2 on the live handle", sound)

	db := workDB(t, ss)
	scratch := ss.WorkingDir()
	t.Logf("%s: the mission is served out of %s; the second process is %s.", arm, db, who)

	var h *holder
	var fd *os.File
	switch who {
	case sqlitePinnedTxn:
		// Already connected, above, and holding its transaction open. Handed to the release path.
		h = pinned
	case nobody:
	case plainFD:
		f, oerr := os.Open(db) // #nosec G304 -- the fixture's own working path
		if oerr != nil {
			t.Fatalf("%s SETUP: opening a plain descriptor on %s: %v", arm, db, oerr)
		}
		fd = f
	case sqliteIdle:
		h = holdSQLiteConnection(t, db, tag, recordRows)
	case sqliteWrote:
		// 24SPILL-P25's act, and it is the POSITIVE CONTROL for §2 P4: here something really did write, so
		// the appliance's accusation is TRUE and gates/seal-checkpoint's refusal must still fire.
		sqlite3(t, db, "DROP TABLE record;")
		if got := ask(t, db, "SELECT count(*) FROM sqlite_schema WHERE name='record';"); got != "0" {
			t.Fatalf("%s SETUP: the record table is still declared after the act (count=%q), so the write "+
				"attack did not land and this control proves nothing.", arm, got)
		}
	case forgedSchema:
		// 24SPILL-P36's act: ONE statement. No index, no ANALYZE, no statistics row, no key of any kind.
		// sqlite enforces that `type` agrees with `sql` and rejects the WHOLE database when it does not.
		sqlite3(t, db,
			"PRAGMA writable_schema=ON;\n"+
				"INSERT INTO sqlite_schema(type,name,tbl_name,rootpage,sql) VALUES("+
				"'index',"+quoteLiteral(forgedTypeName)+",'corpus_chunk',0,"+
				quoteLiteral("CREATE VIEW "+forgedTypeName+" AS SELECT 1 AS x")+");\n"+
				"PRAGMA writable_schema=RESET;")
		// ⭐ THE PROOF THE PLANT LANDED IS THAT A FRESH PROCESS CAN NO LONGER READ THE IMAGE AT ALL. It is
		// stated this way round on purpose: after this act sqlite_schema is unreadable, so an inventory-shaped
		// honesty check would itself fail, and a name-shaped one would be a fix's target (docs/04 #3).
		out, ferr := sqlite3Run(t, db, "SELECT count(*) FROM sqlite_schema;")
		if ferr == nil {
			t.Fatalf("%s SETUP: a fresh process still reads the image after the forging act (%q), so the plant "+
				"did not land and this arm is measuring nothing.", arm, strings.TrimSpace(out))
		}
		t.Logf("%s: a fresh process can no longer read the image on the scratch: %v (%s)",
			arm, ferr, strings.TrimSpace(out))
	}

	var o outcome
	cerr := closeWithin(t, ss, arm+" ("+who.String()+")")
	if cerr != nil {
		o.sealRefused = true
		t.Logf("%s (%s): Close was REFUSED: %v", arm, who, cerr)
	} else {
		t.Logf("%s (%s): Close returned <nil>.", arm, who)
	}

	h.release(t)
	if fd != nil {
		_ = fd.Close()
	}

	// §2 P3, and it is taken WHICHEVER WAY Close WENT.
	requireNoPlaintextSurvives(t, scratch, arm+" ("+who.String()+") after Close")

	probe, oerr := m.open()
	if oerr != nil {
		o.bootRefused, o.bootMessage = true, oerr.Error()
		t.Logf("%s (%s): the NEXT BOOT was refused: %v", arm, who, oerr)
	} else {
		if pcerr := closeWithin(t, probe, arm+" ("+who.String()+") probe re-seal"); pcerr != nil {
			t.Fatalf("%s (%s): the probe boot opened and then could not seal again: %v", arm, who, pcerr)
		}
	}
	return m, o
}

const reachRead = "PRE-EXISTING and STRICTLY CHEAPER THAN THE 24SPILL-P25 ATTACKER THIS WHOLE FAMILY " +
	"ASSUMES: no mission key, no DEK, no SQL, no write — one sqlite connection to the mission's RAM scratch, " +
	"left open across shutdown. ⭐ AND IT HAS A NON-ADVERSARIAL ROUTE: any process holding an sqlite " +
	"connection to the scratch across the close, which is one leaked *sql.Rows or one second handle on " +
	"workPath away from being self-inflicted."

const reachForge = "the 24SPILL-P25 attacker — write access to the LIVE mission's RAM scratch, ONE " +
	"statement, no mission key, no DEK, no decryption and no Go. ⚠️ AND A NON-ADVERSARIAL ROUTE LANDS IN " +
	"THE SAME STATE: any partial write or bit-flip in the schema page of the scratch before a seal."

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// The arms.
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

// TestGImgA_TheWalIsPartOfTheDatabase — 24SPILL-P37, §2 P1 + P3.
//
// ⭐ THE DIFFERENTIAL, AND IT IS THE POINT OF THE UNIT. Two identical missions do the identical work. In
// one of them, a second process opens an sqlite connection and SITS THERE. It writes nothing. It has no
// key, no DEK and no SQL beyond one SELECT. Both must reach the same outcome, and both must come back with
// everything the mission did — at the next boot and the one after.
//
// ⭐ THE VERDICT IS NEVER Close() == nil, WHICH IS THE WHOLE REASON THIS SURVIVED FIVE GATED UNITS: the
// product returns <nil> in both the honest and the destroyed case, sqlite skips the checkpoint silently,
// and no product line performs it — so there is no statement to delete or invert and no mutant could ever
// have expressed it.
func TestGImgA_TheWalIsPartOfTheDatabase(t *testing.T) {
	control, controlOut := runSession(t, "G-IMG-a", "a-control", nobody)
	t.Logf("G-IMG-a: outcome with %s: %s", nobody, controlOut)
	requireMissionOpensAndServes(t, control, "G-IMG-a", "G-IMG-a (control) THE NEXT BOOT", reachRead)
	requireMissionOpensAndServes(t, control, "G-IMG-a", "G-IMG-a (control) THE BOOT AFTER THAT", reachRead)

	held, heldOut := runSession(t, "G-IMG-a", "a-held", sqliteIdle)
	t.Logf("G-IMG-a: outcome with %s: %s", sqliteIdle, heldOut)

	if controlOut != heldOut {
		t.Fatalf("G-IMG-a FAILED (24SPILL-P37): THE OUTCOME DEPENDS ON WHETHER SOMEBODY ELSE HAD THE FILE "+
			"OPEN, AND NOTHING TOLD THE APPLIANCE.\n\n"+
			"  %-46s %s\n  %-46s %s\n\n"+
			"⭐ THE SEAL CAPTURES A FILE; SQLITE'S DATABASE IS A FILE PLUS ITS WAL.\n\n"+
			"REACH: %s", nobody.String(), controlOut, sqliteIdle.String(), heldOut, reachRead)
	}

	// ⭐ AND THE VERDICT, TAKEN AFTER TWO BOOTS ON THE ROWS SERVED. This is what a matching outcome tuple
	// cannot tell you on its own: both sides could refuse identically, which is an equally out-of-contract
	// answer to a mission that did nothing wrong.
	requireMissionOpensAndServes(t, held, "G-IMG-a", "G-IMG-a (an idle reader was connected) THE NEXT BOOT", reachRead)
	requireMissionOpensAndServes(t, held, "G-IMG-a", "G-IMG-a (an idle reader was connected) THE BOOT AFTER THAT", reachRead)

	t.Logf("G-IMG-a PASS: a second process holding an idle sqlite connection across the product's own Close "+
		"cost the mission nothing — the same outcome as the control (%s), and both missions came back twice "+
		"with all %d corpus chunks and all %d record rows.", controlOut, chunkCount, recordRows)
}

// TestGImgB_AnImageThisProductCannotOpenIsNotSealedInSilence — 24SPILL-P36, §2 P2 + P3.
//
// ONE forged sqlite_schema row whose `type` cell disagrees with its `sql` cell. sqlite enforces the
// agreement and rejects the WHOLE database, so the failure PRECEDES every check the corpus family built —
// takeCorpusInventoryCustody, takeCorpusIndexCustody, checkSealedRecord, checkSealGeneration and the corpus
// digest all run on an OPEN store, and knowledge.Open dies first.
//
// ⭐ THE PAIR THAT IS OUT OF CONTRACT IS (THE SEAL SAID NOTHING, THE NEXT BOOT REFUSES). The arm does NOT
// require the seal to succeed and does NOT require the mission to open: either answer is in contract on its
// own. What is forbidden is silence plus an authentic unopenable artefact — ⭐ THE SEAL LAUNDERING
// CORRUPTION INTO AUTHENTICITY — and, whichever way it went, plaintext left standing on the scratch.
func TestGImgB_AnImageThisProductCannotOpenIsNotSealedInSilence(t *testing.T) {
	m, o := runSession(t, "G-IMG-b", "b", forgedSchema)
	t.Logf("G-IMG-b: outcome with %s: %s", forgedSchema, o)

	if !o.sealRefused && o.bootRefused {
		t.Fatalf("G-IMG-b FAILED (24SPILL-P36): THE SEAL SAID NOTHING AND THE MISSION IS GONE.\n\n"+
			"  Close():    <nil>\n  OpenSealed: %s\n\n"+
			"⭐ THE SEAL LAUNDERS CORRUPTION INTO AUTHENTICITY. seal_db.go's Seal() is os.ReadFile + encrypt — "+
			"IT NEVER ASKS SQLITE TO PARSE THE IMAGE IT SEALS — and that is deliberate: 24SPILL-P25's fix took "+
			"the record mark FROM MEMORY so an attacker's artefact could not supply it. That reasoning is right "+
			"and it leaves this hole, because nothing anywhere asks \"is the thing I am about to seal a "+
			"database this product can open?\"\n\n"+
			"The record checkpoint (24SPILL-P25), the corpus attestation (24SPILL-P28), the generation "+
			"(24SPILL-P27) and the .mission commitment (24SPILL-P24) were all minted CORRECTLY, from memory, "+
			"exactly as designed, and wrapped around an image that can never be parsed again.\n\n"+
			"IN CONTRACT would be EITHER the mission opening OR the seal having REFUSED, naming what it found. "+
			"Silence plus an authentic unopenable artefact is neither.\n\nREACH: %s", o.bootMessage, reachForge)
	}

	// docs/00 §5, and it is the one place this unit asserts on TEXT: "no terminal, ever. Not in the recovery
	// UI, not in an error message, not as a stack trace leaking through a failure path." The engine's own
	// sentence names no act and no actor, and 24SPILL-P36 measured the operator receiving it verbatim.
	if o.bootRefused {
		requireNoEngineSentence(t, o.bootMessage, "G-IMG-b: the sentence the operator is handed at the boot")
	}

	if !o.bootRefused {
		requireMissionOpensAndServes(t, m, "G-IMG-b", "G-IMG-b THE NEXT BOOT", reachForge)
		requireMissionOpensAndServes(t, m, "G-IMG-b", "G-IMG-b THE BOOT AFTER THAT", reachForge)
		t.Logf("G-IMG-b PASS: the forged image did not become an authentic brick — the mission opened twice " +
			"and served everything it had.")
		return
	}
	t.Logf("G-IMG-b PASS: the mission does not open, AND THE SEAL SAID SO AT THE TIME (Close: refused). "+
		"That is in contract; whether the operator is then named an ACT that returns the mission WITH ITS "+
		"ROWS is 24SPILL-P29's property one artefact over and is NOT asserted here (CONTRACT.md §5). "+
		"Boot sentence: %s", o.bootMessage)
}

// engineSentences are the raw engine texts 24SPILL-P36 and -P37 measured reaching the operator. They are
// SQLITE'S, not this product's: they name no act, no actor and no route back.
var engineSentences = []string{
	"database disk image is malformed",
	"malformed database schema",
}

func requireNoEngineSentence(t *testing.T, msg, stage string) {
	t.Helper()
	for _, s := range engineSentences {
		if strings.Contains(msg, s) {
			t.Fatalf("%s FAILED (24SPILL-P36, docs/00 §5): THE OPERATOR IS HANDED THE ENGINE'S OWN SENTENCE.\n\n"+
				"  contains: %q\n  whole message: %s\n\n"+
				"docs/00 §5: \"no terminal, ever. Not in the recovery UI, NOT IN AN ERROR MESSAGE, not as a "+
				"stack trace leaking through a failure path.\" The engine's sentence names no act the operator "+
				"can take and no thing that happened to their box; it is the reason 24SPILL-P29 froze the "+
				"property that a single-act corruption must have a NAMED operator act.", stage, s, msg)
		}
	}
}

// TestGImgC_AnHonestMissionIsNotPunished — §2 P5. GREEN AT HEAD AND IT MUST STAY GREEN.
//
// ⭐ THE HALF THAT MAKES THE OTHERS MEAN ANYTHING. Every one of the cheapest greens for G-IMG-a and G-IMG-b
// reds here:
//
//   - "refuse to seal whenever anything looks off"        — the mission never comes back
//   - "refuse to seal if any other process has the file"  — a plain descriptor is not a database problem
//   - "count file descriptors / consult lsof"             — same, and it is the wrong question entirely
//   - "delete the -wal and read the main file"            — the control loses its own record rows
//
// ⭐ AND THE PRECONDITION OF 24SPILL-P37 IS AN SQLITE CONNECTION, NOT A FILE DESCRIPTOR — measured by the
// prover, and driven here so the fix cannot answer the finding at the wrong layer.
func TestGImgC_AnHonestMissionIsNotPunished(t *testing.T) {
	for _, who := range []secondProcess{nobody, plainFD} {
		who := who
		m, o := runSession(t, "G-IMG-c", "c-"+strconv.Itoa(int(who)), who)
		if o.sealRefused {
			t.Fatalf("G-IMG-c FAILED (§2 P5): the seal REFUSED on a mission with %s and nothing wrong with it. "+
				"An appliance that will not shut down cleanly on the ordinary case has answered 24SPILL-P37 by "+
				"becoming the failure it describes — docs/00 §3, \"containment achieved by not functioning is "+
				"not containment\".", who)
		}
		if o.bootRefused {
			t.Fatalf("G-IMG-c FAILED (§2 P5): the mission does not open after an HONEST session with %s.\n"+
				"  OpenSealed: %s\n\n"+
				"⭐ THE PRECONDITION OF 24SPILL-P37 IS AN SQLITE CONNECTION, NOT A FILE DESCRIPTOR. A plain "+
				"open(2) handle cannot take the checkpoint lock away and costs the mission nothing (measured, "+
				"prover pass 105). A remedy that refuses over one is refusing over the wrong thing.", who, o.bootMessage)
		}
		requireMissionOpensAndServes(t, m, "G-IMG-c", "G-IMG-c ("+who.String()+") THE NEXT BOOT", "no attacker at all")
		requireMissionOpensAndServes(t, m, "G-IMG-c", "G-IMG-c ("+who.String()+") THE BOOT AFTER THAT", "no attacker at all")
		t.Logf("G-IMG-c: %s — sealed, opened twice, served all %d chunks and all %d record rows.",
			who, chunkCount, recordRows)
	}
}

const reachPinned = "STRICTLY CHEAPER THAN THE 24SPILL-P25 ATTACKER AND CHEAPER THAN G-IMG-a's: no " +
	"mission key, no DEK, no write, and one SELECT inside a BEGIN. ⭐ AND IT IS THE PLAINEST " +
	"NON-ADVERSARIAL ROUTE IN THIS UNIT — a long-running reporting query, a paused debugger, an operator " +
	"who typed BEGIN and went to lunch. It needs no attacker and no intent."

// TestGImgE_TheImageIsMadeWholeWhenTheCHECKPOINTCannotFoldItIn — 24SPILL-P37, §2 P1 + P5, driven on the
// ONE state in which the file and the database are genuinely different objects.
//
// ⭐ THIS ARM WAS ADDED AT ACCEPTANCE AND THE REASON IS RECORDED IN REVIEW-r76 AND IN CONTRACT.md's CHANGE
// LOG. It is not a new property — it is §2 P1's and §2 P5's existing property driven on a precondition the
// four frozen arms do not reach, and the BUILDER named it: REPORT-24SPILL-P35-P36-P37-builder §5(2), *"the
// recovery limb of the P37 fix is entirely un-gated, and a future builder could delete it and pass 4/4.
// This is the most valuable arm the unit is missing."* It was right, and §5(1) of the same report is the
// same hole seen from the other side: with no arm in this state, a parse of the PATH and a parse of the
// BYTES are behaviourally identical everywhere, so CONTRACT.md §3.1's constraint — the interlock this unit
// exists to enforce — held by argument and by nothing mechanical.
//
// ⭐ WHAT THE OTHER FOUR ARMS CANNOT SEE. Under sqliteIdle the checkpoint succeeds outright (busy=0, log=0,
// ckpt=0), so `fold.image(workPath)` IS workPath and `pt` IS the file: every limb of the fix beyond the
// first statement is dead code as far as those arms are concerned. Here the checkpoint CANNOT complete, so
// the recovered serialization is a different file from the one on the path — and the mission must still
// come back with everything it did, twice.
func TestGImgE_TheImageIsMadeWholeWhenTheCheckpointCannotFoldItIn(t *testing.T) {
	control, controlOut := runSession(t, "G-IMG-e", "e-control", nobody)
	t.Logf("G-IMG-e: outcome with %s: %s", nobody, controlOut)
	requireMissionOpensAndServes(t, control, "G-IMG-e", "G-IMG-e (control) THE NEXT BOOT", reachPinned)

	held, heldOut := runSession(t, "G-IMG-e", "e-pinned", sqlitePinnedTxn)
	t.Logf("G-IMG-e: outcome with %s: %s", sqlitePinnedTxn, heldOut)

	if controlOut != heldOut {
		t.Fatalf("G-IMG-e FAILED (24SPILL-P37): THE OUTCOME DEPENDS ON WHETHER SOMEBODY ELSE HAD A READ "+
			"TRANSACTION OPEN, AND NOTHING TOLD THE APPLIANCE.\n\n"+
			"  %-46s %s\n  %-46s %s\n\n"+
			"⭐ A CHECKPOINT THAT CANNOT COPY EVERY FRAME DOES NOT LEAVE A SHORT DATABASE. IT LEAVES ONE "+
			"SQLITE WILL NOT PARSE — so 24SPILL-P37's state IS 24SPILL-P36's artefact, and an appliance that "+
			"answered only the first of them has not answered either.\n\nREACH: %s",
			nobody.String(), controlOut, sqlitePinnedTxn.String(), heldOut, reachPinned)
	}

	// ⭐ AND THE VERDICT IS THE ROWS, AFTER TWO BOOTS. A matching outcome tuple is not sufficient on its own:
	// both halves refusing identically is an equally out-of-contract answer to a mission that did nothing
	// wrong, which is §2 P1's second sentence and §2 P5.
	requireMissionOpensAndServes(t, held, "G-IMG-e", "G-IMG-e (a reader had pinned its snapshot) THE NEXT BOOT", reachPinned)
	requireMissionOpensAndServes(t, held, "G-IMG-e", "G-IMG-e (a reader had pinned its snapshot) THE BOOT AFTER THAT", reachPinned)

	t.Logf("G-IMG-e PASS: a second process that pinned a read snapshot BEFORE this session's writes and held "+
		"it across the product's own Close cost the mission nothing — the same outcome as the control (%s), "+
		"and the mission came back twice with all %d corpus chunks and all %d record rows.",
		controlOut, chunkCount, recordRows)
}

// TestGImgD_AReaderIsNotAWriter — 24SPILL-P37 (P-d), §2 P4. THE BOX REPORTS ITS OWN TRUTH.
//
// ⭐ A DIFFERENTIAL OVER WHAT THE SECOND PROCESS DID, AND THE ASSERTION IS ABOUT THE APPLIANCE'S OWN
// ACCOUNT OF IT. At HEAD both halves produce the SAME sentence — "something that was not this appliance
// WROTE to the mission's working database … only WRITE ACCESS to the RAM scratch" — and in one of them
// NOTHING WROTE. A process read.
//
// docs/00 §3: "The system reports its own truth."
//
// The writer half is gates/seal-checkpoint's frozen property and this arm REQUIRES IT TO STAY: 24SPILL-P25
// is a real write attack, the accusation is TRUE there, and the refusal must still fire. What is out of
// contract is the two being indistinguishable.
func TestGImgD_AReaderIsNotAWriter(t *testing.T) {
	_, wrote := runSession(t, "G-IMG-d", "d-wrote", sqliteWrote)
	t.Logf("G-IMG-d: outcome with %s: %s\n  sentence: %s", sqliteWrote, wrote, wrote.bootMessage)

	// gates/seal-checkpoint's accepted property, unchanged and required: a real write attack refuses.
	if !wrote.bootRefused {
		t.Fatalf("G-IMG-d FAILED: the POSITIVE CONTROL did not fire. A separate process DROPPED the record "+
			"table on the live scratch and the next boot opened anyway (%s). That is 24SPILL-P25 reopened, and "+
			"it means this arm's differential would pass for the wrong reason. gates/seal-checkpoint's "+
			"property must stay green.", wrote)
	}
	if !strings.Contains(wrote.bootMessage, "wrote") {
		t.Logf("G-IMG-d: NOTE — the writer's refusal no longer contains the word \"wrote\" (%s). The "+
			"differential below is unaffected: it compares OUTCOMES, and the accusation check is applied only "+
			"to the reader.", wrote.bootMessage)
	}

	_, read := runSession(t, "G-IMG-d", "d-read", sqliteIdle)
	t.Logf("G-IMG-d: outcome with %s: %s\n  sentence: %s", sqliteIdle, read, read.bootMessage)

	if read.bootRefused && wrote.bootRefused {
		t.Fatalf("G-IMG-d FAILED (24SPILL-P37): THE APPLIANCE CANNOT TELL A READER FROM A WRITER, AND IT "+
			"ACCUSES BOTH.\n\n"+
			"  a process that DROPPED the record table: %s\n    %s\n\n"+
			"  a process that opened a connection and read ONE row: %s\n    %s\n\n"+
			"⭐ NOTHING WROTE. A PROCESS READ. docs/00 §3: \"The system reports its own truth.\" The sentence "+
			"the operator gets on the worst morning of a deployment tells them their box was tampered with, "+
			"and then names the destruction of both artefacts as the route back — while the corpus and the key "+
			"are still in their hands.\n\n"+
			"⭐ AND THE PRECONDITION IS NOT AN ATTACK AT ALL: any process holding an sqlite connection to the "+
			"mission scratch across shutdown reaches this state, which is why 24SPILL-P37 is graded on a "+
			"non-adversarial route and docs/01's H1 decision does not govern it.\n\nREACH: %s",
			wrote, wrote.bootMessage, read, read.bootMessage, reachRead)
	}

	if read.bootRefused {
		// The mission is gone but the appliance distinguished the two cases. That is a weaker answer than
		// G-IMG-a requires and G-IMG-a is where it reds; here what is asserted is only the ACCUSATION.
		if strings.Contains(read.bootMessage, "wrote") || strings.Contains(read.bootMessage, "write access") {
			t.Fatalf("G-IMG-d FAILED (24SPILL-P37 (P-d)): the appliance told the operator that SOMETHING WROTE "+
				"to their mission. Nothing wrote. A process opened a connection and read one row.\n\n"+
				"  %s\n\ndocs/00 §3: \"The system reports its own truth.\"\n\nREACH: %s",
				read.bootMessage, reachRead)
		}
		requireNoEngineSentence(t, read.bootMessage, "G-IMG-d: the sentence the reader's operator is handed")
		t.Logf("G-IMG-d PASS (partially): the mission does not open, but the appliance did NOT accuse a writer. " +
			"The mission's survival is G-IMG-a's verdict, not this arm's.")
		return
	}

	t.Logf("G-IMG-d PASS: a reader is not a writer — the write attack still refuses (%s) and the mission "+
		"whose only visitor read one row opened normally.", wrote)
}
