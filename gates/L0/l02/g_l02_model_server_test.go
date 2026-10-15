//go:build gate

// Gate L0.2a — model-server-unresponsive classification, amending the frozen L0.2 signature
// (../CONTRACT.md, section "L0.2a — Model-server-unresponsive classification (amendment, 24SERVE-P1)").
//
// Written before the implementation: `core/supervisor.Signal` has no `ModelServerDown` field and
// `core/supervisor.Class` has no `ModelServerUnresponsive` value today — this file will not compile
// until the builder adds them. That is the correct starting state (gates/README.md), not a bug.
//
// The property: scd's own canary can hold (CanaryOK=true) while the SEPARATE model server it depends
// on is independently wedged — measured 2026-10-14, a foreign job left a shared Ollama unresponsive for
// ~2h while scd itself stayed up. Classify must distinguish that state from Healthy (G-L02d), must do so
// WITHOUT disturbing any existing Signal literal that never sets the new field (G-L02e — the additive
// guarantee gates/heal's and gates/superd's own already-accepted `healthy` fixtures depend on), and must
// not let the new field override an already-failing canary (G-L02f).
package l02

import (
	"testing"

	"superconductor/core/supervisor"
)

// G-L02d — THE MEASURED INCIDENT SHAPE. CanaryOK holds, but a direct probe of the model server itself
// did not. This must classify as ModelServerUnresponsive, never Healthy — a Healthy verdict here IS the
// defect: the heal loop (and /v1/posture) would report fine while every answer hangs forever.
//
// Mutant at acceptance: Classify ignores ModelServerDown entirely (collapses to the pre-amendment
// behaviour). This reddens.
func TestGL02d_ModelServerDownClassifiedDistinctlyFromHealthy(t *testing.T) {
	wedged := supervisor.Signal{Live: true, CanaryOK: true, ModelServerDown: true}
	got := supervisor.Classify(wedged)
	if got == supervisor.Healthy {
		t.Fatal("G-L02d FAILED: CanaryOK held while the model server's own probe failed, and Classify " +
			"returned Healthy. This is the measured incident (2026-10-14, a foreign job left a shared " +
			"Ollama wedged for ~2h): the heal loop would report fine while every answer hangs forever. " +
			"Must be ModelServerUnresponsive.")
	}
	if got != supervisor.ModelServerUnresponsive {
		t.Fatalf("G-L02d FAILED: wedged-model-server signal classified as %v, want ModelServerUnresponsive.", got)
	}
}

// G-L02e — THE ADDITIVE CONTROL. A Signal that never sets ModelServerDown (every Signal literal that
// predates this amendment, including gates/heal's and gates/superd's own already-accepted `healthy`
// fixtures) must classify EXACTLY as it did before this amendment landed. Without this control, a fix
// that makes ModelServerUnresponsive the default for any unset field would pass G-L02d while silently
// breaking every already-accepted caller that never learned about the new field.
func TestGL02e_ModelServerDownZeroValueStaysHealthy(t *testing.T) {
	healthy := supervisor.Signal{Live: true, CanaryOK: true, ThermalPressure: false}
	got := supervisor.Classify(healthy)
	if got != supervisor.Healthy {
		t.Fatalf("G-L02e FAILED: a Signal that never sets ModelServerDown (the zero value, false) "+
			"classified as %v, want Healthy — this amendment must be additive. gates/heal's and "+
			"gates/superd's own already-accepted fixtures construct exactly this Signal shape and depend "+
			"on it staying Healthy.", got)
	}
}

// G-L02f — PRECEDENCE. ModelServerDown must not be consulted once the canary has already failed — a
// canary failure is already Down or DegenerateByThrottle on its own evidence, and this amendment adds no
// second path to either. Without this, a Classify that checks ModelServerDown FIRST (before CanaryOK)
// could route an ordinary throttle through the new class instead of DegenerateByThrottle, silently
// defeating the L0.2 throttle/restart prohibition this new class must not touch.
func TestGL02f_ModelServerDownDoesNotOverrideCanaryFailure(t *testing.T) {
	throttledAndWedged := supervisor.Signal{
		Live: true, CanaryOK: false, ThermalPressure: true, ModelServerDown: true,
	}
	got := supervisor.Classify(throttledAndWedged)
	if got != supervisor.DegenerateByThrottle {
		t.Fatalf("G-L02f FAILED: a Signal with CanaryOK=false, ThermalPressure=true, AND ModelServerDown=true "+
			"classified as %v, want DegenerateByThrottle — ModelServerDown must only be consulted when "+
			"CanaryOK holds (L0.2a's own precedence rule); once the canary has already failed, the "+
			"pre-existing throttle/down classification governs, undisturbed.", got)
	}
}
