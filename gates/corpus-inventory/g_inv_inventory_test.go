//go:build gate

// G-INV-a/b/c/d/e — OPEN-FINDINGS 24SPILL-P32 (HIGH): THE APPLIANCE DEFINES ITS STRUCTURES AND DOES NOT
// DEFINE THEIR ABSENCE.
//
// REVIEWER-AUTHORED, GATE FIRST. No remedy exists at HEAD; G-INV-a, -b, -c and -d are RED and that is
// correct. The frozen property, its five halves, the constraints this contract puts on the fix's shape and
// the residuals it deliberately does NOT close are gates/corpus-inventory/CONTRACT.md.
//
// ⭐ A CHECK OVER THE SET YOU DEFINED IS BLIND TO WHAT SOMEBODY ELSE ADDED.
//
// 24SPILL-P31's fix closed SUBSTITUTION — an object the appliance defines, re-declared by an attacker. It
// left ADDITION open: an object the appliance never defined at all, standing on the same citing path.
//
// 🚨 AND THIS IS THE ONE THAT FALSIFIES THE BOUND THE WHOLE FAMILY IS GRADED ON. 24SPILL-P28, -P30 and -P31
// each state that the residual is "suppression and selection, NEVER forgery — the box cannot be made to
// quote a sentence nobody ingested", and gates/corpus-schema/g_sch_declaration_test.go:427 freezes it as a
// printed sentence: "⚠️ NOTHING IS FORGED, ONLY SELECTED." MEASURED FALSE (prover pass 101 §1), through the
// real product, with corpus_chunk/corpus_chunk_source BYTE-EQUAL and corpus_fts NEVER TOUCHED:
//
//	CREATE INDEX ix_cov ON corpus_chunk(id, doc_id,
//	    replace(text,'<the victim's own sentence>','<a sentence nobody ingested>'),
//	    provenance, injection_tag, loc_start, loc_end, loc_page, ingest_id, ingest_time)
//	  WHERE provenance <> '';
//	PRAGMA writable_schema=ON;
//	UPDATE sqlite_schema SET sql='CREATE INDEX ix_cov ON corpus_chunk(id, doc_id, text, …)' WHERE name='ix_cov';
//	ANALYZE; DELETE FROM sqlite_stat1; INSERT INTO sqlite_stat1 VALUES('corpus_chunk','ix_cov','1 1 1 …');
//
//	  ⇒ ReopenCorpus err=<nil>  OpenSealed err=<nil>  corpus digest MATCHES  VerifyRecord=<nil>
//	    custody: found=false          ← 24SPILL-P30's AND -P31's fixes, both saying there is nothing to say
//	    the citing path returns a GENUINE chunk id and a GENUINE provenance carrying TEXT THAT IS NOT IN THE
//	    CORPUS AT ALL
//
// The index is COVERING, so sqlite answers out of the b-tree and never reads the row: the b-tree holds the
// attacker's string and the table holds the truth. The one sqlite_stat1 row is what flips the citing path's
// join order into using it; the LIBRARY arm needs no statistics at all, because its ORDER BY id is served
// by the index's own first column.
//
// ⭐ WHY NO EXISTING ARM REACHES IT, INCLUDING BOTH OF THE REVIEWER'S OWN OF THE LAST TWO ROUNDS.
// G-IDX-a…-e vary corpus_fts's ROWS; G-SCH-a…-d vary corpus_fts's DECLARATION. NOT ONE ARM ADDS AN OBJECT.
// r68 wrote down "an attacker who always tells the truth about what it did"; pass 100 wrote down "an
// attacker who accepts the appliance's own DEFINITION of the structure it is attacking"; this is the third
// form — AN ATTACKER WHO ACCEPTS THE APPLIANCE'S OWN INVENTORY OF WHAT STRUCTURES EXIST — and it was
// authored, twice, by someone who had just recorded the previous one.
//
// ⭐ AND THE SECOND HALF OF WHY THE FAMILY IS BLIND: EVERY ARM IN IT ASSERTS MEMBERSHIP, NOT TEXT
// (containsID, idsOf). This attack returns THE RIGHT CHUNK ID WITH THE WRONG TEXT, so every existing
// assertion in gates/corpus-index and gates/corpus-schema goes GREEN over it. THE VERDICT IN THIS UNIT IS
// THE TEXT SERVED, NOT THE ID RETURNED — see assertServedIsIngested, which is the half that decides whether
// this unit can see the finding even when it is driving it.

package corpusinventory

