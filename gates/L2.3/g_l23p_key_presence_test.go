//go:build gate && darwin && cgo

// G-L23p — OPEN-FINDINGS 24ZERO-P2, the OBSERVATION half: `Gone` MUST BE ABLE TO DISAGREE WITH `Destroy`.
//
// AUTHORED BY THE REVIEWER 2026-07-29 to unblock a builder that refused to route around a mechanism, and
// was right to. `gates/zeroize-shred/CONTRACT.md` §3 froze `seal.PersistentKeyPresent(tag, accessGroup)
// (bool, error)` as part of the 24ZERO-P2 fix — the SE half's `Gone` must be the PRODUCT'S OWN query and
// not a second implementation of it. The builder wrote it, it links into the shipping `scd` binary, and
// `G-L23k` then reds: every seal symbol the linker keeps must be named by a tripwire line that observes it
// or declares it unreachable. Both routes were closed to the builder — an `obs` line needs a reviewer
// `declaredIndex` entry (G0.10 `smuggled-in`), and `UNREACHABLE` would have been FALSE, measured, in
// hundredths of a second on this unbundled host. Writing it anyway would have been the FIFTH
// declared-unreachable-but-actually-runs in this repo, authored by the remediation for the finding it
// discharges. It handed the round back instead. This gate and `declaredIndex` #22 are the answer.
//
// WHAT THE PROPERTY IS. `core/cryptoshred` returns nil IFF every half was destroyed AND THEN OBSERVED
// GONE, and the SE half's observation is this function. So the whole 24ZERO-P2 fix rests on one thing:
// that this query can tell a key that is there from a key that is not. A `PersistentKeyPresent` that
// always answered `false` would satisfy every gate in `gates/zeroize-shred` — the composition is correct
// and the observation it composes would be a constant — and `/v1/operator/zeroize` would go back to
// answering `200 {"zeroized":true}` over a key still sitting in the keychain. That is 24ZERO-P2 restored
// exactly, one layer further down than the fix, and it is the specific failure this gate exists to make
// impossible: the ANTI-VACUITY half is the `present == true` assertion, not the absences.
//
// WHY A PLANTED KEY AND NOT A REAL ONE. Minting a genuine Secure-Enclave PERSISTENT key needs the signed
// bundle (`-25308` on any unbundled host — 24SIGN-P1 / 24BUNDLE-P1). A permanent SOFTWARE P-256 key under
// the product's own tag, access group and key type does not, and — this is the point, not a compromise —
// `l23_persist_present`'s query constrains class, tag, key type and access group and NOT
// `kSecAttrTokenID`, exactly as `SecItemDelete`'s does. A key that `DeletePersistentKey` destroys is a key
// this query must see. The planted key is precisely such a key, so the observation is about the QUERY,
// which is the whole of what `Gone` depends on. The seam is `g_l23n_plant.go`, already in this package for
// 24SEAL-P5, and plant and probe share ONE process because two binaries touching one planted key trips a
// keychain ACL prompt, and a prompt in an unmanned round is a hang rather than a failure.
//
// TWO ORACLES, NOT ONE. Every assertion below compares `PersistentKeyPresent`'s answer against the
// INDEPENDENT replay of the product's find query (`l23nFindResidency`). A single-oracle gate here would be
// satisfied by a query that is narrower than the delete's — which is the dangerous direction, because a
// query too narrow reports ABSENT for a key that is still there, and absent is the answer that lets the
// confirm boundary say `{"zeroized":true}`. Two queries that disagree mean one of them is lying, and the
// one that matters is the one the shred consults.
//
// WHAT THIS DOES NOT OBSERVE, SAID OUT LOUD RATHER THAN LEFT TO BE ASSUMED:
//
//   - The `(false, err)` direction — "I could not look". The contract's rule is that this function answers
//     `(false, err)` and NEVER `(true, err)`, and the failure statuses that produce it (`-25308` from a
//     locked data-protection keychain, `-34018` from a reserved access group) are not reachable against
//     the product's own group on an unbundled host: the prover measured `com.apple.token` answering
//     `present=false err=<nil>`, not an error. What consumes that direction IS gated — `G-SHRED-e` drives
//     a half whose `Gone` returns an error, in both the `(false, err)` and `(true, err)` shapes.
//   - A genuinely SE-RESIDENT key's present→absent transition. Bundle-bound, per the paragraph above; the
//     tripwire's existing narrow `UNREACHABLE-PER-ROUND` line already parks the positive round-trip and
//     nothing here widens it.

