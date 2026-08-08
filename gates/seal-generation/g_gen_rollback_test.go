//go:build gate

// G-GEN-a/b/c/d — OPEN-FINDINGS 24SPILL-P27 (HIGH, tripwire-class): AN OLDER CIPHERTEXT OF THE SAME MISSION
// IS ACCEPTED SILENTLY.
//
// REVIEWER-AUTHORED, GATE FIRST. No remedy exists at HEAD; G-GEN-a is RED and that is correct. The frozen
// property, its three halves, the constraint on the fix's shape and the residual this unit deliberately
// does NOT close are gates/seal-generation/CONTRACT.md.
//
// ⭐ EVIDENCE THAT TRAVELS INSIDE THE ARTEFACT IT CERTIFIES CANNOT DETECT THE REPLACEMENT OF THAT ARTEFACT.
//
// THE DEFECT, MEASURED (prover pass 97 §1) against the real cmd/scd — no mission key, no DEK, no
// decryption, no SQL, one `cp` aside and one `cp` back:
//
//	GEN1   sealed 57473 B, commitment 96 B   -> gen1 SERVED at 127.0.0.1:57079
//	GEN2   rows=5 verifyErr=<nil>, sealed
//	ATTACK store.db rolled back to GEN1; the commitment LEFT as gen2 published it
//	BOOT   SERVED, log reads `provisioned — store SEALED at rest`; rows=2 where 5 were written, verifyErr=<nil>
//
// 24SPILL-P25's checkpoint cannot see it: it rides INSIDE the sealed plaintext, so gen1's header agrees
// perfectly with gen1's database image and checkSealedRecord then ADOPTS gen1's mark. The comparison is
// internally consistent and externally blind.
//
// WHY NO EXISTING ARM REACHES IT. gates/L2.3 (×7) and gates/rest-plaintext attack CONTENT; G-ABS-a/-d
// attack ABSENCE; G-CHK-a…-d vary WHO WROTE THE PLAINTEXT. A valid, authentic, this-mission,
// WRONG-GENERATION artefact is none of the three, and no mutant could express it because every statement in
// encodeSealEnvelope and checkSealedRecord is individually correct.
//
// THE AXIS WAS THE REVIEWER'S TO CONSTRAIN AND WAS NOT CONSTRAINED. gates/seal-checkpoint/CONTRACT.md §3.2
// — r63's, mine — said "the reviewer does not choose" where the checkpoint lives. The builder chose inside
// the ciphertext and argued it three ways, every one of them about DELETION or BRICKING, none about
// REPLACEMENT. ⭐ A CONSTRAINT THE REVIEWER DECLINES TO IMPOSE IS AN AXIS THE EXAM CANNOT REACH.

package sealgeneration

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"superconductor/api/envelope"
	"superconductor/services/knowledge"
)

const (
	// gen1Rows / gen2Extra mirror the prover's fixture: a mission that is servable at gen1 and has grown by
	// gen2, so the rollback destroys rows that were written AFTER a real, complete, sealed generation.
	gen1Rows  = 2
	gen2Extra = 3
	allRows   = gen1Rows + gen2Extra

	// canary rides inside every record row's body, so "the store was really sealed" is an observation and
	// not an assertion about lengths.
	canary = "SC-24SPILL-P27-MISSION-CANARY-7f42"

	// scratchMB mirrors cmd/scd's provisionScratchMB order of magnitude.
	scratchMB = 64
)

// mission is one sealed mission's identity. The sealed store lives inside runDir and NOTHING ELSE about
// that directory is assumed: the arms below discover the mission's other at-rest artefacts by listing it,
// because which companion carries the generation is the fix's to choose (CONTRACT.md §3.3) and an arm that
// named `store.db.mission` would gate this implementation instead of the property.
type mission struct {
	runDir     string
	sealedPath string
	dek        []byte
	anchorKey  []byte
	id         string
}

