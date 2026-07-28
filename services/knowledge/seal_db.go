package knowledge

import (
	"crypto/rand"
	"fmt"
	"io"
	"os"
)

// shredFile overwrites a file's bytes with random data (and fsyncs) BEFORE unlinking it, so
// removing the decrypted working DB doesn't leave the mission's plaintext recoverable on disk —
// the fix for the "a temp file defeats the crypto" gap: a bare os.Remove unlinks but the bytes
// survive until overwritten. Best-effort: on SSDs (wear-levelling, journaling, copy-on-write)
// a single-pass overwrite is NOT a forensic guarantee — the working DB SHOULD sit on a RAM-backed
// / tmpfs scratch dir so it never touches durable storage at all; this shred is the backstop for
// when it does. (SE-grade custody is Phase 10.)
func shredFile(path string) {
	f, err := os.OpenFile(path, os.O_WRONLY, 0) // #nosec G304 -- our own working path
	if err != nil {
		_ = os.Remove(path)
		return
	}
	if fi, statErr := f.Stat(); statErr == nil && fi.Size() > 0 {
		buf := make([]byte, fi.Size())
		_, _ = io.ReadFull(rand.Reader, buf)
		_, _ = f.WriteAt(buf, 0)
		_ = f.Sync()
	}
	_ = f.Close()
	_ = os.Remove(path)
}

// ShredCorpusFile overwrites-then-removes a sqlite corpus DB and its plaintext sidecars. It is the
// exported form of shredDBFiles for a caller OUTSIDE this package that must destroy a plaintext corpus
// file it is done with — specifically the SEALED online-reopen path (Q2, 24PROV-P1): once the ingested
// plaintext staging corpus has been sealed into the mission's at-rest store, the staging plaintext must
// not survive on durable storage (docs/00 §3). Best-effort, like every shred here (see shredFile).
func ShredCorpusFile(path string) { shredDBFiles(path) }

// shredDBFiles shreds the sqlite DB file AND its plaintext sidecars. sqlite writes pages to a
// rollback journal (`-journal`) or WAL (`-wal`/`-shm`), so shredding only the main file leaves
// recoverable plaintext in the sidecar — the crypto-shred hole this closes. Each is best-effort and
// silently skipped if absent (shredFile handles a missing file).
func shredDBFiles(path string) {
	shredFile(path)
	for _, suffix := range []string{"-journal", "-wal", "-shm"} {
		shredFile(path + suffix)
	}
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
	shredDBFiles(s.workPath) // overwrite-then-remove main DB + journal/WAL sidecars: no plaintext left
	return nil
}

// Scrub SHREDS the working plaintext without sealing — used by emergency zeroize, where we destroy
// rather than persist. It CLOSES the sqlite connection first (so a later close can't flush cached
// plaintext back after the shred), then overwrites the main DB AND its journal/WAL sidecars before
// unlinking, so the crypto-shred of the key isn't undone by a recoverable plaintext temp file.
func (s *SealedDB) Scrub() {
	if s.closeDB != nil {
		_ = s.closeDB()
	}
	shredDBFiles(s.workPath)
}
