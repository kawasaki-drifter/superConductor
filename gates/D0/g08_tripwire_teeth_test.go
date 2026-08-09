//go:build gate

// G0.8 — a tripwire's named teeth must exist, and a line that says it has none must be telling the truth.
//
// OPEN-FINDINGS 24MUT-P4 (and 24MUT-P3, which is the same shape one block up). The tripwire recipe says
// it plainly: *"A bracketed [name] in the index below is the mutant that proves the line has teeth."*
// MEASURED by the prover: seven bracketed names in the parked LIVE block resolved to nothing runnable —
// `gates/provision/mutants/` held four `.md` notes and no `.sh`, `gates/operator-runtime/mutants/` three,
// and `sh scripts/mutants.sh --apply-live gates/provision` answered *"no mutants"*, exit 2. `just
// mutants` passed both units anyway, because `--verify-coverage`'s primary branch matches any file
// starting with the gate id, `.md` included.
//
// The reach is what makes it worth a gate rather than a note: those seven are exactly the tripwires
// certified only on the hardware day, so the discovery that the teeth do not exist lands at the moment
// they are needed and nowhere earlier — zeroize's runtime trigger, provision ingest wiring, refresh
// atomicity, dark-acknowledges, and both op-access engage lines. All `docs/00` §3 substance.
//
// BOTH DIRECTIONS, WHICH IS WHAT MAKES THE MARKING WORTH ANYTHING. A name must resolve to a runnable
// `<name>.sh` + `<name>.gate` pair; if it cannot, the line must SAY so, in those words. And a line that
// says so while the mutant does in fact exist is equally red — otherwise the marking is a permanent
// exemption that outlives the deficiency, which is how "PROSE ONLY" would quietly become the way to
// silence this gate. A one-directional honesty marking is a `docs/04` #3 waiting to happen.
//
// WHAT THIS CANNOT SEE, said plainly: that a mutant which exists actually makes its gate RED. That is
// `scripts/mutants.sh --apply-all`'s job and nothing here duplicates it. This gate observes only that
// the index does not name teeth that are not there.
//
// FIXTURE REPOINTED r67 (2026-08-09), and the reason is recorded because this gate is FROZEN. The
// "marked-and-noted" honest shape below used to cite `g-prov-a-hollow-200` / `g-prov-a-promote-on-failure`
// — two of the four `.md` notes in `gates/provision/mutants/`. r67 replaced all four with runnable
// `.sh`/`.gate` pairs, so those names stopped resolving to a recorded note and THIS GATE WENT RED ON ITS
// OWN NEGATIVE CONTROL. It was right to: a fixture asserting "this shape is honest" over a referent that
// has ceased to exist is the same defect the gate exists to catch, pointed at itself. The citation now
// names `gates/operator-runtime`'s two surviving notes. NOTHING IS WEAKENED — all four violation shapes
// and all three honest shapes are unchanged, and the marked-and-noted example is still a real pair of
// `.md`-only names measured in the tree. ⭐ A GATE'S OWN FIXTURE IS A CITATION, AND A CITATION ROTS WHEN
// ITS REFERENT MOVES. See REVIEW-r67 §4.
package d0

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The marking, spelled exactly. One token, not a family of near-synonyms: "PROSE ONLY", "not written",
// "TODO" and "n/a" would each need their own clause, and a check with a synonym list is a check with an
// escape hatch.
const noTeethMarker = "NO RUNNABLE MUTANT"

// A mutant name: lowercase, at least three hyphen-separated segments. Two segments would swallow
// ordinary hyphenated prose ("op-access", "fail-closed"); three is what every mutant in the tree
// actually has, measured across all 269 recorded mutants.
var mutantName = regexp.MustCompile(`[a-z][a-z0-9]*(?:-[a-z0-9]+){2,}`)

type teethSpec struct {
	text  string // the bracket contents, or the --teeth value
	where string // the index line it came from
}

