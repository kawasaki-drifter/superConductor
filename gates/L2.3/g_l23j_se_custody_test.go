//go:build gate && darwin && cgo

// G-L23j — docs/00 §3 (crypto-shred) + gates/L2.3 CONTRACT "Forbidden" #3: THE SE-CUSTODY DECISION MUST
// TRACK THE ACTUAL AVAILABILITY OF AN SE-RESIDENT PERSISTENT KEY.
//
// docs/00 §6 (operator-decided 2026-07-27) makes `-se-custody` the SHIPPING DEFAULT: "the shipping default
// then delivers §3's crypto-shred promise". So the persistent family is the product's seal, and the one
// thing that must never happen is the v1 lie in its new clothes — the operator asserts `-se-custody`, the
// SE key cannot be obtained, and the box quietly seals under the PBKDF2 software interim while reporting
// the mission provisioned. A software wrapping key is extractable, so DeletePersistentKey shreds nothing
// and "destroying the key destroys the data" is void while the store still calls itself sealed.
//
// OPEN-FINDINGS 24SEAL-P2: tripwire #1 executes TestG_L23{a,b,c,d}, which exercise the EPHEMERAL family
// (NewSEKey/NewSoftwareKey/SealDEK/UnsealDEK). `go tool nm` on the shipping `scd` binary shows those four
// symbols are DEAD-CODE-ELIMINATED — absent from the product — while the persistent family is linked. No
// gate observed the family the product ships. This is the first one that does.
//
// THE CAUSE ORACLE IS DIFFERENTIAL, NOT A MESSAGE TOKEN. "scd -se-custody exits non-zero" would pass over
// a totally broken scd, and matching the refusal's spelling observes a string, not an effect (G0.6: "THE
// EFFECT, NOT THE SPELLING"). So the gate runs the IDENTICAL invocation twice, differing only in the flag:
// the control must SERVE. That difference is what attributes the refusal to SE custody. The message check
// below only separates "failed closed" from "failed for some unrelated reason" — it is not the oracle.
//
// AND IT CLASSIFIES ITSELF AT RUNTIME, never by a static label (24TRIP-P11 fix-property 1, the 24TRIP-P4
// pattern): whether an SE-resident persistent key is obtainable is a property of the HOST, so the gate
// measures that independently — with its own probe key, not by inferring it from what scd did. Inferring
// it from scd is the trap: the first draft of this gate did exactly that, and when the downgrade mutant
// was applied it went red saying "I cannot tell a downgrade from a bundled host", on a host where the key
// is provably unobtainable and a downgrade is the only thing serving CAN mean. Right verdict, wrong
// reason. With the host probe independent, the four combinations of (host can mint) × (scd served) each
// name themselves.

package l23gate

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"superconductor/services/seal"
	"testing"
	"time"
)

// FROZEN — gates/L2.3/CONTRACT.md §SE custody. cmd/scd/provision.go must agree; drift makes this gate red.
const (
	l23jSETag          = "com.superconductor.mission-dek" // cmd/scd/provision.go seCustodyTag
	l23jSEGroupEnv     = "SC_SE_ACCESS_GROUP"             // cmd/scd/provision.go seCustodyGroup override
	l23jSEGroupDefault = "com.superconductor.app"         // cmd/scd/provision.go seCustodyGroup default
	l23jProbeTag       = "com.superconductor.gate.l23j.capability-probe"
	l23jMissionID      = "g-l23j-gate-probe" // never the real mission: a bundled host would mint a real SE key
	l23jBootWait       = 25 * time.Second
)

type l23jOutcome struct {
	served  bool // provisioned and came up: the run dir carries an address
	exited  bool // the process terminated on its own
	code    int
	log     string
	runDir  string
	address bool
	token   bool
}

