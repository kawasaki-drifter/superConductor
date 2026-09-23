//go:build gate

// G-WVP-d (CONTRACT.md §4) — repeated calls, each a fresh subprocess, agree byte-for-byte. This generator
// feeds reproducible evidence files (docs/03 §6); a wall-clock- or unseeded-random-derived member would
// make a "rerun and compare" evidence check meaningless.
package wrongvalueperturb

import (
	"encoding/json"
	"testing"
)

func TestGWVPd_RepeatedCallsAgree(t *testing.T) {
	claim := "NCSC reported the figure in 2013 under section 5."
	first := callPerturbClasses(t, claim)
	second := callPerturbClasses(t, claim)

	a, err := json.Marshal(first)
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(second)
	if err != nil {
		t.Fatal(err)
	}
	if string(a) != string(b) {
		t.Errorf("G-WVP-d FAILED: two fresh-process calls to perturb_classes(%q) disagree:\n  first:  %s\n  second: %s",
			claim, a, b)
	}
}
