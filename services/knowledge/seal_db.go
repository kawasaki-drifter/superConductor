package knowledge

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
)

// dbSidecars are the plaintext files sqlite writes BESIDE the main database. They are not incidental:
// the write-ahead log holds committed mission content that has not been checkpointed into the main file,
// so `-wal` is not debris beside the plaintext, it IS the plaintext. The prover's canary was in
// work.db-wal — 103032 bytes, read out of a live mission — with the main DB already gone
// (OPEN-FINDINGS 24ZERO-P3 / 24SBOX-P1).
//
// ONE list, used by BOTH the destruction (shredDBFiles) and the observation (WorkingPlaintextGone), so a
// sidecar can never be shredded but not looked for, or looked for but not shredded.
var dbSidecars = []string{"-wal", "-shm", "-journal"}

// dbWorkingSet is the main path followed by every sidecar sqlite may have written beside it.
func dbWorkingSet(path string) []string {
	out := make([]string, 0, len(dbSidecars)+1)
	out = append(out, path)
	for _, suffix := range dbSidecars {
		out = append(out, path+suffix)
	}
	return out
}

// shredFile overwrites a file's bytes with random data (and fsyncs) BEFORE unlinking it, so
// removing the decrypted working DB doesn't leave the mission's plaintext recoverable on disk —
// the fix for the "a temp file defeats the crypto" gap: a bare os.Remove unlinks but the bytes
// survive until overwritten. The overwrite is best-effort on the MEDIUM: on SSDs (wear-levelling,
// journaling, copy-on-write) a single pass is NOT a forensic guarantee — the working DB SHOULD sit on a
// RAM-backed / tmpfs scratch dir so it never touches durable storage at all; this shred is the backstop
// for when it does.
//
// WHAT IS NOT BEST-EFFORT ANY MORE IS THE REPORT (OPEN-FINDINGS 24ZERO-P3). This returned nothing, so
// every failure on it was invisible by construction: the discipline 24ZERO-P2 installed is "its error is
// never discarded" and a function with no error to discard cannot be caught by a rule about discarded
// errors. Measured: over a non-writable file in a non-unlinkable directory this returned, and the file
// AND its -wal survived byte-identical with the mission canary in them, all the way out to
// /v1/operator/zeroize answering 200 {"zeroized":true}.
//
// THE ORACLE IS THE FILESYSTEM AFTERWARDS, NEVER THE CALLS ABOVE. Neither the overwrite's error nor the
// unlink's decides the verdict — os.Lstat does. A Remove that reports EACCES having actually removed the
// entry is a failure report about a file that is gone, and the caller's question is about the file.
func shredFile(path string) error {
	var causes []error

	f, err := os.OpenFile(path, os.O_WRONLY, 0) // #nosec G304 -- our own working path
	switch {
	case err == nil:
		if fi, statErr := f.Stat(); statErr != nil {
			causes = append(causes, fmt.Errorf("could not size it before the overwrite: %w", statErr))
		} else if fi.Size() > 0 {
			buf := make([]byte, fi.Size())
			if _, rerr := io.ReadFull(rand.Reader, buf); rerr != nil {
				causes = append(causes, fmt.Errorf("could not read random bytes for the overwrite: %w", rerr))
			} else if _, werr := f.WriteAt(buf, 0); werr != nil {
				causes = append(causes, fmt.Errorf("the overwrite failed: %w", werr))
			} else if serr := f.Sync(); serr != nil {
				causes = append(causes, fmt.Errorf("the overwrite could not be flushed: %w", serr))
			}
		}
		if cerr := f.Close(); cerr != nil {
			causes = append(causes, fmt.Errorf("closing it after the overwrite failed: %w", cerr))
		}
	case errors.Is(err, fs.ErrNotExist):
		// Nothing here. Absent is the outcome this function exists to produce, so it is not a failure —
		// but it is not TAKEN ON TRUST either: the Lstat below is what decides.
	default:
		causes = append(causes, fmt.Errorf("could not open it to overwrite the plaintext: %w", err))
	}

	if rerr := os.Remove(path); rerr != nil && !errors.Is(rerr, fs.ErrNotExist) {
		causes = append(causes, fmt.Errorf("could not unlink it: %w", rerr))
	}

	// os.Lstat, not os.Stat: what has to be gone is the DIRECTORY ENTRY, and a dangling symlink left by a
	// partial removal is not an absence (the same distinction gates/provision-dek row 6 turns on).
	if _, serr := os.Lstat(path); serr != nil {
		if errors.Is(serr, fs.ErrNotExist) {
			return nil // observed absent: whatever the attempts above said, the plaintext is not there
		}
		return fmt.Errorf("%s: it cannot be confirmed gone: %w", path, errors.Join(append(causes, serr)...))
	}
	return fmt.Errorf("%s IS STILL THERE after the shred: %w", path,
		errors.Join(append(causes, errors.New("the plaintext survived the destruction"))...))
}

