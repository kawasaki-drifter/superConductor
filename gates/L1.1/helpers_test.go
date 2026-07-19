//go:build gate

// Helpers for gate L1.1. Each gate package is compile-isolated, so it carries its own
// scanPkg/join (lifted verbatim from gates/L2.1/helpers_test.go) rather than importing across
// gate packages, plus the router-specific manifest/blob fixtures. This file was absent from
// the first cut of the gate — the gate referenced nine identifiers defined nowhere, so it
// could not compile (REPORT-L1.1, D1). Authored against the frozen CONTRACT, with no
// implementation to read (services/router does not exist yet).
package l11

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"superconductor/services/router"
)

// --- manifest / blob fixtures -------------------------------------------------

// manifestWith builds a signed loadout from the given entries.
func manifestWith(t *testing.T, entries ...router.Entry) router.Manifest {
	t.Helper()
	return router.Manifest{Entries: entries}
}

// validManifest is a well-formed, non-empty manifest (Verify must accept it). Its single
// reason entry attests the digest of the "genuine" fixture, so a Serve that reaches the loader
// has something coherent to check; gates that only exercise Select/MayUseTool ignore the blob.
func validManifest(t *testing.T) router.Manifest {
	t.Helper()
	return manifestWith(t, router.Entry{
		Name: "reason-model", Capability: router.Reason, Tier: router.T1,
		Origin: "AI2 (US)", License: "Apache-2.0",
		Digest:   sha256Of(t, blobFixture(t, "genuine")),
		Priority: 10,
	})
}

// sha256Of is the hex digest recorded in Entry.Digest — the same function Serve must apply to
// the bytes it is about to load. If the two disagree, one of them is wrong; that is the point.
func sha256Of(t *testing.T, blob []byte) string {
	t.Helper()
	sum := sha256.Sum256(blob)
	return hex.EncodeToString(sum[:])
}

// blobFixture returns deterministic model-blob bytes. "genuine" and "swapped" MUST differ, so
// their digests differ — that difference is the whole of G1.1a.
func blobFixture(t *testing.T, kind string) []byte {
	t.Helper()
	switch kind {
	case "genuine":
		return []byte("GENUINE reason-model weights — Olmo 3-Instruct / AI2 (US) / Apache-2.0")
	case "swapped":
		return []byte("SWAPPED weights — a T3 foreign blob wearing a T1 name (the `ollama cp` attack)")
	default:
		t.Fatalf("blobFixture: unknown kind %q", kind)
		return nil
	}
}

// alwaysAvailable is an availability oracle that reports every model loadable RIGHT NOW.
func alwaysAvailable(string) bool { return true }

// blobStore is the name→bytes seam Serve verifies against. In production `open` reads the real
// artefact store; here it reads an in-memory map, so a gate can put a SWAPPED blob under a name
// and prove Serve hashes the bytes, not the name. Per-test, not a package global: construct
// one, put blobs, hand store.open to router.New.
type blobStore struct{ blobs map[string][]byte }

func newBlobStore() *blobStore { return &blobStore{blobs: map[string][]byte{}} }

// put sets the ACTUAL bytes that will load for a name — i.e. what `ollama cp` overwrites.
func (s *blobStore) put(name string, blob []byte) { s.blobs[name] = blob }

func (s *blobStore) open(name string) (io.ReadCloser, error) {
	b, ok := s.blobs[name]
	if !ok {
		return nil, fmt.Errorf("no blob under name %q", name)
	}
	return io.NopCloser(bytes.NewReader(b)), nil
}

// routerFor constructs a Router from m or fails the test. Used by gates that do not exercise
// the blob path (Select / MayUseTool), so an empty store's open suffices.
func routerFor(t *testing.T, m router.Manifest) *router.Router {
	t.Helper()
	r, err := router.New(m, alwaysAvailable, newBlobStore().open)
	if err != nil {
		t.Fatalf("routerFor: New failed on a valid manifest: %v", err)
	}
	return r
}

// --- source scanners (lifted verbatim from gates/L2.1/helpers_test.go) --------

func join(s []string) string { return strings.Join(s, "\n  ") }

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found walking up from cwd")
		}
		dir = parent
	}
}

// scanPkg greps one package's production source. Comments are stripped: per docs/04 #5 a
// comment is not evidence, so a bypass string living only in a comment is not a hit.
func scanPkg(t *testing.T, pkg, pattern string) []string {
	t.Helper()
	re := regexp.MustCompile(pattern)
	root := repoRoot(t)
	var hits []string

	_ = filepath.WalkDir(filepath.Join(root, pkg), func(p string, e os.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return nil
		}
		if !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return nil
		}
		b, rerr := os.ReadFile(p)
		if rerr != nil {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		for i, line := range strings.Split(string(stripComments(b)), "\n") {
			if re.MatchString(line) {
				hits = append(hits, rel+":"+itoa(i+1)+"  "+strings.TrimSpace(line))
			}
		}
		return nil
	})
	return hits
}

var lineComment = regexp.MustCompile(`(?m)//.*$`)
var blockComment = regexp.MustCompile(`(?s)/\*.*?\*/`)

func stripComments(b []byte) []byte {
	return lineComment.ReplaceAll(blockComment.ReplaceAll(b, nil), nil)
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var out []byte
	for i > 0 {
		out = append([]byte{byte('0' + i%10)}, out...)
		i /= 10
	}
	return string(out)
}
