#!/usr/bin/env sh
# MUTANT (G-ABSCAP-k, 24GROUND-P65) -- revert the active-transitive branch's self-reference check from
# activeTransitiveSubject(clause) (the text preceding the matched absence verb only) back to the
# whole-clause clauseHasSelfReference(clause) this amendment's fix narrowed it from. Under this mutant,
# "The appliance's installation guide does not mention a warranty period in the documents provided." has
# no comma/semicolon to split on (absenceClauses yields ONE clause for the whole sentence), so the
# whole-clause check sees "the documents provided" trailing after the absence verb and wrongly treats it
# as a competing self-reference subject, capping a claim that is correctly predicated of the installation
# guide. (a)-(j) stay green under this mutant for the same reason CONTRACT.md §3 (k) names: every other
# active-transitive fixture either carries no self-reference phrase at all, or carries one separated by a
# comma/semicolon into its own clause -- activeTransitiveSubject and the plain whole-clause check agree on
# all of them, and only (k)'s undelimited arrangement tells the two apart. Shares its product-code target
# with gates/grounding-absence-scope's own G-ABSSCO-k mutant.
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
    echo "g-abscap-k-collapse-subject-scope: expected exactly one active-transitive guard line in ${f};" >&2
    echo "                                   found ${n}. assertsAbsence has been reshaped -- re-author" >&2
    echo "                                   this mutant." >&2
    exit 1
fi

perl -0pi -e 's/if clauseHasSelfReference\(activeTransitiveSubject\(clause\)\) \{/if clauseHasSelfReference(clause) {/' "${f}"

if grep -qF 'if clauseHasSelfReference(activeTransitiveSubject(clause)) {' "${f}"; then
    echo "g-abscap-k-collapse-subject-scope: the subject-scoped guard survived -- mutation did not apply" >&2
    exit 1
fi
if [ "$(grep -c 'if clauseHasSelfReference(clause) {' "${f}")" -lt 2 ]; then
    echo "g-abscap-k-collapse-subject-scope: expected a second whole-clause guard line (the impersonal" >&2
    echo "                                   branch's own, unchanged, plus this mutation's) -- mutation" >&2
    echo "                                   did not apply as expected." >&2
    exit 1
fi
exit 0
