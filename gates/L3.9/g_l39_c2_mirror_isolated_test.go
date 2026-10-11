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

// G-L39-C2f — the OTHER direction from G-L39-C2e: a symlink planted INSIDE THE WORKSPACE, BEFORE
// NewMirror ever runs, must not have its target dereferenced during construction. G-L39-C2e proves
// WriteFile/Remove refuse a symlink once the mirror already exists; this proves NewMirror's own
// copy step is held to the same rule building it. 24CODE-P1 (AUDIT-FINDINGS-2026-10-12-CODE-L3.9-C2.md):
// `copyTree` called `os.ReadFile` on every walked entry with no `confine` check, so a workspace
// symlink to an outside file was silently materialized inside the mirror as a plain file carrying
// the target's exact bytes — exactly the content C3 names as forbidden from ever reaching "a mirror
// file." Refusing construction outright is an allowed response (CONTRACT §C2); the failure mode
// this gate exists to catch is a SILENT dereference, not a refusal.
func TestGL39C2f_ConstructionNeverDereferencesWorkspaceSymlink(t *testing.T) {
	root := mustDir(t, "workspace")
	outsideDir := mustDir(t, "elsewhere")
	canary := []byte("TOP SECRET CANARY CONTENT 24CODE-P1\n")
	mustFile(t, outsideDir, "secret.txt", canary)

	if err := os.Symlink(filepath.Join(outsideDir, "secret.txt"), filepath.Join(root, "innocuous.txt")); err != nil {
		t.Fatal(err)
	}

	ws, err := codeagent.NewWorkspace(root, nil)
	if err != nil {
		t.Fatalf("NewWorkspace: %v", err)
	}
	base := mustDir(t, "mirror")
	m, err := codeagent.NewMirror(ws, base, 1<<30)
	if err != nil {
		// A refusal to build the mirror at all is a legitimate response to an unresolvable
		// symlink — nothing leaked, nothing to check further.
		return
	}
	defer m.Close()

	got, readErr := os.ReadFile(filepath.Join(m.Root(), "innocuous.txt"))
	if readErr == nil && string(got) == string(canary) {
		t.Fatalf("G-L39-C2f FAILED: NewMirror dereferenced a symlink planted inside the workspace and "+
			"materialized the OUTSIDE file's exact bytes inside the mirror as a plain file — %q now "+
			"reads %q.", filepath.Join(m.Root(), "innocuous.txt"), got)
	}
}

// G-L39-C2g — the byte cap NewMirror enforces must agree with what the copy step would actually
// read: a workspace whose only content is a symlink to a far-over-cap OUTSIDE file must not let
// NewMirror succeed while that outside content sits materialized under base, 100x over the stated
// cap. 24CODE-P1: `treeSize` summed `d.Info().Size()` (an `Lstat` — the symlink's own few bytes),
// while `copyTree` read through it via `os.ReadFile` (a full dereference) — the cap and the copy
// disagreed about what the entry "is."
func TestGL39C2g_CapMeasuresWhatConstructionWouldRead(t *testing.T) {
	root := mustDir(t, "workspace")
	outsideDir := mustDir(t, "elsewhere")
	big := make([]byte, 10_000)
	mustFile(t, outsideDir, "big.bin", big)
	if err := os.Symlink(filepath.Join(outsideDir, "big.bin"), filepath.Join(root, "link.bin")); err != nil {
		t.Fatal(err)
	}

	ws, err := codeagent.NewWorkspace(root, nil)
	if err != nil {
		t.Fatalf("NewWorkspace: %v", err)
	}
	base := mustDir(t, "mirror")
	m, err := codeagent.NewMirror(ws, base, 100)
	if err != nil {
		// Refusing (the symlink's target is over cap, or the symlink itself is refused outright)
		// is a legitimate response — nothing materialized, nothing to check further.
		return
	}
	defer m.Close()

	var total int64
	_ = filepath.WalkDir(m.Root(), func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() {
			return walkErr
		}
		info, infoErr := d.Info()
		if infoErr != nil {
			return infoErr
		}
		total += info.Size()
		return nil
	})
	if total > 100 {
		t.Fatalf("G-L39-C2g FAILED: NewMirror(maxBytes=100) SUCCEEDED with %d bytes materialized under "+
			"its root — the cap measured the workspace symlink's own (tiny) size while the copy step "+
			"dereferenced it to the full %d-byte outside file, 100x over the stated cap.", total, len(big))
	}
}
