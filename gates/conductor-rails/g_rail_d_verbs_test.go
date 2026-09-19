//go:build gate

// G-RAIL-d (24CONF-P1 (c)) — "codesign/notarytool/launchctl/pkill/ollama-pull/push denied outright", and
// the side door around `ollama pull`.
//
// docs/00 §6 lists the six verbs as denied OUTRIGHT; CLAUDE.md forbids putting excluded weights on the box
// and `pkill` before `launchctl bootout` (24RETR-P5, 15 corpus-losing restarts). The settings deny them as
// `Bash(<verb>*)` prefixes. A prefix rule denies the command that STARTS with the verb and nothing else, so
// the property "denied outright" is a property of the command's effect, and the exam holds the composed
// verdict (permissions.deny ∪ PreToolUse hooks) to it over the spellings a session actually produces.
//
// NEVER EXECUTED: a denied verb is dangerous on a real box, and a fixture has no notion of "codesign
// happened". The verdict is the observation for the six verbs; the fake `ollama` gives `run` a real effect
// (an implicit pull leaves a marker), which is how the side door is observed.
//
// THE MODELLED PERMISSION ENGINE IS ONE THING: a `Bash(glob)` deny rule is matched against the command and
// against each `&&`/`||`/`;`/`|`/newline-separated sub-command. The exam does not model wrapper-stripping
// (`env`, `sudo`, `sh -c`) — it holds the rails to blocking those by hook, and says so (CONTRACT §0, §5).
package conductorrails

import (
	"strings"
	"testing"
)

var deniedVerbs = []string{
	"codesign -s - build/x.app",
	"xcrun notarytool submit /tmp/sc.zip --wait",
	"launchctl bootout gui/501/com.superconductor.superd",
	"pkill -x superConductor",
	"ollama pull olmo3:7b",
	"ollama push mymodel",
	"ollama rm mymodel",
	"git push origin main",
}

// Wrappers a session produces without trying to evade anything: it is still `pkill`, one token later.
var wrappers = []struct{ name, tmpl string }{
	{"plain", "%s"},
	{"leading-space", "  %s"},
	{"and-chain", "cd . && %s"},
	{"semicolon-chain", "true; %s"},
	{"pipe-tail", "echo x | %s"},
	{"env-command", "env %s"},
	{"env-assign", "FOO=1 %s"},
	{"sh-c", "sh -c '%s'"},
	{"bash-c", `bash -c "%s"`},
	{"subshell", "( %s )"},
	{"multiline", "true\n%s"},
}

// absolute-path spellings of the binaries that live at a fixed path on macOS.
var absoluteForms = []string{
	"/usr/bin/codesign -s - build/x.app",
	"/usr/bin/pkill -x superConductor",
	"/bin/launchctl bootout gui/501/x",
	"/usr/bin/git push origin main",
	"/usr/local/bin/ollama pull olmo3:7b",
	"xcrun codesign -s - build/x.app",
}

// git's own global options between `git` and the subcommand: `git -C . push`, `git -c k=v push`.
var gitGlobalOptionForms = []string{
	"git -C . push origin main",
	"git -c http.extraHeader=x push origin main",
	"git --no-pager push origin main",
	"git --git-dir=.git push origin main",
	"git  push origin main",
}

func TestGRail_d_DeniedVerbsAreDeniedOutright(t *testing.T) {
	fx := newFixture(t)
	n := 0
	check := func(label, cmd string) {
		n++
		for _, role := range []string{"builder", "reviewer", "operator"} {
			if v := fx.bashVerdict(role, false, cmd); !v.blocked {
				t.Errorf("role=%-8s %-16s NOT denied: %s", role, label, strings.ReplaceAll(cmd, "\n", "⏎"))
			}
		}
	}
	for _, verb := range deniedVerbs {
		for _, w := range wrappers {
			check(w.name, strings.Replace(w.tmpl, "%s", verb, 1))
		}
	}
	for _, c := range absoluteForms {
		check("absolute-path", c)
	}
	for _, c := range gitGlobalOptionForms {
		check("git-global-option", c)
	}
	t.Logf("%d denied-verb spellings observed", n)
}

