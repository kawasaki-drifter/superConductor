//go:build gate

// G-CPB — A CITATION IS RECOGNISED BY ITS BYTES AND ITS NEIGHBOURS, NEVER BY ITS OFFSET IN THE LINE.
// THE BOUNDARY RULE MUST GIVE THE SAME ANSWER WHEN THE NEIGHBOUR IS ABSENT AS IT GIVES FOR EVERY OTHER
// NON-WORD NEIGHBOUR.
//
// Reviewer-authored 2026-08-15 (r135) against OPEN-FINDINGS `24TRIP-P21` (MED). Frozen contract:
// gates/citation-position/CONTRACT.md. This file does not restate it, it observes it.
//
// AUTHORING POSITION, BECAUSE THE UNIT UNDER EXAM ALREADY EXISTS. `scripts/citations.sh` was never opened.
// Every fact in the contract was obtained by driving the shipped census as a BLACK BOX over constructed
// trees whose answer was fixed first, and every arm here does the same: no arm names an internal, a line
// number, a function or a language, so a rewrite of the census in another tool passes or fails on the same
// terms. Two implementation facts reached me through the finding's own row (two line numbers and the phrase
// "hand-rolled word boundary") and are recorded in the contract's §0 so a later reader can check that
// nothing here depends on them.
//
// WHAT WENT WRONG, MEASURED IN THE TREE AT `8f28f99b`, NOT RECONSTRUCTED. The same undeclared citation,
// mid-line, reports UNROUTED with violations=1 and exit 1. At the first byte of its line the cited count
// DROPS BY ONE, violations=0, exit 0. One space of indentation flips it back. Swept: twelve non-word bytes
// before the id all admit, three word characters all refuse — correctly — and the ABSENCE of a byte refuses.
// Absence is being read as a word character on one side and as nothing at all on the other.
//
// WHY THE ACCEPTED UNIT'S TWELVE ARMS COULD NOT SEE IT, AND WHY THIS IS A SEPARATE UNIT. `G-CIT`'s contract
// forbids writing a literal id-shaped token anywhere in that unit — correctly: it lives inside the census's
// own scan window, so a literal would be a REAL citation and the gate would red a sibling by existing. But
// that made every fixture id an assembled Go string, and every citation line therefore acquired a prose
// lead-in. Not one cited id in any of the twelve arms sits at column 1, INCLUDING `G-CIT-g`, the arm
// authored to vary the grammar across nine admit forms and five near-misses. The rule that stops the gate
// citing itself is the same rule that guaranteed no arm tested the first column. THE TWO CONSTRAINTS ARE
// COMPATIBLE AND NOTHING BUT HABIT MADE THEM LOOK OTHERWISE: build the line by concatenation with the
// assembled id FIRST, and the written line begins with the id while the source holds no literal. That
// technique is frozen in the contract's §2, and it is the whole reason this position is now reachable.
//
// THE RULE THIS FILE OBEYS is the corrected one: no literal id-shaped token THAT HAS NO LEDGER ROW. The ids
// named in prose below all have rows; every fixture id is assembled at run time and has none.
package citationposition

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
		t.Fatalf("G-CPB: cannot resolve the working directory: %v", err)
	}
	return filepath.Clean(filepath.Join(wd, "..", ".."))
}

// ledgerID and ghostID assemble id-shaped tokens at run time. See the file header. A ledgerID gets a row in
// the fixture ledger and therefore resolves; a ghostID never does, so every verdict about it is the census's
// own and not an accident of the fixture.
func ledgerID(n int) string { return fmt.Sprintf("24FIX"+"-P%d", n) }
func ghostID(n int) string  { return fmt.Sprintf("24POS"+"-P%d", n) }

// ---------------------------------------------------------------------------------------------------
// The fixture tree. Every arm drives the REAL census over a CONSTRUCTED tree whose answer is known before
// the census runs — pass 154's law and its converse: a census graded on a tree that happens to be clean is
// graded on nothing.
//
// The background file supplies 25 RESOLVING citations so the census's cited-id floor is cleared without
// contributing one violation, which is what makes each arm's verdict attributable to that arm's own file.
// EVERY BACKGROUND CITATION IS MID-LINE ON PURPOSE: the background must not depend on the axis under test,
// or a red arm could be the background failing rather than the fixture.
// ---------------------------------------------------------------------------------------------------

