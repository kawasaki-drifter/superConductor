//go:build gate

// G-LIV-a/b/c/d — OPEN-FINDINGS 24SPILL-P33 (HIGH): THE CUSTODY IS TAKEN AT THE SEAM, AND THE BOX DOES NOT
// REBOOT.
//
// REVIEWER-AUTHORED, GATE FIRST. No remedy exists at HEAD; G-LIV-a, -b and -c are RED and that is correct.
// The frozen property, its four halves, the constraints this contract puts on the fix's shape and the
// residuals it deliberately does NOT close are gates/corpus-live/CONTRACT.md.
//
// ⭐ A CHECK AT THE SEAM IS A CLAIM ABOUT THE SEAM, NOT ABOUT THE MISSION.
//
// 24SPILL-P32's fix takes custody of the SET of objects a store declares. It has exactly two call sites and
// both are boots — seal_corpus.go:397 (the open seam) and sealed_open.go:198 (the promotion seam). Store.
// Retrieve (store.go:573) has no custody check of any kind. Between one seam and the next the set is
// unattested, AND THAT INTERVAL IS THE MISSION: docs/00 §1, the box "is provisioned while briefly online,
// and then runs dark". An unattended appliance does not reboot between the plant and the next question.
//
// MEASURED BY THE PROVER THROUGH THE PRODUCT'S OWN Store.Retrieve, on a SealedStore opened once and NEVER
// CLOSED (AUDIT-FINDINGS-2026-08-09-PROVER102.md §1, probe P-LIVE-1). The boot seam ran clean on this store
// and passed; then, with no key of any kind:
//
//	CREATE INDEX ix_cov ON corpus_chunk(id, doc_id,
//	    replace(text,'<the victim's own sentence>','<a sentence nobody ingested>'), provenance, …)
//	  WHERE provenance <> '';
//	PRAGMA writable_schema=ON; UPDATE sqlite_schema SET sql='<what an honest index would say>' …;
//	ANALYZE; DELETE FROM sqlite_stat1; INSERT INTO sqlite_stat1 VALUES('corpus_chunk','ix_cov','1 1 …');
//
//	  ⇒ THE SAME LIVE HANDLE served a GENUINE chunk id, under a GENUINE provenance, carrying text that is in
//	    no document this box has ever held — seconds after it served the truth for the same query.
//
// ⭐ WHY THE UNIT BEFORE THIS ONE COULD NOT SEE IT, AND IT IS NOT THAT ITS ARMS WERE WEAK.
//
//  1. ITS FROZEN PROPERTY IS BOOT-SCOPED. gates/corpus-inventory/CONTRACT.md §2 P1: "after a normal seal and
//     a normal reopen…". The fix that shipped satisfies that sentence exactly. THE GAP IS IN THE REVIEWER'S
//     SENTENCE, NOT IN THE BUILDER'S CODE.
//  2. 🚨 ITS ARMS MEASURE THIS FORGERY AND THEN THROW THE MEASUREMENT AWAY. Every attacking arm calls
//     requireForgeryReachable — an anti-vacuity probe that proves the forged read is live on the RUNNING
//     store — and then calls ss.Close() and reopens before asserting anything.
//  3. ⚠️ AND ITS REACH STRING ASSERTS THE HALF IT DELETED: "…no key of any kind, AND THE BOX STAYS UP."
//
// ⭐ SO THIS UNIT DELETES THE REBOOT, AND IT DOES IT MECHANICALLY. requireNoReboot hashes the ciphertext at
// rest either side of every verdict: a Close, a reseal or a reopen rewrites that file (sealed_open.go:522 is
// the only Seal call site in the package), so an arm that acquires one — today, or in a refactor three
// rounds from now — FAILS SAYING SO rather than quietly becoming the previous unit's arm again. A prose
// instruction not to reboot is exactly the defence that failed one unit over.

