package main

import (
	"crypto/ed25519"
	"encoding/json"
	"log"
	"net/http"

	"superconductor/core/auth"
)

// operatorOpAccessReq is the wire shape of a signed operator OP-ACCESS grant (24OPACC-P1). Identical scheme
// to the zeroize grant, but domain-separated: gate MUST be "op-access" (a Zeroize grant can never engage
// op-access — S.4). The operator's device signs auth.SigningInput(grant) with the SE-held ed25519 private
// key; the box holds the public half (-op-pubkey-file) and verifies.
type operatorOpAccessReq struct {
	Gate    string `json:"gate"`
	Payload []byte `json:"payload"`
	Nonce   []byte `json:"nonce"`
	Sig     []byte `json:"sig"`
}

// handleOperatorOpAccess is the RUNTIME op-access trigger (24OPACC-P1). POST engages op-access ONLY IF the
// grant is for the OpAccess gate AND its signature verifies (gate-match AND verify — services/operator). A
// wrong-gate (e.g. Zeroize) / unsigned / invalid grant is refused and op-access stays OFF. Engagement is
// logged (who via the pubkey-bound grant, when via the log). GET reports the current engaged state (the
// UI's "guardrail withheld vs model declined" distinction rests on the operator knowing the mode).
//
// When no operator shell is armed (no -op-pubkey-file), it answers 501 — the honest "no trigger" state.
func (s *server) handleOperatorOpAccess(w http.ResponseWriter, r *http.Request) {
	if s.opShell == nil {
		http.Error(w, "operator op-access not armed (no operator key)", http.StatusNotImplemented)
		return
	}
	switch r.Method {
	case http.MethodGet:
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]bool{"engaged": s.opShell.OpAccessEngaged()})
		return
	case http.MethodPost:
		var req operatorOpAccessReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "malformed request", http.StatusBadRequest)
			return
		}
		if len(req.Sig) != ed25519.SignatureSize {
			http.Error(w, "invalid signature", http.StatusUnauthorized)
			return
		}
		grant := auth.Grant{Gate: auth.Gate(req.Gate), Payload: req.Payload, Nonce: req.Nonce}
		// The shell enforces gate-match AND verify. A refusal (wrong gate, bad signature) is a 401 — the
		// grant did not authorise engaging op-access; the mode stays OFF.
		if err := s.opShell.EngageOpAccess(grant, req.Sig); err != nil {
			http.Error(w, "operator grant refused: "+err.Error(), http.StatusUnauthorized)
			return
		}
		log.Printf("scd: OPERATOR OP-ACCESS ENGAGED — content refusals + output redaction lifted for a cleared operator; integrity controls (injection, tier isolation, grounding, transmit-confirm) remain ON (24OPACC-P1, docs/01 §6)")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"engaged":true}` + "\n"))
		return
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
}
