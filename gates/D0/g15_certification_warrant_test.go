//go:build gate

// G0.15 — A CLAIM THAT A GATE UNIT IS ACCEPTED OR MUTANT-CERTIFIED MUST BE TRUE OF THE TREE.
//
// OPEN-FINDINGS `24GROUND-P18` (LOW–MED, prover pass 156), REVIEWER lane, gate first. Reviewer-authored
// 2026-08-14 (r131). This gate is RED at HEAD by design and its RED is the finding: see §"WHAT IT SAYS
// TODAY" below.
//
// WHAT WENT WRONG. Landed places in the standing corpus — LIVE PRODUCT COMMENTS in `api/grounding/support.go`
// justifying asymmetry decisions in the shipped veto, and frozen `CONTRACT.md` rows in two accepted units —
// call the unit `grounding-support-per-clause` *"accepted, mutant-certified"*. It is neither. MEASURED: the
// directory holds a CONTRACT and one test file and has NO `mutants/` directory at all; the unit has been RED
// since it was gated RED-by-assertion at `2b32d8bc` (r105) and has never been green; and its finding
// `24GROUND-P10` is SUPERSEDED by the `24GROUND-Q1` (b)-redirect, so it will never be built or certified. The
// verdict those places cite is correct today; the WARRANT is false, and nothing has ever shown the control
// row load-bearing rather than vacuous.
//
// The epithet propagated by COPY across three rounds — one contract, then the product's comments, then a
// second contract — each author reasonably trusting the last. That is what makes it a gate's problem and not
// an editing problem: every individual step was a reasonable act of trust, and the tree could have answered
// the question at any of them.
//
// WHY NOTHING CAUGHT IT. `G0.9` resolves finding IDs against the ledger; `G0.10`/`G0.11` resolve tripwire
// index lines against their observations. NOTHING resolves a claim about another unit's CERTIFICATION
// STATUS against anything. A certification claim is a WARRANT — a downstream decision rests on it — and it
// was the one referent class in this tree that no census could answer, while being mechanically the easiest:
// `docs/03` §3 says a unit is not done until its gates have recorded RED mutants, and whether a unit has a
// recorded mutant is a question about the filesystem.
//
// THE PROPERTY, AND ITS EXACT STRENGTH. For every certification claim about a unit in the STANDING corpus:
// the named unit must EXIST, and it must have at least one RECORDED MUTANT — a `mutants/<x>.sh` with its
// `<x>.gate`, which is precisely what `--verify-coverage` means by *"has a recorded mutant"*. That is a
// NECESSARY condition, deliberately not a sufficient one:
//
//   - IT CATCHES *"certified by nothing"*, which is `24GROUND-P18`'s defect exactly.
//   - IT CANNOT CATCH *"certified by less than it claims"* — a unit with one mutant and nine uncovered gates
//     satisfies this gate. Requiring FULL coverage instead would red dozens of TRUE claims, because accepted
//     units legitimately carry livegate arms `--apply-all` defers (`just mutants` reports them as MISSING and
//     the project has priced that). A check that cries wolf gets loosened until it is silent — `G0.9`'s
//     recorded lesson, and the reason this gate takes the floor rather than the ceiling.
//   - IT CANNOT SEE *"accepted, and RED at HEAD"*, which is the second half of the finding. Whether the unit
//     passes today is not decidable here without running it, and running 107 units from inside one of them is
//     `G0.3c`'s shape, not this one's. `just gates` is where that lives, and `24GATE-P1` is the row about why
//     nobody reads it.
//
// THE CORPUS IS THE STANDING TREE, NOT THE ROUND JOURNALS, and that line is a decision with a reason.
// `REVIEW-*.md`, `REPORT-*.md`, `TODO-*.md` and `AUDIT-*.md` are DATED MINUTES: *"`gates/corpus-live` is
// ACCEPTED"* in a round-73 review is a true statement about round 73 and is not a warrant anyone acts on now.
// Product source, `gates/**` (contracts, gate files and mutant scripts), `scripts/`, `docs/` and the justfile
// are the STANDING corpus — a sentence there is read as currently true by whoever reads it next, which is how
// this defect travelled. **THE RESIDUAL, NAMED:** the copy chain's later links include `REVIEW-r127`, which
// this gate does not read; a future author who reads that file is not protected. Widening to the journals
// would mean flagging thousands of correctly-past-tense statements, which is the wolf-cry again.
//
// WHAT IT SAYS TODAY. RED, on the three `api/grounding/support.go` comments. The reviewer's own seven sites
// (two `CONTRACT.md` files and two mutant scripts under `gates/`) are corrected in the commit that lands this
// gate — the reviewer does not leave a statement it has just measured false standing in its own files — and
// each correction is marked as one, with the finding id, so it reads as a correction and not an erasure. The
// product comments are the BUILDER's, and greening this gate is the builder's unit.
package d0

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// g15UnitRef matches a `gates/...` path token, backticked or bare.
var g15UnitRef = regexp.MustCompile("`?\\bgates/[A-Za-z0-9._/-]+`?")

