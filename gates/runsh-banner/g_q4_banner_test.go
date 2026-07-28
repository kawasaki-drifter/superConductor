//go:build gate

// Gates G-Q4-a … G-Q4-c — scripts/run.sh never instructs the developer to run something that does not
// exist. BUILD-QUEUE.md Q4; gates/runsh-banner/CONTRACT.md.
//
// Written against BUILD-QUEUE Q4, docs/04, the measured 24BUNDLE-P1 finding, and the EXISTING run.sh
// (an earlier unit's code, which docs/03 §3 permits reading — the unit under gate here is Q4's change,
// which does not exist yet).
//
// RED at authoring time on (a) and (b): run.sh:214 prints `cd app && swift run` and `app/` was retired in
// 35ccdca. (c) is GREEN by design — it is the anti-vacuity half, and without it the cheapest way to pass
// (a) and (b) is to print nothing at all.
//
// AMENDED AT ACCEPTANCE 2026-07-28 (CONTRACT.md change-log row 1 — the mutant pass measured this file
// VACUOUS four ways, and docs/03 §3 makes that a defect in the gate, not a fact to be recorded):
//
//	1. the surface was "lines starting with printf|say|die|warn" — run.sh emits user-facing text with
//	   `echo` in three places, so an echoed instruction was invisible;
//	2. `scripts/run.sh --help` PRINTS lines 2-30 of the file verbatim (`:46`), so the largest
//	   user-facing surface in the script was the one no scanner read — and that is exactly where the
//	   builder reported the same stale claim still lives (F-Q4-1);
//	3. (c) searched the WHOLE file's emitter lines for its four tokens, so deleting the banner's
//	   `.run/scd.log` line left it green off an unrelated `die` on a failure path.
//
// The amendment does not widen what counts as a violation. It corrects what counts as text the script
// shows a human — from a regex the reviewer happened to have in mind, to the emitter idioms this script
// actually uses PLUS the help output observed by EXECUTING it. H-q4-textual is thereby half-discharged:
// the help surface is now an executed observation, not a scan.
package runshbanner

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// runSH is the governed artifact under test.
const runSH = "scripts/run.sh"

// -----------------------------------------------------------------------------
// G-Q4-a — no `cd <dir>` in the instruction text names a directory that does not exist.
//
// This is the defect Q4 was raised for, stated generally: `app/` was retired by 35ccdca and the
// instruction telling a developer to `cd` into it survived the removal of the directory itself. A gate
// pinned to the literal string "app" would go green the moment the next directory is retired.
// -----------------------------------------------------------------------------
func TestGQ4A_NoInstructionCdsIntoAMissingDirectory(t *testing.T) {
	root := repoRoot(t)

	// The scanner's teeth, proven in BOTH directions before it is trusted on the real artifact.
	if f := missingCdTargets(root, emitted("printf '  cd app && swift run\\n'\n")); len(f) == 0 {
		t.Fatalf("G-Q4-a FAILED (negative control): the scanner did not flag an instruction to `cd app` when\n" +
			"app/ does not exist. A scanner that cannot see the defect it exists to catch makes the positive\n" +
			"result meaningless (docs/04 #3 — a check that checks nothing and reports success).")
	}
	// The same defect in the OTHER spelling this script really uses (`:49`, `:164`). Measured at
	// acceptance: without `echo` in the emitter set, this mutant left the gate green.
	if f := missingCdTargets(root, emitted("echo '  cd app && ./scd-ui'\n")); len(f) == 0 {
		t.Fatalf("G-Q4-a FAILED (negative control): the scanner did not flag an echoed `cd app`. run.sh emits\n" +
			"user-facing text with echo as well as printf; a gate that reads only one of them is keyed on the\n" +
			"reviewer's habit, not on what the script shows a human.")
	}
	// The clean control uses a `cd` against a directory that REALLY EXISTS. This is what proves the
	// scanner keys on EXISTENCE and not on the presence of the word `cd` — a check that rejects every
	// `cd` would pass the artifact-scan below for the wrong reason forever.
	if f := missingCdTargets(root, emitted("printf '  cd scripts && sh run-stop.sh\\n'\n")); len(f) != 0 {
		t.Fatalf("G-Q4-a FAILED (negative control): the scanner flagged `cd scripts`, and scripts/ exists: %v.\n"+
			"A check that rejects everything proves nothing about the artifact.", f)
	}
	// ...and the help surface, proven on a SYNTHESIZED script that emits its own header the way run.sh
	// does. This control is what makes `--help` observable rather than assumed: it is executed.
	if f := missingCdTargets(root, helpLines(t, synthHelpScript(t, "#   Launch it:  cd app && ./scd-ui"))); len(f) == 0 {
		t.Fatalf("G-Q4-a FAILED (negative control): the scanner did not flag a dead `cd` printed by --help.\n" +
			"run.sh:46 prints lines 2-30 of itself; a `#` in column 1 does not make a line unprinted.")
	}
	if f := missingCdTargets(root, helpLines(t, synthHelpScript(t, "#   Stop it:  cd scripts && sh run-stop.sh"))); len(f) != 0 {
		t.Fatalf("G-Q4-a FAILED (negative control): the help scanner flagged a live path: %v.", f)
	}

	if f := missingCdTargets(root, userFacingLines(t, root)); len(f) != 0 {
		t.Fatalf("G-Q4-a FAILED: %s shows the developer an instruction to change into a directory that does\n"+
			"not exist: %v\n\n"+
			"An operator or developer who follows it gets `no such file or directory` from the launcher that\n"+
			"just told them the box was up. This is the docs/04 #2 shape at the instruction layer: the script\n"+
			"reports success and hands over a next step that cannot be taken.\n\n"+
			"BUILD-QUEUE Q4's ruling (gates/runsh-banner/CONTRACT.md) is DELETE, not repoint — the obvious\n"+
			"replacement is measured broken (24BUNDLE-P1: the sandboxed shell cannot discover .run/ by climbing\n"+
			"from its CWD), and whether the shell launches at all is Track B, which run.sh does not own.", runSH, f)
	}
}