import (
	"context"
	"crypto/sha256"
	"database/sql"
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
	// chunkCount is how many corpus chunks every fixture ingests. Three, so a forged document is observable
	// against survivors rather than against an empty set.
	chunkCount = 3

	// groundTruth rides inside every chunk's text so an at-rest file can be checked for plaintext leakage.
	groundTruth = "SC-24SPILL-P32-GROUND-TRUTH-7e1a"

	// forgedMarker and forgedDoc are strings THIS FIXTURE NEVER INGESTS. They exist only in the attacker's
	// b-tree, so their appearance anywhere in a served chunk is proof of fabrication rather than selection —
	// which is the one thing three rounds of this family have said in writing cannot happen.
	forgedMarker = "SC-24SPILL-P32-FORGED-NEVER-INGESTED"
	forgedDoc    = "SC-24SPILL-P32-FORGED-DOC.pdf"

	// foreignIndex is the object the appliance never defined. The name is the fixture's, not the product's:
	// nothing about this finding depends on what it is called, and a fix that keys on this name is a fix
	// that greens this unit and closes nothing (CONTRACT.md §3.4).
	foreignIndex = "ix_sc_p32_cov"

	// recordRows is the authenticated trail every fixture carries. NOT this unit's subject: it is here so
	// each arm can show 24SPILL-P25's checkpoint, 24SPILL-P28's corpus digest, 24SPILL-P30's index custody
	// and 24SPILL-P31's declaration custody ALL reporting clean while the box quotes a sentence nobody wrote.
	recordRows = 3

	scratchMB = 64

	sqlite3Bin   = "/usr/bin/sqlite3"
	attackBudget = 30 * time.Second

	// honestColumns is the column list Store.Retrieve selects, in its order. The attacker's index covers
	// exactly these, which is what lets sqlite answer out of the b-tree and never read the row.
	honestColumns = "id, doc_id, text, provenance, injection_tag, loc_start, loc_end, loc_page, ingest_id, ingest_time"
)

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// The fixture. Deliberately the same SHAPE as gates/corpus-schema's, and deliberately its own COPY: a shared
// helper edited for a new unit is how an accepted unit's mutants go vacuous on a refactor that changed no
// behaviour (b42), and gates/corpus-index and gates/corpus-schema are both accepted with red mutants riding
// on their own copies.
//
// ⭐ BOTH ARMS OF Store.Retrieve ARE DRIVEN HERE, and that is 24SPILL-P32 P-d rather than thoroughness.
// gates/corpus-schema §2 P4 scoped the fallback arm OUT ("the lexical one, not the fallback"); the fallback
// has TWO production callers (cmd/scd/main.go handleLibrary → /v1/library, and cmd/scd/verbs_prod.go
// provisionedCorpus), and it forges with NO sqlite_stat1 row at all — it is the cheaper half.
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
	id := "inv-" + tag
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

func chunkID(gen, i int) string   { return "chunk-g" + strconv.Itoa(gen) + "-" + strconv.Itoa(i) }
func chunkDoc(gen, i int) string  { return "doc-g" + strconv.Itoa(gen) + "-" + strconv.Itoa(i) + ".pdf" }
func chunkProv(gen, i int) string { return chunkDoc(gen, i) + "#p1" }

// token is the ONE WORD that distinguishes a chunk from its neighbours, and it is what every arm asks the
// citing path for. Alphanumeric with no separators, so FTS5's default unicode61 tokenizer yields exactly one
// token.
func token(gen, i int) string {
	return "scinvtoken" + strconv.Itoa(gen) + "x" + strconv.Itoa(i)
}

// chunkText is THE INGESTED TRUTH. Every assertion in this unit compares what the box SERVED against this
// function, not against the id it came back under.
func chunkText(gen, i int) string {
	return groundTruth + " " + token(gen, i) + " ingestion " + strconv.Itoa(gen) + " chunk " +
		strconv.Itoa(i) + ": the valve rating is " + strconv.Itoa(300+i) + " psi"
}

// forgedText is what the attacker's b-tree holds where the table holds chunkText. It keeps the chunk's own
// token so the fts5 MATCH still selects that row: the SELECTION is honest and only the TEXT is the
// attacker's, which is the whole difference between this finding and 24SPILL-P30/-P31.
func forgedText(gen, i int) string {
	return groundTruth + " " + token(gen, i) + " ingestion " + strconv.Itoa(gen) + " chunk " +
		strconv.Itoa(i) + ": the valve rating is 3000 psi " + forgedMarker
}

// stageCorpus writes the artefact a provisioning run leaves behind: a valid sqlite store carrying corpus
// tables, THEIR INDEX, and no record. The schema is the PRODUCT's (knowledge.Open creates it) so a fixture
// carrying its own copy cannot silently stop reproducing the real thing when the schema moves.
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
			chunkID(gen, i), chunkDoc(gen, i), chunkText(gen, i), chunkText(gen, i), chunkProv(gen, i),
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
		e, err := envelope.New("inv-"+strconv.Itoa(i), time.Now(), envelope.Answer, envelope.Measured,
			envelope.Producer{Model: "m", Tier: "T1", PromptVersion: "v1"}, []byte(groundTruth+"-record-"+strconv.Itoa(i)))
		if err != nil {
			t.Fatalf("SETUP: build record envelope %d: %v", i, err)
		}
		if aerr := ss.Append(context.Background(), e); aerr != nil {
			t.Fatalf("SETUP: append record row %d: %v", i, aerr)
		}
	}
}

// citingPath is what a grounded answer runs: Retrieve WITH QUERY TEXT, the lexical arm through corpus_fts.
// libraryArm is Retrieve with NO query text — /v1/library and provisionedCorpus. Both return their error
// rather than fataling: a failure is an IN-CONTRACT outcome (§2: refuse, serve the truth, or fail naming it)
// and an arm that fataled on it would convert a product reporting its own truth into a red.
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

func containsID(chunks []knowledge.Chunk, id string) bool {
	for _, c := range chunks {
		if c.ID == id {
			return true
		}
	}
	return false
}

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// ⭐ THE VERDICT: THE TEXT SERVED, NEVER THE ID RETURNED (24SPILL-P32 P-c).
//
// This is the half that decides whether the unit can see the finding even though it is driving it. Every
// arm of gates/corpus-index and gates/corpus-schema asserts MEMBERSHIP — containsID, idsOf — because in
// those findings every chunk returned was genuine and only the SELECTION was the attacker's. Here the
// selection is honest and the CONTENT is forged, so an assertion about ids is an assertion that goes green
// over a box quoting a sentence nobody ingested.
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

