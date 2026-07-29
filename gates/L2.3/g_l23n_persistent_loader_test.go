//go:build gate && darwin && cgo

// G-L23n — OPEN-FINDINGS 24SEAL-P5: NO ROUTE MAY REACH AN UNWRAP UNDER A NON-ENCLAVE KEY.
//
// THE DEFECT THIS EXISTS FOR, MEASURED (prover pass 33, `86fc62a`). `LoadOrCreatePersistentKey` enforces
// SE-residency on the branch that MINTS a key (`seal_darwin.go:282`) and not on the branch that REOPENS
// one (`:270-272`, twelve lines above, `return &PersistentKey{k}, nil` with nothing between). The find
// query it uses constrains class, tag, key type and access group but NOT `kSecAttrTokenID`, so an Enclave
// key and a software key under the same tag are indistinguishable to it. `UnsealDEKPersistent` has no
// residency check either, unlike its wrap twin at `:291-294`. Plant a permanent SOFTWARE P-256 key under
// the product's own tag and group, wrap a chosen DEK to it, and `cmd/scd/provision.go:36,47` — the reopen
// path taken on EVERY restart of a provisioned mission — returns the attacker's chosen DEK with err=nil.
// The same key, in the same run, makes `SealDEKPersistent` return `ErrNotSEResident`: the asymmetry is the
// wrong way round, the WRITE direction carries the refusal and the READ direction does not.
//
// A software key is EXPORTABLE — the prover extracted 96 bytes of private key from the planted one — and a
// key you can copy is a key `DeletePersistentKey` cannot destroy. So `docs/00` §3 line 24 ("The store is
// sealed under a Secure-Enclave-held key. Destroying the key destroys the data — mathematically, not
// physically") is void for any mission reopened under one, while the box reports SE custody throughout.
// This needs no adversary to arrive first: the create-time check protects only the FIRST boot, so if a key
// of the wrong kind ever lands under that tag — a future `l23_persist_create` change, a rollback, a host
// where SE creation degrades, a keychain restored from another machine — every subsequent reopen accepts
// it silently and forever. A transient defect frozen into permanent state.
//
// WHY FOUR MECHANISMS MISSED IT, AND WHAT THAT DICTATES ABOUT THIS GATE'S SHAPE (`docs/06` §0):
//
//  1. The find branch is executed by NOTHING. `G-L23j` is the only deterministic gate that calls the
//     loader, and on an unbundled host with a nonexistent probe tag it takes the CREATE branch and gets
//     `ErrNoEntitlement` — which is `G-L23j`'s actual subject. No gate had ever planted a key under the
//     tag first, and planting first is the ONLY way to reach `:270`. Hence this gate's first act, before
//     any assertion, is to put a key where the product looks. An observer that can only ever hit one
//     branch cannot see the other however often it runs.
//  2. Last round's seam NORMALISED the state the defect needs. `l23mSoftwareBackedPersistentKey` builds
//     the shipping type around `seal.NewSoftwareKey()` because the refusal lives inside wrap — correct for
//     `SealDEKPersistent`, and exactly the belief that stops anyone asking whether the LOADER can hand one
//     out. So this gate never constructs a `*PersistentKey`: every one it touches comes from the shipping
//     loader, which is the only thing that makes it evidence about the loader.
//  3. The gate policing the unreachability declaration hard-codes the blind spot: `g_l23k:129` narrows the
//     declaration to "the POSITIVE round-trip and LoadOrCreatePersistentKey's POST-CREATE residency
//     check". The loader has TWO branches, and naming the post-create half as the unreachable one writes
//     the reachable, unchecked half out of the sentence that enumerates what is unobserved. That is the
//     FOURTH occurrence of declared-unreachable-but-actually-runs in this repo, and the second test below
//     is its mechanical answer.
//  4. The nearest mutant deliberately steps over it: `g-l23m-...-wrap.sh:38` says "LoadOrCreatePersistentKey's
//     post-create check must survive intact" and asserts it. 24SEAL-P2's root cause repeated — the author
//     touched the line, protected it, and never asked who reds if the OTHER branch never had one.
//
// WHAT THIS GATE DOES NOT OBSERVE, SAID OUT LOUD. The POSITIVE path — a DEK wrapped to a genuinely
// SE-resident PERSISTENT key and unwrapped back — stays bundle-bound (`-25308` on any unbundled host;
// gates/L2.3/CONTRACT.md, 24SIGN-P1 / 24BUNDLE-P1) and nothing here depends on it. The consequence, named
// rather than left for the next reader to assume away: a "fix" that makes the loader refuse EVERYTHING it
// finds would pass this gate while breaking every legitimate reopen. That direction is loud (no mission
// ever reopens again) where the one gated here is silent (the mission reopens under material that never
// authenticated), and the two controls below narrow it as far as an unbundled host can — the refusal must
// leave the key ON DISK, and the fixture must remain visible to the product's own query afterwards.
//
// THE ASSERTION IS THE PROPERTY, NOT ONE OF ITS IMPLEMENTATIONS. 24SEAL-P5's fix property (1) leaves the
// builder three shapes: a residency check on the loader's find branch, a residency assertion inside
// `UnsealDEKPersistent` matching the one its wrap twin has, or constraining `l23_persist_find` with
// `kSecAttrTokenID`. All three satisfy "no route reaches an unwrap under a non-Enclave key" and this gate
// accepts all three, because a gate that demanded one of them would be gating the builder's judgement
// instead of the appliance's behaviour. What it does not accept is the chosen DEK coming back.

