//go:build gate && darwin

// G-SEDEF (SE-custody-as-default, the decision). The promotion: a signed bundle claiming the keychain
// entitlement, with no explicit flag, must default to Secure-Enclave custody — NOT PBKDF2. A dev binary
// defaults to PBKDF2; unreadable signing info fails toward PBKDF2 (never assumes signed → never risks the
// SIGKILL); explicit flags are honoured. The security-critical case is the first: a signed bundle must not
// silently ship the software interim.
package se_custody_default

import (
	"testing"

	"superconductor/services/seal"
)

func TestGSEDEF_SignedBundleDefaultsToSE(t *testing.T) {
	if se, _ := seal.ChooseSECustody(false, false, true, nil); !se {
		t.Fatal("a signed bundle (claims entitlement), flag unset, must DEFAULT to SE custody — not PBKDF2")
	}
	if se, _ := seal.ChooseSECustody(false, false, false, nil); se {
		t.Fatal("a dev binary (no entitlement), flag unset, must default to PBKDF2")
	}
	if se, _ := seal.ChooseSECustody(false, false, false, seal.ErrSigningInfoUnreadable); se {
		t.Fatal("unreadable signing info must default to PBKDF2 — never assume signed")
	}
	if se, _ := seal.ChooseSECustody(true, true, false, nil); !se {
		t.Fatal("explicit -se-custody must force SE even when the self-check sees no claim")
	}
	if se, _ := seal.ChooseSECustody(true, false, true, nil); se {
		t.Fatal("explicit -se-custody=false must force PBKDF2 even on a signed bundle (a loud, explicit override)")
	}
}
