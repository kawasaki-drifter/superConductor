//go:build gate

// G-WVP-a (CONTRACT.md §1) — every frozen class is actually REACHABLE over a small fixed corpus, not
// merely named. Reproduces 24RETR-P22's own defect shape (a class that exists in prose but never fires)
// as the acceptance bar.
package wrongvalueperturb

import "testing"

var reachabilityFixture = []string{
	"In 2013, the committee published its annual report.",
	"Under section 5 of the Act, the Commissioner may authorise interception.",
	"The department employed 42 staff during the reporting period.",
	"NCSC reported the figure to GCHQ in 2013.",
	"The National Cyber Security Centre published its findings under section 5.",
}

func TestGWVPa_AllThreeClassesReachable(t *testing.T) {
	seen := map[string]bool{}
	for _, claim := range reachabilityFixture {
		for _, m := range callPerturbClasses(t, claim) {
			seen[m.Class] = true
		}
	}
	for _, want := range []string{"numeric-increase", "numeric-decrease", "entity-swap"} {
		if !seen[want] {
			t.Errorf("G-WVP-a FAILED: class %q never appeared across %d fixture claims — a class that exists "+
				"in the CONTRACT's own name list but never fires is exactly 24RETR-P22's defect shape reproduced "+
				"in the widened generator, not fixed by it.", want, len(reachabilityFixture))
		}
	}
}
