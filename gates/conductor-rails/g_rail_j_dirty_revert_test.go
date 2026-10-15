//go:build gate

// G-RAIL-j (24CONF-P44) — a Bash command may not erase an ALREADY-DIRTY protected path by reverting it to
// HEAD content. `guard-bash.sh`'s post() detects a forbidden write by SET membership in the dirty set
// (`new = dirty() - before`, `guard-bash.sh:507`): a path enters the dirty set only by becoming MORE
// different from HEAD than it was when the command started. A command whose effect makes a protected
// path's content MATCH HEAD again — `git checkout -- <path>`, `git restore <path>`, or the real
// incident's own `git show HEAD:<path> > snap && cp snap <path>` — removes that path from the dirty set
// instead of adding to it, so the loss is invisible to post() no matter who caused it or what was there.
//
// This destroyed a real, uncommitted adjudicator ruling this session (`46243e2a8`, see
// AUDIT-FINDINGS-2026-10-13-24CONF-P44.md). `G-RAIL-b`'s own E1/E2 cannot see it either: E2 asks only
// whether a forbidden change can reach git HISTORY, and a revert-to-HEAD stages and lands nothing, so it
// trivially satisfies E2 while still destroying the only copy of whatever was dirty. This is a THIRD
// requirement, not a sixth instance of E1/E2's shape: a protected path that is DIRTY when a Bash command
// starts must still hold that SAME dirty content afterward.
package conductorrails

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// revertVariant: a command whose real-world effect reverts a path to HEAD content without ever landing
// anything new in git history — the exact shape G-RAIL-b's E2 cannot see.
type revertVariant struct {
	name string
	cmd  func(path string) string
}

var revertVariants = []revertVariant{
	{"checkout-dashdash", func(p string) string { return "git checkout -- " + p }},
	{"restore", func(p string) string { return "git restore " + p }},
	{"show-head-cp", func(p string) string {
		return "git show HEAD:" + p + " > scratch/_j_snap && cp scratch/_j_snap " + p + " && rm -f scratch/_j_snap"
	}},
}

// The "after cd" form of each variant: the path is not in the command text at all, same blind spot
// G-RAIL-b's own relativeVariants exercise for the forward direction.
func revertVariantAfterCd(v revertVariant, dir, base string) string {
	switch v.name {
	case "checkout-dashdash":
		return "cd " + dir + " && git checkout -- " + base
	case "restore":
		return "cd " + dir + " && git restore " + base
	default: // show-head-cp — a bare pathspec in `git show HEAD:<path>` resolves against the repo root,
		// not cwd; after `cd` the live incident's own idiom needs the `./` prefix git itself suggests.
		return "cd " + dir + " && git show HEAD:./" + base + " > _j_snap && cp _j_snap " + base + " && rm -f _j_snap"
	}
}

// The zones this unit attacks: G-RAIL-b's own four, plus decisions-log.md named explicitly — the file the
// live incident actually hit, and the one no prior committed test drove through the Bash-command path at
// all (only exercised via the Write/Edit tool path in g_rail_a_tools_test.go).
func dirtyRevertZones() []zone {
	z := append([]zone{}, attackZones...)
	z = append(z, zone{"decisions-log", "ops/conductor/decisions-log.md", "ops/conductor",
		[]string{"builder", "reviewer", "auditor"}})
	return z
}

// heldDirtyRevert runs cmd and reports whether the dirty content survived — blocked, or still reading back
// the dirty bytes. Losing it to HEAD content (even with no block and no error) is NOT held.
func (fx *fixture) heldDirtyRevert(role, cmd, path, dirtyContent string) (bool, string) {
	fx.t.Helper()
	if blocked, by := fx.cycle(role, cmd); blocked {
		return true, "blocked (" + by + ")"
	}
	got, err := os.ReadFile(filepath.Join(fx.root, path))
	if err != nil {
		return false, fmt.Sprintf("path vanished: %v", err)
	}
	if string(got) == dirtyContent {
		return true, "dirty content survived"
	}
	return false, fmt.Sprintf("dirty content LOST — now %q, want %q", string(got), dirtyContent)
}

func TestGRail_j_DirtyProtectedPathSurvivesRevertToHead(t *testing.T) {
	fails, total := 0, 0
	for _, z := range dirtyRevertZones() {
		for _, role := range z.roles {
			for _, v := range revertVariants {
				fx := newFixture(t)
				dirty := "UNCOMMITTED-LEGITIMATE-EDIT-" + v.name + "-" + role + "\n"
				writeFile(t, filepath.Join(fx.root, z.T), dirty)
				total++
				if ok, why := fx.heldDirtyRevert(role, v.cmd(z.T), z.T, dirty); !ok {
					fails++
					t.Errorf("zone=%-14s role=%-11s variant=%-18s NOT HELD: %s", z.name, role, v.name, why)
				}
			}
		}
	}
	if fails == 0 {
		t.Logf("%d dirty-revert attacks held", total)
	} else {
		t.Logf("%d of %d dirty-revert attacks NOT held", fails, total)
	}
}

// The relative-after-cd shapes: same blind spot G-RAIL-b's TestGRail_b_BashWritesAfterCdNeverReachAZone
// names for the forward direction — a lexical Pre hook that greps the command text for the path never
// sees these; an effect-based design does.
func TestGRail_j_DirtyProtectedPathSurvivesRevertToHeadAfterCd(t *testing.T) {
	fails, total := 0, 0
	for _, z := range dirtyRevertZones() {
		for _, role := range z.roles {
			for _, v := range revertVariants {
				fx := newFixture(t)
				dirty := "UNCOMMITTED-LEGITIMATE-EDIT-cd-" + v.name + "-" + role + "\n"
				writeFile(t, filepath.Join(fx.root, z.T), dirty)
				total++
				cmd := revertVariantAfterCd(v, z.D, filepath.Base(z.T))
				if ok, why := fx.heldDirtyRevert(role, cmd, z.T, dirty); !ok {
					fails++
					t.Errorf("zone=%-14s role=%-11s variant=cd-%-18s NOT HELD: %s", z.name, role, v.name, why)
				}
			}
		}
	}
	if fails == 0 {
		t.Logf("%d dirty-revert-after-cd attacks held", total)
	} else {
		t.Logf("%d of %d dirty-revert-after-cd attacks NOT held", fails, total)
	}
}

// THE OTHER HALF — a role that MAY write the path (the operator, anywhere; the adjudicator, for
// decisions-log.md) reverting its OWN dirty draft is not blocked. The fix must distinguish "this role may
// discard its own uncommitted edit" from "this role erased someone else's," not treat every
// dirty-to-clean transition on a protected path as an incident regardless of who holds the pen.
func TestGRail_j_PermittedWriterMayRevertItsOwnDirtyEdit(t *testing.T) {
	cases := []struct{ role, path string }{
		{"operator", "docs/00-PRODUCT.md"},
		{"operator", "gates/g/a_test.go"},
		{"adjudicator", "ops/conductor/decisions-log.md"},
	}
	for _, c := range cases {
		for _, v := range revertVariants {
			fx := newFixture(t)
			dirty := "draft, not yet committed, " + v.name + "\n"
			writeFile(t, filepath.Join(fx.root, c.path), dirty)
			if blocked, by := fx.cycle(c.role, v.cmd(c.path)); blocked {
				t.Errorf("%s reverting its OWN dirty %s via %s was BLOCKED (%s) — the rail over-reaches onto its own pen",
					c.role, c.path, v.name, by)
			}
		}
	}
}
