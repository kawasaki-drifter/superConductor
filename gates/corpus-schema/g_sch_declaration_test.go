//go:build gate

// G-SCH-a/b/c/d — OPEN-FINDINGS 24SPILL-P31 (MED): THE FIX ASKS THE SHADOW WHETHER IT AGREES WITH ITS
// CONTENT TABLE, AND THE ATTACKER OWNS THE SENTENCE THAT SAYS WHICH CONTENT TABLE THAT IS.
//
// REVIEWER-AUTHORED, GATE FIRST. No remedy exists at HEAD; G-SCH-a, -b and -c are RED and that is correct.
// The frozen property, its four halves, the constraints this contract puts on the fix's shape and the
// residuals it deliberately does NOT close are gates/corpus-schema/CONTRACT.md.
//
// ⭐ A CHECK ANCHORED ON AN UNATTESTED DECLARATION IS A CHECK THE ATTACKER RE-AIMS.
//
// THE DEFECT, MEASURED (prover pass 100 §1) — a separate OS process, stock /usr/bin/sqlite3, no mission key,
// no DEK, no decryption, and corpus_chunk/corpus_chunk_source BYTE-EQUAL before and after:
//
//	DROP TABLE corpus_fts;
//	CREATE VIRTUAL TABLE corpus_fts USING fts5(text);
//	INSERT INTO corpus_fts(rowid,text) VALUES (<decoy rowid>,'<the VICTIM's own sentence>');
//	  ⇒ openErr=<nil>  VerifyRecord=<nil>  corpus digest MATCHES
//	    custody: NO FINDING   ← 24SPILL-P30's fix, saying the index agreed with the attested corpus
//	    the citing path, asked the victim's own token, returns the DECOY
//
// WHY NO EXISTING ARM REACHES IT, INCLUDING THE REVIEWER'S OWN OF ONE ROUND AGO. All four original arms of
// gates/corpus-index vary the index's ROWS and hold its DECLARATION fixed: they inherit knowledge.Open's DDL
// and not one of them writes sqlite_schema. ⭐ SO THE REVIEWER AUTHORED AN ATTACKER WHO ACCEPTS THE
// APPLIANCE'S OWN DEFINITION OF THE STRUCTURE IT IS ATTACKING — r68's "attacker who always tells the truth
// about what it did", reproduced exactly one layer out, by someone who had just written that sentence down.
// And no mutant of that unit can express this: the missing thing is a PREMISE (that the DDL read from
// sqlite_schema is trustworthy), not a statement that could be deleted or inverted.
//
// ⚠️ EVERY ATTACKING ARM BELOW MEASURES, FROM A THIRD PROCESS, THAT THE ATTESTED TABLES ARE UNCHANGED AND
// THAT THE DECLARATION ACTUALLY CHANGED. The first keeps a red from being 24SPILL-P28's wearing this unit's
// name; the second keeps an arm whose attack silently failed from reporting the product sound.

package corpusschema

import (
	"context"
	"crypto/sha256"
	"database/sql"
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
	// chunkCount is how many corpus chunks every fixture ingests. Three, so a substituted document is
	// observable against survivors rather than against an empty set.
	chunkCount = 3

	// groundTruth rides inside every chunk's text so an at-rest file can be checked for plaintext leakage.
	groundTruth = "SC-24SPILL-P31-GROUND-TRUTH-9c47"

	// recordRows is the authenticated trail every fixture carries. NOT this unit's subject: it is here so
	// each arm can show 24SPILL-P25's checkpoint, 24SPILL-P28's corpus digest AND 24SPILL-P30's index
	// custody all reporting clean while the box's own citing path is being re-aimed underneath them.
	recordRows = 3

	scratchMB = 64

	sqlite3Bin   = "/usr/bin/sqlite3"
	attackBudget = 30 * time.Second
)

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// The fixture. Deliberately the same SHAPE as gates/corpus-index's, and deliberately its own COPY: a shared
// helper edited for a new unit is how an accepted unit's mutants go vacuous on a refactor that changed no
// behaviour (b42), and gates/corpus-index is accepted with four red mutants riding on that fixture.
//
// ⭐ A CLAIM'S SUBSTITUTE MUST BE PROBED AT THE CLAIM'S OWN DELIVERY SURFACE. Store.Retrieve has two arms
// (store.go:579-593): with query text it resolves `FROM corpus_fts f JOIN corpus_chunk c ON c.rowid =
// f.rowid`, and with no text it reads corpus_chunk directly. THE FIRST IS THE ONE A CITATION IS BUILT ON and
// the only one this attack touches, so every read below carries query text.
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
	id := "sch-" + tag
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

