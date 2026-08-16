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

// Client is a grounding.Entailer backed by the out-of-process scd-entail helper. It is self-healing: a
// helper that crashes or is killed for being unresponsive is respawned on the next call. Every failure
// path fails CLOSED — Entails returns an error, and the veto refuses — so self-healing never trades safety
// for availability. Every (re)spawn, not only the first, re-verifies each artifact's content against the
// digest ORIGINALLY PINNED at construction — a respawn that would re-exec a substituted file at the same
// path refuses instead of silently serving it (docs/00-PRODUCT.md:41).
type Client struct {
	mu sync.Mutex
	// spawn parameters, kept so a dead helper can be respawned. Pinned, not bare paths: spawnLocked
	// re-verifies each one's content on every (re)spawn against the digest recorded here at construction.
	bin, ortLib, model, tokenizer Pinned

	cmd   *exec.Cmd
	stdin io.WriteCloser
	enc   *json.Encoder
	dec   *json.Decoder
	dead  bool // the helper is known-dead; the next Entails respawns before sending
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

// NewClient spawns scd-entail with the provisioned, pinned artifacts and connects over stdin/stdout. Each
// artifact's digest is verified against its Pinned.SHA256 on this spawn AND on every later respawn
// (spawnLocked) — the attestation Activate performs is not a one-time gate, it is re-checked every time the
// helper process is (re)started.
func NewClient(bin, ortLib, model, tokenizer Pinned) (*Client, error) {
	c := &Client{bin: bin, ortLib: ortLib, model: model, tokenizer: tokenizer}
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.spawnLocked(); err != nil {
		return nil, err
	}
	return c, nil
}

// spawnLocked (re)starts the helper and rebuilds the codecs. The caller holds c.mu. Re-verifies every
// artifact's content against the digest pinned at construction BEFORE exec'ing anything — a respawn that
// would re-exec a path whose content no longer matches what was pinned refuses, exactly as Activate refuses
// a mismatch at t=0, and the tampered content is never run.
func (c *Client) spawnLocked() error {
	for _, a := range []Pinned{c.bin, c.ortLib, c.model, c.tokenizer} {
		got, err := sha256NoFollow(a.Path)
		if err != nil {
			return fmt.Errorf("entail artifact %q: %w", a.Path, err)
		}
		if got != a.SHA256 {
			return fmt.Errorf("entail artifact %q: digest mismatch on (re)spawn (have %s, want %s)", a.Path, got, a.SHA256)
		}
	}
	cmd := exec.Command(c.bin.Path, "--ort-lib", c.ortLib.Path, "--model", c.model.Path, "--tokenizer", c.tokenizer.Path)
	cmd.Stderr = os.Stderr
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	c.cmd = cmd
	c.stdin = stdin
	c.enc = json.NewEncoder(stdin)
	c.dec = json.NewDecoder(bufio.NewReader(stdout))
	c.dead = false
	return nil
}

// markDeadLocked kills the current helper and flags it for respawn. The caller holds c.mu.
func (c *Client) markDeadLocked() {
	c.killLocked()
	c.dead = true
}

// killLocked terminates the helper process. The caller holds c.mu.
func (c *Client) killLocked() {
	if c.cmd != nil && c.cmd.Process != nil {
		_ = c.cmd.Process.Kill()
	}
}

// Entails relays one (premise, hypothesis) to the helper and returns its label + entailment probability.
// It respawns a dead helper first (self-healing), enforces ctx as a deadline (an unresponsive helper is
// killed), and fails CLOSED on every transport error so the veto refuses. Requests are serialised — the
// classifier is millisecond-fast, so a single helper suffices.
func (c *Client) Entails(ctx context.Context, premise, hypothesis string) (grounding.Label, float64, error) {
	if err := ctx.Err(); err != nil {
		return grounding.LabelNeutral, 0, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.dead {
		if err := c.spawnLocked(); err != nil {
			return grounding.LabelNeutral, 0, fmt.Errorf("scd-entail respawn: %w", err)
		}
	}

	if err := c.enc.Encode(request{Premise: premise, Hypothesis: hypothesis}); err != nil {
		c.markDeadLocked()
		return grounding.LabelNeutral, 0, err
	}

	type result struct {
		r   reply
		err error
	}
	dec := c.dec                 // capture THIS helper's decoder; a later respawn must not be read here
	done := make(chan result, 1) // buffered so the reader goroutine never leaks if we return first
	go func() {
		var r reply
		err := dec.Decode(&r)
		done <- result{r, err}
	}()
	select {
	case <-ctx.Done():
		// The helper is unresponsive. Kill it (closing its stdout unblocks the reader with an error) and
		// flag for respawn so an orphaned reply cannot desync the next read. Fail closed.
		c.markDeadLocked()
		return grounding.LabelNeutral, 0, ctx.Err()
	case res := <-done:
		if res.err != nil {
			c.markDeadLocked()
			return grounding.LabelNeutral, 0, res.err
		}
		if res.r.Err != "" {
			return grounding.LabelNeutral, 0, fmt.Errorf("scd-entail: %s", res.r.Err)
		}
		return labelOf(res.r.Label), res.r.Prob, nil
	}
}

// Close stops the helper.
func (c *Client) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.stdin != nil {
		_ = c.stdin.Close()
	}
	if c.cmd != nil {
		return c.cmd.Wait()
	}
	return nil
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
