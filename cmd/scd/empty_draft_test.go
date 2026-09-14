package main

import (
	"errors"
	"testing"

	"superconductor/api/grounding"
)

// A4 (ops/CAMPAIGN-2026-09-10.md): "detect zero-claim drafts; one bounded pre-trust-path retry; else
// refusal semantics — never silent." draftOrRefuseEmptyDraft's control flow is tested in isolation here,
// against a fake draftAttempt, so these tests exercise the bound/fallback logic itself rather than a real
// model — agent.Model/agent.NewLoop are untouched by A4 and need no fixture to test this.

func TestDraftOrRefuseEmptyDraft_FirstAttemptNonEmpty_NoRetry(t *testing.T) {
	calls := 0
	attempt := func() ([]proposedClaim, error) {
		calls++
		return []proposedClaim{{Text: "a real claim"}}, nil
	}
	claims, refused, err := draftOrRefuseEmptyDraft(attempt)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if refused {
		t.Fatal("a non-empty first draft must not be reported as a refusal")
	}
	if len(claims) != 1 || claims[0].Text != "a real claim" {
		t.Fatalf("expected the real claim passed through unchanged, got %+v", claims)
	}
	if calls != 1 {
		t.Fatalf("a non-empty first attempt must not retry — expected exactly 1 call, got %d", calls)
	}
}

func TestDraftOrRefuseEmptyDraft_FirstAttemptErrors_PropagatesImmediately(t *testing.T) {
	calls := 0
	wantErr := errors.New("boom")
	attempt := func() ([]proposedClaim, error) {
		calls++
		return nil, wantErr
	}
	_, refused, err := draftOrRefuseEmptyDraft(attempt)
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected the first attempt's own error propagated unchanged, got %v", err)
	}
	if refused {
		t.Fatal("an error is a hard failure, not a refusal — must not be reported as refused")
	}
	if calls != 1 {
		t.Fatalf("an error on the first attempt must not retry — expected exactly 1 call, got %d", calls)
	}
}

func TestDraftOrRefuseEmptyDraft_EmptyThenNonEmpty_RetryRecovers(t *testing.T) {
	calls := 0
	attempt := func() ([]proposedClaim, error) {
		calls++
		if calls == 1 {
			return nil, nil // zero-claim draft
		}
		return []proposedClaim{{Text: "recovered on retry"}}, nil
	}
	claims, refused, err := draftOrRefuseEmptyDraft(attempt)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if refused {
		t.Fatal("a retry that recovers real claims must not be reported as a refusal")
	}
	if len(claims) != 1 || claims[0].Text != "recovered on retry" {
		t.Fatalf("expected the retried claim passed through, got %+v", claims)
	}
	if calls != 2 {
		t.Fatalf("expected exactly 2 calls (one retry), got %d", calls)
	}
}

func TestDraftOrRefuseEmptyDraft_EmptyThenErrors_PropagatesRetryError(t *testing.T) {
	calls := 0
	wantErr := errors.New("retry boom")
	attempt := func() ([]proposedClaim, error) {
		calls++
		if calls == 1 {
			return nil, nil
		}
		return nil, wantErr
	}
	_, refused, err := draftOrRefuseEmptyDraft(attempt)
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected the retry's own error propagated unchanged, got %v", err)
	}
	if refused {
		t.Fatal("an error on retry is a hard failure, not a refusal — must not be reported as refused")
	}
	if calls != 2 {
		t.Fatalf("expected exactly 2 calls, got %d", calls)
	}
}

func TestDraftOrRefuseEmptyDraft_BothEmpty_RefusalServedNeverSilent(t *testing.T) {
	calls := 0
	attempt := func() ([]proposedClaim, error) {
		calls++
		return nil, nil // zero-claim draft, both times
	}
	claims, refused, err := draftOrRefuseEmptyDraft(attempt)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !refused {
		t.Fatal("two consecutive zero-claim drafts must be reported as a refusal")
	}
	if len(claims) != 1 {
		t.Fatalf("A4's own bar is 'never silent' — the fallback claim slice must carry exactly one "+
			"non-empty claim, got %d", len(claims))
	}
	if claims[0].Text != emptyDraftRefusalText {
		t.Fatalf("expected the fixed refusal text %q, got %q", emptyDraftRefusalText, claims[0].Text)
	}
	// THE BOUND: never more than two attempts, however many times a caller might otherwise be tempted to
	// loop — A4's own directive is "one bounded pre-trust-path retry", not an unbounded one.
	if calls != 2 {
		t.Fatalf("expected exactly 2 calls (bounded at one retry, never more), got %d", calls)
	}
}

// TestEmptyDraftRefusalText_NeverBacksAnyChunk is the cross-package correctness check: emptyDraftRefusalText
// must actually trip api/grounding's own in-band-refusal recognition (claimContentFloor, checked before any
// Entailer call), so the two packages cannot silently drift apart — a future edit to either the exact string
// here or api/grounding's inBandRefusalPhrases list breaks this test immediately, rather than only showing
// up as a live class=measured answer for a claim that is supposed to be a deliberate refusal.
func TestEmptyDraftRefusalText_NeverBacksAnyChunk(t *testing.T) {
	arbitraryChunks := []string{
		"Some arbitrary chunk text that could match almost anything a claim might assert.",
		"",
		"The system drafted no claim for this question.", // even a verbatim echo must not back it
	}
	for _, chunk := range arbitraryChunks {
		if grounding.ChunkBacksClaim(chunk, emptyDraftRefusalText) {
			t.Fatalf("emptyDraftRefusalText must never be judged as backed by any chunk — "+
				"claimContentFloor must reject it before any entailment call is even reached, "+
				"so this exact string must be present, normalized, in grounding's own "+
				"inBandRefusalPhrases list. chunk=%q claim=%q", chunk, emptyDraftRefusalText)
		}
	}
}
