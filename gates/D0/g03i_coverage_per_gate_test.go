//go:build gate

// Gate G0.3i — COVERAGE IS DECIDED AT THE GRANULARITY IT IS REPORTED AT.
//
// OPEN-FINDINGS 24MUT-P10 (HIGH). Reviewer-authored at the pass-53 review, from the finding's stated fix
// property. The implementation was read only after the defect was reproduced independently, below.
//
// THE DEFECT. `verify_coverage` REPORTS at test-function granularity — `MISSING mutants for: TestX TestY`
// names gates — and DECIDES at file granularity on one of its two routes. `:480` truncates the gate file's
// id at the first underscore (`g03_mutant_runner_test.go` -> `g03`); `id_evidence` then globs
// `mutants/g03*`, which matches every mutant in that family; and if any of them applies, `:511`
// **`continue`s to the next FILE** — skipping `:609-626`, the only code in the function that ever asks
//
//	does this mutant NAME this gate?
//
// So in an id-carrying file holding two gates, one mutant naming the FIRST certifies the SECOND. The second
// gate is certified by a mutant that has never been near it, and it never reaches the `MISSING` line — the
// one set this project's standing instruction says to diff between rounds.
//
// MEASURED BEFORE THIS GATE WAS WRITTEN, in a throwaway repo holding a copy of the runner, one gate file
// with two top-level gates and one mutant naming only the first — the same construction the arms below
// build. The two arms differ in ONE character of the gate file's name:
//
//	g93_two_gates_test.go  (id `g93`)  -> `all gates in gates/alpha have a recorded mutant that still
//	                                       applies`, RC=0            <- the second gate, certified by nothing
//	g_two_gates_test.go    (id `g`)    -> `MISSING mutants for: TestG93NamedByNothing`, RC=1
//
// The honest answer already exists one route over. This gate is not asking for a new rule; it is asking for
// the rule the runner already has to be the one that decides.
//
// THE COST WAS EIGHT GATES, TREE-WIDE, and three of them are in this directory: `TestG02b`,
// `TestG03c` — the gate `CONTRACT.md:123` credits with catching two of the reviewer's own restore bugs —
// and `TestG04e`. Also `gates/L1.2 TestG12c` (tripwire #2) and `gates/L2.4 TestG24f_ProvenanceStaysAccurate`
// (tripwire #3, provenance-never-launders, whose file holds two gates and whose single `g24f` mutant names
// the other one). `REVIEW-r17-accept.md` §0 declared *"gates/D0 is DONE … the first round in which the unit
// that owns the exam is fully covered by the exam"*. That is false for three gates, and this reviewer wrote
// it — in the same document whose §5 queues arms for two of them.
//
// AND THE DEFERRAL THAT LET IT STAND WAS MINE TOO. `H-r17-3` accepted the file-granularity collapse on the
// grounds that *"it errs toward MISSING, which is a request to re-author a mutant somebody does have to
// re-author"*. That is true of ROT and false of ABSENCE: the same mechanism is fail-SAFE in the direction
// that was enumerated and fail-OPEN in the direction that was not. One direction was measured; the other
// was reasoned. This gate is the second direction.
//
// WHY THE ROUND THAT AIMED AT THIS FUNCTION MISSED IT. Five of the seven gates authored last round
// (G0.3f/f2/g/g2/g3) observe this exact function, and every one asks *does EVERY recorded mutant naming
// this gate still apply* — the ROT and NO-OP directions, on both routes. **Not one asks whether a gate with
// NO naming mutant reaches `MISSING`.** The round asked "does every mutant still apply" and never asked
// "does every gate have one", which is the half `docs/03` §3 leads with.
//
// THREE ARMS, and arm 2 is not decoration:
//
//	arm 1  the id route — the defect. RED today.
//	arm 2  the per-GATE route, identical in every other respect — the honest behaviour, GREEN today. It is
//	       here because the fix is a NARROWING, and a narrowing can be delivered by loosening the other
//	       side. If arm 2 ever goes red, the two routes have been reconciled downwards.
//	arm 3  the control — every gate named by its own applying mutant must still read COVERED. A coverage
//	       check that reports MISSING no matter what has not been made strict; it has been made useless
//	       (G0.2a, G0.3a, and this reviewer's own recorded error).
//
// AND EACH DEFECT ARM ASSERTS THE ATTRIBUTION, not just the count: the gate that IS named by an applying
// mutant must NOT appear in the `MISSING` line. "Flag the whole file whenever any gate in it is uncovered"
// passes a MISSING-name assertion and sends the reviewer to re-author a mutant that is fine — and it is the
// live shape of the per-FILE collapse (F-r13-1), not a hypothetical.
//
// WHAT THIS DOES NOT ASSERT: the exit code. `--verify-coverage` returns 1 for a rot as well as for an
// uncovered gate, so an rc assertion cannot tell this defect from the sweep failing, and a gate satisfied by
// rc alone is satisfied by a broken harness. The observation is the VERDICT LINE, as in G0.3f and G0.3g.
//
// NOTHING HERE TOUCHES THIS REPOSITORY. Every arm builds a throwaway git repo holding a COPY of the runner
// under test (the G0.3d harness), so this gate leaves no litter in the tree it is judging — which matters
// more than usual for a gate about a runner whose own fingerprint carves untracked paths out (`24RUN-P8`).
package d0

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// g03iMutant describes one recorded mutant of the synthetic unit: which subject file it rewrites, and which
// gate its `.gate` control file names.
type g03iMutant struct {
	name    string // mutant basename; its PREFIX is what puts a unit on the id route or not
	subject string // a TRACKED file it really rewrites — a no-op mutation is refused, and correctly
	names   string // the -run pattern: the gate this mutant claims to certify
}