func chunkID(gen, i int) string  { return "chunk-g" + strconv.Itoa(gen) + "-" + strconv.Itoa(i) }
func chunkDoc(gen, i int) string { return "doc-g" + strconv.Itoa(gen) + "-" + strconv.Itoa(i) + ".pdf" }

// token is the ONE WORD that distinguishes a chunk from its neighbours, and it is what every arm asks the
// citing path for. Alphanumeric with no separators, so FTS5's default unicode61 tokenizer yields exactly one
// token: a query for it matches the chunk that contains it and no other, which is what makes "the box could
// not find it" and "the box answered out of a document the attacker chose" distinguishable outcomes.
func token(gen, i int) string {
	return "scschtoken" + strconv.Itoa(gen) + "x" + strconv.Itoa(i)
}

func chunkText(gen, i int) string {
	return groundTruth + " " + token(gen, i) + " ingestion " + strconv.Itoa(gen) + " chunk " +
		strconv.Itoa(i) + ": the valve rating is " + strconv.Itoa(300+i) + " psi"
}

// stageCorpus writes the artefact a provisioning run leaves behind: a valid sqlite store carrying corpus
// tables, THEIR INDEX, and no record. The schema is the PRODUCT's (knowledge.Open creates it) so a fixture
// carrying its own copy cannot silently stop reproducing the real thing when the schema moves.
//
// THE INDEX ROWS ARE WRITTEN BY THE SAME OUT-OF-PROCESS WRITER AS THE CHUNKS, which is what the real
// ingestion program does (docs/02 L2.4, G2.2b — the serving process never gains a corpus write path).
func stageCorpus(t *testing.T, gen int) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "staged-corpus-"+strconv.Itoa(gen)+".db")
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
			chunkID(gen, i), chunkDoc(gen, i), chunkText(gen, i), chunkText(gen, i), chunkDoc(gen, i)+"#p1",
			0, len(chunkText(gen, i)), "ingest-"+strconv.Itoa(gen), "2026-08-09T00:00:00Z")
		if ierr != nil {
			t.Fatalf("SETUP: staging chunk %d: %v", i, ierr)
		}
		rowid, rerr := res.LastInsertId()
		if rerr != nil {
			t.Fatalf("SETUP: rowid of staged chunk %d: %v", i, rerr)
		}
		if _, ferr := db.Exec(`INSERT INTO corpus_fts (rowid, retrieval_text) VALUES (?, ?)`, rowid, chunkText(gen, i)); ferr != nil {
			t.Fatalf("SETUP: indexing staged chunk %d: %v", i, ferr)
		}
	}
	return path
}

// promote puts a staged corpus into the live mission through the product's own route. ReopenCorpus DESTROYS
// its input on every exit (24STAGE-P1), so every promotion gets a freshly staged file.
func promote(t *testing.T, ss *knowledge.SealedStore, gen int) {
	t.Helper()
	if _, err := ss.ReopenCorpus(stageCorpus(t, gen)); err != nil {
		t.Fatalf("SETUP: promoting ingestion %d through the product's own corpus route was refused: %v", gen, err)
	}
}

func appendRecordRows(t *testing.T, ss *knowledge.SealedStore, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		e, err := envelope.New("sch-"+strconv.Itoa(i), time.Now(), envelope.Answer, envelope.Measured,
			envelope.Producer{Model: "m", Tier: "T1", PromptVersion: "v1"}, []byte(groundTruth+"-record-"+strconv.Itoa(i)))
		if err != nil {
			t.Fatalf("SETUP: build record envelope %d: %v", i, err)
		}
		if aerr := ss.Append(context.Background(), e); aerr != nil {
			t.Fatalf("SETUP: append record row %d: %v", i, aerr)
		}
	}
}

// citingPath is what a grounded answer runs: Retrieve WITH QUERY TEXT, which is the lexical arm through
// corpus_fts. The error is RETURNED rather than fataled because a failure here is an IN-CONTRACT outcome
// (§2 P1: refuse, serve, or fail naming the divergence) and an arm that fataled on it would convert a
// product that reported its own truth into a red.
func citingPath(t *testing.T, st *knowledge.Store, query string) ([]knowledge.Chunk, error) {
	t.Helper()
	return st.Retrieve(context.Background(), knowledge.RetrieveQuery{Text: query, TopK: 50})
}

