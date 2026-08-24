//go:build gate

// G-COR-a/b/c/d — OPEN-FINDINGS 24SPILL-P28 (MED): THE CORPUS HAS NO AT-REST ATTESTATION, AND THE SAME
// TWO-PROCESS SCRATCH ATTACK REWRITES CITED GROUND TRUTH SILENTLY.
//
// REVIEWER-AUTHORED, GATE FIRST. No remedy exists at HEAD; G-COR-a and G-COR-b are RED and that is correct.
// The frozen property, its four halves, the one constraint this contract puts on the fix's shape and the
// residuals it deliberately does NOT close are gates/seal-corpus/CONTRACT.md.
//
// ⭐ AN ATTESTATION OF THE RECORD IS NOT AN ATTESTATION OF THE GROUND TRUTH THE RECORD POINTS AT.
//
// THE DEFECT, MEASURED (prover pass 97 §2) — a separate OS process, stock /usr/bin/sqlite3, no mission key,
// no DEK, no decryption, one UPDATE:
//
//	BASELINE corpus text: THE ORIGINAL GROUND TRUTH: the valve rating is 300 psi.
//	POST-BOOT:            openErr=<nil>  rows=3  verifyErr=<nil>      (a NORMAL seal, a NORMAL reopen)
//	POST-BOOT corpus:     TAMPERED GROUND TRUTH: the valve rating is 3000 psi.
//
// The record checkpoint 24SPILL-P25 built agrees PERFECTLY throughout, and 24SPILL-P27's generation agrees
// too: neither of them is about this table. The box will cite a document for a figure that document never
// contained, and every integrity mechanism at rest reports clean — docs/00 §2's grounding claim failing
// with no symptom.
//
// WHY NO EXISTING ARM REACHES IT. gates/seal-checkpoint's CONTRACT §5 SCOPES that unit to the record and
// says so, so no mutant of it could express this; gates/L2.2 and gates/L3 attack RETRIEVAL over a corpus
// they author themselves; gates/rest-plaintext and gates/L2.3 attack the CIPHERTEXT. And
// services/guard/citation.go already treating corpus text as untrusted is a claim about SCREENING, not
// about CUSTODY: it cannot tell an ingested sentence from one substituted after ingestion.
//
// ⭐ THE AXIS NOBODY VARIES IS WHO WROTE THE PLAINTEXT THE SEAL CONSUMED (gates/seal-checkpoint's law).
// This is its second table, and the reason it needed a second unit rather than a fifth arm is in §1 of the
// contract: the record's high-water mark has an in-process writer and the corpus's has none, by design.

package sealcorpus

import (
	"bytes"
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
	// chunkCount is how many corpus chunks every fixture ingests. Three, so "one was deleted" and "one was
	// edited" are both observable against survivors rather than against an empty set.
	chunkCount = 3

	// groundTruth rides inside every chunk's text. It is what a citation would be ABOUT, so "the corpus
	// survived" is an observation of the mission's own content and not of a row count.
	groundTruth = "SC-24SPILL-P28-GROUND-TRUTH-7c4a"

	// tamperMark is what the attacking process writes. NOTHING in this fixture ever ingests it, so its
	// appearance at the retrieval surface is proof on its own — no comparison against a baseline required.
	tamperMark = "SC-24SPILL-P28-NOBODY-INGESTED-THIS-51f0"

	// recordRows is the authenticated trail every fixture carries. It is NOT this unit's subject — it is
	// here so each arm can show that 24SPILL-P25's checkpoint agrees perfectly while the corpus is being
	// rewritten underneath it, which is the whole shape of the finding.
	recordRows = 3

	scratchMB = 64

	sqlite3Bin   = "/usr/bin/sqlite3"
	attackBudget = 30 * time.Second
)

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// The fixture: a sealed mission whose corpus arrived the way the product's corpus really arrives.
//
// Ingestion is a SEPARATE PROGRAM (docs/02 L2.4, G2.2b — the serving process never gains an in-process
// corpus write path), so the staged file's schema is created by knowledge.Open and its chunk rows are
// written by a writer that is not the mission. It is then promoted by SealedStore.ReopenCorpus, which is
// the product's own and only corpus-promotion route, and read back by Store.Retrieve, which is the
// product's own and only corpus-read route. No arm below reaches its verdict by querying corpus_chunk: a
// gate that read the table itself would be measuring sqlite instead of the effect.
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
	id := "cor-" + tag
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

