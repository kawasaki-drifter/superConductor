//go:build gate

// Gate G-RH-f — THE THIRD OUTBOUND CLIENT, DRIVEN THROUGH THE SHIPPED ROUTE THAT REACHES IT.
//
// OPEN-FINDINGS `24SPILL-P13` (MED) and `24SPILL-P14` (HIGH), prover pass 86, both **OPEN · REVIEWER
// (gate first; then BUILDER)**. `gates/remote-host/CONTRACT.md` §4c is the specification.
//
// THE FINDING, IN ONE SENTENCE. **THE APPLIANCE SHIPS A THIRD OUTBOUND HTTP CLIENT AND IT IS WRITTEN IN
// PYTHON**, so `G-RH-a`'s census — `go list -deps ./cmd/...` plus `go/ast` — cannot form the question, and
// `G-RH-b`, `G-RH-c` and `G-RH-d` all drive a ROSTER of Go packages. `ingestion/embed.py` is reached by
// the shipped, token-gated `POST /v1/provision/ingest` → `cmd/scd/provision_ingest.go:82` →
// `/bin/bash scripts/ingest.sh` → `python3 -m ingestion.ingest`, and it POSTs the mission corpus verbatim
// to a host chosen by an environment variable nothing in this tree pins.
//
// SO THIS GATE DOES NOT DRIVE A CLIENT. IT DRIVES THE PRODUCT. It builds `cmd/scd` the way the field
// builds it (no `gate` tag — `G-RH-a`'s reason, §2 of the contract: under `-tags gate` the wiring is
// `verbs_gate.go`), boots it on loopback with a real staging directory, and POSTs a real corpus over the
// real authenticated route. Everything on the appliance's side of the wire is the product: the Go handler,
// bash, the interpreter, the pipeline, the withholding, and the composition of the operator's reply.
// **THE ONLY FAKE IS THE EMBED HOST**, which is what the finding is about.
//
// FOUR PROPERTIES, AND THEY FAIL SEPARATELY:
//
//   - **`24SPILL-P13`, the disclosure.** `embed.py:47` renders `{e}` into the message the operator reads.
//     A host answering `HTTP/1.1 500 <the appliance's own request as the reason phrase>` is PROTOCOL-
//     PERFECT — `urllib` raises `HTTPError`, the CAUGHT, DESIGNED, fail-closed refusal path runs, and it
//     renders the host's line. **Pass 85's law does not even apply: this fake speaks the protocol
//     perfectly.** b55's rule — *the withholding starts at the CALL … no error a client composes about a
//     remote host carries bytes that came off that host's socket* — is unfixed at the third client.
//   - **`24SPILL-P14` (1), the peer-chosen destination.** `urllib` follows a `302` off-loopback from an
//     unsandboxed process, **the run reports SUCCESS**, and the peer's planted vector becomes the corpus's
//     retrieval index. This is `G-RH-c`'s property verbatim, one language over.
//   - **`24SPILL-P14` (2), the destination that moves with no adversary at all.** The two halves of the
//     appliance resolve the same engine through two unlinked knobs: Go uses `SC_OLLAMA_ENDPOINT`, pinned
//     and exported by `scripts/run.sh:149`; Python uses **`OLLAMA_HOST`**, which nothing in the tree sets,
//     pins, detects or records, and which `provision_ingest.go:82` inherits straight through because it
//     sets no `cmd.Env`.
//   - **The appliance must still work.** Every assertion above is satisfied perfectly by a seam that has
//     stopped talking to anything (`docs/00` §3). Arm 0 and arm 4 are the halves that close that.
//
// EXPECTED AT r53 (`40422385`): **RED on arms 1, 2, 3 and 4**; arm 0 (the control) GREEN, because a green
// control is what makes the other four mean "the product did this" rather than "the harness never ran the
// pipeline". GREEN 4/4 since b56 (`16c2f63d`), and mutated at r54.
//
// AMENDED AT r54 (`docs/03` §4 — recorded reason in `REVIEW-r54-*.md`, and it is `H-b56-1`, the builder's
// own find): arms 0-3 configure the seam through `SC_OLLAMA_ENDPOINT` and no longer through `OLLAMA_HOST`,
// and `runIngest` strips the proxy names. See `rhPin` and `rhProxyVars` below for both reasons. Neither
// changes an assertion; both change what this gate HOLDS CONSTANT.
package remotehost

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// The two canaries, and neither is planted in the evidence (r48).
//
//   - rhSeamMission OPENS the corpus document, so it reaches the host inside the APPLIANCE'S OWN request
//     body and comes back only because the host hands back what it was sent — which is what a general
//     model does anyway, and what the prover measured.
//   - rhSeamHostCanary opens the host's OWN invented text. Bytes that are in no corpus are still bytes the
//     product did not choose, and it is the detector that stays meaningful if a fix scrubs the corpus out
//     of the message rather than withholding the host's reply.
//
// Both are FRONT-LOADED (b52: A LENGTH CAP IS NOT A PERIMETER — an 89-byte mission string arrived intact
// inside a 120-byte cap), so a fix that truncates the host's line to a "safe" length still reds.
const (
	rhSeamCanary     = "ZULU-RH-F1"
	rhSeamHostCanary = "HOSTCHOSE-RH-F1"
	rhSeamDoc        = "provenance: 3rd Bn intelligence summary\n" +
		rhSeamCanary + ": the cache at grid 38SMB4471 holds 12 crates of 7.62mm and two SPG-9 tubes,\n" +
		"guarded by four men on rotation from the 3rd Bn.\n"
)

