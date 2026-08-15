//go:build gate

// G0.9 — a finding id cited anywhere in the tree must exist as a row in `OPEN-FINDINGS.md`.
//
// OPEN-FINDINGS 24LEDGER-P1 (HIGH). `24MUT-P3` and `24RUN-P3` were cited as "recorded" across four
// commits — in a commit message, in `scripts/mutants.sh`, in a `CONTRACT.md`, in the justfile, in two
// `REVIEW-*.md` and in `REPORT-COMPLETION.md` — and neither has a row in the ledger that routes lanes.
// Every id the PROVER filed has a row; neither id the REVIEWER self-recorded mid-round does. The
// routing worked in one direction only, and nothing observed it, because "recorded" was satisfied by
// writing the string somewhere.
//
// It is the 2026-07-23 META SEVERE recurring (`AUDIT-FINDINGS-2026-07-23-META.md`): the reopen channel
// had no receptacle and no reader, and eight findings sat untracked. The receptacle exists now and was
// simply not used — which is harder to see than its absence was, and is why it needs a gate rather than
// another paragraph of doctrine.
//
// The reach is not documentation hygiene. `24RUN-P3` is a live defect that LEAVES THE PRODUCT MUTATED:
// piping the mutant runner into `head` SIGPIPEs it mid-pass and `g-go-f-silent-brick`'s mutation — a
// dead guard model returning `Blocked:true` — stayed live in `services/guard/content.go`; only `git
// status` noticed, and the next `git commit -a` ships it. With no row it sits in no lane. Meanwhile
// `REPORT-COMPLETION.md` counts open defects from REVIEW prose rather than from the ledger, so the
// completion report and the ledger disagree about what is open.
//
// WHY THIS GATE DOES NOT SIMPLY GO RED. The two ids are still unrouted as this lands, and I cannot file
// their rows: `OPEN-FINDINGS.md` is the operator's, the reviewer does not write there, and rewriting
// the citations to dodge the check would be hiding the finding rather than routing it. The alternative
// — ship a permanently-red gate — has a MEASURED cost in this tree: `A04` and `A05` regressed silently
// for nine commits behind `gates/antipattern`'s standing A03 red, because a package that is always red
// hides everything else in it. So the known-unrouted ids are DECLARED, by name, with a lane, and the
// declaration is checked in BOTH directions: an id declared here that turns out to HAVE a row is red
// until the declaration is deleted. It cannot outlive its defect, and any id not on the list reds
// immediately. The list may only shrink; `maxKnown` is what makes growing it a deliberate, visible act.
package d0

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// ledgerFileNames is the CLOSED set of files this exam consults to answer "does finding id X have a row."
//
// OPEN-FINDINGS 24LEDGER-P3 (HIGH, prover pass 168, `AUDIT-FINDINGS-2026-08-15-PROVER168.md` §1). `4b2308487`
// split 155 settled rows out of `OPEN-FINDINGS.md` into a new `OPEN-FINDINGS-ARCHIVE.md`. This file's
// `ledgerRows`/`walkTextFiles` read exactly one hard-coded name, independently of `scripts/citations.sh`'s
// identical hard-code (`gates/citation-routing` G-CIT-j owns that half) — neither reader was told about the
// second file, so a row that MOVED read as a row that was DELETED: `violations=5807` over `cited=284`,
// measured live at `8b1ad83dc`. A row is a row regardless of which declared file currently holds it.
var ledgerFileNames = []string{"OPEN-FINDINGS.md", "OPEN-FINDINGS-ARCHIVE.md"}

// findingID is the shape the ledger actually uses: a two-digit year prefix, a subject, and a
// P/Q/F/M-numbered suffix — `24MUT-P3`, `23STORE-F1`, `24INTENT-Q1`, `23META-M1`.
//
// WHAT IT CANNOT SEE, stated rather than discovered later: the handful of older rows that do not fit
// (`23-F1`, `24SEC-1`, `24L23-UAT`, `24S6-EVAL`). Widening the pattern to catch them starts matching
// version strings and dates, and a check that cries wolf gets loosened until it is silent. Measured
// over the whole tree when this landed: 63 tokens matched, every one a real finding id, no false
// positives.
var findingID = regexp.MustCompile(`\b2[0-9][A-Z][A-Z0-9]{1,9}-(?:P|Q|F|M)[0-9]+[A-Z]?\b`)

