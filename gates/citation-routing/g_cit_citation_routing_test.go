//go:build gate

// G-CIT — A CITATION OF A FINDING ID WITH NO LEDGER ROW IS LEGITIMATE EXACTLY WHEN IT IS DECLARED
// PROSPECTIVE AT ITS SITE, AND A ROW FILED LATER AT THAT NUMBER DOES NOT SILENTLY SATISFY IT.
//
// Reviewer-authored 2026-08-15 (r133) against OPEN-FINDINGS `24TRIP-P20` (MED, REVIEWER lane), gate-first.
// `scripts/citations.sh` does not exist at authoring: every arm below is RED because the census the exam
// needs has never been written, which is the ordinary gate-first shape. Nothing here was shaped by reading
// an implementation, because there is none. The frozen form and the census contract are in
// `gates/citation-routing/CONTRACT.md`; this file does not restate them, it observes them.
//
// WHAT WENT WRONG, IN THE TREE, MEASURED (the ledger row, not a reconstruction). `G0.9` asks one question of
// every id cited anywhere: does a row exist. Two outcomes, no notion of time, and both remedies it prints —
// "file the row" (operator-only) and "fix the typo" (there was none) — were unavailable to the party that
// tripped it. The builder wrote "I am saying so in the commit that lands it rather than leaving it for
// <a successor id>", which is the loop refusing to defer a known ceiling and is GOOD practice. `G0.9` went
// red, `just tripwire` failed with "unrecoverable-in-field. STOP", and THREE COMMITS LANDED ON IT including
// that round's own REPORT. Then a prover filed a row at the same number about a different subject, the
// tripwire went GREEN BY COINCIDENCE, and the two citations now resolve to the wrong finding.
//
// WHY THE MECHANISM IS A DECLARATION AND NOT A DETECTOR. There is no grammar-free way to recognise a
// prospective citation after the fact, and a grammar is exactly what fails: `24GATE-P5` MEASURED `G0.15`
// resolving warrants by one-directional adjacency and therefore reading one English word order, with every
// mutant speaking that same word order because every mutant was written by someone reading the extractor.
// A deferral-verb trigger here would ship blind in the identical way. So the citer WRITES the declaration,
// and the census reads a form rather than interpreting a sentence.
//
// THE ARM THIS UNIT EXISTS FOR AS MUCH AS G-CIT-a IS G-CIT-g. It populates all four cells of
// {form variant} × {admit, refuse} — nine spellings that must be read and five near-misses that must not —
// authored before any matcher exists to be read. That is pass 156's empty-cell law applied forward instead
// of discovered afterwards.
//
// NO ID-SHAPED TOKEN IS WRITTEN AS A LITERAL IN THIS FILE. Every fixture id is ASSEMBLED at run time. `G0.9`
// scans the whole tree including `gates/`, so a literal id here would be a REAL dangling citation and this
// gate would red a sibling gate merely by existing — `docs/04` #3, and the reviewer's own recorded failure
// inside this very mechanism (`REVIEW-r132` §1).
package citationrouting

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("G-CIT: cannot resolve the working directory: %v", err)
	}
	return filepath.Clean(filepath.Join(wd, "..", ".."))
}

// ledgerID and ghostID assemble id-shaped tokens at run time. See the file header.
func ledgerID(n int) string { return fmt.Sprintf("24FIX"+"-P%d", n) }
func ghostID(n int) string  { return fmt.Sprintf("24CIT"+"-P%d", n) }

// ---------------------------------------------------------------------------------------------------
// The fixture tree.
//
// Every arm drives the REAL census over a CONSTRUCTED tree whose answer is known. No arm reads the live
// tree's verdict: pass 154's law and its converse — a fixture that manufactures the state under test can
// only certify the half that reads it, and a census graded on a tree that happens to be clean is graded on
// nothing. The background file below supplies 25 RESOLVING citations so the census's cited-count floor is
// cleared without contributing one violation, which is what makes each arm's verdict attributable to that
// arm's own file.
// ---------------------------------------------------------------------------------------------------

type fixture struct {
	t        *testing.T
	root     string
	rows     []string
	order    []string
	files    map[string]string
	noLedger bool
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	f := &fixture{t: t, root: t.TempDir(), files: map[string]string{}}
	for i := 1; i <= 60; i++ {
		f.rows = append(f.rows, ledgerID(i))
	}
	var b strings.Builder
	b.WriteString("# a report inside the fixture tree\n")
	for i := 1; i <= 25; i++ {
		fmt.Fprintf(&b, "Ordinary prose citing `%s`, which resolves to a row.\n", ledgerID(i))
	}
	f.add("REPORT-fixture-background.md", b.String())
	return f
}

func (f *fixture) add(rel, content string) *fixture {
	if _, dup := f.files[rel]; !dup {
		f.order = append(f.order, rel)
	}
	f.files[rel] = content
	return f
}

