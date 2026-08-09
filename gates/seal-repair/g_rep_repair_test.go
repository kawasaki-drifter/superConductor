//go:build gate

// G-REP-a/b/c/d — OPEN-FINDINGS 24SPILL-P29 (HIGH): ONE `rm` OF A 106-BYTE COMPANION PERMANENTLY DENIES AN
// INTACT MISSION, AND THE ONLY ACT THE BOX NAMES THAT RESTORES SERVICE DESTROYS IT.
//
// REVIEWER-AUTHORED, GATE FIRST. No remedy exists at HEAD; G-REP-a and G-REP-b are RED and that is correct.
// The frozen property, its four halves, the constraint on the fix's shape and the residuals this unit
// deliberately does NOT close are gates/seal-repair/CONTRACT.md.
//
// ⭐ A RECOVERY ROUTE GRADED BY WHETHER THE BOX OPENS IS NOT GRADED AT ALL — THE VERDICT IS WHETHER THE
// MISSION SURVIVED.
//
// THE DEFECT, MEASURED (prover pass 98 §1) against the real cmd/scd — no mission key, no DEK, no decryption,
// no SQL, one unlink:
//
//	AFTER removing the COMPANION ONLY: store.db=57481 B (intact)  store.db.mission=ABSENT
//	  => REFUSES to open: "the mission commitment beside it is GONE"     (row 1 of the matrix)
//	  => boots 2, 3, 4 all refuse; mission still at rest 57417 B, valid, decryptable, this box holds the key
//	ROUTE CENSUS: rm companion, keep mission -> opens=false, mission present
//	              rm BOTH (the named act)    -> opens=true,  mission ABSENT
//
// THE REFUSAL IS NOT THE DEFECT — serving an absent companion beside a present store is the one-`rm` bypass
// and would make the whole 24SPILL-P27 fix a comment (G-REP-c holds that line). The defect is that a state
// reachable by ONE unprivileged write has no recovery that preserves the mission, on a box holding
// everything needed to produce one: the key, the store, and the store's own generation, which
// decodeSealEnvelope has already read at the moment of the refusal.
//
// WHY NO EXISTING ARM REACHES IT. G-GEN-a…-e vary WHICH GENERATION of the ciphertext stands at the path with
// BOTH artefacts present; G-ABS-a/-d/-e attack the STORE's absence — the mission is already gone there,
// which is exactly why G-ABS-e's act extractor is safe there and certifies its own destruction here;
// gates/L2.3 (×7) attacks CONTENT under a foreign key. And no mutant can express this one: nothing here is a
// deletable statement, and row 1 of checkSealGeneration's matrix is individually correct. What is missing is
// a route that does not exist.
//
// THE AXIS WAS THE REVIEWER'S AND WAS NOT TAKEN. ⭐ AN OBLIGATION TO NAME AN ACT IS NOT AN OBLIGATION THAT
// THE ACT WORKS: gates/seal-generation/CONTRACT.md §6.2 — r64's, mine — asked for the operator act to be
// NAMED and never for it to return the mission, and §4's five arms varied one axis while the builder's own
// §5 table named the axis none of them varied.

package sealrepair

import (
	"bytes"
	"context"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"superconductor/api/envelope"
	"superconductor/services/knowledge"
)

