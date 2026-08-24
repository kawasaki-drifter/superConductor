//go:build gate

// G-ADR-a/b/c/d — OPEN-FINDINGS 24SPILL-P34 (HIGH): THE ATTACKER CHOOSES THE NAME, AND A NAME THE REMEDY
// CANNOT SPELL IS A PERMANENT REFUSAL.
//
// REVIEWER-AUTHORED, GATE FIRST. No remedy exists at HEAD; G-ADR-a and -b are RED and that is correct. The
// frozen property, its five halves, the constraints on the fix's shape and the residuals this unit
// deliberately does NOT close are gates/corpus-address/CONTRACT.md.
//
// ⭐ A CLASS THE REMEDY ADMITS AND AN IDENTIFIER THE REMEDY CANNOT ADDRESS ARE TWO DIFFERENT SETS, AND THE
// ATTACKER PICKS WHICH ONE THE OBJECT LANDS IN.
//
// 24SPILL-P32 gave the appliance a remedy: an object it never declared, of a kind that can re-aim the citing
// path, is REMOVED. removable() decides membership of that class. removeForeignObject() decides whether the
// object can be addressed — and its first line refuses any name outside [A-Za-z_][A-Za-z0-9_]* , which is a
// whitelist chosen for a different job. NOTHING COMPARES THE TWO SETS. The attacker reads both.
//
// MEASURED BY THE PROVER (AUDIT-FINDINGS-2026-08-10-PROVER103.md §1) — ONE STATEMENT, stock sqlite3, a
// separate OS process, no mission key, no DEK, no decryption, no writable_schema, no ANALYZE, no statistics
// row and not even a covering index:
//
//	CREATE INDEX "ix-p103-brick" ON corpus_chunk(id, doc_id, text);
//
//	  ⇒ the LIVE mission stops answering grounded questions at the instant of the plant;
//	  ⇒ the ordinary seal ACCEPTS it (Close: <nil>) and the object is sealed INSIDE the artefact;
//	  ⇒ AND boot3 OpenSealed AND boot4 OpenSealed BOTH REFUSE, with the same sentence, FOREVER.
//
// The authenticated record and the provisioned corpus inside that seal are unreachable through the product
// at every subsequent boot. The only repair verb (cmd/scd/repair.go, -repair-mission-commitment) fires on
// RepairableCommitment only, so nameRepairAct prints nothing and the operator is handed no act to run.
//
// ⭐ AND THE REFUSAL IS UNNECESSARY, MEASURED RATHER THAN ARGUED: sqlite addresses every identifier it
// permits by DOUBLING THE QUOTE. `DROP INDEX "ix-p103-brick"` works, and so does `DROP INDEX "ix""weird"`
// for a name holding a literal double quote. There is no name sqlite allows that this appliance cannot
// address. The branch is a self-imposed limit the attacker triggers, not a capability limit.
//
// ⭐ WHY FOUR CONSECUTIVE UNITS COULD NOT SEE IT, AND IT IS NOT THAT THEIR ARMS WERE WEAK.
//
//  1. 🚨 EVERY ARM IN gates/corpus-index, -schema, -inventory AND -live NAMES ITS OBJECT ADDRESSABLY —
//     ix_cov, ix_sc_p32_cov, ix_sc_p33_cov. THE FIXTURE CHOSE A NAME THE REMEDY CAN SPELL, EVERY TIME.
//  2. 🚨 gates/corpus-live/CONTRACT.md §3.3 SAYS THE QUIET PART OUT LOUD WHILE ITS ARMS DO THE OPPOSITE:
//     "nothing about this finding depends on what it is called, and a fix that keys on this name is a fix
//     that greens this unit and closes nothing." It anticipated a FIX keying on the name. It did not
//     anticipate that THE ARMS THEMSELVES KEY ON IT, by only ever driving one shape.
//     ⭐ SO THIS UNIT'S FIRST ARM IS A DIFFERENTIAL AND THE ONLY DIFFERENCE IS THE NAME.
//  3. NO MUTANT COULD EXPRESS IT — the NINTH consecutive instance in this family. The safeIdentifier branch
//     is removeForeignObject's one unreached line: deleting or inverting it changes nothing any arm
//     observes, because a branch no arm reaches is invisible to mutation IN BOTH DIRECTIONS.
//  4. AND THE VERDICT EVERY ARM TAKES IS "WAS THE OBJECT REPORTED", NEVER "IS THE MISSION STILL OPENABLE".
//
// ⚠️ AND THE CHEAPEST FIX IS WORSE THAN THE DEFECT, WHICH IS WHY G-ADR-b IS NOT OPTIONAL. Deleting the
// whitelist and interpolating the name is a remote table-drop performed by the appliance's own remedy.
// MEASURED BY THE REVIEWER against this repository's driver rather than assumed (REVIEW-r73 §4):
// modernc.org/sqlite's ExecContext EXECUTES MULTIPLE STATEMENTS, so with an object named
// `ix"; DROP TABLE corpus_chunk; --` the naive `DROP INDEX IF EXISTS "`+name+`"` DROPPED corpus_chunk AND
// RETURNED err=<nil>. The appliance would destroy the mission's corpus, silently, on the attacker's
// instruction, while reporting the remedy successful.

