#!/usr/bin/env sh
# MUTANT (G-ABSCAP-d) -- delete axis 2 (the self-reference requirement) from assertsAbsence entirely,
# restoring CONTRACT.md Sec0's own named, pre-existing over-cap risk: a claim about a NAMED SUB-ARTIFACT's
# silence ("The appliance's installation guide does not mention a warranty period."), genuinely backed
# verbatim by a corpus passage, gets capped to ungrounded anyway because the function now caps ANY claim
# carrying one of axis 1's verb phrasings, whatever it is predicated of. (a)-(c) stay green under this
# mutant -- they are already correctly capped -- which is exactly why (d) exists: it is the one direction
# (a)-(c) cannot see.
#
# RE-AUTHORED (24GROUND-P64 rot repair, reviewer r329 mutant pass): axis 2 moved out of the old
# clauseAssertsAbsence into its own clauseHasSelfReference function, and the local 'lower' variable this
# mutant targeted was inlined into a direct strings.ToLower(clause) call at the call site.
set -eu
f=cmd/scd/attribute.go

n="$(grep -c 'return containsAny(strings.ToLower(clause), absenceSelfReferenceMarkers) || absenceScopeNounRE.MatchString(clause)' "${f}")"
if [ "${n}" -ne 1 ]; then
    echo "g-abscap-d-drop-selfreference: expected exactly one axis-2 return line in ${f}; found ${n}." >&2
    echo "                               clauseHasSelfReference has been reshaped -- re-author this" >&2
    echo "                               mutant." >&2
    exit 1
fi

perl -0pi -e 's/return containsAny\(strings\.ToLower\(clause\), absenceSelfReferenceMarkers\) \|\| absenceScopeNounRE\.MatchString\(clause\)/return true/' "${f}"

if grep -qF 'return containsAny(lower, absenceSelfReferenceMarkers) || absenceScopeNounRE.MatchString(clause)' "${f}"; then
    echo "g-abscap-d-drop-selfreference: the axis-2 return line survived -- mutation did not apply" >&2
    exit 1
fi
if [ "$(grep -c '^	return true$' "${f}")" -lt 1 ]; then
    echo "g-abscap-d-drop-selfreference: no bare 'return true' line found -- mutation did not apply as" >&2
    echo "                               expected." >&2
    exit 1
fi
exit 0
