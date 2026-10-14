#!/usr/bin/env sh
# MUTANT (G-ABSCAP-b) -- drop the bare-negation "is not mentioned" shape from assertsAbsence's axis-1
# check, leaving the passive and existential disjuncts (G-ABSCAP-a/-c) and axis 2 (G-ABSCAP-d) standing.
# A claim phrased as present-tense bare negation ("A successor to the appliance is not mentioned in the
# corpus.") stops being capped and ships class=measured -- the same shape of blind spot 24GROUND-P58
# found, one disjunct over.
set -eu
f=cmd/scd/attribute.go

n="$(grep -c 'hasAbsenceShape = absenceBareNegMention.MatchString(claim) ||' "${f}")"
if [ "${n}" -ne 1 ]; then
    echo "g-abscap-b-drop-barenegation: expected exactly one 'hasAbsenceShape = absenceBareNegMention...'" >&2
    echo "                              line in ${f}; found ${n}. assertsAbsence has been reshaped --" >&2
    echo "                              re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/\t\thasAbsenceShape = absenceBareNegMention\.MatchString\(claim\) \|\|\n\t\t\tabsenceExistentialNoMention\.MatchString\(claim\) \|\|\n/\t\thasAbsenceShape = absenceExistentialNoMention.MatchString(claim) ||\n/' "${f}"

if grep -q 'absenceBareNegMention.MatchString(claim)' "${f}"; then
    echo "g-abscap-b-drop-barenegation: the bare-negation call site survived -- mutation did not apply" >&2
    exit 1
fi
if ! grep -q 'absenceExistentialNoMention.MatchString(claim) ||' "${f}"; then
    echo "g-abscap-b-drop-barenegation: the existential disjunct did not survive -- this mutant must" >&2
    echo "                              isolate the bare-negation shape alone." >&2
    exit 1
fi
if ! grep -q 'absencePassiveNoMention.MatchString(claim)' "${f}"; then
    echo "g-abscap-b-drop-barenegation: the passive disjunct did not survive -- this mutant must isolate" >&2
    echo "                              the bare-negation shape alone." >&2
    exit 1
fi
exit 0