// g03iScratch builds a throwaway repo: a copy of the runner, one gate FILE declaring `tests` as top-level
// gates, and the given mutants. Returns the repo root. The gate bodies are empty because `verify_coverage`
// never runs them — it applies mutants and reads names — so a body here would be decoration that has to be
// kept compiling.
func g03iScratch(t *testing.T, gateFile string, tests []string, muts []g03iMutant) string {
	t.Helper()
	root := repoRoot(t)
	dir := t.TempDir()

	runner, err := os.ReadFile(filepath.Join(root, "scripts", "mutants.sh"))
	if err != nil {
		t.Fatalf("reading the runner under test: %v", err)
	}
	write(t, filepath.Join(dir, "scripts", "mutants.sh"), string(runner))
	write(t, filepath.Join(dir, "go.mod"), "module gatescratch\n\ngo 1.26\n")

	body := "//go:build gate\n\npackage alpha\n\nimport \"testing\"\n\n"
	for _, name := range tests {
		body += "func " + name + "(t *testing.T) {}\n\n"
	}
	write(t, filepath.Join(dir, "gates", "alpha", gateFile), body)

	for _, m := range muts {
		write(t, filepath.Join(dir, "subject", m.subject), "UNMUTATED\n")
		// Explicit if/then throughout, and it asserts its own landing. `grep && exit 1` under `set -e` is
		// ambiguous across shells (gates/README.md), and a mutant whose guard may not run is a mutant that
		// can report success having done nothing — which is the class this whole file is about.
		script := "#!/bin/sh\nset -eu\n" +
			"f=\"subject/" + m.subject + "\"\n" +
			"if [ ! -f \"$f\" ]; then echo \"" + m.name + ": $f is missing\" >&2; exit 1; fi\n" +
			"if ! grep -q 'UNMUTATED' \"$f\"; then echo \"" + m.name + ": anchor absent\" >&2; exit 1; fi\n" +
			"perl -pi -e 's/UNMUTATED/MUTATED/' \"$f\"\n" +
			"if ! grep -q 'MUTATED' \"$f\"; then echo \"" + m.name + ": the mutation did not land\" >&2; exit 1; fi\n" +
			"exit 0\n"
		p := filepath.Join(dir, "gates", "alpha", "mutants", m.name+".sh")
		write(t, p, script)
		if err := os.Chmod(p, 0o755); err != nil {
			t.Fatal(err)
		}
		write(t, filepath.Join(dir, "gates", "alpha", "mutants", m.name+".gate"), m.names+"\n")
	}

	run(t, dir, "git", "init", "--quiet")
	run(t, dir, "git", "config", "user.email", "gate@example.invalid")
	run(t, dir, "git", "config", "user.name", "gate")
	run(t, dir, "git", "add", "-A")
	run(t, dir, "git", "commit", "--quiet", "--no-verify", "-m", "scratch coverage harness")
	return dir
}

// g03iCoverage runs --verify-coverage in the scratch repo and returns its whole output.
func g03iCoverage(t *testing.T, dir string) string {
	t.Helper()
	out, _ := runAllowFail(t, dir, "sh", filepath.Join(dir, "scripts", "mutants.sh"),
		"--verify-coverage", "gates/alpha")
	return out
}

// g03iMissingLine returns the `MISSING mutants for:` line, or "" if the run printed none.
func g03iMissingLine(out string) string {
	for _, l := range strings.Split(out, "\n") {
		if strings.HasPrefix(l, "MISSING mutants for:") {
			return l
		}
	}
	return ""
}

const (
	g03iNamed   = "TestG93NamedByAMutant"
	g03iUnnamed = "TestG93NamedByNothing"
)

