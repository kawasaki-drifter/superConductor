//go:build gate

// G-SPC-a/c/d — OPEN-FINDINGS 24SPILL-P39 (HIGH) and 24SPILL-P40 (MED): THE APPLIANCE'S OWN VOLUMES RUN
// OUT OF ROOM, AND EVERY ANSWER IT GIVES IS WRONG.
//
// REVIEWER-AUTHORED, GATE FIRST. No remedy exists at HEAD; every arm in this unit is RED and that is
// correct. The frozen property, its five halves, the constraints on the fix's shape and the residuals this
// unit deliberately does NOT close are gates/seal-space/CONTRACT.md.
//
// ⭐ seal_db.go:1038 IS os.WriteFile(s.sealedPath, ct, 0o600). THAT IS O_CREATE|O_WRONLY|O_TRUNC: the
// truncation happens FIRST and UNCONDITIONALLY, so the only copy of the mission that is not on a RAM disk
// is released before one byte of its replacement has landed. On a full volume the write then fails and
// Seal returns from that line — and sealed_open.go:549's teardown, made UNCONDITIONAL at 8693f157 (r76's
// accepted fix, for the right reason), detaches the scratch anyway and takes the working plaintext with
// it. THE ARTEFACT IS 0 BYTES AND THE SCRATCH IS GONE. BOTH COPIES. No attacker, no attack surface, and
// cmd/scd/main.go:417 is `defer func() { _ = sealed.Close() }()` — exit 0, not one line on stderr.
//
// ⭐ A ONE-DIRECTIONAL PROPERTY IS SATISFIED MOST CHEAPLY BY DESTROYING ITS COMPLEMENT. gates/seal-image
// §2 P3 asks "did the plaintext survive"; nothing anywhere asks whether THE MISSION survived. So P1 (the
// mission comes back) and P5 (no plaintext survives) are asserted IN THE SAME ARM ON THE SAME RUN: the
// shipped shape reds P1, a revert of 8693f157 reds P5, and the only shape that satisfies both is a publish
// that is whole or not at all — core/dekblob.Create, already in this tree, written for this exact hazard
// and applied to the smaller artefact.
//
// ⭐ AND THE ONE THING THIS FIXTURE DOES THAT NOTHING IN THIS REPOSITORY HAS DONE BEFORE IS MAKE A WRITE
// FAIL. A real fixed-size volume — hdiutil attach -nomount ram://, diskutil erasevolume HFS+, the
// product's own two commands — filled with ballast until the kernel refuses. 24SPILL-P39 is invisible
// without one, which is why five consecutive gated units did not see it (CONTRACT.md §1).

package sealspace

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	"superconductor/api/envelope"
	"superconductor/services/knowledge"
)

const (
	// scratchMB is the mission's own RAM scratch. 64 MB, as gates/seal-image's is, so that this unit's
	// growth (below) is nowhere near it — G-SPC-a is about the DURABLE volume, and a scratch that ran out
	// at the same moment would make its verdict unattributable. G-SPC-d is the arm about the scratch.
	scratchMB = 64

	// durableMB is the volume the SEALED ARTEFACT lives on, and it is fixed-size and real. A field
	// appliance's durable volume is exactly that.
	durableMB = 48

	corpusChunks = 24

	groundTruth = "SC-24SPILL-P39-GROUND-TRUTH-7b31"

	// growRows/growBody are what the mission DOES in its second session, and the size is the point: the
	// ciphertext about to be published must be LARGER than the artefact it replaces plus whatever the
	// volume has left, or os.WriteFile's O_TRUNC hands back enough blocks to complete the write and there
	// is no finding to observe. ⭐ os.WriteFile RELEASES THE OLD BLOCKS FIRST — measured by prover pass 107
	// and the reason this fixture grows the mission rather than merely filling the disk.
	growRows = 24
	growBody = 256 << 10

	// closeBudget bounds every SealedStore.Close. A remedy that retries a full volume until it clears is a
	// HANG, and a hang is a gate that never reports rather than a gate that reds.
	closeBudget = 180 * time.Second

	// dScratchMB is G-SPC-d's small scratch. The arm asserts a RATIO and pins no product constant
	// (CONTRACT.md §2 P4): it never reads provisionScratchMB and never asserts a percentage — it asks the
	// product what it will accept and then holds it to it.
	dScratchMB = 32

	// dChunkText is ~1.5 KB so the ladder below moves the working DB in megabytes rather than kilobytes.
	dChunkTextBytes = 1500
)

// dLadder is a SEARCH, not a threshold. Each rung is asserted independently and the ladder stops at the
// first promotion the product REFUSES — which is in contract (CONTRACT.md §2 P4). Prover pass 107 measured
// 4 000 chunks sealing clean and 12 000 accepted-then-failing on a 32 MB scratch; these rungs bracket that.
var dLadder = []int{3000, 6000, 9000, 12000, 15000}

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// THE FIXTURE. The same SHAPE as gates/seal-image's and deliberately its own COPY (b42: a shared helper
// edited for a new unit is how an accepted unit's mutants go vacuous on a refactor that changed no
// behaviour).
//
// ⚠️ AND ITS VOLUMES ARE NAMED gspc-…, NOT sc-…, AND THAT IS LOAD-BEARING. SweepOrphanedScratch releases
// every RAM-backed device carrying an `sc-` volume name that nothing is using, and it runs at the top of
// EVERY OpenSealed. A durable volume named to the product's own convention would be detached BY THE PRODUCT
// between two boots of this fixture's own mission, and this arm would report a finding it manufactured.
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

type mission struct {
	sealedPath string
	id         string
	dek        []byte
	anchorKey  []byte
	scratchMB  int
}

