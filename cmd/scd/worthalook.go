package main

import (
	"encoding/json"
	"net/http"
	"time"

	"superconductor/services/agent"
	"superconductor/services/knowledge"
)

// worthALookCap bounds the top-K the operator sees (docs/01 §2.4: Rank orders all; the presentation cut is
// L5.2's concern). A quiet list is a SHORT list — a long scroll is its own kind of noise.
const worthALookCap = 20

// walRow is the wire shape of one "worth a look" entry (docs/02 L5.2). Each carries WHY it surfaced —
// never a bare id list (a reason-less entry is a Tier-3 alarm wearing a Tier-2 badge, docs/01 §2.4).
type walRow struct {
	ID    string `json:"id"`
	Kind  string `json:"kind"`
	Class string `json:"class"`
	Why   string `json:"why"`
}

// handleWorthALook serves the Tier-2 "worth a look" list (docs/01 §2.4, docs/02 L3.5/L5.2). It is PULLED,
// never pushed: a GET reads the record, ranks it by DETERMINISTIC salience (agent.Rank — recency-primary,
// ID tie-break, each entry reasoned), and returns the top-K. The list has no push/interrupt channel; reading
// it is the only way its contents surface. An empty record serves [] (never null, never a fabricated entry).
func (s *server) handleWorthALook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "worth-a-look is pull-only (GET)", http.StatusMethodNotAllowed)
		return
	}
	rows := []walRow{} // non-nil → an empty record serves `[]`, not `null`
	// MISSION-ONLY (self-knowledge corpus arc, step 2): "worth a look" ranks the append-only RECORD,
	// which is mission-scoped (docs/00 §3). The self-knowledge store has no record of its own.
	if st := s.store.Load(); st != nil {
		entries, err := st.Query(r.Context(), knowledge.Query{Limit: knowledge.MaxLimit})
		if err == nil {
			// Rank ALL candidates deterministically, then take the presentation cap.
			surfaced := agent.Rank(time.Now(), entries)
			for i, sf := range surfaced {
				if i >= worthALookCap {
					break
				}
				rows = append(rows, walRow{
					ID:    sf.Entry.ID,
					Kind:  string(sf.Entry.Kind),
					Class: string(sf.Entry.Class),
					Why:   sf.Why,
				})
			}
		}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(rows)
}
