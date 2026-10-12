package codeagent

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// ErrAppliancePath and ErrNotADirectory are NewWorkspace's two non-cap refusal sentinels (C1,
// 24CODE-P10a). cmd/scd checks these with errors.Is — through openWorkspace's own wrapping — to
// answer POST /v1/code/workspace's 422 with the CLOSED refusal code docs/07 rev 4 names, rather than
// parsing prose. (The third code, over-cap, is NewMirror's own sentinel in mirror.go — a different
// package-level check, run after this one.)
var (
	ErrAppliancePath = errors.New("codeagent: workspace root is, or lies under, a forbidden appliance path")
	ErrNotADirectory = errors.New("codeagent: workspace root does not exist or is not a directory")
)

// Workspace is the operator's chosen folder, registered by absolute path. Nothing in this package
// ever opens Root() for WRITE — Resolve only ever answers "what real file does this reference name,"
// for the mirror build (C2) and for display. The operator's own folder is read from, never written
// to, anywhere in this package; writing to it is apply's job alone (C6, a later unit, through a
// wholly different door).
type Workspace struct {
	root string // EvalSymlinks-resolved, identity-checked against forbidden at registration
}

// NewWorkspace registers root. It refuses a root that does not exist or is not a directory, and a
// root that, once resolved, IS or lies under any path in forbidden — compared by file IDENTITY
// (withinByIdentity), never by string prefix, so a symlink alias or a different-case spelling of a
// forbidden path on a case-insensitive volume is caught exactly as the literal spelling would be.
// forbidden is supplied by the CALLER (the cmd/scd wiring that knows the run dir, the store path, the
// loadout path, the app bundle path, and ~/.superconductor) — this package does not hardcode them.
func NewWorkspace(root string, forbidden []string) (Workspace, error) {
	fi, err := os.Stat(root)
	if err != nil {
		return Workspace{}, fmt.Errorf("%w: %q: %w", ErrNotADirectory, root, err)
	}
	if !fi.IsDir() {
		return Workspace{}, fmt.Errorf("%w: %q is not a directory", ErrNotADirectory, root)
	}
	real, err := filepath.EvalSymlinks(root)
	if err != nil {
		return Workspace{}, fmt.Errorf("codeagent: workspace root %q: cannot resolve: %w", root, err)
	}
	for _, f := range forbidden {
		if f == "" {
			continue
		}
		if withinByIdentity(real, f) {
			return Workspace{}, fmt.Errorf("%w: %q", ErrAppliancePath, root)
		}
	}
	return Workspace{root: real}, nil
}

// Root returns the registered, resolved workspace root.
func (w Workspace) Root() string { return w.root }

// Resolve answers the REAL file a reference names, confined to Root(). ref may use `..`, a doubled
// separator, or name a path through a symlink anywhere in the chain (leaf or ancestor); the answer is
// still confined — a resolved identity outside Root() is refused, for read and for write alike, since
// Resolve is the only door either a reader or a future writer (C4, C6) goes through to turn "a
// reference" into "a real path."
func (w Workspace) Resolve(ref string) (string, error) {
	return confine(w.root, ref)
}
