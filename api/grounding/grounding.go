// Package grounding is the governance algebra over the record's provenance classes
// (docs/02-DELIVERABLES.md §D-SPINE S.2 & S.3, docs/01-ARCHITECTURE.md §7, docs/00-PRODUCT.md §3).
//
// It owns two independent guardrails over api/envelope's four classes:
//
//   - S.2 grounding validation (this file): PER-CLAIM, not per-answer. One uncited grounded
//     assertion fails even if every other claim is cited, and a citation nobody can resolve is a
//     fabricated footnote. The other half is just as load-bearing: a claim marked "general
//     reasoning, not grounded" needs no citation and must NOT be rejected — over-refusal breaks
//     ANSWER's most common case (docs/01 §7).
//   - S.3 provenance non-laundering (provenance.go): no class launders UP into a more
//     authoritative one.
//
// Implemented to gates/SPINE/CONTRACT.md, written without reading this file. Python-free by
// living under api/ (docs/05 §2) — the core reasons about grounding without a runtime.
package grounding

import (
	"fmt"
	"strings"

	"superconductor/api/envelope"
)

// Claim is one assertion in an answer or report, with the ids it cites and its provenance class.
// Citations index into some id space; an empty slice means the claim is uncited.
type Claim struct {
	Text      string
	Citations []string
	Class     envelope.Class
}

// KnownSet is the union of every VALID id across every id space in play. The caller supplies it
// whole: if it does not cover an id space, valid citations into that space read as dangling.
//
// An empty set is NOT "everything valid" — it is "nothing is known", so every citation into it
// dangles. Treating empty as a wildcard is the forbidden vacuity (CONTRACT §S.2).
type KnownSet map[string]bool

// Violation names a failing claim by index and why. The Reason is for the audit record.
type Violation struct {
	ClaimIndex int
	Reason     string
}

// CitableID reports whether id is an IDENTIFIER at all — something an operator could follow to a source.
// It is obligation L3.3-5 (gates/L3/CONTRACT.md §L3.3 amendment, OPEN-FINDINGS 24GROUND-P1).
//
// MEMBERSHIP IN A KnownSet IS NECESSARY AND NOT SUFFICIENT, and that is the whole finding. `known[""]` is
// `true` when an empty id is in the set, so a guard that counts surviving citations sees one and a Measured
// claim ships corpus-grounded with a footnote pointing at nothing — docs/04 #3, reached WITHOUT ever leaving
// `known`. The id space was assumed to contain only ids: sqlite permits the empty string in a TEXT PRIMARY
// KEY, the store's own reader hands the row back, and nothing between there and the class decision asked the
// question.
//
// WHY TrimSpace AND NOT `id != ""`. The latter is not wrong, it is SHORT — and the difference is one space in
// a hand-edited corpus or a trailing newline from a text pipeline. A citation made of whitespace is not
// something an operator can follow, and a fix that special-cases the empty string leaves it.
//
// AND WHY IT STOPS THERE, because a predicate that rejects too much is the same defect wearing the other hat
// (docs/01 §7's over-refusal): an appliance that can never report anything measured has no reason to hold a
// corpus. This does not police an id's FORM — the sanctioned ingester writes a 64-hex sha256
// (ingestion/ingest.py), but a corpus the product did not write may legitimately use any non-blank scheme, and
// inventing a format rule here would be freezing architecture docs/ does not pin.
func CitableID(id string) bool { return strings.TrimSpace(id) != "" }

// Citable reports whether a citation may be EMITTED: it must be an identifier, and it must be known.
//
// IT EXISTS SO THAT THERE IS EXACTLY ONE COPY OF THE RULE. Before 24GROUND-P1 the rule was `known[cite]`
// written out informally at three sites — Validate below, services/agent's AssembleAnswer and its
// AssembleReport — and the defect was reachable at every one of them because none of them was the place the
// rule lived. A guardrail duplicated per consumer is a guardrail each consumer can drift from silently, which
// is what the gates/L3 contract's own note about `CanCiteAs` having no production caller is describing.
func Citable(id string, known KnownSet) bool { return CitableID(id) && known[id] }

// --- the citation LABEL: what the model is invited to quote, and what that quote resolves to -------
//
// THE INVITATION AND THE ACCEPTANCE ARE ONE OBJECT, HERE, OR THEY DRIFT. The corpus context offers each
// retrieved chunk to the model under a rendered label; the model quotes that label back; the algebra
// then decides whether the quote names a known chunk. Those are a RENDER and a RECOGNISE of the same
// thing, and while they lived in two packages that never referred to each other they disagreed —
// services/guard rendered `[<id>] <text>` and api/grounding accepted only `<id>`, so a model that
// copied the id EXACTLY AS THE PRODUCT DISPLAYED IT was told its citation named nothing.
//
// MEASURED, not reasoned (24GROUND-P2, REPORT-24GROUND-P2-builder.md §2): asked one question whose
// answer is in the corpus, olmo3-instruct:7b returned
// `"citations":["[d45c2858…]","[782b40d4…]","[6e48a934…]","[ecafc2e4…]"]` — four ids, every one of them
// correct to the character, every one of them DROPPED, and the answer downgraded to `ungrounded`
// against a corpus that contained it. This is docs/04's check-then-use shape on a citation: the same
// NAME rendered two ways, compared as if it were the same OBJECT.
//
// The delimiters are declared ONCE, below, and both directions are derived from them, so the property
// `ResolveCitation(CiteLabel(id), known) == id` holds by construction rather than by two authors
// agreeing. That property is what this fix relies on to hold ACROSS DRAWS: nothing about it is
// sampled, so a model that quotes the label wins on every draw or on none.
const (
	citeOpen  = "["
	citeClose = "]"
)

