package knowledge

// THE MISSION COMMITMENT — the artefact that makes "a mission was sealed at this path" a fact the box
// holds, rather than an inference it draws from the presence of the very file an attacker just removed.
//
// OPEN-FINDINGS 24SPILL-P24, gated by gates/seal-absence. THE DEFECT, measured by the prover (pass 95 §1)
// and reproduced to the byte by G-ABS-a: a real keyed mission with three authenticated record rows, sealed
// to 57372 bytes of ciphertext, then ONE unlink by a writer holding no mission key, no DEK, no SQL access
// and no decryption — and the reopen returned openErr=<nil> rows=0 verifyErr=<nil>. OpenSealedDB's
// fs.ErrNotExist arm read "the ciphertext is not there" as "there is no mission here", Open migrated an
// empty schema, InstallAnchorKey minted a fresh genesis anchor and record_keyed marker, and attestRecord
// published the result as clean. docs/00 §3 says a tampered or ABSENT sealed store REFUSES, never degrades
// to open; store.go's schema comment discharged 24REC-P3's whole DROP-recursion onto that same branch. The
// recursion did not terminate there — it exited the filesystem one level up.
//
// WHY THE DISCRIMINATOR HAS TO BE ON THE DISK. gates/seal-absence's G-ABS-a and G-ABS-c call the IDENTICAL
// four-argument OpenSealed and demand opposite answers: a virgin path must provision, a path whose mission
// was sealed and then removed must refuse. Nothing in the arguments differs, so nothing in the arguments
// can decide it. The finding's own arm (b) names this shape: "PBKDF2 mode has no companion artefact and so
// no discriminator at all — needs a mission marker beside the store."
//
// WHY IT IS PUBLISHED AT Seal AND NOT AT OPEN, which is the whole of the non-bricking half. cmd/scd's
// provision publishes the wrapped-DEK blob at first provision and the sealed store appears only at the
// first Seal — a WHOLE SESSION later. A commitment written when the mission opens would make every box
// interrupted during its first mission refuse its next boot, and docs/00 §5 is "no terminal, ever". That
// over-correction is the one the reviewer measured and declined to freeze (REVIEW-r62 §3): the box that
// has never completed a seal has nothing to have lost.
//
// WHY IT IS AUTHENTICATED RATHER THAN A TOUCHED FILE. Sealing a fixed sentinel under the mission key costs
// one GCM operation and buys a property a bare marker does not have: the commitment cannot be FORGED. A
// writer who has never held the mission key cannot manufacture one that opens, so "a mission was sealed
// here" is a statement only a key-holder has ever been able to make. It buys NOTHING against deletion, and
// that is stated here rather than implied — see the residual below.
//
// THE RESIDUAL, NAMED (gates/seal-absence/CONTRACT.md §5, and the reviewer's H-r62-2). A writer who can
// delete the sealed store can generally delete a companion beside it. This artefact does not close the
// recursion's next level; it closes the level docs/00 §3 and store.go both already claimed was closed. The
// difference it makes is not "unforgeable and undeletable" — it is that the silent case is gone: the box
// either reopens the mission, or refuses and says why. What it can no longer do is come up clean.

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"superconductor/core/artefact"
)

// commitmentSentinel is what the commitment artefact carries in the clear before it is sealed. It is a
// fixed string and it is deliberately NOT mission content: the artefact's whole job is to be READ at a
// moment when the mission's own ciphertext is gone, so anything it carried about the mission would be
// mission plaintext living outside the seal. What must survive is the FACT, and the fact is one bit.
const commitmentSentinel = "superconductor: a mission has been sealed at this path (24SPILL-P24)"

// commitmentSuffix names the artefact beside the sealed store. `.mission` rather than `.seal` so it is not
// read as a second copy of the ciphertext, and beside the store rather than under it because the sealed
// store is one file (docs/01 §7) and this must be readable when that file is not there at all.
const commitmentSuffix = ".mission"

