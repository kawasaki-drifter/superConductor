#!/usr/bin/env sh
# MUTANT (G-ABSSCO-n/-o, 24GROUND-P66, amendment #6) -- this unit's own instance of
# gates/grounding-absence-cap's G-ABSCAP-n mutant, same product-code target, same reasoning (read there
# for the full comment, not repeated here): revert impersonalClauseAssertsSelfSilence's referent check
# (clauseHasSelfReference(obj), the non-empty-governed-object branch) back to the claim-wide, referent-
# blind claimHasSelfReference it replaces. Under this mutant, "No service hotline is mentioned in the
# warranty card, looking at these documents." and "A service hotline is not mentioned in the warranty
# card, which is among these documents." both have claimHasSelfReference == true (the trailing clause
# matches this unit's own absenceScopeNounRE on "these documents"), so both are wrongly capped even though
# their own governed object ("in the warranty card") names no self-reference at all -- reopening
# 24GROUND-P66 on this unit's structural-regex axis, for both impersonal verb shapes (n: passive, o: bare
# negation).
#
# RE-POINTED, not re-authored, for amendment #7 (24GROUND-P66 continued): (p)/(q) exercise the SAME line
# as (n)/(o), with the unrelated self-reference clause fronted (p) or semicolon-separated (q) instead of
# trailing -- see gates/grounding-absence-cap's own (r)/(s) comment for the full reasoning.
#
# (a)-(m) stay green under this mutant for the identical reasons G-ABSCAP-n's own file gives: (a)-(c)'s
# governed object IS a self-reference (agrees with claim-wide on a single-clause claim); (g)/(h)/(i) have
# an EMPTY governed object, so this mutant's line is never reached for them -- their own certification is
# G-ABSSCO-g/-h/-i's re-anchored mutant, a different line in the same function.
set -eu
f=cmd/scd/attribute.go

n="$(grep -c '	return clauseHasSelfReference(obj)' "${f}")"
if [ "${n}" -ne 1 ]; then
    echo "g-absco-n-drop-impersonal-referent: expected exactly one governed-object return line in ${f};" >&2
    echo "                                     found ${n}. impersonalClauseAssertsSelfSilence has been" >&2
    echo "                                     reshaped -- re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/\treturn clauseHasSelfReference\(obj\)\n\}/\treturn claimHasSelfReference\n}/' "${f}"

if grep -qF 'return clauseHasSelfReference(obj)' "${f}"; then
    echo "g-absco-n-drop-impersonal-referent: the referent-scoped return survived -- mutation did not" >&2
    echo "                                     apply" >&2
    exit 1
fi
if [ "$(grep -c '	return claimHasSelfReference' "${f}")" -ne 3 ]; then
    echo "g-absco-n-drop-impersonal-referent: expected three claim-wide return lines (the two pre-" >&2
    echo "                                     existing early-return branches, plus this mutation's) --" >&2
    echo "                                     mutation did not apply as expected." >&2
    exit 1
fi
exit 0
