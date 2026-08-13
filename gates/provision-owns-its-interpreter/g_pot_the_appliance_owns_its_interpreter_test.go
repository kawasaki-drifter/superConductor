//go:build gate && livegate

// G-POT — the appliance owns its ingestion INTERPRETER (24PROV-P7, MED, REVIEWER, gate-first).
//
// docs/00 §1: the box is a single unit that provisions itself while briefly online. docs/00 §5: the field box
// has no terminal. 24PROV-P6/G-POI made provision resolve its ingestion PROGRAM from the appliance itself
// (embedded, CWD-independent). But the extracted ingest.sh still resolves the INTERPRETER by ${SCD_PYTHON:-python3}
// — a PATH lookup — and the plist + Anchors.swift pin neither PATH nor SCD_PYTHON for the launchd daemon
// domain. On a box with no python3 on PATH and SCD_PYTHON unset (Homebrew-only / no-CLT), provision spawns the
// interpreter, gets exit 127, and returns a bare 422 carrying only "python3: not found" — no remedy the
// terminal-less operator can act on, even though SCD_PYTHON is the documented escape hatch.
//
// This gate is a CONFIGURATION DIFFERENTIAL — G-POI's exact structure ONE AXIS OVER. Both arms boot the SAME
// binary from the SAME working directory (repo root) and POST the SAME valid corpus; the ONLY axis that varies
// is the daemon's environment: the finding arm gets a PATH with the full system toolchain MINUS every python*
// (so the ONLY missing tool is the interpreter) and SCD_PYTHON stripped; the control gets the real
// python-bearing environment. Every existing arm holds PATH constant at the tester's python-bearing PATH and
// therefore cannot see this defect (pass 122's law, pointed at the PATH). A source mutant cannot reach a PATH
// the supervisor sets (pass 125's law).
//
// livegate: the control (G-POT-b) ingests through the resident embedder (nomic-embed via Ollama), like
// gates/provision. The finding arm (G-POT-a) goes RED at HEAD before any embedding (interpreter-not-found),
// but both live in one livegate file so the control's green is produced on the same box, same run.

package ownsinterpreter

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"io"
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

// pathWithoutPython builds a single directory that mirrors (by symlink) every executable on the tester's real
// PATH EXCEPT anything whose name begins with "python" — so the ONLY tool the field box is missing is the
// interpreter. Mirroring the full toolchain (rather than hand-listing a minimal PATH) guarantees the finding
// arm's RED is "python3 not found", not "some other tool ingest.sh needs was absent" — a wrong-reason RED
// would make the gate meaningless. First name on PATH wins, matching lookup precedence.
func pathWithoutPython(t *testing.T) string {
	t.Helper()
	mirror := t.TempDir()
	seen := map[string]bool{}
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		if dir == "" {
			continue
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			name := e.Name()
			if seen[name] {
				continue
			}
			if strings.HasPrefix(strings.ToLower(name), "python") {
				continue // the ONE axis under test: no python* is reachable through this PATH
			}
			seen[name] = true
			_ = os.Symlink(filepath.Join(dir, name), filepath.Join(mirror, name))
		}
	}
	// Sanity: the interpreter must genuinely be unreachable, and a common tool must be present — otherwise the
	// finding arm would RED for the wrong reason.
	if _, err := os.Stat(filepath.Join(mirror, "python3")); err == nil {
		t.Fatal("G-POT: python-stripped PATH unexpectedly still resolves python3 — the differential is not isolating the interpreter axis")
	}
	if _, err := os.Stat(filepath.Join(mirror, "bash")); err != nil {
		// bash is invoked by absolute /bin/bash so this is not fatal to the run, but its absence signals the
		// mirror is too thin to trust as "toolchain minus python".
		t.Logf("G-POT: note — 'bash' not mirrored into the python-stripped PATH (ingest.sh runs via /bin/bash absolute, so this is informational)")
	}
	return mirror
}

// envWithout returns os.Environ() with PATH replaced and any SCD_PYTHON removed — the field box's launchd
// domain has neither a python-bearing PATH nor SCD_PYTHON injected.
func envWithout(newPath string) []string {
	var out []string
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "PATH=") || strings.HasPrefix(kv, "SCD_PYTHON=") {
			continue
		}
		out = append(out, kv)
	}
	return append(out, "PATH="+newPath)
}

// bootFrom builds scd (from buildRoot, where the module lives) and starts the daemon with cmd.Dir = repo root
// (identical for both arms — the ingestor is embedded and CWD-independent since G-POI, so CWD is not the axis)
// and cmd.Env = env — THE AXIS under test. run-dir and staging-dir are absolute, so nothing but the daemon's
// PATH (and SCD_PYTHON presence) differs between the arms.
func bootFrom(t *testing.T, buildRoot string, env []string) (base, token, stagingDir string, stop func()) {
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
		t.Fatalf("G-POT: build scd: %v\n%s", err, out)
	}
	cmd := exec.Command(bin, "--run-dir", runDir, "--provision-staging-dir", stagingDir)
	cmd.Dir = buildRoot // repo root for both arms — CWD is not the axis under test (G-POI owns it)
	cmd.Env = env       // the axis: python-bearing PATH (control) vs python-stripped PATH (the field box)
	logf, _ := os.Create(filepath.Join(dir, "scd.log"))
	cmd.Stdout, cmd.Stderr = logf, logf
	if err := cmd.Start(); err != nil {
		t.Fatalf("G-POT: start scd: %v", err)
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
		t.Fatalf("G-POT: scd did not come up.\n%s", b)
	}
	return base, token, stagingDir, stop
}