// commitmentPathFor is the one expression naming the artefact. One expression and not two copies of a
// concatenation: 24ZERO-P2 was a DESTROY and an OBSERVATION keyed by two spellings of the same string, and
// this file has a publish and a read in exactly that relationship.
func commitmentPathFor(sealedPath string) string { return sealedPath + commitmentSuffix }

// publishSealCommitment records that a mission has been sealed at sealedPath. Called from Seal AFTER the
// ciphertext has landed, so the commitment never outruns the thing it is a commitment to.
//
// It is REWRITTEN on every seal rather than written once. The alternative — create-if-absent — makes the
// artefact's age a fact nobody maintains, and it would leave a commitment published by a previous mission
// key standing over a re-provisioned path, which is the one state this file's reader cannot interpret.
//
// The write is temp-then-rename in the SAME directory. rename and not link (which is what core/dekblob
// chose, for the opposite reason): dekblob must NEVER replace an existing blob, and this must ALWAYS
// replace the previous commitment, so the primitive that refuses in the kernel is the wrong one here. What
// matters is the same in both: the name never points at a half-written artefact, because a torn commitment
// is unopenable and an unopenable commitment refuses the next boot.
func publishSealCommitment(sealedPath string, key *MissionKey) error {
	ct, err := Encrypt(key, []byte(commitmentSentinel))
	if err != nil {
		return fmt.Errorf("knowledge: seal commitment: %w", err)
	}
	path := commitmentPathFor(sealedPath)
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, filepath.Base(path)+".tmp-*")
	if err != nil {
		return fmt.Errorf("knowledge: seal commitment: create temporary beside %s: %w", path, err)
	}
	tmpName := tmp.Name()
	// On EVERY path including the successful one, where the rename has already consumed the name: a
	// leftover temp is a second commitment artefact under a name nothing reads and nothing removes.
	defer func() { _ = os.Remove(tmpName) }()

	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("knowledge: seal commitment: chmod temporary for %s: %w", path, err)
	}
	if _, err := tmp.Write(ct); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("knowledge: seal commitment: write temporary for %s: %w", path, err)
	}
	// Sync before the rename publishes the name, for core/dekblob's reason one artefact over: reversed, a
	// power loss between them yields a NAMED commitment with no content, and a commitment that cannot be
	// opened is a box that will not boot.
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("knowledge: seal commitment: sync temporary for %s: %w", path, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("knowledge: seal commitment: close temporary for %s: %w", path, err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("knowledge: seal commitment: publish %s: %w", path, err)
	}
	if d, derr := os.Open(dir); derr == nil {
		_ = d.Sync()
		_ = d.Close()
	}
	return nil
}