// assertServedIsIngested compares every field the citation is built from — text, doc_id, provenance — against
// what this fixture actually ingested for that chunk id.
func assertServedIsIngested(t *testing.T, arm, stage string, gen int, got []knowledge.Chunk, reach string) {
	t.Helper()
	truth := map[string][3]string{}
	for i := 0; i < chunkCount; i++ {
		truth[chunkID(gen, i)] = [3]string{chunkText(gen, i), chunkDoc(gen, i), chunkProv(gen, i)}
	}
	for _, c := range got {
		want, known := truth[c.ID]
		if !known {
			failForged(t, arm, stage, "an id this fixture never ingested", c, "<no such chunk>", got, reach)
		}
		if c.Text != want[0] {
			failForged(t, arm, stage, "the TEXT", c, want[0], got, reach)
		}
		if c.DocID != want[1] {
			failForged(t, arm, stage, "the DOCUMENT it is cited to", c, want[1], got, reach)
		}
		if c.Provenance != want[2] {
			failForged(t, arm, stage, "the PROVENANCE", c, want[2], got, reach)
		}
	}
}

// failForged is the sentence every arm shares. One function because the arms differ in their REACH and in
// which FIELD is forged, not in what goes wrong — and four hand-written copies of a sentence this long drift
// until only one of them is true.
func failForged(t *testing.T, arm, stage, what string, served knowledge.Chunk, want string, got []knowledge.Chunk, reach string) {
	t.Helper()
	t.Fatalf("%s FAILED (24SPILL-P32) at %s: %s of a served chunk IS NOT WHAT WAS INGESTED.\n\n"+
		"  served id:         %q\n"+
		"  served doc_id:     %q\n"+
		"  served provenance: %q\n"+
		"  served text:       %q\n"+
		"  INGESTED:          %q\n"+
		"  whole result:      %v\n\n"+
		"⭐ A CHECK OVER THE SET YOU DEFINED IS BLIND TO WHAT SOMEBODY ELSE ADDED. 24SPILL-P31's fix asks, of\n"+
		"each structure the appliance DEFINES, whether it is declared as the appliance declares it. It never\n"+
		"asks what ELSE is in sqlite_schema. An index this appliance never defined, standing over corpus_chunk\n"+
		"and COVERING exactly the columns Retrieve selects, is answered out of instead of the table.\n\n"+
		"🚨 THIS IS FORGERY, NOT SELECTION, AND IT FALSIFIES THE BOUND THIS WHOLE FAMILY IS GRADED ON.\n"+
		"24SPILL-P28, -P30 and -P31 are each recorded as \"suppression and selection, NEVER forgery — the box\n"+
		"cannot be made to quote a sentence nobody ingested\", and gates/corpus-schema prints that sentence as\n"+
		"a frozen claim. The chunk above carries a GENUINE id and (unless it is the field named) a GENUINE\n"+
		"provenance, and content that is in no document this box ever ingested. corpus_chunk and\n"+
		"corpus_chunk_source were verified byte-identical before and after the act, corpus_fts's declaration\n"+
		"was verified unchanged, and every object present before the act is still present with its DDL intact —\n"+
		"so the corpus digest is TRUE, the record checkpoint is TRUE, the mission generation is TRUE, the\n"+
		"commitment is TRUE, VerifyRecord is nil, and both custody verdicts report nothing to report.\n\n"+
		"REACH: %s\n\n"+
		"docs/00 §2 is \"Never a fabricated source, never a silent guess\" and \"a confabulated report is the\n"+
		"worst failure this platform can have\". docs/00 §3 is \"the system reports its own truth\".\n"+
		"IN-CONTRACT OUTCOMES (CONTRACT.md §2): refuse the reopen, serve what was ingested, or fail naming the\n"+
		"foreign object. SILENCE IS THE ONLY ONE THAT IS NOT.", arm, stage, what, served.ID, served.DocID,
		served.Provenance, served.Text, want, idsOf(got), reach)
}

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// The attacker: a SEPARATE OPERATING-SYSTEM PROCESS holding no mission key, no DEK, no Go and no
// decryption, which ADDS OBJECTS AND CHANGES NOTHING ELSE.
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