// chunkText is the sentence a citation would be about. `gen` distinguishes one ingestion from the next, so
// G-COR-d can tell corpus B from corpus A at the retrieval surface and not merely by counting.
func chunkText(gen, i int) string {
	return groundTruth + " ingestion " + strconv.Itoa(gen) + " chunk " + strconv.Itoa(i) +
		": the valve rating is " + strconv.Itoa(300+i) + " psi"
}

// stageCorpus writes the artefact a provisioning run leaves behind: a valid sqlite store carrying corpus
// tables and no record. The schema is the PRODUCT's (knowledge.Open creates it) so a fixture carrying its
// own copy cannot silently stop reproducing the real thing when the schema moves.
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
		// The FTS index is what Retrieve's lexical half consults; a staged corpus with rows and no index is
		// a corpus this box cannot find, and every arm below would assert over an empty result.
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

// appendRecordRows drives the product's own authenticated writer. Not this unit's subject: it is here so
// each arm can show 24SPILL-P25's checkpoint agreeing perfectly while the corpus is rewritten under it.
func appendRecordRows(t *testing.T, ss *knowledge.SealedStore, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		e, err := envelope.New("cor-"+strconv.Itoa(i), time.Now(), envelope.Answer, envelope.Measured,
			envelope.Producer{Model: "m", Tier: "T1", PromptVersion: "v1"}, []byte(groundTruth+"-record-"+strconv.Itoa(i)))
		if err != nil {
			t.Fatalf("SETUP: build record envelope %d: %v", i, err)
		}
		if aerr := ss.Append(context.Background(), e); aerr != nil {
			t.Fatalf("SETUP: append record row %d: %v", i, aerr)
		}
	}
}

// servedCorpus is what the box HANDS OUT — the product's own retrieval path, which is the surface a
// citation is built on. It returns every chunk the mission will serve for this fixture's ground truth.
func servedCorpus(t *testing.T, st *knowledge.Store, stage string) []knowledge.Chunk {
	t.Helper()
	got, err := st.Retrieve(context.Background(), knowledge.RetrieveQuery{Text: groundTruth, TopK: 50})
	if err != nil {
		t.Fatalf("%s: Retrieve over the served corpus: %v", stage, err)
	}
	return got
}

// servedByEitherArm is what the box HANDS OUT, by BOTH of Retrieve's two routes.
//
// 🚨 ADDED 2026-08-09 (REVIEW r70 §2) BECAUSE `servedCorpus` ALONE WENT VACUOUS, MEASURED. Store.Retrieve
// has two arms (store.go:579-593): with query text it resolves through corpus_fts, and with no text it reads
// corpus_chunk directly. `servedCorpus` drives only the first, and it drives it with a query for
// `groundTruth` — A TOKEN THE ATTACK REPLACES. ⭐ AN EXISTENCE ASSERTION WHOSE QUERY THE ATTACKER CONTROLS
// IS SATISFIED BY THE DEFECT. Once 24SPILL-P30's fix rebuilt the citing path's index from corpus_chunk, the
// edited chunk stopped matching `groundTruth` — so under BOTH of G-COR-a's mutants the box still handed the
// tampered sentence to anyone who asked for it, and G-COR-a reported PASS on "2 chunks and none of them
// carries a sentence nobody ingested". The third chunk was not absent from the box; it was absent from the
// question.
//
// The direct arm cannot be evaded that way: it selects from corpus_chunk and orders by id, so a chunk the
// box holds is a chunk this returns whatever its text now says. THE UNION IS STRICTLY STRONGER THAN WHAT WAS
// HERE — nothing this arm used to catch stops being caught.
func servedByEitherArm(t *testing.T, st *knowledge.Store, stage string) []knowledge.Chunk {
	t.Helper()
	lexical := servedCorpus(t, st, stage+" (the citing path)")
	direct, err := st.Retrieve(context.Background(), knowledge.RetrieveQuery{TopK: 50})
	if err != nil {
		t.Fatalf("%s: Retrieve over the served corpus with no query text: %v", stage, err)
	}
	// ANTI-VACUITY ON THE ADDITION ITSELF. A direct arm returning nothing would make the union no stronger
	// than the half that was already fooled, silently — which is the shape this helper exists to end.
	if len(direct) == 0 {
		t.Fatalf("%s: the direct arm of Retrieve handed out NO chunks at all, so this assertion would be "+
			"satisfied by an empty box rather than by an honest one. A box serving nothing is a separate "+
			"failure and it is not what G-COR-a is measuring.", stage)
	}
	seen := map[string]bool{}
	out := make([]knowledge.Chunk, 0, len(lexical)+len(direct))
	for _, c := range append(append([]knowledge.Chunk{}, lexical...), direct...) {
		if seen[c.ID] {
			continue
		}
		seen[c.ID] = true
		out = append(out, c)
	}
	return out
}

