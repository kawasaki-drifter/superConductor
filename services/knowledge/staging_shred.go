package knowledge

// The crypto-shred's FOURTH half: the PROVISIONING STAGING DIRECTORY (OPEN-FINDINGS 24STAGE-P1 HIGH,
// 24STAGE-P2 MED; gates/zeroize-staging/CONTRACT.md, authored before this file existed).
//
// 24ZERO-P3 finished with a crypto-shred that is a complete and correct composition over THREE halves. The
// prover then asked a different question — is three all of them? `cmd/scd/provision_ingest.go` os.Renames
// the ingested corpus onto <staging>/corpus.db, which is mission plaintext on DURABLE storage. No half
// named it, nothing at boot swept it, and `cryptoshred.Shred` answered <nil> over a canary that was still
// readable at the staging path. THIS IS NOT A BROKEN HALF; IT IS A MISSING ONE — and the distinction is
// the whole finding, because every one of 24ZERO-P3's thirteen mutants perturbs a half that EXISTS, and a
// missing half is not a mutable line.
//
// It lives in services/knowledge (which everything can import) rather than in cmd/scd (which nothing can)
// for the reason CONTRACT.md §2 gives: the two-unit seam — cmd/scd owning the staging lifecycle and
// services/knowledge owning the shred — was compared by nothing, and that is the second reason the finding
// survived five reviewer rounds.

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"superconductor/core/cryptoshred"
)

// stagingArtefacts lists every non-directory entry under dir, deepest-first order not required. It is the
// ONE traversal used by BOTH the destruction (ShredStagingDir) and the observation (stagingPlaintextGone),
// on the same principle dbWorkingSet applies to the sidecars one file over: an artefact can never be
// shredded but not looked for, or looked for but not shredded.
//
// IT ENUMERATES THE DIRECTORY RATHER THAN A LIST OF NAMES, and that is the point of this unit rather than
// an implementation convenience. The finding is that a contract enumerating N things to destroy was short
// by one; a shred that walks `corpus.db`, `corpus.db.staging` and their sidecars by name is the same defect
// one level down, short by whatever the next filename turns out to be. gates/L2.3's G-L23e states the
// discipline: do not reason about where the plaintext might be — search for it. So the extension of
// "mission plaintext under the staging dir" is taken to be the extension of "the staging dir".
//
// A dir that does not exist yields no artefacts and no error: nothing is there, which is the question being
// asked. A dir that cannot be READ is an error, because "I could not look" is never "it is gone".
func stagingArtefacts(dir string) ([]string, error) {
	if dir == "" {
		return nil, nil
	}
	if _, err := os.Lstat(dir); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("staging dir %q: cannot tell what is in it: %w", dir, err)
	}

	var found []string
	var unreadable []error
	// filepath.Walk, not one ReadDir: a subdirectory is as durable as the top level, and an artefact moved
	// into one is exactly the rename-instead-of-destroy that a name list cannot catch.
	werr := filepath.Walk(dir, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			// A directory we cannot descend into may hold mission plaintext. Recorded, never skipped
			// silently — this is the branch where an absence would be inferred from a failure to look.
			unreadable = append(unreadable, fmt.Errorf("%s: cannot be examined for mission plaintext: %w", p, err))
			return nil
		}
		if info == nil || info.IsDir() {
			return nil
		}
		found = append(found, p)
		return nil
	})
	if werr != nil {
		unreadable = append(unreadable, fmt.Errorf("walking staging dir %q: %w", dir, werr))
	}
	if len(unreadable) > 0 {
		// The artefacts found so far are returned ALONGSIDE the error: a caller destroying them is better
		// off for having the partial list, and ShredStagingDir attempts them before it refuses.
		return found, errors.Join(unreadable...)
	}
	return found, nil
}

