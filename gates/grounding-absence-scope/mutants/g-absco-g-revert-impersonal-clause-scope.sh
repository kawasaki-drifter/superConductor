#!/usr/bin/env sh
# MUTANT (G-ABSSCO-g, 24GROUND-P64) -- revert assertsAbsence's IMPERSONAL-shape branch to require axis 2
# (self-reference, including this unit's own absenceScopeNounRE structural widening) in the SAME clause as
# the matched absence verb, undoing exactly the widening this amendment's fix introduced
# (claimHasSelfReference, computed once over every clause, back down to clauseHasSelfReference(clause),
# the single-clause check). Under this mutant, a corpus-silence claim whose own self-reference phrase is
# fronted into a separate clause from its impersonal absence verb ("Looking at these documents, no
# successor to the appliance is mentioned.") has that self-reference invisible to the clause the switch is
# actually looking at, so the claim is wrongly let through uncapped -- reopening (a)'s own live-measured
# shape exactly as 24GROUND-P64 found it. (a)-(f) stay green under this mutant: none of their fixtures
# splits an impersonal shape's self-reference into a different clause from its own absence verb, which is
# exactly why (g)/(h) exist. Shares its product-code target with gates/grounding-absence-cap's own
# G-ABSCAP-g mutant and with this unit's own sibling G-ABSSCO-h mutant -- one function, one fix, same
# precedent as amendment #1's G-ABSCAP-f/G-ABSSCO-f pair sharing a target across sibling units.
#
# RE-ANCHORED (amendment #6, 24GROUND-P66, same re-point as G-ABSCAP-g's own mutant file, read there for
# the full reasoning): the old target `if claimHasSelfReference {` no longer exists -- amendment #6
# replaced it with `impersonalClauseAssertsSelfSilence(clause, claimHasSelfReference)` to make room for
# the referent-aware (n)/(o) rows. The re-anchor mutates that call site's second argument instead, same
# intent, confirmed not to touch (n)/(o) (their governed object is non-empty, so the mutated argument is
# never read on their path).
set -eu
f=cmd/scd/attribute.go

n="$(grep -c 'if impersonalClauseAssertsSelfSilence(clause, claimHasSelfReference) {' "${f}")"
if [ "${n}" -ne 1 ]; then
    echo "g-absco-g-revert-impersonal-clause-scope: expected exactly one impersonal-branch call site in" >&2
    echo "                                           ${f}; found ${n}. assertsAbsence has been reshaped" >&2
    echo "                                           -- re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/if impersonalClauseAssertsSelfSilence\(clause, claimHasSelfReference\) \{/if impersonalClauseAssertsSelfSilence(clause, clauseHasSelfReference(clause)) {/' "${f}"

if grep -qF 'if impersonalClauseAssertsSelfSilence(clause, claimHasSelfReference) {' "${f}"; then
    echo "g-absco-g-revert-impersonal-clause-scope: the claim-wide argument survived -- mutation did not" >&2
    echo "                                           apply" >&2
    exit 1
fi
if ! grep -qF 'if impersonalClauseAssertsSelfSilence(clause, clauseHasSelfReference(clause)) {' "${f}"; then
    echo "g-absco-g-revert-impersonal-clause-scope: no clause-scoped call site found -- mutation did not" >&2
    echo "                                           apply as expected." >&2
    exit 1
fi
exit 0
