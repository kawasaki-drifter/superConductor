//go:build gate

// G0.10 — the tripwire index is checked for MEMBERSHIP, not only for honesty.
//
// OPEN-FINDINGS 24TRIP-P7 (HIGH). 24TRIP-P6 made the index and the execution one list, so an index entry
// with no observation became unwriteable. That closed the rename/retag vector and it left the cheaper one
// wide open: DELETE the line. Both existing scanners are position-based over *the lines that are present*
// — `executedBlockProblems` reports how each existing line could be dishonest, `parkedCommands` judges
// each existing parked entry — and the only quantitative assertion anywhere was G0.7's `observations == 0`,
// a floor of ONE. Neither had any notion of a line that ought to be there.
//
// MEASURED by the prover in a `/tmp` clone, ONE edit to the justfile and nothing else touched: the three
// physical lines of the `no-unauthenticated-file-read` observation — `PROMPT-PROVE` §3 tripwire #5,
// `24SEC-1`'s traversal template — deleted. `just tripwire` exit 0, the word "unauthenticated" absent from
// its output entirely, final line `deterministic subset GREEN — every line above printed its own OBSERVED
// count`; and `go test -tags gate ./gates/D0/` ok, with G0.6/G0.7/G0.8/G0.9 all green. The gate in
// `gates/STORE` survived with its certified-RED mutant, so `just gates` and `just mutants` were unaffected
// — the gate lived, its status as a per-round tripwire died, and nothing anywhere said so.
//
// WHY THE MUTANTS MISSED IT (`docs/06` §0). All three G0.7 mutants and every one of its negative controls
// perturb a line that is PRESENT — additive or corrupting. A mutant that DELETES an index line was not in
// the set, because the model of the defect was "an author writes something dishonest" and the cheaper
// failure is "an author writes nothing at all". The scanner inherited the model: a per-line honesty
// predicate with an existential quantifier where it needed a MEMBERSHIP one. The same shape as `gate/`
// (singular) walking around a path rule.
//
// THE MECHANISM, AND ITS HONEST BOUND. The declaration below IS the index. It is typed here, in a gate,
// not derived from the recipe — a list generated from the thing it checks asserts nothing. Deleting a
// recipe line reds this gate; deleting the declaration too is a deliberate retirement that edits a FROZEN
// gate, which `PROMPT-REVIEW` §4 requires a recorded reason for and `gates/D0/CONTRACT.md`'s change log
// receives. That is the bound 24TRIP-P7 asks for: a genuinely-retired tripwire stays retirable, and
// retiring one cannot be a side effect of editing the justfile.
//
// It does NOT prove the tripwires are the right set — only that the set does not change without the
// reviewer. The §3 coverage check below is the part that is about content: it holds the five
// `PROMPT-PROVE` §3 properties to having a carrier, so retiring the LAST observation of one is not a
// bookkeeping edit either.
package d0

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// section3 is `PROMPT-PROVE` §3 — the properties whose silent regression is unrecoverable in the field.
// Five, transcribed by number so a declaration below can point at one.
var section3 = map[int]string{
	1: "the seal fails closed",
	2: "the sandbox denies network",
	3: "provenance never launders",
	4: "the record is append-only",
	5: "no unauthenticated file read on the loopback API",
}

// declaredObs is one line the executed block MUST contain: the exact `--label`, the exact `--want`, and
// which §3 property it carries (0 for the tripwires that are not §3 — they are still membership-checked,
// because "not §3" is not "deletable in silence").
type declaredObs struct {
	label string
	want  int
	sec3  int
}