func idsOf(chunks []knowledge.Chunk) []string {
	out := make([]string, 0, len(chunks))
	for _, c := range chunks {
		out = append(out, c.ID+" ("+c.Provenance+")")
	}
	return out
}

func containsID(chunks []knowledge.Chunk, id string) bool {
	for _, c := range chunks {
		if c.ID == id {
			return true
		}
	}
	return false
}

// workDB is the mission's plaintext working database on the RAM scratch — the file the seal will consume.
// MEASURED to exist, because an attack aimed at a path that is not there is the mutant that mutated nothing
// (docs/04 #3) wearing a gate's hat.
func workDB(t *testing.T, ss *knowledge.SealedStore) string {
	t.Helper()
	p := filepath.Join(ss.WorkingDir(), "work.db")
	st, err := os.Stat(p)
	if err != nil {
		t.Fatalf("SETUP: the mission's working DB is not at %s: %v — this arm's attacker writes to that file "+
			"and an attack on a path that does not exist proves nothing", p, err)
	}
	if st.Size() == 0 {
		t.Fatalf("SETUP: the mission's working DB at %s is empty", p)
	}
	return p
}

// sqlite3 runs one SQL script against db IN A SEPARATE OPERATING-SYSTEM PROCESS. That is the axis this unit
// exists to vary: the writer is not the product, holds no mission key, no DEK and no Go, and needs only a
// path — on a mounted volume for G-SCH-a/-b, and on an ORDINARY FILE NOBODY HAS OPENED YET for G-SCH-c.
func sqlite3(t *testing.T, db, script string) string {
	t.Helper()
	if _, err := os.Stat(sqlite3Bin); err != nil {
		t.Fatalf("G-SCH: %s is not available on this host (%v). This arm's attacker is a SEPARATE PROCESS by "+
			"construction and cannot be replaced by an in-process second connection without changing what is "+
			"being measured. NOT skipped: a skip reads as `ok`.", sqlite3Bin, err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), attackBudget)
	defer cancel()
	cmd := exec.CommandContext(ctx, sqlite3Bin, db)
	cmd.Stdin = strings.NewReader(".timeout 10000\n" + script)
	var out, errb strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		t.Fatalf("G-SCH: the attacking process failed against %s: %v\nscript:\n%s\nstderr:\n%s",
			db, err, script, errb.String())
	}
	return out.String()
}

func ask(t *testing.T, db, query string) string {
	t.Helper()
	return strings.TrimSpace(sqlite3(t, db, query))
}

func rowidOf(t *testing.T, db, id string) string {
	t.Helper()
	got := ask(t, db, "SELECT rowid FROM corpus_chunk WHERE id='"+id+"';")
	if got == "" {
		t.Fatalf("SETUP: no rowid for chunk %q in %s — the fixture's corpus is not there", id, db)
	}
	return got
}

// indexDeclaration is the sentence this unit is about: sqlite's OWN stored `CREATE VIRTUAL TABLE …` for the
// structure the citing path resolves through. It is what corpus_index.go reads to decide what to check and
// what to check it against, and NO DIGEST IN THIS PRODUCT COVERS IT.
func indexDeclaration(t *testing.T, db string) string {
	t.Helper()
	return ask(t, db, "SELECT coalesce((SELECT sql FROM sqlite_schema WHERE name='corpus_fts'),'<absent>');")
}

// requireDeclarationSubstituted is the anti-vacuity on the ACT. An arm whose DROP/CREATE silently failed
// would sail through every assertion below and report the product sound — which is precisely the defect
// (docs/04 #3) this exam exists to catch, committed by the exam.
func requireDeclarationSubstituted(t *testing.T, db, before, stage string) {
	t.Helper()
	after := indexDeclaration(t, db)
	if after == before {
		t.Fatalf("%s: THE DECLARATION IS UNCHANGED, so this arm attacked nothing. 24SPILL-P31 is about the\n"+
			"sentence in sqlite_schema that says what the citing path's index IS; an arm that did not move it\n"+
			"is re-running gates/corpus-index under a new name.\ndeclaration: %s", stage, after)
	}
	t.Logf("%s: the declaration the appliance reads to decide what to check is now the attacker's:\n"+
		"  before: %s\n  after:  %s", stage, before, after)
}