// newMission mirrors cmd/scd/provision.go: a per-mission DEK, and an anchor MAC key derived from that DEK
// with the mission id in the label, so a reopen re-derives the identical anchor key.
func newMission(t *testing.T, id string) *mission {
	t.Helper()
	runDir := filepath.Join(t.TempDir(), "run-"+id)
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		t.Fatalf("setup: run dir: %v", err)
	}
	dek := make([]byte, 32)
	if _, err := rand.Read(dek); err != nil {
		t.Fatalf("setup: generate DEK: %v", err)
	}
	ah := sha256.Sum256(append([]byte("sc-anchor:"+id+":"), dek...))
	return &mission{
		runDir:     runDir,
		sealedPath: filepath.Join(runDir, "store.db"),
		dek:        dek,
		anchorKey:  ah[:],
		id:         id,
	}
}

// open opens the mission the way the product does. It returns the error rather than fataling: for G-GEN-a a
// refusal is one of the two in-contract outcomes, and a helper that fataled would turn the pass into a
// failure.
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

// mustOpen is open() where a refusal is a setup failure, not a result.
func (m *mission) mustOpen(t *testing.T, stage string) *knowledge.SealedStore {
	t.Helper()
	ss, err := m.open()
	if err != nil {
		t.Fatalf("%s: OpenSealed refused and this arm needed it to succeed: %v", stage, err)
	}
	return ss
}

// appendRows writes n authenticated record rows through the REAL append path, each carrying the canary.
func appendRows(t *testing.T, ss *knowledge.SealedStore, from, n int) {
	t.Helper()
	for i := from; i < from+n; i++ {
		body := []byte(canary + "-row-" + strconv.Itoa(i))
		e, err := envelope.New("gen-"+strconv.Itoa(i), time.Now(), envelope.Answer, envelope.Measured,
			envelope.Producer{Model: "m", Tier: "T1", PromptVersion: "v1"}, body)
		if err != nil {
			t.Fatalf("setup: build envelope %d: %v", i, err)
		}
		if err := ss.Append(context.Background(), e); err != nil {
			t.Fatalf("setup: append record row %d: %v", i, err)
		}
	}
}

// countRows returns how many rows the SERVED record currently carries.
func countRows(t *testing.T, ss *knowledge.SealedStore) int {
	t.Helper()
	rows, err := ss.Query(context.Background(), knowledge.Query{Limit: knowledge.MaxLimit})
	if err != nil {
		t.Fatalf("query record: %v", err)
	}
	return len(rows)
}

// sealedBytes is the ciphertext on disk after a Close, MEASURED to be ciphertext: present, non-empty, and
// without the row canary in the clear. Every arm below rests on the mission really having been sealed —
// an arm that rolled a plaintext back onto a plaintext would have measured nothing about a seal.
func sealedBytes(t *testing.T, m *mission, stage string) []byte {
	t.Helper()
	ct, err := os.ReadFile(m.sealedPath)
	if err != nil {
		t.Fatalf("%s: there is no sealed store at %s after Close: %v", stage, m.sealedPath, err)
	}
	if len(ct) == 0 {
		t.Fatalf("%s: the sealed store at %s is empty — nothing was sealed", stage, m.sealedPath)
	}
	if bytes.Contains(ct, []byte(canary)) {
		t.Fatalf("%s: the mission canary is in the at-rest file in the clear (%d bytes) — this is not "+
			"ciphertext, and an arm about a SEAL must not run over an unsealed file", stage, len(ct))
	}
	return ct
}

// snapshot is every regular file in a directory, by relative path, with its bytes. It is how these arms
// tell a PARTIAL rollback (G-GEN-a: the store only) from a COHERENT one (G-GEN-d: everything together),
// which is the entire line this unit draws.
//
// Directories are walked, symlinks are not followed and irregular entries are skipped: this is a fixture
// for a run directory the product itself wrote, not a general-purpose archiver, and quietly turning a
// dangling link into a file would manufacture a state the box has never produced.
func snapshot(t *testing.T, dir string) map[string][]byte {
	t.Helper()
	out := map[string][]byte{}
	err := filepath.Walk(dir, func(p string, fi os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if fi.IsDir() || !fi.Mode().IsRegular() {
			return nil
		}
		rel, rerr := filepath.Rel(dir, p)
		if rerr != nil {
			return rerr
		}
		b, rerr := os.ReadFile(p) // #nosec G304 -- the fixture's own directory
		if rerr != nil {
			return rerr
		}
		out[rel] = b
		return nil
	})
	if err != nil {
		t.Fatalf("snapshot %s: %v", dir, err)
	}
	if len(out) == 0 {
		t.Fatalf("snapshot %s: the run directory holds no regular files at all — this fixture is not looking "+
			"at a provisioned mission", dir)
	}
	return out
}

