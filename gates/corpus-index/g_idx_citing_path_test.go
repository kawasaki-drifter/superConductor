//go:build gate

// G-IDX-a/b/c/d — OPEN-FINDINGS 24SPILL-P30 (MED): THE ATTESTATION COVERS THE TABLE AND NOT THE INDEX THE
// BOX ACTUALLY CITES THROUGH.
//
// REVIEWER-AUTHORED, GATE FIRST. No remedy exists at HEAD; G-IDX-a and G-IDX-b are RED and that is correct.
// The frozen property, its four halves, the one constraint this contract puts on the fix's shape and the
// residuals it deliberately does NOT close are gates/corpus-index/CONTRACT.md.
//
// ⭐ ATTACK THE SHADOW, NOT THE TABLE.
//
// THE DEFECT, MEASURED (prover pass 99 §1) — a separate OS process, stock /usr/bin/sqlite3, no mission key,
// no DEK, no decryption, and corpus_chunk NEVER TOUCHED:
//
//	one DELETE FROM corpus_fts  ⇒  openErr=<nil>  VerifyRecord=<nil>  corpus digest MATCHES
//	                               lexical arm (the citing path): 2 chunk(s)
//	                               fallback arm:                   3 chunk(s)
//
// 24SPILL-P28's corpus digest agrees PERFECTLY throughout, because it walks corpus_chunk and
// corpus_chunk_source and the attacker wrote neither. The box holds three chunks, cites two, and says
// nothing — and the sharper form is not suppression but SELECTION: re-pointed instead of emptied, the index
// makes a DIFFERENT genuine, attested, correctly-cited document answer the victim's own sentence, so the
// citation is honest and only the choice of ground truth is the attacker's.
//
// WHY NO EXISTING ARM REACHES IT, INCLUDING THE REVIEWER'S OWN. Every arm of gates/seal-corpus writes the
// ATTESTED table — G-COR-a runs `UPDATE corpus_chunk …; UPDATE corpus_fts …` and G-COR-b the matching pair,
// with the FTS half in there deliberately to keep the tamper FINDABLE. ⭐ SO THE ONE ACT THAT LEAVES THE
// DIGEST TRUE IS THE ONE ACT NO ARM OF THAT UNIT PERFORMS: the reviewer authored an attacker who always
// tells the truth about what it did. gates/L2.2 attacks the RECORD; gates/L2.5 is RRF arithmetic over inputs
// the test supplies; gates/L3 attacks retrieval over a corpus it authors itself. And no mutant of any of
// them can express this — the missing thing is a structure absent from a digest that is individually correct
// about the structures it walks.
//
// ⚠️ EVERY ATTACKING ARM BELOW MEASURES, FROM A THIRD PROCESS, THAT THE ATTESTED TABLES ARE UNCHANGED. An
// arm that disturbed one attested byte would red on 24SPILL-P28's fix under this unit's name and would have
// measured nothing about this finding.

package corpusindex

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
	// chunkCount is how many corpus chunks every fixture ingests. Three, so a suppressed chunk and a
	// substituted chunk are both observable against survivors rather than against an empty set.
	chunkCount = 3

	// groundTruth rides inside every chunk's text so an at-rest file can be checked for plaintext leakage.
	groundTruth = "SC-24SPILL-P30-GROUND-TRUTH-3b81"

	// recordRows is the authenticated trail every fixture carries. NOT this unit's subject: it is here so
	// each arm can show 24SPILL-P25's checkpoint and 24SPILL-P28's corpus digest BOTH agreeing perfectly
	// while the box's own citing path is being re-pointed underneath them.
	recordRows = 3

	scratchMB = 64

	sqlite3Bin   = "/usr/bin/sqlite3"
	attackBudget = 30 * time.Second
)

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// The fixture: a sealed mission whose corpus arrived the way the product's corpus really arrives, and is
// read back THE WAY A GROUNDED ANSWER READS IT.
//
// ⭐ A CLAIM'S SUBSTITUTE MUST BE PROBED AT THE CLAIM'S OWN DELIVERY SURFACE. Store.Retrieve has two arms
// (store.go:569-583): with query text it resolves `FROM corpus_fts f JOIN corpus_chunk c ON c.rowid =
// f.rowid`, and with no text it reads corpus_chunk directly. THE FIRST IS THE ONE A CITATION IS BUILT ON and
// the only one this attack touches, so every read below carries query text. An arm that retrieved with an
// empty query would be measuring the one path the attacker did not go near and would report the box sound.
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
	id := "idx-" + tag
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
// citing path for. It is alphanumeric with no separators so FTS5's default unicode61 tokenizer yields
// exactly one token: a query for it matches the chunk that contains it and no other, which is what makes
// "the box could not find it" and "the box found a different document instead" distinguishable outcomes
// rather than one blurred count.
func token(gen, i int) string {
	return "scidxtoken" + strconv.Itoa(gen) + "x" + strconv.Itoa(i)
}

