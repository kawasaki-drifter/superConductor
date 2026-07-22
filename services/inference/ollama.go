package inference

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"superconductor/services/agent"
	"superconductor/services/router"
)

// ollamaProvider is the production agent.ModelProvider (docs/08 §2): it binds a resolved,
// artefact-verified router.Session to a callable agent.Model driven by real weights through Ollama's
// OpenAI-compatible endpoint (docs/01 §3). It is the ONE place an Entry becomes a Model in the field —
// the verb handlers depend on the agent.ModelProvider interface, never on this concrete engine.
type ollamaProvider struct {
	endpoint string // OpenAI-compatible base, e.g. http://127.0.0.1:11434/v1
	client   *http.Client
}

// NewOllamaProvider constructs the LIVE provider against an OpenAI-compatible endpoint. It refuses an
// empty endpoint — a provider that cannot reach an engine is not a provider (the fail-closed shape of
// router.New). No network call happens here: binding is per-Session, in For.
func NewOllamaProvider(endpoint string) (agent.ModelProvider, error) {
	if strings.TrimSpace(endpoint) == "" {
		return nil, fmt.Errorf("inference: empty Ollama endpoint — the provider cannot reach an engine, so it refuses (docs/08 §2)")
	}
	return &ollamaProvider{
		endpoint: strings.TrimRight(endpoint, "/"),
		client:   &http.Client{},
	}, nil
}

// For binds the verified Session to a driveable Model. It NEVER re-verifies the blob — router.Serve
// already hashed it against the attested digest and refused otherwise (§2.3). It reads the served
// model's identity (Session.Model.Name, which the loadout set to the Ollama tag) so the client drives
// exactly the artefact the router verified — no name-to-name indirection where a swap could hide.
func (p *ollamaProvider) For(_ context.Context, s router.Session) (agent.Model, error) {
	if s.Model.Name == "" {
		return nil, fmt.Errorf("inference: session carries no model name — nothing to drive")
	}
	return &ollamaModel{provider: p, tag: s.Model.Name}, nil
}

// ollamaModel drives one resolved model. Turn is the only method the agent loop calls (agent.Model).
type ollamaModel struct {
	provider *ollamaProvider
	tag      string // the Ollama tag the router verified — what we ask the engine to run
}

// claimsSchema forces the engine's reply into the builder's model-output shape
// ({claims:[{text,citations,class}]}, verbs.go modelOutput) so cmd/scd parses it without coaxing prose.
// class is an enum of the closed provenance set the grounding algebra acts on (envelope.Class); a value
// outside it never becomes a shipped class (AssembleAnswer → envelope.New refuses). This shapes only
// FORM — the model's proposed class is still just a proposal; grounding downgrades an uncited measured
// claim regardless (docs/00 §3). Ollama honours this via its OpenAI-compatible json_schema support.
var claimsSchema = map[string]any{
	"name":   "grounded_claims",
	"strict": true,
	"schema": map[string]any{
		"type": "object",
		"properties": map[string]any{
			"claims": map[string]any{
				"type": "array",
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"text":      map[string]any{"type": "string"},
						"citations": map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
						"class":     map[string]any{"type": "string", "enum": []string{"measured", "inferred", "ungrounded"}},
					},
					"required":             []string{"text", "citations", "class"},
					"additionalProperties": false,
				},
			},
		},
		"required":             []string{"claims"},
		"additionalProperties": false,
	},
}

// systemGuide tells the engine the output contract the schema enforces, in words — belt and braces, and
// the human-readable half of what the schema says. It is NOT where grounding is enforced (docs/00 §42:
// the prompt asks, the algebra enforces); the served ask/report prompt already carries the answer
// instruction, and this only fixes the RESPONSE SHAPE the builder's parse expects.
const systemGuide = "Reply ONLY as a JSON object {\"claims\":[{\"text\":string,\"citations\":[string]," +
	"\"class\":\"measured|inferred|ungrounded\"}]}. Cite an id only from the provided corpus context; use " +
	"class \"measured\" only for a claim taken from a cited corpus chunk, otherwise \"ungrounded\"."

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model          string         `json:"model"`
	Messages       []chatMessage  `json:"messages"`
	Stream         bool           `json:"stream"`
	Temperature    float64        `json:"temperature"`
	ResponseFormat map[string]any `json:"response_format"`
}

type chatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

// Turn drives one model turn: it sends the running transcript to the engine and returns the reply as a
// final Step. The returned Final is the model's proposed claims JSON, which the caller parses and then
// GROUNDS — the loop never rewrites it (docs/00 §2). Errors (unreachable engine, HTTP error, engine
// error, empty reply) surface as loop errors, never a fabricated answer.
func (m *ollamaModel) Turn(ctx context.Context, transcript []agent.Message) (agent.Step, error) {
	msgs := make([]chatMessage, 0, len(transcript)+1)
	msgs = append(msgs, chatMessage{Role: "system", Content: systemGuide})
	for _, t := range transcript {
		msgs = append(msgs, chatMessage{Role: openAIRole(t.Role), Content: t.Content})
	}

	body, err := json.Marshal(chatRequest{
		Model:          m.tag,
		Messages:       msgs,
		Stream:         false,
		Temperature:    0,
		ResponseFormat: map[string]any{"type": "json_schema", "json_schema": claimsSchema},
	})
	if err != nil {
		return agent.Step{}, fmt.Errorf("inference: marshalling chat request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, m.provider.endpoint+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return agent.Step{}, fmt.Errorf("inference: building chat request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := m.provider.client.Do(req)
	if err != nil {
		return agent.Step{}, fmt.Errorf("inference: reaching the engine at %s: %w", m.provider.endpoint, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return agent.Step{}, fmt.Errorf("inference: engine returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}

	var cr chatResponse
	if err := json.Unmarshal(raw, &cr); err != nil {
		return agent.Step{}, fmt.Errorf("inference: engine reply is not JSON: %w", err)
	}
	if cr.Error != nil {
		return agent.Step{}, fmt.Errorf("inference: engine error: %s", cr.Error.Message)
	}
	if len(cr.Choices) == 0 || strings.TrimSpace(cr.Choices[0].Message.Content) == "" {
		return agent.Step{}, fmt.Errorf("inference: engine returned no content")
	}
	return agent.Step{Final: extractJSONObject(cr.Choices[0].Message.Content)}, nil
}

// openAIRole maps an agent transcript role to the OpenAI chat role. A tool reply is fed back as a user
// turn (the ask/report path registers no tools, so this is a defensive default, not a live branch).
func openAIRole(r agent.Role) string {
	switch r {
	case agent.System:
		return "system"
	case agent.Assistant:
		return "assistant"
	default:
		return "user"
	}
}

// extractJSONObject returns the outermost balanced JSON object in s, stripping any code fence or stray
// prose a model might wrap around it. The engine's json_schema mode returns bare JSON, so this is a
// defensive fallback; it returns s unchanged when no object is found, letting the caller's parse fail
// legibly rather than silently swallowing a malformed reply.
func extractJSONObject(s string) string {
	start := strings.IndexByte(s, '{')
	if start < 0 {
		return s
	}
	depth, inStr, esc := 0, false, false
	for i := start; i < len(s); i++ {
		c := s[i]
		switch {
		case esc:
			esc = false
		case c == '\\' && inStr:
			esc = true
		case c == '"':
			inStr = !inStr
		case inStr:
			// skip
		case c == '{':
			depth++
		case c == '}':
			depth--
			if depth == 0 {
				return s[start : i+1]
			}
		}
	}
	return s
}
