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

// Validate checks EACH claim independently and returns every violation, in claim order.
//
// Per-claim, not per-answer: there is no "≥ N% cited ⇒ pass" whole-answer shortcut. A report is
// only as honest as its least-grounded line, and a confabulated line hides best among cited ones.
//
// The rules, exactly as the contract and docs pin them:
//
//   - A citation naming an id absent from known is DANGLING and fails, whatever the claim's class
//     — a footnote pointing at nothing (docs/04 #3 for citations).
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
			violations = append(violations, Violation{
				ClaimIndex: i,
				Reason:     fmt.Sprintf("dangling citation: id %q is not in the known-set", id),
			})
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

// firstDangling reports the first citation whose id is not present-and-true in known. Absent id
// and present-but-false both dangle; that is what makes an empty known-set reject rather than
// wave everything through.
func firstDangling(citations []string, known KnownSet) (bool, string) {
	for _, id := range citations {
		if !known[id] {
			return true, id
		}
	}
	return false, ""
}
