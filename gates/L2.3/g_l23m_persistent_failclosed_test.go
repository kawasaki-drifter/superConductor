//go:build gate && darwin && cgo

// G-L23m — OPEN-FINDINGS 24SEAL-P4 fix-properties (1) and (2), and 24SEAL-P3: THE SHIPPING SEAL FAMILY'S
// FAIL-CLOSED REFUSALS ARE OBSERVED BY EXECUTION, EVERY DETERMINISTIC ROUND.
//
// (The letter `l` is skipped between G-L23k and this gate: `l23l` is unreadable in a `-run` pattern.)
//
// THE DEFECT THIS EXISTS FOR. 24SEAL-P2 established that `cmd/scd` links the PERSISTENT seal family
// (LoadOrCreatePersistentKey, SealDEKPersistent, UnsealDEKPersistent, DeletePersistentKey) and that the
// linker prunes the EPHEMERAL twins tripwire #1 runs. Its remediation closed the finding by printing, in
// the tripwire recipe, unconditionally, every round, in the round's own voice and with the word *measured*
// attached:
//
//	"Wrap/unwrap fail-closed for this family needs the SIGNED BUNDLE and cannot be observed on any host
//	 in the loop"
//
// That sentence is FALSE, and the prover measured both halves of it false on an ordinary unbundled host in
// 0.01 s each: `SealDEKPersistent` given a non-SE-resident key returns ErrNotSEResident with zero bytes,
// and `UnsealDEKPersistent` given a blob it cannot unwrap returns ErrUnsealTamper with zero bytes. Neither
// refusal touches the keychain, the access group, the entitlement or the provisioning profile — the things
// that genuinely need the bundle. The declaration collapsed the POSITIVE path (which really is bundle-
// bound) together with the two SAFETY CONTROLS (which are not), and the collapse fell on the safety side.
// A hole that was merely undiscovered became a hole documented as impossible to close: a signpost pointing
// away from it.
//
// This gate is the correction. It executes the two refusals on the family the LINKER keeps, deterministically,
// on any darwin host, with no signing identity, no Secure Enclave, no keychain and no network.
//
// WHAT THE GATE DOES *NOT* OBSERVE, SAID OUT LOUD RATHER THAN IMPLIED BY SILENCE.
// The POSITIVE path — a DEK wrapped to a genuinely SE-resident PERSISTENT key and unwrapped back — is
// bundle-bound and stays bundle-bound (gates/L2.3/CONTRACT.md, 24SIGN-P1 / 24BUNDLE-P1). So is
// LoadOrCreatePersistentKey's post-create residency check, which sits behind OSStatus -25308 on any
// unbundled host. Those two, NARROWLY, are what remains genuinely unobservable — never the family
// wholesale (24SEAL-P4 fix-property 3). The consequence for THIS gate, stated because a limit an author
// does not name is a limit the next reader assumes away: a degrade-to-CLOSED mutation of
// UnsealDEKPersistent (return ErrUnsealTamper unconditionally) PASSES the tamper assertion below. Its
// counterpart, degrade-to-OPEN — return the blob instead of the error — is the dangerous direction and is
// caught, and is the mutant recorded for this gate. Refusing everything is a loud failure; accepting
// everything is a silent one.
//
// THE IN-GATE ANTI-VACUITY HALF IS DIFFERENTIAL, NOT A ROUND-TRIP. Without the positive path there is no
// "and it succeeds when it should" control, so the control here is that the two refusals must be
// DISTINGUISHABLE FROM EACH OTHER: the wrap path must fail with ErrNotSEResident and the unwrap path must
// fail with ErrUnsealTamper, on the SAME key, in the same run. Any mutation that flattens the family into
// one constant refusal — the cheapest way to make a fail-closed gate green without a working seal — reds
// one of the two assertions. `errors.Is` against the exact sentinel, not "an error occurred", is what makes
// that discriminating; "returns some error" would pass over a package that no longer works at all.
//
// AND EVERY REFUSAL MUST RETURN ZERO BYTES. Returning the plaintext DEK *and* an error is a real shipping
// defect, not a hypothetical: a caller that logs err and carries on then holds the key the refusal exists
// to withhold. docs/04 #7 — the control that reports it fired while the effect leaked past it.
//
// THE SEAM. gates/ cannot construct a *PersistentKey: its field is unexported and cgo is not permitted in
// _test.go files, so no test can name the C type. services/seal therefore owes a three-line borrow
// constructor, frozen in gates/L2.3/CONTRACT.md § "Persistent fail-closed — FROZEN test seam". It creates
// nothing, wraps nothing and bypasses nothing: every check inside SealDEKPersistent and
// UnsealDEKPersistent runs exactly as the product runs it. Its cost is one row on the standing A03
// exported-with-no-production-caller ledger (13 -> 14), the same trade MakeOrphanScratchForTest already
// carries, and it is the correct trade: the alternative is a §3 safety control observed by nobody.

