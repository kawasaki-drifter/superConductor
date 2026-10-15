package inference

// D-16 (`D-C7`'s ruling, `24CODE-P46`, `gates/code/CONTRACT.md`): the Code-bound provider. Additive —
// NewOllamaProvider/ollamaModel (ollama.go, the ask/report path) are untouched, unedited, and still
// drive /v1/ask, /v1/report and /v1/compute exactly as before this file existed. The two shapes are
// mutually exclusive on every single request: this one always carries native `tools`/`tool_choice` and
// never `response_format`; ollama.go's always carries `response_format`/`claimsSchema`/`systemGuide`
// and never `tools`. C11 (docs/design/L3.9-L5.8-code-surface.md) names native tool-calling as the
// mechanism, not prompt text — gpt-oss's own published coding scores were measured only with it.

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

// codeToolFunction is one entry's "function" object in the wire shape docs/08 §2 names as Ollama's
// own documented native tool-calling format.
type codeToolFunction struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	// Parameters is the tool's own real JSON-schema parameters object, read back from the registry
	// (agent.ToolRegistry.Schema) at construction time (D-17, `D-C9`, `24CODE-P47`) — H-code-m's
	// universal `{"type":"object"}` placeholder gave the engine no argument names to fill in and no
	// signal that any argument was mandatory; this is raw JSON so it is sent verbatim, unmodified.
	Parameters agent.ToolSchema `json:"parameters"`
}

type codeTool struct {
	Type     string           `json:"type"`
	Function codeToolFunction `json:"function"`
}

// codeChatRequest is ollama.go's chatRequest with the ask/report shape (response_format/claimsSchema)
// replaced by the Code shape (tools/tool_choice) — never both on the same struct, so the two paths
// cannot drift into carrying each other's field by a shared-literal accident. D-14/D-15's fields
// (MaxTokens, Options.NumCtx, ReasoningEffort, Temperature, Seed) are unchanged (CONTRACT item 2) —
// reusing ollama.go's own chatMessage/chatOptions types and reasoningEffort/turnContextWindow/
// maxTurnTokens/deterministicSeed constants rather than re-declaring them.
type codeChatRequest struct {
	Model           string        `json:"model"`
	Messages        []chatMessage `json:"messages"`
	Stream          bool          `json:"stream"`
	Temperature     float64       `json:"temperature"`
	Seed            int           `json:"seed"`
	MaxTokens       int           `json:"max_tokens"`
	ReasoningEffort string        `json:"reasoning_effort"`
	Options         chatOptions   `json:"options"`
	Tools           []codeTool    `json:"tools"`
	ToolChoice      string        `json:"tool_choice"`
}

