#!/usr/bin/env sh
# MUTANT (G-ABSSCO-j, re-authored 24GROUND-P65 amendment #4 -- ROT, not a fresh row). This unit's own
# instance of gates/grounding-absence-cap's re-authored G-ABSCAP-j mutant, on the shared product-code
# target -- see that mutant's own comment for the full reasoning, not restated here. Measured directly
# this round: the original single-mutation g-absco-j-collapse-clause-split.sh went GREEN/VACUOUS against
# (j)'s own fixture ("The appliance's warranty card does not mention a service hotline, among these
# documents.") for the identical reason -- activeTransitiveSubject's prefix-scoping excludes the trailing
# self-reference phrase regardless of whether absenceClauses split it into its own clause, so collapsing
# the split alone no longer reopens the bug. Reverted BOTH guards simultaneously, the only mutation left
# that still measures this row as anything other than permanently green.
set -eu
f=cmd/scd/attribute.go

n1="$(grep -c "return strings.FieldsFunc(claim, func(r rune) bool { return r == ',' || r == ';' })" "${f}")"
if [ "${n1}" -ne 1 ]; then
    echo "g-absco-j-collapse-both-guards: expected exactly one absenceClauses body line in ${f}; found" >&2
    echo "                                ${n1}. absenceClauses has been reshaped -- re-author this" >&2
    echo "                                mutant." >&2
    exit 1
fi
n2="$(grep -c 'if clauseHasSelfReference(activeTransitiveSubject(clause)) {' "${f}")"
if [ "${n2}" -ne 1 ]; then
    echo "g-absco-j-collapse-both-guards: expected exactly one active-transitive guard line in ${f};" >&2
    echo "                                found ${n2}. assertsAbsence has been reshaped -- re-author" >&2
    echo "                                this mutant." >&2
    exit 1
fi

perl -0pi -e "s/return strings\\.FieldsFunc\\(claim, func\\(r rune\\) bool \\{ return r == ',' \\|\\| r == ';' \\}\\)/return []string{claim}/" "${f}"
perl -0pi -e 's/if clauseHasSelfReference\(activeTransitiveSubject\(clause\)\) \{/if clauseHasSelfReference(clause) {/' "${f}"

if grep -qF "strings.FieldsFunc(claim, func(r rune) bool { return r == ',' || r == ';' })" "${f}"; then
    echo "g-absco-j-collapse-both-guards: the FieldsFunc split survived -- mutation did not apply" >&2
    exit 1
fi
if ! grep -qF "return []string{claim}" "${f}"; then
    echo "g-absco-j-collapse-both-guards: no 'return []string{claim}' line found -- mutation did not" >&2
    echo "                                apply as expected." >&2
    exit 1
fi
if grep -qF 'if clauseHasSelfReference(activeTransitiveSubject(clause)) {' "${f}"; then
    echo "g-absco-j-collapse-both-guards: the subject-scoped guard survived -- mutation did not apply" >&2
    exit 1
fi
if [ "$(grep -c 'if clauseHasSelfReference(clause) {' "${f}")" -lt 2 ]; then
    echo "g-absco-j-collapse-both-guards: expected a second whole-clause guard line (the impersonal" >&2
    echo "                                branch's own, unchanged, plus this mutation's) -- mutation" >&2
    echo "                                did not apply as expected." >&2
    exit 1
fi
exit 0
