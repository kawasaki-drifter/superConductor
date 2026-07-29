//go:build gate

// G-STG-a … G-STG-d, G-STG-f — the crypto-shred's FOURTH half. Reviewer-authored 2026-07-29 BEFORE any
// implementation exists, against OPEN-FINDINGS 24STAGE-P1 (HIGH) and 24STAGE-P2 (MED), prover pass 37.
// See CONTRACT.md; this file does not restate it.
//
// These gates DO NOT COMPILE until services/knowledge grows ShredStagingDir and StagingHalf. That is the
// correct red state and it is what drives the build — a gate that compiled today would be a gate written
// around an implementation.
package staging

import (
	"crypto/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"superconductor/core/cryptoshred"
	"superconductor/services/knowledge"
)

// The canary is the mission's document text. Every gate below asks the same question the finding asks:
// after the product says the mission is destroyed, can these bytes still be read off durable storage?
const stgCanary = "STG-MISSION-DOC-CANARY-classified-paragraph-678-4f21"

// stagingArtefacts is the set 24STAGE-P1 and 24STAGE-P2 leave behind between them: the PROMOTED corpus
// (os.Rename'd to <staging>/corpus.db by provision_ingest.go:66) and the separate ingestion program's
// temp corpus (<staging>/corpus.db.staging), each with the sqlite sidecars a writer killed mid-transaction
// leaves. The measured survivor was the -wal: 1330792 bytes, canary_hits=476, mode -rw-r--r--.
var stagingArtefacts = []string{
	"corpus.db",
	"corpus.db-wal",
	"corpus.db-shm",
	"corpus.db.staging",
	"corpus.db.staging-wal",
	"corpus.db.staging-shm",
}

// plantStagingDir builds a staging dir in the state a crashed ingest leaves it in. Deliberately built by
// hand rather than by killing a python writer: the property under gate is what the product's CLEANUP
// destroys, whatever state the separate program left, and a gate that needs an interpreter to express
// that would be a worse gate.
func plantStagingDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range stagingArtefacts {
		// 0644, as measured — the mode is 24SCRATCH-P1's business, but planting it faithfully means a fix
		// that only handles files it created will not pass here.
		if err := os.WriteFile(filepath.Join(dir, name), []byte("sqlite pages\x00"+stgCanary+"\x00more pages"), 0o644); err != nil {
			t.Fatalf("plant %s: %v", name, err)
		}
	}
	return dir
}

