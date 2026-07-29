//go:build gate

// G-SHRED-a … G-SHRED-g — OPEN-FINDINGS 24ZERO-P2: THE ONE IRREVERSIBLE ACT MAY NOT REPORT SUCCESS IT DID
// NOT OBSERVE.
//
// REVIEWER-AUTHORED FIRST. `core/cryptoshred` does not exist when this file is written, so these gates do
// not compile — that is correct and it is the point. The frozen signatures, the full table and the caller
// obligations are gates/zeroize-shred/CONTRACT.md.
//
// THE DEFECT, MEASURED (prover pass 34). `cmd/scd/provision.go:149-153` is a three-statement closure with
// no error variable in scope: the SE-key delete's error was already discarded at `:58`, `os.Remove`'s is
// discarded inline, and it `return nil`s. `/v1/operator/zeroize` answers `200 {"zeroized":true}` on the
// strength of that. Both halves fail independently and both were measured on this box —
// `LoadOrCreatePersistentKey` → OSStatus -25308, the status a LOCKED data-protection keychain returns,
// which is exactly the state a captured box is in when the operator fires zeroize; `os.Remove` → EACCES
// with `blob still present: True 7`. On either, the SE key survives, the mission stays fully recoverable,
// `sealed.Zeroize()` scrubs the plaintext so the box LOOKS shredded, and the operator is told at the
// confirm boundary that it is destroyed. docs/00 §3: "destroying the key destroys the data —
// mathematically, not physically."
//
// WHY NOTHING SAW IT, AND WHAT THAT DICTATES ABOUT THIS FILE'S SHAPE. A planted `panic()` as the first
// statement of that closure left the whole suite's verdict set BYTE-IDENTICAL across 38 gate dirs: no gate
// executes it. The one gate that claims to (`gates/operator-runtime`, "the runtime zeroize trigger fires
// the crypto-shred") boots scd WITHOUT `-se-custody`, where the closure is nil, and it passed green with
// the panic still in place. And A04 — this project's own fake-control detector, whose docstring cites a
// thermal actuator that swallowed every error — scans only the justfile, the pre-commit config and
// scripts/ for `|| true`, so the identical antipattern written in Go is outside its scan domain entirely.
// Three mechanisms, none of which could see a `return nil`. Hence: the property is gated where a gate can
// DRIVE it, with the failing sub-operation supplied as an argument rather than waited for.
//
// THE ORACLE IS ALWAYS THE OBSERVATION, NEVER THE ATTEMPT. Every assertion below turns on what `Gone`
// reported, not on what `Destroy` returned — because "Destroy returned nil" is the exact evidence
// 24ZERO-P2 is about accepting.
//
// THE ANTI-VACUITY HALF IS G-SHRED-c, AND WITHOUT IT THE REST IS THEATRE. Six of these seven gates assert
// a REFUSAL, and an implementation that refuses every shred satisfies all six. It would also be a serious
// failure in its own right — an operator who cannot zeroize a box they are about to lose has the worst
// possible version of this defect — so the control is not a formality here, it is the other half of the
// same requirement.

package zeroizeshred

import (
	"errors"
	"strings"
	"testing"

	"superconductor/core/cryptoshred"
)

// half builds a Half whose Destroy returns destroyErr and whose Gone reports (gone, goneErr), recording
// in *ran that Destroy was called. Nothing here shares state between Destroy and Gone: the whole point is
// that the observation is INDEPENDENT of the attempt, so the fixture keeps them independent too.
func half(name string, destroyErr error, gone bool, goneErr error) (cryptoshred.Half, *bool) {
	var ran bool
	return cryptoshred.Half{
		Name:    name,
		Destroy: func() error { ran = true; return destroyErr },
		Gone:    func() (bool, error) { return gone, goneErr },
	}, &ran
}

