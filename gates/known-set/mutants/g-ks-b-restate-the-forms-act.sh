#!/usr/bin/env sh
# MUTANT (G-KS-b, leg 3 — THE ACT AT BOTH ASSEMBLY SITES) — `24GROUND-P5` PUT BACK VERBATIM.
#
# `DerivedFrom` stops deriving and hand-restates the acceptance rule: two SINGLE-STEP normalisations, twenty
# lines under an enumeration that COMPOSES them into four. That is the code that shipped, and it shipped
# already out of step — of the 90 strings this package accepts as a citation of one id, the restatement
# recognised 10, so 80 plants collided invisibly (r40 §1, prover pass 71). The victim keeps its place in
# `known` and `dropped` stays EMPTY, so every assertion phrased over the known-set passes while the fact
# leaves the answer as `ungrounded` and the report as the literal `UNKNOWN`.
#
# THE LAW THE OLD BODY DECLARED WAS TRUE AND ITS DOMAIN WAS WRONG, which is why this is worth freezing: the
# antisymmetry survived 8,100 pairs under both the prover and the reviewer. Checking the algebra and stopping
# would have cleared it. A fix at one site is a hypothesis about a CLASS, and that one covered one shape of
# the class it named.
#
# ITS MUTATION IS `g-ks-b-restate-the-forms`' MUTATION AND THE DUPLICATION IS DELIBERATE — the unit's own
# precedent (`g-ks-a-admit-collision` / `-report`, r40), and it is recorded rather than hidden.
#
# LEG 3 CANNOT HAVE A DEFECT OF ITS OWN, and that was MEASURED at this acceptance rather than assumed. Leg 3
# reds only when a form the resolver ACCEPTS for the victim is admitted beside it AND the loss is silent —
# and every such state is a strict subset of leg 2's, which quantifies over all accepted forms rather than
# one representative. Two candidate leg-3-only mutations were applied and both left it GREEN: narrowing the
# acceptance rule (`trimmed := cite`) makes the plant resolve to ITSELF, which reds leg 0 instead and is
# `g-ks-b-narrow-the-axis`; and swapping the survivor reds leg 2's survivor clause first.
#
# SO WHAT THIS MUTANT CERTIFIES IS NOT A SECOND DEFECT — IT IS THAT THE DEFECT REACHES THE ACT. Leg 2 reads
# the resolver's verdict; leg 3 carries the same input through `AssembleAnswer` and `AssembleReport` to the
# records an operator actually reads, and asserts the answer downgrades to a record BYTE-IDENTICAL to one
# built against a corpus that never held the victim. A resolver verdict is not yet a harm; this is the
# separate claim, and a gate whose only certification came through a sibling arm would be a gate whose
# reach nothing measured.
set -eu

f="api/grounding/grounding.go"
[ -f "${f}" ] || { echo "g-ks-b-restate-the-forms-act: ${f} missing" >&2; exit 1; }

# THE ROT PRE-CHECK ANCHORS ON THE SAME TEXT THE MUTATION ANCHORS ON — one anchor, one check (H-b41-2).
BEFORE='	for _, form := range citationForms(derived) {
		if form == canonical {
			return true
		}
	}
	return false
}
'
if [ "$(BEFORE="${BEFORE}" perl -0ne 'my $n = () = /\Q$ENV{BEFORE}\E/g; print "$n\n"' "${f}")" != "1" ]; then
    echo "g-ks-b-restate-the-forms-act: DerivedFrom's body is not where this mutant expects it — ROTTED" >&2
    exit 1
fi

BEFORE="${BEFORE}" \
AFTER='	// MUTANT g-ks-b-restate-the-forms-act: the acceptance rule restated instead of derived — two
	// single-step forms where citationForms composes four. 24GROUND-P5, verbatim.
	return derived == CiteLabel(canonical) || strings.TrimSpace(derived) == canonical
}
' \
perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"

grep -qF 'MUTANT g-ks-b-restate-the-forms-act' "${f}" || {
    echo "g-ks-b-restate-the-forms-act: marker absent" >&2; exit 1; }
if [ "$(grep -cF 'return derived == CiteLabel(canonical) || strings.TrimSpace(derived) == canonical' "${f}")" != "1" ]; then
    echo "g-ks-b-restate-the-forms-act: the restatement was not written exactly once — the mutation did not land" >&2
    exit 1
fi
if [ "$(grep -cF 'for _, form := range citationForms(derived) {' "${f}")" != "0" ]; then
    echo "g-ks-b-restate-the-forms-act: the derivation survived — the mutation did not land" >&2
    exit 1
fi
# GUARD THE DIFF. The RESOLVER must be untouched: this mutant moves the COLLISION relation only. If
# citationForms or resolutionCandidates changed too, leg 0's floor would red and the finding leg would be
# certified by a different defect than the one it names.
if ! grep -qF 'for _, candidate := range citationForms(cite) {' "${f}"; then
    echo "g-ks-b-restate-the-forms-act: over-applied — resolutionCandidates was disturbed" >&2
    exit 1
fi
if ! grep -qF 'if inner, wrapped := unwrapCiteLabel(trimmed); wrapped {' "${f}"; then
    echo "g-ks-b-restate-the-forms-act: over-applied — the acceptance enumeration was disturbed" >&2
    exit 1
fi
# The self-pair guard must survive: DerivedFrom(x, x) is false, and the single sweep depends on it.
if ! grep -qF 'if derived == canonical {' "${f}"; then
    echo "g-ks-b-restate-the-forms-act: over-applied — the reflexive guard was disturbed" >&2
    exit 1
fi
if ! buildout=$(go build ./api/grounding/ ./services/guard/ ./cmd/scd/ 2>&1); then
    echo "g-ks-b-restate-the-forms-act: the mutated tree DOES NOT COMPILE" >&2
    echo "${buildout}" >&2
    exit 1
fi
exit 0