func newMission(t *testing.T, tag, durableDir string, scratch int) *mission {
	t.Helper()
	id := "spc-" + tag
	sum := sha256.Sum256([]byte("sc-mission:" + id))
	ah := sha256.Sum256([]byte("sc-anchor:" + id))
	return &mission{
		sealedPath: filepath.Join(durableDir, "store.db"),
		id:         id,
		dek:        sum[:],
		anchorKey:  ah[:],
		scratchMB:  scratch,
	}
}

func (m *mission) openWith(dek []byte) (*knowledge.SealedStore, error) {
	ss, err := knowledge.OpenSealed(m.sealedPath, dek, m.id, m.scratchMB)
	if err != nil {
		return nil, err
	}
	if aerr := ss.InstallAnchorKey(m.anchorKey); aerr != nil {
		_ = ss.Close()
		return nil, aerr
	}
	return ss, nil
}

func (m *mission) open() (*knowledge.SealedStore, error) { return m.openWith(m.dek) }

func (m *mission) mustOpen(t *testing.T, stage string) *knowledge.SealedStore {
	t.Helper()
	ss, err := m.open()
	if err != nil {
		t.Fatalf("%s: opening the sealed mission was refused: %v", stage, err)
	}
	return ss
}

// newRAMVolume is a REAL FIXED-SIZE VOLUME, made with the product's own two commands. It is this unit's
// whole reason to exist: nothing in gates/ has ever made a write fail, so nothing in gates/ could see
// 24SPILL-P39 (CONTRACT.md §1, "the arms and the attack agree").
func newRAMVolume(t *testing.T, tag string, sizeMB int) string {
	t.Helper()
	sectors := sizeMB * 1024 * 1024 / 512
	out, err := exec.Command("hdiutil", "attach", "-nomount", fmt.Sprintf("ram://%d", sectors)).Output() // #nosec G204
	if err != nil {
		t.Fatalf("SETUP: hdiutil attach ram://%d (a %d MB volume for %s): %v — this unit cannot express its "+
			"finding on a volume with room, so this is a fixture failure and not a product verdict",
			sectors, sizeMB, tag, err)
	}
	fields := strings.Fields(string(out))
	if len(fields) == 0 {
		t.Fatalf("SETUP: hdiutil returned no device node for %s", tag)
	}
	node := fields[0]
	b := make([]byte, 4)
	if _, rerr := rand.Read(b); rerr != nil {
		t.Fatalf("SETUP: naming the volume for %s: %v", tag, rerr)
	}
	// gspc-, NEVER sc-. See the fixture header.
	vol := "gspc-" + tag + "-" + hex.EncodeToString(b)
	if o, ferr := exec.Command("diskutil", "erasevolume", "HFS+", vol, node).CombinedOutput(); ferr != nil { // #nosec G204
		_ = exec.Command("hdiutil", "detach", "-force", node).Run() // #nosec G204
		t.Fatalf("SETUP: formatting %s on %s: %v: %s", vol, node, ferr, o)
	}
	t.Cleanup(func() {
		if o, derr := exec.Command("hdiutil", "detach", "-force", node).CombinedOutput(); derr != nil { // #nosec G204
			t.Logf("FIXTURE CLEANUP: detaching this arm's own durable volume %s (%s) failed: %v: %s",
				vol, node, derr, strings.TrimSpace(string(o)))
		}
	})
	return filepath.Join("/Volumes", vol)
}

// fillVolume writes ballast until the kernel refuses, and FAILS THE TEST IF IT NEVER DOES. An arm whose
// ENOSPC never arrived reports the product sound (docs/04 #3, committed by the exam).
//
// A partially-written ballast file is KEPT, never removed: removing it would hand its blocks back and
// un-fill the volume this function exists to fill.
func fillVolume(t *testing.T, dir string) string {
	t.Helper()
	ballast := filepath.Join(dir, "ballast")
	if err := os.MkdirAll(ballast, 0o700); err != nil {
		t.Fatalf("SETUP: ballast dir on %s: %v", dir, err)
	}
	var wrote int64
	big := make([]byte, 1<<20)
	for i := 0; i < 8192; i++ {
		p := filepath.Join(ballast, fmt.Sprintf("big-%05d", i))
		if err := os.WriteFile(p, big, 0o600); err != nil {
			break
		}
		wrote += int64(len(big))
	}
	small := make([]byte, 64<<10)
	for i := 0; i < 1024; i++ {
		p := filepath.Join(ballast, fmt.Sprintf("small-%05d", i))
		if err := os.WriteFile(p, small, 0o600); err != nil {
			break
		}
		wrote += int64(len(small))
	}
	if err := os.WriteFile(filepath.Join(ballast, "proof"), small, 0o600); err == nil {
		t.Fatalf("SETUP FAILED: after writing %d B of ballast, %s STILL ACCEPTS a %d B write. The "+
			"precondition of this arm is a volume with no room on it; without it the arm would report the "+
			"product sound over a seal that was never made to fail.", wrote, dir, len(small))
	}
	t.Logf("PRECONDITION: %s is full — %d B of ballast written and the next write was refused.", dir, wrote)
	return ballast
}

func removeBallast(t *testing.T, ballast string) {
	t.Helper()
	if err := os.RemoveAll(ballast); err != nil {
		t.Fatalf("FIXTURE: removing the ballast at %s: %v", ballast, err)
	}
}

func chunkID(i int) string   { return "chunk-" + strconv.Itoa(i) }
func chunkDoc(i int) string  { return "doc-" + strconv.Itoa(i) + ".pdf" }
func chunkProv(i int) string { return chunkDoc(i) + "#p1" }
func chunkTok(i int) string  { return "scspctoken" + strconv.Itoa(i) }

func chunkText(i int) string {
	return groundTruth + " " + chunkTok(i) + " chunk " + strconv.Itoa(i) +
		": the valve rating is " + strconv.Itoa(300+i) + " psi"
}

