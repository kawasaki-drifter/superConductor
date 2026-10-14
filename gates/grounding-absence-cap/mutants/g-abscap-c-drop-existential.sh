#!/usr/bin/env sh
# MUTANT (G-ABSCAP-c) -- drop the existential "no mention of" shape from assertsAbsence's axis-1 check,
# leaving the bare-negation and passive disjuncts (G-ABSCAP-a/-b) and axis 2 (G-ABSCAP-d) standing. A
# claim phrased as "There is no mention of a successor ... in the documents provided." stops being capped
# and ships class=measured.
set -eu
f=cmd/scd/attribute.go

n="$(grep -c 'absenceExistentialNoMention.MatchString(claim) ||' "${f}")"
if [ "${n}" -ne 1 ]; then
    echo "g-abscap-c-drop-existential: expected exactly one 'absenceExistentialNoMention...||' line in" >&2
    echo "                             ${f}; found ${n}. assertsAbsence has been reshaped -- re-author" >&2
    echo "                             this mutant." >&2
    exit 1
fi

perl -0pi -e 's/\t\t\tabsenceExistentialNoMention\.MatchString\(claim\) \|\|\n\t\t\tabsencePassiveNoMention\.MatchString\(claim\)/\t\t\tabsencePassiveNoMention.MatchString(claim)/' "${f}"

if grep -q 'absenceExistentialNoMention.MatchString(claim)' "${f}"; then
    echo "g-abscap-c-drop-existential: the existential call site survived -- mutation did not apply" >&2
    exit 1
fi
if ! grep -q 'absenceBareNegMention.MatchString(claim)' "${f}"; then
    echo "g-abscap-c-drop-existential: the bare-negation disjunct did not survive -- this mutant must" >&2
    echo "                             isolate the existential shape alone." >&2
    exit 1
fi
if ! grep -q 'absencePassiveNoMention.MatchString(claim)' "${f}"; then
    echo "g-abscap-c-drop-existential: the passive disjunct did not survive -- this mutant must isolate" >&2
    echo "                             the existential shape alone." >&2
    exit 1
fi
exit 0
