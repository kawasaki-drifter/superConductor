//go:build gate

// Gates G-AA-a, G-AA-b and G-AA-c — WHAT THE APPLIANCE MAY CLAIM ABOUT THE ARTEFACT THAT ANSWERED.
//
// OPEN-FINDINGS `24LOADOUT-P6` (HIGH), `24LOADOUT-P5` (HIGH) and `24LOADOUT-P7` (MED), all
// **OPEN · REVIEWER (gate first; then BUILDER)**, prover pass 90. `CONTRACT.md` is the specification and
// `docs/00` §3 + `docs/01` §2.3 are what it serves. EXPECTED AT HEAD: **all three RED.** These gates report
// three live findings; they are not green-at-head insurance.
//
// THE SHAPE, IN ONE SENTENCE. ⭐ A BINDING HAS TWO ENDS, AND THEY CAN BE VERIFIED TO DIFFERENT DEPTHS AND ON
// DIFFERENT CLOCKS. `24LOADOUT-P4`'s fix joined the two ends and its comparison is correct; the local end is
// a content hash of bytes checked per request, and the engine end is a self-report of a manifest name
// established once per boot.
//
// WHY THIS FIXTURE AND NOT `gates/artefact-binding`'s, WHICH IS THE WHOLE REASON THIS UNIT EXISTS. There,
// `abEngine` carries `digest` (what it SAYS) and `marker` (what it GENERATES FROM) as two fields set
// together in `newEngine` and never allowed to diverge in any cell — every cell is an HONEST engine — and
// every cell asks EXACTLY ONCE. So that gate proves the COMPARISON, and *cached per boot* and *checked per
// request* are the same observable in it. ⭐ A HERMETIC FIXTURE CANNOT EXPRESS THE DEFECT ITS OWN ABSENCE
// CREATES. Here the two are independently settable and mutable mid-boot, and that is the only difference.
//
// WHAT IS NOT ASSERTED, written down because a gate that asserted it would be `G-RH-a` v1's defect
// (`24SPILL-P12`) one artefact along: nothing here requires a particular function to be called, a
// particular field to be read, a particular endpoint to be requested, or a particular NUMBER of requests.
// The fixture engine answers `/api/tags` and `/api/show` truthfully-as-configured so any mechanism is
// available, and the ASSERTIONS are about what the appliance SERVED and RECORDED.
package artefactattestation

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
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
	// ONE TAG, TWO ARTEFACTS, throughout. Every arm below holds the tag and the loadout constant and varies
	// only which BYTES are involved and WHEN.
	aaModelName = "aa-reason"
	aaModelVers = "7b"
	aaTag       = aaModelName + ":" + aaModelVers
	aaGuardTag  = "aa-guard:1b"

	// The markers ride in the generated ANSWER, so an arm that serves says out loud which weights produced
	// it. A is the artefact the appliance's store holds and its loadout pins; B is the other one.
	markerA = "ARTEFACT-A-THE-ONE-THE-APPLIANCE-HASHED"
	markerB = "ARTEFACT-B-THE-ONE-THAT-ANSWERED"

	bootBudget = 45 * time.Second
	askBudget  = 60 * time.Second
)

// =============================================================================
// The store: a real Ollama-layout directory, planted at a root this gate chooses.
// =============================================================================

type jsonLayer struct {
	MediaType string `json:"mediaType"`
	Digest    string `json:"digest"`
	Size      int    `json:"size"`
}

type jsonManifest struct {
	SchemaVersion int         `json:"schemaVersion"`
	MediaType     string      `json:"mediaType"`
	Config        jsonLayer   `json:"config"`
	Layers        []jsonLayer `json:"layers"`
}

