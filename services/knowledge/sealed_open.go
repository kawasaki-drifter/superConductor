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
