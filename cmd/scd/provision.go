package main

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"

	"superconductor/core/artefact"
	"superconductor/core/cryptoshred"
	"superconductor/core/dekblob"
	"superconductor/services/knowledge"
	"superconductor/services/seal"
)

// seCustodyTag/Group identify the persistent SE key that wraps the mission DEK. The access group MUST be
// authorized by the bundle's embedded provisioning profile (24WIRE-P1 part 2). Only reached when the
// operator passes -se-custody (i.e. asserts the binary is a properly-signed bundle) — never blindly, since
// a group-request from an unbundled binary is an uncatchable AMFI SIGKILL.
const seCustodyTag = "com.superconductor.mission-dek"

// seCustodyKeyID is the application tag the mission's persistent SE key is filed under. It exists so the
// DESTROY and the OBSERVATION of the crypto-shred are keyed by one expression rather than by two copies
// of the same concatenation (OPEN-FINDINGS 24ZERO-P2): a `Gone` that looked under a different tag from
// the one `Destroy` deleted would report an absence that is merely a typo, which is this finding wearing
// a different hat.
func seCustodyKeyID(missionID string) string { return seCustodyTag + ":" + missionID }

// seCustodyGroup is the keychain access group; overridable by env for the bundle's actual TEAMID prefix.
func seCustodyGroup() string {
	if g := os.Getenv("SC_SE_ACCESS_GROUP"); g != "" {
		return g
	}
	return "com.superconductor.app"
}

// provisionDEKWithSE returns the mission DEK using PERSISTENT Secure-Enclave custody: on first provision it
// generates a random DEK, wraps it to the SE key, and persists the wrapped blob at wrappedPath; on reopen it
// unwraps the stored blob via the same SE key. Deleting the SE key (zeroize) crypto-shreds the mission. This
// is Model A — the DEK is SE-protected, not derived from material. CONTRACT: only call from a signed bundle
// whose profile authorizes the access group (else ErrNoEntitlement, or — with the group but no profile — an
// uncatchable SIGKILL; the -se-custody flag is the operator asserting the bundle is correct).
// The branch selection and the persist are core/dekblob's, not this function's (OPEN-FINDINGS 24PROV-P4 +
// H-p3, gates/provision-dek/CONTRACT.md §3's caller obligation). What used to be here was
// `if blob, rerr := os.ReadFile(wrappedPath); rerr == nil` — reopen selected by "the read succeeded",
// which answers "I could not read it" as "there is no mission" and mints a fresh random DEK over a
// provisioned one. sealedPath is a parameter for the same reason: an absent blob is only a first
// provision if the STORE is absent too, and this function could not see the store before.
// The returned shred is `func() error` and not `func()` (OPEN-FINDINGS 24ZERO-P2,
// gates/zeroize-shred/CONTRACT.md §3's caller obligation). What stood here was
// `func() { _ = seal.DeletePersistentKey(...) }` — the delete's error discarded at the point it was
// created, so no amount of care downstream could recover it, and the one irreversible act on the box
// reported success without ever checking that it happened.
func provisionDEKWithSE(missionID, sealedPath, wrappedPath string) ([]byte, func() error, error) {
	// Decide BEFORE touching the Enclave. A refusal here is about file state, so it needs no key, and
	// reaching it with a loaded key open would mean the destructive branch is one `err != nil` slip away
	// from being live again.
	blob, state, ierr := dekblob.Inspect(sealedPath, wrappedPath)
	if ierr != nil {
		return nil, nil, fmt.Errorf("SE custody: %w", ierr)
	}

	key, err := seal.LoadOrCreatePersistentKey(seCustodyKeyID(missionID), seCustodyGroup())
	if err != nil {
		if errors.Is(err, seal.ErrNoEntitlement) {
			return nil, nil, fmt.Errorf("SE custody requested but no keychain entitlement — is scd a signed bundle with the profile? %w", err)
		}
		return nil, nil, fmt.Errorf("SE custody: load persistent key: %w", err)
	}
	shred := func() error { return seal.DeletePersistentKey(seCustodyKeyID(missionID), seCustodyGroup()) }

	// Reopen: unwrap the persisted wrapped-DEK blob.
	//
	// BOTH REOPEN STATES UNWRAP, AND ONLY THESE TWO ARE A REOPEN (OPEN-FINDINGS 24SPILL-P24, G-DEK-i).
	// ReopenStoreAbsent is a blob whose sealed store is not beside it — a state Inspect returned as a plain
	// Reopen until this round, because the frozen truth table wrote the store axis as `anything` on that
	// row. The DEK is still this mission's and unwrapping it is still right; what must NOT happen is this
	// falling through to the mint branch below, which would ask dekblob.Create to publish a second blob
	// over a live one. Create refuses that in the kernel, so the box would fail closed — but it would fail
	// closed saying "a wrapped-DEK blob already exists" to a box whose real condition is "my sealed store
	// is missing", on every boot thereafter. An enumeration that gained a third member while an `if` still
	// named one of them is the class of slip no compiler catches.
	//
	// The CONSEQUENCE of the store being absent is adjudicated where the evidence for it lives — the
	// mission commitment beside the sealed store (services/knowledge, gates/seal-absence) — and not here:
	// this function cannot tell a first mission interrupted before its first Seal from a sealed mission
	// whose store was removed, and the commitment can.
	if state == dekblob.Reopen || state == dekblob.ReopenStoreAbsent {
		if state == dekblob.ReopenStoreAbsent {
			// The operator is the only one who can put this in context, so they are told. It is NOT a
			// refusal and must not read as one: on a box interrupted before its first seal this line is
			// the normal, correct next boot.
			log.Printf("scd: mission %q has a wrapped-DEK blob at %s and NO sealed store at %s. That is the "+
				"expected state of a mission interrupted before its first seal; if this mission HAS sealed "+
				"before, its store has been removed and the open below will refuse (24SPILL-P24).",
				missionID, wrappedPath, sealedPath)
		}
		dek, uerr := seal.UnsealDEKPersistent(key, blob)
		key.Close()
		if uerr != nil {
			return nil, nil, fmt.Errorf("SE custody: unwrap stored DEK (tampered/foreign?): %w", uerr)
		}
		return dek, shred, nil
	}

	// First provision: generate a fresh random DEK, wrap it, persist the wrapped blob. Only reachable on
	// dekblob.FirstProvision, which is returned only on positive evidence that neither the blob nor the
	// store is there. Any other state left through the refusal above.
	dek := make([]byte, 32)
	if _, gerr := rand.Read(dek); gerr != nil {
		key.Close()
		return nil, nil, fmt.Errorf("SE custody: generate DEK: %w", gerr)
	}
	wrapped, werr := seal.SealDEKPersistent(key, dek)
	key.Close()
	if werr != nil {
		scrub(dek)
		return nil, nil, fmt.Errorf("SE custody: wrap DEK: %w", werr)
	}
	// dekblob.Create, never os.WriteFile: the old call was truncate-then-write, so a partial write left a
	// short blob a later boot reads as a real one, and it would overwrite an existing blob if anything
	// ever routed here by mistake. Create refuses an existing blob in the kernel and publishes the new
	// one whole or not at all.
	if werr := dekblob.Create(wrappedPath, wrapped); werr != nil {
		scrub(dek)
		return nil, nil, fmt.Errorf("SE custody: persist wrapped DEK: %w", werr)
	}
	return dek, shred, nil
}

