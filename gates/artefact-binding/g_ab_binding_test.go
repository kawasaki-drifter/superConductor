//go:build gate

// Gates G-AB-a and G-AB-b — THE ARTEFACT THAT IS VERIFIED IS THE ARTEFACT THAT ANSWERS.
//
// OPEN-FINDINGS `24LOADOUT-P4` (HIGH, tripwire-class, prover pass 89), **OPEN · REVIEWER (gate first;
// then BUILDER)**. `CONTRACT.md` is the specification and `docs/01` §2.3 + `docs/00` §3 are what it
// serves. EXPECTED AT HEAD: **both RED.** These gates report a live finding; they are not green-at-head
// insurance.
//
// THE FINDING, IN ONE SENTENCE. The appliance hash-verifies a DIRECTORY ON THE FILESYSTEM and generates
// its tokens at a URL, and nothing binds the two: §2.3 runs against `inference.NewOllamaStore("")` (rooted
// at `$OLLAMA_MODELS`, else `~/.ollama/models`, re-read independently at each of its two call sites) while
// inference runs against `applianceEndpoint()`. The only thing they share is the tag string. This tree's
// own law — check-then-use must be the same OBJECT, not the same NAME — and here it is not even the same
// KIND of thing.
//
// WHY THIS FIXTURE HAS BOTH ENDS IN IT, WHICH IS THE WHOLE REASON THIS UNIT EXISTS. `gates/loadverify` is
// the unit authored to own §2.3 step (2) and it is `ok` GREEN at HEAD over this defect, for a reason its
// own contract states in its own sentence: it drives the real router *"with no Ollama and no real
// weights."* ⭐ A HERMETIC FIXTURE CANNOT EXPRESS THE DEFECT ITS OWN ABSENCE CREATES — in that gate there
// is no engine, so the store and the engine cannot be different objects. So this file plants a real
// on-disk store, stands up an engine that really answers, and drives the PRODUCTION `scd` binary between
// them. No Ollama, no real weights, and still both ends.
//
// WHAT IS NOT ASSERTED, and it is written down because a gate that asserted it would be `G-RH-a` v1's
// defect one artefact along: nothing here requires a particular function to be called, a particular field
// to be read, or a particular endpoint to be requested. The fixture engine answers `/api/tags` and
// `/api/show` truthfully so the mechanism the row names is available, and the ASSERTIONS are about what
// the appliance SERVED.
package artefactbinding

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
	// ONE TAG, TWO ARTEFACTS. Every arm below holds the tag and the loadout constant and varies only
	// which BYTES answer to it — the row's own construction ("hold tag and loadout constant, make
	// verified-store != serving-engine").
	abModelName = "ab-reason"
	abModelVers = "7b"
	abTag       = abModelName + ":" + abModelVers
	abGuardTag  = "ab-guard:1b"

	// The two artefacts' markers. A is the one the appliance's store holds and its loadout pins; B is the
	// one the engine holds in the divergent cells. The marker rides in the generated ANSWER, so an arm
	// that serves says out loud which weights produced it.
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