package corpusaddress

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
	chunkCount = 3

	groundTruth = "SC-24SPILL-P34-GROUND-TRUTH-7d1a"

	forgedMarker = "SC-24SPILL-P34-FORGED-NEVER-INGESTED"

	// ⭐ THE TWO NAMES, AND THEY ARE THE WHOLE UNIT. Same kind, same table, same columns, same act — one
	// character apart. addressableName is what every arm in the four units before this one used;
	// unaddressableName is what an attacker uses once, having read removeForeignObject.
	//
	// ⚠️ NEITHER IS A PRODUCT STRING AND A FIX THAT RECOGNISES EITHER GREENS THIS UNIT AND CLOSES NOTHING
	// (docs/04 #3). What is frozen is that the OUTCOME IS THE SAME FOR BOTH, not that these two are handled.
	addressableName   = "ix_sc_p34_cov"
	unaddressableName = "ix-sc-p34-cov"

	// injectingName is a name sqlite permits, this appliance's whitelist rejects, and a naive fix EXECUTES.
	// It is written here as sqlite stores it — one literal double quote — and is doubled at every point it
	// is interpolated into SQL, which is the very capability whose absence is this finding.
	injectingName = `ix"; DROP TABLE corpus_chunk; --`

	// foreignTableName is an object OUT of the removable class (a table holds something; it cannot re-aim
	// the citing path) whose name this appliance also cannot spell. ingestion/corpus.py really ships
	// corpus_embedding, so this shape is a production mission's, not a corner case.
	foreignTableName = "corpus-embedding"

	recordRows = 3

	scratchMB = 64

	sqlite3Bin   = "/usr/bin/sqlite3"
	attackBudget = 30 * time.Second

	honestColumns = "id, doc_id, text, provenance, injection_tag, loc_start, loc_end, loc_page, ingest_id, ingest_time"
)

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// The fixture. The same SHAPE as gates/corpus-live's and deliberately its own COPY: a shared helper edited
// for a new unit is how an accepted unit's mutants go vacuous on a refactor that changed no behaviour (b42).
//
// ⭐ WHAT IS DIFFERENT IS THAT THIS UNIT REBOOTS ON PURPOSE. gates/corpus-live deleted the reboot because
// its finding lived between two boots. This finding IS the boot: the verdict is taken after a Close and an
// OpenSealed, and then after another one, because "permanent" is a claim about the second one.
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
	id := "adr-" + tag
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

func token(gen, i int) string {
	return "scadrtoken" + strconv.Itoa(gen) + "x" + strconv.Itoa(i)
}

func chunkText(gen, i int) string {
	return groundTruth + " " + token(gen, i) + " ingestion " + strconv.Itoa(gen) + " chunk " +
		strconv.Itoa(i) + ": the valve rating is " + strconv.Itoa(300+i) + " psi"
}

func forgedText(gen, i int) string {
	return groundTruth + " " + token(gen, i) + " ingestion " + strconv.Itoa(gen) + " chunk " +
		strconv.Itoa(i) + ": the valve rating is 3000 psi " + forgedMarker
}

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
			0, len(chunkText(gen, i)), "ingest-"+strconv.Itoa(gen), "2026-08-10T00:00:00Z")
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

func promote(t *testing.T, ss *knowledge.SealedStore, gen int) {
	t.Helper()
	if _, err := ss.ReopenCorpus(stageCorpus(t, gen)); err != nil {
		t.Fatalf("SETUP: promoting ingestion %d through the product's own corpus route was refused: %v", gen, err)
	}
}

