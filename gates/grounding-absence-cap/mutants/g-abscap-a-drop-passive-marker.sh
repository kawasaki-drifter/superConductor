#!/usr/bin/env sh
# MUTANT (G-ABSCAP-a) -- drop the passive "no ... is mentioned" shape from assertsAbsence's axis-1 check,
# restoring the EXACT defect 24GROUND-P58 measured LIVE (ops/24GROUND-P58-LIVE-evidence/): "No plan to
# replace the SA80 is mentioned in the provided corpus." scored 0.9898 backed and shipped class=measured,
# because absenceMarkers' substring list carried "does not mention" but not this passive shape. Deleting
# the absencePassiveNoMention disjunct returns assertsAbsence to that exact blind spot while leaving the
# bare-negation and existential disjuncts (G-ABSCAP-b/-c) and axis 2 (self-reference, G-ABSCAP-d)
# standing -- a RED here must attribute to the missing PASSIVE shape specifically, not to assertsAbsence
# generally.
#
# THE REGEX ITSELF IS LEFT DECLARED. absencePassiveNoMention is a package-level var; removing its one
# call site does not make the package fail to compile (Go does not flag an unused package-level var), so
# a RED here cannot be mistaken for a compile-error red the way deleting an import would be.
#
# RE-AUTHORED (24GROUND-P64 rot repair, reviewer r329 mutant pass): clauseAbsenceShape's disjunct chain
# moved one indentation level shallower (out of the old nested loop into this standalone function) when
# the builder split axis-1 classification out for G-ABSCAP-g/-h; the pattern below now matches 2-tab
# continuation lines, not 3, and includes the brace that now sits on the same line as the last disjunct.
set -eu
f=cmd/scd/attribute.go

nexist="$(grep -c 'absenceExistentialNoMention.MatchString(clause) ||' "${f}")"
npassive="$(grep -c 'absencePassiveNoMention.MatchString(clause)' "${f}")"
if [ "${nexist}" -ne 1 ] || [ "${npassive}" -ne 1 ]; then
    echo "g-abscap-a-drop-passive-marker: expected exactly one 'absenceExistentialNoMention...||' line" >&2
    echo "                                and one absencePassiveNoMention call site in ${f}; found" >&2
    echo "                                ${nexist} and ${npassive}. clauseAssertsAbsence has been" >&2
    echo "                                reshaped -- re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/absenceExistentialNoMention\.MatchString\(clause\) \|\|\n\t\tabsencePassiveNoMention\.MatchString\(clause\) \{/absenceExistentialNoMention.MatchString(clause) {/' "${f}"

if grep -q 'absencePassiveNoMention.MatchString(clause)' "${f}"; then
    echo "g-abscap-a-drop-passive-marker: the passive-marker call site survived -- mutation did not apply" >&2
    exit 1
fi
if ! grep -q 'absenceExistentialNoMention.MatchString(clause)' "${f}"; then
    echo "g-abscap-a-drop-passive-marker: the existential disjunct was removed too -- this mutant must" >&2
    echo "                                isolate the passive shape alone." >&2
    exit 1
fi
if ! grep -q 'absenceBareNegMention.MatchString(clause)' "${f}"; then
    echo "g-abscap-a-drop-passive-marker: the bare-negation disjunct was removed too -- this mutant must" >&2
    echo "                                isolate the passive shape alone." >&2
    exit 1
fi
exit 0