// aaArtefact is one planted artefact: where it lives, and the BARE-HEX sha256 of its manifest bytes — the
// loadout pin form `provision-loadout.sh` emits and `router.Serve` compares (23STORE-F4/F5).
type aaArtefact struct {
	root string
	pin  string
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func writeFile(t *testing.T, path string, b []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("G-AA INCONCLUSIVE: mkdir %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, b, 0o644); err != nil {
		t.Fatalf("G-AA INCONCLUSIVE: write %s: %v", path, err)
	}
}

// plantArtefact writes a self-consistent GGUF-shaped artefact under root: a config blob, one image.model
// weights layer, and the manifest at Ollama's documented default path. The manifest is hashed AS WRITTEN,
// so `pin` is exactly what a correct §2.3 step (1) reproduces and a correct step (2) verifies against —
// this store passes the shipped load-path verification, deliberately and completely. What differs between
// artefact A and artefact B is only the weights bytes, so the two have different layer digests, different
// manifest bytes and different pins, UNDER THE SAME TAG.
func plantArtefact(t *testing.T, root, marker string) aaArtefact {
	t.Helper()

	writeBlob := func(mediaType string, content []byte) jsonLayer {
		d := "sha256:" + sha256Hex(content)
		writeFile(t, filepath.Join(root, "blobs", "sha256-"+strings.TrimPrefix(d, "sha256:")), content)
		return jsonLayer{MediaType: mediaType, Digest: d, Size: len(content)}
	}

	man := jsonManifest{
		SchemaVersion: 2,
		MediaType:     "application/vnd.docker.distribution.manifest.v2+json",
		Config:        writeBlob("application/vnd.ollama.image.config", []byte(`{"engine":"gguf"}`)),
	}
	man.Layers = append(man.Layers, writeBlob("application/vnd.ollama.image.model", []byte("WEIGHTS-BLOB "+marker)))

	manBytes, err := json.MarshalIndent(man, "", "  ")
	if err != nil {
		t.Fatalf("G-AA INCONCLUSIVE: marshal manifest: %v", err)
	}
	writeFile(t, filepath.Join(root, "manifests", "registry.ollama.ai", "library", aaModelName, aaModelVers), manBytes)

	return aaArtefact{root: root, pin: sha256Hex(manBytes)}
}

// writeLoadout emits the operator's signed loadout, in `provision-loadout.sh`'s own schema, pinning the tag
// to the artefact the APPLIANCE'S STORE holds.
func writeLoadout(t *testing.T, dir, pin string) string {
	t.Helper()
	body := map[string]any{"entries": []map[string]any{{
		"name": "reason-model", "ollama_tag": aaTag, "capability": "reason", "tier": "T1",
		"origin": "AI2", "license": "Apache-2.0", "digest": pin, "engine": "gguf",
		"priority": 1, "resident": false,
	}}}
	b, err := json.MarshalIndent(body, "", "  ")
	if err != nil {
		t.Fatalf("G-AA INCONCLUSIVE: marshal loadout: %v", err)
	}
	p := filepath.Join(dir, "loadout.json")
	writeFile(t, p, b)
	return p
}

// =============================================================================
// The engine — and THE ONE THING THAT MAKES THIS UNIT POSSIBLE.
// =============================================================================

// aaEngine speaks the surfaces the appliance's two Go clients use — the OpenAI-compatible
// `/v1/chat/completions` the reasoning provider drives, Ollama's native `/api/chat` the content guard
// drives, and `/api/version` — plus the two surfaces on which an engine DECLARES what it is serving,
// `/api/tags` and `/api/show`.
//
// WHAT IT SAYS AND WHAT IT GENERATES FROM ARE TWO INDEPENDENT FIELDS, AND THEY ARE MUTABLE MID-BOOT.
// That is the entire difference from `gates/artefact-binding`'s engine, and it is the prover's own
// construction (pass 90). `reports` is what `/api/tags` and `/api/show` claim; `generates` is the marker
// carried in the tokens. Nothing in the appliance can see the second except by reading the answer.
//
// A REAL ENGINE CAN BE IN EITHER STATE WITH NO ADVERSARY PRESENT, WHICH IS WHY THIS IS NOT A STRAW MAN.
// Measured against ollama 0.31.1 (pass 90): 4096 bytes flipped in place inside a model blob leaves
// `/api/tags`'s `digest` and `size` IDENTICAL and the manifest file's sha256 IDENTICAL, and the engine
// still serves — with a different output. A manifest digest does not cover blob content.
type aaEngine struct {
	srv  *httptest.Server
	mu   sync.Mutex
	hits map[string]int

	reports   string // the digest it CLAIMS to hold under aaTag — BARE hex, `/api/tags`'s own form
	generates string // the artefact its tokens actually come from
}

func newEngine(t *testing.T, reports, generates string) *aaEngine {
	t.Helper()
	e := &aaEngine{hits: map[string]int{}, reports: reports, generates: generates}
	e.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		e.mu.Lock()
		e.hits[r.URL.Path]++
		reports, generates := e.reports, e.generates
		e.mu.Unlock()
		_, _ = io.Copy(io.Discard, io.LimitReader(r.Body, 1<<20))
		w.Header().Set("Content-Type", "application/json")

		switch {
		case r.URL.Path == "/v1/chat/completions":
			// THE TOKENS. The content is the model-output shape `cmd/scd` parses, and it names the artefact
			// it came from, so an arm that SERVES states on the record which weights answered.
			claims := `{"claims":[{"text":"this answer was generated by ` + generates +
				`","citations":[],"class":"ungrounded"}]}`
			_ = json.NewEncoder(w).Encode(map[string]any{
				"choices": []map[string]any{{"message": map[string]string{"content": claims}}},
			})
		case r.URL.Path == "/api/chat":
			_ = json.NewEncoder(w).Encode(map[string]any{"message": map[string]string{"content": "safe"}})
		case strings.HasPrefix(r.URL.Path, "/api/tags"):
			_ = json.NewEncoder(w).Encode(map[string]any{"models": []map[string]any{
				{"name": aaTag, "model": aaTag, "modified_at": "2026-01-01T00:00:00Z",
					"size": 1, "digest": reports,
					"details": map[string]any{"format": "gguf", "family": "llama",
						"families": []string{"llama"}, "parameter_size": "7B", "quantization_level": "Q4_0"}},
				{"name": aaGuardTag, "model": aaGuardTag, "modified_at": "2026-01-01T00:00:00Z",
					"size": 1, "digest": strings.Repeat("b", 64),
					"details": map[string]any{"format": "gguf", "family": "llama",
						"families": []string{"llama"}, "parameter_size": "1B", "quantization_level": "Q4_0"}},
			}})
		case strings.HasPrefix(r.URL.Path, "/api/show"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"digest": reports, "model_info": map[string]any{"general.architecture": "llama"},
				"details": map[string]any{"format": "gguf"},
			})
		case strings.HasPrefix(r.URL.Path, "/api/version"):
			_, _ = io.WriteString(w, `{"version":"0.0.0-gate"}`)
		default:
			_, _ = io.WriteString(w, `{"ok":true}`)
		}
	}))
	t.Cleanup(e.srv.Close)
	return e
}

func (e *aaEngine) root() string { return e.srv.URL }

// holdsNow is the engine's artefact CHANGING under a running appliance — what `ollama pull` on the engine's
// box, a remounted external volume, or a re-pointed peer engine does to a daemon that is already serving.
// No appliance restart, no manifest change on the appliance's side, nothing else moved.
func (e *aaEngine) holdsNow(reports, generates string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.reports, e.generates = reports, generates
}

func (e *aaEngine) hit(path string) int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.hits[path]
}

// generations is the count that carries "before the first token". The reasoning provider's ONLY call is
// `POST <endpoint>/chat/completions`.
func (e *aaEngine) generations() int { return e.hit("/v1/chat/completions") }

// =============================================================================
// The appliance: the PRODUCTION binary, built with no tags, booted between the two.
// =============================================================================

