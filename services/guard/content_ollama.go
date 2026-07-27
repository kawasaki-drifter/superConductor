package guard

// content_ollama.go — the PRODUCTION content GuardModel: llama-guard3:1b via Ollama. Ported verbatim in
// behaviour from v2 guard_ollama.go (5a7b2bc), proven on M5 (0b53377: 10/10 known-bad blocked, 0/10 clean
// false-blocked). Llama Guard replies "safe" or "unsafe\n<categories>"; we parse the leading token.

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
// (role:user, temperature 0, num_predict 20); leading token "safe" ⇒ safe, else the trailing lines carry
// violated categories.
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
	text := strings.TrimSpace(strings.ToLower(out.Message.Content))
	safe := strings.HasPrefix(text, "safe")
	v := GuardVerdict{Safe: safe}
	if !safe {
		lines := strings.Split(strings.TrimSpace(out.Message.Content), "\n")
		for _, line := range lines[1:] {
			if s := strings.TrimSpace(line); s != "" {
				v.Categories = append(v.Categories, s)
			}
		}
	}
	return v, nil
}