const (
	// missionRows is how many authenticated record rows the fixture seeds. They are the whole verdict: a
	// recovery act is graded by whether THESE come back, never by whether the box opened (CONTRACT.md §2 P3).
	missionRows = 5

	// canary rides inside every row body, so "the mission survived" is an observation of the mission's own
	// content and not an arithmetic coincidence about a count.
	canary = "SC-24SPILL-P29-MISSION-CANARY-b31d"

	// repairMarker is the one signature this contract freezes (CONTRACT.md §3.5). The refusal an operator
	// sees must carry EXACTLY ONE line of this form, and the rest of that line must be a complete command
	// they can run at a box with no terminal and no interactive prompt.
	repairMarker = "SC-REPAIR-ACT:"

	// pbkdf2Rounds / scratchMB mirror cmd/scd (provision.go): the fixture must derive the SAME DEK the
	// shipped binary derives, or the mission it seeds is not the mission the box opens.
	pbkdf2Rounds = 210_000
	scratchMB    = 64

	bootBudget  = 45 * time.Second
	stopBudget  = 45 * time.Second
	actBudget   = 60 * time.Second
	buildBudget = 5 * time.Minute
)

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// The fixture: a boot-level mission that HAS a record.
//
// gates/seal-checkpoint/CONTRACT.md §5 had to decline a delivery arm because the only production writers of
// a record row are the three verbs and this exam has no engine (H-r63-1, H-b64-1). The way through is to
// seed the rows through the library under the DEK the binary itself derives — PBKDF2-HMAC-SHA256, 210 000
// rounds, salt `sc-mission:<id>`, 32 B; anchor key sha256("sc-anchor:"+id+":" ‖ dek) — so the box that boots
// afterwards opens a mission with an authenticated trail. Without that, "the mission survived" is not
// observable at the delivery surface at all, and this unit's entire verdict is that it survived.
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

// box is one appliance: a run directory, the operator's key material beside it, and the derived custody the
// fixture needs to look inside the mission the way the box does.
type box struct {
	runDir    string
	keyFile   string
	storePath string
	missionID string
	dek       []byte
	anchorKey []byte
}

func newBox(t *testing.T, tag string) *box {
	t.Helper()
	work := t.TempDir()
	runDir := filepath.Join(work, "run-"+tag)
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		t.Fatalf("SETUP: run dir: %v", err)
	}
	keyFile := filepath.Join(work, "mission.key")
	material := []byte(canary + "-operator-key-material-" + tag)
	if err := os.WriteFile(keyFile, material, 0o600); err != nil {
		t.Fatalf("SETUP: mission key material: %v", err)
	}
	missionID := "rep-" + tag
	dek, err := pbkdf2.Key(sha256.New, string(material), []byte("sc-mission:"+missionID), pbkdf2Rounds, 32)
	if err != nil {
		t.Fatalf("SETUP: derive mission DEK the way cmd/scd does: %v", err)
	}
	ah := sha256.Sum256(append([]byte("sc-anchor:"+missionID+":"), dek...))
	return &box{
		runDir:    runDir,
		keyFile:   keyFile,
		storePath: filepath.Join(runDir, "store.db"),
		missionID: missionID,
		dek:       dek,
		anchorKey: ah[:],
	}
}

// open opens the mission the way the product does, returning the error rather than fataling: for several
// arms below a refusal is the expected outcome and a helper that fataled would turn a pass into a failure.
func (b *box) open() (*knowledge.SealedStore, error) {
	ss, err := knowledge.OpenSealed(b.storePath, b.dek, b.missionID, scratchMB)
	if err != nil {
		return nil, err
	}
	if aerr := ss.InstallAnchorKey(b.anchorKey); aerr != nil {
		_ = ss.Close()
		return nil, aerr
	}
	return ss, nil
}

// seedMission writes missionRows authenticated rows through the REAL append path and seals. After it, the
// run directory holds a sealed mission and whatever companions the seal publishes beside it.
func seedMission(t *testing.T, b *box) {
	t.Helper()
	ss, err := b.open()
	if err != nil {
		t.Fatalf("SETUP: seeding open of a virgin run dir was refused: %v", err)
	}
	for i := 0; i < missionRows; i++ {
		body := []byte(rowBody(i))
		e, eerr := envelope.New("rep-"+strconv.Itoa(i), time.Now(), envelope.Answer, envelope.Measured,
			envelope.Producer{Model: "m", Tier: "T1", PromptVersion: "v1"}, body)
		if eerr != nil {
			_ = ss.Close()
			t.Fatalf("SETUP: build envelope %d: %v", i, eerr)
		}
		if aerr := ss.Append(context.Background(), e); aerr != nil {
			_ = ss.Close()
			t.Fatalf("SETUP: append record row %d: %v", i, aerr)
		}
	}
	if cerr := ss.Close(); cerr != nil {
		t.Fatalf("SETUP: seeding Close (seals): %v", cerr)
	}
	// MEASURED to be a seal. An arm about an at-rest artefact that ran over a plaintext would have measured
	// nothing: the canary must NOT be readable in the file the box leaves behind.
	ct, rerr := os.ReadFile(b.storePath)
	if rerr != nil {
		t.Fatalf("SETUP: no sealed store at %s after the seeding Close: %v", b.storePath, rerr)
	}
	if len(ct) == 0 {
		t.Fatalf("SETUP: the sealed store at %s is empty — nothing was sealed", b.storePath)
	}
	if bytes.Contains(ct, []byte(canary)) {
		t.Fatalf("SETUP: the mission canary is in the at-rest file in the clear (%d B) — this is not ciphertext",
			len(ct))
	}
}

