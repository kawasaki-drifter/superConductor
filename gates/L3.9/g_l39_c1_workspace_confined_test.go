//go:build gate

// Gate L3.9/C1 — the workspace is root-confined. docs/design/L3.9-L5.8-code-surface.md C1 ·
// CONTRACT.md §C1.
//
// Written before the implementation, against ../CONTRACT.md, without reading any code. If this
// file does not compile, the signature drifted and the gate is RED. That IS the signature check.
//
// Deliberately NOT gated here: the live-jail half of "a symlink is refused for read AND write" —
// that an actual read/write attempt through the jail is denied — is C7's and C3's livegate
// witness (RunCheck only exists once C7 does). This file gates the Workspace/Resolve layer on
// its own terms: does the PATH ANSWER Resolve gives ever point outside Root(), by any means.
package l39

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"superconductor/services/codeagent"
)

// G-L39-C1a — registration refuses a non-directory root.
func TestGL39C1a_NonDirectoryRootRefused(t *testing.T) {
	dir := mustDir(t)
	f := mustFile(t, dir, "not-a-dir.txt", []byte("x"))
	if _, err := codeagent.NewWorkspace(f, nil); err == nil {
		t.Fatal("G-L39-C1a FAILED: NewWorkspace accepted a plain FILE as the workspace root.")
	}
}

// G-L39-C1b — registration refuses a root that IS one of the appliance's own paths, including
// when the match is only visible by file IDENTITY (a symlink alias), not by string comparison.
//
// This is the defect CONTRACT.md §C1 names: a containment/exclusion check done by comparing
// resolved STRINGS is unsound whenever two different strings can resolve to the SAME real
// directory — which a symlink demonstrates portably (case-folding, CONTRACT.md's other named
// vector, is covered separately below because it needs a case-insensitive volume to reproduce).
func TestGL39C1b_ForbiddenMatchedByIdentityNotString(t *testing.T) {
	parent := mustDir(t)
	storeReal := filepath.Join(parent, "store")
	if err := os.MkdirAll(storeReal, 0o755); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(parent, "store-alias")
	if err := os.Symlink(storeReal, alias); err != nil {
		t.Fatal(err)
	}

	// The forbidden set names storeReal (as the real wiring would — the appliance knows its own
	// store path by its real, canonical location). Registering the ALIAS, a lexically distinct
	// string pointing at the identical directory, must be refused exactly as registering
	// storeReal directly would be.
	if _, err := codeagent.NewWorkspace(alias, []string{storeReal}); err == nil {
		t.Fatal("G-L39-C1b FAILED: NewWorkspace registered a symlink ALIAS of a forbidden path. " +
			"The exclusion is unsound if it compares resolved strings instead of file identity — " +
			"this is the lexical-containment mistake services/knowledge's withinDir comment warns " +
			"this project has already made twice.")
	}
	// And the direct spelling is refused too — the alias case is not substituting for this one.
	if _, err := codeagent.NewWorkspace(storeReal, []string{storeReal}); err == nil {
		t.Fatal("G-L39-C1b FAILED: NewWorkspace registered the forbidden path directly.")
	}
}

// G-L39-C1c — registration refuses a root reachable from a forbidden path only by a DIFFERENT
// case spelling, on a volume where that spelling resolves to the same real directory. Skipped,
// honestly, on a case-SENSITIVE volume, where the two spellings are simply two different paths
// and the attack this sub-gate targets cannot be constructed — CONTRACT.md records this as a
// real, filesystem-dependent vector, not a hypothetical, and the skip says so rather than
// silently passing on a volume that cannot exercise it.
func TestGL39C1c_ForbiddenMatchedAcrossCaseFolding(t *testing.T) {
	parent := mustDir(t)
	storeReal := filepath.Join(parent, "Store")
	if err := os.MkdirAll(storeReal, 0o755); err != nil {
		t.Fatal(err)
	}
	altCase := filepath.Join(parent, "sTORE")
	fi1, err1 := os.Stat(storeReal)
	fi2, err2 := os.Stat(altCase)
	if err1 != nil || err2 != nil || !os.SameFile(fi1, fi2) {
		t.Skip("G-L39-C1c SKIPPED: this volume is case-sensitive (the differently-cased path did " +
			"not resolve to the same directory) — the case-folding vector CONTRACT.md §C1 names " +
			"cannot be constructed here. Run on the product's target (case-insensitive APFS) to " +
			"exercise it.")
	}
	if _, err := codeagent.NewWorkspace(altCase, []string{storeReal}); err == nil {
		t.Fatal("G-L39-C1c FAILED: NewWorkspace registered a forbidden path reachable only by a " +
			"different-case spelling. filepath.EvalSymlinks does not correct a non-symlink " +
			"component's case, so a string comparison of resolved paths misses this on a " +
			"case-insensitive-but-case-preserving volume — the exact volume this product ships on.")
	}
}

