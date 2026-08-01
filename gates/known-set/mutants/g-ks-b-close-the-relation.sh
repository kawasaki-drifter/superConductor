#!/usr/bin/env sh
# MUTANT (G-KS-b, leg 4 — A RELATION THAT IS TOO WIDE) — THE TRANSITIVE CLOSURE.
#
# `citationForms` is re-applied to its own output, so the enumeration becomes a closure: `[[X]]` reaches
# `[X]` reaches `X`, and a legal corpus id is refused for its SHAPE when planted beside the victim. That is
# over-refusal — what `CitableID` exists not to do (`24GROUND-P1`, `docs/01` §7) — arriving through the
# collision relation, which is derived from this enumeration and so widens with it.
#
# THIS IS THE MUTATION THIS UNIT WAS BLIND TO, AND IT IS WHY LEG 4 EXISTS. `./CONTRACT.md` §3b claimed in
# bold that recursing the normalisation "reds `G-KS-a` arm 4 and the builder's own tests". Builder b41
# APPLIED IT (§4, D3 and D3b) and measured: `gates/known-set` 10/10 GREEN, `gates/L3` 5/5 GREEN,
# `gates/verb-cite` GREEN — every gate in the tree green over a legal id refused for how it looks. The
# contract's coverage claim was a false specification of its own gate, and this file is the half of the
# repair that executes.
#
# IT IS ALSO THE MOST LIKELY WRONG FIX FOR THIS ROW, which is the test of a mutant that matters: r40 wrote
# the closure FIRST and had to measure its way out of it. "Normalise until it stops changing" is what a
# careful engineer reaches for, and it is wrong here for a reason only the product's own declaration
# carries — `ResolveCitation` unwraps ONCE, so `[[X]]` designates nothing and collides with nothing.
set -eu

f="api/grounding/grounding.go"
[ -f "${f}" ] || { echo "g-ks-b-close-the-relation: ${f} missing" >&2; exit 1; }

# THE ROT PRE-CHECK ANCHORS ON THE SAME TEXT THE MUTATION ANCHORS ON — one anchor, one check (H-b41-2).
BEFORE='	if inner, wrapped := unwrapCiteLabel(trimmed); wrapped {
		add(inner)
		add(strings.TrimSpace(inner))
	}
'
if [ "$(BEFORE="${BEFORE}" perl -0ne 'my $n = () = /\Q$ENV{BEFORE}\E/g; print "$n\n"' "${f}")" != "1" ]; then
    echo "g-ks-b-close-the-relation: the unwrap composition is not where this mutant expects it — ROTTED" >&2
    exit 1
fi

BEFORE="${BEFORE}" \
AFTER='	if inner, wrapped := unwrapCiteLabel(trimmed); wrapped {
		add(inner)
		add(strings.TrimSpace(inner))
		// MUTANT g-ks-b-close-the-relation: normalise until it stops changing. It terminates —
		// every form is strictly shorter — and it makes [[X]] a citation of X.
		for _, deeper := range citationForms(strings.TrimSpace(inner)) {
			add(deeper)
		}
	}
' \
perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"

grep -qF 'MUTANT g-ks-b-close-the-relation' "${f}" || {
    echo "g-ks-b-close-the-relation: marker absent" >&2; exit 1; }
if [ "$(grep -cF 'for _, deeper := range citationForms(strings.TrimSpace(inner)) {' "${f}")" != "1" ]; then
    echo "g-ks-b-close-the-relation: the recursion was not written exactly once — the mutation did not land" >&2
    exit 1
fi
# GUARD THE DIFF. The one-unwrap forms must SURVIVE beside the recursion: this mutant WIDENS the enumeration
# and removes nothing. If a form went missing, leg 0's floor would red and this would be certifying a
# narrowing while claiming to certify a widening — the two failure directions of KS-2 confused for each other.
if ! grep -qF 'forms := []string{cite}' "${f}"; then
    echo "g-ks-b-close-the-relation: over-applied — the verbatim form was disturbed" >&2
    exit 1
fi
if ! grep -qF 'trimmed := strings.TrimSpace(cite)' "${f}"; then
    echo "g-ks-b-close-the-relation: over-applied — the trimmed form was disturbed" >&2
    exit 1
fi
# The relation must still be DERIVED from the enumeration, or the widening would not reach the set builder
# at all and the drop this mutant is about would never happen.
if ! grep -qF 'for _, form := range citationForms(derived) {' "${f}"; then
    echo "g-ks-b-close-the-relation: over-applied — DerivedFrom no longer derives from the enumeration" >&2
    exit 1
fi
# And the de-duplication must survive, or the recursion would append forever rather than close.
if ! grep -qF 'for _, seen := range forms {' "${f}"; then
    echo "g-ks-b-close-the-relation: over-applied — the form de-duplication was disturbed" >&2
    exit 1
fi
if ! buildout=$(go build ./api/grounding/ ./services/guard/ ./cmd/scd/ 2>&1); then
    echo "g-ks-b-close-the-relation: the mutated tree DOES NOT COMPILE" >&2
    echo "${buildout}" >&2
    exit 1
fi
exit 0