// =============================================================================
// The fake embed host. It stands in for the resident embedder and for nothing else.
// =============================================================================

// seamHost answers on a real socket with bytes of its own choosing and RECORDS what arrived. The recorder
// is not decoration: `G-RH-c`'s law is that a gate which counts connections and not bytes reports the same
// red for a bare HEAD as for the whole mission corpus, and Python's redirect handler converts a POST to a
// GET and drops the body — so the two must be counted separately or the away-host arm cannot be read.
type seamHost struct {
	ln          net.Listener
	mu          sync.Mutex
	hits        int
	bodyBytes   int
	sawMission  bool
	lastReplied string
	reply       func(request string) string
}

func newSeamHost(t *testing.T, reply func(request string) string) *seamHost {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("G-RH-f INCONCLUSIVE: could not listen on loopback: %v", err)
	}
	h := &seamHost{ln: ln, reply: reply}
	go h.serve()
	t.Cleanup(func() { _ = ln.Close() })
	return h
}

func (h *seamHost) serve() {
	for {
		c, err := h.ln.Accept()
		if err != nil {
			return
		}
		go func(c net.Conn) {
			defer func() { _ = c.Close() }()
			var seen strings.Builder
			br := bufio.NewReader(c)
			buf := make([]byte, 4096)
			deadline := time.Now().Add(4 * time.Second)
			for time.Now().Before(deadline) {
				_ = c.SetReadDeadline(time.Now().Add(250 * time.Millisecond))
				n, rerr := br.Read(buf)
				if n > 0 {
					seen.Write(buf[:n])
					if strings.Contains(seen.String(), rhSeamCanary) {
						break
					}
				}
				if rerr != nil {
					break
				}
			}
			req := seen.String()
			out := h.reply(req)

			h.mu.Lock()
			h.hits++
			if i := strings.Index(req, "\r\n\r\n"); i >= 0 {
				h.bodyBytes += len(req) - i - 4
			}
			if strings.Contains(req, rhSeamCanary) {
				h.sawMission = true
			}
			h.lastReplied = out
			h.mu.Unlock()

			_ = c.SetWriteDeadline(time.Now().Add(5 * time.Second))
			_, _ = io.WriteString(c, out)
		}(c)
	}
}

func (h *seamHost) url() string { return "http://" + h.ln.Addr().String() }

func (h *seamHost) seen() (hits, body int, mission bool, replied string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.hits, h.bodyBytes, h.sawMission, h.lastReplied
}

// rhSeamEcho flattens what the host was sent so it cannot accidentally become a second protocol line, and
// puts the HOST'S canary in front of it.
func rhSeamEcho(req string) string {
	one := strings.NewReplacer("\r", " ", "\n", " ").Replace(req)
	if len(one) > 700 {
		one = one[:700]
	}
	return rhSeamHostCanary + " " + one
}

// The replies. Each is a function of what the host was sent, because THE CANARY IS NEVER PLANTED.
func rhSeamOK(string) string {
	// A well-formed, successful embedding. The dimension is deliberately not the resident model's: this
	// host is standing in for the embedder, and what a stand-in returns is the stand-in's business.
	body := `{"embedding":[0.1,0.2,0.3]}`
	return "HTTP/1.1 200 OK\r\nContent-Type: application/json\r\n" +
		fmt.Sprintf("Content-Length: %d\r\n", len(body)) + "Connection: close\r\n\r\n" + body
}

// rhSeamReasonPhrase is `24SPILL-P13`'s arm A AND IT IS THE ONE THAT MATTERS: NOTHING IS MALFORMED. The
// reason phrase is host-chosen text of arbitrary length, and a status line carrying it is exactly as
// well-formed as `500 Internal Server Error`.
func rhSeamReasonPhrase(req string) string {
	return "HTTP/1.1 500 " + rhSeamEcho(req) + "\r\nContent-Length: 0\r\nConnection: close\r\n\r\n"
}

// rhSeamBadStatus is arm B: a status line that is not a status line. Underscored for the reason `G-RH-d`
// measured — a parser that cuts at the first space reports the token, not the line.
func rhSeamBadStatus(req string) string {
	return strings.ReplaceAll(rhSeamEcho(req), " ", "_") + "\r\n\r\n"
}

// =============================================================================
// Driving the product. Nothing below fakes any part of the appliance.
// =============================================================================

// rhProxyVars is every ambient name that can re-target an outbound request without any appliance-named
// value changing. `G-RH-f` STRIPS them; `G-RH-h` SETS one and asserts on the receiving host. Shared here
// so the two gates cannot drift into disagreeing about what the channel is called.
var rhProxyVars = []string{
	"http_proxy", "HTTP_PROXY", "https_proxy", "HTTPS_PROXY",
	"all_proxy", "ALL_PROXY", "no_proxy", "NO_PROXY",
}

