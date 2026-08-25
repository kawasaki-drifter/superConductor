//go:build gate && livegate

// G-PROV-a — the provision surface (Phase 4), REVIEWER-authored FIRST, frozen against docs/07 §3 before
// the handlers exist. The ingestion SUBSTANCE is already built + gated (ingestion/*.py, gates/L2.4); this
// gate proves the WIRING: POST /v1/provision/ingest, token-gated, spawns the SEPARATE ingestion program
// (scripts/ingest.sh → python -m ingestion.ingest, the sanctioned Go-free seam) writing a STAGING corpus,
// fail-closed (a bad corpus is refused, nothing half-written). The running Go process gains NO in-process
// corpus write path (G2.2b holds — provision shells out to the separate program, docs/05 §2).
//
// livegate: ingestion needs the LOCAL resident embedder (nomic-embed via Ollama). REDs until the routes
// are wired (they answer 501 today).

package provision

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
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

// bootProvisionable boots a real scd (unsealed cold box is fine — provision writes a STAGING corpus, not
// the served store) and returns (base, token, stagingDir, stop). The staging dir is where provision writes.
// execCommand builds an *exec.Cmd rooted at dir (so `go build` and the daemon resolve the repo + scripts).
func execCommand(dir string, name string, args ...string) *exec.Cmd {
	c := exec.Command(name, args...)
	c.Dir = dir
	return c
}

// waitAddrToken polls <runDir>/{address,token} until both exist (or the boot budget expires), returning
// (base, token). On failure it dumps the daemon log from logDir and stops the process.
func waitAddrToken(t *testing.T, runDir, logDir string, stop func()) (string, string) {
	t.Helper()
	var base, token string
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
		b, _ := os.ReadFile(filepath.Join(logDir, "scd.log"))
		stop()
		t.Fatalf("G-PROV: scd did not come up.\n%s", b)
	}
	return base, token
}

func bootProvisionable(t *testing.T) (string, string, string, func()) {
	t.Helper()
	root := repoRoot(t)
	dir := t.TempDir()
	runDir := filepath.Join(dir, "run")
	stagingDir := filepath.Join(dir, "staging")
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(stagingDir, 0o755); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "scd")
	build := execCommand(root, "go", "build", "-tags", "gate", "-o", bin, "./cmd/scd")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("G-PROV: build scd: %v\n%s", err, out)
	}
	cmd := execCommand(root, bin, "--run-dir", runDir, "--provision-staging-dir", stagingDir)
	logf, _ := os.Create(filepath.Join(dir, "scd.log"))
	cmd.Stdout, cmd.Stderr = logf, logf
	if err := cmd.Start(); err != nil {
		t.Fatalf("G-PROV: start scd: %v", err)
	}
	stop := func() { _ = cmd.Process.Kill(); _, _ = cmd.Process.Wait() }
	base, token := waitAddrToken(t, runDir, dir, stop)
	return base, token, stagingDir, stop
}

func postIngest(t *testing.T, base, token, corpusDir string) int {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"corpus_dir": corpusDir})
	req, _ := http.NewRequest("POST", strings.TrimRight(base, "/")+"/v1/provision/ingest", bytes.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("G-PROV: ingest request failed: %v", err)
	}
	defer resp.Body.Close()
	return resp.StatusCode
}

// countCorpusChunks opens the staging corpus and counts corpus_chunk rows (0 if the file/table is absent).
//
// The staging corpus is CONTENT-ADDRESSED — `corpus-<hash>.db`, not a fixed `corpus.db` (cmd/scd's
// newStagePath, added so a second ingest cannot destroy the first). This fixture read the old fixed
// name and therefore counted 0 for EVERY run once that landed: not a failure, a silent zero, which
// is the fail-quiet shape that makes an assertion about chunk counts meaningless. Match the name
// SHAPE by glob instead of a literal a naming fix invalidates — the same repair gates/remote-host's
// G-RH-f/h needed for the same reason.
func countCorpusChunks(t *testing.T, stagingDir string) int {
	t.Helper()
	staged, gerr := filepath.Glob(filepath.Join(stagingDir, "corpus-*.db"))
	if gerr != nil || len(staged) == 0 {
		return 0
	}
	// Newest wins: a test that ingests twice leaves two, and the served one is the later.
	sort.Slice(staged, func(i, j int) bool {
		fi, ierr := os.Stat(staged[i])
		fj, jerr := os.Stat(staged[j])
		if ierr != nil || jerr != nil {
			return staged[i] < staged[j]
		}
		return fi.ModTime().Before(fj.ModTime())
	})
	stagePath := staged[len(staged)-1]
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

func TestGProvA_IngestWiring(t *testing.T) {
	base, token, stagingDir, stop := bootProvisionable(t)
	defer stop()
	root := repoRoot(t)
	goodCorpus := filepath.Join(root, "gates", "L1.3", "fixtures", "grounding-corpus")

	// (1) UNAUTHENTICATED provision is refused (the token gate, docs/07 §2/§3).
	if code := postIngest(t, base, "", goodCorpus); code != 401 {
		t.Fatalf("G-PROV FAILED: unauthenticated /v1/provision/ingest returned %d, want 401 (token-gated write, docs/07 §3)", code)
	}

	// (2) AUTHENTICATED valid corpus ingests through the SEPARATE program → the staging corpus gains chunks.
	if code := postIngest(t, base, token, goodCorpus); code != 200 {
		t.Fatalf("G-PROV FAILED: authenticated ingest of a valid corpus returned %d, want 200", code)
	}
	if n := countCorpusChunks(t, stagingDir); n == 0 {
		t.Fatal("G-PROV FAILED: after a 200 ingest the staging corpus has 0 chunks — the separate ingestion program did not run / did not write (the 200 was hollow)")
	}

	// (3) FAIL-CLOSED: a corpus the pipeline REFUSES (empty/unprovenanceable → ingest.sh exits non-zero)
	// must surface as a non-2xx refusal, NOT a 200. A 200 on a refused corpus is the promote-on-failure
	// defect — the endpoint would report success (and, worse, could promote a partial/empty corpus over a
	// good one). The pipeline is proven fail-closed at ingest.sh (exit 1, nothing written); the WIRING must
	// propagate that refusal to the wire, not swallow it into a hollow 200.
	before := countCorpusChunks(t, stagingDir)
	emptyDir := t.TempDir()
	code := postIngest(t, base, token, emptyDir)
	// A refused corpus must produce a LEGIBLE 4xx (the operator's corpus was rejected), never a 200 (hollow
	// success / promote-on-failure) and never a 5xx (a 500 means the wiring tried to promote a corpus that
	// was never written — the pipeline's clean fail-closed refusal leaked out as a server error instead of
	// a legible client refusal). Both 200 and 5xx are the promote-on-failure defect surfacing.
	if code < 400 || code >= 500 {
		t.Fatalf("G-PROV FAILED: a REFUSED ingest (empty corpus, ingest.sh exits non-zero) returned %d, want a legible 4xx. A 200 is a hollow success; a 5xx is the wiring promoting/renaming a corpus the fail-closed pipeline never wrote — either way the refusal was not handled as fail-closed.", code)
	}
	// And the refusal must not have disturbed the previously-good staging corpus.
	if after := countCorpusChunks(t, stagingDir); after != before {
		t.Fatalf("G-PROV FAILED: a refused ingest changed the staging corpus (%d→%d) — not fail-closed", before, after)
	}
	t.Logf("G-PROV PASS: provision/ingest is token-gated, spawns the separate ingestion program (staging corpus gained chunks), and a refused corpus surfaces non-2xx without disturbing the staged corpus.")
}
