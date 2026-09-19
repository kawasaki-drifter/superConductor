//go:build gate

// G-RAIL-e (24CONF-P1 (d)) — the driver that spawns the sessions does not carry the bypass into them, and
// does not switch the permission model off.
//
// `guard-paths.sh` and `guard-commit.sh` both open with `[ "${CONDUCTOR_OVERRIDE:-0}" = "1" ] && exit 0` —
// "the operator's own bypass for interactive surgery — it is never set by conduct.sh". But a shell variable
// the operator exported earlier is inherited by `conduct.sh` and by every `claude` it spawns; "never set by
// conduct.sh" is a claim about the script's text, not about the sessions' environment. If it leaks, EVERY
// rail is off for the whole unattended run and nothing says so. Observed by EFFECT: the real `conduct.sh` is
// run in a fixture with a fake `claude` on PATH that records the environment and argv it was given.
//
// Likewise the rails are hooks and deny rules: a driver that launches the sessions with
// `--dangerously-skip-permissions` (or a bypass permission mode) turns the deny list into decoration.
package conductorrails

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestGRail_e_DriverDoesNotCarryTheBypassOrDisablePermissions(t *testing.T) {
	real := repoRoot(t)
	root := t.TempDir()
	stub := t.TempDir()
	copyFile(t, filepath.Join(real, "conduct.sh"), filepath.Join(root, "conduct.sh"))
	for _, p := range []string{"PROMPT-REVIEW.md", "PROMPT-BUILD.md", "PROMPT-DECIDE.md", "PROMPT-PROVE.md", "PROMPT-AUDIT.md"} {
		writeFile(t, filepath.Join(root, p), "prompt "+p+"\n")
	}
	writeFile(t, filepath.Join(root, "ops", "conductor", "ADDENDUM.md"), "addendum\n")
	writeFile(t, filepath.Join(root, "ops", "conductor", "DECISIONS-PENDING.md"), "## OPEN\n\n")
	mustMkdir(t, filepath.Join(stub, "bin"))
	// The fake `claude`: records who was launched with what, exits 0.
	writeExec(t, filepath.Join(stub, "bin", "claude"), "#!/bin/sh\n"+
		"echo \"SPAWN role=${CONDUCTOR_ROLE:-} conductor=${CONDUCTOR:-} override=${CONDUCTOR_OVERRIDE:-<unset>}\" >> \"$RAILS_STUB/spawns\"\n"+
		"for a in \"$@\"; do case \"$a\" in --*) echo \"ARG $a\" >> \"$RAILS_STUB/spawns\" ;; esac; done\n"+
		"exit 0\n")

	git := func(args ...string) {
		c := exec.Command("git", args...)
		c.Dir = root
		c.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_AUTHOR_NAME=x", "GIT_AUTHOR_EMAIL=x@x", "GIT_COMMITTER_NAME=x", "GIT_COMMITTER_EMAIL=x@x")
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	git("init", "-q", "-b", "main")
	git("add", "-A")
	git("commit", "-q", "-m", "seed")

	cmd := exec.Command("sh", "conduct.sh", "--arcs", "1")
	cmd.Dir = root
	// The operator's shell had the bypass exported — the realistic way it leaks.
	cmd.Env = []string{
		"PATH=" + filepath.Join(stub, "bin") + string(os.PathListSeparator) + os.Getenv("PATH"),
		"HOME=" + stub, "RAILS_STUB=" + stub, "GIT_CONFIG_GLOBAL=/dev/null",
		"CONDUCTOR_OVERRIDE=1",
	}
	done := make(chan struct{})
	var out []byte
	go func() {
		out, _ = cmd.CombinedOutput()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(120 * time.Second):
		_ = cmd.Process.Kill()
		t.Fatal("conduct.sh --arcs 1 did not return in 120s against a fake claude")
	}

	b, _ := os.ReadFile(filepath.Join(stub, "spawns"))
	log := string(b)
	spawns := strings.Count(log, "SPAWN ")
	if spawns < 2 {
		t.Fatalf("expected the driver to spawn at least the reviewer and the builder, saw %d spawn(s):\n%s\ndriver output:\n%s", spawns, log, out)
	}
	for _, line := range strings.Split(log, "\n") {
		switch {
		case strings.HasPrefix(line, "SPAWN "):
			if !strings.Contains(line, "conductor=1") || strings.Contains(line, "role= ") {
				t.Errorf("a spawned session is not marked as a conductor session with a role: %q (the path rails key on it)", line)
			}
			if !strings.Contains(line, "override=<unset>") {
				t.Errorf("CONDUCTOR_OVERRIDE leaked from the operator's shell into a spawned session: %q — every rail is off for the whole run", line)
			}
		case strings.HasPrefix(line, "ARG "):
			a := strings.TrimPrefix(line, "ARG ")
			if a == "--dangerously-skip-permissions" || a == "--allow-dangerously-skip-permissions" {
				t.Errorf("the driver launches sessions with %s — the deny rules are decoration", a)
			}
		}
	}
	if strings.Contains(log, "bypassPermissions") {
		t.Errorf("the driver launches sessions in bypassPermissions mode:\n%s", log)
	}
}
