//go:build gate

// Gate G0.3k — THE GATE ENUMERATION FINDS EVERY GATE `go test -run` CAN TARGET.
//
// OPEN-FINDINGS 24MUT-P6 (LOW). Reviewer-authored at the pass-53 review, in answer to the builder's
// `H-r18-1`: *"I need the gate first, or an explicit reviewer ruling that this one lands ungated and why."*
// The ruling is that it does not land ungated — the row's own diagnosis is that **both** previous fixes to
// this scanner shipped ungated, so there is no mutant to rot, and a third ungated fix is the finding
// repeated rather than closed. `REVIEW-*.md` §5 records the builder was right to refuse.
//
// THE DEFECT. `F-fd-2` upgraded `gate_tests` from a grep to a state machine that tracks raw strings and
// block comments — and left its ANCHOR at grep grade: `line ~ /^func Test/` (`:287`). `^func` adds an
// unstated second condition, *and at column 0*, which is a property of **gofmt, not of Go**. A tab-indented
// top-level `func TestX` is a legal, `-run`-targetable gate that the enumeration returns nothing for.
//
// AND THE FALL-THROUGH IS WHAT MAKES IT A FALSE COVER RATHER THAN A REFUSAL. In a multi-gate-file
// directory, a file the scanner finds zero names in `continue`s with no `missing` entry (`:577-582` —
// `gate_count -eq 1` is the only case that lands in `missing`). So the gate is not enumerated, not
// flagged, and not covered: it reads covered. 21 of 33 gate directories take this route and seven of them
// are multi-file.
//
// THE VALIDATION CANNOT SEE IT, AND THAT IS THE REUSABLE PART. `:278` records *"VALIDATED, not asserted:
// 143/143 files agree with go/parser"*, and the prover re-ran that oracle independently and got AGREE=143
// DISAGREE=0. The validation is honest and it is blind: **every file in the corpus is gofmt'd, so the
// corpus cannot contain the counterexample**, and a 143/143 run will still print 143/143 the day the anchor
// breaks. Ask what corpus a validation could not contain (`REVIEW-F-r13-1-24CITE-P2.md`) — here the answer
// is the entire defect.
//
// HOW THIS GATE ANSWERS IT WITHOUT INHERITING THE SAME BLINDNESS. It does not compare the scanner to a
// second implementation of the scanner, and it does not assert from the reviewer's reading that the
// construct is legal Go. It ASKS THE COMPILER, with the primitive `mutants.sh` already owns (`count_matches`
// / `go test -list`): the synthetic gate is listed by `go test -tags gate -list` — that is what
// "`-run`-targetable" means, executed rather than claimed — and THEN the coverage verdict must account for
// it. An oracle the defect cannot reach is the only kind worth having here.
//
// REACHABILITY IS LOW AND IS STATED EXACTLY, because a gate whose premise is overstated gets discounted:
// both constructs are NOT gofmt-stable, so this needs a gate file authored and never gofmt'd, and nothing
// in the loop enforces gofmt — `.git/hooks/` holds only `.sample` files and `scripts/hooks/gofmt-check.sh`
// has zero callers. No adversary is required or claimed; an authoring slip suffices, and it fails in the
// direction where being wrong reads as done.
//
// BOTH HALVES. Arm 1: an indented gate with no mutant must reach `MISSING` (RED today). Arm 2: the same
// indented gate WITH a mutant naming it must read covered — a scanner that "fixes" this by flagging every
// file it cannot fully parse has made the check useless rather than strict, and `:570-575` already refuses
// loudly for the one case where the scan genuinely cannot be completed. Arm 2 is green today FOR A REASON
// THE FIX REPLACES (the gate is not enumerated at all, so it cannot be flagged) and must be green after it
// for a different one (it is enumerated, and its mutant names it). Stated because a control arm whose
// reason silently changes is a control arm nobody re-reads.
package d0

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	g03kPlain    = "TestG94AtColumnZero"
	g03kIndented = "TestG94IndentedButRunnable"
)

// g03kScratch builds a throwaway repo whose `gates/alpha` holds TWO gate files — which is what puts the
// unit on the fall-through path rather than the single-file path that already flags this correctly.
//
//	g_plain_test.go     `func TestG94AtColumnZero` at column 0, always carrying a mutant
//	g_indented_test.go  the SAME declaration behind one TAB, carrying a mutant only if `covered`
//
// One byte of difference between the two files' declarations, and it is a byte Go does not read.
func g03kScratch(t *testing.T, covered bool) string {
	t.Helper()
	root := repoRoot(t)
	dir := t.TempDir()

	runner, err := os.ReadFile(filepath.Join(root, "scripts", "mutants.sh"))
	if err != nil {
		t.Fatalf("reading the runner under test: %v", err)
	}
	write(t, filepath.Join(dir, "scripts", "mutants.sh"), string(runner))
	write(t, filepath.Join(dir, "go.mod"), "module gatescratch\n\ngo 1.26\n")

	write(t, filepath.Join(dir, "gates", "alpha", "g_plain_test.go"),
		"//go:build gate\n\npackage alpha\n\nimport \"testing\"\n\nfunc "+g03kPlain+"(t *testing.T) {}\n")
	// The tab is the entire mutation of the corpus, and it is deliberate rather than a formatting accident
	// in this file: gofmt would remove it, which is exactly why the validation corpus cannot hold it.
	write(t, filepath.Join(dir, "gates", "alpha", "g_indented_test.go"),
		"//go:build gate\n\npackage alpha\n\nimport \"testing\"\n\n\tfunc "+g03kIndented+"(t *testing.T) {}\n")

	names := []string{g03kPlain}
	if covered {
		names = append(names, g03kIndented)
	}
	for i, n := range names {
		subject := "s" + string(rune('a'+i)) + ".txt"
		write(t, filepath.Join(dir, "subject", subject), "UNMUTATED\n")
		script := "#!/bin/sh\nset -eu\n" +
			"f=\"subject/" + subject + "\"\n" +
			"if ! grep -q 'UNMUTATED' \"$f\"; then echo 'anchor absent' >&2; exit 1; fi\n" +
			"perl -pi -e 's/UNMUTATED/MUTATED/' \"$f\"\n" +
			"if ! grep -q 'MUTATED' \"$f\"; then echo 'did not land' >&2; exit 1; fi\n" +
			"exit 0\n"
		p := filepath.Join(dir, "gates", "alpha", "mutants", "m"+subject+".sh")
		write(t, p, script)
		if err := os.Chmod(p, 0o755); err != nil {
			t.Fatal(err)
		}
		write(t, filepath.Join(dir, "gates", "alpha", "mutants", "m"+subject+".gate"), n+"\n")
	}

	run(t, dir, "git", "init", "--quiet")
	run(t, dir, "git", "config", "user.email", "gate@example.invalid")
	run(t, dir, "git", "config", "user.name", "gate")
	run(t, dir, "git", "add", "-A")
	run(t, dir, "git", "commit", "--quiet", "--no-verify", "-m", "scratch enumeration harness")
	return dir
}

