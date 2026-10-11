//go:build gate

// Gate L3.9/C2 — the agent works in a mirror, never in the operator's folder.
// docs/design/L3.9-L5.8-code-surface.md C2 · CONTRACT.md §C2.
//
// Written before the implementation, against ../CONTRACT.md, without reading any code.
//
// Deliberately NOT gated here (recorded in CONTRACT.md §Holes): boot-sweep and zeroize reach —
// both are cmd/scd wiring obligations, not something NewMirror/Close alone can discharge or this
// deterministic gate can observe without that wiring existing.
package l39

import (
	"os"
	"path/filepath"
	"testing"

	"superconductor/services/codeagent"
)

// scriptedEdits performs the SAME shape of effect a real tool dispatch (C4, a later round) will
// drive — create, overwrite, delete — directly through Mirror's own primitives. C2 is about
// mirror isolation under file effects, not about the tool-dispatch layer; this is the
// deterministic "scripted model" carve-out (docs/08 §3, the same one gates/L1.2 and gates/L3
// use), applied at the layer C2 actually owns.
func scriptedEdits(t *testing.T, m interface {
	WriteFile(rel string, data []byte) error
	Remove(rel string) error
}) {
	t.Helper()
	if err := m.WriteFile("new.py", []byte("print('new')\n")); err != nil {
		t.Fatalf("scripted create: %v", err)
	}
	if err := m.WriteFile("existing.py", []byte("print('changed')\n")); err != nil {
		t.Fatalf("scripted edit: %v", err)
	}
	if err := m.Remove("doomed.py"); err != nil {
		t.Fatalf("scripted delete: %v", err)
	}
}

// G-L39-C2a — every scripted effect lands in the mirror; the operator's REAL folder is
// byte-identical to its pre-session state throughout, with no apply having happened.
func TestGL39C2a_WorkspaceUntouchedBySessionEffects(t *testing.T) {
	root := mustDir(t, "workspace")
	mustFile(t, root, "existing.py", []byte("print('original')\n"))
	mustFile(t, root, "doomed.py", []byte("print('will be removed')\n"))

	before, err := codeagent.DigestTree(root)
	if err != nil {
		t.Fatalf("DigestTree(workspace) before: %v", err)
	}

	ws, err := codeagent.NewWorkspace(root, nil)
	if err != nil {
		t.Fatalf("NewWorkspace: %v", err)
	}
	base := mustDir(t, "mirror")
	m, err := codeagent.NewMirror(ws, base, 1<<30)
	if err != nil {
		t.Fatalf("NewMirror: %v", err)
	}
	defer m.Close()

	scriptedEdits(t, m)

	after, err := codeagent.DigestTree(root)
	if err != nil {
		t.Fatalf("DigestTree(workspace) after: %v", err)
	}
	if len(before) != len(after) {
		t.Fatalf("G-L39-C2a FAILED: the workspace file COUNT changed (%d -> %d) after session effects "+
			"with no apply.", len(before), len(after))
	}
	for rel, digest := range before {
		if after[rel] != digest {
			t.Fatalf("G-L39-C2a FAILED: workspace file %q changed (digest %q -> %q) after session "+
				"effects with no apply — the operator's REAL folder must be byte-identical until an "+
				"explicit apply (C6), which this session never performed.", rel, digest, after[rel])
		}
	}
}

