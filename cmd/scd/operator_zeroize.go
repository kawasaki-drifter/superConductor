package main

import (
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"superconductor/core/auth"
	"superconductor/core/cryptoshred"
	"superconductor/services/operator"
)

// operatorZeroizeReq is the wire shape of a signed operator zeroize grant (24ZERO-P1). The operator's
// device signs auth.SigningInput(grant) with the SE-held ed25519 private key; the box holds the public
// half (-op-pubkey-file) and verifies. gate/payload/nonce reconstruct the exact auth.Grant that was signed.
type operatorZeroizeReq struct {
	Gate    string `json:"gate"`
	Payload []byte `json:"payload"`
	Nonce   []byte `json:"nonce"`
	Sig     []byte `json:"sig"`
}

// handleOperatorZeroize is the RUNTIME zeroize trigger (24ZERO-P1). It routes a signed operator grant to
// the operator shell, which fires the crypto-shred ONLY IF the grant is for the Zeroize gate AND its
// signature verifies (gate-match AND verify — services/operator). A wrong-gate/unsigned/invalid grant is
// refused and NOTHING is shredded. When no operator shell is armed (no pubkey, or a cold unsealed box),
// it answers 501 — the honest "no trigger" state, never a silent success.
func (s *server) handleOperatorZeroize(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.opShell == nil {
		// No armed trigger: no operator pubkey, or a cold box with nothing to shred.
		http.Error(w, "operator zeroize not armed (no operator key / no sealed mission)", http.StatusNotImplemented)
		return
	}
	var req operatorZeroizeReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "malformed request", http.StatusBadRequest)
		return
	}
	if len(req.Sig) != ed25519.SignatureSize {
		// A wrong-sized signature can never verify; refuse legibly (not a 500).
		http.Error(w, "invalid signature", http.StatusUnauthorized)
		return
	}
	grant := auth.Grant{Gate: auth.Gate(req.Gate), Payload: req.Payload, Nonce: req.Nonce}

	// The shell enforces gate-match AND verify, and then returns the SHRED's own error. Those are two
	// different failures and they were mapped to one status (OPEN-FINDINGS 24ZERO-P2,
	// gates/zeroize-shred/CONTRACT.md §3): every error became `401 operator grant refused`, which at the
	// confirm boundary tells an operator their SIGNATURE was rejected when the truth is that the shred
	// did not complete and their mission is still recoverable. That is the wrong sentence at the worst
	// moment — the operator retries the signing device while the box they are about to lose keeps the
	// mission.
	if err := s.opShell.Zeroize(grant, req.Sig); err != nil {
		switch {
		case errors.Is(err, auth.ErrBadSignature):
			// The grant did not authorise this act. NOTHING was shredded, and that is the honest 401:
			// auth.Verify and the shell's gate-match both refuse with this one sentinel and nothing else.
			http.Error(w, "operator grant refused: "+err.Error(), http.StatusUnauthorized)
		case errors.Is(err, operator.ErrNothingToShred):
			// A cold box with no armed effect. The authorisation was valid; there was nothing sealed to
			// destroy. It keeps its own meaning and is not a partial shred.
			http.Error(w, err.Error(), http.StatusNotImplemented)
		default:
			// AUTHORISED, AND THE SHRED DID NOT COMPLETE. 500, naming the halves that survived, and
			// never `{"zeroized":true}`. The names are what tell the operator what is still recoverable:
			// a destroyed key with a surviving blob is a shredded mission with litter; a surviving key
			// is a mission that is still there.
			msg := "operator grant ACCEPTED, but the crypto-shred did NOT complete — the mission may " +
				"still be recoverable: " + err.Error()
			if survived := cryptoshred.Survived(err); len(survived) > 0 {
				msg += "\nsurviving: " + strings.Join(survived, ", ")
			}
			log.Printf("scd: OPERATOR ZEROIZE AUTHORISED BUT INCOMPLETE (24ZERO-P2) — surviving halves: %v", cryptoshred.Survived(err))
			http.Error(w, msg, http.StatusInternalServerError)
		}
		return
	}

	// Authorised + shredded. The mission key is destroyed; the sealed store cannot be reopened.
	log.Printf("scd: OPERATOR ZEROIZE executed — mission crypto-shredded (24ZERO-P1)")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"zeroized":true}` + "\n"))
}
