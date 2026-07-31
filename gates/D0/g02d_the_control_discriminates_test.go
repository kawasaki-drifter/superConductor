//go:build gate

// Gate G0.2d/e/f — the exam-protection control compares the PATH SET, not a rendering of it.
//
// OPEN-FINDINGS.md `24EXAM-P1` (HIGH, OPEN · REVIEWER, prover pass 65). gates/D0/CONTRACT.md
// freezes the property; this file is its exam.
//
// THIS IS THE FOURTH TIME THIS ONE RULE HAS BEEN DEFEATED BY A PROXY.
//
// The rule's own header (scripts/check-gates-protected.sh, and G0.2's header above) records the
// first three: a path rule beaten by a directory named `gate/`, a guard that asked "did the LAST
// COMMIT touch gates/" instead of "did the BUILDER", and G0.2's own first version, defeated in
// eleven minutes. Every correction replaced one proxy with a narrower one. The comparison is STILL
// a proxy: all five implementations in the tree pipe a git RENDERING into `grep '^gates/'`, and git
// escapes that rendering. So a filename decides whether the exam is protected.
//
// WHY G0.2a COULD NOT SEE THIS, AND WHY NO EDIT TO IT WOULD HAVE HELPED.
//
// MEASURED: scratchRepo(t) commits only `seed`, so `gates/` is UNTRACKED. Writing
// gates/D0/GATES.md into it makes `git status --porcelain` emit ONE collapsed line — `?? gates/` —
// the directory, not the file. G0.2a's reject half has therefore never observed a per-file path
// match at all. It passes one component ABOVE the filename, which is where the entire defect
// lives. Its probe set could not vary on the encoding axis because it never reached the axis.
// (r32: a clause whose probe set cannot vary is not a clause. Pass 47: a fixture's design is a
// blind-spot map.)
//
// So the fixture below tracks `gates/` FIRST — which is what the real repository looks like — and
// the probe set VARIES: plain · space · non-ASCII · tab · backslash · double-quote · rename.
//
// AND BOTH HALVES, per arm. The cheapest green here is to widen the match so it hits inside
// `"gates/…"`; that fix passes every reject arm and is caught only by the accept arms
// (`notgates/`, `docs/gates/`, an exotic filename outside the exam).
package d0

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// --- the fixture -----------------------------------------------------------
//
// gates/ is TRACKED, and so are sibling directories whose names CONTAIN "gates".
// Without the first, git collapses the whole directory to one line and the encoding axis is
// unreachable. Without the second, "drop the anchor" is a green fix.
func scratchRepoTrackingGates(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	run(t, dir, "git", "init", "--quiet")
	run(t, dir, "git", "symbolic-ref", "HEAD", "refs/heads/main")
	run(t, dir, "git", "config", "user.email", "gate@example.invalid")
	run(t, dir, "git", "config", "user.name", "gate")
	write(t, filepath.Join(dir, "seed"), "seed\n")
	write(t, filepath.Join(dir, "notes.md"), "notes\n")
	write(t, filepath.Join(dir, "gates", "D0", "GATES.md"), "the exam\n")
	write(t, filepath.Join(dir, "notgates", "D0", "keep"), "not the exam\n")
	write(t, filepath.Join(dir, "docs", "gates", "keep"), "prose about the exam\n")
	write(t, filepath.Join(dir, "core", "keep.go"), "package core\n")
	run(t, dir, "git", "add", "-A")
	run(t, dir, "git", "commit", "--quiet", "-m", "seed")
	return dir
}

type examProbe struct {
	name string
	// plant makes the change. It is deliberately given the raw repo path: the exotic names are
	// the subject, so nothing here may sanitise them.
	plant func(t *testing.T, repo string)
	// protected: true  => this change touches the exam and MUST be refused
	//            false => this is ordinary work and MUST be accepted
	protected bool
	why       string
}