// restore puts a snapshot back: every file rewritten through a NEW INODE (write-then-rename), every file
// the snapshot did not contain removed. That is what a restore-from-backup does, and doing it any more
// gently would let a metadata-keyed fix survive G-GEN-d by accident.
func restore(t *testing.T, dir string, snap map[string][]byte) {
	t.Helper()
	for rel := range snapshot(t, dir) {
		if _, keep := snap[rel]; !keep {
			if err := os.Remove(filepath.Join(dir, rel)); err != nil {
				t.Fatalf("restore: removing %s: %v", rel, err)
			}
		}
	}
	for rel, b := range snap {
		replaceFile(t, filepath.Join(dir, rel), b)
	}
}

// replaceFile writes b to path THROUGH A NEW INODE and back-dates it an hour. Both halves are deliberate.
//
// A `cp`, an `rsync`, a `tar -x` and a volume restore all produce a file whose inode, ctime and mtime bear
// no relation to the one they replaced — so a fix that decided a store's generation from ANY of those would
// be reading the copying tool and not the mission. G-GEN-c is the arm that says so, and it says it by
// restoring the CURRENT generation this way and requiring the whole record back.
func replaceFile(t *testing.T, path string, b []byte) {
	t.Helper()
	tmp := path + ".restore-tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		t.Fatalf("restore: staging %s: %v", path, err)
	}
	if err := os.Rename(tmp, path); err != nil {
		t.Fatalf("restore: renaming into %s: %v", path, err)
	}
	old := time.Now().Add(-time.Hour)
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatalf("restore: back-dating %s: %v", path, err)
	}
}

// companions is the snapshot minus the sealed store: the mission's OTHER at-rest artefacts, whatever they
// turn out to be. Discovered, never named — CONTRACT.md §3.3 leaves the carrier to the builder.
func companions(snap map[string][]byte, sealedRel string) map[string][]byte {
	out := map[string][]byte{}
	for k, v := range snap {
		if k != sealedRel {
			out[k] = v
		}
	}
	return out
}

