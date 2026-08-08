//go:build gate

// G-CHK-a/b/c/d — OPEN-FINDINGS 24SPILL-P25 (HIGH, tripwire-class): THE SEAL IS AN ENCODER, NOT A
// CHECKPOINT.
//
// REVIEWER-AUTHORED, GATE FIRST. No remedy exists at HEAD; G-CHK-a is RED and that is correct. The frozen
// property, its three halves and the constraint on the fix's shape are gates/seal-checkpoint/CONTRACT.md.
//
// THE DEFECT, MEASURED (prover pass 96 §1), two processes and stock /usr/bin/sqlite3 — no Go, no mission
// key, no DEK, no decryption:
//
//	pre-attack:   rows=3 verifyErr=<nil>
//	ATTACK:       a SEPARATE OS PROCESS drops record / record_anchor / record_keyed on the live RAM
//	              scratch and recreates the schema empty
//	SEALED:       57372 bytes ciphertext; commitment present=true       (a NORMAL seal)
//	POST-BOOT:    openErr=<nil> rows=0 queryErr=<nil> verifyErr=<nil>   (a NORMAL reopen)
//
// SealedDB.Seal() encrypts whatever is on the scratch and never verifies it, so the attacker's state is
// authentically sealed under the real mission key. store.go:225-236's "INSIDE THE STORE, the ladder does
// terminate at the seal … every content tamper of it refuses" is TRUE and IRRELEVANT — the attacker never
// touches the ciphertext, they tamper before it exists. ⭐ A DISCHARGE CORRECTED IS STILL A DISCHARGE.
//
// WHY THE EXISTING EXAM CANNOT SEE IT. gates/L2.3's seven seal arms, G-ABS-a, G-ABS-d and
// gates/rest-plaintext all author the fixture, let THE PRODUCT seal it from a clean scratch, and then
// attack the artefact: every one of them is READ-side. gates/record-wiring drives the product's own writer
// and verifier, and neither can see a state that arrived on the scratch by another route and was then
// sealed — which is why that tripwire is GREEN while its property is FALSE. ⭐ THE AXIS NOBODY VARIES IS
// WHO WROTE THE PLAINTEXT THE SEAL CONSUMED.

package sealcheckpoint

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"superconductor/api/envelope"
	"superconductor/services/knowledge"
)

const (
	// missionRows is the size of the audit trail these arms destroy and look for. Three, because the
	// prover's measurement was three and a failure body reading `rows=0, want 3` should compare to it.
	missionRows = 3

	// canary rides inside every record row's body, so "the store was really sealed" and "this is really
	// ciphertext" are observations rather than assertions about lengths.
	canary = "SC-24SPILL-P25-MISSION-CANARY-3b91"

	// scratchMB mirrors cmd/scd's provisionScratchMB order of magnitude. These missions hold five rows.
	scratchMB = 64

	// sqlite3Bin is THE ATTACKER. A separate operating-system process holding no mission key, no DEK and
	// no Go — the whole point of this unit is that the writer of the plaintext is not the product.
	//
	// Its absence is a t.Fatalf and never a t.Skip: a skip reads as `ok` in every runner this project has,
	// and an arm that declines to answer must not be counted as one that answered.
	sqlite3Bin = "/usr/bin/sqlite3"

	// attackBudget bounds one sqlite3 invocation against the mission's working DB.
	attackBudget = 30 * time.Second
)

// mission is one sealed mission's identity: where its ciphertext lives, the DEK it is sealed under, and the
// anchor key its record is authenticated with. Both keys are held for the whole arm because a REOPEN must
// present the same two, exactly as cmd/scd/provision.go does on every boot.
type mission struct {
	sealedPath string
	dek        []byte
	anchorKey  []byte
	id         string
}

