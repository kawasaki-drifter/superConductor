package inference

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// Complete is the raw-completion primitive (24GROUND-P2 F1, operator-sanctioned 2026-08-11). It returns
// the model's PLAIN-TEXT reply to a single prompt, WITHOUT the claims schema and WITHOUT systemGuide.
//
// Turn forces every reply into {claims:[...]} via Ollama's json_schema (claimsSchema) so cmd/scd parses
// the answer without coaxing prose. That is right for the ANSWER turn and wrong for the ATTRIBUTION turn,
// which must ask a constrained question — "which id contains this statement, or NONE" — and read back a
// bare id. A schema-locked model answers that in the claims shape with empty citations (the very F1
// defect this fix exists for), so attribution needs a reply the schema does not constrain. Same endpoint,
// same temperature 0; only the response shaping and the system message differ, so the ANSWER path is
// unchanged.
func (m *ollamaModel) Complete(ctx context.Context, prompt string) (string, error) {
	body, err := json.Marshal(chatRequest{
		Model:       m.tag,
		Messages:    []chatMessage{{Role: "user", Content: prompt}},
		Stream:      false,
		Temperature: 0,
		Seed:        deterministicSeed,
		// no ResponseFormat: the reply is plain text, not the claims schema (chatRequest omits it).
	})
	if err != nil {
		return "", fmt.Errorf("inference: marshalling completion request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, m.provider.endpoint+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("inference: building completion request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := m.provider.client.Do(req)
	if err != nil {
		return "", transportFailure(ctx, m.provider.endpoint, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return "", hostFailure(fmt.Sprintf("the engine host returned HTTP %d", resp.StatusCode), raw)
	}
	var cr chatResponse
	if err := json.Unmarshal(raw, &cr); err != nil {
		return "", hostFailure("the engine host's completion reply is not the JSON this layer expects", raw)
	}
	if cr.Error != nil {
		return "", hostFailure("the engine host reported an error on the completion", raw)
	}
	if len(cr.Choices) == 0 {
		return "", fmt.Errorf("inference: the engine returned an empty completion")
	}
	return cr.Choices[0].Message.Content, nil
}