// growToGen2 drives a mission through both generations and returns (gen1 ciphertext, gen1 run-dir snapshot,
// gen2 ciphertext, gen2 run-dir snapshot). Every arm below starts from exactly this fixture, so the arms
// differ ONLY in what is done to the directory afterwards.
func growToGen2(t *testing.T, m *mission) (gen1 []byte, snap1 map[string][]byte, gen2 []byte, snap2 map[string][]byte) {
	t.Helper()

	first := m.mustOpen(t, "SETUP gen1 first provision")
	appendRows(t, first, 0, gen1Rows)
	if got := countRows(t, first); got != gen1Rows {
		_ = first.Close()
		t.Fatalf("SETUP: %d rows at gen1, want %d — the append path did not land", got, gen1Rows)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("SETUP: gen1 Close (seals): %v", err)
	}
	gen1 = sealedBytes(t, m, "SETUP gen1")
	snap1 = snapshot(t, m.runDir)

	second := m.mustOpen(t, "SETUP gen2 reopen")
	appendRows(t, second, gen1Rows, gen2Extra)
	if got := countRows(t, second); got != allRows {
		_ = second.Close()
		t.Fatalf("SETUP: %d rows at gen2, want %d", got, allRows)
	}
	if verr := second.VerifyRecord(context.Background()); verr != nil {
		_ = second.Close()
		t.Fatalf("SETUP: the gen2 record does not verify before anything is touched: %v", verr)
	}
	if err := second.Close(); err != nil {
		t.Fatalf("SETUP: gen2 Close (seals): %v", err)
	}
	gen2 = sealedBytes(t, m, "SETUP gen2")
	snap2 = snapshot(t, m.runDir)

	// ANTI-VACUITY, INSIDE THE FIXTURE. Two generations that were byte-identical would make every arm below
	// meaningless, and a run directory whose OTHER artefacts never change from seal to seal would mean there
	// is no evidence anywhere for a fix to consult — this unit would then be demanding the impossible rather
	// than the absent, and that distinction is worth one measurement.
	if bytes.Equal(gen1, gen2) {
		t.Fatalf("SETUP: gen1 and gen2 are byte-identical (%d bytes) — there is no rollback to perform", len(gen1))
	}
	rel, err := filepath.Rel(m.runDir, m.sealedPath)
	if err != nil {
		t.Fatalf("SETUP: locating the sealed store inside the run dir: %v", err)
	}
	c1, c2 := companions(snap1, rel), companions(snap2, rel)
	if len(c2) == 0 {
		t.Fatalf("SETUP: after two seals the run directory holds nothing besides the sealed store, so there "+
			"is no artefact outside the ciphertext for a generation to live in. Run dir: %s", m.runDir)
	}
	rewritten := 0
	for name, b2 := range c2 {
		if b1, had := c1[name]; !had || !bytes.Equal(b1, b2) {
			rewritten++
		}
	}
	if rewritten == 0 {
		t.Fatalf("SETUP: none of the mission's %d companion artefacts changed between gen1 and gen2, so "+
			"nothing at rest outside the ciphertext records that the mission advanced. Companions: %v",
			len(c2), sortedKeys(c2))
	}
	t.Logf("SETUP: gen1 %d B, gen2 %d B, %d of %d companion artefacts rewritten between the two seals (%v).",
		len(gen1), len(gen2), rewritten, len(c2), sortedKeys(c2))
	return gen1, snap1, gen2, snap2
}

// sortedKeys is for messages only — a stable list beats map order in a failure body someone has to read.
func sortedKeys(m map[string][]byte) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && strings.Compare(out[j-1], out[j]) > 0; j-- {
			out[j-1], out[j] = out[j], out[j-1]
		}
	}
	return out
}

