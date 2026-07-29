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

		// --- OPEN-FINDINGS 24TRIP-P9. -------------------------------------------------------------
		//
		// The counter was a grep over the transcript of the tests it was counting — text in the output
		// stream, not tests that ran. The observed party writes the observer's evidence. This is the
		// proxy-instead-of-effect class this role exists for, sitting inside the mechanism built to
		// enforce it.
		//
		// PLACED HERE ON PURPOSE, directly after the six original controls and before everything about
		// skips. The fix for P9 and for P8's anchoring asymmetry was ONE change — read `go test -json`
		// events instead of the text stream — so the mutant that reverts that channel breaks several
		// controls at once and reds at whichever comes first. Measured: with the P9 pair below the
		// subtest control, `g07-count-the-transcript-not-the-report` reported the SUBTEST control, and a
		// reader would have filed the forgery hole as an anchoring bug. RED is not the bar; RED at the
		// line that names the defect is. Recorded in REVIEW-24TRIP-P7-P8-P9.md §4.
		{"a test that FORGES pass lines on stdout", []string{"--want", "3", "--run", "TestD0ObserverFixtureInflates"}, 1,
			"24TRIP-P9: one test printing two `--- PASS:` lines at column 0 satisfied a declaration of\n" +
				"three. Gate tests in this tree routinely echo captured `go test` transcripts (G0.6's\n" +
				"runsGreenHere, G0.7's own runObserver, the L1.3 livegates), so the day a §3 tripwire's\n" +
				"gate prints one on its success path, its declaration covers a member that was removed"},
		{"the same test, truthfully declared", []string{"--want", "1", "--run", "TestD0ObserverFixtureInflates"}, 0,
			"and the counter must still count it: the fix is to read the test binary's structured report\n" +
				"instead of its stdout, not to reject tests that print things"},

		// --- OPEN-FINDINGS 24TRIP-P8. -------------------------------------------------------------
		//
		// The row above ("a test that SKIPS, declared unreachable") was the WHOLE of what this table
		// said about `--skip unreachable`, and it is the reason no mutant could reach the defect: the
		// gate asserted the branch was correct, and it was — for the one thing it tested. The branch
		// returned 0 ABOVE the count check, so the declared `--want` was inert at every value. The
		// prover measured `--want 2`, `--want 5`, `--want 99` and `--want 1` over one selection
		// producing byte-identical output and exit 0, live on tripwire #1 (the seal, `--want 4`, three
		// members skipping every round on this host).
		//
		// Two independent rules were conflated by their ORDERING. Unreachability is a statement about
		// EXECUTION; the count is a statement about MEMBERSHIP. A round that could not execute still
		// knows how many tests it selected, so `ran + skipped == want` must hold under every policy.
		{"unreachable with an inflated declaration", []string{"--want", "5", "--skip", "unreachable", "--run", "TestD0ObserverFixtureSkips"}, 1,
			"24TRIP-P8: the skip branch returned before the count check, so `--want` was decoration on\n" +
				"the two lines carrying the flag — one of them tripwire #1. A family member renamed,\n" +
				"deleted or retagged out of the selection would print exactly what it prints now"},
		{"unreachable with an unbounded declaration", []string{"--want", "99", "--skip", "unreachable", "--run", "TestD0ObserverFixtureSkips"}, 1,
			"the value was not merely permissive, it was unbounded — 99 was accepted over a selection of\n" +
				"one. If only the small shortfalls red, the declaration is not a declaration"},
		{"unreachable, arithmetic honest", []string{"--want", "2", "--skip", "unreachable", "--run", "TestD0ObserverFixture(Passes|Skips)$"}, 0,
			"and the anti-vacuity half: a PARTIALLY reachable family — one member ran, one could not —\n" +
				"is still honestly unreachable this round and must not red. If this reds, the seal line\n" +
				"reds every round on every host without a Secure Enclave and the flag gets deleted"},
		{"unreachable, one member lost from a partial family", []string{"--want", "3", "--skip", "unreachable", "--run", "TestD0ObserverFixture(Passes|Skips)$"}, 1,
			"the case the seal family is actually in: some members skip, and a member that vanishes from\n" +
				"the selection must be a shortfall even though the round could not execute it anyway"},

		// 24TRIP-P8, secondary: `ran` was anchored (`^--- PASS`) and `skipped` was not, so one skipped
		// SUBTEST anywhere in a selection disarmed the top-level declaration.
		{"a passing test with a SKIPPED SUBTEST", []string{"--want", "1", "--run", "TestD0ObserverFixtureSubtestSkip"}, 0,
			"a subtest skip is not a top-level skip. Counting it made a fully-executed selection read as\n" +
				"unreachable under the flag, and red for the wrong reason without it"},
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
		// OPEN-FINDINGS 24TRIP-P7, second half. The rule above keyed on the `->` GLYPH — a formatting
		// convention, not the claim. MEASURED by the prover: the same forged line WITH `->` was caught
		// and WITHOUT it passed, sitting among 17 real lines and indistinguishable at a glance, while
		// the test it named never ran. Two characters converted a caught forgery into an uncaught one.
		// Judge the CLAIM: a green-word in the executed block is an observation, and observations are
		// printed by the observer.
		{"a hand-echoed green claim with no `->` glyph", `
    obs() { bash scripts/tripwire-observe.sh "$@" || det=1; }
    obs --label "x" --want 1 --run 'TestX' --pkg ./gates/L2.2/
    echo "  provenance-never-launders             green (1/1 EXECUTED this round)"
    if [ "$det" -ne 0 ]; then exit 1; fi
`, true},
		{"a hand-printed green claim that is not an echo", `
    obs() { bash scripts/tripwire-observe.sh "$@" || det=1; }
    obs --label "x" --want 1 --run 'TestX' --pkg ./gates/L2.2/
    printf '  %-36s green (4/4 EXECUTED this round)\n' "seal-fails-closed"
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
    echo "        the screen is LOCKED — the SEP will not issue a key; unlock and re-run. NOT a pass."
    echo "  If the seal line above says UNREACHABLE, certify it by hand:"
    echo "     go test -tags gate -c -o /tmp/l23.test ./gates/L2.3/ \\"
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

	// --- Half three: the accumulator between the observations and the verdict. --------------------
	//
	// Builder finding F-fd-5 §4.3, measured in a clone: ONE line — `det=0` immediately above the verdict —
	// and the target printed `record-append-only (EFFECT) … RED (0 ran, 0 skipped, 1 declared)` and
	// `TRIPWIRE: deterministic subset GREEN` about the same round, exit 0. The two rules above cover the
	// wrapper (`det=1` must be recorded) and the verdict (`"$det" -ne 0` must be tested); neither has
	// anything to say about what happens to `det` BETWEEN them. That is `docs/04` A04's own shape — a
	// control that runs and cannot fail — one scope up from where A04 looks.
	//
	// Its own controls come first, and the legitimate shape is among them: a rule that flags the real
	// recipe's initialisation would be deleted by the next author within the hour.
	for _, c := range []struct {
		name, body string
		wantFail   bool
	}{
		{"the legitimate shape: initialised once, set once in the wrapper", `
    det=0
    obs() { bash scripts/tripwire-observe.sh "$@" || det=1; }
    obs --label "x" --want 1 --run 'TestX' --pkg ./gates/L2.2/
    if [ "$det" -ne 0 ]; then exit 1; fi
`, false},
		{"the accumulator RESET between the observations and the verdict", `
    det=0
    obs() { bash scripts/tripwire-observe.sh "$@" || det=1; }
    obs --label "x" --want 1 --run 'TestX' --pkg ./gates/L2.2/
    det=0
    if [ "$det" -ne 0 ]; then exit 1; fi
`, true},
		{"the accumulator never initialised", `
    obs() { bash scripts/tripwire-observe.sh "$@" || det=1; }
    obs --label "x" --want 1 --run 'TestX' --pkg ./gates/L2.2/
    if [ "$det" -ne 0 ]; then exit 1; fi
`, true},
		{"initialised AFTER the first observation", `
    obs() { bash scripts/tripwire-observe.sh "$@" || det=1; }
    obs --label "x" --want 1 --run 'TestX' --pkg ./gates/L2.2/
    det=0
    if [ "$det" -ne 0 ]; then exit 1; fi
`, true},
		{"a second `det=1` outside the wrapper", `
    det=0
    obs() { bash scripts/tripwire-observe.sh "$@" || det=1; }
    obs --label "x" --want 1 --run 'TestX' --pkg ./gates/L2.2/
    det=1
    if [ "$det" -ne 0 ]; then exit 1; fi
`, true},
		{"the failure recorded somewhere other than the wrapper", `
    det=0
    obs() { bash scripts/tripwire-observe.sh "$@"; }
    obs --label "x" --want 1 --run 'TestX' --pkg ./gates/L2.2/ || det=1
    if [ "$det" -ne 0 ]; then exit 1; fi
`, true},
	} {
		problems := detProblems(c.body)
		if c.wantFail && len(problems) == 0 {
			t.Fatalf("G0.7 FAILED (negative control, det, %s): the scanner found nothing wrong.\n"+
				"A RED observation that never reaches the verdict is a control that runs and cannot fail.", c.name)
		}
		if !c.wantFail && len(problems) != 0 {
			t.Fatalf("G0.7 FAILED (negative control, det, %s): the scanner rejected the legitimate shape:\n  %s",
				c.name, strings.Join(problems, "\n  "))
		}
	}

	if problems := detProblems(recipe); len(problems) > 0 {
		t.Fatalf("G0.7 FAILED: a RED observation may not reach the target's verdict:\n\n  %s\n\n"+
			"`det` is initialised ONCE, before the first observation, and set ONCE, inside the `obs`\n"+
			"wrapper. Anything else — a reset before the verdict, a second initialisation, a failure\n"+
			"recorded outside the wrapper — is a path by which a line prints RED and the target prints\n"+
			"GREEN about the same round, exit 0. MEASURED: one added line did exactly that (builder\n"+
			"finding F-fd-5 §4.3, REPORT-frontier-dry-eb9a411.md).",
			strings.Join(problems, "\n  "))
	}
}

// detProblems judges the recipe's failure accumulator over the WHOLE recipe, not the executed block: the
// verdict sits below the parked heading, which is exactly where a reset would be least conspicuous.
//
// Textual and deliberately narrow. It cannot prove `det` reaches the verdict through every shell path —
// that would need the recipe executed, which is the expensive rule the builder set out beside this one.
// What it can do is make the two measured instances unwriteable, and it says so rather than implying more.
func detProblems(recipe string) []string {
	var problems []string
	firstObs, initAt, sets, inits := -1, -1, 0, 0
	setOutsideWrapper := false

	for i, l := range recipeLines(recipe) {
		trimmed := strings.TrimSpace(l)
		if strings.HasPrefix(trimmed, "#") || handPrinted(trimmed) {
			continue // a comment or an echoed example is not an assignment
		}
		if strings.HasPrefix(trimmed, "obs ") && firstObs < 0 {
			firstObs = i
		}
		if strings.Contains(trimmed, "det=0") {
			inits++
			if initAt < 0 {
				initAt = i
			}
		}
		if strings.Contains(trimmed, "det=1") {
			sets++
			if !strings.HasPrefix(trimmed, "obs()") || !strings.Contains(trimmed, observerScript) {
				setOutsideWrapper = true
			}
		}
	}

	switch {
	case inits == 0:
		problems = append(problems, "the recipe never initialises `det` — an unset accumulator is not a shortcoming of the shell, it is a verdict with no defined starting value")
	case inits > 1:
		problems = append(problems, "the recipe assigns `det=0` more than once — a second initialisation ANYWHERE below the observations discards every RED before the verdict reads it, and the target then prints RED and GREEN about the same round (builder finding F-fd-5 §4.3)")
	case firstObs >= 0 && initAt > firstObs:
		problems = append(problems, "`det` is initialised AFTER the first observation — every verdict recorded before that line is thrown away")
	}

	switch {
	case sets == 0:
		problems = append(problems, "nothing ever sets `det=1` — no observation can make this target fail")
	case sets > 1 || setOutsideWrapper:
		problems = append(problems, "`det=1` is assigned outside the single `obs` wrapper — the failure channel has a second entrance, and a second entrance is a second thing to keep honest")
	}
	return problems
}

// recipeLines splits the recipe with continuations joined, over its FULL extent — `executedJoinedLines`
// stops at the parked heading and the verdict lives below it.
func recipeLines(recipe string) []string {
	var joined []string
	var cur strings.Builder
	for _, l := range strings.Split(recipe, "\n") {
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
	return joined
}

// executedBlockProblems reads the part of the recipe ABOVE the parked heading — the block that claims
// things were observed this round — and reports every way it could claim one it did not make.
//
// Position-based like G0.6's scanner, and for the same reason: the parked block below the heading is
// judged by G0.6 under a different rule, and a scanner that judged both the same way would be wrong in
// one of them.
func executedBlockProblems(recipe string) []string {
	var problems []string
	observations := 0
	sawWrapper := false
	// The verdict is scanned over the WHOLE recipe, not the executed block: the target's `exit 1` sits
	// below the parked index, after everything has been printed. Measured — the first draft looked for
	// it in the executed block only and rejected its own legitimate control.
	sawVerdict := strings.Contains(recipe, `"$det" -ne 0`)

	for _, l := range executedJoinedLines(recipe) {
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
		//
		// TWO RULES, and the second is the one that matters (OPEN-FINDINGS 24TRIP-P7). The first keys on
		// the `->` glyph: it catches a line laid out like an index entry. The prover measured that a
		// forged green claim WITHOUT the glyph passed — so the glyph was a formatting convention doing
		// the work of a claim. The second rule keys on the CLAIM: any hand-printed line in the executed
		// block carrying a green-word is asserting an observation, and observations here are printed BY
		// the observer. `UNREACHABLE` is the only carve-out, because it is the one thing this block may
		// honestly say by hand — and it is a different word from green, which is the whole point.
		if handPrinted(trimmed) {
			if strings.Contains(trimmed, "->") &&
				!strings.Contains(trimmed, "UNREACHABLE") && !strings.Contains(trimmed, "go test") {
				problems = append(problems, "an index line printed by hand rather than by an observation: "+trimmed)
			}
			if w := greenWord(trimmed); w != "" && !strings.Contains(trimmed, "UNREACHABLE") {
				problems = append(problems, "a hand-printed line in the executed block claims "+w+
					" — a green claim not made by the observer is a forged observation, glyph or no glyph: "+trimmed)
			}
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

// executedJoinedLines returns the recipe's executed block — everything ABOVE the parked heading — with
// backslash continuations joined into single logical lines.
//
// Continuations matter: an observation is written across several physical lines with trailing
// backslashes, so a scanner that read one physical line at a time would report every real observation as
// declaring no count — and would then be "fixed" by deleting the rule.
//
// Shared with G0.10, which reads the same block for MEMBERSHIP while this file reads it for HONESTY. Two
// scanners over two different splits of the same text is how the parked/executed boundary drifts.
func executedJoinedLines(recipe string) []string {
	lines := strings.Split(recipe, "\n")
	end := len(lines)
	for i, l := range lines {
		if isParkedHeading(l) {
			end = i
			break
		}
	}

	var joined []string
	var cur strings.Builder
	for _, l := range lines[:end] {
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
	return joined
}

// handPrinted reports whether a recipe line writes text to the operator's terminal itself, rather than
// delegating to the observer. `echo` is not the only way to print — the forged line the prover built
// could have been a `printf` and nothing would have looked at it.
func handPrinted(trimmed string) bool {
	return strings.HasPrefix(trimmed, "echo ") || strings.HasPrefix(trimmed, "echo\t") ||
		strings.HasPrefix(trimmed, "printf ") || strings.HasPrefix(trimmed, "printf\t")
}

// greenWord returns the green-word a line claims, or "". CASE-SENSITIVE and deliberately so: the recipe
// legitimately prints "NOT a pass." in its screen-locked message, and a case-insensitive rule would
// flag the sentence that exists to say a skip is not a pass — a check that flags the correction is how
// a rule gets loosened until it flags nothing.
func greenWord(trimmed string) string {
	for _, w := range []string{"green", "EXECUTED", "--- PASS", "PASSED"} {
		if strings.Contains(trimmed, w) {
			return "`" + w + "`"
		}
	}
	return ""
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
