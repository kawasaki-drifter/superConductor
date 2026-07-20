//go:build gate

// Gates G-HEAL-a … G-HEAL-d — the self-heal LOOP composition. BUILD-QUEUE Phase 5 / Track B.
// docs/01-ARCHITECTURE.md §5 (items 1–7); docs/02 L0; gates/heal/CONTRACT.md.
//
// Written against docs/01 §5 and the ALREADY-BUILT cores, WITHOUT reading any loop implementation —
// core/heal does not exist yet. This gate imports the real supervisor/repair cores and the proposed
// heal.Loop seam, so it does NOT COMPILE until the builder lands core/heal. A gate that does not
// compile is RED (gates/README.md) — the correct starting state, not a bug.
//
// It gates the COMPOSITION (the operational-done bar), not the units (already accepted): a fault must
// flow detect -> classify -> select -> allow-listed remediate -> record -> escalate, per §5.
package healgate

import (
	"context"
	"testing"
	"time"

	heal "superconductor/core/heal"
	repair "superconductor/core/repair-broker"
	"superconductor/core/supervisor"
)

// Signals (supervisor.Classify reads CanaryOK then ThermalPressure; Live is not classified).
var (
	healthy  = supervisor.Signal{Live: true, CanaryOK: true, ThermalPressure: false}
	throttle = supervisor.Signal{Live: true, CanaryOK: false, ThermalPressure: true}
	down     = supervisor.Signal{Live: true, CanaryOK: false, ThermalPressure: false}
)

// brokerWith builds a real broker over both playbooks; `ran` flags flip when a playbook's action runs,
// so the gate observes the EFFECT (docs/04 #14), not merely Execute's return.
func brokerWith(allow []repair.PlaybookID, ran map[repair.PlaybookID]*bool) *repair.Broker {
	mk := func(id repair.PlaybookID) repair.Playbook {
		return repair.Playbook{Run: func(context.Context) error { *ran[id] = true; return nil }}
	}
	return repair.New(
		map[repair.PlaybookID]repair.Playbook{
			repair.Restart:       mk(repair.Restart),
			repair.ThermalGovern: mk(repair.ThermalGovern),
		},
		allow,
	)
}

func flags() (map[repair.PlaybookID]*bool, *bool, *bool) {
	var restartRan, thermalRan bool
	return map[repair.PlaybookID]*bool{repair.Restart: &restartRan, repair.ThermalGovern: &thermalRan},
		&restartRan, &thermalRan
}

func fixedClock() func() time.Time { t := time.Unix(0, 0).UTC(); return func() time.Time { return t } }

// G-HEAL-a — classify + select flow through the loop, correctly (§5.2).
func TestGHealA_ClassifyAndSelect(t *testing.T) {
	ran, _, _ := flags()
	loop := heal.NewLoop(brokerWith([]repair.PlaybookID{repair.Restart, repair.ThermalGovern}, ran), repair.NewFlightRecorder(3, time.Minute), fixedClock())
	ctx := context.Background()

	if o := loop.Step(ctx, throttle); o.Class != supervisor.DegenerateByThrottle || o.Playbook != repair.ThermalGovern {
		t.Fatalf("G-HEAL-a FAILED: throttle -> class=%v playbook=%q, want DegenerateByThrottle/thermal-govern.", o.Class, o.Playbook)
	}
	if o := loop.Step(ctx, down); o.Class != supervisor.Down || o.Playbook != repair.Restart {
		t.Fatalf("G-HEAL-a FAILED: dead -> class=%v playbook=%q, want Down/restart.", o.Class, o.Playbook)
	}
	if o := loop.Step(ctx, healthy); o.Class != supervisor.Healthy || o.Playbook != "" || o.Remediated {
		t.Fatalf("G-HEAL-a FAILED: healthy -> class=%v playbook=%q remediated=%v, want Healthy/no-playbook/not-remediated.", o.Class, o.Playbook, o.Remediated)
	}
}

// G-HEAL-b — a throttle NEVER selects restart (docs/02 L0.2 verbatim). The safety-critical invariant:
// a restart does not cool the chip and burns the breaker budget.
func TestGHealB_ThrottleNeverRestarts(t *testing.T) {
	ran, restartRan, _ := flags()
	loop := heal.NewLoop(brokerWith([]repair.PlaybookID{repair.Restart, repair.ThermalGovern}, ran), repair.NewFlightRecorder(100, time.Hour), fixedClock())
	ctx := context.Background()
	for i := 0; i < 5; i++ {
		if o := loop.Step(ctx, throttle); o.Playbook == repair.Restart {
			t.Fatalf("G-HEAL-b FAILED: a throttle selected restart on step %d — a restart cannot cool the chip (docs/02 L0.2).", i)
		}
	}
	if *restartRan {
		t.Fatal("G-HEAL-b FAILED: the restart action RAN under a throttle fault — the throttle→restart prohibition was breached.")
	}
}