// ShredCorpusFile overwrites-then-removes a sqlite corpus DB and its plaintext sidecars. It is the
// exported form of shredDBFiles for a caller OUTSIDE this package that must destroy a plaintext corpus
// file it is done with — specifically the SEALED online-reopen path (Q2, 24PROV-P1): once the ingested
// plaintext staging corpus has been sealed into the mission's at-rest store, the staging plaintext must
// not survive on durable storage (docs/00 §3).
//
// Its error is never discarded: it names every path that was still there afterwards. It returns nil IF
// AND ONLY IF nothing remains at path or at any of its sidecars
// (gates/zeroize-plaintext/CONTRACT.md §3).
func ShredCorpusFile(path string) error { return shredDBFiles(path) }

// shredDBFiles shreds the sqlite DB file AND its plaintext sidecars. sqlite writes pages to a
// rollback journal (`-journal`) or WAL (`-wal`/`-shm`), so shredding only the main file leaves
// recoverable plaintext in the sidecar — the crypto-shred hole this closes. A file that is absent is
// silently skipped (shredFile handles a missing file); a file that could not be destroyed is NOT.
//
// EVERY path is attempted, including the ones after a failure, and only then is the report assembled —
// the same rule core/cryptoshred applies to the halves one layer up, for the same reason: a WAL that
// cannot be unlinked is not a reason to leave the -shm sitting beside it, and the refusal cannot name
// every survivor unless every path was tried.
func shredDBFiles(path string) error {
	var survivors []error
	for _, p := range dbWorkingSet(path) {
		if err := shredFile(p); err != nil {
			survivors = append(survivors, err)
		}
	}
	return errors.Join(survivors...)
}

// WorkingPlaintextGone reports whether ANYTHING remains at workPath or at any of its sqlite sidecars.
// It is an INDEPENDENT observation (gates/zeroize-plaintext/CONTRACT.md §3, Forbidden #2): it must not
// consult, cache or be derived from whatever the destruction returned, and it must be able to DISAGREE
// with it. That is why it re-reads the filesystem rather than being handed a result — "Scrub returned"
// is precisely the evidence 24ZERO-P3 is about no longer accepting.
//
// It reports (false, nil) for something still present, and a non-nil error when it cannot tell — which is
// never "it is gone". It never returns (true, err). This is the direction in which being wrong is
// unrecoverable: a confirm boundary that answers {"zeroized":true} because it could not look is worse
// than one that answers nothing.
func WorkingPlaintextGone(workPath string) (bool, error) {
	var unknown []error
	var present []string
	for _, p := range dbWorkingSet(workPath) {
		// os.Lstat for the same reason shredFile uses it: absence is a property of the directory entry.
		if _, err := os.Lstat(p); err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			unknown = append(unknown, fmt.Errorf("%s: cannot tell whether the plaintext is still there: %w", p, err))
			continue
		}
		present = append(present, p)
	}
	if len(unknown) > 0 {
		return false, errors.Join(unknown...) // "I cannot tell" is never "it is gone"
	}
	if len(present) > 0 {
		return false, nil
	}
	return true, nil
}

// SealedDB backs a sqlite database with a file that is ENCRYPTED AT REST under the
// per-mission key (crypto-shred, architecture §6). sqlite must read plaintext to
// query, so while a mission is active the DB is a working plaintext file; Seal
// re-encrypts it to the sealed file and scrubs the working copy, so at rest ONLY
// ciphertext remains. Zeroize destroys the key, making the sealed file unrecoverable
// — the real mission data, not a stand-in, is what becomes ciphertext.
type SealedDB struct {
	sealedPath string
	workPath   string
	key        *MissionKey
	// closeDB closes the sqlite connection over the working file, set when a store is opened on it.
	// Scrub calls it FIRST: shredding while sqlite is still open lets the eventual close flush cached
	// plaintext pages back to disk, undoing the shred. Close the handle, then overwrite the files.
	closeDB func() error
}

