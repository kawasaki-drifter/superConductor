#!/usr/bin/env sh
# MUTANT (G-ABSSCO-i, 24GROUND-P64 continued) -- revert assertsAbsence's IMPERSONAL-shape branch to
# require axis 2 (self-reference, including this unit's own absenceScopeNounRE structural widening) in the
# SAME clause as the matched absence verb, undoing exactly the widening amendment #2's fix introduced
# (claimHasSelfReference, computed once over every clause, back down to clauseHasSelfReference(clause),
# the single-clause check). Under this mutant, "This includes the source material; no successor to the
# appliance is mentioned." splits (on the semicolon, identically to a comma) into a self-reference clause
# ("This includes the source material") and a SEPARATE impersonal absence-verb clause carrying no
# self-reference of its own, so the claim is wrongly let through uncapped. (a)-(h) stay green under this
# mutant: none of their fixtures splits an impersonal shape's self-reference into an INDEPENDENT PRECEDING
# CLAUSE, semicolon-separated, from its own absence verb -- which is exactly why (i) exists. Shares its
# product-code target with gates/grounding-absence-cap's own G-ABSCAP-i mutant and with this unit's own
# sibling G-ABSSCO-g/-h/-j mutants.
#
# RE-ANCHORED (amendment #6, 24GROUND-P66, same re-point as G-ABSCAP-g's own mutant file, read there for
# the full reasoning): the old target `if claimHasSelfReference {` no longer exists; the re-anchor mutates
# the new call site's second argument instead, same intent, confirmed not to touch (n)/(o).
set -eu
f=cmd/scd/attribute.go

n="$(grep -c 'if impersonalClauseAssertsSelfSilence(clause, claimHasSelfReference) {' "${f}")"
if [ "${n}" -ne 1 ]; then
    echo "g-absco-i-revert-impersonal-clause-scope: expected exactly one impersonal-branch call site in" >&2
    echo "                                           ${f}; found ${n}. assertsAbsence has been reshaped" >&2
    echo "                                           -- re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/if impersonalClauseAssertsSelfSilence\(clause, claimHasSelfReference\) \{/if impersonalClauseAssertsSelfSilence(clause, clauseHasSelfReference(clause)) {/' "${f}"

if grep -qF 'if impersonalClauseAssertsSelfSilence(clause, claimHasSelfReference) {' "${f}"; then
    echo "g-absco-i-revert-impersonal-clause-scope: the claim-wide argument survived -- mutation did not" >&2
    echo "                                           apply" >&2
    exit 1
fi
if ! grep -qF 'if impersonalClauseAssertsSelfSilence(clause, clauseHasSelfReference(clause)) {' "${f}"; then
    echo "g-absco-i-revert-impersonal-clause-scope: no clause-scoped call site found -- mutation did not" >&2
    echo "                                           apply as expected." >&2
    exit 1
fi
exit 0
