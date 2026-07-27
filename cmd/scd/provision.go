package main

import (
	"crypto/pbkdf2"
	"crypto/sha256"
	"fmt"
	"os"

	"superconductor/services/knowledge"
)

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
const provisionScratchMB = 256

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
func provisionSealedStore(sealedPath, keyFile, missionID string) (*knowledge.Store, *knowledge.SealedStore, error) {
	material, err := os.ReadFile(keyFile) // #nosec G304 -- operator-supplied path by flag
	if err != nil {
		return nil, nil, fmt.Errorf("read mission key material %q: %w", keyFile, err)
	}
	defer scrub(material)

	dek, err := deriveMissionDEK(material, missionID)
	if err != nil {
		return nil, nil, err
	}
	defer scrub(dek)

	sealed, err := knowledge.OpenSealed(sealedPath, dek, missionID, provisionScratchMB)
	if err != nil {
		return nil, nil, fmt.Errorf("open sealed store (fail-closed, no unsealed fallback): %w", err)
	}

	// Upgrade the record anchor from structural to AUTHENTICATED under the same mission key (24REC-P2):
	// now a DDL attacker who rewrites the anchor cannot forge its MAC.
	anchorKey, err := deriveMissionDEK(material, "anchor:"+missionID)
	if err != nil {
		_ = sealed.Close()
		return nil, nil, fmt.Errorf("derive anchor MAC key: %w", err)
	}
	defer scrub(anchorKey)
	sealed.InstallAnchorKey(anchorKey)

	return sealed.Store, sealed, nil
}

// scrub zeroes a byte slice (best-effort key hygiene for the derived DEK / material copies).
func scrub(b []byte) {
	for i := range b {
		b[i] = 0
	}
}