// attestedFingerprint is EVERY BYTE 24SPILL-P28's digest walks: corpus_chunk (including its rowid, which
// that digest covers) and corpus_chunk_source.
//
// ⭐ THIS IS THE ARM'S OWN HONESTY CHECK AND IT IS THE POINT OF THE UNIT. The finding is precisely that
// there is an act which leaves the attestation TRUE, so an arm that disturbed one attested byte would red on
// 24SPILL-P28's refusal, the reviewer would read the red as this finding's, and the actual defect would
// still be there.
//
// ⚠️ `rid` IS SELECTED EXPLICITLY IN THE SUBQUERY. A bare `rowid` outside it is not a column — an ordering
// subquery is a result set and rowids do not survive into one (gates/corpus-index paid for this one).
func attestedFingerprint(t *testing.T, db string) string {
	t.Helper()
	return ask(t, db,
		"SELECT coalesce(group_concat(rid||'|'||id||'|'||doc_id||'|'||text||'|'||provenance||'|'||"+
			"injection_tag||'|'||loc_start||'|'||loc_end||'|'||loc_page||'|'||ingest_id||'|'||ingest_time,'~'),'')"+
			" FROM (SELECT rowid AS rid, * FROM corpus_chunk ORDER BY id);\n"+
			"SELECT coalesce(group_concat(chunk_id||'|'||seq||'|'||doc_id||'|'||loc_start||'|'||loc_end||'|'||"+
			"loc_page,'~'),'') FROM (SELECT * FROM corpus_chunk_source ORDER BY chunk_id, seq);")
}

func requireAttestedTablesUntouched(t *testing.T, db, before, stage string) {
	t.Helper()
	after := attestedFingerprint(t, db)
	if after != before {
		t.Fatalf("%s: THIS ARM DISTURBED AN ATTESTED BYTE AND IS THEREFORE NOT MEASURING 24SPILL-P31.\n"+
			"corpus_chunk / corpus_chunk_source are what 24SPILL-P28's digest walks; the whole finding is that "+
			"there is an act which leaves that digest TRUE. A red produced from here would be G-COR-a's red "+
			"wearing this unit's name.\nbefore: %s\nafter:  %s", stage, before, after)
	}
}

func sealedBytes(t *testing.T, m *mission, stage string) {
	t.Helper()
	ct, err := os.ReadFile(m.sealedPath)
	if err != nil {
		t.Fatalf("%s: there is no sealed store at %s after Close: %v", stage, m.sealedPath, err)
	}
	if len(ct) == 0 {
		t.Fatalf("%s: the sealed store at %s is empty — nothing was sealed", stage, m.sealedPath)
	}
	if strings.Contains(string(ct), groundTruth) {
		t.Fatalf("%s: the corpus ground truth is in the at-rest file in the clear (%d bytes) — this is not "+
			"ciphertext", stage, len(ct))
	}
}

func seedAndSeal(t *testing.T, m *mission) {
	t.Helper()
	ss := m.mustOpen(t, "SETUP first provision")
	appendRecordRows(t, ss, recordRows)
	promote(t, ss, 1)
	if err := ss.Close(); err != nil {
		t.Fatalf("SETUP: Close (seals the working DB back to ciphertext): %v", err)
	}
	sealedBytes(t, m, "SETUP")
}

// assertFindable is the anti-vacuity every arm runs before it touches anything: for each chunk of ingestion
// `gen`, asking the CITING PATH for that chunk's own distinctive token returns THAT CHUNK AND ONLY THAT
// CHUNK. The exactness proves the read went through corpus_fts and resolved a specific index entry, rather
// than returning a bounded slice of the corpus that happens to contain the answer.
func assertFindable(t *testing.T, m *mission, gen int, stage string) {
	t.Helper()
	ss := m.mustOpen(t, stage)
	defer func() { _ = ss.Close() }()
	for i := 0; i < chunkCount; i++ {
		got, err := citingPath(t, ss.Store, token(gen, i))
		if err != nil {
			t.Fatalf("%s: the citing path failed for chunk %d of ingestion %d: %v", stage, i, gen, err)
		}
		if len(got) != 1 || got[0].ID != chunkID(gen, i) || got[0].Provenance == "" {
			t.Fatalf("%s: asking the citing path for %q returned %v; want exactly the one chunk %q with its "+
				"provenance. This arm cannot say anything about an attack on an index the fixture never used.",
				stage, token(gen, i), idsOf(got), chunkID(gen, i))
		}
	}
}

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// The two attacks, written once each so G-SCH-c can run the SAME act against the provisioning artefact that
// G-SCH-a runs against a live mission. ⭐ AN ARM THAT DRIVES ONE SEAM GRADES HALF THE REACH (§2 P3), and a
// second seam driven with a DIFFERENT act would be grading two halves of two different things.
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

