package main

// Self-knowledge corpus arc, step 2 acceptance: "Zeroize must be checked explicitly. Prove by test
// that crypto-shred destroys the mission store and the self-knowledge store still answers."

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"superconductor/core/cryptoshred"
	"superconductor/services/knowledge"
)

// TestSelfKnowledgeStoreSurvivesMissionZeroize proves the two-store split's whole reason to exist
// (docs/00 §6): a crypto-shred aimed at the mission's staging half destroys THAT store, and a
// self-knowledge store opened from a SEPARATE path — never named in the shred's half list, exactly
// as cmd/scd/main.go composes shredHalves today — keeps serving. main.go never adds s.selfStore (or
// anything derived from it) to shredHalves; this test is the property that omission is load-bearing
// for, exercised directly against the real cryptoshred.Shred and knowledge.StagingHalf rather than
// trusted by reading the boot sequence.
func TestSelfKnowledgeStoreSurvivesMissionZeroize(t *testing.T) {
	missionDir := t.TempDir()
	missionPath := filepath.Join(missionDir, "corpus.db")
	missionStore, err := knowledge.Open(missionPath)
	if err != nil {
		t.Fatalf("open mission store: %v", err)
	}
	if err := missionStore.Close(); err != nil {
		t.Fatalf("close mission store: %v", err)
	}

	selfDir := t.TempDir()
	selfPath := filepath.Join(selfDir, "self-knowledge.db")
	selfStore, err := knowledge.Open(selfPath)
	if err != nil {
		t.Fatalf("open self-knowledge store: %v", err)
	}
	defer func() { _ = selfStore.Close() }()

	// Zeroize the MISSION half only — the self-knowledge store's directory is never named, exactly as
	// main.go's shredHalves composition never names s.selfStore.
	if err := cryptoshred.Shred(knowledge.StagingHalf(missionDir)); err != nil {
		t.Fatalf("shred mission half: %v", err)
	}

	if _, err := os.Stat(missionPath); err == nil {
		t.Fatalf("mission store survived its own shred at %s", missionPath)
	}

	if _, err := selfStore.Retrieve(context.Background(), knowledge.RetrieveQuery{TopK: knowledge.MaxLimit}); err != nil {
		t.Fatalf("self-knowledge store could not serve after the mission's zeroize: %v", err)
	}
}