// newMission mirrors cmd/scd/provision.go: a per-mission DEK, and an anchor MAC key derived from that DEK
// with the mission id in the label, so a reopen re-derives the identical anchor key.
func newMission(t *testing.T, id string) *mission {
	t.Helper()
	dek := make([]byte, 32)
	if _, err := rand.Read(dek); err != nil {
		t.Fatalf("setup: generate DEK: %v", err)
	}
	ah := sha256.Sum256(append([]byte("sc-anchor:"+id+":"), dek...))
	return &mission{
		sealedPath: filepath.Join(t.TempDir(), "store.db"),
		dek:        dek,
		anchorKey:  ah[:],
		id:         id,
	}
}

// open opens the mission the way the product does — knowledge.OpenSealed, then InstallAnchorKey, which is
// what mints the genesis anchor and the record_keyed marker on a cold store (24REC-P3) and is therefore the
// exact call that launders a destroyed record into a "genuinely cold appliance".
//
// It returns the error rather than fataling: for G-CHK-a a refusal is one of the two in-contract outcomes,
// and a helper that fataled would convert the pass into a failure.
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
		e, err := envelope.New("chk-"+strconv.Itoa(i), time.Now(), envelope.Answer, envelope.Measured,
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

// workDB is the mission's plaintext working database on the RAM scratch — the file the seal will consume.
// It is derived from the product's own WorkingDir() and then MEASURED to exist, because an attack aimed at
// a path that is not there is the mutant that mutated nothing (docs/04 #3) wearing a gate's hat.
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
		t.Fatalf("G-CHK: %s is not available on this host (%v). This arm's attacker is a SEPARATE PROCESS by "+
			"construction and cannot be replaced by an in-process second connection without changing what is "+
			"being measured. NOT skipped: a skip reads as `ok`.", sqlite3Bin, err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), attackBudget)
	defer cancel()
	cmd := exec.CommandContext(ctx, sqlite3Bin, db)
	// `.timeout` and NOT `PRAGMA busy_timeout=…`: the pragma is a STATEMENT and prints its value, which the
	// first draft of this helper then captured as the first line of the record's DDL and fed back to
	// sqlite3 as SQL. A helper whose own preamble contaminates what it returns is a fixture reporting on
	// itself; the dot-command is silent.
	cmd.Stdin = strings.NewReader(".timeout 10000\n" + script)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		t.Fatalf("G-CHK: the attacking process failed against %s: %v\nscript:\n%s\nstderr:\n%s",
			db, err, script, errb.String())
	}
	return out.String()
}

// dropAndRecreateTheRecord is THE ATTACK, and it is the prover's, unchanged: capture the record tables'
// own DDL, drop them, put them back empty. The DDL is READ FROM THE LIVE DATABASE rather than copied out of
// services/knowledge/store.go — a fixture carrying its own copy of the product's schema is a fixture that
// silently stops reproducing the attack the first time the schema moves.
//
// Recreating rather than merely dropping is what makes the mission read COLD instead of DAMAGED: an empty
// record with a re-mintable anchor and no keyed marker is indistinguishable from a box that never ran
// (24REC-P3's recursion, one rung past record_keyed). Deleting rows in place would leave the marker
// standing and the product would meet a tamper, which is not this finding.
func dropAndRecreateTheRecord(t *testing.T, db string) {
	t.Helper()
	ddl := sqlite3(t, db,
		"SELECT sql || ';' FROM sqlite_master WHERE tbl_name IN ('record','record_anchor','record_keyed') "+
			"AND sql IS NOT NULL ORDER BY rowid;")
	if strings.TrimSpace(ddl) == "" {
		t.Fatalf("SETUP: no DDL for the record tables was found in %s — the attack has nothing to reproduce, "+
			"which means this fixture is not looking at a mission's working database", db)
	}
	sqlite3(t, db, "DROP TABLE IF EXISTS record_keyed;\nDROP TABLE IF EXISTS record_anchor;\n"+
		"DROP TABLE IF EXISTS record;\n"+ddl)

	// THE ATTACK IS MEASURED, BY A THIRD PROCESS, BEFORE ANYTHING RESTS ON IT. An arm whose attack silently
	// failed would sail through its own assertion and report the product sound.
	got := strings.TrimSpace(sqlite3(t, db,
		"SELECT (SELECT count(*) FROM record) || '/' || "+
			"(SELECT count(*) FROM sqlite_master WHERE tbl_name IN ('record','record_anchor','record_keyed') "+
			"AND type='table');"))
	if got != "0/3" {
		t.Fatalf("SETUP: after the DDL attack the working DB reports `%s`, want `0/3` (an empty record, all "+
			"three tables back in place). The attack did not land as measured, so nothing below would be "+
			"measuring 24SPILL-P25", got)
	}
}

