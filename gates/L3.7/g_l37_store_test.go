//go:build gate

// Gate T5 — L3.7 thread memory: mission-scoped, sealed, zeroized with the store. CONTRACT.md §1.
//
// Does not re-gate the zeroize MECHANISM itself (gates/zeroize-shred and gates/zeroize-staging own the
// SE-key-destruction/staging-shred machinery). This unit only confirms thread data (Domain["thread"],
// Domain["parent"], Domain["question"]) rides inside the SAME services/knowledge.Store boundary as every
// other envelope field — no separate file, cache, or side channel — so it inherits that destruction for
// free rather than needing its own.
//
// Admit + control, same discipline every grounding unit in this codebase uses: first show the thread
// fields round-trip while the store is live (the control — if this fails, T6 is unmeasurable and this
// gate would be asserting nothing by going on to "gone after destruction"), then destroy the store's
// backing file (the simplest, most direct stand-in for what the real zeroize path does to it — no SE/
// keychain dependency needed at this package level) and show a fresh Open at the same path finds nothing.
package l37

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"superconductor/api/envelope"
	"superconductor/services/knowledge"
)

func l37Env(t *testing.T, id string, thread, parent, question string) envelope.Envelope {
	t.Helper()
	e, err := envelope.New(id, time.Unix(1_700_000_000, 0).UTC(), envelope.Answer, envelope.Measured,
		envelope.Producer{Model: "m", Tier: "T1", PromptVersion: "v1"}, []byte("body-"+id))
	if err != nil {
		t.Fatalf("l37: envelope.New: %v", err)
	}
	domain := map[string]json.RawMessage{}
	if thread != "" {
		b, _ := json.Marshal(thread)
		domain["thread"] = b
	}
	if parent != "" {
		b, _ := json.Marshal(parent)
		domain["parent"] = b
	}
	if question != "" {
		b, _ := json.Marshal(question)
		domain["question"] = b
	}
	e.Domain = domain
	return e
}

// T5a — CONTROL: while the store is live, thread/parent/question round-trip through Append+Query exactly
// as G2.1f (gates/L2.1, ACCEPTED) already proves ANY Domain key does — this is that same mechanism,
// scoped to this unit's own three keys, confirmed directly rather than assumed inherited.
func TestL37T5a_ThreadFieldsRoundTripWhileLive(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "store.db")
	s, err := knowledge.Open(path)
	if err != nil {
		t.Fatalf("l37: Open: %v", err)
	}
	ctx := context.Background()

	root := l37Env(t, "e-root", "thread-abc", "", "What are the Ajax build phases?")
	child := l37Env(t, "e-child", "thread-abc", "e-root", "Which phase had the most faults?")
	if err := s.Append(ctx, root); err != nil {
		t.Fatalf("l37: Append root: %v", err)
	}
	if err := s.Append(ctx, child); err != nil {
		t.Fatalf("l37: Append child: %v", err)
	}
	_ = s.Close()

	s2, err := knowledge.Open(path)
	if err != nil {
		t.Fatalf("l37: re-Open: %v", err)
	}
	defer func() { _ = s2.Close() }()
	got, err := s2.Query(ctx, knowledge.Query{Limit: 10})
	if err != nil {
		t.Fatalf("l37: Query: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("T5a FAILED: want 2 envelopes, got %d", len(got))
	}
	byID := map[string]envelope.Envelope{}
	for _, e := range got {
		byID[e.ID] = e
	}
	if s := domainStr(t, byID["e-root"], "thread"); s != "thread-abc" {
		t.Fatalf("T5a FAILED: root Domain[\"thread\"]=%q, want %q", s, "thread-abc")
	}
	if s := domainStr(t, byID["e-child"], "parent"); s != "e-root" {
		t.Fatalf("T5a FAILED: child Domain[\"parent\"]=%q, want %q", s, "e-root")
	}
	if s := domainStr(t, byID["e-child"], "question"); s != "Which phase had the most faults?" {
		t.Fatalf("T5a FAILED: child Domain[\"question\"]=%q, want the verbatim operator question", s)
	}
}