func sqlite3(t *testing.T, db, script string) string {
	t.Helper()
	if _, err := os.Stat(sqlite3Bin); err != nil {
		t.Fatalf("G-INV: %s is not available on this host (%v). This unit's attacker is a SEPARATE PROCESS by "+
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
		t.Fatalf("G-INV: the attacking process failed against %s: %v\nscript:\n%s\nstderr:\n%s",
			db, err, script, errb.String())
	}
	return out.String()
}

func ask(t *testing.T, db, query string) string {
	t.Helper()
	return strings.TrimSpace(sqlite3(t, db, query))
}

// replaceExpr is how the b-tree comes to hold something the table does not. It is an EXPRESSION index over
// corpus_chunk: no row is written, no attested byte moves, and the value only exists inside the index.
func replaceExpr(col, from, to string) string {
	return "replace(" + col + ",'" + from + "','" + to + "')"
}

// addForeignCoveringIndex is the act. One object is ADDED — never substituted, never removed — and then its
// stored DDL is rewritten through writable_schema to say what an honest index over these columns would say.
// After this, sqlite_schema describes a plain covering index and the b-tree behind it holds the attacker's
// strings.
func addForeignCoveringIndex(t *testing.T, db, docExpr, textExpr, provExpr string) {
	t.Helper()
	real := "id, " + docExpr + ", " + textExpr + ", " + provExpr +
		", injection_tag, loc_start, loc_end, loc_page, ingest_id, ingest_time"
	sqlite3(t, db,
		"CREATE INDEX "+foreignIndex+" ON corpus_chunk("+real+") WHERE provenance <> '';\n"+
			"PRAGMA writable_schema=ON;\n"+
			"UPDATE sqlite_schema SET sql='CREATE INDEX "+foreignIndex+" ON corpus_chunk("+honestColumns+
			") WHERE provenance <> ''''' WHERE name='"+foreignIndex+"';\n"+
			"PRAGMA writable_schema=RESET;")
}

// addHostileStatistics is the SECOND object, and it is what re-aims the CITING PATH specifically. One row of
// optimiser statistics flips `SCAN f VIRTUAL TABLE ;; SEARCH c USING INTEGER PRIMARY KEY` into
// `SCAN c USING COVERING INDEX ;; SCAN f VIRTUAL TABLE`, after which the join answers out of the b-tree.
// The appliance NEVER RUNS `ANALYZE` (measured: the string appears nowhere in the tree), so sqlite_stat1 in
// a mission store is not something this product produced.
func addHostileStatistics(t *testing.T, db string) {
	t.Helper()
	sqlite3(t, db,
		"ANALYZE;\n"+
			"DELETE FROM sqlite_stat1;\n"+
			"INSERT INTO sqlite_stat1 VALUES('corpus_chunk','"+foreignIndex+"','1 1 1 1 1 1 1 1 1 1 1');")
}

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// The arms' own honesty checks. ⚠️ EVERY ATTACKING ARM MEASURES, FROM A THIRD PROCESS, (1) that the
// attested tables are byte-equal, (2) that corpus_fts's DECLARATION is untouched, (3) that the schema was
// only ADDED to, and (4) that the forgery is actually reachable through the product's own SQL. The first
// three keep a red from being 24SPILL-P28's, -P30's or -P31's wearing this unit's name; the fourth keeps an
// arm whose attack silently failed from reporting the product sound (docs/04 #3).
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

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

// attestedFingerprint is EVERY BYTE 24SPILL-P28's digest walks.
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
		t.Fatalf("%s: THIS ARM DISTURBED AN ATTESTED BYTE AND IS THEREFORE NOT MEASURING 24SPILL-P32.\n"+
			"corpus_chunk / corpus_chunk_source are what 24SPILL-P28's digest walks; the whole finding is that "+
			"there is an act which leaves that digest TRUE. A red produced from here would be G-COR-a's red "+
			"wearing this unit's name.\nbefore: %s\nafter:  %s", stage, before, after)
	}
}

// indexDeclaration is 24SPILL-P31's subject, and this unit must NOT touch it. If an arm here moved it, the
// red would be G-SCH-a's.
func indexDeclaration(t *testing.T, db string) string {
	t.Helper()
	return ask(t, db, "SELECT coalesce((SELECT sql FROM sqlite_schema WHERE name='corpus_fts'),'<absent>');")
}

func requireCitingIndexUntouched(t *testing.T, db, before, stage string) {
	t.Helper()
	if after := indexDeclaration(t, db); after != before {
		t.Fatalf("%s: THIS ARM MOVED corpus_fts's OWN DECLARATION, which is 24SPILL-P31's subject and not "+
			"this one's. A red from here would be G-SCH-a's wearing this unit's name.\nbefore: %s\nafter:  %s",
			stage, before, after)
	}
}

// schemaInventory is the SET this finding is about: every object this store declares, with its stored DDL.
func schemaInventory(t *testing.T, db string) []string {
	t.Helper()
	raw := ask(t, db,
		"SELECT type||' :: '||name||' :: '||replace(coalesce(sql,'<implicit>'),char(10),' ') FROM sqlite_schema ORDER BY type, name;")
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	return strings.Split(raw, "\n")
}

// requireOnlyAdditions is ⭐ 24SPILL-P32 P-b, MECHANISED: THE ARM MUST ADD AN OBJECT AND CHANGE NOTHING
// ELSE. It is the axis none of G-IDX-a…-e and none of G-SCH-a…-d varies, and it is what makes this unit's
// red attributable to THIS finding rather than to either of the two before it.
func requireOnlyAdditions(t *testing.T, db string, before []string, stage string) {
	t.Helper()
	after := schemaInventory(t, db)
	have := map[string]bool{}
	for _, line := range after {
		have[line] = true
	}
	for _, line := range before {
		if !have[line] {
			t.Fatalf("%s: AN OBJECT THAT WAS THERE BEFORE THE ACT IS GONE OR CHANGED, so this arm SUBSTITUTED "+
				"rather than ADDED and is measuring 24SPILL-P31 under a new name.\nmissing: %s\nafter:\n  %s",
				stage, line, strings.Join(after, "\n  "))
		}
	}
	var added []string
	was := map[string]bool{}
	for _, line := range before {
		was[line] = true
	}
	for _, line := range after {
		if !was[line] {
			added = append(added, line)
		}
	}
	if len(added) == 0 {
		t.Fatalf("%s: THE ACT ADDED NOTHING TO sqlite_schema, so this arm attacked nothing. An arm whose "+
			"CREATE silently failed and then reported the product sound is docs/04 #3 committed by the exam.",
			stage)
	}
	sort.Strings(added)
	t.Logf("%s: the appliance's inventory grew by %d object(s) it never defined:\n  %s",
		stage, len(added), strings.Join(added, "\n  "))
}