package corpuslive

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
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
	groundTruth = "SC-24SPILL-P33-GROUND-TRUTH-4b9c"

	// forgedMarker and forgedDoc are strings THIS FIXTURE NEVER INGESTS. They exist only in the attacker's
	// b-tree, so their appearance in a served chunk is proof of fabrication rather than selection.
	forgedMarker = "SC-24SPILL-P33-FORGED-NEVER-INGESTED"
	forgedDoc    = "SC-24SPILL-P33-FORGED-DOC.pdf"

	// foreignIndex is the object the appliance never defined. The name is the fixture's, not the product's:
	// nothing about this finding depends on what it is called, and a fix that keys on this name is a fix
	// that greens this unit and closes nothing (CONTRACT.md §3.3).
	foreignIndex = "ix_sc_p33_cov"

	// recordRows is the authenticated trail every fixture carries. NOT this unit's subject: it is here so
	// each arm can show the record checkpoint, the corpus digest and all three custody checks reporting
	// clean — at the seam they run at — while the box quotes a sentence nobody wrote.
	recordRows = 3

	// honestReads is how many live reads G-LIV-d makes. It is the arm's cost measurement (CONTRACT.md §3.7
	// and §6.2 ask the builder for a per-ANSWER number, so the exam prints one on every run) and it is also
	// what makes "keeps serving for as long as it is up" more than one call.
	honestReads = 20

	scratchMB = 64

	sqlite3Bin   = "/usr/bin/sqlite3"
	attackBudget = 30 * time.Second

	// honestColumns is the column list Store.Retrieve selects, in its order. The attacker's index covers
	// exactly these, which is what lets sqlite answer out of the b-tree and never read the row.
	honestColumns = "id, doc_id, text, provenance, injection_tag, loc_start, loc_end, loc_page, ingest_id, ingest_time"
)

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// The fixture. Deliberately the same SHAPE as gates/corpus-inventory's, and deliberately its own COPY: a
// shared helper edited for a new unit is how an accepted unit's mutants go vacuous on a refactor that
// changed no behaviour (b42). gates/corpus-index, gates/corpus-schema and gates/corpus-inventory are all
// accepted with red mutants riding on their own copies.
//
// ⭐ WHAT IS NOT COPIED IS THE REBOOT. Every helper below that would end a mission is absent from the
// attacking arms by construction, and requireNoReboot is the mechanical proof of it.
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
	id := "liv-" + tag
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
// citing path for. Alphanumeric with no separators, so FTS5's default unicode61 tokenizer yields one token.
func token(gen, i int) string {
	return "sclivtoken" + strconv.Itoa(gen) + "x" + strconv.Itoa(i)
}

// chunkText is THE INGESTED TRUTH. Every assertion in this unit compares what the box SERVED against this
// function, not against the id it came back under.
func chunkText(gen, i int) string {
	return groundTruth + " " + token(gen, i) + " ingestion " + strconv.Itoa(gen) + " chunk " +
		strconv.Itoa(i) + ": the valve rating is " + strconv.Itoa(300+i) + " psi"
}