package l23gate

import (
	"testing"

	"superconductor/services/seal"
)

// A mission id no mission uses, in the product's own tag namespace — the same discipline as G-L23n's, and
// a DIFFERENT probe id, so the two gates can never race each other's plant or cleanup.
const l23pProbeMissionID = "g-l23p-probe"

func l23pTag() string { return l23nProductTagPrefix + ":" + l23pProbeMissionID }

// l23pAssertBothQueriesAgree asks the shipping observation and the independent replay of the product's
// find query the same question, and fails if they disagree or if the shipping one refuses to answer.
func l23pAssertBothQueriesAgree(t *testing.T, tag, group, when string, want bool) {
	t.Helper()

	present, err := seal.PersistentKeyPresent(tag, group)
	if err != nil {
		t.Fatalf("G-L23p FAILED (%s): seal.PersistentKeyPresent(%q, %q) could not answer: %v\n\n"+
			"This is the query core/cryptoshred's SE half uses as its `Gone`. A shred whose observation "+
			"cannot be made records the half as a SURVIVOR — correctly, it is the only safe reading of \"I "+
			"could not look\" — so an appliance where this errors can never report a successful zeroize at "+
			"all. That is the anti-vacuity failure with the opposite sign: an operator about to lose the box "+
			"is told the mission is still recoverable when it is not. Measured on this unbundled host, this "+
			"query answers in 0.01s with no Enclave, no entitlement, no identity and no network.",
			when, tag, group, err)
	}

	found, _ := l23nFindResidency(tag, group)
	if found != want || present != want {
		t.Fatalf("G-L23p FAILED (%s): the two queries do not agree with the keychain's actual state.\n"+
			"    seal.PersistentKeyPresent -> %v\n"+
			"    the product's own find     -> %v\n"+
			"    the state this gate constructed -> present=%v\n\n"+
			"`PersistentKeyPresent` is the SE half's `Gone` in core/cryptoshred (cmd/scd/provision.go), and "+
			"the entire 24ZERO-P2 fix rests on it being able to tell a key that is THERE from a key that is "+
			"NOT. If it answers a constant, `cryptoshred.Shred` composes a correct rule over an observation "+
			"that observes nothing, every gate in gates/zeroize-shred stays green, and "+
			"/v1/operator/zeroize goes back to answering 200 {\"zeroized\":true} over a Secure-Enclave key "+
			"that never died — 24ZERO-P2 verbatim, one layer below the fix.\n\n"+
			"If the two queries disagree, one of them is narrower than the other. The dangerous direction is "+
			"a presence query narrower than the DELETE query: a key SecItemDelete would destroy, reported "+
			"ABSENT, is the confirm boundary being handed the one answer it may never be given on no "+
			"evidence. tag=%q group=%q", when, present, found, want, tag, group)
	}
}

// l23pCleanNamespace removes anything left under the probe tag and registers removal afterwards, using the
// SHIPPING DeletePersistentKey — a leaked key from a crashed run is cleaned by the next round rather than
// accumulating in the operator's keychain.
func l23pCleanNamespace(t *testing.T) (tag, group string) {
	t.Helper()
	l23nAssertProductIdentifiers(t) // the tag+group must still be the ones the SHIPPING path provisions with
	tag, group = l23pTag(), l23nProductGroup

	clear := func(stage string) {
		if err := seal.DeletePersistentKey(tag, group); err != nil {
			t.Fatalf("setup (%s): could not clear the probe key under tag=%q group=%q: %v", stage, tag, group, err)
		}
	}
	clear("start")
	t.Cleanup(func() {
		if err := seal.DeletePersistentKey(tag, group); err != nil {
			t.Errorf("cleanup: the probe key was NOT removed from the keychain (%v). Remove it by hand — it "+
				"is a key item under tag %q, so `security delete-generic-password` will not do it.", err, tag)
		}
	})
	return tag, group
}

