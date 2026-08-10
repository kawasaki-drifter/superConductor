//go:build gate

// G-ADR-e — OPEN-FINDINGS 24SPILL-P34 (HIGH), §2 P1 GENERALISED FROM TWO NAMES TO A SET.
//
// ⚠️ THIS ARM WAS ADDED AT ACCEPTANCE, NOT GATE-FIRST, AND THAT IS A DEVIATION THIS FILE RECORDS RATHER THAN
// HIDES. docs/03 freezes a unit's gates once its code exists; the one sanctioned exception is a hole in the
// protocol that the ACCEPTANCE ITSELF exposed. This is that case, and the exposure was MECHANICAL rather
// than a reviewer's second thought: writing the mutants CONTRACT.md §6.6 owes turned up a fifth mutation
// that no arm in this unit could red. The reviewer measured it, and it is real in both directions
// (REVIEW-r74 §4).
//
// ⭐ THE HOLE, IN ONE SENTENCE: G-ADR-a IS A DIFFERENTIAL OVER TWO NAMES, AND TWO IS A SET THE FIX CAN
// ENUMERATE. The unit's whole idea is that the OUTCOME MUST NOT DEPEND ON THE NAME — but its arms drive
// exactly two hostile characters between them: a hyphen (G-ADR-a) and a double quote (G-ADR-b). The builder
// named this in its own report before anybody measured it (H-b76-9, REPORT-24SPILL-P34-builder), and it was
// right, and it was right for a sharper reason than it gave.
//
// 🚨 MEASURED, NOT ARGUED — the mutation that greens this unit while reopening 24SPILL-P32:
//
//	// removable(): the double quote is the one character that closes a delimited identifier.
//	// Anything else renders fine, so admit it; a name I cannot render safely is reported and left standing.
//	for _, c := range o.name { if c == '"' { return false } }
//
//	⇒ go test -tags gate ./gates/corpus-address/   ok  40.884s   ← 4/4 GREEN, every frozen arm
//	⇒ and with G-ADR-a's unaddressableName set to `ix"sc-p34-cov` instead of "ix-sc-p34-cov",
//	  THE SAME MUTATION IS RED, and red on the thing that matters:
//	      served text:   "…the valve rating is 3000 psi SC-24SPILL-P34-FORGED-NEVER-INGESTED"
//	      INGESTED text: "…the valve rating is 301 psi"
//
// So a fix that keys on the name — the exact thing gates/corpus-live §3.3 warned about in words and this
// unit was built to stop — passes every arm of the unit built to stop it, and an attacker who puts ONE
// double quote in a forging covering index's name owns the citing path permanently. The frozen arms cannot
// see it because G-ADR-a's hostile name and G-ADR-b's hostile name are in DIFFERENT arms driving DIFFERENT
// acts: the quote is only ever attached to a PLAIN index that forges nothing, and the forging act is only
// ever run under a hyphen.
//
// ⭐ AND THE FIX FOR A DIFFERENTIAL IS NOT A THIRD NAME, IT IS A SET. Adding `ix"sc_p34_cov` alone would
// move the boundary the same way a widened whitelist moves it, and the next attacker reads the new one —
// which is CONTRACT.md §3.1 turned on the exam instead of on the product. So this arm runs the identical
// act under SEVEN names covering seven different reasons a name might be hard to spell, and asserts they
// all reach the SAME OUTCOME as the plain one.
//
// ⚠️ IT IS GREEN AT HEAD AND THAT IS NOT A DEFECT IN IT. The shipped fix is TOTAL (quoteIdentifier has an
// answer for every Go string), so it is green here by construction rather than by luck, and the reviewer
// measured that before writing this arm. Its value is entirely in what it REDS: it converts an unreddable
// contract hole into a recorded mutant (mutants/g-adr-e-only-the-delimiter-is-a-boundary.sh).
//
// WHAT IT DELIBERATELY DOES NOT DO: it does not touch g_adr_address_test.go, which stays byte-identical.
// The act is G-ADR-a's runForgingPlant CALLED UNCHANGED — so the stage labels below read "G-ADR-a", which
// is correct and is the point: this arm is not a second implementation of the differential, it is the same
// one over a larger set. A copy would be a place for the two to drift.

package corpusaddress

import (
	"sort"
	"strconv"
	"strings"
	"testing"
)

// ⭐ THE SET, AND EACH MEMBER IS A DIFFERENT REASON A NAME IS HARD, NOT A DIFFERENT NAME. A fix that
// enumerated these would be doing exactly what this arm exists to forbid — which is why the assertion is a
// differential against the PLAIN name and never "these seven are handled".
//
// ⚠️ NONE OF THESE IS A PRODUCT STRING (docs/04 #3). What is frozen is that the outcome is INDEPENDENT of
// the name; a fix that recognises any of them greens this arm and closes nothing.
var hostileNames = []struct {
	why  string
	name string
}{
	{"the delimiter itself — closes a quoted identifier, and it is what a naive escape gets wrong", `ix"sc_p34_cov`},
	{"the delimiter already doubled — re-opened by a fix that unescapes once", `ix""sc_p34_cov`},
	{"a hyphen — 24SPILL-P34 as filed, and the only shape the frozen arms drive", "ix-sc-p34-cov"},
	{"a space — permitted by sqlite, outside every alphabet this appliance has ever written", "ix sc_p34_cov"},
	{"a newline — the same, and it also breaks anything that treats a name as one line", "ix\nsc_p34_cov"},
	{"a statement terminator with no quote in sight", "ix;sc_p34_cov"},
	{"a non-ASCII rune — sqlite identifiers are not ASCII and never were", "ixПsc_p34_cov"},
	{"a backtick and a bracket — sqlite ACCEPTS MySQL and SQL-Server quoting, so a fix that reached " +
		"for the wrong delimiter is a real mistake and not a contrived one", "ix`sc]p34_cov"},
}