// g15Certified matches the certification epithets, on WORD BOUNDARIES so that `uncertified` and
// `unaccepted` — which are the opposite claim — do not match, and so that the `certified` inside
// `mutant-certified` does (a hyphen is a word boundary).
var g15Certified = regexp.MustCompile(`\b(?i:accepted|certified)\b`)

// g15Negator matches the words that turn the epithet into its denial. Checked in the span BETWEEN the unit
// name and the epithet, which is where a denial sits: "`gates/x` is NOT accepted", "`gates/x` has never been
// accepted", "`gates/x`, a unit with no mutants, is not certified".
var g15Negator = regexp.MustCompile(`\b(?i:not|never|no|nor|neither|without|unbuilt|unaccepted|uncertified)\b`)

// g15Window is how far past the unit name the epithet may sit and still be that unit's warrant, measured in
// whitespace-normalised bytes.
//
// SIXTY, AND THE NUMBER IS A DECISION. Every real warrant in the corpus at authoring is ADJACENT — the
// longest runs `<unit>`'s + "accepted, mutant-certified", 32 bytes past the name. A window wide
// enough to attribute an epithet three sentences later would also attribute it to every unit named in the
// same paragraph, which is a wolf-cry, and a wolf-cry gets loosened until it is silent (G0.9). SO THIS GATE
// CANNOT SEE A WARRANT THAT IS NOT ADJACENT TO ITS SUBJECT, said here rather than discovered later.
const g15Window = 60

// g15MinClaims / g15MinUnitsNamed are anti-vacuity floors: a scanner that reads nothing reports success
// forever, and that is the failure mode of every census this project has written. MEASURED at authoring:
// 40 claims over 16 distinct named units in the standing corpus. The floors are set well under those so
// that ordinary editing does not red them, and well over zero so that a broken walk cannot pass.
const g15MinClaims = 20
const g15MinUnitsNamed = 8

func TestG015_ACertificationClaimResolves(t *testing.T) {
	root := repoRoot(t)

	// ---- BOTH HALVES, FIRST: the judgement and the extractor are exercised against states this gate
	// ---- CONSTRUCTS, so neither can be vacuous because the tree happens to be quiet.
	g15CheckJudgement(t)
	g15CheckExtractor(t)

	units := g15Units(t, root)
	if len(units) < 50 {
		t.Fatalf("G0.15 FAILED: only %d gate unit(s) found under gates/.\n"+
			"The unit set is the same one `just mutants` walks (a directory holding g*_*.go outside\n"+
			"mutants/). The tree carries over a hundred. A walk that finds none would resolve every claim\n"+
			"as dangling; one that finds them wrongly would resolve every claim as fine.", len(units))
	}

	claims := g15Claims(t, root)
	if len(claims) < g15MinClaims {
		t.Fatalf("G0.15 FAILED: only %d certification claim(s) found in the standing corpus, floor %d.\n"+
			"The contracts are full of them. An empty input set reports success forever.",
			len(claims), g15MinClaims)
	}
	named := map[string]bool{}
	for _, c := range claims {
		named[c.unit] = true
	}
	if len(named) < g15MinUnitsNamed {
		t.Fatalf("G0.15 FAILED: the claims name only %d distinct unit(s), floor %d.\n"+
			"A scanner that collapses onto one unit is reading one file, not the corpus.",
			len(named), g15MinUnitsNamed)
	}

	var bad []string
	for _, c := range claims {
		u, known := units[c.unit]
		if !known {
			// Not a unit by the coverage target's own definition. A path naming a FILE
			// (`gates/L3/CONTRACT.md`) or an umbrella directory that holds no gate files
			// (`gates/L3`) is not a certification claim about a unit, and this gate does not
			// invent one. RECORDED LIMIT: a claim about such a path is unchecked here.
			continue
		}
		if u.mutants > 0 {
			continue
		}
		bad = append(bad, "  "+c.where+": `"+c.unit+"` is called \""+c.epithet+"\" — the unit exists and has "+
			"NO recorded mutant\n      claim: …"+c.quote+"…")
	}
	sort.Strings(bad)
	if len(bad) > 0 {
		t.Fatalf("G0.15 FAILED: %d certification claim(s) name a unit that is certified by NOTHING:\n\n%s\n\n"+
			"A unit with no recorded RED mutant is not done (docs/03-METHOD.md §3), and a sentence that says\n"+
			"otherwise is a WARRANT: the decisions resting on it — a lexicon asymmetry in the shipped veto, a\n"+
			"required verdict in a frozen table — are resting on a certification that does not exist.\n\n"+
			"THE REMEDY IS TO MAKE THE SENTENCE TRUE, which means either certifying the unit or saying what is\n"+
			"actually so. Deleting the unit's NAME to dodge this check leaves the decision standing with no\n"+
			"stated warrant at all, which is strictly worse than the state being complained about.",
			len(bad), strings.Join(bad, "\n"))
	}
}