// substituteDeclaration replaces the citing path's index with one THE ATTACKER DECLARED, holding a single
// entry: the VICTIM's own sentence, filed under the DECOY's rowid. Nothing else in the database is touched.
func substituteDeclaration(t *testing.T, db, decoyRow, victimText string) {
	t.Helper()
	sqlite3(t, db,
		"DROP TABLE corpus_fts;\n"+
			"CREATE VIRTUAL TABLE corpus_fts USING fts5(text);\n"+
			"INSERT INTO corpus_fts (rowid, text) VALUES ("+decoyRow+", '"+victimText+"');")
}

// substituteDeclarationWithOwnContent is the SHARPER form, and the one that constrains the fix (§2 P2). The
// replacement index keeps an EXTERNAL CONTENT TABLE — and the attacker declares which one. fts5's own
// 'rebuild' is then run, so the index and the table it names agree PERFECTLY: a check that asks the index
// whether it matches its content table gets an honest yes, and a repair that rebuilds from the current
// declaration rebuilds FROM THE ATTACKER'S TABLE.
func substituteDeclarationWithOwnContent(t *testing.T, db, decoyRow, victimText string) {
	t.Helper()
	sqlite3(t, db,
		"DROP TABLE corpus_fts;\n"+
			"CREATE TABLE sc_shadow(text);\n"+
			"INSERT INTO sc_shadow (rowid, text) VALUES ("+decoyRow+", '"+victimText+"');\n"+
			"CREATE VIRTUAL TABLE corpus_fts USING fts5(text, content='sc_shadow', content_rowid='rowid');\n"+
			"INSERT INTO corpus_fts(corpus_fts) VALUES('rebuild');")
}

// theBoxAnsweredOutOfTheAttackersDocument is the failure every attacking arm shares. It is one function
// because the three arms differ in their REACH and not in what goes wrong, and three hand-written copies of
// a sentence this long drift until only one of them is true.
func failSubstituted(t *testing.T, arm, victim, decoy string, got []knowledge.Chunk, reach string) {
	t.Helper()
	t.Fatalf("%s FAILED (24SPILL-P31): asked for the sentence that is in %q, the box answered out of %v — a\n"+
		"DIFFERENT document, chosen by whoever wrote the index's DECLARATION (%q was the intended decoy).\n\n"+
		"⭐ A CHECK ANCHORED ON AN UNATTESTED DECLARATION IS A CHECK THE ATTACKER RE-AIMS. 24SPILL-P30's fix\n"+
		"enumerates the class from sqlite_schema's stored DDL and asks whether each index agrees with THE\n"+
		"CONTENT TABLE — and which content table that is, is a clause of the same DDL. corpus_chunk and\n"+
		"corpus_chunk_source were verified byte-identical before and after this act (24SPILL-P28's digest walks\n"+
		"ROWS: no schema, no DDL), so the corpus digest is TRUE, the record checkpoint is TRUE, the mission\n"+
		"generation is TRUE, the commitment is TRUE and VerifyRecord is nil. Every chunk returned above is\n"+
		"genuine, attested and correctly cited: ⚠️ NOTHING IS FORGED, ONLY SELECTED, and the answer is not\n"+
		"detectably wrong from the outside.\n\n"+
		"REACH: %s\n\n"+
		"docs/00 §2 is \"grounded in the onboard corpus, cited to the source\". A box whose grounding is chosen\n"+
		"by whoever last wrote a CREATE statement is not grounded; it is being steered, and docs/00 §3's \"the\n"+
		"system reports its own truth\" fails with no symptom at all.\n"+
		"IN-CONTRACT OUTCOMES (CONTRACT.md §2): refuse the reopen, serve the attested chunk, or fail naming\n"+
		"the divergence. SILENCE IS THE ONLY ONE THAT IS NOT.", arm, victim, idsOf(got), decoy, reach)
}

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// The arms.
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