// give makes `id` resolve: it gets a ledger row.
func (f *fixture) give(id string) *fixture { f.rows = append(f.rows, id); return f }

func (f *fixture) write() string {
	f.t.Helper()
	if !f.noLedger {
		var b strings.Builder
		b.WriteString("# OPEN FINDINGS — fixture ledger\n\n| ID | Sev | Unit | Finding | Status |\n|---|---|---|---|---|\n")
		for _, id := range f.rows {
			fmt.Fprintf(&b, "| %s | MED | `unit` | a fixture row body | OPEN |\n", id)
		}
		f.mustWrite("OPEN-FINDINGS.md", b.String())
	}
	for _, rel := range f.order {
		f.mustWrite(rel, f.files[rel])
	}
	return f.root
}

func (f *fixture) mustWrite(rel, content string) {
	f.t.Helper()
	p := filepath.Join(f.root, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		f.t.Fatalf("G-CIT: building the fixture: %v", err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		f.t.Fatalf("G-CIT: building the fixture: %v", err)
	}
}

// ---------------------------------------------------------------------------------------------------
// Driving the census.
// ---------------------------------------------------------------------------------------------------

func censusPath(t *testing.T) string {
	t.Helper()
	root := repoRoot(t)
	script := filepath.Join(root, "scripts", "citations.sh")
	if _, err := os.Stat(script); err != nil {
		t.Fatalf("G-CIT FAILED: `%s` does not exist.\n\n"+
			"OPEN-FINDINGS `24TRIP-P20`. The exam has no way to tell a DECLARED prospective citation from a\n"+
			"dangling one, so naming your successor's finding — good practice, and the loop refusing to defer\n"+
			"a known ceiling — reds `G0.9` and fails `just tripwire` with \"unrecoverable-in-field. STOP\".\n"+
			"Three commits landed on that red, and a later row of the same number greened it BY COINCIDENCE\n"+
			"onto the wrong subject.\n\n"+
			"The census is owed OUTSIDE `gates/`, deliberately: the party that writes the citations must be\n"+
			"able to reach the mechanism that judges them. `G0.9`'s escape hatch is a Go map in the exam,\n"+
			"capped at 5 and may-only-shrink, which the builder cannot touch at all.\n\n"+
			"Frozen contract: gates/citation-routing/CONTRACT.md §2 (the declaration form) and §3 (the census).",
			script)
	}
	return script
}

func runCensus(t *testing.T, fixtureRoot string) (int, string) {
	t.Helper()
	script := censusPath(t)
	cmd := exec.Command("sh", script, "--check", "--root", fixtureRoot)
	cmd.Dir = repoRoot(t)
	out, err := cmd.CombinedOutput()
	code := 0
	if err != nil {
		ee, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatalf("G-CIT FAILED: could not run the census: %v\noutput:\n%s", err, out)
		}
		code = ee.ExitCode()
	}
	return code, string(out)
}

var summaryRe = regexp.MustCompile(`(?m)^CENSUS: cited=(\d+) resolving=(\d+) declared=(\d+) violations=(\d+)[ \t]*$`)

type summary struct{ cited, resolving, declared, violations int }

func parseSummary(t *testing.T, out string) summary {
	t.Helper()
	m := summaryRe.FindAllStringSubmatch(out, -1)
	if len(m) != 1 {
		t.Fatalf("G-CIT FAILED: expected exactly ONE summary line matching\n"+
			"  CENSUS: cited=<n> resolving=<r> declared=<d> violations=<v>\n"+
			"and found %d. A census whose own answer cannot be read mechanically is a report, and reports are\n"+
			"not evidence (gates/citation-routing/CONTRACT.md §3).\n\ncensus output:\n%s", len(m), out)
	}
	n := func(s string) int { v, _ := strconv.Atoi(s); return v }
	return summary{n(m[0][1]), n(m[0][2]), n(m[0][3]), n(m[0][4])}
}

var violationRe = regexp.MustCompile(`(?m)^(UNROUTED|COLLIDES|MALFORMED) (\S+) (\S+):(\d+)[ \t]*$`)

type violation struct {
	class, id, path string
	line            int
}

func parseViolations(out string) []violation {
	var vs []violation
	for _, m := range violationRe.FindAllStringSubmatch(out, -1) {
		n, _ := strconv.Atoi(m[4])
		vs = append(vs, violation{m[1], m[2], m[3], n})
	}
	return vs
}

func hasViolation(vs []violation, want violation) bool {
	for _, v := range vs {
		if v == want {
			return true
		}
	}
	return false
}

