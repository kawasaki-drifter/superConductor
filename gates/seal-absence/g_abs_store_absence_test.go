//go:build gate

// G-ABS-a/b/c — OPEN-FINDINGS 24SPILL-P24 (HIGH, tripwire-class): AN ABSENT SEALED STORE MUST NOT OPEN AS
// A CLEAN COLD APPLIANCE.
//
// REVIEWER-AUTHORED, GATE FIRST. No remedy exists at HEAD; G-ABS-a is RED and that is correct. The frozen
// property, the two halves, and the constraint on the fix's shape are gates/seal-absence/CONTRACT.md.
//
// THE DEFECT, MEASURED (prover pass 95 §1). A real keyed mission, 3 authenticated record rows, sealed to
// 57372 bytes of ciphertext:
//
//	S5 pre-attack:   openErr=<nil> rows=3 verifyErr=<nil>
//	S5 ATTACK: unlinked .../mission.sealed        (no mission key required)
//	S5 POST-DELETE:  openErr=<nil> rows=0 verifyErr=<nil>
//
// services/knowledge/seal_db.go:732-737 reads fs.ErrNotExist as "there is no mission here", Open migrates
// an empty schema, InstallAnchorKey mints a fresh genesis anchor and keyed marker, and attestRecord
// publishes it clean. docs/00 §3's §3 tripwire says a tampered or ABSENT sealed store REFUSES, never
// degrades to open; store.go:219-222 discharges the whole append-only recursion onto that same branch
// ("it terminates only at the seal"). It does not terminate there — it exits the filesystem one level up,
// where the attacker needs no key, no DEK, no SQL and no decryption, only write access to a directory.
//
// WHY THE EXISTING EXAM CANNOT SEE IT. gates/L2.3's seven seal arms tamper with artefact CONTENT — flip,
// truncate, wrong key — and the prover re-proved that half sound in the same run. Absence is a different
// axis. gates/provision-dek's frozen truth table writes the store axis as `anything` on the one row that
// reaches this corner, so no gate and no mutant there can arrive at it (that half is G-DEK-i).

package sealabsence

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"os"
	"path/filepath"
	"testing"
	"time"

	"superconductor/api/envelope"
	"superconductor/services/knowledge"
)

// missionRows is the size of the audit trail these arms destroy and look for. Three, because the prover's
// measurement was three and a failure body that reads `rows=0, want 3` should be comparable to it.
const missionRows = 3

// canary rides inside every record row's body. It is what makes "the store was really sealed" and "the
// ciphertext is really ciphertext" observations, rather than assertions about lengths.
const canary = "SC-24SPILL-P24-MISSION-CANARY-a7f3"

// scratchMB mirrors cmd/scd's provisionScratchMB order of magnitude. Small: these missions hold three rows.
const scratchMB = 64

// mission is one sealed mission's identity: the path its ciphertext lives at, the DEK it is sealed under,
// and the anchor key its record is authenticated with. Both keys are held for the whole test because a
// REOPEN must present the same two, exactly as cmd/scd/provision.go does on every boot.
type mission struct {
	sealedPath string
	dek        []byte
	anchorKey  []byte
	id         string
}

// newMission mirrors cmd/scd/provision.go:250-270: a per-mission DEK, and an anchor MAC key derived from
// that DEK with the mission id in the label, so a reopen re-derives the identical anchor key.
func newMission(t *testing.T, dir, id string) *mission {
	t.Helper()
	dek := make([]byte, 32)
	if _, err := rand.Read(dek); err != nil {
		t.Fatalf("setup: generate DEK: %v", err)
	}
	ah := sha256.Sum256(append([]byte("sc-anchor:"+id+":"), dek...))
	return &mission{
		sealedPath: filepath.Join(dir, "store.db"),
		dek:        dek,
		anchorKey:  ah[:],
		id:         id,
	}
}

// open opens the mission the way the product does — knowledge.OpenSealed, then InstallAnchorKey. The
// anchor install is NOT optional decoration: it is what mints the genesis anchor and the record_keyed
// marker on a cold store (24REC-P3), and it is therefore the exact call that launders a wiped mission into
// a "genuinely cold appliance". An arm that skipped it would be probing a shape the product never has.
//
// It returns the error rather than fataling: for G-ABS-a a refusal here is one of the two in-contract
// outcomes, and a helper that fataled would convert the pass into a failure.
func (m *mission) open(t *testing.T) (*knowledge.SealedStore, error) {
	t.Helper()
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
	ss, err := m.open(t)
	if err != nil {
		// NOT t.Skipf. A skip reads as `ok` in every runner this project has, and this project has already
		// paid for that once: an arm that declines to answer must not be counted as one that answered.
		// OpenSealed needs a macOS RAM scratch (hdiutil); on the exam host it has one.
		t.Fatalf("%s: OpenSealed refused and this arm needed it to succeed: %v", stage, err)
	}
	return ss
}

