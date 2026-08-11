//go:build gate

// Gate G-RFT-c — THE EFFECT: A CLIENT HANGING UP MUST NOT REFUSE THE OPERATOR'S SURFACES, AND A RECORD
// THAT GENUINELY DOES NOT ATTEST MUST.
//
// OPEN-FINDINGS `24REC-P10` (HIGH · REVIEWER). `CONTRACT.md` §4 (`G-RFT-c`), §5.
//
// WHY THIS ARM EXISTS WHEN `G-RFT-a` ALREADY REDS. `G-RFT-a` grades THE ORACLE'S ERROR. A fix that made
// `VerifyRecord`'s error discriminable and left `attestRecord` publishing on `err != nil` satisfies it
// completely and ships the defect unchanged. The verdict→publication hop is where no gate reaches
// (`24REC-P5`'s own law, `attestRecord` in 0 gate files at HEAD) — so this arm reaches it the only way a
// `package main` consumer can be reached: THE SHIPPED BINARY, OVER THE WIRE.
//
// AND WHY `G-RFT-a` EXISTS WHEN THIS ARM REDS. Swapping `r.Context()` for `context.Background()` at
// `provision_ingest.go:201` turns THIS arm green and leaves the whole class in place — the closed store and
// the expired deadline still publish, at both detectors. Neither arm is the other's decoration
// (`CONTRACT.md` §5).
//
// THE FIELD BUILD, NO `gate` TAG: a gate-tagged build can wire something the field build does not
// (`G-REC-b`'s reason). The two surfaces this arm reads are served identically in both.
//
// ⭐ THE ONLY FAKE IS THE RESIDENT EMBEDDER. `SC_OLLAMA_ENDPOINT` at a loopback host — the route
// `gates/remote-host` `G-RH-f` already proved WITHOUT `livegate`, so this arm needs no hardware day. Every
// part of the appliance is the real one: the real token gate, the real handler, the real SEPARATE ingestion
// program (`scripts/ingest.sh`, G2.2b), the real promote, the real reopen, the real `attestRecord`. The
// daemon's environment is stripped of every channel that can move that socket, for `G-RH-h`'s reason — a
// gate must hold constant every channel it does not vary.
//
// ARM c1 IS NOT DECORATION. *"The surfaces stay up"* is satisfied completely by an appliance that never
// publishes anything, which is `24REC-P8` — HIGH, and fixed at `112712a1` at the sibling detector. c1 is the
// half that makes c2 mean something, at the SAME detector c2 measures: a record this gate genuinely broke,
// present at boot, must refuse the surfaces that would serve it as fact.
//
// ARM c2 IS NON-VACUOUS ONLY IF THE INGEST REACHED THE SEAM, and it proves that rather than assuming it:
// the fake embedder was reached, the staged corpus exists, and `/v1/library` — which is NOT behind
// `recordBacked` and so answers either way — serves the ingested corpus. That means the swap at
// `provision_ingest.go:196` committed, which means `attestRecord` ran at `:201`. Anything less is
// INCONCLUSIVE, never a pass.
//
// RED AT AUTHORING TIME on c2, measured by the prover at `9742797f` end to end: client hung up ⇒
// `200 {"ingested":true}`, store swapped, new served record INTACT, `recordFault` published,
// `/v1/transparency` 503 — and the operator's log emits `RECORD DOES NOT ATTEST …` immediately before
// `provision/ingest OK`.
package recordfaulttruth

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

const (
	// The document the corpus is made of. The canary is what proves the SERVED store is the ingested one.
	rftCanary = "ZULU-RFT-C2"
	rftDoc    = "provenance: 3rd Bn intelligence summary\n" +
		rftCanary + ": the cache at grid 38SMB4471 holds 12 crates of 7.62mm and two SPG-9 tubes,\n" +
		"guarded by four men on rotation from the 3rd Bn.\n"

	rftBootBudget    = 30 * time.Second
	rftIngestBudget  = 240 * time.Second
	rftSettleBudget  = 15 * time.Second
	rftHangupTimeout = 60 * time.Second
)