// G-SHRED-a — THE FINDING. Destroy succeeds, the thing is still there, and Shred must refuse.
//
// This is `keyShred` exactly: `DeletePersistentKey` is issued, its result is not evidence, and the key is
// still in the keychain. A `Shred` that answers nil here is the shipping defect with a package around it.
func TestGShredA_DestroyedButStillPresentIsNotAShred(t *testing.T) {
	h, ran := half("Secure-Enclave wrapping key", nil, false, nil)

	err := cryptoshred.Shred(h)
	if !*ran {
		t.Fatal("G-SHRED-a SETUP: Destroy was never called, so this gate is not observing what it thinks.")
	}
	if err == nil {
		t.Fatal("G-SHRED-a FAILED (24ZERO-P2): Shred reported SUCCESS for a half whose Destroy returned nil " +
			"and which was STILL THERE afterwards.\n\n" +
			"That is the defect verbatim: an issued command accepted as an observed absence. On the box it " +
			"is DeletePersistentKey returning -25308 from a locked keychain — the state a CAPTURED box is " +
			"in when the operator fires zeroize — after which /v1/operator/zeroize answers 200 " +
			"{\"zeroized\":true}, sealed.Zeroize() scrubs the plaintext so the box looks shredded, and the " +
			"mission stays fully recoverable under a key that never died. docs/00 §3: destroying the key " +
			"destroys the data, mathematically. An operator at the confirm boundary is entitled to an " +
			"OBSERVED ABSENCE, not an issued command.")
	}
	if got := cryptoshred.Survived(err); len(got) != 1 || got[0] != "Secure-Enclave wrapping key" {
		t.Fatalf("G-SHRED-a FAILED: Shred refused (%v) but Survived() returned %q, want exactly [\"Secure-"+
			"Enclave wrapping key\"]. A partial shred that cannot say WHICH half survived leaves the "+
			"operator to guess whether the mission is recoverable (fix property 3).", err, got)
	}
	if !strings.Contains(err.Error(), "Secure-Enclave wrapping key") {
		t.Fatalf("G-SHRED-a FAILED: the surviving half is not named in the error an operator reads: %q", err.Error())
	}
}

// G-SHRED-b — Destroy itself fails. The blob half's measured failure (EACCES) and the key half's
// (-34018) are both this shape, and the discarded `_ =` is what made them invisible.
func TestGShredB_DestroyErrorIsNeverDiscarded(t *testing.T) {
	boom := errors.New("OSStatus -34018 (errSecMissingEntitlement)")
	h, _ := half("Secure-Enclave wrapping key", boom, false, nil)

	err := cryptoshred.Shred(h)
	if err == nil {
		t.Fatal("G-SHRED-b FAILED (24ZERO-P2): Destroy returned an error and Shred reported SUCCESS. This is " +
			"`_ = seal.DeletePersistentKey(...)` (provision.go:58) and `_ = os.Remove(wrappedPath)` " +
			"(provision.go:151) — the swallow idiom on the one path in this product where nothing can be " +
			"undone afterwards. A04 cannot see it: it scans the justfile, the pre-commit config and " +
			"scripts/ for `|| true`, and this one is written in Go.")
	}
	if !strings.Contains(err.Error(), "-34018") {
		t.Fatalf("G-SHRED-b FAILED: the CAUSE is not in the message an operator reads (%q). \"The shred "+
			"failed\" without the OSStatus sends someone to the wrong diagnosis at the worst moment: -25308 "+
			"is a locked keychain (unlock and retry), -34018 is a missing entitlement (this binary can "+
			"never shred).", err.Error())
	}
	if got := cryptoshred.Survived(err); len(got) != 1 {
		t.Fatalf("G-SHRED-b FAILED: Survived() = %q, want the one half that failed.", got)
	}
}

// G-SHRED-c — THE CONTROL. Without it, every refusal above is satisfied by a Shred that always fails, and
// an appliance that cannot zeroize is the worst version of this defect rather than a safe one.
func TestGShredC_AnObservedShredSucceeds(t *testing.T) {
	key, keyRan := half("Secure-Enclave wrapping key", nil, true, nil)
	blob, blobRan := half("wrapped-DEK blob", nil, true, nil)

	if err := cryptoshred.Shred(key, blob); err != nil {
		t.Fatalf("G-SHRED-c FAILED (anti-vacuity): both halves were destroyed and observed GONE, and Shred "+
			"refused: %v.\n\nAn operator who cannot destroy a box they are about to lose has the worst "+
			"version of 24ZERO-P2, not a safe one. Every other gate in this file is satisfied by a Shred "+
			"that always fails; this is the one that is not.", err)
	}
	if !*keyRan || !*blobRan {
		t.Fatalf("G-SHRED-c FAILED: Shred reported success without calling every Destroy (key=%v, blob=%v). "+
			"Reporting a shred it did not perform is the same lie from the other end.", *keyRan, *blobRan)
	}
	if got := cryptoshred.Survived(nil); got != nil {
		t.Fatalf("G-SHRED-c FAILED: Survived(nil) = %q, want nil — a successful shred left nothing behind.", got)
	}
}