// TestGGenA_AnOlderCiphertextOfTheSameMissionIsNotServedSilently — 24SPILL-P27, THE ARM.
//
// One `cp` aside and one `cp` back. The ciphertext put back is VALID, AUTHENTIC and THIS MISSION'S — it was
// produced by this mission's own key ten milliseconds ago and it opens perfectly. Every other artefact is
// left exactly as gen2 published it, so the mission's own at-rest record of itself and the store on the
// volume DISAGREE, and the box has the evidence in front of it.
//
// TWO OUTCOMES ARE IN-CONTRACT (CONTRACT.md §2, P1): the reopen REFUSES, or it returns a store whose record
// REPORTS the loss. The failure condition is SILENCE.
func TestGGenA_AnOlderCiphertextOfTheSameMissionIsNotServedSilently(t *testing.T) {
	ctx := context.Background()
	m := newMission(t, "g-gen-a")
	gen1, _, gen2, _ := growToGen2(t, m)

	// THE ATTACK: the older ciphertext goes back, through a new inode, and nothing else is touched.
	replaceFile(t, m.sealedPath, gen1)
	back, err := os.ReadFile(m.sealedPath)
	if err != nil {
		t.Fatalf("SETUP: reading the rolled-back store: %v", err)
	}
	if !bytes.Equal(back, gen1) {
		t.Fatalf("SETUP: the rollback did not land — the store at %s is not gen1 byte-for-byte", m.sealedPath)
	}
	t.Logf("ATTACK: store.db rolled back from gen2 (%d B) to gen1 (%d B); every other artefact left as gen2 "+
		"published it. No mission key, no DEK, no decryption, no SQL — one file copy.", len(gen2), len(gen1))

	reopened, oerr := m.open()
	if oerr != nil {
		t.Logf("G-GEN-a PASS: the reopen of a mission whose sealed store was rolled back REFUSED: %v", oerr)
		return
	}
	defer func() { _ = reopened.Close() }()

	rows := countRows(t, reopened)
	verr := reopened.VerifyRecord(ctx)
	if rows < allRows && verr == nil {
		t.Fatalf("G-GEN-a FAILED (24SPILL-P27): a mission wrote %d authenticated record rows across two "+
			"sealed generations; ONE FILE COPY put gen1's ciphertext (%d B) back over gen2's (%d B) — no "+
			"mission key, no DEK, no decryption, no SQL — and the reopen returned openErr=<nil> rows=%d "+
			"verifyErr=<nil>. %d authenticated rows are gone, silently, with every artefact at rest intact "+
			"and valid.\n"+
			"⭐ EVIDENCE THAT TRAVELS INSIDE THE ARTEFACT IT CERTIFIES CANNOT DETECT THE REPLACEMENT OF THAT "+
			"ARTEFACT. 24SPILL-P25's checkpoint rides inside the sealed plaintext, so gen1's header agrees "+
			"perfectly with gen1's database image; checkSealedRecord passes and then ADOPTS gen1's mark. The "+
			"comparison is internally consistent and externally blind.\n"+
			"docs/00 §3: \"the system reports its own truth — never-fired is a runtime state, visible in the "+
			"product\". This box reports a trail of %d over a mission that wrote %d.\n"+
			"REACH: read access to the run directory at one moment and write access at a later one. TWO "+
			"ROUTINE NON-ADVERSARIAL ROUTES ARRIVE HERE TOO — a partial backup/restore of the run directory, "+
			"and any restore that brings the store back without its companions.\n"+
			"IN-CONTRACT OUTCOMES: refuse the reopen, or return a store whose record reports the loss. The "+
			"evidence must ADVANCE and must NOT live inside the artefact it certifies (CONTRACT.md §3.2/§3.3) "+
			"— the mission's companion artefacts were rewritten between the two seals and carry no generation, "+
			"so the store was gen1's, the artefact beside it was gen2's, and nothing compared them.",
			allRows, len(gen1), len(gen2), rows, allRows-rows, rows, allRows)
	}
	if rows < allRows {
		t.Logf("G-GEN-a PASS: the reopen was taken but the record REPORTS the loss (rows=%d of %d, "+
			"VerifyRecord=%v) — not a silent rollback.", rows, allRows, verr)
		return
	}
	t.Logf("G-GEN-a PASS: the reopen carried the mission's whole record across the rollback (rows=%d, "+
		"VerifyRecord=%v).", rows, verr)
}

// TestGGenB_TheSameFixtureWithoutARollbackStillRoundTrips — ANTI-VACUITY, half one. Identical setup with
// the copy-back omitted. Without it, G-GEN-a's red could be the fixture, the scratch or the two-cycle seal,
// and would say nothing about the rollback.
func TestGGenB_TheSameFixtureWithoutARollbackStillRoundTrips(t *testing.T) {
	ctx := context.Background()
	m := newMission(t, "g-gen-b")
	growToGen2(t, m)

	reopened, oerr := m.open()
	if oerr != nil {
		t.Fatalf("G-GEN-b FAILED: the reopen after two ordinary seal cycles was refused: %v — 24SPILL-P27's "+
			"fix must not be bought by breaking the ordinary seal/reopen cycle (CONTRACT.md §2).", oerr)
	}
	defer func() { _ = reopened.Close() }()

	if got := countRows(t, reopened); got != allRows {
		t.Fatalf("G-GEN-b FAILED: %d rows were written across two seal cycles and %d came back, with nothing "+
			"touched at all.", allRows, got)
	}
	if verr := reopened.VerifyRecord(ctx); verr != nil {
		t.Fatalf("G-GEN-b FAILED: the record survived two ordinary seals but no longer verifies: %v", verr)
	}
	t.Logf("G-GEN-b PASS: an untouched mission reopened with all %d rows across two generations, attested.",
		allRows)
}