// CiteLabel renders a citable id as the model SEES it in the corpus context — the invitation to cite.
// services/guard's context renderer calls this rather than formatting brackets of its own, because a
// second place that knows the label's shape is a second place that can drift from the acceptance below.
func CiteLabel(id string) string { return citeOpen + id + citeClose }

// ResolveCitation maps a citation string the model RETURNED to the known id it designates, reporting
// ok=false when it designates nothing. It is the acceptance half of CiteLabel.
//
// IT RESOLVES, IT NEVER INVENTS. Its codomain is exactly `known` — the chunks the product itself
// retrieved and put in the model's context — so no path through it can produce a citation to something
// outside the known-set, and a claim it cannot resolve is dropped exactly as before. It is a pure
// function of its arguments: no model, no corpus text, no similarity, nothing sampled.
//
// TWO FORMS, AND WHY IT STOPS THERE. The bare id is form one. The LABEL THIS PACKAGE ITSELF RENDERS is
// form two — the product accepting its own output back. Surrounding whitespace is tolerated on both
// because the model emits the label inside prose and a trailing newline is not a different citation.
// Nothing else is accepted, and in particular NO similarity, prefix or fuzzy match: those would let a
// citation designate a chunk the model never named, which is a fabricated source (docs/00 §2) wearing
// the costume of a fix. A citation this function cannot resolve is still DANGLING and still dropped.
func ResolveCitation(cite string, known KnownSet) (string, bool) {
	id := strings.TrimSpace(cite)
	if Citable(id, known) {
		return id, true
	}
	// The product's own rendering, handed back. Unwrapped with the SAME delimiters CiteLabel adds —
	// the unwrap is not allowed to know a bracket independently of the render.
	if strings.HasPrefix(id, citeOpen) && strings.HasSuffix(id, citeClose) && len(id) > len(citeOpen)+len(citeClose) {
		inner := strings.TrimSpace(id[len(citeOpen) : len(id)-len(citeClose)])
		if Citable(inner, known) {
			return inner, true
		}
	}
	return "", false
}

// Validate checks EACH claim independently and returns every violation, in claim order.
//
// Per-claim, not per-answer: there is no "≥ N% cited ⇒ pass" whole-answer shortcut. A report is
// only as honest as its least-grounded line, and a confabulated line hides best among cited ones.
//
// The rules, exactly as the contract and docs pin them:
//
//   - A citation naming an id absent from known is DANGLING and fails, whatever the claim's class
//     — a footnote pointing at nothing (docs/04 #3 for citations). So is a citation that is not an
//     IDENTIFIER, even when the known-set contains it: see CitableID. An empty or whitespace-only
//     entry is a footnote pointing at nothing that happens to be MEMBERS of the id space, and the
//     two are the same defect (obligation L3.3-5, OPEN-FINDINGS 24GROUND-P1).
//   - A MEASURED claim with no citation fails — a corpus-grounded fact must name its source.
//   - An UNGROUNDED claim needs no citation and is never flagged for lacking one (docs/01 §7:
//     the policy is NEITHER refuse NOR fabricate — answer, and say so).
//   - inferred and computed are NOT flagged for a missing citation: their citation duty is a
//     design point docs/ does not settle, so this gate deliberately does not freeze it (recorded
//     as a hole in CONTRACT §S.2). It bites only where docs is unambiguous; S.3 is what stops any
//     class being presented AS measured.
//
// A dangling citation and a missing citation are distinct: a measured claim can only be one or
// the other (dangling requires a citation to exist), so a claim yields at most one violation here.
func Validate(claims []Claim, known KnownSet) []Violation {
	var violations []Violation
	for i, c := range claims {
		if dangling, id := firstDangling(c.Citations, known); dangling {
			// The two reasons are distinguished because the audit record is what an operator reads to decide
			// what to DO: "not in the known-set" points at retrieval, and "not an identifier" points at the
			// corpus. One remedy is re-running a query; the other is a row nothing should have written.
			reason := fmt.Sprintf("dangling citation: id %q is not in the known-set", id)
			if !CitableID(id) {
				reason = fmt.Sprintf("ill-formed citation: %q is not an identifier, so it names no source "+
					"whatever the known-set says about it", id)
			}
			violations = append(violations, Violation{ClaimIndex: i, Reason: reason})
			continue
		}
		if c.Class == envelope.Measured && len(c.Citations) == 0 {
			violations = append(violations, Violation{
				ClaimIndex: i,
				Reason:     "uncited measured claim: a corpus-grounded fact must name its source",
			})
		}
	}
	return violations
}

// firstDangling reports the first citation that may not be emitted. Absent id and present-but-false both
// dangle — that is what makes an empty known-set reject rather than wave everything through — and so does an
// entry that is not an identifier, however present it is.
//
// It asks Citable rather than `known[id]` for the reason Citable exists: the rule has one home now.
func firstDangling(citations []string, known KnownSet) (bool, string) {
	for _, id := range citations {
		if !Citable(id, known) {
			return true, id
		}
	}
	return false, ""
}
