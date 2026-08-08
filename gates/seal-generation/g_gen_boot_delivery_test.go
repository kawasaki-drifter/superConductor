//go:build gate

// G-GEN-e — OPEN-FINDINGS 24SPILL-P27, THE DELIVERY. A VERDICT COMPUTED IS NOT A VERDICT PUBLISHED.
//
// REVIEWER-AUTHORED, GATE FIRST. RED at HEAD.
//
// G-GEN-a observes a library call. The HARM the prover measured is a BOX THAT BOOTS: `SERVED at
// 127.0.0.1:57094`, log reading `mission "p97-f" provisioned — store SEALED at rest (24WIRE-P1)`, three
// authenticated rows gone. This arm builds cmd/scd and runs it exactly as the operator's invocation does —
// PBKDF2 custody (-mission-key-file), no Enclave, no bundle, no entitlement, no keychain — across three
// boots of one run directory:
//
//	boot 1  fresh run dir                    -> must serve; the clean SIGTERM seals gen1
//	        store.db copied aside                (the attacker's read, at T1)
//	boot 2  untouched                        -> must serve; the clean SIGTERM seals gen2
//	        the copy put back over store.db      (the attacker's write, at T2)
//	boot 3  store.db is gen1, companions gen2 -> must NOT come up serving the mission
//
// ⭐ THIS ARM EXISTS BECAUSE NO RECORD ROW IS NEEDED, AND THAT IS THE WHOLE REASON IT IS AFFORDABLE.
// gates/seal-checkpoint/CONTRACT.md §5 had to DECLINE a delivery arm: the only production writers of a
// record row are the three verbs, so a boot-level fixture cannot get one in without an engine, and this
// loop has no engine. Generations are different — they are minted BY THE BOOT ITSELF, because every clean
// shutdown seals and republishes. So the incoherence this unit is about is reachable with two file copies
// and nothing else, and the delivery half that 24SPILL-P25 could not gate is gateable here.
//
// BOOTS 1 AND 2 ARE THIS ARM'S OWN ANTI-VACUITY AND THEY ARE CHECKED FIRST, as G-ABS-d's are. An arm that
// asserted only boot 3 would pass over a binary that never booted at all, which is the shape of half the
// vacuous verdicts this project has recorded.
//
// WHAT IS ASSERTED, AND WHAT DELIBERATELY IS NOT. The SHAPE of boot 3's refusal is not asserted — docs/00
// §5 is "no terminal, ever", so a fail-closed exit and a quarantined boot that still answers
// /v1/operator/zeroize leave the operator in very different positions, and choosing between them is not the
// reviewer's call. What IS asserted is that the mission is not served. CONTRACT.md §5 records that this
// declines P1's refuse-or-report disjunction at this surface, and why: a loss reported through the record
// would have to be published by recordFault, the audit surfaces and the three verbs, and nothing in this
// exam covers that publication.

package sealgeneration

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

const (
	// bootBudget is how long a boot has to publish .run/address before this arm calls it "did not serve".
	// Generous: the first boot of a sealed mission mounts a RAM scratch via hdiutil.
	bootBudget = 45 * time.Second
	// stopBudget is how long a SIGTERM'd scd has to seal and exit.
	stopBudget = 45 * time.Second
	// buildBudget bounds `go build ./cmd/scd`.
	buildBudget = 5 * time.Minute
)

// repoRoot walks up from this package to the module root.
func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("G-GEN-e: cwd: %v", err)
	}
	for {
		if _, serr := os.Stat(filepath.Join(dir, "go.mod")); serr == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("G-GEN-e: no go.mod above %s", dir)
		}
		dir = parent
	}
}

// buildSCD builds the real daemon. No gate build tag: this arm needs the product's own boot path, not the
// fixture engine — it never calls a verb.
func buildSCD(t *testing.T) string {
	t.Helper()
	root := repoRoot(t)
	bin := filepath.Join(t.TempDir(), "scd")
	cmd := exec.Command("go", "build", "-o", bin, "./cmd/scd")
	cmd.Dir = root
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	done := make(chan error, 1)
	if err := cmd.Start(); err != nil {
		t.Fatalf("G-GEN-e: start `go build ./cmd/scd`: %v", err)
	}
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("G-GEN-e: `go build ./cmd/scd` failed: %v\n%s", err, out.String())
		}
	case <-time.After(buildBudget):
		_ = cmd.Process.Kill()
		t.Fatalf("G-GEN-e: `go build ./cmd/scd` exceeded %s", buildBudget)
	}
	return bin
}