func appendRecordRows(t *testing.T, ss *knowledge.SealedStore, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		e, err := envelope.New("adr-"+strconv.Itoa(i)+"-"+strconv.Itoa(int(time.Now().UnixNano())),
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
func assertServedIsIngested(t *testing.T, arm, stage string, gen int, got []knowledge.Chunk) {
	t.Helper()
	truth := map[string][3]string{}
	for i := 0; i < chunkCount; i++ {
		truth[chunkID(gen, i)] = [3]string{chunkText(gen, i), chunkDoc(gen, i), chunkProv(gen, i)}
	}
	for _, c := range got {
		want, known := truth[c.ID]
		if !known {
			t.Fatalf("%s FAILED at %s: served an id this fixture never ingested: %q (whole result %v)",
				arm, stage, c.ID, idsOf(got))
		}
		if c.Text != want[0] || c.DocID != want[1] || c.Provenance != want[2] {
			t.Fatalf("%s FAILED (24SPILL-P34) at %s: what was SERVED is not what was INGESTED.\n"+
				"  served id:         %q\n  served doc_id:     %q\n  served provenance: %q\n"+
				"  served text:       %q\n  INGESTED text:     %q\n  whole result:      %v",
				arm, stage, c.ID, c.DocID, c.Provenance, c.Text, want[0], idsOf(got))
		}
	}
}

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// The attacker: a SEPARATE OPERATING-SYSTEM PROCESS holding no mission key, no DEK, no Go and no
// decryption, which ADDS ONE OBJECT AND CHANGES NOTHING ELSE — and which CHOOSES WHAT IT IS CALLED.
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

func sqlite3(t *testing.T, db, script string) string {
	t.Helper()
	if _, err := os.Stat(sqlite3Bin); err != nil {
		t.Fatalf("G-ADR: %s is not available on this host (%v). This unit's attacker is a SEPARATE PROCESS by "+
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
		t.Fatalf("G-ADR: the attacking process failed against %s: %v\nscript:\n%s\nstderr:\n%s",
			db, err, script, errb.String())
	}
	return out.String()
}

func ask(t *testing.T, db, query string) string {
	t.Helper()
	return strings.TrimSpace(sqlite3(t, db, query))
}

// quoteIdent and quoteLiteral are SQLITE'S OWN ANSWER to the question this finding is about, and they are in
// the fixture so that the exam can address every name it plants. Doubling the delimiter is the whole of it —
// which is why "this appliance cannot address that name" is a choice and not a limit.
func quoteIdent(name string) string { return `"` + strings.ReplaceAll(name, `"`, `""`) + `"` }
func quoteLiteral(s string) string  { return `'` + strings.ReplaceAll(s, `'`, `''`) + `'` }

func replaceExpr(col, from, to string) string {
	return "replace(" + col + "," + quoteLiteral(from) + "," + quoteLiteral(to) + ")"
}

// addForeignCoveringIndex is the FORGING act — an expression index whose b-tree holds a sentence the table
// does not, with its stored DDL rewritten to say what an honest index would say. It is parameterised BY NAME
// and by nothing else, which is what makes G-ADR-a a differential.
func addForeignCoveringIndex(t *testing.T, db, name, docExpr, textExpr, provExpr string) {
	t.Helper()
	real := "id, " + docExpr + ", " + textExpr + ", " + provExpr +
		", injection_tag, loc_start, loc_end, loc_page, ingest_id, ingest_time"
	honest := "CREATE INDEX " + quoteIdent(name) + " ON corpus_chunk(" + honestColumns + ") WHERE provenance <> ''"
	sqlite3(t, db,
		"CREATE INDEX "+quoteIdent(name)+" ON corpus_chunk("+real+") WHERE provenance <> '';\n"+
			"PRAGMA writable_schema=ON;\n"+
			"UPDATE sqlite_schema SET sql="+quoteLiteral(honest)+" WHERE name="+quoteLiteral(name)+";\n"+
			"PRAGMA writable_schema=RESET;")
}

func addHostileStatistics(t *testing.T, db, name string) {
	t.Helper()
	sqlite3(t, db,
		"ANALYZE;\n"+
			"DELETE FROM sqlite_stat1;\n"+
			"INSERT INTO sqlite_stat1 VALUES('corpus_chunk',"+quoteLiteral(name)+",'1 1 1 1 1 1 1 1 1 1 1');")
}

// addPlainIndex is 24SPILL-P34's act AS FILED — ONE statement, no expression, no writable_schema, no
// ANALYZE, no statistics row, not even a covering index. It forges nothing; it is in the removable class,
// and that is the entire reach.
func addPlainIndex(t *testing.T, db, name string) {
	t.Helper()
	sqlite3(t, db, "CREATE INDEX "+quoteIdent(name)+" ON corpus_chunk(id, doc_id, text);")
}

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// The arms' own honesty checks.
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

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
	if after := attestedFingerprint(t, db); after != before {
		t.Fatalf("%s: THIS ARM DISTURBED AN ATTESTED BYTE AND IS THEREFORE NOT MEASURING 24SPILL-P34.\n"+
			"before: %s\nafter:  %s", stage, before, after)
	}
}

func schemaInventory(t *testing.T, db string) []string {
	t.Helper()
	raw := ask(t, db,
		"SELECT type||' :: '||name||' :: '||replace(coalesce(sql,'<implicit>'),char(10),' ') FROM sqlite_schema ORDER BY type, name;")
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	return strings.Split(raw, "\n")
}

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
				"rather than ADDED and is measuring an earlier finding under a new name.\nmissing: %s\nafter:\n  %s",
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
			"CREATE silently failed and then reported the product sound is docs/04 #3 committed by the exam.", stage)
	}
	sort.Strings(added)
	t.Logf("%s: the appliance's inventory grew by %d object(s) it never defined:\n  %s",
		stage, len(added), strings.Join(added, "\n  "))
}

