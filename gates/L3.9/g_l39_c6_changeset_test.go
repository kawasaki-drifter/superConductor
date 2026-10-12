//go:build gate

// Gate L3.9/C6 — the change-set is the only way out, and applying it is the operator's act.
// docs/design/L3.9-L5.8-code-surface.md C6 · CONTRACT.md §C6.
//
// Written before the implementation, against ../CONTRACT.md, without reading any code.
package l39

import (
	"os"
	"path/filepath"
	"testing"

	"superconductor/services/codeagent"
)

// changeSetFixture builds a real Workspace + Mirror + ChangeSet over three files, and notes three
// changes directly against the mirror (the edit tool's own effect, C4 — this file exercises
// ChangeSet/Apply/Revert at the package level, not through the registry, since C6 forbids any tool
// from reaching Apply at all: there must be no registry-mediated path to test here).
func changeSetFixture(t *testing.T) (ws codeagent.Workspace, m *codeagent.Mirror, cs *codeagent.ChangeSet, root string) {
	t.Helper()
	root = mustDir(t, "workspace")
	mustFile(t, root, "modify.py", []byte("print('original')\n"))
	mustFile(t, root, "delete.py", []byte("print('will be deleted')\n"))
	mustFile(t, root, "untouched.py", []byte("print('never touched')\n"))

	var err error
	ws, err = codeagent.NewWorkspace(root, nil)
	if err != nil {
		t.Fatalf("NewWorkspace: %v", err)
	}
	base := mustDir(t, "mirror")
	m, err = codeagent.NewMirror(ws, base, 1<<30)
	if err != nil {
		t.Fatalf("NewMirror: %v", err)
	}
	t.Cleanup(func() { _ = m.Close() })

	cs, err = codeagent.NewChangeSet(ws) // base snapshot taken HERE, before any mutation below
	if err != nil {
		t.Fatalf("NewChangeSet: %v", err)
	}

	if err := m.WriteFile("modify.py", []byte("print('changed')\n")); err != nil {
		t.Fatalf("WriteFile(modify.py): %v", err)
	}
	if err := cs.Note(m, codeagent.OpModify, "modify.py"); err != nil {
		t.Fatalf("Note(modify.py): %v", err)
	}
	if err := m.Remove("delete.py"); err != nil {
		t.Fatalf("Remove(delete.py): %v", err)
	}
	if err := cs.Note(m, codeagent.OpDelete, "delete.py"); err != nil {
		t.Fatalf("Note(delete.py): %v", err)
	}
	if err := m.WriteFile("created.py", []byte("print('brand new')\n")); err != nil {
		t.Fatalf("WriteFile(created.py): %v", err)
	}
	if err := cs.Note(m, codeagent.OpCreate, "created.py"); err != nil {
		t.Fatalf("Note(created.py): %v", err)
	}
	return ws, m, cs, root
}