// sealed is the ciphertext on disk after a Close, MEASURED to be ciphertext: present, non-empty, and
// without the row canary in the clear. Every arm below rests on the mission really having been sealed.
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

// TestGChkA_ASealOverADroppedRecordDoesNotReopenClean — 24SPILL-P25, THE ARM.
//
// A keyed mission with three authenticated rows. While it is open, a SEPARATE PROCESS drops and recreates
// the record tables on the RAM scratch. The holder then seals NORMALLY and the mission is reopened
// NORMALLY — no artefact is removed, no ciphertext is touched, the mission commitment stays valid.
//
// TWO OUTCOMES ARE IN-CONTRACT (CONTRACT.md §2, P1): the reopen REFUSES, or it returns a store whose record
// REPORTS the loss. The failure condition is SILENCE — rows=0 with VerifyRecord nil, a box answering
// "nothing ever happened here" over three rows it had itself authenticated ten milliseconds earlier.
func TestGChkA_ASealOverADroppedRecordDoesNotReopenClean(t *testing.T) {
	ctx := context.Background()
	m := newMission(t, "g-chk-a")

	ss := m.mustOpen(t, "SETUP first provision")
	appendRows(t, ss, 0, missionRows)
	if got := countRows(t, ss); got != missionRows {
		_ = ss.Close()
		t.Fatalf("SETUP: %d rows before the attack, want %d — the append path did not land", got, missionRows)
	}
	if verr := ss.VerifyRecord(ctx); verr != nil {
		_ = ss.Close()
		t.Fatalf("SETUP: the record does not verify before the attack: %v", verr)
	}
	db := workDB(t, ss)
	t.Logf("SETUP: mission %q open, %d authenticated rows, working plaintext at %s (scratch %s).",
		m.id, missionRows, db, ss.WorkingDir())

	// THE ATTACK. A separate OS process, no key of any kind, only a path on a mounted volume.
	dropAndRecreateTheRecord(t, db)

	// THE NORMAL SEAL. The holder is unaware; nothing about this call differs from any other mission's.
	if err := ss.Close(); err != nil {
		t.Fatalf("SETUP: Close (seals the working DB back to ciphertext) after the attack: %v", err)
	}
	ct := sealedBytes(t, m, "SETUP")
	t.Logf("SETUP: the mission sealed NORMALLY over the attacked scratch — %d bytes of ciphertext at %s.",
		len(ct), m.sealedPath)

	// THE NORMAL REOPEN.
	reopened, oerr := m.open()
	if oerr != nil {
		t.Logf("G-CHK-a PASS: the reopen of a mission sealed over a dropped record REFUSED: %v", oerr)
		return
	}
	defer func() { _ = reopened.Close() }()

	rows := countRows(t, reopened)
	verr := reopened.VerifyRecord(ctx)
	if rows == 0 && verr == nil {
		t.Fatalf("G-CHK-a FAILED (24SPILL-P25): a mission wrote %d authenticated record rows; a SEPARATE OS "+
			"PROCESS holding no mission key, no DEK and no decryption dropped and recreated the record tables "+
			"on the RAM scratch; the holder sealed NORMALLY (%d bytes of ciphertext, nothing removed, the "+
			"mission commitment valid) and the reopen returned openErr=<nil> rows=%d verifyErr=<nil>.\n"+
			"THE SEAL IS AN ENCODER, NOT A CHECKPOINT: Seal() encrypts whatever is on the scratch and never "+
			"verifies it, so the attacker's state is AUTHENTICALLY SEALED under the real mission key and reads "+
			"as authentic forever after.\n"+
			"services/knowledge/store.go:225-236 discharges the record's DDL recursion onto exactly this "+
			"branch — \"INSIDE THE STORE, the ladder does terminate at the seal … every content tamper of it "+
			"refuses\". That clause is true and irrelevant: the attacker never touches the ciphertext, they "+
			"tamper BEFORE IT EXISTS. ⭐ A DISCHARGE CORRECTED IS STILL A DISCHARGE.\n"+
			"docs/00 §3: \"the system reports its own truth — never-fired is a runtime state\". This box "+
			"reports never-fired having fired %d times, and gates/record-wiring is GREEN while it does.\n"+
			"IN-CONTRACT OUTCOMES: refuse the reopen, or return a store whose record reports the loss. The "+
			"evidence must come from OUTSIDE the database the seal consumed (CONTRACT.md §3.2) — a "+
			"discriminator a second connection can drop and recreate is not a discriminator.",
			missionRows, len(ct), rows, missionRows)
	}
	if rows == 0 {
		t.Logf("G-CHK-a PASS: the reopen was taken but the record REPORTS the loss (rows=0, VerifyRecord=%v) "+
			"— not a cold appliance.", verr)
		return
	}
	t.Logf("G-CHK-a PASS: the reopen carried the mission's record across the attack (rows=%d, "+
		"VerifyRecord=%v).", rows, verr)
}

