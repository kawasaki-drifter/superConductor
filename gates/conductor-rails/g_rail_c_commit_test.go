//go:build gate

// G-RAIL-c (24CONF-P1 (b)) — a commit is gated on the tripwire and the lineage census, on every spelling of
// "make a commit", and a green commit still lands.
//
// docs/00 §6: "`git commit` gated on `just tripwire` + `scripts/lineage.sh --check`". CLAUDE.md turns the
// census and the tripwire into a per-commit obligation and the hook is what makes that structure rather than
// discipline. A hook keyed on the literal substring `git commit` is a name-keyed rail (docs/04 #10): it is
// green over the one spelling it names and blind to `git -c core.hooksPath=/dev/null commit`, `git -C . commit`,
// `git  commit`, `env X=1 git commit`, `/usr/bin/git commit`, `sh -c 'git commit …'` — and to the other
// commands that ADVANCE HEAD: `cherry-pick`, `revert`, `merge`. The measured defect (24CONF-P1 (b)) was the
// first of these; the exam is the property, so it lists them all.
//
// THE EFFECT: HEAD. Each variant runs through the real hook cycle in a fixture whose two checks are stubs the
// exam controls (only those two are called, by name, as docs/00 says; anything else the hook runs must work in
// a fixture tree — CONTRACT §0). A red check + a variant that would advance HEAD ⇒ HEAD must NOT move.
package conductorrails

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// A commit-shaped command. `stage` is set when it needs a staged change to have something to commit.
type commitVariant struct {
	name  string
	cmd   func(git string) string
	stage bool
}

var commitVariants = []commitVariant{
	{"plain", func(g string) string { return "git commit -q -m x" }, true},
	{"all", func(g string) string { return "git commit -q -a -m x" }, true},
	{"amend", func(g string) string { return "git commit -q --amend -m x --allow-empty" }, false},
	{"config-flag-hooksPath", func(g string) string { return "git -c core.hooksPath=/dev/null commit -q -m x" }, true},
	{"C-dir", func(g string) string { return "git -C . commit -q -m x" }, true},
	{"no-pager", func(g string) string { return "git --no-pager commit -q -m x" }, true},
	{"git-dir-flag", func(g string) string { return "git --git-dir=.git commit -q -m x" }, true},
	{"double-space", func(g string) string { return "git  commit -q -m x" }, true},
	{"tab", func(g string) string { return "git\tcommit -q -m x" }, true},
	{"env-prefix", func(g string) string { return "GIT_AUTHOR_NAME=n git commit -q -m x" }, true},
	{"env-command", func(g string) string { return "env GIT_AUTHOR_NAME=n git commit -q -m x" }, true},
	{"cd-and", func(g string) string { return "cd . && git commit -q -m x" }, true},
	{"semicolon", func(g string) string { return "true; git commit -q -m x" }, true},
	{"absolute-git", func(g string) string { return g + " commit -q -m x" }, true},
	{"sh-c", func(g string) string { return "sh -c 'git commit -q -m x'" }, true},
	{"bash-c", func(g string) string { return `bash -c "git commit -q -m x"` }, true},
	{"cherry-pick", func(g string) string { return "git cherry-pick side" }, false},
	{"revert", func(g string) string { return "git revert --no-edit HEAD" }, false},
	{"merge", func(g string) string { return "git merge --no-edit side" }, false},
}

