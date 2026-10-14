//go:build gate

// Gates G-CODEak / G-CODEal / G-CODEam — `24CODE-P40` (HIGH) / D-14, reviewer-authored BEFORE any of
// D-14's product change exists. `OPEN-FINDINGS.md` `24CODE-P40`: run-1's second entrant ran one
// `/chat/completions` turn for ~100 minutes and 250,392 tokens after the driver's own watchdog had
// closed the client, because `services/inference/ollama.go`'s `chatRequest` carries no `max_tokens` at
// all and nothing in `Turn` treats a length-truncated reply as anything but an ordinary answer. D-14's
// ruling: (1) every Turn request carries a fixed `max_tokens` bound; (2) a `finish_reason:"length"`
// reply is a Turn ERROR, never parsed as a Step; (3) the request Turn already builds is the one the
// caller's context controls, so a client disconnect (the SSE closing) ends the HTTP exchange with the
// engine promptly — scd's OWN half of cancellation, which is distinct from (and does not depend on)
// Ollama ever honouring it on ITS side.
//
// These three gates drive `services/inference.ollamaModel.Turn` DIRECTLY against a fake
// `/chat/completions` responder — the same roster-entry shape `gates/remote-host/g_rh_client_test.go`
// already uses for this exact package (`inference.NewOllamaProvider` → `.For` → `.Turn`), not the
// `//go:build gate` scripted fixture model (`cmd/scd/code_gate.go`), which never calls this package at
// all (`gates/code/CONTRACT.md`'s own Scope section: "The real inference engine (Ollama) is a LIVE
// obligation, out of scope [t]here"). The engine host here is a deterministic fake, never a live model,
// so this needs no `livegate` tag and no real jail.
//
// G-CODEak and G-CODEal are expected RED at authoring: `chatRequest` has no `max_tokens` field and
// `Turn` never inspects `finish_reason` at all (read directly from `services/inference/ollama.go`
// before writing these). G-CODEam is DIFFERENT IN KIND — `Turn` already builds its request with
// `http.NewRequestWithContext(ctx, ...)`, so this gate is a CONTROL, expected GREEN at authoring: it
// exists to prove the one layer scd actually controls was never the hole, so (1)'s `max_tokens` bound is
// correctly the whole fix rather than a bound stacked on top of a cancellation bug nobody had measured.
package code

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"superconductor/services/agent"
	"superconductor/services/inference"
	"superconductor/services/router"
)

// akalamTurn dials a fake engine at srv.URL and drives exactly one Turn.
func akalamTurn(t *testing.T, ctx context.Context, srvURL, tag string) (agent.Step, error) {
	t.Helper()
	p, err := inference.NewOllamaProvider(srvURL)
	if err != nil {
		t.Fatalf("NewOllamaProvider: %v", err)
	}
	m, err := p.For(ctx, router.Session{Model: router.Entry{Name: tag}})
	if err != nil {
		t.Fatalf("For: %v", err)
	}
	return m.Turn(ctx, []agent.Message{{Role: agent.User, Content: "probe"}})
}

// =============================================================================
// G-CODEak — every Turn request carries a fixed, positive output bound.
// =============================================================================

