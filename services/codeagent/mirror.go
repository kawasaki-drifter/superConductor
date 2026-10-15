package codeagent

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
)

// ErrOverCap is NewMirror's refusal when the workspace exceeds maxBytes — the third of POST
// /v1/code/workspace's three closed refusal codes (docs/07 rev 4, 24CODE-P10a); the other two,
// appliance-path and not-a-directory, are Workspace's own sentinels in workspace.go.
var ErrOverCap = errors.New("codeagent: workspace exceeds the mirror byte cap")

// Mirror is a per-session, appliance-owned copy of a Workspace. It takes its base directory from the
// CALLER — exactly sandbox.WithWorkBase's shape, for the same reason: the caller (cmd/scd, a later
// round) owns the run-dir tree that boot-sweep and zeroize already reach, and Mirror must land inside
// it rather than inventing a second destroyable location.
//
// mu/closed are the generation state 24CODE-P4 found missing (CONTRACT §C13's amendment,
// G-L39-C13d): WriteFile, Remove and Close all take mu, so whichever actually runs first is the one
// that decides the mirror's end state — a write racing a Close either lands and is then swept by the
// Close that follows it, or is refused outright by the Close that preceded it. Either order, nothing
// written through a pre-Close handle survives.
type Mirror struct {
	mu     sync.Mutex
	root   string // EvalSymlinks-resolved base, confined identically to a Workspace root
	closed bool
}

// NewMirror builds base as a copy of ws.Root(). base must be a caller-supplied, already-existing
// EMPTY directory. If ws.Root()'s total byte size exceeds maxBytes, NewMirror refuses IN PLAIN WORDS
// and creates NOTHING under base — never a partial copy a caller could mistake for a complete one.
func NewMirror(ws Workspace, base string, maxBytes int64) (*Mirror, error) {
	if base == "" {
		return nil, fmt.Errorf("codeagent: NewMirror needs a base directory")
	}
	fi, err := os.Stat(base)
	if err != nil {
		return nil, fmt.Errorf("codeagent: NewMirror base %q: %w", base, err)
	}
	if !fi.IsDir() {
		return nil, fmt.Errorf("codeagent: NewMirror base %q is not a directory", base)
	}
	entries, err := os.ReadDir(base)
	if err != nil {
		return nil, fmt.Errorf("codeagent: NewMirror base %q: %w", base, err)
	}
	if len(entries) != 0 {
		return nil, fmt.Errorf("codeagent: NewMirror base %q is not empty", base)
	}

	total, err := treeSize(ws.Root())
	if err != nil {
		return nil, fmt.Errorf("codeagent: NewMirror: measuring workspace size: %w", err)
	}
	if total > maxBytes {
		return nil, fmt.Errorf("%w: workspace is %d bytes, exceeds the %d byte cap — refusing, nothing created under %q", ErrOverCap, total, maxBytes, base)
	}

	if err := copyTree(ws.Root(), base); err != nil {
		return nil, fmt.Errorf("codeagent: NewMirror: copying workspace: %w", err)
	}
	real, err := filepath.EvalSymlinks(base)
	if err != nil {
		return nil, fmt.Errorf("codeagent: NewMirror: resolving base %q: %w", base, err)
	}
	return &Mirror{root: real}, nil
}

// Root returns the mirror's resolved root directory.
func (m *Mirror) Root() string { return m.root }

// WriteFile confines rel to Root() by the SAME rule as Workspace.Resolve (identity-walked, not
// string-prefixed) and writes data there, creating any missing parent directories inside Root().
// Refuses once Close has run (24CODE-P4, G-L39-C13d) — a handle obtained before Close must not be
// able to resurrect content through it afterward, for a caller already holding the pointer, not only
// for a caller that goes through Sessions again.
func (m *Mirror) WriteFile(rel string, data []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return fmt.Errorf("codeagent: WriteFile: mirror is closed — the session has ended")
	}
	p, err := confine(m.root, rel)
	if err != nil {
		return fmt.Errorf("codeagent: WriteFile: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return fmt.Errorf("codeagent: WriteFile: %w", err)
	}
	if err := os.WriteFile(p, data, 0o644); err != nil {
		return fmt.Errorf("codeagent: WriteFile: %w", err)
	}
	return nil
}

// Remove confines rel to Root() exactly as WriteFile does, then removes it. Refuses once Close has
// run, same rule as WriteFile.
func (m *Mirror) Remove(rel string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return fmt.Errorf("codeagent: Remove: mirror is closed — the session has ended")
	}
	p, err := confine(m.root, rel)
	if err != nil {
		return fmt.Errorf("codeagent: Remove: %w", err)
	}
	if err := os.RemoveAll(p); err != nil {
		return fmt.Errorf("codeagent: Remove: %w", err)
	}
	return nil
}

// Close empties Root()'s contents. Mirror content is never mission-derived plaintext (C3: no corpus
// route exists to put any there), so there is no TRACKB-SEAL-shaped secure-overwrite obligation on
// it; a plain removal is the honest state an ended session leaves. Idempotent: closing twice, or
// closing an already-empty root, is not an error. It empties Root() rather than removing it, so a
// caller holding the base path can still observe "the session left nothing behind" without the
// directory itself vanishing out from under it.
func (m *Mirror) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.closed = true
	entries, err := os.ReadDir(m.root)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("codeagent: Close: %w", err)
	}
	for _, e := range entries {
		if err := os.RemoveAll(filepath.Join(m.root, e.Name())); err != nil {
			return fmt.Errorf("codeagent: Close: %w", err)
		}
	}
	return nil
}

// DigestTree reports a content digest per path relative to root, used to compare the operator's REAL
// folder against this mirror (the "byte-identical until apply" property) and, later, as the
// base-digest half of a change-set (C6).
func DigestTree(root string) (map[string]string, error) {
	out := map[string]string{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		out[rel] = hex.EncodeToString(sum[:])
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("codeagent: DigestTree(%q): %w", root, err)
	}
	return out, nil
}

// treeSize sums the byte size of every regular file under root. A symlink is never followed — its
// entry is skipped entirely, by the same rule copyTree skips it (24CODE-P1): the cap must measure
// exactly what the copy step will actually read, and the copy step never dereferences a workspace
// symlink.
func treeSize(root string) (int64, error) {
	var total int64
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || d.Type()&fs.ModeSymlink != 0 {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		total += info.Size()
		return nil
	})
	return total, err
}

// copyTree copies every regular file and directory under src into dst, which must already exist. A
// symlink is skipped, never dereferenced (24CODE-P1): a workspace symlink to an outside file must not
// have its target's bytes materialized inside the mirror as a plain file (CONTRACT §C2's Forbidden
// list) — the same rule WriteFile/Remove already enforce via confine() for a symlink planted after
// construction.
func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		if d.Type()&fs.ModeSymlink != 0 {
			return nil
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			if rel == "." {
				return nil
			}
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
}
