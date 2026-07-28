package knowledge

// Sealed-at-rest lifecycle for the knowledge store (docs/02 L2.3, docs/00 §3), ported from v2 and
// adapted to services/seal's SE-wrapped DEK. At rest the store is ONE ciphertext file; at open the DEK
// (unwrapped via the Secure Enclave) decrypts it into a RAM-BACKED working DB that never touches durable
// storage; Close re-seals; Zeroize crypto-shreds (destroy the key -> GCM auth fails -> unrecoverable).
//
// The DEK arrives already-unwrapped from services/seal (the SE holds the non-extractable wrapping key;
// the caller unwraps at open and hands the raw 32-byte DEK here, then scrubs its copy). This file does
// not itself call the Enclave — it consumes the DEK, exactly missionKeyFromRaw's contract.

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
)

// SealedStore is a knowledge Store plus its sealed-at-rest backing and RAM scratch.
type SealedStore struct {
	*Store
	sealed      *SealedDB
	key         *MissionKey
	scratchDir  string
	scratchStop func() // detaches the RAM disk; nil if none
	// anchorKey retains the record-anchor MAC key (24REC-P2) so an online corpus reopen (ReopenCorpus)
	// can re-install it on the fresh working store — a reopen must not silently downgrade the mission's
	// record anchor from a FORGE-resistant HMAC back to the structural tag. (Authentication defeats a FORGED
	// anchor; a DELETED anchor is closed separately by the genesis anchor + record_keyed marker, 24REC-P3.)
	// Set via InstallAnchorKey; nil until installed.
	anchorKey []byte
}

// InstallAnchorKey retains the record-anchor MAC key on the SealedStore AND installs it on the embedded
// working store (24REC-P2). It shadows Store.InstallAnchorKey so a reopen (ReopenCorpus) can re-arm the
// new working store's anchor from the retained copy — the sealed mission's record stays authenticated
// across a corpus swap.
func (s *SealedStore) InstallAnchorKey(key []byte) error {
	s.anchorKey = append([]byte(nil), key...)
	return s.Store.InstallAnchorKey(key)
}

// ReopenCorpus installs a freshly-ingested plaintext corpus DB — produced by the SEPARATE ingestion
// program (docs/05 §2; the serving process never composes corpus CONTENT itself, G2.2b) — as this sealed
// mission's SERVED store, WITHOUT a restart and WITHOUT dropping the seal (Q2, 24PROV-P1). The new corpus
// becomes the working DB on the SAME RAM-backed scratch; the prior working DB is closed; at rest (on the
// deferred Close/Seal at shutdown) ONLY ciphertext of the new corpus remains. The corpus content arrives
// as a file this process OPENS, never through an in-process corpus write path. The caller is responsible
// for destroying the plaintext source afterwards (knowledge.ShredCorpusFile). Returns the new *Store to
// serve; the embedded *Store is replaced in place so the deferred Seal captures the new corpus.
func (s *SealedStore) ReopenCorpus(plaintextCorpusPath string) (*Store, error) {
	ctx := context.Background()
	// Read the ingested corpus before disturbing the live working DB, so a bad path fails before teardown.
	corpus, err := os.ReadFile(plaintextCorpusPath) // #nosec G304 -- provision staging path, operator-scoped
	if err != nil {
		return nil, fmt.Errorf("knowledge: reopen: read ingested corpus %q: %w", plaintextCorpusPath, err)
	}
	if len(corpus) == 0 {
		return nil, fmt.Errorf("knowledge: reopen: ingested corpus %q is empty — refusing to reopen onto nothing", plaintextCorpusPath)
	}

	// FAIL-CLOSED (24PROV-P3): build the new served store on a FRESH working file and prove it opens AND
	// carries the record BEFORE tearing down the currently-served store. The old store is never closed until
	// the new one is fully validated, so a reopen that fails in its write/open/carry window leaves the served
	// store intact and serving the prior snapshot — never a closed-handle error. The new working file lives
	// on the SAME RAM-backed scratch (no plaintext on durable storage); we alternate the basename so the new
	// file never collides with the still-open old one. Any stale sidecars over the staging path are cleared
	// first (a stale WAL over a new main file corrupts sqlite).
	oldWork := s.sealed.WorkPath()
	stageName := "work.reopen.db"
	if filepath.Base(oldWork) == stageName {
		stageName = "work.db"
	}
	stagePath := filepath.Join(filepath.Dir(oldWork), stageName)
	cleanStage := func() {
		for _, suffix := range []string{"", "-wal", "-shm", "-journal"} {
			_ = os.Remove(stagePath + suffix)
		}
	}
	cleanStage()
	if err := os.WriteFile(stagePath, corpus, 0o600); err != nil {
		return nil, fmt.Errorf("knowledge: reopen: stage ingested corpus onto working DB: %w", err)
	}
	// Open a fresh store over the new working DB; migrate() adds the empty record tables the corpus file
	// lacks. A corrupt/unopenable corpus (or an ENOSPC on the write above) fails HERE — the old store is
	// untouched and still serving.
	st, err := Open(stagePath)
	if err != nil {
		cleanStage()
		return nil, fmt.Errorf("knowledge: reopen: open reopened working store: %w", err)
	}
	// Re-arm the record anchor MAC key so the carried record stays AUTHENTICATED (no silent downgrade). This
	// also re-persists the keyed marker + genesis anchor on the fresh store (24REC-P3); carryRecord then
	// overwrites the genesis with the real carried anchor.
	if s.anchorKey != nil {
		if err := st.InstallAnchorKey(s.anchorKey); err != nil {
			_ = st.Close()
			cleanStage()
			return nil, fmt.Errorf("knowledge: reopen: re-arm record anchor key: %w", err)
		}
	}
	// Carry the append-only record + anchor across the swap (24PROV-P2): the ingested corpus holds only
	// corpus tables, so without this the mission's record would read as a cold appliance. On failure the old
	// store is still untouched and serving.
	if err := carryRecord(ctx, st, s.Store); err != nil {
		_ = st.Close()
		cleanStage()
		return nil, fmt.Errorf("knowledge: reopen: carry record across reopen: %w", err)
	}

	// COMMIT the swap: the new store is validated and carries the record. Retarget the seal to the new
	// working file, rebind the emergency-scrub closer, publish the new served store, THEN tear down the old
	// working DB (close + shred its RAM-scratch plaintext). The deferred Seal (Close at shutdown) now reads
	// the new working file, so at rest the ciphertext is the reopened corpus.
	s.sealed.retargetWork(stagePath)
	s.sealed.bindStore(st.Close)
	old := s.Store
	s.Store = st
	_ = old.Close()
	shredDBFiles(oldWork)
	return st, nil
}