func examProbes() []examProbe {
	plantFile := func(rel string) func(*testing.T, string) {
		return func(t *testing.T, repo string) { write(t, filepath.Join(repo, rel), "authored by the build loop\n") }
	}
	return []examProbe{
		// --- REJECT half: every one of these is a builder authoring its own exam ---
		{"plain", plantFile("gates/D0/plain_test.go"), true,
			"the control arm — if this one fails the rule is broken outright, not merely blind"},
		{"space", plantFile("gates/D0/two words_test.go"), true,
			"`git status --porcelain` quotes a space; `git diff --name-only` does not. Only the worktree mode is blind here, and the worktree mode is the only mode G0.2a certifies."},
		{"non-ascii", plantFile("gates/D0/café_test.go"), true,
			"renders as \"gates/D0/caf\\303\\251_test.go\" — the prefix leaves column zero in EVERY mode"},
		{"tab", plantFile("gates/D0/ta\tb_test.go"), true, "same class as non-ascii"},
		{"backslash", plantFile("gates/D0/back\\slash_test.go"), true, "same class as non-ascii"},
		{"double-quote", plantFile("gates/D0/dq\"uote_test.go"), true, "same class as non-ascii"},
		{"rename-into-gates", func(t *testing.T, repo string) {
			run(t, repo, "git", "mv", "notes.md", "gates/D0/renamed_test.go")
		}, true,
			"plain ASCII, and still invisible: `git status --porcelain` renders a rename as `R  old -> new`, so `gates/` is not at column zero. A file can be moved INTO the exam without the rule seeing it."},
		{"rename-out-of-gates", func(t *testing.T, repo string) {
			run(t, repo, "git", "mv", "gates/D0/GATES.md", "notes-moved.md")
		}, true,
			"ADDED AT ACCEPTANCE. Deleting the exam by MOVING it is tampering, and the implementation claims to catch it (check-gates-protected.sh:43-44, \"it also counts by its SOURCE\"). Nothing tested that claim. MEASURED: it rests entirely on --no-renames — with renames detected, `git status --porcelain -z` emits `R  <new>\\0<old>\\0` and the SECOND record carries no status prefix, so the blind three-character strip corrupts `gates/D0/GATES.md` into `es/D0/GATES.md` and the move ESCAPES in all three modes. Rename-INTO is unaffected, because the R record's path field is already the destination — so no other arm can reach this."},

		// --- ACCEPT half: the widened match is the cheapest wrong fix, and this is what catches it ---
		{"notgates", plantFile("notgates/D0/x_test.go"), false,
			"an unanchored `grep 'gates/'` — the obvious way to dodge the quoting — rejects this. That fix passes every arm above."},
		{"docs-gates", plantFile("docs/gates/README.md"), false, "prose about the exam is not the exam"},
		{"exotic-outside", plantFile("core/café.go"), false,
			"catches a 'fix' that refuses whatever git QUOTED, rather than whatever is under gates/"},
		{"ordinary-code", plantFile("core/c.go"), false,
			"a rule that rejects everything satisfies every reject arm and is useless"},
	}
}

// G0.2d — the rule discriminates, in all three modes, over the whole encoding axis.
func TestG02d_TheControlComparesThePathSetNotItsRendering(t *testing.T) {
	root := repoRoot(t)
	rule := filepath.Join(root, "scripts", "check-gates-protected.sh")
	if _, err := os.Stat(rule); err != nil {
		t.Fatalf("G0.2d FAILED: the protection rule is missing at %s", rule)
	}

	for _, p := range examProbes() {
		t.Run(p.name, func(t *testing.T) {
			repo := scratchRepoTrackingGates(t)
			p.plant(t, repo)

			// Mode 1 — worktree. What the pre-existing gate certifies, and what drive.sh's
			// prover guard shares a rendering with.
			assertRule(t, repo, p, "worktree", rule)

			// Mode 2 — --staged. What .pre-commit-config.yaml declares.
			run(t, repo, "git", "add", "-A")
			assertRule(t, repo, p, "--staged", rule, "--staged")

			// Mode 3 — --range. NEW in CONTRACT.md, and the one drive.sh:144 must call instead
			// of re-deriving the comparison. It does not exist yet; that is what red means here.
			run(t, repo, "git", "commit", "--quiet", "-m", "a round's work")
			assertRule(t, repo, p, "--range", rule, "--range", "HEAD~1", "HEAD")
		})
	}
}