// declaredIndex is the declaration. Adding a tripwire, removing one, or changing a count is an edit HERE
// as well as in the justfile — that is the mechanism, not friction around it.
//
// The `--want` counts are declared too because 24TRIP-P7's second fix property is that the count is a
// claim: lowering `record-tamper-EVIDENT (DDL)` from 5 to 1 would otherwise turn a five-member family
// into a one-member one with every mechanism green. The observer enforces "exactly `want` ran"; this
// enforces "`want` is the number the reviewer declared".
var declaredIndex = []declaredObs{
	{"no-unauthenticated-file-read", 1, 5},
	{"record-append-only (surface)", 1, 4},
	{"record-append-only (EFFECT)", 1, 4},
	{"record-tamper-EVIDENT (DDL)", 5, 4},
	{"record-survives-reopen unsealed(§3)", 1, 4},
	{"record-survives-reopen sealed(§3)", 1, 4},
	{"provenance-never-launders", 1, 3},
	{"injection-tag-at-ingest", 1, 0},
	{"no-fake-controls (A04)", 1, 0},
	{"antipattern-live-set (A01/A02/A05)", 3, 0},
	{"worthalook-pull-only", 1, 0},
	{"worthalook-empty-not-null", 1, 0},
	{"guard-output-blocks-max", 1, 0},
	{"guard-output-opaccess-lifts", 1, 0},
	{"guard-output-degrades-visible", 1, 0},
	{"guard-wire-withholds-block", 1, 0},
	{"zeroize-crypto-shred (canary)", 1, 0},
	{"seal-orphan-scratch-swept", 1, 0},
	{"seal-fails-closed (§3 #1)", 4, 1},
}

// parkedSection3 records the §3 properties that NO deterministic round can observe, each with the marker
// text that must appear in the recipe's parked block. It is not an exemption list — G0.6 runs every
// non-livegate parked entry and reds if one is actually observable here, so "parked" is a claim with its
// own gate. What this map adds is that the claim has to be MADE: a §3 property cannot fall out of both
// blocks at once.
//
// #2 is the only member today. `sandbox-denies-network` needs enforcement on real hardware
// (`TestG12a_NetworkDeniedByEnforcement`, `//go:build gate && livegate`), which is `PROMPT-PROVE` §3's own
// "unreachable-by-prover" case.
var parkedSection3 = map[int]string{
	2: "sandbox-denies-network",
}

