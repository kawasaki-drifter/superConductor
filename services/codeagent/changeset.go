package codeagent

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// FileOp is the closed vocabulary for a change-set entry's operation — shared with EditOp (C4).
type FileOp string

const (
	OpCreate FileOp = "create"
	OpModify FileOp = "modify"
	OpDelete FileOp = "delete"
)

// noteEntry is what ChangeSet remembers per noted path: the LATEST op/content, never a replay of
// every intermediate edit.
type noteEntry struct {
	op FileOp
}

// ChangeSet accumulates, per file, the BASE digest (the workspace's content at the moment the
// session's mirror was built, taken ONCE at construction) against which Apply checks staleness,
// plus which files changed.
type ChangeSet struct {
	mu     sync.Mutex
	wsRoot string            // ws.Root() at construction time, for rendering a diff's "before" side
	base   map[string]string // rel -> base digest, taken once from ws at NewChangeSet time
	noted  map[string]noteEntry
}

// NewChangeSet snapshots ws's current DigestTree as the base. Called ONCE, before any tool runs.
func NewChangeSet(ws Workspace) (*ChangeSet, error) {
	base, err := DigestTree(ws.Root())
	if err != nil {
		return nil, fmt.Errorf("codeagent: NewChangeSet: %w", err)
	}
	return &ChangeSet{wsRoot: ws.Root(), base: base, noted: map[string]noteEntry{}}, nil
}

// Note records that rel changed in m, by op. A second Note for the same rel keeps the FIRST base
// digest (it is a fact about ws, not about how many times the mirror was touched) and reflects the
// LATEST op.
func (cs *ChangeSet) Note(m *Mirror, op FileOp, rel string) error {
	if _, err := confine(m.root, rel); err != nil && op != OpDelete {
		// A delete may note a path the mirror no longer has (it was just removed) — confine still
		// has to accept the rel's shape even though the leaf is gone; confine already tolerates a
		// missing leaf as long as every ancestor exists, which is the case for a just-removed file.
		return fmt.Errorf("codeagent: Note(%q): %w", rel, err)
	}
	cs.mu.Lock()
	defer cs.mu.Unlock()
	cs.noted[rel] = noteEntry{op: op}
	return nil
}

// ChangeFile is one change-set row — the wire shape's own fields (docs/07 Code envelope
// change_set.files[]), always COMPUTED, never hand-assembled by any caller.
type ChangeFile struct {
	Path       string `json:"path"`
	Op         FileOp `json:"op"`
	BaseDigest string `json:"base_digest"`
	NewDigest  string `json:"new_digest"`
	Diff       string `json:"diff"`
}