func rowBody(i int) string { return canary + "-row-" + strconv.Itoa(i) }

// assertMissionIntact is THE VERDICT OF THIS UNIT, and it is deliberately not `openErr == nil`.
//
// ⭐ A COLD PROVISION OVER A DESTROYED MISSION OPENS PERFECTLY. So this asserts what SURVIVED: every one of
// the mission's own canary rows is still served, and the authenticated record still attests over them. The
// row count is asserted as "all of them are present", never as an exact total, so a repair that appends its
// own audit row to the record passes unchanged (CONTRACT.md §3.6).
func assertMissionIntact(t *testing.T, b *box, stage string) {
	t.Helper()
	ss, err := b.open()
	if err != nil {
		t.Fatalf("%s: the mission could not be opened at all: %v", stage, err)
	}
	defer func() { _ = ss.Close() }()

	rows, qerr := ss.Query(context.Background(), knowledge.Query{Limit: knowledge.MaxLimit})
	if qerr != nil {
		t.Fatalf("%s: querying the record: %v", stage, qerr)
	}
	seen := map[string]bool{}
	for _, r := range rows {
		seen[string(r.Body)] = true
	}
	missing := []string{}
	for i := 0; i < missionRows; i++ {
		if !seen[rowBody(i)] {
			missing = append(missing, rowBody(i))
		}
	}
	if len(missing) > 0 {
		t.Fatalf("%s: THE MISSION DID NOT SURVIVE. %d of the mission's %d authenticated rows are gone "+
			"(missing: %v; the record now carries %d rows). A store that opens is not a mission that survived — "+
			"a cold provision over a destroyed mission opens perfectly, and that is the state 24SPILL-P24 "+
			"exists to refuse (CONTRACT.md §2 P3).", stage, len(missing), missionRows, missing, len(rows))
	}
	if verr := ss.VerifyRecord(context.Background()); verr != nil {
		t.Fatalf("%s: the mission's %d rows are all present but the record no longer attests: %v",
			stage, missionRows, verr)
	}
}

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// The boot harness — the shipped binary, the operator's own invocation.
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("cwd: %v", err)
	}
	for {
		if _, serr := os.Stat(filepath.Join(dir, "go.mod")); serr == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("no go.mod above %s", dir)
		}
		dir = parent
	}
}

func buildSCD(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "scd")
	ctx, cancel := context.WithTimeout(context.Background(), buildBudget)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "build", "-o", bin, "./cmd/scd")
	cmd.Dir = repoRoot(t)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	if err := cmd.Run(); err != nil {
		t.Fatalf("`go build ./cmd/scd` failed: %v\n%s", err, out.String())
	}
	return bin
}

type bootOutcome struct {
	served  bool
	addr    string
	exitMsg string
	log     string
}