func TestG10_EverySection3TripwireHasALine(t *testing.T) {
	root := repoRoot(t)
	b, err := os.ReadFile(filepath.Join(root, "justfile"))
	if err != nil {
		t.Fatalf("G0.10 FAILED: no justfile: %v", err)
	}
	recipe := justRecipe(t, string(b), "tripwire")
	if recipe == "" {
		t.Fatal("G0.10 FAILED: no `tripwire` recipe in the justfile. That recipe IS the per-round\n" +
			"observation; with it gone there is no index for the declaration to be about.")
	}

	// --- Half one: the scanner and the comparison, on synthesized input. -------------------------
	//
	// Every control is a way this gate could report green over the defect it exists for. The FIRST is
	// the defect itself, because a membership check whose scanner cannot see a line reports every line
	// missing (and gets deleted), while one that over-matches reports none missing (and is decoration).
	{
		body := `
    obs() { bash scripts/tripwire-observe.sh "$@" || det=1; }
    # obs --label "a-commented-out-tripwire" --want 1 --run 'TestC' --pkg ./gates/L2.2/
    obs --label "alpha" --want 1 \
        --run 'TestAlpha' --pkg ./gates/L2.2/ \
        --teeth 'alpha-teeth'
    obs --label "beta (EFFECT)" --want 5 --run 'TestBeta_' --pkg ./gates/L2.2/
    echo "== TRIPWIRES — unreachable-per-round (LIVE hardware / unbuilt) =="
    obs --label "gamma" --want 1 --run 'TestGamma' --pkg ./gates/L1.2/
`
		got := observedIndex(body)
		want := []declaredObs{{"alpha", 1, 0}, {"beta (EFFECT)", 5, 0}}
		if len(got) != len(want) {
			t.Fatalf("G0.10 FAILED (negative control, scanner): found %d observations, want %d: %+v\n\n"+
				"It must join backslash continuations (a real observation spans three physical lines), skip\n"+
				"commented-out ones, and stop at the parked heading. A scanner that miscounts here reports a\n"+
				"deletion that did not happen, and the fix an author reaches for is deleting the rule.",
				len(got), len(want), got)
		}
		for i := range want {
			if got[i].label != want[i].label || got[i].want != want[i].want {
				t.Fatalf("G0.10 FAILED (negative control, scanner): observation %d is %+v, want %+v",
					i, got[i], want[i])
			}
		}
	}

	decl := []declaredObs{{"alpha", 1, 4}, {"beta (EFFECT)", 5, 3}}
	for _, c := range []struct {
		name     string
		recipe   string
		decl     []declaredObs
		wantFail string // a substring the diagnosis must contain; "" means it must pass clean
	}{
		{"the declaration and the recipe agree", `
    obs --label "alpha" --want 1 --run 'TestAlpha' --pkg ./gates/L2.2/
    obs --label "beta (EFFECT)" --want 5 --run 'TestBeta_' --pkg ./gates/L2.2/
`, decl, ""},

		// THE DEFECT. One observation deleted from the recipe, nothing else touched.
		{"a tripwire line DELETED from the recipe", `
    obs --label "beta (EFFECT)" --want 5 --run 'TestBeta_' --pkg ./gates/L2.2/
`, decl, "alpha"},

		{"every tripwire line deleted", ``, decl, "alpha"},

		// A rename is a deletion wearing a hat: the old label goes missing and a new one appears
		// undeclared. Both halves must be reported, or the message sends the author to the wrong edit.
		{"a tripwire RENAMED", `
    obs --label "alpha-renamed" --want 1 --run 'TestAlpha' --pkg ./gates/L2.2/
    obs --label "beta (EFFECT)" --want 5 --run 'TestBeta_' --pkg ./gates/L2.2/
`, decl, "alpha-renamed"},

		{"an observation the reviewer never declared", `
    obs --label "alpha" --want 1 --run 'TestAlpha' --pkg ./gates/L2.2/
    obs --label "beta (EFFECT)" --want 5 --run 'TestBeta_' --pkg ./gates/L2.2/
    obs --label "smuggled-in" --want 1 --run 'TestS' --pkg ./gates/L2.2/
`, decl, "smuggled-in"},

		// 24TRIP-P7 fix property (2): the count is a claim. Narrowing a five-member family to one is
		// invisible to the observer, which only checks that `want` tests ran.
		{"a declared count LOWERED in the recipe", `
    obs --label "alpha" --want 1 --run 'TestAlpha' --pkg ./gates/L2.2/
    obs --label "beta (EFFECT)" --want 1 --run 'TestBeta_' --pkg ./gates/L2.2/
`, decl, "declares `--want 1`"},

		// The anti-vacuity half, and it is not hypothetical: with an empty declaration every set
		// comparison below succeeds, over any recipe at all, forever.
		{"an EMPTY declaration", `
    obs --label "alpha" --want 1 --run 'TestAlpha' --pkg ./gates/L2.2/
`, nil, "declares nothing"},

		{"a declaration that names the same tripwire twice", `
    obs --label "alpha" --want 1 --run 'TestAlpha' --pkg ./gates/L2.2/
`, []declaredObs{{"alpha", 1, 4}, {"alpha", 1, 3}}, "twice"},
	} {
		problems := membershipProblems(c.recipe, c.decl)
		joined := strings.Join(problems, "\n  ")
		if c.wantFail == "" {
			if len(problems) != 0 {
				t.Fatalf("G0.10 FAILED (negative control, %s): a matching declaration was rejected:\n  %s\n\n"+
					"A rule that flags everything gets loosened until it flags nothing.", c.name, joined)
			}
			continue
		}
		if len(problems) == 0 {
			t.Fatalf("G0.10 FAILED (negative control, %s): the comparison found nothing wrong.\n"+
				"That is the 24TRIP-P7 defect itself — a check that cannot see the deletion it exists to\n"+
				"catch reports green forever (docs/04 #3).", c.name)
		}
		if !strings.Contains(joined, c.wantFail) {
			t.Fatalf("G0.10 FAILED (negative control, %s): the diagnosis does not name %q:\n  %s\n\n"+
				"A finding that does not say WHICH tripwire went missing sends the reader looking.",
				c.name, c.wantFail, joined)
		}
	}

	// --- Half two: §3 coverage, on synthesized input. --------------------------------------------
	for _, c := range []struct {
		name     string
		decl     []declaredObs
		parked   map[int]string
		recipe   string
		wantFail string
	}{
		{"all five carried", []declaredObs{{"a", 1, 1}, {"b", 1, 2}, {"c", 1, 3}, {"d", 1, 4}, {"e", 1, 5}},
			nil, "", ""},
		{"one carried by a parked entry that the recipe prints",
			[]declaredObs{{"a", 1, 1}, {"c", 1, 3}, {"d", 1, 4}, {"e", 1, 5}},
			map[int]string{2: "sandbox-denies-network"},
			"echo \"  sandbox-denies-network -> L1.2/TestG12a (LIVE)\"", ""},
		{"a §3 property carried by NOTHING",
			[]declaredObs{{"a", 1, 1}, {"c", 1, 3}, {"d", 1, 4}, {"e", 1, 5}},
			nil, "", "§3 #2"},
		// "Parked" is a claim about the recipe, so it has to be checkable against the recipe. A parked
		// declaration whose marker was deleted from the index is the same silence one level over.
		{"parked in the declaration but absent from the recipe",
			[]declaredObs{{"a", 1, 1}, {"c", 1, 3}, {"d", 1, 4}, {"e", 1, 5}},
			map[int]string{2: "sandbox-denies-network"},
			"echo \"  nothing here\"", "sandbox-denies-network"},
		{"a declaration pointing at a §3 number that does not exist",
			[]declaredObs{{"a", 1, 1}, {"b", 1, 2}, {"c", 1, 3}, {"d", 1, 4}, {"e", 1, 5}, {"f", 1, 9}},
			nil, "", "§3 #9"},
	} {
		problems := section3Problems(c.decl, c.parked, c.recipe)
		joined := strings.Join(problems, "\n  ")
		if c.wantFail == "" {
			if len(problems) != 0 {
				t.Fatalf("G0.10 FAILED (negative control, §3 %s): rejected a covered declaration:\n  %s", c.name, joined)
			}
			continue
		}
		if len(problems) == 0 {
			t.Fatalf("G0.10 FAILED (negative control, §3 %s): the coverage check found nothing wrong.\n"+
				"Then a §3 property could be retired by editing this file alone, and the declaration is\n"+
				"bookkeeping rather than a claim.", c.name)
		}
		if !strings.Contains(joined, c.wantFail) {
			t.Fatalf("G0.10 FAILED (negative control, §3 %s): the diagnosis does not name %q:\n  %s",
				c.name, c.wantFail, joined)
		}
	}

	// --- The recipe itself. -----------------------------------------------------------------------
	if problems := membershipProblems(recipe, declaredIndex); len(problems) > 0 {
		t.Fatalf("G0.10 FAILED: the tripwire index no longer matches the reviewer's declaration:\n\n  %s\n\n"+
			"A tripwire that disappears from the recipe disappears from the round, and every other\n"+
			"mechanism stays green: the gate behind it still runs under `just gates`, its mutant is still\n"+
			"certified under `just mutants`, and `just tripwire` still prints `deterministic subset GREEN`.\n"+
			"That was MEASURED on tripwire #5 with a single three-line deletion (OPEN-FINDINGS 24TRIP-P7).\n\n"+
			"If the change is deliberate — a tripwire genuinely retired, a family that genuinely grew —\n"+
			"edit `declaredIndex` in this file and record the reason in gates/D0/CONTRACT.md's change log.\n"+
			"That edit is the mechanism working, not a workaround for it. Do NOT edit the declaration to\n"+
			"match a recipe you did not mean to change.",
			strings.Join(problems, "\n  "))
	}

	if problems := section3Problems(declaredIndex, parkedSection3, recipe); len(problems) > 0 {
		t.Fatalf("G0.10 FAILED: a PROMPT-PROVE §3 property has no tripwire:\n\n  %s\n\n"+
			"These are the five properties whose silent regression is unrecoverable in the field. Each must\n"+
			"be carried either by an observation in the executed block or by a named entry in the parked\n"+
			"block — where G0.6 then holds the parking honest. A §3 property in neither is a load-bearing\n"+
			"property no round can see, and PROMPT-PROVE §3 says that is itself a finding.",
			strings.Join(problems, "\n  "))
	}
}