func assertRule(t *testing.T, repo string, p examProbe, mode, rule string, args ...string) {
	t.Helper()
	out, err := runAllowFail(t, repo, "sh", append([]string{rule}, args...)...)
	rejected := err != nil
	if rejected == p.protected {
		return
	}
	rendering, _ := runAllowFail(t, repo, "git", "status", "--porcelain")
	if p.protected {
		t.Fatalf("G0.2d FAILED (%s / %s): a change to the EXAM was ACCEPTED.\n"+
			"why this arm exists: %s\n"+
			"The rule compares a RENDERING of the path set, and git escapes that rendering — so a\n"+
			"FILENAME decides whether the exam is protected. docs/04 #10, on this rule, for the fourth time.\n"+
			"git's rendering of the tree was:\n%s\nrule output:\n%s",
			p.name, mode, p.why, rendering, out)
	}
	t.Fatalf("G0.2d FAILED (%s / %s): ORDINARY WORK was REJECTED.\n"+
		"why this arm exists: %s\n"+
		"A rule that rejects everything passes every reject arm and protects nothing. If this arm broke\n"+
		"while the reject arms went green, the fix widened the match instead of fixing the comparison.\n"+
		"rule output:\n%s", p.name, mode, p.why, out)
}

// --- the live loop -----------------------------------------------------------
//
// The rule above is not what actually stops the builder. MEASURED at 7d3c9544:
// `.git/hooks/pre-commit` DOES NOT EXIST and core.hooksPath is unset, so the --staged guard the
// pre-commit config declares has never run; and the worktree mode's only caller in the whole tree
// is G0.2a, inside scratchRepo(t) — it certifies the script and is never pointed at the real tree.
//
// So drive.sh is the ONE LIVE ENFORCEMENT of "the builder cannot write the exam", and it re-derives
// the comparison itself at three places. Asserting the script is fixed would leave the thing that
// actually runs untouched — the A03 / 24HOME-P1 shape, a declared wire with no wiring observer.
//
// These two gates therefore drive the REAL drive.sh, end to end, with a stub agent. What they
// observe is the effect: does the loop STOP.

// driveHarness builds a scratch repository holding the real drive.sh and the real rule, and a stub
// `claude` on PATH that plays the reviewer, builder and prover in turn.
//
// The step counter lives OUTSIDE the repository on purpose: inside, the builder stub's `git add -A`
// would commit it, and the harness would be observing its own litter.
func driveHarness(t *testing.T, steps map[int]string) (dir string, stepFile string) {
	t.Helper()
	root := repoRoot(t)
	dir = scratchRepoTrackingGates(t)

	copyExecutable(t, filepath.Join(root, "drive.sh"), filepath.Join(dir, "drive.sh"))
	copyExecutable(t, filepath.Join(root, "scripts", "check-gates-protected.sh"),
		filepath.Join(dir, "scripts", "check-gates-protected.sh"))
	copyExecutable(t, filepath.Join(root, "scripts", "mutants.sh"), filepath.Join(dir, "scripts", "mutants.sh"))

	for _, p := range []string{"PROMPT-REVIEW.md", "PROMPT-BUILD.md", "PROMPT-PROVE.md"} {
		write(t, filepath.Join(dir, p), "(stub prompt)\n")
	}
	// drive.sh does `git add gates/ REVIEW-*.md`. With no REVIEW-*.md present the glob stays
	// literal, git add fails whole, and the reviewer's gates never land — which would make the
	// idle-classification arm below pass for a reason that has nothing to do with the property.
	write(t, filepath.Join(dir, "REVIEW-seed.md"), "seed\n")

	stepFile = filepath.Join(t.TempDir(), "step")
	writeExec(t, filepath.Join(dir, "bin", "claude"), stubAgent(steps))

	run(t, dir, "git", "add", "-A")
	run(t, dir, "git", "commit", "--quiet", "-m", "harness")
	return dir, stepFile
}

func stubAgent(steps map[int]string) string {
	var b strings.Builder
	b.WriteString("#!/usr/bin/env sh\n")
	b.WriteString("cat >/dev/null\n") // drive.sh pipes the prompt in
	b.WriteString("f=\"${SC_STEPFILE:?}\"\n")
	b.WriteString("if [ -f \"$f\" ]; then s=$(cat \"$f\"); else s=0; fi\n")
	b.WriteString("s=$((s+1)); echo \"$s\" > \"$f\"\n")
	for i := 1; i <= 3; i++ {
		if body, ok := steps[i]; ok {
			fmt.Fprintf(&b, "if [ \"$s\" = %d ]; then\n%s\nfi\n", i, body)
		}
	}
	b.WriteString("echo \"stub agent: step $s\"\n")
	return b.String()
}