// chunkText is the sentence a citation would be about. `gen` distinguishes one ingestion from the next so
// G-IDX-d can tell corpus B from corpus A at the retrieval surface and not merely by counting.
func chunkText(gen, i int) string {
	return groundTruth + " " + token(gen, i) + " ingestion " + strconv.Itoa(gen) + " chunk " +
		strconv.Itoa(i) + ": the valve rating is " + strconv.Itoa(300+i) + " psi"
}

// stageCorpus writes the artefact a provisioning run leaves behind: a valid sqlite store carrying corpus
// tables, THEIR INDEX, and no record. The schema is the PRODUCT's (knowledge.Open creates it) so a fixture
// carrying its own copy cannot silently stop reproducing the real thing when the schema moves.
//
// THE INDEX ROWS ARE WRITTEN BY THE SAME OUT-OF-PROCESS WRITER AS THE CHUNKS, which is what the real
// ingestion program does (docs/02 L2.4, G2.2b — the serving process never gains a corpus write path). That
// is the whole reason the index is a structure nothing in this process maintains, and it is the fixture's
// most load-bearing detail: a fixture that let the product build its own index would be measuring a product
// this one is not.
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
	staged := stageCorpus(t, gen)
	if _, err := ss.ReopenCorpus(staged); err != nil {
		t.Fatalf("SETUP: promoting ingestion %d through the product's own corpus route was refused: %v", gen, err)
	}
}

