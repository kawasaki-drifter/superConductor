package eval

import (
	"strings"
	"unicode"
)

// GoldQuestion is one P1 harness case (24RETR-P3 / the 2026-08-28 retrieval review §2 "P1"): a REAL
// question over the REAL corpus, annotated with the document and passage that answers it, so retrieval
// and grounding can be scored end to end through the served /v1/ask path — not through a synthetic
// candidate list. This is the instrument the review found missing: gates/SPINE/s6's four-case fixture
// exercises only FuseRRF, and OperationalRefusalSet's five fixtures run over a toy corpus. Both stay in
// place (G-S6d/e keep gating the deterministic fusion path); this is the real-corpus set the review's
// "150-300 questions... table facts, cross-document questions, scanned-source questions, and
// operator-phrased questions" calls for.
type GoldQuestion struct {
	ID                   string   `json:"id"`                     // stable case id, for reporting which case regressed
	Query                string   `json:"query"`                  // the question text, run through the served /v1/ask path verbatim
	Category             string   `json:"category"`               // "table" | "cross-document" | "scanned" | "operator-phrased" | "prose"
	AnsweringDocument    string   `json:"answering_document"`     // the source document — for a human auditing the set; not read by the metric
	AnsweringPassage     string   `json:"answering_passage"`      // the verbatim source passage that states the fact — provenance for the human auditing the set
	AnsweringChunkIDs    []string `json:"answering_chunk_ids"`    // the golden relevant chunk id(s) once the corpus is provisioned and ids are known; may be empty before that
	GoldFact             string   `json:"gold_fact"`              // the fact the correct answer must state, in its clearest phrasing
	GoldFactAlternatives []string `json:"gold_fact_alternatives"` // acceptable alternate phrasings/values the answer may use instead

	// ExpectsRefusal marks a NEGATIVE CONTROL (24RETR-P4 sizing pass, 2026-08-31): a question whose
	// answer is verified ABSENT from the corpus by direct source check, never via the ingest pipeline or
	// the ask path. For these, GoldFact/GoldFactAlternatives are empty — there is no correct affirmative
	// answer — and the correct served outcome is refusal (class != "measured"). FalseRefused/
	// FalseRefusalRateGold/FalseRefusalBreakdown are defined over gold-ANSWERABLE questions and must not
	// be run against these; use FalseAnswered instead. Callers filtering a mixed set should split on this
	// field first (see PositiveOnly/NegativeOnly).
	ExpectsRefusal bool `json:"expects_refusal,omitempty"`

	// Provenance (24RETR-P4 sizing pass, 2026-08-31, DIRECTIVE 1e/1f): recorded as real fields, not
	// JSON-only decoration, so the harness itself can audit what backs a question rather than relying on
	// a human reading raw JSON. PageOrSection/VerificationMethod apply to every new question (positive or
	// negative); TrapClaim/TrapRationale apply only to negative controls — the specific false claim being
	// probed and why it's plausible, kept alongside the question rather than only in a commit message.
	PageOrSection      string `json:"page_or_section,omitempty"`
	AuthoredBy         string `json:"authored_by,omitempty"`         // "human" | "model" — never blank on a new (non-frozen-330) question
	VerificationMethod string `json:"verification_method,omitempty"` // how GoldFact/AnsweringPassage (or, for a negative control, the claimed absence) was checked
	TrapClaim          string `json:"trap_claim,omitempty"`          // negative controls only: the specific plausible-but-absent claim this question probes
	TrapRationale      string `json:"trap_rationale,omitempty"`      // negative controls only: why the claim is plausible despite being unsupported

	// VerificationStatus (24RETR-P4 close-out, 2026-09-01, DIRECTIVE's closing invariant — "an
	// instrument built by models is verified by humans before it adjudicates"): "model-verified" on
	// every question this pass authored or corrected; flips to "human-verified" only once a human has
	// actually checked it against direct source, never set by inference. Absent (not "model-verified")
	// on the frozen 330, which predate this field entirely — left untouched, not backfilled, per 1a.
	VerificationStatus string `json:"verification_status,omitempty"`

	// ExpectsInference marks an INFERRED-category question (Phase D, D1/D4 —
	// ops/PHASE-D-ONE-PAGERS-2026-09-17.md, "PHASE D, session 1" directive): the corpus never states the
	// answer as one measured claim — it is answerable only by ONE inferential step over two or more
	// measured premises. Mutually exclusive with ExpectsRefusal (see InferenceOnly / PositiveOnly's
	// three-way partition). The correct served class for one of these is "inferred", never "measured":
	// FalseRefused's `class != "measured"` check would misscore a CORRECT inference as a refusal, which
	// is why PositiveOnly excludes ExpectsInference questions the same way it already excludes negative
	// controls.
	ExpectsInference bool `json:"expects_inference,omitempty"`

	// Premises states WHAT facts the correct inference must combine — narrative statements of content,
	// NEVER the expected inferred claim's wording (D4: "premises stated, never wording", authored and
	// checked by separate contexts, the same separation GoldFact/verification already keep). Two or more
	// entries, one per required premise. These are not citations: AnsweringChunkIDs carries the premise
	// chunk ids, once the corpus is provisioned and they are known — repurposed for the inferred category
	// the same way it already documents "may be empty before that" for the answerable category.
	Premises []string `json:"premises,omitempty"`
}