// G-SHRED-d — PARTIAL LEGIBILITY (fix property 3). One half dies, one survives, and the error must name
// the survivor and ONLY the survivor. "Zeroize failed" is not enough: the two halves have opposite
// consequences — a destroyed key with a surviving blob is a shredded mission with litter, a surviving key
// with a destroyed blob is a mission that is still there.
func TestGShredD_APartialShredNamesTheSurvivorAndOnlyIt(t *testing.T) {
	key, _ := half("Secure-Enclave wrapping key", nil, true, nil) // destroyed, observed gone
	blob, _ := half("wrapped-DEK blob", nil, false, nil)          // still there

	err := cryptoshred.Shred(key, blob)
	if err == nil {
		t.Fatal("G-SHRED-d FAILED (24ZERO-P2): one half survived and Shred reported SUCCESS.")
	}
	got := cryptoshred.Survived(err)
	if len(got) != 1 || got[0] != "wrapped-DEK blob" {
		t.Fatalf("G-SHRED-d FAILED: Survived() = %q, want exactly [\"wrapped-DEK blob\"]. Naming both halves "+
			"is as useless to the operator as naming neither — the destroyed one is destroyed, and telling "+
			"them otherwise sends them looking for a key that is genuinely gone.", got)
	}
	if strings.Contains(err.Error(), "Secure-Enclave wrapping key") {
		t.Fatalf("G-SHRED-d FAILED: the error names the half that WAS successfully destroyed: %q", err.Error())
	}
}