// 24WIRE-P1: the provision path that wires the at-rest seal into the SERVED store. Per v2's proven design
// (RealProvisioner) and docs/00's provision-as-ignition posture: a mission is provisioned by supplying
// per-mission key MATERIAL; the store is then opened SEALED (ciphertext at rest, RAM-scratch working copy),
// and the record anchor is upgraded from structural to AUTHENTICATED (24REC-P2) under the same key. With no
// mission material the box stays in the honest COLD state (unsealed empty store) — it does not fake a seal.
//
// The key derivation is PBKDF2-HMAC-SHA256 (210k rounds), the SOFTWARE interim v2 shipped; SE/PIV custody
// is the upgrade (the SE path is already proven on this M5 — the persistent-key hardware gate). The DEK is
// scrubbed after OpenSealed copies it into the mlock'd MissionKey.

// pbkdf2Rounds matches v2's shipped interim (OWASP-tier for PBKDF2-HMAC-SHA256).
const pbkdf2Rounds = 210_000

// provisionScratchMB is the RAM-backed working-copy size. The loadout is AOI-bounded (docs/01 §7:
// thousands to low-tens-of-thousands of chunks), so a modest scratch holds the working DB.
//
// RAISED 256 -> 512 -> 1024 (2026-08-28, P1 harness, operator-approved both steps): the review's real
// 71-document NATSEC corpus staged a 286.2MB working DB. 256MB's ~248MB usable ceiling refused it first
// (BR-3/seal_repair.go's bounded-read invariant, services/knowledge/seal_repair.go:144) — expected, not
// a bug. 512 was NOT enough either: sealing needs the corpus AND a second full copy of it on the same
// scratch at once, because the image is certified as a database BEFORE it is encrypted (24SPILL-P36),
// and that certification is a copy — so the real floor is ~2x the corpus size (572MB here), not 1x.
// 1024MB clears that with headroom for corpus growth. This is a RAM disk, so the cost of raising it is
// memory, not physical disk, and still well inside "thousands to low-tens-of-thousands of chunks".
const provisionScratchMB = 1024

