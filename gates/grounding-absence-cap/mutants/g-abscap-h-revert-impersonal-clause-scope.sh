#!/usr/bin/env sh
# MUTANT (G-ABSCAP-h, 24GROUND-P64) -- same reversion as G-ABSCAP-g's own mutant, certified against (h)'s
# TRAILING-qualifier fixture instead of (g)'s fronted-adjunct one: revert assertsAbsence's IMPERSONAL-shape
# branch to require axis 2 (self-reference) in the SAME clause as the matched absence verb. Under this
# mutant, "No successor to the appliance is mentioned, according to the documents provided." splits into
# an impersonal absence-verb clause ("No successor to the appliance is mentioned") carrying no
# self-reference of its own and a SEPARATE trailing self-reference clause ("according to the documents
# provided"), so the switch's own clause-scoped check is false for the clause it is actually looking at and
# the claim is wrongly let through uncapped -- reopening (a)'s own live-measured shape exactly as
# 24GROUND-P64 found it, with the self-reference clause trailing rather than leading. (a)-(g) stay green
# under G-ABSCAP-g's own mutant too (see that file) for the same reason this mutant leaves them untouched:
# the active-transitive branch, and every fixture with no cross-clause split, are both unaffected.
# Deliberately the identical code mutation as G-ABSCAP-g -- (g) and (h) differ only in clause ORDER, which
# the mutated line cannot see either way, so one fix repairs both and one reversion breaks both; this
# mutant exists to certify (h)'s own fixture independently of (g)'s rather than assume the shared mutation
# covers it.
set -eu
f=cmd/scd/attribute.go

n="$(grep -c 'if claimHasSelfReference {' "${f}")"
if [ "${n}" -ne 1 ]; then
    echo "g-abscap-h-revert-impersonal-clause-scope: expected exactly one impersonal-branch guard line in" >&2
    echo "                                            ${f}; found ${n}. assertsAbsence has been reshaped" >&2
    echo "                                            -- re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/if claimHasSelfReference \{/if clauseHasSelfReference(clause) {/' "${f}"

if grep -qF 'if claimHasSelfReference {' "${f}"; then
    echo "g-abscap-h-revert-impersonal-clause-scope: the claim-wide guard survived -- mutation did not" >&2
    echo "                                            apply" >&2
    exit 1
fi
if [ "$(grep -c 'if clauseHasSelfReference(clause) {' "${f}")" -lt 2 ]; then
    echo "g-abscap-h-revert-impersonal-clause-scope: expected a second clause-scoped guard line (the" >&2
    echo "                                            active-transitive branch's own, unchanged, plus" >&2
    echo "                                            this mutation's) -- mutation did not apply as" >&2
    echo "                                            expected." >&2
    exit 1
fi
exit 0