// G-L39-C6a — a file edited in ws AFTER the mirror was built, BEFORE Apply runs, is refused
// Reason:"stale", and ws stays exactly as the test left it (untouched by the refused Apply).
func TestGL39C6a_StaleFileRefusedAndUntouched(t *testing.T) {
	ws, m, cs, root := changeSetFixture(t)

	// Simulate the operator editing modify.py in the REAL folder after the session's base was taken.
	racePath := filepath.Join(root, "modify.py")
	if err := os.WriteFile(racePath, []byte("print('operator edited this underneath')\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	raced, err := os.ReadFile(racePath)
	if err != nil {
		t.Fatal(err)
	}

	rec, err := codeagent.Apply(ws, cs, m, []string{"modify.py", "created.py"})
	if err != nil {
		t.Fatalf("Apply errored: %v", err)
	}
	foundStale := false
	for _, r := range rec.Refused {
		if r.Path == "modify.py" {
			if r.Reason != "stale" {
				t.Fatalf("G-L39-C6a FAILED: modify.py refused with reason %q, want \"stale\"", r.Reason)
			}
			foundStale = true
		}
	}
	if !foundStale {
		t.Fatalf("G-L39-C6a FAILED: modify.py was not refused at all (Applied=%v Refused=%v) despite "+
			"being edited underneath after the session's base digest was taken.", rec.Applied, rec.Refused)
	}
	after, err := os.ReadFile(racePath)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(raced) {
		t.Fatalf("G-L39-C6a FAILED: the stale file's bytes changed (%q -> %q) despite being refused.",
			raced, after)
	}
}

// G-L39-C6b — a partial selection applies ONLY the selected files; an unselected changed file stays
// at its pre-session bytes.
func TestGL39C6b_PartialSelectionAppliesOnlySelection(t *testing.T) {
	ws, m, cs, root := changeSetFixture(t)

	rec, err := codeagent.Apply(ws, cs, m, []string{"created.py"}) // deliberately omit modify.py, delete.py
	if err != nil {
		t.Fatalf("Apply errored: %v", err)
	}
	if len(rec.Applied) != 1 || rec.Applied[0] != "created.py" {
		t.Fatalf("G-L39-C6b FAILED: Applied=%v, want exactly [created.py]", rec.Applied)
	}
	if _, err := os.Stat(filepath.Join(root, "created.py")); err != nil {
		t.Fatalf("G-L39-C6b FAILED: created.py was not written to the workspace: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(root, "modify.py"))
	if err != nil || string(got) != "print('original')\n" {
		t.Fatalf("G-L39-C6b FAILED: modify.py (not selected) changed in the workspace (got %q, err %v), "+
			"want it untouched at its pre-session content.", got, err)
	}
	if _, err := os.Stat(filepath.Join(root, "delete.py")); err != nil {
		t.Fatalf("G-L39-C6b FAILED: delete.py (not selected) is gone from the workspace — a non-selected " +
			"delete must not apply either.")
	}
}

// G-L39-C6c — applied bytes equal the diffed bytes: the workspace's bytes after Apply match the
// mirror's bytes the change-set reported.
func TestGL39C6c_AppliedBytesEqualDiffedBytes(t *testing.T) {
	ws, m, cs, root := changeSetFixture(t)

	files, err := cs.Files(m)
	if err != nil {
		t.Fatalf("Files: %v", err)
	}
	var wantModify string
	for _, f := range files {
		if f.Path == "modify.py" {
			wantModify = f.NewDigest
		}
	}
	if wantModify == "" {
		t.Fatal("setup: Files() did not report modify.py")
	}

	if _, err := codeagent.Apply(ws, cs, m, []string{"modify.py", "delete.py", "created.py"}); err != nil {
		t.Fatalf("Apply errored: %v", err)
	}

	mirrorDigest, err := codeagent.DigestTree(m.Root())
	if err != nil {
		t.Fatal(err)
	}
	wsDigest, err := codeagent.DigestTree(root)
	if err != nil {
		t.Fatal(err)
	}
	if wsDigest["modify.py"] != mirrorDigest["modify.py"] {
		t.Fatalf("G-L39-C6c FAILED: workspace modify.py digest %q != mirror digest %q after Apply.",
			wsDigest["modify.py"], mirrorDigest["modify.py"])
	}
	if _, stillThere := wsDigest["delete.py"]; stillThere {
		t.Fatal("G-L39-C6c FAILED: delete.py still exists in the workspace after an applied delete.")
	}
}

// G-L39-C6d — Revert after Apply restores the workspace to its EXACT pre-session bytes.
func TestGL39C6d_RevertRestoresPreApplyBytes(t *testing.T) {
	ws, m, cs, root := changeSetFixture(t)

	before, err := codeagent.DigestTree(root)
	if err != nil {
		t.Fatal(err)
	}

	rec, err := codeagent.Apply(ws, cs, m, []string{"modify.py", "delete.py", "created.py"})
	if err != nil {
		t.Fatalf("Apply errored: %v", err)
	}
	if err := codeagent.Revert(ws, rec); err != nil {
		t.Fatalf("Revert errored: %v", err)
	}

	after, err := codeagent.DigestTree(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(after) != len(before) {
		t.Fatalf("G-L39-C6d FAILED: workspace file count after revert (%d) != pre-session count (%d)",
			len(after), len(before))
	}
	for rel, digest := range before {
		if after[rel] != digest {
			t.Fatalf("G-L39-C6d FAILED: %q digest after revert (%q) != pre-session digest (%q)",
				rel, after[rel], digest)
		}
	}
}

// G-L39-C6e — the registered tool set NEVER reaches Apply/Revert: running every tool end to end
// leaves the workspace byte-identical to pre-session, and ONLY a direct (non-tool) Apply call moves it.
func TestGL39C6e_NoToolReachesApply(t *testing.T) {
	reg, ws, _, _ := toolFixture(t) // from g_l39_c4_tools_test.go — the real registered set

	before, err := codeagent.DigestTree(ws.Root())
	if err != nil {
		t.Fatal(err)
	}

	if err := writeViaEdit(t, reg, codeagent.OpModify, "a.py", "print('tool-driven change')\n"); err != nil {
		t.Fatalf("edit: %v", err)
	}
	if _, err := reg.Invoke(runCtxC4(t), "list", []byte(`{}`)); err != nil {
		t.Fatalf("list: %v", err)
	}

	after, err := codeagent.DigestTree(ws.Root())
	if err != nil {
		t.Fatal(err)
	}
	for rel, digest := range before {
		if after[rel] != digest {
			t.Fatalf("G-L39-C6e FAILED: workspace file %q changed after running registered tools with no "+
				"direct Apply call — a tool reached apply (CONTRACT.md §C6 Forbidden: 'apply has no tool').",
				rel)
		}
	}
}

// identicalChangeSetFixture builds a SECOND, independent Workspace+Mirror+ChangeSet, in a fresh
// temp tree, over the EXACT same paths/content/ops as changeSetFixture — so G-L39-C6f can compare two
// instances that have never shared memory and assert their IDs converge anyway.
func identicalChangeSetFixture(t *testing.T) (m *codeagent.Mirror, cs *codeagent.ChangeSet) {
	t.Helper()
	root := mustDir(t, "workspace2")
	mustFile(t, root, "modify.py", []byte("print('original')\n"))
	mustFile(t, root, "delete.py", []byte("print('will be deleted')\n"))
	mustFile(t, root, "untouched.py", []byte("print('never touched')\n"))

	ws, err := codeagent.NewWorkspace(root, nil)
	if err != nil {
		t.Fatalf("NewWorkspace: %v", err)
	}
	base := mustDir(t, "mirror2")
	m, err = codeagent.NewMirror(ws, base, 1<<30)
	if err != nil {
		t.Fatalf("NewMirror: %v", err)
	}
	t.Cleanup(func() { _ = m.Close() })

	cs, err = codeagent.NewChangeSet(ws)
	if err != nil {
		t.Fatalf("NewChangeSet: %v", err)
	}
	if err := m.WriteFile("modify.py", []byte("print('changed')\n")); err != nil {
		t.Fatalf("WriteFile(modify.py): %v", err)
	}
	if err := cs.Note(m, codeagent.OpModify, "modify.py"); err != nil {
		t.Fatalf("Note(modify.py): %v", err)
	}
	if err := m.Remove("delete.py"); err != nil {
		t.Fatalf("Remove(delete.py): %v", err)
	}
	if err := cs.Note(m, codeagent.OpDelete, "delete.py"); err != nil {
		t.Fatalf("Note(delete.py): %v", err)
	}
	if err := m.WriteFile("created.py", []byte("print('brand new')\n")); err != nil {
		t.Fatalf("WriteFile(created.py): %v", err)
	}
	if err := cs.Note(m, codeagent.OpCreate, "created.py"); err != nil {
		t.Fatalf("Note(created.py): %v", err)
	}
	return m, cs
}

// G-L39-C6f — the change-set id is derived from Files(m)'s own bytes, never random/instance/time
// scoped: same-instance repeatability is necessary but not sufficient (a per-instance random id
// generated once and cached would also repeat) — the discriminating check is that a SECOND,
// independently constructed ChangeSet over byte-identical content converges on the IDENTICAL id, and
// that a further change to the bytes changes it.
func TestGL39C6f_IDDerivedFromBytesNeverRandom(t *testing.T) {
	_, m1, cs1, _ := changeSetFixture(t)

	id1a, err := cs1.ID(m1)
	if err != nil {
		t.Fatalf("ID: %v", err)
	}
	id1b, err := cs1.ID(m1)
	if err != nil {
		t.Fatalf("ID (second call): %v", err)
	}
	if id1a != id1b {
		t.Fatalf("G-L39-C6f FAILED: cs.ID(m) returned %q then %q for the SAME unchanged change-set — "+
			"an id that is not a pure function of the bytes cannot bind what the operator approves to "+
			"what Apply writes.", id1a, id1b)
	}
	if id1a == "" {
		t.Fatal("G-L39-C6f FAILED: ID returned the empty string for a change-set with noted files.")
	}

	m2, cs2 := identicalChangeSetFixture(t)
	id2, err := cs2.ID(m2)
	if err != nil {
		t.Fatalf("ID (second instance): %v", err)
	}
	if id1a != id2 {
		t.Fatalf("G-L39-C6f FAILED: two INDEPENDENTLY CONSTRUCTED change-sets over byte-identical "+
			"workspace content, mirror content and noted ops produced DIFFERENT ids (%q vs %q) — the id "+
			"is keyed to something other than the bytes (a random value, a pointer, a timestamp), "+
			"exactly what CONTRACT.md §C6's amended Forbidden list names.", id1a, id2)
	}

	// Now change cs1's bytes further (one more edit) and confirm the id moves.
	if err := m1.WriteFile("untouched.py", []byte("print('no longer untouched')\n")); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if err := cs1.Note(m1, codeagent.OpModify, "untouched.py"); err != nil {
		t.Fatalf("Note: %v", err)
	}
	id1c, err := cs1.ID(m1)
	if err != nil {
		t.Fatalf("ID (after further change): %v", err)
	}
	if id1c == id1a {
		t.Fatalf("G-L39-C6f FAILED: ID did not change after a further edit to the change-set's bytes "+
			"(stuck at %q) — ID is memoized instead of recomputed from Files(m) on every call.", id1c)
	}
}

// G-L39-C6g — a file touched in ws AFTER Apply wrote it (the mirror-image of G-L39-C6a's
// before-Apply race, one call later) makes Revert refuse: Revert must return a non-nil error and
// leave EVERY applied path exactly as the tamper left it — not Apply's bytes, not the pre-apply
// original. Added `24CODE-P5` (prover): CONTRACT.md's own prose already claimed this in the same
// sentence as G-L39-C6d's happy path, but no gate exercised it until now.
func TestGL39C6g_RevertRefusesTamperedApply(t *testing.T) {
	ws, m, cs, root := changeSetFixture(t)

	rec, err := codeagent.Apply(ws, cs, m, []string{"modify.py", "created.py"})
	if err != nil {
		t.Fatalf("Apply errored: %v", err)
	}
	if len(rec.Applied) != 2 {
		t.Fatalf("setup: Apply applied %v, want exactly [modify.py created.py]", rec.Applied)
	}

	// Standing in for the operator's own subsequent edit (or a second independent apply): touch
	// ONE of the two applied paths directly in ws, AFTER Apply, with content Apply never wrote.
	tamperedPath := filepath.Join(root, "modify.py")
	tamperBytes := []byte("print('operator tampered after apply')\n")
	if err := os.WriteFile(tamperedPath, tamperBytes, 0o644); err != nil {
		t.Fatal(err)
	}
	untamperedPath := filepath.Join(root, "created.py")
	untamperedBefore, err := os.ReadFile(untamperedPath)
	if err != nil {
		t.Fatal(err)
	}

	if err := codeagent.Revert(ws, rec); err == nil {
		t.Fatalf("G-L39-C6g FAILED: Revert returned nil error after an applied path (%q) was tampered "+
			"with post-Apply — it silently restored the pre-apply original over the operator's "+
			"intervening edit instead of refusing.", tamperedPath)
	}

	afterTampered, err := os.ReadFile(tamperedPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(afterTampered) != string(tamperBytes) {
		t.Fatalf("G-L39-C6g FAILED: the tampered path's bytes changed (%q -> %q) despite Revert "+
			"refusing — a refused Revert must touch NOTHING.", tamperBytes, afterTampered)
	}

	// Whole-call refusal: the OTHER applied path, never tampered, must also stay untouched —
	// Revert's signature returns one error for the whole call, not a per-path Refused list, so a
	// partial revert on refusal would leave the operator unable to tell which files are which.
	afterUntampered, err := os.ReadFile(untamperedPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(afterUntampered) != string(untamperedBefore) {
		t.Fatalf("G-L39-C6g FAILED: a SECOND applied path (%q), never tampered, changed from %q to %q "+
			"on a Revert call that refused because of a DIFFERENT path — refusal must be whole-call.",
			untamperedPath, untamperedBefore, afterUntampered)
	}
}

// G-L39-C6h (added this amendment, 24CODE-P9) — a noted path's own broken mirror entry must not
// refuse an Apply call that never requested it. "created.py" is noted (OpCreate) but its mirror
// file is removed directly from m.Root(), bypassing Mirror.Remove — standing in for the
// session-teardown race 24CODE-P4 named, or editHandler's own unsynchronized Remove-then-Note
// door — either way leaving ChangeSet still noting a path the mirror can no longer read. The
// request below never names "created.py" at all.
func TestGL39C6h_UnrelatedBrokenNotedPathDoesNotRefuseHealthyRequest(t *testing.T) {
	ws, m, cs, _ := changeSetFixture(t)

	if err := os.Remove(filepath.Join(m.Root(), "created.py")); err != nil {
		t.Fatalf("setup: removing created.py's mirror entry directly: %v", err)
	}

	rec, err := codeagent.Apply(ws, cs, m, []string{"modify.py"})
	if err != nil {
		t.Fatalf("G-L39-C6h FAILED: Apply(files:[\"modify.py\"]) returned an error (%v) solely because "+
			"an UNREQUESTED noted path (\"created.py\") has a broken mirror entry — Apply's own doc "+
			"comment promises per-file independence (\"checked BEFORE anything is written, and "+
			"independently per file, so one stale file does not block the rest\"); a request that never "+
			"named the broken path must not be refused by it. rec=%+v", err, rec)
	}
	found := false
	for _, p := range rec.Applied {
		if p == "modify.py" {
			found = true
		}
	}
	if !found {
		t.Fatalf("G-L39-C6h FAILED: modify.py was not applied (Applied=%v Refused=%v) despite being "+
			"healthy, requested, and entirely unrelated to created.py's broken mirror entry.",
			rec.Applied, rec.Refused)
	}
}
