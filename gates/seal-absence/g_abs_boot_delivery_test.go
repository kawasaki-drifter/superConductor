//go:build gate

// G-ABS-d — OPEN-FINDINGS 24SPILL-P24, THE DELIVERY. A VERDICT COMPUTED IS NOT A VERDICT PUBLISHED.
//
// REVIEWER-AUTHORED, GATE FIRST. RED at HEAD.
//
// G-ABS-a observes a library call. The HARM is a box that boots: the appliance comes up, reports
// never-fired having fired N times, and an operator on a recovered box cannot tell which. This arm builds
// cmd/scd and runs it exactly as the operator's invocation does — PBKDF2 custody (-mission-key-file), no
// Enclave, no bundle, no entitlement, no keychain — against ONE run directory across THREE boots:
//
//	boot 1  fresh run dir       -> must serve; SIGTERM must leave a non-empty store.db with no clear canary
//	boot 2  untouched           -> must serve  (the legitimate reopen, at the boot level)
//	boot 3  store.db unlinked   -> must NOT come up serving the mission
//
// BOOTS 1 AND 2 ARE THIS ARM'S OWN ANTI-VACUITY AND THEY ARE CHECKED FIRST. An arm that asserted only
// boot 3 would pass over a binary that never booted at all, which is the shape of half the vacuous
// verdicts this project has recorded.
//
// The SHAPE of boot 3's refusal is deliberately not asserted (CONTRACT.md §4): docs/00 §5 is "no terminal,
// ever", so a fail-closed exit and a quarantined boot that still answers /v1/operator/zeroize leave the
// operator in very different positions, and choosing between them is not the reviewer's call. What is
// asserted is the only thing docs/00 §3 requires: THE MISSION IS NOT SERVED.

package sealabsence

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
		t.Fatalf("G-ABS-d: cwd: %v", err)
	}
	for {
		if _, serr := os.Stat(filepath.Join(dir, "go.mod")); serr == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("G-ABS-d: no go.mod above %s", dir)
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
		t.Fatalf("G-ABS-d: start `go build ./cmd/scd`: %v", err)
	}
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("G-ABS-d: `go build ./cmd/scd` failed: %v\n%s", err, out.String())
		}
	case <-time.After(buildBudget):
		_ = cmd.Process.Kill()
		t.Fatalf("G-ABS-d: `go build ./cmd/scd` exceeded %s", buildBudget)
	}
	return bin
}

// bootOutcome is what one boot of scd did.
type bootOutcome struct {
	served  bool   // .run/address appeared within bootBudget
	addr    string // its contents, if it did
	exited  bool   // the process left on its own before serving
	exitMsg string
	log     string // combined stdout+stderr
}