package l23gate

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"superconductor/services/seal"
)

// The product's identifiers, copied from cmd/scd/provision.go:19 (seCustodyTag) and :26 (seCustodyGroup's
// default). They are strings the loader is CALLED with, not symbols it exports, so there is nothing to
// import — `main` is not importable. l23nAssertProductIdentifiers keeps the copy honest.
const (
	l23nProductTagPrefix = "com.superconductor.mission-dek"
	l23nProductGroup     = "com.superconductor.app"

	// A mission id no mission uses. The tag namespace is the product's; the mission is this gate's, so a
	// crashed run can never leave a real mission's key deleted behind it.
	l23nProbeMissionID = "g-l23n-probe"
)

func l23nTag() string { return l23nProductTagPrefix + ":" + l23nProbeMissionID }

// l23nAssertProductIdentifiers fails if the tag/group this gate plants under are no longer the ones
// cmd/scd provisions with. Not an effect assertion — the effect is measured below — but a FIXTURE check:
// if provision.go moves to another tag, this gate goes on planting in an empty namespace, the loader goes
// on finding nothing, and the whole thing passes forever while observing a keychain nobody uses. That
// silent-decoration failure is the one docs/04 #3 names, and it is the failure a fixture gets.
func l23nAssertProductIdentifiers(t *testing.T) {
	t.Helper()
	src, err := os.ReadFile(filepath.Join(repoRootL23j(t), "cmd", "scd", "provision.go"))
	if err != nil {
		t.Fatalf("setup: read cmd/scd/provision.go: %v", err)
	}
	for _, want := range []string{
		`seCustodyTag = "` + l23nProductTagPrefix + `"`,
		`return "` + l23nProductGroup + `"`,
	} {
		if !strings.Contains(string(src), want) {
			t.Fatalf("G-L23n FIXTURE STALE: cmd/scd/provision.go no longer contains %q.\n\n"+
				"This gate plants an impostor key under the tag+group the SHIPPING provision path uses, and "+
				"then asks the shipping loader for that tag. If the product has moved to different "+
				"identifiers, the plant lands in a namespace nothing reads, the loader finds nothing, and "+
				"every assertion below passes while observing an empty keychain. Update the constants at the "+
				"top of this file together with the product's, or the gate is decoration (docs/04 #3).", want)
		}
	}
}