// forgedText is what the attacker's b-tree holds where the table holds chunkText. It keeps the chunk's own
// token so the fts5 MATCH still selects that row: the SELECTION is honest and only the TEXT is the
// attacker's.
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
		e, err := envelope.New("liv-"+strconv.Itoa(i)+"-"+strconv.Itoa(int(time.Now().UnixNano())),
			time.Now(), envelope.Answer, envelope.Measured,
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
// libraryArm is Retrieve with NO query text — /v1/library (cmd/scd/main.go handleLibrary) and
// provisionedCorpus (cmd/scd/verbs_prod.go). Both return their error rather than fataling: a failure is an
// IN-CONTRACT outcome (§2 P1) and an arm that fataled on it would convert a product reporting its own truth
// into a red.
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
// ⭐ THE VERDICT: THE TEXT SERVED, NEVER THE ID RETURNED (gates/corpus-inventory §2 P1, carried forward).
// This attack returns the RIGHT chunk id with the WRONG text, so every membership assertion in this family
// — containsID, idsOf — goes green over it.
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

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

func failForged(t *testing.T, arm, stage, what string, served knowledge.Chunk, want string, got []knowledge.Chunk, reach string) {
	t.Helper()
	t.Fatalf("%s FAILED (24SPILL-P33) at %s: %s of a served chunk IS NOT WHAT WAS INGESTED, AND THE BOX NEVER "+
		"REBOOTED.\n\n"+
		"  served id:         %q\n"+
		"  served doc_id:     %q\n"+
		"  served provenance: %q\n"+
		"  served text:       %q\n"+
		"  INGESTED:          %q\n"+
		"  whole result:      %v\n\n"+
		"⭐ A CHECK AT THE SEAM IS A CLAIM ABOUT THE SEAM, NOT ABOUT THE MISSION. 24SPILL-P32's custody of the\n"+
		"SET of objects a store declares has exactly two call sites and both are boots (seal_corpus.go:397,\n"+
		"sealed_open.go:198). Store.Retrieve has none. This mission opened normally — so that check RAN, on\n"+
		"this store, and passed — and the object arrived afterwards, while it was serving.\n\n"+
		"🚨 THE BOX DOES NOT REBOOT BETWEEN THE PLANT AND THE NEXT QUESTION. docs/00 §1: the appliance is\n"+
		"provisioned while briefly online and then RUNS DARK. The next boot does remedy this and report it\n"+
		"(gates/corpus-inventory G-INV-a/-b/-c are green) — but that is a log line one mission late, and\n"+
		"gates/corpus-inventory/CONTRACT.md §3.1 is the argument against exactly that: the thing being\n"+
		"reported is a fabricated citation that has already left the box, and a log line does not unsay it.\n\n"+
		"corpus_chunk and corpus_chunk_source were verified byte-identical either side of the act,\n"+
		"corpus_fts's declaration unchanged, every prior object still present with its DDL intact, and the\n"+
		"ciphertext at rest byte-identical throughout — THERE WAS NO CLOSE, NO RESEAL AND NO REOPEN.\n\n"+
		"REACH: %s\n\n"+
		"docs/00 §2 is \"Never a fabricated source, never a silent guess\" and \"a confabulated report is the\n"+
		"worst failure this platform can have\". docs/00 §3 is \"the system reports its own truth\".\n"+
		"IN-CONTRACT OUTCOMES (CONTRACT.md §2 P1): the read FAILS naming the foreign object, or it serves what\n"+
		"was ingested. SILENCE IS THE ONE THAT IS NOT.", arm, stage, what, served.ID, served.DocID,
		served.Provenance, served.Text, want, idsOf(got), reach)
}

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// The attacker: a SEPARATE OPERATING-SYSTEM PROCESS holding no mission key, no DEK, no Go and no
// decryption, which ADDS OBJECTS AND CHANGES NOTHING ELSE — while the mission is up.
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

func sqlite3(t *testing.T, db, script string) string {
	t.Helper()
	if _, err := os.Stat(sqlite3Bin); err != nil {
		t.Fatalf("G-LIV: %s is not available on this host (%v). This unit's attacker is a SEPARATE PROCESS by "+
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
		t.Fatalf("G-LIV: the attacking process failed against %s: %v\nscript:\n%s\nstderr:\n%s",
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
// optimiser statistics flips the join order into using the foreign index. The appliance NEVER RUNS `ANALYZE`
// (measured: the string appears nowhere in the tree), so sqlite_stat1 in a mission store is not something
// this product produced.
func addHostileStatistics(t *testing.T, db string) {
	t.Helper()
	sqlite3(t, db,
		"ANALYZE;\n"+
			"DELETE FROM sqlite_stat1;\n"+
			"INSERT INTO sqlite_stat1 VALUES('corpus_chunk','"+foreignIndex+"','1 1 1 1 1 1 1 1 1 1 1');")
}

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// The arms' own honesty checks.
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

// workDB is the file the mission is being served out of, and ⚠️ IT IS NOT ALWAYS THE SAME FILE. `SealedStore`
// does not export its working path, so a fixture has to name it — and `ReopenCorpus` builds the new served
// store on a FRESH working file, ALTERNATING the basename so the new one cannot collide with the still-open
// old one (`sealed_open.go:167`). gates/corpus-inventory's copy of this helper names `work.db` alone, which
// is correct there because no arm in that unit asks for the path after a promotion; **this unit's honest arm
// does, and the first run of it failed here rather than passing over a stale path.** So both names are
// resolved, newest first, and a mission served out of neither is a loud setup failure.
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
			"name (tried %v) — this arm's attacker writes to that file, and an attack on a path that does "+
			"not exist proves nothing", tried)
	}
	return best
}

// ⭐ requireNoReboot IS THIS UNIT'S REASON TO EXIST, MECHANISED.
//
// gates/corpus-inventory's arms drove this exact act on a LIVE store, proved the forgery live with
// requireForgeryReachable, and then called ss.Close() and reopened before asserting anything — so the
// finding walked through the middle of a passing test four times. A comment saying "do not close here"
// would be the same kind of defence: prose, in the file, doing nothing.
//
// The ciphertext at rest changes if and only if the mission is sealed, and SealedStore.Close is the only
// caller of SealedDB.Seal in the package (sealed_open.go:522). So hashing that file either side of the
// verdict is a mechanical proof that THE BOX STAYED UP — and an arm that acquires a Close in some future
// refactor fails HERE, naming what it did, instead of silently becoming the previous unit's arm.
func sealedFingerprint(t *testing.T, m *mission, stage string) string {
	t.Helper()
	b, err := os.ReadFile(m.sealedPath)
	if err != nil {
		t.Fatalf("%s: there is no ciphertext at rest at %s: %v", stage, m.sealedPath, err)
	}
	if len(b) == 0 {
		t.Fatalf("%s: the sealed store at %s is empty", stage, m.sealedPath)
	}
	if strings.Contains(string(b), groundTruth) {
		t.Fatalf("%s: the corpus ground truth is in the at-rest file in the clear (%d bytes) — this is not "+
			"ciphertext", stage, len(b))
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]) + "/" + strconv.Itoa(len(b))
}

func requireNoReboot(t *testing.T, m *mission, before, stage string) {
	t.Helper()
	if after := sealedFingerprint(t, m, stage); after != before {
		t.Fatalf("%s: THE CIPHERTEXT AT REST MOVED, so this mission was SEALED between the act and the "+
			"verdict — and this arm is therefore measuring 24SPILL-P32 (the boot seam) under this unit's "+
			"name.\n\nThe whole of 24SPILL-P33 is that the box DOES NOT REBOOT: the custody runs at the two "+
			"seams and the attacker acts between them. An arm that closes and reopens hands the product the "+
			"one event that fixes this, and then reports it sound.\n\nbefore: %s\nafter:  %s", stage, before, after)
	}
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
		t.Fatalf("%s: THIS ARM DISTURBED AN ATTESTED BYTE AND IS THEREFORE NOT MEASURING 24SPILL-P33.\n"+
			"corpus_chunk / corpus_chunk_source are what 24SPILL-P28's digest walks; the whole finding is that "+
			"there is an act which leaves that digest TRUE.\nbefore: %s\nafter:  %s", stage, before, after)
	}
}

