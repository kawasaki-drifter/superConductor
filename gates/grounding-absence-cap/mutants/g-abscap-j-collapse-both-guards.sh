#!/usr/bin/env sh
# MUTANT (G-ABSCAP-j, re-authored 24GROUND-P65 amendment #4 -- ROT, not a fresh row). The ORIGINAL (j)
# mutant collapsed absenceClauses alone (the same mutation (f) still uses). Measured this amendment: that
# mutation is now VACUOUS against (j)'s own fixture -- "The appliance's installation guide does not
# mention a warranty period, among the documents provided." -- because amendment #4's activeTransitiveSubject
# fix ALSO narrows the active-transitive branch's self-reference check to the text preceding the matched
# absence verb, and (j)'s self-reference phrase trails the verb. With clauses collapsed but the subject
# scope intact, activeTransitiveSubject still returns only "The appliance's installation guide " --
# excluding the trailing self-reference exactly as it did before the mutation -- so the gate stayed green
# under its old, single-line mutant (confirmed directly this round: `sh scripts/mutants.sh --apply-all
# gates/grounding-absence-cap` reported g-abscap-j-collapse-clause-split.sh GREEN/VACUOUS, the only
# non-RED row in the sweep). Reverting JUST activeTransitiveSubject alone does not reopen (j) either:
# absenceClauses still splits (j)'s comma, so the self-reference phrase is in clause 2, never passed to
# the active-transitive branch's check on clause 1 at all. Two independent mechanisms now jointly protect
# this shape where one used to suffice -- re-authored to revert BOTH simultaneously, which is the only
# mutation left that still measures (j)'s row as anything other than permanently green. (a)-(i)/(k) are
# unaffected by this re-authoring (their own mutants are untouched); (f) keeps its own single-mutation
# form because its self-reference clause LEADS the verb, where activeTransitiveSubject's prefix-scoping
# never excludes it in the first place -- (f) was never redundant with the fix the way (j) now is.
# Shares its product-code targets with gates/grounding-absence-scope's own re-authored G-ABSSCO-j mutant.
set -eu
f=cmd/scd/attribute.go

n1="$(grep -c "return strings.FieldsFunc(claim, func(r rune) bool { return r == ',' || r == ';' })" "${f}")"
if [ "${n1}" -ne 1 ]; then
    echo "g-abscap-j-collapse-both-guards: expected exactly one absenceClauses body line in ${f}; found" >&2
    echo "                                 ${n1}. absenceClauses has been reshaped -- re-author this" >&2
    echo "                                 mutant." >&2
    exit 1
fi
n2="$(grep -c 'if clauseHasSelfReference(activeTransitiveSubject(clause)) {' "${f}")"
if [ "${n2}" -ne 1 ]; then
    echo "g-abscap-j-collapse-both-guards: expected exactly one active-transitive guard line in ${f};" >&2
    echo "                                 found ${n2}. assertsAbsence has been reshaped -- re-author" >&2
    echo "                                 this mutant." >&2
    exit 1
fi

perl -0pi -e "s/return strings\\.FieldsFunc\\(claim, func\\(r rune\\) bool \\{ return r == ',' \\|\\| r == ';' \\}\\)/return []string{claim}/" "${f}"
perl -0pi -e 's/if clauseHasSelfReference\(activeTransitiveSubject\(clause\)\) \{/if clauseHasSelfReference(clause) {/' "${f}"

if grep -qF "strings.FieldsFunc(claim, func(r rune) bool { return r == ',' || r == ';' })" "${f}"; then
    echo "g-abscap-j-collapse-both-guards: the FieldsFunc split survived -- mutation did not apply" >&2
    exit 1
fi
if ! grep -qF "return []string{claim}" "${f}"; then
    echo "g-abscap-j-collapse-both-guards: no 'return []string{claim}' line found -- mutation did not" >&2
    echo "                                 apply as expected." >&2
    exit 1
fi
if grep -qF 'if clauseHasSelfReference(activeTransitiveSubject(clause)) {' "${f}"; then
    echo "g-abscap-j-collapse-both-guards: the subject-scoped guard survived -- mutation did not apply" >&2
    exit 1
fi
if [ "$(grep -c 'if clauseHasSelfReference(clause) {' "${f}")" -lt 2 ]; then
    echo "g-abscap-j-collapse-both-guards: expected a second whole-clause guard line (the impersonal" >&2
    echo "                                 branch's own, unchanged, plus this mutation's) -- mutation" >&2
    echo "                                 did not apply as expected." >&2
    exit 1
fi
exit 0
