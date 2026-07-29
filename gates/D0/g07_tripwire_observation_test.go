//go:build gate

// G0.7 — a tripwire index line that claims it was observed this round must have been observed.
//
// OPEN-FINDINGS 24TRIP-P6 (HIGH). `just tripwire` judged every tripwire by `go test`'s EXIT CODE, and
// `go test -run <pattern>` matching NO test exits 0. 18 of the 19 executed index lines had no execution
// assertion at all. MEASURED by the prover: renaming `TestG22g_RecordRefusesRawDML`, or changing ONE
// build-tag character on `gates/L2.2/g22g_raw_dml_test.go` (`//go:build gate` -> `//go:build gate &&
// livegate`), left the target at exit 0 printing `deterministic subset GREEN`, with the index still
// printing the line and its teeth — and `--apply-all` then reclassified the mutant as a livegate one
// and DEFERRED it indefinitely. Four mechanisms, one edit, and `docs/00` §3's append-only record was
// observed by nothing anywhere.
//
// It is the MIRROR of G0.6. G0.6 catches *parked but observable* — a capability statement that is
// false. This catches *claimed-executed but not observed* — a proof statement that is false. The
// parked list and the executed list are the two halves of the same index and only one of them had a
// gate.
//
// WHERE THE FIX WENT, AND WHY IT IS NOT HERE. The runner already had this guard three times over
// (`scripts/mutants.sh`: tag misclassification, `base_ran -eq 0` -> NORUN, `ran -eq 0` -> return 4). In
// the same tree, the same rename gave `--apply` exit 4 "GATE DID NOT EXECUTE" and `just tripwire` exit
// 0 GREEN: the guard was correct and in the wrong file. So the fix is `scripts/tripwire-observe.sh` —
// every executed index line is now PRINTED BY the observation that produced it, against a count
// declared on the line — and this gate holds that mechanism honest.
//
// TWO HALVES, AND THEY ARE DIFFERENT KINDS OF CHECK. Half one EXECUTES the observer against real
// packages and asserts its verdict in six directions; that is the effect, and the mutant
// `g07-observer-accepts-a-shortfall` proves it has teeth. Half two READS the recipe and is a structural
// check — it cannot prove the recipe works, only that the recipe cannot route around the observer.
// Naming that distinction is the point: a structural check presented as an effect check is how the
// import-check-over-a-stringly-typed-dependency went green over a regression.
package d0

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

const observerScript = "scripts/tripwire-observe.sh"

// fixturePkg is a package under testdata/ — excluded from `./...`, so it is never itself part of the
// exam, and reachable by explicit path, which is what these controls need.
const fixturePkg = "./gates/D0/testdata/observer/"