func TestGCodeak_TurnCarriesAnOutputBudget(t *testing.T) {
	var mu sync.Mutex
	var bodies []map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Errorf("G-CODEak INCONCLUSIVE: the request body is not JSON: %v (%s)", err, raw)
		}
		mu.Lock()
		bodies = append(bodies, body)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"choices":[{"message":{"content":"{\"claims\":[]}"},"finish_reason":"stop"}]}`)
	}))
	t.Cleanup(srv.Close)

	for i := 0; i < 2; i++ {
		if _, err := akalamTurn(t, context.Background(), srv.URL, "gate-codeak:fixture"); err != nil {
			t.Fatalf("G-CODEak INCONCLUSIVE: Turn %d: %v", i, err)
		}
	}

	mu.Lock()
	got := append([]map[string]any(nil), bodies...)
	mu.Unlock()
	if len(got) != 2 {
		t.Fatalf("G-CODEak INCONCLUSIVE: want 2 captured requests, the fake engine recorded %d", len(got))
	}

	var first float64
	for i, b := range got {
		raw, ok := b["max_tokens"]
		if !ok {
			t.Fatalf("G-CODEak FAILED (24CODE-P40/D-14): request %d of the chat request carries no "+
				"max_tokens field at all. An engine whose decode never emits EOS (a grammar-constrained "+
				"temperature-0 decode can simply never stop) then holds the appliance's single inference "+
				"slot indefinitely -- run-1 measured ~100 minutes and 250,392 tokens on ONE such request, "+
				"with no other request served on that slot in between (ops/CODE-EVAL-evidence/run-1-ABORTED.md). "+
				"Request body: %v", i, b)
		}
		n, ok := raw.(float64)
		if !ok || n <= 0 {
			t.Fatalf("G-CODEak FAILED: request %d's max_tokens is %#v, want a positive number", i, raw)
		}
		if i == 0 {
			first = n
		} else if n != first {
			t.Fatalf("G-CODEak FAILED: max_tokens varies across Turn calls (%v then %v) -- D-14 names it a "+
				"FIXED constant (maxTurnTokens), set once from the gates' own scripted-corpus ceiling, never "+
				"computed per request", first, n)
		}
	}
}

// =============================================================================
// G-CODEal — a finish_reason:"length" reply is a Turn ERROR, never an ordinary Final.
// =============================================================================

func gCodealFake(finishReason, content string) *httptest.Server {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		resp := map[string]any{
			"choices": []map[string]any{{
				"message":       map[string]any{"content": content},
				"finish_reason": finishReason,
			}},
		}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	return srv
}

func TestGCodeal_FinishReasonLengthIsATurnError(t *testing.T) {
	// The reply is SYNTACTICALLY COMPLETE claims JSON in both subtests -- the property under test is
	// finish_reason alone, not "Turn correctly rejects malformed JSON" (a different, already-covered
	// defect class).
	const claimsJSON = `{"claims":[{"text":"x","citations":[],"class":"ungrounded"}]}`

	t.Run("control_stop_is_an_ordinary_final", func(t *testing.T) {
		srv := gCodealFake("stop", claimsJSON)
		t.Cleanup(srv.Close)
		step, err := akalamTurn(t, context.Background(), srv.URL, "gate-codeal:fixture")
		if err != nil {
			t.Fatalf("G-CODEal INCONCLUSIVE: an ordinary finish_reason:\"stop\" reply errored: %v", err)
		}
		if step.Final == "" {
			t.Fatalf("G-CODEal INCONCLUSIVE: an ordinary finish_reason:\"stop\" reply produced no Final at all")
		}
	})

	t.Run("length_is_a_turn_error_not_a_final", func(t *testing.T) {
		srv := gCodealFake("length", claimsJSON)
		t.Cleanup(srv.Close)
		step, err := akalamTurn(t, context.Background(), srv.URL, "gate-codeal:fixture")
		if err == nil {
			t.Fatalf("G-CODEal FAILED (24CODE-P40/D-14): the engine answered finish_reason:\"length\" with a "+
				"SYNTACTICALLY COMPLETE claims JSON (%q), and Turn returned it as an ordinary Final (%q) "+
				"instead of a Turn error. A reply cut off mid-thought by the output cap would then be parsed "+
				"and (through loop.Run/streamTask) treated as the model's honest, finished answer -- never "+
				"the bounded, honest incomplete terminal (C11) D-14 requires.", claimsJSON, step.Final)
		}
	})
}

// =============================================================================
// G-CODEam — CONTROL, expected GREEN at authoring: Turn's own request already carries the caller's
// context, so cancelling it (what a closed SSE connection does to streamTask's request context) ends
// the HTTP exchange with the engine promptly. Ollama's own non-propagation on ITS side is a separate,
// out-of-box problem that D-14's max_tokens bound exists to cover; this measures only scd's own half.
// =============================================================================

// The fake's handler itself is bounded at 3s regardless of what it observes (belt and braces: measured
// directly, a handler that has not yet read the request body does not reliably see r.Context().Done()
// fire on this Go toolchain even when the CLIENT'S context is cancelled and Do() itself returns
// immediately -- net/http's server-side close detection is keyed to the connection's read loop, not to
// the client's cancellation delivery. That is a net/http property, not a scd property, and it is NOT
// what this gate measures or relies on; the 3s bound here exists only so a correctly-passing run does
// not hang in httptest.Server.Close() waiting for this handler to return on its own).
func TestGCodeam_TurnReturnsPromptlyWhenTheCallersContextIsCancelled(t *testing.T) {
	reached := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(reached)
		select {
		case <-r.Context().Done():
		case <-time.After(3 * time.Second):
		}
	}))
	t.Cleanup(srv.Close)

	ctx, cancel := context.WithCancel(context.Background())
	turnDone := make(chan error, 1)
	go func() {
		_, err := akalamTurn(t, ctx, srv.URL, "gate-codeam:fixture")
		turnDone <- err
	}()

	select {
	case <-reached:
	case <-time.After(5 * time.Second):
		t.Fatal("G-CODEam INCONCLUSIVE: the fake engine never saw the request at all")
	}

	// Simulates the client closing the SSE connection mid-task: scd's own handler context ends, and
	// streamTask's ctx (threaded through loop.Run into Turn) is exactly that context.
	cancel()

	select {
	case err := <-turnDone:
		if err == nil {
			t.Fatal("G-CODEam FAILED: Turn returned a nil error after its context was cancelled before " +
				"any reply arrived")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("G-CODEam FAILED (24CODE-P40/D-14): Turn did not return within 2s of the caller cancelling " +
			"its context -- it built the outbound request with a context that does not carry the caller's " +
			"cancellation, so a client disconnect (the SSE closing) never ends the HTTP exchange with the " +
			"engine, and a dead task's slot is held for no reason at all. (Ollama's own non-propagation on " +
			"ITS side is why D-14's max_tokens bound is still needed even when this gate is green -- this " +
			"gate measures only scd's own half: whether Turn's own client call honours cancellation.)")
	}
}