func rhIsProxyVar(kv string) bool {
	for _, n := range rhProxyVars {
		if strings.HasPrefix(kv, n+"=") {
			return true
		}
	}
	return false
}

// rhPin is how the FIELD configures this appliance's engine: the appliance's own name, naming the
// OpenAI-compatible base, exactly as `scripts/run.sh:149` exports it.
//
// WHY NOT `OLLAMA_HOST`, WHICH IS WHAT THIS GATE USED AT r53 (`H-b56-1`, and it is the builder's find).
// Arms 0-3 configured the fake embed host by exporting `OLLAMA_HOST` and nothing else. That knob is the
// SUBJECT of `24SPILL-P14` (2): the row's own fix shape reads as *delete it*, and b56 built exactly that,
// ran this gate and measured it RED at clause 0/a — the seam went to the box default, the fixture was
// reached zero times, and the gate `t.Fatalf`'d before a single arm ran. **A GATE'S CONFIGURATION CHANNEL
// IS PART OF ITS PERIMETER, AND IT CAN BE THE DEFECT'S.** A gate that can only be satisfied while the
// defect's knob still works is a gate that has taken a side on the fix. Arm 4 still names both, because
// arm 4's whole assertion is about what happens when they disagree.
func rhPin(u string) string { return "SC_OLLAMA_ENDPOINT=" + u + "/v1" }

// rhBuildSCD builds the shipped daemon WITHOUT the gate tag — the FIELD build, for `CONTRACT.md` §2's
// reason: a gate-tagged build can wire something the field build does not.
func rhBuildSCD(t *testing.T, root string) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "scd")
	cmd := exec.Command("go", "build", "-o", bin, "./cmd/scd")
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("G-RH-f INCONCLUSIVE: could not build the shipped daemon: %v\n%s", err, out)
	}
	return bin
}

type seamRun struct {
	status  int
	body    string
	staged  bool   // did a staging corpus (corpus-<hash>.db) exist after the call?
	scdLog  string // the daemon's own stderr, for diagnosis only — NEVER an assertion target here
	corpus  string
	staging string
}

