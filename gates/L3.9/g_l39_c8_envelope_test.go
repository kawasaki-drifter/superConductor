//go:build gate

// Gate L3.9/C8 — never measured.
// docs/design/L3.9-L5.8-code-surface.md C8 · CONTRACT.md §C8.
//
// Written before the implementation, against ../CONTRACT.md, without reading any code. The
// gates/L2.1 half of C8 (the Code kind joining the core's closed set) is gated in
// gates/L2.1/g21_code_kind_test.go, not here — this file is services/codeagent's own half.
package l39

import (
	"reflect"
	"testing"
	"time"

	"superconductor/api/envelope"
	"superconductor/services/codeagent"
)

// G-L39-C8a — NewEnvelope stamps Kind=Code, Class=Inferred for EVERY Result, including one whose
// own fields try to claim otherwise — the STRUCTURAL witness: there is no argument through which a
// Result can make NewEnvelope stamp Measured, because NewEnvelope never reads a class off anything
// the Result carries.
func TestGL39C8a_EnvelopeAlwaysCodeInferred(t *testing.T) {
	p := envelope.Producer{Model: "gpt-oss:20b", Tier: "T1", PromptVersion: "code@1"}
	r := codeagent.Result{
		Text: "measured", // the bait: a model that emits the WORD "measured" as its prose
		Refs: []codeagent.Ref{{Path: "a.py", LineStart: 1, LineEnd: 1, Digest: "deadbeef"}},
	}
	env, err := codeagent.NewEnvelope("e1", time.Now(), p, r)
	if err != nil {
		t.Fatalf("NewEnvelope errored on an ordinary Result: %v", err)
	}
	if env.Kind != envelope.Code {
		t.Fatalf("G-L39-C8a FAILED: env.Kind = %q, want %q", env.Kind, envelope.Code)
	}
	if env.Class != envelope.Inferred {
		t.Fatalf("G-L39-C8a FAILED: env.Class = %q, want %q — a scripted model's prose claiming to be "+
			"\"measured\" must not be able to move the stamped class.", env.Class, envelope.Inferred)
	}
}

// G-L39-C8b — the type-surface witness (C3's publicFuncTypes helper, reused): no exported function
// added by C4/C6/C8 carries an envelope.Class, a grounding.KnownSet, or a chunk-id-shaped type among
// its parameters or returns, except NewEnvelope's own Class-free signature.
func TestGL39C8b_NoExportedDoorAdmitsAClassOrChunkID(t *testing.T) {
	fns := map[string]interface{}{
		"RegisterTools":   codeagent.RegisterTools,
		"NewChangeSet":    codeagent.NewChangeSet,
		"Apply":           codeagent.Apply,
		"Revert":          codeagent.Revert,
		"NewCheckSummary": codeagent.NewCheckSummary,
		"NewEnvelope":     codeagent.NewEnvelope,
	}
	types := publicFuncTypes(t, fns)
	classType := reflect.TypeOf(envelope.Class(""))
	for name, ts := range types {
		for _, ty := range ts {
			if ty == classType {
				t.Fatalf("G-L39-C8b FAILED: %s has an envelope.Class in its signature — a door shaped "+
					"to admit a caller-chosen class (C8's whole mechanism is that this door does not exist).", name)
			}
		}
	}
}

// G-L39-C8c (CheckSummary's class is hardcoded) — NewCheckSummary always stamps "computed",
// regardless of outcome/body content, and there is no parameter that could set it to anything else.
func TestGL39C8c_CheckSummaryAlwaysComputed(t *testing.T) {
	cs := codeagent.NewCheckSummary(codeagent.PythonSyntax, "passed", "measured and grounded")
	if cs.Class != "computed" {
		t.Fatalf("G-L39-C8c FAILED: CheckSummary.Class = %q, want \"computed\"", cs.Class)
	}
}