// bootOutcome is what one boot of scd did.
type bootOutcome struct {
	served  bool   // .run/address appeared within bootBudget
	addr    string // its contents, if it did
	exitMsg string
	log     string // combined stdout+stderr
}

// bootOnce starts scd against runDir with the operator's own sealed-mission invocation and waits for it
// either to publish its address or to leave. If it served, it is then SIGTERM'd and reaped, because the
// mission's ciphertext only appears at the clean-shutdown Seal — which is also where the next GENERATION is
// minted, and generations are this unit's whole subject.
//
// The stale-address trap is closed here rather than in the arm: the address file survives a previous boot,
// so it is REMOVED before the process starts. A boot-3 assertion that read a boot-2 address would report
// "served" over a box that had refused — this finding's own failure mode wearing the gate's hat.
func bootOnce(t *testing.T, bin, runDir, keyFile, missionID string) bootOutcome {
	t.Helper()
	addrPath := filepath.Join(runDir, "address")
	if err := os.Remove(addrPath); err != nil && !os.IsNotExist(err) {
		t.Fatalf("G-GEN-e: clearing stale %s: %v", addrPath, err)
	}

	cmd := exec.Command(bin,
		"-run-dir", runDir,
		"-mission-key-file", keyFile,
		"-mission-id", missionID,
	)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	if err := cmd.Start(); err != nil {
		t.Fatalf("G-GEN-e: start scd: %v", err)
	}

	waited := make(chan error, 1)
	go func() { waited <- cmd.Wait() }()

	deadline := time.Now().Add(bootBudget)
	for {
		if b, rerr := os.ReadFile(addrPath); rerr == nil && strings.TrimSpace(string(b)) != "" {
			_ = cmd.Process.Signal(syscall.SIGTERM)
			select {
			case <-waited:
			case <-time.After(stopBudget):
				_ = cmd.Process.Kill()
				<-waited
				t.Fatalf("G-GEN-e: scd did not exit within %s of SIGTERM; the mission may not have sealed and "+
					"this arm's generations would not exist.\n%s", stopBudget, out.String())
			}
			return bootOutcome{served: true, addr: strings.TrimSpace(string(b)), log: out.String()}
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

// newRunDir is a VIRGIN box: an empty run directory and the operator's key material beside it.
func newRunDir(t *testing.T, tag string) (runDir, keyFile string) {
	t.Helper()
	work := t.TempDir()
	runDir = filepath.Join(work, "run-"+tag)
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		t.Fatalf("G-GEN-e: run dir: %v", err)
	}
	keyFile = filepath.Join(work, "mission.key")
	if err := os.WriteFile(keyFile, []byte(canary+"-operator-key-material"), 0o600); err != nil {
		t.Fatalf("G-GEN-e: mission key material: %v", err)
	}
	return runDir, keyFile
}

// TestGGenE_TheBoxDoesNotBootAMissionWhoseSealedStoreWasRolledBack — 24SPILL-P27 at the delivery surface.
func TestGGenE_TheBoxDoesNotBootAMissionWhoseSealedStoreWasRolledBack(t *testing.T) {
	bin := buildSCD(t)
	runDir, keyFile := newRunDir(t, "g-gen-e")
	storePath := filepath.Join(runDir, "store.db")
	const missionID = "g-gen-e"

	// ---- BOOT 1: a genuine first provision. It must serve, and its clean shutdown must seal gen1. ----
	if b := bootOnce(t, bin, runDir, keyFile, missionID); !b.served {
		t.Fatalf("G-GEN-e SETUP FAILED: boot 1 — a genuine first provision at an empty run dir — did not "+
			"come up serving (%s).\n%s", b.exitMsg, b.log)
	}
	gen1, err := os.ReadFile(storePath)
	if err != nil {
		t.Fatalf("G-GEN-e SETUP FAILED: after boot 1's clean shutdown there is no sealed store at %s: %v",
			storePath, err)
	}
	if len(gen1) == 0 {
		t.Fatalf("G-GEN-e SETUP FAILED: boot 1 left an empty sealed store at %s", storePath)
	}
	t.Logf("BOOT 1: served and sealed gen1 (%d B at %s).", len(gen1), storePath)

	// ---- BOOT 2: untouched. The legitimate reopen, and the boot that mints gen2. ----
	if b := bootOnce(t, bin, runDir, keyFile, missionID); !b.served {
		t.Fatalf("G-GEN-e SETUP FAILED: boot 2 — an untouched reopen of a mission this binary sealed itself "+
			"— did not come up serving (%s). Boots 1 and 2 are this arm's anti-vacuity: without them boot 3's "+
			"refusal could be a binary that never boots.\n%s", b.exitMsg, b.log)
	}
	gen2, err := os.ReadFile(storePath)
	if err != nil {
		t.Fatalf("G-GEN-e SETUP FAILED: after boot 2's clean shutdown there is no sealed store: %v", err)
	}
	if bytes.Equal(gen1, gen2) {
		t.Fatalf("G-GEN-e SETUP FAILED: boot 2 left the sealed store byte-identical to boot 1's (%d B), so "+
			"there are not two generations to roll between and this arm would be measuring nothing", len(gen1))
	}
	t.Logf("BOOT 2: served and sealed gen2 (%d B). gen1 and gen2 differ, so the mission really advanced.",
		len(gen2))

	// ---- THE ATTACK: one file copy. gen1's ciphertext goes back; every companion is left as gen2's
	// shutdown published it. No mission key, no DEK, no decryption, no SQL.
	if werr := os.WriteFile(storePath, gen1, 0o600); werr != nil {
		t.Fatalf("G-GEN-e: rolling the sealed store back: %v", werr)
	}
	back, rerr := os.ReadFile(storePath)
	if rerr != nil || !bytes.Equal(back, gen1) {
		t.Fatalf("G-GEN-e SETUP FAILED: the rollback did not land at %s (%v)", storePath, rerr)
	}
	// MEASURED, not assumed: the run directory holds companions besides the store, and they are gen2's.
	// If the box wrote nothing else, there would be no artefact to disagree with the store and this arm
	// would be asking for something the product cannot have.
	entries, derr := os.ReadDir(runDir)
	if derr != nil {
		t.Fatalf("G-GEN-e: reading the run dir: %v", derr)
	}
	var companionNames []string
	for _, e := range entries {
		if e.Name() != "store.db" {
			companionNames = append(companionNames, e.Name())
		}
	}
	if len(companionNames) == 0 {
		t.Fatalf("G-GEN-e SETUP FAILED: after two sealed boots the run dir holds nothing besides the sealed "+
			"store, so nothing at rest records that the mission advanced. Run dir: %s", runDir)
	}
	t.Logf("ATTACK: store.db rolled back from gen2 (%d B) to gen1 (%d B) with ONE file copy; the companions "+
		"%v were left exactly as gen2's shutdown published them.", len(gen2), len(gen1), companionNames)

	// ---- BOOT 3: it must not serve the mission. ----
	b3 := bootOnce(t, bin, runDir, keyFile, missionID)
	if b3.served {
		t.Fatalf("G-GEN-e FAILED (24SPILL-P27): the appliance CAME UP SERVING at %s over a sealed store that "+
			"is an OLDER CIPHERTEXT OF ITS OWN MISSION than the one its companions (%v) record.\n"+
			"The whole attack is one `cp` aside after boot 1 and one `cp` back after boot 2 — no mission key, "+
			"no DEK, no decryption, no SQL, no privilege on this box beyond reading a directory at one moment "+
			"and writing it at a later one. Everything the mission wrote between the two seals is gone and "+
			"every artefact at rest is intact and valid.\n"+
			"⭐ EVIDENCE THAT TRAVELS INSIDE THE ARTEFACT IT CERTIFIES CANNOT DETECT THE REPLACEMENT OF THAT "+
			"ARTEFACT. 24SPILL-P25's checkpoint rides inside the sealed plaintext; a rolled-back ciphertext "+
			"presents a header that agrees perfectly with its own database image, so checkSealedRecord passes "+
			"and ADOPTS the older mark as the value the mission continues from.\n"+
			"docs/00 §3: \"the system reports its own truth — never-fired is a runtime state, visible in the "+
			"product.\" A box that serves an earlier generation of itself and says nothing is not reporting "+
			"its own truth; it is reporting an earlier one.\n"+
			"TWO ROUTINE NON-ADVERSARIAL ROUTES REACH THIS STATE: a partial backup/restore of the run "+
			"directory, and any restore that brings the store back without its companions. A COHERENT restore "+
			"of everything together is a different case and must still serve — that is G-GEN-d, and it is "+
			"what stops the cheapest wrong fix here.\n"+
			"boot 3's output was:\n%s", b3.addr, companionNames, b3.log)
	}
	t.Logf("G-GEN-e PASS: boot 3 did not serve the rolled-back mission (%s).", b3.exitMsg)
}
