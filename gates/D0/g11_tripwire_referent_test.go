//go:build gate

// G0.11 — a tripwire index line declares WHAT IT OBSERVES, not only its name and its count.
//
// OPEN-FINDINGS 24TRIP-P10 (HIGH). 24TRIP-P6 made the index and the execution one list; 24TRIP-P7 made
// membership a declaration. Both moved up the same axis — *how many observations are there* — and neither
// touched *what each observation is of*. `declaredObs` was `{label, want, sec3}` and `observedIndex`
// parsed exactly two arguments, `--label` and `--want`, discarding `--run`, `--pkg`, `--bin`, `--tags` and
// `--skip`. The binding from a tripwire's NAME to the test that carries it was an author's intention.
//
// MEASURED by the prover in a `/tmp` clone at `dbc5c77`, ONE token changed in the justfile and nothing
// else touched — `--run 'TestG22g_RecordRefusesRawDML'` -> `--run 'TestG22a_RecordIsAppendOnly'`, the
// §3 #4 EFFECT line repointed at its own surface-level neighbour:
//
//	just tripwire                          exit 0, "record-append-only (EFFECT) … green (1/1 EXECUTED)"
//	go test -tags gate ./gates/D0/         ok, G0.6/G0.7/G0.8/G0.9/G0.10 all GREEN
//
// Two index lines then selected the SAME test, the EFFECT half of the append-only record was never run,
// and its teeth were still named. With the consequence attached — one build-tag character on the
// now-unobserved gate, plus the certified mutation applied to `services/knowledge/store.go` — `just
// tripwire`, `just gates`, `just mutants` and `--apply-all` were all unchanged from baseline while the
// record was editable by any raw connection. The same repoint was measured ACROSS PACKAGES on §3 #3.
//
// WHY G0.10 AND ITS MUTANTS COULD NOT SEE IT (`docs/06` §0). Every G0.10 mutant perturbs a field the
// declaration DECLARES: delete a line, lower a `--want`, drop a parked marker. A mutant that CHANGES a
// `--run` was absent because the model was *"the index loses an entry"* and this defect is *"an entry
// keeps its name and changes its meaning"* — 24TRIP-P7's own diagnosis (*"an author writes something
// dishonest"* vs *"writes nothing at all"*) rotated once more. G0.7 cannot see it either: it asks whether
// a green claim was PRODUCED by an observation, and here it was — of the wrong thing, which is not a
// category it has.
//
// ONE LINE OF NINETEEN WAS COVERED BY ACCIDENT, and it is named here so it is not mistaken for the
// mechanism: repointing `no-unauthenticated-file-read` reds `gates/D0` because
// `mutants/g10-delete-a-tripwire-line.sh` anchors on that line's three physical lines INCLUDING its
// `--run` value, so the edit rots the mutant and `--apply-all` reports FAILED TO APPLY. Rot, reported as
// a membership verdict. That is also why this gate's certifying mutant repoints a DIFFERENT line.
//
// THE HONEST BOUND. Like G0.10, this proves only that the referent does not change without the reviewer.
// Repointing a tripwire is still possible — it is now an edit to a FROZEN gate, needing a reason in
// `gates/D0/CONTRACT.md`'s change log, which is the identical bound 24TRIP-P7 set for adding and removing
// lines, extended to changing them. And the duplicate-selection rule below is deliberately independent of
// the declaration: it survives the declaration being edited too, which is the one case the comparison
// cannot reach.
package d0

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestG11_EveryTripwireDeclaresWhatItObserves(t *testing.T) {
	root := repoRoot(t)
	b, err := os.ReadFile(filepath.Join(root, "justfile"))
	if err != nil {
		t.Fatalf("G0.11 FAILED: no justfile: %v", err)
	}
	recipe := justRecipe(t, string(b), "tripwire")
	if recipe == "" {
		t.Fatal("G0.11 FAILED: no `tripwire` recipe in the justfile.")
	}

	// --- Half one: the SCANNER reads every argument that decides what a line observes. -------------
	//
	// This is first because it is the ceiling on everything below: an argument `observedIndex` discards
	// is an argument the declaration cannot be about, and that is exactly how 24TRIP-P10 lived — the
	// parser's `switch` had two arms. A scanner that returned zero-valued fields would make every
	// comparison below compare "" to "" and pass forever.
	{
		body := `
    obs() { bash scripts/tripwire-observe.sh "$@" || det=1; }
    obs --label "plain" --want 1 \
        --run 'TestPlain' --pkg ./gates/L2.2/ \
        --teeth 'plain-has-real-teeth'
    obs --label "policied" --want 2 --skip unreachable --tags 'gate livegate' \
        --run 'TestPolicied_' --pkg ./gates/L1.2/
    if command -v hdiutil >/dev/null 2>&1; then
      obs --label "nested" --want 1 --run 'TestNested' --pkg ./gates/L2.3/
    fi
    [ -x "${some_bin}" ] && obs --label "guarded" --want 1 --run 'TestGuarded' --pkg ./gates/STORE/
    obs --label "binary" --want 4 --run 'TestBin_' --bin "${seal_bin}" --out "${seal_log}" --note "signed"
`
		want := []declaredObs{
			{label: "plain", want: 1, run: "TestPlain", pkg: "./gates/L2.2/", teeth: "plain-has-real-teeth"},
			{label: "policied", want: 2, run: "TestPolicied_", pkg: "./gates/L1.2/", skip: "unreachable", tags: "gate livegate"},
			{label: "nested", want: 1, run: "TestNested", pkg: "./gates/L2.3/", cond: true},
			{label: "guarded", want: 1, run: "TestGuarded", pkg: "./gates/STORE/", cond: true},
			{label: "binary", want: 4, run: "TestBin_", bin: "${seal_bin}"},
		}
		got := observedIndex(body)
		if len(got) != len(want) {
			t.Fatalf("G0.11 FAILED (negative control, scanner): found %d observations, want %d: %+v\n\n"+
				"A guarded call (`[ -x … ] && obs …`) is still an observation. A scanner that dropped it\n"+
				"would report the tripwire MISSING, and the author would be sent to the wrong edit.",
				len(got), len(want), got)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("G0.11 FAILED (negative control, scanner): observation %d parsed as\n  %+v\nwant\n  %+v\n\n"+
					"Every argument that decides WHAT a line observes must be read. 24TRIP-P10 was exactly\n"+
					"this parser with two arms — `--label` and `--want` — and a `--run` nobody looked at.",
					i, got[i], want[i])
			}
		}
	}

	// --- Half two: the comparison, on synthesized input. -------------------------------------------
	base := `
    obs --label "alpha" --want 1 --run 'TestAlpha' --pkg ./gates/L2.2/ --teeth 'alpha-has-teeth'
    obs --label "beta" --want 5 --run 'TestBeta_' --pkg ./gates/L1.2/ --teeth 'beta-has-teeth'
`
	decl := []declaredObs{
		{label: "alpha", want: 1, run: "TestAlpha", pkg: "./gates/L2.2/"},
		{label: "beta", want: 5, run: "TestBeta_", pkg: "./gates/L1.2/"},
	}
	runnable := map[string]string{
		"alpha-has-teeth": "gates/L2.2/mutants/alpha-has-teeth.sh",
		"beta-has-teeth":  "gates/L1.2/mutants/beta-has-teeth.sh",
	}
	recorded := map[string]string{
		"alpha-has-teeth": "gates/L2.2/mutants/alpha-has-teeth.sh",
		"beta-has-teeth":  "gates/L1.2/mutants/beta-has-teeth.sh",
	}

	for _, c := range []struct {
		name     string
		recipe   string
		decl     []declaredObs
		wantFail string // a substring the diagnosis must contain; "" means it must pass clean
	}{
		{"the declaration and the recipe agree", base, decl, ""},

		// THE DEFECT, on the shape the prover measured: one token, a same-count neighbour.
		{"a tripwire REPOINTED at another test", `
    obs --label "alpha" --want 1 --run 'TestSomethingElse' --pkg ./gates/L2.2/ --teeth 'alpha-has-teeth'
    obs --label "beta" --want 5 --run 'TestBeta_' --pkg ./gates/L1.2/ --teeth 'beta-has-teeth'
`, decl, "TestSomethingElse"},

		// The cross-package form, measured on §3 #3: the label, the count and the pattern can all stay
		// plausible while the observation moves to another unit entirely.
		{"a tripwire repointed at another PACKAGE", `
    obs --label "alpha" --want 1 --run 'TestAlpha' --pkg ./gates/STORE/ --teeth 'alpha-has-teeth'
    obs --label "beta" --want 5 --run 'TestBeta_' --pkg ./gates/L1.2/ --teeth 'beta-has-teeth'
`, decl, "./gates/STORE/"},

		// 24TRIP-P10 fix property (2), and the reason it is a rule of its own: a repoint the reviewer
		// DOES record in the declaration still leaves two lines watching one test and a property
		// watched by nothing. This is the only rule here that survives the declaration being edited.
		{"two lines selecting the same tests", `
    obs --label "alpha" --want 1 --run 'TestBeta_' --pkg ./gates/L1.2/ --teeth 'beta-has-teeth'
    obs --label "beta" --want 5 --run 'TestBeta_' --pkg ./gates/L1.2/ --teeth 'beta-has-teeth'
`, []declaredObs{
			{label: "alpha", want: 1, run: "TestBeta_", pkg: "./gates/L1.2/"},
			{label: "beta", want: 5, run: "TestBeta_", pkg: "./gates/L1.2/"},
		}, "same selection"},

		// 24TRIP-P10 fix property (4) / the builder's F-fd-6. Alone it changes nothing — no deterministic
		// selection skips today — which is why it is a declaration and not an alarm: it takes the second
		// edit, a member that starts skipping, to turn a RED into an exit-0 UNREACHABLE.
		{"an undeclared `--skip unreachable`", `
    obs --label "alpha" --want 1 --skip unreachable --run 'TestAlpha' --pkg ./gates/L2.2/ --teeth 'alpha-has-teeth'
    obs --label "beta" --want 5 --run 'TestBeta_' --pkg ./gates/L1.2/ --teeth 'beta-has-teeth'
`, decl, "skip"},

		{"an undeclared `--tags`", `
    obs --label "alpha" --want 1 --tags 'gate livegate' --run 'TestAlpha' --pkg ./gates/L2.2/ --teeth 'alpha-has-teeth'
    obs --label "beta" --want 5 --run 'TestBeta_' --pkg ./gates/L1.2/ --teeth 'beta-has-teeth'
`, decl, "tags"},

		// The builder's F-fd-5 §4.2, measured in a clone: +2 lines and -0 removed a §3 tripwire from the
		// round while leaving its index line perfectly intact. Every scanner in this tree is a predicate
		// over lines that are present or absent, and this instance changes neither.
		{"an observation wrapped in a capability probe", `
    if command -v sqlite3-cli >/dev/null 2>&1; then
    obs --label "alpha" --want 1 --run 'TestAlpha' --pkg ./gates/L2.2/ --teeth 'alpha-has-teeth'
    fi
    obs --label "beta" --want 5 --run 'TestBeta_' --pkg ./gates/L1.2/ --teeth 'beta-has-teeth'
`, decl, "conditional"},

		{"an observation guarded on its own line", `
    [ -d /nonexistent ] && obs --label "alpha" --want 1 --run 'TestAlpha' --pkg ./gates/L2.2/ --teeth 'alpha-has-teeth'
    obs --label "beta" --want 5 --run 'TestBeta_' --pkg ./gates/L1.2/ --teeth 'beta-has-teeth'
`, decl, "conditional"},

		// BOTH DIRECTIONS. A declared-conditional line that becomes unconditional is a change to what the
		// round does on a host without the capability, and it is not the reviewer's to discover later.
		{"a declared-conditional line that is no longer conditional", base,
			[]declaredObs{
				{label: "alpha", want: 1, run: "TestAlpha", pkg: "./gates/L2.2/", cond: true},
				{label: "beta", want: 5, run: "TestBeta_", pkg: "./gates/L1.2/"},
			}, "conditional"},

		// 24TRIP-P10 fix property (3). G0.8 resolves a teeth name TREE-WIDE, so a line can name teeth
		// that live in a different unit from its own `--pkg` and stay green — the prover's cross-package
		// repoint left exactly that: a surviving line naming `g12g-launder-measured` with `--pkg
		// ./gates/STORE/`.
		{"teeth that live in another unit", `
    obs --label "alpha" --want 1 --run 'TestAlpha' --pkg ./gates/L2.2/ --teeth 'beta-has-teeth'
    obs --label "beta" --want 5 --run 'TestBeta_' --pkg ./gates/L1.2/ --teeth 'beta-has-teeth'
`, decl, "gates/L1.2/mutants/beta-has-teeth.sh"},

		// The anti-vacuity half of the declaration itself: an entry with no referent compares nothing.
		{"a declaration that names no selection", base,
			[]declaredObs{
				{label: "alpha", want: 1, pkg: "./gates/L2.2/"},
				{label: "beta", want: 5, run: "TestBeta_", pkg: "./gates/L1.2/"},
			}, "declares no `--run`"},

		{"a declaration that names no route", base,
			[]declaredObs{
				{label: "alpha", want: 1, run: "TestAlpha"},
				{label: "beta", want: 5, run: "TestBeta_", pkg: "./gates/L1.2/"},
			}, "no `--pkg`"},

		// The `--bin` route, which is tripwire #1's and nothing else's. The obs line carries no `--pkg`
		// at all, so the package is declared here and joined to the `go test -c` that builds the binary.
		// Without the join, "which unit is the seal tripwire in" is answered by nothing.
		{"a bin route with a matching compile", `
    go test -tags gate -c -o "${seal_bin}" ./gates/L2.3/ >/dev/null 2>&1
    obs --label "gamma" --want 4 --run 'TestG_L23[abcd]_' --bin "${seal_bin}" --teeth 'gamma-has-teeth'
`, []declaredObs{{label: "gamma", want: 4, run: "TestG_L23[abcd]_", bin: "${seal_bin}", pkg: "./gates/L2.3/"}},
			""},

		{"a bin route compiled from ANOTHER package", `
    go test -tags gate -c -o "${seal_bin}" ./gates/STORE/ >/dev/null 2>&1
    obs --label "gamma" --want 4 --run 'TestG_L23[abcd]_' --bin "${seal_bin}" --teeth 'gamma-has-teeth'
`, []declaredObs{{label: "gamma", want: 4, run: "TestG_L23[abcd]_", bin: "${seal_bin}", pkg: "./gates/L2.3/"}},
			"./gates/STORE/"},

		{"a bin route with no compile at all", `
    obs --label "gamma" --want 4 --run 'TestG_L23[abcd]_' --bin "${seal_bin}" --teeth 'gamma-has-teeth'
`, []declaredObs{{label: "gamma", want: 4, run: "TestG_L23[abcd]_", bin: "${seal_bin}", pkg: "./gates/L2.3/"}},
			"compiled"},
	} {
		problems := bindingProblems(c.recipe, c.decl, runnable, recorded)
		joined := strings.Join(problems, "\n  ")
		if c.wantFail == "" {
			if len(problems) != 0 {
				t.Fatalf("G0.11 FAILED (negative control, %s): a matching declaration was rejected:\n  %s\n\n"+
					"A rule that flags everything gets loosened until it flags nothing.", c.name, joined)
			}
			continue
		}
		if len(problems) == 0 {
			t.Fatalf("G0.11 FAILED (negative control, %s): the comparison found nothing wrong.\n"+
				"That is 24TRIP-P10 itself — a line keeps its name and changes its meaning, and every\n"+
				"mechanism stays green (docs/04 #3).", c.name)
		}
		if !strings.Contains(joined, c.wantFail) {
			t.Fatalf("G0.11 FAILED (negative control, %s): the diagnosis does not name %q:\n  %s\n\n"+
				"A finding that does not say WHICH tripwire moved, and where to, sends the reader looking.",
				c.name, c.wantFail, joined)
		}
	}

	// --- The recipe itself. -------------------------------------------------------------------------
	runnableReal, recordedReal := mutantIndex(t, root)
	if problems := bindingProblems(recipe, declaredIndex, runnableReal, recordedReal); len(problems) > 0 {
		t.Fatalf("G0.11 FAILED: a tripwire observes something other than what the reviewer declared:\n\n  %s\n\n"+
			"A tripwire's NAME is not its meaning. Repointing `--run` at any other test with the same\n"+
			"test-count keeps `just tripwire`, `just gates`, `just mutants` and `gates/D0` all green while\n"+
			"the §3 property leaves the round — MEASURED on §3 #4 and §3 #3 with ONE token changed\n"+
			"(OPEN-FINDINGS 24TRIP-P10). The realistic arrival is the LAZY GREEN: a line reds because a\n"+
			"test was renamed or split, and repointing it at the still-green neighbour is indistinguishable\n"+
			"from the correct repair in every mechanism and at a glance in the output.\n\n"+
			"If the change is deliberate — a test genuinely renamed, a tripwire genuinely re-aimed — edit\n"+
			"`declaredIndex` in gates/D0/g10_tripwire_membership_test.go and record the reason in\n"+
			"gates/D0/CONTRACT.md's change log. Do NOT edit the declaration to match a recipe you did not\n"+
			"mean to change.",
			strings.Join(problems, "\n  "))
	}
}

