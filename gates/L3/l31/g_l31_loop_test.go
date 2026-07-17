//go:build gate

// Gate L3.1 — the thin agent loop.  docs/02-DELIVERABLES.md L3.1 · docs/01 §4
//
// Written before the implementation, against ../CONTRACT.md, without reading any code.
// If this file does not compile, the signature drifted and the gate is RED. That IS the
// signature check.
//
// LOGIC-ONLY (docs/04 #2). The Model here is the test's fake, standing in for the real router+model
// producer. These gates prove the loop's CONTROL LOGIC — it dispatches tool calls through the
// registry, feeds results back, is bounded, and returns the MODEL's answer, not a fabricated one.
// They MAY NOT be reported Operational; the Operational gate (a real router serving a real model
// over a real socket) is LIVE and lands with L1.1/L1.3.
package l31

import (
	"context"
	"strings"
	"testing"
	"time"

	"superconductor/services/agent"
)

// fnModel is a scripted Model: fn decides the next Step from the turn count and the transcript the
// loop has built so far. This is how a gate observes what the loop fed back — the model SEES it.
type fnModel struct {
	fn    func(calls int, transcript []agent.Message) (agent.Step, error)
	calls int
}

func (m *fnModel) Turn(_ context.Context, transcript []agent.Message) (agent.Step, error) {
	s, err := m.fn(m.calls, transcript)
	m.calls++
	return s, err
}

// G-L3.1a — a tool call is DISPATCHED THROUGH THE REGISTRY and its result is FED BACK.
//
// Turn 1 asks for a tool; turn 2 inspects the transcript for the tool's OUTPUT. The tool
// transforms its input ("HANDLED:"+args), so the transformed bytes appearing on turn 2 prove two
// things a loop cannot fake: the registered handler actually ran, and its result re-entered the
// transcript. A loop that skipped the registry and echoed the args would show "PAYLOAD" but never
// "HANDLED:PAYLOAD".
func TestGL31a_ToolCallDispatchedAndResultFedBack(t *testing.T) {
	reg := agent.NewToolRegistry()
	handlerRan := false
	tool, err := agent.NewTool("transform", "prefixes its input", func(_ context.Context, args []byte) ([]byte, error) {
		handlerRan = true
		return append([]byte("HANDLED:"), args...), nil
	})
	if err != nil {
		t.Fatalf("NewTool: %v", err)
	}
	if err := reg.Register(tool); err != nil {
		t.Fatalf("Register: %v", err)
	}

	m := &fnModel{fn: func(calls int, tr []agent.Message) (agent.Step, error) {
		if calls == 0 {
			return agent.Step{ToolCall: &agent.ToolCall{Name: "transform", Args: []byte("PAYLOAD")}}, nil
		}
		for _, msg := range tr {
			if strings.Contains(msg.Content, "HANDLED:PAYLOAD") {
				return agent.Step{Final: "SAW_TOOL_RESULT"}, nil
			}
		}
		return agent.Step{Final: "TOOL_RESULT_MISSING"}, nil
	}}

	loop, err := agent.NewLoop(m, reg, 5)
	if err != nil {
		t.Fatalf("NewLoop: %v", err)
	}
	got, err := loop.Run(context.Background(), "use the tool")
	if err != nil {
		t.Fatalf("Run: %v", err)
	}

	if !handlerRan {
		t.Fatal("G-L3.1a FAILED: the loop returned but the registered tool handler never ran — the " +
			"tool call was not dispatched through the registry.")
	}
	if got != "SAW_TOOL_RESULT" {
		t.Fatalf("G-L3.1a FAILED: the tool's transformed output ('HANDLED:PAYLOAD') did not reach the "+
			"model on the next turn (Run returned %q). The loop must feed a tool result BACK into the "+
			"transcript, or the agent is blind to what its tools returned.", got)
	}
}

