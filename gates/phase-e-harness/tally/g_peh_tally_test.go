//go:build gate

// G-PEH-tally (CONTRACT.md §2) — the per-case classification tally the Phase-E harness's grade_entailer
// relies on: false-refused (expected accept, got reject) and false-accepted (expected reject, got accept)
// must be counted correctly and NEVER conflated with each other or with a plain "incorrect" that increments
// neither bucket.
//
// This imports superconductor/eval/phase2/gradelib, which DOES NOT EXIST YET (CONTRACT.md §2) — the owed
// builder-lane refactor that extracts grade/main.go's inline counting loop behind a fakeable `backs`
// callback, so this gate can drive the real counting logic with synthetic accept/reject patterns instead of
// spinning up a real ONNX entailer on every mutant sweep. Until gradelib exists, this package DOES NOT
// COMPILE — the correct starting RED (gates/README.md: "the gates do not compile until the implementation
// exists. That is the correct starting state, not a bug"), not a runner defect.
package pehtally

import (
	"testing"

	"superconductor/eval/phase2/gradelib"
)

// backsFor returns a fake `backs` callback keyed by claim string, so each synthetic case can be independently
// steered to accept or reject regardless of its passage text — the point is to control the OUTCOME the real
// veto would have produced, not to reproduce entailment itself.
func backsFor(outcomes map[string]bool) func(passage, claim string) bool {
	return func(_, claim string) bool {
		v, ok := outcomes[claim]
		if !ok {
			panic("backsFor: no outcome registered for claim " + claim)
		}
		return v
	}
}

// TestGPEHTallyA_FalseRefusedAndFalseAcceptedAreCountedSeparately — the core "never conflated" property.
// A true accept, a true reject, TWO false-refused cases (expected accept, veto said reject), and ONE
// false-accepted case (expected reject, veto said accept) — deliberately asymmetric (2 vs. 1), not 1-vs-1,
// so a tally that SWAPS the two counters produces a measurably different (and wrong) pair of numbers here
// rather than accidentally reproducing the same 1-and-1 result under the swap. A tally that lets one miss
// increment both counters, or neither, must also fail this.
func TestGPEHTallyA_FalseRefusedAndFalseAcceptedAreCountedSeparately(t *testing.T) {
	cases := []gradelib.Case{
		{ID: "true-accept", Claim: "true-accept", ExpectedVerdict: "accept"},
		{ID: "true-reject", Claim: "true-reject", ExpectedVerdict: "reject"},
		{ID: "false-refused-1", Claim: "false-refused-1", ExpectedVerdict: "accept"},
		{ID: "false-refused-2", Claim: "false-refused-2", ExpectedVerdict: "accept"},
		{ID: "false-accepted-1", Claim: "false-accepted-1", ExpectedVerdict: "reject"},
	}
	backs := backsFor(map[string]bool{
		"true-accept":      true,
		"true-reject":      false,
		"false-refused-1":  false, // expected accept, veto rejects
		"false-refused-2":  false, // expected accept, veto rejects
		"false-accepted-1": true,  // expected reject, veto accepts
	})

	r := gradelib.Tally(cases, backs)

	if r.Total != 5 {
		t.Fatalf("Total = %d, want 5", r.Total)
	}
	if r.Correct != 2 {
		t.Errorf("Correct = %d, want 2 (true-accept, true-reject)", r.Correct)
	}
	if r.ExpectAcceptTotal != 3 {
		t.Fatalf("ExpectAcceptTotal = %d, want 3", r.ExpectAcceptTotal)
	}
	if r.ExpectRejectTotal != 2 {
		t.Fatalf("ExpectRejectTotal = %d, want 2", r.ExpectRejectTotal)
	}
	if r.FalseRefused != 2 {
		t.Errorf("FalseRefused = %d, want 2 — a counter swap would report 1 here (the true false-accepted count)", r.FalseRefused)
	}
	if r.FalseAccepted != 1 {
		t.Errorf("FalseAccepted = %d, want 1 — a counter swap would report 2 here (the true false-refused count)", r.FalseAccepted)
	}
	// THE CONFLATION CHECK: neither bucket may have absorbed the other's case, and neither miss may have
	// vanished into "incorrect" without landing in its own named bucket.
	if r.FalseRefused+r.FalseAccepted != r.Total-r.Correct {
		t.Errorf("FalseRefused(%d) + FalseAccepted(%d) = %d, want exactly Total-Correct = %d — a miss is unaccounted for",
			r.FalseRefused, r.FalseAccepted, r.FalseRefused+r.FalseAccepted, r.Total-r.Correct)
	}
}