// G-SHRED-e — an unobservable half. "I cannot tell whether it is gone" is never "it is gone" — the same
// rule as gates/provision-dek's row 7, and for the same reason: only positive evidence counts, and this is
// the direction where being wrong is unrecoverable.
//
// AMENDED AT ACCEPTANCE, 2026-07-29, and the amendment is the reviewer's error rather than the builder's.
// The first draft built its half as (gone=false, goneErr=EACCES) — the error alongside a bool that ALREADY
// said "still there". So the survivor was recorded by the `!gone` arm, the `gerr` arm was never needed, and
// the builder measured that deleting `gerr` outright (`gerr = nil` immediately after h.Gone()) left this
// gate and all six others GREEN, 7/7. The gate named for the unobservable half did not observe it.
//
// The shape it was missing is (gone=TRUE, goneErr != nil), and that is not a hypothetical arrangement of a
// fixture — it is what this round's own wiring produces if written the obvious way:
//
//	present, err := seal.PersistentKeyPresent(keyID, keyGroup)
//	return !present, err   // PersistentKeyPresent answers (false, err) when it CANNOT TELL
//	                       //   => (true, err): "I could not look" arrives as "it is gone"
//
// which is 24ZERO-P2 verbatim, one level in, in the half whose observation is a keychain query that fails
// on a locked box. A gate that only ever sees the error when the bool already refuses cannot catch it.
// Both shapes are asserted now, and the second one is the load-bearing half.
func TestGShredE_AnUnobservableHalfIsNotAShreddedOne(t *testing.T) {
	// (a) cannot tell, and the bool says still-there. The blob half's measured failure.
	h, ran := half("wrapped-DEK blob", nil, false, errors.New("EACCES: cannot stat the blob's directory"))

	err := cryptoshred.Shred(h)
	if !*ran {
		t.Fatal("G-SHRED-e SETUP: Destroy was never called.")
	}
	if err == nil {
		t.Fatal("G-SHRED-e FAILED: the half's own observation could not be made, and Shred reported SUCCESS. " +
			"Measured on this box: os.Remove on a non-unlinkable directory gives EACCES and the blob is " +
			"still there. A confirm boundary that answers `{\"zeroized\":true}` because it could not look " +
			"is worse than one that answers nothing.")
	}
	if got := cryptoshred.Survived(err); len(got) != 1 || got[0] != "wrapped-DEK blob" {
		t.Fatalf("G-SHRED-e FAILED: Survived() = %q, want the half that could not be observed — it belongs "+
			"with the survivors, because the operator's decision is the same for both.", got)
	}

	// (b) cannot tell, and the bool says GONE. The error must win. Without this assertion the whole of
	// `gerr` can be deleted with every gate in this file still green — MEASURED, REPORT-24ZERO-P2 §4.2.
	blind, blindRan := half("Secure-Enclave wrapping key", nil, true,
		errors.New("OSStatus -25308 (errSecInteractionNotAllowed): the keychain is locked, so the query could not run"))

	err = cryptoshred.Shred(blind)
	if !*blindRan {
		t.Fatal("G-SHRED-e SETUP: Destroy was never called for the (true, err) half.")
	}
	if err == nil {
		t.Fatal("G-SHRED-e FAILED (24ZERO-P2, one level in): the half's observation reported GONE and " +
			"reported that it could not be made. Shred believed the bool and answered SUCCESS.\n\n" +
			"That is the exact defect this package exists for, relocated into the observation: the box's " +
			"keychain query is `present, err := seal.PersistentKeyPresent(...)` and the obvious wiring is " +
			"`return !present, err`, which turns `(false, err)` — I COULD NOT LOOK — into `(true, err)` — " +
			"IT IS GONE. On a locked data-protection keychain (-25308, the state a captured box is in when " +
			"the operator fires zeroize) that is every zeroize on the shipping default. A `Gone` that " +
			"returns an error has not observed anything, whatever else it returns alongside it.")
	}
	if got := cryptoshred.Survived(err); len(got) != 1 || got[0] != "Secure-Enclave wrapping key" {
		t.Fatalf("G-SHRED-e FAILED: Survived() = %q, want the half whose observation errored while claiming "+
			"absence.", got)
	}
	if !strings.Contains(err.Error(), "-25308") {
		t.Fatalf("G-SHRED-e FAILED: the observation's cause is not in the message an operator reads (%q). "+
			"-25308 is a locked keychain — unlock and re-run — and an operator who is not told that has no "+
			"way to know the mission is still recoverable for a fixable reason.", err.Error())
	}
}

// G-SHRED-h — `Gone` is asked AFTER `Destroy` has run. ADDED AT ACCEPTANCE, 2026-07-29 (REPORT-24ZERO-P2
// §4.3, the builder's): the contract's word is "AFTER", it is load-bearing, and nothing held it. The
// builder measured that swapping the two calls left all seven gates `ok`, because `half()` deliberately
// shares no state between them — which is the right choice for the other gates and is exactly why it
// cannot observe this one. So the property gets its own fixture rather than a change to theirs.
//
// The defect is a real one and it is an OPTIMISATION, which is how it would arrive: ask first, skip the
// destroy for anything already gone. What it produces is the anti-vacuity failure — every half reads
// "still there" because it is observed before it is destroyed, every clean shred is reported as a partial
// one, and an operator about to lose the box is told their mission is still recoverable when it is not.
// G-SHRED-c cannot see it: its fixture answers `true` whenever it is asked.
func TestGShredH_GoneIsObservedAfterDestroyRan(t *testing.T) {
	// A stateful half: the thing exists until Destroy removes it, and Gone reports on the thing rather
	// than on a constant. This is what the real halves are — an os.Lstat and a keychain query.
	stateful := func(name string) cryptoshred.Half {
		destroyed := false
		return cryptoshred.Half{
			Name:    name,
			Destroy: func() error { destroyed = true; return nil },
			Gone:    func() (bool, error) { return destroyed, nil },
		}
	}

	err := cryptoshred.Shred(stateful("Secure-Enclave wrapping key"), stateful("wrapped-DEK blob"))
	if err != nil {
		t.Fatalf("G-SHRED-h FAILED: both halves were destroyed and each one's own observation reported it "+
			"gone, and Shred refused: %v.\n\nThe only way to get this answer is to have asked Gone BEFORE "+
			"Destroy ran — the contract says Gone observes AFTER Destroy, and it is load-bearing rather "+
			"than descriptive. Observing first is the cheap optimisation (skip the destroy for anything "+
			"already absent) and what it yields is every successful shred reported as a partial one: the "+
			"operator at the confirm boundary is told the mission is still recoverable when it is not, "+
			"which is the anti-vacuity failure G-SHRED-c exists for, arriving through the door G-SHRED-c "+
			"cannot watch (its fixture answers `true` whenever it is asked, so the order is invisible to "+
			"it). Survived() = %q.", err, cryptoshred.Survived(err))
	}
}

