//go:build gate && livegate

// G-REOPEN-c + G-REOPEN-d — BUILD-QUEUE Q2 (online store/loadout reopen), the LIVE half. REVIEWER-authored
// FIRST, frozen against docs/07 §3 + docs/00 §2-§3 + docs/01 §4 before the reopen exists. LIVE because a
// store ingest shells to the resident embedder (scripts/ingest.sh → nomic-embed via Ollama) and the sealed
// path needs macOS hdiutil for the RAM-scratch working store — exactly as G-PROV-a / G-L23h.
//
// G-REOPEN-c: a successful POST /v1/provision/ingest atomically swaps the SERVED store in the running
//             process, so GET /v1/library reflects the newly ingested corpus WITHOUT a restart. Today
//             ingest writes a STAGING corpus (cmd/scd/provision_ingest.go) and s.store (read by
//             handleLibrary) is untouched — a docs/04 timestamp-lie (24PROV-P1 "STILL UNBUILT").
// G-REOPEN-d: a SEALED mission reopens SEALED — after an online ingest+reopen and shutdown, no mission
//             corpus PLAINTEXT exists at rest (the seal survives the swap, or the swap refused). A reopen
//             that points the served store at the plaintext staging corpus would silently drop the seal.
//             Reuses G-L23h's at-rest canary scan.

package reopen

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// corpusCanaries are known plaintext strings present in the committed grounding corpus (the same set
// G-L23h scans for). A served row's text containing one ties the SERVED library to the ingested corpus.
var corpusCanaries = []string{"QX-1187", "coolant pressure", "designation code", "B-449", "shutdown"}

func groundingCorpus(t *testing.T) string {
	t.Helper()
	c := filepath.Join(repoRoot(t), "gates", "L1.3", "fixtures", "grounding-corpus")
	if _, err := os.Stat(c); err != nil {
		t.Skipf("G-REOPEN: committed grounding corpus missing (%v)", err)
	}
	return c
}

// bootIngestable boots an UNSEALED scd (honest cold state) with a staging dir, returning
// (base, token, runDir, stop). The served store is <runDir>/store.db (empty); ingest writes the staging
// corpus; the reopen (Q2) must make the served store reflect it.
func bootIngestable(t *testing.T, sealed bool) (string, string, string, func()) {
	t.Helper()
	root := repoRoot(t)
	dir := t.TempDir()
	runDir := filepath.Join(dir, "run")
	stagingDir := filepath.Join(dir, "staging")
	_ = os.MkdirAll(runDir, 0o755)
	_ = os.MkdirAll(stagingDir, 0o755)
	bin := filepath.Join(dir, "scd")
	build := exec.Command("go", "build", "-tags", "gate", "-o", bin, "./cmd/scd")
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("G-REOPEN: build scd: %v\n%s", err, out)
	}
	args := []string{"--run-dir", runDir, "--provision-staging-dir", stagingDir}
	if sealed {
		keyPath := filepath.Join(dir, "mission.key")
		key := make([]byte, 48)
		for i := range key {
			key[i] = byte(i*13 + 7)
		}
		if err := os.WriteFile(keyPath, key, 0o600); err != nil {
			t.Fatal(err)
		}
		args = append(args, "--mission-key-file", keyPath, "--mission-id", "g-reopen-d")
	}
	cmd := exec.Command(bin, args...)
	cmd.Dir = root
	logf, _ := os.Create(filepath.Join(dir, "scd.log"))
	cmd.Stdout, cmd.Stderr = logf, logf
	if err := cmd.Start(); err != nil {
		t.Fatalf("G-REOPEN: start scd: %v", err)
	}
	// GRACEFUL stop: SIGTERM so main.go's signal handler runs srv.Shutdown and the deferred sealed.Close()
	// SEALS the working store to ciphertext at rest (a SIGKILL would bypass the seal, so the at-rest scan
	// could not observe the real shipped seal). Fall back to SIGKILL if it does not exit promptly.
	stop := func() {
		_ = cmd.Process.Signal(syscall.SIGTERM)
		done := make(chan struct{})
		go func() { _, _ = cmd.Process.Wait(); close(done) }()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			_ = cmd.Process.Kill()
			<-done
		}
	}
	if sealed {
		// A sealed boot needs hdiutil for the RAM scratch; if it dies, this is an infra Skip (like G-L23h),
		// not a failure. Detect by whether the address/token appear.
		base, token := waitAddrTokenOrSkip(t, runDir, dir, stop)
		return base, token, runDir, stop
	}
	base, token := waitAddrToken(t, runDir, dir, stop)
	return base, token, runDir, stop
}

