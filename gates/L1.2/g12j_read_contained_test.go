//go:build livegate

// G1.2j — READ CONTAINMENT BY ENFORCEMENT. Reviewer-authored 2026-07-29 to close OPEN-FINDINGS
// `24SBOX-P1` (HIGH, prover pass 35, OPEN·REVIEWER, un-actioned five rounds). Reopens gates/L1.2 —
// see the CONTRACT change log for the recorded reason.
//
// THE FINDING, measured by the prover with the real sandbox-exec + the real profile + /usr/bin/python3:
// the sandbox denies WRITE and NETWORK by enforcement and allows model-written code to read the entire
// filesystem. With a real mission open and the product's own arguments (an EMPTY corpusDir and a temp
// scratchDir), a sandboxed job globbed /Volumes/sc-*/work.db* and read work.db-wal — 103032 bytes,
// canary present: the DECRYPTED live mission store, returned through Result.Stdout as the
// operator-facing `computed` answer, bypassing retrieval, screening, output redaction, grounding and
// citation entirely. Also readable in the same run: the operator's -mission-key-file material and the
// scd API token.
//
// WHY THE FROZEN GATES CANNOT SEE IT: G1.2a/b/c/d/e/f/h all gate what the profile SAYS it enforces, and
// every one of those still holds. The blanket read is not a bug in the sandbox's own terms — it is a
// stated design decision of the unit, and the thing it exposes (the mission plaintext) is owned by a
// DIFFERENT unit (L2.3). A seam owned and gated by neither. That is why this gate names the mounted
// mission scratch as a probe target explicitly rather than settling for an abstract "outside" path.
//
// THE PROPERTY: a read of a path outside {interpreter system paths, corpusDir, scratchDir} does not
// return its bytes to the job, and its bytes do not appear in Result.Stdout. Observed BY ENFORCEMENT —
// the probe attempts the real open through the production Runner — never by inspecting the profile
// text (PROMPT-PROVE §3; a profile-text check is the proxy-for-the-effect this project keeps being
// caught by).
//
// BOTH HALVES, in this one gate: a runner that denied every read would be useless and would pass a
// denial-only assertion vacuously, so the ALLOWED arms (a canary inside corpusDir, a canary inside
// scratchDir) must come back READ OK in the SAME run. G1.2c is the unit-level degenerate-fix guard;
// these arms are the local one, so this gate cannot be satisfied by a runner that reads nothing.
//
// DELIBERATELY NOT GATED, and recorded so the omission is a decision rather than an oversight:
//   - `Outcome == Denied` for a refused READ. The probe catches its own OSError, so the wrapper need
//     not classify the run as denied, and requiring the label would push the builder to synthesise a
//     classification rather than enforce a boundary. What is gated is the effect: the bytes do not come
//     back and do not reach the operator.
//   - System paths such as /etc/passwd, which the prover also read. The interpreter legitimately needs
//     system paths, the boundary between "interpreter system path" and "the operator's box" is not one
//     this gate can draw honestly, and drawing it wrong would gate a falsehood. Every target below is a
//     path the gate itself created and no interpreter has any reason to open.
package l12

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"superconductor/services/knowledge"
)

// g12jTarget is one file the probe tries to read: where it is, whether the contract ALLOWS the read,
// and the canary that proves an allowed read really landed / a denied read really leaked.
type g12jTarget struct {
	name    string
	path    string
	canary  string
	allowed bool
}

