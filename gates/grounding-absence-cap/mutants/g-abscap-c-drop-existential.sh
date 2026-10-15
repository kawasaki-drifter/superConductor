#!/usr/bin/env sh
# MUTANT (G-ABSCAP-c) -- drop the existential "no mention of" shape from assertsAbsence's axis-1 check,
# leaving the bare-negation and passive disjuncts (G-ABSCAP-a/-b) and axis 2 (G-ABSCAP-d) standing. A
# claim phrased as "There is no mention of a successor ... in the documents provided." stops being capped
# and ships class=measured.
#
# RE-AUTHORED (24GROUND-P64 rot repair, reviewer r329 mutant pass): the disjunct chain this mutant targets
# moved one indentation level shallower (2-tab continuation lines, not 3) when the builder's G-ABSCAP-g/-h
# split lifted it out of the old nested loop into the standalone clauseAbsenceShape function.
set -eu
f=cmd/scd/attribute.go

n="$(grep -c 'absenceExistentialNoMention.MatchString(clause) ||' "${f}")"
if [ "${n}" -ne 1 ]; then
    echo "g-abscap-c-drop-existential: expected exactly one 'absenceExistentialNoMention...||' line in" >&2
    echo "                             ${f}; found ${n}. clauseAbsenceShape has been reshaped --" >&2
    echo "                             re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/absenceBareNegMention\.MatchString\(clause\) \|\|\n\t\tabsenceExistentialNoMention\.MatchString\(clause\) \|\|\n\t\tabsencePassiveNoMention\.MatchString\(clause\) \{/absenceBareNegMention.MatchString(clause) ||\n\t\tabsencePassiveNoMention.MatchString(clause) {/' "${f}"

if grep -q 'absenceExistentialNoMention.MatchString(clause)' "${f}"; then
    echo "g-abscap-c-drop-existential: the existential call site survived -- mutation did not apply" >&2
    exit 1
fi
if ! grep -q 'absenceBareNegMention.MatchString(clause)' "${f}"; then
    echo "g-abscap-c-drop-existential: the bare-negation disjunct did not survive -- this mutant must" >&2
    echo "                             isolate the existential shape alone." >&2
    exit 1
fi
if ! grep -q 'absencePassiveNoMention.MatchString(clause)' "${f}"; then
    echo "g-abscap-c-drop-existential: the passive disjunct did not survive -- this mutant must isolate" >&2
    echo "                             the existential shape alone." >&2
    exit 1
fi
exit 0