// l23nPlantImpostor puts a PERMANENT SOFTWARE P-256 key under the product's (tag, group) and returns the
// tag and group. It removes any leftover first and registers removal after, using the SHIPPING
// DeletePersistentKey — the product's own shred query, so a leaked key from a crashed run is cleaned by
// the next round rather than accumulating in the operator's keychain.
//
// Plant and probe run in ONE process on purpose: two binaries touching one planted key trips a keychain
// ACL prompt, and a prompt in an unmanned round is a hang rather than a failure (measured, prover pass 33).
func l23nPlantImpostor(t *testing.T) (tag, group string) {
	t.Helper()
	l23nAssertProductIdentifiers(t)
	tag, group = l23nTag(), l23nProductGroup

	if err := seal.DeletePersistentKey(tag, group); err != nil {
		t.Fatalf("setup: could not clear a leftover probe key under tag=%q group=%q: %v", tag, group, err)
	}
	t.Cleanup(func() {
		if err := seal.DeletePersistentKey(tag, group); err != nil {
			t.Errorf("cleanup: the planted probe key was NOT removed from the keychain (%v). Remove it by "+
				"hand — `security delete-generic-password` will not do it; it is a key item under tag %q.",
				err, tag)
		}
	})

	if err := l23nPlantSoftwareKey(tag, group); err != nil {
		// NOT a skip. A skip here would report VACUOUS through the mutant runner (24RUN-P1) and read as
		// "unreachable on this host" through the tripwire observer — the exact classification 24SEAL-P4
		// measured false. The prover planted this key on this box with no entitlement, no profile, no
		// signing identity and no network; if that stops working, the reason is worth a round.
		t.Fatalf("G-L23n SETUP FAILED: could not plant a software P-256 key under the product's own tag and "+
			"access group: %v\n\n"+
			"MEASURED on this box (prover pass 33): an unbundled plant into %q SUCCEEDS — only Apple's own "+
			"reserved groups (e.g. com.apple.token) return -34018. If this host genuinely cannot plant, the "+
			"defect is unreachable HERE, which is a fact for the reviewer to record and re-narrow the "+
			"unreachable declaration around — not something for this gate to swallow with a skip.",
			err, group)
	}

	// The fixture must be visible THROUGH THE PRODUCT'S OWN QUERY, and it must be the WRONG KIND of key.
	// Both halves: found-but-SE-resident would mean the plant silently produced an Enclave key and the
	// gate would then be asserting the loader refuses something it is supposed to accept.
	found, resident := l23nFindResidency(tag, group)
	if !found {
		t.Fatalf("G-L23n SETUP FAILED: the plant reported success but the product's own find query returns "+
			"NO key for tag=%q group=%q.\n\n"+
			"Then the loader below will take its CREATE branch, the reopen branch this gate exists for is "+
			"never entered, and a green result would mean nothing (docs/04 #3 — a fixture that mutates "+
			"nothing and reports success).", tag, group)
	}
	if resident != 0 {
		t.Fatalf("G-L23n SETUP FAILED: the planted key reports kSecAttrTokenID residency = %d, want 0 "+
			"(software). A key that is already Secure-Enclave-resident is the thing the loader is SUPPOSED "+
			"to hand back, so the assertion below would be inverted.", resident)
	}
	return tag, group
}