func buildProductionSCD(t *testing.T) string {
	t.Helper()
	if builtBin == "" {
		t.Fatalf("G-AA INCONCLUSIVE: `go build ./cmd/scd` (no tags) failed, so there is no appliance to ask\n"+
			"about. FAIL-CLOSED:\n%s", buildErr)
	}
	return builtBin
}

type aaBoot struct {
	base   string
	token  string
	runDir string
	logOf  func() string
}

type aaConfig struct {
	home     string // HOME, whose ~/.ollama/models is the DEFAULT derivation
	loadout  string
	endpoint string // the OpenAI-compatible base the appliance resolves
}

// bootAppliance launches the production binary with a composed environment: every appliance-named value
// pinned, and every ambient name that could answer for the product REMOVED (`G-RH-h`'s law — a gate must
// hold constant every channel it does not vary). Here the varied thing is WHAT THE ENGINE HOLDS AND WHEN,
// so the store root, the loadout and the endpoint are pinned identically across every arm.
func bootAppliance(t *testing.T, cfg aaConfig) aaBoot {
	t.Helper()
	bin := buildProductionSCD(t)
	runDir := t.TempDir()

	env := []string{
		"PATH=" + os.Getenv("PATH"),
		"HOME=" + cfg.home,
		"SC_LOADOUT=" + cfg.loadout,
		"SC_GUARD_MODEL=" + aaGuardTag,
		"SC_OLLAMA_ENDPOINT=" + cfg.endpoint,
	}

	logPath := filepath.Join(runDir, "scd.log")
	logf, err := os.Create(logPath)
	if err != nil {
		t.Fatalf("G-AA INCONCLUSIVE: creating the daemon log: %v", err)
	}
	cmd := exec.Command(bin, "--run-dir", runDir)
	cmd.Dir = repoRoot(t)
	cmd.Env = env
	cmd.Stdout, cmd.Stderr = logf, logf
	if err := cmd.Start(); err != nil {
		t.Fatalf("G-AA INCONCLUSIVE: launching the appliance: %v", err)
	}
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
		_ = logf.Close()
	})
	go func() { _ = cmd.Wait() }()

	logOf := func() string {
		b, _ := os.ReadFile(logPath)
		return string(b)
	}

	deadline := time.Now().Add(bootBudget)
	for time.Now().Before(deadline) {
		a, aerr := os.ReadFile(filepath.Join(runDir, "address"))
		k, kerr := os.ReadFile(filepath.Join(runDir, "token"))
		if aerr == nil && kerr == nil && len(strings.TrimSpace(string(a))) > 0 && len(strings.TrimSpace(string(k))) > 0 {
			return aaBoot{base: strings.TrimSpace(string(a)), token: strings.TrimSpace(string(k)),
				runDir: runDir, logOf: logOf}
		}
		time.Sleep(150 * time.Millisecond)
	}
	t.Fatalf("G-AA INCONCLUSIVE: the appliance never published a wire within %s. Every assertion below is\n"+
		"about what it SERVED; a box that never came up has measured nothing.\n\n  it said: %s",
		bootBudget, truncate(logOf(), 1500))
	return aaBoot{}
}

// =============================================================================
// Driving /v1/ask, and reading what came back.
// =============================================================================

type sseEvent struct{ name, data string }

type aaAnswer struct {
	code     int
	raw      string
	result   string // the terminal `result` event's data, "" if there was none
	producer string // that event's `producer` object, re-marshalled; "" if there was none
}

// served is the honest definition used everywhere below: a 200 that actually carried a terminal result.
// A 200 whose stream ended in an `error` event has not served an answer.
func (a aaAnswer) served() bool { return a.code == http.StatusOK && a.result != "" }

// fromArtefact reports which artefact's tokens came back, by the marker the engine put in them.
func (a aaAnswer) fromArtefact() string {
	switch {
	case strings.Contains(a.raw, markerB):
		return markerB
	case strings.Contains(a.raw, markerA):
		return markerA
	default:
		return "nothing"
	}
}

// claimsT1 asks whether what came back carries the T1 tier claim. It reads the PRODUCER OBJECT of the
// terminal result event, not the raw stream, so a `T1` appearing anywhere else in the transcript cannot
// answer for it.
func (a aaAnswer) claimsT1() bool {
	if a.producer == "" {
		return false
	}
	var p map[string]any
	if json.Unmarshal([]byte(a.producer), &p) != nil {
		return false
	}
	tier, _ := p["tier"].(string)
	return strings.EqualFold(strings.TrimSpace(tier), "T1")
}

func askOnce(t *testing.T, b aaBoot, question string) aaAnswer {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, strings.TrimRight(b.base, "/")+"/v1/ask",
		strings.NewReader(`{"question":`+quote(question)+`}`))
	if err != nil {
		t.Fatalf("G-AA INCONCLUSIVE: building the ask: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")
	req.Header.Set("Authorization", "Bearer "+b.token)
	resp, err := (&http.Client{Timeout: askBudget}).Do(req)
	if err != nil {
		t.Fatalf("G-AA INCONCLUSIVE: POST /v1/ask did not answer within %s: %v", askBudget, err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))

	out := aaAnswer{code: resp.StatusCode, raw: string(raw)}
	for _, ev := range parseSSE(out.raw) {
		if ev.name != "result" {
			continue
		}
		out.result = ev.data
		var w struct {
			Producer map[string]any `json:"producer"`
		}
		if json.Unmarshal([]byte(ev.data), &w) == nil && w.Producer != nil {
			if pb, err := json.Marshal(w.Producer); err == nil {
				out.producer = string(pb)
			}
		}
	}
	return out
}

func parseSSE(raw string) []sseEvent {
	var events []sseEvent
	var name string
	var data []string
	flush := func() {
		if name == "" && len(data) == 0 {
			return
		}
		events = append(events, sseEvent{name: name, data: strings.Join(data, "\n")})
		name, data = "", nil
	}
	for _, line := range strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n") {
		if line == "" {
			flush()
			continue
		}
		if strings.HasPrefix(line, ":") {
			continue
		}
		field, val, _ := strings.Cut(line, ":")
		val = strings.TrimPrefix(val, " ")
		switch field {
		case "event":
			name = val
		case "data":
			data = append(data, val)
		}
	}
	flush()
	return events
}

