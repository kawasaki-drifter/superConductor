//go:build gate

// Gate G0.4 — /v1/status is honest and durable.  docs/02-DELIVERABLES.md D0.4
//
// Why it exists: a previous build carried 96 KB of hand-maintained status ledger, 36 KB of
// open questions and 81 KB of architecture — a quarter-megabyte of prose describing a system
// that could not describe itself. IT DRIFTED ANYWAY: it declared the only tier permitted to
// interrupt the operator "built" when it was 1 of 4 (docs/04 #15).
package d0

import (
	"context"
	"errors"
	"testing"
)

func boom(_ context.Context, _ []byte) ([]byte, error) { return nil, errors.New("handler failed") }

// G0.4a — a registered capability that has never run reports never-fired.
func TestG04a_ColdStartIsNeverFired(t *testing.T) {
	r := newRegistry(t)
	mustRegister(t, r, "alpha", ok)

	if got := r.Status()["alpha"]; got != "never-fired" {
		t.Fatalf("G0.4a FAILED: a capability that has never run reports %q, want %q.\n"+
			"never-fired is the whole point: the runtime state that makes an unproven capability visible "+
			"IN THE PRODUCT rather than in a document somebody maintains by hand.", got, "never-fired")
	}
}

// G0.4b — a successful run flips it to exercised.
func TestG04b_SuccessMakesItExercised(t *testing.T) {
	r := newRegistry(t)
	mustRegister(t, r, "alpha", ok)

	if _, err := r.Invoke(context.Background(), "alpha", []byte("ping")); err != nil {
		t.Fatalf("setup: invoke failed: %v", err)
	}
	if got := r.Status()["alpha"]; got != "exercised" {
		t.Fatalf("G0.4b FAILED: after a successful run the capability reports %q, want %q", got, "exercised")
	}
}

// G0.4c — a FAILED run does NOT count.
//
// The subtlety an implementation is most likely to miss. A previous build's sink lost 50
// records against a 400, raised nothing, and printed that as a clean run: "it executed" is
// not "it worked" (docs/04 #14).
func TestG04c_FailureIsNotExercised(t *testing.T) {
	r := newRegistry(t)
	mustRegister(t, r, "bravo", boom)

	if _, err := r.Invoke(context.Background(), "bravo", []byte("ping")); err == nil {
		t.Fatal("setup: the failing handler was supposed to fail")
	}
	if got := r.Status()["bravo"]; got != "never-fired" {
		t.Fatalf("G0.4c FAILED: a capability whose only run ERRORED reports %q, want %q.\n"+
			"A handler that ran and failed has never been shown to work. Counting it as exercised is how "+
			"a broken capability certifies itself.", got, "never-fired")
	}
}

// G0.4d — exercised survives a restart.
//
// A durable fact about the BUILD, not the process. A status that resets on restart is a
// liveness probe, not a ledger.
func TestG04d_ExercisedSurvivesRestart(t *testing.T) {
	ledger := ledgerPath(t)

	r1 := newRegistryAt(t, ledger)
	mustRegister(t, r1, "alpha", ok)
	if _, err := r1.Invoke(context.Background(), "alpha", []byte("ping")); err != nil {
		t.Fatalf("setup: %v", err)
	}

	r2 := newRegistryAt(t, ledger) // restart: a new registry over the same ledger
	mustRegister(t, r2, "alpha", ok)

	if got := r2.Status()["alpha"]; got != "exercised" {
		t.Fatalf("G0.4d FAILED: after a restart the capability reports %q, want %q.", got, "exercised")
	}
}

// G0.4e — an unregistered capability does not appear at all.
func TestG04e_UnregisteredIsAbsent(t *testing.T) {
	r := newRegistry(t)
	mustRegister(t, r, "alpha", ok)

	if _, present := r.Status()["ghost"]; present {
		t.Fatal("G0.4e FAILED: a capability that was never registered appears in Status(). " +
			"Absence is the only honest representation of absence.")
	}
}

// G0.4f — a DIFFERENT BUILD does not inherit exercised.
//
// The ledger is keyed by (build identity, name). Keyed by name alone, a rebuilt handler under
// a reused name inherits a stale `exercised` — docs/04 #7, "bound to a name, not the
// artefact", REPRODUCED INSIDE THE MECHANISM BUILT TO PREVENT DRIFT. docs/01 §2.3's answer
// applies verbatim: hash the artefact.
//
// The gate cannot rebuild itself mid-test, so it observes the effect the other way round: a
// ledger written under a FOREIGN build identity must not be honoured by this one.
func TestG04f_ForeignBuildDoesNotInheritExercised(t *testing.T) {
	ledger := ledgerPath(t)

	// Prove the round-trip works for THIS build first, or the assertion below is vacuous —
	// a ledger nobody can read would "pass" for entirely the wrong reason.
	r1 := newRegistryAt(t, ledger)
	mustRegister(t, r1, "alpha", ok)
	if _, err := r1.Invoke(context.Background(), "alpha", []byte("ping")); err != nil {
		t.Fatalf("setup: %v", err)
	}
	if got := newRegistryAt(t, ledger).Status()["alpha"]; got != "exercised" {
		t.Fatalf("setup: same-build restart should be exercised, got %q (see G0.4d)", got)
	}

	forged := forgeLedgerForForeignBuild(t, ledger, "alpha")

	r2 := newRegistryAt(t, forged)
	mustRegister(t, r2, "alpha", ok)
	if got := r2.Status()["alpha"]; got != "never-fired" {
		t.Fatalf("G0.4f FAILED: a ledger entry written by a DIFFERENT build reports %q, want %q.\n"+
			"Then a rebuild that changes a handler inherits a stale 'exercised' — docs/04 #7, in the "+
			"mechanism that exists to stop exactly this.", got, "never-fired")
	}
}