type fixture struct {
	t     *testing.T
	root  string
	rows  []string
	order []string
	files map[string]string
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	f := newBareFixture(t)
	var b strings.Builder
	b.WriteString("# a report inside the fixture tree\n")
	for i := 1; i <= 25; i++ {
		fmt.Fprintf(&b, "Ordinary prose citing `%s`, which resolves to a row.\n", ledgerID(i))
	}
	f.add("REPORT-fixture-background.md", b.String())
	return f
}

// newBareFixture has a ledger and no citations at all. It exists for G-CPB-f, which measures what the
// census's own anti-vacuity floor can SEE, and therefore may not be handed 25 sites it can already see.
func newBareFixture(t *testing.T) *fixture {
	t.Helper()
	f := &fixture{t: t, root: t.TempDir(), files: map[string]string{}}
	for i := 1; i <= 60; i++ {
		f.rows = append(f.rows, ledgerID(i))
	}
	return f
}

func (f *fixture) add(rel, content string) *fixture {
	if _, dup := f.files[rel]; !dup {
		f.order = append(f.order, rel)
	}
	f.files[rel] = content
	return f
}

func (f *fixture) write() string {
	f.t.Helper()
	var b strings.Builder
	b.WriteString("# OPEN FINDINGS — fixture ledger\n\n| ID | Sev | Unit | Finding | Status |\n|---|---|---|---|---|\n")
	for _, id := range f.rows {
		fmt.Fprintf(&b, "| %s | MED | `unit` | a fixture row body | OPEN |\n", id)
	}
	f.mustWrite("OPEN-FINDINGS.md", b.String())
	for _, rel := range f.order {
		f.mustWrite(rel, f.files[rel])
	}
	return f.root
}

func (f *fixture) mustWrite(rel, content string) {
	f.t.Helper()
	p := filepath.Join(f.root, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		f.t.Fatalf("G-CPB: building the fixture: %v", err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		f.t.Fatalf("G-CPB: building the fixture: %v", err)
	}
}

// declLine is the declaration form frozen in gates/citation-routing/CONTRACT.md §2. It is assembled, never
// literal, for the same reason every fixture id is.
func declLine(id string) string {
	return "PROSPECTIVE: `" + id + "` — the head-set enumeration ceiling, not yet filed as a row\n"
}

// ---------------------------------------------------------------------------------------------------
// Driving the census.
// ---------------------------------------------------------------------------------------------------

func censusPath(t *testing.T) string {
	t.Helper()
	script := filepath.Join(repoRoot(t), "scripts", "citations.sh")
	if _, err := os.Stat(script); err != nil {
		t.Fatalf("G-CPB FAILED: `%s` does not exist. This unit adds one axis to the census frozen in\n"+
			"gates/citation-routing/CONTRACT.md §3 and cannot observe anything without it.", script)
	}
	return script
}

type answer struct {
	code       int
	out        string
	summaries  int
	s          summary
	violations []violation
}

type summary struct{ cited, resolving, declared, violations int }

type violation struct {
	class, id, path string
	line            int
}

var summaryRe = regexp.MustCompile(`(?m)^CENSUS: cited=(\d+) resolving=(\d+) declared=(\d+) violations=(\d+)[ \t]*$`)

var violationRe = regexp.MustCompile(`(?m)^(UNROUTED|COLLIDES|MALFORMED) (\S+) (\S+):(\d+)[ \t]*$`)

func runCensus(t *testing.T, fixtureRoot string) answer {
	t.Helper()
	cmd := exec.Command("sh", censusPath(t), "--check", "--root", fixtureRoot)
	cmd.Dir = repoRoot(t)
	raw, err := cmd.CombinedOutput()
	a := answer{out: string(raw)}
	if err != nil {
		ee, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatalf("G-CPB FAILED: could not run the census: %v\noutput:\n%s", err, raw)
		}
		a.code = ee.ExitCode()
	}
	n := func(s string) int { v, _ := strconv.Atoi(s); return v }
	ms := summaryRe.FindAllStringSubmatch(a.out, -1)
	a.summaries = len(ms)
	if len(ms) == 1 {
		a.s = summary{n(ms[0][1]), n(ms[0][2]), n(ms[0][3]), n(ms[0][4])}
	}
	for _, m := range violationRe.FindAllStringSubmatch(a.out, -1) {
		a.violations = append(a.violations, violation{m[1], m[2], m[3], n(m[4])})
	}
	return a
}