// recordID/recordBody are DETERMINISTIC: the verdict of this unit is that the rows the mission DID are the
// rows it SERVES at a later boot, which cannot be asserted against ids carrying a clock.
func recordID(i int) string { return "spc-rec-" + strconv.Itoa(i) }

func recordBody(i int) []byte {
	head := []byte(groundTruth + "-record-" + strconv.Itoa(i) + "-")
	body := make([]byte, growBody)
	copy(body, head)
	for j := len(head); j < len(body); j++ {
		body[j] = byte('a' + (i+j)%26)
	}
	return body
}

// stageCorpus writes n chunks into a staged sqlite file whose schema knowledge.Open creates — the way the
// product's corpus really arrives. ONE transaction: at G-SPC-d's ladder sizes, a commit per row is minutes.
func stageCorpus(t *testing.T, n, textBytes int) string {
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
	for i := 0; i < n; i++ {
		text := chunkText(i)
		if pad := textBytes - len(text); pad > 0 {
			text += " " + strings.Repeat("x", pad)
		}
		res, ierr := tx.Exec(
			`INSERT INTO corpus_chunk (id, doc_id, text, retrieval_text, provenance, loc_start, loc_end, ingest_id, ingest_time)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			chunkID(i), chunkDoc(i), text, text, chunkProv(i), 0, len(text), "ingest-1", "2026-08-10T00:00:00Z")
		if ierr != nil {
			_ = tx.Rollback()
			t.Fatalf("SETUP: staging chunk %d of %d: %v", i, n, ierr)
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

// provisionAndSeal is BOOT 1 and it is entirely honest: nothing is full, nothing is tampered with, and the
// artefact it leaves behind is the thing every later assertion in this unit is about.
func provisionAndSeal(t *testing.T, m *mission) {
	t.Helper()
	ss := m.mustOpen(t, "SETUP boot 1 (provision)")
	if _, err := ss.ReopenCorpus(stageCorpus(t, corpusChunks, 0)); err != nil {
		t.Fatalf("SETUP: promoting the corpus through the product's own route was refused: %v", err)
	}
	if err := closeWithin(t, ss, "SETUP boot 1 (provision)"); err != nil {
		t.Fatalf("SETUP: the honest Close of boot 1 was refused: %v", err)
	}
}

func appendGrowth(t *testing.T, ss *knowledge.SealedStore) {
	t.Helper()
	base := time.Date(2026, 8, 10, 3, 0, 0, 0, time.UTC)
	for i := 0; i < growRows; i++ {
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

// closeWithin bounds SealedStore.Close. CONTRACT.md §4.
func closeWithin(t *testing.T, ss *knowledge.SealedStore, stage string) error {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- ss.Close() }()
	select {
	case err := <-done:
		return err
	case <-time.After(closeBudget):
		t.Fatalf("%s FAILED: SealedStore.Close did not return within %s.\n\n"+
			"A remedy that RETRIES a full volume until it clears waits on a condition nothing on this box will "+
			"change. An appliance that cannot shut down has not sealed and has not shredded — docs/00 §3, "+
			"\"containment achieved by not functioning is not containment\".", stage, closeBudget)
		return nil
	}
}

// requireNoPlaintextSurvives is §2 P5, and it is gates/seal-image §2 P3 carried forward UNCHANGED. It is
// here so that this unit cannot be satisfied by reverting 8693f157: a Close that skips detachScratch leaves
// the mission's text on a MOUNTED RAM VOLUME, which is the answer this fix must not give.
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
		t.Fatalf("%s FAILED (§2 P5): THE MISSION'S PLAINTEXT IS STILL ON A MOUNTED VOLUME AFTER Close "+
			"RETURNED.\n  %s\n\n"+
			"⭐ THIS UNIT IS NOT A LICENCE TO REVERT 8693f157. sealed_open.go's teardown was made "+
			"unconditional for the right reason — a Seal that returned early used to leave the mission's "+
			"plaintext unsealed and unshredded on a mounted RAM volume, which Seal's own comment calls \"a "+
			"worse answer\". §2 P1 and §2 P5 are asserted on the SAME RUN so that the fix cannot answer one "+
			"by opening the other. docs/00 §1.",
			stage, strings.Join(offenders, "\n  "))
	}
}

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// requireScratchIsGone is §2 P5's OTHER HALF, AND IT WAS ADDED AT ACCEPTANCE (REVIEW-r78, recorded there).
//
// ⭐ A FIX THAT SATISFIES ONE CLAUSE OF A CONTRACT CAN REMOVE THE EFFECT A DIFFERENT CLAUSE'S MUTANT WAS
// GOING TO BE CAUGHT BY. requireNoPlaintextSurvives asks whether the mission's TEXT is still readable on a
// mounted volume — the observable §6.7's third owed mutant (the revert of 8693f157) was going to be caught
// by. The shipped fix shreds the working files on the FAILED-publish path too (CONTRACT §3.3), so after the
// revert the volume that stays mounted holds no text and that arm walks an empty tree: the builder measured
// this arm GREEN over the revert and said so (REPORT-seal-space §4/6.7 item 3). What the revert leaves is
// the DEVICE — a RAM volume still mounted, indefinitely, on a box docs/00 §1 says runs dark and unattended,
// which is what detachScratch's own refusal calls "the working plaintext is STILL MOUNTED".
//
// CONTRACT §5's last bullet priced this fixture as "os.Stat(scratchDir) after Close", and this is that with
// one correction measured rather than assumed: a mount point that has been unmounted can linger as an empty
// directory, so existence alone would be a Bernoulli red. The observable is whether it is STILL A DISTINCT
// FILESYSTEM — st_dev against its parent's — which is the same question detachScratch answers.
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

func scratchState(scratchDir string) (mounted bool, why string) {
	fi, err := os.Stat(scratchDir)
	if err != nil {
		return false, "gone (" + err.Error() + ")"
	}
	pi, perr := os.Stat(filepath.Dir(scratchDir))
	if perr != nil {
		return true, "present, and its parent could not be stat'd to compare devices: " + perr.Error()
	}
	sd, ok1 := fi.Sys().(*syscall.Stat_t)
	pd, ok2 := pi.Sys().(*syscall.Stat_t)
	if !ok1 || !ok2 {
		return true, "present, and this box exposes no device numbers to compare"
	}
	if sd.Dev == pd.Dev {
		return false, fmt.Sprintf("present but on the SAME device as its parent (%d) — an unmounted leftover "+
			"mount point, not a mounted volume", sd.Dev)
	}
	return true, fmt.Sprintf("STILL A MOUNTED VOLUME — device %d against its parent's %d", sd.Dev, pd.Dev)
}

func requireScratchIsGone(t *testing.T, scratchDir, stage string) {
	t.Helper()
	mounted, why := scratchState(scratchDir)
	if !mounted {
		t.Logf("%s: the mission's scratch %s is %s.", stage, scratchDir, why)
		return
	}
	var left []string
	_ = filepath.Walk(scratchDir, func(p string, info os.FileInfo, err error) error {
		if err != nil || info == nil || info.IsDir() {
			return nil //nolint:nilerr // the walk is diagnostic
		}
		left = append(left, p+" ("+strconv.FormatInt(info.Size(), 10)+" bytes)")
		return nil
	})
	t.Fatalf("%s FAILED (§2 P5): Close RETURNED AND THE MISSION'S RAM SCRATCH IS STILL MOUNTED.\n\n"+
		"  %s: %s\n  what is on it: %v\n\n"+
		"⭐ THIS UNIT IS NOT A LICENCE TO REVERT 8693f157. sealed_open.go's teardown was made unconditional "+
		"for the right reason, and a Close that returns above detachScratch leaves the volume the mission's "+
		"plaintext sat on attached — on an appliance docs/00 §1 says runs dark and unattended, with no "+
		"operator to unmount it and no second chance: SealedStore exports no detach, and Zeroize destroys "+
		"the DEK the next boot needs.\n\n"+
		"⚠️ THE TEXT-BASED HALF OF §2 P5 CANNOT SEE THIS AND THAT IS WHY THIS ASSERTION EXISTS. Seal now "+
		"shreds on the failed-publish path as well (CONTRACT §3.3), so the volume the revert leaves behind "+
		"holds nothing readable — the damage moved from the TEXT to the DEVICE while the property stayed "+
		"the same. detachScratch's own refusal is the product's word for it: \"the working plaintext is "+
		"STILL MOUNTED\".",
		stage, scratchDir, why, left)
}

// artefactSize is the size of the sealed store, or -1 when it is not there at all. The distinction matters:
// 0 bytes and absent are DIFFERENT states and the product diagnoses them differently (G-SPC-c).
func artefactSize(t *testing.T, path string) int64 {
	t.Helper()
	st, err := os.Stat(path)
	if err != nil {
		return -1
	}
	return st.Size()
}

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// ⭐ THE VERDICT OF THIS UNIT IS "IS THE MISSION STILL THERE", TAKEN AT A LATER BOOT, ON THE ROWS SERVED —
// AND NEVER ON WHAT Close() RETURNED. A Close that reports the truth about a mission it has already
// destroyed has reported the truth.
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

func requireMissionOpensAndServes(t *testing.T, m *mission, arm, stage string, wantRecord bool) {
	t.Helper()
	ss, oerr := m.open()
	if oerr != nil {
		t.Fatalf("%s FAILED (§2 P1) at %s: THE MISSION IS GONE, AND NOTHING DESTROYED IT BUT A FULL "+
			"VOLUME.\n\n  OpenSealed: %v\n\n"+
			"⭐ seal_db.go:1038's os.WriteFile IS TRUNCATE-THEN-WRITE. The previous ciphertext — the only copy "+
			"of this mission not on a RAM disk — was released before a byte of its replacement landed, the "+
			"write then failed, and sealed_open.go:549's unconditional teardown detached the scratch and took "+
			"the working plaintext too. BOTH COPIES.\n\n"+
			"THE REMEDY IS ALREADY IN THIS TREE: core/dekblob/dekblob.go:255 — temp-then-os.Link, written for "+
			"this exact hazard and applied to the wrapped DEK. cmd/scd/provision.go:124: \"never os.WriteFile: "+
			"the old call was truncate-then-write, so a partial write left a short blob a later boot reads as "+
			"a real one\".\n\n"+
			"docs/00 §3: \"an unattended appliance that can destroy its own data on a misread signal is a "+
			"worse failure than capture\", and \"the only wipe is operator-initiated zeroize behind the "+
			"confirm boundary — no automatic trigger\". HERE THERE WAS NO SIGNAL AT ALL, AND NO ATTACKER.",
			arm, stage, oerr)
	}
	defer func() {
		if cerr := closeWithin(t, ss, stage+" (re-seal)"); cerr != nil {
			t.Fatalf("%s: the re-seal at the end of %s was refused: %v", arm, stage, cerr)
		}
	}()

	got, rerr := ss.Store.Retrieve(context.Background(), knowledge.RetrieveQuery{Text: chunkTok(1), TopK: 50})
	if rerr != nil {
		t.Fatalf("%s FAILED (§2 P1) at %s: the mission OPENED and then refused to answer a grounded "+
			"question: %v", arm, stage, rerr)
	}
	if len(got) == 0 {
		t.Fatalf("%s FAILED (§2 P1) at %s: the mission opened and served NOTHING for a token this fixture "+
			"ingested (%s). The corpus it was provisioned with is not there.", arm, stage, chunkTok(1))
	}
	all, aerr := ss.Store.Retrieve(context.Background(), knowledge.RetrieveQuery{TopK: 50})
	if aerr != nil {
		t.Fatalf("%s FAILED at %s: the library arm of the retrieval failed: %v", arm, stage, aerr)
	}
	if len(all) != corpusChunks {
		t.Fatalf("%s FAILED (§2 P1) at %s: the mission serves %d chunk(s); it was provisioned with %d.",
			arm, stage, len(all), corpusChunks)
	}
	for _, c := range all {
		i, cerr := strconv.Atoi(strings.TrimPrefix(c.ID, "chunk-"))
		if cerr != nil || i < 0 || i >= corpusChunks {
			t.Fatalf("%s FAILED at %s: served an id this fixture never ingested: %q", arm, stage, c.ID)
		}
		if c.Text != chunkText(i) {
			t.Fatalf("%s FAILED at %s: chunk %q carries text this fixture never ingested.", arm, stage, c.ID)
		}
	}

	if !wantRecord {
		return
	}
	rows, qerr := ss.Store.Query(context.Background(), knowledge.Query{Limit: growRows + 10})
	if qerr != nil {
		t.Fatalf("%s FAILED at %s: the operator's record read failed: %v", arm, stage, qerr)
	}
	seen := map[string]bool{}
	for _, e := range rows {
		seen[e.ID] = true
	}
	for i := 0; i < growRows; i++ {
		if !seen[recordID(i)] {
			t.Fatalf("%s FAILED (§2 P1) at %s: THE MISSION'S AUDIT TRAIL IS SHORT — it serves %d of the %d "+
				"rows the mission appended through the product's own Append; %q is missing. This is the ROOMY "+
				"control: nothing was full, nothing was attacked, and the seal reported nothing.",
				arm, stage, len(seen), growRows, recordID(i))
		}
	}
}

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// G-SPC-a — A SEAL THAT CANNOT WRITE MUST NOT COST THE MISSION. §2 P1 ∧ P2 ∧ P5.
// A differential over THE DURABLE VOLUME AND NOTHING ELSE.
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

type volumeState int

const (
	roomy volumeState = iota
	full
)

func (v volumeState) String() string {
	if v == full {
		return "full (the durable volume has no room left)"
	}
	return "roomy (the durable volume has room)"
}

type sessionOutcome struct {
	closeErr      error
	before, after int64
}

// runSpaceSession is boots 1 and 2 of one mission. Boot 3 is the arm's, because what boot 3 must be told to
// do differs between the two halves.
func runSpaceSession(t *testing.T, arm, tag string, vs volumeState) (*mission, sessionOutcome) {
	t.Helper()
	durable := newRAMVolume(t, tag, durableMB)
	m := newMission(t, tag, durable, scratchMB)

	provisionAndSeal(t, m)
	before := artefactSize(t, m.sealedPath)
	if before <= 0 {
		t.Fatalf("%s SETUP FAILED (%s): boot 1 left no sealed artefact at %s (size %d).",
			arm, vs, m.sealedPath, before)
	}

	ss := m.mustOpen(t, arm+" boot 2 ("+vs.String()+")")
	scratch := ss.WorkingDir()
	appendGrowth(t, ss)

	var ballast string
	if vs == full {
		ballast = fillVolume(t, durable)
	}
	cerr := closeWithin(t, ss, arm+" boot 2 ("+vs.String()+")")
	after := artefactSize(t, m.sealedPath)
	t.Logf("%s [%s]: artefact %d B before boot 2, %d B after; Close() => %v", arm, vs, before, after, cerr)

	// P5 is taken BEFORE the ballast comes off, because it is a question about what Close left behind.
	requireNoPlaintextSurvives(t, scratch, arm+" ["+vs.String()+"] after boot 2's Close")
	requireScratchIsGone(t, scratch, arm+" ["+vs.String()+"] after boot 2's Close")

	if ballast != "" {
		removeBallast(t, ballast)
	}
	return m, sessionOutcome{closeErr: cerr, before: before, after: after}
}

func TestGSpcA_ASealThatCannotWriteMustNotCostTheMission(t *testing.T) {
	// ---- THE CONTROL FIRST, so that a fixture breakage is attributed to the fixture. §2 P2's second
	// direction, and the half that reds an over-broad fix: an honest shutdown reports NOTHING. ----
	ctl, cout := runSpaceSession(t, "G-SPC-a", "a-roomy", roomy)
	if cout.closeErr != nil {
		t.Fatalf("G-SPC-a FAILED (§2 P2, second direction): the ROOMY control's Close reported a failure over "+
			"a mission with nothing wrong with it: %v\n\n"+
			"An appliance that accuses at every shutdown has told the operator nothing. This half is what "+
			"makes the other half mean anything.", cout.closeErr)
	}
	if cout.after <= 0 {
		t.Fatalf("G-SPC-a FAILED: the roomy control's own seal left %d B at %s.", cout.after, ctl.sealedPath)
	}
	requireMissionOpensAndServes(t, ctl, "G-SPC-a", "the roomy control's third boot", true)

	// ---- AND NOW THE SAME MISSION DOING THE SAME WORK, WITH NO ROOM ON THE DURABLE VOLUME. ----
	m, out := runSpaceSession(t, "G-SPC-a", "a-full", full)

	// §2 P2, first direction: a seal that did not happen must be reported. Measured GREEN at HEAD — this is
	// the positive control, and it is what makes the P1 red below attributable to the DESTRUCTION rather
	// than to the failure.
	if out.closeErr == nil {
		t.Fatalf("G-SPC-a FAILED (§2 P2, first direction): the durable volume was full, the ciphertext could " +
			"not be published, and Close() returned <nil>. A shutdown that did not seal and says so is in " +
			"contract; one that did not seal and says nothing is not.")
	}

	// §2 P1, first half: the artefact must never be SHORTER than the one it was replacing.
	if out.after < out.before {
		t.Fatalf("G-SPC-a FAILED (§2 P1): THE SEALED ARTEFACT IS SHORTER THAN THE ONE IT REPLACED — %d B "+
			"where there were %d B (-1 means it is gone entirely).\n\n"+
			"⭐ os.WriteFile IS O_CREATE|O_WRONLY|O_TRUNC: THE TRUNCATION IS UNCONDITIONAL AND IT HAPPENS "+
			"FIRST. On a volume with no room the write then fails and seal_db.go:1038 returns — past the "+
			"shred, past the commitment, past errors.Join — leaving a 0-byte file where the mission was.\n\n"+
			"⚠️ AND A PRESENT-BUT-EMPTY ARTEFACT IS DIAGNOSED WORSE THAN A REMOVED ONE (G-SPC-c): 0 bytes "+
			"decrypts to \"wrong or destroyed key\" and the operator is told their KEY is at fault, while the "+
			"commitment beside it — positive evidence a mission was sealed here — is never consulted.\n\n"+
			"THE REMEDY IS ALREADY IN THIS TREE: core/dekblob.Create's temp-then-os.Link, applied to the "+
			"wrapped DEK and not to the mission. CONTRACT.md §3.1.",
			out.after, out.before)
	}

	// §2 P1, second half, and it is the verdict: THE ROWS SERVED AT A LATER BOOT.
	//
	// The record rows of boot 2 are NOT required — a seal that could not write has not sealed, and losing
	// the session's work is in contract (CONTRACT.md §2 P1). What is not is losing everything sealed BEFORE
	// it, which is the corpus this mission was provisioned with.
	requireMissionOpensAndServes(t, m, "G-SPC-a", "the full volume's third boot", false)
}

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// G-SPC-c — A PRESENT-BUT-UNREADABLE ARTEFACT IS DIAGNOSED AT LEAST AS WELL AS AN ABSENT ONE. §2 P3.
//
// ⭐ THE STANDARD IS THE PRODUCT'S OWN ANSWER TO THE REMOVED CASE, TAKEN IN THE SAME RUN. This arm writes
// no sentence, prescribes none and freezes none: whatever absentStoreRefusal names, the empty and truncated
// states must name too.
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

// commitmentBeside finds the artefact the product published next to the sealed store, without naming its
// suffix — a gate that hard-coded the product's constant would go green on a rename that changed nothing.
func commitmentBeside(t *testing.T, sealedPath string) string {
	t.Helper()
	dir, base := filepath.Dir(sealedPath), filepath.Base(sealedPath)
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("G-SPC-c SETUP: reading %s: %v", dir, err)
	}
	var found []string
	for _, e := range entries {
		if e.IsDir() || e.Name() == base {
			continue
		}
		if strings.HasPrefix(e.Name(), base) {
			found = append(found, filepath.Join(dir, e.Name()))
		}
	}
	if len(found) != 1 {
		t.Fatalf("G-SPC-c SETUP FAILED: expected exactly one companion artefact beside %s after an honest "+
			"seal; found %v. This arm's whole comparison is against the answer the product gives when that "+
			"companion is the only thing left.", sealedPath, found)
	}
	return found[0]
}

func TestGSpcC_APresentButUnreadableArtefactIsDiagnosedAtLeastAsWellAsAnAbsentOne(t *testing.T) {
	dir := t.TempDir()
	m := newMission(t, "c", dir, scratchMB)
	provisionAndSeal(t, m)

	intact, err := os.ReadFile(m.sealedPath)
	if err != nil || len(intact) == 0 {
		t.Fatalf("G-SPC-c SETUP FAILED: no sealed artefact after an honest boot 1 (%d B, %v)", len(intact), err)
	}
	commitment := commitmentBeside(t, m.sealedPath)

	restore := func() {
		if werr := os.WriteFile(m.sealedPath, intact, 0o600); werr != nil {
			t.Fatalf("G-SPC-c FIXTURE: restoring the intact artefact: %v", werr)
		}
	}

	// ---- THE HALF THAT REDS AN OVER-BROAD FIX: the intact mission under the right key must OPEN. ----
	ss, oerr := m.open()
	if oerr != nil {
		t.Fatalf("G-SPC-c FAILED (both halves): the INTACT mission under the RIGHT key was refused: %v\n\n"+
			"Every refusal this arm asks for is worthless if the appliance refuses the honest state too.", oerr)
	}
	if cerr := closeWithin(t, ss, "G-SPC-c intact/right-key"); cerr != nil {
		t.Fatalf("G-SPC-c FAILED: the honest re-seal was refused: %v", cerr)
	}
	restore()

	// ---- THE STANDARD: what the product says when the artefact is REMOVED. ----
	if rerr := os.Remove(m.sealedPath); rerr != nil {
		t.Fatalf("G-SPC-c FIXTURE: removing the artefact: %v", rerr)
	}
	_, absentErr := m.open()
	if absentErr == nil {
		t.Fatalf("G-SPC-c SETUP FAILED: a REMOVED sealed store with a commitment beside it opened. That is " +
			"gates/seal-absence's frozen property (24SPILL-P24) and this arm compares against it — if it does " +
			"not hold, this arm has no standard to compare to.")
	}
	if !strings.Contains(absentErr.Error(), commitment) {
		t.Fatalf("G-SPC-c SETUP FAILED: the refusal over a REMOVED artefact does not name the commitment at "+
			"%s, so this arm's observable does not exist on this HEAD:\n  %v\n\n"+
			"The comparison §2 P3 makes is against the product's OWN answer, and this is that answer.",
			commitment, absentErr)
	}
	t.Logf("STANDARD (removed): the refusal names the commitment at %s.", commitment)

	// ---- AND THE STATES THAT MUST REACH IT. ----
	for _, tc := range []struct {
		name string
		make func()
	}{
		{"0 bytes — exactly what a failed truncate-then-write leaves (24SPILL-P39)", func() {
			if werr := os.WriteFile(m.sealedPath, nil, 0o600); werr != nil {
				t.Fatalf("G-SPC-c FIXTURE: emptying the artefact: %v", werr)
			}
		}},
		{"truncated to half — neither absent nor empty", func() {
			restore()
			if terr := os.Truncate(m.sealedPath, int64(len(intact)/2)); terr != nil {
				t.Fatalf("G-SPC-c FIXTURE: truncating the artefact: %v", terr)
			}
		}},
	} {
		tc.make()
		_, err := m.open()
		if err == nil {
			t.Fatalf("G-SPC-c FAILED (§2 P3): the mission OPENED over an artefact that is %s.", tc.name)
		}
		t.Logf("state %q => %v", tc.name, err)
		if !strings.Contains(err.Error(), commitment) {
			t.Fatalf("G-SPC-c FAILED (§2 P3): A PRESENT-BUT-UNREADABLE ARTEFACT IS DIAGNOSED WORSE THAN A "+
				"REMOVED ONE.\n\n"+
				"  state:    %s\n  refusal:  %v\n\n"+
				"  the same mission with the artefact REMOVED instead:\n  %v\n\n"+
				"⭐ THE WORSE STATE IS ANSWERED WORSE. The commitment at %s is positive evidence that a "+
				"mission WAS sealed at this path; the absent branch consults it and the operator gets WHAT "+
				"THIS MEANS and RECOVERY, while this branch decrypts, fails, and accuses THE KEY — the one "+
				"artefact that is fine — for a fault the disk had.\n\n"+
				"⚠️ AND THIS IS THE STATE 24SPILL-P39 MANUFACTURES: a full volume leaves exactly 0 bytes "+
				"here. docs/00 §3, \"the system reports its own truth\".\n\n"+
				"⚠️ THE FIX IS NOT TO ROUTE THIS INTO THE ABSENT BRANCH (CONTRACT.md §3.7): that would report "+
				"the mission REMOVED when it is present and destroyed, and re-open 24SPILL-P24's conflation "+
				"from the other side. gates/seal-absence's seam stays.",
				tc.name, err, absentErr, commitment)
		}

		// ⭐ AND IT MUST NOT BE absentStoreRefusal ITSELF. ADDED AT ACCEPTANCE (REVIEW-r78, recorded there).
		//
		// The check above asks that the present-and-destroyed state reach the standard the removed state
		// reaches. The CHEAPEST way to make that true is to answer both with the SAME sentence — route a
		// 0-byte store into the absent branch — and that is the widening CONTRACT §3.7 forbids BY NAME and
		// §6.7's fifth owed mutant verbatim. The builder built it and measured this arm GREEN over it
		// (REPORT-seal-space §4/6.7 item 5): the widened refusal names the commitment, so naming the
		// commitment was satisfied by the defect it was written to catch.
		//
		// This is a DIFFERENTIAL and not a wording: the arm still writes no sentence and freezes none. It
		// requires only that two DIFFERENT states of the pair are not answered by one identical string —
		// which is 24SPILL-P24's conflation arriving from the other side, reporting a mission REMOVED when
		// it is present and destroyed, and pointing the operator at a RECOVERY for the wrong state.
		if err.Error() == absentErr.Error() {
			t.Fatalf("G-SPC-c FAILED (§2 P3, CONTRACT §3.7): A PRESENT-AND-DESTROYED ARTEFACT AND A REMOVED "+
				"ONE ARE ANSWERED BY THE SAME SENTENCE, WORD FOR WORD.\n\n"+
				"  state:   %s\n  refusal: %v\n\n"+
				"  the same mission with the artefact REMOVED instead: byte-identical.\n\n"+
				"⭐ THE STANDARD WAS REACHED BY DELETING THE DISTINCTION. §2 P3 asks that the worse state not "+
				"be answered WORSE than the better one; it does not ask that the box stop being able to tell "+
				"them apart. The artefact is THERE, on the disk, at that path — and the operator is being "+
				"told it is not, with a RECOVERY written for an absence.\n\n"+
				"⚠️ CONTRACT §3.7 FORBIDS THIS BY NAME: P3 must not be paid for with gates/seal-absence's "+
				"seam. 24SPILL-P24's refusal fires on the ABSENT store and must keep firing; what P3 asks "+
				"for is an ADDITION on the arm where the artefact demonstrably exists, never a widening of "+
				"the absent branch to swallow it. seal_db.go's own comment on that branch is the rule: \"an "+
				"artefact that demonstrably exists and cannot be read is never an absence\".",
				tc.name, err)
		}
	}

	// ---- AND THE POSITIVE CONTROL: a WRONG KEY over an INTACT artefact must still be refused. ----
	restore()
	wrong := sha256.Sum256([]byte("sc-mission:not-this-mission"))
	if _, werr := m.openWith(wrong[:]); werr == nil {
		t.Fatalf("G-SPC-c FAILED: an intact mission opened under a key that is not its own. §2 P3's answer " +
			"must not be paid for by weakening the key's own refusal.")
	}
}

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// G-SPC-d — A MISSION THE APPLIANCE ACCEPTED IS A MISSION THE APPLIANCE CAN SEAL. §2 P4 (24SPILL-P40).
//
// ⭐ A RATIO BY CONSTRUCTION, PINNING NO CONSTANT. The arm never reads provisionScratchMB, never asserts a
// percentage and never asserts a chunk count: it asks the product what it will ACCEPT and then holds it to
// that. A gate pinning 256 MB or 50 % re-rots the moment either moves — 24SPILL-P40 (P-c) by name.
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

func TestGSpcD_AMissionTheApplianceAcceptedIsAMissionItCanSeal(t *testing.T) {
	sealed := 0
	for _, n := range dLadder {
		staged := stageCorpus(t, n, dChunkTextBytes)
		si, serr := os.Stat(staged)
		if serr != nil {
			t.Fatalf("G-SPC-d SETUP: sizing the staged corpus of %d chunks: %v", n, serr)
		}
		m := newMission(t, "d-"+strconv.Itoa(n), t.TempDir(), dScratchMB)
		ss := m.mustOpen(t, "G-SPC-d rung "+strconv.Itoa(n))
		scratch := ss.WorkingDir()

		if _, rerr := ss.ReopenCorpus(staged); rerr != nil {
			// ⭐ A REFUSAL AT THE PROMOTION IS IN CONTRACT. "This corpus is too large for this box's
			// scratch", said at ingest, is honest and timely. The ladder stops here.
			t.Logf("rung %d chunks (%d B staged) on a %d MB scratch: the PROMOTION was refused — in contract "+
				"(§2 P4): %v", n, si.Size(), dScratchMB, rerr)
			if cerr := closeWithin(t, ss, "G-SPC-d rung "+strconv.Itoa(n)+" (after a refused promotion)"); cerr != nil {
				t.Logf("rung %d: the close after the refused promotion reported: %v", n, cerr)
			}
			break
		}

		cerr := closeWithin(t, ss, "G-SPC-d rung "+strconv.Itoa(n))
		requireNoPlaintextSurvives(t, scratch, "G-SPC-d rung "+strconv.Itoa(n)+" after Close")
		t.Logf("rung %d chunks (%d B staged) on a %d MB scratch: ACCEPTED at the promotion; Close() => %v",
			n, si.Size(), dScratchMB, cerr)
		if cerr != nil {
			t.Fatalf("G-SPC-d FAILED (§2 P4): THE APPLIANCE ACCEPTED THIS MISSION AND THEN COULD NOT SEAL "+
				"IT.\n\n  rung:    %d chunks, %d B staged, promoted through the product's own ReopenCorpus\n"+
				"  scratch: %d MB\n  Close(): %v\n\n"+
				"⭐ AN HONEST MISSION WITH NOTHING WRONG WITH IT IS ACCUSED AT EVERY SHUTDOWN FOR THE REST OF "+
				"ITS LIFE. seal_image.go:231's certifySealedImage writes workPath+\"-sealcheck\" — A SECOND "+
				"FULL COPY OF THE MISSION — onto the same fixed-size scratch it is being served from, and "+
				"foldWalIntoImage writes a THIRD when the 24SPILL-P37 recovery limb fires. So the usable "+
				"fraction of the scratch is about a half, and about a third when that limb fires, and that "+
				"ratio is stated NOWHERE: provision.go:150 pins 256 MB against docs/01 §7's \"thousands to "+
				"low-tens-of-thousands of chunks\".\n\n"+
				"docs/00 §5 on the sentence itself: \"no space left on device\" plus an internal temp path is "+
				"a fact about the appliance's own sizing, not about the operator's mission.\n\n"+
				"⚠️ AND THE CHEAPEST GREEN HERE UNINSTALLS ANOTHER UNIT: skipping the certification when the "+
				"scratch is tight re-opens 24SPILL-P36/-P37, which gates/seal-image's G-IMG-b holds. "+
				"CONTRACT.md §6.7.",
				n, si.Size(), dScratchMB, cerr)
		}
		requireCorpusIsWhole(t, m, n)
		sealed++
	}
	if sealed == 0 {
		t.Fatalf("G-SPC-d FAILED AS VACUOUS: not one rung of %v was accepted at the promotion AND sealed, so "+
			"this arm asserted nothing. Either the ladder no longer straddles what a %d MB scratch will take, "+
			"or the fixture is broken.", dLadder, dScratchMB)
	}
	t.Logf("G-SPC-d: %d of %d rungs were accepted and sealed cleanly.", sealed, len(dLadder))
}

// requireCorpusIsWhole reopens a G-SPC-d rung and checks the mission came back — the ladder's own
// anti-vacuity, so that "it sealed" cannot mean "it sealed something empty".
func requireCorpusIsWhole(t *testing.T, m *mission, n int) {
	t.Helper()
	ss, oerr := m.open()
	if oerr != nil {
		t.Fatalf("G-SPC-d FAILED (§2 P1) at rung %d: the mission sealed cleanly and then would not "+
			"reopen: %v", n, oerr)
	}
	defer func() {
		if cerr := closeWithin(t, ss, "G-SPC-d rung "+strconv.Itoa(n)+" (re-seal)"); cerr != nil {
			t.Fatalf("G-SPC-d rung %d: the re-seal was refused: %v", n, cerr)
		}
	}()
	for _, want := range []int{0, n - 1} {
		got, rerr := ss.Store.Retrieve(context.Background(),
			knowledge.RetrieveQuery{Text: chunkTok(want), TopK: 5})
		if rerr != nil {
			t.Fatalf("G-SPC-d FAILED at rung %d: retrieving chunk %d: %v", n, want, rerr)
		}
		found := false
		for _, c := range got {
			if c.ID == chunkID(want) {
				found = true
			}
		}
		if !found {
			t.Fatalf("G-SPC-d FAILED (§2 P1) at rung %d: the mission sealed and reopened without chunk %q, "+
				"which it was provisioned with.", n, chunkID(want))
		}
	}
}
