// Package gradelib is the Phase-E harness's counting seam (gates/phase-e-harness/CONTRACT.md §2): the
// per-case classification tally extracted out of eval/phase2/grade's main() so gates/phase-e-harness/tally
// can drive it with a synthetic accept/reject pattern, no ONNX runtime required.
//
// Tally takes NO label/model-identity parameter of any kind — by construction, the counting logic has no
// way to special-case which artifact set produced backs, which is what makes the harness's "one code path
// for both models" claim a property of the type signature, not a promise about today's if-statements.
package gradelib

type Case struct {
	ID                 string
	Claim              string
	Passage            string
	ExpectedVerdict    string // "accept" or "reject"
	Shape              string
	KnownInstrumentGap string
}

type ShapeTally struct {
	Correct int
	Total   int
}

// CaseRecord is ONE case's verdict, always emitted (correct or not) — a grade run must persist which
// cases failed, not just how many; a summary-only JSON dropped in /tmp cannot be re-diagnosed later.
type CaseRecord struct {
	CaseID     string `json:"case_id"`
	TrueLabel  string `json:"true_label"` // "accept" or "reject" — c.ExpectedVerdict, unchanged
	Prediction string `json:"prediction"` // "accept" or "reject" — what backs() returned
	Correct    bool   `json:"correct"`
}

type Result struct {
	Total             int
	Correct           int
	ExpectAcceptTotal int
	ExpectRejectTotal int
	FalseRefused      int // expected accept, got reject
	FalseAccepted     int // expected reject, got accept
	FalseRefusedRate  float64
	FalseAcceptedRate float64
	ByShape           map[string]ShapeTally
	Misses            []string
	PerCase           []CaseRecord // one row per case, same order as the input, always populated
}

// Tally scores every case in cases through backs (the veto decision — production code passes
// veto.ChunkBacksClaim bound to a real *entail.Client; a gate test passes a synthetic fake).
func Tally(cases []Case, backs func(passage, claim string) bool) Result {
	r := Result{ByShape: map[string]ShapeTally{}}

	for _, c := range cases {
		got := backs(c.Passage, c.Claim)
		wantAccept := c.ExpectedVerdict == "accept"
		verdict := "reject"
		if got {
			verdict = "accept"
		}
		isCorrect := got == wantAccept

		r.Total++
		st := r.ByShape[c.Shape]
		st.Total++

		if wantAccept {
			r.ExpectAcceptTotal++
		} else {
			r.ExpectRejectTotal++
		}

		if isCorrect {
			r.Correct++
			st.Correct++
		} else {
			r.Misses = append(r.Misses, c.ID+" (shape="+c.Shape+", want="+c.ExpectedVerdict+", got="+verdict+")")
			if wantAccept {
				r.FalseRefused++
			} else {
				r.FalseAccepted++
			}
		}
		r.ByShape[c.Shape] = st
		r.PerCase = append(r.PerCase, CaseRecord{
			CaseID: c.ID, TrueLabel: c.ExpectedVerdict, Prediction: verdict, Correct: isCorrect,
		})
	}

	if r.ExpectAcceptTotal > 0 {
		r.FalseRefusedRate = float64(r.FalseRefused) / float64(r.ExpectAcceptTotal)
	}
	if r.ExpectRejectTotal > 0 {
		r.FalseAcceptedRate = float64(r.FalseAccepted) / float64(r.ExpectRejectTotal)
	}
	return r
}
