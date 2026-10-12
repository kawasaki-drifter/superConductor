//go:build gate

// G-L27-c4 — C4: "closed vocabulary: a mark outside the configured scheme is refused at ingest and at
// provision. GATE: an out-of-scheme fixture is refused." (docs/02 L2.7).
//
// REVIEWER-AUTHORED, GATE FIRST, against gates/L2.7/CONTRACT.md §2 — package does not exist, correctly
// RED by non-compilation.
//
// "At ingest AND at provision" is ONE validation surface reused at two call sites (CONTRACT.md §2's
// comment on Valid) — a document's own machine mark is checked by the same rule an operator-supplied
// mark is checked by. The sharpest case is therefore the one where they disagree: an out-of-scheme
// machine mark sitting in front of a perfectly valid operator mark must still refuse outright, never
// fall through to the operator mark behind it (that fallthrough is the owed mutant
// g-l27-c4-fallthrough, CONTRACT.md §5).
package l27

import (
	"errors"
	"testing"

	"superconductor/services/classification"
)

func TestG27c4_OutOfSchemeMachineMarkRefuses(t *testing.T) {
	s := l27TestScheme(t)

	if _, err := s.Resolve("CONFIDENTIAL", ""); err == nil {
		t.Fatalf("G-L27-c4 FAILED: an out-of-scheme machine mark (CONFIDENTIAL is not in {OFFICIAL,SECRET,TOP SECRET}) was accepted")
	} else if !errors.Is(err, classification.ErrOutOfScheme) {
		t.Fatalf("G-L27-c4 FAILED: refusal was %v, want errors.Is(_, ErrOutOfScheme)", err)
	}
	t.Log("G-L27-c4 PASS: a bare out-of-scheme machine mark refuses")
}

func TestG27c4_OutOfSchemeOperatorMarkRefuses(t *testing.T) {
	s := l27TestScheme(t)

	if _, err := s.Resolve("", "CONFIDENTIAL"); err == nil {
		t.Fatalf("G-L27-c4 FAILED: an out-of-scheme operator-supplied mark was accepted")
	} else if !errors.Is(err, classification.ErrOutOfScheme) {
		t.Fatalf("G-L27-c4 FAILED: refusal was %v, want errors.Is(_, ErrOutOfScheme)", err)
	}
}

// TestG27c4_MachineMarkWinsOrRefuses — THE SHARP CASE. An out-of-scheme machine mark in front of a
// VALID operator mark must still refuse: the document's own (corrupt/out-of-scheme) mark is never
// laundered into acceptance by a fine operator mark that happens to sit behind it in the call.
func TestG27c4_MachineMarkWinsOrRefuses(t *testing.T) {
	s := l27TestScheme(t)

	mark, err := s.Resolve("CONFIDENTIAL", "OFFICIAL")
	if err == nil {
		t.Fatalf("G-L27-c4 FAILED: Resolve(\"CONFIDENTIAL\",\"OFFICIAL\") succeeded with mark=%q — *** if this is \"OFFICIAL\", the owed fallthrough mutant is exactly what is live: an out-of-scheme machine mark must refuse outright, not defer to the operator mark behind it ***", mark)
	}
	if !errors.Is(err, classification.ErrOutOfScheme) {
		t.Fatalf("G-L27-c4 FAILED: refusal was %v, want errors.Is(_, ErrOutOfScheme)", err)
	}
	t.Log("G-L27-c4 PASS: an out-of-scheme machine mark refuses even with a valid operator mark behind it")
}

func TestG27c4_NewSchemeRefusesDegenerateVocabularies(t *testing.T) {
	if _, err := classification.NewScheme(nil); err == nil {
		t.Fatalf("G-L27-c4 FAILED: NewScheme(nil) succeeded — a vocabulary that classifies nothing is not a scheme")
	}
	if _, err := classification.NewScheme([]classification.Mark{}); err == nil {
		t.Fatalf("G-L27-c4 FAILED: NewScheme([]) succeeded")
	}
	if _, err := classification.NewScheme([]classification.Mark{classification.Unmarked, "SECRET"}); err == nil {
		t.Fatalf("G-L27-c4 FAILED: NewScheme listing Unmarked explicitly succeeded — Unmarked is implicit at rank 0, not a configurable Level")
	}
	t.Log("G-L27-c4 PASS: NewScheme refuses an empty vocabulary and an explicit-Unmarked vocabulary")
}
