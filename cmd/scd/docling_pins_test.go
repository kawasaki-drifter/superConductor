package main

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

// buildTestPayload writes a small synthetic payload tree (files map: relative path -> content) plus a
// correct manifest.sha256, and returns the root dir and the manifest's own digest — the pin
// verifyPDFExtractionPayload's caller would read from the loadout.
func buildTestPayload(t *testing.T, files map[string]string) (root, manifestDigest string) {
	t.Helper()
	root = t.TempDir()
	rels := make([]string, 0, len(files))
	for rel := range files {
		rels = append(rels, rel)
	}
	sort.Strings(rels)

	var manifest []byte
	for _, rel := range rels {
		full := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatalf("mkdir %q: %v", full, err)
		}
		if err := os.WriteFile(full, []byte(files[rel]), 0o644); err != nil {
			t.Fatalf("write %q: %v", full, err)
		}
		sum := sha256.Sum256([]byte(files[rel]))
		manifest = append(manifest, []byte(hex.EncodeToString(sum[:])+"  "+rel+"\n")...)
	}
	if err := os.WriteFile(filepath.Join(root, "manifest.sha256"), manifest, 0o644); err != nil {
		t.Fatalf("write manifest: %v", err)
	}
	sum := sha256.Sum256(manifest)
	return root, hex.EncodeToString(sum[:])
}

func TestVerifyPDFExtractionPayload_ValidPasses(t *testing.T) {
	root, digest := buildTestPayload(t, map[string]string{
		"venv/bin/python3.11":       "#!fake-interpreter",
		"models/layout/config.json": `{"ok":true}`,
	})
	if err := verifyPDFExtractionPayload(root, digest); err != nil {
		t.Fatalf("expected a valid payload to verify, got: %v", err)
	}
}

func TestVerifyPDFExtractionPayload_TamperedFileFails(t *testing.T) {
	root, digest := buildTestPayload(t, map[string]string{
		"models/layout/config.json": `{"ok":true}`,
	})
	if err := os.WriteFile(filepath.Join(root, "models/layout/config.json"), []byte(`{"ok":false}`), 0o644); err != nil {
		t.Fatalf("tamper write: %v", err)
	}
	if err := verifyPDFExtractionPayload(root, digest); err == nil {
		t.Fatal("expected a tampered file to fail verification, got nil error")
	}
}

func TestVerifyPDFExtractionPayload_ExtraUnaccountedFileFails(t *testing.T) {
	root, digest := buildTestPayload(t, map[string]string{
		"models/layout/config.json": `{"ok":true}`,
	})
	if err := os.WriteFile(filepath.Join(root, "models/layout/injected.bin"), []byte("payload"), 0o644); err != nil {
		t.Fatalf("inject write: %v", err)
	}
	if err := verifyPDFExtractionPayload(root, digest); err == nil {
		t.Fatal("expected an unaccounted-for file to fail verification, got nil error")
	}
}

func TestVerifyPDFExtractionPayload_MissingFileFails(t *testing.T) {
	root, digest := buildTestPayload(t, map[string]string{
		"models/layout/config.json": `{"ok":true}`,
		"models/layout/weights.bin": "binary-content-here",
	})
	if err := os.Remove(filepath.Join(root, "models/layout/weights.bin")); err != nil {
		t.Fatalf("remove: %v", err)
	}
	if err := verifyPDFExtractionPayload(root, digest); err == nil {
		t.Fatal("expected a missing manifest-named file to fail verification, got nil error")
	}
}

func TestVerifyPDFExtractionPayload_ManifestDigestMismatchFails(t *testing.T) {
	root, _ := buildTestPayload(t, map[string]string{
		"models/layout/config.json": `{"ok":true}`,
	})
	if err := verifyPDFExtractionPayload(root, "0000000000000000000000000000000000000000000000000000000000000000"); err == nil {
		t.Fatal("expected a wrong pinned manifest digest to fail verification, got nil error")
	}
}

func TestVerifyPDFExtractionPayload_SymlinkIsSkippedNotVerified(t *testing.T) {
	root, digest := buildTestPayload(t, map[string]string{
		"venv/bin/python3.11": "#!real-interpreter",
	})
	// Ordinary venv plumbing: a symlink alongside the manifested file, itself never in the manifest.
	if err := os.Symlink("python3.11", filepath.Join(root, "venv/bin/python")); err != nil {
		t.Fatalf("symlink: %v", err)
	}
	if err := verifyPDFExtractionPayload(root, digest); err != nil {
		t.Fatalf("expected a symlink alongside manifested files not to break verification, got: %v", err)
	}
}