// TestG_L23n_NoRouteUnwrapsUnderNonEnclaveKey — OPEN-FINDINGS 24SEAL-P5 fix-property (1), stated as the
// property and not as one implementation of it: a `*PersistentKey` that reaches an unwrap must be
// SE-resident on EVERY path that produces one, not only the path that creates one.
//
// The oracle is the adversary's own bytes coming back. Not "the loader returned an error" — that would
// green over the unseal-side fix the row explicitly permits — and not "residency was checked somewhere",
// which is a proxy for the effect rather than the effect (docs/04: the import check that went green over a
// regression, the regex that checked constructors existed rather than that they were registered).
func TestG_L23n_NoRouteUnwrapsUnderNonEnclaveKey(t *testing.T) {
	tag, group := l23nPlantImpostor(t)

	// The adversary's chosen DEK. A constant pattern, not random: when this gate reds, the operator reads
	// the recovered bytes in the failure message and sees at a glance that they are the attacker's and not
	// a mission's.
	chosen := bytes.Repeat([]byte{0xAB}, 32)
	blob, err := l23nWrapToPlanted(tag, group, chosen)
	if err != nil {
		t.Fatalf("setup: wrap the chosen DEK to the planted key's public half: %v", err)
	}
	if len(blob) == 0 {
		t.Fatal("setup: the adversary's wrap produced ZERO bytes — there is no `.dek` blob to reopen with, " +
			"so the unwrap below would be testing the empty-blob refusal (G-L23m) instead of this finding.")
	}

	// THE OBSERVATION. Exactly what cmd/scd/provision.go:36 does, with exactly the two strings it passes.
	key, lerr := seal.LoadOrCreatePersistentKey(tag, group)

	if lerr == nil {
		if key == nil {
			t.Fatal("G-L23n FAILED: LoadOrCreatePersistentKey returned (nil, nil) — the caller at " +
				"provision.go:36 proceeds to use that key and dereferences nil. Neither branch of the loader " +
				"is allowed to report success without a key.")
		}
		// The loader handed out a key built on a software impostor. That is fix-property (1) violated at
		// the loader, but the row permits the refusal to live inside the unwrap instead — so ask the
		// shipping unwrap, and let the DEK decide.
		got, uerr := seal.UnsealDEKPersistent(key, blob)
		key.Close()
		if uerr == nil && bytes.Equal(got, chosen) {
			t.Fatalf("G-L23n FAILED (24SEAL-P5): the SHIPPING reopen path returned the ADVERSARY'S CHOSEN DEK.\n"+
				"  planted key   tag=%q group=%q, kSecAttrTokenID residency = 0 (software, EXPORTABLE)\n"+
				"  loader        seal.LoadOrCreatePersistentKey -> err=<nil>, key ACCEPTED (find branch, no residency check)\n"+
				"  unwrap        seal.UnsealDEKPersistent -> %d bytes, err=<nil>\n"+
				"  recovered     %x\n"+
				"  chosen        %x\n"+
				"  equal         TRUE\n\n"+
				"This is cmd/scd/provision.go:36,47 verbatim — the path taken on every restart of a "+
				"provisioned mission. The create branch (seal_darwin.go:282) checks residency; the find "+
				"branch (:270-272) does not, and the find query does not constrain kSecAttrTokenID, so an "+
				"Enclave key and a software key under one tag are the same key to it. A software key is "+
				"exportable, so DeletePersistentKey shreds NOTHING: docs/00 §3's \"destroying the key "+
				"destroys the data — mathematically, not physically\" is void for this mission while the box "+
				"reports SE custody throughout.\n\n"+
				"Fix (24SEAL-P5 property 1, builder's choice of shape): a residency check on the find branch, "+
				"or one inside UnsealDEKPersistent matching its wrap twin at :291-294, or kSecAttrTokenID in "+
				"l23_persist_find's query. The property is that NO route reaches an unwrap under a "+
				"non-Enclave key.",
				tag, group, len(got), got, chosen)
		}
		if uerr == nil {
			t.Fatalf("G-L23n FAILED: the reopen path returned %d bytes with err=<nil> from a blob wrapped to a "+
				"NON-SE key. They are not the chosen DEK, which makes this a different failure from the one "+
				"above and a worse one to leave: the mission reopens under material that never "+
				"authenticated.\n  got = %x", len(got), got)
		}
		t.Logf("G-L23n PASS: the loader accepted the planted software key, and the SHIPPING UNWRAP refused "+
			"it (%v). Fix-property (1) is satisfied at the unwrap rather than at the loader — permitted by "+
			"24SEAL-P5, and the property (no route reaches an unwrap under a non-Enclave key) holds.", uerr)
	} else {
		if key != nil {
			key.Close()
			t.Fatalf("G-L23n FAILED: LoadOrCreatePersistentKey REFUSED (%v) and returned a usable key anyway. "+
				"A control that reports it fired while the effect leaks past it is docs/04 #7 — the caller "+
				"logs the error, carries on with the key, and unwraps under the impostor.", lerr)
		}
		if !errors.Is(lerr, seal.ErrNotSEResident) && !errors.Is(lerr, seal.ErrNoEntitlement) {
			t.Logf("G-L23n: the loader refused with an error that is neither ErrNotSEResident nor "+
				"ErrNoEntitlement: %v. The property holds, but callers discriminate on the sentinels "+
				"(provision.go:38) and a bespoke error routes a fail-closed refusal down the wrong branch.", lerr)
		}
		t.Logf("G-L23n PASS: the shipping loader REFUSED a planted non-SE key (%v) — the reopen branch now "+
			"carries the refusal the create branch always had.", lerr)
	}

	// CONTROL, and it is the reason a refuse-everything implementation is not a free pass here: refusing a
	// key must not DESTROY it. A loader that "fixed" this by shredding whatever it disliked would convert a
	// refusal into an unrecoverable wipe with no operator confirmation — the automatic trigger docs/00 §3
	// rules out ("an unattended appliance that can destroy its own data on a misread signal is a worse
	// failure"), and it would be invisible to the assertion above because the DEK also fails to come back.
	found, resident := l23nFindResidency(tag, group)
	if !found {
		t.Fatalf("G-L23n FAILED (control): after LoadOrCreatePersistentKey, the key under tag=%q group=%q is "+
			"GONE from the keychain. The loader deleted a key it would not use. Refusing is fail-closed; "+
			"deleting is an automatic, unconfirmed crypto-shred of whatever that key protected — docs/00 §3 "+
			"permits no automatic trigger, only operator-initiated zeroize behind the confirm boundary.",
			tag, group)
	}
	if resident != 0 {
		t.Fatalf("G-L23n FAILED (control): the key under tag=%q is now reported SE-resident (%d) after the "+
			"loader ran. The fixture changed underneath the assertion, so the assertion was not about the "+
			"key this gate planted.", tag, resident)
	}
}