// codeChatResponse is ollama.go's chatResponse with the one field that path never populates —
// message.tool_calls — added. A reply naming a tool is checked BEFORE finish_reason is read at all
// (see Turn below): D-C7's own named defect is a tool_calls reply with non-empty content alongside it
// being misread as a finished answer, so the tool-calls check must never come second.
type codeChatResponse struct {
	Choices []struct {
		Message struct {
			Content   string `json:"content"`
			ToolCalls []struct {
				ID       string `json:"id"`
				Type     string `json:"type"`
				Function struct {
					Name      string `json:"name"`
					Arguments string `json:"arguments"`
				} `json:"function"`
			} `json:"tool_calls"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

// ollamaCodeProvider is ollamaProvider's Code-bound analogue: the registered tool set is translated to
// the wire shape and fixed HERE, at construction — never recomputed per Turn, never mutated after.
type ollamaCodeProvider struct {
	endpoint string
	client   *http.Client
	tools    []codeTool
}

// NewOllamaCodeProvider builds a Code-bound model provider (D-16). It refuses an empty endpoint (the
// same fail-closed shape NewOllamaProvider already uses), a nil or empty tool registry: a
// Code-bound Turn with no tools to call is not the Code capability (C11) — the same narrow-not-absent
// door agent.NewLoop's nil-registry refusal and agent.NewTool's nil-handler refusal already use in
// this tree — and, per D-17 (`D-C9`, `24CODE-P47`), any registered tool that carries no real schema: a
// Code-bound Turn with an unschemed tool would silently re-ship H-code-m's placeholder, which is the
// exact hole this ruling closes. No network call happens here: binding is per-Session, in For, exactly
// like NewOllamaProvider.
func NewOllamaCodeProvider(endpoint string, tools *agent.ToolRegistry) (agent.ModelProvider, error) {
	if strings.TrimSpace(endpoint) == "" {
		return nil, fmt.Errorf("inference: empty Ollama endpoint — the provider cannot reach an engine, so it refuses (docs/08 §2)")
	}
	if tools == nil {
		return nil, fmt.Errorf("inference: nil tool registry — a Code-bound Turn with no tools to call is not the Code capability (C11)")
	}
	names := tools.Names()
	if len(names) == 0 {
		return nil, fmt.Errorf("inference: empty tool registry — a Code-bound Turn with no tools to call is not the Code capability (C11)")
	}
	wire := make([]codeTool, 0, len(names))
	for _, name := range names {
		tool, _ := tools.Lookup(name)
		schema, ok := tools.Schema(name)
		if !ok {
			return nil, fmt.Errorf("inference: tool %q is registered with no schema (via plain "+
				"agent.Register, not RegisterWithSchema) — a Code-bound Turn refuses construction rather "+
				"than silently re-ship a placeholder parameters object (D-17, 24CODE-P47)", name)
		}
		wire = append(wire, codeTool{
			Type: "function",
			Function: codeToolFunction{
				Name:        tool.Name(),
				Description: tool.Description(),
				Parameters:  schema,
			},
		})
	}
	return &ollamaCodeProvider{
		endpoint: strings.TrimRight(endpoint, "/"),
		client: &http.Client{
			// Same two properties NewOllamaProvider's client carries (24SPILL-P15, 24SPILL-P10) —
			// cloned rather than shared, same precedent noProxyTransport's own doc comment states for
			// why a shared home would camouflage the census that defines the class.
			Transport:     noProxyTransport(),
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		tools: wire,
	}, nil
}

// For binds the verified Session to a driveable Model — identical contract to ollamaProvider.For.
func (p *ollamaCodeProvider) For(_ context.Context, s router.Session) (agent.Model, error) {
	if s.Model.Name == "" {
		return nil, fmt.Errorf("inference: session carries no model name — nothing to drive")
	}
	return &ollamaCodeModel{provider: p, tag: s.Model.Name}, nil
}

// ollamaCodeModel drives one resolved Code-bound model.
type ollamaCodeModel struct {
	provider *ollamaCodeProvider
	tag      string
}

// contextBudgetByteDivisor is the frozen bytes-per-token estimate D-23 (`D-C13`, `24CODE-P57`) names:
// 3, not the prover's own 4 — the ruling's own reasoning is that 4 under-counts code. Never
// independently gated (G-CODEbd asserts the refusal EFFECT, not this arithmetic) but honoured here as
// the frozen derivation.
const contextBudgetByteDivisor = 3

// contextBudgetTokens is the pre-send refusal threshold (D-23): the output-reserved budget
// turnContextWindow - maxTurnTokens already pins (D-14/D-15) — 32768 - 16384 = 16384 tokens.
const contextBudgetTokens = turnContextWindow - maxTurnTokens

// estimateTranscriptTokens roughly sizes the outgoing prompt from its raw message bytes — a
// deliberately simple pre-send estimate (D-23), never the engine's own real tokenizer count, honest
// enough only to refuse BEFORE a request leaves this layer rather than let the engine silently
// front-truncate a prompt that is actually too large.
func estimateTranscriptTokens(transcript []agent.Message) int {
	total := 0
	for _, t := range transcript {
		total += len(t.Content)
		for _, tc := range t.ToolCalls {
			total += len(tc.Name) + len(tc.Args)
		}
	}
	return total / contextBudgetByteDivisor
}

// Turn sends the running transcript as native tool-calling input — no response_format, no
// claimsSchema, no systemGuide (D-16) — and translates the reply back to an agent.Step: a tool_calls
// reply becomes a ToolCall (checked FIRST, before finish_reason, so stray content alongside it is
// never misread as a finished answer); an ordinary "stop" with content becomes Final; "length" is
// D-14's existing truncation error; anything else is a Turn error, never a silent Final.
//
// Before any of that: a pre-send context-budget check (D-23, `D-C13`, `24CODE-P57`) — the prover's own
// named worst case is a silent front-truncation that drops the original task message with no error
// signal at all, so this refuses BEFORE the network call rather than let the engine do that.
func (m *ollamaCodeModel) Turn(ctx context.Context, transcript []agent.Message) (agent.Step, error) {
	if est := estimateTranscriptTokens(transcript); est > contextBudgetTokens {
		return agent.Step{}, fmt.Errorf("inference: request would exceed the context budget (%d est. tokens > %d)", est, contextBudgetTokens)
	}

	// D-C15 (G-CODEbk): the loop's own step-cap closing turn is the LAST message in transcript and
	// carries NoTools — this Turn must not offer the engine anything to call on that one request, so it
	// cannot itself extend the loop. No other turn in this tree ever sets it.
	noTools := len(transcript) > 0 && transcript[len(transcript)-1].NoTools

	msgs := make([]chatMessage, 0, len(transcript))
	for _, t := range transcript {
		cm := chatMessage{Role: openAIRole(t.Role), Content: t.Content, ToolCallID: t.ToolCallID}
		if len(t.ToolCalls) > 0 {
			// D-21 (24CODE-P54): echo the engine's own prior call back verbatim — id, name and
			// arguments exactly as agent.Loop.Run recorded them, never re-derived — so the "tool"
			// message that follows has an assistant "tool_calls" entry to be paired against.
			wire := make([]chatToolCallWire, 0, len(t.ToolCalls))
			for _, tc := range t.ToolCalls {
				w := chatToolCallWire{ID: tc.ID, Type: "function"}
				w.Function.Name = tc.Name
				w.Function.Arguments = string(tc.Args)
				wire = append(wire, w)
			}
			cm.ToolCalls = wire
		}
		msgs = append(msgs, cm)
	}

	chatReq := codeChatRequest{
		Model:           m.tag,
		Messages:        msgs,
		Stream:          false,
		Temperature:     0,
		Seed:            deterministicSeed,
		MaxTokens:       maxTurnTokens,
		ReasoningEffort: reasoningEffort,
		Options:         chatOptions{NumCtx: turnContextWindow},
		Tools:           m.provider.tools,
		ToolChoice:      "auto",
	}
	if noTools {
		chatReq.Tools = nil
		chatReq.ToolChoice = "none"
	}

	body, err := json.Marshal(chatReq)
	if err != nil {
		return agent.Step{}, fmt.Errorf("inference: marshalling code chat request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, m.provider.endpoint+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return agent.Step{}, fmt.Errorf("inference: building code chat request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := m.provider.client.Do(req)
	if err != nil {
		return agent.Step{}, transportFailure(ctx, m.provider.endpoint, err)
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return agent.Step{}, hostFailure(fmt.Sprintf("the engine host returned HTTP %d", resp.StatusCode), raw)
	}

	var cr codeChatResponse
	if err := json.Unmarshal(raw, &cr); err != nil {
		return agent.Step{}, hostFailure("the engine host's reply is not the JSON this layer asked for", raw)
	}
	if cr.Error != nil {
		return agent.Step{}, hostFailure("the engine host reported an error", []byte(cr.Error.Message))
	}
	if len(cr.Choices) == 0 {
		return agent.Step{}, fmt.Errorf("inference: engine returned no content")
	}

	choice := cr.Choices[0]
	if len(choice.Message.ToolCalls) > 0 {
		tc := choice.Message.ToolCalls[0]
		// tc.ID is the engine's own call identifier — carried onto agent.ToolCall.ID (D-21,
		// 24CODE-P54) so Loop.Run can echo it back on both halves of the next request's pairing,
		// rather than discarding it as this read used to.
		return agent.Step{ToolCall: &agent.ToolCall{ID: tc.ID, Name: tc.Function.Name, Args: []byte(tc.Function.Arguments)}}, nil
	}
	switch choice.FinishReason {
	case "length":
		// D-14 item 2 (24CODE-P40): a reply cut off by maxTurnTokens is never applied as a Step, even
		// when its content happens to be syntactically complete — it is a budget-truncated fragment.
		return agent.Step{}, fmt.Errorf("inference: engine reply was truncated at the %d-token output bound (finish_reason \"length\")", maxTurnTokens)
	case "stop":
		if strings.TrimSpace(choice.Message.Content) == "" {
			return agent.Step{}, fmt.Errorf("inference: engine returned no content")
		}
		// Unlike ollama.go's Turn, this is the model's own prose answer, not a claims-JSON payload —
		// extractJSONObject's fence-stripping is the ask/report path's fix for a different shape and
		// would corrupt Code prose that happens to contain a brace (e.g. a quoted code snippet).
		return agent.Step{Final: choice.Message.Content}, nil
	default:
		return agent.Step{}, fmt.Errorf("inference: engine returned finish_reason %q with no tool call — refusing to treat it as a silent final answer", choice.FinishReason)
	}
}