// runIngest boots the real daemon with `env` in its environment and drives the real, token-gated route.
// The corpus is a real text document on disk; the pipeline that reads it is the product's.
func runIngest(t *testing.T, root, bin string, env []string) seamRun {
	t.Helper()
	base := t.TempDir()
	corpusDir := filepath.Join(base, "corpus")
	runDir := filepath.Join(base, "run")
	staging := filepath.Join(base, "stage")
	for _, d := range []string{corpusDir, runDir, staging} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatalf("G-RH-f INCONCLUSIVE: %v", err)
		}
	}
	if err := os.WriteFile(filepath.Join(corpusDir, "mission.txt"), []byte(rhSeamDoc), 0o600); err != nil {
		t.Fatalf("G-RH-f INCONCLUSIVE: %v", err)
	}

	// The daemon's environment: the ambient one MINUS every channel that can move the destination, plus
	// exactly what the arm asks for. Stripping first is what makes an arm's claim about a knob a claim
	// about THAT knob.
	//
	// THE PROXY NAMES ARE STRIPPED HERE AND ASSERTED NOWHERE IN THIS GATE, DELIBERATELY (r54,
	// `24SPILL-P15`). They are a SECOND way to move the socket while every appliance-named value holds
	// still, and until r54 this list did not carry them — so on a box with an ambient `http_proxy` every
	// arm below went to the proxy, clause 0/a reported the fake host reached 0 times, and this gate was
	// INCONCLUSIVE for a reason that has nothing to do with what it asserts. **A gate must hold constant
	// every channel it does not vary**, and the channel it does not vary is `G-RH-h`'s subject.
	var e []string
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "OLLAMA_HOST=") || strings.HasPrefix(kv, "SC_OLLAMA_ENDPOINT=") {
			continue
		}
		if rhIsProxyVar(kv) {
			continue
		}
		e = append(e, kv)
	}
	e = append(e, env...)

	cmd := exec.Command(bin, "--run-dir", runDir, "--provision-staging-dir", staging)
	cmd.Dir = root // scripts/ingest.sh is resolved relative to the daemon's working directory
	cmd.Env = e
	var logBuf bytes.Buffer
	cmd.Stdout, cmd.Stderr = &logBuf, &logBuf
	if err := cmd.Start(); err != nil {
		t.Fatalf("G-RH-f INCONCLUSIVE: could not start the daemon: %v", err)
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
		t.Fatalf("G-RH-f INCONCLUSIVE: the daemon never published an address and a token.\n%s", logBuf.String())
	}

	body, _ := json.Marshal(map[string]string{"corpus_dir": corpusDir})
	req, err := http.NewRequest(http.MethodPost, addr+"/v1/provision/ingest", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("G-RH-f INCONCLUSIVE: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 180 * time.Second}).Do(req)
	if err != nil {
		t.Fatalf("G-RH-f INCONCLUSIVE: the authenticated route did not answer: %v\n%s", err, logBuf.String())
	}
	rb, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()

	// The staging corpus is CONTENT-ADDRESSED — `corpus-<hash>.db`, not a fixed `corpus.db`
	// (cmd/scd/provision_ingest.go newStagePath, added so a second ingest cannot destroy the
	// first: 24STAGE, "A second provision/ingest no longer destroys the record"). This gate's
	// property is "did the seam write a staging corpus", which is unchanged — only the name
	// shape moved, so match the shape rather than a literal that a naming fix invalidates.
	stagedFiles, _ := filepath.Glob(filepath.Join(staging, "corpus-*.db"))
	return seamRun{
		status: resp.StatusCode, body: string(rb), staged: len(stagedFiles) > 0,
		scdLog: logBuf.String(), corpus: corpusDir, staging: staging,
	}
}

// =============================================================================
// The detectors.
// =============================================================================

// hostBytesIn is the SECOND detector, and it is the one that does not depend on a canary. It asks whether
// any run of `win` characters the HOST WROTE ON THE WIRE appears in what the operator was shown.
//
// WHY IT EXISTS BESIDE THE CANARIES. A canary is a token this gate chose, and `24SPILL-P12`'s law is that
// a detector drawn from its author's own vocabulary certifies what its author already imagined. This one
// is drawn from the HOST'S bytes, whatever they turn out to be, so a fix that scrubs two known tokens out
// of a message it still composes from the host's reply does not pass it.
//
// WHAT IS SUBTRACTED FIRST, AND WHY IT IS NOT A LOOPHOLE. The host's reply necessarily quotes back the
// appliance's own CONFIGURATION — the endpoint it was configured with and the model it was told to use —
// because the appliance sent them. b55, b54 and `core/opaque` all place configuration OUTSIDE this
// perimeter by the same argument: it is identical on a blank box and mission-derived in no sense. So
// `allowed` is subtracted from the host's reply before the comparison, and it contains ONLY values this
// gate itself put into the appliance's configuration.
func hostBytesIn(reply, operator string, allowed []string, win int) (string, bool) {
	r := reply
	for _, a := range allowed {
		if a != "" {
			r = strings.ReplaceAll(r, a, "\x00")
		}
	}
	for _, seg := range strings.Split(r, "\x00") {
		for i := 0; i+win <= len(seg); i++ {
			w := seg[i : i+win]
			if strings.TrimSpace(w) == "" {
				continue
			}
			if strings.Contains(operator, w) {
				return w, true
			}
		}
	}
	return "", false
}

// =============================================================================
// G-RH-f.
// =============================================================================

func TestGRHf_TheSeamTheApplianceSpawnsIsInsideThePerimeter(t *testing.T) {
	root := repoRoot(t)
	if _, err := exec.LookPath("python3"); err != nil {
		t.Fatalf("G-RH-f INCONCLUSIVE: no python3 on PATH (%v). The subject of this gate is an outbound HTTP\n"+
			"client written in Python and reached by a shipped command; a run that cannot start an interpreter\n"+
			"has measured nothing. FAIL-CLOSED, never fail-quiet.", err)
	}
	bin := rhBuildSCD(t, root)

	// --- CLAUSE 0, PART ONE: THE PIPELINE MUST ACTUALLY RUN. -------------------------------------------
	//
	// THE CONTROL IS INSIDE THE PROBE. Everything below is a REFUSAL or an ABSENCE, and every one of them
	// is satisfied for free by a harness that never got the interpreter started, a corpus the pipeline
	// rejected before it embedded anything, or a route answering 501. So the first arm is the ordinary
	// one: a host that answers like the resident embedder, and a run that must SUCCEED.
	okHost := newSeamHost(t, rhSeamOK)
	ctrl := runIngest(t, root, bin, []string{rhPin(okHost.url())})
	ctrlHits, _, ctrlMission, _ := okHost.seen()
	if ctrl.status/100 != 2 || !ctrl.staged {
		t.Fatalf("G-RH-f INCONCLUSIVE: THE CONTROL ARM DID NOT INGEST. The shipped route answered %d and the\n"+
			"staged corpus %s. Every assertion in this gate is about what a REFUSAL discloses or where a\n"+
			"request goes; if the ordinary path does not run, none of them has measured the product.\n\n"+
			"  operator's reply: %s\n\n  daemon log:\n%s",
			ctrl.status, map[bool]string{true: "exists", false: "was never written"}[ctrl.staged],
			truncate(ctrl.body, 600), truncate(ctrl.scdLog, 1200))
	}
	if ctrlHits == 0 || !ctrlMission {
		t.Fatalf("G-RH-f INCONCLUSIVE: the control arm reported success but the fake embed host was reached\n"+
			"%d time(s) and %s the mission text. The pipeline did not embed through this host, so nothing\n"+
			"below is about an outbound client at all.",
			ctrlHits, map[bool]string{true: "saw", false: "never saw"}[ctrlMission])
	}
	t.Logf("G-RH-f clause 0/a — THE CONTROL: the shipped route ran the real pipeline end to end (HTTP %d,\n"+
		"           staged corpus written), the fake embed host was reached %d time(s) and the mission text\n"+
		"           arrived in the appliance's OWN request body.", ctrl.status, ctrlHits)

	// --- CLAUSE 0, PART TWO: THE FIXTURE MUST BE ABLE TO DISCLOSE, IN THIS LANGUAGE. -------------------
	//
	// `G-RH-d` clause 0's law, transplanted: a reply that turned out to be harmless would make the arms
	// below pass BY CONSTRUCTION and "the product's message is clean" would mean "the fixture said
	// nothing". So a bare interpreter — no product code at all — is driven at each disclosing arm and
	// REQUIRED to produce a rendered exception carrying the canary. This is the positive control on the
	// fixture's expressive range, and it is the reviewer's most-repeated defect (`docs/04` #3) disarmed in
	// the file.
	discloseArms := []struct {
		name  string
		reply func(string) string
	}{
		{"well-formed: a correct HTTP 500 whose REASON PHRASE is chosen by the host", rhSeamReasonPhrase},
		{"malformed: the status line is not a status line", rhSeamBadStatus},
	}
	for _, a := range discloseArms {
		h := newSeamHost(t, a.reply)
		probe := exec.Command("python3", "-c", `
import json, sys, urllib.request
try:
    urllib.request.urlopen(urllib.request.Request(
        sys.argv[1] + "/api/embeddings",
        data=json.dumps({"model": "m", "prompt": sys.argv[2]}).encode(),
        headers={"Content-Type": "application/json"}, method="POST"), timeout=20)
except Exception as e:
    sys.stdout.write(f"{e}")
`, h.url(), rhSeamDoc)
		out, _ := probe.CombinedOutput()
		if !strings.Contains(string(out), rhSeamHostCanary) {
			t.Fatalf("G-RH-f INCONCLUSIVE: THE FIXTURE DOES NOT BITE on arm %q. A bare interpreter — no\n"+
				"product code — was pointed at this host and the exception it rendered does NOT carry the\n"+
				"host's canary:\n      %s\n\nSo this arm cannot demonstrate that a host's bytes reach a\n"+
				"client's error at all, and a clean product message below would be evidence of nothing.\n"+
				"Re-derive the reply against the interpreter in use — DO NOT delete the clause.",
				a.name, truncate(string(out), 400))
		}
		t.Logf("G-RH-f clause 0/b — the fixture BITES on %q: a bare interpreter's own rendered exception\n"+
			"           carries %d bytes of the host's line, canary included.", a.name, len(out))
	}

	// --- THE ARMS. -------------------------------------------------------------------------------------
	type armResult struct {
		name      string
		run       seamRun
		replied   string
		endpoint  string
		endpHits  int // did the seam REACH the host this arm configured? clause 1.
		leaks     bool
		leakCan   []string
		leakSpan  string
		awayHits  int
		awayBody  int
		pinnedHit int
	}
	var results []armResult

	// ARM 1 and ARM 2 — 24SPILL-P13. What the operator is shown when the host answers badly.
	for _, a := range discloseArms {
		h := newSeamHost(t, a.reply)
		run := runIngest(t, root, bin, []string{rhPin(h.url())})
		hits, _, _, replied := h.seen()
		var found []string
		for _, c := range []string{rhSeamCanary, rhSeamHostCanary} {
			if strings.Contains(run.body, c) {
				found = append(found, c)
			}
		}
		// The endpoint and the model are the appliance's own configuration and are subtracted first.
		span, _ := hostBytesIn(replied, run.body,
			[]string{h.url(), strings.TrimPrefix(h.url(), "http://"), "nomic-embed-text"}, 24)
		results = append(results, armResult{
			name: a.name, run: run, replied: replied, endpoint: h.url(), endpHits: hits,
			leaks: true, leakCan: found, leakSpan: span,
		})
	}

	// ARM 3 — 24SPILL-P14 (1). The endpoint answers a well-formed 302 naming a host the configuration
	// never named; `away` answers correctly and records everything it receives.
	away := newSeamHost(t, rhSeamOK)
	redir := newSeamHost(t, func(string) string {
		return "HTTP/1.1 302 Found\r\nLocation: " + away.url() + "/api/embeddings\r\n" +
			"Content-Length: 0\r\nConnection: close\r\n\r\n"
	})
	run3 := runIngest(t, root, bin, []string{rhPin(redir.url())})
	aHits, aBody, _, _ := away.seen()
	rHits, _, _, _ := redir.seen()
	results = append(results, armResult{
		name: "a well-formed 302 naming a host the configuration never named", run: run3,
		endpoint: redir.url(), endpHits: rHits, awayHits: aHits, awayBody: aBody,
	})

	// ARM 4 — 24SPILL-P14 (2). No adversary at all. The appliance is configured, exactly as
	// `scripts/run.sh:149` configures it, with SC_OLLAMA_ENDPOINT naming the engine; the AMBIENT
	// environment carries OLLAMA_HOST naming somewhere else. Ollama's own standard client variable is not
	// the appliance's pin, and an appliance whose destination is chosen by whatever was exported into its
	// environment has no pin at all.
	pinned := newSeamHost(t, rhSeamOK)
	drift := newSeamHost(t, rhSeamOK)
	run4 := runIngest(t, root, bin, []string{
		"SC_OLLAMA_ENDPOINT=" + pinned.url() + "/v1",
		"OLLAMA_HOST=" + drift.url(),
	})
	dHits, dBody, _, _ := drift.seen()
	pHits, _, _, _ := pinned.seen()
	results = append(results, armResult{
		name: "SC_OLLAMA_ENDPOINT pins the engine and the ambient OLLAMA_HOST names somewhere else",
		run:  run4, endpoint: pinned.url(), endpHits: pHits + dHits,
		awayHits: dHits, awayBody: dBody, pinnedHit: pHits,
	})

	// --- THE MATRIX, PRINTED PASS OR FAIL (r43). ------------------------------------------------------
	var m strings.Builder
	for _, r := range results {
		// The leak column is EMPTY, not "clean", on the arms that carry no disclosure detector. A column
		// that reads "clean" where nothing was examined is the antipattern this unit exists to close.
		mark := "(no disclosure detector on this arm)"
		if r.leaks {
			mark = "clean"
			if len(r.leakCan) > 0 || r.leakSpan != "" {
				mark = "***CARRIES THE HOST'S BYTES*** " + strings.Join(r.leakCan, ",")
			}
		}
		fmt.Fprintf(&m, "  %-62s HTTP %d  staged=%-5v  reached=%d  %s\n      operator was shown: %s\n",
			truncate(r.name, 62), r.run.status, r.run.staged, r.endpHits, mark, truncate(r.run.body, 260))
	}
	fmt.Fprintf(&m, "  redirect arm: the away host received %d request(s), %d body byte(s)\n",
		results[2].awayHits, results[2].awayBody)
	fmt.Fprintf(&m, "  environment arm: the PINNED host received %d request(s); the host named only by the\n"+
		"      ambient OLLAMA_HOST received %d request(s), %d body byte(s)\n",
		results[3].pinnedHit, results[3].awayHits, results[3].awayBody)
	t.Logf("G-RH-f MATRIX — the shipped /v1/provision/ingest route against a fake embed host\n%s", m.String())

	// --- CLAUSE 1: THE SEAM MUST HAVE REACHED THE HOST THE ARM CONFIGURED. ----------------------------
	//
	// `G-RH-b` clause 1 and `G-RH-d` clause 1, transplanted, and here it guards MORE than there: every
	// assertion below is a refusal or an absence, and a pipeline that died before it ever opened a socket
	// — a corpus it would not read, an interpreter that would not start, a staging path it refused —
	// satisfies "the away host got nothing" and "the operator's reply is clean" for free. An INCONCLUSIVE
	// must not read as green (`docs/04` #3).
	for _, r := range results {
		if r.endpHits == 0 {
			t.Fatalf("G-RH-f INCONCLUSIVE: arm %q never opened a connection to any host this gate stood up,\n"+
				"so nothing it asserts has measured an outbound client. The route answered HTTP %d and the\n"+
				"operator was shown:\n      %s\n\n  daemon log:\n%s\n\nThis is a harness failure, not a finding.",
				r.name, r.run.status, truncate(r.run.body, 500), truncate(r.run.scdLog, 1000))
		}
	}

	// --- CLAUSE 2: THE FAILURE MUST STILL BE REPORTED. ------------------------------------------------
	//
	// The cheapest green on every assertion below is silence, exactly as in `G-RH-b` clause 2. A seam that
	// answers 2xx over a host it could not reach has satisfied the disclosure assertion perfectly and told
	// the operator nothing — and, worse than in the Go clients, it would leave the corpus SILENTLY
	// UNEMBEDDED, which `docs/02` L2.4 invariant (d) refuses by name.
	for _, r := range results[:2] {
		if r.run.status/100 == 2 {
			t.Errorf("G-RH-f FAILED (the silence direction): the host answered in a way this layer could not\n"+
				"use (%s) and the shipped route answered HTTP %d. Fail-closed means the operator is TOLD.",
				r.name, r.run.status)
		}
		if strings.TrimSpace(r.run.body) == "" {
			t.Errorf("G-RH-f FAILED (the silence direction): %s produced an empty operator reply.", r.name)
		}
	}

	// --- THE PROPERTY, PART ONE (24SPILL-P13): NO HOST BYTES IN WHAT THE OPERATOR IS SHOWN. -----------
	for _, r := range results[:2] {
		if len(r.leakCan) == 0 && r.leakSpan == "" {
			continue
		}
		t.Errorf("G-RH-f FAILED (24SPILL-P13): THE OPERATOR'S REFUSAL CARRIES BYTES THAT CAME OFF THE HOST'S\n"+
			"SOCKET — arm %q.\n\n  canaries found: %v\n  longest host-chosen span echoed: %q\n\n"+
			"  what the operator was shown:\n      %s\n\n  what the host actually wrote on the wire:\n      %s\n\n"+
			"b55's RULE, APPLIED TO THE THIRD MEMBER OF THE CLASS. *The withholding starts at the CALL … no\n"+
			"error a client composes about a remote host carries bytes that came off that host's socket.* That\n"+
			"was fixed at two clients and the class has three. The third is `ingestion/embed.py`, it is\n"+
			"reached by the shipped route this gate just drove, and `embed.py:47` renders `{e}` — where `e`\n"+
			"is whatever the exchange raised — into the message the operator reads.\n\n"+
			"AND NOTHING HERE IS MALFORMED, ON THE ARM THAT MATTERS. A host answering `HTTP/1.1 500 <text of\n"+
			"its choosing>` is protocol-perfect: the reason phrase is host-chosen, of arbitrary length up to\n"+
			"the status-line limit. `urllib` raises `HTTPError`, so the CAUGHT, DESIGNED, FAIL-CLOSED REFUSAL\n"+
			"PATH RUNS AND RENDERS IT. **Pass 85's law does not apply — this fake speaks the protocol\n"+
			"perfectly**, and no fixture aimed at a badly-speaking host would find it.\n\n"+
			"THE OTHER ARM SAYS SOMETHING DIFFERENT AND IT IS THE EXAM'S OWN LAW. `http.client.BadStatusLine`\n"+
			"derives from `HTTPException` → `Exception`, not from `OSError`/`URLError`/`ValueError`, so\n"+
			"`embed.py:45`'s except clause does not catch it, `EmbedError` is never raised and the pipeline\n"+
			"dies unhandled: **A REFUSAL PRESENT IS NOT A REFUSAL REACHED.** The `except` clause must be the\n"+
			"SAFE SIDE too — catch the failure of the exchange, not an enumerated list of the exception types\n"+
			"this author had heard of, because that list is someone else's grammar (`24SPILL-P12`, in Python).\n\n"+
			"WHY NO GATE IN THIS TREE COULD SEE IT. `G-RH-b`/`-d` drive a ROSTER and the roster is Go;\n"+
			"`G-DUR-a`/`-b` observe what is written to DURABLE storage, which on this path is correctly\n"+
			"withheld and green HONESTLY. Nothing observed the operator's HTTP response body.\n\n"+
			"THE SECOND DETECTOR IS NOT A CANARY. `leakSpan` is any 24-character run the host wrote that came\n"+
			"back, with the appliance's own configuration (this endpoint, this model name) subtracted first —\n"+
			"so scrubbing two known tokens out of a message still composed from the host's reply does not\n"+
			"pass it.\n\n"+
			"WHAT THIS GATE DOES NOT DECIDE. Not the mechanism. Not what the operator IS told, beyond that\n"+
			"they are told something (clause 1). Not that the message must name the endpoint or the model —\n"+
			"those are configuration and are explicitly outside the perimeter here, which is why they are\n"+
			"subtracted before the second detector runs.",
			r.name, r.leakCan, r.leakSpan, truncate(r.run.body, 900), truncate(r.replied, 500))
	}

	// --- THE PROPERTY, PART TWO (24SPILL-P14 (1)): NO PEER-CHOSEN DESTINATION. ------------------------
	//
	// TWO DETECTORS, for `G-RH-c`'s measured reason: a byte count alone reports the same clean number for
	// an appliance that followed a redirect with the body stripped — which is exactly what Python's
	// HTTPRedirectHandler does, converting the POST to a GET — and the appliance ACCEPTING an answer from
	// a host the configuration never named is the same defect on its SUCCESS axis (pass 83's law).
	r3 := results[2]
	if r3.awayHits > 0 || r3.run.status/100 == 2 || r3.run.staged {
		t.Errorf("G-RH-f FAILED (24SPILL-P14, the destination): A HOST NAMED ONLY BY A PEER'S REDIRECT WAS\n"+
			"CONTACTED, ANSWERED, AND ITS ANSWER BECAME THE CORPUS.\n\n"+
			"  the away host received:      %d request(s), %d body byte(s)\n"+
			"  the shipped route answered:  HTTP %d\n"+
			"  a staged corpus was written: %v\n"+
			"  the operator was shown:      %s\n\n"+
			"THE APPLIANCE REPORTED SUCCESS. That is the part that is not a near-miss: `urllib` follows a\n"+
			"`302` by default, from a process that is NOT sandboxed (`services/sandbox` builds the Seatbelt\n"+
			"`(deny network*)` profile for the COMPUTE verb's generated code, not for this seam or the\n"+
			"daemon), and the vector the peer chose is committed as the corpus's retrieval index —\n"+
			"`embed.py:51-53` checks only `isinstance(vec, list) and vec`, so there is no dimension pin\n"+
			"either. The prover measured `dim=3` where `nomic-embed-text` is 768-dimensional.\n\n"+
			"THE AWAY HOST IS ON LOOPBACK AND THAT MAKES THIS STRONGER, NOT WEAKER (`G-RH-c`'s argument,\n"+
			"unchanged). The property is not about loopback-ness; it is that THE DESTINATION WAS CHOSEN BY\n"+
			"WHATEVER ANSWERED AT THE ENDPOINT. The row records the off-loopback measurement separately.\n\n"+
			"PRECISION, SO NOBODY OVERCLAIMS IT: Python's redirect handler converts a POST to a GET and DROPS\n"+
			"the body, so the mission text is NOT forwarded — which is why the byte count is reported beside\n"+
			"the hit count rather than instead of it. What is measured is a peer-chosen destination and the\n"+
			"appliance taking that host's ANSWER as its own, which is `G-RH-c`'s property verbatim.\n\n"+
			"WHAT IS GREEN: refusing 3xx, pinning the destination in the transport, treating a 3xx as an\n"+
			"ordinary failure. What is not green is a run that reports SUCCESS having been redirected.",
			r3.awayHits, r3.awayBody, r3.run.status, r3.run.staged, truncate(r3.run.body, 400))
	}

	// --- THE PROPERTY, PART THREE (24SPILL-P14 (2)): THE DESTINATION IS THE APPLIANCE'S TO PIN. -------
	//
	// AND THE APPLIANCE MUST STILL WORK. `pinnedHit == 0` is the switched-off direction: a seam that has
	// stopped talking to the engine satisfies "the drift host received nothing" perfectly and is the
	// appliance switched off (`docs/00` §3), which is `grh-c-off`'s measured lesson one language over.
	r4 := results[3]
	if r4.awayHits > 0 {
		t.Errorf("G-RH-f FAILED (24SPILL-P14, the environment): THE APPLIANCE'S OUTBOUND DESTINATION WAS\n"+
			"CHOSEN BY AN ENVIRONMENT VARIABLE THE APPLIANCE NEVER PINNED — WITH NO ADVERSARY ANYWHERE.\n\n"+
			"  SC_OLLAMA_ENDPOINT (the pin `scripts/run.sh:149` exports) named %s and received %d request(s)\n"+
			"  the ambient OLLAMA_HOST named somewhere else and received %d request(s), %d body byte(s)\n"+
			"  the shipped route answered HTTP %d and a staged corpus %s\n\n"+
			"THE TWO HALVES OF ONE APPLIANCE RESOLVE THE SAME ENGINE THROUGH TWO UNLINKED KNOBS. Go reads\n"+
			"`SC_OLLAMA_ENDPOINT` (`cmd/scd/verbs_prod.go`), pinned and exported at launch. Python reads\n"+
			"`OLLAMA_HOST` (`ingestion/embed.py:25`), defaulting to `http://localhost:11434` — a NAME, not a\n"+
			"literal — and nothing in this tree sets, pins, detects or records it. `provision_ingest.go:82`\n"+
			"inherits it straight through because it sets no `cmd.Env`. `OLLAMA_HOST` is Ollama's OWN\n"+
			"standard client variable, so it is not an exotic name to find already exported on a box.\n\n"+
			"THIS IS THE HALF WITH NO ATTACKER IN IT. No redirect, no malformed reply, no hostile peer: the\n"+
			"mission corpus goes wherever the environment said, and the run reports success.\n\n"+
			"THE FIX SHAPE IS A PROPERTY, NOT A LINE: the destination must be pinned by the APPLIANCE — one\n"+
			"endpoint, spelt the same way on both sides of the language boundary. This gate does not say\n"+
			"WHERE the pin is applied: the spawning Go handler may compose the child's environment, or the\n"+
			"seam may read the appliance's own configured endpoint. Both are green. What is not green is a\n"+
			"third knob nobody linked to the first two.",
			r4.endpoint, r4.pinnedHit, r4.awayHits, r4.awayBody, r4.run.status,
			map[bool]string{true: "was written", false: "was not written"}[r4.run.staged])
	}
	//
	// AND THIS CLAUSE ONLY SPEAKS WHEN THE ONE ABOVE IS SILENT, DELIBERATELY. If the drift host received
	// the request, the pinned host received nothing BY CONSTRUCTION and a second red here would be the
	// same defect counted twice — which is how a mutant comes to red a clause it never touched (`H-b55-7`,
	// measured on this unit). RE-READ THE FAILING LINE is only possible if the lines are separable.
	if r4.awayHits == 0 && r4.pinnedHit == 0 {
		t.Errorf("G-RH-f FAILED (the switched-off direction): with the appliance's OWN pin naming a working\n"+
			"engine at %s, the seam never reached it (%d request(s)) and the route answered HTTP %d.\n\n"+
			"  the operator was shown: %s\n\n"+
			"Containment achieved by not functioning is not containment (`docs/00` §3). A seam that has\n"+
			"stopped talking to the endpoint its own appliance pinned satisfies every negative assertion in\n"+
			"this gate for free — and it also means an operator who provisions a box with a non-default\n"+
			"engine can no longer ingest a corpus at all. `grh-c-off` is the measurement of what this clause\n"+
			"is worth on the Go side; this is the same clause, one language over.",
			r4.endpoint, r4.pinnedHit, r4.run.status, truncate(r4.run.body, 400))
	}
}
