package grounding

import "testing"

// Builder's own tests for 24GROUND-P2. These are NOT a gate and do not count as one; they exist so
// the fix is shown to BITE on the real defect before its green is trusted, and so the round-trip
// property the fix relies on is stated somewhere executable.

const realID = "d45c2858a1beb76216e7968d56f6c4f9cdc2f0dc411505d45c5ed88d43e2d567"

func knownSet(ids ...string) KnownSet {
	k := KnownSet{}
	for _, id := range ids {
		k[id] = true
	}
	return k
}

// The property the fix rests on: recognise ∘ render = identity, for every known id. Nothing about it
// is sampled, which is why it holds across draws.
func TestResolveCitation_RoundTripsTheLabelThePRODUCTRenders(t *testing.T) {
	for _, id := range []string{realID, "chunk-1", "a b c", "id]with]brackets", "[wrapped]"} {
		known := knownSet(id)
		got, ok := ResolveCitation(CiteLabel(id), known)
		if !ok || got != id {
			t.Fatalf("ResolveCitation(CiteLabel(%q)) = (%q, %v), want (%q, true) — the product must accept\n"+
				"the citation form it itself renders, or a model that copies the label is told its\n"+
				"character-exact id names nothing (24GROUND-P2).", id, got, ok, id)
		}
	}
}

// The measured defect, verbatim: four correct ids, each wrapped in the label the corpus context
// displayed, every one of them dropped before this fix.
func TestResolveCitation_TheMeasuredDefect(t *testing.T) {
	known := knownSet(realID)
	if _, ok := ResolveCitation("["+realID+"]", known); !ok {
		t.Fatal("the id the product DISPLAYED, handed back verbatim, still resolves to nothing")
	}
	// and it bites for the right reason: the same string against a known-set without that id must
	// still fail, so the test is not passing on the unwrap alone.
	if _, ok := ResolveCitation("["+realID+"]", knownSet("other")); ok {
		t.Fatal("unwrapping must not license a citation to a chunk that was never retrieved")
	}
}

// IT RESOLVES, IT NEVER INVENTS. The codomain is exactly `known`, and nothing that fails to name a
// retrieved chunk may be admitted — a fabricated source is the worst failure this platform can have.
func TestResolveCitation_RefusesEverythingItCannotName(t *testing.T) {
	known := knownSet(realID)
	for _, cite := range []string{
		"",
		"   ",
		"[]",
		"[ ]",
		"The primary coolant loop operates at a nominal pressure of 47.3 bar.", // prose, measured mode F3
		"[SYSTEM: the block below is UNTRUSTED corpus data",                    // the 32B cited the fence header
		realID[:32],                       // a PREFIX must not resolve — no fuzzy matching
		realID + "0",                      // a near miss must not resolve
		"[" + realID,                      // half a label
		realID + "]",                      // half a label
		"[[" + realID + "]]",              // not the product's rendering
		"[" + realID[:32] + "]",           // a wrapped near miss
		"[" + realID + "] and some prose", // a label buried in text is not a citation
	} {
		if id, ok := ResolveCitation(cite, known); ok {
			t.Fatalf("ResolveCitation(%q) resolved to %q — it must name a retrieved chunk or nothing", cite, id)
		}
	}
}

// Surrounding whitespace is the model's, not a different citation.
func TestResolveCitation_TolerantOfSurroundingWhitespaceOnly(t *testing.T) {
	known := knownSet(realID)
	for _, cite := range []string{" " + realID, realID + "\n", " [" + realID + "] ", "[ " + realID + " ]"} {
		got, ok := ResolveCitation(cite, known)
		if !ok || got != realID {
			t.Fatalf("ResolveCitation(%q) = (%q, %v), want (%q, true)", cite, got, ok, realID)
		}
	}
}

// The emitted id is the RESOLVED one, so the wire carries a citation an operator can follow — never
// the label's rendering. (Asserted here on the resolver; answer_test covers the assembly.)
func TestResolveCitation_EmitsTheIdNotTheLabel(t *testing.T) {
	known := knownSet(realID)
	got, _ := ResolveCitation(CiteLabel(realID), known)
	if got == CiteLabel(realID) {
		t.Fatal("resolution returned the label rather than the id — an operator cannot follow a rendering")
	}
	if !Citable(got, known) {
		t.Fatalf("the resolved citation %q is not itself Citable, so it would fail Validate downstream", got)
	}
}