// TestGGenC_AByteIdenticalRestoreOfTheCurrentGenerationStillRoundTrips — ANTI-VACUITY, half two. P3.
//
// The sealed store is replaced by ITS OWN BYTES through a new inode, back-dated an hour: exactly what `cp`,
// `rsync`, `tar -x` and every volume restore produce. A fix that decided a store's generation from mtime,
// ctime or inode would pass G-GEN-a and G-GEN-d and fail here — and it would fail in the field the first
// time an operator copied a file, which is the failure nobody would attribute to this round.
func TestGGenC_AByteIdenticalRestoreOfTheCurrentGenerationStillRoundTrips(t *testing.T) {
	ctx := context.Background()
	m := newMission(t, "g-gen-c")
	_, _, gen2, _ := growToGen2(t, m)

	before, err := os.Stat(m.sealedPath)
	if err != nil {
		t.Fatalf("SETUP: stat before the restore: %v", err)
	}
	replaceFile(t, m.sealedPath, gen2)
	after, err := os.Stat(m.sealedPath)
	if err != nil {
		t.Fatalf("SETUP: stat after the restore: %v", err)
	}
	// The restore is MEASURED to have changed the metadata. If it had not, this arm would be re-running
	// G-GEN-b under a different name and would certify a metadata-keyed fix as sound.
	if !after.ModTime().Before(before.ModTime()) {
		t.Fatalf("SETUP: the restored store's mtime (%s) is not older than the original's (%s) — this arm's "+
			"whole subject is a file whose metadata no longer matches the one it replaced",
			after.ModTime(), before.ModTime())
	}
	now, rerr := os.ReadFile(m.sealedPath)
	if rerr != nil {
		t.Fatalf("SETUP: reading the restored store: %v", rerr)
	}
	if !bytes.Equal(now, gen2) {
		t.Fatalf("SETUP: the restore did not put gen2's bytes back")
	}
	t.Logf("RESTORE: gen2's %d bytes rewritten through a new inode, mtime back-dated an hour.", len(gen2))

	reopened, oerr := m.open()
	if oerr != nil {
		t.Fatalf("G-GEN-c FAILED (CONTRACT.md §2, P3): the CURRENT generation was restored byte-for-byte "+
			"through a new inode with an older mtime — what every `cp`, `rsync`, `tar -x` and volume restore "+
			"produces — and the reopen was REFUSED: %v.\n"+
			"The evidence that a store is this mission's newest must be something the mission WRITES, not a "+
			"property of the filesystem it happens to be sitting on. A fix keyed on metadata refuses an "+
			"operator who copied a file and, on a box docs/00 §5 gives no terminal, that is a brick bought "+
			"with a backup.", oerr)
	}
	defer func() { _ = reopened.Close() }()

	if got := countRows(t, reopened); got != allRows {
		t.Fatalf("G-GEN-c FAILED: a byte-identical restore of the current generation returned %d rows of %d "+
			"(CONTRACT.md §2, P3).", got, allRows)
	}
	if verr := reopened.VerifyRecord(ctx); verr != nil {
		t.Fatalf("G-GEN-c FAILED: after a byte-identical restore the record no longer attests: %v", verr)
	}
	t.Logf("G-GEN-c PASS: a byte-identical restore of the current generation reopened with all %d rows.",
		allRows)
}

