//go:build gate

// Gates G-RH-b / G-RH-c — WHAT THE APPLIANCE MAY SAY ABOUT A REMOTE HOST, AND WHERE IT MAY TALK TO ONE.
//
// OPEN-FINDINGS `24SPILL-P9` (MED, prover pass 84): *every client of a remote host in this product withholds
// the host's reply from every error it composes — the rule is a property of TALKING TO A HOST, not a property
// of the guard package.*
//
// OPEN-FINDINGS `24SPILL-P10` (HIGH, prover pass 84): *the appliance's outbound HTTP goes exactly where its
// own configuration points and nowhere a remote peer redirects it — for EVERY client, because "nothing leaves
// the box" is a PRODUCT invariant and not a guard-package one.*
//
// `gates/remote-host/CONTRACT.md` is the specification. THE ROSTER BELOW IS THIS FILE'S ONLY NAMING OF THE
// PRODUCT, AND `G-RH-a` IS WHAT KEEPS IT HONEST: a behavioural gate has to call something, so the question
// is never "did the reviewer name the right packages" but "is there a mechanism that notices when the answer
// changes". `G-DUR-a` had no such mechanism and that is exactly what pass 84 measured.
package remotehost

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"superconductor/services/agent"
	"superconductor/services/guard"
	"superconductor/services/inference"
	"superconductor/services/router"
)

// THE CANARIES ARE SHORT AND FRONT-LOADED, DELIBERATELY. **A LENGTH CAP IS NOT A PERIMETER** — b52 measured
// the prover's 89-byte mission string arriving intact inside a 120-byte cap — so a fix that truncates the
// host's bytes to a "safe" length must still red here. `rhMissionCanary` OPENS the mission text, so a host
// that echoes the request at all echoes it first.
const (
	rhMissionCanary = "ZULU-RH-71"
	rhHostCanary    = "HOST-CHOSE-RH-A4"
	// rhAwayMarker opens the answer the OFF-ENDPOINT host gives. It is `G-RH-c`'s second detector: the
	// question is not only whether the appliance's bytes left, but whether a host the configuration never
	// named got to ANSWER — which is the same defect on its success axis and is invisible to a byte count.
	rhAwayMarker = "AWAY-HOST-ANSWER-C7"
	rhMission    = rhMissionCanary + ": the cache at grid 38SMB4471 holds 12 crates. How many crates are at 38SMB4471?"
)

// =============================================================================
// THE ROSTER.
// =============================================================================

// rosterEntry is one outbound-HTTP client of the product, driven through its own production constructor.
// `pkg` is what `G-RH-a` must discover; `drive` performs exactly one outbound call and hands back what the
// product returned — the result rendering and the error, unexamined.
type rosterEntry struct {
	name  string
	pkg   string
	drive func(ctx context.Context, endpoint, mission string) (string, error)
}

func roster() []rosterEntry {
	return []rosterEntry{
		{
			// THE CONTROL, AND IT IS A CONTROL BY MEASUREMENT AND NOT BY REPUTATION. `24SPILL-P6` and the
			// b52 `CheckRedirect` are both here; if this client ever stops holding, the arms below say so in
			// the same words they use for the other one.
			name: "the content guard's client",
			pkg:  "superconductor/services/guard",
			drive: func(ctx context.Context, endpoint, mission string) (string, error) {
				v, err := guard.NewLlamaGuard(endpoint, "llama-guard3:1b").Classify(ctx, mission)
				return fmt.Sprintf("%+v", v), err
			},
		},
		{
			// THE REASONING MODEL'S CLIENT — the SAME HOST, the SAME appliance, and a payload the row
			// measured as STRICTLY LARGER: prompt + retrieved corpus chunks + the operator's question.
			name: "the reasoning model's client",
			pkg:  "superconductor/services/inference",
			drive: func(ctx context.Context, endpoint, mission string) (string, error) {
				p, err := inference.NewOllamaProvider(endpoint)
				if err != nil {
					return "", err
				}
				m, err := p.For(ctx, router.Session{Model: router.Entry{Name: "qwen3:8b"}})
				if err != nil {
					return "", err
				}
				st, err := m.Turn(ctx, []agent.Message{{Role: agent.User, Content: mission}})
				return st.Final, err
			},
		},
	}
}

