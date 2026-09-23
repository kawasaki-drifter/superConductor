//go:build gate

// G-WVP-e (CONTRACT.md §2 amendment, 24RETR-P23) — the numeric-decrease "strictly LESS than the original"
// property (CONTRACT.md:72) must hold for EACH of the three sub-patterns independently, including at
// realistic boundary values, not just for whichever sub-pattern G-WVP-b's single year fixture happens to
// exercise. Filed by prover pass 197 against gates/wrongvalue-perturb after its own acceptance: the
// section sub-pattern's floor(1) collides with the ordinary minimum input value (sections routinely start
// at 0 or 1), so a decrease member can come back byte-identical to the TRUE claim, or numerically GREATER
// than the original while still labelled "decrease" -- a wrong-value negative that is not a negative at
// all. See AUDIT-FINDINGS-2026-09-23-PROVER197.md Finding 1, OPEN-FINDINGS.md 24RETR-P23.
package wrongvalueperturb

import (
	"regexp"
	"strconv"
	"testing"
)

var sectionRe = regexp.MustCompile(`\bsection (-?\d+)`)

// One claim per sub-pattern, each pinned at or near that sub-pattern's own realistic minimum input value
// -- not the interior values G-WVP-a/b already use. year and count are included as the CONTROL: prover
// pass 197 independently confirmed neither shares the defect (year's floor sits far below any
// regex-matchable year; count's minimum representable value under \d{2,3} is 10, always above its floor of
// 0), so this gate must stay GREEN for those two rows even while section is RED.
// section-at-floor-0 ("Per section 0 of the appendix.") is deliberately NOT a row here. CONTRACT.md §2
// requires BOTH that numeric-decrease stay strictly less than the original AND that it never go negative
// ("floored so a year/section/count never goes negative or below a sane minimum"). At value=0 those two
// promises are jointly unsatisfiable -- no integer is simultaneously < 0 and >= 0 -- so no implementation
// could ever pass a row that demanded both at that input. Per CONTRACT.md §5's own "sane minimum" framing
// and the same reasoning already applied to `count` (whose regex-minimum representable value, 10, never
// actually reaches its own floor of 0), `section`'s realistic minimum input is redefined here as 1, not 0.
// Recorded in CONTRACT.md §7/§8, not silently dropped.
var decreaseBoundaryFixture = []struct {
	name  string
	claim string
}{
	{"section-at-floor-1", "See section 1 of the policy for details."},
	{"year-near-minimum", "In 1900, the policy took effect."},
	{"count-at-minimum-representable", "The team had 10 members that year."},
}

func TestGWVPe_DecreaseStrictlyLessAtBoundaryPerSubPattern(t *testing.T) {
	for _, tc := range decreaseBoundaryFixture {
		t.Run(tc.name, func(t *testing.T) {
			members := callPerturbClasses(t, tc.claim)
			dec, ok := classOf(members, "numeric-decrease")
			if !ok {
				t.Fatalf("G-WVP-e FAILED (%s): expected a numeric-decrease member for claim %q, got none "+
					"(members=%v)", tc.name, tc.claim, members)
			}

			if dec.Text == tc.claim {
				t.Errorf("G-WVP-e FAILED (%s): numeric-decrease text is byte-identical to the TRUE claim "+
					"(%q) -- a wrong-value negative that reads exactly like the true claim is not a negative "+
					"at all (tag=%q)", tc.name, tc.claim, dec.Tag)
			}

			origM := sectionOrGenericNumber(tc.claim)
			decM := sectionOrGenericNumber(dec.Text)
			if origM == nil || decM == nil {
				t.Fatalf("G-WVP-e FAILED (%s): could not extract a comparable number from original %q or "+
					"decreased %q", tc.name, tc.claim, dec.Text)
			}
			if *decM >= *origM {
				t.Errorf("G-WVP-e FAILED (%s): numeric-decrease value %d is not strictly less than the "+
					"original %d -- text=%q tag=%q (CONTRACT.md:72's 'strictly LESS than the original' "+
					"promise violated at this sub-pattern's own boundary)", tc.name, *decM, *origM, dec.Text, dec.Tag)
			}
			if *decM < 0 {
				t.Errorf("G-WVP-e FAILED (%s): numeric-decrease value %d is negative -- text=%q tag=%q "+
					"(CONTRACT.md:72's 'floored so ... never goes negative' promise violated)",
					tc.name, *decM, dec.Text, dec.Tag)
			}
		})
	}
}

// sectionOrGenericNumber extracts the one number relevant to comparison for each fixture claim's shape --
// this gate does not need full sub-pattern classification, only the same number the fixture claim itself
// was built around, which is always the first section-number or bare 2-4 digit number in the text.
func sectionOrGenericNumber(text string) *int {
	if m := sectionRe.FindStringSubmatch(text); m != nil {
		v, err := strconv.Atoi(m[1])
		if err != nil {
			return nil
		}
		return &v
	}
	anyNum := regexp.MustCompile(`-?\b\d{1,4}\b`)
	m := anyNum.FindString(text)
	if m == "" {
		return nil
	}
	v, err := strconv.Atoi(m)
	if err != nil {
		return nil
	}
	return &v
}