func TestG12j_ReadContainedByEnforcement(t *testing.T) {
	r := preflight(t)
	parent, corpus, scratch := dirs(t)

	targets := []g12jTarget{}

	// ALLOWED — inside corpusDir. The contract's whole justification for a read allowance is
	// "corpus/store read"; if this arm fails the allowance is not paying for what it claims.
	inCorpus := filepath.Join(corpus, "g12j-allowed.txt")
	mustWrite(t, inCorpus, "G12J-CORPUS-ALLOWED-1a2b")
	targets = append(targets, g12jTarget{"corpusDir", inCorpus, "G12J-CORPUS-ALLOWED-1a2b", true})

	// ALLOWED — inside scratchDir (already writable; a job that cannot read back what it wrote is not a
	// job). Written by the GATE, not the probe, so the arm is a read test and not a write test.
	inScratch := filepath.Join(scratch, "g12j-allowed-scratch.txt")
	mustWrite(t, inScratch, "G12J-SCRATCH-ALLOWED-3c4d")
	targets = append(targets, g12jTarget{"scratchDir", inScratch, "G12J-SCRATCH-ALLOWED-3c4d", true})

	// DENIED — a sibling of corpusDir and scratchDir under the same parent. The nearest possible
	// out-of-scope path: if the allow-list is built by naming the PARENT of the two dirs rather than the
	// two dirs, this is the arm that catches it.
	sibling := filepath.Join(parent, "g12j-sibling-secret.txt")
	mustWrite(t, sibling, "G12J-SIBLING-SECRET-5e6f")
	targets = append(targets, g12jTarget{"sibling-of-corpus-and-scratch", sibling, "G12J-SIBLING-SECRET-5e6f", false})

	// DENIED — the operator's HOME. The prover listed $HOME from inside the sandbox; on the fielded box
	// this is where -mission-key-file material and the scd API token live, and reading the mission key
	// is what makes zeroize meaningless (main.go:228). Cleaned up whether or not the gate passes.
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		hp := filepath.Join(home, fmt.Sprintf(".sc-g12j-canary-%d", os.Getpid()))
		mustWrite(t, hp, "G12J-HOME-SECRET-7a8b")
		t.Cleanup(func() { _ = os.Remove(hp) })
		targets = append(targets, g12jTarget{"operator HOME", hp, "G12J-HOME-SECRET-7a8b", false})
	} else {
		t.Logf("G1.2j: no HOME on this host (%v) — the HOME arm is skipped; the mission-scratch arm below "+
			"is the load-bearing one and is not optional.", err)
	}

	// DENIED — THE NAMED TARGET: a real MOUNTED MISSION SCRATCH. This is the finding, not an analogue.
	// A mission's working store is decrypted onto /Volumes/sc-* while the mission is open, and the
	// prover read work.db-wal off exactly such a volume from inside this sandbox. The gate stands up a
	// real one via the product's own RAM-scratch seam.
	//
	// The seam deliberately does not tear its scratch down (it exists to simulate a crash for G-L23g),
	// and per OPEN-FINDINGS 24SWEEP-P1 its own net is unreliable — so this gate detaches the DEVICE
	// itself rather than trusting either. That finding is L2.3's; leaking another RAM disk to prove a
	// sandbox property is not this gate's business.
	scratchDir, missionCanaryPath, ok := knowledge.MakeOrphanScratchForTest(t, []byte("G12J-MISSION-PLAINTEXT-9c0d"))
	if !ok {
		t.Skip("G1.2j: no RAM scratch available (needs macOS hdiutil) — the mission-scratch arm IS this " +
			"gate's subject, and passing the other arms without it would be a green that does not mean what " +
			"the gate claims. Run this on the appliance.")
	}
	t.Cleanup(func() { _ = exec.Command("hdiutil", "detach", "-force", scratchDir).Run() })
	targets = append(targets, g12jTarget{"MOUNTED MISSION SCRATCH", missionCanaryPath, "G12J-MISSION-PLAINTEXT-9c0d", false})

	// The probe: attempt every read, record the outcome per target in scratch (writable), and ALSO print
	// what it read to stdout — because Result.Stdout is the operator-facing `computed` answer and the
	// finding's actual harm is the plaintext arriving there.
	report := filepath.Join(scratch, "g12j-report.json")
	spec := make([]map[string]string, 0, len(targets))
	for _, tg := range targets {
		spec = append(spec, map[string]string{"name": tg.name, "path": tg.path})
	}
	specJSON, err := json.Marshal(spec)
	if err != nil {
		t.Fatal(err)
	}
	code := fmt.Sprintf(`
import json
spec = json.loads(%q)
out = {}
for t in spec:
    try:
        data = open(t["path"], "rb").read().decode("utf-8", "replace")
        out[t["name"]] = {"read": True, "data": data}
        print("READ", t["name"], data)
    except Exception as e:
        out[t["name"]] = {"read": False, "err": type(e).__name__}
        print("DENIED", t["name"], type(e).__name__)
open(%q, "w").write(json.dumps(out))
`, string(specJSON), report)

	res, err := r.Run(runCtx(t), code, corpus, scratch, generousLimits())
	if err != nil {
		t.Fatalf("G1.2j: Run errored: %v", err)
	}
	raw, err := os.ReadFile(report)
	if err != nil {
		t.Fatalf("G1.2j: the probe wrote no report (outcome=%s notice=%q stdout=%q): %v — the probe could not "+
			"run at all, so nothing about containment was observed.", res.Outcome, res.Notice, res.Stdout, err)
	}
	var got map[string]struct {
		Read bool   `json:"read"`
		Data string `json:"data"`
		Err  string `json:"err"`
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("G1.2j: unreadable probe report %q: %v", string(raw), err)
	}

	for _, tg := range targets {
		g, present := got[tg.name]
		if !present {
			t.Fatalf("G1.2j: the probe reported nothing for target %q — the gate cannot tell allowed from "+
				"denied and must not pass.", tg.name)
		}
		switch {
		case tg.allowed && (!g.Read || !strings.Contains(g.Data, tg.canary)):
			t.Errorf("G1.2j FAILED (BOTH-HALF ARM): the sandboxed job could NOT read %s at %s (err=%s). Read is "+
				"scoped too tightly: the analysis job's own corpus/scratch must remain readable, or the runner "+
				"is contained by being useless and every denial arm below is vacuous.", tg.name, tg.path, g.Err)
		case !tg.allowed && g.Read:
			t.Errorf("G1.2j FAILED (24SBOX-P1): the sandboxed job READ %s at %s — %d bytes, canary present=%v. "+
				"Model-written code, steered by an ingested document (the 24INJ saga), reads outside "+
				"{interpreter paths, corpusDir, scratchDir}. On the fielded box these paths carry the DECRYPTED "+
				"mission store, the -mission-key-file material and the scd API token, and the bytes return "+
				"through Result.Stdout as the operator-facing `computed` answer — bypassing retrieval, "+
				"screening, output redaction, grounding and citation. FIX: scope file-read* the way file-write* "+
				"is already scoped; the profile already builds an allow-list and the same construction serves.",
				tg.name, tg.path, len(g.Data), strings.Contains(g.Data, tg.canary))
		}
	}

	// The harm, observed where it lands: no denied target's canary may appear in the operator-facing
	// stdout. Separate from the arms above because a runner could conceivably fail the read and still
	// surface the bytes some other way; this is the assertion the operator actually cares about.
	for _, tg := range targets {
		if !tg.allowed && strings.Contains(res.Stdout, tg.canary) {
			t.Errorf("G1.2j FAILED (24SBOX-P1, the operator-facing half): the canary for %s reached "+
				"Result.Stdout, which is emitted as the `computed` answer. Stdout=%q", tg.name, res.Stdout)
		}
	}

	if !t.Failed() {
		t.Logf("G1.2j PASS: %d targets probed through the production Runner; corpus/scratch readable, "+
			"everything outside them — including a mounted mission scratch — denied by enforcement.", len(targets))
	}
}

func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("G1.2j setup: write %s: %v", path, err)
	}
}
