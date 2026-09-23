//go:build gate

// G-WVP-b (CONTRACT.md §2) — the numeric-decrease class actually decreases the number, and is not just the
// increase branch's arithmetic relabelled.
package wrongvalueperturb

import (
	"regexp"
	"strconv"
	"testing"
)

var yearRe = regexp.MustCompile(`\b(19|20)\d{2}\b`)

func TestGWVPb_DecreaseIsActuallyLess(t *testing.T) {
	claim := "In 2013, the report noted a substantial increase in referrals."
	members := callPerturbClasses(t, claim)

	inc, incOK := classOf(members, "numeric-increase")
	dec, decOK := classOf(members, "numeric-decrease")
	if !incOK || !decOK {
		t.Fatalf("G-WVP-b FAILED: expected both numeric-increase and numeric-decrease for a year-bearing "+
			"claim, got increase=%v decrease=%v (members=%v)", incOK, decOK, members)
	}

	origYear := 2013
	m := yearRe.FindString(dec.Text)
	if m == "" {
		t.Fatalf("G-WVP-b FAILED: numeric-decrease text %q has no 4-digit year at all", dec.Text)
	}
	got, err := strconv.Atoi(m)
	if err != nil {
		t.Fatalf("G-WVP-b FAILED: could not parse year out of %q: %v", m, err)
	}
	if got >= origYear {
		t.Errorf("G-WVP-b FAILED: numeric-decrease year %d is not less than the original %d — text=%q",
			got, origYear, dec.Text)
	}
	if dec.Text == inc.Text {
		t.Errorf("G-WVP-b FAILED: numeric-decrease text is byte-identical to numeric-increase text (%q) — "+
			"the decrease branch is reusing the increase branch's arithmetic, not decreasing anything", dec.Text)
	}
}
