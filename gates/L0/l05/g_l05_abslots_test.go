//go:build gate

// Gate L0.5 — A/B (blue-green) application slots: a health check gates the atomic switch, and a
// failed check auto-reverts. docs/02-DELIVERABLES.md §D-L0 L0.5 · docs/01-ARCHITECTURE.md §5.7 ·
// docs/00-PRODUCT.md §6 · docs/03 §4 · docs/04 #14.
//
// Written before the implementation, against ../CONTRACT.md (L0.5 section), WITHOUT reading any code
// — none exists (`core/updater` is unbuilt; docs/05 §2 names no home for it, a recorded hole below
// and in ../CONTRACT.md). Until the builder lands `SlotID` / `SlotManager` / `NewSlotManager` /
// `Active` / `Deploy`, this package does not compile against the real `updater` package, and that
// non-compile IS red (RED-by-signature) — the same discipline l04/ and L3.4's l34/ used.
//
// The property (docs/01 §5.7): "Updates land in the inactive slot; a health check gates the atomic
// switch; failure auto-reverts." This is the §5 recovery principle applied to updates — recover by
// rolling back to known-good. The deadly defect is shipping a broken slot: committing the switch
// before, or regardless of, the health result, with no way back.
//
// The gate observes the EFFECT — `Active()`, the slot the manager reports as serving — never a proxy
// (not "SwitchSlot was called"). The health signal is a caller-supplied input the gate drives
// deterministically; the gate does NOT inject the switch verdict (docs/04 #1), it feeds a health
// result and reads back which slot serves. Both halves are gated (docs/03 §4): a healthy update MUST
// promote, and an unhealthy one MUST NOT — the first only means something because the second holds.
//
// The LIVE half — the real atomic filesystem switch on the target machine, a real failing binary /
// injected fault (docs/01 §4.1: "kill a real process"), quarantine/App-Translocation behaviour, and
// the checksummed model store re-copying from pristine cache on real corruption — is deferred to the
// appliance real-fault pass, recorded in ../CONTRACT.md. This gate is the deterministic decision only.
package l05

import (
	"testing"

	updater "superconductor/core/updater"
)

// live is a health check that passes; dead is one that fails. Caller-supplied so the gate drives the
// decision deterministically — in production these probe the freshly-staged INACTIVE slot's binary.
func live() bool { return true }
func dead() bool { return false }

// G-L05a — A HEALTHY UPDATE IS PROMOTED. A manager serving SlotA deploys an update (staged in the
// inactive slot, SlotB) whose health check passes; the atomic switch MUST happen, so the serving
// slot becomes SlotB — the OTHER slot (blue-green: you switch to the slot you just validated, never
// onto the one that was already live). A Deploy that never switches leaves the appliance frozen on
// the old version; updates never take. This is the first half (docs/03 §4).
//
// Mutant at acceptance: make Deploy never switch (Active stays put regardless of health). This reddens.
func TestGL05a_HealthyUpdatePromoted(t *testing.T) {
	m := updater.NewSlotManager(updater.SlotA)
	if err := m.Deploy(live); err != nil {
		t.Fatalf("G-L05a FAILED: a healthy update returned error %v; a passing health check must promote, "+
			"not reject (docs/01 §5.7).", err)
	}
	if got := m.Active(); got != updater.SlotB {
		t.Fatalf("G-L05a FAILED: after a HEALTHY deploy from SlotA the serving slot is %q, want SlotB. "+
			"A health check that passes must gate the atomic switch to the validated slot (docs/01 §5.7); "+
			"a manager that never switches leaves the appliance stuck on the old version.", got)
	}
}