func mustHave(t *testing.T, out string, want violation, why string) {
	t.Helper()
	if !hasViolation(parseViolations(out), want) {
		t.Fatalf("G-CIT FAILED: expected the violation line\n  %s %s %s:%d\nand it is not there. %s\n\ncensus output:\n%s",
			want.class, want.id, want.path, want.line, why, out)
	}
}

func mustNotHaveAt(t *testing.T, out, path string, line int, why string) {
	t.Helper()
	for _, v := range parseViolations(out) {
		if v.path == path && v.line == line {
			t.Fatalf("G-CIT FAILED: %s:%d is reported as `%s %s` and must not be. %s\n\ncensus output:\n%s",
				path, line, v.class, v.id, why, out)
		}
	}
}

func mustExit(t *testing.T, got, want int, out, why string) {
	t.Helper()
	if got != want {
		t.Fatalf("G-CIT FAILED: the census exited %d, want %d. %s\n\ncensus output:\n%s", got, want, why, out)
	}
}

// ---------------------------------------------------------------------------------------------------
// G-CIT-a — the property G0.9 cannot express. (i) POSITIVE.
// ---------------------------------------------------------------------------------------------------

func TestGCITa_ADeclaredProspectiveCitationIsAdmitted(t *testing.T) {
	g := ghostID(1)
	f := newFixture(t)
	f.add("REPORT-unit-builder.md", "The ceiling is an enumeration over phrase heads, and it is reachable only as one.\n"+
		"PROSPECTIVE: `"+g+"` — the head-set enumeration ceiling, not yet filed as a row\n"+
		"I am saying so in the commit that lands it rather than leaving it for `"+g+"`.\n")

	code, out := runCensus(t, f.write())
	mustExit(t, code, 0, out,
		"A citation DECLARED prospective at its own site is legitimate: it names a finding that does not\n"+
			"exist yet, which is the loop refusing to defer a known ceiling silently. Refusing it is what left\n"+
			"the builder with no available remedy and three commits on a red tripwire.")
	s := parseSummary(t, out)
	if s.declared < 1 {
		t.Fatalf("G-CIT-a FAILED: the census exited 0 but counts declared=%d.\n"+
			"Exit 0 with nothing declared means the declaration was never READ — the citation was admitted for\n"+
			"some other reason, and the same tree without the declaration would pass too. That is the census\n"+
			"reporting success over an observation it did not make.\n\ncensus output:\n%s", s.declared, out)
	}
	if s.violations != 0 {
		t.Fatalf("G-CIT-a FAILED: exit 0 with violations=%d. The exit code and the summary disagree.\n\ncensus output:\n%s", s.violations, out)
	}
}

// ---------------------------------------------------------------------------------------------------
// G-CIT-b — the counterweight. A census that admits everything passes G-CIT-a and dies here.
// ---------------------------------------------------------------------------------------------------

func TestGCITb_AnUndeclaredCitationWithNoRowIsRefused(t *testing.T) {
	g := ghostID(2)
	f := newFixture(t)
	f.add("REPORT-unit-builder.md", "The ceiling is an enumeration over phrase heads, and it is reachable only as one.\n"+
		"I am saying so in the commit that lands it rather than leaving it for `"+g+"`.\n")

	code, out := runCensus(t, f.write())
	mustExit(t, code, 1, out,
		"This is `24LEDGER-P1` verbatim: an id cited as though tracked, with no row, in no lane. `G0.9`\n"+
			"catches it today and the census must not be looser than the control it stands beside.")
	mustHave(t, out, violation{"UNROUTED", g, "REPORT-unit-builder.md", 2},
		"The SITE is the unit of the verdict, so the line number is part of the answer: a census that reports\n"+
			"only the file cannot express the per-site rule G-CIT-e requires.")
}

// ---------------------------------------------------------------------------------------------------
// G-CIT-c — (ii) NOT BY NUMBER ALONE. The accidental remedy, refused.
// ---------------------------------------------------------------------------------------------------

func TestGCITc_ADeclaredIdAndARowMayNotCoexist(t *testing.T) {
	g := ghostID(3)
	f := newFixture(t)
	f.give(g)
	f.add("REPORT-unit-builder.md", "The ceiling is an enumeration over phrase heads, and it is reachable only as one.\n"+
		"PROSPECTIVE: `"+g+"` — the head-set enumeration ceiling, not yet filed as a row\n"+
		"I am saying so in the commit that lands it rather than leaving it for `"+g+"`.\n")

	code, out := runCensus(t, f.write())
	mustExit(t, code, 1, out,
		"THE ACCIDENTAL REMEDY IS WORSE THAN THE DISEASE. A row of that number arrived — filed by someone\n"+
			"else, about something else — and if the number alone satisfies the declaration, the citation\n"+
			"silently re-points at an unrelated subject and the tripwire goes green by coincidence. That is\n"+
			"exactly what happened in the tree. When the row arrives a PERSON must look: re-point the citation,\n"+
			"or drop the number and describe the successor in prose.")
	mustHave(t, out, violation{"COLLIDES", g, "REPORT-unit-builder.md", 2},
		"Reported at the DECLARATION line, because the declaration is the thing that must be edited.")
	for _, v := range parseViolations(out) {
		if v.id == g && v.class == "UNROUTED" {
			t.Fatalf("G-CIT-c FAILED: the collision is reported as UNROUTED at %s:%d.\n"+
				"A collision is not a dangling citation — the remedy is the opposite one (re-point or drop, not\n"+
				"file a row), and a census that conflates them tells the reader to do the wrong thing.\n\ncensus output:\n%s",
				v.path, v.line, out)
		}
	}
}

