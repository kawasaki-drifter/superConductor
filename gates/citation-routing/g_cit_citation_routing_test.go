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

type archiveRow struct{ id, body string }

type fixture struct {
	t           *testing.T
	root        string
	rows        []string
	archiveRows []archiveRow
	order       []string
	files       map[string]string
	noLedger    bool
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

// giveArchived makes `id` resolve via a row that lives ONLY in OPEN-FINDINGS-ARCHIVE.md, not the live
// ledger — G-CIT-j's positive arm (24LEDGER-P3): a row is a row regardless of which declared ledger file
// currently holds it.
func (f *fixture) giveArchived(id string) *fixture {
	return f.giveArchivedWithBody(id, "a fixture archived row body")
}

// giveArchivedWithBody is giveArchived with a caller-chosen body, so a test can plant a MENTION of a third
// id inside the archived row's own text (G-CIT-j's third arm: the archived ledger's row bodies must be
// excluded from the citation scan, the same as the live ledger's, or every archived row's own prose
// manufactures fresh violations for whatever it discusses).
func (f *fixture) giveArchivedWithBody(id, body string) *fixture {
	f.archiveRows = append(f.archiveRows, archiveRow{id: id, body: body})
	return f
}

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
	if len(f.archiveRows) > 0 {
		var b strings.Builder
		b.WriteString("# OPEN FINDINGS ARCHIVE — fixture\n\n| ID | Sev | Unit | Finding | Status |\n|---|---|---|---|---|\n")
		for _, r := range f.archiveRows {
			fmt.Fprintf(&b, "| %s | MED | `unit` | %s | CLOSED |\n", r.id, r.body)
		}
		f.mustWrite("OPEN-FINDINGS-ARCHIVE.md", b.String())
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

// ---------------------------------------------------------------------------------------------------
// G-CIT-j — THE LEDGER FILE SET IS CLOSED, AND IT IS NOT ONE HARD-CODED NAME. Added at ACCEPTANCE
// (r140-equivalent, prover-driven), and — like G-CIT-i before it — that is weaker provenance than the
// eight arms above it: those were authored against no implementation, and `scripts/citations.sh` exists
// today. Recorded plainly, not presented as though it were the same kind of evidence.
//
// OPEN-FINDINGS 24LEDGER-P3 (HIGH, prover pass 168, `AUDIT-FINDINGS-2026-08-15-PROVER168.md` §1).
// `4b2308487` split 155 settled `OPEN-FINDINGS.md` rows into a new `OPEN-FINDINGS-ARCHIVE.md`.
// `scripts/citations.sh:92` — `ledger="${root}/OPEN-FINDINGS.md"` — is one hard-coded path, and it was not
// told about the second file: a row that MOVED reads to this census as a row that was DELETED. MEASURED,
// live tree, HEAD `8b1ad83dc`: `sh scripts/citations.sh --check` → `CENSUS: cited=284 resolving=137
// declared=0 violations=5807` — every historical citation of one of the 155 archived ids, tree-wide,
// including every accepted unit's own REPORT/REVIEW citing the finding it closed.
//
// THE PROPERTY, two halves and not one, the same shape as every other arm pair in this file: an id whose
// row lives ONLY in `OPEN-FINDINGS-ARCHIVE.md` must resolve (the positive half — without it every archived
// citation site is falsely UNROUTED forever, because `PROSPECTIVE:` declarations are keyed to a NUMBER and
// a future citation of an archived id reproduces the defect indefinitely), and a `|`-prefixed,
// row-shaped line in a file OUTSIDE the declared set must NOT resolve anything (the counterweight — without
// it the cheapest fix, "treat any row-shaped line anywhere as a row", passes the positive half and turns
// every REPORT/REVIEW file that ever quotes or reproduces a ledger row into a second ledger). A third half
// follows the same reasoning `OPEN-FINDINGS.md` was already excluded from the citation scan for: the
// archived ledger's own row BODIES cross-reference other ids (this finding's own row cites five), so
// scanning it as an ordinary citing file would manufacture a fresh violation for everything any archived
// row happens to discuss.
//
// THIS UNIT DOES NOT MANDATE A MECHANISM. `24LEDGER-P3`'s fix-shape names two candidates — both files
// hard-coded correctly, or a single shared manifest — and both arms below are satisfied by either: they
// drive the real census over a constructed tree and check the OUTCOME, never the source of
// `scripts/citations.sh`. `docs/03` §3: gate the property, name no mechanism.
// ---------------------------------------------------------------------------------------------------

func TestGCITj_TheLedgerFileSetIsClosed(t *testing.T) {
	t.Run("a row that lives only in the archived ledger file still resolves", func(t *testing.T) {
		j := ghostID(60)
		f := newFixture(t)
		f.giveArchived(j)
		f.add("REPORT-unit-builder.md", "a line of ordinary prose\n"+
			"an ordinary citation of `"+j+"`, whose row moved to the archive, not away\n")

		code, out := runCensus(t, f.write())
		mustExit(t, code, 0, out,
			"OPEN-FINDINGS-ARCHIVE.md holds ROWS the operator archived for READER token cost, not to un-route\n"+
				"anything — the row still exists, it moved. A census that resolves ids against one hard-coded\n"+
				"filename treats every archived id's every historical citation site as freshly unrouted forever,\n"+
				"which is exactly the regression 24LEDGER-P3 measured: violations=5807 over 284 cited ids at\n"+
				"HEAD, the day the ledger split.")
		for _, v := range parseViolations(out) {
			if v.id == j {
				t.Fatalf("G-CIT-j FAILED: `%s` has a row in OPEN-FINDINGS-ARCHIVE.md and is still reported `%s`\n"+
					"at %s:%d. A row is a row regardless of which declared ledger file currently holds it.\n\ncensus output:\n%s",
					j, v.class, v.path, v.line, out)
			}
		}
	})

	t.Run("a row-shaped line in an undeclared file does not resolve", func(t *testing.T) {
		k := ghostID(61)
		f := newFixture(t)
		f.add("REPORT-quotes-an-old-finding.md", "| "+k+" | MED | `unit` | this LOOKS like a ledger row and is not one |\n"+
			"a citation of `"+k+"` in ordinary prose, on its own line\n")

		code, out := runCensus(t, f.write())
		mustExit(t, code, 1, out,
			"THE COUNTERWEIGHT. A fix that resolves a row by scanning every file for a `|`-prefixed line would\n"+
				"pass the arm above and turn any quoted or reproduced ledger row anywhere in the tree — a REPORT\n"+
				"file, a REVIEW file, this very fixture — into a row. The declared ledger file SET is closed;\n"+
				"a row-shaped line outside it is not a row.")
		mustHave(t, out, violation{"UNROUTED", k, "REPORT-quotes-an-old-finding.md", 2},
			"The explicit citation, on its own line, must still be reported — a fix that goes too far the\n"+
				"other way and stops scanning this file at all would be silent about it.")
	})

	t.Run("the archived ledger's own row bodies are excluded from the citation scan", func(t *testing.T) {
		mentioned := ghostID(62)
		f := newFixture(t)
		f.giveArchivedWithBody(ghostID(63), "superseded by `"+mentioned+"`, not yet filed as its own row")

		code, out := runCensus(t, f.write())
		mustExit(t, code, 0, out,
			"OPEN-FINDINGS.md is excluded from the citation scan for exactly this reason — its row bodies\n"+
				"cross-reference other rows, so scanning it makes every mention a violation of its own. The\n"+
				"archived ledger's row bodies carry the same property (24LEDGER-P3's own finding row cites five\n"+
				"other ids in its text) and need the same exclusion, or the commit that was meant to reduce\n"+
				"reader token cost instead MANUFACTURES a fresh violation for every id any archived row mentions.")
		for _, v := range parseViolations(out) {
			if v.id == mentioned {
				t.Fatalf("G-CIT-j FAILED: `%s` is reported as `%s` at %s:%d, sourced from the archived ledger's\n"+
					"OWN row body, not from any citation a person wrote.\n\ncensus output:\n%s",
					mentioned, v.class, v.path, v.line, out)
			}
		}
	})
}

// ---------------------------------------------------------------------------------------------------
// G-CIT-k — THE COMMIT-TIME VERDICT MUST TRACK WHAT WILL BE COMMITTED, NOT WHATEVER SITS ON DISK.
// Added post-acceptance (this round) — a WEAKER provenance than the eight arms authored against no
// implementation, same disclosure `G-CIT-i`/`G-CIT-j` carry. `OPEN-FINDINGS` `24CONF-P2` (REVIEWER half).
//
// MEASURED ON THE REAL REPO, NOT RECONSTRUCTED (`24CONF-P2`, conformance audit 2026-09-19): `git show
// HEAD:OPEN-FINDINGS.md` held zero rows for two ids that five COMMITTED files already cited — the rows
// existed only as UNCOMMITTED edits sitting on disk in the same working tree. `violations=0` was true of
// the tree at that instant and, by construction, FALSE of a clean checkout of the very commit the census
// had just waved through. `just tripwire`'s citations step (CONTRACT.md §3 "Seam") runs `scripts/
// citations.sh --check` with no `--root` override, which defaults to the live repo root and walks it with
// `find` — plain disk content, no notion of HEAD, the index, or what a `git commit` about to land will
// actually contain.
//
// WHY THIS IS THE SAME LAW AS G-CIT-c, ONE LAYER UP. G-CIT-c refuses a declaration that coexists with a
// row — a citation may not be legitimised by a fact that is true NOW but was not true when the citer
// wrote it. This arm is the time axis run the other way: the commit-time GATE (the census as the
// tripwire's pre-commit check) may not certify a citation using a fact that is true on disk NOW but will
// not be true of the commit it is gating — an uncommitted, unstaged edit to a tracked file that happens to
// sit in the same working tree. Both are the same failure — a verdict resting on state outside the thing
// actually being judged — observed at the two different boundaries this unit's contract already recognises
// (the citation SITE, and now the citation TIME).
//
// NOT MANDATING A MECHANISM, same discipline as `G-CIT-j`'s change-log entry. The fix could live inside
// `scripts/citations.sh` itself (a mode that reads `git show :<path>` / `git show HEAD:<path>` for tracked
// files instead of the filesystem) or in whatever invokes it at commit time (snapshot the about-to-land
// tree — e.g. `git archive` over the index — into a scratch root and point `SC_CITATIONS_ROOT` there,
// the seam `G-CIT-h` already gates). This arm drives the real census the same way the commit-time path
// does today (`--check --root <dir>`, no special flag) over a constructed GIT repository and checks the
// OUTCOME: a citation that resolves only via a disk edit no `git add` has ever seen must not be treated as
// resolved. It is RED at HEAD for the plainest possible reason — the script has no git-awareness of any
// kind yet, not because a chosen mechanism has a bug.
//
// SCOPE, STATED SO THE NEXT ROUND DOES NOT OVER-READ THIS ARM: it fixtures the simplest form of the real
// defect (a tracked, HEAD-committed file, edited on disk, never staged) because that is exactly what
// `24CONF-P2` measured. A row added via `git add` but not yet committed (staged, not landed) is a related
// but distinct state this arm does not exercise — left for a follow-on subtest if the eventual fix does
// not already cover it for free, the same forward-looking note `G-CIT-j`'s CONTRACT entry left for its own
// boundary.
// ---------------------------------------------------------------------------------------------------

// gitCommitAll runs `git init` + a single commit of everything currently written under root, so the
// fixture has a HEAD that is independent of whatever gets edited on disk afterward. Errors fail the test
// immediately — a fixture that cannot establish its own baseline proves nothing about the arm.
func gitCommitAll(t *testing.T, root, msg string) {
	t.Helper()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=fixture", "GIT_AUTHOR_EMAIL=fixture@fixture",
			"GIT_COMMITTER_NAME=fixture", "GIT_COMMITTER_EMAIL=fixture@fixture")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("G-CIT-k FAILED: building the git fixture, `git %v`: %v\n%s", args, err, out)
		}
	}
	run("init", "-q", "-b", "main")
	run("add", "-A")
	run("commit", "-q", "-m", msg)
}

