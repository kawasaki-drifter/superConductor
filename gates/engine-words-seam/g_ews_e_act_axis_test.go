//go:build gate

// G-EWS-e — OPEN-FINDINGS 24SPILL-P46 (MED) + 24SPILL-P47 (MED, subsumed).
//
// THE SEAM'S DISCRIMINATOR WAS A STRING SAMPLE, AND THE ACT AXIS WAS NEVER VARIED.
//
// REVIEWER-AUTHORED, GATE FIRST, BEFORE THE FIX. speaksForTheEngine previously checked strings.Contains
// over engineImageSentences — four strings scoped to "I will not parse this file". Every other sqlite
// sentence (SQLITE_FULL, SQLITE_READONLY, SQLITE_CANTOPEN, SQLITE_IOERR variants…) walked through untouched.
// SQLITE_READONLY's sentence "attempt to write a readonly database (1544)" is NOT on that list; P46 measured
// it live (prover pass 112). P47's OpenSealed boot-time corpus-index sentence is subsumed: same discriminator
// gap, same fix.
//
// THE FIX: speaksForTheEngine uses errors.As(err, &sqlErr) where sqlErr *sqlite.Error — any error whose
// chain contains a *sqlite.Error is a sqlite engine diagnostic. Catches every result code without growing
// engineImageSentences (CONTRACT §3.1 forbids forking that list; "database or disk is full" there would
// wrongly tell an operator whose mission is intact that their image will not parse).
//
// MUTANT: revert speaksForTheEngine to string-based. The READONLY trigger produces "attempt to write a
// readonly database (1544)" — not in engineImageSentences — so the arm goes RED: engine sentence visible.
// Under the fix, errors.As catches *sqlite.Error and the engine sentence is replaced.
package enginewordsseam

import (
	"context"
	"crypto/sha256"
	"errors"
	"os"
	"strings"
	"testing"

	sqlite "modernc.org/sqlite"

	"superconductor/services/knowledge"
)

// engineSentenceVisible is the gate's INDEPENDENT output oracle — it checks whether a sqlite engine
// diagnostic appears in an error's rendered text. Deliberately broader than speaksForTheEngine so it
// catches engine sentences the discriminator should have withheld even if the list grows.
func engineSentenceVisible(err error) (bool, string) {
	if err == nil {
		return false, ""
	}
	msg := err.Error()
	for _, infix := range []string{
		"attempt to write a readonly database",
		"database or disk is full",
		"unable to open database file",
		"database disk image is malformed",
		"malformed database schema",
		"file is not a database",
		"file is encrypted or is not a database",
	} {
		if strings.Contains(msg, infix) {
			return true, infix
		}
	}
	return false, ""
}

func TestGEwsE_TheActAxisIsClosed_SQLiteReadonlyDoesNotReachTheOperator(t *testing.T) {
	dir := t.TempDir()
	dbPath := dir + "/store.db"
	key := sha256.New().Sum([]byte("G-EWS-e"))[:32]

	// Phase 1: build a real populated store and close it (folds WAL → main file).
	st, err := knowledge.Open(dbPath)
	if err != nil {
		t.Fatalf("SETUP: Open: %v", err)
	}
	if err := st.InstallAnchorKey(key); err != nil {
		_ = st.Close()
		t.Fatalf("SETUP: InstallAnchorKey: %v", err)
	}
	for i := range 5 {
		if err := st.Append(context.Background(), envelopeAt(t, i)); err != nil {
			_ = st.Close()
			t.Fatalf("SETUP: Append row %d: %v", i, err)
		}
	}
	if err := st.Close(); err != nil {
		t.Fatalf("SETUP: Close: %v", err)
	}

	// Phase 2: make the DB read-only AFTER close so no WAL sidecar is writable.
	if err := os.Chmod(dbPath, 0o444); err != nil {
		t.Fatalf("SETUP: chmod 0444: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(dbPath, 0o644) })

	// Phase 3: reopen and trigger SQLITE_READONLY via Append.
	st2, err := knowledge.Open(dbPath)
	if err != nil {
		t.Fatalf("SETUP: Open (readonly): %v", err)
	}
	t.Cleanup(func() { _ = st2.Close() })
	if err := st2.InstallAnchorKey(key); err != nil {
		t.Fatalf("SETUP: InstallAnchorKey (readonly): %v", err)
	}

	appendErr := st2.Append(context.Background(), envelopeAt(t, 99))
	if appendErr == nil {
		t.Fatalf("FIXTURE VACUOUS: Append on a read-only store returned nil — chmod had no effect or the " +
			"WAL sidecar was writable. The READONLY scenario was never triggered and this arm measured nothing.")
	}

	// Anti-vacuity: the error chain must contain a *sqlite.Error (proves the act produced an engine error).
	var rawSQLErr *sqlite.Error
	if !errors.As(appendErr, &rawSQLErr) {
		t.Fatalf("FIXTURE VACUOUS: Append returned an error (%v) but errors.As found no *sqlite.Error — "+
			"not a sqlite engine error, the act axis is not being varied.", appendErr)
	}

	// THE INVARIANT: the engine sentence must NOT appear in the rendered error (docs/00 §5).
	if visible, which := engineSentenceVisible(appendErr); visible {
		t.Fatalf("24SPILL-P46: the seam did NOT withhold the sqlite engine diagnostic %q — it reached the "+
			"operator in the error returned from Append on a read-only store. The act axis is open: only "+
			"the four image-corruption sentences in engineImageSentences are caught, and SQLITE_READONLY's "+
			"sentence is not one of them. docs/00 §5 breached.", which)
	}

	// Benign control: non-sqlite errors pass through unchanged (CONTRACT §2 P5 DISTINCTNESS).
	// A bad path returns our own sentence; verify it doesn't get wrongly caught.
	if _, openErr := knowledge.Open(""); openErr != nil {
		if visible, which := engineSentenceVisible(openErr); visible {
			t.Fatalf("BENIGN CONTROL: a non-sqlite error contains engine sentence %q — the seam may be "+
				"replacing non-engine errors, violating CONTRACT §2 P5 DISTINCTNESS: %v", which, openErr)
		}
	}
}