// ---------------------------------------------------------------------------------------------------
// The judgement, and a construction that proves it discriminates.

type g15Unit struct {
	dir     string
	mutants int
}

// g15CheckJudgement builds two units in a temp dir — one with a recorded mutant, one without — and requires
// the counter to tell them apart. Without this, a counter that returned 0 for everything would red the whole
// corpus and a counter that returned 1 for everything would green it, and the tree cannot distinguish those
// two failures from the property itself.
func g15CheckJudgement(t *testing.T) {
	t.Helper()
	base := t.TempDir()

	certified := filepath.Join(base, "gates", "with-mutant")
	if err := os.MkdirAll(filepath.Join(certified, "mutants"), 0o755); err != nil {
		t.Fatalf("G0.15: building the control: %v", err)
	}
	write := func(p, s string) {
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatalf("G0.15: building the control: %v", err)
		}
	}
	write(filepath.Join(certified, "g_ctl_a_test.go"), "package ctl\n")
	write(filepath.Join(certified, "mutants", "x.sh"), "#!/bin/sh\nexit 0\n")
	write(filepath.Join(certified, "mutants", "x.gate"), "TestCtl\n")

	bare := filepath.Join(base, "gates", "no-mutant")
	if err := os.MkdirAll(bare, 0o755); err != nil {
		t.Fatalf("G0.15: building the control: %v", err)
	}
	write(filepath.Join(bare, "g_ctl_b_test.go"), "package ctl\n")

	// A mutants/ directory holding a script with NO .gate is not a recorded mutant: the runner has no
	// pattern to assert RED with, and `--verify-coverage` does not count it either. The control exists
	// because "the directory is there" is exactly the proxy a reader would reach for.
	halfway := filepath.Join(base, "gates", "script-with-no-gate")
	if err := os.MkdirAll(filepath.Join(halfway, "mutants"), 0o755); err != nil {
		t.Fatalf("G0.15: building the control: %v", err)
	}
	write(filepath.Join(halfway, "g_ctl_c_test.go"), "package ctl\n")
	write(filepath.Join(halfway, "mutants", "y.sh"), "#!/bin/sh\nexit 0\n")

	for _, c := range []struct {
		dir  string
		want int
	}{
		{certified, 1},
		{bare, 0},
		{halfway, 0},
	} {
		if got := g15RecordedMutants(c.dir); got != c.want {
			t.Fatalf("G0.15 FAILED (judgement control, %s): counted %d recorded mutant(s), want %d.\n"+
				"A counter that cannot tell a certified unit from an uncertified one decides this gate's\n"+
				"whole verdict and observes nothing.", filepath.Base(c.dir), got, c.want)
		}
	}
}

// g15RecordedMutants counts mutants recorded for a unit: a `mutants/<x>.sh` with a sibling `<x>.gate`.
// That pair is what `scripts/mutants.sh` requires to assert a gate RED, so it is what "certified" means.
func g15RecordedMutants(unitDir string) int {
	ents, err := os.ReadDir(filepath.Join(unitDir, "mutants"))
	if err != nil {
		return 0
	}
	n := 0
	for _, e := range ents {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".sh") {
			continue
		}
		gate := strings.TrimSuffix(e.Name(), ".sh") + ".gate"
		if _, err := os.Stat(filepath.Join(unitDir, "mutants", gate)); err == nil {
			n++
		}
	}
	return n
}

// g15Units returns every gate unit, keyed by its repo-relative path. The definition is the coverage
// target's own — a directory holding `g*_*.go` outside `mutants/` — and it is shared DELIBERATELY: two
// definitions of "a unit" that can drift apart is the 24TRIP-P6 defect, and this gate's whole subject is
// claims that drifted from the thing they described.
func g15Units(t *testing.T, root string) map[string]g15Unit {
	t.Helper()
	out := map[string]g15Unit{}
	err := filepath.WalkDir(filepath.Join(root, "gates"), func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		name := d.Name()
		if !strings.HasPrefix(name, "g") || !strings.HasSuffix(name, ".go") || !strings.Contains(name, "_") {
			return nil
		}
		dir := filepath.Dir(p)
		if filepath.Base(dir) == "mutants" {
			return nil
		}
		rel, rerr := filepath.Rel(root, dir)
		if rerr != nil {
			return nil
		}
		out[rel] = g15Unit{dir: dir, mutants: g15RecordedMutants(dir)}
		return nil
	})
	if err != nil {
		t.Fatalf("G0.15: walking gates/: %v", err)
	}
	return out
}