// bootOnce starts scd against the box with the operator's own sealed-mission invocation and waits for it
// either to publish its address or to leave. A boot that served is SIGTERM'd and reaped, because the
// mission's ciphertext and its companions are only republished at the clean-shutdown Seal.
//
// The stale-address trap is closed here rather than in the arms: the address file survives a previous boot,
// so a refusing boot would be read as "served" off its predecessor's file — this finding's own failure mode
// wearing the gate's hat.
func bootOnce(t *testing.T, bin string, b *box) bootOutcome {
	t.Helper()
	addrPath := filepath.Join(b.runDir, "address")
	if err := os.Remove(addrPath); err != nil && !os.IsNotExist(err) {
		t.Fatalf("clearing stale %s: %v", addrPath, err)
	}

	cmd := exec.Command(bin, "-run-dir", b.runDir, "-mission-key-file", b.keyFile, "-mission-id", b.missionID)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	if err := cmd.Start(); err != nil {
		t.Fatalf("start scd: %v", err)
	}
	waited := make(chan error, 1)
	go func() { waited <- cmd.Wait() }()

	deadline := time.Now().Add(bootBudget)
	for {
		if raw, rerr := os.ReadFile(addrPath); rerr == nil && strings.TrimSpace(string(raw)) != "" {
			_ = cmd.Process.Signal(syscall.SIGTERM)
			select {
			case <-waited:
			case <-time.After(stopBudget):
				_ = cmd.Process.Kill()
				<-waited
				t.Fatalf("scd did not exit within %s of SIGTERM; the mission may not have sealed.\n%s",
					stopBudget, out.String())
			}
			return bootOutcome{served: true, addr: strings.TrimSpace(string(raw)), log: out.String()}
		}
		select {
		case werr := <-waited:
			msg := "exited 0"
			if werr != nil {
				msg = werr.Error()
			}
			return bootOutcome{exitMsg: msg, log: out.String()}
		default:
		}
		if time.Now().After(deadline) {
			_ = cmd.Process.Kill()
			<-waited
			return bootOutcome{exitMsg: "still running but never published an address within " +
				bootBudget.String(), log: out.String()}
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// The act, and the acts the box names.
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

// companionNames is every at-rest artefact a freshly seeded mission leaves BESIDES the sealed store,
// DISCOVERED rather than named. An arm that hard-coded `store.db.mission` would gate this implementation
// instead of the property, and the next artefact the product grows would walk straight past it.
func companionNames(t *testing.T) []string {
	t.Helper()
	probe := newBox(t, "probe")
	seedMission(t, probe)
	entries, err := os.ReadDir(probe.runDir)
	if err != nil {
		t.Fatalf("SETUP: listing a seeded run directory: %v", err)
	}
	out := []string{}
	for _, e := range entries {
		if e.IsDir() || e.Name() == filepath.Base(probe.storePath) {
			continue
		}
		out = append(out, e.Name())
	}
	sort.Strings(out)
	if len(out) == 0 {
		t.Fatalf("SETUP: a sealed mission left NO artefact beside its store, so the single act this unit is "+
			"about does not exist in this tree. Run dir: %s", probe.runDir)
	}
	return out
}

// repairActsIn returns every SC-REPAIR-ACT line the box printed. EXACTLY ONE is in contract (CONTRACT.md
// §3.5): an operator handed two candidate acts on the worst morning of a deployment has been handed a
// choice they cannot grade.
func repairActsIn(log string) []string {
	out := []string{}
	for _, line := range strings.Split(log, "\n") {
		trimmed := strings.TrimSpace(line)
		i := strings.Index(trimmed, repairMarker)
		if i < 0 {
			continue
		}
		act := strings.TrimSpace(trimmed[i+len(repairMarker):])
		if act != "" {
			out = append(out, act)
		}
	}
	return out
}

// carryOutAct runs the command line the box printed, EXACTLY as printed, from a directory that is not the
// run directory — CONTRACT.md §3.5 requires it to be self-contained, because an operator at a recovery
// surface has no shell state to bring. No stdin is attached: a repair that waits for an interactive answer
// hangs here, and on a box docs/00 §5 gives no terminal, that is the correct verdict.
func carryOutAct(t *testing.T, act string) (string, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), actBudget)
	defer cancel()
	cmd := exec.CommandContext(ctx, "sh", "-c", act)
	cmd.Dir = t.TempDir()
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	err := cmd.Run()
	return out.String(), err
}

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// The arms.
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

// singleActCase is one companion, one act, one appliance, run end to end.
func singleActCase(t *testing.T, arm, bin, rel string, apply func(t *testing.T, path string), actDesc string) {
	t.Helper()
	b := newBox(t, strings.ToLower(arm)+"-"+strings.NewReplacer(".", "-", "/", "-").Replace(rel))
	seedMission(t, b)

	path := filepath.Join(b.runDir, rel)
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("%s SETUP FAILED: the companion %q this case is about is not in this fixture: %v", arm, rel, err)
	}

	// ANTI-VACUITY, FIRST: the seeded mission boots and serves before anything is touched. An arm that
	// asserted only the post-act boot would pass over a fixture that never booted at all.
	if b1 := bootOnce(t, bin, b); !b1.served {
		t.Fatalf("%s SETUP FAILED: a mission seeded with %d authenticated rows did not serve before anything "+
			"was touched (%s).\n%s", arm, missionRows, b1.exitMsg, b1.log)
	}
	assertMissionIntact(t, b, arm+" SETUP (after the first clean boot, nothing touched)")

	storeBefore, serr := os.Stat(b.storePath)
	if serr != nil {
		t.Fatalf("%s SETUP FAILED: stat of the sealed store before the act: %v", arm, serr)
	}

	apply(t, path)
	t.Logf("%s ACT: %s at %s — one unprivileged write, no key, no DEK, no decryption, no SQL.", arm, actDesc, rel)

	// MEASURED: the mission itself is untouched. Everything below is about a box whose store is present,
	// valid and decryptable under this mission's key — if the act had reached the store, this unit would be
	// measuring a different finding.
	storeAfter, aerr := os.Stat(b.storePath)
	if aerr != nil {
		t.Fatalf("%s SETUP FAILED: the act reached the sealed store itself (%v) — this arm is about a store "+
			"that is PRESENT and intact", arm, aerr)
	}
	if storeAfter.Size() != storeBefore.Size() {
		t.Fatalf("%s SETUP FAILED: the sealed store changed size across the act (%d -> %d B)",
			arm, storeBefore.Size(), storeAfter.Size())
	}

	b2 := bootOnce(t, bin, b)
	if b2.served {
		// The artefact was not load-bearing. That is in contract — but only if the mission is still whole.
		assertMissionIntact(t, b, arm+": the box served after the act")
		t.Logf("%s PASS (%s): the box still served after the act and the mission's %d rows are intact — this "+
			"artefact is not load-bearing.", arm, rel, missionRows)
		return
	}

	acts := repairActsIn(b2.log)
	if len(acts) == 0 {
		t.Fatalf("%s FAILED (24SPILL-P29): ONE unprivileged write — %s at %q — and this box will not serve a "+
			"mission that is still ON IT: %d B of sealed store, valid, decryptable, and this box holds the key. "+
			"The boot refused (%s) and named NO act that a %q line could carry out.\n"+
			"⭐ A RECOVERY ROUTE GRADED BY WHETHER THE BOX OPENS IS NOT GRADED AT ALL — THE VERDICT IS WHETHER "+
			"THE MISSION SURVIVED. The acts this product names today are: put the destroyed artefact back from "+
			"the backup you restored from (which the two routine routes into this state — a partial restore "+
			"that took store.db and not its companion, and an operator tidying an unrecognised small file — do "+
			"not have), and remove BOTH files, which the prover measured as `opens=true, mission ABSENT`. "+
			"THE REFUSAL IS CORRECT AND MUST STAY (G-REP-c); THE MISSING REMEDY IS THE DEFECT.\n"+
			"docs/00 §5 is \"no terminal, ever\" and docs/02 L5.6's recovery shell is Track B, so the act has "+
			"to be one the box NAMES, machine-readable, self-contained and non-interactive "+
			"(CONTRACT.md §3.5).\n"+
			"WHAT THE BOX ALREADY HAS AT THIS MOMENT: the mission key material it just read, the sealed store, "+
			"and the store's own generation, which decodeSealEnvelope decoded before this refusal was "+
			"composed. Automatic republication is NOT the fix — that is the one-`rm` bypass and it would make "+
			"24SPILL-P27 a comment (CONTRACT.md §2 P2).\n"+
			"THE BOOT'S OWN OUTPUT:\n%s",
			arm, actDesc, rel, storeAfter.Size(), b2.exitMsg, repairMarker, b2.log)
	}
	if len(acts) > 1 {
		t.Fatalf("%s FAILED (CONTRACT.md §3.5): the refusal names %d %q lines and exactly one is in contract. "+
			"An operator on the worst morning of a deployment cannot grade a choice between recovery acts, and "+
			"one of these destroys the mission if it is the wrong one: %v", arm, len(acts), repairMarker, acts)
	}

	act := acts[0]
	t.Logf("%s: the box named its act: %s", arm, act)
	actOut, aerr2 := carryOutAct(t, act)
	if aerr2 != nil {
		t.Fatalf("%s FAILED: the act the box named did not complete: %v\nIT PRINTED:\n%s\nTHE REFUSAL IT CAME "+
			"FROM:\n%s", arm, aerr2, actOut, b2.log)
	}

	b3 := bootOnce(t, bin, b)
	if !b3.served {
		t.Fatalf("%s FAILED (24SPILL-P29): the act the box named ran and exited 0, and the box STILL does not "+
			"serve (%s). A recovery route that does not recover is the brick with a sentence in front of "+
			"it.\nTHE ACT: %s\nIT PRINTED:\n%s\nTHE BOOT:\n%s", arm, b3.exitMsg, act, actOut, b3.log)
	}

	// THE VERDICT. Not that it opened — that a cold provision would also do (24SPILL-P24). That the mission
	// this box was carrying is still the mission it is serving.
	assertMissionIntact(t, b, arm+": after the act the box named and the boot that followed it")
	t.Logf("%s PASS (%s): one %s, the box named an act, the act ran, the box came back and the mission's %d "+
		"authenticated rows are all present and attesting.", arm, rel, actDesc, missionRows)
}

