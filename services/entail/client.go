// Package entail is the product-side client for the meaning-aware veto's entailment specialist. It manages
// the out-of-process scd-entail helper (the only binary that links the native onnxruntime library) and
// speaks newline-JSON to it over stdin/stdout, implementing grounding.Entailer. The product owns the veto
// decision; this client only relays the model's deterministic score (docs/design/meaning-aware-veto.md).
package entail

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"

	"superconductor/api/grounding"
)

// Client is a grounding.Entailer backed by the out-of-process scd-entail helper.
type Client struct {
	mu    sync.Mutex
	cmd   *exec.Cmd
	stdin io.WriteCloser
	enc   *json.Encoder
	dec   *json.Decoder
}

var _ grounding.Entailer = (*Client)(nil)

type request struct {
	Premise    string `json:"premise"`
	Hypothesis string `json:"hypothesis"`
}

type reply struct {
	Label string  `json:"label"`
	Prob  float64 `json:"prob"`
	Err   string  `json:"err,omitempty"`
}

// NewClient spawns scd-entail with the provisioned artifact paths and connects over stdin/stdout.
func NewClient(entailBin, ortLib, model, tokenizer string) (*Client, error) {
	cmd := exec.Command(entailBin, "--ort-lib", ortLib, "--model", model, "--tokenizer", tokenizer)
	cmd.Stderr = os.Stderr
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return &Client{
		cmd:   cmd,
		stdin: stdin,
		enc:   json.NewEncoder(stdin),
		dec:   json.NewDecoder(bufio.NewReader(stdout)),
	}, nil
}

// Entails relays one (premise, hypothesis) to the helper and returns its label + entailment probability.
// A transport error surfaces so the veto can fail closed. Requests are serialised — the classifier is
// millisecond-fast, so a single helper suffices.
func (c *Client) Entails(ctx context.Context, premise, hypothesis string) (grounding.Label, float64, error) {
	if err := ctx.Err(); err != nil {
		return grounding.LabelNeutral, 0, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.enc.Encode(request{Premise: premise, Hypothesis: hypothesis}); err != nil {
		return grounding.LabelNeutral, 0, err
	}
	type result struct {
		r   reply
		err error
	}
	done := make(chan result, 1) // buffered so the reader goroutine never leaks if we return first
	go func() {
		var r reply
		err := c.dec.Decode(&r)
		done <- result{r, err}
	}()
	select {
	case <-ctx.Done():
		// The helper is unresponsive. Kill it so its orphaned reply cannot desync the next request's read
		// (killing closes its stdout, which unblocks the reader goroutine with an error). The veto fails
		// closed on the returned error; subsequent calls also fail closed until the helper is respawned.
		c.killLocked()
		return grounding.LabelNeutral, 0, ctx.Err()
	case res := <-done:
		if res.err != nil {
			return grounding.LabelNeutral, 0, res.err
		}
		if res.r.Err != "" {
			return grounding.LabelNeutral, 0, fmt.Errorf("scd-entail: %s", res.r.Err)
		}
		return labelOf(res.r.Label), res.r.Prob, nil
	}
}

// killLocked terminates the helper process. The caller holds c.mu.
func (c *Client) killLocked() {
	if c.cmd != nil && c.cmd.Process != nil {
		_ = c.cmd.Process.Kill()
	}
}

// Close stops the helper.
func (c *Client) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	_ = c.stdin.Close()
	return c.cmd.Wait()
}

func labelOf(s string) grounding.Label {
	switch s {
	case "entailment":
		return grounding.LabelEntailment
	case "contradiction":
		return grounding.LabelContradiction
	default:
		return grounding.LabelNeutral
	}
}