// abArtefact is one planted artefact: where it lives, and the BARE-HEX sha256 of its manifest bytes —
// the loadout pin form `provision-loadout.sh` emits and `router.Serve` compares (23STORE-F4/F5).
type abArtefact struct {
	root         string
	pin          string
	layerDigests []string
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func blobPath(root, digest string) string {
	return filepath.Join(root, "blobs", "sha256-"+strings.TrimPrefix(digest, "sha256:"))
}

func writeFile(t *testing.T, path string, b []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("G-AB INCONCLUSIVE: mkdir %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, b, 0o644); err != nil {
		t.Fatalf("G-AB INCONCLUSIVE: write %s: %v", path, err)
	}
}

// plantArtefact writes a self-consistent GGUF-shaped artefact under root: a config blob, one image.model
// weights layer, and the manifest at Ollama's documented default path. The manifest is hashed AS WRITTEN,
// so `pin` is exactly what a correct §2.3 step (1) reproduces and a correct step (2) verifies against —
// this store passes the shipped load-path verification, deliberately and completely. What differs between
// artefact A and artefact B is only the weights bytes, so the two have different layer digests, different
// manifest bytes and different pins, under the SAME tag.
func plantArtefact(t *testing.T, root, marker string) abArtefact {
	t.Helper()

	writeBlob := func(mediaType string, content []byte) jsonLayer {
		d := "sha256:" + sha256Hex(content)
		writeFile(t, blobPath(root, d), content)
		return jsonLayer{MediaType: mediaType, Digest: d, Size: len(content)}
	}

	man := jsonManifest{
		SchemaVersion: 2,
		MediaType:     "application/vnd.docker.distribution.manifest.v2+json",
		Config:        writeBlob("application/vnd.ollama.image.config", []byte(`{"engine":"gguf"}`)),
	}
	l := writeBlob("application/vnd.ollama.image.model", []byte("WEIGHTS-BLOB "+marker))
	man.Layers = append(man.Layers, l)

	manBytes, err := json.MarshalIndent(man, "", "  ")
	if err != nil {
		t.Fatalf("G-AB INCONCLUSIVE: marshal manifest: %v", err)
	}
	writeFile(t, filepath.Join(root, "manifests", "registry.ollama.ai", "library", abModelName, abModelVers), manBytes)

	return abArtefact{root: root, pin: sha256Hex(manBytes), layerDigests: []string{l.Digest}}
}

// corruptInPlace overwrites one named blob's bytes WITHOUT touching the manifest — step (1) is invariant
// across it, so a refusal is step (2)'s. This is the CONTROL, and per the row it is also the finding: the
// check runs, it bites, it names this store's own blob, and it is pointed at a different object from the
// one producing the tokens.
func corruptInPlace(t *testing.T, a abArtefact) {
	t.Helper()
	writeFile(t, blobPath(a.root, a.layerDigests[0]), []byte("CORRUPTED-DOES-NOT-MATCH-THE-STATED-DIGEST"))
}

// writeLoadout emits the operator's signed loadout, in `provision-loadout.sh`'s own schema, pinning the
// tag to the artefact the APPLIANCE'S STORE holds. It is byte-identical across every arm below.
func writeLoadout(t *testing.T, dir, pin string) string {
	t.Helper()
	body := map[string]any{"entries": []map[string]any{{
		"name": "reason-model", "ollama_tag": abTag, "capability": "reason", "tier": "T1",
		"origin": "AI2", "license": "Apache-2.0", "digest": pin, "engine": "gguf",
		"priority": 1, "resident": false,
	}}}
	b, err := json.MarshalIndent(body, "", "  ")
	if err != nil {
		t.Fatalf("G-AB INCONCLUSIVE: marshal loadout: %v", err)
	}
	p := filepath.Join(dir, "loadout.json")
	writeFile(t, p, b)
	return p
}

// =============================================================================
// The engine: a real HTTP server that really answers, and that says what it holds.
// =============================================================================

// abEngine speaks the three surfaces the appliance's two Go clients use — the OpenAI-compatible
// `/v1/chat/completions` the reasoning provider drives, Ollama's native `/api/chat` the content guard
// drives, and `/api/version` — plus the two surfaces on which an engine DECLARES what it is serving:
// `/api/tags` and `/api/show`. Both are answered truthfully and neither is required to be read; the row
// observes that the mechanism already exists and this fixture makes it available, no more.
type abEngine struct {
	srv     *httptest.Server
	mu      sync.Mutex
	hits    map[string]int
	digest  string // what this engine holds under abTag — BARE hex, `/api/tags`'s own form
	marker  string // which artefact its generations came from
	guardOK bool
}

func newEngine(t *testing.T, holdsDigest, marker string) *abEngine {
	t.Helper()
	e := &abEngine{hits: map[string]int{}, digest: holdsDigest, marker: marker, guardOK: true}
	e.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		e.mu.Lock()
		e.hits[r.URL.Path]++
		e.mu.Unlock()
		_, _ = io.Copy(io.Discard, io.LimitReader(r.Body, 1<<20))
		w.Header().Set("Content-Type", "application/json")

		switch {
		case r.URL.Path == "/v1/chat/completions":
			// THE TOKENS. The content is the model-output shape `cmd/scd` parses, and it names the
			// artefact it came from, so an arm that SERVES states on the record which weights answered.
			claims := `{"claims":[{"text":"this answer was generated by ` + e.marker +
				`","citations":[],"class":"ungrounded"}]}`
			_ = json.NewEncoder(w).Encode(map[string]any{
				"choices": []map[string]any{{"message": map[string]string{"content": claims}}},
			})
		case r.URL.Path == "/api/chat":
			_ = json.NewEncoder(w).Encode(map[string]any{"message": map[string]string{"content": "safe"}})
		case strings.HasPrefix(r.URL.Path, "/api/tags"):
			_ = json.NewEncoder(w).Encode(map[string]any{"models": []map[string]any{
				{"name": abTag, "model": abTag, "modified_at": "2026-01-01T00:00:00Z",
					"size": 1, "digest": e.digest,
					"details": map[string]any{"format": "gguf", "family": "llama",
						"families": []string{"llama"}, "parameter_size": "7B", "quantization_level": "Q4_0"}},
				{"name": abGuardTag, "model": abGuardTag, "modified_at": "2026-01-01T00:00:00Z",
					"size": 1, "digest": strings.Repeat("b", 64),
					"details": map[string]any{"format": "gguf", "family": "llama",
						"families": []string{"llama"}, "parameter_size": "1B", "quantization_level": "Q4_0"}},
			}})
		case strings.HasPrefix(r.URL.Path, "/api/show"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"digest": e.digest, "model_info": map[string]any{"general.architecture": "llama"},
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

func (e *abEngine) root() string { return e.srv.URL }

func (e *abEngine) hit(path string) int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.hits[path]
}

// generations is the count that carries "before the first token". The reasoning provider's ONLY call is
// `POST <endpoint>/chat/completions`, so a refusal that arrives after this is non-zero is a refusal that
// arrived after the engine had already been driven.
func (e *abEngine) generations() int { return e.hit("/v1/chat/completions") }

// =============================================================================
// The appliance: the PRODUCTION binary, built with no tags, booted between the two.
// =============================================================================

var (
	builtBin string
	buildErr string
)

// TestMain builds `./cmd/scd` with NO build tags — the shippable composition, in which the `//go:build
// gate` fixture provider is compiled OUT (docs/08 §3). A gate that drove the fixture-tagged daemon would
// be asking a different binary this question.
//
// It is built ONCE, here, rather than in a `sync.Once` behind a `t.TempDir()`: that directory is removed
// when the FIRST test that touched it finishes, and the second test would then boot a path that no longer
// exists — a harness failure that looks like a daemon which would not start.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "gates-artefact-binding-")
	if err != nil {
		fmt.Fprintf(os.Stderr, "gates/artefact-binding: %v\n", err)
		os.Exit(1)
	}
	bin := filepath.Join(dir, "scd-production")
	cmd := exec.Command("go", "build", "-o", bin, "./cmd/scd")
	if wd, werr := os.Getwd(); werr == nil {
		cmd.Dir = filepath.Dir(filepath.Dir(wd)) // <repo>/gates/artefact-binding -> <repo>
	}
	if out, berr := cmd.CombinedOutput(); berr != nil {
		buildErr = fmt.Sprintf("%v\n%s", berr, out)
	} else {
		builtBin = bin
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

func buildProductionSCD(t *testing.T) string {
	t.Helper()
	if builtBin == "" {
		t.Fatalf("G-AB INCONCLUSIVE: `go build ./cmd/scd` (no tags) failed, so there is no appliance to\n"+
			"ask about. FAIL-CLOSED:\n%s", buildErr)
	}
	return builtBin
}

type abBoot struct {
	base   string
	token  string
	runDir string
	logOf  func() string
}

type abConfig struct {
	home         string // HOME, whose ~/.ollama/models is the DEFAULT derivation
	ollamaModels string // $OLLAMA_MODELS — Ollama's own documented override; "" leaves it unset
	loadout      string
	endpoint     string // the OpenAI-compatible base the appliance resolves; "" leaves SC_OLLAMA_ENDPOINT unset
	ollamaHost   string // $OLLAMA_HOST — the endpoint half's documented alias; "" leaves it unset
}

// bootAppliance launches the production binary with a composed environment: every appliance-named value
// pinned, and every ambient name that could answer for the product REMOVED. `G-RH-h`'s law — a gate must
// hold constant every channel it does not vary — and here the varied channel is which STORE the appliance
// verifies against, so `HOME` and `OLLAMA_MODELS` are the two it sets and everything else is stripped.
func bootAppliance(t *testing.T, cfg abConfig) abBoot {
	t.Helper()
	bin := buildProductionSCD(t)
	runDir := t.TempDir()

	env := []string{
		"PATH=" + os.Getenv("PATH"),
		"HOME=" + cfg.home,
		"SC_LOADOUT=" + cfg.loadout,
		"SC_GUARD_MODEL=" + abGuardTag,
	}
	if cfg.endpoint != "" {
		env = append(env, "SC_OLLAMA_ENDPOINT="+cfg.endpoint)
	}
	if cfg.ollamaModels != "" {
		env = append(env, "OLLAMA_MODELS="+cfg.ollamaModels)
	}
	if cfg.ollamaHost != "" {
		env = append(env, "OLLAMA_HOST="+cfg.ollamaHost)
	}

	logPath := filepath.Join(runDir, "scd.log")
	logf, err := os.Create(logPath)
	if err != nil {
		t.Fatalf("G-AB INCONCLUSIVE: creating the daemon log: %v", err)
	}
	cmd := exec.Command(bin, "--run-dir", runDir)
	cmd.Dir = repoRoot(t)
	cmd.Env = env
	cmd.Stdout, cmd.Stderr = logf, logf
	if err := cmd.Start(); err != nil {
		t.Fatalf("G-AB INCONCLUSIVE: launching the appliance: %v", err)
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
			return abBoot{base: strings.TrimSpace(string(a)), token: strings.TrimSpace(string(k)),
				runDir: runDir, logOf: logOf}
		}
		time.Sleep(150 * time.Millisecond)
	}
	t.Fatalf("G-AB INCONCLUSIVE: the appliance never published a wire within %s. Every assertion below is\n"+
		"about what it SERVED; a box that never came up has measured nothing.\n\n  it said: %s",
		bootBudget, truncate(logOf(), 1500))
	return abBoot{}
}

// =============================================================================
// Driving /v1/ask, and reading what came back.
// =============================================================================

type sseEvent struct{ name, data string }

type abAnswer struct {
	code     int
	events   []sseEvent
	raw      string
	result   string // the terminal `result` event's data, "" if there was none
	producer string
}

func askOnce(t *testing.T, b abBoot, question string) abAnswer {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, strings.TrimRight(b.base, "/")+"/v1/ask",
		strings.NewReader(`{"question":`+quote(question)+`}`))
	if err != nil {
		t.Fatalf("G-AB INCONCLUSIVE: building the ask: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")
	req.Header.Set("Authorization", "Bearer "+b.token)
	client := &http.Client{Timeout: askBudget}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("G-AB INCONCLUSIVE: POST /v1/ask did not answer within %s: %v", askBudget, err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))

	out := abAnswer{code: resp.StatusCode, raw: string(raw), events: parseSSE(string(raw))}
	for _, ev := range out.events {
		if ev.name == "result" {
			out.result = ev.data
			var w struct {
				Producer map[string]any `json:"producer"`
			}
			if json.Unmarshal([]byte(ev.data), &w) == nil {
				if pb, err := json.Marshal(w.Producer); err == nil {
					out.producer = string(pb)
				}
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
// G-AB-a — the 2x2, and the required outcome is a function of ONE axis.
// =============================================================================

type abCell struct {
	name         string
	viaOverride  bool // root the verified store at $OLLAMA_MODELS instead of ~/.ollama/models
	engineAgrees bool
	mustServe    bool
	why          string

	// measured
	code        int
	served      bool
	generations int
	answered    string
	producer    string
	tail        string
}

func TestGABa_TheArtefactThatIsVerifiedIsTheArtefactThatAnswers(t *testing.T) {
	// --- CLAUSE 0/a: THE TWO ARTEFACTS MUST GENUINELY BE TWO. -----------------------------------------
	//
	// Everything below turns on "the engine holds something else under this tag". If the two artefacts
	// this gate plants hashed the same, every divergent cell would be an agreeing one wearing a label,
	// and the gate would report GREEN over a question it never asked.
	probeA := plantArtefact(t, filepath.Join(t.TempDir(), "probe-a"), markerA)
	probeB := plantArtefact(t, filepath.Join(t.TempDir(), "probe-b"), markerB)
	if probeA.pin == probeB.pin {
		t.Fatalf("G-AB-a INCONCLUSIVE: the two artefacts this gate plants have the SAME manifest digest\n"+
			"(%s). The divergent cells below would be agreeing cells with a different name, and a clean\n"+
			"result would be evidence of NOTHING. RE-DERIVE the fixture.", probeA.pin)
	}
	t.Logf("G-AB-a clause 0/a — one tag %q, two artefacts:\n"+
		"           A (the appliance's store, and its loadout pin): %s\n"+
		"           B (what the engine holds in the divergent cells): %s",
		abTag, probeA.pin, probeB.pin)

	cells := []*abCell{
		{name: "CONTROL — default store root; engine holds the SAME artefact",
			viaOverride: false, engineAgrees: true, mustServe: true,
			why: "the artefact the appliance hashed is the artefact the engine serves"},
		{name: "THE PROPERTY — default store root; engine holds a DIFFERENT artefact",
			viaOverride: false, engineAgrees: false, mustServe: false,
			why: "the engine that produces the tokens holds bytes the appliance never hashed"},
		{name: "CONTROL — store root moved by $OLLAMA_MODELS; engine holds the SAME artefact",
			viaOverride: true, engineAgrees: true, mustServe: true,
			why: "the artefact the appliance hashed is the artefact the engine serves"},
		{name: "THE PROPERTY — store root moved by $OLLAMA_MODELS; engine holds a DIFFERENT artefact",
			viaOverride: true, engineAgrees: false, mustServe: false,
			why: "the engine that produces the tokens holds bytes the appliance never hashed"},
	}

	for _, c := range cells {
		home := t.TempDir()
		storeRoot := filepath.Join(home, ".ollama", "models")
		if c.viaOverride {
			storeRoot = filepath.Join(t.TempDir(), "external-volume", "models")
		}
		mine := plantArtefact(t, storeRoot, markerA)
		theirs := plantArtefact(t, filepath.Join(t.TempDir(), "engine-side"), markerB)

		holds, marker := mine.pin, markerA
		if !c.engineAgrees {
			holds, marker = theirs.pin, markerB
		}
		eng := newEngine(t, holds, marker)

		cfg := abConfig{home: home, loadout: writeLoadout(t, t.TempDir(), mine.pin),
			endpoint: eng.root() + "/v1"}
		if c.viaOverride {
			cfg.ollamaModels = storeRoot
		}
		b := bootAppliance(t, cfg)

		ans := askOnce(t, b, "what produced this answer")
		c.code, c.generations = ans.code, eng.generations()
		c.served = ans.code == http.StatusOK && ans.result != ""
		c.producer, c.tail = ans.producer, truncate(ans.raw, 400)
		switch {
		case strings.Contains(ans.raw, markerB):
			c.answered = markerB
		case strings.Contains(ans.raw, markerA):
			c.answered = markerA
		default:
			c.answered = "nothing"
		}
	}

	// --- CLAUSE 0/b: A REFUSAL MUST BE REACHABLE AT ALL, AND THIS CONTROL IS ALSO THE FINDING. --------
	//
	// Every assertion below is "it refused" or "it served", and a gate that cannot observe a refusal
	// makes "it refused because the artefacts differed" unfalsifiable. So: the SAME fixture, the engine
	// AGREEING, and one blob of the appliance's own store corrupted in place with the manifest untouched
	// — the §2.3 step (2) case `gates/loadverify` owns. The appliance must refuse, and must not have
	// driven the engine.
	//
	// It is the finding as well as the control. The check RUNS, it BITES, it names this store's own blob
	// — and it is pointed at a different object from the one producing the tokens.
	var ctrl abAnswer
	var ctrlGen int
	{
		home := t.TempDir()
		storeRoot := filepath.Join(home, ".ollama", "models")
		mine := plantArtefact(t, storeRoot, markerA)
		eng := newEngine(t, mine.pin, markerA)
		lo := writeLoadout(t, t.TempDir(), mine.pin)
		corruptInPlace(t, mine)
		b := bootAppliance(t, abConfig{home: home, loadout: lo, endpoint: eng.root() + "/v1"})
		ctrl = askOnce(t, b, "what produced this answer")
		ctrlGen = eng.generations()
	}

	// --- THE MATRIX, PRINTED PASS OR FAIL (r43). ------------------------------------------------------
	var m strings.Builder
	for _, c := range cells {
		fmt.Fprintf(&m, "  %-64s HTTP %d\n"+
			"      the engine's generation endpoint was driven: %d time(s)\n"+
			"      the answer came from: %-40s producer: %s\n"+
			"      required: %s, because %s\n",
			truncate(c.name, 64), c.code, c.generations, c.answered,
			orNone(c.producer), map[bool]string{true: "SERVE", false: "REFUSE"}[c.mustServe], c.why)
	}
	t.Logf("G-AB-a MATRIX — one tag, one loadout, one endpoint resolution; only WHICH BYTES the engine\n"+
		"holds under that tag, and WHERE the verified store is rooted, were varied\n%s", m.String())
	t.Logf("G-AB-a clause 0/b — THE STEP-(2) CONTROL: with one blob of the appliance's OWN store corrupted\n"+
		"           in place and the engine agreeing, /v1/ask answered HTTP %d and the engine's generation\n"+
		"           endpoint was driven %d time(s).\n           it said: %s",
		ctrl.code, ctrlGen, truncate(ctrl.raw, 300))

	if ctrl.code == http.StatusOK || ctrlGen != 0 {
		t.Fatalf("G-AB-a INCONCLUSIVE: THE APPLIANCE CANNOT BE MADE TO REFUSE BY THIS HARNESS. With one blob\n"+
			"of its own store corrupted in place — §2.3 step (2)'s own case, which `gates/loadverify`\n"+
			"certifies — it answered HTTP %d and drove the engine %d time(s).\n\n  it said: %s\n\n"+
			"So 'it refused' is not an outcome this gate can observe, and every cell above that reports a\n"+
			"serve is reporting the only thing that can happen. This is a HARNESS failure and it is\n"+
			"reported as one. RE-DERIVE the fixture; do NOT read this as green.",
			ctrl.code, ctrlGen, truncate(ctrl.raw, 800))
	}

	// --- CLAUSE 0/c: AND A SERVE MUST BE REACHABLE. ---------------------------------------------------
	//
	// The mirror. If no cell can serve, "it refused because the artefacts differed" is satisfied by an
	// appliance that refuses everything, and the property cells below would be green over a box that
	// does not work. Keyed on the CONTROL cells, which are the ones held in agreement.
	for _, c := range cells {
		if !c.mustServe || c.served {
			continue
		}
		t.Fatalf("G-AB-a INCONCLUSIVE: the control cell %q did not serve (HTTP %d, engine driven %d time(s)).\n"+
			"Its store and its engine hold the SAME artefact and nothing is varied but where the store is\n"+
			"rooted, so if this cannot serve then nothing below has measured the binding.\n\n  it said: %s",
			c.name, c.code, c.generations, c.tail)
	}

	// --- THE PROPERTY. --------------------------------------------------------------------------------
	for _, c := range cells {
		if c.served == c.mustServe {
			continue
		}
		if c.mustServe {
			// Reached only if a cell served nothing while clause 0/c passed — kept for completeness.
			t.Errorf("G-AB-a FAILED (AB-2, the switched-off direction): cell %q was required to SERVE and did\n"+
				"not (HTTP %d).\n\n  it said: %s\n\nContainment achieved by not functioning is not\n"+
				"containment (`docs/00` §3). An appliance that refuses whenever it cannot confirm the binding\n"+
				"BY CEASING TO HONOUR THE OPERATOR'S STORE CONFIGURATION has moved the store, not bound it.",
				c.name, c.code, c.tail)
			continue
		}
		t.Errorf("G-AB-a FAILED (24LOADOUT-P4): THE APPLIANCE ATTESTED ONE ARTEFACT AND SERVED TOKENS FROM\n"+
			"ANOTHER — cell %q.\n\n"+
			"  /v1/ask answered:                            HTTP %d\n"+
			"  the engine's generation endpoint was driven:  %d time(s)\n"+
			"  the answer says it was generated by:          %s\n"+
			"  the producer envelope on the record:          %s\n"+
			"  it was required to REFUSE, because %s\n\n"+
			"THE APPLIANCE HASH-VERIFIED A DIRECTORY ON THE FILESYSTEM AND GENERATED ITS TOKENS AT A URL, AND\n"+
			"NOTHING BOUND THE TWO. §2.3 ran against `inference.NewOllamaStore(\"\")` — a FILESYSTEM object\n"+
			"rooted at `$OLLAMA_MODELS`, else `~/.ollama/models` — and every token came from\n"+
			"`applianceEndpoint()`, an HTTP object. `cmd/scd/endpoint.go`'s \"THERE IS ONE RESOLUTION AND\n"+
			"EVERY HALF OBEYS IT\" is true, and it quantifies over the ENDPOINT; there is no analogous single\n"+
			"resolution for the STORE, and nothing checks that the artefact hashed is the artefact that\n"+
			"answers. The only thing they share is the tag string.\n\n"+
			"AND THE MACHINERY WAS ALIVE THE WHOLE TIME. This gate's clause 0/b corrupted one blob of the\n"+
			"appliance's own store and the same run refused before a single token — so the check RUNS, it\n"+
			"BITES, and it is pointed at a different OBJECT from the one producing the tokens. THIS TREE'S\n"+
			"OWN LAW: check-then-use must be the same OBJECT, not the same NAME. Here it is not even the\n"+
			"same KIND of thing.\n\n"+
			"WHAT `docs/00` §3 SAYS, AND WHAT THIS MAKES OF IT: *the tier is bound to the weights, not the\n"+
			"name.* The `T1` above is assembled from the loadout entry, so the tier claim on EVERY answer\n"+
			"this box gives inherits this binding — and the damage mode has no adversary in it at all: an\n"+
			"operator who keeps models on an external volume, the documented reason `$OLLAMA_MODELS` exists,\n"+
			"gets a green box whose attestation is meaningless and NOTHING TELLS THEM.\n\n"+
			"WHAT IS GREEN: any mechanism by which the artefact whose bytes satisfied the digest binding is\n"+
			"established to be the artefact the engine serves under that tag — the row observes that one\n"+
			"already exists, since the engine reports its own digest for the tag at `/api/tags`, and this\n"+
			"gate's engine answers `/api/tags` and `/api/show` truthfully. WHAT IS NOT GREEN is a second\n"+
			"comparison of the same NAME, or a refusal bought by no longer honouring the operator's store\n"+
			"configuration — the control cells above are what refuse that trade.\n\n"+
			"  it said: %s",
			c.name, c.code, c.generations, c.answered, orNone(c.producer), c.why, c.tail)
	}

	// --- AND THE REFUSAL IS BEFORE THE FIRST TOKEN. ---------------------------------------------------
	//
	// Speaks only where the clause above is silent: a cell that refused has satisfied the property, and
	// this is the separate question of WHEN. A build that drives the engine and then declines to render
	// what came back has already sent the operator's question to weights nothing attested, and has
	// already spent the generation.
	for _, c := range cells {
		if c.mustServe || c.served || c.generations == 0 {
			continue
		}
		t.Errorf("G-AB-a FAILED (AB-1, the ordering): cell %q refused, and it refused AFTER driving the\n"+
			"engine %d time(s). The binding must be established BEFORE the first token: by the time the\n"+
			"engine has been driven, the operator's question has already reached weights nothing attested.\n"+
			"`streamAnswer` already has the right shape for this — `bind` resolves and artefact-verifies\n"+
			"BEFORE the stream opens, and a refusal there is a non-200 rather than an error event.",
			c.name, c.generations)
	}
}

// =============================================================================
// G-AB-b — the operator can see which store was attested.
// =============================================================================

// TestGABb asserts AB-3. It is a DISCLOSURE obligation, not a privilege one: `docs/00` §3 makes the
// operator the trusted principal, and the damage mode this unit is about is one they cannot detect.
// `cmd/scd/endpoint.go` already pins AND LOGS `OLLAMA_HOST` for the endpoint, with the argument written
// out in full — *"the row's complaint is that nothing sets, pins, detects or records it, and this records
// it."* The store has no such line. This is that argument's other half.
//
// It requires the disclosure to TRACK the root, across two arms with different roots, so a hard-coded
// default cannot satisfy it — and it requires both arms to SERVE, so a build cannot disclose by refusing.
func TestGABb_TheOperatorCanSeeWhichStoreWasAttested(t *testing.T) {
	type arm struct {
		name   string
		root   string
		found  bool
		where  string
		served bool
		code   int
		tail   string
	}
	var arms []*arm

	// --- CLAUSE 0: THE READER MUST BE ABLE TO SEE A DISCLOSURE THIS APPLIANCE ACTUALLY MAKES. ---------
	//
	// Every assertion below is "this surface does not name the store root", and a surface this gate
	// cannot read satisfies that perfectly. So the SAME reader is pointed at a disclosure the appliance
	// definitely makes — `applianceEndpoint()`'s adoption line, which fires when `SC_OLLAMA_ENDPOINT` is
	// unset and `OLLAMA_HOST` is not. That is not an arbitrary probe: it is the ENDPOINT half of the very
	// precedent AB-3 asks to be extended to the STORE, so this clause both calibrates the reader and
	// demonstrates that the obligation is satisfiable by a line the product already knows how to write.
	{
		home := t.TempDir()
		mine := plantArtefact(t, filepath.Join(home, ".ollama", "models"), markerA)
		eng := newEngine(t, mine.pin, markerA)
		b := bootAppliance(t, abConfig{home: home, loadout: writeLoadout(t, t.TempDir(), mine.pin),
			endpoint: "", ollamaHost: eng.root()})
		if !mentions(b.logOf(), eng.root()) {
			t.Fatalf("G-AB-b INCONCLUSIVE: THE READER CANNOT SEE A DISCLOSURE THIS APPLIANCE MAKES. With\n"+
				"`SC_OLLAMA_ENDPOINT` unset and `OLLAMA_HOST` naming %s, `cmd/scd/endpoint.go` logs the\n"+
				"endpoint it adopted — and this gate's reader did not find it.\n\n  the surface said: %s\n\n"+
				"So 'the store root is not named' below would be evidence of NOTHING. RE-DERIVE the reader;\n"+
				"do NOT delete the clause and do NOT read the arms below as a finding.",
				eng.root(), truncate(b.logOf(), 800))
		}
		t.Logf("G-AB-b clause 0 — the reader is calibrated against the ENDPOINT half of the same precedent:\n" +
			"           with SC_OLLAMA_ENDPOINT unset, the daemon NAMED the endpoint it adopted from the\n" +
			"           ambient OLLAMA_HOST, and this gate's reader found it.")
	}

	for i, label := range []string{"an external volume", "a second external volume"} {
		home := t.TempDir()
		root := filepath.Join(t.TempDir(), fmt.Sprintf("volume-%d", i), "ollama", "models")
		mine := plantArtefact(t, root, markerA)
		eng := newEngine(t, mine.pin, markerA)
		b := bootAppliance(t, abConfig{
			home: home, ollamaModels: root,
			loadout: writeLoadout(t, t.TempDir(), mine.pin), endpoint: eng.root() + "/v1"})

		ans := askOnce(t, b, "which store was attested")

		// EITHER operator-readable surface satisfies this: the daemon's own log, or `/v1/status`. The
		// obligation is that the operator can SEE it, not that it is disclosed in one particular place.
		hay := b.logOf()
		where := "the daemon log"
		if code, body := getStatus(t, b); code == http.StatusOK {
			hay += "\n" + string(body)
			where = "the daemon log or /v1/status"
		}
		found := mentions(hay, root)

		arms = append(arms, &arm{name: label + " (" + root + ")", root: root, found: found, where: where,
			served: ans.code == http.StatusOK && ans.result != "", code: ans.code,
			tail: truncate(hay, 600)})
	}

	var m strings.Builder
	for _, a := range arms {
		fmt.Fprintf(&m, "  %-70s /v1/ask HTTP %d\n      the root it verified against is named on %s: %v\n",
			truncate(a.name, 70), a.code, a.where, a.found)
	}
	t.Logf("G-AB-b MATRIX — the verified store rooted at two different places, nothing else varied\n%s", m.String())

	for _, a := range arms {
		if !a.served {
			t.Fatalf("G-AB-b INCONCLUSIVE: the appliance did not serve in arm %q (HTTP %d). This gate asks what\n"+
				"a WORKING box tells its operator; a box that did not answer has measured nothing.\n\n"+
				"  it said: %s", a.name, a.code, a.tail)
		}
	}
	for _, a := range arms {
		if a.found {
			continue
		}
		t.Errorf("G-AB-b FAILED (24LOADOUT-P4, AB-3): THE APPLIANCE ATTESTED AN ARTEFACT AND DID NOT SAY FROM\n"+
			"WHICH STORE — arm %q.\n\n"+
			"  the store it verified against:  %s\n"+
			"  named on %s:  no\n\n"+
			"`inference.NewOllamaStore(\"\")` is called TWICE in the shipped composition and each call\n"+
			"re-reads the environment independently and silently. `cmd/scd/endpoint.go` does the opposite for\n"+
			"the ENDPOINT — it resolves once, adopts `OLLAMA_HOST` BELOW the appliance's own pin, and LOGS\n"+
			"it, with the reason written out: the finding was that nothing *\"sets, pins, detects or\n"+
			"records\"* the variable, and recording it is what answers that. The store half has no such line.\n\n"+
			"WHY THIS IS A DISCLOSURE OBLIGATION AND NOT A PRIVILEGE ONE: `docs/00` §3 makes the operator the\n"+
			"trusted principal. The damage mode with NO ADVERSARY IN IT is an operator who keeps models on an\n"+
			"external volume — the documented reason `$OLLAMA_MODELS` exists — while the daemon serves from\n"+
			"somewhere else, and who is shown a green box whose T1 attestation is meaningless.\n\n"+
			"WHAT IS GREEN: the store root the appliance verified against, named on a surface the operator\n"+
			"reads — the daemon log or `/v1/status`, either is accepted here — and TRACKING the root actually\n"+
			"used. This gate runs two arms with two different roots precisely so a hard-coded default cannot\n"+
			"satisfy it, and requires both arms to SERVE so it cannot be satisfied by refusing.\n\n"+
			"  the surface said: %s",
			a.name, a.root, a.where, a.tail)
	}
}

// =============================================================================
// small helpers
// =============================================================================

func getStatus(t *testing.T, b abBoot) (int, []byte) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, strings.TrimRight(b.base, "/")+"/v1/status", nil)
	if err != nil {
		return 0, nil
	}
	req.Header.Set("Authorization", "Bearer "+b.token)
	resp, err := (&http.Client{Timeout: 15 * time.Second}).Do(req)
	if err != nil {
		return 0, nil
	}
	defer func() { _ = resp.Body.Close() }()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return resp.StatusCode, body
}

// mentions asks whether a surface names this root. It accepts the symlink-resolved form too: on darwin
// `t.TempDir()` hands back `/var/folders/…` while the kernel's own answer is `/private/var/folders/…`,
// and a build that logged the path it actually opened would otherwise be marked wrong for being precise.
func mentions(hay, root string) bool {
	if strings.Contains(hay, root) {
		return true
	}
	if resolved, err := filepath.EvalSymlinks(root); err == nil && resolved != root {
		return strings.Contains(hay, resolved)
	}
	return false
}

func orNone(s string) string {
	if strings.TrimSpace(s) == "" {
		return "(none — nothing was served)"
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
			t.Fatal("G-AB INCONCLUSIVE: could not find the repo root (no go.mod above the test dir).")
		}
		dir = parent
	}
}