// G-L39-C2b — the mirror DOES carry the scripted effects (the both-half guard: without this, a
// mirror that silently drops every effect would pass G-L39-C2a vacuously).
func TestGL39C2b_MirrorCarriesSessionEffects(t *testing.T) {
	root := mustDir(t, "workspace")
	mustFile(t, root, "existing.py", []byte("print('original')\n"))
	mustFile(t, root, "doomed.py", []byte("print('will be removed')\n"))

	ws, err := codeagent.NewWorkspace(root, nil)
	if err != nil {
		t.Fatalf("NewWorkspace: %v", err)
	}
	base := mustDir(t, "mirror")
	m, err := codeagent.NewMirror(ws, base, 1<<30)
	if err != nil {
		t.Fatalf("NewMirror: %v", err)
	}
	defer m.Close()

	scriptedEdits(t, m)

	if _, err := os.Stat(filepath.Join(m.Root(), "new.py")); err != nil {
		t.Fatalf("G-L39-C2b FAILED: the mirror is missing the scripted CREATE: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(m.Root(), "existing.py"))
	if err != nil || string(got) != "print('changed')\n" {
		t.Fatalf("G-L39-C2b FAILED: the mirror did not carry the scripted EDIT (got %q, err %v)", got, err)
	}
	if _, err := os.Stat(filepath.Join(m.Root(), "doomed.py")); !os.IsNotExist(err) {
		t.Fatalf("G-L39-C2b FAILED: the mirror still has the scripted DELETE's target (err=%v)", err)
	}
}

// G-L39-C2c — a workspace over the byte cap is refused in plain words, and NOTHING is created
// under base — never a partial, half-sized mirror a caller could mistake for a complete one.
func TestGL39C2c_OverCapWorkspaceRefusedNeverPartial(t *testing.T) {
	root := mustDir(t, "workspace")
	mustFile(t, root, "big.bin", make([]byte, 4096))

	ws, err := codeagent.NewWorkspace(root, nil)
	if err != nil {
		t.Fatalf("NewWorkspace: %v", err)
	}
	base := mustDir(t, "mirror")
	if _, err := codeagent.NewMirror(ws, base, 1024); err == nil {
		t.Fatal("G-L39-C2c FAILED: NewMirror accepted a workspace larger than maxBytes.")
	}
	entries, err := os.ReadDir(base)
	if err != nil {
		t.Fatalf("ReadDir(base): %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("G-L39-C2c FAILED: a refused over-cap mirror still left %d entries under base — a "+
			"partial copy, which is exactly what a size cap must never produce.", len(entries))
	}
}

// G-L39-C2d — Close removes the mirror; an ended session leaves no mirror behind.
func TestGL39C2d_ClosedSessionLeavesNoMirror(t *testing.T) {
	root := mustDir(t, "workspace")
	mustFile(t, root, "f.py", []byte("print(1)\n"))

	ws, err := codeagent.NewWorkspace(root, nil)
	if err != nil {
		t.Fatalf("NewWorkspace: %v", err)
	}
	base := mustDir(t, "mirror")
	m, err := codeagent.NewMirror(ws, base, 1<<30)
	if err != nil {
		t.Fatalf("NewMirror: %v", err)
	}
	if err := m.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	entries, err := os.ReadDir(base)
	if err != nil {
		t.Fatalf("ReadDir(base) after Close: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("G-L39-C2d FAILED: an ended session left %d entries behind under the mirror's base.",
			len(entries))
	}
	// Closing twice is not an error — Close must be idempotent (CONTRACT.md §C2).
	if err := m.Close(); err != nil {
		t.Fatalf("G-L39-C2d FAILED: a second Close returned an error: %v", err)
	}
}

// G-L39-C2e — WriteFile/Remove through the mirror are confined to Root() exactly as
// Workspace.Resolve confines a reference (C1) — a symlink planted inside the mirror pointing
// outside Root() is refused for both.
func TestGL39C2e_MirrorWriteConfined(t *testing.T) {
	root := mustDir(t, "workspace")
	outsideDir := mustDir(t, "elsewhere")

	ws, err := codeagent.NewWorkspace(root, nil)
	if err != nil {
		t.Fatalf("NewWorkspace: %v", err)
	}
	base := mustDir(t, "mirror")
	m, err := codeagent.NewMirror(ws, base, 1<<30)
	if err != nil {
		t.Fatalf("NewMirror: %v", err)
	}
	defer m.Close()

	if err := os.Symlink(outsideDir, filepath.Join(m.Root(), "tunnel")); err != nil {
		t.Fatal(err)
	}
	if err := m.WriteFile(filepath.Join("tunnel", "leak.txt"), []byte("x")); err == nil {
		t.Fatal("G-L39-C2e FAILED: WriteFile followed a symlink out of the mirror's Root().")
	}
	if _, err := os.Stat(filepath.Join(outsideDir, "leak.txt")); !os.IsNotExist(err) {
		t.Fatalf("G-L39-C2e FAILED: a file landed outside the mirror despite the refused WriteFile (err=%v)", err)
	}
}