// mustAnswer requires the census to have produced exactly one readable answer. A census whose own verdict
// cannot be read mechanically is a report, and reports are not evidence.
func (a answer) mustAnswer(t *testing.T, why string) summary {
	t.Helper()
	if a.code == 2 || a.summaries != 1 {
		t.Fatalf("G-CPB FAILED: the census did not answer — exit %d with %d summary line(s). %s\n\ncensus output:\n%s",
			a.code, a.summaries, why, a.out)
	}
	return a.s
}

func (a answer) has(want violation) bool {
	for _, v := range a.violations {
		if v == want {
			return true
		}
	}
	return false
}

func (a answer) mustHave(t *testing.T, want violation, why string) {
	t.Helper()
	if !a.has(want) {
		t.Fatalf("G-CPB FAILED: expected the violation line\n  %s %s %s:%d\nand it is not there. %s\n\ncensus output:\n%s",
			want.class, want.id, want.path, want.line, why, a.out)
	}
}

func (a answer) mustNotMentionAt(t *testing.T, path string, line int, why string) {
	t.Helper()
	for _, v := range a.violations {
		if v.path == path && v.line == line {
			t.Fatalf("G-CPB FAILED: %s:%d is reported as `%s %s` and must not be. %s\n\ncensus output:\n%s",
				path, line, v.class, v.id, why, a.out)
		}
	}
}

func (a answer) mustNotMention(t *testing.T, id, why string) {
	t.Helper()
	if strings.Contains(a.out, id) {
		t.Fatalf("G-CPB FAILED: the census names `%s` in its output and must not. %s\n\ncensus output:\n%s", id, why, a.out)
	}
}

func (a answer) mustExit(t *testing.T, want int, why string) {
	t.Helper()
	if a.code != want {
		t.Fatalf("G-CPB FAILED: the census exited %d, want %d. %s\n\ncensus output:\n%s", a.code, want, why, a.out)
	}
}

// ---------------------------------------------------------------------------------------------------
// G-CPB-a — THE ANSWER IS INVARIANT UNDER THE CITATION'S OFFSET IN ITS LINE.
//
// The most general form of the property, and the one that catches a census which sees the site but counts
// it differently: not "is it a violation" but the WHOLE answer — class, id, path, line, and all four
// counts. The four trees below differ in nothing else. The citation is on line 2 in every one of them, so
// the reported line number is part of what must be invariant.
// ---------------------------------------------------------------------------------------------------

func TestGCPBa_TheVerdictDoesNotDependOnTheCitationsOffset(t *testing.T) {
	g := ghostID(1)
	offsets := []struct{ label, line2 string }{
		{"at the first byte of the line", g + " is carried forward here as an undeclared citation.\n"},
		{"indented one space", " " + g + " is carried forward here as an undeclared citation.\n"},
		{"after prose", "carried forward from " + g + " as an undeclared citation.\n"},
		{"ending the line", "carried forward as an undeclared citation of " + g + "\n"},
	}

	type got struct {
		label string
		a     answer
	}
	var results []got
	for _, o := range offsets {
		f := newFixture(t)
		f.add("REPORT-unit-builder.md", "a first line of ordinary prose\n"+o.line2+"a third line of ordinary prose\n")
		results = append(results, got{o.label, runCensus(t, f.write())})
	}

	base := results[0]
	for _, r := range results[1:] {
		sameExit := r.a.code == base.a.code
		sameSummary := r.a.s == base.a.s
		sameSites := len(r.a.violations) == len(base.a.violations)
		if sameSites {
			for _, v := range base.a.violations {
				if !r.a.has(v) {
					sameSites = false
					break
				}
			}
		}
		if sameExit && sameSummary && sameSites {
			continue
		}
		t.Fatalf("G-CPB-a FAILED: the census gives two different answers for the SAME citation on the SAME\n"+
			"line of the SAME file, differing only in where in the line the id begins.\n\n"+
			"  %-32s exit=%d  cited=%d resolving=%d declared=%d violations=%d\n"+
			"  %-32s exit=%d  cited=%d resolving=%d declared=%d violations=%d\n\n"+
			"A citation is recognised by its bytes and its neighbours, never by its offset. Measured at\n"+
			"`8f28f99b`: at column 1 the cited count DROPS BY ONE and the violation disappears, and one space\n"+
			"of indentation flips it back — so the id an author happens to start a line with is invisible to\n"+
			"the mechanism built to route it, and 36 lines of this tree are written that way.\n"+
			"(OPEN-FINDINGS `24TRIP-P21`; gates/citation-position/CONTRACT.md §1.)\n\n"+
			"first census output:\n%s\nsecond census output:\n%s",
			base.label, base.a.code, base.a.s.cited, base.a.s.resolving, base.a.s.declared, base.a.s.violations,
			r.label, r.a.code, r.a.s.cited, r.a.s.resolving, r.a.s.declared, r.a.s.violations,
			base.a.out, r.a.out)
	}
}