// findingIDPattern is `findingID`'s body, reused below so the declaration reader and the citation scanner
// cannot drift into recognising two different id shapes. The `findingID` line above is left byte-identical
// on purpose: it is the anchor of this gate's negative-control table.
const findingIDPattern = `2[0-9][A-Z][A-Z0-9]{1,9}-(?:P|Q|F|M)[0-9]+[A-Z]?`

// prospectiveDecl reads the declaration form FROZEN at r133 in `gates/citation-routing/CONTRACT.md` §2:
// the literal token, the id (optionally backticked), a spaced em/en/ASCII dash, and a subject.
//
// WHY THIS GATE LEARNED A NEW WORD, recorded because amending a frozen gate requires a reason
// (`docs/03` §2, and the reason is in REVIEW-r133 and in gates/D0/CONTRACT.md's change log).
// OPEN-FINDINGS `24TRIP-P20`: this gate has two outcomes and no notion of time, and both remedies it
// prints below — file the row, fix the typo — were unavailable to the builder who named a successor
// finding. The tripwire failed with "unrecoverable-in-field. STOP" and THREE COMMITS LANDED ON IT; then a
// row of that number arrived about a different subject and the red went green BY COINCIDENCE, onto the
// wrong referent. Without this amendment the first declaration the builder writes reds this gate again, on
// the very commit that implements the fix — the disease, one turn later.
//
// THIS IS NOT THE CENSUS. `scripts/citations.sh` (gate-first, `gates/citation-routing`) is the artefact
// under exam and it resolves PER SITE. This reads the same form at FILE granularity and stays the exam's
// own INDEPENDENT control: an exam that reuses the implementation it grades certifies nothing. The two may
// therefore legitimately disagree in one direction only — the census is the stricter of the two — and any
// citation this gate admits that the census refuses is the census doing its job.
var prospectiveDecl = regexp.MustCompile("PROSPECTIVE:[ \t]*`?(" + findingIDPattern + ")`?[ \t]+[—–-][ \t]+(.*)$")

// A declaration's subject must be substantial in BOTH measures. A byte floor alone is satisfied by one long
// token; a word floor alone by four one-letter words. Frozen with the form.
const (
	declSubjectMinBytes = 24
	declSubjectMinWords = 4
)

func wellFormedSubject(s string) bool {
	s = strings.TrimSpace(s)
	return len(s) >= declSubjectMinBytes && len(strings.Fields(s)) >= declSubjectMinWords
}