// TestGPEHTallyB_RatesDenominateOnExpectedClassNotTotal — false_refused_rate is false_refused /
// expect_accept_total (NOT / Total) and false_accepted_rate is false_accepted / expect_reject_total — a
// campaign whose gold set is imbalanced (this one is: 48 accept / 86 reject) would silently under- or
// over-state either rate if one denominator were swapped for Total.
func TestGPEHTallyB_RatesDenominateOnExpectedClassNotTotal(t *testing.T) {
	cases := []gradelib.Case{
		{ID: "acc-1", Claim: "acc-1", ExpectedVerdict: "accept"},
		{ID: "acc-2", Claim: "acc-2", ExpectedVerdict: "accept"},
		{ID: "acc-3", Claim: "acc-3", ExpectedVerdict: "accept"},
		{ID: "acc-4", Claim: "acc-4", ExpectedVerdict: "accept"},
		{ID: "rej-1", Claim: "rej-1", ExpectedVerdict: "reject"},
	}
	// 1 of 4 accept-cases false-refused; 0 of 1 reject-case false-accepted.
	backs := backsFor(map[string]bool{
		"acc-1": true, "acc-2": true, "acc-3": true, "acc-4": false,
		"rej-1": false,
	})

	r := gradelib.Tally(cases, backs)

	wantRate := 1.0 / 4.0
	if r.FalseRefusedRate != wantRate {
		t.Errorf("FalseRefusedRate = %v, want %v (1 false-refused / 4 expect-accept, NOT / %d total)", r.FalseRefusedRate, wantRate, r.Total)
	}
	if r.FalseAcceptedRate != 0 {
		t.Errorf("FalseAcceptedRate = %v, want 0", r.FalseAcceptedRate)
	}
}

// TestGPEHTallyC_ByShapeMirrorsTheOverallTally — per-shape counting must agree with the overall tally when
// summed — a regression hiding inside one shape's slice while the set-wide average looks fine is exactly
// what run_test.go's own per-shape reporting exists to catch (its doc comment), and this gate's own
// synthetic seam must not lose that property in translation.
func TestGPEHTallyC_ByShapeMirrorsTheOverallTally(t *testing.T) {
	cases := []gradelib.Case{
		{ID: "a1", Claim: "a1", ExpectedVerdict: "accept", Shape: "shape-a"},
		{ID: "a2", Claim: "a2", ExpectedVerdict: "accept", Shape: "shape-a"},
		{ID: "b1", Claim: "b1", ExpectedVerdict: "reject", Shape: "shape-b"},
	}
	backs := backsFor(map[string]bool{"a1": true, "a2": false, "b1": false})

	r := gradelib.Tally(cases, backs)

	shapeA, ok := r.ByShape["shape-a"]
	if !ok {
		t.Fatal(`ByShape["shape-a"] missing`)
	}
	if shapeA.Total != 2 || shapeA.Correct != 1 {
		t.Errorf(`ByShape["shape-a"] = %+v, want {Correct:1 Total:2}`, shapeA)
	}
	shapeB, ok := r.ByShape["shape-b"]
	if !ok {
		t.Fatal(`ByShape["shape-b"] missing`)
	}
	if shapeB.Total != 1 || shapeB.Correct != 1 {
		t.Errorf(`ByShape["shape-b"] = %+v, want {Correct:1 Total:1}`, shapeB)
	}

	sumTotal, sumCorrect := 0, 0
	for _, st := range r.ByShape {
		sumTotal += st.Total
		sumCorrect += st.Correct
	}
	if sumTotal != r.Total {
		t.Errorf("sum of ByShape totals = %d, want overall Total = %d", sumTotal, r.Total)
	}
	if sumCorrect != r.Correct {
		t.Errorf("sum of ByShape corrects = %d, want overall Correct = %d", sumCorrect, r.Correct)
	}
}

