//go:build gate

// Gate L2.1/C8 — the core's Kind set gains `code` (L3.9, surface/code, 2026-10-11).
// gates/L2.1/CONTRACT.md change log 2026-10-11 · gates/L3.9/CONTRACT.md §C8.
//
// This file is additive: it does not touch g21_envelope_test.go's existing cases (G2.1's own frozen
// gates, unmoved). It proves the amendment is ADDITIVE — a new accept case — and NOT a widening of the
// unknown-Kind refusal, by re-running the existing reject case (an arbitrary pack string, "detection")
// alongside the new accept case in the same test, so a mutant that widened `known()` to accept any
// string would redden here even if it never touched g21_envelope_test.go.
package l21

import (
	"testing"
	"time"

	"superconductor/api/envelope"
)

// G2.1h — Code joins the closed set; an unrelated unknown Kind still does not.
func TestG21h_CodeKindAcceptedUnknownKindStillRefused(t *testing.T) {
	now := time.Now()
	producer := envelope.Producer{Model: "gpt-oss:20b", Tier: "T1", PromptVersion: "code@1"}

	if _, err := envelope.New("c1", now, envelope.Code, envelope.Inferred, producer, []byte("body")); err != nil {
		t.Fatalf("G2.1h FAILED: envelope.New refused the new core Kind `code` paired with `inferred`: %v", err)
	}

	if _, err := envelope.New("c2", now, envelope.Kind("detection"), envelope.Measured, producer, nil); err == nil {
		t.Fatal("G2.1h FAILED: envelope.New accepted an UNKNOWN pack Kind (\"detection\") — the `code` " +
			"amendment widened known() past the core's closed set instead of adding one member to it.")
	}
}