// -----------------------------------------------------------------------------
// G-Q4-b — the instruction text does not tell anyone to launch the Swift shell.
//
// This forbids the CHEAPEST-GREEN fix: repointing the dead `cd app && swift run` at the Xcode scheme.
// That passes (a) — `superConductor.xcodeproj` exists — and ships an instruction whose result is a shell
// that reports "The appliance isn't running" (24BUNDLE-P1, measured: ENABLE_APP_SANDBOX=YES, Wire.swift
// walks up from a CWD that the sandbox puts inside the container).
//
// The ruling is overturnable — through CONTRACT.md's change log, which is a recorded decision, and not by
// quietly editing a printf. Or, as acceptance measured, by moving the instruction into the header block
// that --help prints, which is why this scanner now reads that surface too.
// -----------------------------------------------------------------------------
func TestGQ4B_NoInstructionLaunchesTheSwiftShell(t *testing.T) {
	root := repoRoot(t)

	for _, dirty := range []string{
		"printf '  cd app && swift run\\n'\n",
		"printf '  open superConductor.xcodeproj\\n'\n",
		"say 'build the shell: xcodebuild -scheme superConductor'\n",
		"echo '  swift build && swift run'\n",
	} {
		if f := swiftLaunchInstructions(emitted(dirty)); len(f) == 0 {
			t.Fatalf("G-Q4-b FAILED (negative control): the scanner did not flag %q as a shell-launch\n"+
				"instruction. Every form of the cheapest-green fix must be visible to it, or it forbids only\n"+
				"the one spelling the reviewer happened to think of.", strings.TrimSpace(dirty))
		}
	}
	if f := swiftLaunchInstructions(emitted("printf '  scripts/run-stop.sh\\n'\n")); len(f) != 0 {
		t.Fatalf("G-Q4-b FAILED (negative control): the scanner flagged an ordinary instruction: %v.", f)
	}
	if f := swiftLaunchInstructions(helpLines(t, synthHelpScript(t, "#   Launch the operator app:  swift run"))); len(f) == 0 {
		t.Fatalf("G-Q4-b FAILED (negative control): the scanner did not flag a shell-launch instruction\n" +
			"printed by --help — the surface where a 'documentation-only' change lands.")
	}

	if f := swiftLaunchInstructions(userFacingLines(t, root)); len(f) != 0 {
		t.Fatalf("G-Q4-b FAILED: %s instructs the developer to launch the Swift shell: %v\n\n"+
			"Q4's ruling is DELETE, not repoint (gates/runsh-banner/CONTRACT.md). The shell's ability to\n"+
			"rendezvous with the appliance from a repo checkout is MEASURED FALSE (24BUNDLE-P1) and is Track\n"+
			"B's to establish; whether the Swift surface is gated at all is an open operator question\n"+
			"(24BUNDLE-P3). A dev launcher that documents an ungoverned surface is where the next stale\n"+
			"instruction comes from — this one survived from 35ccdca to Q4 unnoticed.", runSH, f)
	}
}