// deriveMissionDEK turns operator-supplied key material + a mission id (the salt) into a 32-byte DEK. The
// same material + id reopens the same mission across a restart (persistence); destroying the material
// (zeroize) crypto-shreds the data because the DEK cannot be re-derived.
func deriveMissionDEK(material []byte, missionID string) ([]byte, error) {
	if len(material) == 0 {
		return nil, fmt.Errorf("empty mission key material")
	}
	dek, err := pbkdf2.Key(sha256.New, string(material), []byte("sc-mission:"+missionID), pbkdf2Rounds, 32)
	if err != nil {
		return nil, fmt.Errorf("derive mission DEK: %w", err)
	}
	return dek, nil
}

// provisionSealedStore opens the served store SEALED under a mission key derived from keyFile's material.
// It returns the working *Store (embedded, for the server's Retrieve/Query) and the *SealedStore handle
// (for sealing Close + zeroize). The record anchor MAC key is installed so tamper-evidence is AUTHENTICATED
// (24REC-P2), not merely structural. Fail-closed: any error returns no store (the caller refuses to serve
// a mission it could not seal — it does NOT fall back to an unsealed Open, which G-L23h would catch).
func provisionSealedStore(sealedPath, keyFile, missionID string, seCustody bool) (*knowledge.Store, *knowledge.SealedStore, []cryptoshred.Half, error) {
	var dek []byte
	// keyHalves are the SE-custody halves of the crypto-shred (the persistent SE key and the wrapped-DEK
	// blob at rest); EMPTY in PBKDF2 mode. They are returned as HALVES rather than as a pre-composed
	// `func() error` because the mission's working plaintext is a third half of the SAME composition
	// (gates/zeroize-plaintext/CONTRACT.md §3): two `cryptoshred.Shred` calls would produce two refusals,
	// and an operator at the confirm boundary needs ONE report naming every part of the mission that
	// survived, in one order, with one count.
	var keyHalves []cryptoshred.Half
	if seCustody {
		// Model A: persistent Secure-Enclave custody. The DEK is SE-wrapped at rest (24WIRE-P1 part 2);
		// the wrapped blob lives beside the sealed store. keyFile is not read in this mode — the SE key IS
		// the root of trust. Only reached when the operator asserts a signed bundle via -se-custody.
		wrappedPath := sealedPath + ".dek"
		var derr error
		var shred func() error
		dek, shred, derr = provisionDEKWithSE(missionID, sealedPath, wrappedPath)
		if derr != nil {
			return nil, nil, nil, derr
		}
		// These are the SE-custody halves of the crypto-shred: delete the persistent SE key (the DEK cannot
		// be unwrapped after) AND remove the wrapped-DEK blob at rest. That is a GENUINE crypto-shred —
		// nothing re-derives the DEK (24WIRE-P1 part 2, proven on hardware). Composed with the mission's
		// working-plaintext half into the runtime zeroize effect by main. PBKDF2 mode leaves them EMPTY
		// (see below) and the plaintext half stands alone.
		//
		// OPEN-FINDINGS 24ZERO-P2. What stood here was three statements with no error variable in
		// scope — `shred()`, `_ = os.Remove(wrappedPath)`, `return nil` — so `/v1/operator/zeroize`
		// answered 200 {"zeroized":true} whether or not either half died. Both halves' failures were
		// MEASURED on this box (a locked keychain gives OSStatus -25308, which is exactly the state a
		// captured appliance is in when the operator fires zeroize; os.Remove under a non-unlinkable
		// directory gives EACCES with the blob still present), and the prover proved nothing executed
		// this closure by planting a panic() in it and getting a byte-identical verdict set across 38
		// gate dirs. So the composition moved to core/cryptoshred, where gates/zeroize-shred drives it,
		// and what remains here is the two halves' wiring: each is a thing to destroy plus an
		// INDEPENDENT observation of whether it is still there.
		keyID, keyGroup := seCustodyKeyID(missionID), seCustodyGroup()
		keyHalves = []cryptoshred.Half{
			{
				Name:    "Secure-Enclave wrapping key",
				Destroy: shred,
				// The product's OWN query, never a second implementation of it: Gone must be able
				// to disagree with Destroy, and it cannot do that if it is the same call. It
				// answers (false, err) when the keychain cannot say — cryptoshred treats that as a
				// survivor, which is the only safe reading of "I could not look".
				Gone: func() (bool, error) {
					present, perr := seal.PersistentKeyPresent(keyID, keyGroup)
					if perr != nil {
						return false, perr
					}
					return !present, nil
				},
			},
			{
				Name: "wrapped-DEK blob",
				// ENOENT is tolerated for the same reason DeletePersistentKey tolerates -25300:
				// idempotency. An operator who fires zeroize twice must not be told the second
				// attempt failed — but the tolerance is on the DESTROY, never on the observation.
				Destroy: func() error {
					if rerr := os.Remove(wrappedPath); rerr != nil && !errors.Is(rerr, fs.ErrNotExist) {
						return rerr
					}
					return nil
				},
				// os.Lstat, not os.Stat: absence is a property of the directory entry, and a
				// dangling symlink left behind by a partial removal is not an absence
				// (gates/provision-dek/CONTRACT.md row 6, the same distinction 24PROV-P5 turned on).
				Gone: func() (bool, error) {
					if _, serr := os.Lstat(wrappedPath); serr != nil {
						if errors.Is(serr, fs.ErrNotExist) {
							return true, nil
						}
						return false, serr
					}
					return false, nil
				},
			},
		}
	} else {
		// BOUNDED BEFORE IT IS ATTEMPTED (gates/bounded-read/CONTRACT.md §1 site 6, BR-3): `package main`, boot
		// path, no gate can reach it. Key MATERIAL is the artefact class this bound is least likely to be
		// noticed on and the one where a truncation is worst — a partially-read passphrase derives a DIFFERENT
		// DEK, so the mission's store becomes unopenable with no error anywhere near the cause. ReadWhole
		// refuses a growth rather than truncating for exactly that reason.
		material, err := artefact.ReadWhole(keyFile, artefact.ControlFileMax)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("read mission key material %q: %w", keyFile, err)
		}
		defer scrub(material)
		var derr error
		dek, derr = deriveMissionDEK(material, missionID)
		if derr != nil {
			return nil, nil, nil, derr
		}
		// PBKDF2 mode: keyHalves stays EMPTY. The box CANNOT crypto-shred the DEK source here — the
		// operator's key material lives OUTSIDE the box (a file the operator supplied), so the mission's
		// WORKING PLAINTEXT half (SealedStore.ShredHalf: destroy the mlock'd key + scrub the plaintext, and
		// then OBSERVE that it is gone) is the box's whole reach. True irreversibility in this mode requires
		// the OPERATOR to destroy their material file; the box cannot. This is an HONEST LIMIT of
		// software-key custody — SE custody (-se-custody) is the genuine crypto-shred.
		//
		// It is also why 24ZERO-P3 is worst HERE: with no key halves, `shredEffect` returned nil
		// UNCONDITIONALLY and the entire zeroize verdict rested on the one step nothing observed. The shred
		// is now one half — genuinely attempted, independently observed, honestly reported.
	}
	defer scrub(dek)

	sealed, err := knowledge.OpenSealed(sealedPath, dek, missionID, provisionScratchMB)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("open sealed store (fail-closed, no unsealed fallback): %w", err)
	}

	// Upgrade the record anchor from structural to AUTHENTICATED (24REC-P2). Derive the anchor MAC key from
	// the mission DEK (which is SE-protected under -se-custody, or PBKDF2-derived otherwise) so a DDL
	// attacker who FORGES the anchor cannot forge its MAC. HKDF-style: hash the DEK with a domain label. The
	// install also persists the keyed marker + genesis anchor (24REC-P3) so a DELETED anchor on this keyed
	// store is detected as tamper rather than read cold — fail if that persistence cannot be written.
	ah := sha256.Sum256(append([]byte("sc-anchor:"+missionID+":"), dek...))
	anchorKey := ah[:]
	defer scrub(anchorKey)
	if err := sealed.InstallAnchorKey(anchorKey); err != nil {
		_ = sealed.Close()
		return nil, nil, nil, fmt.Errorf("install record anchor key: %w", err)
	}

	return sealed.Store, sealed, keyHalves, nil
}

// scrub zeroes a byte slice (best-effort key hygiene for the derived DEK / material copies).
func scrub(b []byte) {
	for i := range b {
		b[i] = 0
	}
}
