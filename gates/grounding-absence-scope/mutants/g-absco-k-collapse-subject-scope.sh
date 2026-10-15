#!/usr/bin/env sh
# MUTANT (G-ABSSCO-k, 24GROUND-P65) -- this unit's own instance of G-ABSCAP-k's mutant, on the shared
# product-code target. Revert the active-transitive branch's self-reference check from
# activeTransitiveSubject(clause) back to the whole-clause clauseHasSelfReference(clause) this
# amendment's fix narrowed it from. Under this mutant, "The appliance's warranty card does not mention a
# service hotline among these documents." has no comma/semicolon to split on, so the whole-clause check
# sees "these documents" trailing after the absence verb (absenceScopeNounRE's own structural match) and
# wrongly treats it as a competing self-reference subject, capping a claim that is correctly predicated
# of the warranty card. (a)-(j) stay green under this mutant for the same reason
# gates/grounding-absence-cap's own G-ABSCAP-k mutant names, one mechanism over. Shares its product-code
# target with gates/grounding-absence-cap's own G-ABSCAP-k mutant.
#
# RE-POINTED, NOT RE-AUTHORED (amendment #5, 24GROUND-P65 continued, same discipline gates/
# grounding-frame-clause-boundary's FCB-9/-10 amendment used for its own items 12-13): (l)/(m) are this
# same mutation's target on two more arrangements -- "and"-joined (l), period-joined (m) -- of the
# identical trailing self-reference phrase this mutation already un-scopes. Reverting
# activeTransitiveSubject reddens (k), (l), AND (m) simultaneously, measured directly (CONTRACT.md §6
# amendment #5), so the .gate file was widened to the three-way alternation rather than a fresh mutant
# being authored for a code path this one already covers.
set -eu
f=cmd/scd/attribute.go

n="$(grep -c 'if clauseHasSelfReference(activeTransitiveSubject(clause)) {' "${f}")"
if [ "${n}" -ne 1 ]; then
    echo "g-absco-k-collapse-subject-scope: expected exactly one active-transitive guard line in ${f};" >&2
    echo "                                  found ${n}. assertsAbsence has been reshaped -- re-author" >&2
    echo "                                  this mutant." >&2
    exit 1
fi

perl -0pi -e 's/if clauseHasSelfReference\(activeTransitiveSubject\(clause\)\) \{/if clauseHasSelfReference(clause) {/' "${f}"

if grep -qF 'if clauseHasSelfReference(activeTransitiveSubject(clause)) {' "${f}"; then
    echo "g-absco-k-collapse-subject-scope: the subject-scoped guard survived -- mutation did not apply" >&2
    exit 1
fi
if [ "$(grep -c 'if clauseHasSelfReference(clause) {' "${f}")" -lt 2 ]; then
    echo "g-absco-k-collapse-subject-scope: expected a second whole-clause guard line (the impersonal" >&2
    echo "                                  branch's own, unchanged, plus this mutation's) -- mutation" >&2
    echo "                                  did not apply as expected." >&2
    exit 1
fi
exit 0