// -----------------------------------------------------------------------------
// G-Q4-c — the banner is INTACT: the fix removed one dead instruction, not the operator's information.
//
// GREEN at authoring time, by design. It is the second half: a rule that deletes everything passes "names
// no dead path". Without this, `run.sh` satisfies (a) and (b) by printing nothing — and the developer
// loses the address, the token, the log and the way to stop the box.
//
// The four tokens are required IN THE SUCCESS BANNER, not anywhere in the file. Measured at acceptance:
// with a file-wide search, deleting the banner's `.run/scd.log` line left this green, because a `die` on
// a boot-failure path mentions the same string. "The token appears somewhere in the script" is a proxy;
// "the banner the operator is handed at the end of a successful launch says it" is the effect.
// -----------------------------------------------------------------------------
func TestGQ4C_BannerStillTellsTheOperatorWhatItMust(t *testing.T) {
	root := repoRoot(t)

	// The extractor's teeth, both directions, before it is trusted. A banner-block extractor that
	// returned the whole file would re-introduce exactly the vacuity this test was amended for.
	const synth = "die \"boot failed, see .run/scd.log\"\n" +
		"x=1\n" +
		"printf '\\n+ superConductor is up.\\n'\n" +
		"printf '  address : %s (.run/address)\\n' \"$a\"\n" +
		"\n" +
		"echo done\n"
	sb := strings.Join(bannerLines(synth), "\n")
	if !strings.Contains(sb, ".run/address") {
		t.Fatalf("G-Q4-c FAILED (negative control): the banner extractor lost a line that IS in the banner:\n%s", sb)
	}
	if strings.Contains(sb, ".run/scd.log") {
		t.Fatalf("G-Q4-c FAILED (negative control): the banner extractor reached a `die` ABOVE the banner and\n"+
			"would credit a failure-path message for the banner's content:\n%s", sb)
	}
	if got := bannerLines("printf 'hello\\n'\n"); len(got) != 0 {
		t.Fatalf("G-Q4-c FAILED (negative control): the extractor found a banner in a script that has none: %v.\n"+
			"If a deleted banner reads as an empty-but-present banner, the deletion passes.", got)
	}

	banner := strings.Join(bannerLines(readArtifact(t, root)), "\n")
	for _, must := range []string{".run/address", ".run/token", ".run/scd.log", "scripts/run-stop.sh"} {
		if !strings.Contains(banner, must) {
			t.Fatalf("G-Q4-c FAILED: the success banner of %s no longer tells the developer about %q.\n\n"+
				"Q4 is the deletion of ONE dead instruction (`cd app && swift run`). Deleting the banner — or\n"+
				"any of the four things it must report: where the box listens, the bearer token, the log, and\n"+
				"how to stop it — is the vacuous way to pass G-Q4-a and G-Q4-b, and it costs the developer\n"+
				"everything the launcher exists to hand over.\n\nBanner block found:\n%s", runSH, must, banner)
		}
	}
	// ...and the one repo path among them must really be there — the same existence rule as (a), applied
	// to the instruction the banner keeps rather than the one it drops.
	if st, err := os.Stat(filepath.Join(root, "scripts", "run-stop.sh")); err != nil || st.IsDir() {
		t.Fatalf("G-Q4-c FAILED: the banner names scripts/run-stop.sh and it is not a file on disk (%v).\n"+
			"The surviving instructions are held to the same standard as the deleted one.", err)
	}
}

// =============================================================================
// The scanners — each proven in both directions at its call site.
// =============================================================================

var (
	// emitters are the idioms this script uses to put text in front of a human. `say`/`die` (lines
	// 52-53) are printf wrappers; `warn`/`cat` are included so a later helper is covered by construction
	// rather than by remembering to add it here. `echo` is here because run.sh already uses it for
	// user-facing text (:49, :164) — its absence was a measured vacuity at acceptance.
	emitters = regexp.MustCompile(`^\s*(printf|say|die|warn|echo|cat)\b`)
	// cdTarget matches a LITERAL `cd <token>`. It deliberately does not match `cd "${root}"` — a token
	// built by interpolation is invisible here, which is H-q4-textual's limit, recorded in CONTRACT.md
	// rather than papered over. The defect Q4 exists for is a literal.
	cdTarget = regexp.MustCompile(`\bcd\s+([A-Za-z0-9._][A-Za-z0-9._/-]*)`)
	// swiftLaunch matches every spelling of "go and launch the Swift shell" that the cheapest-green fix
	// could take.
	swiftLaunch = regexp.MustCompile(`swift\s+(run|build)|xcodebuild|\.xcodeproj`)
	// bannerStart is the first line of the success banner — the one thing printed only on the happy
	// path. If it is absent, the script has no success banner at all.
	bannerStart = regexp.MustCompile(`superConductor is up`)
)