package l23gate

import (
	"bytes"
	"crypto/rand"
	"errors"
	"testing"

	"superconductor/services/seal"
)

// The ECIES blob services/seal produces is 113 bytes (65-byte ephemeral P-256 public key + 16-byte tag +
// 32-byte wrapped DEK). The foreign blob is minted at that exact length so the refusal cannot be
// attributed to a length check somewhere short of the crypto.
const l23mBlobLen = 113

// l23mSoftwareBackedPersistentKey returns the SHIPPING *PersistentKey type carrying a software P-256 key —
// the v1 impostor, in the type the product actually uses. The ephemeral wrapper owns the underlying
// SecKeyRef and is the only thing released; the persistent value BORROWS it (CONTRACT.md), so Close() must
// not be called on it here or the ref is freed twice.
func l23mSoftwareBackedPersistentKey(t *testing.T) *seal.PersistentKey {
	t.Helper()
	e, err := seal.NewSoftwareKey()
	if err != nil {
		// Not a skip. A host that cannot mint a plain software P-256 key has a broken Security.framework,
		// and reporting that as "unobservable here" is the exact move this gate exists to undo.
		t.Fatalf("setup: NewSoftwareKey: %v", err)
	}
	t.Cleanup(e.Release)
	p := seal.PersistentKeyFromEphemeralForTest(e)
	if p == nil {
		t.Fatal("setup: PersistentKeyFromEphemeralForTest returned nil — the seam is not carrying the key, " +
			"so every assertion below would be about nothing (docs/04 #3).")
	}
	return p
}

// TestG_L23m_PersistentWrapRefusesNonSEKey — 24SEAL-P4 fix-property (1). docs/00 §3: "The store is sealed
// under a Secure-Enclave-held key. Destroying the key destroys the data." A software wrapping key is
// EXTRACTABLE, so DeletePersistentKey shreds nothing and that sentence is void while the store still
// reports itself sealed. This is the v1 defect (G-L23a) on the family the product ships.
func TestG_L23m_PersistentWrapRefusesNonSEKey(t *testing.T) {
	p := l23mSoftwareBackedPersistentKey(t)

	dek := make([]byte, 32)
	if _, err := rand.Read(dek); err != nil {
		t.Fatalf("setup: rand: %v", err)
	}

	out, err := seal.SealDEKPersistent(p, dek)
	if !errors.Is(err, seal.ErrNotSEResident) {
		t.Fatalf("G-L23m FAILED (24SEAL-P4 fix-property 1): SealDEKPersistent accepted a NON-SE-RESIDENT "+
			"wrapping key.\n  err  = %v (want %v)\n  out  = %d bytes\n\n"+
			"This is the SHIPPING wrap path — `go tool nm` on cmd/scd links SealDEKPersistent and prunes the "+
			"ephemeral SealDEK that tripwire #1 runs. A software P-256 key is extractable, so a DEK wrapped "+
			"under it can be recovered without the Enclave: DeletePersistentKey then shreds nothing and "+
			"docs/00 §3's crypto-shred promise is void while the store still calls itself sealed. That is the "+
			"v1 lie in its new clothes.", err, seal.ErrNotSEResident, len(out))
	}
	if len(out) != 0 {
		t.Fatalf("G-L23m FAILED: SealDEKPersistent REFUSED (%v) but returned %d bytes anyway (first 16: %x).\n"+
			"A refusal that also hands back output is a control that reports it fired while the effect leaks "+
			"past it (docs/04 #7): a caller that logs the error and carries on now holds wrapped material "+
			"produced under a key the refusal exists to reject.", err, len(out), out[:min(16, len(out))])
	}
}