func TestG08_IndexTeethResolveToRunnableMutants(t *testing.T) {
	root := repoRoot(t)
	b, err := os.ReadFile(filepath.Join(root, "justfile"))
	if err != nil {
		t.Fatalf("G0.8 FAILED: no justfile: %v", err)
	}
	recipe := justRecipe(t, string(b), "tripwire")
	if recipe == "" {
		t.Fatal("G0.8 FAILED: no `tripwire` recipe in the justfile.")
	}

	runnable, recorded := mutantIndex(t, root)

	// --- Negative controls: the parser sees each violation shape, and accepts the honest ones. -----
	for _, c := range []struct {
		name, body string
		wantFail   bool
	}{
		{"a named mutant that does not exist", `
    obs --label "x" --want 1 --run 'TestX' --pkg ./gates/L2.2/ --teeth 'g22a-no-such-mutant-here'
`, true},
		{"a named mutant that does not exist, in a parked bracket", `
    echo "== TRIPWIRES — unreachable-per-round (LIVE hardware / unbuilt) =="
    echo "  parked -> provision/TestGProvA (LIVE) [g-prov-a-no-such-mutant]"
`, true},
		{"a marking on a mutant that DOES exist", `
    obs --label "x" --want 1 --run 'TestX' --pkg ./gates/L2.2/ --teeth 'g22a-add-delete-method: ` + noTeethMarker + `'
`, true},
		{"a marked name with no recorded note either", `
    obs --label "x" --want 1 --run 'TestX' --pkg ./gates/L2.2/ --teeth 'g22a-invented-out-of-thin-air: ` + noTeethMarker + `'
`, true},
		{"the honest shapes: a real mutant, a marked-and-noted one, and a marking with no name at all", `
    obs --label "a" --want 1 --run 'TestA' --pkg ./gates/L2.2/ --teeth 'g22a-add-delete-method'
    obs --label "b" --want 5 --run 'TestB' --pkg ./gates/L2.2/ --teeth 'g-l22h-verify-noop: PROSE ONLY, ` + noTeethMarker + ` — 24MUT-P3'
    obs --label "c" --want 1 --run 'TestC' --pkg ./gates/L2.4/ --teeth '` + noTeethMarker + ` — 24MUT-P3'
    echo "== TRIPWIRES — unreachable-per-round (LIVE hardware / unbuilt) =="
    echo "  parked -> operator-runtime/TestGOPRTb (LIVE) [g-oprt-b-engage-noop, g-oprt-b-engage-skips-gatematch: ` + noTeethMarker + ` — 24MUT-P4]"
`, false},
	} {
		problems := teethProblems(teethSpecs(c.body), runnable, recorded)
		if c.wantFail && len(problems) == 0 {
			t.Fatalf("G0.8 FAILED (negative control, %s): the checker found nothing wrong.\n"+
				"A check that cannot see the defect it exists for reports green forever (docs/04 #3).", c.name)
		}
		if !c.wantFail && len(problems) != 0 {
			t.Fatalf("G0.8 FAILED (negative control, %s): the checker rejected an honest index:\n  %s",
				c.name, strings.Join(problems, "\n  "))
		}
	}

	// --- Anti-vacuity: the parser must actually be finding names in the real recipe. ---------------
	specs := teethSpecs(recipe)
	named := 0
	for _, s := range specs {
		named += len(mutantName.FindAllString(s.text, -1))
	}
	if len(specs) < 10 || named < 10 {
		t.Fatalf("G0.8 FAILED: the parser found %d teeth spec(s) and %d name(s) in the real recipe.\n"+
			"The index carries far more than that. Either the recipe's shape changed and this parser is\n"+
			"now blind — in which case it passes forever and proves nothing — or the teeth are gone.",
			len(specs), named)
	}

	// --- The real recipe. --------------------------------------------------------------------------
	if problems := teethProblems(specs, runnable, recorded); len(problems) > 0 {
		t.Fatalf("G0.8 FAILED: the tripwire index names teeth that are not what it says they are:\n\n  %s\n\n"+
			"A bracketed name is a claim that the line has teeth. Either write the mutant (`<name>.sh` +\n"+
			"`<name>.gate` under the unit's `mutants/`), or mark the line %q and say which finding tracks\n"+
			"it. Do NOT delete the marking to make this green, and do not invent a name to satisfy it —\n"+
			"a name pointing at nothing is the defect, not the cure (OPEN-FINDINGS 24MUT-P3, 24MUT-P4).",
			strings.Join(problems, "\n  "), noTeethMarker)
	}
}