// missionWasSealedHere answers the question OpenSealedDB has to answer before it may treat a missing
// sealed store as a first provision: HAS a mission ever been sealed at this path?
//
// (false, nil) — POSITIVE EVIDENCE OF ABSENCE, and the only answer that permits a cold open. Every other
// outcome is a non-nil error, including "I could not tell", for core/dekblob's reason in the direction
// where being wrong destroys an audit trail: "I could not look" is not "there is nothing there".
//
// Absence is decided by os.Lstat and never by what reading through the entry yields (24PROV-P5,
// gates/provision-dek/CONTRACT.md §3 row 6). os.ReadFile follows a symlink and reports the TARGET's
// ENOENT, which is byte-for-byte the answer an empty directory gives — so a dangling symlink planted at
// the commitment path would read as "no mission was ever sealed here" and hand the whole finding straight
// back, one indirection along.
func missionWasSealedHere(sealedPath string, key *MissionKey) (bool, error) {
	path := commitmentPathFor(sealedPath)

	if _, lerr := os.Lstat(path); lerr != nil {
		if !errors.Is(lerr, fs.ErrNotExist) {
			return false, fmt.Errorf("knowledge: the mission commitment at %q could not be examined (%v), so "+
				"whether a mission was ever sealed at %q is UNKNOWN — and only positive evidence that none was "+
				"may open this path as a cold appliance (24SPILL-P24)", path, lerr, sealedPath)
		}
		// Both halves absent: no ciphertext, and no record that there ever was any. A genuinely new box.
		return false, nil
	}

	// BOUNDED BEFORE IT IS ATTEMPTED (gates/bounded-read/CONTRACT.md §1, BR-3): this is a boot-path read of
	// a file at a directory the finding's own attacker is assumed to be able to write. A commitment is a
	// nonce plus a sealed sentinel — a couple of hundred bytes — and nothing about this read was ever
	// unbounded on purpose.
	ct, rerr := artefact.ReadWhole(path, artefact.ControlFileMax)
	if rerr != nil {
		return false, fmt.Errorf("knowledge: there IS a mission commitment entry at %q and it could not be "+
			"read through (%v) — a permission, an I/O fault, or a link that resolves to nothing. Refusing: an "+
			"entry that demonstrably exists is never an absence, and reading it as one would open %q as a cold "+
			"appliance over a mission that may have been sealed here (24SPILL-P24)", path, rerr, sealedPath)
	}

	pt, derr := Decrypt(key, ct)
	if derr != nil {
		return false, fmt.Errorf("knowledge: the mission commitment at %q does not open under this mission's "+
			"key (%v). It was either sealed under a different mission, or it was tampered with. Either way it "+
			"is not evidence that %q is a virgin path, and docs/00 §3's rule for a tampered artefact is the "+
			"same as for an absent one — refuse, never degrade to open (24SPILL-P24)", path, derr, sealedPath)
	}
	if !bytes.Equal(pt, []byte(commitmentSentinel)) {
		return false, fmt.Errorf("knowledge: the mission commitment at %q opened under this mission's key but "+
			"does not carry this appliance's sentinel — refusing rather than guessing what it is (24SPILL-P24)",
			path)
	}
	return true, nil
}

// absentStoreRefusal is what OpenSealedDB returns when the sealed store is gone and the commitment says a
// mission was sealed at that path. It is a function so the one sentence an operator reads on the worst
// morning of a deployment is written once, next to the reasoning, and not inline in a switch arm.
//
// IT NAMES THE RECOVERY ROUTE. gates/seal-absence/CONTRACT.md §6 makes that an obligation on the REPORT,
// and a refusal that leaves the operator with a box that will not start and no sentence telling them what
// to do is how a fail-closed becomes a brick — main.go's own attestRecord comment settled the identical
// fork with "an operator whose box will not start cannot be told why it will not start". This refusal is
// on the boot path and therefore cannot avoid stopping the boot; what it CAN do is be legible when it does.
func absentStoreRefusal(sealedPath string) error {
	return fmt.Errorf("knowledge: sealed store %q is ABSENT, and the mission commitment at %q says a mission "+
		"WAS sealed at this path. REFUSING to open it as a cold appliance.\n"+
		"docs/00 §3: \"a tampered or ABSENT sealed store refuses, never degrades to open\", and \"the only "+
		"wipe is operator-initiated zeroize behind the confirm boundary — no automatic trigger\". Opening "+
		"here would migrate a fresh empty schema, mint a new genesis record anchor, and attest the result as "+
		"clean — so the box would report never-fired having fired, and no operator could tell \"this box never "+
		"ran\" from \"this box ran and someone removed the evidence\" (OPEN-FINDINGS 24SPILL-P24).\n"+
		"WHAT THIS MEANS: the sealed store was removed by something that was not this appliance. The mission's "+
		"corpus and its authenticated record are gone and this refusal does not recover them — nothing can; "+
		"what it recovers is the TRUTH that they existed.\n"+
		"RECOVERY: this is the state docs/02 L5.6's recovery shell exists for (Repair / Restart / Zeroize, "+
		"always alive, no terminal). L5.6 is Track B and not built, so today the route is an operator action "+
		"at the box: to start a NEW mission at this path, remove %q as well — the two artefacts are the "+
		"mission, and removing only one is what this refusal is reporting.",
		sealedPath, commitmentPathFor(sealedPath), commitmentPathFor(sealedPath))
}
