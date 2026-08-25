package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"path/filepath"
	"strings"

	"superconductor/core/artefact"
)

// pdfExtractionManifestMax bounds the manifest.sha256 read: the payload's own file listing, one line per
// file under the payload root (~90 bytes/line). 256 MiB covers order-of-magnitude growth past today's
// measured ~34,500 files/~5 MB without being large enough to be a useful denial-of-service vector on an
// ingest-time verification path (docs/04 #13's shape, applied to a much larger artefact than the control
// files that finding named).
const pdfExtractionManifestMax = 256 << 20

// verifyPDFExtractionPayload proves the Docling payload at root matches the manifest digest the signed
// loadout pinned, BEFORE any of it is allowed to run (services/inference.PDFExtraction — see that type's
// doc for why a manifest digest is the right extension of the entail.Pinned shape for a ~34,000-file tree).
//
// TWO DIRECTIONS, BOTH REQUIRED. (1) every file the manifest names exists at root and hashes to the digest
// the manifest recorded — the entail.Pinned direction, nothing WRONG was substituted. (2) every regular
// file actually under root (excluding manifest.sha256 itself and symlinks — see below) is named by the
// manifest — the direction entail.Pinned does not need for four fixed files but this payload does, since an
// operator could otherwise drop an unaccounted-for file into a 34,000-file tree and nothing would notice.
//
// SYMLINKS ARE SKIPPED, NOT VERIFIED, ON BOTH SIDES — and that mirrors scripts/provision-docling.sh's
// manifest generator exactly: its `find -type f` does not match a symlink even when the symlink resolves to
// a regular file, so a uv venv's `bin/python3.11 -> python -> <payload_root>/python/.../bin/python3.11`
// chain (ordinary venv plumbing, not attacker-controlled content) is never in the manifest to begin with.
// Verifying content THROUGH a symlink would mean hashing whatever it currently resolves to, which is not
// what a content digest is for. What this does NOT re-check at ingest time is that every such symlink still
// resolves INSIDE root — provision-docling.sh checks that once, at build time, before the manifest is ever
// computed; an operator hand-editing a symlink after provisioning is a residual this function does not
// close, named here rather than silently assumed away.
//
// Fails closed on the first mismatch, with the path named, so a corrupted or tampered payload is a legible
// refusal rather than a silent skip to some other extraction path — there is no other extraction path
// (docs/00 §6, 2026-08-25: the pypdf fallback was retired for exactly this reason).
func verifyPDFExtractionPayload(root, wantManifestSHA256 string) error {
	manifestPath := filepath.Join(root, "manifest.sha256")
	raw, err := artefact.ReadWholeNoFollow(manifestPath, pdfExtractionManifestMax)
	if err != nil {
		return fmt.Errorf("docling payload: reading manifest %q: %w", manifestPath, err)
	}
	got := sha256.Sum256(raw)
	gotHex := hex.EncodeToString(got[:])
	if !strings.EqualFold(gotHex, wantManifestSHA256) {
		return fmt.Errorf("docling payload: manifest %q digest mismatch: loadout pins %s, computed %s",
			manifestPath, wantManifestSHA256, gotHex)
	}

	want, perr := parseDoclingManifest(raw, manifestPath)
	if perr != nil {
		return perr
	}
	if len(want) == 0 {
		return fmt.Errorf("docling payload: manifest %q names no files — verifying nothing is not verification", manifestPath)
	}

	seen := make(map[string]bool, len(want))
	walkErr := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 {
			return nil // ordinary venv plumbing; never in the manifest — see the doc comment above
		}
		rel, rerr := filepath.Rel(root, path)
		if rerr != nil {
			return rerr
		}
		rel = filepath.ToSlash(rel)
		if rel == "manifest.sha256" {
			return nil
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("docling payload: %q is neither a regular file nor a symlink (mode %v) — cannot "+
				"be verified by content", path, d.Type())
		}
		wantDigest, ok := want[rel]
		if !ok {
			return fmt.Errorf("docling payload: %q exists but is not named by the manifest — the payload has "+
				"grown a file the signed document does not attest", path)
		}
		gotDigest, herr := sha256FileNoFollow(path)
		if herr != nil {
			return fmt.Errorf("docling payload: hashing %q: %w", path, herr)
		}
		if !strings.EqualFold(gotDigest, wantDigest) {
			return fmt.Errorf("docling payload: %q digest mismatch: manifest names %s, computed %s",
				path, wantDigest, gotDigest)
		}
		seen[rel] = true
		return nil
	})
	if walkErr != nil {
		return walkErr
	}
	for rel := range want {
		if !seen[rel] {
			return fmt.Errorf("docling payload: manifest names %q but it does not exist under %q", rel, root)
		}
	}
	return nil
}

// parseDoclingManifest reads the `shasum -a 256` format scripts/provision-docling.sh writes: one
// "<64 hex chars>  <path>\n" line per file (two spaces = shasum's text-mode marker), paths relative to and
// never escaping the payload root.
func parseDoclingManifest(raw []byte, manifestPath string) (map[string]string, error) {
	want := make(map[string]string, 40000)
	sc := bufio.NewScanner(strings.NewReader(string(raw)))
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20) // a path can exceed the scanner's default 64 KiB cap
	for sc.Scan() {
		line := sc.Text()
		if line == "" {
			continue
		}
		if len(line) < 67 || line[64] != ' ' || line[65] != ' ' {
			return nil, fmt.Errorf("docling payload: manifest %q has an unparseable line: %q", manifestPath, line)
		}
		digest := line[:64]
		rel := strings.TrimPrefix(line[66:], "./")
		if rel == "" || rel == "." || strings.Contains(rel, "..") || filepath.IsAbs(rel) {
			return nil, fmt.Errorf("docling payload: manifest %q names an unsafe path: %q", manifestPath, rel)
		}
		want[rel] = digest
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("docling payload: reading manifest %q: %w", manifestPath, err)
	}
	return want, nil
}

func sha256FileNoFollow(path string) (string, error) {
	f, _, err := artefact.OpenRegularNoFollow(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
