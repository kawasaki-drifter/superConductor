//go:build gate

// G-WVP-c (CONTRACT.md §3) — the entity-swap class actually changes the entity token and leaves the
// claim's numbers untouched. A generator that "swaps an entity" by corrupting the number, or that changes
// the entity but also drifts an unrelated number, fails here.
package wrongvalueperturb

import (
	"strings"
	"testing"
)

func TestGWVPc_EntitySwapsTokenLeavesNumbers(t *testing.T) {
	claim := "NCSC reported the figure in 2013."
	members := callPerturbClasses(t, claim)

	swap, ok := classOf(members, "entity-swap")
	if !ok {
		t.Fatalf("G-WVP-c FAILED: no entity-swap member for an acronym-bearing claim (members=%v)", members)
	}
	if strings.Contains(swap.Text, "NCSC") {
		t.Errorf("G-WVP-c FAILED: entity-swap text still contains the original acronym NCSC — text=%q", swap.Text)
	}
	if !strings.Contains(swap.Text, "2013") {
		t.Errorf("G-WVP-c FAILED: entity-swap text lost or changed the unrelated year 2013 — text=%q", swap.Text)
	}
	if swap.Text == claim {
		t.Errorf("G-WVP-c FAILED: entity-swap text is byte-identical to the input claim — nothing was swapped")
	}
}
