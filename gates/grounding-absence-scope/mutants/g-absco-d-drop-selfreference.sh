#!/usr/bin/env sh
# MUTANT (G-ABSSCO-d) -- delete axis 2 (the self-reference requirement, both the literal marker list and
# this unit's own structural regex widening) from assertsAbsence entirely, restoring CONTRACT.md's own
# named over-cap risk one level deeper than G-ABSCAP-d: a claim about a NAMED SUB-ARTIFACT's silence
# ("The appliance's warranty card does not mention a service hotline."), genuinely backed verbatim by a
# corpus passage, gets capped to ungrounded anyway because the function now caps ANY claim carrying one
# of axis 1's verb phrasings, whatever it is predicated of. (a)-(c) stay green under this mutant -- they
# are already correctly capped -- which is exactly why (d) exists.
#
# RE-AUTHORED (24GROUND-P64 rot repair, reviewer r329 mutant pass): axis 2 moved out of the old
# clauseAssertsAbsence into its own clauseHasSelfReference function, and the local 'lower' variable this
# mutant targeted was inlined into a direct strings.ToLower(clause) call at the call site.
set -eu
f=cmd/scd/attribute.go

n="$(grep -c 'return containsAny(strings.ToLower(clause), absenceSelfReferenceMarkers) || absenceScopeNounRE.MatchString(clause)' "${f}")"
if [ "${n}" -ne 1 ]; then
    echo "g-absco-d-drop-selfreference: expected exactly one axis-2 return line in ${f}; found ${n}." >&2
    echo "                              clauseHasSelfReference has been reshaped -- re-author this" >&2
    echo "                              mutant." >&2
    exit 1
fi

perl -0pi -e 's/return containsAny\(strings\.ToLower\(clause\), absenceSelfReferenceMarkers\) \|\| absenceScopeNounRE\.MatchString\(clause\)/return true/' "${f}"

if grep -qF 'return containsAny(strings.ToLower(clause), absenceSelfReferenceMarkers) || absenceScopeNounRE.MatchString(clause)' "${f}"; then
    echo "g-absco-d-drop-selfreference: the axis-2 return line survived -- mutation did not apply" >&2
    exit 1
fi
if [ "$(grep -c '^	return true$' "${f}")" -lt 1 ]; then
    echo "g-absco-d-drop-selfreference: no bare 'return true' line found -- mutation did not apply as" >&2
    echo "                              expected." >&2
    exit 1
fi
exit 0
