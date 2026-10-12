//go:build gate

// G-L27-c3 — C3: "derivation is deterministic and monotone: envelope banner = max(cited sources); line
// mark = source mark; UNKNOWN inherits the banner. GATE: fixtures with mixed-mark citations produce the
// max; an UNKNOWN line never carries a mark below the banner. Mutant: swap max for min -> RED."
// (docs/02 L2.7 — the property docs/02 itself names as this unit's load-bearing one).
//
// REVIEWER-AUTHORED, GATE FIRST, against gates/L2.7/CONTRACT.md §2 — package does not exist, correctly
// RED by non-compilation. The owed mutant (g-l27-c3-max-to-min, CONTRACT.md §5) is recorded, not run,
// here: "a mutant patches an implementation, so it cannot precede one" (gates/README.md).
package l27

import (
	"testing"

	"superconductor/services/classification"
)

// TestG27c3_MaxIsMonotone is THE case the owed mutant (max->min) must redden. Order-independence is
// asserted by calling Max on the same set shuffled three ways — a Max that happens to return the right
// answer only when its highest-ranked element comes first would pass a single fixed ordering and still
// be wrong.
func TestG27c3_MaxIsMonotone(t *testing.T) {
	s := l27TestScheme(t)

	orderings := [][]classification.Mark{
		{"OFFICIAL", "TOP SECRET", "SECRET"},
		{"TOP SECRET", "SECRET", "OFFICIAL"},
		{"SECRET", "OFFICIAL", "TOP SECRET"},
	}
	for _, ms := range orderings {
		got, err := s.Max(ms)
		if err != nil {
			t.Fatalf("G-L27-c3 FAILED: Max(%v) refused: %v", ms, err)
		}
		if got != "TOP SECRET" {
			t.Fatalf("G-L27-c3 FAILED: Max(%v) = %q, want TOP SECRET — *** if this is the lowest-ranked member instead, the owed max->min mutant is exactly what is live ***", ms, got)
		}
	}
	t.Log("G-L27-c3 PASS: Max picks the highest-ranked member regardless of input order")
}

// TestG27c3_UnmarkedNeverOutranksAMark — a single genuinely-marked source among otherwise-Unmarked ones
// must still win: Unmarked ranks below every configured level, never above, never equal.
func TestG27c3_UnmarkedNeverOutranksAMark(t *testing.T) {
	s := l27TestScheme(t)

	got, err := s.Max([]classification.Mark{classification.Unmarked, classification.Unmarked, "OFFICIAL"})
	if err != nil {
		t.Fatalf("G-L27-c3 FAILED: Max refused a mixed Unmarked/OFFICIAL set: %v", err)
	}
	if got != "OFFICIAL" {
		t.Fatalf("G-L27-c3 FAILED: Max(Unmarked, Unmarked, OFFICIAL) = %q, want OFFICIAL — Unmarked must never win a max against a real mark", got)
	}

	allUnmarked, err := s.Max([]classification.Mark{classification.Unmarked, classification.Unmarked})
	if err != nil {
		t.Fatalf("G-L27-c3 FAILED: Max refused an all-Unmarked set: %v", err)
	}
	if allUnmarked != classification.Unmarked {
		t.Fatalf("G-L27-c3 FAILED: Max(Unmarked, Unmarked) = %q, want Unmarked", allUnmarked)
	}
	t.Log("G-L27-c3 PASS: Unmarked ranks below every configured level and never masquerades as one")
}

// TestG27c3_UnknownNeverLowersTheBanner — docs/02's own wording: "an UNKNOWN line… inherits the
// envelope's banner; it can never LOWER a mark." UnknownMark must be the identity on the banner for
// every banner value, including the highest level in the scheme (the case a bug that clamps or
// defaults would most easily get wrong).
func TestG27c3_UnknownNeverLowersTheBanner(t *testing.T) {
	for _, banner := range []classification.Mark{classification.Unmarked, "OFFICIAL", "SECRET", "TOP SECRET"} {
		if got := classification.UnknownMark(banner); got != banner {
			t.Fatalf("G-L27-c3 FAILED: UnknownMark(%q) = %q, want the banner unchanged", banner, got)
		}
	}
	t.Log("G-L27-c3 PASS: an UNKNOWN line's mark is always exactly the envelope's own banner")
}

// TestG27c3_MaxRefusesInvalidInput — Max must not silently coerce a mark outside the scheme (or an
// empty set) into an answer; a derivation that "just picks something" over bad input is the same class
// of silent-absence failure C1/C2 forbid, one layer up.
func TestG27c3_MaxRefusesInvalidInput(t *testing.T) {
	s := l27TestScheme(t)

	if _, err := s.Max(nil); err == nil {
		t.Fatalf("G-L27-c3 FAILED: Max(nil) succeeded — an envelope citing nothing has no banner to derive")
	}
	if _, err := s.Max([]classification.Mark{"NOT-IN-SCHEME"}); err == nil {
		t.Fatalf("G-L27-c3 FAILED: Max([]Mark{\"NOT-IN-SCHEME\"}) succeeded — an out-of-scheme mark must refuse, not rank")
	}
}