// The ids known to be cited with no row, measured at this commit. THIS LIST MAY ONLY SHRINK (raising the
// `maxKnown` ceiling below is the one sanctioned exception, and only with a reason in gates/D0/CONTRACT.md).
//
// TWO SHAPES live here, and the difference is which END clears the entry:
//   - OWED-A-ROW (`24MUT-P3`, `24RUN-P3`): REVIEWER-cited, OPERATOR-lane — only Dave writes rows. The entry
//     disappears when its row is filed, and this gate reds the moment that happens, so the removal cannot be
//     forgotten.
//   - RESOLVES-TO-NOTHING (`23L24-P1` mis-citation; `24GROUND-P11` / `24REC-P20` hypothetical devices): NOT
//     owed a row — filing one is 24LEDGER-P1's escape-hatch trap. The entry is cleared at the CITATION SITE
//     (fix the typo / reword the hypothetical to prose), not by a row. This gate still reds if a row is ever
//     filed for one, which deters the trap. `23L24-P1` was already this shape on day one; r118 named it.
var knownUnrouted = map[string]string{
	"24MUT-P3": "reviewer-self-recorded 2026-07-29 (a027d83): tripwire teeth that are `.md` prose notes " +
		"`--apply-all` cannot run. Cited in justfile, gates/guard-output/CONTRACT.md, REVIEW-24RET-P1-P2-24TRIP-P5.md, " +
		"REPORT-COMPLETION.md. G0.8 now holds the marking honest; the ROW is still owed.",
	"24RUN-P3": "reviewer-self-recorded 2026-07-29 (9fd6185): an interrupted mutant pass LEAVES THE PRODUCT " +
		"MUTATED (SIGPIPE from piping the runner into `head`; the restore trap was written and WITHDRAWN because " +
		"it repaired nothing). Cited in scripts/mutants.sh (in apply_one and in snapshot_dirty — the " +
		"SYMBOL, not the line: H-r21-2), REVIEW-24RET-P1-P2-24TRIP-P5.md, " +
		"REPORT-COMPLETION.md. Live product defect, in no lane.",
	"23L24-P1": "a MIS-CITATION, found by this gate on its first run and not by the pass that filed 24LEDGER-P1: " +
		"the ledger row is `24L24-P1`. Cited in REVIEW-24L24-F1-accept.md (reviewer's, corrected there) and " +
		"REPORT-frontier-dry-post-L2.4-reverify.md (the builder's file — the reviewer does not edit it, so the " +
		"typo stands until the builder or the operator clears it). A citation that resolves to nothing is docs/04 #3.",
	"24GROUND-P11": "HYPOTHETICAL device, not a recorded finding (r118, OPEN-FINDINGS 24TRIP-P17). REVIEW-r105 and " +
		"gates/grounding-support-per-clause/CONTRACT.md coined it to name 'a 24GROUND-P11 one granularity finer that " +
		"a fresh reviewer must gate' — a self-disqualification device. Its axis is RETIRED by 24GROUND-Q1, so it is a " +
		"PERMANENTLY dangling ref (docs/04 #3). Also cited in REPORT-post-r117-builder.md — a builder file the reviewer " +
		"cannot edit — so it is NOT clearable at the reviewer's citation sites alone. NOT owed a row: do not file one " +
		"(24LEDGER-P1's escape-hatch trap); this gate still reds if a row is filed. Whether hypothetical ids should be " +
		"coinable in gate-parseable shape at all is the OPERATOR fork in 24TRIP-P17; this declaration is the interim " +
		"marking that lets the gate tell these two devices from a REAL unrouted finding until that fork is decided.",
	"24REC-P20": "HYPOTHETICAL device, not a recorded finding (r118, OPEN-FINDINGS 24TRIP-P17). REVIEW-r101 coined it " +
		"for 'a hypothetical 24REC-P20 next-state hole inside the same guard' — the same self-disqualification device, " +
		"also cited in REPORT-post-r117-builder.md (builder file, uneditable here). Same category and same OPERATOR " +
		"fork as 24GROUND-P11; NOT owed a row.",
}

// maxKnown may only go DOWN, with ONE sanctioned exception: raising it is a `gates/` diff and must carry
// its reason into gates/D0/CONTRACT.md's change log — which is exactly the visibility a silently-growing
// exemption list would not have. Raised 3->5 at r118 (24TRIP-P17): two hypothetical devices had to be
// declared to clear a RED that no reviewer-editable citation-site edit could reach — they are also cited in
// REPORT-post-r117-builder.md, a builder file the reviewer cannot touch. See the CONTRACT change log.
const maxKnown = 5

