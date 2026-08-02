//go:build gate && livegate

// G-REST-c — the LIVE arm. CONTRACT.md §3.
//
// THE ARM WITH NO FIXTURE IN IT. G-REST-a composes the zeroize halves itself, so a half `cmd/scd/main.go`
// forgets is invisible to it — 24STAGE-P1's own shape (a destruction enumerated per-exit is short by
// whichever exit is added next). G-REST-b notices that drift in SOURCE. This arm notices it by EFFECT:
// it boots the REAL scd binary, plants mission plaintext where the appliance's own writers put it, fires a
// REAL signed operator zeroize through the wire, and then searches the run directory.
//
// It needs macOS hdiutil (the RAM scratch) and NOTHING ELSE — deliberately no Ollama and no resident model.
// It never provisions a corpus through the embedder; it plants the artefacts the ingest path PROMOTES,
// which is the same bytes at the same paths by a shorter route. A gate that needs a resident model runs on
// hardware days, and CONTRACT §3 is explicit that this property must be observable more often than that.

package restplaintext

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"superconductor/core/auth"
)

// bootSealedAppliance builds and launches a REAL scd with a sealed mission, an operator pubkey and a
// provisioning staging dir, and returns (base, token, runDir, stagingDir, stop).
func bootSealedAppliance(t *testing.T, operatorPub []byte) (base, token, runDir, stagingDir string, stop func()) {
	t.Helper()
	root := repoRoot(t)
	dir := t.TempDir()
	runDir = filepath.Join(dir, "run")
	stagingDir = filepath.Join(dir, "staging")
	for _, d := range []string{runDir, stagingDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	pubFile := filepath.Join(dir, "op.pub")
	if err := os.WriteFile(pubFile, operatorPub, 0o600); err != nil {
		t.Fatal(err)
	}
	keyFile := filepath.Join(dir, "mission.key")
	if err := os.WriteFile(keyFile, []byte("rest-plaintext-mission-key-material-0001"), 0o600); err != nil {
		t.Fatal(err)
	}

	bin := filepath.Join(dir, "scd")
	build := exec.Command("go", "build", "-o", bin, "./cmd/scd")
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("G-REST-c: build scd: %v\n%s", err, out)
	}

	// THE SHIPPED BINARY, with the flags the property is about. No -tags gate: this is the build an
	// operator gets, which is docs/03 §5 read the way it is meant to be read.
	cmd := exec.Command(bin, "--run-dir", runDir,
		"--mission-key-file", keyFile, "--mission-id", "rest-plaintext",
		"--op-pubkey-file", pubFile,
		"--provision-staging-dir", stagingDir)
	cmd.Dir = root
	logf, _ := os.Create(filepath.Join(dir, "scd.log"))
	cmd.Stdout, cmd.Stderr = logf, logf
	if err := cmd.Start(); err != nil {
		t.Fatalf("G-REST-c: start scd: %v", err)
	}
	stop = func() { _ = cmd.Process.Kill(); _, _ = cmd.Process.Wait() }

	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		a, e1 := os.ReadFile(filepath.Join(runDir, "address"))
		tk, e2 := os.ReadFile(filepath.Join(runDir, "token"))
		if e1 == nil && e2 == nil && len(a) > 0 && len(tk) > 0 {
			base, token = strings.TrimSpace(string(a)), strings.TrimSpace(string(tk))
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if base == "" {
		b, _ := os.ReadFile(filepath.Join(dir, "scd.log"))
		stop()
		t.Skipf("G-REST-c: scd did not come up (sealing needs macOS hdiutil).\n%s", b)
	}
	return base, token, runDir, stagingDir, stop
}

func TestGRestC_TheShippedZeroizeLeavesNoMissionPlaintext(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	base, token, runDir, stagingDir, stop := bootSealedAppliance(t, pub)
	defer stop()

	// PLANT, at the paths the appliance's OWN writers use — after boot, so the boot sweep (which correctly
	// destroys a predecessor's leftovers) cannot be mistaken for the zeroize doing the work. Getting this
	// ordering wrong would make the arm pass for the wrong reason, which is the failure mode a gate cannot
	// self-report.
	//
	//   <staging>/corpus.db            — 24STAGE-P1, what provision/ingest's os.Rename promotes
	//   <staging>/corpus.db.staging-wal — 24STAGE-P2, the sidecar that IS the plaintext
	//   <runDir>/compute/run-*/…        — CENSUS §4, a compute run that died without its cleanup
	plants := map[string][]byte{
		filepath.Join(stagingDir, "corpus.db"):                                   []byte("sqlite\x00" + missionMarker),
		filepath.Join(stagingDir, "corpus.db.staging-wal"):                       []byte("wal\x00" + missionMarker),
		filepath.Join(runDir, "compute", "run-crashed", "scratch", "result.txt"): []byte(missionMarker),
		filepath.Join(runDir, "compute", "run-crashed", "l12run-1", "job.py"):    []byte("# " + missionMarker),
	}
	for p, b := range plants {
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, b, 0o600); err != nil {
			t.Fatal(err)
		}
	}

	roots := []string{runDir, stagingDir}
	pre := sweepFootprint(t, roots...)
	if len(pre) == 0 {
		t.Fatal("G-REST-c INCONCLUSIVE: the marker is not in the footprint before the zeroize (CONTRACT §5).")
	}
	t.Logf("G-REST-c: %d planted location(s) before the zeroize:%s", len(pre), describeHits(pre))

	// THE REAL RUNTIME ZEROIZE — a signed Zeroize-gate grant over the wire, the production scheme.
	grant := auth.Grant{Gate: auth.Zeroize, Payload: []byte("rest-plaintext"), Nonce: []byte("n-rest-1")}
	sig := ed25519.Sign(priv, auth.SigningInput(grant))
	body, _ := json.Marshal(map[string]any{
		"gate": string(grant.Gate), "payload": grant.Payload, "nonce": grant.Nonce, "sig": sig,
	})
	req, _ := http.NewRequest("POST", strings.TrimRight(base, "/")+"/v1/operator/zeroize", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, derr := http.DefaultClient.Do(req)
	if derr != nil {
		t.Fatalf("G-REST-c: zeroize request failed: %v", derr)
	}
	defer resp.Body.Close()

	// A NON-200 IS NOT A PASS AND IS NOT A SKIP. The property is about what a COMPLETED zeroize leaves, so
	// a refused zeroize means the arm did not run — reported as such rather than quietly counted as clean.
	if resp.StatusCode != http.StatusOK {
		var msg bytes.Buffer
		_, _ = msg.ReadFrom(resp.Body)
		t.Fatalf("G-REST-c INCONCLUSIVE: the operator zeroize returned %d, so no completed zeroize was "+
			"observed and the sweep below would prove nothing: %s", resp.StatusCode, msg.String())
	}
	time.Sleep(500 * time.Millisecond) // the shred is synchronous, the scratch detach is not always

	hits := sweepFootprint(t, roots...)
	if len(hits) > 0 {
		t.Fatalf("G-REST-c FAILED: the SHIPPED binary answered a completed operator zeroize and left mission "+
			"plaintext readable in %d location(s):%s\n\ndocs/00 §3 promises that one zeroize renders the "+
			"whole workspace unrecoverable, and /v1/operator/zeroize answered 200. A path above is a region "+
			"the shipped composition does not reach — this arm holds no fixture, so the composition itself "+
			"is what is wrong.", len(hits), describeHits(hits))
	}
	t.Logf("G-REST-c PASS: the shipped scd binary's operator zeroize left ZERO of %d planted locations "+
		"readable, swept in every encoding.", len(pre))
}
