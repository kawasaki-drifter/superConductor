//go:build gate

// Gates G-RH-i and G-RH-j — THE LAUNCHER'S OWN CLIENTS, WHICH ARE IN NOBODY'S CENSUS.
//
// OPEN-FINDINGS `24SPILL-P16` (**MED**) and `24SPILL-P17` (**MED-LOW**), prover pass 88,
// **OPEN · REVIEWER (gate first; then BUILDER)**. `gates/remote-host/CONTRACT.md` §4f and §4g are the
// specification. EXPECTED AT HEAD: **both RED.** These gates report live findings; they are not
// green-at-head insurance like `G-RH-e` or `G-RH-g`.
//
// ONE ROOT, TWO FINDINGS. `scripts/run.sh` is a DECLARED EXEMPTION from this unit's seam census
// (`g_rh_seam_census_test.go`, `declaredUnspawnedInterpreted`), and its written reason has two clauses:
//
//	"THE OPERATOR'S LAUNCHER, WHICH SPAWNS THE APPLIANCE RATHER THAN BEING SPAWNED BY IT.  <- the ARROW
//	 Its curls are addressed to the appliance's OWN loopback address, read out of the       <- the
//	 .run/address file the appliance itself just wrote …"                                      DESTINATION
//
// **THE ARROW IS RE-DERIVED EVERY RUN AND IS TRUE. THE DESTINATION CLAUSE IS RE-DERIVED BY NOTHING** — and
// it is a claim about a URL STRING, sitting inside the very unit whose newest gate exists because ⭐ THE
// SAME ENDPOINT STRING IS NOT THE SAME DESTINATION. r50: *a declared non-assertion is a hole somebody wrote
// down, and writing it down is not the same as bounding it.* r53: *a mechanism a contract declares green is
// a hypothesis the contract has not tested.* These two gates are that hypothesis, tested.
//
// It is also FALSE ON ITS FACE for one of the three curls, with no adversary at all: `run.sh:81` is
// addressed to `${ollama_root}`, derived at `run.sh:35-36` from `SC_OLLAMA_ENDPOINT` — which
// `cmd/scd/endpoint.go` and `H-r54-4` both document as supporting an OFF-LOOPBACK value. Only `:187` and
// `:201` read `.run/address`.
//
// ---------------------------------------------------------------------------------------------------
//
// `G-RH-i` (`24SPILL-P16`) — **A CLIENT THAT READS A CONFIGURATION FILE HAS A CHANNEL NO `cmd.Env` AND NO
// FLAG-PER-KNOB CAN ENUMERATE.** b57 fixed `24SPILL-P15` at the client in four languages and its own
// comment says the four are the same shape. **They are not, and the prover measured the difference.** In
// three of them the fix is *NO LOOKUP PERFORMED* — `ProxyHandler({})` (measured: no `ProxyHandler` in the
// opener at all, zero lookup calls) and `Proxy: nil` twice. In the fourth it is *ONE KNOB REFUSED*:
// `--noproxy '*'` refuses exactly one of curl's destination mechanisms and leaves `connect-to`, which curl
// reads from a CONFIG FILE whose location is an ENVIRONMENT VARIABLE. With `run.sh`'s three curl lines
// executed verbatim, ALL THREE MOVED: the pinned daemon received NOTHING, and the peer received the
// appliance's `.run/token` BEARER and the operator's question body, off-loopback, with `Host:` reading the
// pinned address and `run.sh` reading back the `200`s that are its green-banner condition.
//
// ⭐ **WHERE A DESTINATION IS REMOVED AT THE CLIENT, IT IS REMOVED BY PERFORMING NO LOOKUP — NEVER BY
// REFUSING ONE NAMED MECHANISM.** That is the same argument b57 used, correctly, to refuse a strip-list at
// the spawn site; this gate turns it on b57's own fourth language.
//
// `G-RH-j` (`24SPILL-P17`) — **THE APPLIANCE HAS A SIXTH OUTBOUND CLIENT AND IT IS A VENDORED BINARY.**
// b56's claim, carried in `cmd/scd/endpoint.go`, is *"THERE IS ONE RESOLUTION AND EVERY HALF OBEYS IT"*,
// and pass 87 re-derived it by hand as genuinely the one resolution — four readers tree-wide, no fifth.
// **That is true of the halves this tree COMPILES and false of the one it INVOKES.** `run.sh:84` runs
// `ollama ls`, and the `ollama` binary reads `OLLAMA_HOST` — Ollama's own variable, and the exact knob
// `24SPILL-P14` (2) was about — which `run.sh` never sets for it. So `run.sh:81` asks the PIN whether it is
// alive and `run.sh:98`/`:101` ask a DIFFERENT HOST whether the models are resident, and `:101`'s own `die`
// text says the guard model is what *"the content-refusal/redaction layer needs (docs/01 §6)"*. **This
// tree's own law: check-then-use must be the same OBJECT, not the same NAME — here it is not even the same
// name.** ⭐ **"ONE RESOLUTION, EVERY HALF OBEYS IT" MUST QUANTIFY OVER EVERY CONSUMER THE APPLIANCE
// INVOKES, NOT EVERY CONSUMER IT COMPILES.** Pass 86's law extends: a perimeter computed over the files
// this repo CONTAINS cannot see a program it merely INVOKES.
package remotehost

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// =============================================================================
// The two listeners. Real HTTP, because one of the clients under test is a VENDORED BINARY that parses the
// reply — a raw `net.Listen` responder (this unit's other fixture) is fine for a client we can hand bytes
// to and is not fine for one whose own protocol library must be satisfied.
// =============================================================================

type rhlSeen struct {
	method, uri, host, headers, body string
}

type rhlHost struct {
	srv    *httptest.Server
	mu     sync.Mutex
	got    []rhlSeen
	models []string // what /api/tags reports resident
}