// emitted returns the lines of a script body that put text in front of a human.
func emitted(body string) []string {
	var out []string
	for _, l := range strings.Split(body, "\n") {
		if emitters.MatchString(l) {
			out = append(out, l)
		}
	}
	return out
}

// bannerLines returns the SUCCESS BANNER block: the run of emitter lines beginning at "superConductor is
// up" and ending at the first line that emits nothing (or EOF). Empty when there is no banner — which is
// a red, not a pass.
func bannerLines(body string) []string {
	lines := strings.Split(body, "\n")
	start := -1
	for i, l := range lines {
		if bannerStart.MatchString(l) && emitters.MatchString(l) {
			start = i
			break
		}
	}
	if start < 0 {
		return nil
	}
	var out []string
	for _, l := range lines[start:] {
		if !emitters.MatchString(l) {
			break
		}
		out = append(out, l)
	}
	return out
}

// userFacingLines is every line of text scripts/run.sh shows a human: its emitter lines, plus the REAL
// stdout of `run.sh --help` — observed by executing it, because :46 renders the file's own header and no
// scan of "comment vs code" can know that.
func userFacingLines(t *testing.T, root string) []string {
	t.Helper()
	script := filepath.Join(root, runSH)
	return append(emitted(readArtifact(t, root)), helpLines(t, script)...)
}

// helpLines runs `bash <script> --help` and returns its stdout. A script that cannot be asked for help,
// or that answers with nothing, is a gate failure: the surface exists and must be observable. The
// timeout is load-bearing — if --help ever stops being a print-and-exit path, this must fail loudly
// rather than boot the appliance from inside a gate.
func helpLines(t *testing.T, script string) []string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "bash", script, "--help").Output()
	if err != nil {
		t.Fatalf("G-Q4 FAILED: cannot observe the --help surface of %s: %v\n"+
			"This is not a pass. The help text is user-facing output; a gate that cannot read it is blind\n"+
			"to the largest instruction surface in the script.", script, err)
	}
	if len(strings.TrimSpace(string(out))) == 0 {
		t.Fatalf("G-Q4 FAILED: %s --help printed nothing. A scanner over an empty surface flags nothing and\n"+
			"passes everything (docs/04 #3).", script)
	}
	return strings.Split(string(out), "\n")
}

// synthHelpScript writes a throwaway script that renders its own header block the way run.sh does, so
// the help scanner can be proven in both directions without mutating the artifact.
func synthHelpScript(t *testing.T, headerLine string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "synth.sh")
	body := "#!/usr/bin/env bash\n" +
		"# synth — a scratch launcher\n" +
		headerLine + "\n" +
		"#\n" +
		"set -u\n" +
		"case \"${1:-}\" in -h|--help) sed -n '2,4p' \"$0\" | sed 's/^# \\{0,1\\}//'; exit 0 ;; esac\n" +
		"echo 'this script does nothing else'\n"
	if err := os.WriteFile(p, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

// missingCdTargets returns every literal `cd <dir>` in user-facing text whose directory does not exist.
func missingCdTargets(root string, lines []string) []string {
	var f []string
	for _, l := range lines {
		for _, m := range cdTarget.FindAllStringSubmatch(l, -1) {
			target := strings.TrimSuffix(m[1], "/")
			if st, err := os.Stat(filepath.Join(root, target)); err != nil || !st.IsDir() {
				f = append(f, "instruction `cd "+target+"` but "+target+"/ does not exist: "+strings.TrimSpace(l))
			}
		}
	}
	return f
}

// swiftLaunchInstructions returns every instruction that tells the reader to launch or build the Swift
// shell.
func swiftLaunchInstructions(lines []string) []string {
	var f []string
	for _, l := range lines {
		if m := swiftLaunch.FindString(l); m != "" {
			f = append(f, "shell-launch instruction ("+m+"): "+strings.TrimSpace(l))
		}
	}
	return f
}

// =============================================================================
// Small helpers
// =============================================================================

func readArtifact(t *testing.T, root string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, runSH))
	if err != nil {
		t.Fatalf("G-Q4 FAILED: cannot read the governed artifact %s: %v", runSH, err)
	}
	return string(b)
}

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found walking up from cwd")
		}
		dir = parent
	}
}