// g03iAssertOnlyTheUnnamedIsMissing is the whole judgement, and it is three assertions because the defect
// and its two cheapest false fixes are three different things.
func g03iAssertOnlyTheUnnamedIsMissing(t *testing.T, arm, out string) {
	t.Helper()

	if strings.Contains(out, g03CoveredLn) {
		t.Errorf("G0.3i FAILED (%s): the run reported the unit COVERED. Its second gate %s is named by no "+
			"recorded mutant at all — the only mutant in the unit declares %s — so it is certified by "+
			"nothing, and this verdict says otherwise.\n"+
			"The verdict is REPORTED per gate and DECIDED per file: the id route matches the family glob, "+
			"finds an applying mutant, and `continue`s past the only rule that ever asks whether a mutant "+
			"NAMES this gate. 24MUT-P10 measured eight gates tree-wide in this state, three of them in "+
			"gates/D0.\n\n%s", arm, g03iUnnamed, g03iNamed, out)
	}

	missing := g03iMissingLine(out)
	if !strings.Contains(missing, g03iUnnamed) {
		t.Errorf("G0.3i FAILED (%s): %s never reached the MISSING line.\n"+
			"MISSING is the set this project's standing instruction says to diff between rounds "+
			"(\"MEASURE THE COVERAGE DELTA, NEVER THE EXIT CODE\"). A gate that cannot reach it is a gate "+
			"nobody is ever asked to write a mutant for.\n\n%s", arm, g03iUnnamed, out)
	}

	// The other direction, inside the defect arm: a gate that IS named by an applying mutant must not be
	// dragged into the accusation. "Flag every gate in the file whenever one of them is uncovered" would
	// satisfy the two assertions above and be wrong — it is F-r13-1's per-FILE collapse wearing the fix's
	// uniform, and it sends the reviewer to re-author a mutant that is fine.
	if strings.Contains(missing, g03iNamed) {
		t.Errorf("G0.3i FAILED (%s): %s is named by a recorded mutant that applies, and it was reported "+
			"MISSING anyway. Coverage must be decided per gate in BOTH directions; a check that flags the "+
			"whole file has moved the granularity error, not fixed it.\n\n%s", arm, g03iNamed, missing)
	}
}

// ARM 1 — THE ID ROUTE. `g93_two_gates_test.go` -> id `g93`, which identifies a gate file, so `:511` takes
// the id route and never reaches the per-GATE rule. This is where 24MUT-P10 was measured.
func TestG03i_AGateNamedByNoMutantReachesMissingOnTheIdRoute(t *testing.T) {
	dir := g03iScratch(t, "g93_two_gates_test.go",
		[]string{g03iNamed, g03iUnnamed},
		[]g03iMutant{{name: "g93-first", subject: "alpha.txt", names: g03iNamed}})

	g03iAssertOnlyTheUnnamedIsMissing(t, "id route", g03iCoverage(t, dir))
}

// ARM 2 — THE PER-GATE ROUTE, and the ONLY difference from arm 1 is one character of the gate file's name:
// `g_two_gates_test.go` -> id `g`, which names the project's convention rather than a gate, so the unit
// falls through to `:609-626`. GREEN today, deliberately.
//
// It is here because the fix is a NARROWING, and every narrowing can be delivered by loosening the other
// side instead — deleting the per-GATE rule's pattern match would make both routes agree, and both wrong.
// 21 of 33 gate directories take this route, including gates/L2.3's twelve gate files and
// gates/guard-output's five, so this arm is also the standing observer for most of the tree's coverage.
func TestG03i2_AGateNamedByNoMutantReachesMissingOnThePerGateRoute(t *testing.T) {
	dir := g03iScratch(t, "g_two_gates_test.go",
		[]string{g03iNamed, g03iUnnamed},
		[]g03iMutant{{name: "g93-first", subject: "alpha.txt", names: g03iNamed}})

	g03iAssertOnlyTheUnnamedIsMissing(t, "per-GATE route", g03iCoverage(t, dir))
}

// ARM 3 — THE CONTROL, on both routes. Two gates, two mutants, each naming its own gate and each really
// mutating. This must read COVERED, or the check has been made useless rather than strict.
func TestG03i3_AGateNamedByItsOwnMutantStillReadsCovered(t *testing.T) {
	for _, arm := range []struct{ label, gateFile string }{
		{"id route", "g93_two_gates_test.go"},
		{"per-GATE route", "g_two_gates_test.go"},
	} {
		dir := g03iScratch(t, arm.gateFile,
			[]string{g03iNamed, g03iUnnamed},
			[]g03iMutant{
				{name: "g93-first", subject: "alpha.txt", names: g03iNamed},
				{name: "g93-second", subject: "beta.txt", names: g03iUnnamed},
			})

		out := g03iCoverage(t, dir)
		if m := g03iMissingLine(out); m != "" {
			t.Errorf("G0.3i3 FAILED (%s): every gate in the unit is named by a recorded mutant that "+
				"applies, and the run reported one MISSING anyway.\n%s\n\n%s", arm.label, m, out)
		}
		if !strings.Contains(out, g03CoveredLn) {
			t.Errorf("G0.3i3 FAILED (%s): no covered verdict was printed for a fully covered unit. A "+
				"coverage check that reports MISSING no matter what is as useless as a rule that rejects "+
				"everything.\n\n%s", arm.label, out)
		}
	}
}
