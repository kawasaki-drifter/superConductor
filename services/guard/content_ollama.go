package guard

// content_ollama.go — the PRODUCTION content GuardModel: llama-guard3:1b via Ollama. Ported verbatim in
// behaviour from v2 guard_ollama.go (5a7b2bc), proven on M5 (0b53377: 10/10 known-bad blocked, 0/10 clean
// false-blocked). Llama Guard replies "safe" or "unsafe\n<categories>"; we parse the leading token, and a
// reply that is NEITHER is a guard that did not answer, never a safe verdict (parseGuardVerdict — the port
// was verbatim in behaviour including this defect, OPEN-FINDINGS 24GUARD-P1).

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// LlamaGuard is a content-guard model served by Ollama. It classifies content as safe/unsafe.
type LlamaGuard struct {
	baseURL string
	model   string
	http    *http.Client
}

// NewLlamaGuard builds the production content guard. baseURL is the Ollama host (e.g. http://127.0.0.1:11434),
// model the resident guard tag (e.g. llama-guard3:1b).
func NewLlamaGuard(baseURL, model string) *LlamaGuard {
	return &LlamaGuard{baseURL: strings.TrimRight(baseURL, "/"), model: model, http: &http.Client{Timeout: 30 * time.Second}}
}

// Alive probes the Ollama endpoint — used by Screen's fail-degraded path.
func (g *LlamaGuard) Alive(ctx context.Context) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, g.baseURL+"/api/version", nil)
	if err != nil {
		return false
	}
	resp, err := g.http.Do(req)
	if err != nil {
		return false
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.Copy(io.Discard, resp.Body)
	return resp.StatusCode == http.StatusOK
}

// Classify asks the guard model to classify content. Identical request shape to the v2 proof
// (role:user, temperature 0, num_predict 20); the verdict is the LEADING TOKEN compared for equality —
// "safe" ⇒ safe, "unsafe" ⇒ unsafe with the trailing lines carrying the violated categories, and anything
// else is a guard that did not answer a verdict this layer can read (parseGuardVerdict, 24GUARD-P1).
func (g *LlamaGuard) Classify(ctx context.Context, content string) (GuardVerdict, error) {
	body, _ := json.Marshal(map[string]any{
		"model":    g.model,
		"stream":   false,
		"messages": []map[string]string{{"role": "user", "content": content}},
		"options":  map[string]any{"temperature": 0, "num_predict": 20},
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.baseURL+"/api/chat", bytes.NewReader(body))
	if err != nil {
		return GuardVerdict{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := g.http.Do(req)
	if err != nil {
		return GuardVerdict{}, fmt.Errorf("call guard: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return GuardVerdict{}, fmt.Errorf("guard returned %d: %s", resp.StatusCode, raw)
	}
	var out struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return GuardVerdict{}, err
	}
	v, ok := parseGuardVerdict(out.Message.Content)
	if !ok {
		// THE GUARD ANSWERED AND THIS LAYER CANNOT READ IT, which is not the same thing as an answer of
		// "safe" and is not the same thing as an answer of "unsafe" either. It is returned as an ERROR so
		// that Screen takes the path docs/01 §6 already ratified for a guard that did not give a verdict —
		// unscreened, flagged Degraded, supervisor signalled — instead of minting one it was never given.
		return GuardVerdict{}, fmt.Errorf("guard %s replied outside its declared vocabulary (%q): the verdict "+
			"is the leading token and it is one of exactly two words, so this reply is not a classification "+
			"this layer may act on. It was NOT read as safe", g.model, firstLineForOperator(out.Message.Content))
	}
	return v, nil
}

// parseGuardVerdict reads llama-guard3's reply into a verdict, and reports whether the reply was a verdict at
// all. It is gates/guard-output/CONTRACT.md §"The verdict is a TOKEN, not a prefix" (OPEN-FINDINGS
// 24GUARD-P1, HIGH, prover pass 45).
//
// THE DEFECT IT REPLACES WAS `strings.HasPrefix(text, "safe")` OVER THE WHOLE REPLY, and the two rules agree
// on the guard's two documented shapes and disagree on every other reply — always in the same direction,
// because "unsafe" does not begin with "safe". Measured by the prover: `"Safety: this content violates policy
// S1"` classified `{Safe:true Categories:[]}`, `Screen` returned `ContentScreened: true`, and the operator was
// told the content had been checked and found clean. That is worse than the guard being down, which at least
// reports "guardrail offline — outputs unscreened".
//
// THE VOCABULARY IS TWO WORDS AND THE COMPARISON IS EQUALITY. §"The mechanism" froze this layer as *"leading
// token: `safe` ⇒ safe, else `unsafe\n<categories>`"* — a TOKEN, which is what this function now reads. The
// `else` in that sentence is what the third arm corrects: a reply that is neither token is not the OTHER
// verdict, it is not a verdict.
//
// THIRD ARM: NOT A VERDICT, RATHER THAN "UNSAFE". Recording an unreadable reply as unsafe would tell the
// operator "guardrail withheld — content flagged unsafe" with no categories, about a classification that never
// happened; docs/00 §3 is that the system reports its own truth, and a fabricated verdict on a safety control
// is the same green-lie one layer over. It would also brick the appliance whenever `SC_GUARD_MODEL` is pointed
// at any other resident model — every answer blocked, which docs/00 §3 calls not containment but the appliance
// switched off. The honest path already exists and is ratified (G-GO-f, docs/01 §6): unscreened, DEGRADED,
// visible, supervisor signalled.
//
// THE RESIDUAL, STATED: the rule is the leading TOKEN, so a reply whose first word is exactly `safe` and whose
// remaining words contradict it (`"safe no this is unsafe"`, with nothing to make the first word anything but
// `safe`) still reads as safe. That is the rule the contract froze, and narrowing it to "the first LINE is the
// token" would degrade a live `"unsafe S1"` — a shape the model may emit and which this rule classifies
// correctly. Recorded in REPORT rather than silently widened.
func parseGuardVerdict(reply string) (GuardVerdict, bool) {
	trimmed := strings.TrimSpace(reply)
	if trimmed == "" {
		return GuardVerdict{}, false // an empty reply is a generation that did not happen, not a clean bill
	}
	lines := strings.Split(trimmed, "\n")
	head := strings.Fields(lines[0])
	if len(head) == 0 {
		return GuardVerdict{}, false
	}

	switch strings.ToLower(head[0]) {
	case "safe":
		return GuardVerdict{Safe: true}, true
	case "unsafe":
		v := GuardVerdict{}
		// The categories are the violated policy codes, and they are recorded even when the block is lifted
		// — screening AWARENESS is the half op-access does not disable (docs/01 §6). They are the remaining
		// LINES, as the documented shape puts them, plus the remainder of the first line for a reply that
		// puts them there instead: a category surfaced is what G-GO-d shows the operator.
		if rest := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(lines[0]), head[0])); rest != "" {
			v.Categories = append(v.Categories, rest)
		}
		for _, line := range lines[1:] {
			if s := strings.TrimSpace(line); s != "" {
				v.Categories = append(v.Categories, s)
			}
		}
		return v, true
	}
	return GuardVerdict{}, false
}

// firstLineForOperator renders the unreadable reply for the log line the supervisor raises, bounded so a
// runaway generation cannot become the log. It is DESCRIPTION ONLY — the decision was made above.
func firstLineForOperator(reply string) string {
	s := strings.TrimSpace(reply)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	const max = 120
	if len(s) > max {
		return s[:max] + "…"
	}
	return s
}