// G-HEAL-c — remediation is allow-list gated, the SECOND line of defence (§5.4). A selected-but-not-
// allow-listed playbook is refused AND its action does not run (observe the effect, docs/04 #14).
func TestGHealC_AllowListGates(t *testing.T) {
	ctx := context.Background()

	// Restart is selected for `down` but is NOT on the allow-list (only thermal-govern is).
	ran, restartRan, _ := flags()
	refuse := heal.NewLoop(brokerWith([]repair.PlaybookID{repair.ThermalGovern}, ran), repair.NewFlightRecorder(3, time.Minute), fixedClock())
	o := refuse.Step(ctx, down)
	if o.Remediated || o.Err == nil {
		t.Fatalf("G-HEAL-c FAILED: a non-allow-listed playbook reported remediated=%v err=%v — want not-remediated with an error.", o.Remediated, o.Err)
	}
	if *restartRan {
		t.Fatal("G-HEAL-c FAILED: the restart action RAN though restart was not allow-listed — a refusal that still runs the action is the silent-effect lie (docs/04 #14).")
	}

	// With restart allow-listed, the same fault remediates and the action runs.
	ran2, restartRan2, _ := flags()
	permit := heal.NewLoop(brokerWith([]repair.PlaybookID{repair.Restart, repair.ThermalGovern}, ran2), repair.NewFlightRecorder(3, time.Minute), fixedClock())
	if o := permit.Step(ctx, down); !o.Remediated || o.Err != nil || !*restartRan2 {
		t.Fatalf("G-HEAL-c FAILED: an allow-listed restart did not run: remediated=%v err=%v ran=%v.", o.Remediated, o.Err, *restartRan2)
	}
}

// G-HEAL-d — an oscillating loop escalates, not flaps (§5.6). n same-id firings within window trips it;
// firings beyond the window, or split across playbooks, or a healthy service, must NOT.
func TestGHealD_EscalateOnOscillation(t *testing.T) {
	ctx := context.Background()
	allow := []repair.PlaybookID{repair.Restart, repair.ThermalGovern}

	// Flapping: 3 throttle firings inside a 1-minute window -> escalate.
	now := time.Unix(0, 0).UTC()
	clock := func() time.Time { return now }
	ran, _, _ := flags()
	flap := heal.NewLoop(brokerWith(allow, ran), repair.NewFlightRecorder(3, time.Minute), clock)
	var escalated bool
	for i := 0; i < 3; i++ {
		escalated = flap.Step(ctx, throttle).Escalated
		now = now.Add(time.Second)
	}
	if !escalated {
		t.Fatal("G-HEAL-d FAILED: 3 same-playbook firings within the window did NOT escalate — the loop flaps forever (§5.6).")
	}

	// Control 1: same count spread BEYOND the window -> must not escalate.
	now2 := time.Unix(0, 0).UTC()
	clock2 := func() time.Time { return now2 }
	ran2, _, _ := flags()
	slow := heal.NewLoop(brokerWith(allow, ran2), repair.NewFlightRecorder(3, time.Second), clock2)
	for i := 0; i < 3; i++ {
		if slow.Step(ctx, throttle).Escalated {
			t.Fatal("G-HEAL-d FAILED: firings spread beyond the window escalated — a healthy-enough service was taken red.")
		}
		now2 = now2.Add(2 * time.Second)
	}

	// Control 2: firings split across DIFFERENT playbooks -> must not escalate (bucketed by id).
	now3 := time.Unix(0, 0).UTC()
	clock3 := func() time.Time { return now3 }
	ran3, _, _ := flags()
	mixed := heal.NewLoop(brokerWith(allow, ran3), repair.NewFlightRecorder(3, time.Minute), clock3)
	for i := 0; i < 4; i++ {
		sig := throttle
		if i%2 == 1 {
			sig = down
		}
		if mixed.Step(ctx, sig).Escalated {
			t.Fatal("G-HEAL-d FAILED: firings across DIFFERENT playbooks escalated — escalation must bucket by id (§5.6).")
		}
		now3 = now3.Add(time.Second)
	}
}
