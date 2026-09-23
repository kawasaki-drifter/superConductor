//go:build gate

// G-WVP-f (CONTRACT.md §9, 24RETR-P24) -- when a sub-pattern's realistic minimum input value cannot
// satisfy CONTRACT.md §2's "strictly LESS than the original" AND "never goes negative" simultaneously
// (the exact joint-unsatisfiability G-WVP-e's own section-at-floor-0 exclusion named and reasoned about,
// REVIEW-r224), the numeric-decrease member must be OMITTED for that claim -- not emitted with a
// negative, byte-identical, or otherwise contract-violating value. Filed by prover pass 198 against
// gates/wrongvalue-perturb after its own acceptance: G-WVP-e's exclusion correctly narrowed the EXAM at
// that input (no row could pass) but the underlying module was never told to narrow its own OUTPUT to
// match -- `perturb_classes("Per section 0 of the appendix.")` still emits a numeric-decrease member
// reading "section -1", live, on an input CONTRACT.md §1 itself calls ordinary (sections routinely start
// at 0). See AUDIT-FINDINGS-2026-09-23-PROVER198.md, OPEN-FINDINGS.md 24RETR-P24.
//
// This gate is RED at HEAD for the honest reason: perturb.py's _numeric_members has no code path that
// omits the decrease member for any input, at any sub-pattern -- this is new exam surface for the
// builder to green, not a re-litigation of G-WVP-e (which stays exactly as accepted, section-at-floor-0
// still deliberately absent from ITS fixture; this gate covers that input under a different, satisfiable
// property instead).
package wrongvalueperturb

import "testing"

// section-at-floor-0 is the exact input this CONTRACT's own §2 promise cannot satisfy under "strictly
// less" (see G-WVP-e's recorded reasoning) -- the only contract-consistent behaviour left is absence.
// section-above-floor is the CONTROL: this gate must NOT degrade into "numeric-decrease is never
// present" -- an implementation that drops the member unconditionally, for every input, would pass a
// gate that only checked absence at the floor. The control pins that a normal input still gets a real,
// present, valid decrease member.
var decreaseAbsenceFixture = []struct {
	name         string
	claim        string
	wantDecrease bool
}{
	{"section-at-floor-0", "Per section 0 of the appendix.", false},
	{"section-above-floor", "See section 5 of the policy for details.", true},
}

func TestGWVPf_DecreaseOmittedWhenWouldGoNegative(t *testing.T) {
	for _, tc := range decreaseAbsenceFixture {
		t.Run(tc.name, func(t *testing.T) {
			members := callPerturbClasses(t, tc.claim)

			inc, ok := classOf(members, "numeric-increase")
			if !ok {
				t.Fatalf("G-WVP-f FAILED (%s): expected a numeric-increase member for claim %q regardless "+
					"of decrease behaviour, got none (members=%v)", tc.name, tc.claim, members)
			}
			if inc.Text == tc.claim {
				t.Errorf("G-WVP-f FAILED (%s): numeric-increase text byte-identical to the claim -- "+
					"unrelated to this gate's own property, but a sign the fixture claim itself is wrong",
					tc.name)
			}

			dec, ok := classOf(members, "numeric-decrease")
			switch {
			case tc.wantDecrease && !ok:
				t.Errorf("G-WVP-f FAILED (%s): expected a PRESENT numeric-decrease member (this is the "+
					"control row -- this sub-pattern's input is comfortably above its floor, absence here "+
					"would mean the module drops numeric-decrease unconditionally, not just at the floor)",
					tc.name)
			case !tc.wantDecrease && ok:
				t.Errorf("G-WVP-f FAILED (%s): expected numeric-decrease to be OMITTED for this claim "+
					"(CONTRACT.md §9) but got a member with text=%q tag=%q -- at this input, "+
					"'strictly less than the original' and 'never goes negative' (CONTRACT.md §2) cannot "+
					"both hold, so the only contract-consistent output is absence, not a value that "+
					"violates one of the two promises", tc.name, dec.Text, dec.Tag)
			case tc.wantDecrease && ok:
				origM := sectionOrGenericNumber(tc.claim)
				decM := sectionOrGenericNumber(dec.Text)
				if origM == nil || decM == nil {
					t.Fatalf("G-WVP-f FAILED (%s): could not extract a comparable number from original %q "+
						"or decreased %q", tc.name, tc.claim, dec.Text)
				}
				if *decM >= *origM {
					t.Errorf("G-WVP-f FAILED (%s): control row's numeric-decrease value %d is not strictly "+
						"less than the original %d -- text=%q", tc.name, *decM, *origM, dec.Text)
				}
				if *decM < 0 {
					t.Errorf("G-WVP-f FAILED (%s): control row's numeric-decrease value %d is negative -- "+
						"text=%q", tc.name, *decM, dec.Text)
				}
			}
		})
	}
}