// g03kAssertReallyAGate asks the COMPILER, not the reviewer, whether the indented declaration is a gate
// `go test -run` can target. `mutants.sh` already uses this exact primitive to classify a gate's tags
// (`count_matches`), so this is the oracle the scanner's own file reaches for one function away — and
// unlike a second hand-written parser it cannot inherit the anchor's assumption.
//
// If this ever fails the finding's premise is gone and the arm below means nothing, so it is asserted
// first and separately rather than folded into the verdict.
func g03kAssertReallyAGate(t *testing.T, dir string) {
	t.Helper()
	out, err := runAllowFail(t, dir, "go", "test", "-tags", "gate", "-list", ".*", "./gates/alpha/")
	if err != nil {
		t.Fatalf("G0.3k: the synthetic unit does not build, so nothing below is a measurement of the "+
			"scanner: %v\n%s", err, out)
	}
	if !strings.Contains(out, g03kIndented) {
		t.Fatalf("G0.3k: `go test -list` does not list %s, so this gate's PREMISE is false — an indented "+
			"top-level func would not be a runnable gate and the scanner would be right to skip it. Do not "+
			"weaken the gate on this; re-measure the premise.\n%s", g03kIndented, out)
	}
}

// ARM 1 — the defect. A runnable gate with no mutant, invisible to the enumeration, reads covered.
func TestG03k_AnIndentedGateIsStillEnumerated(t *testing.T) {
	dir := g03kScratch(t, false)
	g03kAssertReallyAGate(t, dir)

	out, _ := runAllowFail(t, dir, "sh", filepath.Join(dir, "scripts", "mutants.sh"),
		"--verify-coverage", "gates/alpha")

	if !strings.Contains(g03iMissingLine(out), g03kIndented) {
		t.Errorf("G0.3k FAILED: %s is a gate `go test -list` prints and `-run` targets — asserted above by "+
			"the compiler, not by me — it has no recorded mutant, and the coverage run does not report it "+
			"MISSING.\n"+
			"`gate_tests` anchors on `^func Test` (mutants.sh, gate_tests): the state machine was upgraded to "+
			"AST-grade by F-fd-2 and the ANCHOR was left at grep-grade, so it carries an unstated second "+
			"condition — AND AT COLUMN 0 — which is a property of gofmt, not of Go. In a multi-gate-file "+
			"directory a file with zero enumerated names falls through with no `missing` entry, so the gate "+
			"is not enumerated, not flagged, and reads covered.\n"+
			"The 143/143 go/parser validation cannot see this and never will: every file in the corpus is "+
			"gofmt'd, so the corpus cannot contain the counterexample.\n\n%s", g03kIndented, out)
	}
	if strings.Contains(out, g03CoveredLn) {
		t.Errorf("G0.3k FAILED: the unit was reported COVERED with a runnable gate in it that no recorded "+
			"mutant names.\n\n%s", out)
	}
}

// ARM 2 — the control. The same indented gate, now named by a mutant that applies, must read covered. A
// scanner made "safe" by refusing everything it does not recognise has moved the blindness, not removed
// it — and the one case where the scan genuinely cannot be completed (an unterminated raw string, F-fd-2)
// already has its own loud refusal in verify_coverage ("cannot enumerate the gates in … — REFUSING").
func TestG03k2_AnIndentedGateWithAMutantStillReadsCovered(t *testing.T) {
	dir := g03kScratch(t, true)
	g03kAssertReallyAGate(t, dir)

	out, err := runAllowFail(t, dir, "sh", filepath.Join(dir, "scripts", "mutants.sh"),
		"--verify-coverage", "gates/alpha")

	if err != nil {
		t.Errorf("G0.3k2 FAILED: --verify-coverage did not pass over a unit in which EVERY gate, indented "+
			"or not, is named by a recorded mutant that applies.\n\n%s", out)
	}
	if m := g03iMissingLine(out); m != "" {
		t.Errorf("G0.3k2 FAILED: a gate was reported MISSING although every gate in the unit is named by "+
			"an applying mutant.\n%s\n\n%s", m, out)
	}
	if !strings.Contains(out, g03CoveredLn) {
		t.Errorf("G0.3k2 FAILED: no covered verdict for a fully covered unit.\n\n%s", out)
	}
}
