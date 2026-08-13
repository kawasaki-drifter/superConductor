package main

import (
	"os"
	"path/filepath"
	"testing"
)

// 24PROV-P8: the preflight resolves the interpreter from the CHILD env, not the ambient one. These pin the
// helper properties that make that true.

func TestEnvValue_LastWins(t *testing.T) {
	env := []string{"PATH=/a", "SCD_PYTHON=/x/py", "SCD_PYTHON=/y/py"}
	if got := envValue(env, "SCD_PYTHON"); got != "/y/py" {
		t.Fatalf("last SCD_PYTHON must win (that is how the pinned override takes effect): got %q", got)
	}
	if got := envValue(env, "MISSING"); got != "" {
		t.Fatalf("absent key must be empty: got %q", got)
	}
}

func TestLookPathIn_ResolvesAgainstGivenPATH_NotAmbient(t *testing.T) {
	dir := t.TempDir()
	interp := filepath.Join(dir, "python3")
	if err := os.WriteFile(interp, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	// Resolves against the GIVEN path even though it is off the ambient PATH.
	got, err := lookPathIn("python3", dir)
	if err != nil {
		t.Fatalf("should resolve against the given PATH: %v", err)
	}
	if got != interp {
		t.Fatalf("resolved %q, want %q", got, interp)
	}
	// Empty PATH must FAIL — proving no fallback to the ambient PATH (the 24PROV-P8 divergence).
	if _, err := lookPathIn("python3", ""); err == nil {
		t.Fatal("empty child PATH must not resolve — no ambient fallback")
	}
}

func TestLookPathIn_AbsoluteAndNonExecutable(t *testing.T) {
	dir := t.TempDir()
	interp := filepath.Join(dir, "py")
	if err := os.WriteFile(interp, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got, err := lookPathIn(interp, "/nonexistent"); err != nil || got != interp {
		t.Fatalf("absolute path used directly: got %q err %v", got, err)
	}
	plain := filepath.Join(dir, "plain")
	if err := os.WriteFile(plain, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := lookPathIn(plain, ""); err == nil {
		t.Fatal("a non-executable file must be rejected")
	}
}