// TestG_L23p_PresenceAndAbsenceAreDistinguished — THE OBSERVATION IS AN OBSERVATION.
//
// Absent, then present, then absent again, each corroborated by the product's own find query. The middle
// assertion is the one that carries the gate: without it, a `PersistentKeyPresent` hard-wired to `false`
// passes everything here and everything in gates/zeroize-shred, and the crypto-shred is back to reporting
// what it attempted.
func TestG_L23p_PresenceAndAbsenceAreDistinguished(t *testing.T) {
	tag, group := l23pCleanNamespace(t)

	// (1) The starting state. This is also the answer the shred needs on a box where the key really did
	// die: if absence could not be established, no zeroize would ever complete.
	l23pAssertBothQueriesAgree(t, tag, group, "before the plant", false)

	// (2) A key SecItemDelete would destroy, under the product's own tag, group and key type.
	if err := l23nPlantSoftwareKey(tag, group); err != nil {
		// NOT a skip. A skip reports VACUOUS through the mutant runner (24RUN-P1) and reads as
		// "unreachable on this host" through the tripwire observer — the classification 24SEAL-P4 measured
		// false. The prover planted this key on this box with no entitlement, no profile, no signing
		// identity and no network; if that stops working, the reason is worth a round.
		t.Fatalf("G-L23p SETUP FAILED: could not plant a software P-256 key under the product's own tag and "+
			"access group: %v\n\nMEASURED on this box (prover passes 33 and 35): an unbundled plant into %q "+
			"SUCCEEDS — only Apple's own reserved groups (e.g. com.apple.token) return -34018. If this host "+
			"genuinely cannot plant, that is a fact for the reviewer to record and narrow the unreachable "+
			"declaration around, not something for this gate to swallow with a skip.", err, group)
	}

	// (3) THE ANTI-VACUITY HALF. Everything else in this file is satisfied by a query that always answers
	// "absent", and that query is 24ZERO-P2 restored inside the observation.
	l23pAssertBothQueriesAgree(t, tag, group, "with a key planted under the product's own tag", true)

	// (4) The transition the shred turns on, through the product's own destroy. `Gone` is asked AFTER
	// `Destroy` (gates/zeroize-shred/CONTRACT.md §3, G-SHRED-h), and this is that pair executed for real:
	// the destroy the appliance issues, followed by the observation the appliance believes.
	if err := seal.DeletePersistentKey(tag, group); err != nil {
		t.Fatalf("G-L23p FAILED: seal.DeletePersistentKey(%q, %q) refused to destroy a key this process "+
			"had just planted: %v.\n\nThat is the DESTROY half of the crypto-shred failing on the simplest "+
			"possible input, and after 24ZERO-P2's fix its error is no longer discarded — so this would "+
			"surface at /v1/operator/zeroize as a 500 naming the Secure-Enclave wrapping key as a survivor.",
			tag, group, err)
	}
	l23pAssertBothQueriesAgree(t, tag, group, "after DeletePersistentKey", false)
}

// TestG_L23p_ANeverMintedTagIsAbsentWithoutError — a tag no key was ever created under answers
// (false, nil): absent, and CONFIDENTLY absent.
//
// Distinct from the first test's opening assertion, which is an absence this gate manufactured with a
// delete. Here nothing has ever touched the namespace, which is the state of a box provisioned in PBKDF2
// mode, a box whose mission id differs, and a box whose key genuinely died some time ago. The failure this
// catches is a query that answers "I cannot tell" for a namespace that is simply empty: cryptoshred reads
// a non-nil error as a SURVIVOR, so the box could never complete a zeroize, and the operator standing at
// the confirm boundary of a machine they are about to lose is told their mission is still recoverable.
// Fail-closed is the right default and it is not free — it has to be false when the thing is really gone.
func TestG_L23p_ANeverMintedTagIsAbsentWithoutError(t *testing.T) {
	l23nAssertProductIdentifiers(t)
	tag := l23nProductTagPrefix + ":g-l23p-never-minted"

	present, err := seal.PersistentKeyPresent(tag, l23nProductGroup)
	if err != nil {
		t.Fatalf("G-L23p FAILED: seal.PersistentKeyPresent(%q, %q) answered an ERROR for a tag no key was "+
			"ever created under: %v\n\nAbsence has to be establishable, or the crypto-shred can never "+
			"report success: cryptoshred.Shred records a half whose Gone errored as a SURVIVOR, so this "+
			"turns every zeroize into a 500 naming the Secure-Enclave wrapping key. An appliance that "+
			"cannot destroy a box it is about to lose has the worst version of 24ZERO-P2, not the cautious "+
			"one. errSecItemNotFound is the ONE status that is positive evidence of absence and it must "+
			"come back as (false, nil).", tag, l23nProductGroup, err)
	}
	if present {
		t.Fatalf("G-L23p FAILED: seal.PersistentKeyPresent reports a key PRESENT under %q, which no code in "+
			"this repo creates.\n\nEither the query is not constrained to the tag it was given — in which "+
			"case the shred's `Gone` answers about some other key entirely — or a real key is sitting in "+
			"this namespace and should not be.", tag)
	}
}
