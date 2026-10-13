//go:build gate

// Gate unit gates/verbs-substance — the Ask/Report verbs stream a GROUNDED answer of record and cannot
// launder an ungroundable claim as sourced, observed against the REAL fixture-tagged binary. BUILD-QUEUE
// Phase 2; docs/07-APP-API.md §4-§5; docs/08-MODEL-BOUNDARY.md §3; gates/verbs-substance/CONTRACT.md.
//
// Written against committed docs WITHOUT reading any verb-substance implementation — there is none: the six
// POST routes in cmd/scd return handleVerbNotBuilt's honest 501; agent.ModelProvider is absent; AssembleAnswer
// / AssembleReport are dead A03 exports. These gates are RED until the agent loop, the ModelProvider seam, the
// //go:build gate fixture provider + corpus, and the streaming /v1/ask + /v1/report handlers exist. That is
// the correct starting state (gates/README.md): the gate is frozen from here; the builder builds to it.
//
// It boots the app daemon from a CLEAN CLONE of HEAD via `just run` with SCD_BUILD_TAGS=gate. docs/08 §3: the
// fixture-tagged build swaps in a deterministic scripted agent.ModelProvider at the composition root, so the
// model's proposed claims are fixed while retrieval, grounding, the SSE encoder and provenance stamping are the
// REAL production wiring under test. This gate observes EFFECTS at the terminal SSE envelope — never a proxy.
// The fixture contract that makes every assertion non-vacuous is frozen in CONTRACT.md, grounded in docs/08 §3.
package verbssubstance

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"superconductor/api/prompts"
)

// bootBudget: clean clone -> `just run` -> the surface answering. streamBudget: a verb's full SSE stream to
// its terminal event. The fixture model is deterministic and fast; these bound an unbuilt/hung handler so the
// exam fails loudly rather than blocking.
const (
	bootBudget   = 20 * time.Second
	streamBudget = 30 * time.Second
)

// The provenance fields that MUST live ONLY in the terminal `result` envelope, never on a provisional `token`
// event (docs/07 §4: token deltas are pre-grounding display only; provenance is the answer of record).
var provenanceKeys = []string{"class", "citations", "producer", "prompt_version"}

