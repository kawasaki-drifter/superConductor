//go:build gate

// Gates G-MSI-endpoint and G-MSI-plist — `24SERVE-P2` (CONTRACT.md): the appliance answers from its OWN
// Ollama instance, never the host's shared one. EXPECTED AT HEAD: BOTH RED — no
// `packaging/launchagents/com.superconductor.ollama.plist` exists, and `cmd/scd/endpoint.go`'s
// `defaultOllamaEndpoint` still resolves to the host-shared `127.0.0.1:11434`.
//
// G-MSI-endpoint reuses `gates/remote-host`'s own proven method (`G-RH-f`/`G-RH-h`: build the shipped,
// non-`gate`-tag daemon; boot it for real; drive the real, token-gated `POST /v1/provision/ingest` route;
// the only fake is the far end) rather than inventing a second way to ask the same question. See
// CONTRACT.md §3 for why this gate never binds port 11434 itself: that port is a real, currently-running
// service on the box these gates run on (`/Applications/Ollama.app`), and the absence of a hit at the one
// address this gate DOES control is already the whole finding.
package modelserverisolation

import (
	"bytes"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// appliancePort is the ONE frozen number this unit pins (CONTRACT.md §1). G-MSI-endpoint and G-MSI-plist
// both read it from here so the two gates cannot drift to two different numbers independently.
const appliancePort = "41434"

func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("G-MSI INCONCLUSIVE: os.Getwd: %v", err)
	}
	return filepath.Clean(filepath.Join(wd, "..", ".."))
}

// =============================================================================
// G-MSI-endpoint.
// =============================================================================

// msiSeamDoc is a real text document on disk, exactly as gates/remote-host's own ingest fixtures are —
// this gate drives the real pipeline, not a hand-built envelope.
const msiSeamDoc = "provenance: model-server-isolation fixture\n" +
	"MSI-SEAM-CANARY: this sentence exists only so the ingest route has bytes to carry.\n"

// msiHost answers on a real socket and records how many times it was hit. It stands in for the embedder
// Ollama would otherwise run — the only fake in this gate (CONTRACT.md's header note).
type msiHost struct {
	ln   net.Listener
	mu   sync.Mutex
	hits int
}

// newMSIHostAt binds a REAL listener at the given host:port, or fails loudly (never silently) if it
// cannot — this gate controls exactly one address (CONTRACT.md §3) and must know if it did not get it.
func newMSIHostAt(t *testing.T, addr string) *msiHost {
	t.Helper()
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		t.Fatalf("G-MSI-endpoint INCONCLUSIVE: could not bind %s on this box: %v. This gate's method "+
			"(CONTRACT.md §3) requires owning this one address; if something else already holds it, this "+
			"run has measured nothing.", addr, err)
	}
	h := &msiHost{ln: ln}
	go h.serve()
	t.Cleanup(func() { _ = ln.Close() })
	return h
}

func newMSIHostEphemeral(t *testing.T) *msiHost {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("G-MSI-endpoint INCONCLUSIVE: could not listen on loopback: %v", err)
	}
	h := &msiHost{ln: ln}
	go h.serve()
	t.Cleanup(func() { _ = ln.Close() })
	return h
}

func (h *msiHost) url() string { return "http://" + h.ln.Addr().String() }

func (h *msiHost) serve() {
	for {
		c, err := h.ln.Accept()
		if err != nil {
			return
		}
		go h.handle(c)
	}
}

func (h *msiHost) handle(c net.Conn) {
	defer c.Close()
	buf := make([]byte, 65536)
	_, _ = c.Read(buf) // drain the request; this gate counts arrivals, not content
	h.mu.Lock()
	h.hits++
	h.mu.Unlock()
	// A minimal, well-formed Ollama-embeddings-shaped reply so a client that actually parses JSON (the
	// real ingestion/embed.py) does not choke and mis-report a parse error as "the host was never reached".
	body := `{"embedding":[0.0,0.0,0.0]}`
	_, _ = c.Write([]byte("HTTP/1.1 200 OK\r\nContent-Type: application/json\r\nContent-Length: " +
		strconv.Itoa(len(body)) + "\r\nConnection: close\r\n\r\n" + body))
}