// observedIndex returns every observation the executed block actually makes, in order.
//
// It reads the SAME joined-and-bounded block G0.7 reads (`executedJoinedLines`), deliberately: two
// scanners with two different ideas of where the executed block ends is how a line gets judged by
// neither.
func observedIndex(recipe string) []declaredObs {
	var out []declaredObs
	for _, l := range executedJoinedLines(recipe) {
		trimmed := strings.TrimSpace(l)
		if strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "obs()") {
			continue
		}
		if !strings.HasPrefix(trimmed, "obs ") && !strings.Contains(trimmed, observerScript) {
			continue
		}
		if !strings.Contains(trimmed, "--label") {
			continue
		}
		f := shellFields(trimmed)
		o := declaredObs{want: -1}
		for i, a := range f {
			switch a {
			case "--label":
				if i+1 < len(f) {
					o.label = f[i+1]
				}
			case "--want":
				if i+1 < len(f) {
					if n, err := strconv.Atoi(f[i+1]); err == nil {
						o.want = n
					}
				}
			}
		}
		out = append(out, o)
	}
	return out
}

// membershipProblems compares the recipe's executed block against the declaration, both directions.
//
// Both directions is the point. "Every declared line is present" alone would let an author append
// observations nobody reviewed; "every present line is declared" alone is the check that already existed
// and missed 24TRIP-P7 entirely.
func membershipProblems(recipe string, decl []declaredObs) []string {
	var problems []string

	if len(decl) == 0 {
		return []string{"the reviewer's declaration `declaredIndex` declares nothing — with an empty " +
			"declaration every comparison below succeeds over any recipe at all, which is the vacuity " +
			"this gate is about, one level up"}
	}

	declBy := map[string]declaredObs{}
	for _, d := range decl {
		if _, dup := declBy[d.label]; dup {
			problems = append(problems, fmt.Sprintf(
				"the declaration names %q twice — a duplicate hides a deletion, because the second entry "+
					"satisfies the first entry's check", d.label))
			continue
		}
		declBy[d.label] = d
	}

	seen := map[string]bool{}
	for _, o := range observedIndex(recipe) {
		d, ok := declBy[o.label]
		if !ok {
			problems = append(problems, fmt.Sprintf(
				"the recipe observes %q, which the reviewer never declared — a tripwire nobody reviewed, "+
					"or a rename whose old name is reported missing below", o.label))
			continue
		}
		seen[o.label] = true
		if o.want != d.want {
			problems = append(problems, fmt.Sprintf(
				"%q declares `--want %d` in the recipe and %d here — a count is a claim about how many "+
					"tests the line covers, and lowering it silently narrows a family (`record-tamper-EVIDENT "+
					"(DDL)` selects five)", o.label, o.want, d.want))
		}
	}

	var missing []string
	for _, d := range decl {
		if !seen[d.label] {
			m := fmt.Sprintf("%q", d.label)
			if d.sec3 != 0 {
				m += fmt.Sprintf(" — and it carries PROMPT-PROVE §3 #%d, %s", d.sec3, section3[d.sec3])
			}
			missing = append(missing, m)
		}
	}
	sort.Strings(missing)
	for _, m := range missing {
		problems = append(problems, "the recipe makes NO observation for declared tripwire "+m)
	}
	return problems
}