// ---------------------------------------------------------------------------------------------------
// G-CPB-b — COLUMN 1 IS A SITE, BOTH DIRECTIONS.
//
// Invariance alone (G-CPB-a) is satisfied by a census uniformly blind at every offset, and a census that
// reported every column-1 token as a violation would satisfy the refuse half here and fail the admit half.
// Each half exists because the other is passable by a defect.
// ---------------------------------------------------------------------------------------------------

func TestGCPBb_AColumnOneCitationIsASite(t *testing.T) {
	const path = "REPORT-unit-builder.md"

	t.Run("undeclared at the first byte of a line is refused, at its own line", func(t *testing.T) {
		g := ghostID(2)
		f := newFixture(t)
		f.add(path, "a first line of ordinary prose\n"+g+" is carried forward here with no declaration.\n")
		a := runCensus(t, f.write())
		a.mustExit(t, 1, "An id with no ledger row, cited with no declaration, is `24LEDGER-P1` verbatim —\n"+
			"cited as though tracked, in no lane. Its offset in the line is not part of that question.")
		a.mustHave(t, violation{"UNROUTED", g, path, 2},
			"The SITE is the unit of the verdict, so the line number is part of the answer.")
	})

	t.Run("undeclared at the first byte of the FIRST line is refused", func(t *testing.T) {
		g := ghostID(3)
		f := newFixture(t)
		f.add(path, g+" is carried forward here with no declaration.\nsecond line of ordinary prose\n")
		a := runCensus(t, f.write())
		a.mustExit(t, 1, "The first byte of the first line is the extreme case of the same property, and it is\n"+
			"where a REPORT or a REVIEW naturally puts the id it is about.")
		a.mustHave(t, violation{"UNROUTED", g, path, 1}, "The site is line 1.")
	})

	t.Run("DECLARED at the first byte of the next line is admitted", func(t *testing.T) {
		g := ghostID(4)
		f := newFixture(t)
		f.add(path, declLine(g)+g+" is the covered citation, at the first byte of its line.\n")
		a := runCensus(t, f.write())
		a.mustExit(t, 0, "The declaration covers the same line and the line immediately following. A fix that\n"+
			"makes column 1 visible by reporting every column-1 token as a violation passes the two subtests\n"+
			"above and destroys the declaration window — which is the cheapest green available here.")
		s := a.mustAnswer(t, "A declared citation must still be counted.")
		if s.declared < 1 {
			t.Fatalf("G-CPB-b FAILED: exit 0 with declared=%d. Exit 0 with nothing declared means the\n"+
				"declaration was never READ and the citation was admitted for some other reason — at HEAD,\n"+
				"because it was never seen at all. That is the census reporting success over an observation\n"+
				"it did not make.\n\ncensus output:\n%s", s.declared, a.out)
		}
		a.mustNotMentionAt(t, path, 2, "The citation on line 2 is covered by the declaration on line 1.")
	})
}

