//go:build gate

// Gates G-CODEan / G-CODEao — `24CODE-P44` (HIGH) / D-15, reviewer-authored BEFORE any of D-15's
// product change exists. `OPEN-FINDINGS.md` `24CODE-P44`: C11 ("an explicit context window... and a
// pinned reasoning level; window and level are part of the frozen candidate definition") names a
// context-window and reasoning-level requirement that NO code on this branch implements and NO gate in
// either CONTRACT file exercises — direct grep for `num_ctx`/`reasoning_effort`/`ReasoningEffort` across
// `services/inference/ollama.go` at authoring returns zero hits, and D-14's own `maxTurnTokens` (2048)
// was sized against the gates' scripted-corpus ceiling, never against a HIGH reasoning level's own
// chain-of-thought token cost. `D-C6`'s ruling (`ops/conductor/DECISIONS-PENDING.md`): the builder adds
// `num_ctx` and `reasoning_effort` to the Turn request, pinned and non-default, and re-derives
// `maxTurnTokens` to a floor of 8192 to cover high-reasoning output. This gate drives the SHAPE; the
// exact frozen values (reasoning_effort "high", num_ctx default 32768, maxTurnTokens default 16384) are
// D-15's own recording obligation in `docs/07-APP-API.md`, not re-asserted here — a gate that pinned the
// exact constant would learn the builder's own derivation instead of checking the property the ruling
// actually named: present, non-default, identical across calls.
//
// Same roster-entry shape as D-14's `g_code_ak_al_am_test.go` in this same package: drives
// `services/inference.ollamaModel.Turn` directly against a fake `/chat/completions` responder, reusing
// that file's `akalamTurn` helper. Needs no live model, no real jail, no `livegate` tag.
//
// G-CODEan is expected RED at authoring: `chatRequest` has no `num_ctx` field and no reasoning-level
// field at all (read directly from `services/inference/ollama.go` before writing this). G-CODEao is
// expected RED at authoring too: the current `maxTurnTokens` (2048) is below the 8192 floor D-15's own
// ruling sets, specifically because 2048 was sized before a pinned HIGH reasoning level existed as a
// requirement — a model reasoning at HIGH effort spends output tokens on a chain-of-thought BEFORE its
// answer, which D-14's own arithmetic (sized off a non-reasoning scripted corpus) never accounted for.
package code

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

