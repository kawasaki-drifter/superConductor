#!/usr/bin/env sh
# MUTANT (G-ABSCAP-g, 24GROUND-P64) -- revert assertsAbsence's IMPERSONAL-shape branch to require axis 2
# (self-reference) in the SAME clause as the matched absence verb, undoing exactly the widening this
# amendment's fix introduced (claimHasSelfReference, computed once over every clause, back down to
# clauseHasSelfReference(clause), the single-clause check). Under this mutant, "Looking at the documents
# provided, no successor to the appliance is mentioned." splits into a self-reference clause ("Looking at
# the documents provided") and a SEPARATE impersonal absence-verb clause ("no successor to the appliance
# is mentioned") carrying no self-reference of its own, so the switch's own clause-scoped check is false
# for the clause it is actually looking at and the claim is wrongly let through uncapped -- reopening (a)'s
# own live-measured shape exactly as 24GROUND-P64 found it. (a)-(f) stay green under this mutant: none of
# their fixtures splits an impersonal shape's self-reference into a different clause from its own absence
# verb, which is exactly why (g)/(h) exist -- they are the one arrangement (a)-(f) cannot see. Shares its
# product-code target with gates/grounding-absence-scope's own G-ABSSCO-g mutant and with this unit's own
# sibling G-ABSCAP-h mutant -- one function, one fix, certified from three independent fixture angles, same
# precedent as amendment #1's G-ABSCAP-f/G-ABSSCO-f pair sharing a target across sibling units.
set -eu
f=cmd/scd/attribute.go

n="$(grep -c 'if claimHasSelfReference {' "${f}")"
if [ "${n}" -ne 1 ]; then
    echo "g-abscap-g-revert-impersonal-clause-scope: expected exactly one impersonal-branch guard line in" >&2
    echo "                                            ${f}; found ${n}. assertsAbsence has been reshaped" >&2
    echo "                                            -- re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/if claimHasSelfReference \{/if clauseHasSelfReference(clause) {/' "${f}"

if grep -qF 'if claimHasSelfReference {' "${f}"; then
    echo "g-abscap-g-revert-impersonal-clause-scope: the claim-wide guard survived -- mutation did not" >&2
    echo "                                            apply" >&2
    exit 1
fi
if [ "$(grep -c 'if clauseHasSelfReference(clause) {' "${f}")" -lt 2 ]; then
    echo "g-abscap-g-revert-impersonal-clause-scope: expected a second clause-scoped guard line (the" >&2
    echo "                                            active-transitive branch's own, unchanged, plus" >&2
    echo "                                            this mutation's) -- mutation did not apply as" >&2
    echo "                                            expected." >&2
    exit 1
fi
exit 0