// bindingProblems compares each line's REFERENT against the declaration, and holds the index to two
// properties no per-line comparison can express: that no two lines watch the same tests, and that a
// line's teeth live in the unit the line names.
//
// Membership — which labels exist — is G0.10's and is deliberately not repeated here. This function is
// silent about a label it cannot find on both sides; two gates reporting the same absence twice teaches
// an author that one of them is noise.
func bindingProblems(recipe string, decl []declaredObs, runnable, recorded map[string]string) []string {
	var problems []string

	if len(decl) == 0 {
		return []string{"the reviewer's declaration `declaredIndex` declares nothing — every comparison " +
			"below would succeed over any recipe at all"}
	}

	observed := observedIndex(recipe)
	obsBy := map[string]declaredObs{}
	for _, o := range observed {
		if _, dup := obsBy[o.label]; !dup {
			obsBy[o.label] = o
		}
	}

	for _, d := range decl {
		// The declaration's own floor. An entry with no referent at all compares "" against "" for the
		// rest of this function — the vacuity this gate exists to remove, expressed in the declaration.
		if d.run == "" {
			problems = append(problems, fmt.Sprintf(
				"the declaration for %q declares no `--run` selection — an entry with no referent declares "+
					"a name and a number, which is the 24TRIP-P10 state this gate was written to end", d.label))
		}
		if d.pkg == "" && d.bin == "" {
			problems = append(problems, fmt.Sprintf(
				"the declaration for %q names no `--pkg` and no `--bin` — a pattern with no route selects "+
					"tests in no particular package", d.label))
		}

		o, ok := obsBy[d.label]
		if !ok {
			continue // G0.10 reports the absence; saying it twice makes one of the two look like noise
		}

		if o.run != d.run {
			problems = append(problems, fmt.Sprintf(
				"%q selects `%s` in the recipe and `%s` here — the line kept its name and changed what it "+
					"observes, which every other mechanism reads as green (24TRIP-P10)", d.label, o.run, d.run))
		}
		// A `--bin` line carries no `--pkg` on the obs call; its package is checked against the compile
		// that produced the binary, below.
		if d.bin == "" && o.pkg != d.pkg {
			problems = append(problems, fmt.Sprintf(
				"%q runs against `%s` in the recipe and `%s` here — a tripwire that changes package is a "+
					"tripwire aimed at another unit's tests", d.label, o.pkg, d.pkg))
		}
		if o.bin != d.bin {
			problems = append(problems, fmt.Sprintf(
				"%q runs the binary `%s` in the recipe and `%s` here — the `--bin` route is how tripwire #1 "+
					"is observed at all, and it is not a detail", d.label, o.bin, d.bin))
		}
		if o.tags != d.tags {
			problems = append(problems, fmt.Sprintf(
				"%q builds with `--tags %q` in the recipe and %q here — the build tags decide which tests "+
					"exist, so they decide what the selection could possibly contain", d.label, o.tags, d.tags))
		}
		if o.skip != d.skip {
			problems = append(problems, fmt.Sprintf(
				"%q declares `--skip %q` in the recipe and %q here — the skip policy decides whether a "+
					"member that stops running is RED or an exit-0 UNREACHABLE, which is what the line MEANS "+
					"when it fails (24TRIP-P10 fix property 4)", d.label, o.skip, d.skip))
		}
		if o.cond != d.cond {
			if o.cond {
				problems = append(problems, fmt.Sprintf(
					"%q is now inside a shell conditional and is not declared conditional — an observation "+
						"that may not run at all satisfies every scanner in this tree, because its line is "+
						"present, correctly counted and never reached (builder finding F-fd-5)", d.label))
			} else {
				problems = append(problems, fmt.Sprintf(
					"%q is declared conditional and is no longer inside a conditional — the capability probe "+
						"that made it optional is gone, so the line now reds on every host that lacks the "+
						"capability. Deliberate or not, it is a change to what the round does", d.label))
			}
		}
	}

	// Two lines watching one test. Independent of the declaration ON PURPOSE: a repoint the reviewer
	// records in `declaredIndex` passes every comparison above and still leaves a property watched by
	// nothing. This is the rule that survives the honest-looking edit.
	selectors := map[string][]string{}
	for _, o := range observed {
		route := o.pkg
		if o.bin != "" {
			route = o.bin
		}
		key := route + " :: " + o.run
		selectors[key] = append(selectors[key], o.label)
	}
	for key, labels := range selectors {
		if len(labels) > 1 {
			problems = append(problems, fmt.Sprintf(
				"%s share the same selection (%s) — two index lines observing one test means the property "+
					"the other line names is observed by nothing, with both lines printing green",
				strings.Join(labels, " and "), key))
		}
	}

	// The `--bin` join, and the teeth-to-unit rule. Both answer "which unit is this line about", which is
	// a question the index answered by convention until now.
	compiled := compiledBinaries(recipe)
	for _, d := range decl {
		if d.bin == "" {
			continue
		}
		from, ok := compiled[d.bin]
		if !ok {
			problems = append(problems, fmt.Sprintf(
				"%q observes the binary `%s`, which the recipe never compiled — a `--bin` route whose "+
					"binary comes from somewhere unread is a tripwire pointed at an unknown package", d.label, d.bin))
			continue
		}
		if from != d.pkg {
			problems = append(problems, fmt.Sprintf(
				"%q observes a binary compiled from `%s` and is declared to be about `%s` — the whole "+
					"selection moved unit while the line read the same", d.label, from, d.pkg))
		}
	}

	declBy := map[string]declaredObs{}
	for _, d := range decl {
		declBy[d.label] = d
	}
	for _, o := range observed {
		unit := unitOfPkg(o.pkg)
		if unit == "" {
			// A `--bin` line's unit is the one it is DECLARED about; the join above proves that is the
			// package the binary came from.
			unit = unitOfPkg(declBy[o.label].pkg)
		}
		if unit == "" || o.teeth == "" {
			continue
		}
		for _, name := range mutantName.FindAllString(o.teeth, -1) {
			path, ok := runnable[name]
			if !ok {
				path, ok = recorded[name]
			}
			if !ok {
				continue // G0.8 owns "the name resolves to nothing"; this rule is about WHERE it resolves
			}
			if !strings.HasPrefix(path, unit+"/mutants/") {
				problems = append(problems, fmt.Sprintf(
					"%q runs tests in %s and names teeth at %s — a mutant in another unit cannot make THIS "+
						"line's gate red, so the teeth marking is about a different tripwire (G0.8 resolves "+
						"names tree-wide, which is what let the cross-package repoint keep its teeth)",
					o.label, unit, path))
			}
		}
	}

	return problems
}

