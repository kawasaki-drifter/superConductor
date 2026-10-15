// Package codeagent is the workspace half of CODE (L3.9): a root-confined operator folder (C1), a
// per-session appliance-owned mirror every tool effect lands in instead of the operator's real
// folder (C2), and a check runner that executes inside the L1.2 jail from a closed enum (C7). It
// imports only superconductor/services/sandbox (frozen, unamended) and nothing from
// superconductor/services/knowledge or superconductor/api/grounding — C3's isolation starts at the
// import graph, though the import graph alone is not what C3's gate certifies (gates/L3.9/CONTRACT.md
// §C3: a type-surface witness and a jail-enforcement witness, neither sufficient alone).
//
// Confinement — for a Workspace reference (C1), a Mirror effect (C2), or a check's script path (C7)
// — is always by file IDENTITY, walked ancestor by ancestor with os.SameFile, never by comparing
// resolved strings: filepath.EvalSymlinks corrects a symlink component but not a non-symlink
// component's casing, so on a case-insensitive-but-case-preserving volume (this product's target) two
// spellings of the same real directory produce two different canonical strings. One confine helper is
// used everywhere in this package so there is exactly one algorithm to get right.
package codeagent

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// confine resolves ref relative to rootReal (itself already EvalSymlinks-resolved) and returns the
// real path it names, refusing anything whose resolved identity is not rootReal itself or a
// descendant of it — by walking every existing ancestor's symlinks via filepath.EvalSymlinks and then
// checking identity, never a string prefix. A ref naming a not-yet-existing leaf is not refused for
// that reason alone: every path component ABOVE the missing leaf must already exist and resolve
// inside rootReal, and the missing trailing components are reappended literally (there is nothing on
// disk there yet for a symlink to redirect).
func confine(rootReal, ref string) (string, error) {
	if strings.TrimSpace(ref) == "" {
		// An empty or whitespace-only ref is never "the root itself" — filepath.Join(rootReal, "") IS
		// rootReal, so without this guard a caller that forgot its argument silently gets handed the
		// whole workspace back (D-17, `D-C9`, `24CODE-P47`). Refuse outright, naming the actual problem,
		// rather than letting it fail downstream as a confusing directory-read or no-such-file error.
		return "", fmt.Errorf("codeagent: path required")
	}
	joined := filepath.Join(rootReal, ref)
	rel, err := filepath.Rel(rootReal, joined)
	if err != nil {
		return "", fmt.Errorf("codeagent: cannot relate %q to the workspace root: %w", ref, err)
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("codeagent: reference %q resolves outside the workspace root", ref)
	}

	dir := joined
	var trailing []string
	for {
		if _, err := os.Lstat(dir); err == nil {
			break
		} else if !os.IsNotExist(err) {
			return "", fmt.Errorf("codeagent: cannot stat %q: %w", dir, err)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("codeagent: reference %q names no path reachable under the workspace", ref)
		}
		trailing = append([]string{filepath.Base(dir)}, trailing...)
		dir = parent
	}

	real, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return "", fmt.Errorf("codeagent: cannot resolve %q: %w", dir, err)
	}
	if !withinByIdentity(real, rootReal) {
		return "", fmt.Errorf("codeagent: reference %q resolves outside the workspace root", ref)
	}
	return filepath.Join(append([]string{real}, trailing...)...), nil
}

// withinByIdentity reports whether candidate IS root or lies under it, walking candidate's ancestor
// chain and comparing each level against root by os.SameFile (device+inode identity) — sound across a
// symlink alias or a case-folding spelling of the same real directory, where a string comparison of
// two independently-resolved paths is not.
func withinByIdentity(candidate, root string) bool {
	rootFi, err := os.Stat(root)
	if err != nil {
		return false
	}
	cur := candidate
	for {
		if fi, err := os.Stat(cur); err == nil && os.SameFile(fi, rootFi) {
			return true
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return false
		}
		cur = parent
	}
}