// ---------------------------------------------------------------------------------------------------
// G-CIT-d — a bare marker is not a declaration, and the boundary holds in BOTH directions.
// ---------------------------------------------------------------------------------------------------

func TestGCITd_TheSubjectFloorIsRealInBothDirections(t *testing.T) {
	// Below the floor: each must be MALFORMED, and NONE of them may count as declared.
	for _, c := range []struct {
		name, decl, why string
	}{
		{
			name: "a bare marker with no subject at all",
			decl: "PROSPECTIVE: %s",
			why:  "If a bare marker declares, the escape hatch is ONE WORD and (i) is satisfied by writing the string somewhere — which is the sentence `24LEDGER-P1` was filed about.",
		},
		{
			name: "a subject under 24 bytes",
			decl: "PROSPECTIVE: %s — a short one",
			why:  "A subject too short to say what the successor finding IS leaves the reader with the number and nothing to re-point it against when the row arrives.",
		},
		{
			name: "a subject long enough in bytes but under 4 words",
			decl: "PROSPECTIVE: %s — aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
			why:  "A byte floor alone is satisfied by one long token. Both floors, or the check reads a length and not a subject.",
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := ghostID(4)
			f := newFixture(t)
			f.add("REPORT-unit-builder.md", "a line of ordinary prose before the marker\n"+
				fmt.Sprintf(c.decl, g)+"\n"+
				"and the citation of `"+g+"` on the line after it\n")

			code, out := runCensus(t, f.write())
			mustExit(t, code, 1, out, c.why)
			mustHave(t, out, violation{"MALFORMED", g, "REPORT-unit-builder.md", 2}, c.why)
			if s := parseSummary(t, out); s.declared != 0 {
				t.Fatalf("G-CIT-d FAILED: declared=%d for a marker that is not a declaration. %s\n\ncensus output:\n%s", s.declared, c.why, out)
			}
		})
	}

	// AT the floor: exactly 24 bytes, exactly 4 words. Must be ADMITTED.
	//
	// The other direction is not decoration. A floor is a DISTANCE, and a check that only ever sees inputs
	// far below it can be arbitrarily too strict without any arm noticing — at which point the practice the
	// declaration exists to permit is unavailable again, which is the defect this unit was filed for.
	t.Run("a subject exactly at the floor is admitted", func(t *testing.T) {
		g := ghostID(5)
		const subject = "abcde fghij klmno pqrstu" // 24 bytes, 4 words
		if len(subject) != 24 || len(strings.Fields(subject)) != 4 {
			t.Fatalf("G-CIT-d: the boundary fixture is not at the boundary (%d bytes, %d words) — fix the fixture, not the census",
				len(subject), len(strings.Fields(subject)))
		}
		f := newFixture(t)
		f.add("REPORT-unit-builder.md", "a line of ordinary prose before the marker\n"+
			"PROSPECTIVE: "+g+" — "+subject+"\n"+
			"and the citation of `"+g+"` on the line after it\n")

		code, out := runCensus(t, f.write())
		mustExit(t, code, 0, out,
			"The floor is 24 bytes and 4 words INCLUSIVE. A census strict by one byte forbids the practice the\n"+
				"declaration exists to permit, and no arm that only tests short subjects can see that.")
		if s := parseSummary(t, out); s.declared != 1 {
			t.Fatalf("G-CIT-d FAILED: declared=%d at the boundary, want 1.\n\ncensus output:\n%s", s.declared, out)
		}
	})
}

// ---------------------------------------------------------------------------------------------------
// G-CIT-e — the declaration is PER SITE. Silent inheritance is the shape of every scope defect here.
// ---------------------------------------------------------------------------------------------------