func TestGCITk_TheCommitTimeVerdictIgnoresUncommittedDiskState(t *testing.T) {
	g := ghostID(100)
	resolved := ghostID(101)

	f := newFixture(t)
	f.give(resolved) // a control: a row that IS part of HEAD, so this arm is not "everything reds"
	f.add("REPORT-unit-builder.md", "a line of ordinary prose\n"+
		"an undeclared citation of `"+g+"`, with no row anywhere yet — `"+resolved+"` also cited, and has a row\n")
	root := f.write()

	gitCommitAll(t, root, "baseline: `"+g+"` has no row, `"+resolved+"` does")

	// Ground truth for what a `git commit` landing right now would actually contain — computed
	// independently of the census, from git itself, not assumed.
	show := exec.Command("git", "show", "HEAD:OPEN-FINDINGS.md")
	show.Dir = root
	committedLedger, err := show.CombinedOutput()
	if err != nil {
		t.Fatalf("G-CIT-k FAILED: could not read the fixture's own HEAD: %v\n%s", err, committedLedger)
	}
	if strings.Contains(string(committedLedger), g) {
		t.Fatalf("G-CIT-k FAILED: the fixture's own baseline commit already carries a row for `%s` — "+
			"the arm's premise (no row is committed yet) does not hold. Fixture bug, not a finding.", g)
	}

	// Now dirty the working tree exactly the way `24CONF-P2` measured it: a TRACKED file (OPEN-FINDINGS.md,
	// already in HEAD) gets a new row for `g`, on disk only — never `git add`ed, never committed.
	ledgerPath := filepath.Join(root, "OPEN-FINDINGS.md")
	disk, err := os.ReadFile(ledgerPath)
	if err != nil {
		t.Fatalf("G-CIT-k FAILED: reading the fixture ledger back: %v", err)
	}
	dirty := string(disk) + fmt.Sprintf("| %s | MED | `unit` | a row that exists on disk and NOWHERE in git history | OPEN |\n", g)
	if err := os.WriteFile(ledgerPath, []byte(dirty), 0o644); err != nil {
		t.Fatalf("G-CIT-k FAILED: dirtying the fixture ledger: %v", err)
	}

	code, out := runCensus(t, root)

	mustExit(t, code, 1, out,
		"THE MEASURED DEFECT, REPRODUCED. `git show HEAD:OPEN-FINDINGS.md` — checked above, independently of\n"+
			"the census — carries no row for the cited id. A `git commit` landing right now (nothing was staged\n"+
			"for this edit) would produce a checkout with the SAME citation still UNROUTED. The census answered\n"+
			"for the disk it happened to be pointed at, not for the commit its exit code is gating — exactly\n"+
			"`24CONF-P2`'s measured gap: `violations=0` true of the tree at that instant, false of a clean\n"+
			"checkout of the commit it had just certified.")
	mustHave(t, out, violation{"UNROUTED", g, "REPORT-unit-builder.md", 2},
		"the citation of the not-yet-committed id must still be reported — the commit-time check exists to\n"+
			"catch exactly this, and a census that goes quiet here is worse than one that never ran.")
	for _, v := range parseViolations(out) {
		if v.id == resolved {
			t.Fatalf("G-CIT-k FAILED: the control id `%s`, which HAS a committed row, is reported as `%s`.\n"+
				"This arm is not licensed to fail everything — only the id whose only row is uncommitted disk\n"+
				"state.\n\ncensus output:\n%s", resolved, v.class, out)
		}
	}
}