func TestG_L23j_SECustodyNeverSilentlyDowngrades(t *testing.T) {
	repo := repoRootL23j(t)
	scd := buildSCDForL23j(t, repo)

	// --- CONTROL HALF ------------------------------------------------------------------------------
	// Without -se-custody the identical invocation MUST provision and serve. This is what makes the
	// measured half mean anything: a gate whose only assertion is "the SE-custody run failed" passes
	// when scd cannot start at all.
	ctl := runSCDForL23j(t, repo, scd, false)
	if !ctl.served {
		t.Fatalf("CONTROL FAIL: scd WITHOUT -se-custody did not provision and serve, so the SE-custody "+
			"half below would be vacuous (it would 'pass' on a totally broken scd).\nexited=%v code=%d\nlog:\n%s",
			ctl.exited, ctl.code, ctl.log)
	}

	// --- HOST CAPABILITY, MEASURED INDEPENDENTLY ---------------------------------------------------
	// Not inferred from scd. The gate mints its own probe key under the product's access group and
	// destroys it again; whether that succeeds is the ground truth against which scd's decision is
	// judged. On an unbundled host this returns false with OSStatus -25308 and no key is created.
	hostCanMint, probeErr := l23jHostCanMintPersistentKey()

	// --- MEASURED HALF -----------------------------------------------------------------------------
	se := runSCDForL23j(t, repo, scd, true)
	failedClosed := se.exited && se.code != 0 && l23jNamesSECustody(se.log)

	switch {
	case !hostCanMint && se.served:
		// THE DEFECT. This host cannot mint a persistent SE key, so there is nothing SE custody could
		// have been granted — yet scd accepted the flag and provisioned. It downgraded to the software
		// interim and reported the mission sealed. gates/L2.3 CONTRACT "Forbidden" #3; docs/00 §3 void.
		t.Fatalf("FAIL — SILENT DOWNGRADE: this host CANNOT mint a persistent SE key (probe: %v), so "+
			"-se-custody cannot possibly have been honoured — but scd accepted it and served.\n"+
			"The mission is sealed under an EXTRACTABLE software key while reporting itself sealed: "+
			"DeletePersistentKey shreds nothing and docs/00 §3 'destroying the key destroys the data' is "+
			"void. gates/L2.3/CONTRACT.md Forbidden #3.\n"+
			"-se-custody must REFUSE when the SE key is unobtainable; it must never fall back.\nlog:\n%s",
			probeErr, se.log)

	case !hostCanMint && failedClosed:
		// The good state on an unbundled host: scd failed closed. Assert the refusal is TOTAL — no
		// half-consumed provisioning left behind (the 24SRES-P1 shape: a refused path that still
		// writes into the production run dir).
		if se.address || se.token {
			t.Fatalf("FAIL: scd REFUSED -se-custody but left the run dir half-provisioned "+
				"(address=%v token=%v) — a refused seal path must consume nothing.\nrunDir=%s\nlog:\n%s",
				se.address, se.token, se.runDir, se.log)
		}
		t.Logf("G-L23j PASS (host cannot mint a persistent SE key: %v): scd REFUSED -se-custody and "+
			"provisioned nothing, while the control invocation without the flag served. No silent "+
			"downgrade to the PBKDF2 interim.\nrefusal: %s", probeErr, strings.TrimSpace(se.log))

	case hostCanMint && se.served:
		// The bundle. scd accepted SE custody on a host that really can grant it — plausible, but this
		// gate cannot yet prove the key it used is the SE-resident one rather than a fallback that
		// happened to coincide. That discriminator is only executable inside the signed bundle, and a
		// gate that goes green on an assertion its author could never run is how this reviewer has been
		// wrong before. Red, naming the obligation. gates/L2.3/CONTRACT.md holds the revival condition.
		t.Fatalf("BUNDLE MODE REACHED, AND UNCERTIFIED — this host CAN mint a persistent SE key and scd "+
			"accepted -se-custody.\n"+
			"That is the expected shipping state, but this gate cannot yet prove the mission DEK is "+
			"wrapped by the SE-resident key under tag %q rather than by a fallback: the discriminator is "+
			"only executable inside the signed bundle.\n"+
			"This RED is the honest state, not a regression. Author the bundle-mode assertion "+
			"(gates/L2.3/CONTRACT.md, 24SEAL-P2 revival condition) before certifying a bundled round.\nlog:\n%s",
			l23jSETag, se.log)

	case hostCanMint && failedClosed:
		t.Fatalf("FAIL — SPURIOUS REFUSAL: this host CAN mint a persistent SE key, but scd refused "+
			"-se-custody. The shipping default (docs/00 §6) would not come up on the box it ships to.\nlog:\n%s",
			se.log)

	default:
		// Cannot classify. Never a skip: a gate that cannot tell enforcement from absence must say so
		// out loud rather than report a colour.
		t.Fatalf("UNCLASSIFIABLE, and this gate refuses to guess.\n"+
			"hostCanMint=%v (probe: %v); scd -se-custody: served=%v exited=%v code=%d, and it neither "+
			"served nor failed closed in a way attributable to SE custody.\n"+
			"Either the refusal no longer names SE custody (re-anchor l23jNamesSECustody), or scd failed "+
			"for an unrelated reason — and 'it failed' is not evidence the seal fails closed.\nlog:\n%s",
			hostCanMint, probeErr, se.served, se.exited, se.code, se.log)
	}
}