// canaryHits WALKS the directory and reports every file still carrying the mission text. It does not ask
// which files ought to be there — G-L23e's discipline: don't reason about where plaintext might be,
// search for it. A fix that renames the leftover instead of destroying it is caught by this and by
// nothing else in the file.
func canaryHits(t *testing.T, dir string) []string {
	t.Helper()
	var hits []string
	err := filepath.Walk(dir, func(p string, info os.FileInfo, err error) error {
		if err != nil || info == nil || info.IsDir() {
			return nil //nolint:nilerr // an unreadable entry is not a hit; G-STG-b covers unreadable entries
		}
		b, rerr := os.ReadFile(p)
		if rerr == nil && strings.Contains(string(b), stgCanary) {
			hits = append(hits, p)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", dir, err)
	}
	return hits
}

// G-STG-a — THE STAGING DIR IS SHREDDED, SIDECARS AND ALL. 24STAGE-P2.
func TestG_STG_a_ShredStagingDirDestroysEverything(t *testing.T) {
	dir := plantStagingDir(t)

	if hits := canaryHits(t, dir); len(hits) != len(stagingArtefacts) {
		t.Fatalf("G-STG-a SETUP: planted %d artefacts but the walk sees %d canaries (%v) — the gate cannot "+
			"observe what it is about to destroy.", len(stagingArtefacts), len(hits), hits)
	}

	if err := knowledge.ShredStagingDir(dir); err != nil {
		t.Fatalf("G-STG-a FAILED (anti-vacuity): ShredStagingDir refused on an ORDINARY staging dir: %v. A "+
			"destruction that always errors satisfies G-STG-b for free and makes this appliance one that can "+
			"never complete a zeroize — the worse version of 24STAGE-P1, not a cautious one.", err)
	}

	if hits := canaryHits(t, dir); len(hits) > 0 {
		t.Fatalf("G-STG-a FAILED (24STAGE-P2): ShredStagingDir returned nil and the mission's document text is "+
			"still readable in %v.\n\nThe measured survivor of `_ = os.Remove(tmpPath)` was corpus.db.staging-wal "+
			"— 1330792 bytes, canary_hits=476, mode -rw-r--r-- — on DURABLE storage, with the mission's "+
			"paragraphs recoverable by `strings`. os.Remove names no sidecar and performs no overwrite; "+
			"shredFile exists one file over and does both.", hits)
	}
}

// G-STG-b — A FAILURE IS NAMED, AND IT DOES NOT ABANDON THE REST. The discarded-error half of 24STAGE-P2.
func TestG_STG_b_UnshreddableArtefactIsReported(t *testing.T) {
	dir := plantStagingDir(t)

	// One artefact made unremovable by locking its PARENT directory — shredFile OVERWRITES before it
	// unlinks, so a merely read-only file is not enough to stop it (measured, 24ZERO-P3 acceptance).
	//
	// THE NAME SORTS FIRST, AND THAT IS LOAD-BEARING — recorded here because it is invisible otherwise
	// (gate amended at acceptance, 2026-07-29; reason in REVIEW-24STAGE-accept.md, the reviewer's own
	// hole). filepath.Walk visits a directory's entries in LEXICAL order. This artefact was originally
	// named "locked", which sorts AFTER every corpus.db* above it, so it was the LAST thing the shred
	// attempted — and the mutant "abort on the first artefact you cannot destroy" therefore aborted after
	// everything else was already destroyed, and this gate STAYED GREEN over it. Measured:
	// g-stg-b-the-sweep-stops-at-the-first-survivor reported VACUOUS on the first pass. Named "aa-locked"
	// it is visited FIRST, so an implementation that gives up on a failure leaves all six canary-bearing
	// artefacts behind and the loop below sees them. The second half of this gate — "it did not abandon
	// the rest" — was unfalsifiable until this rename.
	locked := filepath.Join(dir, "aa-locked")
	if err := os.MkdirAll(locked, 0o755); err != nil {
		t.Fatal(err)
	}
	stuck := filepath.Join(locked, "corpus.db")
	if err := os.WriteFile(stuck, []byte("sqlite pages\x00"+stgCanary), 0o444); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(locked, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })
	if err := os.Remove(stuck); err == nil {
		t.Skip("G-STG-b: this filesystem/uid can unlink out of a read-only directory, so the gate cannot " +
			"construct an unshreddable artefact. The property is real; this host cannot express it.")
	}

	err := knowledge.ShredStagingDir(dir)
	if err == nil {
		t.Fatalf("G-STG-b FAILED (24STAGE-P2): ShredStagingDir returned nil with %s still present and its "+
			"canary readable. The one irreversible act on the box reported success without checking it "+
			"happened — `_ = os.Remove(...)` in one character. The operator is told {\"zeroized\":true} over "+
			"a mission that is still on the disk.", stuck)
	}
	if !strings.Contains(err.Error(), stuck) && !strings.Contains(err.Error(), "corpus.db") {
		t.Errorf("G-STG-b FAILED: the failure does not name the surviving path (%v). A partial shred that "+
			"does not say WHICH artefact survived is not legible to the operator standing at the confirm "+
			"boundary (gates/zeroize-shred/CONTRACT.md Forbidden #4).", err)
	}

	// ...and it did not give up on the others. Half a shred, honestly reported, beats no shred honestly
	// reported: every byte not destroyed is mission content still recoverable.
	for _, name := range stagingArtefacts {
		if _, serr := os.Stat(filepath.Join(dir, name)); serr == nil {
			t.Errorf("G-STG-b FAILED: %s survived alongside the unshreddable artefact — one failure aborted "+
				"the rest of the destruction. Every half is attempted, for the reason cryptoshred.Shred runs "+
				"every half after a failure.", name)
		}
	}
}

// G-STG-c — THE FOURTH HALF IS A REAL HALF, and its observation can disagree with its destruction.
func TestG_STG_c_StagingHalfObservesIndependently(t *testing.T) {
	dir := plantStagingDir(t)
	half := knowledge.StagingHalf(dir)

	if half.Name != "provisioned staging corpus" {
		t.Errorf("G-STG-c FAILED: the fourth half is named %q, want \"provisioned staging corpus\" verbatim. "+
			"The name is what an operator reads in the 500 body, and it is the only thing telling them WHICH "+
			"copy of their mission survived.", half.Name)
	}
	if half.Destroy == nil || half.Gone == nil {
		t.Fatalf("G-STG-c FAILED: the fourth half is not wired (Destroy==nil: %v, Gone==nil: %v).",
			half.Destroy == nil, half.Gone == nil)
	}

	// Before: the mission is there and the observation must be able to SAY SO. A constant `true` here is
	// 24ZERO-P3 repeated one half over, and it is the cheapest way to green every other gate in this file.
	gone, gerr := half.Gone()
	if gerr != nil {
		t.Fatalf("G-STG-c FAILED: the observation could not be made over a populated staging dir: %v", gerr)
	}
	if gone {
		t.Fatalf("G-STG-c FAILED (24STAGE-P1): the staging dir holds %d files carrying the mission's document "+
			"text and the fourth half reports it GONE. cryptoshred.Shred then finds no survivor however the "+
			"destruction went, and /v1/operator/zeroize answers 200 {\"zeroized\":true} over a readable "+
			"mission — which is the pass-37 measurement verbatim.", len(stagingArtefacts))
	}

	if derr := half.Destroy(); derr != nil {
		t.Fatalf("G-STG-c FAILED (anti-vacuity): the fourth half could not destroy an ordinary staging dir: %v", derr)
	}

	// After: and the observation agrees, independently.
	gone, gerr = half.Gone()
	if gerr != nil {
		t.Fatalf("G-STG-c FAILED: the observation could not be made after a successful destroy: %v", gerr)
	}
	if !gone {
		t.Fatal("G-STG-c FAILED: Destroy reported success and Gone still reports the staging corpus present. " +
			"One of the two is wrong, and Gone is the one the confirm boundary is entitled to believe.")
	}
	if hits := canaryHits(t, dir); len(hits) > 0 {
		t.Fatalf("G-STG-c FAILED: Gone reports (true, nil) and the canary is still readable in %v — the "+
			"observation is not observing the bytes.", hits)
	}
}

// G-STG-d — THE FINDING, END TO END AT THE IMPORTABLE LAYER (24STAGE-P1).
//
// A real sealed mission, a promoted staging corpus carrying the mission's text, a ReopenCorpus driven to
// take one of its fail-closed exits, and then the composition the operator's zeroize fires. The
// composition's verdict and the bytes on the disk must agree.
//
// THE MUTANT THAT MUST RED THIS: "the reopen fails before ShredCorpusFile" — which is HEAD.
func TestG_STG_d_ZeroizeCoversThePromotedCorpus(t *testing.T) {
	base := t.TempDir()
	dek := make([]byte, 32)
	if _, err := rand.Read(dek); err != nil {
		t.Fatal(err)
	}
	ss, err := knowledge.OpenSealed(filepath.Join(base, "corpus.sealed"), dek, "g-stg-d-probe", 64)
	if err != nil {
		t.Skipf("OpenSealed unavailable (%v) — the RAM scratch needs macOS hdiutil. G-STG-a…c carry the "+
			"staging half deterministically without it; what is skipped here is the COMPOSITION over a real "+
			"mission, which is 24STAGE-P1's own measurement.", err)
	}
	zeroized := false
	t.Cleanup(func() {
		if !zeroized {
			_ = ss.Zeroize()
		}
	})

	// The promoted staging corpus: durable storage, mission plaintext, exactly as os.Rename leaves it.
	// It is NOT valid sqlite, which is how the reopen is driven into a fail-closed exit — the same
	// technique G-REOPEN-f uses, standing in for the real triggers (ENOSPC on the RAM scratch, a corpus
	// the separate ingestion program left half-written).
	stagingDir := filepath.Join(base, "staging")
	if err := os.MkdirAll(stagingDir, 0o755); err != nil {
		t.Fatal(err)
	}
	stagePath := filepath.Join(stagingDir, "corpus.db")
	if err := os.WriteFile(stagePath, []byte("not a sqlite database\x00"+stgCanary+"\x00but non-empty"), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, rerr := ss.ReopenCorpus(stagePath); rerr == nil {
		t.Fatal("G-STG-d SETUP: the corrupt-corpus reopen SUCCEEDED — the fail-closed exit this gate needs " +
			"cannot be exercised, so nothing below means anything.")
	}

	// The operator fires zeroize. This is shredEffect's composition, over the halves the mission has.
	serr := cryptoshred.Shred(ss.ShredHalf(), knowledge.StagingHalf(stagingDir))
	zeroized = true

	body, readErr := os.ReadFile(stagePath)
	canaryReadable := readErr == nil && strings.Contains(string(body), stgCanary)

	if serr == nil && canaryReadable {
		t.Fatalf("G-STG-d FAILED (24STAGE-P1): cryptoshred.Shred returned nil (Survived=%v) — so "+
			"/v1/operator/zeroize answers 200 {\"zeroized\":true} — and the mission's document text is STILL "+
			"READABLE at %s (%d bytes).\n\nThe promote (provision_ingest.go:66 os.Rename) puts mission "+
			"plaintext on DURABLE storage; the reopen's six fail-closed exits all sit upstream of the only "+
			"ShredCorpusFile call, so the operator gets a 500 and the corpus stays promoted; nothing at boot "+
			"sweeps it; and no half names it. docs/00 §3: \"one zeroize renders the whole workspace "+
			"unrecoverable.\"\n\nThis is not a broken half — the mission scratch really is destroyed in this "+
			"same run. It is a MISSING one.", cryptoshred.Survived(serr), stagePath, len(body))
	}
	if serr != nil && !canaryReadable {
		t.Fatalf("G-STG-d FAILED (the other direction): the composition reported survivors %v but the staging "+
			"canary is already unreadable. A shred that reports a survivor it destroyed sends the operator "+
			"hunting for a copy that is not there, and the next honest failure will not be believed.",
			cryptoshred.Survived(serr))
	}
	if serr != nil {
		t.Logf("G-STG-d: the composition refused, naming %v, and the canary is genuinely still there. "+
			"Honest — but the operator's mission is recoverable and their only remedy just failed.",
			cryptoshred.Survived(serr))
	}
}

// G-STG-f — THE REOPEN DESTROYS ITS INPUT ON A REFUSAL, not only on the committed path.
//
// The window G-STG-d cannot close: the promote happens BEFORE the reopen is called, so between them the
// corpus has no destroyer at all. This is the second half of the fix and it is not optional — see
// CONTRACT.md §2.
func TestG_STG_f_FailedReopenDestroysThePromotedCorpus(t *testing.T) {
	base := t.TempDir()
	dek := make([]byte, 32)
	if _, err := rand.Read(dek); err != nil {
		t.Fatal(err)
	}
	ss, err := knowledge.OpenSealed(filepath.Join(base, "corpus.sealed"), dek, "g-stg-f-probe", 64)
	if err != nil {
		t.Skipf("OpenSealed unavailable (%v) — needs macOS hdiutil", err)
	}
	t.Cleanup(func() { _ = ss.Zeroize() })

	stagePath := filepath.Join(t.TempDir(), "corpus.db")
	if err := os.WriteFile(stagePath, []byte("not a sqlite database\x00"+stgCanary+"\x00but non-empty"), 0o644); err != nil {
		t.Fatal(err)
	}

	_, rerr := ss.ReopenCorpus(stagePath)
	if rerr == nil {
		t.Fatal("G-STG-f SETUP: the corrupt-corpus reopen succeeded — cannot exercise a fail-closed exit.")
	}

	if b, readErr := os.ReadFile(stagePath); readErr == nil && strings.Contains(string(b), stgCanary) {
		t.Fatalf("G-STG-f FAILED (24STAGE-P1 fix property 2): ReopenCorpus refused (%v) and left the promoted "+
			"plaintext corpus readable at %s. Six fail-closed exits sit upstream of the only ShredCorpusFile "+
			"call — so the fail-closed path is the one that leaks the thing the seal exists for. The operator "+
			"sees a 500 and has no idea a decrypted copy of their corpus is sitting on the disk.", rerr, stagePath)
	}
}