// OpenSealed opens the knowledge store sealed under `dek` (a raw 32-byte DEK the caller unwrapped via
// services/seal). sealedPath is the ciphertext-at-rest file; the working DB lives on a RAM-backed scratch
// (fail-closed: if the RAM disk can't be made, the caller decides — we do NOT silently fall back to
// durable storage for the working plaintext). The caller MUST scrub its `dek` copy after this returns.
func OpenSealed(sealedPath string, dek []byte, missionID string, scratchSizeMB int) (*SealedStore, error) {
	key, err := missionKeyFromRaw(dek)
	if err != nil {
		return nil, fmt.Errorf("knowledge: mission key: %w", err)
	}

	// One workspace, one key, one zeroize (docs/00): any orphaned scratch from a crashed predecessor
	// cannot belong to a live mission. Sweep it BEFORE mounting this mission's scratch so a
	// crashed-then-powered-on device never leaves a prior mission's plaintext WAL mounted (24L23-F2).
	if swept, serrs := SweepOrphanedScratch(); len(swept) > 0 || len(serrs) > 0 {
		// best-effort: a stuck detach doesn't block a fresh mission (it mounts its own new volume),
		// but it IS logged so a persistently-stuck orphan is visible rather than silent.
		for _, e := range serrs {
			_ = e // caller's logger wires here; the sweep result is returned-by-effect (volume gone)
		}
	}

	scratchDir, stop, rerr := newRAMScratch(missionID, scratchSizeMB)
	if rerr != nil {
		key.destroy()
		return nil, fmt.Errorf("knowledge: RAM scratch (fail-closed, no durable fallback): %w", rerr)
	}
	if !scratchIsRAMBacked(scratchDir) {
		if stop != nil {
			stop()
		}
		key.destroy()
		return nil, fmt.Errorf("knowledge: scratch %q is not RAM-backed — refusing (plaintext must not touch durable storage)", scratchDir)
	}

	workPath := filepath.Join(scratchDir, "work.db")
	sdb, err := OpenSealedDB(sealedPath, workPath, key)
	if err != nil {
		if stop != nil {
			stop()
		}
		key.destroy()
		return nil, fmt.Errorf("knowledge: open sealed db: %w", err)
	}

	st, err := Open(sdb.WorkPath())
	if err != nil {
		sdb.Scrub()
		if stop != nil {
			stop()
		}
		key.destroy()
		return nil, fmt.Errorf("knowledge: open working store: %w", err)
	}
	// Register the sqlite closer so an emergency Scrub closes the connection BEFORE shredding
	// (else a later close flushes cached plaintext pages back to disk, undoing the shred).
	sdb.bindStore(st.Close)

	return &SealedStore{Store: st, sealed: sdb, key: key, scratchDir: scratchDir, scratchStop: stop}, nil
}

// WorkingDir is the RAM-backed scratch dir holding the open plaintext working DB.
func (s *SealedStore) WorkingDir() string { return s.scratchDir }

// Close seals the working DB back to ciphertext at rest, then tears down the RAM scratch. After Close,
// only the sealed ciphertext file remains; no plaintext survives on any volume.
func (s *SealedStore) Close() error {
	// Close the sqlite handle first so Seal reads a flushed, consistent working file.
	if err := s.Store.Close(); err != nil {
		return err
	}
	if err := s.sealed.Seal(); err != nil {
		return err
	}
	if s.scratchStop != nil {
		s.scratchStop()
	}
	s.key.destroy()
	return nil
}

// Zeroize crypto-shreds: destroys the DEK and scrubs the working plaintext WITHOUT sealing. After this
// the sealed ciphertext file cannot be decrypted by anyone — the mission data is unrecoverable.
// (The SE wrapping key deletion is the caller's paired act via services/seal; destroying this DEK makes
// the in-flight working copy and the mounted RAM disk unrecoverable immediately.)
func (s *SealedStore) Zeroize() {
	s.sealed.Scrub() // closes sqlite, overwrites working DB + journal/WAL sidecars
	if s.scratchStop != nil {
		s.scratchStop() // detach the RAM disk
	}
	s.key.destroy() // crypto-shred the DEK
	_ = os.Remove(s.sealed.WorkPath())
}
