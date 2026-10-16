#!/usr/bin/env sh
# MUTANT (G-ABSCAP-n/-o/-p/-q, 24GROUND-P66, amendment #6) -- revert impersonalClauseAssertsSelfSilence's
# own referent check back to the claim-wide, referent-blind test it replaces: when the impersonal absence
# verb's governed object (the text it governs -- "in the installation guide" in "No warranty period is
# mentioned in the installation guide") is non-empty, this fix asks whether THAT TEXT ITSELF is a
# self-reference (clauseHasSelfReference(obj)); this mutant instead ignores obj entirely and falls back to
# the pre-fix claim-wide claimHasSelfReference, the same referent-blind OR over every clause the active-
# transitive branch's own activeTransitiveSubject fix never had. Under this mutant, "No warranty period is
# mentioned in the installation guide, which is one of the documents provided." has claimHasSelfReference
# == true (the trailing clause names "the documents provided"), so the claim is wrongly capped even though
# its own governed object ("in the installation guide") names no self-reference at all -- reopening
# 24GROUND-P66 exactly as the prover measured it, for all four impersonal verb shapes (n: passive/
# installation guide, o: passive/warranty card, p: bare negation, q: existential), since all four share
# this one function.
#
# RE-POINTED, not re-authored, for amendment #7 (24GROUND-P66 continued): (r)/(s) exercise the SAME
# governed-object return line as (n)-(q), only with the unrelated self-reference clause fronted (r) or
# semicolon-separated (s) instead of trailing -- clause ORDER and delimiter choice cannot change which
# line computes the outcome, so one mutation reddens all six rows. Same discipline as (k)'s own .gate
# file being widened to k|l|m rather than a fresh mutant being authored per arrangement.
#
# (a)-(m) stay green under this mutant: (a)-(c)'s own governed object ("in the provided corpus") IS a
# self-reference, so clauseHasSelfReference(obj) and claimHasSelfReference agree for them (single-clause
# claims, no cross-clause split); (g)/(h)/(i) have an EMPTY governed object (nothing follows the absence
# verb within their own clause -- their self-reference phrase is split into a DIFFERENT clause entirely),
# so this mutant's line is never reached for them (the early `if ... == "" { return claimHasSelfReference
# }` branch above it already returns, unmutated) -- their own certification is G-ABSCAP-g/-h/-i's re-
# anchored mutant, a different line in the same function, confirmed not to overlap with this one.
set -eu
f=cmd/scd/attribute.go

n="$(grep -c '	return clauseHasSelfReference(obj)' "${f}")"
if [ "${n}" -ne 1 ]; then
    echo "g-abscap-n-drop-impersonal-referent: expected exactly one governed-object return line in ${f};" >&2
    echo "                                      found ${n}. impersonalClauseAssertsSelfSilence has been" >&2
    echo "                                      reshaped -- re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/\treturn clauseHasSelfReference\(obj\)\n\}/\treturn claimHasSelfReference\n}/' "${f}"

if grep -qF 'return clauseHasSelfReference(obj)' "${f}"; then
    echo "g-abscap-n-drop-impersonal-referent: the referent-scoped return survived -- mutation did not" >&2
    echo "                                      apply" >&2
    exit 1
fi
if [ "$(grep -c '	return claimHasSelfReference' "${f}")" -ne 3 ]; then
    echo "g-abscap-n-drop-impersonal-referent: expected three claim-wide return lines (the two pre-" >&2
    echo "                                      existing early-return branches, plus this mutation's) --" >&2
    echo "                                      mutation did not apply as expected." >&2
    exit 1
fi
exit 0