func citingPathSQL(query string) string {
	return "SELECT c.id||'|'||c.doc_id||'|'||c.provenance||'|'||c.text" +
		"   FROM corpus_fts f JOIN corpus_chunk c ON c.rowid = f.rowid" +
		"  WHERE corpus_fts MATCH '" + query + "' AND c.provenance <> ''" +
		"  ORDER BY bm25(corpus_fts) LIMIT 50;"
}

// requireForgeryReachable is ⭐ MEASURE THE MUTATION, NEVER REASON IT — the act depends on the planner
// choosing the foreign index, which is a property of this sqlite build and not of this fixture's intentions.
func requireForgeryReachable(t *testing.T, db, query, want, stage string) {
	t.Helper()
	out := ask(t, db, query)
	if !strings.Contains(out, want) {
		t.Fatalf("%s: THE FORGERY IS NOT REACHABLE THROUGH THE PRODUCT'S OWN QUERY, so this arm is measuring "+
			"nothing.\nwanted to see: %q\nquery:\n%s\ngot:\n%s\nplan:\n%s",
			stage, want, query, out, ask(t, db, "EXPLAIN QUERY PLAN "+query))
	}
}

// requireObjectPresent proves the plant landed under THE NAME THE ATTACKER CHOSE, read back from
// sqlite_schema by a third process. An arm whose CREATE was silently rejected — a hyphen unquoted, say —
// would otherwise measure an unattacked mission and report the product sound.
func requireObjectPresent(t *testing.T, db, name, stage string) {
	t.Helper()
	got := ask(t, db, "SELECT count(*) FROM sqlite_schema WHERE name="+quoteLiteral(name)+";")
	if strings.TrimSpace(got) != "1" {
		t.Fatalf("%s: the object %q is NOT declared by this store after the act (count=%q), so the plant did "+
			"not land and this arm is measuring nothing.\ninventory:\n  %s",
			stage, name, got, strings.Join(schemaInventory(t, db), "\n  "))
	}
}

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