// waitAddrTokenOrSkip is waitAddrToken but Skips (not Fatals) if the sealed daemon never came up — a
// sealed boot depends on macOS hdiutil the CI box may lack (G-L23h posture).
func waitAddrTokenOrSkip(t *testing.T, runDir, logDir string, stop func()) (string, string) {
	t.Helper()
	// A sealed daemon may never come up on a box without hdiutil — poll, then Skip (not Fatal).
	for i := 0; i < 150; i++ {
		a, e1 := os.ReadFile(filepath.Join(runDir, "address"))
		tk, e2 := os.ReadFile(filepath.Join(runDir, "token"))
		if e1 == nil && e2 == nil && len(a) > 0 && len(tk) > 0 {
			return strings.TrimSpace(string(a)), strings.TrimSpace(string(tk))
		}
		time.Sleep(100 * time.Millisecond)
	}
	b, _ := os.ReadFile(filepath.Join(logDir, "scd.log"))
	stop()
	t.Skipf("G-REOPEN-d: sealed scd did not come up (needs macOS hdiutil for the RAM scratch):\n%s", b)
	return "", ""
}

func ingest(t *testing.T, base, token, corpusDir string) int {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"corpus_dir": corpusDir})
	req, _ := http.NewRequest("POST", strings.TrimRight(base, "/")+"/v1/provision/ingest", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("G-REOPEN: ingest POST failed: %v", err)
	}
	defer resp.Body.Close()
	return resp.StatusCode
}