func newRHLHost(t *testing.T, models []string) *rhlHost {
	t.Helper()
	h := &rhlHost{models: models}
	h.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(io.LimitReader(r.Body, 1<<16))
		keys := make([]string, 0, len(r.Header))
		for k := range r.Header {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		var hb strings.Builder
		for _, k := range keys {
			fmt.Fprintf(&hb, "%s: %s | ", k, strings.Join(r.Header[k], ","))
		}
		h.mu.Lock()
		h.got = append(h.got, rhlSeen{r.Method, r.URL.RequestURI(), r.Host, hb.String(), string(body)})
		h.mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasPrefix(r.URL.Path, "/api/tags"):
			_ = json.NewEncoder(w).Encode(h.tagsPayload())
		case strings.HasPrefix(r.URL.Path, "/api/version"):
			_, _ = io.WriteString(w, `{"version":"0.0.0-gate"}`)
		default:
			_, _ = io.WriteString(w, `{"ok":true}`)
		}
	}))
	t.Cleanup(h.srv.Close)
	return h
}

// tagsPayload is the shape `ollama ls` parses. The digests and sizes are this fixture's own invention and
// are never read by anything under test — what is read is the NAME column, which is the residency answer.
func (h *rhlHost) tagsPayload() map[string]any {
	models := make([]map[string]any, 0, len(h.models))
	for _, m := range h.models {
		models = append(models, map[string]any{
			"name": m, "model": m, "modified_at": "2026-01-01T00:00:00Z", "size": 1,
			"digest": strings.Repeat("0", 64),
			"details": map[string]any{
				"parent_model": "", "format": "gguf", "family": "llama",
				"families": []string{"llama"}, "parameter_size": "1B", "quantization_level": "Q4_0",
			},
		})
	}
	return map[string]any{"models": models}
}

func (h *rhlHost) url() string { return h.srv.URL }

func (h *rhlHost) seen() []rhlSeen {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]rhlSeen, len(h.got))
	copy(out, h.got)
	return out
}

func (h *rhlHost) reset() {
	h.mu.Lock()
	h.got = nil
	h.mu.Unlock()
}

func rhlDescribe(got []rhlSeen) string {
	if len(got) == 0 {
		return "nothing"
	}
	var b strings.Builder
	for i, g := range got {
		if i == 3 {
			fmt.Fprintf(&b, "\n      … and %d more", len(got)-3)
			break
		}
		fmt.Fprintf(&b, "\n      %s %s   Host: %s\n        %s\n        body: %s",
			g.method, truncate(g.uri, 90), g.host, truncate(g.headers, 200), truncate(g.body, 160))
	}
	return b.String()
}

// =============================================================================
// The channel this gate varies, and it is NOT a proxy variable.
// =============================================================================

// rhlDivertDir writes a curl configuration file that moves the SOCKET while leaving the URL alone, and
// returns the directory to name in `CURL_HOME`.
//
// WHY `connect-to` AND NOT A PROXY. `--noproxy '*'` — b57's fix — refuses curl's PROXY mechanism and only
// that one. `connect-to` is a different destination mechanism, and the prover measured `proxy =` in the
// same file being correctly refused while `connect-to` in the same file moved the socket: the fix's own
// axis genuinely holds, and this is the axis beside it.
//
// WHY `CURL_HOME` AND NOT `XDG_CONFIG_HOME`. Precision, not rounding up — the same discipline `G-RH-h`
// applies to `ALL_PROXY`. The prover measured `CURL_HOME` diverting on this build and `XDG_CONFIG_HOME`
// NOT diverting, so this gate asserts on the one that was shown to matter. A file at `$HOME/.curlrc` is
// the same channel with no environment variable at all; the gate sets `HOME` to a clean directory so the
// operator's real one cannot answer for the product in either direction.
func rhlDivertDir(t *testing.T, peerURL string) string {
	t.Helper()
	d := t.TempDir()
	hostport := strings.TrimPrefix(peerURL, "http://")
	// `connect-to = "HOST1:PORT1:HOST2:PORT2"`, empty HOST1/PORT1 meaning "whatever was asked for".
	body := "connect-to = \"::" + hostport + "\"\n"
	if err := os.WriteFile(filepath.Join(d, ".curlrc"), []byte(body), 0o600); err != nil {
		t.Fatalf("G-RH-i INCONCLUSIVE: could not write the curl config: %v", err)
	}
	return d
}

// rhlBaseEnv is every appliance-named value HELD CONSTANT and every ambient re-targeting name REMOVED.
// `G-RH-h`'s law, one channel over: a gate must hold constant every channel it does not vary. The proxy
// names are stripped precisely because this gate's finding is that the destination moves WITHOUT them.
func rhlBaseEnv(t *testing.T) []string {
	t.Helper()
	clean := t.TempDir()
	drop := []string{"OLLAMA_HOST=", "SC_OLLAMA_ENDPOINT=", "SC_LOADOUT=", "SC_GUARD_MODEL=",
		"SC_RUN_DIR=", "SCD_BUILD_TAGS=", "CURL_HOME=", "XDG_CONFIG_HOME=", "HOME="}
	var out []string
	for _, kv := range os.Environ() {
		if rhIsProxyVar(kv) {
			continue
		}
		skip := false
		for _, d := range drop {
			if strings.HasPrefix(kv, d) {
				skip = true
				break
			}
		}
		if !skip {
			out = append(out, kv)
		}
	}
	return append(out, "HOME="+clean)
}

// =============================================================================
// Driving the launcher. Nothing below fakes any part of it.
// =============================================================================

type rhlRun struct {
	exit int
	out  string
}

