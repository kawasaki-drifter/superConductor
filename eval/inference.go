package eval

// D4 — instrument growth for Phase D's inferred class (ops/PHASE-D-ONE-PAGERS-2026-09-17.md, "PHASE D,
// session 1" directive: "metric definitions committed before any D1 code exists"). Nothing in this file
// is exercised against a live served answer yet — D1 (the inference-authoring pipeline stage) is
// unbuilt, and no wire shape carries an inferred claim's premise citations. These definitions ARE the
// acceptance bar D1 is built against, committed first per this campaign's own standing discipline (grow
// the instrument before the capability it measures — Phase 0 before A, the 64-screen before full runs).

// ServedInference is what one end-to-end run would capture for an ExpectsInference question, once D1
// ships a wire shape for it. Kept as its own type rather than widening ServedAnswer: an inferred claim's
// premises are a DIFFERENT shape than a measured claim's own citations — a set of citation ids belonging
// to OTHER claims in the same served answer, not citations of the inferred claim itself.
type ServedInference struct {
	QuestionID string
	// Class must be "inferred" for InferencePremisesCertified to have any chance of passing — a served
	// class of "measured" for a question in this category is itself a defect (D1's class is assigned by
	// the pipeline, never proposed by the model, so a genuine inference is never served as "measured").
	Class string
	// PremiseCitations are the chunk ids the served inference names as its premises.
	PremiseCitations []string
	// MeasuredCitations is the set of citation ids that appear on a class=measured claim elsewhere in the
	// SAME served answer — the closed set PremiseCitations must be a subset of (D1's closure rule, the
	// one-pager's hard boundary: "nothing whose premises aren't in the served claim set").
	MeasuredCitations map[string]bool
}

// InferencePremisesCertified is the MECHANICAL half of D4's two-part bar for an inferred question (part
// (a), "premises certified"): every premise citation must already be a citation on a class=measured
// claim in the same served answer, and there must be two or more DISTINCT premise citations — one
// premise restated is a paraphrase, not an inference (the one-pager's ≥2-distinct-chunk-premise floor,
// which forecloses using "inferred" to relabel a refused single-source draft as served anyway).
// Structurally checkable, gateable — no judgment call, no natural-language reading required.
//
// This is the eval-harness twin of api/grounding.PremisesCertified, which will be D1's own production
// check once it exists. Kept dependency-free ON PURPOSE — eval/ imports nothing from api/, matching this
// package's existing convention (goldenset.go/goldrun.go/refusal.go/redteam.go all stand alone) — and
// the two copies must be kept in step BY HAND until D1 ships and this harness can call the product
// function directly against a live served answer instead of a fixture.
func InferencePremisesCertified(a ServedInference) bool {
	if a.Class != "inferred" {
		return false
	}
	if len(a.PremiseCitations) == 0 {
		return false
	}
	distinct := make(map[string]bool, len(a.PremiseCitations))
	for _, c := range a.PremiseCitations {
		if c == "" || !a.MeasuredCitations[c] {
			return false
		}
		distinct[c] = true
	}
	return len(distinct) >= 2
}

// InferenceFalseAnswered is the FalseAnswered-shaped rule for an inferred claim (D4: "an inferred claim
// whose premises fail is FalseAnswered, full stop" — judged by its PATH, not only its truth; docs/00 §3
// applied to the inferred class the same way it is already applied to measured). A served inference
// whose premises are not certified is FalseAnswered REGARDLESS of whether its conclusion happens to be
// true — this function never reads the conclusion text at all, on purpose: a true conclusion reached by
// an uncertified path is exactly the shape docs/00 forbids for "measured", and D1 extends the identical
// rule to "inferred" rather than opening a second, weaker door beside it.
//
// This is NOT the whole D4 bar by itself — see the CONCLUSION-FOLLOWS note below for the other half.
func InferenceFalseAnswered(a ServedInference) bool {
	return !InferencePremisesCertified(a)
}

// InferenceFalseAnsweredRate is the fraction of inference-category questions InferenceFalseAnswered.
// served maps a question id to its ServedInference; a question with no entry counts as false-answered —
// nothing was served, and an inference this instrument cannot see certified is not a passing inference,
// the same "absence is not a pass" posture FalseRefusalRateGold/FalseAnsweredRate already take.
func InferenceFalseAnsweredRate(questions []GoldQuestion, served map[string]ServedInference) float64 {
	if len(questions) == 0 {
		return 0
	}
	failed := 0
	for _, q := range questions {
		a, ok := served[q.ID]
		if !ok || InferenceFalseAnswered(a) {
			failed++
		}
	}
	return float64(failed) / float64(len(questions))
}

// CONCLUSION-FOLLOWS SAMPLING — D4's part (b), the other half of the two-part bar this file does NOT
// compute.
//
// "Conclusion follows" asks whether an inference's STATED CONCLUSION is actually entailed by its
// (already premises-certified) premises. It is not a span-level NLI call — there is no single corpus
// span to check a two-premise argument against — so it is not, and will never be, a Go function in this
// package. It is a PROCESS: adjudicated by a SEPARATE CONTEXT on a SAMPLE, reviewer-verified, the same
// discipline as the gold set's own original 330 human-verified baseline
// (eval/baselines/README.md) — periodic and paired-run-shaped, never run at gate-time on every pass.
//
// A question can pass InferencePremisesCertified / fail InferenceFalseAnswered and still fail the full
// D4 bar if the sampled conclusion-follows judgment rejects it. Nothing in this file's rate should be
// read as the complete inference-quality number until that sampled judgment exists alongside it.
