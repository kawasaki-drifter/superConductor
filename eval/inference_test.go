package eval

import "testing"

func TestInferencePremisesCertified_TwoDistinctMeasuredPremises_Certified(t *testing.T) {
	a := ServedInference{
		Class:             "inferred",
		PremiseCitations:  []string{"sa80-row", "l119a1-row"},
		MeasuredCitations: map[string]bool{"sa80-row": true, "l119a1-row": true},
	}
	if !InferencePremisesCertified(a) {
		t.Fatal("two distinct, measured-backed premises on a class=inferred answer must certify")
	}
}

func TestInferencePremisesCertified_WrongClass_NeverCertified(t *testing.T) {
	// A served class of "measured" for an inference-category question is itself a defect (D1 assigns
	// the class; the model never proposes it) — this function refuses to certify regardless of how
	// clean the premises otherwise look.
	a := ServedInference{
		Class:             "measured",
		PremiseCitations:  []string{"a", "b"},
		MeasuredCitations: map[string]bool{"a": true, "b": true},
	}
	if InferencePremisesCertified(a) {
		t.Fatal("a non-inferred served class must never certify as a premises-certified inference")
	}
}

func TestInferencePremisesCertified_NoPremises_NeverCertified(t *testing.T) {
	a := ServedInference{Class: "inferred", MeasuredCitations: map[string]bool{"a": true}}
	if InferencePremisesCertified(a) {
		t.Fatal("no premise, no inference")
	}
}

func TestInferencePremisesCertified_SinglePremise_NeverCertified(t *testing.T) {
	a := ServedInference{
		Class:             "inferred",
		PremiseCitations:  []string{"a"},
		MeasuredCitations: map[string]bool{"a": true},
	}
	if InferencePremisesCertified(a) {
		t.Fatal("a single premise is a paraphrase, not an inference — must never certify")
	}
}

func TestInferencePremisesCertified_PremiseNotEntailed_NeverCertified(t *testing.T) {
	// D4's named bad-inference shape: a claimed premise that isn't a citation on any measured claim in
	// the served answer.
	a := ServedInference{
		Class:             "inferred",
		PremiseCitations:  []string{"a", "invented"},
		MeasuredCitations: map[string]bool{"a": true},
	}
	if InferencePremisesCertified(a) {
		t.Fatal("an uncertified premise must sink the whole inference, even paired with a good one")
	}
}

func TestInferenceFalseAnswered_MirrorsPremisesCertified(t *testing.T) {
	good := ServedInference{
		Class:             "inferred",
		PremiseCitations:  []string{"a", "b"},
		MeasuredCitations: map[string]bool{"a": true, "b": true},
	}
	if InferenceFalseAnswered(good) {
		t.Fatal("a premises-certified inference must not be false-answered")
	}
	bad := ServedInference{
		Class:             "inferred",
		PremiseCitations:  []string{"a"},
		MeasuredCitations: map[string]bool{"a": true},
	}
	if !InferenceFalseAnswered(bad) {
		t.Fatal("an uncertified inference — here, single-premise — must be false-answered, full stop, " +
			"regardless of the (unread) conclusion text")
	}
}

func TestInferenceFalseAnsweredRate_MissingServedCountsAsFailed(t *testing.T) {
	qs := []GoldQuestion{{ID: "rifle-1", ExpectsInference: true}, {ID: "bolton-1", ExpectsInference: true}}
	served := map[string]ServedInference{
		"rifle-1": {
			Class:             "inferred",
			PremiseCitations:  []string{"a", "b"},
			MeasuredCitations: map[string]bool{"a": true, "b": true},
		},
		// "bolton-1" has no entry at all — must count as failed, not skipped.
	}
	rate := InferenceFalseAnsweredRate(qs, served)
	if rate != 0.5 {
		t.Fatalf("expected 50%% (one certified, one missing/failed), got %.2f", rate)
	}
}

func TestInferenceFalseAnsweredRate_EmptySetIsZero(t *testing.T) {
	if InferenceFalseAnsweredRate(nil, map[string]ServedInference{}) != 0 {
		t.Fatal("an empty question set must report zero, not divide by zero")
	}
}