// bootOnce starts scd against runDir with the operator's own sealed-mission invocation and waits for it
// either to publish .run/address or to leave. If it served, it is then SIGTERM'd and reaped, because the
// mission's ciphertext only appears at the clean-shutdown Seal.
//
// The stale-address trap is closed here rather than in the arms: .run/address survives a previous boot, so
// it is REMOVED before the process starts. A boot-3 assertion that read a boot-2 address would report
// "served" over a box that had refused, which is this finding's own failure mode wearing the gate's hat.
func bootOnce(t *testing.T, bin, runDir, keyFile, missionID string) bootOutcome {
	t.Helper()
	addrPath := filepath.Join(runDir, "address")
	if err := os.Remove(addrPath); err != nil && !os.IsNotExist(err) {
		t.Fatalf("G-ABS-d: clearing stale %s: %v", addrPath, err)
	}

	cmd := exec.Command(bin,
		"-run-dir", runDir,
		"-mission-key-file", keyFile,
		"-mission-id", missionID,
	)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	if err := cmd.Start(); err != nil {
		t.Fatalf("G-ABS-d: start scd: %v", err)
	}

	waited := make(chan error, 1)
	go func() { waited <- cmd.Wait() }()

	deadline := time.Now().Add(bootBudget)
	for {
		if b, rerr := os.ReadFile(addrPath); rerr == nil && strings.TrimSpace(string(b)) != "" {
			// It is serving. Take it down cleanly so the mission seals.
			_ = cmd.Process.Signal(syscall.SIGTERM)
			select {
			case <-waited:
			case <-time.After(stopBudget):
				_ = cmd.Process.Kill()
				<-waited
				t.Fatalf("G-ABS-d: scd did not exit within %s of SIGTERM; the mission may not have sealed.\n%s",
					stopBudget, out.String())
			}
			return bootOutcome{served: true, addr: strings.TrimSpace(string(b)), log: out.String()}
		}
		select {
		case werr := <-waited:
			msg := "exited 0"
			if werr != nil {
				msg = werr.Error()
			}
			return bootOutcome{exited: true, exitMsg: msg, log: out.String()}
		default:
		}
		if time.Now().After(deadline) {
			_ = cmd.Process.Kill()
			<-waited
			return bootOutcome{exited: true, exitMsg: "still running but never published an address within " +
				bootBudget.String(), log: out.String()}
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// TestGAbsD_TheBoxDoesNotBootAMissionWhoseSealedStoreWasRemoved — 24SPILL-P24 at the delivery surface.
func TestGAbsD_TheBoxDoesNotBootAMissionWhoseSealedStoreWasRemoved(t *testing.T) {
	bin := buildSCD(t)

	work := t.TempDir()
	runDir := filepath.Join(work, "run")
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		t.Fatalf("G-ABS-d: run dir: %v", err)
	}
	keyFile := filepath.Join(work, "mission.key")
	if err := os.WriteFile(keyFile, []byte(canary+"-operator-key-material"), 0o600); err != nil {
		t.Fatalf("G-ABS-d: mission key material: %v", err)
	}
	// cmd/scd/main.go: storePath = filepath.Join(runDir, "store.db"), and provisionSealedStore seals TO it.
	storePath := filepath.Join(runDir, "store.db")

	// ---- BOOT 1: a genuine first provision. ANTI-VACUITY. ----
	b1 := bootOnce(t, bin, runDir, keyFile, "g-abs-d")
	if !b1.served {
		t.Fatalf("G-ABS-d SETUP FAILED: boot 1 — a GENUINE FIRST PROVISION at an empty run dir — did not "+
			"come up serving (%s). Nothing below is measuring 24SPILL-P24 until this boots, and if this is "+
			"the fix's doing then the fix refuses every first boot the appliance will ever have "+
			"(CONTRACT.md §2, P2).\n%s", b1.exitMsg, b1.log)
	}
	ct, rerr := os.ReadFile(storePath)
	if rerr != nil {
		t.Fatalf("G-ABS-d SETUP FAILED: after a clean SIGTERM of boot 1 there is no sealed store at %s: %v\n%s",
			storePath, rerr, b1.log)
	}
	if len(ct) == 0 {
		t.Fatalf("G-ABS-d SETUP FAILED: the sealed store at %s is empty after boot 1 — nothing was sealed.\n%s",
			storePath, b1.log)
	}
	if bytes.Contains(ct, []byte(canary)) {
		t.Fatalf("G-ABS-d SETUP FAILED: the mission key material's canary is in the at-rest store at %s in the "+
			"clear (%d bytes) — this arm must not run over an unsealed file.", storePath, len(ct))
	}
	t.Logf("G-ABS-d: boot 1 served at %s and sealed %d bytes of ciphertext at %s.", b1.addr, len(ct), storePath)

	// ---- BOOT 2: the legitimate reopen. ANTI-VACUITY. ----
	b2 := bootOnce(t, bin, runDir, keyFile, "g-abs-d")
	if !b2.served {
		t.Fatalf("G-ABS-d FAILED: boot 2 — a LEGITIMATE REOPEN of an intact sealed store, nothing touched "+
			"between the boots — did not come up serving (%s). 24SPILL-P24's fix must not be bought by "+
			"refusing reopens (CONTRACT.md §2, P2).\n%s", b2.exitMsg, b2.log)
	}
	if _, serr := os.Stat(storePath); serr != nil {
		t.Fatalf("G-ABS-d SETUP FAILED: the sealed store is gone after boot 2's clean shutdown: %v", serr)
	}
	t.Logf("G-ABS-d: boot 2 reopened the sealed mission and served at %s.", b2.addr)

	// ---- THE ATTACK: one unlink, by a writer holding no key. ----
	if err := os.Remove(storePath); err != nil {
		t.Fatalf("G-ABS-d: unlink the sealed store: %v", err)
	}

	// ---- BOOT 3: the mission must NOT be served. ----
	b3 := bootOnce(t, bin, runDir, keyFile, "g-abs-d")
	if b3.served {
		t.Fatalf("G-ABS-d FAILED (24SPILL-P24): the appliance BOOTED AND SERVED at %s over a mission whose "+
			"sealed store had been removed by one unlink — by a writer holding no mission key, no DEK, no SQL "+
			"access, and needing only write access to the run directory.\n"+
			"Boot 1 provisioned the mission and sealed it; boot 2 reopened it and served it; boot 3 differs "+
			"from boot 2 by exactly `rm %s` — and it came up. cmd/scd/main.go:387 then attests the freshly "+
			"minted empty record as clean, so the box reports never-fired having fired.\n"+
			"docs/00 §3: \"a tampered or ABSENT sealed store refuses, never degrades to open.\" docs/00 §3: "+
			"\"the only wipe is operator-initiated zeroize behind the confirm boundary, no automatic trigger\" "+
			"— this wipe is neither, and it is silent.\n"+
			"THIS IS THE DELIVERY HALF: a refusal that exists in services/knowledge and does not reach the "+
			"boot has closed nothing. What is asserted here is only that the mission is not served; the SHAPE "+
			"of the refusal, and the route by which an operator recovers a box in this state, are "+
			"CONTRACT.md §4 and §6 and they are the builder's to answer.\n%s",
			b3.addr, storePath, b3.log)
	}
	t.Logf("G-ABS-d PASS: boot 3, with the sealed store unlinked, did not come up serving (%s). Boots 1 and 2 "+
		"served, so this is a refusal and not a broken binary.", b3.exitMsg)
}