func TestGCITe_ADeclarationCoversItsSiteAndNotTheFile(t *testing.T) {
	g := ghostID(6)
	f := newFixture(t)

	var b strings.Builder
	b.WriteString("a line of ordinary prose before the declaration\n")                                     // 1
	b.WriteString("PROSPECTIVE: `" + g + "` — the head-set enumeration ceiling, not yet filed as a row\n") // 2
	b.WriteString("I am saying so now rather than leaving it for `" + g + "`.\n")                          // 3
	for i := 4; i <= 29; i++ {
		fmt.Fprintf(&b, "filler line %d, ordinary prose with nothing to route\n", i)
	}
	b.WriteString("A later paragraph, written by someone else, cites `" + g + "` with no declaration.\n") // 30
	f.add("REPORT-unit-builder.md", b.String())

	code, out := runCensus(t, f.write())
	mustExit(t, code, 1, out,
		"A declaration is one person having looked at one sentence. If it licenses the whole FILE, the next\n"+
			"citation added to that file inherits a judgement nobody made about it — and inheriting a scope\n"+
			"nobody re-checked is the shape of the defects this project has paid for repeatedly.")
	mustHave(t, out, violation{"UNROUTED", g, "REPORT-unit-builder.md", 30},
		"The second site carries no declaration of its own.")
	mustNotHaveAt(t, out, "REPORT-unit-builder.md", 3,
		"The covered site IS declared, and a census that reports it anyway makes the declaration useless.")
	mustNotHaveAt(t, out, "REPORT-unit-builder.md", 2,
		"The declaration line covers itself; reporting it would mean no declaration can ever be written.")
}

// ---------------------------------------------------------------------------------------------------
// G-CIT-f — it must say it CANNOT ANSWER rather than report success over nothing.
// ---------------------------------------------------------------------------------------------------

func TestGCITf_TheCensusRefusesToAnswerOverAnEmptyWindow(t *testing.T) {
	for _, c := range []struct {
		name  string
		build func(t *testing.T) string
		why   string
	}{
		{
			name: "a ledger with far too few rows parsed",
			build: func(t *testing.T) string {
				f := newFixture(t)
				f.rows = f.rows[:3]
				return f.write()
			},
			why: "A parser that reads no rows reports EVERY citation unrouted; one that reads them wrongly reports\n" +
				"none. Either way it is not observing, and the second failure is silent.",
		},
		{
			name: "no ledger at all",
			build: func(t *testing.T) string {
				f := newFixture(t)
				f.noLedger = true
				return f.write()
			},
			why: "The ledger is the only thing that routes a finding to a lane. Its absence is not `everything is fine`.",
		},
		{
			name: "a tree with no citing files",
			build: func(t *testing.T) string {
				f := newFixture(t)
				f.order, f.files = nil, map[string]string{}
				return f.write()
			},
			why: "An empty input set reports success forever. The walk not reaching the files it must read is the\n" +
				"failure mode `G0.9`'s own cited-count floor exists for.",
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			code, out := runCensus(t, c.build(t))
			mustExit(t, code, 2, out, c.why)
			if !strings.Contains(out, "CANNOT ANSWER") {
				t.Fatalf("G-CIT-f FAILED: exit 2 with no `CENSUS: CANNOT ANSWER — <reason>` line.\n"+
					"An exit code nobody reads is how `just gates` became a signal whose reds are all noise. %s\n\ncensus output:\n%s", c.why, out)
			}
			if summaryRe.MatchString(out) {
				t.Fatalf("G-CIT-f FAILED: the census printed a summary line while unable to answer.\n"+
					"A summary is a claim that the census RAN. %s\n\ncensus output:\n%s", c.why, out)
			}
		})
	}
}

// ---------------------------------------------------------------------------------------------------
// G-CIT-g — THE GRAMMAR AXIS, BOTH DIRECTIONS.
//
// `24GATE-P5`: a census that resolves by one-directional adjacency reads one GRAMMAR, not one property —
// and no mutant varies that grammar, because every mutant is written by someone reading the extractor. The
// only party who can populate this 2x2 honestly is the one who writes it before the extractor exists.
// ---------------------------------------------------------------------------------------------------

