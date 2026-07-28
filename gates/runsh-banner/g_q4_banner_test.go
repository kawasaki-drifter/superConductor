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
// H-q4-textual, stated where it is committed rather than in prose alone: every check here scans a shell
// script's source text. run.sh's user-facing instructions ARE string literals — the text is the artifact,
// not a proxy for behaviour somewhere else (the same justification G-SRES-g uses for the committed
// plist). It stops being true for any instruction composed at runtime; see G-Q4-a's limit below.
package runshbanner

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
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
	if f := missingCdTargets(root, "printf '  cd app && swift run\\n'\n"); len(f) == 0 {
		t.Fatalf("G-Q4-a FAILED (negative control): the scanner did not flag an instruction to `cd app` when\n" +
			"app/ does not exist. A scanner that cannot see the defect it exists to catch makes the positive\n" +
			"result meaningless (docs/04 #3 — a check that checks nothing and reports success).")
	}
	// The clean control uses a `cd` against a directory that REALLY EXISTS. This is what proves the
	// scanner keys on EXISTENCE and not on the presence of the word `cd` — a check that rejects every
	// `cd` would pass the artifact-scan below for the wrong reason forever.
	if f := missingCdTargets(root, "printf '  cd scripts && sh run-stop.sh\\n'\n"); len(f) != 0 {
		t.Fatalf("G-Q4-a FAILED (negative control): the scanner flagged `cd scripts`, and scripts/ exists: %v.\n"+
			"A check that rejects everything proves nothing about the artifact.", f)
	}

	body := readArtifact(t, root)
	if f := missingCdTargets(root, body); len(f) != 0 {
		t.Fatalf("G-Q4-a FAILED: %s prints an instruction to change into a directory that does not exist: %v\n\n"+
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
// quietly editing a printf, which is how the dead line got there.
// -----------------------------------------------------------------------------
func TestGQ4B_NoInstructionLaunchesTheSwiftShell(t *testing.T) {
	root := repoRoot(t)

	for _, dirty := range []string{
		"printf '  cd app && swift run\\n'\n",
		"printf '  open superConductor.xcodeproj\\n'\n",
		"say 'build the shell: xcodebuild -scheme superConductor'\n",
	} {
		if f := swiftLaunchInstructions(dirty); len(f) == 0 {
			t.Fatalf("G-Q4-b FAILED (negative control): the scanner did not flag %q as a shell-launch\n"+
				"instruction. Every form of the cheapest-green fix must be visible to it, or it forbids only\n"+
				"the one spelling the reviewer happened to think of.", strings.TrimSpace(dirty))
		}
	}
	if f := swiftLaunchInstructions("printf '  scripts/run-stop.sh\\n'\n"); len(f) != 0 {
		t.Fatalf("G-Q4-b FAILED (negative control): the scanner flagged an ordinary instruction: %v.", f)
	}

	body := readArtifact(t, root)
	if f := swiftLaunchInstructions(body); len(f) != 0 {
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
// -----------------------------------------------------------------------------
func TestGQ4C_BannerStillTellsTheOperatorWhatItMust(t *testing.T) {
	root := repoRoot(t)
	body := readArtifact(t, root)
	instr := strings.Join(instructionLines(body), "\n")

	for _, must := range []string{".run/address", ".run/token", ".run/scd.log", "scripts/run-stop.sh"} {
		if !strings.Contains(instr, must) {
			t.Fatalf("G-Q4-c FAILED: %s no longer tells the developer about %q.\n\n"+
				"Q4 is the deletion of ONE dead instruction (`cd app && swift run`). Deleting the banner — or\n"+
				"any of the four things it must report: where the box listens, the bearer token, the log, and\n"+
				"how to stop it — is the vacuous way to pass G-Q4-a and G-Q4-b, and it costs the developer\n"+
				"everything the launcher exists to hand over.\n\nInstruction text found:\n%s", runSH, must, instr)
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
	// instruction matches the lines that produce user-facing output. run.sh's `say`/`die` (lines 52-53)
	// are printf wrappers; `warn` is included so a later helper is covered by construction rather than by
	// remembering to add it here.
	instruction = regexp.MustCompile(`^\s*(printf|say|die|warn)\b`)
	// cdTarget matches a LITERAL `cd <token>`. It deliberately does not match `cd "${root}"` — a token
	// built by interpolation is invisible here, which is H-q4-textual's limit, recorded in CONTRACT.md
	// rather than papered over. The defect Q4 exists for is a literal.
	cdTarget = regexp.MustCompile(`\bcd\s+([A-Za-z0-9._][A-Za-z0-9._/-]*)`)
	// swiftLaunch matches every spelling of "go and launch the Swift shell" that the cheapest-green fix
	// could take.
	swiftLaunch = regexp.MustCompile(`swift\s+(run|build)|xcodebuild|\.xcodeproj`)
)

// instructionLines returns the lines of the script that emit user-facing text.
func instructionLines(body string) []string {
	var out []string
	for _, l := range strings.Split(body, "\n") {
		if instruction.MatchString(l) {
			out = append(out, l)
		}
	}
	return out
}

// missingCdTargets returns every literal `cd <dir>` in the instruction text whose directory does not
// exist in the repo.
func missingCdTargets(root, body string) []string {
	var f []string
	for _, l := range instructionLines(body) {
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
func swiftLaunchInstructions(body string) []string {
	var f []string
	for _, l := range instructionLines(body) {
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
