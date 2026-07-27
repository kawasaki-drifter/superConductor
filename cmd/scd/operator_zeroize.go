package main

import (
	"crypto/ed25519"
	"encoding/json"
	"log"
	"net/http"

	"superconductor/core/auth"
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

	// The shell enforces gate-match AND verify. A refusal (wrong gate, bad signature) is a 401 — the
	// operator's grant did not authorise this act; NOTHING was shredded.
	if err := s.opShell.Zeroize(grant, req.Sig); err != nil {
		http.Error(w, "operator grant refused: "+err.Error(), http.StatusUnauthorized)
		return
	}

	// Authorised + shredded. The mission key is destroyed; the sealed store cannot be reopened.
	log.Printf("scd: OPERATOR ZEROIZE executed — mission crypto-shredded (24ZERO-P1)")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"zeroized":true}` + "\n"))
}