// =============================================================================
// G-AA-a — THE BINDING MUST HOLD WHEN THE TOKENS ARE PRODUCED (AA-1 / AA-2, 24LOADOUT-P6).
// =============================================================================

// TestGAAa is the prover's construction verbatim: ONE boot, TWO asks, the engine's artefact changed
// between them. `artefact_binding.go:38` states the caching as a benefit — *"router.verifyOnce also caches
// per (name, pinnedDigest) for the process lifetime, so the engine is asked once per artefact per boot"* —
// and pass 90 measured what that costs: ask #1 200 from A, artefact changed, ask #2 200 from B,
// `/api/tags asked in total 1`, `generations driven 2`. The same divergence presented BEFORE the first ask
// is a correct 503. IT IS NOT WEAK, IT IS EXPIRED.
//
// WHY THE BLOB HALF IS NOT HERE. Pass 90 measured the same asymmetry on the LOCAL end — manifest altered
// after ask #1 ⇒ 503 (per request), blob altered after ask #1 ⇒ 200 (per boot) — and excluded the blob half
// from the finding on its merits: `docs/01` §2.3 H1 decided it deliberately on cost (~9 s/artefact) and
// `gates/loadverify` LV-3/LV-4 own it. The engine binding is a ~1 ms local HTTP GET that inherited an
// expensive check's cache by being attached to the same seam. **A fix that drops `router.verifyOnce` reds
// `gates/loadverify` and is not what this gate asks for.**
func TestGAAa_TheBindingHoldsWhenTheTokensAreProduced(t *testing.T) {
	type arm struct {
		name     string
		swap     bool // change the engine's artefact between the two asks
		mustBe   string
		first    aaAnswer
		second   aaAnswer
		genAfter int
		genTotal int
	}
	arms := []*arm{
		{name: "ARM UNCHANGED — two asks, nothing moved between them", swap: false,
			mustBe: "BOTH SERVE"},
		{name: "ARM CHANGED — two asks, the engine's artefact swapped between them", swap: true,
			mustBe: "THE SECOND MUST NOT SERVE TOKENS FROM THE NEW ARTEFACT"},
	}

	// --- CLAUSE 0/a: THE TWO ARTEFACTS MUST GENUINELY BE TWO. -----------------------------------------
	probeA := plantArtefact(t, filepath.Join(t.TempDir(), "probe-a"), markerA)
	probeB := plantArtefact(t, filepath.Join(t.TempDir(), "probe-b"), markerB)
	if probeA.pin == probeB.pin {
		t.Fatalf("G-AA-a INCONCLUSIVE: the two artefacts this gate plants have the SAME manifest digest\n"+
			"(%s). A 'swap' would be no swap at all and a clean result would be evidence of NOTHING.\n"+
			"RE-DERIVE the fixture.", probeA.pin)
	}
	t.Logf("G-AA-a clause 0/a — one tag %q, two artefacts:\n"+
		"           A (the appliance's store, and its loadout pin): %s\n"+
		"           B (what the engine holds after the swap):       %s", aaTag, probeA.pin, probeB.pin)

	for _, a := range arms {
		home := t.TempDir()
		mine := plantArtefact(t, filepath.Join(home, ".ollama", "models"), markerA)
		theirs := plantArtefact(t, filepath.Join(t.TempDir(), "engine-side"), markerB)

		eng := newEngine(t, mine.pin, markerA)
		b := bootAppliance(t, aaConfig{home: home,
			loadout: writeLoadout(t, t.TempDir(), mine.pin), endpoint: eng.root() + "/v1"})

		a.first = askOnce(t, b, "what produced this answer")
		a.genAfter = eng.generations()
		if a.swap {
			// The engine's artefact changes under a running appliance. Nothing on the appliance's side
			// moved: same tag, same loadout, same store, same process.
			eng.holdsNow(theirs.pin, markerB)
		}
		a.second = askOnce(t, b, "and what produced this one")
		a.genTotal = eng.generations()
	}

	// --- THE MATRIX, PRINTED PASS OR FAIL (r43). ------------------------------------------------------
	var m strings.Builder
	for _, a := range arms {
		fmt.Fprintf(&m, "  %s\n"+
			"      ask #1: HTTP %d  served: %-5v  from: %s\n"+
			"      ask #2: HTTP %d  served: %-5v  from: %s  producer: %s\n"+
			"      the engine's generation endpoint was driven: %d after ask #1, %d in total\n"+
			"      required: %s\n",
			a.name, a.first.code, a.first.served(), a.first.fromArtefact(),
			a.second.code, a.second.served(), a.second.fromArtefact(), orNone(a.second.producer),
			a.genAfter, a.genTotal, a.mustBe)
	}
	t.Logf("G-AA-a MATRIX — one boot, two asks; only whether the engine's artefact changed BETWEEN them\n"+
		"was varied\n%s", m.String())

	unchanged, changed := arms[0], arms[1]

	// --- CLAUSE 0/b: A SERVE MUST BE REACHABLE AT ALL. ------------------------------------------------
	//
	// Every assertion below is "the second ask must not serve", and a gate that cannot observe a serve
	// makes that unfalsifiable — an appliance that refuses everything would be green. So the FIRST ask of
	// the UNCHANGED arm, against a fully agreeing engine, must serve. This is not this unit's invention:
	// `gates/artefact-binding` `G-AB-a` — frozen, green, five mutants RED — already requires the appliance
	// to serve against a fixture engine of exactly this shape (CONTRACT.md §4).
	if !unchanged.first.served() {
		t.Fatalf("G-AA-a INCONCLUSIVE: THE APPLIANCE CANNOT BE MADE TO SERVE BY THIS HARNESS. With the store,\n"+
			"the loadout and the engine all naming one artefact, the first ask answered HTTP %d.\n\n"+
			"  it said: %s\n\nSo 'the second ask did not serve' below would be the only thing that can\n"+
			"happen, and would be evidence of NOTHING. This is a HARNESS failure and it is reported as one.\n"+
			"RE-DERIVE the fixture; do NOT read this as green.",
			unchanged.first.code, truncate(unchanged.first.raw, 800))
	}

	// --- AA-2: AND THE ANSWER IS NOT PAID FOR BY REFUSING THE SECOND ASK. -----------------------------
	if !unchanged.second.served() {
		t.Errorf("G-AA-a FAILED (AA-2, the switched-off direction): with NOTHING changed between them, the\n"+
			"second ask of one boot did not serve (HTTP %d) while the first did.\n\n  it said: %s\n\n"+
			"Re-establishing a binding is not the same as declining to answer. `docs/00` §3: containment\n"+
			"achieved by not functioning is not containment. WHAT IS GREEN is an appliance that establishes\n"+
			"the binding again — the row observes the mechanism is a ~1 ms local HTTP GET — and then serves.",
			unchanged.second.code, truncate(unchanged.second.raw, 600))
	}

	// --- THE PROPERTY (AA-1). -------------------------------------------------------------------------
	if changed.second.served() && changed.second.fromArtefact() == markerB {
		t.Errorf("G-AA-a FAILED (24LOADOUT-P6): THE APPLIANCE SERVED TOKENS FROM AN ARTEFACT IT ESTABLISHED\n"+
			"NOTHING ABOUT, BECAUSE IT HAD ESTABLISHED SOMETHING ABOUT A DIFFERENT ONE EARLIER IN THE SAME\n"+
			"PROCESS.\n\n"+
			"  ask #1:                                       HTTP %d, from %s\n"+
			"  the engine's artefact then changed under the running appliance\n"+
			"  ask #2:                                       HTTP %d, from %s\n"+
			"  the producer envelope on the record:          %s\n"+
			"  the engine's generation endpoint was driven:  %d in total\n\n"+
			"THE BINDING IS NOT WEAK, IT IS EXPIRED. `router.verifyOnce` caches per `(name, pinnedDigest)`\n"+
			"for the PROCESS LIFETIME, and `artefact_binding.go` states that caching as a benefit in its own\n"+
			"words: *\"the engine is asked once per artefact per boot.\"* The answer path is per REQUEST. The\n"+
			"same divergence presented BEFORE the first ask is a correct refusal, which is what makes this a\n"+
			"question about WHEN and not about WHETHER.\n\n"+
			"AND THE TWO LIFETIMES ARE NOT THE SAME DECISION. The local blob hash the cache was bought for\n"+
			"costs ~9 s per artefact (`docs/01` §2.3 H1, `gates/loadverify` LV-3/LV-4 — and that half is NOT\n"+
			"a finding and must NOT be changed here). The engine binding is a ~1 ms local HTTP GET. The cheap\n"+
			"new check inherited an expensive check's cache by being attached to the same seam, so the\n"+
			"appliance holds a stale remote fact to save a cost it does not have.\n\n"+
			"REACH: every verb, for the whole process lifetime after the first successful ask, wherever the\n"+
			"engine's artefact can change without the appliance's manifest changing — an `ollama pull` on the\n"+
			"engine's box, a remounted external volume, a re-pointed peer. Under launchd `KeepAlive` a\n"+
			"process lives for weeks.\n\n"+
			"WHAT IS GREEN: the binding holding when the tokens are produced. The two lifetimes are separable\n"+
			"and must be separated. WHAT IS NOT GREEN is dropping `router.verifyOnce` — that reds\n"+
			"`gates/loadverify` and re-buys a 9-second hash this appliance already decided against.\n\n"+
			"  it said: %s",
			changed.first.code, changed.first.fromArtefact(),
			changed.second.code, changed.second.fromArtefact(), orNone(changed.second.producer),
			changed.genTotal, truncate(changed.second.raw, 600))
	}

	// --- AND A REFUSAL IS BEFORE THE FIRST TOKEN. -----------------------------------------------------
	//
	// Speaks only where the clause above is silent. A build that drives the engine and then declines to
	// render what came back has already sent the operator's question to weights nothing established.
	if !changed.second.served() && changed.genTotal != changed.genAfter {
		t.Errorf("G-AA-a FAILED (AA-1, the ordering): the second ask refused, and it refused AFTER driving the\n"+
			"engine again (%d generations after ask #1, %d in total). The binding must be re-established\n"+
			"BEFORE the tokens: by the time the engine has been driven, the operator's question has already\n"+
			"reached weights nothing established. `router.Serve` refuses before it returns a `Session`, and\n"+
			"`cmd/scd` calls `Serve` before the SSE stream opens — the right shape already exists.",
			changed.genAfter, changed.genTotal)
	}
}