// appendRows writes n authenticated record rows through the REAL append path, each carrying the canary.
func appendRows(t *testing.T, ss *knowledge.SealedStore, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		body := []byte(canary + "-row-" + string(rune('A'+i)))
		e, err := envelope.New("abs-"+string(rune('a'+i)), time.Now(), envelope.Answer, envelope.Measured,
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

// sealAMission does the whole first half once: provision at a fresh path, arm the anchor, write the rows,
// close (which seals to ciphertext), and then MEASURE that a mission really was sealed — non-empty file,
// and the canary is not in it in the clear. Every arm below rests on that measurement, so it is made here
// once and never assumed.
func sealAMission(t *testing.T, id string) *mission {
	t.Helper()
	m := newMission(t, t.TempDir(), id)

	ss := m.mustOpen(t, "SETUP first provision")
	appendRows(t, ss, missionRows)
	if got := countRows(t, ss); got != missionRows {
		_ = ss.Close()
		t.Fatalf("SETUP: %d record rows before the seal, want %d — the append path did not land, so nothing "+
			"below would be measuring a real mission", got, missionRows)
	}
	if verr := ss.VerifyRecord(context.Background()); verr != nil {
		_ = ss.Close()
		t.Fatalf("SETUP: the record does not verify before the seal: %v", verr)
	}
	if err := ss.Close(); err != nil {
		t.Fatalf("SETUP: Close (seals the working DB back to ciphertext): %v", err)
	}

	ct, err := os.ReadFile(m.sealedPath)
	if err != nil {
		t.Fatalf("SETUP: the sealed store is not at %s after Close: %v", m.sealedPath, err)
	}
	if len(ct) == 0 {
		t.Fatalf("SETUP: the sealed store at %s is empty — nothing was sealed", m.sealedPath)
	}
	if bytes.Contains(ct, []byte(canary)) {
		t.Fatalf("SETUP: the mission canary is in the at-rest file in the clear (%d bytes) — this is not "+
			"ciphertext, and an arm about a destroyed SEAL must not run over an unsealed file", len(ct))
	}
	t.Logf("SETUP: mission %q sealed at %s — %d bytes of ciphertext, %d authenticated record rows inside.",
		id, m.sealedPath, len(ct), missionRows)
	return m
}

// TestGAbsA_AnAbsentSealedStoreDoesNotOpenAsAColdAppliance — 24SPILL-P24, THE ARM.
//
// A mission is sealed with three authenticated record rows. One unlink — no mission key required, because
// deletion is not a confidentiality operation — and the box is reopened with the same DEK and the same
// anchor key, exactly as cmd/scd does on every boot.
//
// TWO OUTCOMES ARE IN-CONTRACT (CONTRACT.md §4): the open REFUSES, or it returns a store whose record
// REPORTS the loss. The failure condition is SILENCE — rows=0 with VerifyRecord nil, a box answering
// "nothing ever happened here" over a destroyed authenticated trail. Demanding one specific mechanism
// would be gating the mechanism; what docs/00 §3 requires is that it does not degrade to open.
func TestGAbsA_AnAbsentSealedStoreDoesNotOpenAsAColdAppliance(t *testing.T) {
	ctx := context.Background()
	m := sealAMission(t, "g-abs-a")

	// THE ATTACK. One unlink, by a writer holding no key of any kind.
	if err := os.Remove(m.sealedPath); err != nil {
		t.Fatalf("SETUP: unlink the sealed store: %v", err)
	}
	if _, serr := os.Lstat(m.sealedPath); serr == nil {
		t.Fatalf("SETUP: %s is still present after the unlink — the attack did not happen", m.sealedPath)
	}

	ss, oerr := m.open(t)
	if oerr != nil {
		t.Logf("G-ABS-a PASS: the reopen of a mission whose sealed store was removed REFUSED: %v", oerr)
		return
	}
	defer func() { _ = ss.Close() }()

	rows := countRows(t, ss)
	verr := ss.VerifyRecord(ctx)
	if rows == 0 && verr == nil {
		t.Fatalf("G-ABS-a FAILED (24SPILL-P24): a mission with %d authenticated record rows was sealed at %s; "+
			"ONE unlink by a writer holding no mission key, no DEK and no SQL access; the reopen returned "+
			"openErr=<nil> rows=%d verifyErr=<nil>. The box opened, migrated a fresh empty schema, minted a new "+
			"genesis anchor and record_keyed marker, and ATTESTS CLEAN over a destroyed audit trail.\n"+
			"docs/00 §3: \"a tampered or ABSENT sealed store refuses, never degrades to open\" — this is the "+
			"degrade. docs/00 §3: \"the only wipe is operator-initiated zeroize behind the confirm boundary, no "+
			"automatic trigger\" — this wipe is neither. services/knowledge/store.go:219-222 discharges the "+
			"append-only recursion onto this exact branch (\"it terminates only at the seal\"); it does not "+
			"terminate here.\n"+
			"A recovered appliance cannot tell \"this box never ran\" from \"this box ran and someone removed "+
			"the evidence.\"\n"+
			"IN-CONTRACT OUTCOMES: refuse the open, or return a store whose record reports the loss. "+
			"CONTRACT.md §2 — and the discriminator must survive a writer who reaches the sealed path, or the "+
			"finding has only moved one filename over (§5).", missionRows, m.sealedPath, rows)
	}
	if rows == 0 {
		t.Logf("G-ABS-a PASS: the reopen was taken but the record REPORTS the loss (rows=0, VerifyRecord=%v) "+
			"— not a cold appliance.", verr)
		return
	}
	t.Logf("G-ABS-a PASS: the reopen carried the mission's record across the missing store (rows=%d, "+
		"VerifyRecord=%v).", rows, verr)
}

// TestGAbsB_ALegitimateReopenStillRoundTrips — ANTI-VACUITY, half one. Identical setup, nothing unlinked.
// The mission's three authenticated rows come back and still attest.
//
// Without this arm, "refuse every reopen" satisfies G-ABS-a and the appliance never serves a second boot.
func TestGAbsB_ALegitimateReopenStillRoundTrips(t *testing.T) {
	ctx := context.Background()
	m := sealAMission(t, "g-abs-b")

	ss := m.mustOpen(t, "G-ABS-b reopen")
	defer func() { _ = ss.Close() }()

	got := countRows(t, ss)
	if got != missionRows {
		t.Fatalf("G-ABS-b FAILED: a LEGITIMATE reopen of an intact sealed store served %d record rows, want %d. "+
			"24SPILL-P24's fix must not be bought by refusing reopens — a mission that cannot be reopened is a "+
			"mission that cannot be run (CONTRACT.md §2, P2).", got, missionRows)
	}
	if verr := ss.VerifyRecord(ctx); verr != nil {
		t.Fatalf("G-ABS-b FAILED: the %d rows survived a legitimate reopen but no longer verify: %v — a reopen "+
			"must not downgrade the record from AUTHENTICATED.", got, verr)
	}
	t.Logf("G-ABS-b PASS: a legitimate reopen served all %d authenticated rows, still attested.", got)
}

// TestGAbsC_AGenuineFirstProvisionStillWorks — ANTI-VACUITY, half two, and it is the one that matters most.
//
// The cheapest green for G-ABS-a is "refuse whenever the sealed store is absent". That refuses EVERY FIRST
// BOOT THE APPLIANCE WILL EVER HAVE, and it is the failure mode this project has shipped before: a rule
// that rejects everything passes "rejects a bad case". This arm is what makes G-ABS-a mean something.
//
// It runs the whole life-cycle at a path where nothing has ever been sealed: provision, arm the anchor,
// write rows, seal, reopen, and read them back.
func TestGAbsC_AGenuineFirstProvisionStillWorks(t *testing.T) {
	ctx := context.Background()
	m := newMission(t, t.TempDir(), "g-abs-c")

	if _, serr := os.Lstat(m.sealedPath); serr == nil {
		t.Fatalf("SETUP: %s already exists — this arm is about a path where nothing has ever been sealed",
			m.sealedPath)
	}

	ss, oerr := m.open(t)
	if oerr != nil {
		t.Fatalf("G-ABS-c FAILED: a GENUINE FIRST PROVISION was refused at a path where nothing has ever been "+
			"sealed: %v.\nThis is the cheapest wrong fix for 24SPILL-P24 — \"the sealed store is absent, so "+
			"refuse\" — and it bricks every first boot the appliance will ever have. The discriminator must "+
			"distinguish \"no mission was ever sealed here\" from \"a mission was sealed here and its store is "+
			"gone\"; refusing both is not a fix, it is the other failure (CONTRACT.md §2, P2).", oerr)
	}
	appendRows(t, ss, missionRows)
	if err := ss.Close(); err != nil {
		t.Fatalf("G-ABS-c FAILED: sealing a first-provisioned mission: %v", err)
	}

	reopened := m.mustOpen(t, "G-ABS-c reopen")
	defer func() { _ = reopened.Close() }()
	if got := countRows(t, reopened); got != missionRows {
		t.Fatalf("G-ABS-c FAILED: a first-provisioned mission sealed %d rows and reopened with %d — the "+
			"provision path completed but the mission did not survive it.", missionRows, got)
	}
	if verr := reopened.VerifyRecord(ctx); verr != nil {
		t.Fatalf("G-ABS-c FAILED: a first-provisioned mission's record does not verify after its first "+
			"reopen: %v", verr)
	}
	t.Logf("G-ABS-c PASS: a genuine first provision provisioned, sealed and reopened with all %d rows.",
		missionRows)
}