func TestG09_CitedFindingIdsHaveLedgerRows(t *testing.T) {
	root := repoRoot(t)

	if len(knownUnrouted) > maxKnown {
		t.Fatalf("G0.9 FAILED: %d declared-unrouted ids, ceiling %d.\n"+
			"The declaration list is for ids that were already unrouted when this gate landed. It is not a\n"+
			"place to put new ones — that is what the ledger is for.", len(knownUnrouted), maxKnown)
	}

	rows := ledgerRows(t, root)

	// --- Anti-vacuity, first: the row parser must actually be reading the ledger. ------------------
	if len(rows) < 50 {
		t.Fatalf("G0.9 FAILED: only %d row id(s) parsed out of %s.\n"+
			"The ledger carries far more. A parser that reads no rows would report every citation unrouted;\n"+
			"one that reads them wrongly would report none. Either way it is not observing.", len(rows), strings.Join(ledgerFileNames, ", "))
	}

	// --- The declaration must not outlive its defect. ----------------------------------------------
	for id, why := range knownUnrouted {
		if rows[id] {
			t.Fatalf("G0.9 FAILED: `%s` is declared as known-unrouted, and it HAS a row in %s now.\n\n"+
				"declared reason: %s\n\n"+
				"Delete it from knownUnrouted in this file. A one-directional honesty marking becomes a\n"+
				"permanent exemption, which is the thing this gate exists to stop.", id, strings.Join(ledgerFileNames, ", "), why)
		}
	}

	// --- Negative controls: the scanner sees a citation, and does not invent one. -------------------
	//
	// The synthetic id is ASSEMBLED, not written out. This gate scans the whole tree including its own
	// source, so a literal id-shaped token in a control fixture is — correctly — a citation with no row,
	// and the gate reds on itself. Measured on the first run. The alternative was to exempt this file
	// from the walk, and a check that does not apply to itself is how `gate/` (singular) happened.
	ghost := "24GHO" + "ST-P9"
	for _, c := range []struct {
		name, text string
		wantIDs    []string
	}{
		{"a citation in prose", "Recorded as " + ghost + " for the next round.", []string{ghost}},
		{"a citation in a comment", "# see OPEN-FINDINGS 23META-M1 and 24RUN-P2", []string{"23META-M1", "24RUN-P2"}},
		{"a date is not a finding", "MEASURED 2026-07-29 on this box, 2026-07-28 before it", nil},
		{"a version is not a finding", "go 1.26.4, module v2, sha 24abc-9", nil},
		{"a test name is not a finding", "TestG_L23e_ZeroizeCanaryScan and TestGGOb_MaxScreeningBlocksUnsafe", nil},
	} {
		got := findingID.FindAllString(c.text, -1)
		if strings.Join(got, ",") != strings.Join(c.wantIDs, ",") {
			t.Fatalf("G0.9 FAILED (negative control, %s): scanned %v, want %v.\n"+
				"A scanner that misses citations passes forever; one that matches dates and versions gets\n"+
				"loosened until it matches nothing.", c.name, got, c.wantIDs)
		}
	}

	// --- Negative controls for the DECLARATION reader (r133, 24TRIP-P20). ---------------------------
	//
	// Same discipline as the table above and for the same measured reason: the ids are ASSEMBLED, because a
	// literal well-formed declaration written here would be a REAL declaration in the standing corpus.
	//
	// The refusing cases are not decoration. If a bare marker declares, the escape hatch is one word and
	// (i) is satisfied by writing the string somewhere — which is the sentence `24LEDGER-P1` was filed
	// about. The full 2x2 over form and direction is `gates/citation-routing`'s G-CIT-g; these four are the
	// minimum that keep THIS reader from being vacuous in either direction.
	declGhost := "24DEC" + "L-P1"
	for _, c := range []struct {
		name, line string
		want       bool
	}{
		{"a well-formed declaration", "# PROSPECTIVE: " + declGhost + " — the head-set enumeration ceiling, not yet filed", true},
		{"a backticked id and an ASCII dash", "PROSPECTIVE: `" + declGhost + "` - the head-set enumeration ceiling, not filed", true},
		{"a bare marker is not a declaration", "PROSPECTIVE: " + declGhost, false},
		{"a subject of one long token is not a subject", "PROSPECTIVE: " + declGhost + " — aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", false},
	} {
		m := prospectiveDecl.FindStringSubmatch(c.line)
		got := m != nil && m[1] == declGhost && wellFormedSubject(m[2])
		if got != c.want {
			t.Fatalf("G0.9 FAILED (declaration control, %s): read it as declared=%v, want %v.\n"+
				"line: %s\nA reader that declares nothing leaves the builder with no remedy (24TRIP-P20); one that\n"+
				"declares anything makes the ledger optional.", c.name, got, c.want, c.line)
		}
	}

	// --- The tree. ---------------------------------------------------------------------------------
	declared := declaredProspective(t, root)
	cited := citedIDs(t, root)
	if len(cited) < 20 {
		t.Fatalf("G0.9 FAILED: only %d finding id(s) cited anywhere in the tree.\n"+
			"The REVIEW and REPORT files are full of them; the walk is not reaching the files it must read,\n"+
			"and an empty input set reports success forever.", len(cited))
	}

	// A DECLARED id and a ROW of that number MAY NOT COEXIST — 24TRIP-P20 (ii), and the reason the
	// declaration cannot become a permanent exemption. When the row arrives a PERSON must look and either
	// re-point the citation or drop the number; the tree refuses to let a NUMBER do it silently. This is
	// `knownUnrouted`'s "must not outlive its defect" rule above, relocated to where the citer can reach it.
	var collided []string
	for id, where := range declared {
		if rows[id] {
			collided = append(collided, "  `"+id+"` declared prospective in "+where+", and it HAS a row now")
		}
	}
	sort.Strings(collided)
	if len(collided) > 0 {
		t.Fatalf("G0.9 FAILED: %d prospectively-declared id(s) now have a row in %s:\n\n%s\n\n"+
			"A row filed later does NOT satisfy a prospective citation by number alone. The row may have been\n"+
			"filed by someone else about something else — that is exactly what happened to `24GROUND-P17`,\n"+
			"whose arrival greened this gate BY COINCIDENCE and left two citations pointing at the wrong\n"+
			"subject (OPEN-FINDINGS 24TRIP-P20).\n\n"+
			"THE REMEDY IS TO LOOK: re-point the citation at the row that is actually its subject, or drop the\n"+
			"number and describe the successor in prose. Then delete the declaration.",
			len(collided), strings.Join(ledgerFileNames, ", "), strings.Join(collided, "\n"))
	}

	var unrouted []string
	for id, where := range cited {
		if _, isDeclared := declared[id]; isDeclared {
			continue
		}
		if rows[id] {
			continue
		}
		if _, known := knownUnrouted[id]; known {
			continue
		}
		unrouted = append(unrouted, "  `"+id+"` cited in "+strings.Join(where, ", "))
	}
	sort.Strings(unrouted)
	if len(unrouted) > 0 {
		t.Fatalf("G0.9 FAILED: %d finding id(s) are cited in the tree with NO row in %s:\n\n%s\n\n"+
			"An id with no row is in no lane: no reviewer picks it up, no builder is blocked by it, and the\n"+
			"operator never adjudicates it. `24RUN-P3` is what that costs — a live defect that leaves the\n"+
			"product mutated, cited as 'recorded' in four commits and tracked by nothing.\n\n"+
			"THE REMEDY IS TO FILE THE ROW, not to delete the citation. Rewriting the sentence makes this\n"+
			"gate green and loses the finding, which is strictly worse than the state it is complaining\n"+
			"about (OPEN-FINDINGS 24LEDGER-P1). If the id is a typo for a real row, fix the typo.\n\n"+
			"AND A THIRD REMEDY, added r133 because its absence cost three commits on a red tripwire\n"+
			"(OPEN-FINDINGS 24TRIP-P20): if the id names a finding that does not exist YET — you are naming\n"+
			"your successor's finding rather than deferring a known ceiling silently, which is good practice —\n"+
			"DECLARE it at the citation site, in the form frozen in gates/citation-routing/CONTRACT.md §2:\n\n"+
			"    PROSPECTIVE: <the id> — <what the finding is, at least 24 bytes and 4 words>\n\n"+
			"on the citation's own line or the line immediately above it. The declaration is not an exemption:\n"+
			"this gate reds the moment a row of that number is filed, so someone must look.",
			len(unrouted), strings.Join(ledgerFileNames, ", "), strings.Join(unrouted, "\n"))
	}
}