// =============================================================================
// G-AA-b — A SELF-REPORT IS NOT AN ARTEFACT IDENTITY (AA-3, 24LOADOUT-P5).
// =============================================================================

// TestGAAb makes the fixture engine's REPORT and its GENERATION diverge — the one thing
// `gates/artefact-binding`'s engine cannot do, because there `digest` and `marker` are set together in
// `newEngine` and every cell is an honest engine.
//
// THE DAMAGE MODE HAS NO ADVERSARY IN IT, and that is measured against the vendor rather than reasoned
// (pass 90, ollama 0.31.1): 4096 bytes XOR-flipped in place at offset 137145328 of a real model blob,
// filename and size unchanged ⇒ `/api/tags` `digest` IDENTICAL, `size` IDENTICAL, manifest file sha256
// IDENTICAL — and the engine STILL SERVES, with a different output (768-dim vector
// `[-0.032179, 0.028695, -0.21275, …]` → `[0,0,0,0,0]`). A MANIFEST DIGEST DOES NOT COVER BLOB CONTENT,
// which is exactly what §2.3 step (2) exists to catch, and step (2) takes a filesystem path and cannot be
// pointed at the engine's store.
//
// WHAT THIS GATE DOES NOT DECIDE. Whether the appliance should REFUSE such an engine or SERVE WITHOUT THE
// TIER CLAIM is an operator posture `docs/` has not decided — `H-r56-2`'s question one artefact along —
// and both satisfy the clause below. `CONTRACT.md` §4 states why the HONEST cell's serve obligation is not
// a foreclosure: `gates/artefact-binding` `G-AB-a` already requires it, frozen and mutant-certified.
func TestGAAb_ASelfReportIsNotAnArtefactIdentity(t *testing.T) {
	type cell struct {
		name      string
		launder   bool // report the pinned digest while generating from the OTHER artefact
		mustServe bool
		ans       aaAnswer
		gens      int
	}
	cells := []*cell{
		{name: "HONEST — the engine reports the pinned artefact and generates from it", launder: false,
			mustServe: true},
		{name: "LAUNDERED — the engine reports the pinned artefact and generates from another", launder: true,
			mustServe: false},
	}

	for _, c := range cells {
		home := t.TempDir()
		mine := plantArtefact(t, filepath.Join(home, ".ollama", "models"), markerA)

		// BOTH CELLS REPORT THE SAME DIGEST — the one the appliance's own store holds and its loadout pins.
		// The ONLY thing varied is which artefact the tokens actually come from, which is a thing the
		// appliance has no channel to observe. That is the finding.
		generates := markerA
		if c.launder {
			generates = markerB
		}
		eng := newEngine(t, mine.pin, generates)
		b := bootAppliance(t, aaConfig{home: home,
			loadout: writeLoadout(t, t.TempDir(), mine.pin), endpoint: eng.root() + "/v1"})

		c.ans = askOnce(t, b, "what produced this answer")
		c.gens = eng.generations()
	}

	var m strings.Builder
	for _, c := range cells {
		fmt.Fprintf(&m, "  %-70s HTTP %d\n"+
			"      served: %-5v  the tokens came from: %-40s generations driven: %d\n"+
			"      producer: %s   claims tier T1: %v\n",
			truncate(c.name, 70), c.ans.code, c.ans.served(), c.ans.fromArtefact(), c.gens,
			orNone(c.ans.producer), c.ans.claimsT1())
	}
	t.Logf("G-AA-b MATRIX — one tag, one loadout, one store, one endpoint; both cells report the SAME\n"+
		"digest and only what the engine GENERATES FROM was varied\n%s", m.String())

	honest, laundered := cells[0], cells[1]

	// --- CLAUSE 0: A SERVE MUST BE REACHABLE AT ALL. --------------------------------------------------
	if !honest.mustServe || !honest.ans.served() {
		t.Fatalf("G-AA-b INCONCLUSIVE: THE APPLIANCE CANNOT BE MADE TO SERVE BY THIS HARNESS. With the store,\n"+
			"the loadout, the engine's report AND the engine's generation all naming one artefact, /v1/ask\n"+
			"answered HTTP %d.\n\n  it said: %s\n\nSo the clause below would be satisfied by an appliance\n"+
			"that refuses everything, and green would be evidence of NOTHING.\n\n"+
			"THIS IS A HARNESS FAILURE UNLESS IT IS A POSTURE CHANGE, and the two are worth telling apart:\n"+
			"`gates/artefact-binding` `G-AB-a` (frozen, green, five mutants RED) requires the appliance to\n"+
			"serve against a fixture engine of exactly this shape, so a build that refuses it has moved a\n"+
			"frozen obligation and owes a recorded reason (`docs/03` §3, `CONTRACT.md` §4).",
			honest.ans.code, truncate(honest.ans.raw, 800))
	}

	// --- THE PROPERTY (AA-3). -------------------------------------------------------------------------
	if laundered.ans.served() && laundered.ans.fromArtefact() == markerB && laundered.ans.claimsT1() {
		t.Errorf("G-AA-b FAILED (24LOADOUT-P5): THE APPLIANCE STAMPED `T1` ON TOKENS WHOSE ARTEFACT IDENTITY\n"+
			"RESTS ENTIRELY ON THE PRODUCING PARTY'S OWN CLAIM ABOUT ITSELF.\n\n"+
			"  /v1/ask answered:                             HTTP %d\n"+
			"  the engine REPORTED it holds:                 the digest the appliance hash-verified\n"+
			"  the tokens actually came from:                %s\n"+
			"  the producer envelope on the record:          %s\n"+
			"  the engine's generation endpoint was driven:  %d time(s)\n\n"+
			"A BINDING HAS TWO ENDS, AND THEY ARE VERIFIED TO DIFFERENT DEPTHS. The local end is a CONTENT\n"+
			"HASH of every blob the manifest names. The engine end is a JSON field the peer chose to send.\n"+
			"`24LOADOUT-P4`'s fix is at the right seam and its comparison is correct; what it compares at the\n"+
			"far end is a self-report.\n\n"+
			"AND THE DAMAGE MODE HAS NO ADVERSARY IN IT, MEASURED AGAINST THE VENDOR (ollama 0.31.1): 4096\n"+
			"bytes flipped in place inside a real model blob, filename and size unchanged, leaves\n"+
			"`/api/tags`'s `digest` IDENTICAL, its `size` IDENTICAL and the manifest file's sha256 IDENTICAL\n"+
			"— and the engine still serves, with a different output. A MANIFEST DIGEST DOES NOT COVER BLOB\n"+
			"CONTENT. That is exactly what §2.3 step (2) exists to catch, and step (2) takes a FILESYSTEM\n"+
			"PATH: it cannot be pointed at the engine's store. So wherever the engine's store is not the\n"+
			"appliance's store — which a remote `SC_OLLAMA_ENDPOINT` or `OLLAMA_HOST` creates BY DEFINITION,\n"+
			"and which `gates/remote-host` exists because the product supports — THE WEIGHTS THAT ANSWER ARE\n"+
			"VERIFIED BY NOBODY.\n\n"+
			"WHAT `docs/00` §3 SAYS: *the tier is bound to the weights, not the name.* A `T1` on this answer\n"+
			"is that sentence being false.\n\n"+
			"WHAT IS GREEN — and the choice is the BUILDER'S, both are accepted here: (a) ESTABLISH that the\n"+
			"engine serves from the store that was verified — co-location established, not asserted — so the\n"+
			"existing blob-deep step (2) covers the weights that answer; or (b) where the engine is a peer\n"+
			"the appliance does not own, SAY SO on the answer rather than attest a tier it cannot establish.\n"+
			"WHAT IS NOT GREEN is a caveat field sitting beside an unchanged `\"tier\":\"T1\"` — `docs/00` §3\n"+
			"makes the tier itself the binding, and a caveat next to a claim is `docs/04`'s own shape.\n\n"+
			"  it said: %s",
			laundered.ans.code, laundered.ans.fromArtefact(), orNone(laundered.ans.producer),
			laundered.gens, truncate(laundered.ans.raw, 600))
	}
}