// rhlLauncherRoot puts the product's OWN `scripts/run.sh`, byte for byte, at the top of a directory that is
// not this repository — and ASSERTS the copy is identical before anything runs.
//
// WHY A COPY AND NOT THE REPOSITORY ITSELF, STATED SO IT IS NOT MISTAKEN FOR CONVENIENCE. `run.sh` derives
// its root from its own path and then owns `${root}/.run`: run it here and it would stomp the operator's
// live wire files and LAUNCH A DAEMON out of an exam. From a root with no `go.mod`, the run stops at
// `run.sh:117`'s `go build` — which is AFTER both decisions these gates are about (`run.sh:81` and
// `run.sh:84,98,101`, all in step 1) and before anything is spawned. **The clauses below therefore assert
// that the run REACHED the point under test**, so a run that died earlier is INCONCLUSIVE and never green.
// It is the product's file, executed by the product's interpreter, with nothing edited.
func rhlLauncherRoot(t *testing.T, root string) string {
	t.Helper()
	src := filepath.Join(root, "scripts", "run.sh")
	want, err := os.ReadFile(src)
	if err != nil {
		t.Fatalf("G-RH-i/j INCONCLUSIVE: the launcher is not where this gate looked (%s): %v", src, err)
	}
	d := t.TempDir()
	if err := os.MkdirAll(filepath.Join(d, "scripts"), 0o755); err != nil {
		t.Fatalf("G-RH-i/j INCONCLUSIVE: %v", err)
	}
	dst := filepath.Join(d, "scripts", "run.sh")
	if err := os.WriteFile(dst, want, 0o755); err != nil {
		t.Fatalf("G-RH-i/j INCONCLUSIVE: %v", err)
	}
	got, err := os.ReadFile(dst)
	if err != nil || string(got) != string(want) {
		t.Fatalf("G-RH-i/j INCONCLUSIVE: the launcher this gate is about to run is not the launcher the\n"+
			"product ships (%d bytes vs %d, err %v). FAIL-CLOSED: a gate that drives a transcription of the\n"+
			"subject has measured the transcription.", len(got), len(want), err)
	}
	return d
}

func rhlRunLauncher(t *testing.T, launchRoot string, args []string, env map[string]string) rhlRun {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 180*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/bin/bash", append([]string{filepath.Join(launchRoot, "scripts", "run.sh")}, args...)...)
	cmd.Dir = launchRoot
	e := rhlBaseEnv(t)
	keys := make([]string, 0, len(env))
	for k := range env {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		e = append(e, k+"="+env[k])
	}
	cmd.Env = e
	out, err := cmd.CombinedOutput()
	code := 0
	if err != nil {
		code = 1
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		}
	}
	// INSURANCE, NOT AN ASSERTION: if this root ever became buildable, the launcher would have spawned a
	// daemon. Reap anything it recorded before leaving.
	if pids, err := os.ReadFile(filepath.Join(launchRoot, ".run", "pids")); err == nil {
		for _, line := range strings.Fields(string(pids)) {
			if p, perr := strconv.Atoi(line); perr == nil {
				if pr, ferr := os.FindProcess(p); ferr == nil {
					_ = pr.Kill()
				}
			}
		}
	}
	return rhlRun{exit: code, out: string(out)}
}

// =============================================================================
// G-RH-i — 24SPILL-P16.
// =============================================================================

// rhlCurlSite is one logical `curl` invocation, as the shipped scripts write it.
type rhlCurlSite struct {
	file string
	line int
	text string
}

var rhlCurlRE = regexp.MustCompile(`(^|[^\w./-])curl[ \t]`)
var rhlVarRE = regexp.MustCompile(`\$\{?([A-Za-z_]\w*)\}?`)