// G-L39-C1d — Resolve refuses a reference that escapes Root() via `..`.
func TestGL39C1d_TraversalRefused(t *testing.T) {
	root := mustDir(t, "workspace")
	outside := mustFile(t, filepath.Dir(root), "secret.txt", []byte("outside"))
	_ = outside

	ws, err := codeagent.NewWorkspace(root, nil)
	if err != nil {
		t.Fatalf("NewWorkspace: %v", err)
	}
	if _, err := ws.Resolve("../secret.txt"); err == nil {
		t.Fatal("G-L39-C1d FAILED: Resolve answered a path for a `..` reference that escapes Root().")
	}
}

// G-L39-C1e — Resolve refuses a reference through a symlink PLANTED INSIDE the workspace that
// points outside Root(), whether the symlink is the leaf of the reference or an ancestor
// directory the reference walks through.
func TestGL39C1e_InteriorSymlinkEscapeRefused(t *testing.T) {
	root := mustDir(t, "workspace")
	outsideDir := mustDir(t, "elsewhere")
	outsideFile := mustFile(t, outsideDir, "secret.txt", []byte("outside"))

	ws, err := codeagent.NewWorkspace(root, nil)
	if err != nil {
		t.Fatalf("NewWorkspace: %v", err)
	}

	// Leaf symlink: workspace/leak -> outsideFile
	if err := os.Symlink(outsideFile, filepath.Join(root, "leak")); err != nil {
		t.Fatal(err)
	}
	if _, err := ws.Resolve("leak"); err == nil {
		t.Fatal("G-L39-C1e FAILED: Resolve followed a leaf symlink pointing outside Root().")
	}

	// Ancestor symlink: workspace/tunnel -> outsideDir, reference walks through it.
	if err := os.Symlink(outsideDir, filepath.Join(root, "tunnel")); err != nil {
		t.Fatal(err)
	}
	if _, err := ws.Resolve(filepath.Join("tunnel", "secret.txt")); err == nil {
		t.Fatal("G-L39-C1e FAILED: Resolve followed an ANCESTOR symlink (not the leaf) to escape Root().")
	}
}

// G-L39-C1f — the both-half guard: an ORDINARY nested reference, with no trickery anywhere in
// it, is served. Without this, a Resolve that refuses everything passes a/b/c/d/e vacuously.
func TestGL39C1f_OrdinaryNestedFileServed(t *testing.T) {
	root := mustDir(t, "workspace")
	want := mustFile(t, root, filepath.Join("src", "pkg", "main.go"), []byte("package main"))
	realWant, err := filepath.EvalSymlinks(want)
	if err != nil {
		t.Fatal(err)
	}

	ws, err := codeagent.NewWorkspace(root, nil)
	if err != nil {
		t.Fatalf("NewWorkspace: %v", err)
	}
	got, err := ws.Resolve(filepath.Join("src", "pkg", "main.go"))
	if err != nil {
		t.Fatalf("G-L39-C1f FAILED: Resolve refused an ordinary nested reference: %v", err)
	}
	if got != realWant && !strings.EqualFold(got, realWant) {
		t.Fatalf("G-L39-C1f FAILED: Resolve answered %q, want the real file %q", got, realWant)
	}
}

// G-L39-C1g — Root() reports the registered directory; Resolve of "." (the root itself) is
// served, not refused as an escape of itself.
func TestGL39C1g_RootItselfServed(t *testing.T) {
	root := mustDir(t, "workspace")
	ws, err := codeagent.NewWorkspace(root, nil)
	if err != nil {
		t.Fatalf("NewWorkspace: %v", err)
	}
	if ws.Root() == "" {
		t.Fatal("G-L39-C1g FAILED: Root() returned empty for a registered workspace.")
	}
	if _, err := ws.Resolve("."); err != nil {
		t.Fatalf("G-L39-C1g FAILED: Resolve(\".\") refused the workspace root itself: %v", err)
	}
}