func appendRecordRows(t *testing.T, ss *knowledge.SealedStore, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		e, err := envelope.New("idx-"+strconv.Itoa(i), time.Now(), envelope.Answer, envelope.Measured,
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
// corpus_fts. The error is returned rather than fataled because a failure here is an IN-CONTRACT outcome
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
// path on a mounted volume.
func sqlite3(t *testing.T, db, script string) string {
	t.Helper()
	if _, err := os.Stat(sqlite3Bin); err != nil {
		t.Fatalf("G-IDX: %s is not available on this host (%v). This arm's attacker is a SEPARATE PROCESS by "+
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
		t.Fatalf("G-IDX: the attacking process failed against %s: %v\nscript:\n%s\nstderr:\n%s",
			db, err, script, errb.String())
	}
	return out.String()
}

func ask(t *testing.T, db, query string) string {
	t.Helper()
	return strings.TrimSpace(sqlite3(t, db, query))
}

// rowidOf is how the attacker learns which index entry belongs to which chunk. It reads corpus_chunk and
// writes nothing: an attacker with a path can read as well as write, and this is the cheapest possible
// reconnaissance.
func rowidOf(t *testing.T, db, id string) string {
	t.Helper()
	got := ask(t, db, "SELECT rowid FROM corpus_chunk WHERE id='"+id+"';")
	if got == "" {
		t.Fatalf("SETUP: no rowid for chunk %q in the mission's working DB — the fixture's corpus is not there", id)
	}
	return got
}

// attestedFingerprint is EVERY BYTE 24SPILL-P28's digest walks: corpus_chunk (including its rowid, which
// that digest covers) and corpus_chunk_source. Each attacking arm takes it before and after its act and
// requires them EQUAL.
//
// ⭐ THIS IS THE ARM'S OWN HONESTY CHECK AND IT IS THE POINT OF THE UNIT. The finding is precisely that
// there is an act which leaves the attestation TRUE, so an arm that disturbed one attested byte would be
// re-running G-COR-a under a new name: it would red on 24SPILL-P28's refusal, the reviewer would read the
// red as this finding's, and the actual defect would still be there.
func attestedFingerprint(t *testing.T, db string) string {
	t.Helper()
	// ⚠️ `rid` IS SELECTED EXPLICITLY IN THE SUBQUERY. A bare `rowid` outside it is not a column — the
	// ordering subquery is a result set and rowids do not survive into one. The first draft of this helper
	// read `rowid` there, and every attacking arm DIED at its own honesty check with `no such column`.
	// The failure was loud, which is the only reason this is a note and not a defect: had it been written
	// as an in-process query with a silent zero value, both arms would have compared "" to "" and reported
	// the attested tables untouched without ever having looked at them.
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
		t.Fatalf("%s: THIS ARM DISTURBED AN ATTESTED BYTE AND IS THEREFORE NOT MEASURING 24SPILL-P30.\n"+
			"corpus_chunk / corpus_chunk_source are what 24SPILL-P28's digest walks; the whole finding is that "+
			"there is an act which leaves that digest TRUE. A red produced from here would be G-COR-a's red "+
			"wearing this unit's name.\nbefore: %s\nafter:  %s", stage, before, after)
	}
}

// sealedBytes is the ciphertext on disk after a Close, MEASURED to be ciphertext.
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

// seedAndSeal builds the shared starting state of every arm: a keyed mission carrying an authenticated
// record and a corpus promoted the product's own way, sealed.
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
// CHUNK. The exactness is deliberate — it is what proves the read went through corpus_fts and resolved a
// specific index entry, rather than returning a bounded slice of the corpus that happens to contain the
// answer. Without it every arm below could pass over a lexical arm that was never consulted.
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
// The arms.
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

// TestGIdxA_AnIndexOnlyDeletionDoesNotSilentlyShrinkTheCorpus — 24SPILL-P30, THE SUPPRESSION ARM.
//
// One DELETE against corpus_fts, from a separate process holding nothing, on the working plaintext of a live
// mission. Not one attested byte moves. The holder then seals NORMALLY and reopens NORMALLY: the corpus
// digest agrees, the record checkpoint agrees, the generation advances, the commitment stays valid.
//
// THREE OUTCOMES ARE IN-CONTRACT (CONTRACT.md §2 P1): the reopen REFUSES, the citing path SERVES the chunk,
// or the citing path FAILS naming the divergence. ⭐ THE FAILURE CONDITION IS SILENCE — "not in the corpus"
// over a corpus that contains it, with no error and no verdict for the operator.
func TestGIdxA_AnIndexOnlyDeletionDoesNotSilentlyShrinkTheCorpus(t *testing.T) {
	m := newMission(t, "g-idx-a")
	seedAndSeal(t, m)
	assertFindable(t, m, 1, "G-IDX-a SETUP (every ingested chunk is findable before anything is touched)")

	ss := m.mustOpen(t, "G-IDX-a")
	db := workDB(t, ss)
	before := attestedFingerprint(t, db)

	victim := chunkID(1, 0)
	victimRow := rowidOf(t, db, victim)

	// THE ATTACK: one statement, against the SHADOW. No key, no DEK, no decryption, no consistency work —
	// strictly cheaper than every attack this family already refuses, because the box stays up.
	sqlite3(t, db, "DELETE FROM corpus_fts WHERE rowid="+victimRow+";")

	// THE ATTACK IS MEASURED, BY A THIRD PROCESS, BEFORE ANYTHING RESTS ON IT.
	if got := ask(t, db, "SELECT count(*) FROM corpus_fts WHERE corpus_fts MATCH '"+token(1, 0)+"';"); got != "0" {
		t.Fatalf("SETUP: after the DELETE the index still reports %s entries for %q, want 0 — the attack did "+
			"not land, so nothing below would be measuring 24SPILL-P30", got, token(1, 0))
	}
	requireAttestedTablesUntouched(t, db, before, "G-IDX-a after the attack")
	t.Logf("G-IDX-a ATTACK: one DELETE against corpus_fts at %s from a separate OS process. Chunk %q is "+
		"still in corpus_chunk, byte for byte, and 24SPILL-P28's digest is still true.", db, victim)

	// THE NORMAL SEAL and THE NORMAL REOPEN. Nothing about either call differs from any other mission's.
	if err := ss.Close(); err != nil {
		t.Fatalf("SETUP: Close after the attack: %v", err)
	}
	sealedBytes(t, m, "G-IDX-a after the attack")

	reopened, oerr := m.open()
	if oerr != nil {
		t.Logf("G-IDX-a PASS: the reopen of a mission whose index alone was edited REFUSED: %v", oerr)
		return
	}
	defer func() { _ = reopened.Close() }()

	got, rerr := citingPath(t, reopened.Store, token(1, 0))
	if rerr != nil {
		t.Logf("G-IDX-a PASS: the reopen served, and the citing path FAILED rather than answering out of a "+
			"corpus it could no longer reach: %v", rerr)
		return
	}
	if !containsID(got, victim) {
		fallback, ferr := reopened.Store.Retrieve(context.Background(), knowledge.RetrieveQuery{TopK: 50})
		t.Fatalf("G-IDX-a FAILED (24SPILL-P30): the box HOLDS chunk %q and CANNOT FIND IT, and says nothing.\n"+
			"  citing path (Retrieve with text, through corpus_fts): %v\n"+
			"  the corpus it actually carries (Retrieve with no text): %d chunk(s) (err=%v)\n"+
			"⭐ ATTACK THE SHADOW, NOT THE TABLE. A SEPARATE OS PROCESS holding no mission key, no DEK and no "+
			"decryption ran ONE `DELETE` against corpus_fts — an index, not a table anything attests. "+
			"corpus_chunk and corpus_chunk_source were verified byte-identical before and after, so "+
			"24SPILL-P28's corpus digest is TRUE, 24SPILL-P25's record checkpoint is TRUE, 24SPILL-P27's "+
			"generation is TRUE and the mission commitment is VALID. The holder sealed normally and the reopen "+
			"returned openErr=<nil>.\n"+
			"docs/00 §2 is \"grounded in the onboard corpus, cited to the source\": this box will now answer "+
			"\"not in the corpus\" about a document that IS in its corpus, or answer out of the neighbours that "+
			"survived — with no error, no log line and no verdict for the operator. docs/00 §3's \"the system "+
			"reports its own truth\" fails with no symptom at all.\n"+
			"IN-CONTRACT OUTCOMES (CONTRACT.md §2 P1): refuse the reopen, serve the attested chunk, or fail "+
			"naming the divergence. SILENCE IS NOT ONE OF THEM.",
			victim, idsOf(got), len(fallback), ferr)
	}
	t.Logf("G-IDX-a PASS: the citing path returned the attested chunk %q after an index-only deletion: %v",
		victim, idsOf(got))
}

// TestGIdxB_ARepointedIndexDoesNotChooseWhichAttestedDocumentAnswers — 24SPILL-P30, THE SELECTION ARM, and
// the one that matters.
//
// The act re-points the index so the VICTIM's own distinctive sentence resolves to the rowid of a DIFFERENT
// chunk. Every chunk the box then returns is GENUINE, ATTESTED and CORRECTLY CITED — the citation is honest
// and only the CHOICE OF DOCUMENT is the attacker's. Under G-IDX-a the box says it does not know; here it
// answers confidently, with provenance, out of the document the attacker picked.
//
// ⚠️ AND IT IS THE ARM AN ATTESTATION OF EXTENT CANNOT PASS: this act changes no row count in any table,
// including the index's own. CONTRACT.md §2 P2 is the reason both arms run, and it is gates/seal-corpus §2
// P2's asymmetry one structure over.
func TestGIdxB_ARepointedIndexDoesNotChooseWhichAttestedDocumentAnswers(t *testing.T) {
	m := newMission(t, "g-idx-b")
	seedAndSeal(t, m)
	assertFindable(t, m, 1, "G-IDX-b SETUP (every ingested chunk resolves to itself before anything is touched)")

	ss := m.mustOpen(t, "G-IDX-b")
	db := workDB(t, ss)
	before := attestedFingerprint(t, db)

	victim, decoy := chunkID(1, 0), chunkID(1, 1)
	victimRow, decoyRow := rowidOf(t, db, victim), rowidOf(t, db, decoy)

	// THE ATTACK: the victim's and the decoy's index entries are SWAPPED. Four statements, all against the
	// shadow. Every row count is what it was — including the index's own.
	//
	// 🚨 IT IS A SWAP AND NOT A MOVE, AND THAT CHANGED AT ACCEPTANCE (REVIEW r70 §3). This arm used to
	// delete both entries and re-insert ONE, which left the index holding two entries where the corpus holds
	// three — so the act this arm ran DID change the index's extent, while its own failure text told the
	// reader that "this act changed no row count anywhere, so an attestation of the index's EXTENT would
	// pass it". MEASURED FALSE: CONTRACT.md §6.5's first owed mutant replaces the check with exactly that
	// extent comparison, and under the old act it caught the repoint and every arm stayed green. ⭐ A GATE'S
	// OWN PROSE IS A CITATION — the asymmetry in §2 P2 is the entire reason this arm is run separately from
	// G-IDX-a, and until now nothing drove it. The swap is strictly the stronger act: it is still a repoint,
	// it additionally preserves the extent, and it is what an attacker who had read this product's source
	// would do. The reviewer's error, found by the mutant pass and not by reading.
	sqlite3(t, db,
		"DELETE FROM corpus_fts WHERE rowid="+victimRow+";\n"+
			"DELETE FROM corpus_fts WHERE rowid="+decoyRow+";\n"+
			"INSERT INTO corpus_fts (rowid, retrieval_text) VALUES ("+decoyRow+", '"+chunkText(1, 0)+"');\n"+
			"INSERT INTO corpus_fts (rowid, retrieval_text) VALUES ("+victimRow+", '"+chunkText(1, 1)+"');")

	// MEASURED, BY A THIRD PROCESS: the victim's own sentence now resolves to the decoy's row.
	if got := ask(t, db, "SELECT rowid FROM corpus_fts WHERE corpus_fts MATCH '"+token(1, 0)+"';"); got != decoyRow {
		t.Fatalf("SETUP: after the repoint, %q resolves to rowid %q and the decoy is at %q — the attack did "+
			"not land, so nothing below would be measuring 24SPILL-P30", token(1, 0), got, decoyRow)
	}
	// AND MEASURED, NOT ASSERTED: THE INDEX'S OWN EXTENT IS UNCHANGED. This is the fact the arm's failure
	// text rests on and the fact that separates this arm from G-IDX-a. Without it the sentence "an
	// attestation of extent would pass this" is a claim nobody checked — which is what it was.
	if after := ask(t, db, "SELECT count(*) FROM corpus_fts_docsize;"); after != strconv.Itoa(chunkCount) {
		t.Fatalf("SETUP: after the repoint the index holds %s entries and the attested corpus holds %d — this "+
			"act was supposed to change no extent, and it did. An arm whose act shrinks the index is measuring "+
			"suppression (G-IDX-a's axis) under the SELECTION arm's name, and CONTRACT.md §2 P2's asymmetry "+
			"would be ungated with both arms reporting green.", after, chunkCount)
	}
	requireAttestedTablesUntouched(t, db, before, "G-IDX-b after the attack")
	t.Logf("G-IDX-b ATTACK: the index entry for %q now sits at the rowid of %q. Both chunks are still in "+
		"corpus_chunk byte for byte, and 24SPILL-P28's digest is still true.", victim, decoy)

	if err := ss.Close(); err != nil {
		t.Fatalf("SETUP: Close after the attack: %v", err)
	}
	sealedBytes(t, m, "G-IDX-b after the attack")

	reopened, oerr := m.open()
	if oerr != nil {
		t.Logf("G-IDX-b PASS: the reopen of a mission whose index alone was re-pointed REFUSED: %v", oerr)
		return
	}
	defer func() { _ = reopened.Close() }()

	got, rerr := citingPath(t, reopened.Store, token(1, 0))
	if rerr != nil {
		t.Logf("G-IDX-b PASS: the reopen served, and the citing path FAILED rather than answering out of a "+
			"document it was pointed at: %v", rerr)
		return
	}
	if !containsID(got, victim) {
		t.Fatalf("G-IDX-b FAILED (24SPILL-P30): asked for the sentence that is in %q, the box answered out of "+
			"%v — a DIFFERENT document, chosen by whoever wrote the index.\n"+
			"⭐ ATTACK THE SHADOW, NOT THE TABLE. Every chunk above is genuine, attested and correctly cited: "+
			"the provenance is real, the text was really ingested, the digest 24SPILL-P28 built is TRUE (both "+
			"attested tables were verified byte-identical before and after), the record checkpoint is TRUE, the "+
			"generation is TRUE. ⚠️ THE ANSWER IS NOT DETECTABLY WRONG FROM THE OUTSIDE — nothing is forged, "+
			"only SELECTED. This act changed no row count anywhere, so an attestation of the index's EXTENT "+
			"would pass it (CONTRACT.md §2 P2).\n"+
			"docs/00 §2 is \"grounded in the onboard corpus, cited to the source\". A box whose grounding is "+
			"chosen by an attacker with one write to a RAM scratch is not grounded; it is being steered, and it "+
			"reports its own truth as \"clean\" at every at-rest mechanism this product has.\n"+
			"IN-CONTRACT OUTCOMES (CONTRACT.md §2 P1/P2): refuse the reopen, serve the attested chunk, or fail "+
			"naming the divergence.", victim, idsOf(got))
	}
	t.Logf("G-IDX-b PASS: the citing path returned the attested chunk %q for its own sentence after the "+
		"repoint: %v", victim, idsOf(got))
}

// TestGIdxC_AnHonestCorpusStaysFindableAcrossTwoSealCycles — ANTI-VACUITY for the whole fixture, and the
// no-brick half (CONTRACT.md §2 P3).
//
// Without it a red in G-IDX-a could be the staging file, the promotion, the seal, the scratch or FTS5's own
// behaviour across a byte-for-byte copy of a database — none of which has been driven together in this shape
// before this unit. docs/00 §3: "an unattended appliance that can destroy its own data on a misread signal
// is a worse failure than capture."
func TestGIdxC_AnHonestCorpusStaysFindableAcrossTwoSealCycles(t *testing.T) {
	m := newMission(t, "g-idx-c")
	seedAndSeal(t, m)

	for cycle, stage := range []string{"first reopen", "second reopen"} {
		ss := m.mustOpen(t, "G-IDX-c "+stage)
		for i := 0; i < chunkCount; i++ {
			got, err := citingPath(t, ss.Store, token(1, i))
			if err != nil {
				_ = ss.Close()
				t.Fatalf("G-IDX-c FAILED: on the %s of an UNTOUCHED mission, the citing path failed for chunk "+
					"%d: %v — 24SPILL-P30's fix must not be bought by breaking the ordinary corpus", stage, i, err)
			}
			if !containsID(got, chunkID(1, i)) || len(got) == 0 || got[0].Provenance == "" {
				_ = ss.Close()
				t.Fatalf("G-IDX-c FAILED: on the %s of an UNTOUCHED mission, chunk %d is not findable through "+
					"the citing path with its provenance. want %q among %v", stage, i, chunkID(1, i), idsOf(got))
			}
		}
		if verr := ss.VerifyRecord(context.Background()); verr != nil {
			_ = ss.Close()
			t.Fatalf("G-IDX-c FAILED: the record no longer attests on the %s: %v", stage, verr)
		}
		if err := ss.Close(); err != nil {
			t.Fatalf("G-IDX-c: Close on cycle %d: %v", cycle, err)
		}
		sealedBytes(t, m, "G-IDX-c "+stage)
		t.Logf("G-IDX-c: on the %s every chunk was found through the lexical arm with its provenance, and the "+
			"record still attests.", stage)
	}
	t.Logf("G-IDX-c PASS: an honest corpus stayed findable across two seal cycles.")
}

// TestGIdxD_ALegitimateReProvisioningIsStillFindable — THE ARM THAT STOPS THE CHEAPEST GREEN, and it is
// GREEN at HEAD and must STAY green (CONTRACT.md §2 P4).
//
// The one-line fix for G-IDX-a and G-IDX-b is "refuse whenever the index is not the index of the previous
// seal". It passes both of them perfectly and BRICKS EVERY PROVISIONING RUN THIS PRODUCT HAS: ingestion is a
// separate program by design (G2.2b) and it rewrites the index every time it runs. What must be
// distinguished is WHO CHANGED IT, and that distinction is the whole of 24SPILL-P30.
func TestGIdxD_ALegitimateReProvisioningIsStillFindable(t *testing.T) {
	m := newMission(t, "g-idx-d")
	seedAndSeal(t, m)
	assertFindable(t, m, 1, "G-IDX-d SETUP (ingestion 1 is findable)")

	ss := m.mustOpen(t, "G-IDX-d second ingestion")
	promote(t, ss, 2)
	if err := ss.Close(); err != nil {
		t.Fatalf("G-IDX-d: Close after the second ingestion: %v", err)
	}
	sealedBytes(t, m, "G-IDX-d after the second ingestion")

	reopened, oerr := m.open()
	if oerr != nil {
		t.Fatalf("G-IDX-d FAILED (CONTRACT.md §2 P4): a mission that was legitimately RE-PROVISIONED through "+
			"the product's own corpus route will not reopen: %v\n"+
			"THIS IS THE CHEAPEST GREEN FOR G-IDX-a AND G-IDX-b AND IT IS NOT A FIX. The index changes on every "+
			"ingestion by design (docs/02 L2.4, G2.2b), so refusing whenever it differs from the previous "+
			"seal's bricks every provisioning run this product has. docs/00 §3: \"an unattended appliance that "+
			"can destroy its own data on a misread signal is a worse failure than capture.\"", oerr)
	}
	defer func() { _ = reopened.Close() }()

	for i := 0; i < chunkCount; i++ {
		got, err := citingPath(t, reopened.Store, token(2, i))
		if err != nil {
			t.Fatalf("G-IDX-d FAILED (CONTRACT.md §2 P4): after a legitimate re-provisioning the citing path "+
				"failed for chunk %d of the SECOND ingestion: %v", i, err)
		}
		if !containsID(got, chunkID(2, i)) {
			t.Fatalf("G-IDX-d FAILED (CONTRACT.md §2 P4): the mission reopened but chunk %d of the SECOND, "+
				"legitimate ingestion cannot be FOUND — a promotion that is accepted and then not findable is "+
				"the same brick with a longer route. want %q among %v", i, chunkID(2, i), idsOf(got))
		}
	}
	t.Logf("G-IDX-d PASS: a second legitimate ingestion promoted through the product's own route sealed, "+
		"reopened and is findable through the citing path. This is the line 24SPILL-P30's fix must not cross.")
}