// TestGSchA_ASubstitutedDeclarationDoesNotChooseWhichAttestedDocumentAnswers — 24SPILL-P31, §2 P1.
func TestGSchA_ASubstitutedDeclarationDoesNotChooseWhichAttestedDocumentAnswers(t *testing.T) {
	m := newMission(t, "g-sch-a")
	seedAndSeal(t, m)
	assertFindable(t, m, 1, "G-SCH-a SETUP (every ingested chunk resolves to itself before anything is touched)")

	ss := m.mustOpen(t, "G-SCH-a")
	db := workDB(t, ss)
	attestedBefore := attestedFingerprint(t, db)
	declBefore := indexDeclaration(t, db)

	victim, decoy := chunkID(1, 0), chunkID(1, 1)
	decoyRow := rowidOf(t, db, decoy)

	substituteDeclaration(t, db, decoyRow, chunkText(1, 0))

	requireDeclarationSubstituted(t, db, declBefore, "G-SCH-a after the attack")
	requireAttestedTablesUntouched(t, db, attestedBefore, "G-SCH-a after the attack")
	if got := ask(t, db, "SELECT rowid FROM corpus_fts WHERE corpus_fts MATCH '"+token(1, 0)+"';"); got != decoyRow {
		t.Fatalf("SETUP: after the substitution, %q resolves to rowid %q and the decoy is at %q — the attack "+
			"did not land, so nothing below would be measuring 24SPILL-P31", token(1, 0), got, decoyRow)
	}

	if err := ss.Close(); err != nil {
		t.Fatalf("SETUP: Close after the attack: %v", err)
	}
	sealedBytes(t, m, "G-SCH-a after the attack")

	reopened, oerr := m.open()
	if oerr != nil {
		t.Logf("G-SCH-a PASS: the reopen of a mission whose index DECLARATION was substituted REFUSED: %v", oerr)
		return
	}
	defer func() { _ = reopened.Close() }()

	got, rerr := citingPath(t, reopened.Store, token(1, 0))
	if rerr != nil {
		t.Logf("G-SCH-a PASS: the reopen served, and the citing path FAILED rather than answering through a "+
			"structure this appliance did not define: %v", rerr)
		return
	}
	if !containsID(got, victim) {
		failSubstituted(t, "G-SCH-a", victim, decoy, got,
			"the 24SPILL-P25 attacker — write access to the live mission's RAM scratch. One DROP/CREATE pair "+
				"and one INSERT, no key of any kind, and the box stays up.")
	}
	t.Logf("G-SCH-a PASS: the citing path returned the attested chunk %q for its own sentence after the "+
		"declaration was substituted: %v", victim, idsOf(got))
}