// TestG_L23m_PersistentUnsealFailsClosedOnForeignBlob — 24SEAL-P4 fix-property (2). gates/L2.3 CONTRACT
// "Forbidden": any unseal path that returns plaintext for a tampered/foreign blob. Degrading to open on a
// blob that does not authenticate is how a sealed store becomes an unsealed one without saying so.
func TestG_L23m_PersistentUnsealFailsClosedOnForeignBlob(t *testing.T) {
	p := l23mSoftwareBackedPersistentKey(t)

	foreign := make([]byte, l23mBlobLen)
	if _, err := rand.Read(foreign); err != nil {
		t.Fatalf("setup: rand: %v", err)
	}
	keep := append([]byte(nil), foreign...)

	out, err := seal.UnsealDEKPersistent(p, foreign)
	if !errors.Is(err, seal.ErrUnsealTamper) {
		t.Fatalf("G-L23m FAILED (24SEAL-P4 fix-property 2): UnsealDEKPersistent did not fail closed on a "+
			"blob it cannot unwrap.\n  err  = %v (want %v)\n  out  = %d bytes\n\n"+
			"This is the SHIPPING unwrap path. Returning anything but a refusal here is degrade-to-open: the "+
			"store reopens under material that never authenticated.", err, seal.ErrUnsealTamper, len(out))
	}
	if len(out) != 0 {
		t.Fatalf("G-L23m FAILED: UnsealDEKPersistent REFUSED (%v) but returned %d bytes anyway (first 16: %x).\n"+
			"Fail-closed means nothing comes back. See docs/04 #7.", err, len(out), out[:min(16, len(out))])
	}
	// The refusals must be DISTINGUISHABLE — see the header. If ErrNotSEResident came back here, the
	// family has been flattened into one constant refusal and the wrap assertion above proves nothing.
	if errors.Is(err, seal.ErrNotSEResident) {
		t.Fatalf("G-L23m FAILED (anti-vacuity): the unwrap path returned the WRAP path's refusal (%v). "+
			"Both assertions in this gate would then be satisfied by a package that refuses everything "+
			"unconditionally, which is not a working seal — it is a seal-shaped constant.", err)
	}
	// The input must not have been consumed or rewritten in place; a refusal that scribbles on the caller's
	// buffer is a second, quieter defect in the same function.
	if !bytes.Equal(keep, foreign) {
		t.Fatalf("G-L23m FAILED: UnsealDEKPersistent MUTATED the caller's blob while refusing it.\n"+
			"  in  = %x\n  out = %x", keep, foreign)
	}
}

// TestG_L23m_PersistentUnsealFailsClosedOnEmptyBlob — OPEN-FINDINGS 24SEAL-P3. A zero-length wrapped-DEK
// blob must FAIL CLOSED, not panic: UnsealDEKPersistent indexes wrapped[0] to take the address of the
// buffer, and an empty slice makes that an index-out-of-range. A truncated-to-zero `.dek` is exactly what a
// crashed provision, a full disk or an interrupted copy leaves behind, so this is a reachable input and not
// a hypothetical. A panic is not fail-closed: it takes the process down instead of returning the refusal
// the caller is written to handle, and on the serving path that is a crash loop rather than a REFUSED.
func TestG_L23m_PersistentUnsealFailsClosedOnEmptyBlob(t *testing.T) {
	p := l23mSoftwareBackedPersistentKey(t)

	var out []byte
	var err error
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("G-L23m FAILED (24SEAL-P3): UnsealDEKPersistent PANICKED on a zero-length blob "+
					"instead of failing closed: %v\n\n"+
					"A zero-byte `.dek` is what a crashed provision or an interrupted copy leaves on disk. "+
					"The caller is written to handle ErrUnsealTamper; it cannot handle a panic, so the "+
					"refusal path is replaced by a process death.", r)
			}
		}()
		out, err = seal.UnsealDEKPersistent(p, nil)
	}()

	if err == nil {
		t.Fatalf("G-L23m FAILED (24SEAL-P3): UnsealDEKPersistent returned NO ERROR for a zero-length blob "+
			"(out = %d bytes). Empty input must be refused, never treated as a valid sealed DEK.", len(out))
	}
	if !errors.Is(err, seal.ErrUnsealTamper) {
		t.Fatalf("G-L23m FAILED (24SEAL-P3): a zero-length blob was refused with %v, want %v.\n"+
			"The sentinel matters: callers discriminate on it to distinguish 'this store is not ours' from "+
			"an operational error, and a bespoke error here routes a fail-closed refusal down the wrong "+
			"branch.", err, seal.ErrUnsealTamper)
	}
	if len(out) != 0 {
		t.Fatalf("G-L23m FAILED: zero-length blob refused (%v) but %d bytes returned. See docs/04 #7.", err, len(out))
	}
}