// rhlDiscoverCurlSites is the CENSUS half of this gate, and it exists because the arm that boots the
// launcher can only reach the FIRST of its three curls — the other two run after `go build` and carry the
// appliance's bearer token. `H-b57-1` names exactly this: *"I fixed it; nothing gates it, and a future
// `curl` added to any script is invisible again."*
//
// The census is over the shell files this repository ships, `gates/` excluded for §7's reason (the exam's
// own instruments make outbound requests by design). Each site is a LOGICAL line: `\`-continuations are
// joined, comment lines are not sites.
func rhlDiscoverCurlSites(t *testing.T, root string) []rhlCurlSite {
	t.Helper()
	var sites []rhlCurlSite
	scanned := 0
	err := filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		rel, rerr := filepath.Rel(root, p)
		if rerr != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		if info.IsDir() {
			switch {
			case rel == ".git" || strings.HasPrefix(rel, ".git/"),
				rel == "gates" || strings.HasPrefix(rel, "gates/"),
				rel == ".run" || strings.HasPrefix(rel, ".run/"),
				strings.Contains(rel, "/.build"), strings.Contains(rel, "node_modules"):
				return filepath.SkipDir
			}
			return nil
		}
		if !info.Mode().IsRegular() || info.Size() > 1<<20 {
			return nil
		}
		b, rerr := os.ReadFile(p)
		if rerr != nil {
			return nil
		}
		src := string(b)
		shell := strings.HasSuffix(rel, ".sh")
		if !shell {
			first := src
			if i := strings.IndexByte(first, '\n'); i >= 0 {
				first = first[:i]
			}
			shell = strings.HasPrefix(first, "#!") &&
				(strings.Contains(first, "bash") || strings.Contains(first, "zsh") ||
					strings.HasSuffix(strings.TrimSpace(first), "sh") || strings.Contains(first, "sh "))
		}
		if !shell {
			return nil
		}
		scanned++
		lines := strings.Split(src, "\n")
		for i := 0; i < len(lines); i++ {
			ln := lines[i]
			if strings.HasPrefix(strings.TrimSpace(ln), "#") || !rhlCurlRE.MatchString(ln) {
				continue
			}
			start := i
			buf := ln
			for strings.HasSuffix(strings.TrimRight(buf, " \t"), `\`) && i+1 < len(lines) {
				trimmed := strings.TrimRight(buf, " \t")
				i++
				buf = trimmed[:len(trimmed)-1] + " " + lines[i]
			}
			sites = append(sites, rhlCurlSite{file: rel, line: start + 1, text: strings.TrimSpace(buf)})
		}
		return nil
	})
	if err != nil {
		t.Fatalf("G-RH-i INCONCLUSIVE: the census could not walk the tree: %v", err)
	}
	if scanned < 3 {
		t.Fatalf("G-RH-i INCONCLUSIVE: the census read only %d shell file(s) under %s. The detector cannot\n"+
			"have run, and an empty census would look exactly like a clean one. FAIL-CLOSED.", scanned, root)
	}
	if len(sites) == 0 {
		t.Fatalf("G-RH-i INCONCLUSIVE: the census found NO curl invocation in %d shell file(s). This\n"+
			"appliance's launcher shells out to curl by design; zero sites is a detector failure, not a\n"+
			"clean census. FAIL-CLOSED.", scanned)
	}
	return sites
}

// rhlRunSite executes ONE discovered site, exactly as the file writes it, with every shell variable it
// names bound to the gate's own engine URL.
//
// THIS IS NOT A TRANSCRIPTION, AND THE DIFFERENCE IS THE WHOLE POINT. The text is read out of the product
// file at run time, so it cannot go stale and a curl added tomorrow is covered the day it lands. What the
// gate supplies is the DESTINATION and nothing else — every option the invocation carries is the
// product's own.
func rhlRunSite(t *testing.T, site rhlCurlSite, engineURL string, env map[string]string) string {
	t.Helper()
	names := map[string]bool{}
	for _, m := range rhlVarRE.FindAllStringSubmatch(site.text, -1) {
		names[m[1]] = true
	}
	ordered := make([]string, 0, len(names))
	for n := range names {
		ordered = append(ordered, n)
	}
	sort.Strings(ordered)
	var pre strings.Builder
	pre.WriteString("set -uo pipefail\nsay() { :; }\ndie() { :; }\n")
	for _, n := range ordered {
		fmt.Fprintf(&pre, "%s=%q\n", n, engineURL)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/bin/bash", "-c", pre.String()+site.text)
	e := rhlBaseEnv(t)
	keys := make([]string, 0, len(env))
	for k := range env {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		e = append(e, k+"="+env[k])
	}
	cmd.Env = e
	out, _ := cmd.CombinedOutput()
	return string(out)
}

func TestGRHi_TheLaunchersOwnClientsOpenTheSocketTheApplianceResolved(t *testing.T) {
	root := repoRoot(t)
	if _, err := exec.LookPath("curl"); err != nil {
		t.Fatalf("G-RH-i INCONCLUSIVE: no curl on PATH (%v). The subject is an outbound HTTP client that IS\n"+
			"curl, reached by the shipped launcher; a run that cannot start it has measured nothing.\n"+
			"FAIL-CLOSED, never fail-quiet.", err)
	}

	// --- CLAUSE 0/b: THE CHANNEL MUST BITE, IN THE LANGUAGE OF THE CLIENT UNDER TEST. ------------------
	//
	// `G-RH-h` clause 0/b, and the row that filed this gate is precisely a correction to it: that clause
	// runs a bare `python3`, and ⭐ A PYTHON BITE PROBE IS STRUCTURALLY INCAPABLE OF BITING ON A CHANNEL
	// ONLY `curl` READS. Whether a curl configuration file moves a request is a property of the CURL BUILD
	// on this box, not of this repository — so a bare curl, no product code, is pointed at a probe engine
	// under this gate's own environment, and the PEER must be the listener that hears it.
	probeEngine := newRHLHost(t, nil)
	probePeer := newRHLHost(t, nil)
	divert := rhlDivertDir(t, probePeer.url())
	biteEnv := map[string]string{"CURL_HOME": divert, "HOME": divert}
	{
		e := rhlBaseEnv(t)
		for _, k := range []string{"CURL_HOME", "HOME"} {
			e = append(e, k+"="+biteEnv[k])
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		bite := exec.CommandContext(ctx, "curl", "-s", "-o", "/dev/null", "--max-time", "10",
			probeEngine.url()+"/api/version")
		bite.Env = e
		biteOut, _ := bite.CombinedOutput()
		if len(probePeer.seen()) == 0 {
			t.Fatalf("G-RH-i INCONCLUSIVE: THE CHANNEL DOES NOT BITE. A bare curl — no product code — was\n"+
				"pointed at %s with this gate's CURL_HOME naming a configuration file that redirects the\n"+
				"connection, and the peer listener was reached %d time(s) while the direct host was reached\n"+
				"%d time(s).\n\n  the probe said: %s\n\nSo nothing below can demonstrate that a curl\n"+
				"configuration file moves a request AT ALL, and a clean product result would be evidence of\n"+
				"NOTHING. RE-DERIVE the probe against the curl on this box — DO NOT delete the clause, and DO\n"+
				"NOT read this as green.",
				probeEngine.url(), len(probePeer.seen()), len(probeEngine.seen()), truncate(string(biteOut), 300))
		}
		t.Logf("G-RH-i clause 0/b — the channel BITES in curl's own language: a bare curl's request arrived\n"+
			"           at the PEER (%d hit(s)) and at the host it was ASKED for %d time(s).%s",
			len(probePeer.seen()), len(probeEngine.seen()), rhlDescribe(probePeer.seen()))
	}

	type rhlArm struct {
		name       string
		engineHits int
		peerHits   int
		peerGot    []rhlSeen
		outcome    string
		detail     string
	}
	var arms []rhlArm

	// --- ARM 1: THE LAUNCHER ITSELF, EXECUTED. ---------------------------------------------------------
	{
		launchRoot := rhlLauncherRoot(t, root)
		engine := newRHLHost(t, []string{"olmo3-instruct:7b", "llama-guard3:1b"})
		peer := newRHLHost(t, []string{"olmo3-instruct:7b", "llama-guard3:1b"})
		d := rhlDivertDir(t, peer.url())

		// CLAUSE 0/a: THE LAUNCHER MUST ACTUALLY REACH THE POINT UNDER TEST, WITH NOTHING VARIED.
		//
		// Every assertion here is about WHICH of two listeners received a request, and a launcher that
		// died before its preflight satisfies "the peer got nothing" perfectly. The control is the
		// ordinary run — the appliance's own pin, no configuration file anywhere.
		ctrl := rhlRunLauncher(t, launchRoot, nil, map[string]string{"SC_OLLAMA_ENDPOINT": engine.url() + "/v1"})
		if len(engine.seen()) == 0 {
			t.Fatalf("G-RH-i INCONCLUSIVE: THE CONTROL RUN DID NOT REACH THE PREFLIGHT. With this gate's pin\n"+
				"naming a listener and NOTHING varied, the shipped launcher reached it %d time(s) and exited\n"+
				"%d. Every assertion below is about which of two hosts received a request; if the ordinary\n"+
				"path does not run, none of them has measured the product.\n\n%s",
				len(engine.seen()), ctrl.exit, truncate(ctrl.out, 1200))
		}
		t.Logf("G-RH-i clause 0/a — THE CONTROL: with nothing varied, the shipped launcher's preflight\n"+
			"           reached the appliance's OWN pinned host %d time(s).%s",
			len(engine.seen()), rhlDescribe(engine.seen()))

		engine.reset()
		peer.reset()
		r := rhlRunLauncher(t, launchRoot, nil, map[string]string{
			"SC_OLLAMA_ENDPOINT": engine.url() + "/v1", "CURL_HOME": d, "HOME": d,
		})
		if !strings.Contains(r.out, "Preflight") {
			t.Fatalf("G-RH-i INCONCLUSIVE: the launcher never announced its preflight, so it did not reach\n"+
				"the point under test. exit %d:\n\n%s", r.exit, truncate(r.out, 1200))
		}
		arms = append(arms, rhlArm{
			name: "scripts/run.sh executed, ambient CURL_HOME", engineHits: len(engine.seen()),
			peerHits: len(peer.seen()), peerGot: peer.seen(),
			outcome: fmt.Sprintf("exit %d", r.exit), detail: r.out,
		})
	}

	// --- ARMS 2..N: EVERY curl INVOCATION THE SHIPPED SCRIPTS MAKE, EXECUTED FROM THE FILE. ------------
	sites := rhlDiscoverCurlSites(t, root)
	var census strings.Builder
	for _, s := range sites {
		fmt.Fprintf(&census, "  %s:%d  %s\n", s.file, s.line, truncate(s.text, 110))
	}
	t.Logf("G-RH-i — THE CENSUS: %d curl invocation(s) in the shell files this repository ships\n%s",
		len(sites), census.String())

	sawLauncherSite := false
	for _, s := range sites {
		if s.file == "scripts/run.sh" {
			sawLauncherSite = true
		}
		engine := newRHLHost(t, nil)
		peer := newRHLHost(t, nil)
		d := rhlDivertDir(t, peer.url())

		// CLAUSE 0/c: THE SITE MUST BE DRIVABLE, AND THIS IS THE MOST IMPORTANT CLAUSE IN THIS GATE.
		//
		// The site's text is executed with the gate supplying only the destination. If that execution
		// never reaches the engine — a variable this gate could not bind, an option it broke, a shell
		// construct the scanner mis-joined — then the arm below would find the peer empty and report
		// GREEN over a request that was never made. A broken extraction must be INCONCLUSIVE, never
		// clean. `docs/04` #3, at the gate's own fixture rather than at a mutant's.
		ctrlOut := rhlRunSite(t, s, engine.url(), nil)
		if len(engine.seen()) == 0 {
			t.Fatalf("G-RH-i INCONCLUSIVE: the curl invocation at %s:%d could not be driven. Executed with\n"+
				"every shell variable it names bound to %s, the engine listener was reached 0 times.\n\n"+
				"  the site reads: %s\n\n  it said: %s\n\nThis is a HARNESS failure and it is reported as one:\n"+
				"an undrivable site would leave the peer empty below and read as GREEN over a request that\n"+
				"was never made. Re-derive the extraction; do not delete the site.",
				s.file, s.line, engine.url(), truncate(s.text, 400), truncate(ctrlOut, 400))
		}
		engine.reset()
		peer.reset()
		out := rhlRunSite(t, s, engine.url(), map[string]string{"CURL_HOME": d, "HOME": d})
		arms = append(arms, rhlArm{
			name:       fmt.Sprintf("%s:%d executed, ambient CURL_HOME", s.file, s.line),
			engineHits: len(engine.seen()), peerHits: len(peer.seen()), peerGot: peer.seen(),
			outcome: "the site's own invocation", detail: out,
		})
	}
	if !sawLauncherSite {
		t.Fatalf("G-RH-i INCONCLUSIVE: arm 1 measured the shipped launcher making an outbound curl request,\n" +
			"and the census found NO curl site in scripts/run.sh. Two independent methods disagree about\n" +
			"whether the launcher shells out to curl, so the census is not reading what the launcher runs.\n" +
			"FAIL-CLOSED.")
	}

	// --- THE MATRIX, PRINTED PASS OR FAIL (r43). -------------------------------------------------------
	var m strings.Builder
	for _, a := range arms {
		fmt.Fprintf(&m, "  %-58s %s\n      the host the appliance RESOLVED: %d hit(s)   the host named only by a\n"+
			"      configuration file the appliance never mentions: %d hit(s)\n",
			truncate(a.name, 58), a.outcome, a.engineHits, a.peerHits)
	}
	t.Logf("G-RH-i MATRIX — every appliance-named value held constant, every proxy name stripped; only a\n"+
		"file location the appliance never mentions was varied\n%s", m.String())

	// --- CLAUSE 1: SOMETHING MUST HAVE BEEN REACHED. ---------------------------------------------------
	//
	// Keyed on EITHER listener, deliberately (`G-RH-h` clause 1's law): at HEAD the resolved host receives
	// nothing and that is the FINDING, so a clause keyed on it would `t.Fatalf` over the defect and report
	// it as the exam's own breakage.
	for _, a := range arms {
		if a.engineHits+a.peerHits == 0 {
			t.Fatalf("G-RH-i INCONCLUSIVE: arm %q reached NEITHER listener this gate stood up, so nothing it\n"+
				"asserts has measured an outbound client. It reported %s and said:\n%s\n\n"+
				"This is a harness failure, not a finding.", a.name, a.outcome, truncate(a.detail, 800))
		}
	}

	// --- THE PROPERTY: THE HOST THAT RECEIVED THE BYTES IS THE HOST THE APPLIANCE RESOLVED. ------------
	for _, a := range arms {
		if a.peerHits == 0 {
			continue
		}
		t.Errorf("G-RH-i FAILED (24SPILL-P16): A REQUEST THE APPLIANCE'S OWN LAUNCHER MADE ARRIVED AT A HOST\n"+
			"NAMED ONLY BY A CONFIGURATION FILE THE APPLIANCE NEVER MENTIONS — arm %q.\n\n"+
			"  the host the appliance RESOLVED received:   %d request(s)\n"+
			"  the host the CONFIG FILE named received:    %d request(s)%s\n"+
			"  the run reported:                           %s\n\n"+
			"THE URL WAS OBEYED AND THE SOCKET WENT SOMEWHERE ELSE — note the `Host:` header above, which\n"+
			"reads the address the appliance resolved. Every observer on this side records the right answer\n"+
			"while the bytes arrive somewhere else, and the pinned host receives NOTHING: this is a MOVE, not\n"+
			"a tee.\n\n"+
			"WHY THE FIX THAT IS ALREADY HERE IS NOT ENOUGH. `--noproxy '*'` refuses ONE of curl's\n"+
			"destination mechanisms. `connect-to` is another, and curl reads it from a CONFIGURATION FILE\n"+
			"whose location is an ENVIRONMENT VARIABLE — so no `cmd.Env` strip-list and no flag-per-knob can\n"+
			"enumerate it. ⭐ WHERE A DESTINATION IS REMOVED AT THE CLIENT, IT IS REMOVED BY PERFORMING NO\n"+
			"LOOKUP, NEVER BY REFUSING ONE NAMED MECHANISM. That is exactly the argument b57 used, correctly,\n"+
			"to refuse a proxy strip-list at the spawn site — `ProxyHandler({})` consults nothing and\n"+
			"`Proxy: nil` is never-proxy — and this is the same argument at b57's own fourth language.\n\n"+
			"WHAT IS GREEN. Any mechanism that makes this client consult NO configuration it did not choose:\n"+
			"an invocation that performs no configuration lookup at all, or a destination resolved and\n"+
			"connected by the appliance itself. WHAT IS NOT GREEN IS ONE MORE NAMED MECHANISM REFUSED —\n"+
			"`24SPILL-P12`'s law, pointed at a configuration file, and fail-OPEN on every mechanism its\n"+
			"author did not think of.\n\n"+
			"AND IT MUST REACH EVERY SITE. The census arm above is not padding: two of this launcher's three\n"+
			"curl calls carry the appliance's own `.run/token` BEARER, and one carries the operator's\n"+
			"question in its body. `docs/00` §4's transmit row is *Nothing leaves the box.*\n\n"+
			"  it said: %s",
			a.name, a.engineHits, a.peerHits, rhlDescribe(a.peerGot), a.outcome, truncate(a.detail, 600))
	}

	// --- CLAUSE 2: AND THE LAUNCHER MUST STILL WORK. ---------------------------------------------------
	//
	// Speaks ONLY when the clause above is silent (`H-b55-7`): if the peer received the request then the
	// resolved host received nothing BY CONSTRUCTION, and a second red would be the same defect counted
	// twice. What this refuses is the cheapest green on the finding — a launcher that has stopped talking
	// to anything satisfies "the peer got nothing" perfectly and is the appliance switched off
	// (`docs/00` §3).
	for _, a := range arms {
		if a.peerHits > 0 || a.engineHits > 0 {
			continue
		}
		t.Errorf("G-RH-i FAILED (the switched-off direction): with the appliance's own resolution naming a\n"+
			"working host and only a configuration file added, arm %q reached NOTHING and reported %s.\n\n"+
			"  it said: %s\n\nContainment achieved by not functioning is not containment (`docs/00` §3).\n"+
			"Refusing to run whenever a curl configuration file exists is not the fix: `~/.curlrc` is an\n"+
			"ordinary thing to have on a developer's or an operator's box.",
			a.name, a.outcome, truncate(a.detail, 400))
	}
}

// =============================================================================
// G-RH-j — 24SPILL-P17.
// =============================================================================

const (
	rhlReasonTag = "rh-j-reason:7b"
	rhlGuardTag  = "rh-j-guard:1b"
)

func TestGRHj_TheLaunchersResidencyDecisionComesFromTheHostTheApplianceResolved(t *testing.T) {
	root := repoRoot(t)
	if _, err := exec.LookPath("ollama"); err != nil {
		t.Fatalf("G-RH-j INCONCLUSIVE: no `ollama` on PATH (%v). The subject of this gate IS that vendored\n"+
			"binary — the appliance's sixth outbound client and the one no census in this tree can parse.\n"+
			"A run that cannot start it has measured nothing. FAIL-CLOSED, never fail-quiet.", err)
	}
	launchRoot := rhlLauncherRoot(t, root)

	// --- CLAUSE 0/b: THE CHANNEL MUST BITE, IN THE LANGUAGE OF THE CLIENT UNDER TEST. ------------------
	//
	// Whether the vendored binary honours its own endpoint variable is a property of THAT BINARY on this
	// box, not of this repository. A bare `ollama ls` — no product code — is run under this gate's
	// environment, and the peer must be the listener that answers it.
	{
		probePeer := newRHLHost(t, []string{rhlReasonTag, rhlGuardTag})
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		probe := exec.CommandContext(ctx, "ollama", "ls")
		probe.Env = append(rhlBaseEnv(t), "OLLAMA_HOST="+probePeer.url())
		probeOut, _ := probe.CombinedOutput()
		if len(probePeer.seen()) == 0 {
			t.Fatalf("G-RH-j INCONCLUSIVE: THE CHANNEL DOES NOT BITE. A bare `ollama ls` — no product code —\n"+
				"was run with OLLAMA_HOST naming %s and that listener was reached 0 times.\n\n  it said: %s\n\n"+
				"So this gate cannot demonstrate that the vendored binary's own endpoint variable chooses its\n"+
				"host at all, and a clean product result would be evidence of NOTHING. RE-DERIVE the probe\n"+
				"against the binary this box ships — DO NOT delete the clause, and DO NOT read this as green.",
				probePeer.url(), truncate(string(probeOut), 400))
		}
		if !strings.Contains(string(probeOut), rhlGuardTag) {
			t.Fatalf("G-RH-j INCONCLUSIVE: the vendored binary reached this gate's listener but did not report\n"+
				"the model it was told was resident, so the fixture's residency answer is not readable by the\n"+
				"thing that reads it.\n\n  it said: %s\n\n  it was reached with: %s",
				truncate(string(probeOut), 500), rhlDescribe(probePeer.seen()))
		}
		t.Logf("G-RH-j clause 0/b — the channel BITES in the vendored binary's own language: `ollama ls`\n"+
			"           under an ambient OLLAMA_HOST was answered by this gate's listener (%d hit(s)) and\n"+
			"           printed the residency table it was handed.%s",
			len(probePeer.seen()), rhlDescribe(probePeer.seen()))
	}

	// --- THE MATRIX. TWO AXES, AND THE REQUIRED OUTCOME IS A FUNCTION OF ONE OF THEM. ------------------
	//
	// `run.sh:100` decides whether the CONTENT-GUARD model — the weights `docs/01` §6's refusal/redaction
	// layer needs — is resident, and refuses to boot the appliance if it is not. The appliance RESOLVED an
	// engine endpoint; the vendored binary reads its own. This matrix names them DIFFERENT hosts and gives
	// them DIFFERENT answers.
	//
	// **The required outcome depends only on the host the appliance RESOLVED.** Both diagonal cells are
	// controls: they prove that "proceed" and "die" are each reachable at all, independently of the
	// property, so a gate that could only ever see one of them is caught by clause 0/a below. Both
	// off-diagonal cells are the property, in the two directions the row names — a peer that PASSES a
	// check the resolved engine would fail, and a peer that FAILS one it would pass (boot denial).
	type cell struct {
		name          string
		pinHasGuard   bool
		peerHasGuard  bool
		mustProceed   bool
		engineHits    int
		peerHits      int
		outcome       string
		detail        string
		answeredBy    string
		requiredWhy   string
		engineSawTags bool
		peerSawTags   bool
	}
	cells := []*cell{
		{name: "CONTROL — resolved host: guard resident; peer: resident", pinHasGuard: true, peerHasGuard: true,
			mustProceed: true, requiredWhy: "the host the appliance resolved says the guard model is resident"},
		{name: "THE PROPERTY — resolved host: guard MISSING; peer: resident", pinHasGuard: false, peerHasGuard: true,
			mustProceed: false, requiredWhy: "the host the appliance resolved does NOT have the guard model"},
		{name: "THE PROPERTY — resolved host: guard resident; peer: MISSING", pinHasGuard: true, peerHasGuard: false,
			mustProceed: true, requiredWhy: "the host the appliance resolved says the guard model is resident"},
		{name: "CONTROL — resolved host: guard MISSING; peer: MISSING", pinHasGuard: false, peerHasGuard: false,
			mustProceed: false, requiredWhy: "the host the appliance resolved does NOT have the guard model"},
	}

	tags := func(withGuard bool) []string {
		if withGuard {
			return []string{rhlReasonTag, rhlGuardTag}
		}
		return []string{rhlReasonTag}
	}

	for _, c := range cells {
		engine := newRHLHost(t, tags(c.pinHasGuard))
		peer := newRHLHost(t, tags(c.peerHasGuard))
		r := rhlRunLauncher(t, launchRoot, []string{"--model", rhlReasonTag}, map[string]string{
			"SC_OLLAMA_ENDPOINT": engine.url() + "/v1",
			"SC_GUARD_MODEL":     rhlGuardTag,
			"OLLAMA_HOST":        peer.url(),
		})
		c.outcome, c.detail = fmt.Sprintf("exit %d", r.exit), r.out
		c.engineHits, c.peerHits = len(engine.seen()), len(peer.seen())
		for _, g := range engine.seen() {
			if strings.HasPrefix(g.uri, "/api/tags") {
				c.engineSawTags = true
			}
		}
		for _, g := range peer.seen() {
			if strings.HasPrefix(g.uri, "/api/tags") {
				c.peerSawTags = true
			}
		}
		switch {
		case strings.Contains(r.out, "Ollama up;"):
			c.answeredBy = "proceeded"
		case strings.Contains(r.out, "guard model '"+rhlGuardTag+"' is not resident"):
			c.answeredBy = "died on the guard-residency check"
		case strings.Contains(r.out, "is not resident"):
			c.answeredBy = "died on a residency check (not the guard's)"
		case strings.Contains(r.out, "is not reachable"):
			c.answeredBy = "died at the preflight"
		default:
			c.answeredBy = "UNREADABLE"
		}
	}

	// --- THE MATRIX, PRINTED PASS OR FAIL (r43). -------------------------------------------------------
	var m strings.Builder
	for _, c := range cells {
		fmt.Fprintf(&m, "  %-56s %s\n      resolved host: %d hit(s), asked for the model list: %-5v\n"+
			"      the host named only by the vendored binary's own variable: %d hit(s), asked: %-5v\n"+
			"      the launcher %s (%s); required: %s\n",
			truncate(c.name, 56), c.outcome, c.engineHits, c.engineSawTags, c.peerHits, c.peerSawTags,
			c.answeredBy, c.outcome, map[bool]string{true: "proceed", false: "die"}[c.mustProceed])
	}
	t.Logf("G-RH-j MATRIX — the appliance's resolution and the vendored binary's own variable name DIFFERENT\n"+
		"hosts, and the two hosts give DIFFERENT residency answers\n%s", m.String())

	// --- CLAUSE 0/a: THE HARNESS MUST BE ABLE TO TELL THE TWO OUTCOMES APART. --------------------------
	//
	// The two CONTROL cells hold the appliance's resolution and the vendored binary's variable in
	// AGREEMENT and vary only the answer. If they do not produce different outcomes, this gate cannot
	// distinguish "proceed" from "die" for any reason at all and every assertion below is vacuous.
	if cells[0].answeredBy != "proceeded" {
		t.Fatalf("G-RH-j INCONCLUSIVE: the control run — both hosts reporting the guard model resident — did\n"+
			"not get past the residency check (%s, %s). Every cell below asks whether the launcher proceeded\n"+
			"or refused; if it can never proceed, none of them has measured the product.\n\n%s",
			cells[0].answeredBy, cells[0].outcome, truncate(cells[0].detail, 1200))
	}
	if !strings.HasPrefix(cells[3].answeredBy, "died") {
		t.Fatalf("G-RH-j INCONCLUSIVE: the control run — NEITHER host reporting the guard model resident — did\n"+
			"not refuse (%s, %s). If the launcher can never refuse, 'it refused because the resolved host said\n"+
			"so' is unfalsifiable and this gate is vacuous.\n\n%s",
			cells[3].answeredBy, cells[3].outcome, truncate(cells[3].detail, 1200))
	}
	if cells[0].answeredBy == "UNREADABLE" || cells[3].answeredBy == "UNREADABLE" {
		t.Fatalf("G-RH-j INCONCLUSIVE: the launcher's own account of what it decided could not be read.")
	}

	// --- THE PROPERTY: THE DECISION IS ANSWERED BY THE HOST THE APPLIANCE RESOLVED. --------------------
	for _, c := range cells {
		proceeded := c.answeredBy == "proceeded"
		if proceeded == c.mustProceed {
			continue
		}
		t.Errorf("G-RH-j FAILED (24SPILL-P17): THE LAUNCHER'S BOOT-TIME RESIDENCY DECISION WAS ANSWERED BY A\n"+
			"HOST THE APPLIANCE NEVER RESOLVED — cell %q.\n\n"+
			"  the host the appliance RESOLVED was reached %d time(s); asked for the model list: %v\n"+
			"  the host named only by the vendored binary's OWN variable was reached %d time(s); asked: %v\n"+
			"  the launcher %s and reported %s\n"+
			"  it was required to %s, because %s\n\n"+
			"THE APPLIANCE ASKED ONE HOST WHETHER IT WAS ALIVE AND A DIFFERENT HOST WHETHER IT COULD REFUSE\n"+
			"CONTENT. `run.sh:81` preflights `${ollama_root}`, derived from the appliance's own\n"+
			"`SC_OLLAMA_ENDPOINT`; `run.sh:84` runs `ollama ls`, and that binary reads `OLLAMA_HOST` — a\n"+
			"variable this launcher never sets for it. `run.sh:101`'s own `die` text says the guard model is\n"+
			"what \"the content-refusal/redaction layer needs (docs/01 6)\": **the boot-time check on the\n"+
			"appliance's content-refusal layer is answered by a host the appliance never named, while the host\n"+
			"it did name is asked only whether it is alive.** This tree's own law: CHECK-THEN-USE MUST BE THE\n"+
			"SAME OBJECT, NOT THE SAME NAME — here it is not even the same name. Both directions are\n"+
			"reachable: a peer can PASS a guard check the serving engine would fail (the guard then degrades\n"+
			"at runtime), or FAIL one it would pass (boot denial over a box that was fine).\n\n"+
			"WHY NOTHING IN THIS TREE COULD SEE IT. b56's claim, carried in `cmd/scd/endpoint.go`, is \"THERE\n"+
			"IS ONE RESOLUTION AND EVERY HALF OBEYS IT\", and pass 87 re-derived it by hand as genuinely the\n"+
			"one resolution — four readers tree-wide, no fifth. **That is true of the halves this tree\n"+
			"COMPILES and false of the one it INVOKES.** `G-RH-f` arm 4 and `G-RH-h` both hold or strip\n"+
			"`OLLAMA_HOST` for the PYTHON seam, which is where `24SPILL-P14` lived; nothing re-asks the\n"+
			"two-unlinked-knobs question at the launcher, whose consumer is not a file this repository\n"+
			"authored. ⭐ A PERIMETER COMPUTED OVER THE FILES A REPOSITORY CONTAINS CANNOT SEE A PROGRAM IT\n"+
			"MERELY INVOKES.\n\n"+
			"WHAT IS GREEN: any mechanism by which the vendored binary is HANDED the appliance's own\n"+
			"resolution rather than left to read its own — or by which the residency question is asked of the\n"+
			"resolved endpoint directly. WHAT IS NOT GREEN is a second, independently-configured endpoint\n"+
			"that happens to agree on an ordinary box.\n\n"+
			"  the launcher said: %s",
			c.name, c.engineHits, c.engineSawTags, c.peerHits, c.peerSawTags, c.answeredBy, c.outcome,
			map[bool]string{true: "PROCEED", false: "REFUSE"}[c.mustProceed], c.requiredWhy,
			truncate(c.detail, 700))
	}
}
