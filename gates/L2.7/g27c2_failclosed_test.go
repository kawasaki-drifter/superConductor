//go:build gate

// G-L27-c2 — C2: "FAIL-CLOSED at ingest: a document with no machine-readable mark and no operator-
// supplied mark is REFUSED, not stored as unclassified." (docs/02 L2.7).
//
// REVIEWER-AUTHORED, GATE FIRST, against gates/L2.7/CONTRACT.md §2 — package does not exist, correctly
// RED by non-compilation.
//
// This is the one case TestG27c1_ResolveNeverSilentlyAbsent also exercises (as a sub-case of "never
// silent"); it gets its own file because C2 is its own numbered property in docs/02 and because the
// OWED MUTANT at acceptance (g-l27-c2-failclosed-swallowed, CONTRACT.md §5) patches exactly this branch
// — a mutant needs one gate file it unambiguously reddens, not a shared assertion buried in a bigger one.
package l27

import (
	"errors"
	"testing"

	"superconductor/services/classification"
)

func TestG27c2_NoMarkRefuses(t *testing.T) {
	s := l27TestScheme(t)

	mark, err := s.Resolve("", "")
	if err == nil {
		t.Fatalf("G-L27-c2 FAILED: a document with no machine mark and no operator mark was ACCEPTED as %q — must be REFUSED", mark)
	}
	if !errors.Is(err, classification.ErrNoMark) {
		t.Fatalf("G-L27-c2 FAILED: refusal was %v, want errors.Is(_, classification.ErrNoMark) — a generic error leaves the caller unable to tell \"no mark\" apart from any other failure and risk a blanket fallback that stores it anyway", err)
	}
	t.Log("G-L27-c2 PASS: no-mark document refuses with ErrNoMark, is never stored")
}

// TestG27c2_RefusalIsNotStorage documents, structurally, that Resolve's error return is the WHOLE
// refusal — there is no second "but store it anyway with some placeholder" channel for the caller to
// reach for. A Mark-returning function whose error path still hands back a usable Mark is exactly how a
// fail-closed intent gets quietly undone one caller at a time.
func TestG27c2_RefusalIsNotStorage(t *testing.T) {
	s := l27TestScheme(t)
	mark, err := s.Resolve("", "")
	if err != nil && mark != "" {
		t.Fatalf("G-L27-c2 FAILED: refusal returned a non-empty Mark (%q) alongside the error — a caller that checks err last could still persist it", mark)
	}
}