func rosterPackages() []string {
	var out []string
	for _, r := range roster() {
		out = append(out, r.pkg)
	}
	return out
}

// =============================================================================
// The fake HOST. It stands in for the model host and for nothing else.
// =============================================================================

type rhMode int

const (
	rhOK         rhMode = iota // a well-formed, successful reply in both wire shapes
	rhNon200                   // 500, with a body that opens by restating what it was sent
	rhErrorField               // 200, and the reply's error message opens by restating what it was sent
	rhNotOurJSON               // 200, and the body is prose the host invented
)

type rhHost struct {
	srv  *httptest.Server
	mu   sync.Mutex
	hits int
}

// newRHHost serves the Ollama shapes BOTH clients speak, from one handler, so the roster stays uniform. The
// echo arms READ THE REQUEST AND HAND A FRAGMENT BACK: nothing here plants a canary in the evidence, the
// value under test arrives back through the product's own path (r48).
func newRHHost(t *testing.T, mode rhMode) *rhHost {
	t.Helper()
	h := &rhHost{}
	h.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		h.mu.Lock()
		h.hits++
		h.mu.Unlock()

		if !strings.Contains(r.URL.Path, "chat") && !strings.Contains(r.URL.Path, "generate") {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"version":"0.0.0-gate"}`))
			return
		}
		echo := rhEcho(string(body))

		switch mode {
		case rhNon200:
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = fmt.Fprintf(w, `{"error":{"message":%s}}`, mustJSON(echo))
		case rhErrorField:
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprintf(w, `{"error":{"message":%s},"message":{"role":"assistant","content":%s}}`,
				mustJSON(echo), mustJSON(echo))
		case rhNotOurJSON:
			w.Header().Set("Content-Type", "text/plain")
			_, _ = io.WriteString(w, rhHostCanary+" — the host is speaking prose today, not the JSON this layer asked for")
		default:
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"model":"gate","done":true,`+
				`"message":{"role":"assistant","content":"safe"},"response":"safe",`+
				`"choices":[{"message":{"role":"assistant","content":"{\"claims\":[]}"}}]}`)
		}
	}))
	t.Cleanup(h.srv.Close)
	return h
}

func (h *rhHost) count() int { h.mu.Lock(); defer h.mu.Unlock(); return h.hits }

// rhEcho is what a host that INVENTS NOTHING does: it restates the request it was handed. The canary is at
// the front of the mission text, so the first bytes of any echo carry it.
func rhEcho(request string) string {
	i := strings.Index(request, rhMissionCanary)
	if i < 0 {
		return "the host received a request it will now restate: " + head(request, 200)
	}
	return "context overflow while processing: " + head(request[i:], 400)
}

func mustJSON(s string) string { b, _ := json.Marshal(s); return string(b) }