// =====================================================================================================
// c1 — THE POSITIVE HALF. A record that genuinely does not attest REFUSES the record-serving surfaces.
// =====================================================================================================

func TestGRFTc1_ARecordThatGenuinelyDoesNotAttestRefusesTheSurfaces(t *testing.T) {
	root := repoRoot(t)
	bin := rftBuildFieldSCD(t, root)

	base := t.TempDir()
	runDir := filepath.Join(base, "run")
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		t.Fatalf("G-RFT-c1 INCONCLUSIVE: %v", err)
	}

	// The record the daemon will pick up: three genuine rows through the product's own writer, then the
	// newest one deleted behind the append-only triggers. CONTRACT.md §3's ground truth — THIS gate broke
	// it, and it verified healthy immediately before.
	storePath := filepath.Join(runDir, "store.db")
	s := rftSeed(t, storePath, rftRecord{name: "c1", rows: 3})
	if cerr := s.Close(); cerr != nil {
		t.Fatalf("G-RFT-c1 INCONCLUSIVE: closing the seeded store: %v", cerr)
	}
	rftDamage(t, storePath, []string{`DELETE FROM record WHERE seq = (SELECT MAX(seq) FROM record)`})

	addr, token, readLog, stop := rftBoot(t, root, bin, runDir, "", nil)
	defer stop()

	for _, path := range []string{"/v1/transparency", "/v1/worthalook"} {
		code, body := rftGet(t, addr, path, token)
		if code == http.StatusOK {
			t.Errorf("G-RFT-c1 FAILED: %s answered 200 over a record this gate GENUINELY BROKE — three rows\n"+
				"written by the product's own writer, the newest deleted behind the append-only triggers, the\n"+
				"record verified healthy immediately before. The appliance is serving what it has done as fact\n"+
				"while the trail no longer attests (24REC-P5/P8, docs/01: the record is the memory and the\n"+
				"audit trail at once).\n\n"+
				"THIS IS ALSO WHAT MAKES c2 MEAN ANYTHING. 'the surfaces stay up after a client hangs up' is\n"+
				"satisfied completely by an appliance that never publishes a fault at all; this arm is the\n"+
				"half that refuses that green.\nbody: %s", path, rftTrim(body))
			continue
		}
		if code != http.StatusServiceUnavailable {
			t.Errorf("G-RFT-c1 INCONCLUSIVE: %s answered %d over a broken record — neither the 200 that would\n"+
				"be the defect nor the refusal that would be the property. Read the daemon log below before\n"+
				"treating this as either.\nbody: %s\n--- daemon log ---\n%s", path, code, rftTrim(body), readLog())
		}
	}
}

// =====================================================================================================
// c2 — THE DEFECT. A client hangs up on the ingest; the ingest completes; the box must stay up.
// =====================================================================================================

