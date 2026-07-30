//go:build gate

// G-SHRED-i — A HALF THAT DIES DOES NOT TAKE THE REPORT WITH IT. Reviewer-authored 2026-07-30 against
// OPEN-FINDINGS 24STAGE-P5 (HIGH, prover pass 40), BEFORE any fix exists. See CONTRACT.md §5; this file does
// not restate it.
//
// THE FINDING is a defect in a DIFFERENT unit — `shredFile`'s `make([]byte, fi.Size())`, gates/zeroize-plaintext
// — and this gate is not about buffer sizing at all. It is about what the COMPOSITION does when a half stops
// mid-destruction, and the row is explicit that this is the sub-property with the longest reach: *"no reachable
// half may prevent cryptoshred.Shred assembling a ShredError naming survivors"*, which currently holds for ZERO
// of the four halves.
//
// MEASURED (prover pass 40, RUN against the product's own cryptoshred.Shred behind an http.HandlerFunc): a
// staging artefact whose APPARENT size exceeds the allocator panics inside the fourth half's Destroy —
// `panic: runtime error: makeslice: len out of range` at seal_db.go:59 — and there is no `recover()` anywhere
// in the chain (`cmd/scd`, `services/knowledge`, `core/cryptoshred`). The staging half is LAST
// (cmd/scd/main.go:293-306), so the key halves have ALREADY RUN. What the operator receives is:
//
//	the key canary            exists=false   (destroyed — irreversibly, moments ago)
//	the staging corpus        exists=true    (mission plaintext, still readable)
//	the HTTP response         EOF            no status, no body, no survivor list
//	ShredError / Survived     never assembled at all
//
// A THIRD OUTCOME THE COMPOSITION HAS NO VOCABULARY FOR: not destroyed, not survived-and-named, but *the
// destroyer died holding the pen*. `net/http` recovers per connection, so the process lives and the operator
// is told nothing; at the BOOT call site there is no recover at all and scd dies at main.go:120 before it
// binds — a permanent KeepAlive crash loop with the plaintext untouched.
//
// WHY G-SHRED-a … G-SHRED-h CANNOT SEE IT, and it is the reviewer's blind spot, not an oversight in them:
// every fixture half in this package RETURNS. `half()` builds Destroy and Gone out of `destroyErr`/`goneErr`
// values, so the whole gated space is "which error did it return" — and §1's rule that the ORACLE IS THE
// OBSERVATION assumes there is a moment at which an observation is made. A half that never returns has no
// error to discard and no observation to disagree with, which is the same shape as 24ZERO-P3 one layer up
// (a function returning `void` cannot be caught by a rule about discarded errors).
//
// WHAT THIS GATE REQUIRES, AND THE ALTERNATIVE IT FORECLOSES. `Shred` must survive a half that panics, report
// it as a survivor with the panic as its cause, and RUN THE HALVES AFTER IT. The alternative — every half
// individually made panic-proof — is refused for the reason CONTRACT.md §2 already gives about the error
// variable in `provision.go`'s closure: it is correct, unobservable, and per-half, so it is one new half away
// from being false again, and the halves live in three packages that no single gate can drive. The composition
// is the one place the property can be stated once and observed. It is fix-agnostic about HOW (a deferred
// recover per half, a wrapper around Destroy/Gone — the gate observes the effect).
//
// A panic is not a hypothetical here and the fixture does not pretend it is exotic: the measured one is
// `make([]byte, n)` on a size read off a file, and the halves reach the filesystem, the keychain and cgo.

package zeroizeshred

import (
	"errors"
	"strings"
	"testing"

	"superconductor/core/cryptoshred"
)

const (
	shredIPanicText = "SHRED-I-PANIC-makeslice-len-out-of-range-4f2a"
	shredIGoneText  = "SHRED-I-PANIC-in-the-observation-9c17"
)

// shredCatching calls Shred and reports whether a panic ESCAPED it. The recover is in the FIXTURE, not in the
// product, and it is here for one reason only: an escaping panic kills the test binary, which would take the
// verdicts of every other gate in this package with it and print a stack trace instead of a finding. What it
// must never do is hide the failure — `escaped` is asserted on, and it is the first thing every subtest checks.
//
// At the real call sites there is no recover: cmd/scd/main.go:120 (boot) has none, so scd dies before it binds;
// net/http has one per connection, so the operator gets a bare EOF. Neither is a report.
func shredCatching(t *testing.T, halves ...cryptoshred.Half) (err error, escaped any) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			escaped = r
		}
	}()
	err = cryptoshred.Shred(halves...)
	return err, nil
}

