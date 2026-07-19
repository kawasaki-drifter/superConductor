//go:build gate

// Gate L0.4 — flight recorder + heal-loop hysteresis: an oscillating loop must escalate, not flap.
// docs/02-DELIVERABLES.md §D-L0 L0.4 · docs/01-ARCHITECTURE.md §5.5–5.6 · docs/04 #8 · docs/03 §4.
//
// Written before the implementation, against ../CONTRACT.md (L0.4 section), without reading any
// code — none exists (`core/repair-broker` has no flight recorder / hysteresis yet). Until the
// builder lands `Firing` / `FlightRecorder` / `NewFlightRecorder` / `Record` / `Escalated`, this
// package does not compile against the real `repair` package, and that non-compile IS red
// (RED-by-signature) — the same discipline L3.4's `l34/` used.
//
// The v1 failure reproduced: a self-heal loop that thrashes green-amber-green forever instead of
// escalating — "the difference between self-healing and self-thrashing" (docs/01 §5.6). The gate
// observes the EFFECT: the escalation decision `Escalated()` computes over recorded firings, driven
// with real timestamps the gate places (docs/04 #1 — the gate does not inject the verdict; it feeds
// a history and asserts the mechanism's own per-playbook windowing). Both halves are gated (docs/03
// §4): a flap MUST escalate, and a non-oscillation MUST NOT.
//
// The LIVE half — a real service oscillating on the target machine, real firings over wall-clock,
// the broker actually refusing to re-fire — is deferred to the appliance real-fault pass (docs/01
// §4.1), recorded in ../CONTRACT.md. This gate is the deterministic decision only.
package l04

import (
	"testing"
	"time"

	repair "superconductor/core/repair-broker"
)

// The threshold the gate exercises: the SAME playbook firing 3 times within a 10-minute span trips
// escalation. These are the gate's chosen values, not production's — the mechanism under test is
// per-playbook counting inside a bounded window, parameterised (docs/04 #1).
const (
	n      = 3
	window = 10 * time.Minute
)

// base is a fixed instant so every history is deterministic — no wall clock, no flake.
var base = time.Date(2026, 7, 20, 12, 0, 0, 0, time.UTC)

// record builds a recorder at the gate threshold and appends the given firings.
func record(firings ...repair.Firing) *repair.FlightRecorder {
	r := repair.NewFlightRecorder(n, window)
	for _, f := range firings {
		r.Record(f)
	}
	return r
}

func at(id repair.PlaybookID, offset time.Duration) repair.Firing {
	return repair.Firing{ID: id, At: base.Add(offset)}
}

// G-L04a — AN OSCILLATION ESCALATES. Three firings of the SAME playbook (Restart) inside the
// 10-minute window (0, +2m, +4m — span 4m). Hysteresis MUST trip. A mechanism that never escalates
// (Escalated a constant false) leaves the heal loop thrashing forever — the v1 self-heal failure
// (docs/01 §5.6, docs/04 #8: a predicate that cannot say "yes, escalate" is not a predicate).
//
// Mutant at acceptance: make Escalated return a constant false. This reddens.
func TestGL04a_OscillationEscalates(t *testing.T) {
	r := record(
		at(repair.Restart, 0),
		at(repair.Restart, 2*time.Minute),
		at(repair.Restart, 4*time.Minute),
	)
	if !r.Escalated() {
		t.Fatalf("G-L04a FAILED: the same playbook fired %d times within %s (0, +2m, +4m) and Escalated() "+
			"returned false. An oscillating heal loop must ESCALATE, not flap green-amber-green forever "+
			"(docs/01 §5.6, docs/02 L0.4). This is v1 self-thrashing shipped.", n, window)
	}
}

// G-L04b — BELOW THRESHOLD DOES NOT ESCALATE. Only two firings (< n). Hysteresis MUST NOT trip.
// This is the SECOND half (docs/03 §4): a mechanism that escalates everything (Escalated a constant
// true) passes G-L04a while marking a healthy service red and healing nothing.
//
// Mutant at acceptance: make Escalated return a constant true. This reddens (here, and G-L04c/d).
func TestGL04b_BelowThresholdDoesNotEscalate(t *testing.T) {
	r := record(
		at(repair.Restart, 0),
		at(repair.Restart, 2*time.Minute),
	)
	if r.Escalated() {
		t.Fatalf("G-L04b FAILED: only %d firings (below the threshold of %d) and Escalated() returned true. "+
			"A single retry is not an oscillation; escalating it takes a healthy service red and heals "+
			"nothing. The escalate-half only means something because this non-escalate-half holds.", 2, n)
	}
}

// G-L04c — N FIRINGS SPREAD BEYOND THE WINDOW DO NOT ESCALATE. Three firings of Restart, but at 0,
// +6m, +13m — no three fall within a 10-minute span (the outer pair alone spans 13m). "N times in M
// MINUTES" (docs/01 §5.6): a decision that counts n firings regardless of when they happened reads
// an occasional restart spread over a long interval as an oscillation. Hysteresis MUST NOT trip.
//
// Mutant at acceptance: drop the window check — count n same-id firings ignoring their timestamps.
// This reddens.
func TestGL04c_SpreadBeyondWindowDoesNotEscalate(t *testing.T) {
	r := record(
		at(repair.Restart, 0),
		at(repair.Restart, 6*time.Minute),
		at(repair.Restart, 13*time.Minute), // 0..13m spans 13m > 10m; no 3 fit any 10m span
	)
	if r.Escalated() {
		t.Fatalf("G-L04c FAILED: %d firings spread across 13m (0, +6m, +13m) — none within the %s window — "+
			"and Escalated() returned true. Hysteresis is 'N times in M MINUTES' (docs/01 §5.6); a decision "+
			"that ignores the time window flags a slow, occasional restart as a self-thrashing loop.", n, window)
	}
}

// G-L04d — N FIRINGS ACROSS DIFFERENT PLAYBOOKS DO NOT ESCALATE. Two firings of Restart and two of
// ThermalGovern, all within 3m — four firings inside the window, but no SINGLE playbook reaches n.
// "The SAME playbook firing N times" (docs/01 §5.6): a decision that counts TOTAL firings rather
// than per-playbook aggregates two unrelated, healthy single-retries into a false escalation.
// Hysteresis MUST NOT trip.
//
// Mutant at acceptance: count total firings across all ids instead of per-playbook. This reddens.
func TestGL04d_DifferentPlaybooksDoNotAggregate(t *testing.T) {
	r := record(
		at(repair.Restart, 0),
		at(repair.ThermalGovern, 1*time.Minute),
		at(repair.Restart, 2*time.Minute),
		at(repair.ThermalGovern, 3*time.Minute),
	)
	if r.Escalated() {
		t.Fatalf("G-L04d FAILED: %d total firings within the window but no single playbook fired %d times "+
			"(Restart×2, ThermalGovern×2) and Escalated() returned true. Hysteresis is about the SAME "+
			"playbook oscillating (docs/01 §5.6); aggregating distinct playbooks escalates a healthy system.", 4, n)
	}
}