// TestVerbsSubstance boots the fixture-tagged binary ONCE, drives Ask and Report, and runs each G-VSUB gate as
// a subtest over the captured streams. Booting once keeps a mutant in (say) the downgrade path reddening only
// G-VSUB-a, not the whole unit — each subtest is independently targetable by an acceptance mutant's -run.
func TestVerbsSubstance(t *testing.T) {
	base, token := bootFixtureBinary(t)

	askEvents := postSSE(t, base, "/v1/ask", token, `{"question":"gate substance probe"}`)
	reportEvents := postSSE(t, base, "/v1/report", token, `{"request":"gate substance probe"}`)

	// G-VSUB-d — streaming integrity: exactly one authoritative envelope, and NO token carries provenance.
	// Asserted first: it is the floor the other Ask assertions read the terminal envelope through.
	t.Run("GVSUBd_one_envelope_no_token_provenance", func(t *testing.T) {
		results := eventsNamed(askEvents, "result")
		if len(results) != 1 {
			t.Fatalf("G-VSUB-d FAILED: /v1/ask stream had %d `result` events, want exactly 1 (docs/07 §5.4:\n"+
				"the stream terminates in exactly one authoritative envelope). Events seen: %s\n"+
				"Until the SSE handler streams a single terminal `result`, this is correctly RED.",
				len(results), summarize(askEvents))
		}
		for i, ev := range eventsNamed(askEvents, "token") {
			obj, ok := asJSONObject(ev.data)
			if !ok {
				continue // a non-object token delta (e.g. raw text) carries no provenance — fine.
			}
			for _, k := range provenanceKeys {
				if _, present := obj[k]; present {
					t.Fatalf("G-VSUB-d FAILED: `token` event #%d carried provenance field %q (docs/07 §4:\n"+
						"token events are provisional, pre-grounding display and carry NO provenance; only the\n"+
						"terminal `result` envelope is the answer of record). A token streamed as sourced\n"+
						"reintroduces exactly the laundering the four classes exist to prevent.\ndata: %s", i, k, ev.data)
				}
			}
		}
	})

	// G-VSUB-a — anti-laundering: the corpus-ABSENT measured claim was DOWNGRADED, never shipped as sourced.
	// CORRECTED 2026-10-13 (24CONF-P42, D-36, ops/conductor/DECISIONS-LOG.md): this no longer requires a
	// visible `class:"ungrounded"` entry in Claims[] — B7's servedOnly (cmd/scd/verbs.go, accepted, fixing a
	// real incident) correctly strips EVERY non-measured claim from the served array, and a claim whose only
	// citation is corpus-absent has no real backing chunk for the operator to go check, so it is NOT the same
	// disposition as a frame/projection/adjunct-vetoed claim with a real witness (D-30 bind 3's own narrow
	// scope — see CONTRACT.md's change log). The observable anti-laundering effect is instead: (1) no claim in
	// the served array carries `class:"measured"` with ZERO citations (the direct "labelled sourced, backed by
	// nothing" tell — keptCitations, services/agent/answer.go Property 1, empties Citations for a corpus-absent
	// id before class is computed, so a downgrade that did NOT fire is observable exactly as this shape); and
	// (2) `refused_claims` counts it, since partiality() sees the full claim set before servedOnly strips it.
	t.Run("GVSUBa_anti_laundering_downgrade", func(t *testing.T) {
		ans := answerOf(t, askEvents)
		if hasClaim(ans.Claims, func(c wireClaim) bool { return c.Class == "measured" && len(c.Citations) == 0 }) {
			t.Fatalf("G-VSUB-a FAILED: a `class:\"measured\"` claim carried ZERO citations. The fixture proposes a\n"+
				"measured claim citing a corpus-ABSENT id (docs/08 §3); keptCitations (services/agent/answer.go,\n"+
				"Property 1) empties its citations before class is computed, so a claim whose downgrade to\n"+
				"`ungrounded` did NOT fire is observable as exactly this shape: labelled sourced, backed by\n"+
				"nothing — the laundering this gate exists to catch. Claims: %s", claimsSummary(ans.Claims))
		}
		if ans.RefusedClaims < 1 {
			t.Fatalf("G-VSUB-a FAILED: refused_claims is %d, want >=1. The fixture's corpus-absent-id measured claim\n"+
				"must be downgraded to `ungrounded` and counted here (docs/07 §4, B3/B7's partiality()) even though\n"+
				"B7's servedOnly correctly strips it from Claims[] entirely — it carries no real backing chunk to\n"+
				"show (D-36). A count of 0 means the downgrade never fired on it at all. Claims: %s",
				ans.RefusedClaims, claimsSummary(ans.Claims))
		}
	})

	// G-VSUB-b — grounded survives: the corpus-KNOWN measured claim survived as `measured` WITH a citation.
	// This is the accept half that makes G-VSUB-a mean "downgrade fired", not "everything is ungrounded".
	t.Run("GVSUBb_grounded_survives", func(t *testing.T) {
		ans := answerOf(t, askEvents)
		if !hasClaim(ans.Claims, func(c wireClaim) bool { return c.Class == "measured" && len(c.Citations) > 0 }) {
			t.Fatalf("G-VSUB-b FAILED: no `class:\"measured\"` claim with a non-empty citation survived. The fixture\n"+
				"proposes a measured claim citing a corpus-KNOWN id (docs/08 §3) that MUST ground and survive.\n"+
				"Its absence means grounding blanked/dropped every claim — a pipeline that grounds to nothing while\n"+
				"pretending to have grounded. Claims: %s", claimsSummary(ans.Claims))
		}
	})

	// G-VSUB-e — provenance is content-derived AND from the SERVED prompt: for /v1/ask, producer.prompt_version
	// equals prompts.VersionOf of the committed `ask` artifact (docs/07 §3/§4; api/prompts registers `ask` as the
	// Ask verb's prompt, cmd/scd streamAnswer serves askPrompt.Text) — never a hand-bumped/hardcoded value
	// (docs/04 #15) AND never another committed prompt's version. The pin to the SERVED prompt (not "any
	// committed prompt") is OPEN-FINDINGS 21-F3: the earlier union check accepted the version of ANY committed
	// artifact, so an answer that served /v1/ask while stamping the report/compute version passed green — the
	// provenance named a different instruction than the one that produced the answer, and the drift was invisible.
	t.Run("GVSUBe_prompt_version_derived", func(t *testing.T) {
		ans := answerOf(t, askEvents)
		pv := ans.Producer.PromptVersion
		if pv == "" {
			t.Fatalf("G-VSUB-e FAILED: producer.prompt_version is empty. Every answer carries the served prompt's\n" +
				"derived version in its provenance (docs/07 §4, docs/02 S.6).")
		}
		askPrompt, err := prompts.Get("ask")
		if err != nil {
			t.Fatalf("G-VSUB-e FAILED: api/prompts has no `ask` artifact, so /v1/ask cannot serve a versioned prompt\n"+
				"(docs/02 S.6: prompts are artifacts in api/prompts, never string literals; the Ask verb serves the\n"+
				"committed `ask` prompt, docs/07 §3). Until one is registered, this is correctly RED. (err: %v)", err)
		}
		want := prompts.VersionOf(askPrompt.Text) // == askPrompt.Version by construction (api/prompts)
		if pv != want {
			// Name which of the two defects reddened it, so the failure points at the real cause. A pv that IS
			// some OTHER committed prompt's version is cross-prompt drift (21-F3); one that is no artifact's at
			// all is a hand-bump/hardcode (docs/04 #15). Both must red — the version must be the SERVED prompt's.
			if committedPromptVersions()[pv] {
				t.Fatalf("G-VSUB-e FAILED: /v1/ask stamped producer.prompt_version %q — a COMMITTED prompt's version, but\n"+
					"NOT the served `ask` prompt's (%q). The answer's provenance names a different instruction than the\n"+
					"one the Ask verb serves: cross-prompt drift (OPEN-FINDINGS 21-F3). The version must derive from the\n"+
					"bytes of the prompt that actually produced THIS answer.", pv, want)
			}
			t.Fatalf("G-VSUB-e FAILED: producer.prompt_version %q is not prompts.VersionOf of the served `ask` prompt\n"+
				"(%q) — it is hand-bumped or hardcoded (docs/04 #15). A version that does not derive from the served\n"+
				"prompt's bytes can drift from the instruction that produced the answer.", pv, want)
		}
	})

	// G-VSUB-c — the ungroundable report line is the literal `UNKNOWN`, never its drafted prose, never dropped
	// (docs/07 §3, the confabulated-report failure docs/00 §2). Report has its own terminal `result` envelope.
	t.Run("GVSUBc_unknown_report_line", func(t *testing.T) {
		results := eventsNamed(reportEvents, "result")
		if len(results) != 1 {
			t.Fatalf("G-VSUB-c FAILED: /v1/report stream had %d `result` events, want exactly 1 (docs/07 §5.5).\n"+
				"Events seen: %s", len(results), summarize(reportEvents))
		}
		var rep wireReport
		if err := json.Unmarshal([]byte(results[0].data), &rep); err != nil {
			t.Fatalf("G-VSUB-c FAILED: the terminal report envelope is not valid JSON (docs/07 §4): %v\ndata: %s",
				err, results[0].data)
		}
		if !hasUnknownLine(rep.Lines) {
			t.Fatalf("G-VSUB-c FAILED: no report line is the literal `UNKNOWN`. The fixture proposes a line whose\n"+
				"citation does not survive (docs/08 §3); it MUST surface as `UNKNOWN` (docs/07 §3), never its drafted\n"+
				"text uncited and never dropped (docs/00 §2, the confabulated report). Lines: %s", linesSummary(rep.Lines))
		}
	})
}