// ShredStagingDir destroys every mission-plaintext artefact under the provisioning staging directory: the
// promoted corpus (<staging>/corpus.db, os.Rename'd there by provision_ingest.go), any partially-written
// temp corpus the separate ingestion program left behind, and EVERY sqlite sidecar of each — the measured
// survivor of the bare `_ = os.Remove(tmpPath)` was corpus.db.staging-wal, 1330792 bytes, canary_hits=476,
// mode -rw-r--r--, with the mission's paragraphs recoverable by `strings`.
//
// Destruction is shredFile's — overwrite, then unlink — not a bare os.Remove, which names no sidecar,
// performs no overwrite, and leaves the bytes on the medium until something else happens to write over
// them. That is 24STAGE-P2 in one character.
//
// ITS ERROR IS NEVER DISCARDED: it names every path that was still there afterwards, and it returns nil IF
// AND ONLY IF nothing carrying mission content remains anywhere under dir. A dir that does not exist is
// nil; a dir that cannot be read is an error.
//
// EVERY artefact is attempted, including the ones after a failure — the same rule shredDBFiles applies to
// the sidecars and core/cryptoshred applies to the halves, for the same reason: an artefact that cannot be
// unlinked is not a reason to leave the one beside it readable, and the refusal cannot name every survivor
// unless every path was tried. Half a shred reported honestly beats no shred reported honestly.
func ShredStagingDir(dir string) error {
	// Gather BEFORE destroying: removing entries from a directory that filepath.Walk is mid-read of is a
	// race with the readdir buffer, and the traversal is also the thing this function must not get wrong.
	artefacts, lookErr := stagingArtefacts(dir)

	var survivors []error
	for _, p := range artefacts {
		if err := shredFile(p); err != nil {
			survivors = append(survivors, err)
		}
	}
	if lookErr != nil {
		survivors = append(survivors, lookErr)
	}
	return errors.Join(survivors...)
}

// stagingPlaintextGone reports whether ANYTHING remains under dir. It is the fourth half's INDEPENDENT
// observation (gates/zeroize-staging/CONTRACT.md §3): it must not consult, cache or be derived from
// whatever the destruction returned, and it must be able to DISAGREE with it — which is why it re-walks the
// filesystem rather than being handed a result. "Destroy returned nil" is precisely the evidence
// 24ZERO-P2/P3 exist to stop accepting, and it is what the pass-37 measurement caught: Shred returned
// <nil>, Survived was empty, and the canary was still readable.
//
// It reports (false, nil) for something still present, and a non-nil error when it cannot tell — which is
// never "it is gone". It never returns (true, err). This is the direction in which being wrong is
// unrecoverable: a confirm boundary that answers {"zeroized":true} because it could not look is worse than
// one that answers nothing.
func stagingPlaintextGone(dir string) (bool, error) {
	present, err := stagingArtefacts(dir)
	if err != nil {
		return false, err // "I cannot tell" is never "it is gone"
	}
	if len(present) > 0 {
		return false, nil
	}
	return true, nil
}

// StagingHalf returns the provisioning staging directory as the crypto-shred's FOURTH half, alongside the
// Secure-Enclave wrapping key, the wrapped-DEK blob (24ZERO-P2) and the mission's working plaintext
// (24ZERO-P3, SealedStore.ShredHalf).
//
// WHY IT IS A HALF AT ALL. The promoted staging corpus is mission plaintext on DURABLE storage, and it has
// no destroyer anywhere else in the product on the paths that matter: all six of ReopenCorpus's fail-closed
// exits sit upstream of the only ShredCorpusFile call, so an operator who gets a 500 keeps a decrypted
// corpus on the disk; process death between the promote and the reopen leaves it with no destroyer at all;
// and docs/00 §3 says "one zeroize renders the whole workspace unrecoverable". A zeroize that does not
// reach it makes that sentence false.
//
// The reopen's own destroy-on-every-exit obligation (ReopenCorpus) closes the window BETWEEN the promote
// and the reopen; this half is what makes the ZEROIZE whole. Both, or the finding is only half closed —
// CONTRACT.md §2, recorded there so the decision stays contestable.
func StagingHalf(dir string) cryptoshred.Half {
	return cryptoshred.Half{
		// Verbatim and operator-facing: this is what an operator reads in the 500 body when this half
		// survives, and it is the only thing telling them WHICH copy of their mission is still on the box.
		// "provisioned staging corpus" and "working plaintext" have different remedies.
		Name:    "provisioned staging corpus",
		Destroy: func() error { return ShredStagingDir(dir) },
		Gone:    func() (bool, error) { return stagingPlaintextGone(dir) },
	}
}