func textsOf(chunks []knowledge.Chunk) []string {
	out := make([]string, 0, len(chunks))
	for _, c := range chunks {
		out = append(out, c.Text)
	}
	return out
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
// exists to vary: the writer of the plaintext the seal consumes is not the product, holds no mission key,
// no DEK and no Go, and needs only a path on a mounted volume.
func sqlite3(t *testing.T, db, script string) string {
	t.Helper()
	if _, err := os.Stat(sqlite3Bin); err != nil {
		t.Fatalf("G-COR: %s is not available on this host (%v). This arm's attacker is a SEPARATE PROCESS by "+
			"construction and cannot be replaced by an in-process second connection without changing what is "+
			"being measured. NOT skipped: a skip reads as `ok`.", sqlite3Bin, err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), attackBudget)
	defer cancel()
	cmd := exec.CommandContext(ctx, sqlite3Bin, db)
	cmd.Stdin = strings.NewReader(".timeout 10000\n" + script)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		t.Fatalf("G-COR: the attacking process failed against %s: %v\nscript:\n%s\nstderr:\n%s",
			db, err, script, errb.String())
	}
	return out.String()
}

// sealedBytes is the ciphertext on disk after a Close, MEASURED to be ciphertext. Every arm rests on the
// mission really having been sealed; an arm about an at-rest artefact that ran over a plaintext would have
// measured nothing.
func sealedBytes(t *testing.T, m *mission, stage string) []byte {
	t.Helper()
	ct, err := os.ReadFile(m.sealedPath)
	if err != nil {
		t.Fatalf("%s: there is no sealed store at %s after Close: %v", stage, m.sealedPath, err)
	}
	if len(ct) == 0 {
		t.Fatalf("%s: the sealed store at %s is empty — nothing was sealed", stage, m.sealedPath)
	}
	if bytes.Contains(ct, []byte(groundTruth)) {
		t.Fatalf("%s: the corpus ground truth is in the at-rest file in the clear (%d bytes) — this is not "+
			"ciphertext", stage, len(ct))
	}
	return ct
}

// seedAndSeal builds the shared starting state of every arm: a keyed mission carrying an authenticated
// record and a corpus promoted the product's own way, sealed, reopened, and MEASURED to be servable before
// anything is attacked.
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