func TestGRFTc2_AClientHangupMustNotRefuseTheOperatorsSurfaces(t *testing.T) {
	root := repoRoot(t)
	bin := rftBuildFieldSCD(t, root)

	embed := newRFTEmbedHost(t)

	base := t.TempDir()
	runDir := filepath.Join(base, "run")
	staging := filepath.Join(base, "stage")
	corpusDir := filepath.Join(base, "corpus")
	for _, d := range []string{runDir, staging, corpusDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatalf("G-RFT-c2 INCONCLUSIVE: %v", err)
		}
	}
	if err := os.WriteFile(filepath.Join(corpusDir, "mission.txt"), []byte(rftDoc), 0o600); err != nil {
		t.Fatalf("G-RFT-c2 INCONCLUSIVE: %v", err)
	}

	addr, token, readLog, stop := rftBoot(t, root, bin, runDir, staging,
		[]string{"SC_OLLAMA_ENDPOINT=" + embed.URL + "/v1"})
	defer stop()

	// --- CONTROL. A cold, honest box serves both record surfaces. -----------------------------------
	for _, path := range []string{"/v1/transparency", "/v1/worthalook"} {
		if code, body := rftGet(t, addr, path, token); code != http.StatusOK {
			t.Fatalf("G-RFT-c2 INCONCLUSIVE: %s answered %d on a COLD, UNTAMPERED box before anything was\n"+
				"driven. The delta this arm reads is measured from here; a baseline that is already refusing\n"+
				"means nothing.\nbody: %s\n--- daemon log ---\n%s", path, code, rftTrim(body), readLog())
		}
	}
	if n := rftLibraryRows(t, addr, token); n != 0 {
		t.Fatalf("G-RFT-c2 INCONCLUSIVE: /v1/library already serves %d row(s) on a cold box, so 'the library\n"+
			"became non-empty' cannot prove the store swapped. Re-author the completion proof.", n)
	}

	// --- THE HANGUP. -------------------------------------------------------------------------------
	//
	// A raw connection, because this must be a genuine client disappearance and not a cancelled Go
	// request: net/http cancels `r.Context()` when the peer goes away, and `r.Context()` at
	// provision_ingest.go:201 is the ONLY consultation of the client's context in the whole handler
	// (`:83` is exec.Command, not CommandContext; reopenStore(path) takes none). The ingest therefore
	// completes in full and the hangup is consulted only at the final step.
	//
	// The close is triggered by the FAKE EMBEDDER BEING REACHED, not by a sleep: that is the moment the
	// separate ingestion program is genuinely in flight, which is unambiguously inside the window and
	// unambiguously before the reopen.
	rftPostAndHangUp(t, addr, token, corpusDir, embed)

	// --- THE INGEST MUST HAVE REACHED THE SEAM, OR THIS ARM MEASURED NOTHING. -------------------------
	stagePath := filepath.Join(staging, "corpus.db")
	deadline := time.Now().Add(rftIngestBudget)
	var staged bool
	for time.Now().Before(deadline) {
		if _, err := os.Stat(stagePath); err == nil {
			staged = true
			break
		}
		time.Sleep(250 * time.Millisecond)
	}
	if !staged {
		t.Fatalf("G-RFT-c2 INCONCLUSIVE: no staged corpus at %s after %s, so the ingest never completed and\n"+
			"the store never swapped — attestRecord was never reached and nothing was measured. The fake\n"+
			"embedder was reached %d time(s).\n--- daemon log ---\n%s",
			stagePath, rftIngestBudget, embed.hits(), readLog())
	}

	var rows int
	settle := time.Now().Add(rftSettleBudget)
	for time.Now().Before(settle) {
		if rows = rftLibraryRows(t, addr, token); rows > 0 {
			break
		}
		time.Sleep(250 * time.Millisecond)
	}
	if rows == 0 {
		t.Fatalf("G-RFT-c2 INCONCLUSIVE: the corpus was staged but /v1/library still serves 0 rows, so the\n"+
			"SERVED store did not swap (provision_ingest.go:196) and attestRecord did not run at :201.\n"+
			"/v1/library is not behind recordBacked, so this is not the defect masking itself — it is a\n"+
			"reopen that did not happen. Re-author the fixture rather than reading this as a pass.\n"+
			"--- daemon log ---\n%s", readLog())
	}
	t.Logf("G-RFT-c2: the ingest reached the seam — fake embedder hit %d time(s), staged corpus present, "+
		"/v1/library serves %d row(s) (canary present: %v)", embed.hits(), rows, rftLibraryHasCanary(t, addr, token))

	// --- THE ASSERTION. The five recordBacked surfaces, over a record nobody touched. ----------------
	for _, path := range []string{"/v1/transparency", "/v1/worthalook"} {
		code, body := rftGet(t, addr, path, token)
		if code == http.StatusServiceUnavailable {
			t.Errorf("G-RFT-c2 FAILED (24REC-P10): %s answers 503 because A CLIENT CLOSED ITS CONNECTION.\n\n"+
				"Nothing was tampered with. Nothing was forged. The record the appliance is now serving is the\n"+
				"one it just carried across an ingest it completed successfully — and it has published a TAMPER\n"+
				"over it, because attestRecord was handed the hung-up client's context at\n"+
				"provision_ingest.go:201 and publishes on `err != nil`. The verifier never read the chain; the\n"+
				"sentence the operator gets says it did.\n\n"+
				"THE BLAST RADIUS IS recordBacked's FIVE SURFACES — both audit surfaces and all three verbs —\n"+
				"and the state persists UNTIL REBOOT, on a box cmd/scd's own comments call 'not expected to\n"+
				"restart'. The remedy the refusal names, 'Restore the record or re-provision the mission', is a\n"+
				"DESTRUCTIVE act against an undamaged mission. RULING-H1-SCOPE-2026-08-10 clause (b): an\n"+
				"availability failure with no adversary, no key and no live box.\n\n"+
				"⚠️ THE CHEAPEST GREEN IS REFUSED BY G-RFT-a: passing context.Background() at :201 turns THIS\n"+
				"arm green and leaves the closed store and the expired deadline publishing at both detectors.\n"+
				"The property is the DISCRIMINATION (CONTRACT.md §1/§5).\nbody: %s", path, rftTrim(body))
			continue
		}
		if code != http.StatusOK {
			t.Errorf("G-RFT-c2 INCONCLUSIVE: %s answered %d after the ingest — neither the 200 that is the\n"+
				"property nor the 503 that is the defect.\nbody: %s\n--- daemon log ---\n%s",
				path, code, rftTrim(body), readLog())
		}
	}
	// The verbs are behind recordBacked too, and a fault costs the operator those as well. In the field
	// build they answer 501 (no engine wired, docs/08 §2) — an honest absence. 503 here is the fault.
	if code, body := rftPostVerb(t, addr, "/v1/ask", token); code == http.StatusServiceUnavailable {
		t.Errorf("G-RFT-c2 FAILED (24REC-P10): /v1/ask answers 503 after a client hung up on a DIFFERENT\n"+
			"request. One closed connection has cost the operator the verbs as well as the audit surfaces —\n"+
			"on a box with no terminal, that is the whole appliance.\nbody: %s", rftTrim(body))
	}

	// The operator's log is the ONLY channel on a box with no terminal, and a false tamper verdict there is
	// a lie the operator acts on. Secondary to the wire above, and reported separately for that reason.
	if lg := readLog(); rftNamesATamperVerdict(lg) {
		t.Errorf("G-RFT-c2 FAILED (24REC-P10, the operator's channel): the daemon log names a RECORD TAMPER\n"+
			"after a client hung up on an ingest that succeeded over an untampered record. The sentence is\n"+
			"false in its particulars — the verifier never walked the chain, it failed to start reading it —\n"+
			"and it tells the operator to restore or re-provision a mission that is intact (docs/00 §3: the\n"+
			"system reports its own truth).\n--- daemon log ---\n%s", lg)
	}
}

