//go:build gate

// G-L27-c1-resolve — C1: "every ingested document carries a classification, or the explicit literal
// UNMARKED. Never a silent absence." (docs/02 L2.7; docs/design/L2.7-L3.6-classification-export.md).
//
// REVIEWER-AUTHORED, GATE FIRST, against gates/L2.7/CONTRACT.md §2 — services/classification does not
// exist yet, so this package does not compile. That is the correct starting state (gates/README.md).
//
// This gate drives every reachable branch of Scheme.Resolve and asserts the one property that matters
// across all of them: a *successful* Resolve is NEVER ("", nil). Silent absence (an empty Mark treated
// as "fine, nothing to report") is exactly what C1 forbids, and the easiest way to forbid it wrongly is
// to forbid it everywhere EXCEPT the one branch nobody is looking at — so every branch is walked here,
// not just the "happy path" one.
package l27

import (
	"testing"

	"superconductor/services/classification"
)

func l27TestScheme(t *testing.T) classification.Scheme {
	t.Helper()
	s, err := classification.NewScheme([]classification.Mark{"OFFICIAL", "SECRET", "TOP SECRET"})
	if err != nil {
		t.Fatalf("G-L27-c1: NewScheme with a well-formed vocabulary must not refuse: %v", err)
	}
	return s
}

func TestG27c1_ResolveNeverSilentlyAbsent(t *testing.T) {
	s := l27TestScheme(t)

	cases := []struct {
		name                  string
		machineMark, operator classification.Mark
		wantErr               bool
	}{
		{"machine mark present and valid", "SECRET", "", false},
		{"machine mark present, operator also present (machine wins)", "SECRET", "OFFICIAL", false},
		{"no machine mark, operator present and valid", "", "TOP SECRET", false},
		{"no machine mark, operator explicitly UNMARKED", "", classification.Unmarked, false},
		{"neither present", "", "", true},
	}

	for _, c := range cases {
		mark, err := s.Resolve(c.machineMark, c.operator)
		if c.wantErr {
			if err == nil {
				t.Fatalf("G-L27-c1 FAILED (%s): Resolve(%q,%q) succeeded with mark=%q, want a refusal",
					c.name, c.machineMark, c.operator, mark)
			}
			continue
		}
		if err != nil {
			t.Fatalf("G-L27-c1 FAILED (%s): Resolve(%q,%q) refused: %v", c.name, c.machineMark, c.operator, err)
		}
		// THE PROPERTY: a successful Resolve is never a silent absence. "" is not Unmarked — it is
		// nothing, and nothing must never be what a successful call returns.
		if mark == "" {
			t.Fatalf("G-L27-c1 FAILED (%s): Resolve(%q,%q) returned (\"\", nil) — a silent absence, exactly what C1 forbids",
				c.name, c.machineMark, c.operator)
		}
		if mark != classification.Unmarked && !s.Valid(mark) {
			t.Fatalf("G-L27-c1 FAILED (%s): Resolve(%q,%q) returned %q, which is neither Unmarked nor a scheme member",
				c.name, c.machineMark, c.operator, mark)
		}
	}
	t.Log("G-L27-c1-resolve PASS: every successful Resolve is Unmarked or a scheme member, never \"\"")
}

// TestG27c1_UnmarkedIsExplicitNotDefault — the operator-chosen-absence case specifically: UNMARKED must
// be REACHABLE (an operator can attest it) but never the silent output of a call that supplied nothing.
// Conflating "explicitly attested absence" with "nothing was said" is the exact failure mode C1's own
// sentence distinguishes ("never a silent absence… UNMARKED is the only alternative to a mark").
func TestG27c1_UnmarkedIsExplicitNotDefault(t *testing.T) {
	s := l27TestScheme(t)

	mark, err := s.Resolve("", classification.Unmarked)
	if err != nil {
		t.Fatalf("G-L27-c1 FAILED: an operator explicitly attesting UNMARKED must be accepted, got: %v", err)
	}
	if mark != classification.Unmarked {
		t.Fatalf("G-L27-c1 FAILED: operator attested UNMARKED but Resolve returned %q", mark)
	}

	if _, err := s.Resolve("", ""); err == nil {
		t.Fatalf("G-L27-c1 FAILED: Resolve(\"\",\"\") (nothing said by anyone) must refuse, not silently become UNMARKED")
	}
	t.Log("G-L27-c1 PASS: UNMARKED is reachable only by explicit operator attestation, never by silence")
}