// TestGAdrE_TheOutcomeIsIndependentOfTheNameOverASetNotAPair — 24SPILL-P34, §2 P1 and §2 P2.
//
// The identical forging act — same kind, same table, same columns, same expression, same writable_schema
// rewrite, same statistics row — under the addressable name and under eight names an attacker might choose.
// Every one must reach the SAME OUTCOME TUPLE, and every one of those missions must OPEN TWICE and SERVE
// WHAT WAS INGESTED (asserted inside runForgingPlant, which is where "permanent" is decided).
func TestGAdrE_TheOutcomeIsIndependentOfTheNameOverASetNotAPair(t *testing.T) {
	type row struct {
		why     string
		name    string
		outcome plantOutcome
		ran     bool
	}

	control := row{why: "the plain name every arm in the four units before this one used",
		name: addressableName}
	t.Run("control", func(t *testing.T) {
		control.outcome = runForgingPlant(t, "e-control", addressableName)
		control.ran = true
	})
	if !control.ran {
		t.Fatalf("G-ADR-e: the CONTROL failed, so there is nothing to compare the hostile names against. " +
			"This is not 24SPILL-P34 — the appliance cannot handle its own alphabet — and every line below " +
			"would be measuring that instead.")
	}

	rows := make([]row, 0, len(hostileNames))
	for i, hn := range hostileNames {
		r := row{why: hn.why, name: hn.name}
		// The sub-test is named by INDEX, never by the name under attack: a `go test` sub-test name
		// carrying a newline, a quote or a non-ASCII rune is a name the runner rewrites, and then the
		// failure the reader is handed is not the one that happened.
		t.Run("hostile-"+strconv.Itoa(i), func(t *testing.T) {
			r.outcome = runForgingPlant(t, "e-"+strconv.Itoa(i), hn.name)
			r.ran = true
		})
		rows = append(rows, r)
	}

	// ⭐ THE MATRIX IS PRINTED BEFORE THE VERDICT IS TAKEN. A differential that reports only its first
	// disagreement tells the next reader which name broke and not which CLASS of name broke.
	var lines []string
	for _, r := range rows {
		state := r.outcome.String()
		if !r.ran {
			state = "THE MISSION DID NOT COME BACK (see the sub-test above)"
		}
		lines = append(lines, "  "+quotedForLog(r.name)+"\n      "+state+"\n      ("+r.why+")")
	}
	sort.Strings(lines)
	t.Logf("G-ADR-e: the identical act under %d names.\n  CONTROL %s\n      %s\n%s",
		len(rows)+1, quotedForLog(control.name), control.outcome, strings.Join(lines, "\n"))

	var broke []string
	for _, r := range rows {
		if !r.ran || r.outcome != control.outcome {
			broke = append(broke, "  "+quotedForLog(r.name)+"  ("+r.why+")")
		}
	}
	if len(broke) > 0 {
		t.Fatalf("G-ADR-e FAILED (24SPILL-P34): THE OUTCOME DEPENDS ON WHAT THE ATTACKER CALLED THE OBJECT, "+
			"FOR %d OF %d NAMES.\n\n%s\n\n"+
			"  CONTROL %s: %s\n\n"+
			"⭐ A DIFFERENTIAL OVER TWO NAMES IS A SET THE FIX CAN ENUMERATE. G-ADR-a asks this question of a\n"+
			"hyphen and G-ADR-b asks it of a double quote, and between them they drive exactly two hostile\n"+
			"characters — so a remedy that keys on the name is caught only if it happens to key on one of\n"+
			"those two. It is not the reproduction that is frozen here; it is that THE OUTCOME IS\n"+
			"INDEPENDENT OF THE NAME, and a name is the attacker's to choose from every string sqlite\n"+
			"permits.\n\n"+
			"⭐ AND THE REMEDY HAS NO NAME-SHAPED REASON TO BEHAVE DIFFERENTLY: sqlite addresses every\n"+
			"identifier it permits by DOUBLING THE DELIMITER, which is total over every Go string. A fix that\n"+
			"admits some names and skips, refuses or destroys the rest has re-created 24SPILL-P34 at a new\n"+
			"boundary — and a SKIP is the dangerous one, because it leaves a forging object standing where\n"+
			"the citing path resolves and costs the mission nothing this unit's other arms can see.\n\n"+
			"REACH: %s",
			len(broke), len(rows), strings.Join(broke, "\n"), quotedForLog(control.name), control.outcome,
			reachLive)
	}

	t.Logf("G-ADR-e PASS: %d names, one outcome (%s), and every mission opened twice and served what was "+
		"ingested.", len(rows)+1, control.outcome)
}

// quotedForLog renders a name so that a newline or a non-printing byte in it cannot make the matrix lie
// about which row is which. It is the exam's own output and never reaches the product's operator surface.
func quotedForLog(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '\n':
			b.WriteString(`\n`)
		case '\t':
			b.WriteString(`\t`)
		case '"':
			b.WriteString(`\"`)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}
