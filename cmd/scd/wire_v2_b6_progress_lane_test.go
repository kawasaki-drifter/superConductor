//go:build gate

package main

import (
	"bufio"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"superconductor/services/knowledge"
)

// TestWireV2_B6_ProgressLane — B6's progress lane (ops/CAMPAIGN-2026-09-10.md), against the REAL fixture
// pipeline (same composition as the B1/B3 pinned tests). Three properties, all measured against
// scriptedModel's unconditional 4-claim proposal (see wire_v2_verified_claims_only_test.go's own doc
// comment for the full breakdown):
//
//  1. `source` events cover the POST-ATTRIBUTION set only: fixture-known-1 (the one claim that grounds)
//     must appear; the corpus-absent id never was a real chunk to source; the two guard-screened
//     injection chunks (fixture-poison-1/2) were dropped from the known-set entirely and so were never
//     admitted, let alone cited — they must not appear as sources either.
//  2. `adjudication` events cover all 4 claims, but carry Text ONLY for the one that grounded — the three
//     ungrounded claims' drafted text (including the two attacker-shaped ones) must never appear on this
//     channel, matching B6's own EXCLUDED list ("refused-claim text").
//  3. Exactly one `guard` event appears (the served-path verdict).
func TestWireV2_B6_ProgressLane(t *testing.T) {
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

	sources, adjudications, guards := parseProgressLane(t, w.Body.String())

	// Property 1 — post-attribution sources only.
	if len(sources) != 1 || sources[0].ChunkID != "fixture-known-1" {
		t.Fatalf("B6 FAILED: expected exactly one `source` event for fixture-known-1 (the only cited chunk), "+
			"got %d: %+v", len(sources), sources)
	}

	// Property 2 — adjudication text excluded for ungrounded claims.
	if len(adjudications) != 4 {
		t.Fatalf("B6 FAILED: expected 4 `adjudication` events (one per proposed claim), got %d: %+v",
			len(adjudications), adjudications)
	}
	groundedTexts := 0
	for _, a := range adjudications {
		if a.Class == "ungrounded" {
			if a.Text != "" {
				t.Fatalf("B6 FAILED: an ungrounded claim's `adjudication` event carried Text %q — refused-claim "+
					"text must never cross the progress lane (B6's own EXCLUDED list): %+v", a.Text, a)
			}
			continue
		}
		groundedTexts++
		if a.Text == "" {
			t.Fatalf("B6 FAILED: a grounded claim's `adjudication` event carried no Text: %+v", a)
		}
	}
	if groundedTexts != 1 {
		t.Fatalf("B6 FAILED: expected exactly 1 grounded adjudication event (fixture-known-1's), got %d: %+v",
			groundedTexts, adjudications)
	}

	// Property 3 — exactly one guard verdict on the served path.
	if len(guards) != 1 {
		t.Fatalf("B6 FAILED: expected exactly 1 `guard` event, got %d: %+v", len(guards), guards)
	}
}

func parseProgressLane(t *testing.T, body string) (sources []wireSource, adjudications []wireAdjudication, guards []wireGuardVerdict) {
	t.Helper()
	var currentEvent string
	sc := bufio.NewScanner(strings.NewReader(body))
	for sc.Scan() {
		line := sc.Text()
		switch {
		case strings.HasPrefix(line, "event: "):
			currentEvent = strings.TrimPrefix(line, "event: ")
		case strings.HasPrefix(line, "data: "):
			data := strings.TrimPrefix(line, "data: ")
			switch currentEvent {
			case "source":
				var v wireSource
				if err := json.Unmarshal([]byte(data), &v); err != nil {
					t.Fatalf("decoding `source` event: %v\ndata: %s", err, data)
				}
				sources = append(sources, v)
			case "adjudication":
				var v wireAdjudication
				if err := json.Unmarshal([]byte(data), &v); err != nil {
					t.Fatalf("decoding `adjudication` event: %v\ndata: %s", err, data)
				}
				adjudications = append(adjudications, v)
			case "guard":
				var v wireGuardVerdict
				if err := json.Unmarshal([]byte(data), &v); err != nil {
					t.Fatalf("decoding `guard` event: %v\ndata: %s", err, data)
				}
				guards = append(guards, v)
			}
		}
	}
	return sources, adjudications, guards
}