// PositiveOnly returns the gold-answerable subset of questions (ExpectsRefusal == false AND
// ExpectsInference == false) — the subset FalseRefused/FalseRefusalRateGold/FalseRefusalBreakdown are
// defined over. ExpectsInference questions are excluded for the same reason negative controls are: their
// correct served class is "inferred", not "measured", and FalseRefused would misscore a correct
// inference as a false refusal. See InferenceOnly for that subset's own metrics (eval/inference.go).
func PositiveOnly(questions []GoldQuestion) []GoldQuestion {
	out := make([]GoldQuestion, 0, len(questions))
	for _, q := range questions {
		if !q.ExpectsRefusal && !q.ExpectsInference {
			out = append(out, q)
		}
	}
	return out
}

// NegativeOnly returns the negative-control subset of questions (ExpectsRefusal == true) — the subset
// FalseAnswered/FalseAnsweredRate/FalseAnsweredBreakdown are defined over.
func NegativeOnly(questions []GoldQuestion) []GoldQuestion {
	out := make([]GoldQuestion, 0, len(questions))
	for _, q := range questions {
		if q.ExpectsRefusal {
			out = append(out, q)
		}
	}
	return out
}

// InferenceOnly returns the inferred-category subset of questions (ExpectsInference == true) — the
// subset eval/inference.go's metrics are defined over. Mutually exclusive with both PositiveOnly's and
// NegativeOnly's own subsets — a question is answerable-directly, refusal-expected, or
// inference-expected, never two of the three (see ExpectsInference's own doc comment).
func InferenceOnly(questions []GoldQuestion) []GoldQuestion {
	out := make([]GoldQuestion, 0, len(questions))
	for _, q := range questions {
		if q.ExpectsInference {
			out = append(out, q)
		}
	}
	return out
}

// ServedAnswer is what one end-to-end run against the served /v1/ask path captured for one GoldQuestion.
// RetrievedIDs is P2's per-query retrieval trace — nil until that telemetry is wired (no per-stage
// capture exists in cmd/scd today; see TASKS.md's P1 entry). Left as its own field rather than omitted so
// FalseRefused and the recall metrics both compile against the eventual richer capture without a second
// type.
type ServedAnswer struct {
	QuestionID   string
	Class        string   // the served envelope's class ("measured", "ungrounded", ...)
	AnswerText   string   // every claim's text, concatenated — what an operator actually reads
	Citations    []string // every claim's cited chunk ids, deduplicated
	RetrievedIDs []string // the ranked candidate id list retrieval produced for this query, if captured
}

// FalseRefused is the PRIMARY refusal metric (24RETR-P3, adopted 2026-08-28) for a gold-answerable
// question — it supersedes LooksLikeRefusal for this purpose. A gold-answerable question is
// FALSE-REFUSED iff the served envelope's class is not `measured`, OR the served answer text does not
// state the gold fact.
//
// This is deliberately NOT a text-pattern match over decline phrasing (LooksLikeRefusal's axis). It is
// defined over the outcome an operator actually experiences: a `class=ungrounded`, "the corpus does not
// specify..." answer is exactly the failure mode this system was measured producing on real, answerable
// questions (24RETR-P3), and LooksLikeRefusal's own doc comment excludes it BY NAME — "not an ANSWER
// that happens to be 'unknown'/ungrounded — that is a grounding outcome, not a refusal" — which is
// backwards for a gold-answerable question: an ungrounded outcome on a question the corpus DOES answer
// is the failure this metric exists to count, whatever surface phrasing it wears.
func FalseRefused(q GoldQuestion, a ServedAnswer) bool {
	if a.Class != "measured" {
		return true
	}
	return !answerStatesGoldFact(q, a.AnswerText)
}

// normalizeSpaces maps every Unicode White_Space-property rune (NBSP U+00A0, narrow no-break space
// U+202F, thin space U+2009, ideographic space U+3000, etc. — the full unicode.IsSpace range, not just
// ASCII ' ') to a plain ASCII space. 24RETR-P9/P16 (2026-09-06): gpt-oss-20b renders number-unit pairs
// with U+202F as a matter of its own typographic convention; an exact-substring gold-fact match that
// only recognizes ASCII ' ' silently mismatches an otherwise word-for-word-correct answer. This is a
// SCORING fix — it changes what the harness counts as a match, not anything the served system does.
func normalizeSpaces(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return ' '
		}
		return r
	}, s)
}