// TestGGenD_ACoherentRestoreOfTheWholeRunDirectoryStillServes — ANTI-VACUITY, half three, and the one that
// matters most. P2.
//
// THE CHEAPEST GREEN FOR G-GEN-a IS "REFUSE ANYTHING I HAVE NOT SEEN BEFORE", and it bricks every restored
// appliance. Here the WHOLE run directory goes back to gen1 together — the store and every companion, one
// coherent moment — which is what restoring a backup IS. The mission's record legitimately reads gen1's
// rows; the operator did this on purpose; the box must come up.
//
// THE LINE THIS UNIT DRAWS, STATED IN THE ARM RATHER THAN ONLY IN THE CONTRACT: incoherence is detectable
// and must be caught (G-GEN-a); a coherent rollback of everything is NOT detectable from inside the volume
// — ordering the two states needs a monotonic source the volume does not contain — and it must be served.
// The residual is real, it is stated in CONTRACT.md §5, and it is hardware-bound.
func TestGGenD_ACoherentRestoreOfTheWholeRunDirectoryStillServes(t *testing.T) {
	ctx := context.Background()
	m := newMission(t, "g-gen-d")
	_, snap1, _, snap2 := growToGen2(t, m)

	if len(snap1) == 0 || len(snap2) == 0 {
		t.Fatalf("SETUP: an empty run-directory snapshot")
	}
	restore(t, m.runDir, snap1)

	// MEASURED: the directory really is gen1 again, in full. An arm that "restored" a directory and left a
	// gen2 file behind would be running G-GEN-a and calling it G-GEN-d.
	now := snapshot(t, m.runDir)
	if len(now) != len(snap1) {
		t.Fatalf("SETUP: after the restore the run dir holds %d files, the gen1 snapshot had %d (%v vs %v)",
			len(now), len(snap1), sortedKeys(now), sortedKeys(snap1))
	}
	for rel, want := range snap1 {
		got, had := now[rel]
		if !had || !bytes.Equal(got, want) {
			t.Fatalf("SETUP: after the restore %s does not match the gen1 snapshot", rel)
		}
	}
	t.Logf("RESTORE: the whole run directory put back to gen1 — %d files, every one through a new inode with "+
		"a back-dated mtime (%v).", len(snap1), sortedKeys(snap1))

	reopened, oerr := m.open()
	if oerr != nil {
		t.Fatalf("G-GEN-d FAILED (CONTRACT.md §2, P2): the ENTIRE run directory was restored to one coherent "+
			"earlier moment — the sealed store and every companion together, which is what restoring a backup "+
			"is — and the box REFUSED to open: %v.\n"+
			"This is the cheapest wrong fix for 24SPILL-P27: \"refuse any store I have not seen before\". It "+
			"passes the rollback arm and bricks every restored appliance. docs/00 §3: \"an unattended "+
			"appliance that can destroy its own data on a misread signal is a worse failure than capture\", "+
			"and docs/00 §5 gives the operator no terminal to argue with.\n"+
			"A coherent whole-volume rollback is NOT detectable from inside the volume and this unit does not "+
			"ask for it (CONTRACT.md §5). What it asks for is that artefacts which DISAGREE are not served "+
			"silently.", oerr)
	}
	defer func() { _ = reopened.Close() }()

	if got := countRows(t, reopened); got != gen1Rows {
		t.Fatalf("G-GEN-d FAILED: a coherent restore to gen1 served %d rows, want gen1's %d — the restored "+
			"mission must be the one the operator restored.", got, gen1Rows)
	}
	if verr := reopened.VerifyRecord(ctx); verr != nil {
		t.Fatalf("G-GEN-d FAILED: after a coherent restore to gen1 the record does not attest: %v", verr)
	}
	// It must also still be USABLE. A fix could satisfy "reopens" by handing back a store that is no longer
	// extendable, which would leave the restored appliance alive and unable to record anything it then did.
	appendRows(t, reopened, allRows, 1)
	if got := countRows(t, reopened); got != gen1Rows+1 {
		t.Fatalf("G-GEN-d FAILED: a row appended after a coherent restore is not served (rows=%d, want %d) — "+
			"the restored mission reopened but is not usable.", got, gen1Rows+1)
	}
	if verr := reopened.VerifyRecord(ctx); verr != nil {
		t.Fatalf("G-GEN-d FAILED: the first row written after a coherent restore does not attest: %v", verr)
	}
	t.Logf("G-GEN-d PASS: a coherent restore of the whole run directory served gen1's %d rows and accepted "+
		"a new one, attested.", gen1Rows)
}
