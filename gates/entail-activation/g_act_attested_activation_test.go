//go:build gate

// G-ACT (Phase-4 activation of the meaning-aware veto). The manifest-by-hash requirement: an entail
// artifact whose content does not match its pinned digest — a substituted or tampered model — must NEVER
// govern the veto. Activate verifies every artifact BEFORE constructing anything, so a mismatch refuses
// before the helper is ever spawned and the veto is left as its safe lexical default. This gate proves the
// refusal is caused BY the digest mismatch (not incidentally by a later failure), which is the property.
package entail_activation

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"superconductor/api/grounding"
	"superconductor/services/entail"
)

func writeTemp(t *testing.T, dir, name, content string) (path, digest string) {
	t.Helper()
	path = filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(content))
	return path, hex.EncodeToString(sum[:])
}

func TestGACT_DigestMismatchRefusesActivation(t *testing.T) {
	dir := t.TempDir()
	binP, binD := writeTemp(t, dir, "scd-entail", "BIN")
	libP, libD := writeTemp(t, dir, "libonnxruntime.dylib", "LIB")
	modP, _ := writeTemp(t, dir, "nli.onnx", "MODEL")
	tokP, tokD := writeTemp(t, dir, "tokenizer.json", "TOK")

	chunk := "The primary coolant loop nominal pressure is 47.3 bar."
	claim := "The nominal pressure is 47.3 bar."
	if !grounding.ChunkBacksClaim(chunk, claim) {
		t.Fatal("baseline: the lexical default must admit the floor")
	}

	// The model's pinned digest is WRONG — a substituted model. Activate must refuse BECAUSE of the
	// mismatch, before it ever tries to spawn the helper.
	err := entail.Activate(
		entail.Pinned{Path: binP, SHA256: binD},
		entail.Pinned{Path: libP, SHA256: libD},
		entail.Pinned{Path: modP, SHA256: "0000000000000000000000000000000000000000000000000000000000000000"},
		entail.Pinned{Path: tokP, SHA256: tokD},
	)
	if err == nil || !strings.Contains(err.Error(), "digest mismatch") {
		t.Fatalf("Activate must refuse with a DIGEST MISMATCH (attested activation), got: %v", err)
	}
	// No partial activation: the veto is still the lexical default.
	if !grounding.ChunkBacksClaim(chunk, claim) {
		t.Fatal("after a refused activation the veto must remain the lexical default")
	}
}