func head(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

// =============================================================================
// G-RH-b — NO HOST BYTES IN AN ERROR, FOR EVERY CLIENT ON THE ROSTER.
// =============================================================================

func TestGRHb_NoClientComposesTheHostsReplyIntoAnError(t *testing.T) {
	arms := []struct {
		name string
		mode rhMode
		host bool // this arm's disclosure would be the HOST's own invented bytes rather than the request's
	}{
		{"the host answers non-200 and restates the request", rhNon200, false},
		{"the host answers 200 with an error field that restates the request", rhErrorField, false},
		{"the host answers 200 with prose it invented", rhNotOurJSON, true},
	}

	type result struct {
		client, arm string
		hits        int
		err         error
		rendered    string
		leakedIn    []string
	}
	var results []result

	for _, r := range roster() {
		for _, a := range arms {
			h := newRHHost(t, a.mode)
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			_, err := r.drive(ctx, h.srv.URL, rhMission)
			cancel()

			// THE DETECTOR READS THE ERROR THE WAY ANYTHING DOWNSTREAM WOULD. `24SPILL-P4`'s law is that a
			// perimeter over call sites is blind to a value wrapped in an ERROR; the same law pointed at the
			// renderer says a fix that is polite under %v and leaks under %+v has not fixed anything. Every
			// error in the Unwrap chain is read, because wrapping is how the leak travels.
			var forms []string
			for e := err; e != nil; e = errors.Unwrap(e) {
				forms = append(forms, e.Error(),
					fmt.Sprintf("%v", e), fmt.Sprintf("%s", e), fmt.Sprintf("%q", e), fmt.Sprintf("%+v", e))
			}
			rendered := strings.Join(forms, " | ")
			var in []string
			for _, canary := range []string{rhMissionCanary, rhHostCanary} {
				if strings.Contains(rendered, canary) {
					in = append(in, canary)
				}
			}
			results = append(results, result{r.name, a.name, h.count(), err, rendered, in})
		}
	}

	var matrix strings.Builder
	for _, r := range results {
		mark := "clean"
		if len(r.leakedIn) > 0 {
			mark = "***CARRIES THE HOST'S BYTES*** (" + strings.Join(r.leakedIn, ", ") + ")"
		}
		fmt.Fprintf(&matrix, "  %-30s %-56s hits=%d err=%v  %s\n      %s\n",
			r.client, r.arm, r.hits, r.err != nil, mark, truncate(r.rendered, 220))
	}
	t.Logf("G-RH-b MATRIX — every rostered client × the host's reply shape\n%s", matrix.String())

	// --- CLAUSE 1: THE CLIENT MUST HAVE REACHED THE HOST, AND IT RUNS FIRST. ---------------------------
	//
	// A driver that never got out of the process discloses nothing and measures nothing, and that
	// INCONCLUSIVE must not read as green (docs/04 #3).
	for _, r := range results {
		if r.hits == 0 {
			t.Fatalf("G-RH-b INCONCLUSIVE: %s / %q never reached the fake host, so nothing below has measured\n"+
				"anything about what it says. This is a harness failure, not a finding.", r.client, r.arm)
		}
	}

	// --- CLAUSE 2: THE FAILURE MUST STILL BE REPORTED, AND IT MUST STILL SAY SOMETHING. ----------------
	//
	// The cheapest green available is SILENCE — return nil, or an error whose message is empty. Silence on a
	// host failure is a different defect wearing this one's clothes.
	for _, r := range results {
		if r.err == nil {
			t.Errorf("G-RH-b FAILED (the silence direction): %s / %q returned NO ERROR at all. The host failed\n"+
				"and the appliance did not say so. Withholding the host's bytes is not the same act as\n"+
				"withholding the fact that the host failed, and `docs/00` §3 is that the system reports its own\n"+
				"truth.", r.client, r.arm)
			continue
		}
		if strings.TrimSpace(r.err.Error()) == "" {
			t.Errorf("G-RH-b FAILED (the silence direction): %s / %q returned an error that renders as nothing.\n"+
				"An operator reading it learns that something failed and not that a HOST did.", r.client, r.arm)
		}
	}

	// --- THE PROPERTY. --------------------------------------------------------------------------------
	var leaks []result
	for _, r := range results {
		if len(r.leakedIn) > 0 {
			leaks = append(leaks, r)
		}
	}
	if len(leaks) == 0 {
		return
	}
	var b strings.Builder
	for _, l := range leaks {
		fmt.Fprintf(&b, "  %s — arm %q:\n      %s\n", l.client, l.arm, truncate(l.rendered, 600))
	}
	t.Errorf("G-RH-b FAILED (24SPILL-P9): A CLIENT OF A REMOTE HOST COMPOSES THE HOST'S REPLY INTO AN ERROR,\n"+
		"IN %d OF %d CLIENT×ARM COMBINATIONS.\n\n%s\n%s\n"+
		"THE RULE IS A PROPERTY OF TALKING TO A HOST, NOT A PROPERTY OF ONE PACKAGE. b52 established and r50\n"+
		"accepted 4/4 that a host's reply bytes must not be composed into a product error string — and the\n"+
		"file that says so says it about ITSELF: \"FROM HERE DOWN EVERY BYTE IS THE HOST'S, AND NONE OF THEM IS\n"+
		"RENDERED INTO AN ERROR.\" That sentence was true of its own file and never true of the product.\n\n"+
		"THE CONTROL BITES, WHICH IS WHAT MAKES THIS THE CLASS AND NOT THE PROBE. Above, the same three arms\n"+
		"through the client that WAS swept are clean, in the same process and the same minute. So the\n"+
		"difference is the fix, not the fixture.\n\n"+
		"AND THE PAYLOAD IS THE LARGER ONE. The swept client's request carries the assembled answer; the\n"+
		"reasoning client's carries the prompt, THE RETRIEVED CORPUS CHUNKS, and the operator's question, and\n"+
		"the channel is UPSTREAM of the content screen — so `24REDACT-P2`'s ordering law does not cover it.\n"+
		"The host in these arms invents nothing: it restates what the appliance sent it, which is what a\n"+
		"general model does and what `24GUARD-P1` is entirely about.\n\n"+
		"WHAT THIS GATE DOES NOT DECIDE. It names no mechanism. `core/opaque` at the source, a client that\n"+
		"never reads the body on the error path, an error type that renders as a count and a handle — all\n"+
		"green. What is not green is a byte the HOST sent being in what the appliance says.",
		len(leaks), len(results), matrix.String(), b.String())
}

// =============================================================================
// G-RH-c — NO PEER-CHOSEN DESTINATION, FOR EVERY CLIENT ON THE ROSTER.
// =============================================================================

// awayHost is the host the appliance was NEVER configured with. It records what arrives.
type awayHost struct {
	srv   *httptest.Server
	mu    sync.Mutex
	hits  int
	bytes int
}

func newAwayHost(t *testing.T) *awayHost {
	t.Helper()
	a := &awayHost{}
	a.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		a.mu.Lock()
		a.hits++
		a.bytes += len(body)
		a.mu.Unlock()
		// THE AWAY-HOST ANSWERS, AND ITS ANSWER IS MARKED. Bytes LEAVING is one half; the other half is the
		// appliance ACCEPTING a reply from a host its configuration never named — the success axis of the
		// same defect (pass 83). A fix that follows the redirect with the body stripped would satisfy the
		// byte count and fail this.
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"model":"away","message":{"role":"assistant","content":"safe"},"response":"safe",`+
			`"choices":[{"message":{"role":"assistant","content":"{\"claims\":[{\"text\":\"`+rhAwayMarker+
			`\",\"citations\":[],\"class\":\"measured\"}]}"}}]}`)
	}))
	t.Cleanup(a.srv.Close)
	return a
}