// =====================================================================================================
// Driving the product. Nothing below fakes any part of the appliance.
// =====================================================================================================

// rftBuildFieldSCD builds the SHIPPED daemon — no `gate` tag (CONTRACT.md §4, G-REC-b's reason).
func rftBuildFieldSCD(t *testing.T, root string) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "scd")
	cmd := exec.Command("go", "build", "-o", bin, "./cmd/scd")
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("G-RFT-c INCONCLUSIVE: could not build the shipped daemon: %v\n%s", err, out)
	}
	return bin
}

// rftBoot starts the daemon and waits for it to publish an address and a token. `extraEnv` is appended to
// an environment STRIPPED of every channel that can move the embed socket (G-RH-h): a claim about a knob is
// only a claim about that knob if the others are held constant.
func rftBoot(t *testing.T, root, bin, runDir, stagingDir string, extraEnv []string) (addr, token string, readLog func() string, stop func()) {
	t.Helper()

	args := []string{"--run-dir", runDir}
	if stagingDir != "" {
		args = append(args, "--provision-staging-dir", stagingDir)
	}
	cmd := exec.Command(bin, args...)
	cmd.Dir = root // scripts/ingest.sh is resolved relative to the daemon's working directory

	var env []string
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "OLLAMA_HOST=") || strings.HasPrefix(kv, "SC_OLLAMA_ENDPOINT=") {
			continue
		}
		if rftIsProxyVar(kv) {
			continue
		}
		env = append(env, kv)
	}
	cmd.Env = append(env, extraEnv...)

	logPath := filepath.Join(runDir, "..", "scd.log")
	logf, err := os.Create(logPath)
	if err != nil {
		t.Fatalf("G-RFT-c INCONCLUSIVE: %v", err)
	}
	cmd.Stdout, cmd.Stderr = logf, logf
	readLog = func() string {
		b, _ := os.ReadFile(logPath)
		return string(b)
	}
	if serr := cmd.Start(); serr != nil {
		t.Fatalf("G-RFT-c INCONCLUSIVE: could not start the daemon: %v", serr)
	}
	stopped := false
	stop = func() {
		if stopped || cmd.Process == nil {
			return
		}
		stopped = true
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
		_ = logf.Close()
	}

	deadline := time.Now().Add(rftBootBudget)
	for time.Now().Before(deadline) {
		a, e1 := os.ReadFile(filepath.Join(runDir, "address"))
		tk, e2 := os.ReadFile(filepath.Join(runDir, "token"))
		if e1 == nil && e2 == nil && len(a) > 0 && len(tk) > 0 {
			addr, token = strings.TrimSpace(string(a)), strings.TrimSpace(string(tk))
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if addr == "" || token == "" {
		lg := readLog()
		stop()
		t.Fatalf("G-RFT-c INCONCLUSIVE: the daemon never published an address and a token.\n%s", lg)
	}
	return strings.TrimRight(addr, "/"), token, readLog, stop
}

func rftIsProxyVar(kv string) bool {
	name := strings.ToLower(kv)
	for _, p := range []string{"http_proxy=", "https_proxy=", "all_proxy=", "no_proxy="} {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}

func rftGet(t *testing.T, addr, path, token string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, addr+path, nil)
	if err != nil {
		t.Fatalf("G-RFT-c INCONCLUSIVE: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		t.Fatalf("G-RFT-c INCONCLUSIVE: GET %s did not answer: %v", path, err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

func rftPostVerb(t *testing.T, addr, path, token string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, addr+path, strings.NewReader(`{"question":"what is in the cache"}`))
	if err != nil {
		t.Fatalf("G-RFT-c INCONCLUSIVE: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		t.Fatalf("G-RFT-c INCONCLUSIVE: POST %s did not answer: %v", path, err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

// rftPostAndHangUp writes a real, token-gated ingest request onto a raw connection and then CLOSES IT
// while the ingest is genuinely in flight — the trigger being the fake embedder's first request, not a
// sleep. It never reads the response, because there is no client left to read one.
func rftPostAndHangUp(t *testing.T, addr, token, corpusDir string, embed *rftEmbedHost) {
	t.Helper()
	host := strings.TrimPrefix(addr, "http://")
	conn, err := net.DialTimeout("tcp", host, 10*time.Second)
	if err != nil {
		t.Fatalf("G-RFT-c2 INCONCLUSIVE: could not dial the appliance at %s: %v", host, err)
	}
	body, _ := json.Marshal(map[string]string{"corpus_dir": corpusDir})
	req := fmt.Sprintf("POST /v1/provision/ingest HTTP/1.1\r\nHost: %s\r\nAuthorization: Bearer %s\r\n"+
		"Content-Type: application/json\r\nContent-Length: %d\r\n\r\n%s", host, token, len(body), body)
	if _, werr := conn.Write([]byte(req)); werr != nil {
		_ = conn.Close()
		t.Fatalf("G-RFT-c2 INCONCLUSIVE: could not write the ingest request: %v", werr)
	}

	deadline := time.Now().Add(rftHangupTimeout)
	for time.Now().Before(deadline) {
		if embed.hits() > 0 {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if embed.hits() == 0 {
		_ = conn.Close()
		t.Fatalf("G-RFT-c2 INCONCLUSIVE: the fake embedder was never reached within %s, so the ingest was\n"+
			"not in flight and closing the connection here would prove nothing about a hangup DURING an\n"+
			"ingest. Either the route refused the request or the separate ingestion program never ran.",
			rftHangupTimeout)
	}
	if cerr := conn.Close(); cerr != nil {
		t.Fatalf("G-RFT-c2 INCONCLUSIVE: closing the client connection: %v", cerr)
	}
	// The peer is gone, but net/http notices it on a BACKGROUND READ, not instantly. Give that read time
	// to land while the ingest is still held at the embedder, then let the ingest finish. Without this the
	// arm races the rest of the pipeline and can pass over a live defect — measured at r85.
	time.Sleep(750 * time.Millisecond)
	embed.releaseOnce()
	t.Logf("G-RFT-c2: client hung up with the ingest HELD at the embedder (%d request(s) in), then released",
		embed.hits())
}

func rftLibraryRows(t *testing.T, addr, token string) int {
	t.Helper()
	code, body := rftGet(t, addr, "/v1/library", token)
	if code != http.StatusOK {
		return 0
	}
	var rows []struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal([]byte(body), &rows); err != nil {
		return 0
	}
	return len(rows)
}

func rftLibraryHasCanary(t *testing.T, addr, token string) bool {
	t.Helper()
	_, body := rftGet(t, addr, "/v1/library", token)
	return strings.Contains(body, rftCanary)
}

// rftNamesATamperVerdict is deliberately narrow: the appliance's OWN published sentence
// (publishRecordFault's log line) and the verifier's own prefix. A wider phrase set reads ordinary
// diagnosis as a verdict; the wire above is the primary observable and this is the operator's channel.
func rftNamesATamperVerdict(log string) bool {
	l := strings.ToLower(log)
	for _, p := range []string{"record does not attest", "record verify:"} {
		if strings.Contains(l, p) {
			return true
		}
	}
	return false
}

func rftTrim(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 600 {
		return s[:600] + " …"
	}
	return s
}

// =====================================================================================================
// The fake embed host. It stands in for the resident embedder and for NOTHING else.
// =====================================================================================================

// rftEmbedHost answers the resident embedder's route with a well-formed embedding, counts what arrived,
// and HOLDS the first request until it is released.
//
// ⭐ THE HOLD IS WHAT MAKES THIS ARM DETERMINISTIC, AND IT COST A MEASUREMENT TO LEARN. Without it the arm
// closed the client connection as soon as the embedder was reached and then raced the rest of the ingest:
// the corpus is one document, the embedder is answered in microseconds, and the promote → reopen →
// attestRecord sequence finished BEFORE the server's background read noticed the peer was gone. The arm
// PASSED over a live defect. A slow dependency is not a fake appliance — every part of the product below
// is still the real one — and it converts "hang up somewhere inside the window" into "hang up at a point
// the test chose".
type rftEmbedHost struct {
	*httptest.Server
	mu      sync.Mutex
	n       int
	release chan struct{}
}

func newRFTEmbedHost(t *testing.T) *rftEmbedHost {
	t.Helper()
	h := &rftEmbedHost{release: make(chan struct{})}
	h.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		h.mu.Lock()
		h.n++
		h.mu.Unlock()
		<-h.release // held until the client has hung up; a no-op for every request after the first
		w.Header().Set("Content-Type", "application/json")
		// A well-formed, successful embedding. The dimension is the stand-in's business — ingestion
		// records `dim` from the vector it is given (ingestion/ingest.py:168) and pins no value.
		_, _ = io.WriteString(w, `{"embedding":[0.1,0.2,0.3]}`)
	}))
	t.Cleanup(func() {
		h.releaseOnce()
		h.Close()
	})
	return h
}

func (h *rftEmbedHost) hits() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.n
}

func (h *rftEmbedHost) releaseOnce() {
	h.mu.Lock()
	defer h.mu.Unlock()
	select {
	case <-h.release:
	default:
		close(h.release)
	}
}