func TestG07_EveryExecutedTripwireIsCounted(t *testing.T) {
	root := repoRoot(t)

	if _, err := os.Stat(filepath.Join(root, observerScript)); err != nil {
		t.Fatalf("G0.7 FAILED: %s is missing (%v).\n"+
			"That script IS the per-round observation. Without it the index is prose again.", observerScript, err)
	}

	// --- Half one: the observer's EFFECT, six directions, executed for real. --------------------
	//
	// (b) is the defect itself. (c) is the same defect wearing a different hat — a selection that
	// silently narrows. (d) is the way this check would be neutered without touching a line of it:
	// declare zero and every count matches.
	for _, c := range []struct {
		name string
		args []string
		want int // expected exit status of the observer
		why  string
	}{
		{"a real test, correctly declared", []string{"--want", "1", "--run", "TestD0ObserverFixturePasses"}, 0,
			"if this is not 0 the observer cannot see a real observation, and every tripwire is red forever —\n" +
				"which is the failure mode that gets a check deleted rather than fixed"},
		{"a -run pattern that matches NOTHING", []string{"--want", "1", "--run", "TestD0NoSuchTripwireAnywhere"}, 1,
			"THE defect (24TRIP-P6): `go test` exits 0 with nothing to run, so a renamed, deleted or\n" +
				"retagged tripwire reads as green"},
		{"fewer tests than declared", []string{"--want", "2", "--run", "TestD0ObserverFixturePasses"}, 1,
			"a family selection that loses a member must be a shortfall, not a narrowing nobody sees\n" +
				"(`TestG_L22h_` selects five)"},
		{"a declaration of zero", []string{"--want", "0", "--run", "TestD0ObserverFixturePasses"}, 3,
			"an index line that claims to observe nothing is not an observation. If `--want 0` were\n" +
				"accepted, this whole mechanism could be turned off one line at a time and stay green"},
		{"a test that SKIPS, default policy", []string{"--want", "1", "--run", "TestD0ObserverFixtureSkips"}, 1,
			"a skip is never coverage (docs/06 never-fired vs working). A tripwire that starts skipping —\n" +
				"a missing host capability, a guard clause added upstream — is not observed"},
		{"a test that SKIPS, declared unreachable", []string{"--want", "1", "--skip", "unreachable", "--run", "TestD0ObserverFixtureSkips"}, 0,
			"and the rule must not reject everything: G-REOPEN-e and the seal family are honestly\n" +
				"unreachable on some hosts, and they print UNREACHABLE, which is a different word from green"},
	} {
		args := append([]string{observerScript, "--label", "G0.7 control", "--pkg", fixturePkg}, c.args...)
		got := runObserver(t, root, args)
		if got != c.want {
			t.Fatalf("G0.7 FAILED (observer control, %s): exit %d, want %d.\n\n%s\n\n"+
				"args: %v", c.name, got, c.want, c.why, c.args)
		}
	}

	// --- Half two: the recipe cannot route around the observer. ----------------------------------
	b, err := os.ReadFile(filepath.Join(root, "justfile"))
	if err != nil {
		t.Fatalf("G0.7 FAILED: no justfile: %v", err)
	}
	recipe := justRecipe(t, string(b), "tripwire")
	if recipe == "" {
		t.Fatal("G0.7 FAILED: no `tripwire` recipe in the justfile. That recipe IS the per-round observation.")
	}

	// Negative controls on the scanner first — on synthesized recipes, before the real one is
	// trusted. Each is a way the next author bypasses the observer without meaning to.
	for _, c := range []struct {
		name, body string
		wantFail   bool
	}{
		{"a bare `go test` that RUNS tests", `
    obs() { bash scripts/tripwire-observe.sh "$@" || det=1; }
    obs --label "x" --want 1 --run 'TestX' --pkg ./gates/L2.2/
    go test -tags gate -count=1 -run 'TestY' ./gates/L2.2/
    if [ "$det" -ne 0 ]; then exit 1; fi
`, true},
		{"an observation that declares no count", `
    obs() { bash scripts/tripwire-observe.sh "$@" || det=1; }
    obs --label "x" --run 'TestX' --pkg ./gates/L2.2/
    if [ "$det" -ne 0 ]; then exit 1; fi
`, true},
		{"an observation that declares zero", `
    obs() { bash scripts/tripwire-observe.sh "$@" || det=1; }
    obs --label "x" --want 0 --run 'TestX' --pkg ./gates/L2.2/
    if [ "$det" -ne 0 ]; then exit 1; fi
`, true},
		{"a hand-echoed index line claiming green", `
    obs() { bash scripts/tripwire-observe.sh "$@" || det=1; }
    obs --label "x" --want 1 --run 'TestX' --pkg ./gates/L2.2/
    echo "  hand-written-tripwire -> L2.2/TestY  green"
    if [ "$det" -ne 0 ]; then exit 1; fi
`, true},
		{"a wrapper that swallows the observer's verdict", `
    obs() { bash scripts/tripwire-observe.sh "$@"; }
    obs --label "x" --want 1 --run 'TestX' --pkg ./gates/L2.2/
    if [ "$det" -ne 0 ]; then exit 1; fi
`, true},
		{"no observations at all", `
    echo "== TRIPWIRES — deterministic, executed this round =="
    echo "  nothing here"
`, true},
		{"the legitimate shape", `
    obs() { bash scripts/tripwire-observe.sh "$@" || det=1; }
    obs --label "x" --want 1 --run 'TestX' --pkg ./gates/L2.2/
    obs --label "y" --want 5 --run 'TestY_' --pkg ./gates/L2.2/
    go test -tags gate -c -o "${bin}" ./gates/L2.3/
    echo "  z -> L2.3/TestZ  UNREACHABLE-PER-ROUND (no codesigning identity)"
    echo "== TRIPWIRES — unreachable-per-round (LIVE hardware / unbuilt) =="
    echo "        go test -tags 'gate livegate' -count=1 -run TestLive ./gates/L1.2/"
    if [ "$det" -ne 0 ]; then exit 1; fi
`, false},
	} {
		problems := executedBlockProblems(c.body)
		if c.wantFail && len(problems) == 0 {
			t.Fatalf("G0.7 FAILED (negative control, %s): the scanner found nothing wrong.\n"+
				"A check that cannot see the bypass it exists to catch reports green forever (docs/04 #3).", c.name)
		}
		if !c.wantFail && len(problems) != 0 {
			t.Fatalf("G0.7 FAILED (negative control, %s): the scanner rejected a legitimate recipe:\n  %s\n\n"+
				"A rule that flags everything gets loosened until it flags nothing. Note what it must ACCEPT:\n"+
				"a `go test -c` compile (that observes nothing), and an echoed line that says UNREACHABLE.",
				c.name, strings.Join(problems, "\n  "))
		}
	}

	if problems := executedBlockProblems(recipe); len(problems) > 0 {
		t.Fatalf("G0.7 FAILED: the tripwire recipe's executed block can claim an observation it did not make:\n\n  %s\n\n"+
			"Every executed index line must be PRINTED BY the observation that produced it — one call to\n"+
			"%s with a `--want` count declared on the line. Do not lower a count to make a line green: the\n"+
			"count IS the claim (OPEN-FINDINGS 24TRIP-P6).",
			strings.Join(problems, "\n  "), observerScript)
	}
}