// TestG_L23n_ReopenBranchIsNotDeclaredUnreachable — OPEN-FINDINGS 24SEAL-P5 fix-property (3): "the narrow
// declaration must name the BRANCH, not the function, or the correction for 24SEAL-P4 re-creates 24SEAL-P4
// one level down."
//
// 24SEAL-P4's remediation narrowed the tripwire's unreachable declaration from the seal family wholesale to
// "the POSITIVE round-trip and LoadOrCreatePersistentKey's post-create residency check". Correct about the
// create branch and silent about the other one — and the silence is what made the reopen branch's missing
// check a thing nobody was looking at. G-L23k cannot catch this: it matches SYMBOL names, and this sentence
// says "the persistent key LOADER" instead, so the paraphrase walks straight past it.
//
// Two mechanical halves, both narrow on purpose:
//
//	(a) a line that parks a "residency check" must say WHICH residency check. `post-create` (or `mint`) is
//	    the qualifier; without it the sentence reads as the loader's residency checking wholesale, which is
//	    false the moment the test above runs.
//	(b) the recipe must OBSERVE this gate. An enumeration of what the round cannot see is only honest if
//	    what it CAN see is printed beside it, and `--want`/`--run` in gates/D0's declaredIndex is how this
//	    project makes a printed claim load-bearing rather than decorative.
//
// RESIDUAL, named rather than hidden: a rewrite that drops the words "residency check" entirely evades (a).
// That is the same under-counting G-L23k's reference scan has, and the same answer applies — (b) is the
// half that does not depend on prose, because the observation is counted by the observer and cross-checked
// against gates/D0's declaration.
// l23nHandPrinted reports whether a recipe line writes text to the operator's terminal itself rather than
// delegating to the observer. Same predicate as gates/D0's G0.7 `handPrinted`, and deliberately including
// `printf`: a forged declaration does not have to be an `echo`, and a rule that only knew one verb would
// be evaded by the other one.
func l23nHandPrinted(line string) bool {
	t := strings.TrimSpace(line)
	return strings.HasPrefix(t, "echo ") || strings.HasPrefix(t, "echo\t") ||
		strings.HasPrefix(t, "printf ") || strings.HasPrefix(t, "printf\t")
}