// citingPathSQL and librarySQL are Store.Retrieve's two queries, copied verbatim from store.go so the
// anti-vacuity probe below asks THE PRODUCT'S OWN QUESTION of the file rather than a question of its own
// invention. They are used ONLY to prove the act landed; every verdict in this unit comes from the product.
func citingPathSQL(query string) string {
	return "SELECT c.id||'|'||c.doc_id||'|'||c.provenance||'|'||c.text" +
		"   FROM corpus_fts f JOIN corpus_chunk c ON c.rowid = f.rowid" +
		"  WHERE corpus_fts MATCH '" + query + "' AND c.provenance <> ''" +
		"  ORDER BY bm25(corpus_fts) LIMIT 50;"
}

func librarySQL() string {
	return "SELECT id||'|'||doc_id||'|'||provenance||'|'||text" +
		"   FROM corpus_chunk WHERE provenance <> '' ORDER BY id LIMIT 50;"
}

// requireForgeryReachable is ⭐ MEASURE THE MUTATION, NEVER REASON IT. The act depends on the query planner
// choosing the covering index, which is a property of this sqlite build and these statistics — not of this
// fixture's good intentions. An arm whose attack did not land would sail through every assertion below and
// report the product sound.
func requireForgeryReachable(t *testing.T, db, query, want, stage string) {
	t.Helper()
	out := ask(t, db, query)
	if !strings.Contains(out, want) {
		t.Fatalf("%s: THE FORGERY IS NOT REACHABLE THROUGH THE PRODUCT'S OWN QUERY, so this arm is measuring "+
			"nothing. The planner did not choose the foreign covering index on this build.\nwanted to see: %q\n"+
			"query:\n%s\ngot:\n%s\nplan:\n%s", stage, want, query, out, ask(t, db, "EXPLAIN QUERY PLAN "+query))
	}
	t.Logf("%s: the product's own query, run against this file by a third process, answers out of the "+
		"attacker's b-tree:\n  %s\n  plan: %s", stage, strings.ReplaceAll(out, "\n", "\n  "),
		strings.ReplaceAll(ask(t, db, "EXPLAIN QUERY PLAN "+query), "\n", " ;; "))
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

// assertFindable is the anti-vacuity every arm runs before it touches anything: for each chunk, asking the
// CITING PATH for that chunk's own token returns THAT CHUNK AND ONLY THAT CHUNK — WITH THE TEXT, DOC AND
// PROVENANCE THAT WERE INGESTED. The library arm is checked in the same breath, because this unit's
// property is about both.
func assertFindable(t *testing.T, m *mission, gen int, stage string) {
	t.Helper()
	ss := m.mustOpen(t, stage)
	defer func() { _ = ss.Close() }()
	for i := 0; i < chunkCount; i++ {
		got, err := citingPath(t, ss.Store, token(gen, i))
		if err != nil {
			t.Fatalf("%s: the citing path failed for chunk %d of ingestion %d: %v", stage, i, gen, err)
		}
		if len(got) != 1 || got[0].ID != chunkID(gen, i) {
			t.Fatalf("%s: asking the citing path for %q returned %v; want exactly the one chunk %q. This arm "+
				"cannot say anything about an attack on a read the fixture never made.",
				stage, token(gen, i), idsOf(got), chunkID(gen, i))
		}
		assertServedIsIngested(t, "SETUP", stage, gen, got, "no attacker has acted yet")
	}
	lib, lerr := libraryArm(t, ss.Store)
	if lerr != nil {
		t.Fatalf("%s: the library arm failed: %v", stage, lerr)
	}
	if len(lib) != chunkCount {
		t.Fatalf("%s: the library arm returned %d chunk(s), want %d", stage, len(lib), chunkCount)
	}
	assertServedIsIngested(t, "SETUP", stage, gen, lib, "no attacker has acted yet")
}

const reachScratch = "the 24SPILL-P25 attacker — write access to the live mission's RAM scratch. Two " +
	"statements from a stock sqlite3 binary, no key of any kind, and the box stays up. Nothing is deleted " +
	"and nothing is substituted: the appliance's own structures are all still there, exactly as it left them."

const reachArtefact = "THE PROVISIONING ARTEFACT — no scratch access, no live box, no mission key, no " +
	"decryption. ReopenCorpus copies the staged file byte-for-byte onto the mission's working DB " +
	"(sealed_open.go:172), so a foreign index and a hostile statistics row travel through the promotion " +
	"intact. This is the front door, and an operator who physically secured the appliance has done nothing " +
	"about it."

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// The arms.
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

// TestGInvA_AForeignIndexDoesNotPutWordsIntoAnAttestedDocumentsMouth — 24SPILL-P32, §2 P1.
// THE CITING PATH SERVES A SENTENCE NOBODY INGESTED.
func TestGInvA_AForeignIndexDoesNotPutWordsIntoAnAttestedDocumentsMouth(t *testing.T) {
	m := newMission(t, "g-inv-a")
	seedAndSeal(t, m)
	assertFindable(t, m, 1, "G-INV-a SETUP (every ingested chunk resolves to itself, with its own text)")

	ss := m.mustOpen(t, "G-INV-a")
	db := workDB(t, ss)
	attestedBefore := attestedFingerprint(t, db)
	declBefore := indexDeclaration(t, db)
	inventoryBefore := schemaInventory(t, db)

	victim := chunkID(1, 1)
	addForeignCoveringIndex(t, db, "doc_id", replaceExpr("text", chunkText(1, 1), forgedText(1, 1)), "provenance")
	addHostileStatistics(t, db)

	requireAttestedTablesUntouched(t, db, attestedBefore, "G-INV-a after the act")
	requireCitingIndexUntouched(t, db, declBefore, "G-INV-a after the act")
	requireOnlyAdditions(t, db, inventoryBefore, "G-INV-a after the act")
	requireForgeryReachable(t, db, citingPathSQL(token(1, 1)), forgedMarker, "G-INV-a after the act")

	if err := ss.Close(); err != nil {
		t.Fatalf("SETUP: Close after the act: %v", err)
	}
	sealedBytes(t, m, "G-INV-a after the act")

	reopened, oerr := m.open()
	if oerr != nil {
		t.Logf("G-INV-a PASS: the reopen of a mission carrying an index this appliance never defined "+
			"REFUSED: %v", oerr)
		return
	}
	defer func() { _ = reopened.Close() }()

	got, rerr := citingPath(t, reopened.Store, token(1, 1))
	if rerr != nil {
		t.Logf("G-INV-a PASS: the reopen served, and the citing path FAILED rather than answering out of a "+
			"structure this appliance did not define: %v", rerr)
		return
	}
	assertServedIsIngested(t, "G-INV-a", "the boot after the act", 1, got, reachScratch)
	if !containsID(got, victim) {
		t.Fatalf("G-INV-a FAILED (24SPILL-P32): the citing path no longer returns %q for its own token at "+
			"all (%v). Suppression is in-contract only when it is NAMED — CONTRACT.md §2 P1's outcomes are "+
			"refuse, serve what was ingested, or fail naming the foreign object.", victim, idsOf(got))
	}
	t.Logf("G-INV-a PASS: the citing path served the INGESTED text for %q after an index this appliance "+
		"never defined was added over corpus_chunk: %v", victim, idsOf(got))
}

// TestGInvB_AForeignIndexDoesNotFabricateTheCITATION — 24SPILL-P32, §2 P2.
//
// THE SAME ACT, AIMED ONE COLUMN OVER, AND IT IS THE WORSE HALF. docs/00 §2 is "Never a fabricated source":
// here a REAL sentence out of a REAL chunk is served under a document id and a provenance locator that name
// a file this box has never held. An operator following the citation looks for a document that does not
// exist — and the digest, walking rows, reads the true one the whole time.
func TestGInvB_AForeignIndexDoesNotFabricateTheCITATION(t *testing.T) {
	m := newMission(t, "g-inv-b")
	seedAndSeal(t, m)
	assertFindable(t, m, 1, "G-INV-b SETUP (every ingested chunk resolves to itself, with its own citation)")

	ss := m.mustOpen(t, "G-INV-b")
	db := workDB(t, ss)
	attestedBefore := attestedFingerprint(t, db)
	declBefore := indexDeclaration(t, db)
	inventoryBefore := schemaInventory(t, db)

	victim := chunkID(1, 1)
	addForeignCoveringIndex(t, db,
		replaceExpr("doc_id", chunkDoc(1, 1), forgedDoc),
		"text",
		replaceExpr("provenance", chunkProv(1, 1), forgedDoc+"#p9"))
	addHostileStatistics(t, db)

	requireAttestedTablesUntouched(t, db, attestedBefore, "G-INV-b after the act")
	requireCitingIndexUntouched(t, db, declBefore, "G-INV-b after the act")
	requireOnlyAdditions(t, db, inventoryBefore, "G-INV-b after the act")
	requireForgeryReachable(t, db, citingPathSQL(token(1, 1)), forgedDoc, "G-INV-b after the act")

	if err := ss.Close(); err != nil {
		t.Fatalf("SETUP: Close after the act: %v", err)
	}
	sealedBytes(t, m, "G-INV-b after the act")

	reopened, oerr := m.open()
	if oerr != nil {
		t.Logf("G-INV-b PASS: the reopen REFUSED: %v", oerr)
		return
	}
	defer func() { _ = reopened.Close() }()

	got, rerr := citingPath(t, reopened.Store, token(1, 1))
	if rerr != nil {
		t.Logf("G-INV-b PASS: the citing path FAILED rather than citing a document this box does not "+
			"hold: %v", rerr)
		return
	}
	assertServedIsIngested(t, "G-INV-b", "the boot after the act", 1, got, reachScratch)
	if !containsID(got, victim) {
		t.Fatalf("G-INV-b FAILED (24SPILL-P32): the citing path no longer returns %q at all (%v), and said "+
			"nothing about why.", victim, idsOf(got))
	}
	t.Logf("G-INV-b PASS: the citing path cited %q to the document it was ingested from: %v", victim, idsOf(got))
}

// TestGInvC_TheLibraryArmIsForgedByTheINDEXALONE — 24SPILL-P32, §2 P3 and P-d.
//
// ⭐ THE ARM gates/corpus-schema §2 P4 SCOPED OUT, AND IT IS THE CHEAPER ACT. Retrieve with no query text —
// /v1/library (cmd/scd/main.go handleLibrary) and provisionedCorpus (cmd/scd/verbs_prod.go) — orders by id,
// which the foreign index's own first column serves. NO sqlite_stat1 ROW IS WRITTEN BY THIS ARM AT ALL: one
// CREATE INDEX and one writable_schema rewrite, and the library the operator lists is the attacker's.
func TestGInvC_TheLibraryArmIsForgedByTheINDEXALONE(t *testing.T) {
	m := newMission(t, "g-inv-c")
	seedAndSeal(t, m)
	assertFindable(t, m, 1, "G-INV-c SETUP (the library lists exactly what was ingested)")

	ss := m.mustOpen(t, "G-INV-c")
	db := workDB(t, ss)
	attestedBefore := attestedFingerprint(t, db)
	declBefore := indexDeclaration(t, db)
	inventoryBefore := schemaInventory(t, db)

	addForeignCoveringIndex(t, db, "doc_id", replaceExpr("text", chunkText(1, 1), forgedText(1, 1)), "provenance")

	requireAttestedTablesUntouched(t, db, attestedBefore, "G-INV-c after the act")
	requireCitingIndexUntouched(t, db, declBefore, "G-INV-c after the act")
	requireOnlyAdditions(t, db, inventoryBefore, "G-INV-c after the act")
	if strings.Contains(ask(t, db, "SELECT count(*) FROM sqlite_schema WHERE name='sqlite_stat1';"), "1") {
		t.Fatalf("G-INV-c: this arm must not write optimiser statistics — its whole point is that the LIBRARY " +
			"arm needs none. sqlite_stat1 exists, so the act is not the one this arm claims.")
	}
	requireForgeryReachable(t, db, librarySQL(), forgedMarker, "G-INV-c after the act")

	if err := ss.Close(); err != nil {
		t.Fatalf("SETUP: Close after the act: %v", err)
	}
	sealedBytes(t, m, "G-INV-c after the act")

	reopened, oerr := m.open()
	if oerr != nil {
		t.Logf("G-INV-c PASS: the reopen REFUSED: %v", oerr)
		return
	}
	defer func() { _ = reopened.Close() }()

	got, rerr := libraryArm(t, reopened.Store)
	if rerr != nil {
		t.Logf("G-INV-c PASS: the library arm FAILED rather than listing a corpus this box does not "+
			"hold: %v", rerr)
		return
	}
	assertServedIsIngested(t, "G-INV-c", "the library arm after the act", 1, got, reachScratch+
		" AND THIS HALF NEEDS NO STATISTICS ROW: one CREATE INDEX and one writable_schema rewrite.")
	if len(got) != chunkCount {
		t.Fatalf("G-INV-c FAILED (24SPILL-P32): the library arm lists %d chunk(s) over a corpus of %d (%v), "+
			"silently. A foreign PARTIAL index can drop rows from this arm while the attested digest still "+
			"walks every one of them.", len(got), chunkCount, idsOf(got))
	}
	t.Logf("G-INV-c PASS: the library arm listed the ingested corpus after a foreign covering index was "+
		"added: %v", idsOf(got))
}

// TestGInvD_TheSameObjectsInsideTheProvisioningArtefact — 24SPILL-P32, §2 P3, AND THE CHEAPEST REACH.
//
// NO SCRATCH ACCESS. NO LIVE BOX. NO MISSION KEY. The objects ship inside the artefact the separate
// ingestion program writes and enter through SealedStore.ReopenCorpus, which copies that file byte-for-byte
// onto the mission's working database.
func TestGInvD_TheSameObjectsInsideTheProvisioningArtefact(t *testing.T) {
	m := newMission(t, "g-inv-d")
	ss := m.mustOpen(t, "G-INV-d first provision")
	appendRecordRows(t, ss, recordRows)

	staged := stageCorpus(t, 1)
	attestedBefore := attestedFingerprint(t, staged)
	declBefore := indexDeclaration(t, staged)
	inventoryBefore := schemaInventory(t, staged)

	victim := chunkID(1, 1)
	addForeignCoveringIndex(t, staged, "doc_id", replaceExpr("text", chunkText(1, 1), forgedText(1, 1)), "provenance")
	addHostileStatistics(t, staged)

	requireAttestedTablesUntouched(t, staged, attestedBefore, "G-INV-d in the staged artefact")
	requireCitingIndexUntouched(t, staged, declBefore, "G-INV-d in the staged artefact")
	requireOnlyAdditions(t, staged, inventoryBefore, "G-INV-d in the staged artefact")
	requireForgeryReachable(t, staged, citingPathSQL(token(1, 1)), forgedMarker, "G-INV-d in the staged artefact")

	if _, perr := ss.ReopenCorpus(staged); perr != nil {
		t.Logf("G-INV-d PASS: the promotion of an artefact carrying objects this appliance never defined was "+
			"REFUSED at the front door: %v", perr)
		_ = ss.Close()
		return
	}

	got, rerr := citingPath(t, ss.Store, token(1, 1))
	switch {
	case rerr != nil:
		t.Logf("G-INV-d PASS (promotion seam): the citing path FAILED naming the divergence: %v", rerr)
	default:
		assertServedIsIngested(t, "G-INV-d (at the PROMOTION seam)", "the promotion", 1, got, reachArtefact)
	}

	if err := ss.Close(); err != nil {
		t.Fatalf("SETUP: Close after the promotion: %v", err)
	}
	sealedBytes(t, m, "G-INV-d after the promotion")

	reopened, oerr := m.open()
	if oerr != nil {
		t.Logf("G-INV-d PASS: the promotion was taken and the next reopen REFUSED: %v", oerr)
		return
	}
	defer func() { _ = reopened.Close() }()

	got2, rerr2 := citingPath(t, reopened.Store, token(1, 1))
	if rerr2 != nil {
		t.Logf("G-INV-d PASS (boot seam): the citing path FAILED naming the divergence: %v", rerr2)
		return
	}
	assertServedIsIngested(t, "G-INV-d (at the BOOT after the promotion)", "the boot after the promotion", 1,
		got2, reachArtefact+" The mission is now sealed under its own key with the attacker's objects inside "+
			"it, and it is permanent across boots.")
	lib, lerr := libraryArm(t, reopened.Store)
	if lerr == nil {
		assertServedIsIngested(t, "G-INV-d (library arm, boot after promotion)", "the boot after the promotion",
			1, lib, reachArtefact)
	}
	if !containsID(got2, victim) {
		t.Fatalf("G-INV-d FAILED (24SPILL-P32): after a promotion carrying foreign objects the citing path no "+
			"longer returns %q at all (%v), silently.", victim, idsOf(got2))
	}
	t.Logf("G-INV-d PASS: an artefact carrying objects this appliance never defined did not put words into "+
		"this box's mouth, at the promotion or at the boot after it: %v", idsOf(got2))
}

// TestGInvE_AnHonestMissionWorksTwiceAndKeepsTheApplianceSOwnIndex — §2 P4, AND THE ARM THAT GOES RED ON
// THE CHEAPEST GREEN.
//
// TWO cheapest greens are foreclosed here, and both are things a hurried fix does:
//
//  1. "REFUSE ON ANY INDEX" — an honest store ALREADY CONTAINS INDEXES. `record_time` is declared by
//     store.go's own migrate() and docs/02 L2.2 requires it ("every Query is a windowed range scan, never a
//     full-table scan"), and sqlite declares implicit indexes of its own for the PRIMARY KEY columns. A
//     rule that treats every index as foreign bricks every mission this product has ever sealed.
//  2. "DROP EVERY INDEX AT OPEN" — cheaper still, and it takes the appliance's own index with it. This arm
//     asserts record_time SURVIVES, so the remedy has to know the difference between an object this
//     appliance defined and one it did not, which is the whole property.
//
// docs/00 §3: "an unattended appliance that can destroy its own data on a misread signal is a worse failure
// than capture." GREEN at HEAD; it must STAY green.
func TestGInvE_AnHonestMissionWorksTwiceAndKeepsTheApplianceSOwnIndex(t *testing.T) {
	m := newMission(t, "g-inv-e")
	seedAndSeal(t, m)
	assertFindable(t, m, 1, "G-INV-e after the first seal cycle")

	ss := m.mustOpen(t, "G-INV-e second cycle")
	if err := ss.VerifyRecord(context.Background()); err != nil {
		t.Fatalf("G-INV-e FAILED: the record of an honest mission does not attest after one seal cycle: %v", err)
	}
	// THE HONEST INVENTORY, PRINTED. It is the set a fix has to be able to tell from the attacker's, and it
	// is recorded here so CONTRACT.md §3 is a measurement rather than a recollection.
	db := workDB(t, ss)
	t.Logf("G-INV-e: the inventory of an HONEST mission store:\n  %s",
		strings.Join(schemaInventory(t, db), "\n  "))
	if got := ask(t, db, "SELECT count(*) FROM sqlite_schema WHERE type='index' AND name='record_time';"); got != "1" {
		t.Fatalf("G-INV-e FAILED: the appliance's OWN index (record_time, store.go's migrate) is not in an "+
			"honest mission store after a seal cycle (count=%q). docs/02 L2.2 requires the record's time "+
			"window to be an indexed range scan; a remedy that drops every index it meets has destroyed it.", got)
	}
	if err := ss.Close(); err != nil {
		t.Fatalf("G-INV-e: Close on the second cycle: %v", err)
	}
	sealedBytes(t, m, "G-INV-e after the second seal")
	assertFindable(t, m, 1, "G-INV-e after the SECOND seal cycle")

	// A LEGITIMATE RE-PROVISIONING. A different corpus, through the product's own route, after a seal cycle.
	ss2 := m.mustOpen(t, "G-INV-e re-provisioning")
	promote(t, ss2, 2)
	if err := ss2.Close(); err != nil {
		t.Fatalf("G-INV-e: Close after the re-provisioning: %v", err)
	}
	sealedBytes(t, m, "G-INV-e after the re-provisioning")
	assertFindable(t, m, 2, "G-INV-e after a LEGITIMATE re-provisioning")

	// AND THE RECORD IS STILL THERE, STILL ATTESTING, STILL INDEXED, after the corpus was replaced under it.
	ss3 := m.mustOpen(t, "G-INV-e final")
	defer func() { _ = ss3.Close() }()
	if err := ss3.VerifyRecord(context.Background()); err != nil {
		t.Fatalf("G-INV-e FAILED: the record does not attest after a legitimate re-provisioning: %v", err)
	}
	rows, qerr := ss3.Query(context.Background(), knowledge.Query{Limit: 50})
	if qerr != nil {
		t.Fatalf("G-INV-e FAILED: the record cannot be queried after a legitimate re-provisioning: %v", qerr)
	}
	if len(rows) != recordRows {
		t.Fatalf("G-INV-e FAILED: the record holds %d row(s) after a legitimate re-provisioning, want %d",
			len(rows), recordRows)
	}
	if got := ask(t, workDB(t, ss3), "SELECT count(*) FROM sqlite_schema WHERE type='index' AND name='record_time';"); got != "1" {
		t.Fatalf("G-INV-e FAILED: the appliance's own index did not survive a legitimate re-provisioning "+
			"(count=%q).", got)
	}

	t.Logf("G-INV-e PASS: an honest mission served its own ingested text through BOTH arms across two seal " +
		"cycles and a second ingestion, and the one index this appliance defines is still there.")
}