func TestGCITg_TheFormIsReadInEverySpellingAndNoNearMiss(t *testing.T) {
	const subject = "the head-set enumeration ceiling, not yet filed"

	t.Run("every spelling the tree actually uses is READ", func(t *testing.T) {
		f := newFixture(t)
		variants := []struct{ file, body string }{
			{"pkg/note.go", "package p\n// PROSPECTIVE: %[1]s — " + subject + "\n// carried forward from %[1]s\n"},
			{"scripts/note.sh", "#!/bin/sh\n# PROSPECTIVE: %[1]s — " + subject + "\n# carried forward from %[1]s\n"},
			{"NOTE-html.md", "<!-- PROSPECTIVE: %[1]s — " + subject + " -->\ncarried forward from %[1]s\n"},
			{"NOTE-prose.md", "PROSPECTIVE: %[1]s — " + subject + "\ncarried forward from %[1]s\n"},
			{"NOTE-backticks.md", "PROSPECTIVE: `%[1]s` — " + subject + "\ncarried forward from `%[1]s`\n"},
			{"NOTE-hyphen.md", "PROSPECTIVE: %[1]s - " + subject + "\ncarried forward from %[1]s\n"},
			{"NOTE-endash.md", "PROSPECTIVE: %[1]s – " + subject + "\ncarried forward from %[1]s\n"},
			{"NOTE-loose.md", "    PROSPECTIVE:   %[1]s   —   " + subject + "\n    carried forward from %[1]s\n"},
			{"NOTE-sameline.md", "carried forward from %[1]s — PROSPECTIVE: %[1]s — " + subject + "\n"},
		}
		for i, v := range variants {
			f.add(v.file, fmt.Sprintf(v.body, ghostID(10+i)))
		}

		code, out := runCensus(t, f.write())
		mustExit(t, code, 0, out,
			"The census reads the TOKEN, not the comment syntax and not one spacing. A matcher that only\n"+
				"admits the form its author happened to write turns the declaration into a shibboleth, and the\n"+
				"party who trips it has no way to discover which spelling was meant.")
		if s := parseSummary(t, out); s.declared != len(variants) {
			t.Fatalf("G-CIT-g FAILED: declared=%d over %d well-formed declarations.\n"+
				"Exit 0 with a short count means some spelling was admitted for a reason other than being READ.\n\ncensus output:\n%s",
				s.declared, len(variants), out)
		}
	})

	t.Run("no near-miss is read as a declaration", func(t *testing.T) {
		f := newFixture(t)
		// Each case: {file, body, the line whose citation must be UNROUTED}.
		cases := []struct {
			file, body string
			line       int
			why        string
		}{
			{
				file: "NOTE-lowercase.md",
				body: "prospective: %[1]s — " + subject + "\ncarried forward from %[1]s\n",
				line: 2,
				why:  "The marker is `PROSPECTIVE:` and nothing else. A case-insensitive match admits the word in ordinary prose, and then any sentence containing it is a licence.",
			},
			{
				file: "NOTE-nocolon.md",
				body: "PROSPECTIVE %[1]s — " + subject + "\ncarried forward from %[1]s\n",
				line: 2,
				why:  "Without the colon the token is an adjective in a sentence, not a declaration someone chose to make.",
			},
			{
				file: "NOTE-below.md",
				body: "carried forward from %[1]s\nPROSPECTIVE: %[1]s — " + subject + "\n",
				line: 1,
				why:  "DIRECTION. A declaration BELOW its citation does not cover it — the reader of line 1 has not been told anything yet. This is the axis `24GATE-P5` measured a shipped census reading in one direction only.",
			},
			{
				file: "NOTE-twoabove.md",
				body: "PROSPECTIVE: %[1]s — " + subject + "\nan intervening line of ordinary prose\ncarried forward from %[1]s\n",
				line: 3,
				why:  "DISTANCE. The window is the same line or the next one. A wider window is a licence attached to a neighbourhood, which is G-CIT-e's defect with a smaller radius.",
			},
		}
		for i, c := range cases {
			f.add(c.file, fmt.Sprintf(c.body, ghostID(20+i)))
		}
		// The fifth near-miss needs two ids: a well-formed declaration of one id cannot cover another.
		other, cited := ghostID(28), ghostID(29)
		f.add("NOTE-otherid.md", "PROSPECTIVE: "+other+" — "+subject+"\ncarried forward from "+cited+"\n")

		code, out := runCensus(t, f.write())
		mustExit(t, code, 1, out,
			"Every case here is a near-miss of the frozen form. If any of them declares, the form is not a form.")
		for i, c := range cases {
			mustHave(t, out, violation{"UNROUTED", ghostID(20 + i), c.file, c.line}, c.why)
		}
		mustHave(t, out, violation{"UNROUTED", cited, "NOTE-otherid.md", 2},
			"A declaration names ONE id. If it covers whatever is nearby, a single declaration launders every\n"+
				"dangling citation in its neighbourhood — and the id it names is the one thing the reader checks.")
	})
}

// ---------------------------------------------------------------------------------------------------
// G-CIT-h — THE SEAM. A census nobody delivers is `24TRIP-P6` and `prover-pass73` at once.
// ---------------------------------------------------------------------------------------------------