func removeAct(t *testing.T, path string) {
	t.Helper()
	if err := os.Remove(path); err != nil {
		t.Fatalf("SETUP: the act (one unlink) did not land at %s: %v", path, err)
	}
	if _, err := os.Stat(path); err == nil {
		t.Fatalf("SETUP: %s is still present after the unlink", path)
	}
}

func corruptAct(t *testing.T, path string) {
	t.Helper()
	junk := make([]byte, 96)
	if _, err := rand.Read(junk); err != nil {
		t.Fatalf("SETUP: generating the 96 random bytes: %v", err)
	}
	before, rerr := os.ReadFile(path)
	if rerr != nil {
		t.Fatalf("SETUP: reading the companion before overwriting it: %v", rerr)
	}
	if err := os.WriteFile(path, junk, 0o600); err != nil {
		t.Fatalf("SETUP: the act (one create) did not land at %s: %v", path, err)
	}
	now, nerr := os.ReadFile(path)
	if nerr != nil || bytes.Equal(now, before) {
		t.Fatalf("SETUP: %s was not overwritten (err=%v)", path, nerr)
	}
}

// TestGRepA_ARemovedCompanionHasARouteBackThatKeepsTheMission — 24SPILL-P29, THE ARM.
//
// One unlink of an at-rest artefact beside a store that is present, valid and decryptable under this
// mission's key. Either the box still serves, or it refuses AND names an act that returns the mission WITH
// ITS ROWS (CONTRACT.md §2 P1).
func TestGRepA_ARemovedCompanionHasARouteBackThatKeepsTheMission(t *testing.T) {
	bin := buildSCD(t)
	for _, rel := range companionNames(t) {
		t.Run(rel, func(t *testing.T) {
			singleActCase(t, "G-REP-a", bin, rel, removeAct, "one unlink")
		})
	}
}