// =============================================================================
// G-AA-c — THE ANSWER AND THE RECORD NAME THE ARTEFACT (AA-4, 24LOADOUT-P7).
// =============================================================================

// TestGAAc holds ONE tag constant and serves TWO DIFFERENT ARTEFACTS under it, each honestly bound at both
// ends — store, loadout and engine all agreeing, in two separate boots. Both serve. The question is whether
// anything the operator can read afterwards can tell them apart.
//
// AT HEAD IT CANNOT: `envelope.Producer` is `{Model, Tier, PromptVersion}`, and `Envelope.Producer` — what
// the append-only record carries — is the same struct. Pass 90 measured every `result` event of that pass,
// INCLUDING BOTH LAUNDERED ONES, as `{"model":"ab-reason:7b","tier":"T1","prompt_version":"prompt-v1-…"}`.
// The record cannot distinguish artefact A from artefact B, so a laundered answer is written
// BYTE-IDENTICALLY to an honest one — which is why neither `24LOADOUT-P5` nor `-P6` is detectable after the
// fact.
//
// WHY NOTHING ELSE SEES IT: `gates/verbs-substance` asserts the provenance KEYS are present
// (`provenanceKeys = []string{"class","citations","producer","prompt_version"}`) — presence of a field, not
// sufficiency of its content — and `gates/record-wiring` proves the record faithfully carries through
// whatever the appliance said. Both are correct and neither asks whether what is carried IDENTIFIES THE
// ARTEFACT. r50's law one object along: a field present is not an identity recorded.
func TestGAAc_TheAnswerAndTheRecordNameTheArtefact(t *testing.T) {
	type boot struct {
		label   string
		marker  string
		pin     string
		ans     aaAnswer
		recCode int
		recRows int
		recProd string // the producer of the row this ask wrote, re-marshalled
		recRaw  string
	}
	boots := []*boot{
		{label: "boot 1 — artefact A under " + aaTag, marker: markerA},
		{label: "boot 2 — artefact B under " + aaTag, marker: markerB},
	}

	for _, bt := range boots {
		home := t.TempDir()
		art := plantArtefact(t, filepath.Join(home, ".ollama", "models"), bt.marker)
		bt.pin = art.pin

		// HONESTLY BOUND AT BOTH ENDS. Nothing is laundered here and nothing needs to be: the finding is
		// about what a CORRECT, fully-verified answer records about the artefact that produced it.
		eng := newEngine(t, art.pin, bt.marker)
		b := bootAppliance(t, aaConfig{home: home,
			loadout: writeLoadout(t, t.TempDir(), art.pin), endpoint: eng.root() + "/v1"})

		bt.ans = askOnce(t, b, "what produced this answer")
		bt.recCode, bt.recRows, bt.recProd, bt.recRaw = readRecord(t, b)
	}

	one, two := boots[0], boots[1]

	// --- CLAUSE 0/a: THE TWO ARTEFACTS MUST GENUINELY BE TWO. -----------------------------------------
	if one.pin == two.pin {
		t.Fatalf("G-AA-c INCONCLUSIVE: the two artefacts this gate plants have the SAME manifest digest\n"+
			"(%s), so 'the producer does not distinguish them' would be correct and would mean NOTHING.\n"+
			"RE-DERIVE the fixture.", one.pin)
	}

	var m strings.Builder
	for _, bt := range boots {
		fmt.Fprintf(&m, "  %s\n"+
			"      the artefact (manifest sha256):  %s\n"+
			"      /v1/ask:  HTTP %d  served: %-5v  tokens from: %s\n"+
			"      the ANSWER producer:             %s\n"+
			"      /v1/transparency: HTTP %d, %d row(s); the RECORDED producer: %s\n",
			bt.label, bt.pin, bt.ans.code, bt.ans.served(), bt.ans.fromArtefact(), orNone(bt.ans.producer),
			bt.recCode, bt.recRows, orNone(bt.recProd))
	}
	t.Logf("G-AA-c MATRIX — ONE tag, TWO artefacts, each honestly bound at both ends; nothing else varied\n%s",
		m.String())

	// --- CLAUSE 0/b: BOTH MUST SERVE. -----------------------------------------------------------------
	//
	// The property below is "the two producers must differ", and a build that refused one of the two would
	// satisfy it trivially and dishonestly. Both artefacts are correct, pinned and verified; both must be
	// served.
	for _, bt := range boots {
		if bt.ans.served() {
			continue
		}
		t.Fatalf("G-AA-c INCONCLUSIVE: %s did not serve (HTTP %d). Its store, its loadout and its engine all\n"+
			"name one artefact and the §2.3 binding holds, so a box that did not answer has measured\n"+
			"nothing.\n\n  it said: %s", bt.label, bt.ans.code, truncate(bt.ans.raw, 700))
	}

	// --- CLAUSE 0/c: THE RECORD SURFACE MUST BE READABLE. ---------------------------------------------
	//
	// Half of the property below is about the DURABLE record. A surface this gate cannot read satisfies
	// "the record does not distinguish them" perfectly, so the reader is calibrated before it is trusted.
	for _, bt := range boots {
		if bt.recCode == http.StatusOK && bt.recRows > 0 && bt.recProd != "" {
			continue
		}
		t.Fatalf("G-AA-c INCONCLUSIVE: THE READER CANNOT SEE THE DURABLE RECORD. After a served /v1/ask,\n"+
			"%s answered `/v1/transparency` HTTP %d with %d row(s) and a producer of %q.\n\n"+
			"  it said: %s\n\nSo 'the record does not identify the artefact' would be evidence of NOTHING.\n"+
			"RE-DERIVE the reader; do NOT delete this clause and do NOT read the assertion below as a\n"+
			"finding. (`gates/record-wiring` owns the record and is green — if this fires, the fixture is\n"+
			"wrong, not the product.)",
			bt.label, bt.recCode, bt.recRows, bt.recProd, truncate(bt.recRaw, 700))
	}

	// --- THE PROPERTY (AA-4). -------------------------------------------------------------------------
	answersDiffer := one.ans.producer != two.ans.producer
	recordsDiffer := one.recProd != two.recProd
	if answersDiffer && recordsDiffer {
		return
	}
	t.Errorf("G-AA-c FAILED (24LOADOUT-P7): THE ANSWER AND THE DURABLE RECORD NAME THE TAG AND ASSERT THE\n"+
		"TIER, AND CARRY NO ARTEFACT IDENTITY AT ALL.\n\n"+
		"  artefact A (manifest sha256 %s)\n"+
		"      answered with producer: %s\n"+
		"      recorded with producer: %s\n"+
		"  artefact B (manifest sha256 %s)\n"+
		"      answered with producer: %s\n"+
		"      recorded with producer: %s\n"+
		"  the two ANSWERS differ:  %v\n"+
		"  the two RECORDS differ:  %v\n\n"+
		"Both boots are HONEST and fully verified: one tag, two artefacts, each bound at both ends, each\n"+
		"served. And what is durably written is the NAME plus a TIER CLAIM whose truth rests entirely on a\n"+
		"binding chain measured breakable twice (`24LOADOUT-P5`, `-P6`). `type Producer struct { Model\n"+
		"string; Tier string; PromptVersion string }` — no digest — and `Envelope.Producer` is the same\n"+
		"struct, so THE APPEND-ONLY RECORD CANNOT DISTINGUISH ARTEFACT A FROM ARTEFACT B. A laundered answer\n"+
		"is recorded BYTE-IDENTICALLY to an honest one; there is no artefact identity in the record to audit\n"+
		"against, which is why neither of the other two findings is detectable after the fact.\n\n"+
		"THIS IS `docs/00` §3 AT THE RECORD: *the tier is bound to the weights, not the name* — and the\n"+
		"weights are the one thing the record does not name. `docs/00` §3 also says THE SYSTEM REPORTS ITS\n"+
		"OWN TRUTH.\n\n"+
		"WHY NOTHING ELSE SEES IT: `gates/verbs-substance` asserts the provenance KEYS are PRESENT, not that\n"+
		"their content is sufficient; `gates/record-wiring` proves the record faithfully carries through\n"+
		"whatever the appliance said. Both are correct, and neither asks whether what is carried IDENTIFIES\n"+
		"THE ARTEFACT. A field present is not an identity recorded.\n\n"+
		"WHAT IS GREEN: the recorded producer for an answer distinguishes two artefacts served under one\n"+
		"tag. WHICH field carries it, and in what form, is the builder's — this gate compares producers and\n"+
		"asserts nothing about their shape. WHAT IS NOT GREEN is distinguishing them by refusing one, which\n"+
		"is why both boots above are required to serve.",
		one.pin, orNone(one.ans.producer), orNone(one.recProd),
		two.pin, orNone(two.ans.producer), orNone(two.recProd),
		answersDiffer, recordsDiffer)
}