// anAoCapture boots a fake engine that records every request body it receives and always answers an
// ordinary, complete reply — the same capture shape G-CODEak's fake engine uses, factored out here so
// both new gates share it without duplicating the handler.
func anAoCapture(t *testing.T) (*httptest.Server, func() []map[string]any) {
	t.Helper()
	var mu sync.Mutex
	var bodies []map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Errorf("INCONCLUSIVE: the request body is not JSON: %v (%s)", err, raw)
		}
		mu.Lock()
		bodies = append(bodies, body)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"choices":[{"message":{"content":"{\"claims\":[]}"},"finish_reason":"stop"}]}`)
	}))
	t.Cleanup(srv.Close)
	return srv, func() []map[string]any {
		mu.Lock()
		defer mu.Unlock()
		return append([]map[string]any(nil), bodies...)
	}
}

// anAoField looks a key up at the top level of the request body first, then inside a nested "options"
// object if present — the real field's exact placement (a top-level key, matching `max_tokens`'s own
// shape, or nested the way Ollama's native `/api/chat` endpoint takes `num_ctx`) is the builder's wire
// choice, not something D-C6's ruling pins; this gate checks the NAMES the ruling pins
// (`num_ctx`/`reasoning_effort`) reach the wire somewhere sensible, never a specific path.
func anAoField(body map[string]any, key string) (any, bool) {
	if v, ok := body[key]; ok {
		return v, true
	}
	if opts, ok := body["options"].(map[string]any); ok {
		if v, ok := opts[key]; ok {
			return v, true
		}
	}
	return nil, false
}

// =============================================================================
// G-CODEan — every Turn request carries an explicit, non-default, consistent context window and
// reasoning level (C11's second named requirement; D-14's max_tokens work only covered the OUTPUT
// budget, not the window or the reasoning level C11's own sentence also requires).
// =============================================================================

func TestGCodean_TurnCarriesExplicitContextWindowAndReasoningLevel(t *testing.T) {
	srv, captured := anAoCapture(t)

	for i := 0; i < 2; i++ {
		if _, err := akalamTurn(t, context.Background(), srv.URL, "gate-codean:fixture"); err != nil {
			t.Fatalf("G-CODEan INCONCLUSIVE: Turn %d: %v", i, err)
		}
	}

	bodies := captured()
	if len(bodies) != 2 {
		t.Fatalf("G-CODEan INCONCLUSIVE: want 2 captured requests, the fake engine recorded %d", len(bodies))
	}

	// num_ctx: present, numeric, positive, and above a floor clearly past an unset/default-sized window
	// (Ollama's own documented default is "far too small for agents" at a few thousand tokens) — 8192 is
	// comfortably below D-15's own chosen default (32768) and comfortably above a silently-defaulted
	// window, so it distinguishes "explicitly set to something deliberate" from "left at the runtime
	// default" without this gate pinning the exact frozen constant that is D-15's recording obligation.
	const nonDefaultContextFloor = 8192
	var firstCtx float64
	for i, b := range bodies {
		raw, ok := anAoField(b, "num_ctx")
		if !ok {
			t.Fatalf("G-CODEan FAILED (24CODE-P44/D-15): request %d carries no num_ctx anywhere in the "+
				"request body (checked top level and a nested \"options\" object). C11 requires an "+
				"explicit context window -- 'the runtime default is never relied on' -- and gpt-oss's own "+
				"model review names the runtime default as silently truncating an agent's transcript. "+
				"Request body: %v", i, b)
		}
		n, ok := raw.(float64)
		if !ok || n <= 0 {
			t.Fatalf("G-CODEan FAILED: request %d's num_ctx is %#v, want a positive number", i, raw)
		}
		if n < nonDefaultContextFloor {
			t.Fatalf("G-CODEan FAILED: request %d's num_ctx is %v, which is at or below %d -- too small to "+
				"read as a deliberate, non-default window rather than whatever the engine would have used "+
				"unset", i, raw, nonDefaultContextFloor)
		}
		if i == 0 {
			firstCtx = n
		} else if n != firstCtx {
			t.Fatalf("G-CODEan FAILED: num_ctx varies across Turn calls (%v then %v) -- C11 names window "+
				"and level as 'part of the frozen candidate definition', a fixed constant, never a "+
				"per-request computation", firstCtx, n)
		}
	}

	// reasoning_effort: present, non-empty, and identical every call -- the model review's own line 137
	// is explicit that gpt-oss must be given a pinned reasoning level or its published coding scores do
	// not reproduce; an absent or varying level is exactly the ungated, unmeasured condition C11 forbids.
	var firstEffort string
	for i, b := range bodies {
		raw, ok := anAoField(b, "reasoning_effort")
		if !ok {
			t.Fatalf("G-CODEan FAILED (24CODE-P44/D-15): request %d carries no reasoning_effort anywhere "+
				"in the request body (checked top level and a nested \"options\" object). C11 requires a "+
				"pinned reasoning level, named a requirement (not tuning) because gpt-oss's published "+
				"coding scores were reproduced only with one set. Request body: %v", i, b)
		}
		s, ok := raw.(string)
		if !ok || s == "" {
			t.Fatalf("G-CODEan FAILED: request %d's reasoning_effort is %#v, want a non-empty string", i, raw)
		}
		if i == 0 {
			firstEffort = s
		} else if s != firstEffort {
			t.Fatalf("G-CODEan FAILED: reasoning_effort varies across Turn calls (%q then %q) -- C11 names "+
				"level as part of the frozen candidate definition, a pinned constant, never a per-request "+
				"or per-caller choice", firstEffort, s)
		}
	}
}

// =============================================================================
// G-CODEao — the Turn output budget (D-14's maxTurnTokens) is re-derived to cover a HIGH reasoning
// level's own chain-of-thought token cost, not just the gates' non-reasoning scripted-corpus ceiling.
// =============================================================================

func TestGCodeao_OutputBudgetCoversHighReasoningTurns(t *testing.T) {
	srv, captured := anAoCapture(t)

	if _, err := akalamTurn(t, context.Background(), srv.URL, "gate-codeao:fixture"); err != nil {
		t.Fatalf("G-CODEao INCONCLUSIVE: Turn: %v", err)
	}

	bodies := captured()
	if len(bodies) != 1 {
		t.Fatalf("G-CODEao INCONCLUSIVE: want 1 captured request, the fake engine recorded %d", len(bodies))
	}

	const reasoningOutputFloor = 8192
	raw, ok := bodies[0]["max_tokens"]
	if !ok {
		t.Fatalf("G-CODEao FAILED (24CODE-P44/D-15): the request carries no max_tokens at all -- " +
			"G-CODEak's own property has rotted, or D-15's re-derivation dropped the field instead of " +
			"raising it")
	}
	n, ok := raw.(float64)
	if !ok || n <= 0 {
		t.Fatalf("G-CODEao FAILED: max_tokens is %#v, want a positive number", raw)
	}
	if n < reasoningOutputFloor {
		t.Fatalf("G-CODEao FAILED (24CODE-P44/D-15): max_tokens is %v, below the %d floor D-15's ruling "+
			"sets. D-14's original 2048 was sized off the largest legitimate output the gates' own "+
			"NON-REASONING scripted corpus produces, ×4 headroom -- it never accounted for a pinned HIGH "+
			"reasoning level spending output tokens on a chain-of-thought before its answer, which C11's "+
			"reasoning-level requirement (gated by G-CODEan above) now makes a live cost on every real "+
			"Turn call", n, reasoningOutputFloor)
	}
}