func (h *msiHost) count() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.hits
}

// msiPin is how the field configures this appliance's engine (identical knob to gates/remote-host's
// rhPin) — used ONLY by the control arm here, which must never be mistaken for the finding.
func msiPin(u string) string { return "SC_OLLAMA_ENDPOINT=" + u + "/v1" }

func msiBuildSCD(t *testing.T, root string) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "scd")
	cmd := exec.Command("go", "build", "-o", bin, "./cmd/scd")
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("G-MSI-endpoint INCONCLUSIVE: could not build the shipped (non-gate) daemon: %v\n%s", err, out)
	}
	return bin
}

type msiRun struct {
	status int
	body   string
	scdLog string
}

// msiRunIngest boots the REAL shipped daemon with env (after stripping every existing OLLAMA_HOST /
// SC_OLLAMA_ENDPOINT from the ambient environment — the harness must hold constant the one channel it
// does not vary, exactly as gates/remote-host's runIngest already established) and drives the real,
// token-gated POST /v1/provision/ingest route with a real corpus document.
func msiRunIngest(t *testing.T, root, bin string, env []string) msiRun {
	t.Helper()
	base := t.TempDir()
	corpusDir := filepath.Join(base, "corpus")
	runDir := filepath.Join(base, "run")
	staging := filepath.Join(base, "stage")
	for _, d := range []string{corpusDir, runDir, staging} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatalf("G-MSI-endpoint INCONCLUSIVE: %v", err)
		}
	}
	if err := os.WriteFile(filepath.Join(corpusDir, "mission.txt"), []byte(msiSeamDoc), 0o600); err != nil {
		t.Fatalf("G-MSI-endpoint INCONCLUSIVE: %v", err)
	}

	var e []string
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "OLLAMA_HOST=") || strings.HasPrefix(kv, "SC_OLLAMA_ENDPOINT=") {
			continue
		}
		e = append(e, kv)
	}
	e = append(e, env...)

	cmd := exec.Command(bin, "--run-dir", runDir, "--provision-staging-dir", staging)
	cmd.Dir = root
	cmd.Env = e
	var logBuf bytes.Buffer
	cmd.Stdout, cmd.Stderr = &logBuf, &logBuf
	if err := cmd.Start(); err != nil {
		t.Fatalf("G-MSI-endpoint INCONCLUSIVE: could not start the daemon: %v", err)
	}
	defer func() {
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
			_, _ = cmd.Process.Wait()
		}
	}()

	var addr, token string
	for i := 0; i < 200; i++ {
		a, aerr := os.ReadFile(filepath.Join(runDir, "address"))
		tk, terr := os.ReadFile(filepath.Join(runDir, "token"))
		if aerr == nil && terr == nil && len(a) > 0 && len(tk) > 0 {
			addr, token = strings.TrimSpace(string(a)), strings.TrimSpace(string(tk))
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if addr == "" || token == "" {
		t.Fatalf("G-MSI-endpoint INCONCLUSIVE: the daemon never published an address and a token.\n%s", logBuf.String())
	}

	reqBody, _ := json.Marshal(map[string]string{"corpus_dir": corpusDir})
	req, err := http.NewRequest(http.MethodPost, addr+"/v1/provision/ingest", bytes.NewReader(reqBody))
	if err != nil {
		t.Fatalf("G-MSI-endpoint INCONCLUSIVE: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 60 * time.Second}).Do(req)
	if err != nil {
		t.Fatalf("G-MSI-endpoint INCONCLUSIVE: the authenticated route did not answer: %v\n%s", err, logBuf.String())
	}
	rb, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	return msiRun{status: resp.StatusCode, body: string(rb), scdLog: logBuf.String()}
}

func TestGMSIEndpoint_DefaultResolutionIsTheApplianceOwnedPort(t *testing.T) {
	root := repoRoot(t)
	if _, err := exec.LookPath("python3"); err != nil {
		t.Fatalf("G-MSI-endpoint INCONCLUSIVE: no python3 on PATH (%v). The route under test spawns a real\n"+
			"Python interpreter; a run that cannot start one has measured nothing. FAIL-CLOSED.", err)
	}
	bin := msiBuildSCD(t, root)

	// --- CLAUSE 0/a: THE CONTROL — the harness must actually drive the pipeline. ---------------------
	ctrlHost := newMSIHostEphemeral(t)
	ctrl := msiRunIngest(t, root, bin, []string{msiPin(ctrlHost.url())})
	if ctrl.status/100 != 2 || ctrlHost.count() == 0 {
		t.Fatalf("G-MSI-endpoint INCONCLUSIVE: THE CONTROL ARM DID NOT RUN THE PIPELINE. With an explicit\n"+
			"SC_OLLAMA_ENDPOINT pin and nothing else varied, the route answered %d and the pinned host was\n"+
			"reached %d time(s). Every assertion below depends on this harness actually exercising the real\n"+
			"ingest pipeline; if the control does not run it, the finding arm proves nothing.\n\nbody: %s\n\nlog:\n%s",
			ctrl.status, ctrlHost.count(), truncateMSI(ctrl.body, 400), truncateMSI(ctrl.scdLog, 1200))
	}
	t.Logf("G-MSI-endpoint clause 0/a — control: pinned host reached %d time(s), HTTP %d.", ctrlHost.count(), ctrl.status)

	// --- THE FINDING: no override of any kind. -------------------------------------------------------
	//
	// This is the ordinary field boot: neither SC_OLLAMA_ENDPOINT nor OLLAMA_HOST is set, so the shipped
	// binary's OWN default resolution runs, unassisted. The ONLY listener this gate binds for this arm is
	// at the FROZEN NEW address (CONTRACT.md §1) — never 11434 (CONTRACT.md §3: that port is a real,
	// currently-running service on this exact box and binding it here would measure nothing, or worse,
	// collide).
	ownHost := newMSIHostAt(t, "127.0.0.1:"+appliancePort)
	finding := msiRunIngest(t, root, bin, nil)
	if ownHost.count() == 0 {
		t.Fatalf("G-MSI-endpoint RED: with NO override set — the ordinary field boot — the shipped daemon's\n"+
			"default engine-endpoint resolution did NOT reach 127.0.0.1:%s (this gate's own listener, hit\n"+
			"0 times). CONTRACT.md requires the default to resolve here, never to the host-shared\n"+
			"127.0.0.1:11434. HTTP status from the route: %d.\n\nbody: %s\n\nlog:\n%s",
			appliancePort, finding.status, truncateMSI(finding.body, 400), truncateMSI(finding.scdLog, 1200))
	}
	t.Logf("G-MSI-endpoint — finding arm: with no override, the appliance-owned listener (127.0.0.1:%s) was"+
		" reached %d time(s).", appliancePort, ownHost.count())
}

func truncateMSI(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "...(truncated)"
}

// =============================================================================
// G-MSI-plist.
// =============================================================================

var (
	msiXMLComment  = regexp.MustCompile(`(?s)<!--.*?-->`)
	msiKeyString   = regexp.MustCompile(`(?s)<key>([^<]+)</key>\s*<string>([^<]*)</string>`)
	msiKeyBool     = regexp.MustCompile(`(?s)<key>([^<]+)</key>\s*<(true|false)\s*/>`)
	msiEnvVarsDict = regexp.MustCompile(`(?s)<key>EnvironmentVariables</key>\s*<dict>(.*?)</dict>`)
)

func stripMSIComments(s string) string { return msiXMLComment.ReplaceAllString(s, "") }

// msiTopLevelScalar scans top-level <key>/<string> and <key>/<true|false> pairs. It is deliberately a
// regex scan, not a full plist decoder — matching this repo's own precedent (gates/superd-resolve's
// G-SRES-g, which scans the SAME committed-plist family the same way) rather than adding a new parsing
// dependency for one small, flat file whose shape is already fully known.
func msiTopLevelScalar(body string) map[string]string {
	out := map[string]string{}
	for _, m := range msiKeyString.FindAllStringSubmatch(body, -1) {
		out[m[1]] = m[2]
	}
	for _, m := range msiKeyBool.FindAllStringSubmatch(body, -1) {
		out[m[1]] = m[2]
	}
	return out
}

func TestGMSIPlist_OllamaAgentCommittedKeptAliveOnTheFrozenPort(t *testing.T) {
	path := filepath.Join(repoRoot(t), "packaging", "launchagents", "com.superconductor.ollama.plist")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("G-MSI-plist RED: %s does not exist (%v). CONTRACT.md §2 requires a committed, "+
			"path-agnostic LaunchAgent for the appliance's own Ollama instance, same family as "+
			"com.superconductor.superd.plist and com.superconductor.recovery.plist.", path, err)
	}
	body := stripMSIComments(string(raw))

	top := msiTopLevelScalar(body)
	if got := top["Label"]; got != "com.superconductor.ollama" {
		t.Fatalf("G-MSI-plist RED: Label == %q, want %q.", got, "com.superconductor.ollama")
	}
	if got := top["KeepAlive"]; got != "true" {
		t.Fatalf("G-MSI-plist RED: KeepAlive == %q, want true. Without KeepAlive the agent can exit once "+
			"and silently stop isolating the appliance from the host's Ollama forever.", got)
	}
	if got := top["RunAtLoad"]; got != "true" {
		t.Fatalf("G-MSI-plist RED: RunAtLoad == %q, want true.", got)
	}
	if got := top["ProcessType"]; got != "Interactive" {
		t.Fatalf("G-MSI-plist RED: ProcessType == %q, want %q (matches superd/recovery's own family).",
			got, "Interactive")
	}

	envMatch := msiEnvVarsDict.FindStringSubmatch(body)
	if envMatch == nil {
		t.Fatalf("G-MSI-plist RED: no EnvironmentVariables dict found. OLLAMA_HOST/OLLAMA_KEEP_ALIVE/" +
			"OLLAMA_MAX_LOADED_MODELS must be set for the bundled ollama serve to bind the frozen loopback" +
			" port and never load-balance models away under memory pressure.")
	}
	env := msiTopLevelScalar(envMatch[1])

	wantHost := "127.0.0.1:" + appliancePort
	if got := env["OLLAMA_HOST"]; got != wantHost {
		t.Fatalf("G-MSI-plist RED: EnvironmentVariables.OLLAMA_HOST == %q, want %q — this is the SAME "+
			"frozen address G-MSI-endpoint measures (CONTRACT.md §1); the two gates must never pin two "+
			"different numbers.", got, wantHost)
	}
	if got := env["OLLAMA_KEEP_ALIVE"]; got != "-1" {
		t.Fatalf("G-MSI-plist RED: EnvironmentVariables.OLLAMA_KEEP_ALIVE == %q, want \"-1\" (docs/05 §4 "+
			"already asks for this — a model that unloads under memory pressure reintroduces exactly the "+
			"cold-start stall this unit exists to remove).", got)
	}
	maxLoaded, ok := env["OLLAMA_MAX_LOADED_MODELS"]
	if !ok || strings.TrimSpace(maxLoaded) == "" {
		t.Fatalf("G-MSI-plist RED: EnvironmentVariables.OLLAMA_MAX_LOADED_MODELS is absent or empty. " +
			"CONTRACT.md §2/§4 require presence and well-formedness only — no fixed roster count exists " +
			"in docs/ to pin a specific value against.")
	}
	if n, err := strconv.Atoi(strings.TrimSpace(maxLoaded)); err != nil || n <= 0 {
		t.Fatalf("G-MSI-plist RED: EnvironmentVariables.OLLAMA_MAX_LOADED_MODELS == %q does not parse as "+
			"a positive integer (%v).", maxLoaded, err)
	}
}