// ---------------------------------------------------------------------------------------------------
// The extractor, and a construction that proves it neither misses nor invents.

type g15Claim struct {
	unit    string // repo-relative unit path, backticks stripped
	epithet string
	quote   string
	where   string
}

// g15CheckExtractor drives the extractor over ASSEMBLED strings. They are assembled from fragments rather
// than written out because this gate scans its own source: a literal warrant in a control would be a real
// claim in the standing corpus and the gate would red on itself, which is G0.9's measured experience.
func g15CheckExtractor(t *testing.T) {
	t.Helper()
	u := "`" + "gates/" + "some-unit" + "`"
	for _, c := range []struct {
		name, text string
		want       int
	}{
		{"an adjacent warrant", u + "'s accepted, mutant-certified control requires it", 1},
		{"a bare path, no backticks", "gates/" + "some-unit" + " is accepted and frozen", 1},
		{"a DENIAL is not a warrant", u + " is NOT accepted and never was", 0},
		{"a denial with no", u + ", a unit with no mutants, is certified by nothing", 0},
		{"the opposite word", u + " is currently uncertified", 0},
		{"too far to attribute", u + " sits beside a great many other things in this tree, and something " +
			"else entirely over there is accepted", 0},
		{"no epithet at all", u + " freezes the signature and this unit calls it", 0},
	} {
		got := g15Extract(c.text, "control")
		if len(got) != c.want {
			t.Fatalf("G0.15 FAILED (extractor control, %s): extracted %d claim(s), want %d.\n"+
				"An extractor that misses warrants passes forever; one that reads denials as warrants gets\n"+
				"loosened until it reads nothing.\ntext: %s\ngot: %+v", c.name, len(got), c.want, c.text, got)
		}
	}
}

// g15Normalise flattens a file into one line: comment markers and newlines become spaces, runs of
// whitespace collapse. A warrant that wraps across two comment lines is one sentence to its reader and
// must be one sentence here.
var g15Space = regexp.MustCompile(`\s+`)

func g15Normalise(s string) string {
	s = strings.NewReplacer("\n", " ", "\r", " ", "\t", " ").Replace(s)
	s = strings.NewReplacer("//", " ", "/*", " ", "*/", " ", "> ", " ").Replace(s)
	return g15Space.ReplaceAllString(s, " ")
}

func g15Extract(text, where string) []g15Claim {
	flat := g15Normalise(text)
	var out []g15Claim
	for _, loc := range g15UnitRef.FindAllStringIndex(flat, -1) {
		unit := strings.Trim(flat[loc[0]:loc[1]], "`")
		unit = strings.TrimRight(unit, ".,;:'\"")
		end := loc[1] + g15Window
		if end > len(flat) {
			end = len(flat)
		}
		window := flat[loc[1]:end]
		hit := g15Certified.FindStringIndex(window)
		if hit == nil {
			continue
		}
		if g15Negator.MatchString(window[:hit[0]]) {
			continue
		}
		quoteEnd := loc[1] + hit[1]
		out = append(out, g15Claim{
			unit:    unit,
			epithet: window[hit[0]:hit[1]],
			quote:   flat[loc[0]:quoteEnd],
			where:   where,
		})
	}
	return out
}

// g15Claims scans the STANDING corpus. See the file header for why the round journals are out of scope and
// what that cannot see.
func g15Claims(t *testing.T, root string) []g15Claim {
	t.Helper()
	roots := []string{"api", "services", "cmd", "gates", "scripts", "docs"}
	ext := map[string]bool{".go": true, ".md": true, ".sh": true, ".gate": true}

	var out []g15Claim
	for _, r := range roots {
		err := filepath.WalkDir(filepath.Join(root, r), func(p string, d os.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if d.IsDir() {
				return nil
			}
			if !ext[filepath.Ext(d.Name())] {
				return nil
			}
			b, rerr := os.ReadFile(p)
			if rerr != nil {
				return nil
			}
			rel, _ := filepath.Rel(root, p)
			out = append(out, g15Extract(string(b), rel)...)
			return nil
		})
		if err != nil {
			t.Fatalf("G0.15: walking %s: %v", r, err)
		}
	}
	if b, err := os.ReadFile(filepath.Join(root, "justfile")); err == nil {
		out = append(out, g15Extract(string(b), "justfile")...)
	}
	return out
}