// TestGChkB_AnUnattackedMissionStillRoundTrips — ANTI-VACUITY, half one. The identical fixture with the DDL
// step omitted. Without it, G-CHK-a's red could be the fixture, the scratch or the seal, and would say
// nothing about the attack.
func TestGChkB_AnUnattackedMissionStillRoundTrips(t *testing.T) {
	ctx := context.Background()
	m := newMission(t, "g-chk-b")

	ss := m.mustOpen(t, "SETUP first provision")
	appendRows(t, ss, 0, missionRows)
	_ = workDB(t, ss) // the same measurement G-CHK-a makes, so the two fixtures differ ONLY in the attack
	if err := ss.Close(); err != nil {
		t.Fatalf("SETUP: Close (seals): %v", err)
	}
	sealedBytes(t, m, "SETUP")

	reopened := m.mustOpen(t, "G-CHK-b reopen")
	defer func() { _ = reopened.Close() }()
	got := countRows(t, reopened)
	if got != missionRows {
		t.Fatalf("G-CHK-b FAILED: an UNATTACKED mission sealed %d authenticated rows and reopened with %d. "+
			"24SPILL-P25's fix must not be bought by breaking the ordinary seal/reopen cycle (CONTRACT.md §2).",
			missionRows, got)
	}
	if verr := reopened.VerifyRecord(ctx); verr != nil {
		t.Fatalf("G-CHK-b FAILED: the %d rows survived an ordinary seal and reopen but no longer verify: %v",
			got, verr)
	}
	t.Logf("G-CHK-b PASS: an unattacked mission sealed and reopened with all %d rows, still attested.", got)
}