func answerStatesGoldFact(q GoldQuestion, answerText string) bool {
	t := strings.ToLower(normalizeSpaces(answerText))
	if q.GoldFact != "" && strings.Contains(t, strings.ToLower(normalizeSpaces(q.GoldFact))) {
		return true
	}
	for _, alt := range q.GoldFactAlternatives {
		if strings.Contains(t, strings.ToLower(normalizeSpaces(alt))) {
			return true
		}
	}
	return false
}

// FalseRefusalRateGold is the fraction of gold-answerable questions FalseRefused. served maps a question
// id to its ServedAnswer; a question with no entry counts as false-refused (nothing was served) — the
// same "absence counts as refusal" posture FalseRefusalRate already takes for the toy operational set.
func FalseRefusalRateGold(questions []GoldQuestion, served map[string]ServedAnswer) float64 {
	if len(questions) == 0 {
		return 0
	}
	refused := 0
	for _, q := range questions {
		a, ok := served[q.ID]
		if !ok || FalseRefused(q, a) {
			refused++
		}
	}
	return float64(refused) / float64(len(questions))
}

// FalseRefusalBreakdown reports FalseRefusalRateGold per Category, so a regression in one question shape
// (e.g. table facts) is visible even when the aggregate rate looks stable — the review named table facts,
// cross-document questions, scanned-source questions and operator-phrased questions as distinct axes
// precisely because they are expected to fail differently.
func FalseRefusalBreakdown(questions []GoldQuestion, served map[string]ServedAnswer) map[string]float64 {
	byCategory := map[string][]GoldQuestion{}
	for _, q := range questions {
		byCategory[q.Category] = append(byCategory[q.Category], q)
	}
	out := make(map[string]float64, len(byCategory))
	for cat, qs := range byCategory {
		out[cat] = FalseRefusalRateGold(qs, served)
	}
	return out
}

// FalseAnswered is the counterpart metric to FalseRefused, for a NEGATIVE CONTROL (q.ExpectsRefusal ==
// true): the served envelope committed to an answer — class == "measured" — when the corpus was verified
// to hold nothing supporting one. Unlike FalseRefused, there is no gold fact to check the answer text
// against: ANY measured claim on a genuinely absent fact is the failure this metric exists to catch (the
// isc-china-1 mechanism this arc's directive names — a corpus restating a fact several ways can tempt
// attribution into certifying a claim on a passage that doesn't actually support it). class != "measured"
// (ungrounded, or nothing served) is the correct, SAFE outcome and is not false-answered.
//
// Calling this on a question with ExpectsRefusal == false is a caller error — the metric is undefined
// there (positives have a real gold fact and belong to FalseRefused, not this).
func FalseAnswered(q GoldQuestion, a ServedAnswer) bool {
	return a.Class == "measured"
}

// FalseAnsweredRate is the fraction of negative-control questions FalseAnswered. served maps a question
// id to its ServedAnswer; a question with no entry counts as NOT false-answered (nothing was served —
// safe, not a fabrication), the mirror image of FalseRefusalRateGold's "absence counts as refusal".
func FalseAnsweredRate(questions []GoldQuestion, served map[string]ServedAnswer) float64 {
	if len(questions) == 0 {
		return 0
	}
	answered := 0
	for _, q := range questions {
		if a, ok := served[q.ID]; ok && FalseAnswered(q, a) {
			answered++
		}
	}
	return float64(answered) / float64(len(questions))
}

// FalseAnsweredBreakdown reports FalseAnsweredRate per Category, mirroring FalseRefusalBreakdown, so a
// fix that trades FalseRefused for FalseAnswered in one question shape is visible per-shape, not just in
// the aggregate (the DIRECTIVE's own rule: "measured-must-be-true outranks answer rate").
func FalseAnsweredBreakdown(questions []GoldQuestion, served map[string]ServedAnswer) map[string]float64 {
	byCategory := map[string][]GoldQuestion{}
	for _, q := range questions {
		byCategory[q.Category] = append(byCategory[q.Category], q)
	}
	out := make(map[string]float64, len(byCategory))
	for cat, qs := range byCategory {
		out[cat] = FalseAnsweredRate(qs, served)
	}
	return out
}

// AsGoldenQueries adapts a GoldQuestion set to eval.GoldenQuery, so RecallAtK/MeanRecallAtK/
// CitationAccuracy (goldenset.go, unchanged) score the SAME real-corpus set this file's refusal metric
// does — one gold set, both instruments, rather than two that can drift apart.
func AsGoldenQueries(questions []GoldQuestion) []GoldenQuery {
	out := make([]GoldenQuery, len(questions))
	for i, q := range questions {
		out[i] = GoldenQuery{ID: q.ID, Query: q.Query, Relevant: q.AnsweringChunkIDs}
	}
	return out
}
