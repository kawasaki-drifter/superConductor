#!/usr/bin/env sh
# MUTANT (G-ABSCAP-i, 24GROUND-P64 continued) -- revert assertsAbsence's IMPERSONAL-shape branch to
# require axis 2 (self-reference) in the SAME clause as the matched absence verb, undoing exactly the
# widening amendment #2's fix introduced (claimHasSelfReference, computed once over every clause, back
# down to clauseHasSelfReference(clause), the single-clause check). Under this mutant, "This includes the
# documents provided; no successor to the appliance is mentioned." splits (on the semicolon, identically
# to a comma) into a self-reference clause ("This includes the documents provided") and a SEPARATE
# impersonal absence-verb clause ("no successor to the appliance is mentioned") carrying no self-reference
# of its own, so the switch's own clause-scoped check is false for the clause it is actually looking at
# and the claim is wrongly let through uncapped. (a)-(h) stay green under this mutant: none of their
# fixtures splits an impersonal shape's self-reference into an INDEPENDENT PRECEDING CLAUSE, semicolon-
# separated, from its own absence verb -- which is exactly why (i) exists, as the amendment-#3 measurement
# of the residual amendment #2's own §4 named but did not exercise. Shares its product-code target with
# gates/grounding-absence-scope's own G-ABSSCO-i mutant and with this unit's own sibling G-ABSCAP-g/-h/-j
# mutants -- same precedent as (g)/(h) sharing a target.
set -eu
f=cmd/scd/attribute.go

n="$(grep -c 'if claimHasSelfReference {' "${f}")"
if [ "${n}" -ne 1 ]; then
    echo "g-abscap-i-revert-impersonal-clause-scope: expected exactly one impersonal-branch guard line in" >&2
    echo "                                            ${f}; found ${n}. assertsAbsence has been reshaped" >&2
    echo "                                            -- re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/if claimHasSelfReference \{/if clauseHasSelfReference(clause) {/' "${f}"

if grep -qF 'if claimHasSelfReference {' "${f}"; then
    echo "g-abscap-i-revert-impersonal-clause-scope: the claim-wide guard survived -- mutation did not" >&2
    echo "                                            apply" >&2
    exit 1
fi
if [ "$(grep -c 'if clauseHasSelfReference(clause) {' "${f}")" -lt 2 ]; then
    echo "g-abscap-i-revert-impersonal-clause-scope: expected a second clause-scoped guard line (the" >&2
    echo "                                            active-transitive branch's own, unchanged, plus" >&2
    echo "                                            this mutation's) -- mutation did not apply as" >&2
    echo "                                            expected." >&2
    exit 1
fi
exit 0