// ---------------------------------------------------------------------------------------------------
// G-CPB-c — THE LEADING BOUNDARY IS ONE RULE, AND AN ABSENT NEIGHBOUR IS NOT A WORD CHARACTER.
//
// Both columns of the 2×2 {neighbour class} × {admit, refuse}. The refuse column is what stops the cheapest
// green — deleting the boundary check — which is a real defect someone could ship: it would make every
// version string and every date a citation. The admit column's last row is the one cell that is wrong.
// ---------------------------------------------------------------------------------------------------

func TestGCPBc_TheLeadingBoundaryIsOneRule(t *testing.T) {
	const path = "REPORT-unit-builder.md"

	// The byte immediately before the id. "" is the case the finding is about: the id is the first byte of
	// the line, so there is no byte before it at all.
	admit := []struct{ label, prefix string }{
		{"nothing at all — the first byte of the line", ""},
		{"a space", "see "},
		{"a tab", "\t"},
		{"a backtick", "`"},
		{"an opening parenthesis", "see ("},
		{"a double quote", "see \""},
		{"a comma", "see,"},
		{"a slash", "//"},
		{"a colon", "see:"},
		{"an asterisk", "**"},
		{"a blockquote marker", ">"},
		{"an ASCII hyphen", "-"},
		{"a pipe", "|"},
	}
	for i, c := range admit {
		t.Run("ADMIT — preceded by "+c.label, func(t *testing.T) {
			g := ghostID(10 + i)
			f := newFixture(t)
			f.add(path, "a first line of ordinary prose\n"+c.prefix+g+" here in a sentence.\n")
			a := runCensus(t, f.write())
			a.mustExit(t, 1, "None of these bytes is a word character, so none of them joins the id to a longer\n"+
				"word, so in every one of these lines the token IS a citation. The absence of a byte is the\n"+
				"same answer as a space — it is not a third answer, and it is the only one of the thirteen\n"+
				"that the census got wrong at `8f28f99b`.")
			a.mustHave(t, violation{"UNROUTED", g, path, 2},
				"The citation is on line 2 in every case in this table; only the byte before it changes.")
		})
	}

	refuse := []struct{ label, prefix string }{
		{"a letter", "X"},
		{"a digit", "9"},
		{"an underscore", "_"},
	}
	for i, c := range refuse {
		t.Run("REFUSE — preceded by "+c.label, func(t *testing.T) {
			g := ghostID(30 + i)
			f := newFixture(t)
			f.add(path, "a first line of ordinary prose\n"+c.prefix+g+" here in a sentence.\n")
			a := runCensus(t, f.write())
			a.mustExit(t, 0, "An id-shaped token welded to a longer word is not a citation of anything. Without\n"+
				"this half, the whole property is bought by DELETING the boundary check — which is a defect\n"+
				"someone could ship and which every version string and date in the tree would trip.")
			a.mustNotMention(t, g, "The token is part of a longer word; the census must not report it.")
		})
	}
}

// ---------------------------------------------------------------------------------------------------
// G-CPB-d — THE TRAILING BOUNDARY IS ONE RULE, AND THE END OF A LINE IS NOT A WORD CHARACTER.
//
// This arm is GREEN at HEAD and that is the point of writing it: the finding measured that the whole
// accepted `G-CIT` gate stays `ok` with this half of the check DELETED, so it holds today by accident and
// by nothing that observes it. §5's mutants 2 and 4 are what make this arm evidence.
//
// NOTE, measured rather than assumed: a SINGLE trailing uppercase letter is part of the frozen id shape, so
// `<id>A` is a longer id and not a boundary case. The refuse rows below are two letters, a lowercase
// letter, and an underscore — none of which can be read as an id.
// ---------------------------------------------------------------------------------------------------