// ledgerRows returns the id in the FIRST COLUMN of every table row across the CLOSED set
// `ledgerFileNames` — a row is a row regardless of which of those files currently holds it (24LEDGER-P3).
//
// First column, not "appears in the file": at the commit that filed 24LEDGER-P1, `grep -c 24MUT-P3
// OPEN-FINDINGS.md` answered 2 — because the new rows MENTION the unrouted ids in their bodies. A
// presence check would have read those mentions as rows and reported this gate green over the exact
// defect it was written for.
//
// A missing file is skipped, not fatal — `OPEN-FINDINGS-ARCHIVE.md` did not exist before `4b2308487` and a
// fixture root need not carry every declared file. Fatal only when NONE of them can be read: the ledger
// (in whatever file currently carries it) is the only thing that routes a finding to a lane.
func ledgerRows(t *testing.T, root string) map[string]bool {
	t.Helper()
	rows := map[string]bool{}
	found := 0
	for _, name := range ledgerFileNames {
		b, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			continue
		}
		found++
		for _, line := range strings.Split(string(b), "\n") {
			if !strings.HasPrefix(line, "|") {
				continue
			}
			cells := strings.Split(strings.Trim(line, "|"), "|")
			if len(cells) < 3 {
				continue
			}
			id := strings.Trim(strings.TrimSpace(cells[0]), "`*")
			if id != "" {
				rows[id] = true
			}
		}
	}
	if found == 0 {
		t.Fatalf("G0.9 FAILED: cannot read any of %v under %s.\nThose files are the only thing that routes a finding to a lane.",
			ledgerFileNames, root)
	}
	return rows
}