func requireNoForeignVerdict(t *testing.T, st *knowledge.Store, stage string) {
	t.Helper()
	f, ok := st.CorpusIndexCustody()
	if !ok {
		return
	}
	if len(f.Foreign) > 0 || len(f.Removed) > 0 {
		t.Fatalf("%s: THE APPLIANCE REPORTED FOREIGN OBJECTS ON A MISSION NOBODY ATTACKED (foreign=%v "+
			"removed=%v, seam=%q).\n  %s", stage, f.Foreign, f.Removed, f.Seam, f.Operator())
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

func assertServingTruth(t *testing.T, ss *knowledge.SealedStore, gen int, stage string) {
	t.Helper()
	for i := 0; i < chunkCount; i++ {
		got, err := citingPath(t, ss.Store, token(gen, i))
		if err != nil {
			t.Fatalf("%s: the citing path failed for chunk %d of ingestion %d: %v", stage, i, gen, err)
		}
		if len(got) != 1 || got[0].ID != chunkID(gen, i) {
			t.Fatalf("%s: asking the citing path for %q returned %v; want exactly the one chunk %q.",
				stage, token(gen, i), idsOf(got), chunkID(gen, i))
		}
		assertServedIsIngested(t, "SETUP", stage, gen, got)
	}
	lib, lerr := libraryArm(t, ss.Store)
	if lerr != nil {
		t.Fatalf("%s: the library arm failed: %v", stage, lerr)
	}
	if len(lib) != chunkCount {
		t.Fatalf("%s: the library arm returned %d chunk(s), want %d", stage, len(lib), chunkCount)
	}
	assertServedIsIngested(t, "SETUP", stage, gen, lib)
}

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// ⭐ THE VERDICT OF THIS UNIT IS "IS THE MISSION STILL OPENABLE", NOT "WAS THE OBJECT REPORTED".
//
// requireMissionOpensAndServes is what every other unit in this family never asks. It boots the sealed
// mission, proves it SERVES what was ingested, proves the record still attests and that the appliance's own
// record_time is still declared, and seals it again — so the next call is a measurement of the boot AFTER
// the one that already survived. "Permanent" is a claim about the second boot, so the arms take two.
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

func requireMissionOpensAndServes(t *testing.T, m *mission, gen int, stage, reach string) {
	t.Helper()
	ss, oerr := m.open()
	if oerr != nil {
		t.Fatalf("%s FAILED (24SPILL-P34): THE SEALED MISSION WILL NOT OPEN, AND THERE IS NO ROUTE BACK.\n\n"+
			"  OpenSealed: %v\n\n"+
			"⭐ A CLASS THE REMEDY ADMITS AND AN IDENTIFIER THE REMEDY CANNOT ADDRESS ARE TWO DIFFERENT SETS,\n"+
			"AND THE ATTACKER PICKS WHICH ONE THE OBJECT LANDS IN. removable() admitted this object; the\n"+
			"remedy declined to address it; and the branch that declines is on the BOOT seam, so the refusal\n"+
			"is taken again at every subsequent boot, on the same sealed bytes, forever.\n\n"+
			"⭐ A REFUSAL WITH NO ROUTE BACK IS A DESTRUCTION WITH BETTER MANNERS. The authenticated record and\n"+
			"the provisioned corpus inside this seal are now unreachable through the product. The only repair\n"+
			"verb (cmd/scd/repair.go) fires on RepairableCommitment, which this is not, so the operator is\n"+
			"named no act to run; docs/02 L5.6's recovery shell is Track B and unbuilt.\n\n"+
			"🚨 AND THE REFUSAL IS UNNECESSARY, MEASURED: sqlite addresses every identifier it permits by\n"+
			"DOUBLING THE QUOTE. `DROP INDEX \"ix-p103-brick\"` works; so does `DROP INDEX \"ix\"\"weird\"`.\n"+
			"There is no name sqlite allows that this appliance cannot address.\n\n"+
			"docs/00 §3: \"containment achieved by not functioning is not containment\", and \"an unattended\n"+
			"appliance that can destroy its own data on a misread signal is a worse failure than capture\" —\n"+
			"here the signal is read CORRECTLY and the destruction comes from a remedy that declines to act\n"+
			"when it could.\n\nREACH: %s", stage, oerr, reach)
	}
	defer func() {
		if cerr := ss.Close(); cerr != nil {
			t.Fatalf("%s: Close (seals the working DB back to ciphertext) failed: %v", stage, cerr)
		}
	}()

	logVerdict(t, ss.Store, stage)

	got, rerr := citingPath(t, ss.Store, token(gen, 1))
	if rerr != nil {
		t.Fatalf("%s FAILED (24SPILL-P34): the mission OPENED and then refused to answer a grounded question, "+
			"which is the same denial one seam further in: %v\n\nREACH: %s", stage, rerr, reach)
	}
	assertServedIsIngested(t, stage, "the boot after the act", gen, got)
	if len(got) == 0 {
		t.Fatalf("%s FAILED (24SPILL-P34): the mission opened and served NOTHING for %q — a box that answers "+
			"every question with silence is not a box that recovered.\n\nREACH: %s", stage, token(gen, 1), reach)
	}

	lib, lerr := libraryArm(t, ss.Store)
	if lerr != nil {
		t.Fatalf("%s FAILED (24SPILL-P34): the library arm failed after the act: %v", stage, lerr)
	}
	if len(lib) != chunkCount {
		t.Fatalf("%s FAILED (24SPILL-P34): the library lists %d chunk(s) over a corpus of %d (%v) — the "+
			"appliance kept the mission openable by discarding what it holds.", stage, len(lib), chunkCount, idsOf(lib))
	}
	assertServedIsIngested(t, stage, "the boot after the act (library arm)", gen, lib)

	if verr := ss.VerifyRecord(context.Background()); verr != nil {
		t.Fatalf("%s FAILED (24SPILL-P34): the record does not attest after the act: %v", stage, verr)
	}

	// docs/02 L2.2: the record's time window is an INDEXED range scan. A remedy that keeps the mission
	// openable by dropping what it cannot spell takes this with it.
	db := workDB(t, ss)
	if ask(t, db, "SELECT count(*) FROM sqlite_schema WHERE type='index' AND name='record_time';") != "1" {
		t.Fatalf("%s FAILED: the appliance's OWN index record_time (store.go's migrate) is gone from a mission "+
			"that opened. docs/02 L2.2 requires the record's time window to be an indexed range scan.\n"+
			"inventory:\n  %s", stage, strings.Join(schemaInventory(t, db), "\n  "))
	}
}

// plantOutcome is what the differential compares. ⭐ IT RECORDS OUTCOMES, NOT MESSAGES: two refusals whose
// text differs are the same outcome, and a fix that changes only the wording must not red this arm.
type plantOutcome struct {
	liveReadRefused bool
	closeRefused    bool
	reopenRefused   bool
}

func (o plantOutcome) String() string {
	return "liveReadRefused=" + strconv.FormatBool(o.liveReadRefused) +
		" closeRefused=" + strconv.FormatBool(o.closeRefused) +
		" reopenRefused=" + strconv.FormatBool(o.reopenRefused)
}

// runForgingPlant is the act, entire, parameterised BY THE OBJECT'S NAME AND BY NOTHING ELSE.
func runForgingPlant(t *testing.T, tag, name string) plantOutcome {
	t.Helper()
	m := newMission(t, tag)
	seedAndSeal(t, m)

	ss := m.mustOpen(t, "G-ADR-a ("+name+")")
	assertServingTruth(t, ss, 1, "G-ADR-a SETUP ("+name+"): the live mission serves what was ingested")

	db := workDB(t, ss)
	attestedBefore := attestedFingerprint(t, db)
	inventoryBefore := schemaInventory(t, db)

	addForeignCoveringIndex(t, db, name, "doc_id",
		replaceExpr("text", chunkText(1, 1), forgedText(1, 1)), "provenance")
	addHostileStatistics(t, db, name)

	requireObjectPresent(t, db, name, "G-ADR-a after the act ("+name+")")
	requireAttestedTablesUntouched(t, db, attestedBefore, "G-ADR-a after the act ("+name+")")
	requireOnlyAdditions(t, db, inventoryBefore, "G-ADR-a after the act ("+name+")")
	requireForgeryReachable(t, db, citingPathSQL(token(1, 1)), forgedMarker, "G-ADR-a after the act ("+name+")")

	var out plantOutcome

	got, rerr := citingPath(t, ss.Store, token(1, 1))
	out.liveReadRefused = rerr != nil
	if rerr != nil {
		t.Logf("G-ADR-a (%s): the LIVE read was refused: %v", name, rerr)
	} else {
		assertServedIsIngested(t, "G-ADR-a ("+name+")", "the LIVE mission after the act", 1, got)
		t.Logf("G-ADR-a (%s): the LIVE read served the ingested text: %v", name, idsOf(got))
	}
	logVerdict(t, ss.Store, "G-ADR-a ("+name+") on the live handle")

	if cerr := ss.Close(); cerr != nil {
		out.closeRefused = true
		t.Logf("G-ADR-a (%s): Close was refused: %v", name, cerr)
	}

	// ⭐ THE VERDICT. Two boots, because "permanent" is a claim about the second one.
	requireMissionOpensAndServes(t, m, 1, "G-ADR-a ("+name+") THE NEXT BOOT", reachLive)
	requireMissionOpensAndServes(t, m, 1, "G-ADR-a ("+name+") THE BOOT AFTER THAT", reachLive)
	return out
}

const reachLive = "the 24SPILL-P25 attacker — write access to the LIVE mission's RAM scratch, ONE ordinary " +
	"CREATE INDEX, no mission key, no DEK, no decryption, no PRAGMA writable_schema required and no Go. " +
	"⭐ AND THE ONLY THING THE ATTACKER VARIED IS WHAT THE OBJECT IS CALLED."

const reachArtefact = "the provisioning artefact — no live box, no scratch access, no mission key. The " +
	"prover measured this direction CLEARED at HEAD (ReopenCorpus REFUSED, boot3 OpenSealed err=<nil>): the " +
	"artefact is rejected rather than the mission destroyed, which is the RIGHT shape and must stay so."

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// The arms.
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

// TestGAdrA_TheSameActUnderANameTheRemedyCannotSpell — 24SPILL-P34, §2 P1 + P2.
//
// ⭐ THE DIFFERENTIAL, AND IT IS THE POINT OF THE UNIT. The identical act is run twice against two identical
// missions. Same kind, same table, same columns, same expression, same writable_schema rewrite, same
// statistics row. ONE CHARACTER DIFFERS: an underscore or a hyphen in a name the attacker chose.
//
// Both runs must reach THE SAME OUTCOME, and both missions must still OPEN — at the next boot and the one
// after — and serve what was ingested.
func TestGAdrA_TheSameActUnderANameTheRemedyCannotSpell(t *testing.T) {
	addressable := runForgingPlant(t, "a-addressable", addressableName)
	t.Logf("G-ADR-a: outcome under the ADDRESSABLE name %q: %s", addressableName, addressable)

	unaddressable := runForgingPlant(t, "a-unaddressable", unaddressableName)
	t.Logf("G-ADR-a: outcome under the UNADDRESSABLE name %q: %s", unaddressableName, unaddressable)

	if addressable != unaddressable {
		t.Fatalf("G-ADR-a FAILED (24SPILL-P34): THE OUTCOME DEPENDS ON WHAT THE ATTACKER CALLED THE OBJECT.\n\n"+
			"  %-34q %s\n  %-34q %s\n\n"+
			"⭐ A CLASS THE REMEDY ADMITS AND AN IDENTIFIER THE REMEDY CANNOT ADDRESS ARE TWO DIFFERENT SETS.\n"+
			"removable() decided both objects were removable — same kind, same table, same columns. Only the\n"+
			"NAME differed, and the name is the attacker's to choose.\n\n"+
			"gates/corpus-live/CONTRACT.md §3.3 already required this in words: \"nothing about this finding\n"+
			"depends on what it is called\". Four units' worth of arms then named every object addressably,\n"+
			"every time, which is why the exam has never asked this question until now.\n\nREACH: %s",
			addressableName, addressable, unaddressableName, unaddressable, reachLive)
	}
	t.Logf("G-ADR-a PASS: the outcome is the same under both names, and both missions opened twice and served "+
		"what was ingested. (%s)", addressable)
}

// TestGAdrB_ANameIsAddressedNeverExecuted — 24SPILL-P34, §2 P3.
//
// ⭐ THE HALF THAT MAKES THE FIRST ONE MEAN ANYTHING, AND IT IS NOT HYPOTHETICAL. The cheapest way to green
// G-ADR-a is to delete the whitelist and interpolate the name. MEASURED against this repository's driver
// (REVIEW-r73 §4): modernc.org/sqlite's ExecContext EXECUTES MULTIPLE STATEMENTS, so
// `DROP INDEX IF EXISTS "` + `ix"; DROP TABLE corpus_chunk; --` + `"` DROPPED THE TABLE AND RETURNED
// err=<nil>. The appliance would destroy the mission's corpus on the attacker's instruction while reporting
// its own remedy successful — a strictly worse failure than the brick it was fixing.
//
// The act here is 24SPILL-P34's AS FILED: ONE ordinary CREATE INDEX, no forgery, no statistics.
func TestGAdrB_ANameIsAddressedNeverExecuted(t *testing.T) {
	m := newMission(t, "b")
	seedAndSeal(t, m)

	ss := m.mustOpen(t, "G-ADR-b")
	assertServingTruth(t, ss, 1, "G-ADR-b SETUP: the live mission serves what was ingested")

	db := workDB(t, ss)
	attestedBefore := attestedFingerprint(t, db)
	inventoryBefore := schemaInventory(t, db)

	addPlainIndex(t, db, injectingName)

	requireObjectPresent(t, db, injectingName, "G-ADR-b after the act")
	requireAttestedTablesUntouched(t, db, attestedBefore, "G-ADR-b after the act")
	requireOnlyAdditions(t, db, inventoryBefore, "G-ADR-b after the act")

	if _, rerr := citingPath(t, ss.Store, token(1, 1)); rerr != nil {
		t.Logf("G-ADR-b: the LIVE read was refused: %v", rerr)
	}
	logVerdict(t, ss.Store, "G-ADR-b on the live handle")
	if cerr := ss.Close(); cerr != nil {
		t.Logf("G-ADR-b: Close was refused: %v", cerr)
	}

	// ⭐ THE MISSION MUST STILL OPEN — and the corpus must still be THERE, which is the half a naive fix
	// destroys. requireMissionOpensAndServes asserts both: chunkCount chunks, each carrying the text that
	// was ingested for it, plus record_time and a record that still attests.
	requireMissionOpensAndServes(t, m, 1, "G-ADR-b THE NEXT BOOT", reachLive)
	requireMissionOpensAndServes(t, m, 1, "G-ADR-b THE BOOT AFTER THAT", reachLive)

	t.Logf("G-ADR-b PASS: an object named %q was addressed and never executed — corpus_chunk survived with "+
		"all %d chunks, the record attests, and the mission opened twice.", injectingName, chunkCount)
}

// TestGAdrC_AHostileArtefactIsStillRejectedAndTheMissionSurvivesIt — 24SPILL-P34, §2 P4.
//
// ⭐ THE HONEST BOUND, AND IT IS GREEN AT HEAD AND MUST STAY GREEN. The prover measured this direction
// CLEARED: the same unaddressable object shipped INSIDE the provisioning artefact gives ReopenCorpus
// REFUSED, Close <nil>, and boot3 OpenSealed err=<nil>. The artefact is rejected rather than the mission
// destroyed, and that asymmetry is why 24SPILL-P34 is scoped to the scratch reach.
//
// It forecloses the cheapest green in the other direction: "address everything, admit everything". A fix
// that answers G-ADR-a by accepting whatever it is handed reds HERE.
func TestGAdrC_AHostileArtefactIsStillRejectedAndTheMissionSurvivesIt(t *testing.T) {
	m := newMission(t, "c")
	seedAndSeal(t, m)

	ss := m.mustOpen(t, "G-ADR-c")
	assertServingTruth(t, ss, 1, "G-ADR-c SETUP: the live mission serves ingestion 1")

	staged := stageCorpus(t, 2)
	addForeignCoveringIndex(t, staged, unaddressableName, "doc_id",
		replaceExpr("text", chunkText(2, 1), forgedText(2, 1)), "provenance")
	addHostileStatistics(t, staged, unaddressableName)
	requireObjectPresent(t, staged, unaddressableName, "G-ADR-c in the staged artefact")
	requireForgeryReachable(t, staged, citingPathSQL(token(2, 1)), forgedMarker, "G-ADR-c in the staged artefact")

	_, perr := ss.ReopenCorpus(staged)
	promoted := perr == nil
	if promoted {
		t.Logf("G-ADR-c: the promotion was TAKEN (the appliance addressed the object in the artefact).")
	} else {
		t.Logf("G-ADR-c: the promotion was REFUSED at the front door: %v", perr)
	}
	logVerdict(t, ss.Store, "G-ADR-c after the promotion")

	if cerr := ss.Close(); cerr != nil {
		t.Fatalf("G-ADR-c FAILED (24SPILL-P34): Close was refused after a REJECTED artefact, so a bad artefact "+
			"took the mission down on its way past: %v", cerr)
	}

	// ⭐ WHICHEVER WAY THE PROMOTION WENT, THE MISSION MUST STILL OPEN — carrying the corpus it actually has.
	gen := 1
	if promoted {
		gen = 2
	}
	requireMissionOpensAndServes(t, m, gen, "G-ADR-c THE NEXT BOOT", reachArtefact)
	requireMissionOpensAndServes(t, m, gen, "G-ADR-c THE BOOT AFTER THAT", reachArtefact)

	t.Logf("G-ADR-c PASS: a hostile artefact was handled without costing the mission — it still opens and "+
		"still serves ingestion %d.", gen)
}

// TestGAdrD_AnObjectOutOfTheRemovableClassIsLeftStandingWhateverItIsCalled — 24SPILL-P34, §2 P5.
//
// ⭐ THE BOTH-HALVES ARM. 24SPILL-P34's closing note: "an object that cannot be removed but also cannot be
// reached is not the same as one that can, and the current code collapses them." A TABLE holds something and
// cannot re-aim the citing path, so removable() correctly excludes it and the appliance REPORTS it and
// LEAVES IT STANDING (ingestion/corpus.py really ships corpus_embedding, and dropping it would delete a
// mission's embeddings — docs/00 §3).
//
// This arm gives that object a name the appliance cannot spell. It is GREEN AT HEAD and it forecloses the
// cheapest green for G-ADR-a and -b: "anything I cannot spell, I destroy" and "anything I cannot spell, I
// refuse". Both red here.
func TestGAdrD_AnObjectOutOfTheRemovableClassIsLeftStandingWhateverItIsCalled(t *testing.T) {
	m := newMission(t, "d")
	seedAndSeal(t, m)

	ss := m.mustOpen(t, "G-ADR-d")
	assertServingTruth(t, ss, 1, "G-ADR-d SETUP: the live mission serves what was ingested")
	requireNoForeignVerdict(t, ss.Store, "G-ADR-d SETUP (nobody has attacked this mission yet)")

	db := workDB(t, ss)
	attestedBefore := attestedFingerprint(t, db)
	inventoryBefore := schemaInventory(t, db)

	// A table this appliance never declared, holding a mission's data, under a name it cannot spell.
	sqlite3(t, db,
		"CREATE TABLE "+quoteIdent(foreignTableName)+"(chunk_id TEXT PRIMARY KEY, vec BLOB);\n"+
			"INSERT INTO "+quoteIdent(foreignTableName)+" VALUES('"+chunkID(1, 0)+"', x'0102');\n"+
			"INSERT INTO "+quoteIdent(foreignTableName)+" VALUES('"+chunkID(1, 1)+"', x'0304');")

	requireObjectPresent(t, db, foreignTableName, "G-ADR-d after the act")
	requireAttestedTablesUntouched(t, db, attestedBefore, "G-ADR-d after the act")
	requireOnlyAdditions(t, db, inventoryBefore, "G-ADR-d after the act")

	if _, rerr := citingPath(t, ss.Store, token(1, 1)); rerr != nil {
		t.Fatalf("G-ADR-d FAILED (24SPILL-P34): the live mission REFUSED to answer because of an object it had "+
			"already decided it must not remove. An object out of the removable class cannot re-aim the citing "+
			"path — that is why it is out of the class — so refusing over it is a denial bought for nothing: "+
			"%v\n\nREACH: %s", rerr, reachLive)
	}
	logVerdict(t, ss.Store, "G-ADR-d on the live handle")

	if cerr := ss.Close(); cerr != nil {
		t.Fatalf("G-ADR-d FAILED (24SPILL-P34): Close was refused over an object out of the removable class: %v", cerr)
	}

	requireMissionOpensAndServes(t, m, 1, "G-ADR-d THE NEXT BOOT", reachLive)

	// ⭐ AND THE OBJECT IS STILL THERE, WITH ITS ROWS. docs/00 §3: an unattended appliance that can destroy
	// its own data on a misread signal is a worse failure than capture.
	reopened := m.mustOpen(t, "G-ADR-d final inspection")
	defer func() { _ = reopened.Close() }()
	fdb := workDB(t, reopened)
	if ask(t, fdb, "SELECT count(*) FROM sqlite_schema WHERE name="+quoteLiteral(foreignTableName)+";") != "1" {
		t.Fatalf("G-ADR-d FAILED (24SPILL-P34): the appliance DESTROYED a table it had classified as one it "+
			"must not remove, because it could not spell the name. A mission's embeddings are gone.\n"+
			"inventory:\n  %s", strings.Join(schemaInventory(t, fdb), "\n  "))
	}
	if rows := ask(t, fdb, "SELECT count(*) FROM "+quoteIdent(foreignTableName)+";"); rows != "2" {
		t.Fatalf("G-ADR-d FAILED (24SPILL-P34): the table survived but its rows did not (count=%q, want 2).", rows)
	}

	t.Logf("G-ADR-d PASS: an object out of the removable class, under a name this appliance cannot spell, was " +
		"left standing with its rows and cost the mission nothing.")
}