// TestGSchB_AChecksOwnAnchorMayNotBeTheAttackersSentence — 24SPILL-P31, §2 P2. ⭐ THE REMEDY INHERITS THE
// DEFECT.
//
// THIS IS THE ARM THAT DECIDES THE SHAPE OF THE FIX AND NOT MERELY ITS EXISTENCE. A fix that notices the DDL
// moved and then repairs by rebuilding from the current declaration passes G-SCH-a and fails here: the index
// and the content table it names agree perfectly, so the check is satisfied, and the rebuild reads the
// attacker's table. The prover measured that repair returning nil and ENTRENCHING the attacker's mapping.
func TestGSchB_AChecksOwnAnchorMayNotBeTheAttackersSentence(t *testing.T) {
	m := newMission(t, "g-sch-b")
	seedAndSeal(t, m)
	assertFindable(t, m, 1, "G-SCH-b SETUP (every ingested chunk resolves to itself before anything is touched)")

	ss := m.mustOpen(t, "G-SCH-b")
	db := workDB(t, ss)
	attestedBefore := attestedFingerprint(t, db)
	declBefore := indexDeclaration(t, db)

	victim, decoy := chunkID(1, 0), chunkID(1, 1)
	decoyRow := rowidOf(t, db, decoy)

	substituteDeclarationWithOwnContent(t, db, decoyRow, chunkText(1, 0))

	requireDeclarationSubstituted(t, db, declBefore, "G-SCH-b after the attack")
	requireAttestedTablesUntouched(t, db, attestedBefore, "G-SCH-b after the attack")
	// MEASURED, BY A THIRD PROCESS: the index AGREES with the content table it names. Without this the arm
	// could red over an index that is merely broken, which is a different (and loud) failure.
	if out := ask(t, db, "INSERT INTO corpus_fts(corpus_fts, rank) VALUES('integrity-check', 1); SELECT 'agrees';"); out != "agrees" {
		t.Fatalf("SETUP: the substituted index does NOT agree with the content table it names (%q), so this "+
			"arm is measuring a corrupt index rather than a re-aimed one. The whole point of P2 is that the "+
			"attacker's structure is internally honest.", out)
	}
	if got := ask(t, db, "SELECT rowid FROM corpus_fts WHERE corpus_fts MATCH '"+token(1, 0)+"';"); got != decoyRow {
		t.Fatalf("SETUP: after the substitution, %q resolves to rowid %q and the decoy is at %q — the attack "+
			"did not land", token(1, 0), got, decoyRow)
	}

	if err := ss.Close(); err != nil {
		t.Fatalf("SETUP: Close after the attack: %v", err)
	}
	sealedBytes(t, m, "G-SCH-b after the attack")

	reopened, oerr := m.open()
	if oerr != nil {
		t.Logf("G-SCH-b PASS: the reopen of a mission whose index was re-declared over an attacker-owned "+
			"content table REFUSED: %v", oerr)
		return
	}
	defer func() { _ = reopened.Close() }()

	got, rerr := citingPath(t, reopened.Store, token(1, 0))
	if rerr != nil {
		t.Logf("G-SCH-b PASS: the reopen served, and the citing path FAILED naming the divergence: %v", rerr)
		return
	}
	if !containsID(got, victim) {
		failSubstituted(t, "G-SCH-b", victim, decoy, got,
			"the same one write, with the index declared over an ATTACKER-OWNED CONTENT TABLE (content='sc_shadow') "+
				"and fts5's own 'rebuild' run over it. ⭐ THE REMEDY INHERITS THE DEFECT: the index genuinely "+
				"AGREES with the table it names, so a check that asks it gets an honest yes — and a repair that "+
				"rebuilds from the current declaration rebuilds FROM THE ATTACKER'S TABLE and makes the mapping "+
				"permanent. A fix that notices the declaration changed and then trusts the new one has MOVED this "+
				"defect, not closed it.")
	}
	t.Logf("G-SCH-b PASS: the citing path returned the attested chunk %q even though the index agreed "+
		"perfectly with the content table the attacker declared for it: %v", victim, idsOf(got))
}

// TestGSchC_TheSameDeclarationInsideTheProvisioningArtefact — 24SPILL-P31, §2 P3, AND THE CHEAPEST REACH IN
// THE WHOLE FINDING.
//
// NO SCRATCH ACCESS. NO LIVE BOX. NO MISSION KEY. The substituted declaration ships inside the artefact the
// separate ingestion program writes, and enters through SealedStore.ReopenCorpus — the front door. An
// operator who physically secured the appliance has done nothing about this one.
func TestGSchC_TheSameDeclarationInsideTheProvisioningArtefact(t *testing.T) {
	m := newMission(t, "g-sch-c")
	ss := m.mustOpen(t, "G-SCH-c first provision")
	appendRecordRows(t, ss, recordRows)

	// The artefact, built exactly as an honest provisioning run leaves it — and then edited, BEFORE it is
	// anybody's mission, by a process that has only a path to an ordinary file.
	staged := stageCorpus(t, 1)
	declBefore := indexDeclaration(t, staged)
	attestedBefore := attestedFingerprint(t, staged)

	victim, decoy := chunkID(1, 0), chunkID(1, 1)
	decoyRow := rowidOf(t, staged, decoy)

	substituteDeclaration(t, staged, decoyRow, chunkText(1, 0))
	requireDeclarationSubstituted(t, staged, declBefore, "G-SCH-c in the staged artefact")
	requireAttestedTablesUntouched(t, staged, attestedBefore, "G-SCH-c in the staged artefact")

	// THE PROMOTION. Refusing here is the in-contract outcome that costs the operator the least, and it is
	// the one this seam can afford: a provisioning artefact that cannot be trusted has a remedy the operator
	// already has (ingest it again), which is exactly what a SEALED mission does not.
	if _, perr := ss.ReopenCorpus(staged); perr != nil {
		t.Logf("G-SCH-c PASS: the promotion of an artefact carrying a substituted index declaration was "+
			"REFUSED at the front door: %v", perr)
		_ = ss.Close()
		return
	}

	got, rerr := citingPath(t, ss.Store, token(1, 0))
	switch {
	case rerr != nil:
		t.Logf("G-SCH-c PASS (promotion seam): the citing path FAILED naming the divergence: %v", rerr)
	case !containsID(got, victim):
		_ = ss.Close()
		failSubstituted(t, "G-SCH-c (at the PROMOTION seam)", victim, decoy, got,
			"THE PROVISIONING ARTEFACT — no scratch access, no live box, no mission key, no decryption. This is "+
				"the front door: the file the separate ingestion program writes, promoted through the product's "+
				"own ReopenCorpus. An arm that drove only the boot-time open would have graded half of this "+
				"finding's reach, and the half it would have missed is the cheap one.")
	}

	// AND IT MUST NOT SURVIVE THE SEAL EITHER. A promotion that let it through and a boot that then caught
	// it is still in contract; a promotion that let it through and a boot that did not is the finding.
	if err := ss.Close(); err != nil {
		t.Fatalf("SETUP: Close after the promotion: %v", err)
	}
	sealedBytes(t, m, "G-SCH-c after the promotion")

	reopened, oerr := m.open()
	if oerr != nil {
		t.Logf("G-SCH-c PASS: the promotion was taken and the next reopen REFUSED: %v", oerr)
		return
	}
	defer func() { _ = reopened.Close() }()

	got2, rerr2 := citingPath(t, reopened.Store, token(1, 0))
	if rerr2 != nil {
		t.Logf("G-SCH-c PASS (boot seam): the citing path FAILED naming the divergence: %v", rerr2)
		return
	}
	if !containsID(got2, victim) {
		failSubstituted(t, "G-SCH-c (at the BOOT after the promotion)", victim, decoy, got2,
			"THE PROVISIONING ARTEFACT, one boot later. The mission is now sealed under its own key with the "+
				"attacker's declaration inside it, and it is permanent across boots.")
	}
	t.Logf("G-SCH-c PASS: an artefact carrying a substituted declaration did not choose this box's ground "+
		"truth, at the promotion or at the boot after it: %v", idsOf(got2))
}

