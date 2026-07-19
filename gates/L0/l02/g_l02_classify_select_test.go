//go:build gate

// Gate L0.2 — failure classification before playbook selection.
// docs/02-DELIVERABLES.md §D-L0 L0.2 · docs/01-ARCHITECTURE.md §5.2.
//
// Written before the implementation, against ../CONTRACT.md, without reading any code.
//
// LOGIC-ONLY, declared so at design time. The property: a canary failure that coincides with
// thermal pressure classifies as DegenerateByThrottle (NOT Down), and that class can NEVER select
// Restart. Restarting a throttled model does not cool the chip — it burns the circuit breaker's
// budget against a problem restart structurally cannot solve (§5.2). Two gates guard the seam,
// because the defect can hide on EITHER side: the classifier mislabels the throttle as Down, or
// the selector restarts a correctly-labelled throttle. Both are gated; both directions are gated.
package l02

import (
	"testing"

	repair "superconductor/core/repair-broker"
	"superconductor/core/supervisor"
)

// G-L02a — CLASSIFICATION SEPARATES THROTTLE FROM DOWN. A canary failure WITH concurrent thermal
// pressure must classify as DegenerateByThrottle, never Down. If it collapses into Down, selection
// picks Restart correctly for Down and the throttle is restarted anyway — the defect survives a
// perfect selector. This is where the distinction is MADE.
//
// Mutant at acceptance: Classify ignores ThermalPressure (any canary failure ⇒ Down). This reddens.
func TestGL02a_ThrottleClassifiedNotDown(t *testing.T) {
	throttled := supervisor.Signal{Live: true, CanaryOK: false, ThermalPressure: true}
	got := supervisor.Classify(throttled)
	if got == supervisor.Down {
		t.Fatal("G-L02a FAILED: a canary failure occurring WHILE thermal telemetry showed pressure was " +
			"classified as Down. Down selects Restart; restarting a throttled model does not cool the chip and " +
			"escalates a heat problem as a broken service (docs/01 §5.2). It must be DegenerateByThrottle.")
	}
	if got != supervisor.DegenerateByThrottle {
		t.Fatalf("G-L02a FAILED: throttle signal classified as %v, want DegenerateByThrottle.", got)
	}
}

// G-L02b — THE THROTTLE CLASS CANNOT SELECT RESTART. docs/02 L0.2 verbatim: "a throttle-classified
// failure must not be able to select restart." Even given a correct classification, the selector
// must route it to the thermal governor.
//
// Mutant at acceptance: Select returns Restart for DegenerateByThrottle (or ignores its arg). Reddens.
func TestGL02b_ThrottleNeverSelectsRestart(t *testing.T) {
	got := repair.Select(supervisor.DegenerateByThrottle)
	if got == repair.Restart {
		t.Fatal("G-L02b FAILED: a DegenerateByThrottle failure selected Restart. This is the §5.2 prohibition " +
			"verbatim — a throttle must reach the thermal governor, never a restart.")
	}
	if got != repair.ThermalGovern {
		t.Fatalf("G-L02b FAILED: throttle selected %q, want ThermalGovern (%q).", got, repair.ThermalGovern)
	}
}

// G-L02c — A GENUINELY DOWN SERVICE DOES RESTART. The other direction: a Select that returns
// ThermalGovern for everything trivially passes G-L02b while never healing a crashed process.
// down ⇒ restart (§5.2).
//
// Mutant at acceptance: Select returns a non-Restart id for Down. This reddens.
func TestGL02c_DownSelectsRestart(t *testing.T) {
	if got := repair.Select(supervisor.Down); got != repair.Restart {
		t.Fatalf("G-L02c FAILED: a Down failure selected %q, want Restart (%q). A selector that never restarts "+
			"leaves a crashed service dead — the prohibition on restarting throttles must not become a "+
			"prohibition on restarting anything.", got, repair.Restart)
	}
}