// executedBlockProblems reads the part of the recipe ABOVE the parked heading — the block that claims
// things were observed this round — and reports every way it could claim one it did not make.
//
// Position-based like G0.6's scanner, and for the same reason: the parked block below the heading is
// judged by G0.6 under a different rule, and a scanner that judged both the same way would be wrong in
// one of them.
func executedBlockProblems(recipe string) []string {
	lines := strings.Split(recipe, "\n")
	end := len(lines)
	for i, l := range lines {
		if isParkedHeading(l) {
			end = i
			break
		}
	}
	executed := lines[:end]

	var problems []string
	observations := 0
	sawWrapper := false
	// The verdict is scanned over the WHOLE recipe, not the executed block: the target's `exit 1` sits
	// below the parked index, after everything has been printed. Measured — the first draft looked for
	// it in the executed block only and rejected its own legitimate control.
	sawVerdict := strings.Contains(recipe, `"$det" -ne 0`)

	// Continuations: an observation is written across several lines with trailing backslashes, so the
	// scanner joins them first. A scanner that read one physical line at a time would report every
	// real observation as declaring no count — and would then be "fixed" by deleting the rule.
	var joined []string
	var cur strings.Builder
	for _, l := range executed {
		t := strings.TrimRight(l, " \t")
		if strings.HasSuffix(t, `\`) {
			cur.WriteString(strings.TrimSuffix(t, `\`))
			cur.WriteString(" ")
			continue
		}
		cur.WriteString(t)
		joined = append(joined, cur.String())
		cur.Reset()
	}
	if cur.Len() > 0 {
		joined = append(joined, cur.String())
	}

	for _, l := range joined {
		trimmed := strings.TrimSpace(l)
		if strings.HasPrefix(trimmed, "#") {
			continue // a comment describing the mechanism is not the mechanism
		}
		if strings.HasPrefix(trimmed, "obs()") {
			sawWrapper = true
			if !strings.Contains(trimmed, observerScript) {
				problems = append(problems, "the `obs` wrapper does not call "+observerScript+": "+trimmed)
			}
			if !strings.Contains(trimmed, "det=1") {
				problems = append(problems, "the `obs` wrapper does not record a failure into `det` — a RED observation would be swallowed: "+trimmed)
			}
			continue
		}
		// A `go test` that RUNS tests, outside the observer, is an observation nobody counted.
		if k := strings.Index(trimmed, "go test"); k >= 0 && !strings.Contains(trimmed, observerScript) {
			f := shellFields(trimmed[k:])
			compileOnly := false
			for _, a := range f {
				if a == "-c" {
					compileOnly = true
				}
			}
			if !compileOnly {
				problems = append(problems, "a bare `go test` in the executed block (it runs tests and nothing counts them): "+trimmed)
			}
		}

		if strings.HasPrefix(trimmed, "obs ") || strings.Contains(trimmed, observerScript) && !strings.HasPrefix(trimmed, "obs()") {
			if strings.HasPrefix(trimmed, "obs ") || strings.Contains(trimmed, "--label") {
				observations++
				problems = append(problems, observationProblems(trimmed)...)
			}
		}

		// An index line the recipe TYPES OUT rather than observes. It may exist — the seal block prints
		// one when there is no codesigning identity — but it may only say UNREACHABLE, never green.
		if strings.HasPrefix(trimmed, "echo ") && strings.Contains(trimmed, "->") &&
			!strings.Contains(trimmed, "UNREACHABLE") && !strings.Contains(trimmed, "go test") {
			problems = append(problems, "an index line printed by hand rather than by an observation: "+trimmed)
		}
	}

	if observations == 0 {
		problems = append(problems, "the executed block makes NO observations at all — with an empty input set this gate reports success forever")
	}
	if observations > 0 && !sawWrapper {
		problems = append(problems, "observations are made through an `obs` alias that the recipe never defines")
	}
	if !sawVerdict {
		problems = append(problems, "the recipe never tests `det`, so an observation could go RED without the target failing")
	}
	return problems
}

func observationProblems(line string) []string {
	f := shellFields(line)
	var problems []string
	want := ""
	hasRun := false
	for i, a := range f {
		switch a {
		case "--want":
			if i+1 < len(f) {
				want = f[i+1]
			}
		case "--run":
			hasRun = true
		}
	}
	if want == "" {
		problems = append(problems, "an observation that declares no `--want` count: "+line)
	} else if n, err := strconv.Atoi(want); err != nil || n < 1 {
		problems = append(problems, "an observation declaring `--want "+want+"` — zero or unreadable, which matches any number of tests including none: "+line)
	}
	if !hasRun {
		problems = append(problems, "an observation with no `--run` selection: "+line)
	}
	return problems
}

func runObserver(t *testing.T, root string, args []string) int {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "bash", args...)
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err == nil {
		return 0
	}
	if ee, ok := err.(*exec.ExitError); ok {
		return ee.ExitCode()
	}
	t.Fatalf("G0.7: could not run the observer: %v\n%s", err, out)
	return -1
}