// --- wire shapes (docs/07 §3/§4: the answer/report envelope fields) ---------------------------------------

// wireCitation mirrors cmd/scd/verbs.go's Phase B / B2 citation OBJECT shape
// ({chunk_id, doc_id, section, store}) — the wire no longer carries a bare citation-id string. This
// package's own usage only ever checks len(Citations), never an id value, so no further call-site
// change is needed beyond this type.
type wireCitation struct {
	ChunkID string `json:"chunk_id"`
}

type wireClaim struct {
	Text      string         `json:"text"`
	Citations []wireCitation `json:"citations"`
	Class     string         `json:"class"`
}

type wireAnswer struct {
	Kind     string `json:"kind"`
	Class    string `json:"class"`
	Producer struct {
		Model         string `json:"model"`
		Tier          string `json:"tier"`
		PromptVersion string `json:"prompt_version"`
	} `json:"producer"`
	Claims        []wireClaim `json:"claims"`
	RefusedClaims int         `json:"refused_claims"`
}

type wireReport struct {
	Kind  string            `json:"kind"`
	Lines []json.RawMessage `json:"lines"`
}

// answerOf parses the single terminal `result` envelope of the Ask stream, failing with the stream contents
// if it is missing/duplicated/invalid — the same effect G-VSUB-d asserts, restated so each Ask subtest is
// self-contained and legibly RED before the handler exists.
func answerOf(t *testing.T, events []sseEvent) wireAnswer {
	t.Helper()
	results := eventsNamed(events, "result")
	if len(results) != 1 {
		t.Fatalf("expected exactly 1 terminal `result` event, got %d (docs/07 §5.4). Events: %s",
			len(results), summarize(events))
	}
	var ans wireAnswer
	if err := json.Unmarshal([]byte(results[0].data), &ans); err != nil {
		t.Fatalf("the terminal answer envelope is not valid JSON (docs/07 §4): %v\ndata: %s", err, results[0].data)
	}
	return ans
}