// TestGPEHTallyD_PerCaseRowsMatchOrderCountAndTally — CONTRACT.md's PerCase addendum: a grade run's
// summary counts alone can't be re-diagnosed later without per-case detail, so PerCase must (a) have
// exactly one row per input case, in the SAME ORDER as the input cases slice, (b) every row's Correct
// field must reduce correctly against TrueLabel/Prediction, cross-checked against the ALREADY-TESTED
// FalseRefused/FalseAccepted/Correct totals above (summing PerCase by outcome must reproduce them
// exactly — a swapped Prediction/TrueLabel is invisible to a same-row equality check since equality is
// symmetric under a swap, so the cross-check against the independently-computed bucket totals is what
// actually catches it), and (c) Prediction must be backs()'s raw verdict, not silently coerced to equal
// TrueLabel (which would make every row "Correct" and erase misses from PerCase entirely).
func TestGPEHTallyD_PerCaseRowsMatchOrderCountAndTally(t *testing.T) {
	cases := []gradelib.Case{
		{ID: "true-accept", Claim: "true-accept", ExpectedVerdict: "accept"},
		{ID: "true-reject", Claim: "true-reject", ExpectedVerdict: "reject"},
		{ID: "false-refused-1", Claim: "false-refused-1", ExpectedVerdict: "accept"},
		{ID: "false-refused-2", Claim: "false-refused-2", ExpectedVerdict: "accept"},
		{ID: "false-accepted-1", Claim: "false-accepted-1", ExpectedVerdict: "reject"},
	}
	backs := backsFor(map[string]bool{
		"true-accept":      true,
		"true-reject":      false,
		"false-refused-1":  false, // expected accept, veto rejects
		"false-refused-2":  false, // expected accept, veto rejects
		"false-accepted-1": true,  // expected reject, veto accepts
	})

	r := gradelib.Tally(cases, backs)

	// (a) count and order.
	if len(r.PerCase) != r.Total {
		t.Fatalf("len(PerCase) = %d, want Total = %d", len(r.PerCase), r.Total)
	}
	for i, c := range cases {
		if r.PerCase[i].CaseID != c.ID {
			t.Fatalf("PerCase[%d].CaseID = %q, want %q — input order not preserved", i, r.PerCase[i].CaseID, c.ID)
		}
	}

	// (c) Prediction is backs()'s raw verdict, not coerced to TrueLabel — this fixture's misses must show
	// up as a row where Prediction != TrueLabel; a coercion would silently erase them.
	sawMismatch := false
	for _, row := range r.PerCase {
		if row.Prediction != "accept" && row.Prediction != "reject" {
			t.Fatalf("PerCase row %q has Prediction %q, want accept/reject", row.CaseID, row.Prediction)
		}
		if row.Prediction != row.TrueLabel {
			sawMismatch = true
		}
		// (b) same-row reduction: Correct must equal TrueLabel==Prediction for every row.
		wantCorrect := row.TrueLabel == row.Prediction
		if row.Correct != wantCorrect {
			t.Errorf("PerCase row %q: Correct = %v, want %v (TrueLabel=%q Prediction=%q)",
				row.CaseID, row.Correct, wantCorrect, row.TrueLabel, row.Prediction)
		}
	}
	if !sawMismatch {
		t.Fatal("no PerCase row has Prediction != TrueLabel — this fixture is supposed to contain misses; test is broken")
	}

	// (b) cross-check: summing PerCase by outcome must reproduce the ALREADY-TESTED bucket totals exactly.
	// This is the half that actually catches a Prediction/TrueLabel swap in the CaseRecord literal — the
	// same-row check above is symmetric under that swap and cannot see it.
	var gotFalseRefused, gotFalseAccepted, gotCorrect int
	for _, row := range r.PerCase {
		if row.Correct {
			gotCorrect++
			continue
		}
		if row.TrueLabel == "accept" {
			gotFalseRefused++
		} else {
			gotFalseAccepted++
		}
	}
	if gotCorrect != r.Correct {
		t.Errorf("PerCase Correct-rows = %d, want r.Correct = %d", gotCorrect, r.Correct)
	}
	if gotFalseRefused != r.FalseRefused {
		t.Errorf("PerCase-derived FalseRefused = %d, want r.FalseRefused = %d", gotFalseRefused, r.FalseRefused)
	}
	if gotFalseAccepted != r.FalseAccepted {
		t.Errorf("PerCase-derived FalseAccepted = %d, want r.FalseAccepted = %d", gotFalseAccepted, r.FalseAccepted)
	}
}
