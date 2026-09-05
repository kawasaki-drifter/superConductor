//go:build !gate

package main

import (
	"testing"

	"superconductor/services/router"
)

func baseManifest() router.Manifest {
	return router.Manifest{Entries: []router.Entry{
		{Name: "olmo3-instruct:7b", Capability: router.Reason, Tier: router.T1, Digest: "aaaa", Priority: 1},
		{Name: "some-other-thing", Capability: router.Capability("guard"), Tier: router.T1, Digest: "bbbb", Priority: 1},
	}}
}

func TestApplyGeneratorChallenger_UnsetIsNoOp(t *testing.T) {
	t.Setenv("SC_GENERATOR_CHALLENGER_TAG", "")
	t.Setenv("SC_GENERATOR_CHALLENGER_DIGEST", "")
	m, err := applyGeneratorChallenger(baseManifest())
	if err != nil {
		t.Fatalf("expected no error when both env vars are unset, got %v", err)
	}
	if len(m.Entries) != 2 {
		t.Fatalf("expected the manifest unchanged (2 entries), got %d", len(m.Entries))
	}
}

func TestApplyGeneratorChallenger_OnlyTagSet_Refuses(t *testing.T) {
	t.Setenv("SC_GENERATOR_CHALLENGER_TAG", "gpt-oss:20b")
	t.Setenv("SC_GENERATOR_CHALLENGER_DIGEST", "")
	_, err := applyGeneratorChallenger(baseManifest())
	if err == nil {
		t.Fatal("expected a refusal when only the tag is set — a tag with no verifiable digest is an unsigned side-door")
	}
}

func TestApplyGeneratorChallenger_OnlyDigestSet_Refuses(t *testing.T) {
	t.Setenv("SC_GENERATOR_CHALLENGER_TAG", "")
	t.Setenv("SC_GENERATOR_CHALLENGER_DIGEST", "deadbeef")
	_, err := applyGeneratorChallenger(baseManifest())
	if err == nil {
		t.Fatal("expected a refusal when only the digest is set")
	}
}

func TestApplyGeneratorChallenger_BothSet_ReplacesReasonEntry(t *testing.T) {
	t.Setenv("SC_GENERATOR_CHALLENGER_TAG", "gpt-oss:20b")
	t.Setenv("SC_GENERATOR_CHALLENGER_DIGEST", "deadbeefdeadbeef")
	m, err := applyGeneratorChallenger(baseManifest())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	var reasonEntries []router.Entry
	for _, e := range m.Entries {
		if e.Capability == router.Reason {
			reasonEntries = append(reasonEntries, e)
		}
	}
	if len(reasonEntries) != 1 {
		t.Fatalf("expected exactly one reason-capability entry after the swap, got %d: %v", len(reasonEntries), reasonEntries)
	}
	if reasonEntries[0].Name != "gpt-oss:20b" || reasonEntries[0].Digest != "deadbeefdeadbeef" {
		t.Fatalf("expected the challenger's own tag and digest, got %+v", reasonEntries[0])
	}
	// The non-reason entry must survive untouched — this seam only touches the reason capability.
	found := false
	for _, e := range m.Entries {
		if e.Name == "some-other-thing" {
			found = true
		}
	}
	if !found {
		t.Fatal("expected the unrelated capability entry to survive the swap untouched")
	}
}

func TestApplyGeneratorChallenger_ResultVerifies(t *testing.T) {
	// The whole point of this seam: its output must pass router.Manifest.Verify() exactly as any
	// other manifest would — no special-cased leniency for a challenger entry.
	t.Setenv("SC_GENERATOR_CHALLENGER_TAG", "gpt-oss:20b")
	t.Setenv("SC_GENERATOR_CHALLENGER_DIGEST", "deadbeefdeadbeef")
	m, err := applyGeneratorChallenger(baseManifest())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if err := m.Verify(); err != nil {
		t.Fatalf("expected the challenger-modified manifest to pass the SAME Verify() every manifest gets, got %v", err)
	}
}