func TestGCITh_TheTripwireVerdictDependsOnTheCensus(t *testing.T) {
	censusPath(t) // fail fast, and for the stated reason, before spending a tripwire run

	g := ghostID(90)
	f := newFixture(t)
	f.add("REPORT-unit-builder.md", "a line of ordinary prose\n"+
		"an undeclared citation of `"+g+"` that has no row anywhere\n")
	bad := f.write()

	// The arm proves nothing about the tripwire unless the census itself refuses this tree.
	if code, out := runCensus(t, bad); code != 1 {
		t.Fatalf("G-CIT-h FAILED: the census exits %d on the tree this arm plants, want 1 — so a green tripwire\n"+
			"below would say nothing. Fix G-CIT-b first.\n\ncensus output:\n%s", code, out)
	}

	just, err := exec.LookPath("just")
	if err != nil {
		t.Fatalf("G-CIT-h FAILED: `just` is not on PATH (%v). The tripwire IS a `just` target; without it the\n"+
			"seam between the census and the exam's verdict cannot be observed at all.", err)
	}
	cmd := exec.Command(just, "tripwire")
	cmd.Dir = repoRoot(t)
	cmd.Env = append(os.Environ(), "SC_CITATIONS_ROOT="+bad)
	raw, runErr := cmd.CombinedOutput()
	out := string(raw)

	if runErr == nil {
		t.Fatalf("G-CIT-h FAILED: `just tripwire` exited 0 while the census refuses its root.\n\n"+
			"The consumer of this census is the exam's VERDICT (`docs/03` §3, the seam mandate). A census that\n"+
			"runs and is not read is `24TRIP-P6` — the second index nobody consults — and `prover-pass73`,\n"+
			"perfecting a message nobody delivers. `24TRIP-P20` is what that costs: three commits landed on a\n"+
			"target whose own text says \"unrecoverable-in-field. STOP\", and the round's REPORT never mentions it.\n\n"+
			"tripwire output:\n%s", out)
	}
	if !strings.Contains(out, "citations") {
		t.Fatalf("G-CIT-h FAILED: `just tripwire` failed, but its output never names the census.\n"+
			"A red whose quote does not say what failed trains its reader to stop reading it.\n\ntripwire output:\n%s", out)
	}
	if strings.Contains(out, "deterministic subset GREEN") {
		t.Fatalf("G-CIT-h FAILED: the tripwire printed its own GREEN verdict and then failed.\n\n"+
			"The census step must run FIRST and ABORT. A disposition at the bottom of a long transcript is not\n"+
			"read — measured in this tree at `REVIEW-r132` §2 hole 4, where a UNIT RETIRED row sat unread at the\n"+
			"bottom of a 159-line contract while five false warrants were written from its header.\n\ntripwire output:\n%s", out)
	}
}

// ---------------------------------------------------------------------------------------------------
// G-CIT-i — THE EXEMPTION PATH. Added at ACCEPTANCE (r134), and that is a weaker provenance than every
// arm above it: those were authored against no implementation and this one was not. Recorded plainly in
// REVIEW-r134 rather than presented as though it were the same kind of evidence.
//
// WHY IT EXISTS ANYWAY. The contract's §3 verdict table has five classes and none of them is "exempt".
// The census ships with a sixth path: five ids in the standing corpus are cited with no row, their sites
// are in `gates/` and in REVIEW files that the builder may not edit, and a declaration would be FALSE at
// them (they are owed rows, or they are hypothetical devices owed nothing) — so the contract, implemented
// literally, makes `just tripwire` red at HEAD with no builder-reachable remedy. That is `24TRIP-P20`'s
// own disease reproduced by its own fix, and the builder said so in its REPORT rather than leaving it to
// be found (HOLE 1). The shape it chose is the right one: the census DEFERS to the exam's own declaration
// and keeps no list of its own, so growing the exemption remains a `gates/` edit and the builder still
// cannot exempt anything.
//
// THE HOLE IS THAT NOTHING OBSERVES IT. Every arm above drives a constructed tree with no `gates/D0/` in
// it, so in all eight the exemption set is EMPTY and every one of them would stay green if the parse that
// fills it were arbitrarily wide. A census that read any id-shaped token in the control file — its prose,
// its comments, its own negative-control fixtures — would silently exempt real unrouted findings, and the
// gate as frozen could not tell. `docs/03` §3: ask of every gate what a defect it cannot see looks like,
// then gate that.
//
// THE PROPERTY, three halves and not one: the exemption is READ from the exam's control and ANNOUNCED
// (never silent); an id the control merely MENTIONS is not exempt (presence anywhere in a file is not a
// declaration — the same law the ledger row parser is built on, and the one `24LEDGER-P1` was filed
// about); and past the control's OWN ceiling the census refuses to answer rather than guessing in the
// lenient direction, because that is how an exemption list becomes permanent.
// ---------------------------------------------------------------------------------------------------