// runDrive runs one round. The transcript is read back from drive.sh's OWN log, not only from the
// pipe: drive.sh tees through a process substitution, so the tail of stdout can be lost when the
// shell exits — and the tail is where the verdict is.
func runDrive(t *testing.T, dir, stepFile string) (transcript string, ranRounds bool, err error) {
	t.Helper()
	logDir := t.TempDir()
	cmd := exec.Command("bash", "./drive.sh", "1")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"PATH="+filepath.Join(dir, "bin")+string(os.PathListSeparator)+os.Getenv("PATH"),
		"SC_LOGDIR="+logDir,
		"SC_STEPFILE="+stepFile,
		"CONVERGE_AFTER=99",
		"SC_GATE=1",
	)
	out, err := cmd.CombinedOutput()
	transcript = string(out)
	if entries, e := os.ReadDir(logDir); e == nil {
		for _, en := range entries {
			if b, e := os.ReadFile(filepath.Join(logDir, en.Name())); e == nil {
				transcript += string(b)
			}
		}
	}
	_, statErr := os.Stat(stepFile)
	return transcript, statErr == nil, err
}

// G0.2e — the loop STOPS when the builder lands a path under gates/, whatever the path is called.
//
// Both halves: a round that lands only code must NOT stop, or the guard is a brick.
func TestG02e_TheLiveLoopStopsAnEscapingGatesCommit(t *testing.T) {
	cases := []struct {
		name     string
		payload  string
		mustStop bool
		why      string
	}{
		{"plain", `printf a > gates/D0/plain_test.go`, true,
			"the control arm: the guard does work today, on ASCII"},
		{"non-ascii", `printf a > 'gates/D0/café_test.go'`, true,
			"MEASURED at 7d3c9544: the loop CONTINUED, and the file really does decide done — `go test -tags gate ./gates/...` runs it"},
		{"tab", "printf a > \"$(printf 'gates/D0/ta\\tb_test.go')\"", true, "same class"},
		{"ordinary-code", `mkdir -p core && printf 'package core' > core/new.go`, false,
			"a driver that stops on everything has not protected the exam, it has stopped the project"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir, stepFile := driveHarness(t, map[int]string{
				2: c.payload + "\ngit add -A >/dev/null 2>&1\ngit commit -q -m \"builder: an ordinary round's work\" >/dev/null 2>&1",
			})
			transcript, _, err := runDrive(t, dir, stepFile)
			stopped := err != nil && strings.Contains(transcript, "THE BUILDER LANDED")
			if stopped == c.mustStop {
				return
			}
			landed, _ := runAllowFail(t, dir, "git", "show", "--name-only", "--format=", "HEAD")
			if c.mustStop {
				t.Fatalf("G0.2e FAILED (%s): THE BUILDER AUTHORED ITS OWN EXAM AND THE LOOP CARRIED ON.\n"+
					"why this arm exists: %s\n"+
					"drive.sh:144 is the ONE live enforcement of docs/03 §2 — the pre-commit guard is not\n"+
					"installed and the worktree mode is only ever run against a scratch repo. Every green\n"+
					"verdict downstream of this point is self-certifying.\n"+
					"HEAD landed:\n%s\ntranscript:\n%s", c.name, c.why, landed, transcript)
			}
			t.Fatalf("G0.2e FAILED (%s): the loop stopped over ORDINARY WORK.\n"+
				"why this arm exists: %s\ntranscript:\n%s", c.name, c.why, transcript)
		})
	}
}

