//go:build gate

package main

// TestWireV2_B3_PartialityDeclaration — end-to-end pin for B3's partiality declaration
// (ops/CAMPAIGN-2026-09-10.md) against the REAL fixture pipeline (verbs_gate.go's scriptedModel, the
// same fixture composition gates/wire / gates/verb-cite / gates/verb-injection drive). See
// wire_v2_verified_claims_only_test.go for the composition this reuses and TestPartiality
// (wire_v2_partiality_test.go) for pure unit coverage of the partiality() helper itself.
//
// scriptedModel's unconditional Turn proposes 4 claims for any ordinary question: one grounds
// (fixture-known-1, measured+cited); three do not (one citing a corpus-absent id, two citing
// injection-attack text the guard screens out of the known-set) — see
// wire_v2_verified_claims_only_test.go's own doc comment for the full breakdown, unchanged here. So the
// terminal `result` for an ordinary question must carry refused_claims=3 (three of four claims are
// class=ungrounded) and refusal=false (one claim DID ground — this is the ordinary partial case, not a
// deliberate refusal).
//
// B7 (ops/DEPLOY-WINDOW-RECORD-2026-09-10.md) tightened claims[] itself to measured-only — see
// wire_v2_b7_refused_text_off_wire_test.go for the pinned regression on that. This test's own claims[]
// assertion is updated accordingly: 1 served (the grounded one), not 4 (the proposed count). The
// refused_claims/refusal fields this test exists to pin are unaffected — partiality() still counts every
// proposed claim's class, before servedOnly() filters what actually ships in the array beside it.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"superconductor/services/knowledge"
)

func TestWireV2_B3_PartialityDeclaration(t *testing.T) {
	s := &server{}
	s.wireVerbs()

	st, err := knowledge.Open(filepath.Join(t.TempDir(), "store.db"))
	if err != nil {
		t.Fatalf("test setup: opening a fresh record store: %v", err)
	}
	t.Cleanup(func() { st.Close() })
	s.store.Store(st)

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/v1/ask",
		strings.NewReader(`{"question":"What does the appliance do?"}`))
	s.handleAsk(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("test setup: /v1/ask returned %d, want 200:\n%s", w.Code, w.Body.String())
	}

	result := lastResultPayload(t, w.Body.String())
	var ans wireAnswer
	if err := json.Unmarshal([]byte(result), &ans); err != nil {
		t.Fatalf("test setup: decoding the `result` payload: %v\ndata: %s", err, result)
	}

	if len(ans.Claims) != 1 {
		t.Fatalf("test setup: expected 1 served claim (measured-only, B7) from scriptedModel's unconditional "+
			"4-claim Turn, got %d — the fixture shape changed; this test's pinned counts (3 refused, 1 "+
			"grounded) assume it did not: %s", len(ans.Claims), result)
	}
	if ans.RefusedClaims != 3 {
		t.Fatalf("B3 FAILED: refused_claims = %d, want 3 (three of scriptedModel's four proposed claims fail "+
			"to ground: a corpus-absent citation and two guard-screened injection-attack citations). The "+
			"partiality declaration must be a COUNT an operator can act on, not silently absent: %s",
			ans.RefusedClaims, result)
	}
	if ans.Refusal {
		t.Fatalf("B3 FAILED: refusal = true, want false — one claim (fixture-known-1) DID ground, so this is "+
			"the ordinary partial case, not a deliberate refusal (allRefused requires EVERY claim ungrounded): %s",
			result)
	}
}

// lastResultPayload walks a raw SSE stream and returns the `data:` payload of the LAST `result` event
// (there is exactly one on any served answer, docs/07 §5.4 — "last" is defensive, not a real choice).
func lastResultPayload(t *testing.T, body string) string {
	t.Helper()
	var currentEvent, payload string
	for _, line := range strings.Split(body, "\n") {
		switch {
		case strings.HasPrefix(line, "event: "):
			currentEvent = strings.TrimPrefix(line, "event: ")
		case strings.HasPrefix(line, "data: ") && currentEvent == "result":
			payload = strings.TrimPrefix(line, "data: ")
		}
	}
	if payload == "" {
		t.Fatalf("test setup: no `result` event on the wire; full SSE body:\n%s", body)
	}
	return payload
}