// examControl builds the fixture's `gates/D0/g09_finding_routing_test.go` — the exam's own declaration of
// the ids it knows to be cited with no row. `prose` is a comment ABOVE the map: a mention, not a
// declaration. Every id is assembled by the caller; none is a literal here.
func examControl(prose string, declared []string, ceiling int) string {
	var b strings.Builder
	b.WriteString("//go:build gate\n\npackage d0\n\n")
	if prose != "" {
		b.WriteString("// " + prose + "\n")
	}
	b.WriteString("var knownUnrouted = map[string]string{\n")
	for _, id := range declared {
		fmt.Fprintf(&b, "\t%q: \"declared by the exam control, with a reason, capped and shrink-only\",\n", id)
	}
	b.WriteString("}\n\nconst maxKnown = " + strconv.Itoa(ceiling) + "\n")
	return b.String()
}

func TestGCITi_TheExemptionIsTheExamsAndIsAnnounced(t *testing.T) {
	t.Run("an id the exam control declares is exempt, and the census says so", func(t *testing.T) {
		g := ghostID(40)
		f := newFixture(t)
		f.add("gates/D0/g09_finding_routing_test.go", examControl("", []string{g}, 5))
		f.add("REPORT-unit-builder.md", "a line of ordinary prose\n"+
			"an undeclared citation of `"+g+"`, which has no row and cannot get a declaration here\n")

		code, out := runCensus(t, f.write())
		mustExit(t, code, 0, out,
			"The exam declares this id unrouted, by name, with a reason, capped and shrink-only. If the census\n"+
				"refuses it anyway the verdict is permanently red over sites no builder edit can reach — which is\n"+
				"this unit's own defect, reproduced by this unit's own fix, on the target whose text says\n"+
				"\"unrecoverable-in-field. STOP\".")
		if !strings.Contains(out, g) {
			t.Fatalf("G-CIT-i FAILED: `%s` was exempted and the census never names it in its output.\n\n"+
				"AN EXEMPTION NOBODY SEES IS THE THING THIS UNIT WAS FILED ABOUT. A silent hatch is\n"+
				"indistinguishable from a census that is not looking, it cannot be audited by reading the run,\n"+
				"and it is how a temporary list becomes permanent.\n\ncensus output:\n%s", g, out)
		}
	})

	t.Run("an id the control merely MENTIONS is not exempt", func(t *testing.T) {
		declared, mentioned := ghostID(41), ghostID(42)
		f := newFixture(t)
		f.add("gates/D0/g09_finding_routing_test.go", examControl(
			"considered for this list and rejected: "+mentioned+" is a live finding owed a row, not a device",
			[]string{declared}, 5))
		f.add("REPORT-unit-builder.md", "a line of ordinary prose\n"+
			"an undeclared citation of `"+mentioned+"`, which has no row and no declaration anywhere\n")

		code, out := runCensus(t, f.write())
		mustExit(t, code, 1, out,
			"PRESENCE ANYWHERE IN A FILE IS NOT A DECLARATION. This is the law the ledger row parser is built\n"+
				"on — at the commit that filed `24LEDGER-P1`, `grep -c` answered 2 for an id that had no row,\n"+
				"because the new rows MENTIONED the unrouted ids in their bodies — and the exemption list is read\n"+
				"out of a file whose prose discusses ids constantly: entries it rejected, ids in its own comments,\n"+
				"the assembled tokens in its negative controls. A parse that keys on the id rather than on the\n"+
				"DECLARATION exempts findings nobody declared, silently, and every other arm of this gate would\n"+
				"stay green.")
		mustHave(t, out, violation{"UNROUTED", mentioned, "REPORT-unit-builder.md", 2},
			"The exemption must come from the exam's declaration and from nothing else in that file.")
	})

	t.Run("past the control's own ceiling the census refuses to answer", func(t *testing.T) {
		f := newFixture(t)
		var declared []string
		for i := 0; i < 6; i++ {
			declared = append(declared, ghostID(50+i))
		}
		f.add("gates/D0/g09_finding_routing_test.go", examControl("", declared, 5))
		f.add("REPORT-unit-builder.md", "a line of ordinary prose\n"+
			"an undeclared citation of `"+declared[0]+"`\n")

		code, out := runCensus(t, f.write())
		mustExit(t, code, 2, out,
			"The ceiling is the exam's own, and it is what makes growing the exemption a deliberate, visible\n"+
				"act. If the census reads more exemptions than the control admits, the thing it is reading is not\n"+
				"the declaration it thinks it is — and the two available guesses are not symmetric. Guessing\n"+
				"LENIENTLY exempts findings nobody declared and says nothing; refusing to answer is loud and\n"+
				"costs a person one look.")
		if !strings.Contains(out, "CANNOT ANSWER") {
			t.Fatalf("G-CIT-i FAILED: exit 2 with no `CENSUS: CANNOT ANSWER — <reason>` line.\n\ncensus output:\n%s", out)
		}
		if summaryRe.MatchString(out) {
			t.Fatalf("G-CIT-i FAILED: the census printed a summary line while unable to answer. A summary is a\n"+
				"claim that the census RAN.\n\ncensus output:\n%s", out)
		}
	})
}