// libraryTexts returns the SERVED library rows' text (the observable store-reopen effect).
func libraryTexts(t *testing.T, base, token string) []string {
	t.Helper()
	req, _ := http.NewRequest("GET", strings.TrimRight(base, "/")+"/v1/library", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("G-REOPEN: library GET failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("G-REOPEN: GET /v1/library returned %d, want 200", resp.StatusCode)
	}
	var rows []struct {
		Text string `json:"text"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&rows); err != nil {
		t.Fatalf("G-REOPEN: library did not decode: %v", err)
	}
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.Text)
	}
	return out
}

func anyCanary(texts []string) string {
	for _, tx := range texts {
		for _, c := range corpusCanaries {
			if strings.Contains(tx, c) {
				return c
			}
		}
	}
	return ""
}

// G-REOPEN-c — a successful ingest reopens the SERVED store in the running process: baseline /v1/library
// is empty of the corpus; after ingest, the SAME process serves rows carrying the ingested corpus.
func TestGReopenC_StoreServedSwap(t *testing.T) {
	corpus := groundingCorpus(t)
	base, token, _, stop := bootIngestable(t, false)
	defer stop()

	// Baseline: the cold served store carries none of the corpus.
	if c := anyCanary(libraryTexts(t, base, token)); c != "" {
		t.Fatalf("G-REOPEN-c: baseline /v1/library already contains corpus plaintext %q — not a clean cold store", c)
	}

	if code := ingest(t, base, token, corpus); code != 200 {
		t.Skipf("G-REOPEN-c: ingest returned %d (needs Ollama + nomic embedder); cannot exercise the reopen", code)
	}

	// The served store must now reflect the ingested corpus WITHOUT a restart.
	texts := libraryTexts(t, base, token)
	if c := anyCanary(texts); c == "" {
		t.Fatalf("G-REOPEN-c FAILED: after a 200 ingest, GET /v1/library (same process, no restart) carries "+
			"NONE of the ingested corpus canaries %v (served %d rows). The ingest wrote the STAGING corpus but "+
			"the served store (s.store) was not reopened — the corpus goes live only at next boot (docs/04 "+
			"timestamp-lie; 24PROV-P1 'STILL UNBUILT').", corpusCanaries, len(texts))
	}
	t.Logf("G-REOPEN-c PASS: a successful ingest reopens the SERVED store in the running process (/v1/library reflects the corpus, no restart).")
}

// isMissionDataFile reports whether p is a sqlite store/corpus file (the ONLY files that legitimately hold
// mission corpus content). The scd binary and scd.log are deliberately excluded: they contain generic
// English (e.g. "shutdown") and are not mission data — scanning them would be a false positive, not a seal
// breach. G-L23h scopes its scan to the store file for the same reason.
func isMissionDataFile(p string) bool {
	base := filepath.Base(p)
	// store.db / corpus.db and their sqlite sidecars (-wal, -shm, -journal).
	for _, stem := range []string{"store.db", "corpus.db"} {
		if base == stem || strings.HasPrefix(base, stem+"-") {
			return true
		}
	}
	return false
}

// scanForCanaryPlaintext walks a directory and returns the first (file, canary) pair whose bytes contain a
// corpus canary IN THE CLEAR, scanning only mission DATA files (sqlite store/corpus). Mission corpus
// readable at rest is a seal breach. Also returns the size of the at-rest sealed store (store.db) for the
// anti-vacuous check.
func scanForCanaryPlaintext(t *testing.T, root string) (string, string, int) {
	t.Helper()
	var hitFile, hitCanary string
	var sealedBytes int
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !isMissionDataFile(p) {
			return nil
		}
		raw, rerr := os.ReadFile(p)
		if rerr != nil {
			return nil
		}
		if filepath.Base(p) == "store.db" {
			sealedBytes = len(raw)
		}
		for _, c := range corpusCanaries {
			if bytes.Contains(raw, []byte(c)) {
				hitFile, hitCanary = p, c
				return filepath.SkipAll
			}
		}
		return nil
	})
	return hitFile, hitCanary, sealedBytes
}

// G-REOPEN-d — a SEALED mission reopens SEALED. After an online ingest+reopen and shutdown, the mission's
// corpus must not exist in PLAINTEXT anywhere at rest (run-dir or staging-dir): the seal survives the swap,
// or the swap refused and left nothing plaintext. A reopen that serves from the plaintext staging corpus,
// or that opens the new corpus unsealed, drops the seal — a canary appears in the clear.
func TestGReopenD_SealedMissionReopensSealed(t *testing.T) {
	corpus := groundingCorpus(t)
	base, token, runDir, stop := bootIngestable(t, true)

	code := ingest(t, base, token, corpus)
	if code != 200 && (code < 400 || code >= 500) {
		// Only 200 (reopen taken) or a legible 4xx (fail-closed refusal) are in-contract. A 5xx or infra
		// failure is not a proof either way — skip rather than false-green/red.
		stop()
		t.Skipf("G-REOPEN-d: sealed ingest returned %d (want 200 reopen or 4xx refuse); likely missing embedder", code)
	}

	// Shutdown seals the working store to ciphertext at rest (defer sealed.Close() in main.go). Give the
	// kill a moment to flush the seal before scanning.
	stop()
	time.Sleep(100 * time.Millisecond)

	// Scan the ENTIRE run tree (run-dir sits under a temp dir alongside staging) for corpus plaintext.
	scanRoot := filepath.Dir(runDir) // the per-test temp dir holding run/ + staging/
	hitFile, hitCanary, sealedBytes := scanForCanaryPlaintext(t, scanRoot)
	if hitCanary != "" {
		t.Fatalf("G-REOPEN-d FAILED: after a sealed-mission ingest+reopen, corpus PLAINTEXT %q is readable at "+
			"rest in %s — the reopen dropped the seal (served an unsealed staging corpus, or opened the new "+
			"corpus plaintext). A sealed mission must reopen SEALED or refuse the swap (docs/00 §3, G-L23h).",
			hitCanary, hitFile)
	}
	// Anti-vacuous: if ingest took the reopen path (200), the sealed store at rest must be a non-trivial
	// ciphertext blob — not an empty/absent file that trivially "contains no plaintext".
	if code == 200 && sealedBytes < 1024 {
		t.Fatalf("G-REOPEN-d FAILED (anti-vacuous): ingest returned 200 but the at-rest sealed store is only "+
			"%d bytes — the reopened corpus was not sealed into the served store at all.", sealedBytes)
	}
	t.Logf("G-REOPEN-d PASS: a sealed mission's online ingest+reopen left NO corpus plaintext at rest (seal survived the swap, or the swap refused fail-closed).")
}