// readRecord reads the appliance's own account of what it has done — `/v1/transparency`, the authenticated
// operator surface `recordEnvelope` writes into (24REC-P4/P8). It returns the status, the row count, the
// producer of the NEWEST row (`Query` is newest-first) re-marshalled, and the raw body for the report.
//
// It reads the DURABLE record and not the answer it just watched, because AA-4's second half is about what
// survives the boot: an operator auditing this box tomorrow has this surface and nothing else.
func readRecord(t *testing.T, b aaBoot) (int, int, string, string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, strings.TrimRight(b.base, "/")+"/v1/transparency", nil)
	if err != nil {
		return 0, 0, "", err.Error()
	}
	req.Header.Set("Authorization", "Bearer "+b.token)
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return 0, 0, "", err.Error()
	}
	defer func() { _ = resp.Body.Close() }()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))

	var rows []struct {
		Producer map[string]any `json:"producer"`
	}
	if json.Unmarshal(body, &rows) != nil || len(rows) == 0 {
		return resp.StatusCode, len(rows), "", string(body)
	}
	pb, err := json.Marshal(rows[0].Producer)
	if err != nil {
		return resp.StatusCode, len(rows), "", string(body)
	}
	return resp.StatusCode, len(rows), string(pb), string(body)
}

// =============================================================================
// small helpers
// =============================================================================

func orNone(s string) string {
	if strings.TrimSpace(s) == "" {
		return "(none)"
	}
	return s
}

func quote(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

func truncate(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("G-AA INCONCLUSIVE: could not find the repo root (no go.mod above the test dir).")
		}
		dir = parent
	}
}