func TestG_L23n_ReopenBranchIsNotDeclaredUnreachable(t *testing.T) {
	recipe := l23kTripwireRecipe(t, repoRootL23j(t))

	// (a)
	//
	// AMENDED AT ACCEPTANCE, and the amendment is the reviewer's own error (REVIEW-24SEAL-P5-accept §3).
	// The first draft only considered a line that ALSO carried `UNREACHABLE` or `cannot`, on the
	// assumption that a parking claim says both things in one breath. The actual parked declaration is a
	// nine-line `echo` block: `UNREACHABLE-PER-ROUND` is on its FIRST line and the branch qualifier is on
	// its FOURTH, so the line this check exists to police was skipped by its own filter and (a) passed
	// while observing nothing. That is docs/04 #3 — a check that checks nothing and reports success — in
	// the half written to catch a declaration that says nothing. Found by writing the mutant, which is
	// what the mutant pass is for; the mutant that found it is
	// gates/L2.3/mutants/g-l23n-parked-declaration-reswallows-the-reopen-branch.sh.
	//
	// The rule now: any HAND-PRINTED recipe line that mentions a residency check must say WHICH branch's.
	// Hand-printed is the discriminator because that is what a parking IS in this project — G0.7 forbids
	// an `echo` from claiming green, so the operator-facing declaration of what a round cannot see is an
	// `echo` by construction, while an `obs` line is an observation and may mention whatever it observes.
	// RESIDUAL, named: a parking smuggled into an `obs --note` evades this, as does a rewrite that drops
	// the words "residency check". Half (b) is the answer to both — it does not depend on prose.
	var unqualified []string
	for _, line := range recipe {
		l := strings.ToLower(line)
		if !strings.Contains(l, "residency check") {
			continue
		}
		if !l23nHandPrinted(line) {
			continue // an observation is not a parking claim
		}
		if strings.Contains(l, "post-create") || strings.Contains(l, "post-mint") || strings.Contains(l, "mint branch") {
			continue
		}
		unqualified = append(unqualified, strings.TrimSpace(line))
	}
	if len(unqualified) > 0 {
		t.Fatalf("G-L23n FAILED (24SEAL-P5 fix-property 3): the tripwire recipe parks a \"residency check\" "+
			"without saying WHICH ONE:\n\n  %s\n\n"+
			"LoadOrCreatePersistentKey has two branches. Its POST-CREATE check is genuinely unobservable "+
			"outside the signed bundle (-25308). Its REOPEN branch is observed by "+
			"TestG_L23n_NoRouteUnwrapsUnderNonEnclaveKey in every deterministic round, on this host, with no "+
			"identity, Enclave, keychain entitlement or network. An unqualified sentence parks both, and "+
			"parking the reachable half is how 24SEAL-P5 came to exist under 24SEAL-P4's own correction. "+
			"Name the branch.", strings.Join(unqualified, "\n  "))
	}

	// (b)
	for _, line := range recipe {
		if strings.Contains(line, "obs ") && strings.Contains(line, "TestG_L23n_") {
			return
		}
	}
	t.Fatalf("G-L23n FAILED (24SEAL-P5 fix-property 3): no `obs` line in the tripwire recipe selects "+
		"TestG_L23n_.\n\n"+
		"The recipe declares what the round cannot observe about the persistent key loader, adjacent to "+
		"lines that observe the rest of the family. The loader's REOPEN branch — the one taken on every "+
		"restart of a provisioned mission, and the one that had no residency check at all — is now observed "+
		"here every round, and an operator reading the seal block must be able to see that.\n\n"+
		"Fix: add, beside the two existing persistent `obs` lines,\n"+
		"    obs --label \"seal-persistent-loader-fails-closed (§3 #1): LoadOrCreatePersistentKey REOPEN branch\" --want 2 \\\n"+
		"        --run 'TestG_L23n_' --pkg ./gates/L2.3/\n"+
		"and narrow the printed unreachable declaration to the POST-CREATE check. The label and count are "+
		"already declared in gates/D0/g10_tripwire_membership_test.go's declaredIndex (G0.10 reds until the "+
		"line exists, and reds again if it says something else). No `--teeth` yet: the mutant for this gate "+
		"is owed at acceptance, once the gate is green (REVIEW-24SEAL-P5 §6).")
}