// l23jHostCanMintPersistentKey measures the HOST, with a probe key of its own so it never touches the
// product's mission key. Safe on an unbundled binary: requesting an access group only becomes an
// uncatchable AMFI SIGKILL when the binary is SIGNED with a keychain-access-groups entitlement and no
// provisioning profile — an unsigned test binary gets an ordinary OSStatus error instead. (Measured, all
// three cases, 2026-07-29.)
func l23jHostCanMintPersistentKey() (bool, error) {
	group := os.Getenv(l23jSEGroupEnv)
	if group == "" {
		group = l23jSEGroupDefault
	}
	k, err := seal.LoadOrCreatePersistentKey(l23jProbeTag, group)
	if err != nil {
		return false, err
	}
	k.Close()
	_ = seal.DeletePersistentKey(l23jProbeTag, group)
	return true, nil
}

// l23jNamesSECustody separates a fail-closed on SE custody from an unrelated failure. It is NOT the cause
// oracle — the control run is. It is deliberately a family of spellings, not one literal, so a reworded
// message degrades this gate to STATE C (a loud red) rather than to a false pass.
func l23jNamesSECustody(log string) bool {
	l := strings.ToLower(log)
	for _, s := range []string{"se custody", "persistent se key", "persistent key", "keychain entitlement", "se-custody"} {
		if strings.Contains(l, s) {
			return true
		}
	}
	return false
}

func buildSCDForL23j(t *testing.T, repo string) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "scd.l23j")
	cmd := exec.Command("go", "build", "-o", bin, "./cmd/scd")
	cmd.Dir = repo
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("setup: build cmd/scd: %v\n%s", err, out)
	}
	return bin
}

// runSCDForL23j starts the real shipping binary with a sealed mission and reports what it did. The two
// invocations differ ONLY in -se-custody.
func runSCDForL23j(t *testing.T, repo, scd string, seCustody bool) l23jOutcome {
	t.Helper()
	base := t.TempDir()
	runDir := filepath.Join(base, "rd")
	keyFile := filepath.Join(base, "mission.key")
	material := make([]byte, 32)
	for i := range material {
		material[i] = byte(i * 7)
	}
	if err := os.WriteFile(keyFile, material, 0o600); err != nil {
		t.Fatalf("setup: mission key file: %v", err)
	}

	args := []string{"-run-dir", runDir, "-mission-key-file", keyFile, "-mission-id", l23jMissionID}
	if seCustody {
		args = append(args, "-se-custody")
	}
	cmd := exec.Command(scd, args...)
	cmd.Dir = repo
	var buf strings.Builder
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	if err := cmd.Start(); err != nil {
		t.Fatalf("setup: start scd: %v", err)
	}

	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()

	out := l23jOutcome{runDir: runDir}
	deadline := time.After(l23jBootWait)
	addrPath := filepath.Join(runDir, "address")
poll:
	for {
		select {
		case err := <-done:
			out.exited = true
			out.code = cmd.ProcessState.ExitCode()
			_ = err
			break poll
		case <-deadline:
			break poll
		default:
			if _, statErr := os.Stat(addrPath); statErr == nil {
				out.served = true
				break poll
			}
			time.Sleep(50 * time.Millisecond)
		}
	}

	if !out.exited {
		_ = cmd.Process.Kill()
		<-done
	}
	out.log = buf.String()
	if _, err := os.Stat(addrPath); err == nil {
		out.address = true
	}
	if _, err := os.Stat(filepath.Join(runDir, "token")); err == nil {
		out.token = true
	}
	return out
}

func repoRootL23j(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found walking up from cwd")
		}
		dir = parent
	}
}
