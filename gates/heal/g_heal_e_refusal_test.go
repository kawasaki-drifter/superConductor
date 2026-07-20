//go:build gate

// Gate G-HEAL-e — a REFUSED playbook is not a FIRING, so repeated refusals do not trip escalation.
// ADDED AT ACCEPTANCE by the reviewer (pass 38), not at gate-authoring time — recorded with its reason
// in REVIEW-heal-accept.md. It closes the protocol hole the builder surfaced as H-heal-record-on-refusal:
// the builder records a Firing only when Execute actually ran (err == nil); the CONTRACT's ASCII
// pipeline drew `record` unconditionally after Execute. NO original gate disambiguated the two readings
// (G-HEAL-c never checks Escalated; G-HEAL-d's firings are all allow-listed), so both were gate-green —
// exactly the "prose carried a decision no gate observed" gap.
//
// docs/01 §5.6 counts the same playbook "FIRING N times in M minutes"; §5.4 makes a non-allow-listed id
// refused BEFORE the dry-run→execute→verify lifecycle — it never fires. §5.5 / L0.4: the recorder is a
// record of playbook FIRINGS. Every textual anchor ties "firing" to a playbook that RAN. This gate
// freezes the doc-faithful reading: a playbook refused by the allow-list (it ran NOTHING) must NOT be
// counted toward the firing-based hysteresis. Escalating on it would misattribute a config error (an
// unallow-listed remedy) as genuine oscillation; that stuck-on-refusal safety concern is a DIFFERENT
// signal (persistent unremediated Err), owned by the LIVE cmd/superd watchdog (H-heal-c), not here.
//
// Reuses the helpers in g_heal_loop_test.go (same package healgate): brokerWith, flags, fixedClock, down.
package healgate

import (
	"context"
	"testing"
	"time"

	heal "superconductor/core/heal"
	repair "superconductor/core/repair-broker"
)

// G-HEAL-e — n refusals of the same selected-but-not-allow-listed playbook, all within the window, must
// NOT escalate: a refusal is not a firing (§5.6). `down` selects Restart; the allow-list carries only
// ThermalGovern, so every step refuses Restart and runs nothing.
func TestGHealE_RefusedIsNotAFiring(t *testing.T) {
	ctx := context.Background()
	ran, restartRan, _ := flags()
	// n == 3, window == 1m; the fixed clock puts every refusal inside the window — so IF a refusal were
	// (wrongly) recorded as a firing, the 3rd step would trip escalation. It must not.
	loop := heal.NewLoop(brokerWith([]repair.PlaybookID{repair.ThermalGovern}, ran), repair.NewFlightRecorder(3, time.Minute), fixedClock())

	for i := 0; i < 5; i++ {
		o := loop.Step(ctx, down)
		if o.Remediated || o.Err == nil {
			t.Fatalf("G-HEAL-e FAILED: step %d was supposed to be REFUSED (remediated=%v err=%v) — test setup no longer exercises the refusal path.", i, o.Remediated, o.Err)
		}
		if o.Escalated {
			t.Fatalf("G-HEAL-e FAILED: a REFUSED playbook tripped escalation on step %d — a refusal that ran nothing was counted as a firing (§5.6). Escalating on it misreads a config error as oscillation.", i)
		}
	}
	if *restartRan {
		t.Fatal("G-HEAL-e FAILED: the restart action RAN though restart was not allow-listed — there was no firing to record in the first place (docs/04 #14).")
	}
}
