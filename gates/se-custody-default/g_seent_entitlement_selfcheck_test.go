//go:build gate && darwin && cgo

// G-SEENT (SE-custody-as-default, the primitive). Promoting SE custody to the shipped default rests on a
// SAFE self-check: does this binary's signature claim the keychain-access-group entitlement, read from our
// OWN signing info WITHOUT touching the keychain (a keychain request from a mis-provisioned/expired bundle
// is the AMFI SIGKILL — the silent brick). This gate proves the check READS signing info (never errors out
// on a normally-signed binary) and does NOT over-claim: this unsigned test binary must read as NOT claimed.
// Over-claiming would treat an unentitled binary as entitled; failing to read would brick the decision.
package se_custody_default

import (
	"errors"
	"testing"

	"superconductor/services/seal"
)

func TestGSEENT_UnsignedReadsAsNotClaimed(t *testing.T) {
	claims, err := seal.ClaimsKeychainEntitlement()
	if err != nil && errors.Is(err, seal.ErrSigningInfoUnreadable) {
		t.Fatalf("self-check could not read this binary's own signing info: %v", err)
	}
	if claims {
		t.Fatal("an unsigned test binary must NOT be reported as claiming the keychain-access-group entitlement")
	}
}