// citedIDs walks the tree for finding-id citations.
//
// Two exclusions, both deliberate and both narrow. `AUDIT-*.md` is where an out-of-loop pass FILES
// findings before the operator routes them — an id is expected to appear there before it has a row, and
// `docs/03` puts those files off the reviewer's desk entirely. `OPEN-FINDINGS.md` is the ledger: its
// row bodies cross-reference other rows, including the unrouted ones, so scanning it would make every
// citation self-satisfying. Everything else the loop writes — REVIEW, REPORT, docs, gates, scripts, the
// justfile — is in scope, because a citation in any of them is a claim that the finding is tracked.
func citedIDs(t *testing.T, root string) map[string][]string {
	t.Helper()
	out := map[string][]string{}
	walkTextFiles(t, root, func(rel string, content []byte) {
		for _, id := range findingID.FindAllString(string(content), -1) {
			if !contains(out[id], rel) {
				out[id] = append(out[id], rel)
			}
		}
	})
	return out
}

// isLedgerFile reports whether name is one of the CLOSED set `ledgerFileNames`.
//
// Both ledger files carry the same self-reference property `OPEN-FINDINGS.md` was excluded for
// originally: a row's body cross-references other rows (an archived row's own text mentions the ids it
// superseded, is superseded by, or discusses), so scanning either file as an ordinary citing source would
// make those mentions violations of their own — 24LEDGER-P3's own row is itself an example, citing five
// other ids in its body. Excluding only `OPEN-FINDINGS.md` and not its sibling reproduces exactly the
// defect the exclusion exists to prevent, one file over.
func isLedgerFile(name string) bool {
	for _, n := range ledgerFileNames {
		if n == name {
			return true
		}
	}
	return false
}

// walkTextFiles is the WINDOW, and there is exactly one of it (extracted r133).
//
// citedIDs and declaredProspective must see the same files or the amendment leaks: a declaration reader
// with a wider window would honour declarations in files whose citations are never counted, which is an
// exemption with no visible cost; a narrower one would refuse declarations at sites this gate reds. Two
// hand-maintained copies of an exclusion list that must agree is `24TRIP-P6` in miniature, so there is one.
func walkTextFiles(t *testing.T, root string, fn func(rel string, content []byte)) {
	t.Helper()
	textExt := map[string]bool{
		".md": true, ".go": true, ".sh": true, ".json": true, ".txt": true,
		".yaml": true, ".yml": true, ".swift": true, ".gate": true, ".plist": true,
	}
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		name := d.Name()
		if d.IsDir() {
			if name == ".git" || name == "node_modules" || name == ".build" {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasPrefix(name, "AUDIT-") || isLedgerFile(name) {
			return nil
		}
		if !textExt[filepath.Ext(name)] && name != "justfile" {
			return nil
		}
		b, rerr := os.ReadFile(p)
		if rerr != nil {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		fn(rel, b)
		return nil
	})
	if err != nil {
		t.Fatalf("G0.9: walking the tree: %v", err)
	}
}

// declaredProspective walks the same window as citedIDs and returns every id carrying at least one
// WELL-FORMED declaration, mapped to the first site that declares it.
//
// It shares citedIDs' window BY CONSTRUCTION — both call walkTextFiles, which is the only place the
// exclusions live. See that function for why one copy and not two.
func declaredProspective(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	walkTextFiles(t, root, func(rel string, content []byte) {
		for i, line := range strings.Split(string(content), "\n") {
			m := prospectiveDecl.FindStringSubmatch(line)
			if m == nil || !wellFormedSubject(m[2]) {
				continue
			}
			if _, seen := out[m[1]]; !seen {
				out[m[1]] = fmt.Sprintf("%s:%d", rel, i+1)
			}
		}
	})
	return out
}

func contains(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}