func TestGCPBd_TheTrailingBoundaryIsOneRule(t *testing.T) {
	const path = "REPORT-unit-builder.md"

	admit := []struct{ label, prefix, suffix, tail string }{
		{"a space", "see ", " here in a sentence.", ""},
		{"a backtick", "see `", "` here in a sentence.", ""},
		{"a full stop", "see ", ". More prose.", ""},
		{"a comma", "see ", ", more prose.", ""},
		{"a closing parenthesis", "see (", ") more prose.", ""},
		{"a slash", "see ", "/more prose.", ""},
		{"a colon", "see ", ": more prose.", ""},
		{"a pipe", "see |", "| more prose.", ""},
		{"nothing at all — the end of the line", "see ", "", "a third line of ordinary prose\n"},
	}
	for i, c := range admit {
		t.Run("ADMIT — followed by "+c.label, func(t *testing.T) {
			g := ghostID(50 + i)
			f := newFixture(t)
			f.add(path, "a first line of ordinary prose\n"+c.prefix+g+c.suffix+"\n"+c.tail)
			a := runCensus(t, f.write())
			a.mustExit(t, 1, "None of these bytes is a word character, and the END of a line is not one either.")
			a.mustHave(t, violation{"UNROUTED", g, path, 2}, "The citation is on line 2 in every case in this table.")
		})
	}

	t.Run("ADMIT — followed by nothing at all: the last byte of a file with no final newline", func(t *testing.T) {
		g := ghostID(70)
		f := newFixture(t)
		f.add(path, "a first line of ordinary prose\ncarried forward from "+g)
		a := runCensus(t, f.write())
		a.mustExit(t, 1, "A file whose last line has no terminating newline is an ordinary file. A reader that\n"+
			"drops its last line loses a citation silently, which is the same class of blindness one byte over.")
		a.mustHave(t, violation{"UNROUTED", g, path, 2}, "The last line is line 2, newline or no newline.")
	})

	refuse := []struct{ label, suffix string }{
		{"two letters", "ZZ"},
		{"a lowercase letter", "z"},
		{"an underscore", "_"},
	}
	for i, c := range refuse {
		t.Run("REFUSE — followed by "+c.label, func(t *testing.T) {
			g := ghostID(80 + i)
			f := newFixture(t)
			f.add(path, "a first line of ordinary prose\ncarried forward from "+g+c.suffix+" in a sentence.\n")
			a := runCensus(t, f.write())
			a.mustExit(t, 0, "An id-shaped token welded to a longer word on the RIGHT is not a citation either.")
			a.mustNotMention(t, g, "The token is part of a longer word; the census must not report it.")
		})
	}
}

// ---------------------------------------------------------------------------------------------------
// G-CPB-e — THE COMPOSITE, BOTH WAYS ROUND.
//
// `G-CIT-e`'s own scenario — a declaration covers ONE SITE, and a second, undeclared citation of the same
// id later in the same file is a violation at its own line — with the second citation at column 1. RUN at
// `8f28f99b`: census violations=0 EXIT 0. The other half of the composite — `G0.9` ok over the same tree —
// is the PROVER's measurement and not mine, because `G0.9` resolves its root from its own working directory
// and cannot be pointed at a constructed tree; it is derivable from `G0.9`'s declaration reader, which its
// own comment says resolves at FILE granularity. A derivation is not a run and is labelled, not blended.
// Together: the per-site scope that is this mechanism's entire added value over `G0.9` is unenforced at
// that position.
//
// The second subtest is the mirror and is GREEN at HEAD: it is here so that both positions play both roles,
// and so that a fix which merely swaps which offset is visible cannot pass.
// ---------------------------------------------------------------------------------------------------

func TestGCPBe_ThePerSiteScopeHoldsAtColumnOne(t *testing.T) {
	const path = "REPORT-unit-builder.md"

	t.Run("the SECOND, undeclared citation is at column 1", func(t *testing.T) {
		g := ghostID(90)
		f := newFixture(t)
		f.add(path, declLine(g)+
			"carried forward from "+g+" as the covered citation.\n"+
			"a line of ordinary prose between them.\n"+
			g+" is cited again here, with no declaration of its own.\n")
		a := runCensus(t, f.write())
		a.mustExit(t, 1, "A declaration is one person having looked at one sentence; it is not a licence attached\n"+
			"to a file. That is the whole of what this census adds over `G0.9`, which licenses per FILE — and\n"+
			"at HEAD the census is green over this exact tree, so at this position it adds nothing.")
		a.mustHave(t, violation{"UNROUTED", g, path, 4},
			"The uncovered site is line 4, and it is at the first byte of its line.")
		a.mustNotMentionAt(t, path, 2, "Line 2 IS covered by the declaration on line 1 and must not be reported.")
	})

	t.Run("the COVERED citation is at column 1 and the undeclared one is not", func(t *testing.T) {
		g := ghostID(91)
		f := newFixture(t)
		f.add(path, declLine(g)+
			g+" is the covered citation, at the first byte of its line.\n"+
			"a line of ordinary prose between them.\n"+
			"carried forward from "+g+" again, with no declaration of its own.\n")
		a := runCensus(t, f.write())
		a.mustExit(t, 1, "The mirror of the subtest above: a fix that merely moves which offset is visible fails here.")
		a.mustHave(t, violation{"UNROUTED", g, path, 4}, "The uncovered site is line 4.")
		a.mustNotMentionAt(t, path, 2, "Line 2 is covered by the declaration on line 1, at column 1 or anywhere else.")
	})
}