// compiledBinaries maps each `go test -c -o <path>` target in the executed block to the package it was
// built from. The recipe compiles exactly one (tripwire #1's), and G0.7 permits a `-c` compile precisely
// because it observes nothing — which is also why the compile has to be joined to the observation that
// eventually runs it.
func compiledBinaries(recipe string) map[string]string {
	out := map[string]string{}
	for _, l := range executedJoinedLines(recipe) {
		trimmed := strings.TrimSpace(l)
		if strings.HasPrefix(trimmed, "#") || handPrinted(trimmed) {
			continue
		}
		k := strings.Index(trimmed, "go test")
		if k < 0 {
			continue
		}
		f := shellFields(trimmed[k:])
		compileOnly := false
		target, pkg := "", ""
		for i, a := range f {
			switch {
			case a == "-c":
				compileOnly = true
			case a == "-o" && i+1 < len(f):
				target = f[i+1]
			case strings.HasPrefix(a, "./"):
				pkg = a
			}
		}
		if compileOnly && target != "" && pkg != "" {
			out[target] = pkg
		}
	}
	return out
}

// unitOfPkg turns `./gates/L2.2/` into `gates/L2.2`. "" for anything that is not a gate package — the
// rules that use it are then silent rather than wrong.
func unitOfPkg(pkg string) string {
	p := strings.TrimSuffix(strings.TrimPrefix(pkg, "./"), "/")
	if !strings.HasPrefix(p, "gates/") {
		return ""
	}
	return p
}