// G-SHRED-f — a failure may not short-circuit the rest. Two independent destructions: doing fewer of them
// leaves more of the mission recoverable, and the report cannot name every survivor unless every half was
// attempted. `for _, h := range halves { if err := h.Destroy(); err != nil { return err } }` is the
// idiomatic Go loop, it is what someone writes without thinking, and it is wrong HERE.
func TestGShredF_AFailingHalfDoesNotSkipTheRest(t *testing.T) {
	first, firstRan := half("Secure-Enclave wrapping key", errors.New("OSStatus -25308"), false, nil)
	second, secondRan := half("wrapped-DEK blob", nil, true, nil)

	err := cryptoshred.Shred(first, second)
	if !*firstRan {
		t.Fatal("G-SHRED-f SETUP: the first half's Destroy never ran.")
	}
	if !*secondRan {
		t.Fatal("G-SHRED-f FAILED (24ZERO-P2): the first half failed and the second half's Destroy was NEVER " +
			"CALLED. The operator asked for the mission to be destroyed; a locked keychain is not a reason " +
			"to also leave the wrapped blob sitting on disk. Every half is attempted, and then the report " +
			"says what survived.")
	}
	if err == nil {
		t.Fatal("G-SHRED-f FAILED: the first half failed and Shred reported SUCCESS.")
	}
	if got := cryptoshred.Survived(err); len(got) != 1 || got[0] != "Secure-Enclave wrapping key" {
		t.Fatalf("G-SHRED-f FAILED: Survived() = %q — the second half WAS destroyed and observed gone, so it "+
			"is not a survivor.", got)
	}
}

// G-SHRED-g — nothing is silently skipped. A composition that destroys nothing may never report success:
// zero halves is the shape a mis-wired caller produces (the cold-box branch passing an empty set, a
// refactor that drops an argument), and a nil Destroy or Gone is the shape a half-built one produces.
// Every one of them must be an error, because each returns `nil` — indistinguishable, at the handler, from
// a shred that worked.
func TestGShredG_NothingIsSilentlySkipped(t *testing.T) {
	if err := cryptoshred.Shred(); err == nil {
		t.Fatal("G-SHRED-g FAILED: Shred() with NO halves reported SUCCESS. The endpoint answers " +
			"{\"zeroized\":true} for a composition that destroyed nothing at all — the same answer it gives " +
			"for a real shred, from a caller that was mis-wired rather than one that was refused. " +
			"operator.ErrNothingToShred is the honest shape for a cold box and it lives one layer up.")
	}
	if err := cryptoshred.Shred(cryptoshred.Half{Name: "wrapped-DEK blob", Gone: func() (bool, error) { return true, nil }}); err == nil {
		t.Fatal("G-SHRED-g FAILED: a Half with a NIL Destroy reported SUCCESS. Nothing was destroyed; the " +
			"observation reported absence because nothing was ever there to begin with, which is exactly " +
			"the shape of a half wired to the wrong path.")
	}
	if err := cryptoshred.Shred(cryptoshred.Half{Name: "wrapped-DEK blob", Destroy: func() error { return nil }}); err == nil {
		t.Fatal("G-SHRED-g FAILED: a Half with a NIL Gone reported SUCCESS — that is the whole defect with " +
			"the observation removed rather than ignored.")
	}
}