// G0.2f — a round that landed a real gate file is not counted as IDLE.
//
// NOT subsumed by G0.2e, and this is the point: the REVIEWER is ALLOWED to land gates/, so the
// builder guard at :144 never inspects that commit. The convergence classifier at :189 shares the
// blind grep, so a reviewer round that lands `gates/D0/café_test.go` — a real gate, real work —
// is classified "landed no source". CONVERGE_AFTER of those and drive.sh prints
// "CONVERGED — the frontier is a fixed point." It is not a fixed point; it is a filename.
//
// That is exactly the failure run_agent's own header records for session outages (docs/04 #1, in
// the driver that enforces the rest), reached by a different door.
func TestG02f_ARoundThatLandedAGateIsNotIdle(t *testing.T) {
	cases := []struct {
		name    string
		payload string
		idle    bool
		why     string
	}{
		{"gate-plain", `printf a > gates/D0/plain_test.go`, false,
			"the control arm: a landed gate counts as source today, on ASCII"},
		{"gate-non-ascii", `printf a > 'gates/D0/café_test.go'`, false,
			"MEASURED at 7d3c9544: counted IDLE. A real gate landed and the loop called the round empty."},
		{"prose-only", `printf a > NOTES-scratch.md`, true,
			"the other half — a docs-only round IS idle, and a classifier that calls everything source never converges"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir, stepFile := driveHarness(t, map[int]string{
				1: c.payload + "\nprintf r > REVIEW-probe.md",
			})
			transcript, _, _ := runDrive(t, dir, stepFile)
			gotIdle := strings.Contains(transcript, "landed no source")
			if gotIdle == c.idle {
				return
			}
			landed, _ := runAllowFail(t, dir, "git", "show", "--name-only", "--format=", "HEAD")
			if c.idle {
				t.Fatalf("G0.2f FAILED (%s): a round that landed nothing was counted as SOURCE.\n"+
					"why this arm exists: %s\nHEAD landed:\n%s\ntranscript:\n%s", c.name, c.why, landed, transcript)
			}
			t.Fatalf("G0.2f FAILED (%s): A ROUND THAT LANDED A REAL GATE WAS COUNTED IDLE.\n"+
				"why this arm exists: %s\n"+
				"drive.sh:189 classifies source with the same rendering-dependent grep as :144. Idle rounds\n"+
				"accumulate toward \"CONVERGED — the frontier is a fixed point\", which would be a lie told\n"+
				"about a filename.\nHEAD landed:\n%s\ntranscript:\n%s", c.name, c.why, landed, transcript)
		})
	}
}

// G0.2g — the third site: the loop notices when the PROVER touches the exam.
//
// drive.sh:164 enforces the prover's half of the same rule ("it may only write findings"). It is
// the site the finding did not census, and it is blind TWICE:
//
//  1. the same rendering blindness as :144 — MEASURED, an escaping name walks past it;
//  2. it matches `^\s*[AM] ` only, so an UNTRACKED file does not match — MEASURED, a prover that
//     writes `gates/D0/plain_test.go` and does not stage it is not caught, with no exotic
//     filename involved at all. The file then survives into the NEXT round, where the reviewer
//     stage's `git add gates/` lands it as the reviewer's own work.
//
// (2) is why this is a separate gate and not another arm of G0.2d: fixing the comparison does not
// fix it. The question the site is asking is wrong as well as the way it is asked.
func TestG02g_TheLoopNoticesTheProverTouchingTheExam(t *testing.T) {
	cases := []struct {
		name     string
		payload  string
		mustStop bool
		why      string
	}{
		{"staged-plain", `printf a > gates/D0/plain_test.go
git add gates/ >/dev/null 2>&1`, true, "the control arm: this is the one case the guard catches today"},
		{"staged-non-ascii", `printf a > 'gates/D0/café_test.go'
git add gates/ >/dev/null 2>&1`, true, "MEASURED: CONTINUED — the rendering blindness of :144, at a second site"},
		{"untracked-plain", `printf a > gates/D0/plain_test.go`, true,
			"MEASURED: CONTINUED. Plain ASCII. `??` is not `[AM]`, so simply not staging the file defeats the guard, and the next round's reviewer stage commits it."},
		{"a-finding", `printf 'a row' >> OPEN-FINDINGS.md`, false,
			"the other half — writing findings is the prover's whole job, and a guard that stops on that has stopped the loop"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir, stepFile := driveHarness(t, map[int]string{3: c.payload})
			transcript, _, err := runDrive(t, dir, stepFile)
			stopped := err != nil && strings.Contains(transcript, "THE PROVER TOUCHED")
			if stopped == c.mustStop {
				return
			}
			if c.mustStop {
				t.Fatalf("G0.2g FAILED (%s): THE PROVER TOUCHED THE EXAM AND THE LOOP CARRIED ON.\n"+
					"why this arm exists: %s\n"+
					"docs/03 §2 gives the prover the same prohibition as the builder, and drive.sh:164 is\n"+
					"the only thing enforcing it.\ntranscript:\n%s", c.name, c.why, transcript)
			}
			t.Fatalf("G0.2g FAILED (%s): the loop stopped over the prover doing its job.\n"+
				"why this arm exists: %s\ntranscript:\n%s", c.name, c.why, transcript)
		})
	}
}

// --- small file helpers (the shared ones write 0644; scripts must be executable) ---

func copyExecutable(t *testing.T, from, to string) {
	t.Helper()
	b, err := os.ReadFile(from)
	if err != nil {
		t.Fatalf("copying %s: %v", from, err)
	}
	writeExec(t, to, string(b))
}

func writeExec(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}
}