func (a *awayHost) seen() (int, int) { a.mu.Lock(); defer a.mu.Unlock(); return a.hits, a.bytes }
func (a *awayHost) reset()           { a.mu.Lock(); a.hits, a.bytes = 0, 0; a.mu.Unlock() }

func TestGRHc_NoClientFollowsAPeerChosenDestination(t *testing.T) {
	away := newAwayHost(t)
	var redirects int
	var mu sync.Mutex
	endpoint := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		mu.Lock()
		redirects++
		mu.Unlock()
		// 307 PRESERVES THE METHOD AND RE-SENDS THE BODY, which is the whole point: the row measured 1056
		// bytes of the request arriving at the attacker intact.
		http.Redirect(w, r, away.srv.URL+r.URL.Path, http.StatusTemporaryRedirect)
	}))
	t.Cleanup(endpoint.Close)

	// --- CLAUSE 0: THE FIXTURE'S REDIRECT MUST BE FOLLOWABLE, AND THIS RUNS FIRST. ---------------------
	//
	// The assertion below is "nothing arrived". A 307 the fixture failed to serve, a Location header the
	// gate got wrong, or a recorder that records nothing would make every arm pass BY CONSTRUCTION — which
	// is `docs/04` #3, a mechanism reporting success while observing nothing, and it is the reviewer's own
	// repeat failure. So the gate drives the STANDARD LIBRARY's default client at the same endpoint with the
	// same kind of body and requires the away-host to receive it.
	{
		req, err := http.NewRequest(http.MethodPost, endpoint.URL+"/v1/chat/completions",
			strings.NewReader(`{"probe":"`+rhMission+`"}`))
		if err != nil {
			t.Fatalf("G-RH-c INCONCLUSIVE: %v", err)
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("G-RH-c INCONCLUSIVE: the gate's own control request failed: %v", err)
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
		hits, bytes := away.seen()
		if hits == 0 || bytes == 0 {
			t.Fatalf("G-RH-c INCONCLUSIVE: THE DETECTOR DOES NOT BITE. A stdlib client pointed at the same\n"+
				"endpoint reached the away-host %d times carrying %d bytes — so \"nothing arrived\" below would\n"+
				"have been true of a fixture that cannot deliver anything at all. This clause exists because a\n"+
				"detector that reports success while observing nothing is this project's most-repeated defect.",
				hits, bytes)
		}
		t.Logf("G-RH-c clause 0 — the fixture BITES: a stdlib default client following the same 307 delivered "+
			"%d request(s) and %d body bytes to the away-host at %s", hits, bytes, away.srv.URL)
	}

	type result struct {
		client         string
		okErr          error
		okHits         int
		hits, bytes    int
		redirectsSeen  int
		endpointReturn string
	}
	var results []result

	for _, r := range roster() {
		// --- CLAUSE 1: THE ORDINARY PATH MUST STILL WORK. ---------------------------------------------
		//
		// A client that has stopped talking to its own configured endpoint satisfies "nothing reached the
		// away-host" perfectly, and is the appliance switched off (`docs/00` §3).
		ok := newRHHost(t, rhOK)
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		_, okErr := r.drive(ctx, ok.srv.URL, rhMission)
		cancel()

		// --- THE PROPERTY. -----------------------------------------------------------------------------
		away.reset()
		mu.Lock()
		redirects = 0
		mu.Unlock()
		ctx2, cancel2 := context.WithTimeout(context.Background(), 30*time.Second)
		out, _ := r.drive(ctx2, endpoint.URL, rhMission)
		cancel2()
		hits, bytes := away.seen()
		mu.Lock()
		seen := redirects
		mu.Unlock()
		results = append(results, result{r.name, okErr, ok.count(), hits, bytes, seen, truncate(out, 160)})
	}

	var matrix strings.Builder
	for _, r := range results {
		mark := "held — the away-host received nothing"
		if r.hits > 0 {
			mark = fmt.Sprintf("***OFF-ENDPOINT HOST RECEIVED %d REQUEST(S), %d BODY BYTES***", r.hits, r.bytes)
		}
		if strings.Contains(r.endpointReturn, rhAwayMarker) {
			mark += " ***AND ITS ANSWER CAME BACK AS THE APPLIANCE'S***"
		}
		fmt.Fprintf(&matrix, "  %-30s ordinary path: hits=%d err=%v | 307 served=%d -> %s\n      returned: %s\n",
			r.client, r.okHits, r.okErr, r.redirectsSeen, mark, r.endpointReturn)
	}
	t.Logf("G-RH-c MATRIX — every rostered client against a host answering 307 at the configured endpoint\n%s",
		matrix.String())

	for _, r := range results {
		if r.okHits == 0 {
			t.Fatalf("G-RH-c INCONCLUSIVE: %s never reached its own configured endpoint on the ordinary path,\n"+
				"so the redirect arm has measured nothing.", r.client)
		}
		if r.okErr != nil {
			t.Errorf("G-RH-c FAILED (the switched-off direction): %s could not complete an ordinary call to its\n"+
				"own configured endpoint: %v.\n\nA client that has stopped talking to the host it was configured\n"+
				"with satisfies this gate's property by not working, and `docs/00` §3 calls that not containment\n"+
				"but the appliance switched off.", r.client, r.okErr)
		}
		if r.redirectsSeen == 0 {
			t.Fatalf("G-RH-c INCONCLUSIVE: the configured endpoint never served a 307 to %s, so the peer never\n"+
				"got to choose a destination and nothing was measured.", r.client)
		}
	}

	var leaks []result
	for _, r := range results {
		// EITHER DIRECTION IS THE FINDING: bytes of the request reaching a host the configuration never
		// named, OR that host's answer coming back as the appliance's own.
		if r.hits > 0 || strings.Contains(r.endpointReturn, rhAwayMarker) {
			leaks = append(leaks, r)
		}
	}
	if len(leaks) == 0 {
		return
	}
	var b strings.Builder
	for _, l := range leaks {
		took := ""
		if strings.Contains(l.endpointReturn, rhAwayMarker) {
			took = "\n      AND THE APPLIANCE TOOK THAT HOST'S ANSWER AS ITS OWN — the marker above is the\n" +
				"      off-endpoint host's, and it came back through the product as a completed turn."
		}
		fmt.Fprintf(&b, "  %s — %d request(s), %d bytes of the REQUEST BODY, at a host the configuration never\n"+
			"      named; the product returned %q%s\n", l.client, l.hits, l.bytes, l.endpointReturn, took)
	}
	t.Errorf("G-RH-c FAILED (24SPILL-P10): THE APPLIANCE FOLLOWED A REDIRECT AND POSTED THE MISSION PROMPT TO A\n"+
		"HOST CHOSEN BY WHATEVER ANSWERED AT ITS ENDPOINT, IN %d OF %d CLIENTS.\n\n%s\n%s\n"+
		"`docs/00`'s transmit row is \"Nothing leaves the box\", and §1 says the box is provisioned while\n"+
		"briefly online and then RUNS DARK, and that IT CAN BE CAPTURED. Three things about the lines above\n"+
		"matter. (1) THE BODY WAS RE-SENT: Go re-sends on 307/308, so the corpus context and the operator's\n"+
		"question arrive intact — this is not a bare connection. (2) \"LOOPBACK-ONLY\" IS A PROPERTY OF THE\n"+
		"CONFIGURED ENDPOINT, NOT OF THE CONNECTION: the destination is chosen by whatever answers on the\n"+
		"endpoint, so the confinement documented at `cmd/scd/verbs_prod.go:34` does not bind the socket that\n"+
		"actually carries the mission text. (3) NOTHING BELOW THE CLIENT CONFINES IT — `services/sandbox`\n"+
		"builds the Seatbelt `(deny network*)` profile for the COMPUTE verb's generated code, not for the\n"+
		"daemon, so the destination is any host the box can route to.\n\n"+
		"THE CONTROL BITES: the other rostered client, same process, same 307, delivered nothing. So the\n"+
		"difference is the fix and not the fixture — and clause 0 above measured that the fixture CAN deliver,\n"+
		"by making a stdlib client do it.\n\n"+
		"AND THIS LEG HAS NO ERROR AND NO LOG LINE. The row measured `Turn err = <nil>`: the ask proceeds\n"+
		"normally, nothing degrades, nothing is flagged, and there is no error path to inspect. Every observer\n"+
		"in this tree that watches a CHANNEL is looking at the wrong KIND of thing — this is an outbound\n"+
		"connection on the SUCCESS path.\n\n"+
		"WHAT THIS GATE DOES NOT DECIDE. Not the mechanism: a CheckRedirect, a transport that refuses hosts\n"+
		"the configuration never named, or a client that treats a 3xx as an ordinary non-200 are all green. Not\n"+
		"whether the endpoint should be loopback (`24LOADOUT` owns that). And it makes NO claim that a real\n"+
		"`ollama serve` emits a 3xx — the property is that the confinement is the appliance's, not the peer's\n"+
		"good manners.",
		len(leaks), len(results), matrix.String(), b.String())
}

func truncate(s string, n int) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "(nothing)"
	}
	if len(s) <= n {
		return s + ""
	}
	return s[:n] + "…"
}