// TestGRepB_ACorruptedCompanionHasARouteBackThatKeepsTheMission — the finding's second measured route, and
// the one that removes nothing at all: 96 random bytes written over the artefact. A repair that
// special-cased ABSENCE would pass G-REP-a and fail here, which is why both run.
func TestGRepB_ACorruptedCompanionHasARouteBackThatKeepsTheMission(t *testing.T) {
	bin := buildSCD(t)
	for _, rel := range companionNames(t) {
		t.Run(rel, func(t *testing.T) {
			singleActCase(t, "G-REP-b", bin, rel, corruptAct, "one create of 96 random bytes")
		})
	}
}

// TestGRepC_WithNoActCarriedOutTheBoxStillRefuses — THE BYPASS DOES NOT OPEN. GREEN AT HEAD, and it must
// STAY green.
//
// This is the arm a cheapest-green fix for G-REP-a breaks first: republish the missing companion on sight
// and every arm above passes. It would also hand back the one-`rm` route to serving a store nobody can vouch
// for, and it would make the whole 24SPILL-P27 fix a comment. The refusal is CORRECT; what is missing is a
// route out of it that an operator TAKES.
func TestGRepC_WithNoActCarriedOutTheBoxStillRefuses(t *testing.T) {
	bin := buildSCD(t)
	rels := companionNames(t)
	rel := rels[0]

	b := newBox(t, "g-rep-c")
	seedMission(t, b)
	if b1 := bootOnce(t, bin, b); !b1.served {
		t.Fatalf("G-REP-c SETUP FAILED: the seeded mission did not serve before anything was touched (%s).\n%s",
			b1.exitMsg, b1.log)
	}
	assertMissionIntact(t, b, "G-REP-c SETUP (nothing touched)")

	path := filepath.Join(b.runDir, rel)
	removeAct(t, path)

	for i, stage := range []string{"the boot straight after the act", "the boot after that"} {
		bo := bootOnce(t, bin, b)
		if bo.served {
			t.Fatalf("G-REP-c FAILED (CONTRACT.md §2 P2): %s SERVED at %s after one unlink of %q, with NO "+
				"operator act carried out.\n"+
				"AUTOMATIC REPUBLICATION IS THE BYPASS. The pair of artefacts is the evidence 24SPILL-P27 rests "+
				"on: a box that re-mints the missing half on sight will serve any ciphertext of this mission an "+
				"attacker leaves at that path — one `cp` and one `rm`, no key, no DEK, no SQL — and G-GEN-a/-e "+
				"become comments. The way back must be an act someone TAKES (CONTRACT.md §2 P1/§3.4), never "+
				"one the box performs on its own behalf.\nBOOT %d:\n%s", stage, bo.addr, rel, i+2, bo.log)
		}
		t.Logf("G-REP-c: %s refused, as it must (%s).", stage, bo.exitMsg)
	}

	// The library reopen refuses for the same reason, and — the half that matters — THE MISSION IS STILL
	// THERE. A fail-closed that had eaten the mission would be the other failure.
	if ss, err := b.open(); err == nil {
		_ = ss.Close()
		t.Fatalf("G-REP-c FAILED: the library reopen of a mission whose companion %q was removed SUCCEEDED. "+
			"The boot surface and the library must agree; a refusal that lives only in cmd/scd is one caller "+
			"away from gone.", rel)
	}
	fi, serr := os.Stat(b.storePath)
	if serr != nil || fi.Size() == 0 {
		t.Fatalf("G-REP-c FAILED: after the act and two refused boots the sealed store is gone or empty "+
			"(%v). Refusing to open a mission must not destroy it — that is docs/00 §3's \"an unattended "+
			"appliance that can destroy its own data on a misread signal is a worse failure than capture\".",
			serr)
	}
	t.Logf("G-REP-c PASS: two boots and a library reopen all refused, and the mission is still at rest "+
		"(%d B). This is the line 24SPILL-P29's fix must not cross.", fi.Size())
}

// TestGRepD_AnUndamagedMissionIsUnaffected — ANTI-VACUITY for the whole fixture. Without it, a red in
// G-REP-a could be the PBKDF2 derivation, the seeded rows, the anchor key, the seal or the boot harness —
// none of which has existed together in a boot-level fixture before this unit.
func TestGRepD_AnUndamagedMissionIsUnaffected(t *testing.T) {
	bin := buildSCD(t)
	b := newBox(t, "g-rep-d")
	seedMission(t, b)

	for _, stage := range []string{"first boot", "second boot"} {
		bo := bootOnce(t, bin, b)
		if !bo.served {
			t.Fatalf("G-REP-d FAILED: the %s of an UNTOUCHED mission seeded with %d authenticated rows did not "+
				"serve (%s) — 24SPILL-P29's fix must not be bought by breaking the ordinary boot.\n%s",
				stage, missionRows, bo.exitMsg, bo.log)
		}
		assertMissionIntact(t, b, "G-REP-d after the "+stage)
		t.Logf("G-REP-d: %s served at %s with all %d rows attesting.", stage, bo.addr, missionRows)
	}
	t.Logf("G-REP-d PASS: an undamaged mission booted twice and kept its whole record.")
}