// G-L3.1b — the loop is BOUNDED. A model that never finalizes must not spin forever.
//
// v1's double-Wait left a supervisor believing it had restarted, silently, forever. An unbounded
// agent loop is the same defect wearing a while(true). maxSteps is the bound; the loop must honour
// it and return an error, never fabricate a final. The 5s timeout is a HANG-GUARD so a broken
// impl fails instead of hanging CI — the real assertion is the step bound.
func TestGL31b_LoopIsBounded(t *testing.T) {
	reg := agent.NewToolRegistry()
	tool, _ := agent.NewTool("noop", "does nothing useful", func(_ context.Context, _ []byte) ([]byte, error) {
		return []byte("ok"), nil
	})
	reg.Register(tool)

	// Never returns a Final — always another tool call.
	m := &fnModel{fn: func(_ int, _ []agent.Message) (agent.Step, error) {
		return agent.Step{ToolCall: &agent.ToolCall{Name: "noop", Args: []byte("x")}}, nil
	}}
	loop, err := agent.NewLoop(m, reg, 3)
	if err != nil {
		t.Fatalf("NewLoop: %v", err)
	}

	type result struct {
		s   string
		err error
	}
	ch := make(chan result, 1)
	go func() {
		s, err := loop.Run(context.Background(), "spin forever")
		ch <- result{s, err}
	}()

	select {
	case r := <-ch:
		if r.err == nil {
			t.Fatalf("G-L3.1b FAILED: a loop whose model NEVER finalizes returned a final answer %q with "+
				"no error — it either fabricated a final or ignored maxSteps.", r.s)
		}
		if m.calls > 3 {
			t.Fatalf("G-L3.1b FAILED: maxSteps=3 but the model was called %d times — the loop is "+
				"unbounded (v1's double-Wait, a while(true)).", m.calls)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("G-L3.1b FAILED: Run did not return within 5s on a never-finalizing model — the loop is " +
			"unbounded and hung.")
	}
}

// G-L3.1c — the dependencies are REQUIRED, and maxSteps must be positive.
//
// docs/04 #1: the v1 test supplied its own provision: hook and the shipped path defaulted to a
// no-op. Here the loop's model and registry are required constructor args — the production path
// does not construct its own — and an unbounded step count is refused. Both halves: a proper
// construction succeeds, or the refusals below prove nothing.
func TestGL31c_DependenciesRequired(t *testing.T) {
	reg := agent.NewToolRegistry()
	good := &fnModel{fn: func(int, []agent.Message) (agent.Step, error) {
		return agent.Step{Final: "x"}, nil
	}}

	if _, err := agent.NewLoop(nil, reg, 3); err == nil {
		t.Fatal("G-L3.1c FAILED: NewLoop accepted a nil Model. The loop must be handed its model — a " +
			"loop that defaults or constructs its own is docs/04 #1.")
	}
	if _, err := agent.NewLoop(good, nil, 3); err == nil {
		t.Fatal("G-L3.1c FAILED: NewLoop accepted a nil registry.")
	}
	if _, err := agent.NewLoop(good, reg, 0); err == nil {
		t.Fatal("G-L3.1c FAILED: NewLoop accepted maxSteps=0 — an unbounded loop.")
	}
	if _, err := agent.NewLoop(good, reg, -1); err == nil {
		t.Fatal("G-L3.1c FAILED: NewLoop accepted a negative maxSteps.")
	}
	if _, err := agent.NewLoop(good, reg, 3); err != nil {
		t.Fatalf("G-L3.1c FAILED: NewLoop rejected a VALID construction (%v) — then the refusals above "+
			"pass for the wrong reason.", err)
	}
}

// G-L3.1d — the answer comes FROM the model, not from the loop.
//
// The both-halves partner to G-L3.1b: a finalizing model's exact text is what Run returns. A loop
// that hardcoded, templated, or altered the answer would fail this — and this is the anchor the
// acceptance mutant attacks (replace the returned final with a constant ⇒ red).
func TestGL31d_AnswerComesFromModel(t *testing.T) {
	m := &fnModel{fn: func(int, []agent.Message) (agent.Step, error) {
		return agent.Step{Final: "MODEL_SPOKE_THIS_EXACT_STRING"}, nil
	}}
	loop, err := agent.NewLoop(m, agent.NewToolRegistry(), 3)
	if err != nil {
		t.Fatalf("NewLoop: %v", err)
	}
	got, err := loop.Run(context.Background(), "answer me")
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got != "MODEL_SPOKE_THIS_EXACT_STRING" {
		t.Fatalf("G-L3.1d FAILED: Run returned %q, not the model's final answer. The loop must return the "+
			"MODEL's answer — a loop that fabricates or rewrites it is the disease this platform exists to "+
			"prevent (docs/00 §2: never a silent guess).", got)
	}
}