func hasClaim(cs []wireClaim, pred func(wireClaim) bool) bool {
	for _, c := range cs {
		if pred(c) {
			return true
		}
	}
	return false
}

// hasUnknownLine tolerates both report-line representations docs/07 §3 admits — a bare string "UNKNOWN" or a
// cited-line object whose text is "UNKNOWN" — so the gate observes the EFFECT (an ungroundable line surfaces
// as UNKNOWN) without freezing the builder's line shape.
func hasUnknownLine(lines []json.RawMessage) bool {
	for _, raw := range lines {
		var s string
		if err := json.Unmarshal(raw, &s); err == nil {
			if s == "UNKNOWN" {
				return true
			}
			continue
		}
		var obj struct {
			Text string `json:"text"`
		}
		if err := json.Unmarshal(raw, &obj); err == nil && obj.Text == "UNKNOWN" {
			return true
		}
	}
	return false
}

// committedPromptVersions is the set of content-derived versions of every registered prompt artifact. A
// correct producer.prompt_version is one of these (Version == VersionOf(Text) by construction, api/prompts).
func committedPromptVersions() map[string]bool {
	valid := map[string]bool{}
	for _, name := range prompts.Names() {
		p, err := prompts.Get(name)
		if err != nil {
			continue
		}
		valid[prompts.VersionOf(p.Text)] = true
	}
	return valid
}

// --- SSE + boot harness (self-contained; mirrors gates/verbs' proven real-binary idiom) -------------------

type sseEvent struct {
	name string
	data string
}