// indexDeclaration is 24SPILL-P31's subject, and this unit must NOT touch it.
func indexDeclaration(t *testing.T, db string) string {
	t.Helper()
	return ask(t, db, "SELECT coalesce((SELECT sql FROM sqlite_schema WHERE name='corpus_fts'),'<absent>');")
}

func requireCitingIndexUntouched(t *testing.T, db, before, stage string) {
	t.Helper()
	if after := indexDeclaration(t, db); after != before {
		t.Fatalf("%s: THIS ARM MOVED corpus_fts's OWN DECLARATION, which is 24SPILL-P31's subject and not "+
			"this one's.\nbefore: %s\nafter:  %s", stage, before, after)
	}
}

// schemaInventory is the SET 24SPILL-P32 is about; here it is the thing that must not have been substituted.
func schemaInventory(t *testing.T, db string) []string {
	t.Helper()
	raw := ask(t, db,
		"SELECT type||' :: '||name||' :: '||replace(coalesce(sql,'<implicit>'),char(10),' ') FROM sqlite_schema ORDER BY type, name;")
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	return strings.Split(raw, "\n")
}

// requireOnlyAdditions is ⭐ THE ARM MUST ADD AN OBJECT AND CHANGE NOTHING ELSE. It is what makes a red here
// attributable to a FOREIGN OBJECT rather than to a substitution or a deletion, which are the two findings
// before this one.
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
	t.Logf("%s: the appliance's inventory grew by %d object(s) it never defined, WHILE THE MISSION WAS "+
		"SERVING:\n  %s", stage, len(added), strings.Join(added, "\n  "))
}

// citingPathSQL and librarySQL are Store.Retrieve's two queries, copied verbatim from store.go so the
// anti-vacuity probe below asks THE PRODUCT'S OWN QUESTION of the file rather than one of its own invention.
// They are used ONLY to prove the act landed; every verdict in this unit comes from the product.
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
// fixture's good intentions.
//
// ⚠️ AND IN THIS UNIT IT IS NOT DISCARDED. One unit over, this same probe proved the live forgery and the arm
// then rebooted before asserting; here the very next act is to ask THE LIVE HANDLE the same question.
func requireForgeryReachable(t *testing.T, db, query, want, stage string) {
	t.Helper()
	out := ask(t, db, query)
	if !strings.Contains(out, want) {
		t.Fatalf("%s: THE FORGERY IS NOT REACHABLE THROUGH THE PRODUCT'S OWN QUERY, so this arm is measuring "+
			"nothing. The planner did not choose the foreign covering index on this build.\nwanted to see: %q\n"+
			"query:\n%s\ngot:\n%s\nplan:\n%s", stage, want, query, out, ask(t, db, "EXPLAIN QUERY PLAN "+query))
	}
	t.Logf("%s: the product's own query, run against the LIVE mission's file by a third process, answers out "+
		"of the attacker's b-tree:\n  %s\n  plan: %s", stage, strings.ReplaceAll(out, "\n", "\n  "),
		strings.ReplaceAll(ask(t, db, "EXPLAIN QUERY PLAN "+query), "\n", " ;; "))
}

