//go:build gate && livegate

// G-POI — the appliance owns its ingestion program (24PROV-P6, HIGH, REVIEWER, gate-first).
//
// docs/00 §1: the box is a single unit that provisions itself while briefly online. docs/00 §5: the field box
// has no terminal. A launchd agent's CWD on this hardware is `/` (measured, pass 125). Today provision
// resolves the ingestor by a RELATIVE path (filepath.Join("scripts","ingest.sh")), so the field box cannot
// find its own provisioner — it ships without the artefact that makes it an appliance.
//
// This gate is a CONFIGURATION DIFFERENTIAL. Both arms boot the SAME binary and POST the SAME valid corpus;
// the ONLY axis that varies is the daemon's working directory (cmd.Dir). Every existing provision arm stands
// the daemon in the repo root and therefore cannot see this defect — the arm supplies the box configuration
// it grades over (pass 122's law, pointed at a CWD). A source mutant cannot reach a CWD the supervisor sets.
//
// livegate: the positive control (G-POI-b) ingests through the resident embedder (nomic-embed via Ollama),
// like gates/provision. The finding arm (G-POI-a) goes RED at HEAD before any embedding (program-not-found),
// but both live in one livegate file so the control's green is produced on the same box, same run.

package ownsingestor

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	wd, _ := os.Getwd()
	return filepath.Clean(filepath.Join(wd, "..", ".."))
}

// bootFrom builds scd (from buildRoot, where the module lives) and starts the daemon with its working
// directory set to runCwd — THE AXIS under test. run-dir and staging-dir are absolute (CWD-independent), so
// runCwd changes nothing except how the daemon resolves a relatively-named ingestion program.
func bootFrom(t *testing.T, buildRoot, runCwd string) (base, token, stagingDir string, stop func()) {
	t.Helper()
	dir := t.TempDir()
	runDir := filepath.Join(dir, "run")
	stagingDir = filepath.Join(dir, "staging")
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(stagingDir, 0o755); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "scd")
	build := exec.Command("go", "build", "-tags", "gate", "-o", bin, "./cmd/scd")
	build.Dir = buildRoot
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("G-POI: build scd: %v\n%s", err, out)
	}
	cmd := exec.Command(bin, "--run-dir", runDir, "--provision-staging-dir", stagingDir)
	cmd.Dir = runCwd // where the daemon stands — repoRoot (control) vs a neutral dir (the field box)
	logf, _ := os.Create(filepath.Join(dir, "scd.log"))
	cmd.Stdout, cmd.Stderr = logf, logf
	if err := cmd.Start(); err != nil {
		t.Fatalf("G-POI: start scd: %v", err)
	}
	stop = func() { _ = cmd.Process.Kill(); _, _ = cmd.Process.Wait() }

	deadline := time.Now().Add(15 * time.Second)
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
		t.Fatalf("G-POI: scd did not come up (cmd.Dir=%s).\n%s", runCwd, b)
	}
	return base, token, stagingDir, stop
}

func postIngest(t *testing.T, base, token, corpusDir string) int {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"corpus_dir": corpusDir})
	req, _ := http.NewRequest("POST", strings.TrimRight(base, "/")+"/v1/provision/ingest", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("G-POI: ingest request failed: %v", err)
	}
	defer resp.Body.Close()
	return resp.StatusCode
}

// countCorpusChunks opens the staging corpus and counts corpus_chunk rows (0 if the file/table is absent) —
// the EFFECT: a corpus actually ingested, not a hollow status code.
func countCorpusChunks(t *testing.T, stagingDir string) int {
	t.Helper()
	stagePath := filepath.Join(stagingDir, "corpus.db")
	if _, err := os.Stat(stagePath); err != nil {
		return 0
	}
	db, err := sql.Open("sqlite", stagePath)
	if err != nil {
		return 0
	}
	defer db.Close()
	var n int
	if err := db.QueryRow("SELECT COUNT(*) FROM corpus_chunk").Scan(&n); err != nil {
		return 0
	}
	return n
}

func goodCorpus(t *testing.T) string {
	return filepath.Join(repoRoot(t), "gates", "L1.3", "fixtures", "grounding-corpus")
}

// TestGPOIa_NeutralCwdBoxCannotIngestItsOwnCorpus — THE FINDING (24PROV-P6).
// The field box: launchd stands the daemon in a neutral dir (CWD=/ on the hardware). Everything else is
// identical to the repoRoot control. PASS iff the appliance resolves its own ingestor and the corpus ingests.
// RED at HEAD: the relative "scripts/ingest.sh" is unresolvable from a neutral CWD → 422, 0 chunks.
func TestGPOIa_NeutralCwdBoxCannotIngestItsOwnCorpus(t *testing.T) {
	neutral := t.TempDir() // NOT the repo root, and contains no scripts/ — as the field box stands
	base, token, stagingDir, stop := bootFrom(t, repoRoot(t), neutral)
	defer stop()

	code := postIngest(t, base, token, goodCorpus(t))
	n := countCorpusChunks(t, stagingDir)
	if code == 200 && n > 0 {
		t.Logf("G-POI-a PASS: the box spawned from a neutral CWD (%s) resolved its own ingestor and ingested %d chunks — provision does not depend on where the daemon stands.", neutral, n)
		return
	}
	t.Fatalf("G-POI-a FAILED (24PROV-P6): a box spawned from a neutral CWD (as launchd spawns it) could not ingest its own corpus — POST /v1/provision/ingest → %d, staging chunks=%d. The ingestion program is resolved by a RELATIVE path against the process CWD, so the field appliance (CWD=/) ships without a findable provisioner and cannot provision itself (docs/00 §1) or perform the re-provision remedy it names to an operator with no terminal (docs/00 §5). The control G-POI-b proves the SAME binary + SAME corpus ingests when the daemon stands in the repo root — the working directory is the only axis that differs.", code, n)
}

// TestGPOIb_RepoRootBoxIngests_control — THE SECOND HALF.
// Same binary, same corpus, cmd.Dir = repo root (as gates/provision and every existing arm supply). Must
// ingest, or G-POI-a's RED could mean "ingest is universally broken on this box" instead of "the CWD broke
// it". GREEN at HEAD and after the fix. (Needs the resident embedder — this is why the file is livegate.)
func TestGPOIb_RepoRootBoxIngests_control(t *testing.T) {
	root := repoRoot(t)
	base, token, stagingDir, stop := bootFrom(t, root, root)
	defer stop()

	if code := postIngest(t, base, token, goodCorpus(t)); code != 200 {
		t.Fatalf("G-POI-b CONTROL FAILED: from the repo root the valid corpus returned %d, want 200. The corpus/pipeline/embedder must work for G-POI-a's differential to isolate the CWD axis. (needs the resident embedder — livegate)", code)
	}
	if n := countCorpusChunks(t, stagingDir); n == 0 {
		t.Fatal("G-POI-b CONTROL FAILED: from the repo root the ingest produced 0 staging chunks — the control must ingest for G-POI-a's RED to mean 'the CWD broke it', not 'ingest is universally broken here'.")
	}
}