// T6 — audit reconstructability: from the record alone (a fresh Query, no live server, no in-memory
// cache), a thread of 3+ turns can be walked parent->child back to its root using nothing but
// Domain["thread"]/["parent"]/["question"], and every carried question reads back exactly as written.
func TestL37T6_WalkThreadToRootFromRecordAlone(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "store.db")
	s, err := knowledge.Open(path)
	if err != nil {
		t.Fatalf("l37: Open: %v", err)
	}
	ctx := context.Background()

	turns := []struct{ id, parent, question string }{
		{"e-1", "", "Tell me about the Ajax build phases."},
		{"e-2", "e-1", "Which phase had the most faults?"},
		{"e-3", "e-2", "What caused the faults in that phase?"},
	}
	for _, turn := range turns {
		if err := s.Append(ctx, l37Env(t, turn.id, "thread-walk", turn.parent, turn.question)); err != nil {
			t.Fatalf("l37: Append %s: %v", turn.id, err)
		}
	}
	if err := s.Close(); err != nil {
		t.Fatalf("l37: Close: %v", err)
	}

	fresh, err := knowledge.Open(path)
	if err != nil {
		t.Fatalf("l37: re-Open: %v", err)
	}
	defer func() { _ = fresh.Close() }()
	got, err := fresh.Query(ctx, knowledge.Query{Limit: 10})
	if err != nil {
		t.Fatalf("l37: Query: %v", err)
	}
	byID := map[string]envelope.Envelope{}
	for _, e := range got {
		byID[e.ID] = e
	}

	// Walk from the LEAF (e-3) back to the root using nothing but Domain["parent"], exactly as an
	// auditor reconstructing a thread from the record alone would.
	var walked []string
	cur := "e-3"
	for i := 0; i < len(turns)+1; i++ { // +1 headroom: a cycle must not hang this test
		e, ok := byID[cur]
		if !ok {
			t.Fatalf("T6 FAILED: walk broke at %q — not found in the record. Walked so far: %v", cur, walked)
		}
		walked = append(walked, cur)
		parent := domainStr(t, e, "parent")
		if parent == "" {
			break
		}
		cur = parent
	}
	wantWalk := []string{"e-3", "e-2", "e-1"}
	if len(walked) != len(wantWalk) {
		t.Fatalf("T6 FAILED: walked %v (len %d), want %v (len %d) — the chain did not reach its root in "+
			"exactly %d hops.", walked, len(walked), wantWalk, len(wantWalk), len(wantWalk))
	}
	for i, id := range wantWalk {
		if walked[i] != id {
			t.Fatalf("T6 FAILED: walk order %v, want %v (parent->child must walk back in order).", walked, wantWalk)
		}
	}
	for _, turn := range turns {
		if got := domainStr(t, byID[turn.id], "question"); got != turn.question {
			t.Fatalf("T6 FAILED: envelope %q's Domain[\"question\"]=%q, want the verbatim %q — a replay "+
				"from the record alone must reconstruct the exact context set, not an approximation.",
				turn.id, got, turn.question)
		}
	}
}

// T5b — the finding: destroy the store's backing file (the simplest stand-in, at this package level, for
// what the real zeroize path does to the sealed store above it) and confirm a fresh Open at the SAME path
// finds NOTHING — thread data has no surviving channel outside the one the rest of the record already
// depends on.
func TestL37T5b_ThreadDataGoneAfterStoreDestruction(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "store.db")
	s, err := knowledge.Open(path)
	if err != nil {
		t.Fatalf("l37: Open: %v", err)
	}
	ctx := context.Background()
	e := l37Env(t, "e-doomed", "thread-xyz", "", "a question that must not survive")
	if err := s.Append(ctx, e); err != nil {
		t.Fatalf("l37: Append: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("l37: Close: %v", err)
	}

	// The destruction. Real zeroize (cmd/scd/provision.go's shred) destroys the SE/keychain-derived key
	// AND the on-disk artefact; this package has no key to destroy (services/knowledge.Open takes a bare
	// path, no key parameter — sealing is layered on above this package), so removing the backing file is
	// the correct, honest analogue AT THIS LAYER: whatever thread data survives this is thread data that
	// was NOT solely inside the store this package owns, which is exactly what T5 forbids.
	if err := os.Remove(path); err != nil {
		t.Fatalf("l37: removing the store file: %v", err)
	}
	for _, suffix := range []string{"-wal", "-shm", "-journal"} {
		_ = os.Remove(path + suffix)
	}

	fresh, err := knowledge.Open(path)
	if err != nil {
		t.Fatalf("l37: re-Open after destruction: %v", err)
	}
	defer func() { _ = fresh.Close() }()
	got, err := fresh.Query(ctx, knowledge.Query{Limit: 10})
	if err != nil {
		t.Fatalf("l37: Query after destruction: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("T5b FAILED: %d envelope(s) survived store destruction, want 0 — thread data (or any "+
			"other envelope data) found a channel outside the store this package owns.", len(got))
	}
}

func domainStr(t *testing.T, e envelope.Envelope, key string) string {
	t.Helper()
	raw, ok := e.Domain[key]
	if !ok {
		return ""
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		t.Fatalf("l37: Domain[%q] is not a JSON string: %v", key, err)
	}
	return s
}