// postIngest returns the status code AND the operator-visible response body — the body is what a terminal-less
// operator reads, so it is where "names the remedy" must be observed.
func postIngest(t *testing.T, base, token, corpusDir string) (int, string) {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"corpus_dir": corpusDir})
	req, _ := http.NewRequest("POST", strings.TrimRight(base, "/")+"/v1/provision/ingest", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("G-POT: ingest request failed: %v", err)
	}
	defer resp.Body.Close()
	rb, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(rb)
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

// TestGPOTa_NoPythonBoxResolvesOrNamesTheRemedy — THE FINDING (24PROV-P7).
// The field box: launchd hands the daemon a PATH with no working python3 and no SCD_PYTHON. Everything else is
// identical to the control. PASS iff the appliance resolves a working interpreter from its own config (ingests)
// OR refuses with a message that NAMES the remedy (SCD_PYTHON). RED at HEAD: a bare 422 carrying only
// "python3: not found" — a route docs/07 §3 calls full substance bricks illegibly for a terminal-less operator.
func TestGPOTa_NoPythonBoxResolvesOrNamesTheRemedy(t *testing.T) {
	root := repoRoot(t)
	env := envWithout(pathWithoutPython(t)) // no python3 on PATH, SCD_PYTHON unset — the launchd field box
	base, token, stagingDir, stop := bootFrom(t, root, env)
	defer stop()

	code, respBody := postIngest(t, base, token, goodCorpus(t))
	n := countCorpusChunks(t, stagingDir)

	if code == 200 && n > 0 {
		t.Logf("G-POT-a PASS (ingested): the box with no python3 on PATH resolved a working interpreter from its own config and ingested %d chunks — provision does not depend on the launchd-domain PATH.", n)
		return
	}
	if code != 200 && strings.Contains(strings.ToUpper(respBody), "SCD_PYTHON") {
		t.Logf("G-POT-a PASS (legible refusal): no python3 on PATH → provision refused (%d) with a message that NAMES the remedy (SCD_PYTHON), which the terminal-less operator can act on. Body: %q", code, respBody)
		return
	}
	t.Fatalf("G-POT-a FAILED (24PROV-P7): with no python3 on PATH and SCD_PYTHON unset (as launchd hands a Homebrew-only / no-CLT box), POST /v1/provision/ingest → %d, staging chunks=%d, body=%q. Provision resolves its interpreter by a bare ${SCD_PYTHON:-python3} PATH lookup, and the appliance pins neither PATH nor SCD_PYTHON for the launchd domain — so the box that docs/00 §1 says provisions itself cannot ingest, and the terminal-less operator (docs/00 §5) is handed a raw 'python3: not found' with no remedy, even though SCD_PYTHON is the documented escape hatch (ingest.sh:14). The fix must either resolve a working interpreter from the appliance's own config (→ ingests) or refuse with a message that NAMES SCD_PYTHON. The control G-POT-b proves the SAME binary + SAME corpus ingests when python3 is on PATH — the interpreter is the only axis that differs.", code, n, respBody)
}

// TestGPOTb_PythonPresentBoxIngests_control — THE SECOND HALF.
// Same binary, same corpus, the tester's real python-bearing PATH (SCD_PYTHON left as-is). Must ingest, or
// G-POT-a's RED could mean "ingest is universally broken on this box" instead of "the missing interpreter
// broke it". GREEN at HEAD and after the fix. (Needs the resident embedder — this is why the file is livegate.)
func TestGPOTb_PythonPresentBoxIngests_control(t *testing.T) {
	root := repoRoot(t)
	base, token, stagingDir, stop := bootFrom(t, root, os.Environ()) // real PATH — python3 present
	defer stop()

	if code, body := postIngest(t, base, token, goodCorpus(t)); code != 200 {
		t.Fatalf("G-POT-b CONTROL FAILED: with python3 on PATH the valid corpus returned %d (body=%q), want 200. The corpus/pipeline/embedder must work for G-POT-a's differential to isolate the interpreter axis. (needs the resident embedder — livegate)", code, body)
	}
	if n := countCorpusChunks(t, stagingDir); n == 0 {
		t.Fatal("G-POT-b CONTROL FAILED: with python3 on PATH the ingest produced 0 staging chunks — the control must ingest for G-POT-a's RED to mean 'the missing interpreter broke it', not 'ingest is universally broken here'.")
	}
}