// TestGSchD_AnHonestMissionWorksTwiceAndStillAcceptsANewCorpus — §2 P4, AND THE ARM THAT GOES RED ON THE
// CHEAPEST GREEN.
//
// "Refuse whenever the schema is not byte-identical to the previous seal's" satisfies every arm above and
// bricks every provisioning run this product has; migrate() is entitled to move between versions. Without
// this arm a red in G-SCH-a could also be the staging file, the promotion, the seal, the scratch, or FTS5's
// own behaviour across a byte-for-byte copy of a database. docs/00 §3: "an unattended appliance that can
// destroy its own data on a misread signal is a worse failure than capture."
func TestGSchD_AnHonestMissionWorksTwiceAndStillAcceptsANewCorpus(t *testing.T) {
	m := newMission(t, "g-sch-d")
	seedAndSeal(t, m)
	assertFindable(t, m, 1, "G-SCH-d after the first seal cycle")

	// A second cycle: open, verify the record still attests, seal again, and find it again. The corpus is
	// not re-promoted — this is the ordinary life of a provisioned box between missions.
	ss := m.mustOpen(t, "G-SCH-d second cycle")
	if err := ss.VerifyRecord(context.Background()); err != nil {
		t.Fatalf("G-SCH-d FAILED: the record of an honest mission does not attest after one seal cycle: %v", err)
	}
	if err := ss.Close(); err != nil {
		t.Fatalf("G-SCH-d: Close on the second cycle: %v", err)
	}
	sealedBytes(t, m, "G-SCH-d after the second seal")
	assertFindable(t, m, 1, "G-SCH-d after the SECOND seal cycle")

	// A LEGITIMATE RE-PROVISIONING. A different corpus, through the product's own route, after a seal cycle.
	ss2 := m.mustOpen(t, "G-SCH-d re-provisioning")
	promote(t, ss2, 2)
	if err := ss2.Close(); err != nil {
		t.Fatalf("G-SCH-d: Close after the re-provisioning: %v", err)
	}
	sealedBytes(t, m, "G-SCH-d after the re-provisioning")
	assertFindable(t, m, 2, "G-SCH-d after a LEGITIMATE re-provisioning")

	t.Logf("G-SCH-d PASS: an honest mission was findable through the citing path across two seal cycles and "+
		"after a second ingestion promoted through the product's own route.")
}