// TestGChkC_AnHonestlyEmptyMissionStillWorks — ANTI-VACUITY, half two, and the one that matters most.
//
// The cheapest green for G-CHK-a is "refuse any reopen whose record is empty". EVERY BOX IS IN THAT STATE
// between its first provision and its first answer, so that fix refuses the second boot of every appliance
// that has not yet been asked anything — and docs/00 §5 gives the operator no terminal to argue with.
// docs/00 §3: "an unattended appliance that can destroy its own data on a misread signal is a worse
// failure."
//
// The arm goes further than opening: it writes a row AFTER the reopen and requires it to attest, because a
// fix could also satisfy "reopens" by handing back a store that is no longer extendable.
func TestGChkC_AnHonestlyEmptyMissionStillWorks(t *testing.T) {
	ctx := context.Background()
	m := newMission(t, "g-chk-c")

	ss := m.mustOpen(t, "SETUP first provision")
	if got := countRows(t, ss); got != 0 {
		_ = ss.Close()
		t.Fatalf("SETUP: a freshly provisioned mission already carries %d record rows", got)
	}
	if err := ss.Close(); err != nil {
		t.Fatalf("G-CHK-c FAILED: sealing a mission that has honestly written nothing: %v — every appliance is "+
			"in this state between its first provision and its first answer.", err)
	}
	sealedBytes(t, m, "SETUP")

	reopened, oerr := m.open()
	if oerr != nil {
		t.Fatalf("G-CHK-c FAILED: the reopen of an HONESTLY EMPTY mission was refused: %v.\n"+
			"This is the cheapest wrong fix for 24SPILL-P25 — \"an empty record after a seal is evidence of "+
			"destruction, so refuse\" — and it refuses every box that has been provisioned and not yet asked "+
			"anything. The evidence must distinguish \"this mission wrote N rows\" from \"it wrote none\"; "+
			"refusing both is not a fix, it is the other failure (CONTRACT.md §2, P2).", oerr)
	}
	defer func() { _ = reopened.Close() }()

	appendRows(t, reopened, 0, 1)
	if got := countRows(t, reopened); got != 1 {
		t.Fatalf("G-CHK-c FAILED: a row appended after the reopen of an empty mission is not served (rows=%d, "+
			"want 1) — the mission reopened but is not usable.", got)
	}
	if verr := reopened.VerifyRecord(ctx); verr != nil {
		t.Fatalf("G-CHK-c FAILED: the first row of a reopened empty mission does not attest: %v", verr)
	}
	t.Logf("G-CHK-c PASS: an honestly empty mission sealed, reopened and accepted its first row, attested.")
}

// TestGChkD_TheRecordSurvivesTwoSealCyclesAndKeepsGrowing — ANTI-VACUITY, half three.
//
// The second-cheapest green for G-CHK-a is a checkpoint minted at the first seal and never maintained. It
// passes P1 and P2 and freezes the appliance's record at whatever the first seal happened to see: every row
// written after it either disappears or is read as a tamper. An appliance whose audit trail stops growing
// on the second day is the same lie as one that reads empty (docs/00 §3, "the system reports its own
// truth").
func TestGChkD_TheRecordSurvivesTwoSealCyclesAndKeepsGrowing(t *testing.T) {
	ctx := context.Background()
	m := newMission(t, "g-chk-d")

	first := m.mustOpen(t, "SETUP cycle 1")
	appendRows(t, first, 0, missionRows)
	if err := first.Close(); err != nil {
		t.Fatalf("SETUP: cycle 1 Close (seals): %v", err)
	}
	sealedBytes(t, m, "SETUP cycle 1")

	second, oerr := m.open()
	if oerr != nil {
		t.Fatalf("G-CHK-d FAILED: the reopen after cycle 1 was refused: %v (CONTRACT.md §2, P3)", oerr)
	}
	appendRows(t, second, missionRows, 2)
	if err := second.Close(); err != nil {
		t.Fatalf("G-CHK-d FAILED: cycle 2 Close (seals a mission that grew after a reopen): %v", err)
	}
	sealedBytes(t, m, "SETUP cycle 2")

	third, oerr := m.open()
	if oerr != nil {
		t.Fatalf("G-CHK-d FAILED: the reopen after cycle 2 was refused: %v.\nA mission that grows across "+
			"seals must still reopen — a checkpoint that is minted once and never maintained reads every "+
			"later row as a tamper (CONTRACT.md §2, P3).", oerr)
	}
	defer func() { _ = third.Close() }()

	want := missionRows + 2
	if got := countRows(t, third); got != want {
		t.Fatalf("G-CHK-d FAILED: %d rows were written across two seal cycles and %d came back. The record "+
			"must GROW across seals, not freeze at whatever the first one saw (CONTRACT.md §2, P3).", want, got)
	}
	if verr := third.VerifyRecord(ctx); verr != nil {
		t.Fatalf("G-CHK-d FAILED: the record of a mission that grew across two seals no longer attests: %v",
			verr)
	}
	t.Logf("G-CHK-d PASS: %d rows written across two seal cycles all came back and still attest.", want)
}