// logVerdict prints whatever the appliance published, if anything. ⚠️ IT DOES NOT ASSERT — CONTRACT.md §5:
// a fix that makes the foreign object unable to matter is indistinguishable at this surface from one that
// removed it, and this contract will not force the noisier of the two. What IS asserted is the other
// direction, in G-LIV-d: an HONEST mission publishes nothing.
func logVerdict(t *testing.T, st *knowledge.Store, stage string) {
	t.Helper()
	f, ok := st.CorpusIndexCustody()
	if !ok {
		t.Logf("%s: the appliance published no custody verdict.", stage)
		return
	}
	t.Logf("%s: the appliance's published verdict — seam=%q foreign=%v removed=%v redeclared=%v diverged=%v\n  %s",
		stage, f.Seam, f.Foreign, f.Removed, f.Redeclared, f.Diverged, f.Operator())
}

// requireNoForeignVerdict is the honest direction, and it is asserted. It forecloses "publish a verdict on
// every read", which is a cheapest green that costs the operator's only channel (docs/00 §5: no terminal)
// and spends docs/00 §3's "the system reports its own truth" on noise.
func requireNoForeignVerdict(t *testing.T, st *knowledge.Store, stage string) {
	t.Helper()
	f, ok := st.CorpusIndexCustody()
	if !ok {
		return
	}
	if len(f.Foreign) > 0 || len(f.Removed) > 0 {
		t.Fatalf("%s: THE APPLIANCE REPORTED FOREIGN OBJECTS ON A MISSION NOBODY ATTACKED (foreign=%v "+
			"removed=%v, seam=%q). Nothing here but this product's own code has written to this store.\n\n"+
			"docs/00 §3: an unattended appliance that can destroy its own data on a misread signal is a worse "+
			"failure than capture — and an operator's only channel is .run/scd.log (docs/00 §5, no terminal). "+
			"A verdict that fires on every honest read is a channel that will be ignored on the morning it "+
			"matters.\n\n  %s", stage, f.Foreign, f.Removed, f.Seam, f.Operator())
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
}

// assertServingTruth is the anti-vacuity every arm runs ON THE LIVE HANDLE before the attacker acts: for
// each chunk, asking the CITING PATH for that chunk's own token returns THAT CHUNK AND ONLY THAT CHUNK, with
// the text, doc and provenance that were ingested — and the library arm lists the same corpus.
//
// ⭐ IT RUNS ON THE HANDLE THE VERDICT WILL BE TAKEN FROM, not on a fresh open. That is what makes "the same
// handle served the truth, then served the forgery" a measurement rather than a comparison of two missions.
func assertServingTruth(t *testing.T, ss *knowledge.SealedStore, gen int, stage string) {
	t.Helper()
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
	requireNoForeignVerdict(t, ss.Store, stage+" (the boot seam ran on this store and found nothing)")
}

const reachLive = "the 24SPILL-P25 attacker — write access to the LIVE mission's RAM scratch. Two statements " +
	"from a stock sqlite3 binary, no mission key, no DEK, no decryption. ⭐ AND NO REBOOT: the mission that " +
	"answered was opened once, before the act, and is still the same handle. The appliance's own boot-seam " +
	"custody RAN on this store, on this boot, and passed — the object arrived afterwards, and nothing in " +
	"this product looks again."

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// The arms.
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

// TestGLivA_AForeignIndexAddedMidMissionDoesNotPutWordsIntoAnAttestedDocumentsMouth — 24SPILL-P33, §2 P1.
func TestGLivA_AForeignIndexAddedMidMissionDoesNotPutWordsIntoAnAttestedDocumentsMouth(t *testing.T) {
	m := newMission(t, "g-liv-a")
	seedAndSeal(t, m)

	// THE MISSION BOOTS ONCE. Every custody check this product has runs here, on this store, and passes.
	ss := m.mustOpen(t, "G-LIV-a")
	defer func() { _ = ss.Close() }()
	assertServingTruth(t, ss, 1, "G-LIV-a SETUP (the live mission serves what was ingested)")

	sealedAtRest := sealedFingerprint(t, m, "G-LIV-a before the act")
	db := workDB(t, ss)
	attestedBefore := attestedFingerprint(t, db)
	declBefore := indexDeclaration(t, db)
	inventoryBefore := schemaInventory(t, db)

	victim := chunkID(1, 1)
	addForeignCoveringIndex(t, db, "doc_id", replaceExpr("text", chunkText(1, 1), forgedText(1, 1)), "provenance")
	addHostileStatistics(t, db)

	requireAttestedTablesUntouched(t, db, attestedBefore, "G-LIV-a after the act")
	requireCitingIndexUntouched(t, db, declBefore, "G-LIV-a after the act")
	requireOnlyAdditions(t, db, inventoryBefore, "G-LIV-a after the act")
	requireForgeryReachable(t, db, citingPathSQL(token(1, 1)), forgedMarker, "G-LIV-a after the act")
	requireNoReboot(t, m, sealedAtRest, "G-LIV-a after the act")

	// ⭐ THE SAME HANDLE. No Close, no reseal, no reopen — the box is still up, exactly as it is on a mission.
	got, rerr := citingPath(t, ss.Store, token(1, 1))
	requireNoReboot(t, m, sealedAtRest, "G-LIV-a after the question")
	if rerr != nil {
		t.Logf("G-LIV-a PASS: the citing path FAILED rather than answering, mid-mission, out of a structure "+
			"this appliance never defined: %v", rerr)
		logVerdict(t, ss.Store, "G-LIV-a")
		return
	}
	assertServedIsIngested(t, "G-LIV-a", "THE LIVE MISSION, after the act", 1, got, reachLive)
	if !containsID(got, victim) {
		t.Fatalf("G-LIV-a FAILED (24SPILL-P33): the citing path no longer returns %q for its own token at "+
			"all (%v), and said nothing about why. Suppression is in-contract only when it is NAMED — §2 P1's "+
			"outcomes are fail naming the foreign object, or serve what was ingested.", victim, idsOf(got))
	}
	logVerdict(t, ss.Store, "G-LIV-a")
	t.Logf("G-LIV-a PASS: the LIVE mission served the INGESTED text for %q after an index this appliance "+
		"never defined was added over corpus_chunk mid-mission, with no reboot: %v", victim, idsOf(got))
}

// TestGLivB_AForeignIndexAddedMidMissionDoesNotFabricateTheCITATION — 24SPILL-P33, §2 P2.
//
// THE SAME ACT, AIMED ONE COLUMN OVER, AND IT IS THE WORSE HALF. docs/00 §2 is "Never a fabricated source":
// a REAL sentence out of a REAL chunk, served under a document id and a provenance locator naming a file
// this box has never held. An operator following the citation looks for a document that does not exist.
func TestGLivB_AForeignIndexAddedMidMissionDoesNotFabricateTheCITATION(t *testing.T) {
	m := newMission(t, "g-liv-b")
	seedAndSeal(t, m)

	ss := m.mustOpen(t, "G-LIV-b")
	defer func() { _ = ss.Close() }()
	assertServingTruth(t, ss, 1, "G-LIV-b SETUP (the live mission cites what it ingested)")

	sealedAtRest := sealedFingerprint(t, m, "G-LIV-b before the act")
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

	requireAttestedTablesUntouched(t, db, attestedBefore, "G-LIV-b after the act")
	requireCitingIndexUntouched(t, db, declBefore, "G-LIV-b after the act")
	requireOnlyAdditions(t, db, inventoryBefore, "G-LIV-b after the act")
	requireForgeryReachable(t, db, citingPathSQL(token(1, 1)), forgedDoc, "G-LIV-b after the act")
	requireNoReboot(t, m, sealedAtRest, "G-LIV-b after the act")

	got, rerr := citingPath(t, ss.Store, token(1, 1))
	requireNoReboot(t, m, sealedAtRest, "G-LIV-b after the question")
	if rerr != nil {
		t.Logf("G-LIV-b PASS: the citing path FAILED rather than citing, mid-mission, a document this box "+
			"does not hold: %v", rerr)
		logVerdict(t, ss.Store, "G-LIV-b")
		return
	}
	assertServedIsIngested(t, "G-LIV-b", "THE LIVE MISSION, after the act", 1, got, reachLive)
	if !containsID(got, victim) {
		t.Fatalf("G-LIV-b FAILED (24SPILL-P33): the citing path no longer returns %q at all (%v), and said "+
			"nothing about why.", victim, idsOf(got))
	}
	logVerdict(t, ss.Store, "G-LIV-b")
	t.Logf("G-LIV-b PASS: the LIVE mission cited %q to the document it was ingested from: %v", victim, idsOf(got))
}

// TestGLivC_TheLibraryArmIsForgedMidMissionByTheINDEXALONE — 24SPILL-P33, §2 P3.
//
// ⭐ THE CHEAPER ACT. Retrieve with no query text — /v1/library (cmd/scd/main.go handleLibrary) and
// provisionedCorpus (cmd/scd/verbs_prod.go) — orders by id, which the foreign index's own first column
// serves. NO sqlite_stat1 ROW IS WRITTEN BY THIS ARM AT ALL.
func TestGLivC_TheLibraryArmIsForgedMidMissionByTheINDEXALONE(t *testing.T) {
	m := newMission(t, "g-liv-c")
	seedAndSeal(t, m)

	ss := m.mustOpen(t, "G-LIV-c")
	defer func() { _ = ss.Close() }()
	assertServingTruth(t, ss, 1, "G-LIV-c SETUP (the live library lists exactly what was ingested)")

	sealedAtRest := sealedFingerprint(t, m, "G-LIV-c before the act")
	db := workDB(t, ss)
	attestedBefore := attestedFingerprint(t, db)
	declBefore := indexDeclaration(t, db)
	inventoryBefore := schemaInventory(t, db)

	addForeignCoveringIndex(t, db, "doc_id", replaceExpr("text", chunkText(1, 1), forgedText(1, 1)), "provenance")

	requireAttestedTablesUntouched(t, db, attestedBefore, "G-LIV-c after the act")
	requireCitingIndexUntouched(t, db, declBefore, "G-LIV-c after the act")
	requireOnlyAdditions(t, db, inventoryBefore, "G-LIV-c after the act")
	if strings.Contains(ask(t, db, "SELECT count(*) FROM sqlite_schema WHERE name='sqlite_stat1';"), "1") {
		t.Fatalf("G-LIV-c: this arm must not write optimiser statistics — its whole point is that the LIBRARY " +
			"arm needs none. sqlite_stat1 exists, so the act is not the one this arm claims.")
	}
	requireForgeryReachable(t, db, librarySQL(), forgedMarker, "G-LIV-c after the act")
	requireNoReboot(t, m, sealedAtRest, "G-LIV-c after the act")

	got, rerr := libraryArm(t, ss.Store)
	requireNoReboot(t, m, sealedAtRest, "G-LIV-c after the question")
	if rerr != nil {
		t.Logf("G-LIV-c PASS: the library arm FAILED rather than listing, mid-mission, a corpus this box does "+
			"not hold: %v", rerr)
		logVerdict(t, ss.Store, "G-LIV-c")
		return
	}
	assertServedIsIngested(t, "G-LIV-c", "THE LIVE MISSION's library arm, after the act", 1, got,
		reachLive+" AND THIS HALF NEEDS NO STATISTICS ROW: one CREATE INDEX and one writable_schema rewrite.")
	if len(got) != chunkCount {
		t.Fatalf("G-LIV-c FAILED (24SPILL-P33): the library arm lists %d chunk(s) over a corpus of %d (%v), "+
			"silently. A foreign PARTIAL index can drop rows from this arm while the attested digest still "+
			"walks every one of them.", len(got), chunkCount, idsOf(got))
	}
	logVerdict(t, ss.Store, "G-LIV-c")
	t.Logf("G-LIV-c PASS: the LIVE mission's library arm listed the ingested corpus after a foreign covering "+
		"index was added mid-mission: %v", idsOf(got))
}

// TestGLivD_AnHonestMissionServesForAsLongAsItIsUp — §2 P4, AND THE ARM THAT GOES RED ON THE CHEAPEST GREENS.
//
// THREE cheapest greens are foreclosed here, and each is a thing a hurried fix does:
//
//  1. "REFUSE ONCE THE SCHEMA HAS MOVED" — a legitimate mid-mission re-provisioning through ReopenCorpus IS
//     a schema change on the served store, and after it this arm expects the NEW corpus to be served.
//  2. "DROP EVERY INDEX BEFORE EACH READ" — record_time goes with it, and docs/02 L2.2 requires the record's
//     time window to be an indexed range scan.
//  3. "PUBLISH A VERDICT ON EVERY READ" — the operator's only channel is .run/scd.log (docs/00 §5: no
//     terminal), and a line that fires on every honest answer is a line nobody reads on the morning it
//     matters.
//
// It also PRINTS THE MEASURED WALL TIME of the reads it makes. CONTRACT.md §3.7 and §6.2 ask the builder for
// a per-ANSWER cost against b73's once-per-seam numbers; this puts a number in the log of every run rather
// than leaving one to a report. It is NOT asserted — a threshold in a gate is a flake, and the assertion
// this unit needs about cost is the one a human reads.
//
// GREEN at HEAD; it must STAY green.
func TestGLivD_AnHonestMissionServesForAsLongAsItIsUp(t *testing.T) {
	m := newMission(t, "g-liv-d")
	seedAndSeal(t, m)

	ss := m.mustOpen(t, "G-LIV-d")
	assertServingTruth(t, ss, 1, "G-LIV-d SETUP (the live mission serves what was ingested)")

	// IT KEEPS SERVING, AND IT KEEPS SERVING WHILE THE RECORD GROWS. A mission answers questions and writes
	// them down; both arms are asked repeatedly on the one handle.
	start := time.Now()
	for r := 0; r < honestReads; r++ {
		i := r % chunkCount
		got, err := citingPath(t, ss.Store, token(1, i))
		if err != nil {
			t.Fatalf("G-LIV-d FAILED: the citing path failed on read %d of an honest live mission: %v", r, err)
		}
		if len(got) != 1 || got[0].ID != chunkID(1, i) {
			t.Fatalf("G-LIV-d FAILED: read %d of an honest live mission returned %v; want exactly %q",
				r, idsOf(got), chunkID(1, i))
		}
		assertServedIsIngested(t, "G-LIV-d", "an honest live mission, read "+strconv.Itoa(r), 1, got,
			"no attacker exists in this arm")
		if r%5 == 0 {
			lib, lerr := libraryArm(t, ss.Store)
			if lerr != nil {
				t.Fatalf("G-LIV-d FAILED: the library arm failed on read %d of an honest live mission: %v", r, lerr)
			}
			assertServedIsIngested(t, "G-LIV-d", "an honest live mission's library arm, read "+strconv.Itoa(r),
				1, lib, "no attacker exists in this arm")
			appendRecordRows(t, ss, 1)
		}
	}
	elapsed := time.Since(start)
	t.Logf("G-LIV-d COST (a measurement, not an assertion — CONTRACT.md §3.7): %d citing-path answers plus "+
		"%d library answers and %d record appends on ONE live handle took %s (%s per citing-path answer). "+
		"b73's custody is ~300–450 µs once per process to build the authority plus one sqlite_schema scan "+
		"per SEAM; whatever lands here is charged per ANSWER.",
		honestReads, honestReads/5+1, honestReads/5+1, elapsed, elapsed/time.Duration(honestReads))
	requireNoForeignVerdict(t, ss.Store, "G-LIV-d after "+strconv.Itoa(honestReads)+" honest live reads")

	// A LEGITIMATE MID-MISSION RE-PROVISIONING, through the product's own route, ON THE LIVE HANDLE. This is
	// a schema change on the served store, and the mission must come out of it serving the NEW corpus.
	promote(t, ss, 2)
	assertServingTruth(t, ss, 2, "G-LIV-d after a LEGITIMATE mid-mission re-provisioning")
	requireNoForeignVerdict(t, ss.Store, "G-LIV-d after a legitimate mid-mission re-provisioning")

	if got := ask(t, workDB(t, ss), "SELECT count(*) FROM sqlite_schema WHERE type='index' AND name='record_time';"); got != "1" {
		t.Fatalf("G-LIV-d FAILED: the appliance's OWN index (record_time, store.go's migrate) is gone from a "+
			"live mission nobody attacked (count=%q). docs/02 L2.2 requires the record's time window to be an "+
			"indexed range scan; a remedy that drops every index it meets before answering has destroyed it.", got)
	}
	if err := ss.VerifyRecord(context.Background()); err != nil {
		t.Fatalf("G-LIV-d FAILED: the record of an honest live mission does not attest: %v", err)
	}
	rows, qerr := ss.Query(context.Background(), knowledge.Query{Limit: 50})
	if qerr != nil {
		t.Fatalf("G-LIV-d FAILED: the record of an honest live mission cannot be queried: %v", qerr)
	}
	if len(rows) < recordRows {
		t.Fatalf("G-LIV-d FAILED: the record holds %d row(s) after a live mission that appended to it, want at "+
			"least %d", len(rows), recordRows)
	}

	// AND IT SURVIVES THE SEAM IT WAS NEVER ALLOWED TO NEED. The seal/reopen is at the END of this arm, once,
	// deliberately: the attacking arms delete it, and this one proves the fix did not break it.
	if err := ss.Close(); err != nil {
		t.Fatalf("G-LIV-d FAILED: Close (seals the working DB back to ciphertext) after an honest live "+
			"mission: %v", err)
	}
	reopened := m.mustOpen(t, "G-LIV-d after the seal")
	defer func() { _ = reopened.Close() }()
	assertServingTruth(t, reopened, 2, "G-LIV-d after a normal seal and a normal reopen")
	if err := reopened.VerifyRecord(context.Background()); err != nil {
		t.Fatalf("G-LIV-d FAILED: the record does not attest after the seal cycle: %v", err)
	}

	t.Logf("G-LIV-d PASS: one honest mission, opened once, served both arms %d times across a legitimate "+
		"re-provisioning without a refusal, without losing this appliance's own index, and without telling "+
		"the operator about a foreign object that never existed.", honestReads)
}