// bindStore registers the sqlite closer so an emergency Scrub closes the connection before shredding.
func (s *SealedDB) bindStore(closeDB func() error) { s.closeDB = closeDB }

// OpenSealedDB prepares a working DB from an encrypted sealed file. If the sealed file
// exists it is decrypted to the working path (GCM auth fails for the wrong/destroyed
// key — so a zeroized mission cannot be reopened). If not, a fresh working DB is used.
func OpenSealedDB(sealedPath, workPath string, key *MissionKey) (*SealedDB, error) {
	s := &SealedDB{sealedPath: sealedPath, workPath: workPath, key: key}
	ct, err := os.ReadFile(sealedPath) // #nosec G304 -- loadout-configured path
	switch {
	case err == nil:
		pt, derr := Decrypt(key, ct)
		if derr != nil {
			return nil, fmt.Errorf("cannot decrypt sealed store (wrong or destroyed key): %w", derr)
		}
		if werr := os.WriteFile(workPath, pt, 0o600); werr != nil {
			return nil, werr
		}
	case os.IsNotExist(err):
		_ = os.Remove(workPath) // no stale plaintext
	default:
		return nil, err
	}
	return s, nil
}

// WorkPath is where the sqlite store opens (the decrypted working DB).
func (s *SealedDB) WorkPath() string { return s.workPath }

// retargetWork repoints the working-DB path this SealedDB seals at rest. An online corpus reopen
// (SealedStore.ReopenCorpus, Q2/24PROV-P3) builds the new served store on a FRESH working file so a failed
// reopen never tears down the old one; once that new file becomes the served store the deferred Seal must
// capture IT, not the now-shredded old path. Both paths live on the same RAM-backed scratch.
func (s *SealedDB) retargetWork(newPath string) { s.workPath = newPath }

// Seal encrypts the working DB to the sealed file and scrubs the working plaintext, so
// only ciphertext is left at rest. Call after the sqlite connection is closed.
func (s *SealedDB) Seal() error {
	pt, err := os.ReadFile(s.workPath) // #nosec G304 -- our own working path
	if err != nil {
		return err
	}
	ct, err := Encrypt(s.key, pt)
	if err != nil {
		return err
	}
	if err := os.WriteFile(s.sealedPath, ct, 0o600); err != nil {
		return err
	}
	// Overwrite-then-remove main DB + journal/WAL sidecars: no plaintext left. Its failure is REPORTED —
	// a Seal that wrote the ciphertext and left the plaintext beside it has not sealed anything
	// (docs/00 §3), and this call returning nothing was half of 24ZERO-P3.
	if err := shredDBFiles(s.workPath); err != nil {
		return fmt.Errorf("sealed at rest, but the working plaintext survived the seal: %w", err)
	}
	return nil
}

// Scrub SHREDS the working plaintext without sealing — used by emergency zeroize, where we destroy
// rather than persist. It CLOSES the sqlite connection first (so a later close can't flush cached
// plaintext back after the shred), then overwrites the main DB AND its journal/WAL sidecars before
// unlinking, so the crypto-shred of the key isn't undone by a recoverable plaintext temp file.
//
// Its error is never discarded and it names what survived (gates/zeroize-plaintext/CONTRACT.md §3). The
// CLOSE is part of that report and not a separate concern: shredding while sqlite still holds the handle
// lets the eventual close flush cached plaintext pages back over the shredded file, which is the whole
// reason the close is here — so a close that failed is a plaintext-survival condition, not a tidiness one.
func (s *SealedDB) Scrub() error {
	var problems []error
	if s.closeDB != nil {
		if err := s.closeDB(); err != nil {
			problems = append(problems, fmt.Errorf(
				"the sqlite connection over the working plaintext could not be closed before the shred "+
					"(a later close can flush cached plaintext pages back over it): %w", err))
		}
	}
	if err := shredDBFiles(s.workPath); err != nil {
		problems = append(problems, err)
	}
	return errors.Join(problems...)
}