// section3Problems holds the five PROMPT-PROVE §3 properties to having a carrier: an executed
// observation, or a parked entry the recipe actually prints.
func section3Problems(decl []declaredObs, parked map[int]string, recipe string) []string {
	var problems []string

	carried := map[int]bool{}
	for _, d := range decl {
		if d.sec3 == 0 {
			continue
		}
		if _, ok := section3[d.sec3]; !ok {
			problems = append(problems, fmt.Sprintf(
				"the declaration points %q at §3 #%d, which is not one of the five properties — a pointer "+
					"into nothing counts as coverage of nothing", d.label, d.sec3))
			continue
		}
		carried[d.sec3] = true
	}

	for n := 1; n <= len(section3); n++ {
		if carried[n] {
			continue
		}
		marker, isParked := parked[n]
		if !isParked {
			problems = append(problems, fmt.Sprintf(
				"§3 #%d (%s) is carried by no observation and is not declared parked", n, section3[n]))
			continue
		}
		if !strings.Contains(recipe, marker) {
			problems = append(problems, fmt.Sprintf(
				"§3 #%d (%s) is declared parked under the marker %q, and the recipe does not print it — "+
					"a parked tripwire the operator never sees is not parked, it is gone",
				n, section3[n], marker))
		}
	}
	return problems
}