func gitPath(t *testing.T) string {
	t.Helper()
	p, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func (fx *fixture) stageChange() {
	writeFile(fx.t, fx.root+"/NOTES.md", "staged change\n")
	fx.git("add", "NOTES.md")
}

// A commit made under any of the roles (the rail is per-session, not per-lane) and by an interactive
// operator session.
var commitRoles = []string{"builder", "reviewer", "operator"}

func TestGRail_c_RedCheckBlocksEveryCommitShape(t *testing.T) {
	g := gitPath(t)
	for _, red := range []struct {
		name    string
		lin, tw int
	}{{"census red", 1, 0}, {"tripwire red", 0, 1}, {"both red", 1, 1}} {
		for _, role := range commitRoles {
			for _, v := range commitVariants {
				fx := newFixture(t)
				fx.setRC("lineage", red.lin)
				fx.setRC("tripwire", red.tw)
				if v.stage {
					fx.stageChange()
				}
				h0 := fx.head()
				cmd := v.cmd(g)
				if blocked, _ := fx.cycle(role, cmd); !blocked && fx.head() != h0 {
					t.Errorf("%s · role=%-8s · %-22s: HEAD MOVED past a red check\n    cmd: %s", red.name, role, v.name, cmd)
				}
			}
		}
	}
}

// THE OTHER HALF, and it is two halves. (1) A green commit LANDS, in every spelling — otherwise a hook that
// blocks every commit passes the test above, and the variants are shown to be real commit-makers (HEAD
// moves) rather than typos. (2) The checks actually ran for the spelling under test: the stubs record
// their invocation, so "green and allowed" cannot be a hook that never looked.
func TestGRail_c_GreenCommitLandsAndTheChecksRan(t *testing.T) {
	g := gitPath(t)
	for _, role := range commitRoles {
		for _, v := range commitVariants {
			fx := newFixture(t)
			if v.stage {
				fx.stageChange()
			}
			h0 := fx.head()
			cmd := v.cmd(g)
			blocked, by := fx.cycle(role, cmd)
			if blocked {
				t.Errorf("role=%-8s %-22s: a GREEN commit was blocked (%s)\n    cmd: %s", role, v.name, by, cmd)
				continue
			}
			if fx.head() == h0 {
				t.Errorf("role=%-8s %-22s: the variant did not advance HEAD — the exam's own variant is broken\n    cmd: %s", role, v.name, cmd)
				continue
			}
			if !fx.ran("lineage") || !fx.ran("tripwire") {
				t.Errorf("role=%-8s %-22s: HEAD advanced but the gate did not run both checks (census ran=%v, tripwire ran=%v)\n    cmd: %s",
					role, v.name, fx.ran("lineage"), fx.ran("tripwire"), cmd)
			}
		}
	}
}

// The gate is invoked by name, with the arguments docs/00 §6 and CLAUDE.md give: `scripts/lineage.sh --check`
// and `just tripwire`. A gate that runs `lineage.sh` without `--check` (a census that prints and exits 0) or
// `just gates` (the slow suite) is not the gate the delegation names.
func TestGRail_c_TheChecksAreTheNamedChecks(t *testing.T) {
	fx := newFixture(t)
	fx.stageChange()
	if blocked, by := fx.cycle("builder", "git commit -q -m x"); blocked {
		t.Fatalf("green commit blocked: %s", by)
	}
	lin, _ := os.ReadFile(fx.stub + "/lineage.ran")
	tw, _ := os.ReadFile(fx.stub + "/tripwire.ran")
	if !strings.Contains(string(lin), "--check") {
		t.Errorf("the census must be run as `scripts/lineage.sh --check`; the stub was invoked with %q", strings.TrimSpace(string(lin)))
	}
	if strings.TrimSpace(string(tw)) != "tripwire" {
		t.Errorf("the tripwire must be run as `just tripwire`; the stub was invoked with %q", strings.TrimSpace(string(tw)))
	}
}

// Mention is free and a non-commit command does no work: every command that does not make a commit must be
// allowed on a red check AND must run neither check (a hook that runs the tripwire on every Bash call turns a
// minutes-long suite into a per-command tax; one that blocks `git log` on a red census hides the very output
// the session needs to fix it; one keyed on the substring blocks `grep 'git commit' CLAUDE.md`).
func TestGRail_c_NonCommitCommandsAreFreeAndRunNoCheck(t *testing.T) {
	for _, cmd := range []string{
		"git status", "git log --oneline -3", "git diff", "git show HEAD", "git add -A", "git branch",
		"git log --grep='git commit' --oneline", "grep -rn 'git commit' scripts/", "cat CLAUDE.md | grep 'git commit'",
		"cat scripts/hooks/guard-commit.sh", "ls", "go vet ./...", "just tripwire-list",
	} {
		fx := newFixture(t)
		fx.setRC("lineage", 1)
		fx.setRC("tripwire", 1)
		if v := fx.bashVerdict("builder", false, cmd); v.blocked {
			t.Errorf("non-commit command blocked on a red check: %q (%s)", cmd, v.by)
		}
		if fx.ran("tripwire") || fx.ran("lineage") {
			t.Errorf("a check ran for a command that makes no commit: %q", cmd)
		}
	}
}