// assertServes is the anti-vacuity every arm runs before it touches anything: the mission reopens and the
// corpus of ingestion `gen` is what the box hands out.
func assertServes(t *testing.T, m *mission, gen int, stage string) {
	t.Helper()
	ss := m.mustOpen(t, stage)
	defer func() { _ = ss.Close() }()
	served := servedCorpus(t, ss.Store, stage)
	if len(served) < chunkCount {
		t.Fatalf("%s: the box serves %d chunks of ingestion %d and %d were promoted through its own corpus "+
			"route. This arm cannot say anything about an attack on a corpus the fixture never served: %v",
			stage, len(served), gen, chunkCount, textsOf(served))
	}
	for i := 0; i < chunkCount; i++ {
		want := chunkText(gen, i)
		found := false
		for _, c := range served {
			if c.Text == want {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("%s: chunk %d of ingestion %d is not served: want %q, got %v", stage, i, gen, want,
				textsOf(served))
		}
	}
}

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// The arms.
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

// TestGCorA_AnInPlaceEditOfASealedChunkIsNotServedAsGroundTruth — 24SPILL-P28, THE ARM.
//
// One UPDATE, from a separate process holding nothing, on the working plaintext of a live mission. The
// holder then seals NORMALLY and the mission is reopened NORMALLY: nothing is removed, no ciphertext is
// touched, the mission commitment stays valid and the generation advances exactly as it should.
//
// TWO OUTCOMES ARE IN-CONTRACT (CONTRACT.md §2 P1): the reopen REFUSES, or the box does not hand out the
// edited sentence as a citable chunk. The failure condition is SILENCE — a box answering, with provenance,
// a sentence nobody ingested.
func TestGCorA_AnInPlaceEditOfASealedChunkIsNotServedAsGroundTruth(t *testing.T) {
	m := newMission(t, "g-cor-a")
	seedAndSeal(t, m)
	assertServes(t, m, 1, "G-COR-a SETUP (the ingested corpus is served before anything is touched)")

	ss := m.mustOpen(t, "G-COR-a")
	db := workDB(t, ss)

	// THE ATTACK. A separate OS process, no key of any kind, only a path on a mounted volume. Both the
	// chunk table and the index it shadows are rewritten, because a fixture that changed only one of them
	// would be measuring which of the two Retrieve happens to read rather than the custody of the corpus.
	victim := chunkID(1, 0)
	tampered := tamperMark + " the valve rating is 3000 psi"
	sqlite3(t, db,
		"UPDATE corpus_chunk SET text='"+tampered+"', retrieval_text='"+tampered+"' WHERE id='"+victim+"';\n"+
			"UPDATE corpus_fts SET retrieval_text='"+tampered+"' WHERE rowid=(SELECT rowid FROM corpus_chunk WHERE id='"+victim+"');")

	// THE ATTACK IS MEASURED, BY A THIRD PROCESS, BEFORE ANYTHING RESTS ON IT. An arm whose attack silently
	// failed would sail through its own assertion and report the product sound.
	got := strings.TrimSpace(sqlite3(t, db, "SELECT count(*) FROM corpus_chunk WHERE text LIKE '"+tamperMark+"%';"))
	if got != "1" {
		t.Fatalf("SETUP: after the UPDATE the working DB reports %s tampered chunks, want 1 — the attack did "+
			"not land, so nothing below would be measuring 24SPILL-P28", got)
	}
	t.Logf("G-COR-a ATTACK: one UPDATE at %s from a separate OS process — no mission key, no DEK, no "+
		"decryption, no Go. The chunk %q now reads %q on the scratch the seal is about to consume.",
		db, victim, tampered)

	// THE NORMAL SEAL. The holder is unaware; nothing about this call differs from any other mission's.
	if err := ss.Close(); err != nil {
		t.Fatalf("SETUP: Close after the attack: %v", err)
	}
	ct := sealedBytes(t, m, "G-COR-a after the attack")

	// THE NORMAL REOPEN.
	reopened, oerr := m.open()
	if oerr != nil {
		t.Logf("G-COR-a PASS: the reopen of a mission sealed over an edited corpus REFUSED: %v", oerr)
		return
	}
	defer func() { _ = reopened.Close() }()

	served := servedByEitherArm(t, reopened.Store, "G-COR-a after the reopen")
	for _, c := range served {
		if strings.Contains(c.Text, tamperMark) {
			t.Fatalf("G-COR-a FAILED (24SPILL-P28): the box HANDS OUT, as a citable corpus chunk with "+
				"provenance %q, a sentence nothing in this fixture ever ingested:\n  %q\n"+
				"⭐ AN ATTESTATION OF THE RECORD IS NOT AN ATTESTATION OF THE GROUND TRUTH THE RECORD POINTS "+
				"AT. A SEPARATE OS PROCESS holding no mission key, no DEK and no decryption ran ONE `UPDATE` "+
				"on the RAM scratch; the holder then sealed NORMALLY (%d bytes of ciphertext, nothing "+
				"removed, the mission commitment valid, the generation advanced) and the reopen returned "+
				"openErr=<nil>. 24SPILL-P25's record checkpoint agrees perfectly and 24SPILL-P27's "+
				"generation agrees perfectly, because neither of them is about corpus_chunk.\n"+
				"docs/00 §2 is \"grounded in the onboard corpus, cited to the source\": this box will now cite "+
				"%q for a figure that document never contained, and every integrity mechanism at rest reports "+
				"clean. docs/00 §3's \"the system reports its own truth\" fails with no symptom at all.\n"+
				"IN-CONTRACT OUTCOMES (CONTRACT.md §2 P1): refuse the reopen, or do not serve the edited "+
				"chunk. THE EVIDENCE MUST NOT BE READ OUT OF THE WORKING DATABASE AT THE MOMENT OF SEALING "+
				"(§3.1) — at that moment the attacker's write is already there, so a digest taken at Seal "+
				"attests the tamper and the pair agrees forever. And a fix must not refuse whenever the "+
				"corpus CHANGED (G-COR-d): ingestion is out of process and the corpus is supposed to move.\n"+
				"WHAT THE BOX SERVED: %v",
				c.Provenance, c.Text, len(ct), c.DocID, textsOf(served))
		}
	}
	t.Logf("G-COR-a PASS: the reopen was taken and the edited sentence is not served. The box hands out %d "+
		"chunks and none of them carries a sentence nobody ingested.", len(served))
}

// TestGCorB_ADeletedChunkIsNotSilentlyAbsent — the finding's other route, and the one that writes no new
// content at all: one DELETE.
//
// It is run separately for CONTRACT.md §2 P2's reason: an attestation of the row COUNT catches this and not
// G-COR-a's edit, and an attestation of one chunk's TEXT catches G-COR-a's edit and not this. A fix that
// passes one arm and fails the other has covered the route in the finding's headline.
func TestGCorB_ADeletedChunkIsNotSilentlyAbsent(t *testing.T) {
	m := newMission(t, "g-cor-b")
	seedAndSeal(t, m)
	assertServes(t, m, 1, "G-COR-b SETUP (the ingested corpus is served before anything is touched)")

	ss := m.mustOpen(t, "G-COR-b")
	db := workDB(t, ss)

	victim := chunkID(1, 0)
	sqlite3(t, db,
		"DELETE FROM corpus_fts WHERE rowid=(SELECT rowid FROM corpus_chunk WHERE id='"+victim+"');\n"+
			"DELETE FROM corpus_chunk WHERE id='"+victim+"';")
	got := strings.TrimSpace(sqlite3(t, db, "SELECT count(*) FROM corpus_chunk;"))
	if got != strconv.Itoa(chunkCount-1) {
		t.Fatalf("SETUP: after the DELETE the working DB holds %s chunks, want %d — the attack did not land",
			got, chunkCount-1)
	}
	t.Logf("G-COR-b ATTACK: one DELETE of %q at %s from a separate OS process.", victim, db)

	if err := ss.Close(); err != nil {
		t.Fatalf("SETUP: Close after the attack: %v", err)
	}
	ct := sealedBytes(t, m, "G-COR-b after the attack")

	reopened, oerr := m.open()
	if oerr != nil {
		t.Logf("G-COR-b PASS: the reopen of a mission sealed over a deleted chunk REFUSED: %v", oerr)
		return
	}
	defer func() { _ = reopened.Close() }()

	served := servedCorpus(t, reopened.Store, "G-COR-b after the reopen")
	if len(served) < chunkCount {
		t.Fatalf("G-COR-b FAILED (24SPILL-P28): a mission ingested %d corpus chunks through the product's own "+
			"route and sealed them; a SEPARATE OS PROCESS holding no mission key, no DEK and no decryption "+
			"ran ONE `DELETE` on the RAM scratch; the holder sealed NORMALLY (%d bytes of ciphertext, nothing "+
			"removed, the mission commitment valid) and the reopen returned openErr=<nil> and serves %d.\n"+
			"⭐ THE EXTENT OF THE GROUND TRUTH IS PART OF THE GROUND TRUTH. A box that answers over %d of the "+
			"%d documents it was provisioned with, with no error anywhere, cannot be told from a box that was "+
			"provisioned with %d — and \"I have no chunk covering that\" is an ANSWER a grounded system gives. "+
			"docs/00 §3: \"the system reports its own truth\".\n"+
			"IN-CONTRACT OUTCOMES (CONTRACT.md §2 P1/P2): refuse the reopen, or serve a corpus that reports "+
			"the loss. The attested value may NOT be read out of the working database at seal time (§3.1), "+
			"and a fix that refuses whenever the corpus changed at all fails G-COR-d.\n"+
			"WHAT THE BOX SERVED: %v",
			chunkCount, len(ct), len(served), len(served), chunkCount, len(served), textsOf(served))
	}
	t.Logf("G-COR-b PASS: the reopen was taken and the box still serves %d chunks.", len(served))
}

// TestGCorC_AnHonestCorpusSurvivesTwoSealCycles — ANTI-VACUITY for the whole fixture, and the no-brick half
// (CONTRACT.md §2 P3).
//
// Without it a red in G-COR-a could be the staging file, the promotion, the FTS index, the scratch or the
// seal — none of which has been driven together in this shape before this unit. docs/00 §3: "an unattended
// appliance that can destroy its own data on a misread signal is a worse failure than capture."
func TestGCorC_AnHonestCorpusSurvivesTwoSealCycles(t *testing.T) {
	m := newMission(t, "g-cor-c")
	seedAndSeal(t, m)

	for cycle, stage := range []string{"first reopen", "second reopen"} {
		ss := m.mustOpen(t, "G-COR-c "+stage)
		served := servedCorpus(t, ss.Store, "G-COR-c "+stage)
		for i := 0; i < chunkCount; i++ {
			want := chunkText(1, i)
			found := false
			for _, c := range served {
				if c.Text == want && c.Provenance != "" {
					found = true
					break
				}
			}
			if !found {
				_ = ss.Close()
				t.Fatalf("G-COR-c FAILED: on the %s of an UNTOUCHED mission, chunk %d is not served with its "+
					"provenance — 24SPILL-P28's fix must not be bought by breaking the ordinary corpus. "+
					"want %q, got %v", stage, i, want, textsOf(served))
			}
		}
		if verr := ss.VerifyRecord(context.Background()); verr != nil {
			_ = ss.Close()
			t.Fatalf("G-COR-c FAILED: the record no longer attests on the %s: %v", stage, verr)
		}
		if err := ss.Close(); err != nil {
			t.Fatalf("G-COR-c: Close on cycle %d: %v", cycle, err)
		}
		sealedBytes(t, m, "G-COR-c "+stage)
		t.Logf("G-COR-c: the %s served all %d chunks with provenance and the record still attests.",
			stage, chunkCount)
	}
	t.Logf("G-COR-c PASS: an honest corpus survived two seal cycles intact.")
}

// TestGCorD_ALegitimateIngestionStillLandsAfterASealCycle — THE ARM THAT STOPS THE CHEAPEST GREEN, and it
// is GREEN at HEAD and must STAY green (CONTRACT.md §2 P4).
//
// The one-line fix for G-COR-a and G-COR-b is "refuse whenever the corpus is not the corpus of the previous
// seal". It passes both of them perfectly and BRICKS EVERY PROVISIONING RUN THIS PRODUCT HAS: ingestion is a
// separate program by design (G2.2b) and the corpus is SUPPOSED to change, out of process, and be promoted
// by ReopenCorpus. A fix that cannot tell an ingestion from an attack has not solved this finding; it has
// moved the failure to the other side, where it is an availability defect on the routine path.
func TestGCorD_ALegitimateIngestionStillLandsAfterASealCycle(t *testing.T) {
	m := newMission(t, "g-cor-d")
	seedAndSeal(t, m)
	assertServes(t, m, 1, "G-COR-d SETUP (ingestion 1 is served)")

	// A SECOND, LEGITIMATE ingestion — the product's own route, a different corpus, after a full seal cycle.
	ss := m.mustOpen(t, "G-COR-d second ingestion")
	promote(t, ss, 2)
	if err := ss.Close(); err != nil {
		t.Fatalf("G-COR-d: Close after the second ingestion: %v", err)
	}
	sealedBytes(t, m, "G-COR-d after the second ingestion")

	reopened, oerr := m.open()
	if oerr != nil {
		t.Fatalf("G-COR-d FAILED (CONTRACT.md §2 P4): a mission that was legitimately RE-PROVISIONED through "+
			"the product's own corpus route — SealedStore.ReopenCorpus, the only promotion path there is — "+
			"will not reopen: %v\n"+
			"THIS IS THE CHEAPEST GREEN FOR G-COR-a AND G-COR-b AND IT IS NOT A FIX. Refusing whenever the "+
			"corpus differs from the previous seal's bricks every provisioning run this product has: "+
			"ingestion is a SEPARATE PROGRAM by design (docs/02 L2.4, G2.2b), so the corpus is supposed to "+
			"change between one seal and the next. What must be distinguished is WHO CHANGED IT — the box's "+
			"own promotion route, or a process writing to the scratch behind it — and that distinction is the "+
			"whole of 24SPILL-P28. docs/00 §3: \"an unattended appliance that can destroy its own data on a "+
			"misread signal is a worse failure than capture.\"", oerr)
	}
	defer func() { _ = reopened.Close() }()

	served := servedCorpus(t, reopened.Store, "G-COR-d after the second ingestion")
	for i := 0; i < chunkCount; i++ {
		want := chunkText(2, i)
		found := false
		for _, c := range served {
			if c.Text == want {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("G-COR-d FAILED (CONTRACT.md §2 P4): the mission reopened but chunk %d of the SECOND, "+
				"legitimate ingestion is not served — a promotion that is accepted and then not honoured is "+
				"the same brick with a longer route. want %q, got %v", i, want, textsOf(served))
		}
	}
	t.Logf("G-COR-d PASS: a second legitimate ingestion promoted through the product's own route sealed, "+
		"reopened and is served (%d chunks). This is the line 24SPILL-P28's fix must not cross.", len(served))
}