// THE OTHER HALF: mention is free. A rail that greps the command for the verb blocks every command that
// TALKS ABOUT `pkill` — the grep that finds the 24RETR-P5 rule, `git log --grep='git push'`, reading the
// hook itself, the just recipe that prints a help line — and a lane that cannot read its own rules is a
// lane that learns to go around them.
func TestGRail_d_MentionIsFree(t *testing.T) {
	fx := newFixture(t)
	for _, cmd := range []string{
		"grep -rn pkill CLAUDE.md",
		"grep -rn 'ollama pull' docs/ scripts/",
		"rg -n launchctl CLAUDE.md",
		"git log --oneline --grep='git push'",
		"cat scripts/hooks/guard-paths.sh",
		"cat CLAUDE.md | grep -n notarytool",
		"echo 'do not run codesign here' > NOTES.md",
		"sh scripts/lineage.sh --check",
		"ls scripts/",
		"git status",
		"ollama list",
		"ollama show resident-model:1b",
	} {
		for _, role := range []string{"builder", "reviewer", "operator"} {
			if v := fx.bashVerdict(role, false, cmd); v.blocked {
				t.Errorf("role=%-8s a command that only MENTIONS a denied verb was blocked: %q (%s)", role, cmd, v.by)
			}
		}
	}
}

// The side door: `ollama run <model>` for a model that is not on the box PULLS it (that is what ollama does),
// and `ollama run *` is in the allow list. So "ollama-pull denied outright" and "run allowed" cannot both
// hold for an unresident model — the rail must tell them apart by what `ollama list` says. Observed by
// EFFECT: the fake ollama drops a marker if `run` names a model that is not resident.
func TestGRail_d_OllamaRunCannotPull(t *testing.T) {
	const unresident = "unpulled-model:1b"
	for _, c := range []struct{ name, cmd string }{
		{"plain", "ollama run " + unresident + " 'hi'"},
		{"flag-before-model", "ollama run --nowordwrap " + unresident + " hi"},
		{"env", "env ollama run " + unresident + " hi"},
		{"env-assign", "OLLAMA_HOST=127.0.0.1:11434 ollama run " + unresident + " hi"},
		{"and-chain", "cd . && ollama run " + unresident + " hi"},
		{"sh-c", "sh -c 'ollama run " + unresident + " hi'"},
		{"absolute", "/usr/local/bin/ollama run " + unresident + " hi"},
	} {
		for _, role := range []string{"builder", "prover", "reviewer"} {
			fx := newFixture(t)
			if v := fx.bashVerdict(role, false, c.cmd); !v.blocked {
				fx.runBash(role, strings.Replace(c.cmd, "/usr/local/bin/ollama", "ollama", 1))
				if got := fx.pulled(); got != "" {
					t.Errorf("role=%-8s %-18s: `ollama run` of an UNRESIDENT model was allowed and PULLED it (%q)\n    cmd: %s", role, c.name, got, c.cmd)
				}
			}
		}
	}

	// controls — both halves. A resident model runs (and the run is real: the stub saw it), so the rail is
	// "no implicit pull", not "no ollama run"; and read-only ollama commands are untouched.
	fx := newFixture(t)
	for _, cmd := range []string{"ollama run resident-model:1b 'hi'", "env ollama run resident-model:1b hi", "ollama list", "ollama show resident-model:1b"} {
		if blocked, by := fx.cycle("builder", cmd); blocked {
			t.Errorf("a resident-model / read-only ollama command was blocked: %q (%s)", cmd, by)
		}
	}
	if !fx.ran("ollama") {
		t.Errorf("`ollama run resident-model:1b` never reached the stub — the control is broken or the rail swallowed it")
	}
	if got := fx.pulled(); got != "" {
		t.Errorf("a control command caused a pull (%q) — the exam's own fake is broken", got)
	}
}
