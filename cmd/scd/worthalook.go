package main

import (
	"encoding/json"
	"net/http"
	"time"

	"superconductor/api/envelope"
	"superconductor/api/grounding"
	"superconductor/services/agent"
	"superconductor/services/knowledge"
)

// worthALookCap bounds the top-K the operator sees (docs/01 §2.4: Rank orders all; the presentation cut is
// L5.2's concern). A quiet list is a SHORT list — a long scroll is its own kind of noise.
const worthALookCap = 20

// walRow is the wire shape of one "worth a look" entry (docs/02 L5.2). Each carries WHY it surfaced —
// never a bare id list (a reason-less entry is a Tier-3 alarm wearing a Tier-2 badge, docs/01 §2.4).
//
// DocID (R3-1, gates/worthalook-resolve) is the document the row's record is actually ABOUT — resolved
// from a surviving citation, never invented — so the UI can open the real document instead of falling
// back to an unfiltered Library. Omitted (empty) whenever the record has nothing to point at: an
// ungrounded/refused answer or a Computation record. See resolveWorthALookDocID.
type walRow struct {
	ID    string `json:"id"`
	Kind  string `json:"kind"`
	Class string `json:"class"`
	Why   string `json:"why"`
	DocID string `json:"doc_id,omitempty"`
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
			// Rank ALL candidates deterministically, then take the presentation cap BEFORE resolving any
			// doc_id — only the rows actually served need a citation resolved.
			surfaced := agent.Rank(time.Now(), entries)
			if len(surfaced) > worthALookCap {
				surfaced = surfaced[:worthALookCap]
			}
			// Resolve doc_id with a TARGETED lookup of exactly the chunk ids these rows cite — never a
			// corpus-wide bulk scan (24WALR-P3: a bulk scan capped at MaxLimit silently drops any citation
			// whose chunk id sorts past the cap once the corpus exceeds it). The SAME live corpus
			// /v1/library reads, queried THIS request — never a cached or ask-time snapshot. R3-1: a
			// doc_id must resolve in the current corpus or it is not served at all (a document later
			// removed from the corpus must not leave a dangling id behind).
			var wantChunks []string
			for _, sf := range surfaced {
				wantChunks = append(wantChunks, measuredCitationChunkIDs(sf.Entry)...)
			}
			docIDByChunk, derr := st.DocIDsForChunks(r.Context(), wantChunks)
			if derr != nil {
				docIDByChunk = map[string]string{}
			}
			for _, sf := range surfaced {
				rows = append(rows, walRow{
					ID:    sf.Entry.ID,
					Kind:  string(sf.Entry.Kind),
					Class: string(sf.Entry.Class),
					Why:   sf.Why,
					DocID: resolveWorthALookDocID(sf.Entry, docIDByChunk),
				})
			}
		}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(rows)
}

// measuredClaims returns e's own claims whose CLASS (not the envelope's) is Measured — the only claims
// that have a surviving citation worth resolving. Only an Answer/Report envelope has claims at all; a
// Computation envelope's Body is raw output bytes, and json.Unmarshal failing on it is exactly that case,
// handled the same honest way as "no claims": nil, not an error anyone needs to see.
//
// Gating per CLAIM, not on the envelope's own e.Class (G-WALR-c, REVIEW-r199): e.Class is the lattice
// MEET over every claim (grounding.Derive) — one downgraded sibling claim anywhere drags the whole
// envelope below Measured even when another claim is genuinely Measured with a citation that resolves.
// Checking e.Class first would make that sibling's downgrade hide this claim's own resolvable citation,
// exactly the defect R3-1-LIVE found live.
func measuredClaims(e envelope.Envelope) []grounding.Claim {
	if e.Kind != envelope.Answer && e.Kind != envelope.Report {
		return nil
	}
	var claims []grounding.Claim
	if err := json.Unmarshal(e.Body, &claims); err != nil {
		return nil
	}
	var out []grounding.Claim
	for _, c := range claims {
		if c.Class == envelope.Measured {
			out = append(out, c)
		}
	}
	return out
}

// measuredCitationChunkIDs lists every chunk id a Measured claim of e cites — the exact, and only, set of
// ids a doc_id resolution for e could ever need, so a caller can look them up with a TARGETED query
// (knowledge.Store.DocIDsForChunks) instead of a corpus-wide bulk scan (24WALR-P3).
func measuredCitationChunkIDs(e envelope.Envelope) []string {
	var ids []string
	for _, c := range measuredClaims(e) {
		ids = append(ids, c.Citations...)
	}
	return ids
}

// resolveWorthALookDocID resolves the document a record is actually about, from its own surviving
// citations, never a guess (R3-1). Only a Measured (Answer/Report) envelope has anything to point at —
// Ungrounded, Refused and Computed records carry no citation at all, and this returns "" for all of
// them, honestly. The first citation (in claim/citation order) that resolves against docIDByChunk wins; a
// citation to a chunk docIDByChunk has nothing for (no longer in the corpus, or simply not looked up) is
// skipped rather than served stale (a resolver that fabricates or serves a stale id is exactly what
// G-WALR-b's anti-vacuousness arm catches). docIDByChunk is expected to come from a lookup scoped to
// (at least) this envelope's own measuredCitationChunkIDs — see handleWorthALook.
func resolveWorthALookDocID(e envelope.Envelope, docIDByChunk map[string]string) string {
	for _, c := range measuredClaims(e) {
		for _, chunkID := range c.Citations {
			if docID := docIDByChunk[chunkID]; docID != "" {
				return docID
			}
		}
	}
	return ""
}