// G-L05b — A FAILED UPDATE AUTO-REVERTS. A manager serving SlotA deploys an update whose health
// check FAILS; the switch MUST NOT happen — the candidate never serves and the manager stays on the
// known-good SlotA. This is the whole point of blue-green: a broken update cannot take down the
// appliance. The assertion is the EFFECT (SlotA still serves), not merely that Deploy returned an
// error — a "refusal" that returns an error but STILL switched is a silent-effect lie (docs/04 #14).
//
// Mutant at acceptance: make Deploy switch regardless of the health result (commit the broken slot).
// This reddens — the deadliest defect this unit exists to catch.
func TestGL05b_FailedUpdateAutoReverts(t *testing.T) {
	m := updater.NewSlotManager(updater.SlotA)
	err := m.Deploy(dead)
	if got := m.Active(); got != updater.SlotA {
		t.Fatalf("G-L05b FAILED: a FAILING health check left the serving slot at %q, want SlotA. The update "+
			"was promoted anyway — a broken slot is now live with no auto-revert (docs/01 §5.7). This is the "+
			"defect the unit exists to prevent; the effect (not the error) is what proves the revert.", got)
	}
	if err == nil {
		t.Fatalf("G-L05b FAILED: a failed deploy returned nil error. The caller must learn the update was "+
			"rejected so the failure is legible, not silently swallowed (docs/00 §6, docs/01 §5.7).")
	}
}

// G-L05c — REVERT PRESERVES THE CURRENT KNOWN-GOOD, NOT A HARDCODED SLOT. After a healthy deploy has
// moved serving from SlotA to SlotB, a subsequent FAILING deploy must keep serving on SlotB — the
// slot that is currently known-good — not snap back to SlotA. "Failure auto-reverts" means "keep the
// slot that is serving now" (docs/01 §5.7), not "reset to slot A". A revert hardcoded to a fixed
// slot silently downgrades a healthy appliance to a stale version the moment any later update fails.
//
// Mutant at acceptance: implement revert as "reset to SlotA" instead of "keep the active slot". This
// reddens here while a/b still pass — the failure mode a/b alone cannot see.
func TestGL05c_RevertKeepsCurrentActive(t *testing.T) {
	m := updater.NewSlotManager(updater.SlotA)
	if err := m.Deploy(live); err != nil || m.Active() != updater.SlotB {
		t.Fatalf("G-L05c precondition FAILED: healthy deploy from SlotA did not reach SlotB (err=%v, active=%q).",
			err, m.Active())
	}
	_ = m.Deploy(dead)
	if got := m.Active(); got != updater.SlotB {
		t.Fatalf("G-L05c FAILED: after promoting to SlotB, a later FAILING deploy left the serving slot at %q, "+
			"want SlotB. Auto-revert must keep the CURRENT known-good slot, not reset to a hardcoded SlotA — "+
			"else a healthy appliance is downgraded to a stale version on any later failed update (docs/01 §5.7).", got)
	}
}

// G-L05d — THE SERVING SLOT IS NOT SWITCHED UNTIL HEALTH PASSES. The health check GATES the switch
// (docs/01 §5.7): the update is validated in the INACTIVE slot before promotion, so at the moment
// the check runs the serving slot must still be the old known-good (SlotA). An implementation that
// switches first and only then health-checks-and-maybe-reverts momentarily serves an unvalidated
// slot — an appliance briefly running a broken update — and passes a/b/c because its end state is
// correct. The gate samples Active() from inside the health closure to observe that transient.
//
// Mutant at acceptance: switch BEFORE running the health check (serve-then-validate). This reddens
// here while a/b/c still pass.
func TestGL05d_NoSwitchBeforeValidation(t *testing.T) {
	m := updater.NewSlotManager(updater.SlotA)
	var servingDuringCheck updater.SlotID
	seen := false
	err := m.Deploy(func() bool {
		servingDuringCheck = m.Active()
		seen = true
		return true
	})
	if err != nil {
		t.Fatalf("G-L05d FAILED: healthy deploy returned error %v.", err)
	}
	if !seen {
		t.Fatalf("G-L05d FAILED: the health check was never invoked; the switch cannot be gated on a check "+
			"that does not run (docs/01 §5.7).")
	}
	if servingDuringCheck != updater.SlotA {
		t.Fatalf("G-L05d FAILED: while the health check ran, the serving slot was already %q, want SlotA. "+
			"The switch was committed BEFORE validation — the appliance served an unvalidated slot. The health "+
			"check must GATE the switch, not follow it (docs/01 §5.7).", servingDuringCheck)
	}
	if got := m.Active(); got != updater.SlotB {
		t.Fatalf("G-L05d FAILED: after a healthy deploy the serving slot is %q, want SlotB (the switch must "+
			"still happen once validation passes).", got)
	}
}