// teethSpecs pulls every teeth declaration out of the recipe, in both of the shapes the index uses: a
// `--teeth` value on an executed observation, and a `[...]` bracket on a parked line. Both are claims
// about the same thing and are judged identically.
func teethSpecs(recipe string) []teethSpec {
	var out []teethSpec
	for _, l := range strings.Split(recipe, "\n") {
		trimmed := strings.TrimSpace(l)
		if strings.HasPrefix(trimmed, "#") {
			continue
		}
		if k := strings.Index(trimmed, "--teeth"); k >= 0 {
			rest := strings.TrimSpace(trimmed[k+len("--teeth"):])
			if len(rest) > 0 && (rest[0] == '\'' || rest[0] == '"') {
				if end := strings.IndexByte(rest[1:], rest[0]); end >= 0 {
					out = append(out, teethSpec{text: rest[1 : 1+end], where: trimmed})
					continue
				}
			}
			out = append(out, teethSpec{text: rest, where: trimmed})
			continue
		}
		// Bracketed teeth on a printed line. Only the LAST bracket pair on the line is a teeth spec;
		// the parked entries also carry "(LIVE)" parentheses and no other brackets.
		if i := strings.LastIndexByte(trimmed, '['); i >= 0 {
			if j := strings.IndexByte(trimmed[i:], ']'); j > 0 {
				out = append(out, teethSpec{text: trimmed[i+1 : i+j], where: trimmed})
			}
		}
	}
	return out
}

func teethProblems(specs []teethSpec, runnable, recorded map[string]string) []string {
	var problems []string
	for _, s := range specs {
		marked := strings.Contains(s.text, noTeethMarker)
		for _, name := range mutantName.FindAllString(s.text, -1) {
			_, isRunnable := runnable[name]
			_, isRecorded := recorded[name]
			switch {
			case isRunnable && marked:
				problems = append(problems, "`"+name+"` is marked "+noTeethMarker+
					" but a runnable mutant EXISTS ("+runnable[name]+") — a stale marking is a lie that outlived its defect: "+s.where)
			case !isRunnable && !marked:
				problems = append(problems, "`"+name+"` is named as teeth but has no runnable `<name>.sh` + `<name>.gate` pair: "+s.where)
			case !isRunnable && marked && !isRecorded:
				problems = append(problems, "`"+name+"` is marked "+noTeethMarker+
					" and resolves to no file at all, not even a recorded note — a name pointing at nothing: "+s.where)
			}
		}
	}
	return problems
}

// mutantIndex walks every `gates/*/mutants/` directory once. runnable = names with BOTH a `.sh` and a
// `.gate`; recorded = names with any file at all, which is what a marked name must still have.
func mutantIndex(t *testing.T, root string) (runnable, recorded map[string]string) {
	t.Helper()
	sh := map[string]string{}
	gate := map[string]bool{}
	recorded = map[string]string{}
	err := filepath.WalkDir(filepath.Join(root, "gates"), func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if filepath.Base(filepath.Dir(p)) != "mutants" {
			return nil
		}
		base := filepath.Base(p)
		ext := filepath.Ext(base)
		name := strings.TrimSuffix(base, ext)
		rel, _ := filepath.Rel(root, p)
		recorded[name] = rel
		switch ext {
		case ".sh":
			sh[name] = rel
		case ".gate":
			gate[name] = true
		}
		return nil
	})
	if err != nil {
		t.Fatalf("G0.8: walking gates/: %v", err)
	}
	runnable = map[string]string{}
	for name, rel := range sh {
		if gate[name] {
			runnable[name] = rel
		}
	}
	if len(runnable) == 0 {
		t.Fatal("G0.8 FAILED: no runnable mutants found anywhere under gates/*/mutants/.\n" +
			"With an empty index every name would be 'missing' and this gate would be noise, or — if the\n" +
			"walk is what broke — every marked name would pass. Either way it is not observing.")
	}
	return runnable, recorded
}