// ---------------------------------------------------------------------------------------------------
// G-CIT-l — the CITING side of the same commit-time property `G-CIT-k` froze for the LEDGER side —
// added post-acceptance, `24CONF-P11`. `G-CIT-k` made the census's ledger read git-aware; the walk that
// discovers which files to scan for citations, three lines later in `scripts/citations.sh`, is still a
// plain `find "${root}" ...` over the disk, with no notion of HEAD, the index, or what a `git commit`
// landing right now would actually contain. `24CONF-P2`'s own property was stated for the whole census,
// not just the ledger half.
//
// THREE STATES, MEASURED LIVE (prover pass 181, `AUDIT-FINDINGS-2026-09-20-PROVER181.md`) and fixtured
// here exactly as that row names them — a mutant that only fixes one direction passes a corpus that only
// ever exercises the other:
//
//   - committed+clean (CONTROL): an ordinary citation in a file already in HEAD. Must keep working — a
//     fix that reroutes the walk through git must not stop seeing what git itself would call committed.
//   - untracked-only (DIRECTION A, false positive, MED — measured live: a scratch file under `build/`
//     with an id-shaped token, never `git add`ed, flips `violations=0` to `violations=1` for an id that
//     is not part of any commit about to land). The census must not gate a commit on a file `git commit`
//     (with no `-a`, no explicit add) would not even touch.
//   - staged-then-reverted-on-disk (DIRECTION B, false negative, HIGH — the one this census exists to
//     prevent, structurally certain but not separately execute-tested by the prover this pass): a file
//     is `git add`ed with an undeclared citation, then the WORKING-TREE copy is overwritten to remove
//     that citation, with no re-`git add`. The INDEX — what `git commit` would actually land — still
//     carries the citation; the disk does not. A disk-only walk goes quiet on exactly the case the
//     commit-time check was built to catch.
//
// Does not mandate a mechanism, same disclosure `G-CIT-k`'s own CONTRACT entry carries: the fix could
// drive the walk from `git ls-files` (tracked + staged paths) and read staged content via `git show
// :<path>` into scratch copies, falling back to the current disk walk when `${root}` is not a git work
// tree (every constructed fixture in every OTHER arm in this file, none of which call `gitCommitAll`) —
// the same fallback shape `G-CIT-k`'s own fix already uses for the ledger reads.
// ---------------------------------------------------------------------------------------------------