// Files renders every noted path's current ChangeFile from m's PRESENT content (never a value
// cached at Note time).
func (cs *ChangeSet) Files(m *Mirror) ([]ChangeFile, error) {
	cs.mu.Lock()
	noted := make(map[string]noteEntry, len(cs.noted))
	for rel, e := range cs.noted {
		noted[rel] = e
	}
	cs.mu.Unlock()

	rels := make([]string, 0, len(noted))
	for rel := range noted {
		rels = append(rels, rel)
	}
	sort.Strings(rels)

	out := make([]ChangeFile, 0, len(rels))
	for _, rel := range rels {
		f, err := cs.renderFile(m, rel, noted[rel])
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, nil
}

// fileFor renders rel's current ChangeFile in isolation — the single-path counterpart to Files,
// used by Apply so that one UNREQUESTED noted path's broken mirror entry cannot refuse a call
// that never named it (G-L39-C6h, 24CODE-P9). noted reports whether rel was noted at all; err is
// only ever non-nil when noted is true (a noted-but-unreadable path).
func (cs *ChangeSet) fileFor(m *Mirror, rel string) (f ChangeFile, noted bool, err error) {
	cs.mu.Lock()
	e, ok := cs.noted[rel]
	cs.mu.Unlock()
	if !ok {
		return ChangeFile{}, false, nil
	}
	f, err = cs.renderFile(m, rel, e)
	return f, true, err
}

// renderFile is Files' and fileFor's shared per-path body: rel's ChangeFile from m's PRESENT
// content for the given noteEntry, never a value cached at Note time.
func (cs *ChangeSet) renderFile(m *Mirror, rel string, e noteEntry) (ChangeFile, error) {
	baseDigest := cs.base[rel] // "" if the path did not exist in the base snapshot (a create)
	var newDigest, diffText string
	var baseBytes, newBytes []byte
	if e.op != OpDelete {
		p, err := confine(m.root, rel)
		if err != nil {
			return ChangeFile{}, fmt.Errorf("codeagent: Files(%q): %w", rel, err)
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return ChangeFile{}, fmt.Errorf("codeagent: Files(%q): %w", rel, err)
		}
		newBytes = data
		sum := sha256.Sum256(data)
		newDigest = hex.EncodeToString(sum[:])
	}
	if baseDigest != "" {
		baseBytes, _ = cs.workspaceBaseBytes(rel)
	}
	diffText = unifiedDiff(rel, baseBytes, newBytes, e.op)
	return ChangeFile{
		Path:       rel,
		Op:         e.op,
		BaseDigest: baseDigest,
		NewDigest:  newDigest,
		Diff:       diffText,
	}, nil
}

// ID derives cs's change-set identifier from the CURRENT Files(m) set: sha256, hex-encoded, of
// each ChangeFile's Path/Op/BaseDigest/NewDigest/Diff, concatenated (with a separator so no two
// field boundaries can collide) in Files(m)'s own sort order. Recomputed from Files(m) on every
// call — never cached — so two calls with no intervening change converge on the same string, and
// two independently constructed ChangeSets over byte-identical content converge on the same
// string too, because neither depends on anything but Files(m)'s own fields.
func (cs *ChangeSet) ID(m *Mirror) (string, error) {
	files, err := cs.Files(m)
	if err != nil {
		return "", fmt.Errorf("codeagent: ID: %w", err)
	}
	h := sha256.New()
	for _, f := range files {
		fmt.Fprintf(h, "%s\x00%s\x00%s\x00%s\x00%s\x00", f.Path, f.Op, f.BaseDigest, f.NewDigest, f.Diff)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// workspaceBaseBytes reads rel's ORIGINAL bytes from the workspace root captured at
// NewChangeSet time, for rendering a diff's "before" side — ChangeSet's own base map stores only
// digests (the staleness check's currency), so the "before" bytes are read from the workspace
// directly, once, here. A path absent from the base workspace (a create) has no "before" side.
func (cs *ChangeSet) workspaceBaseBytes(rel string) ([]byte, error) {
	p, err := confine(cs.wsRoot, rel)
	if err != nil {
		return nil, nil
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return nil, nil
	}
	return data, nil
}

// unifiedDiff renders a minimal, honest diff header + full before/after bodies — not a
// line-by-line LCS diff (no gate requires one; CONTRACT.md only requires the header beyond for a
// delete, and "diffed bytes" to equal "applied bytes", which this format preserves losslessly).
func unifiedDiff(rel string, before, after []byte, op FileOp) string {
	var b strings.Builder
	fmt.Fprintf(&b, "--- a/%s\n+++ b/%s\n", rel, rel)
	if op == OpDelete {
		return b.String()
	}
	for _, line := range strings.SplitAfter(string(before), "\n") {
		if line == "" {
			continue
		}
		b.WriteString("-" + line)
		if !strings.HasSuffix(line, "\n") {
			b.WriteString("\n")
		}
	}
	for _, line := range strings.SplitAfter(string(after), "\n") {
		if line == "" {
			continue
		}
		b.WriteString("+" + line)
		if !strings.HasSuffix(line, "\n") {
			b.WriteString("\n")
		}
	}
	return b.String()
}

// ApplyRefusal is one file's apply (or revert) refusal.
type ApplyRefusal struct {
	Path, Reason string
}

// ApplyRecord is what Apply returns and what Revert consumes.
type ApplyRecord struct {
	Applied []string
	Refused []ApplyRefusal
	before  map[string][]byte // nil entry == the path did not exist before Apply wrote it (a create)
	after   map[string][]byte // nil entry == Apply deleted the path (should not exist post-apply)
}

// Apply writes cs's selected files into ws, one file at a time, refusing a stale or
// outside-root or not-in-change-set path independently, before anything is written for that
// file. Every write that proceeds is atomic (temp + rename).
func Apply(ws Workspace, cs *ChangeSet, m *Mirror, paths []string) (ApplyRecord, error) {
	rec := ApplyRecord{before: map[string][]byte{}, after: map[string][]byte{}}
	for _, path := range paths {
		f, noted, err := cs.fileFor(m, path)
		if !noted {
			rec.Refused = append(rec.Refused, ApplyRefusal{Path: path, Reason: "not-in-change-set"})
			continue
		}
		if err != nil {
			// The closed wire vocabulary (docs/07, CONTRACT.md §C6) is stale | outside-root |
			// not-in-change-set — no fourth reason exists for "this noted path's own mirror
			// entry is unreadable". "stale" is the closest fit: the session's record of this
			// path's content can no longer be trusted. Only reachable via the race CONTRACT.md
			// §Holes item 6 names (an unsynchronized Close/Remove on the REQUESTED path itself,
			// not the unrelated-path case G-L39-C6h gates) — not exercised by any current gate.
			rec.Refused = append(rec.Refused, ApplyRefusal{Path: path, Reason: "stale"})
			continue
		}
		target, err := ws.Resolve(path)
		if err != nil {
			rec.Refused = append(rec.Refused, ApplyRefusal{Path: path, Reason: "outside-root"})
			continue
		}

		curBytes, curErr := os.ReadFile(target)
		var curDigest string
		exists := curErr == nil
		if exists {
			sum := sha256.Sum256(curBytes)
			curDigest = hex.EncodeToString(sum[:])
		}
		if f.BaseDigest != "" {
			if !exists || curDigest != f.BaseDigest {
				rec.Refused = append(rec.Refused, ApplyRefusal{Path: path, Reason: "stale"})
				continue
			}
		} else if exists {
			// base digest empty means "did not exist in the base snapshot" (a create) — if the
			// workspace now has a file there that the session never saw, that is also a race.
			rec.Refused = append(rec.Refused, ApplyRefusal{Path: path, Reason: "stale"})
			continue
		}

		if exists {
			rec.before[path] = curBytes
		} else {
			rec.before[path] = nil
		}

		if f.Op == OpDelete {
			if err := os.Remove(target); err != nil && !os.IsNotExist(err) {
				return ApplyRecord{}, fmt.Errorf("codeagent: Apply(%q): removing: %w", path, err)
			}
			rec.after[path] = nil
		} else {
			mirrorPath, err := confine(m.root, path)
			if err != nil {
				return ApplyRecord{}, fmt.Errorf("codeagent: Apply(%q): %w", path, err)
			}
			data, err := os.ReadFile(mirrorPath)
			if err != nil {
				return ApplyRecord{}, fmt.Errorf("codeagent: Apply(%q): reading mirror: %w", path, err)
			}
			if err := atomicWrite(target, data); err != nil {
				return ApplyRecord{}, fmt.Errorf("codeagent: Apply(%q): %w", path, err)
			}
			rec.after[path] = data
		}
		rec.Applied = append(rec.Applied, path)
	}
	return rec, nil
}

// Revert restores, from rec, every path in rec.Applied to its PRE-APPLY bytes in ws, refusing
// (touching nothing) if the workspace's current bytes at any applied path no longer match what
// Apply itself wrote.
func Revert(ws Workspace, rec ApplyRecord) error {
	// Verify every applied path is still EXACTLY what Apply left — byte-for-byte, or absent if
	// Apply deleted it — before touching any of them. A second act since Apply (an operator's own
	// edit, or a second apply) must make the whole call refuse rather than silently clobber the
	// intervening edit (G-L39-C6g).
	for _, path := range rec.Applied {
		target, err := ws.Resolve(path)
		if err != nil {
			return fmt.Errorf("codeagent: Revert(%q): %w", path, err)
		}
		after, hadAfter := rec.after[path]
		curBytes, readErr := os.ReadFile(target)
		exists := readErr == nil
		if !exists && !os.IsNotExist(readErr) {
			return fmt.Errorf("codeagent: Revert(%q): %w", path, readErr)
		}
		if after == nil && hadAfter {
			if exists {
				return fmt.Errorf("codeagent: Revert(%q): tampered: Apply deleted this path but it "+
					"exists now", path)
			}
			continue
		}
		if !exists {
			return fmt.Errorf("codeagent: Revert(%q): tampered: Apply wrote %d bytes here but the "+
				"path is gone now", path, len(after))
		}
		if !bytes.Equal(curBytes, after) {
			return fmt.Errorf("codeagent: Revert(%q): tampered: workspace bytes no longer match "+
				"what Apply wrote here", path)
		}
	}
	for _, path := range rec.Applied {
		target, err := ws.Resolve(path)
		if err != nil {
			return fmt.Errorf("codeagent: Revert(%q): %w", path, err)
		}
		before, hadBefore := rec.before[path]
		if before == nil && hadBefore {
			if err := os.Remove(target); err != nil && !os.IsNotExist(err) {
				return fmt.Errorf("codeagent: Revert(%q): %w", path, err)
			}
			continue
		}
		if err := atomicWrite(target, before); err != nil {
			return fmt.Errorf("codeagent: Revert(%q): %w", path, err)
		}
	}
	return nil
}

// atomicWrite stages data to a sibling temp file, then renames it over target — no partial file
// is ever visible mid-write.
func atomicWrite(target string, data []byte) error {
	dir := filepath.Dir(target)
	tmp, err := os.CreateTemp(dir, ".codeagent-apply-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpPath)
		return err
	}
	if err := os.Rename(tmpPath, target); err != nil {
		os.Remove(tmpPath)
		return err
	}
	return nil
}