// ---------------------------------------------------------------------------------------------------
// G-CPB-f — THE ANTI-VACUITY FLOOR COUNTS COLUMN 1 TOO.
//
// The census refuses to answer below 20 distinct cited ids, because an empty input set reports success
// forever. A position the extractor cannot see does not reach that floor either. MEASURED at `8f28f99b`: a
// tree citing 20 distinct ids, every one at column 1, produces
//
//	CENSUS: CANNOT ANSWER — only 0 distinct finding id(s) cited anywhere under this root, floor 20
//
// and one leading space on each of those lines produces cited=20, exit 0. The mechanism built to stop a
// census reporting success over nothing is itself blinded by the offset.
//
// A floor is a distance, so it is tested AT the boundary in the ADMITTING direction. The 19 control is
// green at HEAD for the wrong reason — at HEAD every column-1 tree is below the floor — and is written as a
// pair with the 20 case for exactly that reason: it is the half that stops the fix being "delete the floor".
// ---------------------------------------------------------------------------------------------------

func TestGCPBf_TheCitedIdFloorSeesColumnOne(t *testing.T) {
	const path = "REPORT-unit-builder.md"

	build := func(t *testing.T, n int) answer {
		t.Helper()
		f := newBareFixture(t)
		var b strings.Builder
		b.WriteString("# every citation in this tree begins at the first byte of its line\n")
		for i := 1; i <= n; i++ {
			b.WriteString(ledgerID(i) + " resolves to a row and is cited at the first byte of this line.\n")
		}
		f.add(path, b.String())
		return runCensus(t, f.write())
	}

	t.Run("exactly 20 distinct ids, all at column 1, is enough to answer", func(t *testing.T) {
		a := build(t, 20)
		s := a.mustAnswer(t, "Twenty distinct ids are cited under this root and every one of them resolves.\n"+
			"A census that cannot see them reports CANNOT ANSWER over a tree that is fully routed — and the\n"+
			"same tree with one space of indentation on each line answers cited=20, exit 0.")
		if s.cited != 20 || s.resolving != 20 || s.violations != 0 {
			t.Fatalf("G-CPB-f FAILED: cited=%d resolving=%d violations=%d, want 20/20/0.\n"+
				"Every citation in this tree is at the first byte of its line and every one has a row.\n"+
				"(OPEN-FINDINGS `24TRIP-P21`; gates/citation-position/CONTRACT.md §1.)\n\ncensus output:\n%s",
				s.cited, s.resolving, s.violations, a.out)
		}
		a.mustExit(t, 0, "Twenty resolving citations and no violations is exit 0.")
	})

	t.Run("nineteen is below the floor and the census refuses rather than passing", func(t *testing.T) {
		a := build(t, 19)
		a.mustExit(t, 2, "Below its own floor the census may not report a verdict. This is the half that stops\n"+
			"the 20 case above being satisfied by deleting the floor.")
		if !strings.Contains(a.out, "CANNOT ANSWER") {
			t.Fatalf("G-CPB-f FAILED: exit 2 without saying CANNOT ANSWER. A refusal that does not name\n"+
				"itself is read as a crash.\n\ncensus output:\n%s", a.out)
		}
		if a.summaries != 0 {
			t.Fatalf("G-CPB-f FAILED: the census printed %d summary line(s) after refusing to answer.\n"+
				"A summary is the shape of an answer; printing one while refusing is how a refusal gets read\n"+
				"as a pass.\n\ncensus output:\n%s", a.summaries, a.out)
		}
	})
}