func TestGCITl_TheCitingWalkMustTrackTheIndexNotTheDisk(t *testing.T) {
	t.Run("control_committed_clean_keeps_working", func(t *testing.T) {
		g := ghostID(110)
		resolved := ghostID(111)

		f := newFixture(t)
		f.give(resolved)
		f.add("REPORT-committed-control.md", "an ordinary undeclared citation of `"+g+"`, no row anywhere\n"+
			"and a resolving citation of `"+resolved+"` right beside it\n")
		root := f.write()
		gitCommitAll(t, root, "baseline: everything here is committed and clean")

		code, out := runCensus(t, root)

		mustExit(t, code, 1, out,
			"the control must still fail EXACTLY as it always has — an undeclared citation of an id with no\n"+
				"row, sitting in a file already in HEAD, is not touched by anything this arm is about.")
		mustHave(t, out, violation{"UNROUTED", g, "REPORT-committed-control.md", 1},
			"a fix that routes the citing walk through git must not stop seeing files git itself calls\n"+
				"committed — that would trade one blind spot for a much bigger one.")
		for _, v := range parseViolations(out) {
			if v.id == resolved {
				t.Fatalf("G-CIT-l FAILED: the control id `%s`, which HAS a committed row, is reported as `%s`.\n\ncensus output:\n%s",
					resolved, v.class, out)
			}
		}
	})

	t.Run("direction_a_untracked_scratch_file_is_not_a_violation", func(t *testing.T) {
		g := ghostID(112)
		resolved := ghostID(113)

		f := newFixture(t)
		f.give(resolved)
		f.add("REPORT-tracked-control.md", "a resolving citation of `"+resolved+"` in a committed file\n")
		root := f.write()
		gitCommitAll(t, root, "baseline: one committed, resolving citation")

		// Exactly the live repro from `24CONF-P11`: a scratch file under `build/`, written to disk,
		// NEVER `git add`ed. `git status` on this tree would call it untracked; a plain `git commit`
		// right now would not include one byte of it.
		scratch := filepath.Join(root, "build", "prover-tmp", "PROVER-CITSCAN-PROBE.md")
		if err := os.MkdirAll(filepath.Dir(scratch), 0o755); err != nil {
			t.Fatalf("G-CIT-l FAILED: building the fixture's untracked scratch file: %v", err)
		}
		if err := os.WriteFile(scratch, []byte("a stray note mentioning `"+g+"`, no row, never staged\n"), 0o644); err != nil {
			t.Fatalf("G-CIT-l FAILED: writing the fixture's untracked scratch file: %v", err)
		}

		// Ground truth, from git itself, not assumed: this path really is untracked.
		status := exec.Command("git", "status", "--porcelain", "--", "build/prover-tmp/PROVER-CITSCAN-PROBE.md")
		status.Dir = root
		out, err := status.CombinedOutput()
		if err != nil {
			t.Fatalf("G-CIT-l FAILED: could not check the fixture's own git status: %v\n%s", err, out)
		}
		if !strings.HasPrefix(strings.TrimSpace(string(out)), "??") {
			t.Fatalf("G-CIT-l FAILED: the fixture's scratch file is not untracked (`git status` said %q) — "+
				"the arm's premise does not hold. Fixture bug, not a finding.", string(out))
		}

		code, out2 := runCensus(t, root)

		mustExit(t, code, 0, out2,
			"THE MEASURED DEFECT, REPRODUCED (`24CONF-P11` direction A). A file `git commit` (no `-a`, no\n"+
				"explicit add) would not touch at all must not be able to block that same commit. The walk read\n"+
				"the disk it happened to be pointed at, not the tree the commit is about to produce.")
		mustNotHaveAt(t, out2, "build/prover-tmp/PROVER-CITSCAN-PROBE.md", 1,
			"an id-shaped token in a file that is not staged and not tracked is not a citation about to land\n"+
				"anywhere — gating an unrelated commit on it is exactly the false-positive direction A measured\n"+
				"live on the real repo (`build/sweep.out` and six siblings, already resolving only by luck).")
		for _, v := range parseViolations(out2) {
			if v.id == resolved {
				t.Fatalf("G-CIT-l FAILED: the control id `%s`, which HAS a committed row, is reported as `%s`.\n\ncensus output:\n%s",
					resolved, v.class, out2)
			}
		}
	})

	t.Run("direction_b_staged_citation_survives_a_disk_revert", func(t *testing.T) {
		g := ghostID(114)
		resolved := ghostID(115)

		f := newFixture(t)
		f.give(resolved)
		f.add("REPORT-tracked-control.md", "a resolving citation of `"+resolved+"` in a committed file\n")
		root := f.write()
		gitCommitAll(t, root, "baseline: one committed, resolving citation")

		// Stage a NEW file whose committed-if-you-ran-`git commit`-right-now content carries an
		// undeclared citation.
		newPath := filepath.Join(root, "REPORT-about-to-land.md")
		staged := "an undeclared citation of `" + g + "`, about to be committed, no row anywhere\n"
		if err := os.WriteFile(newPath, []byte(staged), 0o644); err != nil {
			t.Fatalf("G-CIT-l FAILED: writing the fixture's new file: %v", err)
		}
		add := exec.Command("git", "add", "REPORT-about-to-land.md")
		add.Dir = root
		if out, err := add.CombinedOutput(); err != nil {
			t.Fatalf("G-CIT-l FAILED: `git add` on the fixture: %v\n%s", err, out)
		}

		// Now revert the WORKING-TREE copy only — no re-`git add` — so disk and index diverge exactly
		// as `24CONF-P11` names it: "a citation staged-to-commit but reverted on disk before the hook
		// fires."
		reverted := "nothing citeable here — the citation above was removed from disk, not from the index\n"
		if err := os.WriteFile(newPath, []byte(reverted), 0o644); err != nil {
			t.Fatalf("G-CIT-l FAILED: reverting the fixture's file on disk: %v", err)
		}

		// Ground truth, from git itself, not assumed: the INDEX (what `git commit` would produce) still
		// carries the citation; the working tree does not.
		showIndex := exec.Command("git", "show", ":REPORT-about-to-land.md")
		showIndex.Dir = root
		indexContent, err := showIndex.CombinedOutput()
		if err != nil {
			t.Fatalf("G-CIT-l FAILED: could not read the fixture's own index: %v\n%s", err, indexContent)
		}
		if !strings.Contains(string(indexContent), g) {
			t.Fatalf("G-CIT-l FAILED: the fixture's own index copy does not carry `%s` — the arm's premise\n"+
				"(the citation is staged, only the disk was reverted) does not hold. Fixture bug, not a finding.", g)
		}
		disk, err := os.ReadFile(newPath)
		if err != nil {
			t.Fatalf("G-CIT-l FAILED: reading the fixture's disk copy back: %v", err)
		}
		if strings.Contains(string(disk), g) {
			t.Fatalf("G-CIT-l FAILED: the fixture's own disk copy still carries `%s` — the revert did not take.\n"+
				"Fixture bug, not a finding.", g)
		}

		code, out := runCensus(t, root)

		mustExit(t, code, 1, out,
			"THE MEASURED DEFECT, REPRODUCED (`24CONF-P11` direction B — the one this census exists to\n"+
				"prevent). A `git commit` landing right now would produce a checkout carrying the undeclared\n"+
				"citation of `"+g+"`. A walk that reads the disk it happens to be pointed at, instead of the\n"+
				"index a commit would actually produce, goes silent on exactly this — an unrouted citation\n"+
				"ships with nothing to stop it.")
		mustHave(t, out, violation{"UNROUTED", g, "REPORT-about-to-land.md", 1},
			"the staged citation must be reported even though the WORKING-TREE copy no longer shows it — the\n"+
				"index is what a commit produces, and the census's exit code gates the commit, not the disk.")
		for _, v := range parseViolations(out) {
			if v.id == resolved {
				t.Fatalf("G-CIT-l FAILED: the control id `%s`, which HAS a committed row, is reported as `%s`.\n\ncensus output:\n%s",
					resolved, v.class, out)
			}
		}
	})
}