func TestGShredI_AHalfThatDiesDoesNotTakeTheReportWithIt(t *testing.T) {
	// THE FINDING, in the order the product composes it: a half that succeeded (the key — irreversible and
	// already gone), then a half that DIES, then a half that survives and must still be named.
	t.Run("a_destroy_that_panics_is_a_survivor_and_the_halves_after_it_still_run", func(t *testing.T) {
		destroyedKey, keyRan := half("Secure-Enclave wrapping key", nil, true, nil)
		lastHalf, lastRan := half("provisioned staging corpus", nil, false, nil)

		dying := cryptoshred.Half{
			Name:    "the mission's working plaintext",
			Destroy: func() error { panic(shredIPanicText) },
			Gone:    func() (bool, error) { return false, nil },
		}

		err, escaped := shredCatching(t, destroyedKey, dying, lastHalf)

		if escaped != nil {
			t.Fatalf("G-SHRED-i FAILED (24STAGE-P5): the panic ESCAPED cryptoshred.Shred (%v).\n\n"+
				"The half before it had ALREADY DESTROYED the key, so the mission is now unrecoverable in "+
				"exactly one direction: the key is gone and the plaintext is not. What the operator gets is "+
				"nothing — measured verbatim on this product: `EOF` at /v1/operator/zeroize, no status, no "+
				"body, no survivor list, and at the BOOT call site (cmd/scd/main.go:120) no recover at all, so "+
				"scd dies before it binds and launchd KeepAlive restarts it into the same artefact forever.\n\n"+
				"ShredError, survivors and Unwrap — the whole reason this package exists — are never "+
				"ASSEMBLED. That is a third outcome the composition has no vocabulary for: not destroyed, not "+
				"survived-and-named, but the destroyer died holding the pen. A half that cannot be completed "+
				"is a SURVIVOR, and this package's own rule is that every half is attempted and only then is "+
				"the report assembled.", escaped)
		}
		if err == nil {
			t.Fatalf("G-SHRED-i FAILED: a half whose Destroy panicked and whose Gone reports it STILL THERE "+
				"produced `nil` — /v1/operator/zeroize answers 200 {\"zeroized\":true} over a mission whose "+
				"plaintext is readable. (halves ran: key=%v last=%v)", *keyRan, *lastRan)
		}

		// The panicking half is NAMED, and named as itself. An operator's remedy depends entirely on WHICH
		// copy of their mission is still on the box (CONTRACT.md §3: "provisioned staging corpus" and
		// "working plaintext" have different remedies).
		names := cryptoshred.Survived(err)
		if !containsName(names, "the mission's working plaintext") {
			t.Errorf("G-SHRED-i FAILED: the half that died is not in Survived(err) = %v. A half that could not "+
				"be completed is not a skip — a report that omits it tells the operator the opposite of what "+
				"happened. Error was: %v", names, err)
		}
		// ...and the panic's own text reaches the operator. "Something went wrong in one half" is not a
		// remedy; `makeslice: len out of range` over a named artefact is one.
		if !strings.Contains(err.Error(), shredIPanicText) {
			t.Errorf("G-SHRED-i FAILED: the refusal does not carry what killed the half (%q is absent from %v). "+
				"The cause is the operator's only instruction, and gates/zeroize-shred/CONTRACT.md Forbidden #4 "+
				"is that a refusal they cannot act on is a 500 with nothing in it.", shredIPanicText, err)
		}

		// EVERY HALF IS ATTEMPTED — the rule this package already applies to a half that ERRORS, asserted for
		// a half that DIES. This is what makes the difference between "the shred was interrupted" and "the
		// shred completed and reported": the halves after the dying one are the ones still holding plaintext.
		if !*lastRan {
			t.Errorf("G-SHRED-i FAILED: the half AFTER the one that died never ran. A locked keychain is not a "+
				"reason to leave the wrapped blob on disk (CONTRACT.md §3) and neither is a panic — and the "+
				"report cannot name every survivor unless every half was tried. On the real box the half after "+
				"the plaintext IS the staging corpus (cmd/scd/main.go:293-306), which is where the measured "+
				"survivor was.")
		}
		if !containsName(names, "provisioned staging corpus") {
			t.Errorf("G-SHRED-i FAILED: the surviving half after the dying one is not named in Survived(err) = "+
				"%v (error: %v).", names, err)
		}
		// The half that genuinely WAS destroyed must not be dragged in. A refusal that names everything is a
		// refusal that names nothing (G-SHRED-d's property, asserted here because a blanket "the shred failed"
		// is the cheapest way to satisfy everything above).
		if containsName(names, "Secure-Enclave wrapping key") {
			t.Errorf("G-SHRED-i FAILED: the half that was destroyed and observed GONE is reported as a "+
				"survivor (%v). An operator cannot act on a report that names the whole composition; the key "+
				"half is the one they must NOT retry, because it is the one that already worked.", names)
		}
	})

	// The observation is the other half of every Half, and it reaches the same code: `Gone` for the plaintext
	// and staging halves re-walks the filesystem and stats every entry. "I could not tell" is never "it is
	// gone" — and a Gone that DIED did not tell anyone anything.
	t.Run("an_observation_that_panics_is_never_an_absence", func(t *testing.T) {
		dying := cryptoshred.Half{
			Name:    "provisioned staging corpus",
			Destroy: func() error { return nil },
			Gone:    func() (bool, error) { panic(shredIGoneText) },
		}

		err, escaped := shredCatching(t, dying)
		if escaped != nil {
			t.Fatalf("G-SHRED-i FAILED (24STAGE-P5): a panic in a half's OBSERVATION escaped "+
				"cryptoshred.Shred (%v). The destruction has already run at this point, so the box is in the "+
				"one state the confirm boundary exists to report on and the report never gets made.", escaped)
		}
		if err == nil {
			t.Fatalf("G-SHRED-i FAILED: a half whose Gone panicked was reported as a clean shred. This is "+
				"CONTRACT.md §3's rule verbatim — \"I cannot tell whether it is gone\" is never \"it is gone\" "+
				"— for the case where the observation did not merely fail but stopped.")
		}
		if !strings.Contains(err.Error(), shredIGoneText) {
			t.Errorf("G-SHRED-i FAILED: the refusal does not carry what killed the observation (%q absent "+
				"from %v).", shredIGoneText, err)
		}
	})

	// ANTI-VACUITY, and it is not a formality: "wrap every half and always report a survivor" satisfies both
	// subtests above and is an appliance that can never complete a zeroize — the worst version of this
	// finding rather than a cautious one (CONTRACT.md §3, and G-SHRED-c's whole reason for existing). A
	// composition of halves that all return normally must still be exactly as clean as it was.
	t.Run("a_composition_whose_halves_all_return_still_reports_nil", func(t *testing.T) {
		a, aRan := half("Secure-Enclave wrapping key", nil, true, nil)
		b, bRan := half("wrapped-DEK blob", nil, true, nil)
		c, cRan := half("provisioned staging corpus", nil, true, nil)

		err, escaped := shredCatching(t, a, b, c)
		if escaped != nil {
			t.Fatalf("G-SHRED-i FAILED (anti-vacuity): Shred panicked over three halves that all succeed: %v", escaped)
		}
		if err != nil {
			t.Fatalf("G-SHRED-i FAILED (anti-vacuity CONTROL): three halves destroyed and observed gone, and "+
				"the shred refused anyway: %v (Survived=%v). Whatever the product does about a half that "+
				"dies, a clean shred must still be reported clean — an operator who cannot destroy a box "+
				"they are about to lose has the worst version of 24ZERO-P2, not a safe one.",
				err, cryptoshred.Survived(err))
		}
		if !*aRan || !*bRan || !*cRan {
			t.Errorf("G-SHRED-i FAILED (anti-vacuity CONTROL): a half was skipped on the clean path "+
				"(key=%v blob=%v staging=%v).", *aRan, *bRan, *cRan)
		}
		// And the recovery may not swallow an ORDINARY error on the way past: the mechanism that catches a
		// panic sits on the same path as every existing verdict in this package.
		boom := errors.New("SHRED-I-ordinary-error-not-a-panic")
		d, _ := half("wrapped-DEK blob", boom, false, nil)
		err2, escaped2 := shredCatching(t, d)
		if escaped2 != nil || err2 == nil || !errors.Is(err2, boom) {
			t.Errorf("G-SHRED-i FAILED (anti-vacuity CONTROL): an ordinary failing half no longer reaches the "+
				"report through errors.Is (err=%v escaped=%v). Whatever wraps a half must not replace its "+
				"cause — gates/operator's G-OP-e asserts the cause survives the wrapping (CONTRACT.md §3, "+
				"Unwrap).", err2, escaped2)
		}
	})
}

// containsName is a substring-tolerant membership test: the contract freezes the half NAMES as operator-facing
// text and permits the report to decorate them, so an exact-equality check here would gate the formatting
// rather than the content.
func containsName(names []string, want string) bool {
	for _, n := range names {
		if strings.Contains(n, want) {
			return true
		}
	}
	return false
}