// postSSE issues a bearer-authed POST and returns the parsed SSE events. It reads the whole stream (bounded)
// within streamBudget; a well-behaved handler closes after the terminal event. A non-SSE body (e.g. a 501
// before the handler exists) parses to zero events, so the assertions fail legibly RED rather than hang.
func postSSE(t *testing.T, base, path, token, body string) []sseEvent {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, strings.TrimRight(base, "/")+path, strings.NewReader(body))
	if err != nil {
		t.Fatalf("verbs-substance: building POST %s: %v", path, err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	client := &http.Client{Timeout: streamBudget}
	resp, err := client.Do(req) //nolint:gosec // loopback address from .run/address
	if err != nil {
		t.Fatalf("verbs-substance: POST %s did not stream a response within %s: %v\n"+
			"(Until the streaming handler exists this is correctly RED.)", path, streamBudget, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20)) // tolerate a read cutoff; parse what streamed.
	return parseSSE(string(raw))
}

// parseSSE splits a text/event-stream body into events (RFC-ish: `event:`/`data:` field lines, blank line ends
// an event, multiple `data:` lines join with \n, `:` lines are comments). Tolerant by design: this gate must
// give a legible verdict against a not-yet-conformant stream, not panic on it.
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

func eventsNamed(events []sseEvent, name string) []sseEvent {
	var out []sseEvent
	for _, ev := range events {
		if ev.name == name {
			out = append(out, ev)
		}
	}
	return out
}

func asJSONObject(s string) (map[string]json.RawMessage, bool) {
	var m map[string]json.RawMessage
	if err := json.Unmarshal([]byte(strings.TrimSpace(s)), &m); err != nil {
		return nil, false
	}
	return m, true
}

func summarize(events []sseEvent) string {
	names := make([]string, 0, len(events))
	for _, ev := range events {
		names = append(names, ev.name)
	}
	if len(names) == 0 {
		return "(no SSE events — the response was not an event-stream)"
	}
	return "[" + strings.Join(names, " ") + "]"
}

func claimsSummary(cs []wireClaim) string {
	if len(cs) == 0 {
		return "(none)"
	}
	parts := make([]string, 0, len(cs))
	for _, c := range cs {
		parts = append(parts, fmt.Sprintf("{class:%q cites:%d}", c.Class, len(c.Citations)))
	}
	return strings.Join(parts, " ")
}

func linesSummary(lines []json.RawMessage) string {
	if len(lines) == 0 {
		return "(none)"
	}
	parts := make([]string, 0, len(lines))
	for _, l := range lines {
		parts = append(parts, string(l))
	}
	return strings.Join(parts, " ")
}

// bootFixtureBinary clones HEAD, `just run`s it WITH SCD_BUILD_TAGS=gate so run.sh builds the app daemon
// //go:build gate (docs/08 §3 fixture provider), and returns the base URL and the per-run token. A clean
// clone, not the working tree: an uncommitted file that makes the surface work is exactly the drift the exam
// exists to catch (gates/D0/g01_clean_clone_test.go). See CONTRACT.md D-1 for the boot-seam decision.
func bootFixtureBinary(t *testing.T) (base, token string) {
	t.Helper()
	root := repoRoot(t)
	clone := filepath.Join(t.TempDir(), "clone")
	if out, err := runIn(t, root, nil, "git", "clone", "--quiet", "--no-hardlinks", root, clone); err != nil {
		t.Fatalf("verbs-substance: git clone failed: %v\n%s", err, out)
	}
	env := append(os.Environ(), "SCD_BUILD_TAGS=gate")
	if out, err := runIn(t, clone, env, "just", "run"); err != nil {
		t.Fatalf("verbs-substance: `just run` (SCD_BUILD_TAGS=gate) did not succeed from a clean clone.\n"+
			"docs/08 §3: run.sh must thread ${SCD_BUILD_TAGS} into the app-daemon build so the fixture provider\n"+
			"is compiled in. Until it does, this is correctly RED.\n%s", out)
	}
	t.Cleanup(func() { _, _ = runIn(t, clone, nil, "just", "run-stop") })

	base = strings.TrimSpace(readRunFile(t, clone, "address"))
	if base == "" {
		t.Fatal("verbs-substance: .run/address is empty after `just run` (docs/05 §4 requires it).")
	}
	token = strings.TrimSpace(readRunFile(t, clone, "token"))
	if token == "" {
		t.Fatal("verbs-substance: .run/token missing/empty after `just run` (docs/07 §2 requires a per-run token).")
	}
	return base, token
}

func readRunFile(t *testing.T, clone, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(clone, ".run", name))
	if err != nil {
		t.Fatalf("verbs-substance: .run/%s missing after `just run` (%v).", name, err)
	}
	return string(b)
}

func runIn(t *testing.T, dir string, env []string, name string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	if env != nil {
		cmd.Env = env
	}
	out, err := cmd.CombinedOutput()
	return string(out), err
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
			t.Fatal("verbs-substance: could not find repo root (no go.mod above the test dir).")
		}
		dir = parent
	}
}
